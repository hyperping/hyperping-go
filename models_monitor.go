// Copyright (c) 2026 Develeap
// SPDX-License-Identifier: MIT

package hyperping

import (
	"encoding/json"
	"fmt"
)

// =============================================================================
// Monitor Models
// =============================================================================

// escalationPolicyShape is used internally to unmarshal escalation_policy from
// the read API, which returns an object {"uuid":"...","name":"..."} rather than
// a plain string.
type escalationPolicyShape struct {
	UUID string `json:"uuid"`
	Name string `json:"name,omitempty"`
}

// EscalationPolicyRef holds both the UUID and display name of an escalation policy.
// The Hyperping read API returns {"uuid":"...","name":"..."} for escalation_policy.
// Storing the name enables correct tier classification without extra API calls.
type EscalationPolicyRef struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// Monitor represents a Hyperping monitor.
// API: GET /v1/monitors, GET /v1/monitors/{uuid}
//
// The escalation_policy field is polymorphic: the read API returns an object
// {"uuid":"...","name":"..."}, while POST/PUT send a plain UUID string.
// UnmarshalJSON handles both shapes and normalises to EscalationPolicyRef.
type Monitor struct {
	GroupID         *int    `json:"group_id,omitempty"`
	SortOrder       *int    `json:"sort_order,omitempty"`
	ExternalID      *string `json:"external_id,omitempty"`
	VerifySSL       *bool   `json:"verify_ssl,omitempty"`
	DoubleCheck     *bool   `json:"double_check,omitempty"`
	RepeatEvery     *int    `json:"repeat_every,omitempty"`
	DefaultSeverity *string `json:"default_severity,omitempty"`
	ShowURL         *bool   `json:"show_url,omitempty"`
	Timeout         *int    `json:"timeout,omitempty"`

	ID                 int                  `json:"id"` // v1 numeric ID (used by status page renderer)
	UUID               string               `json:"uuid"`
	Name               string               `json:"name"`
	URL                string               `json:"url"`
	Protocol           string               `json:"protocol"`
	ProjectUUID        string               `json:"projectUuid,omitempty"`
	HTTPMethod         string               `json:"http_method"`
	Regions            []string             `json:"regions"`
	CheckFrequency     int                  `json:"check_frequency"`
	RequestHeaders     []RequestHeader      `json:"request_headers"`
	RequestBody        string               `json:"request_body,omitempty"`
	FollowRedirects    bool                 `json:"follow_redirects"`
	ExpectedStatusCode FlexibleString       `json:"expected_status_code"`
	RequiredKeyword    *string              `json:"required_keyword,omitempty"`
	Paused             bool                 `json:"paused"`
	Port               *int                 `json:"port,omitempty"`
	AlertsWait         int                  `json:"alerts_wait,omitempty"`
	EscalationPolicy   *EscalationPolicyRef `json:"-"` // populated by UnmarshalJSON
	DNSRecordType      *string              `json:"dns_record_type,omitempty"`
	DNSNameserver      *string              `json:"dns_nameserver,omitempty"`
	DNSExpectedAnswer  *string              `json:"dns_expected_answer,omitempty"`
	Status             string               `json:"status,omitempty"`
	SSLExpiration      *int                 `json:"ssl_expiration,omitempty"` // Whole days (rounded down) until the TLS certificate expires (read-only)
	// IPVersion is 4 or 6; an IPv6 monitor is checked over IPv6 only (http,
	// port and icmp). Pointer so an absent field (older API) stays nil.
	IPVersion *int `json:"ip_version,omitempty"`
	// TLS certificate and domain expiry alerting. Pointers so an absent field
	// (older API) maps to nil rather than a misleading zero value.
	SSLAlertDays      *int  `json:"ssl_alert_days,omitempty"`       // Days before cert expiry to send the first alert (-1 = never)
	SSLReminders      *bool `json:"ssl_reminders,omitempty"`        // Also remind at the standard steps below the threshold
	SSLNotifyOnChange *bool `json:"ssl_notify_on_change,omitempty"` // Notify when the served certificate changes
	DomainAlertDays   *int  `json:"domain_alert_days,omitempty"`    // Days before domain registration expiry to alert (-1 = never)
	DomainExpiration  *int  `json:"domain_expiration,omitempty"`    // Whole days until the domain registration expires (read-only, nullable)
	// Browser checks (protocol "browser") only. Script is the Playwright test
	// code: GET /v1/monitors/{uuid} returns it, the list does not (nil).
	// EnvVariables holds the names of the env variables, never their values.
	Script       *string              `json:"script,omitempty"`
	EnvVariables []BrowserEnvVariable `json:"env_variables,omitempty"`
}

// BrowserEnvVariable is an env variable of a browser check, read by its script
// as process.env.NAME. Values are stored encrypted and never returned: reads
// carry the name only. On update, an entry without a value keeps the value
// stored under that name.
type BrowserEnvVariable struct {
	Name  string  `json:"name"`
	Value *string `json:"value,omitempty"` //nolint:gosec // G117: sent to the API, never returned or logged
}

// String never prints the value.
func (v BrowserEnvVariable) String() string {
	if v.Value == nil {
		return fmt.Sprintf("BrowserEnvVariable{Name:%q}", v.Name)
	}
	return fmt.Sprintf("BrowserEnvVariable{Name:%q Value:[redacted]}", v.Name)
}

// monitorAlias is used to prevent infinite recursion in Monitor.UnmarshalJSON.
type monitorAlias Monitor

// monitorWire is the raw JSON shape for Monitor, with escalation_policy as a
// raw message so we can handle both the string and object forms.
type monitorWire struct {
	monitorAlias
	EscalationPolicy json.RawMessage `json:"escalation_policy,omitempty"`
}

// UnmarshalJSON implements json.Unmarshaler for Monitor.
// It handles the escalation_policy field being either a plain UUID string or an
// object {"uuid":"...","name":"..."} as returned by the Hyperping read API.
func (m *Monitor) UnmarshalJSON(data []byte) error {
	var wire monitorWire
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}

	*m = Monitor(wire.monitorAlias)

	if len(wire.EscalationPolicy) == 0 || string(wire.EscalationPolicy) == "null" {
		m.EscalationPolicy = nil
		return nil
	}

	// Try plain string first (e.g. "policy_uuid_here")
	var uuidStr string
	if err := json.Unmarshal(wire.EscalationPolicy, &uuidStr); err == nil {
		if uuidStr == "" {
			m.EscalationPolicy = nil
		} else {
			m.EscalationPolicy = &EscalationPolicyRef{UUID: uuidStr, Name: ""}
		}
		return nil
	}

	// Try object form {"uuid":"...","name":"..."}
	var obj escalationPolicyShape
	if err := json.Unmarshal(wire.EscalationPolicy, &obj); err == nil {
		if obj.UUID == "" {
			m.EscalationPolicy = nil
		} else {
			m.EscalationPolicy = &EscalationPolicyRef{UUID: obj.UUID, Name: obj.Name}
		}
		return nil
	}

	return fmt.Errorf("cannot unmarshal escalation_policy: %s", string(wire.EscalationPolicy))
}

// CreateMonitorRequest represents a request to create a monitor.
// API: POST /v1/monitors
type CreateMonitorRequest struct {
	GroupID         *int    `json:"group_id,omitempty"`
	SortOrder       *int    `json:"sort_order,omitempty"`
	ExternalID      *string `json:"external_id,omitempty"`
	VerifySSL       *bool   `json:"verify_ssl,omitempty"`
	DoubleCheck     *bool   `json:"double_check,omitempty"`
	RepeatEvery     *int    `json:"repeat_every,omitempty"`
	DefaultSeverity *string `json:"default_severity,omitempty"`
	ShowURL         *bool   `json:"show_url,omitempty"`
	Timeout         *int    `json:"timeout,omitempty"`
	Proxy           *string `json:"proxy,omitempty"`

	Name               string          `json:"name"`
	URL                string          `json:"url"`
	Protocol           string          `json:"protocol"`
	ProjectUUID        string          `json:"projectUuid,omitempty"`
	HTTPMethod         string          `json:"http_method,omitempty"`
	CheckFrequency     int             `json:"check_frequency,omitempty"`
	Regions            []string        `json:"regions,omitempty"`
	RequestHeaders     []RequestHeader `json:"request_headers,omitempty"`
	RequestBody        *string         `json:"request_body,omitempty"`
	FollowRedirects    *bool           `json:"follow_redirects,omitempty"`
	ExpectedStatusCode string          `json:"expected_status_code,omitempty"`
	RequiredKeyword    *string         `json:"required_keyword,omitempty"`
	Paused             bool            `json:"paused,omitempty"`
	Port               *int            `json:"port,omitempty"`
	AlertsWait         *int            `json:"alerts_wait,omitempty"`
	EscalationPolicy   *string         `json:"escalation_policy,omitempty"`
	DNSRecordType      *string         `json:"dns_record_type,omitempty"`
	DNSNameserver      *string         `json:"dns_nameserver,omitempty"`
	DNSExpectedAnswer  *string         `json:"dns_expected_answer,omitempty"`
	IPVersion          *int            `json:"ip_version,omitempty"`
	SSLAlertDays       *int            `json:"ssl_alert_days,omitempty"`
	SSLReminders       *bool           `json:"ssl_reminders,omitempty"`
	SSLNotifyOnChange  *bool           `json:"ssl_notify_on_change,omitempty"`
	DomainAlertDays    *int            `json:"domain_alert_days,omitempty"`
	// Browser checks only: Script is required when Protocol is "browser", and
	// every EnvVariables entry needs a value on creation.
	Script       *string              `json:"script,omitempty"`
	EnvVariables []BrowserEnvVariable `json:"env_variables,omitempty"`
}

// Validate checks input lengths on CreateMonitorRequest fields.
func (r CreateMonitorRequest) Validate() error {
	if err := validateStringLength("name", r.Name, maxNameLength); err != nil {
		return err
	}
	if err := validateStringLength("url", r.URL, maxURLLength); err != nil {
		return err
	}
	return validateBrowserFields(r.Script, r.EnvVariables)
}

// validateBrowserFields checks the script length and the env variables of a
// browser check (the API's limits).
func validateBrowserFields(script *string, variables []BrowserEnvVariable) error {
	if script != nil {
		if err := validateStringLength("script", *script, MaxBrowserCheckScriptLength); err != nil {
			return err
		}
	}
	if len(variables) > MaxBrowserCheckEnvVariables {
		return fmt.Errorf("a browser check takes at most %d env variables (got %d)", MaxBrowserCheckEnvVariables, len(variables))
	}
	seen := make(map[string]bool, len(variables))
	for _, v := range variables {
		if seen[v.Name] {
			return fmt.Errorf("env variable %q is listed twice", v.Name)
		}
		seen[v.Name] = true
		if v.Value != nil && len(*v.Value) > MaxBrowserCheckEnvValueBytes {
			return fmt.Errorf("env variable %q is too long: values are limited to %d bytes", v.Name, MaxBrowserCheckEnvValueBytes)
		}
	}
	return nil
}

// UpdateMonitorRequest represents a request to update a monitor.
// API: PUT /v1/monitors/{uuid}
type UpdateMonitorRequest struct {
	// Outer nil omits the field. An inner nil clears it.
	GroupID         **int    `json:"group_id,omitempty"`
	SortOrder       *int     `json:"sort_order,omitempty"`
	ExternalID      **string `json:"external_id,omitempty"`
	VerifySSL       *bool    `json:"verify_ssl,omitempty"`
	DoubleCheck     *bool    `json:"double_check,omitempty"`
	RepeatEvery     *int     `json:"repeat_every,omitempty"`
	DefaultSeverity *string  `json:"default_severity,omitempty"`
	ShowURL         *bool    `json:"show_url,omitempty"`
	Timeout         *int     `json:"timeout,omitempty"`
	Proxy           **string `json:"proxy,omitempty"`

	Name               *string          `json:"name,omitempty"`
	URL                *string          `json:"url,omitempty"`
	Protocol           *string          `json:"protocol,omitempty"`
	ProjectUUID        *string          `json:"projectUuid,omitempty"`
	HTTPMethod         *string          `json:"http_method,omitempty"`
	CheckFrequency     *int             `json:"check_frequency,omitempty"`
	Regions            *[]string        `json:"regions,omitempty"`
	RequestHeaders     *[]RequestHeader `json:"request_headers,omitempty"`
	RequestBody        *string          `json:"request_body,omitempty"`
	FollowRedirects    *bool            `json:"follow_redirects,omitempty"`
	ExpectedStatusCode *string          `json:"expected_status_code,omitempty"`
	RequiredKeyword    *string          `json:"required_keyword,omitempty"`
	Paused             *bool            `json:"paused,omitempty"`
	Port               *int             `json:"port,omitempty"`
	AlertsWait         *int             `json:"alerts_wait,omitempty"`
	EscalationPolicy   *string          `json:"escalation_policy,omitempty"`
	DNSRecordType      *string          `json:"dns_record_type,omitempty"`
	DNSNameserver      *string          `json:"dns_nameserver,omitempty"`
	DNSExpectedAnswer  *string          `json:"dns_expected_answer,omitempty"`
	IPVersion          *int             `json:"ip_version,omitempty"`
	SSLAlertDays       *int             `json:"ssl_alert_days,omitempty"`
	SSLReminders       *bool            `json:"ssl_reminders,omitempty"`
	SSLNotifyOnChange  *bool            `json:"ssl_notify_on_change,omitempty"`
	DomainAlertDays    *int             `json:"domain_alert_days,omitempty"`
	// Browser checks only. EnvVariables, when sent, is the complete set the
	// check has afterwards: names left out are deleted, and an entry without
	// a value keeps the value stored under its name.
	Script       *string               `json:"script,omitempty"`
	EnvVariables *[]BrowserEnvVariable `json:"env_variables,omitempty"`
}

// Validate checks the browser check fields of UpdateMonitorRequest.
func (r UpdateMonitorRequest) Validate() error {
	var variables []BrowserEnvVariable
	if r.EnvVariables != nil {
		variables = *r.EnvVariables
	}
	return validateBrowserFields(r.Script, variables)
}
