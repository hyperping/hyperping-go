// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"encoding/json"
	"fmt"
	"regexp"
)

// =============================================================================
// Escalation Policy Models (REST, /v2/escalation-policies)
// =============================================================================
//
// The MCP tools have their own, read-only EscalationPolicy type (mcp_models.go).
// EscalationPolicyV2 is the shape of the public REST API, which creates,
// changes and deletes policies with an API key. A policy read with
// GetEscalationPolicy and written back with UpdateRequest() changes nothing.

// Escalation target types.
const (
	EscalationTargetUser        = "user"        // a project member (uuid usr_…)
	EscalationTargetEveryone    = "everyone"    // every member of the project
	EscalationTargetSchedule    = "schedule"    // whoever is on call in a schedule (uuid sch_…)
	EscalationTargetIntegration = "integration" // a Slack, Teams, webhook… integration
	// EscalationTargetLegacy is a bare channel name older policies may hold
	// ("email", "slack"…). Read-only: accepted back as is, never created.
	EscalationTargetLegacy = "legacy"
)

// Escalation policy limits, the dashboard editor's.
const (
	MaxEscalationPolicySteps         = 8
	MaxEscalationTargetsPerStep      = 50
	MaxEscalationWaitBeforeMinutes   = 1000
	MaxEscalationGroupedAlertsWindow = 3600
)

var (
	// AllowedEscalationTargetTypes contains the target types a policy step takes.
	AllowedEscalationTargetTypes = []string{
		EscalationTargetUser, EscalationTargetEveryone, EscalationTargetSchedule,
		EscalationTargetIntegration, EscalationTargetLegacy,
	}

	// AllowedEscalationTargetMethods contains the fixed alert methods of a
	// user, everyone or schedule target. Without a method, a person is
	// alerted by the methods they picked themselves.
	AllowedEscalationTargetMethods = []string{"email", "sms", "phonecall"}

	// AllowedEscalationLegacyValues contains the values a legacy target holds.
	AllowedEscalationLegacyValues = []string{
		"email", "sms", "phonecall", "slack", "teams", "discord", "telegram",
		"pagerduty", "opsgenie", "jsm", "webhook", "googlechat",
	}

	userUUIDPattern     = regexp.MustCompile(`^usr_[A-Za-z0-9]+$`)
	scheduleUUIDPattern = regexp.MustCompile(`^sch_[A-Za-z0-9]+$`)
)

// QuietHours controls which alerts wait for project business hours.
type QuietHours struct {
	Enabled         bool     `json:"enabled"`
	MinSeverity     string   `json:"minSeverity"`
	Channels        []string `json:"channels"`
	ResendAtOpening bool     `json:"resendAtOpening"`
}

// EscalationTarget is who or what a step alerts.
//
//	{type: "user", uuid: "usr_…", method?: "email"|"sms"|"phonecall"}
//	{type: "everyone", method?}
//	{type: "schedule", uuid: "sch_…", method?}
//	{type: "integration", uuid: "…"}
//	{type: "legacy", value: "email"}
type EscalationTarget struct {
	Type   string  `json:"type"`
	UUID   *string `json:"uuid,omitempty"`
	Method *string `json:"method,omitempty"`
	Value  *string `json:"value,omitempty"`
}

// EscalationPolicyStep is one step of a policy: its targets are alerted
// WaitBefore minutes after the previous step.
//
// UUID identifies the step (alert history stays attached to it). On write, a
// uuid of this policy keeps that step; without one, the step at the same
// position keeps its uuid, and a new step gets a new one.
type EscalationPolicyStep struct {
	UUID       *string            `json:"uuid,omitempty"`
	WaitBefore int                `json:"wait_before"` // minutes, 0 to 1000
	Targets    []EscalationTarget `json:"targets"`
}

// EscalationPolicyV2 is an escalation policy of the public API.
// API: GET /v2/escalation-policies/{uuid}
type EscalationPolicyV2 struct {
	StopOnAcknowledge *bool                  `json:"stop_on_acknowledge,omitempty"`
	UUID              string                 `json:"uuid"` // e.g. "policy_abc123"
	Name              string                 `json:"name"`
	Steps             []EscalationPolicyStep `json:"steps"`
	// GroupedAlertsWindow groups the alerts of this window, in seconds, into
	// one notification (0 = off, at most 3600).
	GroupedAlertsWindow int `json:"grouped_alerts_window"`
	// MonitorCount is the number of monitors, healthchecks and agents linked
	// to the policy (read-only).
	MonitorCount int     `json:"monitor_count"`
	CreatedAt    *string `json:"created_at"`
	// QuietHours is only returned on projects with business hours enabled,
	// as the API sends it.
	QuietHours json.RawMessage `json:"quiet_hours,omitempty"`
}

// UpdateRequest returns the body that writes the policy back as it is: a
// policy read with GetEscalationPolicy and sent with this request is
// unchanged. Quiet hours are left out (absent = untouched).
func (p EscalationPolicyV2) UpdateRequest() UpdateEscalationPolicyRequest {
	name := p.Name
	steps := make([]EscalationPolicyStep, len(p.Steps))
	copy(steps, p.Steps)
	window := p.GroupedAlertsWindow
	return UpdateEscalationPolicyRequest{Name: &name, Steps: &steps, GroupedAlertsWindow: &window, StopOnAcknowledge: p.StopOnAcknowledge}
}

// CreateEscalationPolicyRequest creates an escalation policy.
// API: POST /v2/escalation-policies
type CreateEscalationPolicyRequest struct {
	StopOnAcknowledge *bool                  `json:"stop_on_acknowledge,omitempty"`
	Name              string                 `json:"name"`
	Steps             []EscalationPolicyStep `json:"steps"`
	// GroupedAlertsWindow in seconds (0 = off). Left out, the policy has none.
	GroupedAlertsWindow *int `json:"grouped_alerts_window,omitempty"`
	// QuietHours, as the API takes it, on projects with business hours.
	QuietHours json.RawMessage `json:"quiet_hours,omitempty"`
}

// Validate checks CreateEscalationPolicyRequest against the API's limits.
func (r CreateEscalationPolicyRequest) Validate() error {
	if err := validateEscalationPolicyName(r.Name); err != nil {
		return err
	}
	if err := validateEscalationPolicySteps(r.Steps); err != nil {
		return err
	}
	return validateGroupedAlertsWindow(r.GroupedAlertsWindow)
}

// UpdateEscalationPolicyRequest changes an escalation policy. What is left
// out stays as it is; Steps, when sent, replaces every step.
// API: PUT /v2/escalation-policies/{uuid}
type UpdateEscalationPolicyRequest struct {
	StopOnAcknowledge   *bool                   `json:"stop_on_acknowledge,omitempty"`
	Name                *string                 `json:"name,omitempty"`
	Steps               *[]EscalationPolicyStep `json:"steps,omitempty"`
	GroupedAlertsWindow *int                    `json:"grouped_alerts_window,omitempty"`
	QuietHours          json.RawMessage         `json:"quiet_hours,omitempty"`
}

// Validate checks UpdateEscalationPolicyRequest against the API's limits.
// A policy that already holds more steps than the editor allows keeps them,
// so the step count is left to the API here.
func (r UpdateEscalationPolicyRequest) Validate() error {
	if r.Name != nil {
		if err := validateEscalationPolicyName(*r.Name); err != nil {
			return err
		}
	}
	if r.Steps != nil {
		if len(*r.Steps) == 0 {
			return fmt.Errorf("steps must not be empty")
		}
		if err := validateEscalationSteps(*r.Steps); err != nil {
			return err
		}
	}
	return validateGroupedAlertsWindow(r.GroupedAlertsWindow)
}

func validateEscalationPolicyName(name string) error {
	if name == "" {
		return fmt.Errorf("name is required")
	}
	return validateStringLength("name", name, maxNameLength)
}

func validateGroupedAlertsWindow(window *int) error {
	if window != nil && (*window < 0 || *window > MaxEscalationGroupedAlertsWindow) {
		return fmt.Errorf("grouped_alerts_window must be between 0 and %d seconds (got %d)", MaxEscalationGroupedAlertsWindow, *window)
	}
	return nil
}

func validateEscalationPolicySteps(steps []EscalationPolicyStep) error {
	if len(steps) == 0 {
		return fmt.Errorf("steps must not be empty")
	}
	if len(steps) > MaxEscalationPolicySteps {
		return fmt.Errorf("a policy holds up to %d steps (got %d)", MaxEscalationPolicySteps, len(steps))
	}
	return validateEscalationSteps(steps)
}

func validateEscalationSteps(steps []EscalationPolicyStep) error {
	for i, step := range steps {
		if step.WaitBefore < 0 || step.WaitBefore > MaxEscalationWaitBeforeMinutes {
			return fmt.Errorf("steps[%d].wait_before must be between 0 and %d minutes (got %d)", i, MaxEscalationWaitBeforeMinutes, step.WaitBefore)
		}
		if len(step.Targets) == 0 {
			return fmt.Errorf("steps[%d].targets must not be empty", i)
		}
		if len(step.Targets) > MaxEscalationTargetsPerStep {
			return fmt.Errorf("steps[%d] holds up to %d targets (got %d)", i, MaxEscalationTargetsPerStep, len(step.Targets))
		}
		for j, target := range step.Targets {
			if err := target.Validate(); err != nil {
				return fmt.Errorf("steps[%d].targets[%d]: %w", i, j, err)
			}
		}
	}
	return nil
}

// Validate checks the shape of a target (which uuid and method it takes).
// Whether the uuid names a member, schedule or integration of the project is
// checked by the API.
func (t EscalationTarget) Validate() error {
	if t.Method != nil && !containsString(AllowedEscalationTargetMethods, *t.Method) {
		return fmt.Errorf("method must be one of %v (got %q)", AllowedEscalationTargetMethods, *t.Method)
	}
	uuid := ""
	if t.UUID != nil {
		uuid = *t.UUID
	}
	switch t.Type {
	case EscalationTargetUser:
		if !userUUIDPattern.MatchString(uuid) || uuid == "usr_everyone" {
			return fmt.Errorf("a user target needs a user uuid (usr_…)")
		}
	case EscalationTargetEveryone:
		if t.UUID != nil {
			return fmt.Errorf("an everyone target takes no uuid")
		}
	case EscalationTargetSchedule:
		if !scheduleUUIDPattern.MatchString(uuid) {
			return fmt.Errorf("a schedule target needs an on-call schedule uuid (sch_…)")
		}
	case EscalationTargetIntegration:
		if uuid == "" {
			return fmt.Errorf("an integration target needs an integration uuid")
		}
		if t.Method != nil {
			return fmt.Errorf("method does not apply to an integration")
		}
	case EscalationTargetLegacy:
		if t.Value == nil || !containsString(AllowedEscalationLegacyValues, *t.Value) {
			return fmt.Errorf("a legacy target needs one of %v as value", AllowedEscalationLegacyValues)
		}
	default:
		return fmt.Errorf("type must be one of %v (got %q)", AllowedEscalationTargetTypes, t.Type)
	}
	if t.Type != EscalationTargetLegacy && t.Value != nil {
		return fmt.Errorf("value only applies to a legacy target")
	}
	return nil
}

func containsString(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
