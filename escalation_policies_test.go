// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T { return &v }

// rawRequest is what a test server received.
type rawRequest struct {
	method string
	path   string
	query  string
	body   []byte
}

// rawTestClient answers every request with status and body, and records the
// last request in rec.
func rawTestClient(t *testing.T, status int, body string, rec *rawRequest) *Client {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rec != nil {
			rec.method, rec.path, rec.query = r.Method, r.URL.Path, r.URL.RawQuery
			rec.body, _ = io.ReadAll(r.Body)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != "" {
			_, _ = w.Write([]byte(body))
		}
	}))
	t.Cleanup(server.Close)
	return NewClient("test-key", WithHTTPClient(server.Client()), WithBaseURL(server.URL), WithMaxRetries(0))
}

// Wire shape as server/public/escalation-policies.js (toPublicPolicy) sends it,
// with every target shape it reads.
const escalationPolicyJSON = `{
  "uuid": "policy_abc", "name": "Primary on-call",
  "steps": [
    {"uuid": "step_1", "wait_before": 0, "targets": [
      {"type": "user", "uuid": "usr_owner", "method": "email"},
      {"type": "schedule", "uuid": "sch_rota", "method": "sms"},
      {"type": "schedule", "uuid": "sch_rota"},
      {"type": "integration", "uuid": "int_slack"},
      {"type": "legacy", "value": "email"}
    ]},
    {"uuid": "step_2", "wait_before": 10, "targets": [
      {"type": "everyone"},
      {"type": "user", "uuid": "usr_mate"}
    ]},
    {"uuid": null, "wait_before": 1000, "targets": [{"type": "everyone", "method": "phonecall"}]}
  ],
  "grouped_alerts_window": 3600, "monitor_count": 2, "created_at": "2026-10-06T10:00:00.000Z"
}`

func TestClient_ListEscalationPolicies(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, fmt.Sprintf(`{"escalation_policies": [%s]}`, escalationPolicyJSON), &rec)

	policies, err := client.ListEscalationPolicies(context.Background())
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, rec.method)
	require.Equal(t, EscalationPoliciesBasePath, rec.path)
	require.Len(t, policies, 1)
	require.Equal(t, "policy_abc", policies[0].UUID)
	require.Equal(t, 2, policies[0].MonitorCount)
}

func TestClient_ListEscalationPolicies_Empty(t *testing.T) {
	client := rawTestClient(t, http.StatusOK, `{"escalation_policies": null}`, nil)
	policies, err := client.ListEscalationPolicies(context.Background())
	require.NoError(t, err)
	require.NotNil(t, policies)
	require.Empty(t, policies)
}

func TestClient_GetEscalationPolicy(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, fmt.Sprintf(`{"escalation_policy": %s}`, escalationPolicyJSON), &rec)

	policy, err := client.GetEscalationPolicy(context.Background(), "policy_abc")
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, rec.method)
	require.Equal(t, EscalationPoliciesBasePath+"/policy_abc", rec.path)

	require.Equal(t, "Primary on-call", policy.Name)
	require.Equal(t, 3600, policy.GroupedAlertsWindow)
	require.Equal(t, "2026-10-06T10:00:00.000Z", *policy.CreatedAt)
	require.Len(t, policy.Steps, 3)
	require.Equal(t, "step_1", *policy.Steps[0].UUID)
	require.Nil(t, policy.Steps[2].UUID, "a null step uuid reads as nil")
	require.Equal(t, 10, policy.Steps[1].WaitBefore)

	targets := policy.Steps[0].Targets
	require.Equal(t, EscalationTargetUser, targets[0].Type)
	require.Equal(t, "usr_owner", *targets[0].UUID)
	require.Equal(t, "email", *targets[0].Method)
	require.Nil(t, targets[2].Method, "a person target without method reads without one")
	require.Equal(t, EscalationTargetLegacy, targets[4].Type)
	require.Equal(t, "email", *targets[4].Value)
	require.Nil(t, targets[4].UUID)
	require.Nil(t, policy.QuietHours)
}

func TestClient_GetEscalationPolicy_NotFound(t *testing.T) {
	client := rawTestClient(t, http.StatusNotFound, `{"error": "not_found", "message": "Escalation policy not found"}`, nil)
	_, err := client.GetEscalationPolicy(context.Background(), "policy_gone")
	require.True(t, IsNotFound(err))
}

func TestClient_GetEscalationPolicy_InvalidID(t *testing.T) {
	client := rawTestClient(t, http.StatusOK, `{}`, nil)
	_, err := client.GetEscalationPolicy(context.Background(), "../etc")
	require.Error(t, err)
}

// The API's contract for Terraform: a GET body PUT back unchanged is a no-op.
// UpdateRequest() must therefore send exactly what was read (name, steps with
// their uuids and targets, window), nothing more.
func TestEscalationPolicyV2_UpdateRequest_EchoesTheRead(t *testing.T) {
	var policy EscalationPolicyV2
	require.NoError(t, json.Unmarshal([]byte(escalationPolicyJSON), &policy))

	body, err := json.Marshal(policy.UpdateRequest())
	require.NoError(t, err)

	var sent, read map[string]any
	require.NoError(t, json.Unmarshal(body, &sent))
	require.NoError(t, json.Unmarshal([]byte(escalationPolicyJSON), &read))

	require.Equal(t, read["name"], sent["name"])
	require.Equal(t, read["grouped_alerts_window"], sent["grouped_alerts_window"])
	// A null step uuid is left out, which keeps the uuid at that position.
	readSteps := read["steps"].([]any)
	delete(readSteps[2].(map[string]any), "uuid")
	require.Equal(t, readSteps, sent["steps"])
	require.NotContains(t, sent, "monitor_count")
	require.NotContains(t, sent, "created_at")
	require.NotContains(t, sent, "quiet_hours", "absent quiet hours stay untouched")
	require.NoError(t, policy.UpdateRequest().Validate())
}

func TestClient_UpdateEscalationPolicy_GetThenPutIsNoOp(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, fmt.Sprintf(`{"message": "Escalation policy updated", "escalation_policy": %s}`, escalationPolicyJSON), &rec)

	var read EscalationPolicyV2
	require.NoError(t, json.Unmarshal([]byte(escalationPolicyJSON), &read))
	updated, err := client.UpdateEscalationPolicy(context.Background(), read.UUID, read.UpdateRequest())
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, rec.method)
	require.Equal(t, EscalationPoliciesBasePath+"/policy_abc", rec.path)
	require.Equal(t, read.Steps, updated.Steps)
}

func TestClient_CreateEscalationPolicy(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusCreated, fmt.Sprintf(`{"message": "Escalation policy created", "escalation_policy": %s}`, escalationPolicyJSON), &rec)

	window := 3600
	policy, err := client.CreateEscalationPolicy(context.Background(), CreateEscalationPolicyRequest{
		Name: "Primary on-call",
		Steps: []EscalationPolicyStep{
			{WaitBefore: 0, Targets: []EscalationTarget{{Type: "schedule", UUID: ptr("sch_rota")}, {Type: "integration", UUID: ptr("int_slack")}}},
			{WaitBefore: 15, Targets: []EscalationTarget{{Type: "user", UUID: ptr("usr_mate"), Method: ptr("phonecall")}, {Type: "everyone"}}},
		},
		GroupedAlertsWindow: &window,
	})
	require.NoError(t, err)
	require.Equal(t, "policy_abc", policy.UUID)
	require.Equal(t, http.MethodPost, rec.method)
	require.Equal(t, EscalationPoliciesBasePath, rec.path)
	require.JSONEq(t, `{
	  "name": "Primary on-call",
	  "steps": [
	    {"wait_before": 0, "targets": [{"type": "schedule", "uuid": "sch_rota"}, {"type": "integration", "uuid": "int_slack"}]},
	    {"wait_before": 15, "targets": [{"type": "user", "uuid": "usr_mate", "method": "phonecall"}, {"type": "everyone"}]}
	  ],
	  "grouped_alerts_window": 3600
	}`, string(rec.body))
}

func TestClient_CreateEscalationPolicy_WindowLeftOut(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusCreated, fmt.Sprintf(`{"escalation_policy": %s}`, escalationPolicyJSON), &rec)
	_, err := client.CreateEscalationPolicy(context.Background(), CreateEscalationPolicyRequest{
		Name:  "x",
		Steps: []EscalationPolicyStep{{Targets: []EscalationTarget{{Type: "everyone"}}}},
	})
	require.NoError(t, err)
	require.JSONEq(t, `{"name": "x", "steps": [{"wait_before": 0, "targets": [{"type": "everyone"}]}]}`, string(rec.body))
}

func TestClient_UpdateEscalationPolicy_OnlySetFields(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, fmt.Sprintf(`{"escalation_policy": %s}`, escalationPolicyJSON), &rec)
	_, err := client.UpdateEscalationPolicy(context.Background(), "policy_abc", UpdateEscalationPolicyRequest{Name: ptr("Renamed")})
	require.NoError(t, err)
	require.JSONEq(t, `{"name": "Renamed"}`, string(rec.body))
}

func TestClient_DeleteEscalationPolicy(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, `{"message": "Escalation policy deleted"}`, &rec)

	require.NoError(t, client.DeleteEscalationPolicy(context.Background(), "policy_abc", false))
	require.Equal(t, http.MethodDelete, rec.method)
	require.Equal(t, EscalationPoliciesBasePath+"/policy_abc", rec.path)
	require.Empty(t, rec.query)

	require.NoError(t, client.DeleteEscalationPolicy(context.Background(), "policy_abc", true))
	require.Equal(t, "force=true", rec.query)
}

func TestClient_DeleteEscalationPolicy_InUse(t *testing.T) {
	client := rawTestClient(t, http.StatusConflict, `{"error": "policy_in_use", "message": "This escalation policy is linked to 2 monitor(s).", "monitor_count": 2}`, nil)
	err := client.DeleteEscalationPolicy(context.Background(), "policy_abc", false)
	require.Error(t, err)
	require.True(t, IsConflict(err))
	require.False(t, IsNotFound(err))
	require.Contains(t, err.Error(), "linked to 2 monitor(s)")
}

func TestCreateEscalationPolicyRequest_Validate(t *testing.T) {
	everyone := []EscalationTarget{{Type: "everyone"}}
	valid := func() CreateEscalationPolicyRequest {
		return CreateEscalationPolicyRequest{Name: "x", Steps: []EscalationPolicyStep{{Targets: everyone}}}
	}
	require.NoError(t, valid().Validate())

	cases := map[string]func(r *CreateEscalationPolicyRequest){
		"no name":         func(r *CreateEscalationPolicyRequest) { r.Name = "" },
		"no steps":        func(r *CreateEscalationPolicyRequest) { r.Steps = nil },
		"wait too long":   func(r *CreateEscalationPolicyRequest) { r.Steps[0].WaitBefore = 1001 },
		"negative wait":   func(r *CreateEscalationPolicyRequest) { r.Steps[0].WaitBefore = -1 },
		"empty step":      func(r *CreateEscalationPolicyRequest) { r.Steps[0].Targets = nil },
		"window too long": func(r *CreateEscalationPolicyRequest) { r.GroupedAlertsWindow = ptr(3601) },
		"unknown type":    func(r *CreateEscalationPolicyRequest) { r.Steps[0].Targets = []EscalationTarget{{Type: "team"}} },
		"bad method": func(r *CreateEscalationPolicyRequest) {
			r.Steps[0].Targets = []EscalationTarget{{Type: "everyone", Method: ptr("pigeon")}}
		},
		"user without uuid": func(r *CreateEscalationPolicyRequest) { r.Steps[0].Targets = []EscalationTarget{{Type: "user"}} },
		"user everyone uuid": func(r *CreateEscalationPolicyRequest) {
			r.Steps[0].Targets = []EscalationTarget{{Type: "user", UUID: ptr("usr_everyone")}}
		},
		"schedule bad uuid": func(r *CreateEscalationPolicyRequest) {
			r.Steps[0].Targets = []EscalationTarget{{Type: "schedule", UUID: ptr("usr_x")}}
		},
		"method on integration": func(r *CreateEscalationPolicyRequest) {
			r.Steps[0].Targets = []EscalationTarget{{Type: "integration", UUID: ptr("int_x"), Method: ptr("sms")}}
		},
		"unknown legacy": func(r *CreateEscalationPolicyRequest) {
			r.Steps[0].Targets = []EscalationTarget{{Type: "legacy", Value: ptr("pigeon")}}
		},
		"value on everyone": func(r *CreateEscalationPolicyRequest) {
			r.Steps[0].Targets = []EscalationTarget{{Type: "everyone", Value: ptr("email")}}
		},
		"nine steps": func(r *CreateEscalationPolicyRequest) {
			for i := 0; i < 8; i++ {
				r.Steps = append(r.Steps, EscalationPolicyStep{Targets: everyone})
			}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			req := valid()
			mutate(&req)
			require.Error(t, req.Validate())
		})
	}
}

func TestUpdateEscalationPolicyRequest_Validate(t *testing.T) {
	require.NoError(t, UpdateEscalationPolicyRequest{}.Validate())
	empty := []EscalationPolicyStep{}
	require.Error(t, UpdateEscalationPolicyRequest{Steps: &empty}.Validate())
	require.Error(t, UpdateEscalationPolicyRequest{Name: ptr("")}.Validate())

	// More steps than the editor allows: left to the API (older policies keep theirs).
	many := make([]EscalationPolicyStep, 11)
	for i := range many {
		many[i] = EscalationPolicyStep{Targets: []EscalationTarget{{Type: "everyone"}}}
	}
	require.NoError(t, UpdateEscalationPolicyRequest{Steps: &many}.Validate())
}

func TestClient_CreateEscalationPolicy_ValidationStopsTheRequest(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusCreated, `{}`, &rec)
	_, err := client.CreateEscalationPolicy(context.Background(), CreateEscalationPolicyRequest{Name: "x"})
	require.Error(t, err)
	require.Empty(t, rec.method, "no request is sent")
}
