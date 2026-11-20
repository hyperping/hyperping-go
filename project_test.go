// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Wire shapes as server/public/project-settings.js sends them.
const (
	bareProjectJSON = `{"uuid": "proj-a", "name": "Project A", "description": null, "incident_prefix": "API",
  "grouped_alerts_window": 300, "monitor_defaults": null, "timezone": null, "business_hours": null,
  "default_incident_severity": null, "created_at": "2025-03-01T00:00:00.000Z"}`
	fullProjectJSON = `{"uuid": "proj-a", "name": "Production", "description": "Customer-facing services",
  "incident_prefix": "PROD", "grouped_alerts_window": 0,
  "monitor_defaults": {"escalation_policy": "policy_a", "regions": ["london", "paris"], "frequency": 60},
  "timezone": "Europe/Paris",
  "business_hours": {
    "monday": {"enabled": true, "ranges": [{"start": "09:00", "end": "18:00"}]},
    "tuesday": {"enabled": false, "ranges": []}, "wednesday": {"enabled": false, "ranges": []},
    "thursday": {"enabled": false, "ranges": []}, "friday": {"enabled": false, "ranges": []},
    "saturday": {"enabled": false, "ranges": []}, "sunday": {"enabled": false, "ranges": []}
  },
  "default_incident_severity": "major", "created_at": "2025-03-01T00:00:00.000Z"}`
)

func TestClient_GetProjectSettings(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, `{"project": `+bareProjectJSON+`}`, &rec)
	project, err := client.GetProjectSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, rec.method)
	require.Equal(t, ProjectBasePath, rec.path)
	require.Equal(t, "proj-a", project.UUID)
	require.Nil(t, project.Description)
	require.Equal(t, "API", *project.IncidentPrefix)
	require.Equal(t, 300, project.GroupedAlertsWindow)
	require.Nil(t, project.MonitorDefaults)
	require.Nil(t, project.BusinessHours)

	full := ssoTestClient(t, http.StatusOK, `{"project": `+fullProjectJSON+`}`, nil)
	project, err = full.GetProjectSettings(context.Background())
	require.NoError(t, err)
	require.Equal(t, "policy_a", *project.MonitorDefaults.EscalationPolicy)
	require.Equal(t, []string{"london", "paris"}, project.MonitorDefaults.Regions)
	require.Equal(t, 60, *project.MonitorDefaults.Frequency)
	require.True(t, project.BusinessHours.Monday.Enabled)
	require.Equal(t, []BusinessHourRange{{Start: "09:00", End: "18:00"}}, project.BusinessHours.Monday.Ranges)
	require.False(t, project.BusinessHours.Sunday.Enabled)
	require.Len(t, project.BusinessHours.Days(), 7)
	require.Equal(t, "major", *project.DefaultIncidentSeverity)
}

func TestClient_UpdateProjectSettings(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, `{"message": "Project updated", "project": `+fullProjectJSON+`}`, &rec)
	name, prefix, window := "Production", "PROD", 0
	project, err := client.UpdateProjectSettings(context.Background(), UpdateProjectSettingsRequest{
		Name: &name, IncidentPrefix: &prefix, GroupedAlertsWindow: &window,
		MonitorDefaults: &ProjectMonitorDefaults{Regions: []string{"london"}},
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, rec.method)
	require.Equal(t, ProjectBasePath, rec.path)
	require.Equal(t, map[string]any{
		"name": "Production", "incident_prefix": "PROD", "grouped_alerts_window": float64(0),
		"monitor_defaults": map[string]any{"escalation_policy": nil, "regions": []any{"london"}, "frequency": nil},
	}, rec.body)
	require.Equal(t, "Production", project.Name)
}

func TestUpdateProjectSettingsRequest_Marshal(t *testing.T) {
	empty := ""
	raw, err := json.Marshal(UpdateProjectSettingsRequest{
		Description: &empty, ClearMonitorDefaults: true, ClearBusinessHours: true, Timezone: &empty,
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"description": "", "monitor_defaults": null, "business_hours": null, "timezone": ""}`, string(raw))

	require.True(t, UpdateProjectSettingsRequest{}.IsEmpty())
	require.False(t, UpdateProjectSettingsRequest{ClearBusinessHours: true}.IsEmpty())

	// Business hours: a closed day without ranges sends no ranges key.
	raw, err = json.Marshal(UpdateProjectSettingsRequest{BusinessHours: &ProjectBusinessHours{
		Monday: &BusinessDay{Enabled: true, Ranges: []BusinessHourRange{{Start: "09:00", End: "17:00"}}},
		Sunday: &BusinessDay{Enabled: false},
	}})
	require.NoError(t, err)
	require.JSONEq(t, `{"business_hours": {"monday": {"enabled": true, "ranges": [{"start": "09:00", "end": "17:00"}]}, "sunday": {"enabled": false}}}`, string(raw))
}

func TestUpdateProjectSettingsRequest_Validate(t *testing.T) {
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	open := &BusinessDay{Enabled: true, Ranges: []BusinessHourRange{{Start: "09:00", End: "18:00"}}}
	bad := []UpdateProjectSettingsRequest{
		{Name: str("")},
		{Name: str(string(make([]byte, 256)))},
		{IncidentPrefix: str("1BAD")},
		{GroupedAlertsWindow: num(5000)},
		{GroupedAlertsWindow: num(-1)},
		{MonitorDefaults: &ProjectMonitorDefaults{}},
		{MonitorDefaults: &ProjectMonitorDefaults{Frequency: num(7)}},
		{MonitorDefaults: &ProjectMonitorDefaults{Frequency: num(3600)}},
		{MonitorDefaults: &ProjectMonitorDefaults{Regions: []string{}}},
		{MonitorDefaults: &ProjectMonitorDefaults{Regions: []string{"mars"}}},
		{MonitorDefaults: &ProjectMonitorDefaults{EscalationPolicy: str("abc")}},
		{MonitorDefaults: &ProjectMonitorDefaults{Frequency: num(60)}, ClearMonitorDefaults: true},
		{BusinessHours: &ProjectBusinessHours{Monday: &BusinessDay{Enabled: false}}},
		{BusinessHours: &ProjectBusinessHours{Monday: &BusinessDay{Enabled: true}}},
		{BusinessHours: &ProjectBusinessHours{Monday: &BusinessDay{Enabled: true, Ranges: []BusinessHourRange{{Start: "9:00", End: "18:00"}}}}},
		{BusinessHours: &ProjectBusinessHours{Monday: &BusinessDay{Enabled: true, Ranges: []BusinessHourRange{{Start: "09:00", End: "09:00"}}}}},
		{DefaultIncidentSeverity: str("catastrophic")},
	}
	for _, req := range bad {
		require.Error(t, req.Validate(), "%+v", req)
	}
	good := []UpdateProjectSettingsRequest{
		{Name: str("Production"), IncidentPrefix: str("prod"), GroupedAlertsWindow: num(3600)},
		{IncidentPrefix: str(""), Description: str(""), DefaultIncidentSeverity: str("")},
		{MonitorDefaults: &ProjectMonitorDefaults{Frequency: num(60)}},
		{BusinessHours: &ProjectBusinessHours{Monday: open, Saturday: &BusinessDay{Enabled: false}}},
		{DefaultIncidentSeverity: str("critical"), Timezone: str("Europe/Paris")},
	}
	for _, req := range good {
		require.NoError(t, req.Validate(), "%+v", req)
	}
}

func TestClient_UpdateProjectSettings_Refusals(t *testing.T) {
	flag := ssoTestClient(t, http.StatusForbidden, `{"error": "feature_not_enabled", "message": "Project hours are not enabled on this project."}`, nil)
	tz := "Europe/Paris"
	_, err := flag.UpdateProjectSettings(context.Background(), UpdateProjectSettingsRequest{Timezone: &tz})
	require.ErrorContains(t, err, "Project hours are not enabled")

	taken := ssoTestClient(t, http.StatusConflict, `{"error": "prefix_taken", "message": "Another project of the account uses this prefix."}`, nil)
	prefix := "WEB"
	_, err = taken.UpdateProjectSettings(context.Background(), UpdateProjectSettingsRequest{IncidentPrefix: &prefix})
	require.True(t, IsConflict(err))
}
