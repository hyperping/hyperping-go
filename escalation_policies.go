// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"fmt"
	"net/http"
)

// ListEscalationPolicies returns every escalation policy of the API key's
// project, newest first.
func (c *Client) ListEscalationPolicies(ctx context.Context) ([]EscalationPolicyV2, error) {
	// API returns: {"escalation_policies": [...]}
	var response struct {
		EscalationPolicies []EscalationPolicyV2 `json:"escalation_policies"`
	}
	if err := c.doRequest(ctx, http.MethodGet, EscalationPoliciesBasePath, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to list escalation policies: %w", err)
	}
	if response.EscalationPolicies == nil {
		response.EscalationPolicies = []EscalationPolicyV2{}
	}
	return response.EscalationPolicies, nil
}

// GetEscalationPolicy returns a single escalation policy by UUID.
func (c *Client) GetEscalationPolicy(ctx context.Context, uuid string) (*EscalationPolicyV2, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("GetEscalationPolicy: %w", err)
	}

	// API returns: {"escalation_policy": {...}}
	var response struct {
		EscalationPolicy EscalationPolicyV2 `json:"escalation_policy"`
	}
	path := fmt.Sprintf("%s/%s", EscalationPoliciesBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get escalation policy %s: %w", uuid, err)
	}
	return &response.EscalationPolicy, nil
}

// CreateEscalationPolicy creates an escalation policy.
func (c *Client) CreateEscalationPolicy(ctx context.Context, req CreateEscalationPolicyRequest) (*EscalationPolicyV2, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("CreateEscalationPolicy: %w", err)
	}

	// API returns: {"message": "Escalation policy created", "escalation_policy": {...}}
	var response struct {
		Message          string             `json:"message"`
		EscalationPolicy EscalationPolicyV2 `json:"escalation_policy"`
	}
	if err := c.doRequest(ctx, http.MethodPost, EscalationPoliciesBasePath, req, &response); err != nil {
		return nil, fmt.Errorf("failed to create escalation policy: %w", err)
	}
	return &response.EscalationPolicy, nil
}

// UpdateEscalationPolicy changes an escalation policy. Only the fields set in
// req are sent; Steps, when set, replaces every step.
func (c *Client) UpdateEscalationPolicy(ctx context.Context, uuid string, req UpdateEscalationPolicyRequest) (*EscalationPolicyV2, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("UpdateEscalationPolicy: %w", err)
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("UpdateEscalationPolicy: %w", err)
	}

	// API returns: {"message": "Escalation policy updated", "escalation_policy": {...}}
	var response struct {
		Message          string             `json:"message"`
		EscalationPolicy EscalationPolicyV2 `json:"escalation_policy"`
	}
	path := fmt.Sprintf("%s/%s", EscalationPoliciesBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodPut, path, req, &response); err != nil {
		return nil, fmt.Errorf("failed to update escalation policy %s: %w", uuid, err)
	}
	return &response.EscalationPolicy, nil
}

// DeleteEscalationPolicy deletes an escalation policy. The API refuses (409,
// see IsConflict) while monitors, healthchecks or agents are linked to it,
// unless force is true: they are then unlinked and alert the whole team.
func (c *Client) DeleteEscalationPolicy(ctx context.Context, uuid string, force bool) error {
	if err := ValidateResourceID(uuid); err != nil {
		return fmt.Errorf("DeleteEscalationPolicy: %w", err)
	}

	path := fmt.Sprintf("%s/%s", EscalationPoliciesBasePath, uuid)
	if force {
		path += "?force=true"
	}
	if err := c.doRequest(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return fmt.Errorf("failed to delete escalation policy %s: %w", uuid, err)
	}
	return nil
}
