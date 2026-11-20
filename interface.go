// Copyright (c) 2026 Develeap
// SPDX-License-Identifier: MIT

package hyperping

import (
	"context"
	"iter"
)

// MonitorAPI defines the interface for monitor operations.
// This interface enables mocking in unit tests.
type MonitorAPI interface {
	ListMonitors(ctx context.Context) ([]Monitor, error)
	GetMonitor(ctx context.Context, uuid string) (*Monitor, error)
	CreateMonitor(ctx context.Context, req CreateMonitorRequest) (*Monitor, error)
	UpdateMonitor(ctx context.Context, uuid string, req UpdateMonitorRequest) (*Monitor, error)
	DeleteMonitor(ctx context.Context, uuid string) error
	PauseMonitor(ctx context.Context, uuid string) (*Monitor, error)
	ResumeMonitor(ctx context.Context, uuid string) (*Monitor, error)
	IterMonitors(ctx context.Context) iter.Seq2[Monitor, error]
}

// IncidentAPI defines the interface for incident operations.
// This interface enables mocking in unit tests.
type IncidentAPI interface {
	ListIncidents(ctx context.Context) ([]Incident, error)
	GetIncident(ctx context.Context, id string) (*Incident, error)
	CreateIncident(ctx context.Context, req CreateIncidentRequest) (*Incident, error)
	UpdateIncident(ctx context.Context, id string, req UpdateIncidentRequest) (*Incident, error)
	DeleteIncident(ctx context.Context, id string) error
	AddIncidentUpdate(ctx context.Context, uuid string, req AddIncidentUpdateRequest) (*Incident, error)
	ResolveIncident(ctx context.Context, uuid string, message string) (*Incident, error)
	IterIncidents(ctx context.Context) iter.Seq2[Incident, error]
}

// MaintenanceAPI defines the interface for maintenance operations.
// This interface enables mocking in unit tests.
type MaintenanceAPI interface {
	ListMaintenance(ctx context.Context) ([]Maintenance, error)
	GetMaintenance(ctx context.Context, id string) (*Maintenance, error)
	CreateMaintenance(ctx context.Context, req CreateMaintenanceRequest) (*Maintenance, error)
	UpdateMaintenance(ctx context.Context, id string, req UpdateMaintenanceRequest) (*Maintenance, error)
	DeleteMaintenance(ctx context.Context, id string) error
}

// ReportsAPI defines the interface for reporting operations.
// This interface enables mocking in unit tests.
type ReportsAPI interface {
	GetMonitorReport(ctx context.Context, uuid string, from, to string) (*MonitorReport, error)
	ListMonitorReports(ctx context.Context, from, to string) ([]MonitorReport, error)
}

// OutageAPI defines the interface for outage operations.
// This interface enables mocking in unit tests.
type OutageAPI interface {
	GetOutage(ctx context.Context, uuid string) (*Outage, error)
	ListOutages(ctx context.Context, opts ...OutageListOption) ([]Outage, error)
	CreateOutage(ctx context.Context, req CreateOutageRequest) (*Outage, error)
	AcknowledgeOutage(ctx context.Context, uuid string) (*OutageAction, error)
	UnacknowledgeOutage(ctx context.Context, uuid string) (*OutageAction, error)
	ResolveOutage(ctx context.Context, uuid string) (*OutageAction, error)
	EscalateOutage(ctx context.Context, uuid string) (*OutageAction, error)
	DeleteOutage(ctx context.Context, uuid string) error
}

// HealthcheckAPI defines the interface for healthcheck operations.
// This interface enables mocking in unit tests.
type HealthcheckAPI interface {
	GetHealthcheck(ctx context.Context, uuid string) (*Healthcheck, error)
	ListHealthchecks(ctx context.Context) ([]Healthcheck, error)
	CreateHealthcheck(ctx context.Context, req CreateHealthcheckRequest) (*Healthcheck, error)
	UpdateHealthcheck(ctx context.Context, uuid string, req UpdateHealthcheckRequest) (*Healthcheck, error)
	DeleteHealthcheck(ctx context.Context, uuid string) error
	PauseHealthcheck(ctx context.Context, uuid string) (*HealthcheckAction, error)
	ResumeHealthcheck(ctx context.Context, uuid string) (*HealthcheckAction, error)
}

// StatusPageAPI defines the interface for status page operations.
// This interface enables mocking in unit tests.
type StatusPageAPI interface {
	ListStatusPages(ctx context.Context, page *int, search *string) (*StatusPagePaginatedResponse, error)
	GetStatusPage(ctx context.Context, uuid string) (*StatusPage, error)
	CreateStatusPage(ctx context.Context, req CreateStatusPageRequest) (*StatusPage, error)
	UpdateStatusPage(ctx context.Context, uuid string, req UpdateStatusPageRequest) (*StatusPage, error)
	DeleteStatusPage(ctx context.Context, uuid string) error
	ListSubscribers(ctx context.Context, uuid string, page *int, subscriberType *string) (*SubscriberPaginatedResponse, error)
	GetSubscriber(ctx context.Context, statuspageID string, subscriberID int) (*StatusPageSubscriber, error)
	AddSubscriber(ctx context.Context, uuid string, req AddSubscriberRequest) (*StatusPageSubscriber, error)
	DeleteSubscriber(ctx context.Context, uuid string, subscriberID int) error
	IterStatusPages(ctx context.Context, search *string) iter.Seq2[StatusPage, error]
}

// SSOConnectionAPI defines the interface for status-page SSO connection operations.
// This interface enables mocking in unit tests.
type SSOConnectionAPI interface {
	ListSSOConnections(ctx context.Context) ([]SSOConnection, error)
	GetSSOConnection(ctx context.Context, uuid string) (*SSOConnection, error)
	CreateSSOConnection(ctx context.Context, req CreateSSOConnectionRequest) (*SSOConnection, error)
	UpdateSSOConnection(ctx context.Context, uuid string, req UpdateSSOConnectionRequest) (*SSOConnection, error)
	DeleteSSOConnection(ctx context.Context, uuid string) error
}

// EscalationPolicyAPI defines the interface for escalation policy operations
// (REST, /v2/escalation-policies).
type EscalationPolicyAPI interface {
	ListEscalationPolicies(ctx context.Context) ([]EscalationPolicyV2, error)
	GetEscalationPolicy(ctx context.Context, uuid string) (*EscalationPolicyV2, error)
	CreateEscalationPolicy(ctx context.Context, req CreateEscalationPolicyRequest) (*EscalationPolicyV2, error)
	UpdateEscalationPolicy(ctx context.Context, uuid string, req UpdateEscalationPolicyRequest) (*EscalationPolicyV2, error)
	DeleteEscalationPolicy(ctx context.Context, uuid string, force bool) error
}

// ScheduleAPI defines the interface for on-call schedule operations
// (REST, /v2/schedules).
type ScheduleAPI interface {
	ListSchedules(ctx context.Context) ([]Schedule, error)
	GetSchedule(ctx context.Context, uuid string) (*Schedule, error)
	CreateSchedule(ctx context.Context, req CreateScheduleRequest) (*Schedule, error)
	UpdateSchedule(ctx context.Context, uuid string, req UpdateScheduleRequest) (*Schedule, error)
	DeleteSchedule(ctx context.Context, uuid string) error
}

// TeamMemberAPI defines the interface for team member operations
// (REST, /v2/team-members).
type TeamMemberAPI interface {
	ListTeamMembers(ctx context.Context) ([]TeamMemberV2, error)
	GetTeamMember(ctx context.Context, uuid string) (*TeamMemberV2, error)
	InviteTeamMember(ctx context.Context, req InviteTeamMemberRequest) (*TeamMemberV2, error)
	UpdateTeamMember(ctx context.Context, uuid string, req UpdateTeamMemberRequest) (*TeamMemberV2, error)
	RemoveTeamMember(ctx context.Context, uuid string) ([]AffectedSchedule, error)
}

// IntegrationAPI defines the interface for alert integration operations
// (REST, /v2/integrations).
type IntegrationAPI interface {
	ListIntegrations(ctx context.Context) ([]IntegrationV2, error)
	GetIntegration(ctx context.Context, uuid string) (*IntegrationV2, error)
	CreateIntegration(ctx context.Context, req CreateIntegrationRequest) (*IntegrationV2, error)
	UpdateIntegration(ctx context.Context, uuid string, req UpdateIntegrationRequest) (*IntegrationV2, error)
	DeleteIntegration(ctx context.Context, uuid string) error
}

// ProjectSettingsAPI defines the interface for the API key's project
// settings (REST, /v2/project).
type ProjectSettingsAPI interface {
	GetProjectSettings(ctx context.Context) (*ProjectSettings, error)
	UpdateProjectSettings(ctx context.Context, req UpdateProjectSettingsRequest) (*ProjectSettings, error)
}

// HyperpingAPI combines all API interfaces for the Hyperping client.
// This is the primary interface used by the provider resources.
type HyperpingAPI interface {
	MonitorAPI
	IncidentAPI
	MaintenanceAPI
	ReportsAPI
	OutageAPI
	HealthcheckAPI
	StatusPageAPI
	SSOConnectionAPI
	EscalationPolicyAPI
	ScheduleAPI
	TeamMemberAPI
	IntegrationAPI
	ProjectSettingsAPI
}

// Ensure Client implements HyperpingAPI at compile time.
var _ HyperpingAPI = (*Client)(nil)
