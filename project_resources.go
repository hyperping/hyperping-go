// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"net/http"
)

// ListComponents calls GET /v2/components.
func (c *Client) ListComponents(ctx context.Context) ([]Component, error) {
	var result []Component
	if err := c.doRequest(ctx, http.MethodGet, "/v2/components", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateComponent calls POST /v2/components.
func (c *Client) CreateComponent(ctx context.Context, req ComponentRequest) (*Component, error) {
	var result Component
	if err := c.doRequest(ctx, http.MethodPost, "/v2/components", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetComponent calls GET /v2/components/{uuid}.
func (c *Client) GetComponent(ctx context.Context, uuid string) (*Component, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result Component
	if err := c.doRequest(ctx, http.MethodGet, "/v2/components/"+uuid, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateComponent calls PUT /v2/components/{uuid}.
func (c *Client) UpdateComponent(ctx context.Context, uuid string, req ComponentRequest) (*Component, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result Component
	if err := c.doRequest(ctx, http.MethodPut, "/v2/components/"+uuid, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteComponent calls DELETE /v2/components/{uuid}.
func (c *Client) DeleteComponent(ctx context.Context, uuid string) error {
	if err := ValidateResourceID(uuid); err != nil {
		return err
	}
	return c.doRequest(ctx, http.MethodDelete, "/v2/components/"+uuid, nil, nil)
}

// GetServerTags calls GET /v2/servers/{uuid}/tags.
func (c *Client) GetServerTags(ctx context.Context, uuid string) (*ServerTags, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result ServerTags
	if err := c.doRequest(ctx, http.MethodGet, "/v2/servers/"+uuid+"/tags", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateServerTags calls PUT /v2/servers/{uuid}/tags.
func (c *Client) UpdateServerTags(ctx context.Context, uuid string, req ServerTags) (*ServerTags, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result ServerTags
	if err := c.doRequest(ctx, http.MethodPut, "/v2/servers/"+uuid+"/tags", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListServerMetricRules calls GET /v2/servers/{uuid}/metric-rules.
func (c *Client) ListServerMetricRules(ctx context.Context, uuid string) (*ServerMetricRules, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result ServerMetricRules
	if err := c.doRequest(ctx, http.MethodGet, "/v2/servers/"+uuid+"/metric-rules", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateServerMetricRule calls POST /v2/servers/{uuid}/metric-rules.
func (c *Client) CreateServerMetricRule(ctx context.Context, uuid string, req ServerMetricRuleRequest) (*ServerMetricRuleResponse, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result ServerMetricRuleResponse
	if err := c.doRequest(ctx, http.MethodPost, "/v2/servers/"+uuid+"/metric-rules", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateServerMetricRule calls PATCH /v2/servers/{uuid}/metric-rules/{ruleUuid}.
func (c *Client) UpdateServerMetricRule(ctx context.Context, uuid string, ruleUuid string, req ServerMetricRuleRequest) (*ServerMetricRuleResponse, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	if err := ValidateResourceID(ruleUuid); err != nil {
		return nil, err
	}
	var result ServerMetricRuleResponse
	if err := c.doRequest(ctx, http.MethodPatch, "/v2/servers/"+uuid+"/metric-rules/"+ruleUuid, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteServerMetricRule calls DELETE /v2/servers/{uuid}/metric-rules/{ruleUuid}.
func (c *Client) DeleteServerMetricRule(ctx context.Context, uuid string, ruleUuid string) error {
	if err := ValidateResourceID(uuid); err != nil {
		return err
	}
	if err := ValidateResourceID(ruleUuid); err != nil {
		return err
	}
	return c.doRequest(ctx, http.MethodDelete, "/v2/servers/"+uuid+"/metric-rules/"+ruleUuid, nil, nil)
}

// ListInstallTokens calls GET /v2/server-install-tokens.
func (c *Client) ListInstallTokens(ctx context.Context) (*InstallTokenList, error) {
	var result InstallTokenList
	if err := c.doRequest(ctx, http.MethodGet, "/v2/server-install-tokens", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateInstallToken calls POST /v2/server-install-tokens.
func (c *Client) CreateInstallToken(ctx context.Context, req InstallTokenRequest) (*InstallToken, error) {
	var result InstallToken
	if err := c.doRequest(ctx, http.MethodPost, "/v2/server-install-tokens", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RevokeInstallToken calls DELETE /v2/server-install-tokens/{tokenHash}.
func (c *Client) RevokeInstallToken(ctx context.Context, tokenHash string) error {
	if err := ValidateResourceID(tokenHash); err != nil {
		return err
	}
	return c.doRequest(ctx, http.MethodDelete, "/v2/server-install-tokens/"+tokenHash, nil, nil)
}

// ListLogSources calls GET /v2/logs/sources.
func (c *Client) ListLogSources(ctx context.Context) (*LogSourceList, error) {
	var result LogSourceList
	if err := c.doRequest(ctx, http.MethodGet, "/v2/logs/sources", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateLogSource calls POST /v2/logs/sources.
func (c *Client) CreateLogSource(ctx context.Context, req LogSourceRequest) (*LogSourceResponse, error) {
	var result LogSourceResponse
	if err := c.doRequest(ctx, http.MethodPost, "/v2/logs/sources", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateLogSource calls PATCH /v2/logs/sources/{uuid}.
func (c *Client) UpdateLogSource(ctx context.Context, uuid string, req LogSourceRequest) (*LogSourceResponse, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result LogSourceResponse
	if err := c.doRequest(ctx, http.MethodPatch, "/v2/logs/sources/"+uuid, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RevokeLogSource calls DELETE /v2/logs/sources/{uuid}.
func (c *Client) RevokeLogSource(ctx context.Context, uuid string) error {
	if err := ValidateResourceID(uuid); err != nil {
		return err
	}
	return c.doRequest(ctx, http.MethodDelete, "/v2/logs/sources/"+uuid, nil, nil)
}

// ListLogRules calls GET /v2/logs/rules.
func (c *Client) ListLogRules(ctx context.Context) (*LogRuleList, error) {
	var result LogRuleList
	if err := c.doRequest(ctx, http.MethodGet, "/v2/logs/rules", nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateLogRule calls POST /v2/logs/rules.
func (c *Client) CreateLogRule(ctx context.Context, req LogRuleRequest) (*LogRuleResponse, error) {
	var result LogRuleResponse
	if err := c.doRequest(ctx, http.MethodPost, "/v2/logs/rules", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetLogRule calls GET /v2/logs/rules/{uuid}.
func (c *Client) GetLogRule(ctx context.Context, uuid string) (*LogRuleResponse, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result LogRuleResponse
	if err := c.doRequest(ctx, http.MethodGet, "/v2/logs/rules/"+uuid, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateLogRule calls PATCH /v2/logs/rules/{uuid}.
func (c *Client) UpdateLogRule(ctx context.Context, uuid string, req LogRuleRequest) (*LogRuleResponse, error) {
	if err := ValidateResourceID(uuid); err != nil {
		return nil, err
	}
	var result LogRuleResponse
	if err := c.doRequest(ctx, http.MethodPatch, "/v2/logs/rules/"+uuid, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteLogRule calls DELETE /v2/logs/rules/{uuid}.
func (c *Client) DeleteLogRule(ctx context.Context, uuid string) error {
	if err := ValidateResourceID(uuid); err != nil {
		return err
	}
	return c.doRequest(ctx, http.MethodDelete, "/v2/logs/rules/"+uuid, nil, nil)
}
