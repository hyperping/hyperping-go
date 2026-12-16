// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"fmt"
	"strings"
)

// =============================================================================
// Team Member Models (REST, /v2/team-members)
// =============================================================================
//
// The MCP tools have their own, read-only TeamMember type (mcp_models.go).
// TeamMemberV2 is the shape of the public REST API, which invites, changes
// the role of and removes members with an API key. A key never gives or
// takes the owner role, and never removes or changes an owner.

// Team member roles in the account.
const (
	TeamMemberRoleOwner   = "owner"
	TeamMemberRoleAdmin   = "admin"
	TeamMemberRoleBilling = "billing"
	TeamMemberRoleMember  = "member"
	TeamMemberRoleViewer  = "viewer"
)

// Team member statuses.
const (
	TeamMemberStatusActive  = "active"  // the member has an account on the project
	TeamMemberStatusInvited = "invited" // the invitation is pending
)

// MaxTeamMemberEmailLength is the longest email the API takes.
const MaxTeamMemberEmailLength = 254

var (
	// AllowedTeamMemberRoles contains every role a member may hold.
	AllowedTeamMemberRoles = []string{
		TeamMemberRoleOwner, TeamMemberRoleAdmin, TeamMemberRoleBilling,
		TeamMemberRoleMember, TeamMemberRoleViewer,
	}

	// AssignableTeamMemberRoles contains the roles an API key may give
	// (never owner: ownership is changed in the dashboard).
	AssignableTeamMemberRoles = []string{
		TeamMemberRoleAdmin, TeamMemberRoleBilling, TeamMemberRoleMember, TeamMemberRoleViewer,
	}

	// SeatFreeTeamMemberRoles contains the roles that take no paid seat.
	SeatFreeTeamMemberRoles = []string{TeamMemberRoleBilling, TeamMemberRoleViewer}
)

// TeamMemberV2 is a member of the API key's project.
type TeamMemberV2 struct {
	UUID  string  `json:"uuid"` // usr_…
	Email string  `json:"email"`
	Name  *string `json:"name"` // nil while an invitation is pending
	// Role is the member's role in the account: owner, admin, billing,
	// member or viewer.
	Role string `json:"role"`
	// Status is "active" or "invited" (pending invitation).
	Status string `json:"status"`
	// IsProjectOwner is true for the project's owner of record.
	IsProjectOwner bool    `json:"is_project_owner"`
	CreatedAt      *string `json:"created_at"`
}

// InviteTeamMemberRequest invites someone to the project by email.
type InviteTeamMemberRequest struct {
	Email string `json:"email"`
	// Role defaults to member on the API side when empty.
	Role string `json:"role,omitempty"`
	// AllowSeatPurchase accepts adding a paid seat to the subscription when
	// the plan has none left (otherwise the API answers 402
	// seat_purchase_required). billing and viewer take no seat.
	AllowSeatPurchase *bool `json:"allow_seat_purchase,omitempty"`
}

// Validate checks the request before it is sent.
func (r InviteTeamMemberRequest) Validate() error {
	email := strings.TrimSpace(r.Email)
	if email == "" || !strings.Contains(email, "@") {
		return fmt.Errorf("email must be one email address")
	}
	if len(email) > MaxTeamMemberEmailLength {
		return fmt.Errorf("email holds up to %d characters", MaxTeamMemberEmailLength)
	}
	if r.Role != "" {
		if err := validateAssignableRole(r.Role); err != nil {
			return err
		}
	}
	return nil
}

// UpdateTeamMemberRequest changes a member's role.
type UpdateTeamMemberRequest struct {
	AllowSeatPurchase *bool  `json:"allow_seat_purchase,omitempty"`
	Role              string `json:"role"`
}

// Validate checks the request before it is sent.
func (r UpdateTeamMemberRequest) Validate() error {
	return validateAssignableRole(r.Role)
}

func validateAssignableRole(role string) error {
	if role == TeamMemberRoleOwner {
		return fmt.Errorf("the owner role cannot be given with an API key: promote an owner from the dashboard")
	}
	for _, allowed := range AssignableTeamMemberRoles {
		if role == allowed {
			return nil
		}
	}
	return fmt.Errorf("role must be one of %s", strings.Join(AssignableTeamMemberRoles, ", "))
}

// AffectedSchedule names an on-call schedule whose rotations lost a member
// when that member was removed.
type AffectedSchedule struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}
