// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTerraformContracts(t *testing.T) {
	spec := readOASSpec(t)
	schemas := spec["components"].(map[string]any)["schemas"].(map[string]any)
	for model, fields := range map[string][]string{
		"Monitor":              {"double_check", "repeat_every", "default_severity", "verify_ssl", "show_url", "external_id", "group_id", "sort_order", "timeout"},
		"CreateMonitorRequest": {"proxy", "group_id", "external_id"},
		"StatusPageSettings":   {"calendar", "mcp_enabled"},
		"EscalationPolicyV2":   {"stop_on_acknowledge", "quiet_hours"},
		"Incident":             {"created_update_uuid"},
	} {
		for _, field := range fields {
			require.Contains(t, schemas[model].(map[string]any)["properties"], field)
		}
	}
}
func TestGroupAndTimelineOperations(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/monitor-groups":
			w.WriteHeader(201)
			_, _ = w.Write([]byte(`{"group_id":21,"group_name":"Core","sort_order":0}`))
		case "GET /v1/monitor-groups":
			_, _ = w.Write([]byte(`[{"group_id":21,"group_name":"Core"}]`))
		case "GET /v1/monitoring-locations":
			_, _ = w.Write([]byte(`["frankfurt","londonv6"]`))
		case "GET /v1/monitors":
			if r.URL.Query().Get("external_id") != "app:1" {
				t.Error("missing filter")
			}
			_, _ = w.Write([]byte(`[{"group_id":21,"external_id":"app:1","verify_ssl":false}]`))
		case "DELETE /v3/incidents/inc_a/updates":
			var req struct {
				UUIDs []string `json:"uuids"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.UUIDs) != 1 || req.UUIDs[0] != "abc" {
				t.Error("invalid delete request")
			}
		case "PUT /v1/monitor-groups/21", "DELETE /v1/monitor-groups/21", "PUT /v3/incidents/inc_a/updates/abc", "POST /v1/maintenance-windows/mw_x/complete":
		default:
			t.Errorf("unexpected call %s", r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer srv.Close()
	c := NewClient("test", WithBaseURL(srv.URL), WithMaxRetries(0))
	ctx := context.Background()
	loc, err := c.ListMonitoringLocations(ctx)
	require.NoError(t, err)
	require.Equal(t, []string{"frankfurt", "londonv6"}, loc)
	g, err := c.CreateMonitorGroup(ctx, MonitorGroupRequest{GroupName: "Core"})
	require.NoError(t, err)
	require.Equal(t, 21, g.GroupID)
	gs, err := c.ListMonitorGroups(ctx)
	require.NoError(t, err)
	require.Len(t, gs, 1)
	require.NoError(t, c.UpdateMonitorGroup(ctx, 21, MonitorGroupRequest{GroupName: "New"}))
	require.NoError(t, c.DeleteMonitorGroup(ctx, 21))
	ms, err := c.ListMonitorsFiltered(ctx, nil, "app:1")
	require.NoError(t, err)
	require.Len(t, ms, 1)
	require.Equal(t, 21, *ms[0].GroupID)
	require.False(t, *ms[0].VerifySSL)
	require.NoError(t, c.ModifyIncidentUpdate(ctx, "inc_a", "abc", AddIncidentUpdateRequest{}))
	require.NoError(t, c.DeleteIncidentUpdates(ctx, "inc_a", []string{"abc"}))
	require.NoError(t, c.CompleteMaintenance(ctx, "mw_x"))
}
