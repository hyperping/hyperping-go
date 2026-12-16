// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"testing"
)

type inventoryTransport struct{ test *testing.T }

func (m inventoryTransport) Initialize(context.Context) (map[string]any, error) { return nil, nil }
func (m inventoryTransport) CallTool(_ context.Context, name string, args map[string]any) (any, error) {
	server := map[string]any{"uuid": "agt_42", "tags": map[string]string{"env": "demo"}}
	switch name {
	case "get_on_call_now":
		return map[string]any{"schedules": []any{map[string]any{"uuid": "sch_1", "on_call": []any{map[string]string{"name": "Sam", "rotation": "Core"}}}}}, nil
	case "list_servers":
		if len(args) != 1 || args["tag"] != "env:demo" {
			m.test.Errorf("unexpected filter %v", args)
		}
		return map[string]any{"truncated": true, "servers": []any{server}}, nil
	case "get_server":
		if args["uuid"] != "agt_42" {
			m.test.Errorf("unexpected identifier %v", args)
		}
		return server, nil
	default:
		m.test.Fatalf("unexpected tool %q", name)
	}
	return nil, nil
}

func TestMCPInventory(t *testing.T) {
	c := NewMCPClient(inventoryTransport{t})
	ctx := context.Background()
	list, err := c.ListServers(ctx, ServerFilter{Tag: "env:demo"})
	if err != nil || !list.Truncated || len(list.Servers) != 1 {
		t.Fatalf("inventory %+v: %v", list, err)
	}
	s, err := c.GetServer(ctx, list.Servers[0].UUID)
	if err != nil || s.Tags["env"] != "demo" {
		t.Fatalf("server %+v: %v", s, err)
	}
	schedules, err := c.GetOnCallNow(ctx)
	if err != nil || len(schedules) != 1 || len(schedules[0].People) != 1 || schedules[0].People[0].Rotation != "Core" {
		t.Fatalf("on call %+v: %v", schedules, err)
	}
}
