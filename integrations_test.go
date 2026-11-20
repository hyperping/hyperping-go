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

// Wire shapes as server/public/integrations.js sends them.
const (
	webhookIntegrationJSON = `{"uuid": "int_hook", "type": "webhook", "name": "Ops webhook", "region": null,
  "connected": true, "has_secret": true, "disconnected_at": null, "disconnected_reason": null, "settings": {},
  "managed_in_dashboard": false, "created_by": "usr_owner", "created_at": "2026-01-01T00:00:00.000Z"}`
	slackIntegrationJSON = `{"uuid": "int_slack", "type": "slack", "name": "Slack", "region": null,
  "connected": true, "has_secret": true, "disconnected_at": null, "disconnected_reason": null,
  "settings": {"channel_name": "#ops", "team_name": "Acme"}, "managed_in_dashboard": true,
  "created_by": "usr_owner", "created_at": "2026-01-02T00:00:00.000Z"}`
	jsmIntegrationJSON = `{"uuid": "int_jsm", "type": "jsm", "name": "JSM", "region": null,
  "connected": true, "has_secret": true, "disconnected_at": null, "disconnected_reason": null,
  "settings": {"cloud_id": "cloud-1", "email": "ops@example.com", "atlassian_site": null, "responder_team_ids": ["team-1"]},
  "managed_in_dashboard": false, "created_by": null, "created_at": null}`
	pagerDutyIntegrationJSON = `{"uuid": "int_pd", "type": "pagerduty", "name": "PD", "region": "eu",
  "connected": false, "has_secret": true, "disconnected_at": "2026-11-01T00:00:00.000Z", "disconnected_reason": "invalid_token",
  "settings": {}, "managed_in_dashboard": false, "created_by": null, "created_at": null}`
)

func TestClient_ListIntegrations(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, fmt.Sprintf(`{"integrations": [%s, %s, %s, %s]}`,
		webhookIntegrationJSON, slackIntegrationJSON, jsmIntegrationJSON, pagerDutyIntegrationJSON), &rec)

	integrations, err := client.ListIntegrations(context.Background())
	require.NoError(t, err)
	require.Equal(t, http.MethodGet, rec.method)
	require.Equal(t, IntegrationsBasePath, rec.path)
	require.Len(t, integrations, 4)

	hook, slack, jsm, pd := integrations[0], integrations[1], integrations[2], integrations[3]
	require.Equal(t, IntegrationTypeWebhook, hook.Type)
	require.Nil(t, hook.Region)
	require.True(t, hook.HasSecret)
	require.False(t, hook.ManagedInDashboard)
	require.Equal(t, IntegrationSettings{}, hook.Settings)

	require.True(t, slack.ManagedInDashboard)
	require.Equal(t, "#ops", *slack.Settings.ChannelName)
	require.Equal(t, "Acme", *slack.Settings.TeamName)

	require.Equal(t, "cloud-1", *jsm.Settings.CloudID)
	require.Nil(t, jsm.Settings.AtlassianSite)
	require.Equal(t, []string{"team-1"}, jsm.Settings.ResponderTeamIDs)

	require.Equal(t, "eu", *pd.Region)
	require.False(t, pd.Connected)
	require.Equal(t, "invalid_token", *pd.DisconnectedReason)
}

func TestClient_GetIntegration(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, fmt.Sprintf(`{"integration": %s}`, slackIntegrationJSON), &rec)
	integration, err := client.GetIntegration(context.Background(), "int_slack")
	require.NoError(t, err)
	require.Equal(t, IntegrationsBasePath+"/int_slack", rec.path)
	require.Equal(t, IntegrationTypeSlack, integration.Type)

	notFound := ssoTestClient(t, http.StatusNotFound, `{"error": "not_found", "message": "Integration not found"}`, nil)
	_, err = notFound.GetIntegration(context.Background(), "int_gone")
	require.True(t, IsNotFound(err))
}

func TestClient_CreateIntegration(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusCreated, fmt.Sprintf(`{"message": "Integration created", "integration": %s}`, webhookIntegrationJSON), &rec)

	integration, err := client.CreateIntegration(context.Background(), CreateIntegrationRequest{
		Type: "Webhook", Name: "Ops webhook", Token: "https://hooks.example.com/x?sig=SECRET",
	})
	require.NoError(t, err)
	require.Equal(t, http.MethodPost, rec.method)
	require.Equal(t, IntegrationsBasePath, rec.path)
	require.Equal(t, map[string]any{"type": "webhook", "name": "Ops webhook", "token": "https://hooks.example.com/x?sig=SECRET"}, rec.body)
	require.Equal(t, "int_hook", integration.UUID)

	rec = recordedRequest{}
	_, err = client.CreateIntegration(context.Background(), CreateIntegrationRequest{
		Type: IntegrationTypeJSM, Name: "JSM", Token: "ATATT-1",
		Settings: &JSMSettings{CloudID: "c2", Email: "ops@example.com", ResponderTeamIDs: []string{"t1"}},
	})
	require.NoError(t, err)
	require.Equal(t, map[string]any{
		"type": "jsm", "name": "JSM", "token": "ATATT-1",
		"settings": map[string]any{"cloud_id": "c2", "email": "ops@example.com", "responder_team_ids": []any{"t1"}},
	}, rec.body)

	rec = recordedRequest{}
	_, err = client.CreateIntegration(context.Background(), CreateIntegrationRequest{
		Type: IntegrationTypePagerDuty, Name: "PD", Token: "routing-key", Region: strPtr("eu"),
	})
	require.NoError(t, err)
	require.Equal(t, "eu", rec.body["region"])
}

func TestCreateIntegrationRequest_Validate(t *testing.T) {
	jsm := &JSMSettings{CloudID: "c", Email: "e@example.com"}
	cases := []CreateIntegrationRequest{
		{Type: IntegrationTypeSlack, Name: "x", Token: "https://hooks.slack.com/x"},
		{Type: "sms", Name: "x", Token: "y"},
		{Type: IntegrationTypeWebhook, Token: "https://hooks.example.com/a"},
		{Type: IntegrationTypeWebhook, Name: "x"},
		{Type: IntegrationTypeWebhook, Name: string(make([]byte, 129)), Token: "t"},
		{Type: IntegrationTypeTelegram, Name: "x", Token: "not-a-chat-id"},
		{Type: IntegrationTypeJSM, Name: "x", Token: "t"},
		{Type: IntegrationTypeJSM, Name: "x", Token: "t", Settings: &JSMSettings{Email: "e@example.com"}},
		{Type: IntegrationTypeWebhook, Name: "x", Token: "t", Region: strPtr("eu")},
		{Type: IntegrationTypePagerDuty, Name: "x", Token: "t", Region: strPtr("us")},
		{Type: IntegrationTypeWebhook, Name: "x", Token: "t", Settings: jsm},
	}
	for _, req := range cases {
		require.Error(t, req.Validate(), "%+v", req)
	}
	require.NoError(t, CreateIntegrationRequest{Type: IntegrationTypeTelegram, Name: "x", Token: "-443595451"}.Validate())
	require.NoError(t, CreateIntegrationRequest{Type: IntegrationTypeJSM, Name: "x", Token: "t", Settings: jsm}.Validate())
}

func TestClient_UpdateIntegration(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, fmt.Sprintf(`{"message": "Integration updated", "integration": %s}`, webhookIntegrationJSON), &rec)
	name, token := "Renamed", "https://hooks.example.com/rotated"
	_, err := client.UpdateIntegration(context.Background(), "int_hook", UpdateIntegrationRequest{Name: &name, Token: &token})
	require.NoError(t, err)
	require.Equal(t, http.MethodPut, rec.method)
	require.Equal(t, IntegrationsBasePath+"/int_hook", rec.path)
	require.Equal(t, map[string]any{"name": "Renamed", "token": "https://hooks.example.com/rotated"}, rec.body)

	// Absent keys are not sent.
	raw, err := json.Marshal(UpdateIntegrationRequest{})
	require.NoError(t, err)
	require.JSONEq(t, `{}`, string(raw))
}

func TestUpdateIntegrationRequest_ValidateFor(t *testing.T) {
	name, token := "Slack #alerts", "https://hooks.slack.com/x"
	require.NoError(t, UpdateIntegrationRequest{Name: &name}.ValidateFor(IntegrationTypeSlack))
	require.Error(t, UpdateIntegrationRequest{Token: &token}.ValidateFor(IntegrationTypeSlack))
	require.NoError(t, UpdateIntegrationRequest{Token: &token}.ValidateFor(IntegrationTypeWebhook))
	require.Error(t, UpdateIntegrationRequest{Region: strPtr("eu")}.ValidateFor(IntegrationTypeWebhook))
	require.NoError(t, UpdateIntegrationRequest{Region: strPtr("eu")}.ValidateFor(IntegrationTypeOpsgenie))
	require.NoError(t, UpdateIntegrationRequest{Name: &name}.ValidateFor(IntegrationTypeJSM), "jsm settings optional on update")
}

func TestClient_DeleteIntegration(t *testing.T) {
	var rec recordedRequest
	client := ssoTestClient(t, http.StatusOK, `{"message": "Integration deleted"}`, &rec)
	require.NoError(t, client.DeleteIntegration(context.Background(), "int_hook"))
	require.Equal(t, http.MethodDelete, rec.method)
	require.Equal(t, IntegrationsBasePath+"/int_hook", rec.path)

	notFound := ssoTestClient(t, http.StatusNotFound, `{"error": "not_found", "message": "Integration not found"}`, nil)
	require.True(t, IsNotFound(notFound.DeleteIntegration(context.Background(), "int_gone")))
}
