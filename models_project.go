// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// =============================================================================
// Project Settings Models (REST, /v2/project)
// =============================================================================
//
// The settings of the API key's project that the dashboard's Project
// settings page writes: name, description, incident prefix, alert
// grouping, monitor defaults and, on projects with project hours enabled,
// timezone, business hours and default incident severity. Billing, plan,
// members and tokens are not part of it.

// Project settings limits.
const (
	MaxProjectNameLength              = 255
	MaxProjectDescriptionLength       = 280
	MaxProjectGroupedAlertsWindowSecs = 3600
	MaxBusinessHoursRangesPerDay      = 4
)

var (
	// AllowedProjectDefaultFrequencies contains the check frequencies a
	// project's monitor defaults take (seconds).
	AllowedProjectDefaultFrequencies = []int{10, 20, 30, 60, 120, 180, 300, 600, 1800, 21600, 43200, 86400}

	// AllowedProjectDefaultRegions contains the regions a project's monitor
	// defaults take.
	AllowedProjectDefaultRegions = []string{
		"sanfrancisco", "california", "virginia", "nyc", "toronto",
		"london", "paris", "frankfurt", "amsterdam", "amsterdamv6",
		"seoul", "mumbai", "bangalore", "singapore", "tokyo",
		"sydney", "saopaulo", "bahrain", "dubai", "capetown",
	}

	// AllowedDefaultIncidentSeverities contains the default severities of
	// the incidents monitors open.
	AllowedDefaultIncidentSeverities = []string{"critical", "major", "minor"}

	// BusinessHoursDays lists the days of ProjectBusinessHours, in order.
	BusinessHoursDays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

	// IncidentPrefixPattern is the incident prefix as Hyperping stores it:
	// 2 to 10 upper-case letters or digits, starting with a letter. The API
	// upper-cases what it is sent.
	IncidentPrefixPattern = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,9}$`)

	// BusinessHoursTimePattern is a time of day, HH:mm from 00:00 to 23:59.
	BusinessHoursTimePattern = regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`)
)

// ProjectSettings are the settings of the API key's project.
type ProjectSettings struct {
	UUID           string  `json:"uuid"`
	Name           string  `json:"name"`
	Description    *string `json:"description"`
	IncidentPrefix *string `json:"incident_prefix"`
	// GroupedAlertsWindow groups the alerts of this many seconds into one
	// notification (0 = off).
	GroupedAlertsWindow int                     `json:"grouped_alerts_window"`
	MonitorDefaults     *ProjectMonitorDefaults `json:"monitor_defaults"`
	// Timezone is an IANA zone name.
	Timezone                *string               `json:"timezone"`
	BusinessHours           *ProjectBusinessHours `json:"business_hours"`
	DefaultIncidentSeverity *string               `json:"default_incident_severity"`
	CreatedAt               *string               `json:"created_at"`
}

// ProjectMonitorDefaults are the values the dashboard pre-fills on a new
// monitor. A nil field has no default.
type ProjectMonitorDefaults struct {
	EscalationPolicy *string  `json:"escalation_policy"`
	Regions          []string `json:"regions"`
	Frequency        *int     `json:"frequency"`
}

// Validate checks the defaults before they are sent.
func (d ProjectMonitorDefaults) Validate() error {
	if d.EscalationPolicy == nil && d.Regions == nil && d.Frequency == nil {
		return fmt.Errorf("monitor_defaults needs at least one of escalation_policy, regions, frequency")
	}
	if d.EscalationPolicy != nil && !strings.HasPrefix(*d.EscalationPolicy, "policy_") {
		return fmt.Errorf("monitor_defaults.escalation_policy must be an escalation policy uuid (policy_…)")
	}
	if d.Regions != nil {
		if len(d.Regions) == 0 {
			return fmt.Errorf("monitor_defaults.regions needs at least one region")
		}
		for _, region := range d.Regions {
			if !slices.Contains(AllowedProjectDefaultRegions, region) {
				return fmt.Errorf("monitor_defaults.regions: unknown region %q", region)
			}
		}
	}
	if d.Frequency != nil && !slices.Contains(AllowedProjectDefaultFrequencies, *d.Frequency) {
		return fmt.Errorf("monitor_defaults.frequency must be one of %v", AllowedProjectDefaultFrequencies)
	}
	return nil
}

// ProjectBusinessHours are the project's opening hours, per day, in the
// project's timezone. Hyperping stores and returns all seven days; a day
// left out of a write is stored closed.
type ProjectBusinessHours struct {
	Monday    *BusinessDay `json:"monday,omitempty"`
	Tuesday   *BusinessDay `json:"tuesday,omitempty"`
	Wednesday *BusinessDay `json:"wednesday,omitempty"`
	Thursday  *BusinessDay `json:"thursday,omitempty"`
	Friday    *BusinessDay `json:"friday,omitempty"`
	Saturday  *BusinessDay `json:"saturday,omitempty"`
	Sunday    *BusinessDay `json:"sunday,omitempty"`
}

// Days returns the days in order (Monday first), nil for a day not set.
func (b ProjectBusinessHours) Days() []*BusinessDay {
	return []*BusinessDay{b.Monday, b.Tuesday, b.Wednesday, b.Thursday, b.Friday, b.Saturday, b.Sunday}
}

// Validate checks the hours as the API does.
func (b ProjectBusinessHours) Validate() error {
	open := 0
	for i, day := range b.Days() {
		if day == nil {
			continue
		}
		name := BusinessHoursDays[i]
		if len(day.Ranges) > MaxBusinessHoursRangesPerDay {
			return fmt.Errorf("business_hours.%s: at most %d ranges a day", name, MaxBusinessHoursRangesPerDay)
		}
		for _, r := range day.Ranges {
			if !BusinessHoursTimePattern.MatchString(r.Start) || !BusinessHoursTimePattern.MatchString(r.End) {
				return fmt.Errorf("business_hours.%s: times are written HH:mm, from 00:00 to 23:59", name)
			}
			if r.Start == r.End {
				return fmt.Errorf("business_hours.%s: a range cannot start and end at the same time", name)
			}
		}
		if day.Enabled {
			if len(day.Ranges) == 0 {
				return fmt.Errorf("business_hours.%s is open but has no hours", name)
			}
			open++
		}
	}
	if open == 0 {
		return fmt.Errorf("business_hours: open at least one day")
	}
	return nil
}

// BusinessDay is one day of ProjectBusinessHours.
type BusinessDay struct {
	Enabled bool                `json:"enabled"`
	Ranges  []BusinessHourRange `json:"ranges,omitempty"`
}

// BusinessHourRange is an opening range, HH:mm to HH:mm (a range ending
// before it starts runs past midnight).
type BusinessHourRange struct {
	Start string `json:"start"`
	End   string `json:"end"`
}

// UpdateProjectSettingsRequest changes the project's settings: nil fields
// are left as they are. An empty Description, IncidentPrefix, Timezone or
// DefaultIncidentSeverity clears the setting, as do ClearMonitorDefaults and
// ClearBusinessHours. Timezone, BusinessHours and DefaultIncidentSeverity
// need project hours enabled on the project (403 feature_not_enabled).
type UpdateProjectSettingsRequest struct {
	Name                    *string
	Description             *string
	IncidentPrefix          *string
	GroupedAlertsWindow     *int
	MonitorDefaults         *ProjectMonitorDefaults
	ClearMonitorDefaults    bool
	Timezone                *string
	BusinessHours           *ProjectBusinessHours
	ClearBusinessHours      bool
	DefaultIncidentSeverity *string
}

// IsEmpty reports whether the request changes nothing.
func (r UpdateProjectSettingsRequest) IsEmpty() bool {
	body, _ := r.body()
	return len(body) == 0
}

// MarshalJSON sends the fields set, and null for the settings cleared.
func (r UpdateProjectSettingsRequest) MarshalJSON() ([]byte, error) {
	body, err := r.body()
	if err != nil {
		return nil, err
	}
	return json.Marshal(body)
}

func (r UpdateProjectSettingsRequest) body() (map[string]any, error) {
	if r.MonitorDefaults != nil && r.ClearMonitorDefaults {
		return nil, fmt.Errorf("MonitorDefaults and ClearMonitorDefaults are exclusive")
	}
	if r.BusinessHours != nil && r.ClearBusinessHours {
		return nil, fmt.Errorf("BusinessHours and ClearBusinessHours are exclusive")
	}
	body := map[string]any{}
	setString := func(key string, value *string) {
		if value != nil {
			body[key] = *value
		}
	}
	setString("name", r.Name)
	setString("description", r.Description)
	setString("incident_prefix", r.IncidentPrefix)
	setString("timezone", r.Timezone)
	setString("default_incident_severity", r.DefaultIncidentSeverity)
	if r.GroupedAlertsWindow != nil {
		body["grouped_alerts_window"] = *r.GroupedAlertsWindow
	}
	switch {
	case r.MonitorDefaults != nil:
		body["monitor_defaults"] = r.MonitorDefaults
	case r.ClearMonitorDefaults:
		body["monitor_defaults"] = nil
	}
	switch {
	case r.BusinessHours != nil:
		body["business_hours"] = r.BusinessHours
	case r.ClearBusinessHours:
		body["business_hours"] = nil
	}
	return body, nil
}

// Validate checks the request before it is sent.
func (r UpdateProjectSettingsRequest) Validate() error {
	if _, err := r.body(); err != nil {
		return err
	}
	if r.Name != nil {
		if strings.TrimSpace(*r.Name) == "" {
			return fmt.Errorf("name is required")
		}
		if len(*r.Name) > MaxProjectNameLength {
			return fmt.Errorf("name holds up to %d characters", MaxProjectNameLength)
		}
	}
	if r.Description != nil && len(strings.TrimSpace(*r.Description)) > MaxProjectDescriptionLength {
		return fmt.Errorf("description holds up to %d characters", MaxProjectDescriptionLength)
	}
	if r.IncidentPrefix != nil && *r.IncidentPrefix != "" &&
		!IncidentPrefixPattern.MatchString(strings.ToUpper(strings.TrimSpace(*r.IncidentPrefix))) {
		return fmt.Errorf("incident_prefix must be 2 to 10 letters or digits, starting with a letter")
	}
	if r.GroupedAlertsWindow != nil && (*r.GroupedAlertsWindow < 0 || *r.GroupedAlertsWindow > MaxProjectGroupedAlertsWindowSecs) {
		return fmt.Errorf("grouped_alerts_window must be between 0 and %d seconds", MaxProjectGroupedAlertsWindowSecs)
	}
	if r.MonitorDefaults != nil {
		if err := r.MonitorDefaults.Validate(); err != nil {
			return err
		}
	}
	if r.BusinessHours != nil {
		if err := r.BusinessHours.Validate(); err != nil {
			return err
		}
	}
	if r.DefaultIncidentSeverity != nil && *r.DefaultIncidentSeverity != "" &&
		!slices.Contains(AllowedDefaultIncidentSeverities, *r.DefaultIncidentSeverity) {
		return fmt.Errorf("default_incident_severity must be one of %s", strings.Join(AllowedDefaultIncidentSeverities, ", "))
	}
	return nil
}
