// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"encoding/json"
	"fmt"
)

// OnCallPerson identifies one active rotation member. A schedule can have
// several simultaneous rotations, or none during a coverage gap.
type OnCallPerson struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Rotation string `json:"rotation"`
}

type ActiveSchedule struct {
	UUID   string         `json:"uuid"`
	Name   string         `json:"name"`
	People []OnCallPerson `json:"on_call"`
	Error  string         `json:"error,omitempty"`
}

// Server is the inventory shared by list_servers and get_server.
type Server struct {
	UUID         string            `json:"uuid"`
	Name         string            `json:"name"`
	Hostname     string            `json:"hostname"`
	Status       string            `json:"status"`
	Group        string            `json:"group"`
	OS           string            `json:"os"`
	AgentVersion string            `json:"agent_version"`
	Tags         map[string]string `json:"tags"`
	LastSeenAt   string            `json:"last_seen_at"`
}

type ServerFilter struct{ Status, Group, Tag, Name string }

type ServerList struct {
	Servers   []Server `json:"servers"`
	Truncated bool     `json:"truncated"`
}

func (c *MCPClient) readTool(ctx context.Context, name string, args map[string]any, result any) error {
	response, err := c.transport.CallTool(ctx, name, args)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if err = json.Unmarshal(raw, result); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// GetOnCallNow resolves active members with the same engine that pages them.
func (c *MCPClient) GetOnCallNow(ctx context.Context) ([]ActiveSchedule, error) {
	var result struct {
		Schedules []ActiveSchedule `json:"schedules"`
	}
	if err := c.readTool(ctx, "get_on_call_now", nil, &result); err != nil {
		return nil, err
	}
	if result.Schedules == nil {
		return nil, fmt.Errorf("get_on_call_now: missing schedules")
	}
	return result.Schedules, nil
}

// ListServers returns a bounded inventory. Check Truncated before using it as a complete list.
func (c *MCPClient) ListServers(ctx context.Context, filter ServerFilter) (*ServerList, error) {
	args := map[string]any{}
	for key, value := range map[string]string{"group": filter.Group, "status": filter.Status, "tag": filter.Tag, "name": filter.Name} {
		if value != "" {
			args[key] = value
		}
	}
	var result ServerList
	if err := c.readTool(ctx, "list_servers", args, &result); err != nil {
		return nil, err
	}
	if result.Servers == nil {
		return nil, fmt.Errorf("list_servers: missing servers")
	}
	return &result, nil
}

// GetServer accepts an agent UUID or an unambiguous display name or hostname.
func (c *MCPClient) GetServer(ctx context.Context, identifier string) (*Server, error) {
	if identifier == "" {
		return nil, fmt.Errorf("missing server identifier")
	}
	var server Server
	if err := c.readTool(ctx, "get_server", map[string]any{"uuid": identifier}, &server); err != nil {
		return nil, err
	}
	if server.UUID == "" {
		return nil, fmt.Errorf("get_server: missing UUID")
	}
	return &server, nil
}
