// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"
)

// =============================================================================
// On-call Schedule Models (REST, /v2/schedules)
// =============================================================================
//
// The same bodies as the dashboard's schedule editor. A schedule is a name
// plus a config document (rotations, their members, time restrictions and
// date overrides) that every write replaces whole. Every type of the config
// keeps the keys it has no field for (Extra), so a schedule read with
// GetSchedule and written back with UpdateSchedule loses nothing the
// dashboard stored. The MCP tools have their own read-only OnCallSchedule.

// Rotation types and custom interval units.
const (
	ScheduleRotationDaily   = "daily"
	ScheduleRotationWeekly  = "weekly"
	ScheduleRotationMonthly = "monthly"
	ScheduleRotationCustom  = "custom"

	ScheduleCustomUnitDays  = "days"
	ScheduleCustomUnitWeeks = "weeks"

	// ScheduleOverrideOff takes the day off the rotation: nobody is on call,
	// or the override's User all day.
	ScheduleOverrideOff = "off"
	// ScheduleOverrideCustom replaces the day's hours with TimeRanges.
	ScheduleOverrideCustom = "custom"
)

var (
	// AllowedScheduleRotationTypes contains the rotation types of the editor.
	AllowedScheduleRotationTypes = []string{ScheduleRotationDaily, ScheduleRotationWeekly, ScheduleRotationMonthly, ScheduleRotationCustom}

	// AllowedScheduleCustomUnits contains the units of a custom rotation.
	AllowedScheduleCustomUnits = []string{ScheduleCustomUnitDays, ScheduleCustomUnitWeeks}

	// AllowedScheduleOverrideTypes contains the date override types.
	AllowedScheduleOverrideTypes = []string{ScheduleOverrideOff, ScheduleOverrideCustom}

	// ScheduleWeekdays are the keys of ScheduleRotation.TimeRestrictions.
	ScheduleWeekdays = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

	scheduleClockPattern = regexp.MustCompile(`^([01]?\d|2[0-3]):[0-5]\d$`)
	scheduleDatePattern  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// ScheduleUser is a member of a rotation, or the person covering an override.
// The dashboard's shape: ID is the email (it identifies the person in the
// rotation engine), UUID the user uuid (usr_…, who gets paged).
type ScheduleUser struct {
	ID    string                     `json:"id,omitempty"`
	UUID  string                     `json:"uuid,omitempty"`
	Email string                     `json:"email,omitempty"`
	Name  string                     `json:"name,omitempty"`
	Extra map[string]json.RawMessage `json:"-"`
}

type scheduleUserFields ScheduleUser

// UnmarshalJSON keeps the keys ScheduleUser has no field for.
func (u *ScheduleUser) UnmarshalJSON(data []byte) error {
	var fields scheduleUserFields
	extra, err := unmarshalKeepingExtra(data, &fields)
	if err != nil {
		return err
	}
	*u = ScheduleUser(fields)
	u.Extra = extra
	return nil
}

// MarshalJSON writes the kept keys back.
func (u ScheduleUser) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(scheduleUserFields(u), u.Extra)
}

// ScheduleUserFromMember is the rotation member the dashboard stores for a
// team member.
func ScheduleUserFromMember(member TeamMember) ScheduleUser {
	return ScheduleUser{ID: member.Email, UUID: member.UUID, Email: member.Email, Name: member.Name}
}

// ScheduleTimeRange is a range of wall-clock times, "HH:MM" to "HH:MM" in the
// rotation's timezone (an end before the start runs past midnight). In an
// override, User covers the range; nil leaves it to the override's User, or
// to the rotation.
type ScheduleTimeRange struct {
	Start string                     `json:"start"`
	End   string                     `json:"end"`
	User  *ScheduleUser              `json:"user,omitempty"`
	Extra map[string]json.RawMessage `json:"-"`
}

type scheduleTimeRangeFields ScheduleTimeRange

// UnmarshalJSON keeps the keys ScheduleTimeRange has no field for.
func (r *ScheduleTimeRange) UnmarshalJSON(data []byte) error {
	var fields scheduleTimeRangeFields
	extra, err := unmarshalKeepingExtra(data, &fields)
	if err != nil {
		return err
	}
	*r = ScheduleTimeRange(fields)
	r.Extra = extra
	return nil
}

// MarshalJSON writes the kept keys back.
func (r ScheduleTimeRange) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(scheduleTimeRangeFields(r), r.Extra)
}

// ScheduleDayRestriction is the on-call hours of one weekday. A rotation with
// time restrictions covers only its enabled days.
type ScheduleDayRestriction struct {
	Enabled bool                       `json:"enabled"`
	Ranges  []ScheduleTimeRange        `json:"ranges"`
	Extra   map[string]json.RawMessage `json:"-"`
}

type scheduleDayRestrictionFields ScheduleDayRestriction

// UnmarshalJSON keeps the keys ScheduleDayRestriction has no field for.
func (d *ScheduleDayRestriction) UnmarshalJSON(data []byte) error {
	var fields scheduleDayRestrictionFields
	extra, err := unmarshalKeepingExtra(data, &fields)
	if err != nil {
		return err
	}
	*d = ScheduleDayRestriction(fields)
	d.Extra = extra
	return nil
}

// MarshalJSON writes the kept keys back.
func (d ScheduleDayRestriction) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(scheduleDayRestrictionFields(d), d.Extra)
}

// ScheduleOverride changes one date of a rotation (YYYY-MM-DD in the
// rotation's timezone).
type ScheduleOverride struct {
	Date       string                     `json:"date"`
	Type       string                     `json:"type"` // "off" or "custom"
	User       *ScheduleUser              `json:"user,omitempty"`
	TimeRanges []ScheduleTimeRange        `json:"timeRanges,omitempty"`
	Extra      map[string]json.RawMessage `json:"-"`
}

type scheduleOverrideFields ScheduleOverride

// UnmarshalJSON keeps the keys ScheduleOverride has no field for.
func (o *ScheduleOverride) UnmarshalJSON(data []byte) error {
	var fields scheduleOverrideFields
	extra, err := unmarshalKeepingExtra(data, &fields)
	if err != nil {
		return err
	}
	*o = ScheduleOverride(fields)
	o.Extra = extra
	return nil
}

// MarshalJSON writes the kept keys back.
func (o ScheduleOverride) MarshalJSON() ([]byte, error) {
	return marshalWithExtra(scheduleOverrideFields(o), o.Extra)
}

// ScheduleRotation is one rotation of a schedule.
//
// ID is the client's key for the rotation (the dashboard writes
// "rotation-<ms>"); UUID is the server's (rot_…), kept across writes for the
// same ID. Users are read from the members the server stores; on write, the
// order is the rotation order. OrphanedUsers lists members whose account is
// gone (read-only).
type ScheduleRotation struct {
	ID               string                            `json:"id,omitempty"`
	UUID             string                            `json:"uuid,omitempty"`
	Name             string                            `json:"name"`
	Users            []ScheduleUser                    `json:"users"`
	OrphanedUsers    []ScheduleUser                    `json:"orphanedUsers,omitempty"`
	StartDate        string                            `json:"startDate"`   // ISO 8601 instant of the first shift
	HandoffTime      string                            `json:"handoffTime"` // "HH:MM"
	ConcurrentShifts int                               `json:"concurrentShifts,omitempty"`
	RotationType     string                            `json:"rotationType"`
	IntervalInDays   *int                              `json:"intervalInDays,omitempty"`
	CustomInterval   *int                              `json:"customInterval,omitempty"`
	CustomUnit       *string                           `json:"customUnit,omitempty"`
	Timezone         string                            `json:"timezone,omitempty"`
	TimeRestrictions map[string]ScheduleDayRestriction `json:"timeRestrictions"` // nil = every hour of every day
	Overrides        []ScheduleOverride                `json:"overrides"`
	Extra            map[string]json.RawMessage        `json:"-"`
}

type scheduleRotationFields ScheduleRotation

// UnmarshalJSON keeps the keys ScheduleRotation has no field for.
func (r *ScheduleRotation) UnmarshalJSON(data []byte) error {
	var fields scheduleRotationFields
	extra, err := unmarshalKeepingExtra(data, &fields)
	if err != nil {
		return err
	}
	*r = ScheduleRotation(fields)
	r.Extra = extra
	return nil
}

// MarshalJSON writes the kept keys back. Users and Overrides go out as
// arrays, never null.
func (r ScheduleRotation) MarshalJSON() ([]byte, error) {
	fields := scheduleRotationFields(r)
	if fields.Users == nil {
		fields.Users = []ScheduleUser{}
	}
	if fields.Overrides == nil {
		fields.Overrides = []ScheduleOverride{}
	}
	return marshalWithExtra(fields, r.Extra)
}

// ScheduleIntervalDays returns the shift length in days the dashboard stores in
// intervalInDays for a rotation type: 1 (daily), 7 (weekly), the custom
// interval, and for monthly the days from the start date to the first of the
// next month (the rotation engine counts calendar months for those).
func ScheduleIntervalDays(rotationType string, startDate string, customInterval int, customUnit string) int {
	switch rotationType {
	case ScheduleRotationWeekly:
		return 7
	case ScheduleRotationCustom:
		if customUnit == ScheduleCustomUnitWeeks {
			return customInterval * 7
		}
		return customInterval
	case ScheduleRotationMonthly:
		start, err := time.Parse(time.RFC3339, startDate)
		if err != nil {
			return 30
		}
		start = start.UTC()
		next := time.Date(start.Year(), start.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		return int(next.Sub(start).Hours() / 24)
	default:
		return 1
	}
}

// ScheduleConfig is the config document of a schedule.
//
// Older schedules hold a single rotation at the top level (users, startDate…
// and no rotations): those keys are in Extra and IsLegacy reports it;
// Normalized presents such a config as one rotation, as the editor does.
type ScheduleConfig struct {
	Rotations []ScheduleRotation         `json:"rotations"`
	Timezone  string                     `json:"timezone,omitempty"` // IANA timezone of the schedule
	Extra     map[string]json.RawMessage `json:"-"`
}

type scheduleConfigFields ScheduleConfig

// UnmarshalJSON keeps the keys ScheduleConfig has no field for.
func (c *ScheduleConfig) UnmarshalJSON(data []byte) error {
	var fields scheduleConfigFields
	extra, err := unmarshalKeepingExtra(data, &fields)
	if err != nil {
		return err
	}
	*c = ScheduleConfig(fields)
	c.Extra = extra
	return nil
}

// MarshalJSON writes the kept keys back. Rotations goes out as an array
// (the API refuses null), except in a legacy config that has none.
func (c ScheduleConfig) MarshalJSON() ([]byte, error) {
	if c.Rotations == nil && c.IsLegacy() {
		type legacy struct {
			Timezone string `json:"timezone,omitempty"`
		}
		return marshalWithExtra(legacy{Timezone: c.Timezone}, c.Extra)
	}
	fields := scheduleConfigFields(c)
	if fields.Rotations == nil {
		fields.Rotations = []ScheduleRotation{}
	}
	return marshalWithExtra(fields, c.Extra)
}

// IsLegacy reports a single-rotation config of older schedules.
func (c ScheduleConfig) IsLegacy() bool {
	_, hasUsers := c.Extra["users"]
	return c.Rotations == nil && hasUsers
}

// Normalized returns the config in the multi-rotation shape: a legacy config
// becomes one rotation "Primary Rotation" (id "rotation-1"), as the dashboard
// presents and saves it. Other configs are returned as they are.
func (c ScheduleConfig) Normalized() (ScheduleConfig, error) {
	if !c.IsLegacy() {
		return c, nil
	}
	raw, err := json.Marshal(c.Extra)
	if err != nil {
		return c, err
	}
	var rotation ScheduleRotation
	if err := json.Unmarshal(raw, &rotation); err != nil {
		return c, fmt.Errorf("legacy schedule config: %w", err)
	}
	rotation.ID = "rotation-1"
	rotation.Name = "Primary Rotation"
	if rotation.HandoffTime == "" {
		rotation.HandoffTime = "09:00"
	}
	if rotation.ConcurrentShifts == 0 {
		rotation.ConcurrentShifts = 1
	}
	if rotation.RotationType == "" {
		rotation.RotationType = ScheduleRotationDaily
	}
	if rotation.Timezone == "" {
		rotation.Timezone = c.Timezone
	}
	return ScheduleConfig{Rotations: []ScheduleRotation{rotation}, Timezone: c.Timezone}, nil
}

// ScheduleEscalationPolicyRef is an escalation policy that alerts a schedule.
type ScheduleEscalationPolicyRef struct {
	UUID string `json:"uuid"`
	Name string `json:"name"`
}

// Schedule is an on-call schedule.
// API: GET /v2/schedules/{uuid}
type Schedule struct {
	UUID        string         `json:"uuid"` // e.g. "sch_abc123"
	ProjectUUID string         `json:"projectUuid"`
	Name        string         `json:"name"`
	Config      ScheduleConfig `json:"config"`
	// EscalationPolicies lists the policies that alert this schedule (read-only).
	EscalationPolicies []ScheduleEscalationPolicyRef `json:"escalationPolicies"`
	CreatedAt          *string                       `json:"createdAt"`
	UpdatedAt          *string                       `json:"updatedAt"`
	// Revision fingerprints the name, config and members as read. Sent back
	// as UpdateScheduleRequest.ExpectedRevision, it makes the write fail with
	// 409 (IsConflict) when the schedule changed in between.
	Revision string `json:"revision,omitempty"`
}

// CreateScheduleRequest creates an on-call schedule. An empty config (a
// timezone, no rotations) is a valid schedule.
// API: POST /v2/schedules
type CreateScheduleRequest struct {
	Name   string         `json:"name"`
	Config ScheduleConfig `json:"config"`
}

// Validate checks CreateScheduleRequest as the API does.
func (r CreateScheduleRequest) Validate() error {
	if r.Name == "" {
		return fmt.Errorf("name is required")
	}
	if err := validateStringLength("name", r.Name, maxNameLength); err != nil {
		return err
	}
	return r.Config.Validate()
}

// UpdateScheduleRequest changes an on-call schedule. Config, when sent,
// replaces the whole config (members included).
// API: POST /v2/schedules/{uuid}
type UpdateScheduleRequest struct {
	Name   *string         `json:"name,omitempty"`
	Config *ScheduleConfig `json:"config,omitempty"`
	// ExpectedRevision, when set, makes the write fail with 409 if the
	// schedule is no longer at that revision.
	ExpectedRevision string `json:"expectedRevision,omitempty"`
	// AllowEmptyRotations lets a config without rotations replace one that
	// has some (the API refuses such a write otherwise).
	AllowEmptyRotations bool `json:"allowEmptyRotations,omitempty"`
}

// Validate checks UpdateScheduleRequest as the API does.
func (r UpdateScheduleRequest) Validate() error {
	if r.Name == nil && r.Config == nil {
		return fmt.Errorf("no fields to update")
	}
	if r.Name != nil {
		if *r.Name == "" {
			return fmt.Errorf("name must not be empty")
		}
		if err := validateStringLength("name", *r.Name, maxNameLength); err != nil {
			return err
		}
	}
	if r.Config != nil {
		return r.Config.Validate()
	}
	return nil
}

// Validate checks a config the way the API does (validateMultiRotationConfig)
// plus the formats the rotation engine reads. Timezones are checked by the API.
func (c ScheduleConfig) Validate() error {
	if c.IsLegacy() {
		return nil
	}
	for i, rotation := range c.Rotations {
		if err := rotation.Validate(); err != nil {
			return fmt.Errorf("rotation %d: %w", i+1, err)
		}
	}
	return nil
}

// Validate checks one rotation.
func (r ScheduleRotation) Validate() error {
	switch {
	case r.Name == "":
		return fmt.Errorf("name is required")
	case len(r.Users) == 0:
		return fmt.Errorf("at least one user is required")
	case r.StartDate == "":
		return fmt.Errorf("start date is required")
	case !scheduleClockPattern.MatchString(r.HandoffTime):
		return fmt.Errorf("handoff time must be HH:MM (got %q)", r.HandoffTime)
	case r.Timezone == "":
		return fmt.Errorf("timezone is required")
	case r.RotationType == "":
		return fmt.Errorf("rotation type is required")
	case r.ConcurrentShifts < 0:
		return fmt.Errorf("concurrent shifts must be at least 1")
	}
	for day, restriction := range r.TimeRestrictions {
		for j, timeRange := range restriction.Ranges {
			if err := timeRange.validate(); err != nil {
				return fmt.Errorf("time restriction %s range %d: %w", day, j+1, err)
			}
		}
	}
	for j, override := range r.Overrides {
		if !scheduleDatePattern.MatchString(override.Date) {
			return fmt.Errorf("override %d: date must be YYYY-MM-DD (got %q)", j+1, override.Date)
		}
		if !containsString(AllowedScheduleOverrideTypes, override.Type) {
			return fmt.Errorf("override %d: type must be one of %v (got %q)", j+1, AllowedScheduleOverrideTypes, override.Type)
		}
		for k, timeRange := range override.TimeRanges {
			if err := timeRange.validate(); err != nil {
				return fmt.Errorf("override %d range %d: %w", j+1, k+1, err)
			}
		}
	}
	return nil
}

func (r ScheduleTimeRange) validate() error {
	if !scheduleClockPattern.MatchString(r.Start) || !scheduleClockPattern.MatchString(r.End) {
		return fmt.Errorf("start and end must be HH:MM (got %q to %q)", r.Start, r.End)
	}
	if r.Start == r.End {
		return fmt.Errorf("start and end must differ (got %q)", r.Start)
	}
	return nil
}
