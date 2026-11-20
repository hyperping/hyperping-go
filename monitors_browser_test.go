// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// A browser check as GET /v1/monitors/{uuid} returns it (server/public/monitors.js
// domainToMonitor): HTTP fields null, env variable names without values, the script.
const browserMonitorJSON = `{
  "id": 7, "name": "Checkout", "url": "", "uuid": "mon_browser", "external_id": null, "protocol": "browser",
  "projectUuid": "proj_1", "paused": false, "port": null, "http_method": null,
  "dns_record_type": null, "dns_nameserver": null, "dns_expected_answer": null,
  "regions": ["frankfurt", "sanfrancisco"], "check_frequency": 600, "follow_redirects": true,
  "ip_version": 4, "verify_ssl": false, "expected_status_code": null, "request_body": null,
  "request_headers": null, "status": "up", "ssl_expiration": null, "ssl_alert_days": -1,
  "ssl_reminders": true, "ssl_notify_on_change": false, "domain_alert_days": -1, "domain_expiration": null,
  "alerts_wait": 0, "group_id": null, "sort_order": 0, "show_url": false, "required_keyword": "",
  "escalation_policy": null,
  "env_variables": [{"name": "LOGIN"}, {"name": "PASSWORD"}],
  "script": "import { test } from '@playwright/test';\ntest('checkout', async ({ page }) => {});\n"
}`

func TestMonitor_BrowserCheckFields(t *testing.T) {
	var monitor Monitor
	require.NoError(t, json.Unmarshal([]byte(browserMonitorJSON), &monitor))
	require.Equal(t, "browser", monitor.Protocol)
	require.Equal(t, "import { test } from '@playwright/test';\ntest('checkout', async ({ page }) => {});\n", *monitor.Script)
	require.Equal(t, []BrowserEnvVariable{{Name: "LOGIN"}, {Name: "PASSWORD"}}, monitor.EnvVariables)
	require.Equal(t, 600, monitor.CheckFrequency)
	require.Equal(t, "", string(monitor.ExpectedStatusCode))
	require.Nil(t, monitor.Port)

	// The list endpoint carries no script; an HTTP monitor neither.
	var listed Monitor
	require.NoError(t, json.Unmarshal([]byte(`{"uuid": "mon_1", "protocol": "http"}`), &listed))
	require.Nil(t, listed.Script)
	require.Nil(t, listed.EnvVariables)
}

func TestClient_CreateMonitor_BrowserCheck(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusCreated, browserMonitorJSON, &rec)

	script := "test('x', async () => {});"
	secret := "s3cret"
	_, err := client.CreateMonitor(context.Background(), CreateMonitorRequest{
		Name: "Checkout", Protocol: "browser", CheckFrequency: 600,
		Regions:      []string{"frankfurt"},
		Script:       &script,
		EnvVariables: []BrowserEnvVariable{{Name: "PASSWORD", Value: &secret}},
	})
	require.NoError(t, err)
	var sent map[string]any
	require.NoError(t, json.Unmarshal(rec.body, &sent))
	require.Equal(t, script, sent["script"])
	require.Equal(t, []any{map[string]any{"name": "PASSWORD", "value": "s3cret"}}, sent["env_variables"])
	require.Equal(t, "", sent["url"])
}

func TestClient_UpdateMonitor_BrowserEnvVariables(t *testing.T) {
	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, browserMonitorJSON, &rec)

	// The complete set: LOGIN keeps its stored value, PASSWORD gets a new one.
	secret := "new"
	set := []BrowserEnvVariable{{Name: "LOGIN"}, {Name: "PASSWORD", Value: &secret}}
	_, err := client.UpdateMonitor(context.Background(), "mon_browser", UpdateMonitorRequest{EnvVariables: &set})
	require.NoError(t, err)
	require.JSONEq(t, `{"env_variables": [{"name": "LOGIN"}, {"name": "PASSWORD", "value": "new"}]}`, string(rec.body))

	// An empty set deletes every variable.
	empty := []BrowserEnvVariable{}
	_, err = client.UpdateMonitor(context.Background(), "mon_browser", UpdateMonitorRequest{EnvVariables: &empty})
	require.NoError(t, err)
	require.JSONEq(t, `{"env_variables": []}`, string(rec.body))

	// Left out: untouched.
	name := "Renamed"
	_, err = client.UpdateMonitor(context.Background(), "mon_browser", UpdateMonitorRequest{Name: &name})
	require.NoError(t, err)
	require.JSONEq(t, `{"name": "Renamed"}`, string(rec.body))
}

func TestBrowserFields_Validate(t *testing.T) {
	long := strings.Repeat("a", MaxBrowserCheckScriptLength+1)
	require.Error(t, CreateMonitorRequest{Name: "x", Protocol: "browser", Script: &long}.Validate())
	ok := strings.Repeat("a", MaxBrowserCheckScriptLength)
	require.NoError(t, CreateMonitorRequest{Name: "x", Protocol: "browser", Script: &ok}.Validate())

	twice := []BrowserEnvVariable{{Name: "A"}, {Name: "A"}}
	require.Error(t, UpdateMonitorRequest{EnvVariables: &twice}.Validate())

	tooMany := make([]BrowserEnvVariable, MaxBrowserCheckEnvVariables+1)
	for i := range tooMany {
		tooMany[i] = BrowserEnvVariable{Name: fmt.Sprintf("V%d", i)}
	}
	require.Error(t, CreateMonitorRequest{Name: "x", EnvVariables: tooMany}.Validate())

	big := strings.Repeat("é", MaxBrowserCheckEnvValueBytes/2+1) // over 4096 bytes
	require.Error(t, CreateMonitorRequest{Name: "x", EnvVariables: []BrowserEnvVariable{{Name: "A", Value: &big}}}.Validate())

	var rec rawRequest
	client := rawTestClient(t, http.StatusOK, browserMonitorJSON, &rec)
	_, err := client.UpdateMonitor(context.Background(), "mon_browser", UpdateMonitorRequest{EnvVariables: &twice})
	require.Error(t, err)
	require.Empty(t, rec.method, "no request is sent")
}

func TestBrowserEnvVariable_StringRedactsTheValue(t *testing.T) {
	secret := "s3cret"
	require.NotContains(t, BrowserEnvVariable{Name: "PASSWORD", Value: &secret}.String(), "s3cret")
	require.Contains(t, BrowserEnvVariable{Name: "PASSWORD", Value: &secret}.String(), "PASSWORD")
	require.Equal(t, `BrowserEnvVariable{Name:"LOGIN"}`, BrowserEnvVariable{Name: "LOGIN"}.String())
}

func TestAllowedBrowserCheckValues(t *testing.T) {
	require.Contains(t, AllowedProtocols, "browser")
	require.Equal(t, []int{300, 600, 900, 1800, 3600, 21600, 43200, 86400}, AllowedBrowserCheckFrequencies)
	require.Equal(t, []string{"frankfurt", "sanfrancisco"}, AllowedBrowserCheckRegions)
	require.Contains(t, AllowedBrowserCheckFrequencies, DefaultBrowserCheckFrequency)
}
