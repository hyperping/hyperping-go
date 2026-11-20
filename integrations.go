// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"fmt"
	"net/http"
	"strings"
)

// ListIntegrations returns the alert integrations of the API key's project,
// oldest first, without their secrets.
func (c *Client) ListIntegrations(ctx context.Context) ([]IntegrationV2, error) {
	// API returns: {"integrations": [...]}
	var response struct {
		Integrations []IntegrationV2 `json:"integrations"`
	}
	if err := c.doRequest(ctx, http.MethodGet, IntegrationsBasePath, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to list integrations: %w", err)
	}
	if response.Integrations == nil {
		response.Integrations = []IntegrationV2{}
	}
	return response.Integrations, nil
}

// GetIntegration returns one integration by UUID, without its secret.
func (c *Client) GetIntegration(ctx context.Context, uuid string) (*IntegrationV2, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("GetIntegration: %w", err)
	}

	// API returns: {"integration": {...}}
	var response struct {
		Integration IntegrationV2 `json:"integration"`
	}
	path := fmt.Sprintf("%s/%s", IntegrationsBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get integration %s: %w", uuid, err)
	}
	return &response.Integration, nil
}

// CreateIntegration creates an integration of a writable type. Paid-only
// types need a paid plan or a trial (403 plan_upgrade_required).
func (c *Client) CreateIntegration(ctx context.Context, req CreateIntegrationRequest) (*IntegrationV2, error) {
	req.Type = strings.ToLower(strings.TrimSpace(req.Type))
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("CreateIntegration: %w", err)
	}

	// API returns: {"message": "Integration created", "integration": {...}}
	var response struct {
		Message     string        `json:"message"`
		Integration IntegrationV2 `json:"integration"`
	}
	if err := c.doRequest(ctx, http.MethodPost, IntegrationsBasePath, req, &response); err != nil {
		return nil, fmt.Errorf("failed to create integration: %w", err)
	}
	return &response.Integration, nil
}

// UpdateIntegration changes an integration: only the fields set in req are
// sent. The type cannot change; a dashboard-managed integration only takes
// a new name.
func (c *Client) UpdateIntegration(ctx context.Context, uuid string, req UpdateIntegrationRequest) (*IntegrationV2, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("UpdateIntegration: %w", err)
	}

	// API returns: {"message": "Integration updated", "integration": {...}}
	var response struct {
		Message     string        `json:"message"`
		Integration IntegrationV2 `json:"integration"`
	}
	path := fmt.Sprintf("%s/%s", IntegrationsBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodPut, path, req, &response); err != nil {
		return nil, fmt.Errorf("failed to update integration %s: %w", uuid, err)
	}
	return &response.Integration, nil
}

// DeleteIntegration deletes an integration; Hyperping also takes it out of
// the escalation policies that alert it.
func (c *Client) DeleteIntegration(ctx context.Context, uuid string) error {
	if err := ValidateResourceID(uuid); err != nil {
		return fmt.Errorf("DeleteIntegration: %w", err)
	}

	path := fmt.Sprintf("%s/%s", IntegrationsBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return fmt.Errorf("failed to delete integration %s: %w", uuid, err)
	}
	return nil
}
