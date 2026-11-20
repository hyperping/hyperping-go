// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// Wire shape as server/api/v2/schedules.js (getScheduleByUuid) sends it: the
// stored config with each rotation's members populated, plus keys the
// dashboard writes that the client does not model (color, isCoverageOverride,
// a member's accountRole).
const scheduleJSON = `{
  "id": 12, "uuid": "sch_rota", "projectUuid": "proj_1", "name": "Production on-call",
  "config": {
    "timezone": "Europe/Paris",
    "rotations": [
      {
        "id": "rotation-1", "uuid": "rot_1", "name": "Primary",
        "users": [
          {"id": "alice@example.com", "uuid": "usr_alice", "email": "alice@example.com", "name": "Alice"},
          {"id": "bob@example.com", "uuid": "usr_bob", "email": "bob@example.com", "name": "Bob"}
        ],
        "orphanedUsers": [],
        "startDate": "2026-01-05T08:00:00.000Z", "handoffTime": "09:00", "concurrentShifts": 1,
        "rotationType": "weekly", "intervalInDays": 7, "timezone": "Europe/Paris",
        "timeRestrictions": {
          "monday": {"enabled": true, "ranges": [{"start": "09:00", "end": "17:30"}]},
          "tuesday": {"enabled": false, "ranges": [{"start": "09:00", "end": "17:30"}]}
        },
        "overrides": [
          {"date": "2026-12-25", "type": "off"},
          {"date": "2026-12-26", "type": "custom", "timeRanges": [
            {"start": "08:00", "end": "12:00", "user": {"id": "bob@example.com", "uuid": "usr_bob", "email": "bob@example.com", "name": "Bob", "accountRole": "member"}},
            {"start": "12:00", "end": "20:00", "user": null}
          ]}
        ],
        "color": "#ff0000"
      },
      {
        "id": "coverage-overrides-1", "uuid": "rot_2", "name": "Coverage overrides",
        "users": [{"id": "bob@example.com", "uuid": "usr_bob", "email": "bob@example.com", "name": "Bob"}],
        "startDate": "2026-01-05T00:00:00.000Z", "handoffTime": "00:00", "concurrentShifts": 1,
        "rotationType": "weekly", "intervalInDays": 7, "timezone": "UTC", "timeRestrictions": null,
        "overrides": [], "isCoverageOverride": true
      }
    ],
    "followTheSun": {"enabled": false}
  },
  "escalationPolicies": [{"uuid": "policy_abc", "name": "Primary on-call"}],
  "createdAt": "2026-01-01T00:00:00.000Z", "updatedAt": "2026-01-02T00:00:00.000Z",
  "revision": "0123456789abcdef0123"
}`

func TestClient_GetSchedule(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, fmt.Sprintf(`{"schedule": %s}`, scheduleJSON), &rec)

	schedule, err := client.GetSchedule(context.Background(), "sch_rota")
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, rec.method)
	require.Equal(t, SchedulesBasePath+"/sch_rota", rec.path)

	require.Equal(t, "sch_rota", schedule.UUID)
	require.Equal(t, "Production on-call", schedule.Name)
	require.Equal(t, "0123456789abcdef0123", schedule.Revision)
	require.Equal(t, []ScheduleEscalationPolicyRef{{UUID: "policy_abc", Name: "Primary on-call"}}, schedule.EscalationPolicies)
	require.Equal(t, "Europe/Paris", schedule.Config.Timezone)
	require.Contains(t, schedule.Config.Extra, "followTheSun")
	require.False(t, schedule.Config.IsLegacy())

	primary := schedule.Config.Rotations[0]
	require.Equal(t, "rotation-1", primary.ID)
	require.Equal(t, "rot_1", primary.UUID)
	require.Equal(t, []string{"usr_alice", "usr_bob"}, []string{primary.Users[0].UUID, primary.Users[1].UUID})
	require.Equal(t, "weekly", primary.RotationType)
	require.Equal(t, 7, *primary.IntervalInDays)
	require.True(t, primary.TimeRestrictions["monday"].Enabled)
	require.False(t, primary.TimeRestrictions["tuesday"].Enabled)
	require.Len(t, primary.Overrides, 2)
	require.Equal(t, "off", primary.Overrides[0].Type)
	require.Equal(t, "usr_bob", primary.Overrides[1].TimeRanges[0].User.UUID)
	require.Contains(t, primary.Overrides[1].TimeRanges[0].User.Extra, "accountRole")
	require.Nil(t, primary.Overrides[1].TimeRanges[1].User)
	require.Contains(t, primary.Extra, "color")

	coverage := schedule.Config.Rotations[1]
	require.Nil(t, coverage.TimeRestrictions)
	require.Contains(t, coverage.Extra, "isCoverageOverride")
}

// The config is a document the dashboard owns: what the client does not model
// must survive a read followed by a write.
func TestScheduleConfig_RoundTripKeepsEveryKey(t *testing.T) {
	var schedule Schedule
	require.NoError(t, json.Unmarshal([]byte(scheduleJSON), &schedule))

	written, err := json.Marshal(schedule.Config)
	require.NoError(t, err)

	var read map[string]any
	require.NoError(t, json.Unmarshal([]byte(scheduleJSON), &read))
	readConfig := read["config"].(map[string]any)
	// The server drops orphanedUsers on write anyway; the client leaves an
	// empty list out.
	primary := readConfig["rotations"].([]any)[0].(map[string]any)
	delete(primary, "orphanedUsers")
	// A range covered by nobody is written without a user (null and absent
	// read the same in the rotation engine).
	overrideRanges := primary["overrides"].([]any)[1].(map[string]any)["timeRanges"].([]any)
	delete(overrideRanges[1].(map[string]any), "user")
	readJSON, err := json.Marshal(readConfig)
	require.NoError(t, err)
	require.JSONEq(t, string(readJSON), string(written))
}

func TestScheduleConfig_MarshalsEmptyListsAsArrays(t *testing.T) {
	body, err := json.Marshal(ScheduleConfig{Timezone: "UTC"})
	require.NoError(t, err)
	require.JSONEq(t, `{"rotations": [], "timezone": "UTC"}`, string(body))

	body, err = json.Marshal(ScheduleRotation{Name: "r"})
	require.NoError(t, err)
	var rotation map[string]any
	require.NoError(t, json.Unmarshal(body, &rotation))
	require.Equal(t, []any{}, rotation["users"])
	require.Equal(t, []any{}, rotation["overrides"])
	require.Nil(t, rotation["timeRestrictions"])
	require.Contains(t, rotation, "timeRestrictions", "no restrictions is written as null, as the dashboard does")
}

func TestScheduleConfig_Legacy(t *testing.T) {
	legacyJSON := `{
	  "users": [{"id": "alice@example.com", "uuid": "usr_alice", "email": "alice@example.com", "name": "Alice"}],
	  "startDate": "2025-01-01T09:00:00.000Z", "rotationType": "weekly", "timezone": "America/New_York"
	}`
	var config ScheduleConfig
	require.NoError(t, json.Unmarshal([]byte(legacyJSON), &config))
	require.True(t, config.IsLegacy())

	// Written back as it was read.
	body, err := json.Marshal(config)
	require.NoError(t, err)
	require.JSONEq(t, legacyJSON, string(body))

	normalized, err := config.Normalized()
	require.NoError(t, err)
	require.False(t, normalized.IsLegacy())
	require.Len(t, normalized.Rotations, 1)
	rotation := normalized.Rotations[0]
	require.Equal(t, "rotation-1", rotation.ID)
	require.Equal(t, "Primary Rotation", rotation.Name)
	require.Equal(t, "09:00", rotation.HandoffTime)
	require.Equal(t, 1, rotation.ConcurrentShifts)
	require.Equal(t, "weekly", rotation.RotationType)
	require.Equal(t, "America/New_York", rotation.Timezone)
	require.Equal(t, "usr_alice", rotation.Users[0].UUID)
	require.NoError(t, normalized.Validate())
}

func TestClient_ListSchedules(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, fmt.Sprintf(`{"schedules": [%s]}`, scheduleJSON), &rec)
	schedules, err := client.ListSchedules(context.Background())
	require.NoError(t, err)
	require.Equal(t, SchedulesBasePath, rec.path)
	require.Len(t, schedules, 1)
	require.Equal(t, "sch_rota", schedules[0].UUID)

	empty := rawTestClient(t, http.StatusOK, `{"schedules": null}`, nil)
	schedules, err = empty.ListSchedules(context.Background())
	require.NoError(t, err)
	require.NotNil(t, schedules)
}

func newRotation() ScheduleRotation {
	return ScheduleRotation{
		ID: "rotation-1", Name: "Primary",
		Users:     []ScheduleUser{ScheduleUserFromMember(TeamMember{UUID: "usr_alice", Email: "alice@example.com", Name: "Alice"})},
		StartDate: "2026-01-05T08:00:00.000Z", HandoffTime: "09:00", ConcurrentShifts: 1,
		RotationType: ScheduleRotationDaily, IntervalInDays: ptr(1), Timezone: "UTC",
	}
}

func TestClient_CreateSchedule(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusCreated, fmt.Sprintf(`{"message": "Schedule created successfully", "schedule": %s}`, scheduleJSON), &rec)

	schedule, err := client.CreateSchedule(context.Background(), CreateScheduleRequest{
		Name:   "Production on-call",
		Config: ScheduleConfig{Timezone: "UTC", Rotations: []ScheduleRotation{newRotation()}},
	})
	require.NoError(t, err)
	require.Equal(t, "sch_rota", schedule.UUID)
	require.Equal(t, http.MethodPost, rec.method)
	require.Equal(t, SchedulesBasePath, rec.path)
	require.JSONEq(t, `{
	  "name": "Production on-call",
	  "config": {"timezone": "UTC", "rotations": [{
	    "id": "rotation-1", "name": "Primary",
	    "users": [{"id": "alice@example.com", "uuid": "usr_alice", "email": "alice@example.com", "name": "Alice"}],
	    "startDate": "2026-01-05T08:00:00.000Z", "handoffTime": "09:00", "concurrentShifts": 1,
	    "rotationType": "daily", "intervalInDays": 1, "timezone": "UTC",
	    "timeRestrictions": null, "overrides": []
	  }]}
	}`, string(rec.body))
}

func TestClient_UpdateSchedule(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, fmt.Sprintf(`{"message": "Schedule updated successfully", "schedule": %s}`, scheduleJSON), &rec)

	var read Schedule
	require.NoError(t, json.Unmarshal([]byte(scheduleJSON), &read))
	name := "Renamed"
	_, err := client.UpdateSchedule(context.Background(), "sch_rota", UpdateScheduleRequest{
		Name: &name, Config: &read.Config, ExpectedRevision: read.Revision,
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, rec.method, "updates are POST /v2/schedules/{uuid}, as the dashboard")
	require.Equal(t, SchedulesBasePath+"/sch_rota", rec.path)

	var sent map[string]any
	require.NoError(t, json.Unmarshal(rec.body, &sent))
	require.Equal(t, "Renamed", sent["name"])
	require.Equal(t, "0123456789abcdef0123", sent["expectedRevision"])
	require.NotContains(t, sent, "allowEmptyRotations")
	require.Contains(t, sent["config"], "followTheSun")

	// Name only.
	_, err = client.UpdateSchedule(context.Background(), "sch_rota", UpdateScheduleRequest{Name: &name})
	require.NoError(t, err)
	require.JSONEq(t, `{"name": "Renamed"}`, string(rec.body))

	// Every rotation removed, on purpose.
	_, err = client.UpdateSchedule(context.Background(), "sch_rota", UpdateScheduleRequest{Config: &ScheduleConfig{Timezone: "UTC"}, AllowEmptyRotations: true})
	require.NoError(t, err)
	require.JSONEq(t, `{"config": {"rotations": [], "timezone": "UTC"}, "allowEmptyRotations": true}`, string(rec.body))
}

func TestClient_UpdateSchedule_Conflict(t *testing.T) {
	client := rawTestClient(t, http.StatusConflict, `{"error": "This schedule was changed since you loaded it. Reload it and apply your change again.", "code": "schedule_conflict", "revision": "fedcba"}`, nil)
	name := "x"
	_, err := client.UpdateSchedule(context.Background(), "sch_rota", UpdateScheduleRequest{Name: &name, ExpectedRevision: "0123"})
	require.True(t, IsConflict(err))
	require.Contains(t, err.Error(), "changed since you loaded it")
}

func TestClient_CreateSchedule_InvalidConfigDetails(t *testing.T) {
	client := rawTestClient(t, http.StatusBadRequest, `{"error": "Invalid schedule configuration", "details": ["Rotation 1: Timezone must be a valid IANA timezone"]}`, nil)
	rotation := newRotation()
	rotation.Timezone = "Mars/Olympus"
	_, err := client.CreateSchedule(context.Background(), CreateScheduleRequest{Name: "x", Config: ScheduleConfig{Rotations: []ScheduleRotation{rotation}}})
	require.True(t, IsValidation(err))
	require.Contains(t, err.Error(), "Rotation 1: Timezone must be a valid IANA timezone")
}

func TestClient_DeleteSchedule(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, `{"message": "Schedule deleted successfully"}`, &rec)
	require.NoError(t, client.DeleteSchedule(context.Background(), "sch_rota"))
	require.Equal(t, http.MethodDelete, rec.method)
	require.Equal(t, SchedulesBasePath+"/sch_rota", rec.path)

	gone := rawTestClient(t, http.StatusNotFound, `{"error": "Schedule not found"}`, nil)
	require.True(t, IsNotFound(gone.DeleteSchedule(context.Background(), "sch_rota")))
}

func TestScheduleRequests_Validate(t *testing.T) {
	require.Error(t, CreateScheduleRequest{}.Validate())
	require.NoError(t, CreateScheduleRequest{Name: "x"}.Validate(), "an empty schedule is valid")
	require.Error(t, UpdateScheduleRequest{}.Validate(), "no fields to update")

	cases := map[string]func(r *ScheduleRotation){
		"no name":     func(r *ScheduleRotation) { r.Name = "" },
		"no users":    func(r *ScheduleRotation) { r.Users = nil },
		"no start":    func(r *ScheduleRotation) { r.StartDate = "" },
		"bad handoff": func(r *ScheduleRotation) { r.HandoffTime = "9h" },
		"no timezone": func(r *ScheduleRotation) { r.Timezone = "" },
		"no type":     func(r *ScheduleRotation) { r.RotationType = "" },
		"bad range": func(r *ScheduleRotation) {
			r.TimeRestrictions = map[string]ScheduleDayRestriction{"monday": {Enabled: true, Ranges: []ScheduleTimeRange{{Start: "09:00", End: "09:00"}}}}
		},
		"bad date":     func(r *ScheduleRotation) { r.Overrides = []ScheduleOverride{{Date: "25/12/2026", Type: "off"}} },
		"bad override": func(r *ScheduleRotation) { r.Overrides = []ScheduleOverride{{Date: "2026-12-25", Type: "vacation"}} },
		"bad custom range": func(r *ScheduleRotation) {
			r.Overrides = []ScheduleOverride{{Date: "2026-12-25", Type: "custom", TimeRanges: []ScheduleTimeRange{{Start: "25:00", End: "26:00"}}}}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			rotation := newRotation()
			mutate(&rotation)
			require.Error(t, CreateScheduleRequest{Name: "x", Config: ScheduleConfig{Rotations: []ScheduleRotation{rotation}}}.Validate())
		})
	}
}

func TestScheduleIntervalDays(t *testing.T) {
	require.Equal(t, 1, ScheduleIntervalDays("daily", "", 0, ""))
	require.Equal(t, 7, ScheduleIntervalDays("weekly", "", 0, ""))
	require.Equal(t, 14, ScheduleIntervalDays("custom", "", 2, "weeks"))
	require.Equal(t, 3, ScheduleIntervalDays("custom", "", 3, "days"))
	require.Equal(t, 27, ScheduleIntervalDays("monthly", "2026-01-05T00:00:00.000Z", 0, ""))
}
