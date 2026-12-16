// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"encoding/json"
)

// Project-scoped requests contain the complete desired settings. Null
// policy and source IDs clear a link. The server derives the project from
// the key and never returns previously issued secrets on reads.
type Component struct {
	UUID        string `json:"uuid"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ComponentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ServerTags struct {
	Tags map[string]string `json:"tags"`
}

type ServerMetricRule struct {
	UUID      string  `json:"uuid"`
	Name      string  `json:"name"`
	Metric    string  `json:"metric"`
	Threshold float64 `json:"threshold"`
	Duration  int     `json:"durationSeconds"`
	Enabled   bool    `json:"enabled"`
	Policy    *string `json:"policyUuid"`
}

type ServerMetricRuleRequest struct {
	Name      string  `json:"name"`
	Metric    string  `json:"metric"`
	Threshold float64 `json:"threshold"`
	Duration  int     `json:"durationSeconds"`
	Enabled   bool    `json:"enabled"`
	Policy    *string `json:"policyUuid"`
}

type ServerMetricRules struct {
	Available bool               `json:"available"`
	Data      []ServerMetricRule `json:"data"`
}

type ServerMetricRuleResponse struct {
	Data ServerMetricRule `json:"data"`
}

type InstallTokenRequest struct {
	Name        string  `json:"name"`
	DisplayName *string `json:"default_display_name"`
	Group       *string `json:"default_group_name"`
	Policy      *string `json:"default_policy_uuid"`
}

// InstallToken returns a secret once, on creation. Do not log the response.
type InstallToken struct {
	Hash        string  `json:"token_hash"`
	Token       string  `json:"install_token,omitempty"`
	Name        string  `json:"name"`
	DisplayName *string `json:"default_display_name"`
	Group       *string `json:"default_group_name"`
	Policy      *string `json:"default_policy_uuid"`
}

type InstallTokenList struct {
	Tokens []InstallToken `json:"tokens"`
}

type LogRule struct {
	UUID       string          `json:"uuid"`
	Name       string          `json:"name"`
	Kind       string          `json:"kind"`
	Query      string          `json:"query"`
	Source     *string         `json:"source_uuid"`
	GroupBy    string          `json:"group_by"`
	Comparator string          `json:"comparator"`
	Threshold  float64         `json:"threshold"`
	Window     int             `json:"window_seconds"`
	Enabled    bool            `json:"enabled"`
	Policy     *string         `json:"escalation_policy_uuid"`
	Severity   *string         `json:"severity"`
	Spec       json.RawMessage `json:"spec,omitempty"`
	NoData     string          `json:"no_data,omitempty"`
}

type LogRuleRequest struct {
	Name       string          `json:"name"`
	Kind       string          `json:"kind"`
	Query      string          `json:"query"`
	Source     *string         `json:"source_uuid"`
	GroupBy    string          `json:"group_by"`
	Comparator string          `json:"comparator"`
	Threshold  float64         `json:"threshold"`
	Window     int             `json:"window_seconds"`
	Enabled    bool            `json:"enabled"`
	Policy     *string         `json:"escalation_policy_uuid"`
	Severity   *string         `json:"severity"`
	Spec       json.RawMessage `json:"spec,omitempty"`
	NoData     string          `json:"no_data,omitempty"`
}

type LogRuleResponse struct {
	Rule LogRule `json:"rule"`
}

type LogRuleList struct {
	Rules []LogRule `json:"rules"`
}

type LogSource struct {
	UUID        string           `json:"uuid"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Kind        string           `json:"kind"`
	Platform    string           `json:"platform"`
	Retention   int              `json:"retention_days"`
	Rate        *SourceRateLimit `json:"rate_limit"`
	Revoked     bool             `json:"revoked"`
}

type SourceRateLimit struct {
	RPS   int `json:"rps"`
	Bytes int `json:"bytes_per_s"`
}

type LogSourceRequest struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Kind        string           `json:"kind"`
	Platform    string           `json:"platform"`
	Retention   int              `json:"retention_days"`
	Rate        *SourceRateLimit `json:"rate_limit"`
}

// LogSourceResponse returns a secret once, on creation. Do not log the response.
type LogSourceResponse struct {
	Source LogSource `json:"source"`
	Token  string    `json:"token,omitempty"`
}

type LogSourceList struct {
	Sources []LogSource `json:"sources"`
}
