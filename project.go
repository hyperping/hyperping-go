// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"fmt"
	"net/http"
)

// GetProjectSettings returns the settings of the API key's project.
func (c *Client) GetProjectSettings(ctx context.Context) (*ProjectSettings, error) {
	// API returns: {"project": {...}}
	var response struct {
		Project ProjectSettings `json:"project"`
	}
	if err := c.doRequest(ctx, http.MethodGet, ProjectBasePath, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get project settings: %w", err)
	}
	return &response.Project, nil
}

// UpdateProjectSettings changes the settings set in req and returns the
// project as stored. Nothing is written when one of them is refused.
func (c *Client) UpdateProjectSettings(ctx context.Context, req UpdateProjectSettingsRequest) (*ProjectSettings, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("UpdateProjectSettings: %w", err)
	}

	// API returns: {"message": "Project updated", "project": {...}}
	var response struct {
		Message string          `json:"message"`
		Project ProjectSettings `json:"project"`
	}
	if err := c.doRequest(ctx, http.MethodPut, ProjectBasePath, req, &response); err != nil {
		return nil, fmt.Errorf("failed to update project settings: %w", err)
	}
	return &response.Project, nil
}
