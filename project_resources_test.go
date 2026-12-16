// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProjectManagementRoutes(t *testing.T) {
	ctx := context.Background()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v2/components":
			_, _ = w.Write([]byte(`[]`))
		case "POST /v2/components":
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/components/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		case "PUT /v2/components/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		case "DELETE /v2/components/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/servers/test_uuid/tags":
			_, _ = w.Write([]byte(`{}`))
		case "PUT /v2/servers/test_uuid/tags":
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/servers/test_uuid/metric-rules":
			_, _ = w.Write([]byte(`{"available":true,"data":[]}`))
		case "POST /v2/servers/test_uuid/metric-rules":
			_, _ = w.Write([]byte(`{}`))
		case "PATCH /v2/servers/test_uuid/metric-rules/test_ruleUuid":
			_, _ = w.Write([]byte(`{}`))
		case "DELETE /v2/servers/test_uuid/metric-rules/test_ruleUuid":
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/server-install-tokens":
			_, _ = w.Write([]byte(`{"tokens":[]}`))
		case "POST /v2/server-install-tokens":
			_, _ = w.Write([]byte(`{}`))
		case "DELETE /v2/server-install-tokens/test_tokenHash":
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/logs/sources":
			_, _ = w.Write([]byte(`{"sources":[]}`))
		case "POST /v2/logs/sources":
			_, _ = w.Write([]byte(`{}`))
		case "PATCH /v2/logs/sources/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		case "DELETE /v2/logs/sources/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/logs/rules":
			_, _ = w.Write([]byte(`{"rules":[]}`))
		case "POST /v2/logs/rules":
			_, _ = w.Write([]byte(`{}`))
		case "GET /v2/logs/rules/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		case "PATCH /v2/logs/rules/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		case "DELETE /v2/logs/rules/test_uuid":
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
		}
		calls.Add(1)
	}))
	defer srv.Close()
	c := NewClient("test", WithBaseURL(srv.URL), WithMaxRetries(0))
	var err error
	_, err = c.ListComponents(ctx)
	require.NoError(t, err)
	_, err = c.CreateComponent(ctx, ComponentRequest{})
	require.NoError(t, err)
	_, err = c.GetComponent(ctx, "test_uuid")
	require.NoError(t, err)
	_, err = c.UpdateComponent(ctx, "test_uuid", ComponentRequest{})
	require.NoError(t, err)
	err = c.DeleteComponent(ctx, "test_uuid")
	require.NoError(t, err)
	_, err = c.GetServerTags(ctx, "test_uuid")
	require.NoError(t, err)
	_, err = c.UpdateServerTags(ctx, "test_uuid", ServerTags{})
	require.NoError(t, err)
	_, err = c.ListServerMetricRules(ctx, "test_uuid")
	require.NoError(t, err)
	_, err = c.CreateServerMetricRule(ctx, "test_uuid", ServerMetricRuleRequest{})
	require.NoError(t, err)
	_, err = c.UpdateServerMetricRule(ctx, "test_uuid", "test_ruleUuid", ServerMetricRuleRequest{})
	require.NoError(t, err)
	err = c.DeleteServerMetricRule(ctx, "test_uuid", "test_ruleUuid")
	require.NoError(t, err)
	_, err = c.ListInstallTokens(ctx)
	require.NoError(t, err)
	_, err = c.CreateInstallToken(ctx, InstallTokenRequest{})
	require.NoError(t, err)
	err = c.RevokeInstallToken(ctx, "test_tokenHash")
	require.NoError(t, err)
	_, err = c.ListLogSources(ctx)
	require.NoError(t, err)
	_, err = c.CreateLogSource(ctx, LogSourceRequest{})
	require.NoError(t, err)
	_, err = c.UpdateLogSource(ctx, "test_uuid", LogSourceRequest{})
	require.NoError(t, err)
	err = c.RevokeLogSource(ctx, "test_uuid")
	require.NoError(t, err)
	_, err = c.ListLogRules(ctx)
	require.NoError(t, err)
	_, err = c.CreateLogRule(ctx, LogRuleRequest{})
	require.NoError(t, err)
	_, err = c.GetLogRule(ctx, "test_uuid")
	require.NoError(t, err)
	_, err = c.UpdateLogRule(ctx, "test_uuid", LogRuleRequest{})
	require.NoError(t, err)
	err = c.DeleteLogRule(ctx, "test_uuid")
	require.NoError(t, err)
	require.Equal(t, int32(23), calls.Load())
	_, err = c.GetComponent(ctx, "../another")
	require.Error(t, err)
	require.Error(t, c.DeleteServerMetricRule(ctx, "agt_42", "other/rule"))
	require.Equal(t, int32(23), calls.Load())
}
