// Copyright (c) 2026 Hyperping
// SPDX-License-Identifier: MIT

package hyperping

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// =============================================================================
// Integration Models (REST, /v2/integrations)
// =============================================================================
//
// The MCP tools have their own, read-only Integration type (mcp_models.go).
// IntegrationV2 is the shape of the public REST API. Reads never return a
// secret (webhook URL, routing key, API token, chat id): only HasSecret.
// The channels the dashboard creates from a form can be created and
// reconfigured with an API key; Slack and Intercom (OAuth), Zendesk and the
// status banner (status page extensions) are created in the dashboard and
// can only be read, renamed and deleted through the API.

// Integration types.
const (
	IntegrationTypeWebhook    = "webhook"
	IntegrationTypeDiscord    = "discord"
	IntegrationTypeTeams      = "teams"
	IntegrationTypeGoogleChat = "googlechat"
	IntegrationTypeTelegram   = "telegram"
	IntegrationTypePagerDuty  = "pagerduty"
	IntegrationTypeOpsgenie   = "opsgenie"
	IntegrationTypeJSM        = "jsm"
	IntegrationTypeSlack      = "slack"
	IntegrationTypeIntercom   = "intercom"
	IntegrationTypeZendesk    = "zendesk"
	IntegrationTypeBanner     = "banner"
)

// Integration limits (integrations.name varchar(128), token varchar(1024)).
const (
	MaxIntegrationNameLength  = 128
	MaxIntegrationTokenLength = 1024
	MaxJSMResponderTeams      = 20
)

var (
	// WritableIntegrationTypes contains the types an API key can create and
	// reconfigure.
	WritableIntegrationTypes = []string{
		IntegrationTypeWebhook, IntegrationTypeDiscord, IntegrationTypeTeams,
		IntegrationTypeGoogleChat, IntegrationTypeTelegram, IntegrationTypePagerDuty,
		IntegrationTypeOpsgenie, IntegrationTypeJSM,
	}

	// DashboardIntegrationTypes contains the types connected from the
	// dashboard only (OAuth or status page extensions).
	DashboardIntegrationTypes = []string{
		IntegrationTypeSlack, IntegrationTypeIntercom, IntegrationTypeZendesk, IntegrationTypeBanner,
	}

	// RegionIntegrationTypes contains the types that take a region.
	RegionIntegrationTypes = []string{IntegrationTypePagerDuty, IntegrationTypeOpsgenie}

	// AllowedIntegrationRegions contains the regions of PagerDuty and Opsgenie.
	AllowedIntegrationRegions = []string{"na", "eu"}

	telegramChatIDPattern = regexp.MustCompile(`^-?\d+$`)
)

// IntegrationV2 is an alert integration of the API key's project.
type IntegrationV2 struct {
	UUID string  `json:"uuid"`
	Type string  `json:"type"`
	Name *string `json:"name"`
	// Region is "na" or "eu" for pagerduty and opsgenie, nil otherwise.
	Region *string `json:"region"`
	// Connected is false once Hyperping found the secret refused (see
	// DisconnectedAt) or when there is none.
	Connected          bool    `json:"connected"`
	HasSecret          bool    `json:"has_secret"`
	DisconnectedAt     *string `json:"disconnected_at"`
	DisconnectedReason *string `json:"disconnected_reason"`
	// Settings holds the non-secret settings of the type.
	Settings IntegrationSettings `json:"settings"`
	// ManagedInDashboard is true for Slack, Intercom, Zendesk and the banner.
	ManagedInDashboard bool    `json:"managed_in_dashboard"`
	CreatedBy          *string `json:"created_by"`
	CreatedAt          *string `json:"created_at"`
}

// IntegrationSettings holds what an integration's type stores besides its
// secret. Only the keys of the integration's type are set.
type IntegrationSettings struct {
	// jsm
	CloudID          *string  `json:"cloud_id,omitempty"`
	Email            *string  `json:"email,omitempty"`
	AtlassianSite    *string  `json:"atlassian_site,omitempty"`
	ResponderTeamIDs []string `json:"responder_team_ids,omitempty"`
	// slack
	ChannelName *string `json:"channel_name,omitempty"`
	TeamName    *string `json:"team_name,omitempty"`
	// intercom, zendesk, banner: the status page the extension shows.
	StatusPage *string `json:"status_page,omitempty"`
}

// JSMSettings are the settings of a Jira Service Management integration.
type JSMSettings struct {
	CloudID string `json:"cloud_id"`
	// Email is the Atlassian account that created the API token.
	Email            string   `json:"email"`
	AtlassianSite    *string  `json:"atlassian_site,omitempty"`
	ResponderTeamIDs []string `json:"responder_team_ids,omitempty"`
}

// Validate checks the settings before they are sent.
func (s JSMSettings) Validate() error {
	if strings.TrimSpace(s.CloudID) == "" {
		return fmt.Errorf("settings.cloud_id is required")
	}
	if strings.TrimSpace(s.Email) == "" {
		return fmt.Errorf("settings.email is required (the Atlassian account that created the API token)")
	}
	if len(s.ResponderTeamIDs) > MaxJSMResponderTeams {
		return fmt.Errorf("settings.responder_team_ids holds up to %d team ids", MaxJSMResponderTeams)
	}
	for _, id := range s.ResponderTeamIDs {
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("settings.responder_team_ids must not hold an empty id")
		}
	}
	return nil
}

// CreateIntegrationRequest creates an integration of a writable type.
type CreateIntegrationRequest struct {
	Type string `json:"type"`
	Name string `json:"name"`
	// Token is the secret: the webhook URL (webhook, discord, teams,
	// googlechat), the Telegram chat id, the PagerDuty or Opsgenie
	// integration key, the Atlassian API token (jsm). Never read back.
	Token string `json:"token"`
	// Region applies to pagerduty and opsgenie ("na" by default).
	Region *string `json:"region,omitempty"`
	// Settings are required for jsm, refused for the other types.
	Settings *JSMSettings `json:"settings,omitempty"`
}

// Validate checks the request before it is sent.
func (r CreateIntegrationRequest) Validate() error {
	if slices.Contains(DashboardIntegrationTypes, r.Type) {
		return fmt.Errorf("%s integrations are connected from the dashboard; the API can read, rename and delete them", r.Type)
	}
	if !slices.Contains(WritableIntegrationTypes, r.Type) {
		return fmt.Errorf("type must be one of %s", strings.Join(WritableIntegrationTypes, ", "))
	}
	if err := validateIntegrationName(r.Name); err != nil {
		return err
	}
	if err := validateIntegrationToken(r.Type, r.Token); err != nil {
		return err
	}
	return validateIntegrationOptions(r.Type, r.Region, r.Settings, true)
}

// UpdateIntegrationRequest changes an integration; nil fields are left as
// they are. A dashboard-managed integration only takes Name.
type UpdateIntegrationRequest struct {
	Name     *string      `json:"name,omitempty"`
	Token    *string      `json:"token,omitempty"`
	Region   *string      `json:"region,omitempty"`
	Settings *JSMSettings `json:"settings,omitempty"`
}

// ValidateFor checks the request against the integration's type.
func (r UpdateIntegrationRequest) ValidateFor(integrationType string) error {
	if r.Name != nil {
		if err := validateIntegrationName(*r.Name); err != nil {
			return err
		}
	}
	if slices.Contains(DashboardIntegrationTypes, integrationType) {
		if r.Token != nil || r.Region != nil || r.Settings != nil {
			return fmt.Errorf("%s integrations are managed in the dashboard: only name can change through the API", integrationType)
		}
		return nil
	}
	if r.Token != nil {
		if err := validateIntegrationToken(integrationType, *r.Token); err != nil {
			return err
		}
	}
	return validateIntegrationOptions(integrationType, r.Region, r.Settings, false)
}

func validateIntegrationName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("name is required")
	}
	if len(name) > MaxIntegrationNameLength {
		return fmt.Errorf("name holds up to %d characters", MaxIntegrationNameLength)
	}
	return nil
}

func validateIntegrationToken(integrationType, token string) error {
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("token is required")
	}
	if len(token) > MaxIntegrationTokenLength {
		return fmt.Errorf("token holds up to %d characters", MaxIntegrationTokenLength)
	}
	if integrationType == IntegrationTypeTelegram && !telegramChatIDPattern.MatchString(strings.TrimSpace(token)) {
		return fmt.Errorf("token must be the Telegram chat id given by @HyperpingAlertsBot (digits, may start with -)")
	}
	return nil
}

func validateIntegrationOptions(integrationType string, region *string, settings *JSMSettings, create bool) error {
	if region != nil {
		if !slices.Contains(RegionIntegrationTypes, integrationType) {
			return fmt.Errorf("region only applies to %s", strings.Join(RegionIntegrationTypes, " and "))
		}
		if !slices.Contains(AllowedIntegrationRegions, *region) {
			return fmt.Errorf("region must be one of %s", strings.Join(AllowedIntegrationRegions, ", "))
		}
	}
	if integrationType != IntegrationTypeJSM {
		if settings != nil {
			return fmt.Errorf("settings do not apply to %s integrations", integrationType)
		}
		return nil
	}
	if settings == nil {
		if create {
			return fmt.Errorf("settings are required for jsm: cloud_id, email, atlassian_site, responder_team_ids")
		}
		return nil
	}
	return settings.Validate()
}
