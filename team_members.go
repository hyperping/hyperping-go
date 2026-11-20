// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// ListTeamMembers returns the members of the API key's project, pending
// invitations included.
func (c *Client) ListTeamMembers(ctx context.Context) ([]TeamMemberV2, error) {
	// API returns: {"team_members": [...]}
	var response struct {
		TeamMembers []TeamMemberV2 `json:"team_members"`
	}
	if err := c.doRequest(ctx, http.MethodGet, TeamMembersBasePath, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to list team members: %w", err)
	}
	if response.TeamMembers == nil {
		response.TeamMembers = []TeamMemberV2{}
	}
	return response.TeamMembers, nil
}

// GetTeamMember returns one member of the project by UUID (usr_…).
func (c *Client) GetTeamMember(ctx context.Context, uuid string) (*TeamMemberV2, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("GetTeamMember: %w", err)
	}

	// API returns: {"team_member": {...}}
	var response struct {
		TeamMember TeamMemberV2 `json:"team_member"`
	}
	path := fmt.Sprintf("%s/%s", TeamMembersBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get team member %s: %w", uuid, err)
	}
	return &response.TeamMember, nil
}

// InviteTeamMember invites someone to the project and returns the pending
// member. The API answers 409 (IsConflict) for someone already on the
// project, pending invitations included, and 402 when the plan has no seat
// left (see InviteTeamMemberRequest.AllowSeatPurchase).
func (c *Client) InviteTeamMember(ctx context.Context, req InviteTeamMemberRequest) (*TeamMemberV2, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("InviteTeamMember: %w", err)
	}
	req.Email = strings.TrimSpace(req.Email)

	// API returns: {"message": "Invitation sent", "team_member": {...} | null}
	var response struct {
		Message    string        `json:"message"`
		TeamMember *TeamMemberV2 `json:"team_member"`
	}
	if err := c.doRequest(ctx, http.MethodPost, TeamMembersBasePath, req, &response); err != nil {
		return nil, fmt.Errorf("failed to invite team member: %w", err)
	}
	if response.TeamMember != nil {
		return response.TeamMember, nil
	}

	// The invitation went out but the member was not in the answer: look it up.
	members, err := c.ListTeamMembers(ctx)
	if err != nil {
		return nil, fmt.Errorf("invitation sent, but the member could not be read back: %w", err)
	}
	for i := range members {
		if strings.EqualFold(members[i].Email, req.Email) {
			return &members[i], nil
		}
	}
	return nil, fmt.Errorf("invitation sent, but %s is not listed among the team members", req.Email)
}

// UpdateTeamMember changes a member's role. Owners cannot be changed, nor
// anyone promoted to owner, with an API key (403 owner_protected,
// owner_role_not_assignable).
func (c *Client) UpdateTeamMember(ctx context.Context, uuid string, req UpdateTeamMemberRequest) (*TeamMemberV2, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("UpdateTeamMember: %w", err)
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("UpdateTeamMember: %w", err)
	}

	// API returns: {"message": "Team member updated", "team_member": {...}}
	var response struct {
		Message    string        `json:"message"`
		TeamMember *TeamMemberV2 `json:"team_member"`
	}
	path := fmt.Sprintf("%s/%s", TeamMembersBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodPut, path, req, &response); err != nil {
		return nil, fmt.Errorf("failed to update team member %s: %w", uuid, err)
	}
	if response.TeamMember == nil {
		return c.GetTeamMember(ctx, uuid)
	}
	return response.TeamMember, nil
}

// RemoveTeamMember removes a member from the project (a pending invitation
// is withdrawn) and returns the on-call schedules whose rotations lost them.
// Owners cannot be removed with an API key (403 owner_protected).
func (c *Client) RemoveTeamMember(ctx context.Context, uuid string) ([]AffectedSchedule, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("RemoveTeamMember: %w", err)
	}

	// API returns: {"message": "Team member removed", "affected_schedules": [...]}
	var response struct {
		Message           string             `json:"message"`
		AffectedSchedules []AffectedSchedule `json:"affected_schedules"`
	}
	path := fmt.Sprintf("%s/%s", TeamMembersBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodDelete, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to remove team member %s: %w", uuid, err)
	}
	if response.AffectedSchedules == nil {
		response.AffectedSchedules = []AffectedSchedule{}
	}
	return response.AffectedSchedules, nil
}
