// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"fmt"
	"net/http"
)

// ListSchedules returns every on-call schedule of the API key's project,
// newest first, with the members of each rotation.
func (c *Client) ListSchedules(ctx context.Context) ([]Schedule, error) {
	// API returns: {"schedules": [...]}
	var response struct {
		Schedules []Schedule `json:"schedules"`
	}
	if err := c.doRequest(ctx, http.MethodGet, SchedulesBasePath, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to list schedules: %w", err)
	}
	if response.Schedules == nil {
		response.Schedules = []Schedule{}
	}
	return response.Schedules, nil
}

// GetSchedule returns a single on-call schedule by UUID, with its revision.
func (c *Client) GetSchedule(ctx context.Context, uuid string) (*Schedule, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("GetSchedule: %w", err)
	}

	// API returns: {"schedule": {...}}
	var response struct {
		Schedule Schedule `json:"schedule"`
	}
	path := fmt.Sprintf("%s/%s", SchedulesBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodGet, path, nil, &response); err != nil {
		return nil, fmt.Errorf("failed to get schedule %s: %w", uuid, err)
	}
	return &response.Schedule, nil
}

// CreateSchedule creates an on-call schedule.
func (c *Client) CreateSchedule(ctx context.Context, req CreateScheduleRequest) (*Schedule, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("CreateSchedule: %w", err)
	}

	// API returns: {"message": "Schedule created successfully", "schedule": {...}}
	var response struct {
		Message  string   `json:"message"`
		Schedule Schedule `json:"schedule"`
	}
	if err := c.doRequest(ctx, http.MethodPost, SchedulesBasePath, req, &response); err != nil {
		return nil, fmt.Errorf("failed to create schedule: %w", err)
	}
	return &response.Schedule, nil
}

// UpdateSchedule changes an on-call schedule (POST /v2/schedules/{uuid}, as
// the dashboard). Config, when set, replaces the whole config. With
// req.ExpectedRevision set, a schedule changed since that revision is not
// written and the error satisfies IsConflict.
func (c *Client) UpdateSchedule(ctx context.Context, uuid string, req UpdateScheduleRequest) (*Schedule, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, fmt.Errorf("UpdateSchedule: %w", err)
	}
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("UpdateSchedule: %w", err)
	}

	// API returns: {"message": "Schedule updated successfully", "schedule": {...}}
	var response struct {
		Message  string   `json:"message"`
		Schedule Schedule `json:"schedule"`
	}
	path := fmt.Sprintf("%s/%s", SchedulesBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodPost, path, req, &response); err != nil {
		return nil, fmt.Errorf("failed to update schedule %s: %w", uuid, err)
	}
	return &response.Schedule, nil
}

// DeleteSchedule deletes an on-call schedule. The API also removes it from
// the escalation policies that alert it.
func (c *Client) DeleteSchedule(ctx context.Context, uuid string) error {
	if err := ValidateResourceID(uuid); err != nil {
		return fmt.Errorf("DeleteSchedule: %w", err)
	}

	path := fmt.Sprintf("%s/%s", SchedulesBasePath, uuid)
	if err := c.doRequest(ctx, http.MethodDelete, path, nil, nil); err != nil {
		return fmt.Errorf("failed to delete schedule %s: %w", uuid, err)
	}
	return nil
}
