// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
)

const monitorGroupsPath = "/v1/monitor-groups"

type MonitorGroup struct {
	GroupID   int    `json:"group_id"`
	GroupName string `json:"group_name"`
	SortOrder int    `json:"sort_order"`
}

// MonitorGroupRequest is shared by POST and partial PUT.
type MonitorGroupRequest struct {
	GroupName string `json:"group_name,omitempty"`
	SortOrder *int   `json:"sort_order,omitempty"`
}

func (c *Client) ListMonitorGroups(ctx context.Context) ([]MonitorGroup, error) {
	var groups []MonitorGroup
	if err := c.doRequest(ctx, http.MethodGet, monitorGroupsPath, nil, &groups); err != nil {
		return nil, err
	}
	return groups, nil
}

func (c *Client) CreateMonitorGroup(ctx context.Context, req MonitorGroupRequest) (*MonitorGroup, error) {
	var group MonitorGroup
	if err := c.doRequest(ctx, http.MethodPost, monitorGroupsPath, req, &group); err != nil {
		return nil, err
	}
	if group.GroupID <= 0 {
		return nil, fmt.Errorf("missing group_id in create response")
	}
	return &group, nil
}

// UpdateMonitorGroup accepts a partial response. Older servers serialize the ID as a string.
func (c *Client) UpdateMonitorGroup(ctx context.Context, id int, req MonitorGroupRequest) error {
	if id <= 0 {
		return fmt.Errorf("invalid group ID")
	}
	return c.doRequest(ctx, http.MethodPut, monitorGroupsPath+"/"+strconv.Itoa(id), req, nil)
}

func (c *Client) DeleteMonitorGroup(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("invalid group ID")
	}
	return c.doRequest(ctx, http.MethodDelete, monitorGroupsPath+"/"+strconv.Itoa(id), nil, nil)
}

var externalIDPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.:-]{0,127}$`)

// ListMonitorsFiltered restricts the result to one group and/or external identifier.
func (c *Client) ListMonitorsFiltered(ctx context.Context, groupID *int, externalID string) ([]Monitor, error) {
	q := url.Values{}
	if groupID != nil {
		q.Set("group_id", strconv.Itoa(*groupID))
	}
	if externalID != "" {
		q.Set("external_id", externalID)
	}
	return c.listMonitors(ctx, MonitorsBasePath+"?"+q.Encode())
}

// UpsertMonitorByExternalID is an explicit adoption operation. Terraform creates with POST.
func (c *Client) UpsertMonitorByExternalID(ctx context.Context, id string, req CreateMonitorRequest) (*Monitor, error) {
	if !externalIDPattern.MatchString(id) {
		return nil, fmt.Errorf("invalid external ID")
	}
	if err := req.Validate(); err != nil {
		return nil, err
	}
	var monitor Monitor
	if err := c.doRequest(ctx, http.MethodPut, MonitorsBasePath+"/external/"+url.PathEscape(id), req, &monitor); err != nil {
		return nil, err
	}
	return &monitor, nil
}
