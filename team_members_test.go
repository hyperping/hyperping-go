// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

// Wire shapes as server/public/team-members.js sends them.
const (
	activeMemberJSON = `{"uuid": "usr_admin", "email": "ada@example.com", "name": "Ada Admin", "role": "admin",
  "status": "active", "is_project_owner": false, "created_at": "2025-05-01T00:00:00.000Z"}`
	invitedMemberJSON = `{"uuid": "usr_new", "email": "new@example.com", "name": null, "role": "viewer",
  "status": "invited", "is_project_owner": false, "created_at": "2026-11-20T10:00:00.000Z"}`
)

func TestClient_ListTeamMembers(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, fmt.Sprintf(`{"team_members": [%s, %s]}`, activeMemberJSON, invitedMemberJSON), &rec)

	members, err := client.ListTeamMembers(context.Background())
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, rec.method)
	require.Equal(t, TeamMembersBasePath, rec.path)
	require.Len(t, members, 2)
	require.Equal(t, "Ada Admin", *members[0].Name)
	require.Equal(t, TeamMemberRoleAdmin, members[0].Role)
	require.Equal(t, TeamMemberStatusActive, members[0].Status)
	require.Nil(t, members[1].Name)
	require.Equal(t, TeamMemberStatusInvited, members[1].Status)

	empty := ssoTestClient(t, http.StatusOK, `{}`, nil)
	members, err = empty.ListTeamMembers(context.Background())
	require.NoError(t, err)
	require.Equal(t, []TeamMemberV2{}, members)
}

func TestClient_GetTeamMember(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, fmt.Sprintf(`{"team_member": %s}`, activeMemberJSON), &rec)
	member, err := client.GetTeamMember(context.Background(), "usr_admin")
	require.NoError(t, err)
	require.Equal(t, TeamMembersBasePath+"/usr_admin", rec.path)
	require.Equal(t, "ada@example.com", member.Email)

	notFound := ssoTestClient(t, http.StatusNotFound, `{"error": "not_found", "message": "Team member not found"}`, nil)
	_, err = notFound.GetTeamMember(context.Background(), "usr_gone")
	require.True(t, IsNotFound(err))

	_, err = client.GetTeamMember(context.Background(), "../x")
	require.Error(t, err)
}

func TestClient_InviteTeamMember(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusCreated, fmt.Sprintf(`{"message": "Invitation sent", "team_member": %s}`, invitedMemberJSON), &rec)
	member, err := client.InviteTeamMember(context.Background(), InviteTeamMemberRequest{
		Email: " new@example.com ", Role: TeamMemberRoleViewer, AllowSeatPurchase: boolPtr(true),
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, rec.method)
	require.Equal(t, TeamMembersBasePath, rec.path)
	require.Equal(t, map[string]any{"email": "new@example.com", "role": "viewer", "allow_seat_purchase": true}, rec.body)
	require.Equal(t, "usr_new", member.UUID)

	// Role and allow_seat_purchase left out when not set.
	rec = recordedRequest{}
	_, err = client.InviteTeamMember(context.Background(), InviteTeamMemberRequest{Email: "new@example.com"})
	require.NoError(t, err)
	require.Equal(t, map[string]any{"email": "new@example.com"}, rec.body)
}

func TestClient_InviteTeamMember_LooksUpAMissingMember(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"message": "Invitation sent", "team_member": null}`))
			return
		}
		_, _ = fmt.Fprintf(w, `{"team_members": [%s, %s]}`, activeMemberJSON, invitedMemberJSON)
	}))
	t.Cleanup(server.Close)
	client := NewClient("test-key", WithHTTPClient(server.Client()), WithBaseURL(server.URL), WithMaxRetries(0))

	member, err := client.InviteTeamMember(context.Background(), InviteTeamMemberRequest{Email: "NEW@example.com"})
	require.NoError(t, err)
	require.Equal(t, "usr_new", member.UUID)
}

func TestClient_InviteTeamMember_Refusals(t *testing.T) {
	conflict := ssoTestClient(t, http.StatusConflict, fmt.Sprintf(`{"error": "already_member", "message": "This address already has a pending invitation to this project.", "team_member": %s}`, invitedMemberJSON), nil)
	_, err := conflict.InviteTeamMember(context.Background(), InviteTeamMemberRequest{Email: "new@example.com"})
	require.True(t, IsConflict(err))
	require.Contains(t, err.Error(), "pending invitation")

	seat := ssoTestClient(t, http.StatusPaymentRequired, `{"error": "seat_purchase_required", "message": "The plan has no seat left", "seats": {"used": 3, "limit": 3}}`, nil)
	_, err = seat.InviteTeamMember(context.Background(), InviteTeamMemberRequest{Email: "new@example.com"})
	require.Error(t, err)
	require.Contains(t, err.Error(), "no seat left")

	var rec recordedRequest
	client := ssoTestClient(t, http.StatusCreated, `{}`, &rec)
	for _, req := range []InviteTeamMemberRequest{
		{Email: ""},
		{Email: "not-an-email"},
		{Email: "a@example.com", Role: TeamMemberRoleOwner},
		{Email: "a@example.com", Role: "god"},
	} {
		_, err := client.InviteTeamMember(context.Background(), req)
		require.Error(t, err, "%+v", req)
	}
	require.Empty(t, rec.method, "nothing sent")
}

func TestClient_UpdateTeamMember(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, fmt.Sprintf(`{"message": "Team member updated", "team_member": %s}`, activeMemberJSON), &rec)
	member, err := client.UpdateTeamMember(context.Background(), "usr_admin", UpdateTeamMemberRequest{Role: TeamMemberRoleAdmin})
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, rec.method)
	require.Equal(t, TeamMembersBasePath+"/usr_admin", rec.path)
	require.Equal(t, map[string]any{"role": "admin"}, rec.body)
	require.Equal(t, TeamMemberRoleAdmin, member.Role)

	_, err = client.UpdateTeamMember(context.Background(), "usr_admin", UpdateTeamMemberRequest{Role: TeamMemberRoleOwner})
	require.ErrorContains(t, err, "owner role")

	protected := ssoTestClient(t, http.StatusForbidden, `{"error": "owner_protected", "message": "An owner cannot be removed or have their role changed with an API key."}`, nil)
	_, err = protected.UpdateTeamMember(context.Background(), "usr_owner", UpdateTeamMemberRequest{Role: TeamMemberRoleMember})
	require.ErrorContains(t, err, "owner cannot be removed")
}

func TestClient_RemoveTeamMember(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, `{"message": "Team member removed", "affected_schedules": [{"uuid": "sch_rota", "name": "Primary rota"}]}`, &rec)
	affected, err := client.RemoveTeamMember(context.Background(), "usr_admin")
	require.NoError(t, err)
	require.Equal(t, http.MethodDelete, rec.method)
	require.Equal(t, TeamMembersBasePath+"/usr_admin", rec.path)
	require.Equal(t, []AffectedSchedule{{UUID: "sch_rota", Name: "Primary rota"}}, affected)

	none := ssoTestClient(t, http.StatusOK, `{"message": "Team member removed"}`, nil)
	affected, err = none.RemoveTeamMember(context.Background(), "usr_admin")
	require.NoError(t, err)
	require.Equal(t, []AffectedSchedule{}, affected)

	notFound := ssoTestClient(t, http.StatusNotFound, `{"error": "not_found", "message": "Team member not found"}`, nil)
	_, err = notFound.RemoveTeamMember(context.Background(), "usr_gone")
	require.True(t, IsNotFound(err))
}
