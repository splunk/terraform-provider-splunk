package models

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// FlexInt unmarshals JSON values that Splunk returns as either a
// string-encoded integer ("0", "1"), a boolean string ("true", "false"),
// a bare integer (0, 1), or a boolean (false, true). Splunk Enterprise
// returns string-encoded integers; Splunk Cloud returns booleans or
// boolean strings for the same fields.
//
// An empty or blank string decodes as 0 on every FlexInt. That includes
// fields posted when the value is 0, such as HEC useACK and the saved
// search action.email.include_* flags. null leaves the value
// unchanged, as encoding/json does for a plain int.
// See: https://github.com/splunk/terraform-provider-splunk/issues/130
type FlexInt int

func (f *FlexInt) UnmarshalJSON(data []byte) error {
	var raw interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	switch v := raw.(type) {
	case nil:
		// Leave the value unchanged, as encoding/json does for a plain int.
	case float64:
		*f = FlexInt(int(v))
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "true":
			*f = 1
			return nil
		case "", "false":
			*f = 0
			return nil
		}
		var i int
		if _, err := fmt.Sscanf(v, "%d", &i); err != nil {
			return fmt.Errorf("cannot parse %q as int: %w", v, err)
		}
		*f = FlexInt(i)
	case bool:
		if v {
			*f = 1
		} else {
			*f = 0
		}
	default:
		return fmt.Errorf("cannot unmarshal %T into FlexInt", raw)
	}
	return nil
}

// FlexBool unmarshals JSON values that Splunk returns as a boolean,
// the strings "true" and "false", or the strings "1" and "0".
// Splunk 10 returns action.email.reportIncludeSplunkLogo as "1" or "0"
// even though the field is a boolean. null leaves the value unchanged.
type FlexBool bool

func (f *FlexBool) UnmarshalJSON(data []byte) error {
	var raw interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	switch v := raw.(type) {
	case nil:
	case bool:
		*f = FlexBool(v)
	case float64:
		*f = v != 0
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true":
			*f = true
			return nil
		case "", "0", "false":
			*f = false
			return nil
		}
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return fmt.Errorf("cannot parse %q as bool: %w", v, err)
		}
		*f = n != 0
	default:
		return fmt.Errorf("cannot unmarshal %T into FlexBool", raw)
	}
	return nil
}

// FlexDuration unmarshals a Splunk time value into seconds.
// Alert action maxtime is a duration such as "5m" or "1m".
// A bare number is seconds. Suffixes match alert_actions.conf: s, m, h, d.
// An empty string decodes as 0. null leaves the value unchanged.
type FlexDuration int

func (f *FlexDuration) UnmarshalJSON(data []byte) error {
	var raw interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	switch v := raw.(type) {
	case nil:
	case float64:
		*f = FlexDuration(int(v))
	case string:
		n, err := parseSplunkSeconds(v)
		if err != nil {
			return err
		}
		*f = FlexDuration(n)
	default:
		return fmt.Errorf("cannot unmarshal %T into FlexDuration", raw)
	}
	return nil
}

func parseSplunkSeconds(value string) (int, error) {
	original := value
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	mult := 1
	if len(value) > 1 {
		switch value[len(value)-1] {
		case 's':
			mult = 1
			value = value[:len(value)-1]
		case 'm':
			mult = 60
			value = value[:len(value)-1]
		case 'h':
			mult = 3600
			value = value[:len(value)-1]
		case 'd':
			mult = 86400
			value = value[:len(value)-1]
		}
	}
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("cannot parse %q as seconds: %w", original, err)
	}
	return n * mult, nil
}

type SavedSearchesResponse struct {
	Entry    []SavedSearchesEntry `json:"entry"`
	Messages []ErrorMessage       `json:"messages"`
}

type SavedSearchesEntry struct {
	Name    string            `json:"name"`
	ACL     ACLObject         `json:"acl"`
	Content SavedSearchObject `json:"content"`
}

type SavedSearchObject struct {
	Actions                                            string       `json:"actions,omitempty" url:"actions,omitempty"`
	ActionEmail                                        bool         `json:"action.email,omitempty" url:"action.email"`
	ActionEmailAuthPassword                            string       `json:"action.email.auth_password,omitempty" url:"action.email.auth_password,omitempty"`
	ActionEmailAuthUsername                            string       `json:"action.email.auth_username,omitempty" url:"action.email.auth_username,omitempty"`
	ActionEmailBCC                                     string       `json:"action.email.bcc,omitempty" url:"action.email.bcc,omitempty"`
	ActionEmailCC                                      string       `json:"action.email.cc,omitempty" url:"action.email.cc,omitempty"`
	ActionEmailCommand                                 string       `json:"action.email.command,omitempty" url:"action.email.command,omitempty"`
	ActionEmailFormat                                  string       `json:"action.email.format,omitempty" url:"action.email.format,omitempty"`
	ActionEmailFrom                                    string       `json:"action.email.from,omitempty" url:"action.email.from,omitempty"`
	ActionEmailHostname                                string       `json:"action.email.hostname,omitempty" url:"action.email.hostname,omitempty"`
	ActionEmailIncludeResultsLink                      FlexInt      `json:"action.email.include.results_link,omitempty" url:"action.email.include.results_link"`
	ActionEmailIncludeSearch                           FlexInt      `json:"action.email.include.search,omitempty" url:"action.email.include.search"`
	ActionEmailIncludeTrigger                          FlexInt      `json:"action.email.include.trigger,omitempty" url:"action.email.include.trigger"`
	ActionEmailIncludeTriggerTime                      FlexInt      `json:"action.email.include.trigger_time,omitempty" url:"action.email.include.trigger_time"`
	ActionEmailIncludeViewLink                         FlexInt      `json:"action.email.include.view_link,omitempty" url:"action.email.include.view_link"`
	ActionEmailInline                                  *bool        `json:"action.email.inline,omitempty" url:"action.email.inline,omitempty"`
	ActionEmailMailserver                              string       `json:"action.email.mailserver,omitempty" url:"action.email.mailserver,omitempty"`
	ActionEmailMaxResults                              int          `json:"action.email.maxresults,omitempty" url:"action.email.maxresults,omitempty"`
	ActionEmailMaxTime                                 string       `json:"action.email.maxtime,omitempty" url:"action.email.maxtime,omitempty"`
	ActionEmailMessageAlert                            string       `json:"action.email.message.alert,omitempty" url:"action.email.message.alert,omitempty"`
	ActionEmailMessageReport                           string       `json:"action.email.message.report,omitempty" url:"action.email.message.report,omitempty"`
	ActionEmailPDFView                                 string       `json:"action.email.pdfview,omitempty" url:"action.email.pdfview,omitempty"`
	ActionEmailPreprocessResults                       string       `json:"action.email.preprocess_results,omitempty" url:"action.email.preprocess_results,omitempty"`
	ActionEmailReportCIDFontList                       string       `json:"action.email.reportCIDFontList,omitempty" url:"action.email.reportCIDFontList,omitempty"`
	ActionEmailReportIncludeSplunkLogo                 *FlexBool    `json:"action.email.reportIncludeSplunkLogo,omitempty" url:"action.email.reportIncludeSplunkLogo,omitempty"`
	ActionEmailReportPaperOrientation                  string       `json:"action.email.reportPaperOrientation,omitempty" url:"action.email.reportPaperOrientation,omitempty"`
	ActionEmailReportPaperSize                         string       `json:"action.email.reportPaperSize,omitempty" url:"action.email.reportPaperSize,omitempty"`
	ActionEmailReportServerEnabled                     *bool        `json:"action.email.reportServerEnabled,omitempty" url:"action.email.reportServerEnabled,omitempty"`
	ActionEmailReportServerURL                         string       `json:"action.email.reportServerURL,omitempty" url:"action.email.reportServerURL,omitempty"`
	ActionEmailSendCSV                                 FlexInt      `json:"action.email.sendcsv,omitempty" url:"action.email.sendcsv,omitempty"`
	ActionEmailSendPDF                                 *bool        `json:"action.email.sendpdf,omitempty" url:"action.email.sendpdf,omitempty"`
	ActionEmailSendResults                             *bool        `json:"action.email.sendresults,omitempty" url:"action.email.sendresults,omitempty"`
	ActionEmailSubject                                 string       `json:"action.email.subject,omitempty" url:"action.email.subject,omitempty"`
	ActionEmailTo                                      string       `json:"action.email.to,omitempty" url:"action.email.to,omitempty"`
	ActionEmailTrackAlert                              *bool        `json:"action.email.track_alert,omitempty" url:"action.email.track_alert,omitempty"`
	ActionEmailTTL                                     string       `json:"action.email.ttl,omitempty" url:"action.email.ttl,omitempty"`
	ActionEmailUseSSL                                  *bool        `json:"action.email.use_ssl,omitempty" url:"action.email.use_ssl,omitempty"`
	ActionEmailUseTLS                                  *bool        `json:"action.email.use_tls,omitempty" url:"action.email.use_tls,omitempty"`
	ActionEmailWidthSortColumns                        *bool        `json:"action.email.width_sort_columns,omitempty" url:"action.email.width_sort_columns,omitempty"`
	ActionPagerdutyIntegrationURL                      string       `json:"action.pagerduty.param.integration_url,omitempty" url:"action.pagerduty.param.integration_url,omitempty"`
	ActionPagerdutyIntegrationURLOverride              string       `json:"action.pagerduty.param.integration_url_override,omitempty" url:"action.pagerduty.param.integration_url_override,omitempty"`
	ActionPagerdutyParamCustDetails                    string       `json:"action.pagerduty.param.custom_details,omitempty" url:"action.pagerduty.param.custom_details,omitempty"`
	ActionPagerdutyParamIntKey                         string       `json:"action.pagerduty.param.integration_key,omitempty" url:"action.pagerduty.param.integration_key,omitempty"`
	ActionPagerdutyParamIntKeyOverride                 string       `json:"action.pagerduty.param.integration_key_override,omitempty" url:"action.pagerduty.param.integration_key_override,omitempty"`
	ActionPopulateLookup                               *bool        `json:"action.populate_lookup,omitempty" url:"action.populate_lookup,omitempty"`
	ActionPopulateLookupCommand                        string       `json:"action.populate_lookup.command,omitempty" url:"action.populate_lookup.command,omitempty"`
	ActionPopulateLookupDest                           string       `json:"action.populate_lookup.dest,omitempty" url:"action.populate_lookup.dest,omitempty"`
	ActionPopulateLookupHostname                       string       `json:"action.populate_lookup.hostname,omitempty" url:"action.populate_lookup.hostname,omitempty"`
	ActionPopulateLookupMaxResults                     int          `json:"action.populate_lookup.maxresults,omitempty" url:"action.populate_lookup.maxresults,omitempty"`
	ActionPopulateLookupMaxTime                        FlexDuration `json:"action.populate_lookup.maxtime,omitempty" url:"action.populate_lookup.maxtime,omitempty,omitempty"`
	ActionPopulateLookupTrackAlert                     *bool        `json:"action.populate_lookup.track_alert,omitempty" url:"action.populate_lookup.track_alert,omitempty"`
	ActionPopulateLookupTTL                            string       `json:"action.populate_lookup.ttl,omitempty" url:"action.populate_lookup.ttl,omitempty"`
	ActionRSS                                          *bool        `json:"-" url:"action.rss,omitempty"`
	ActionRSSCommand                                   string       `json:"action.rss.command,omitempty" url:"action.rss.command,omitempty"`
	ActionRSSHostname                                  string       `json:"action.rss.hostname,omitempty" url:"action.rss.hostname,omitempty"`
	ActionRSSMaxResults                                int          `json:"action.rss.maxresults,omitempty" url:"action.rss.maxresults,omitempty"`
	ActionRSSMaxTime                                   FlexDuration `json:"action.rss.maxtime,omitempty" url:"action.rss.maxtime,omitempty"`
	ActionRSSTrackAlert                                *bool        `json:"action.rss.track_alert,omitempty" url:"action.rss.track_alert,omitempty"`
	ActionRSSTTL                                       string       `json:"action.rss.ttl,omitempty" url:"action.rss.ttl,omitempty"`
	ActionScript                                       *bool        `json:"-" url:"action.script,omitempty"`
	ActionScriptCommand                                string       `json:"action.script.command,omitempty" url:"action.script.command,omitempty"`
	ActionScriptFilename                               string       `json:"action.script.filename,omitempty" url:"action.script.filename,omitempty"`
	ActionScriptHostname                               string       `json:"action.script.hostname,omitempty" url:"action.script.hostname,omitempty"`
	ActionScriptMaxResults                             int          `json:"action.script.maxresults,omitempty" url:"action.script.maxresults,omitempty"`
	ActionScriptMaxTime                                FlexDuration `json:"action.script.maxtime,omitempty" url:"action.script.maxtime,omitempty"`
	ActionScriptTrackAlert                             *bool        `json:"action.script.track_alert,omitempty" url:"action.script.track_alert,omitempty"`
	ActionScriptTTL                                    string       `json:"action.script.ttl,omitempty" url:"action.script.ttl,omitempty"`
	ActionSnowEventParamAccount                        string       `json:"action.snow_event.param.account,omitempty" url:"action.snow_event.param.account,omitempty"`
	ActionSnowEventParamNode                           string       `json:"action.snow_event.param.node,omitempty" url:"action.snow_event.param.node,omitempty"`
	ActionSnowEventParamType                           string       `json:"action.snow_event.param.type,omitempty" url:"action.snow_event.param.type,omitempty"`
	ActionSnowEventParamResource                       string       `json:"action.snow_event.param.resource,omitempty" url:"action.snow_event.param.resource,omitempty"`
	ActionSnowEventParamSeverity                       FlexString   `json:"action.snow_event.param.severity,omitempty" url:"action.snow_event.param.severity,omitempty"`
	ActionSnowEventParamDescription                    string       `json:"action.snow_event.param.description,omitempty" url:"action.snow_event.param.description,omitempty"`
	ActionSnowEventParamCiIdentifier                   string       `json:"action.snow_event.param.ci_identifier,omitempty" url:"action.snow_event.param.ci_identifier,omitempty"`
	ActionSnowEventParamCustomFields                   string       `json:"action.snow_event.param.custom_fields,omitempty" url:"action.snow_event.param.custom_fields,omitempty"`
	ActionSnowEventParamAdditionalInfo                 string       `json:"action.snow_event.param.additional_info,omitempty" url:"action.snow_event.param.additional_info,omitempty"`
	ActionSummaryIndex                                 *bool        `json:"action.summary_index,omitempty" url:"action.summary_index,omitempty"`
	ActionSummaryIndexName                             string       `json:"action.summary_index._name,omitempty" url:"action.summary_index._name,omitempty"`
	ActionSummaryIndexCommand                          string       `json:"action.summary_index.command,omitempty" url:"action.summary_index.command,omitempty"`
	ActionSummaryIndexHostname                         string       `json:"action.summary_index.hostname,omitempty" url:"action.summary_index.hostname,omitempty"`
	ActionSummaryIndexInline                           *bool        `json:"action.summary_index.inline,omitempty" url:"action.summary_index.inline,omitempty"`
	ActionSummaryIndexMaxResults                       int          `json:"action.summary_index.maxresults,omitempty" url:"action.summary_index.maxresults,omitempty"`
	ActionSummaryIndexMaxTime                          FlexDuration `json:"action.summary_index.maxtime,omitempty" url:"action.summary_index.maxtime,omitempty"`
	ActionSummaryIndexTrackAlert                       *bool        `json:"action.summary_index.track_alert,omitempty" url:"action.summary_index.track_alert,omitempty"`
	ActionSummaryIndexTTL                              string       `json:"action.summary_index.ttl,omitempty" url:"action.summary_index.ttl,omitempty"`
	ActionLogEvent                                     string       `json:"action.logevent,omitempty" url:"action.logevent"`
	ActionLogEventParamEvent                           string       `json:"action.logevent.param.event" url:"action.logevent.param.event"`
	ActionLogEventParamHost                            string       `json:"action.logevent.param.host,omitempty" url:"action.logevent.param.host"`
	ActionLogEventParamIndex                           string       `json:"action.logevent.param.index,omitempty" url:"action.logevent.param.index"`
	ActionLogEventParamSourceType                      string       `json:"action.logevent.param.sourcetype,omitempty" url:"action.logevent.param.sourcetype"`
	ActionLogEventParamSource                          string       `json:"action.logevent.param.source,omitempty" url:"action.logevent.param.source"`
	ActionCreateXsoarIncident                          string       `json:"action.create_xsoar_incident,omitempty" url:"action.create_xsoar_incident,omitempty"`
	ActionCreateXsoarIncidentParamSendAllServers       string       `json:"action.create_xsoar_incident.param.send_all_servers,omitempty" url:"action.create_xsoar_incident.param.send_all_servers,omitempty"`
	ActionCreateXsoarIncidentParamServerUrl            string       `json:"action.create_xsoar_incident.param.server_url,omitempty" url:"action.create_xsoar_incident.param.server_url,omitempty"`
	ActionCreateXsoarIncidentParamIncidentName         string       `json:"action.create_xsoar_incident.param.incident_name,omitempty" url:"action.create_xsoar_incident.param.incident_name,omitempty"`
	ActionCreateXsoarIncidentParamDetails              string       `json:"action.create_xsoar_incident.param.details,omitempty" url:"action.create_xsoar_incident.param.details,omitempty"`
	ActionCreateXsoarIncidentParamCustomFields         string       `json:"action.create_xsoar_incident.param.custom_fields,omitempty" url:"action.create_xsoar_incident.param.custom_fields,omitempty"`
	ActionCreateXsoarIncidentParamSeverity             string       `json:"action.create_xsoar_incident.param.severity,omitempty" url:"action.create_xsoar_incident.param.severity,omitempty"`
	ActionCreateXsoarIncidentParamOccurred             string       `json:"action.create_xsoar_incident.param.occurred,omitempty" url:"action.create_xsoar_incident.param.occurred,omitempty"`
	ActionCreateXsoarIncidentParamType                 string       `json:"action.create_xsoar_incident.param.type,omitempty" url:"action.create_xsoar_incident.param.type,omitempty"`
	ActionSlackParamAttachment                         string       `json:"action.slack.param.attachment,omitempty" url:"action.slack.param.attachment,omitempty"`
	ActionSlackParamChannel                            string       `json:"action.slack.param.channel,omitempty" url:"action.slack.param.channel,omitempty"`
	ActionSlackParamFields                             string       `json:"action.slack.param.fields,omitempty" url:"action.slack.param.fields,omitempty"`
	ActionSlackParamMessage                            string       `json:"action.slack.param.message,omitempty" url:"action.slack.param.message,omitempty"`
	ActionSlackParamWebhookUrlOverride                 string       `json:"action.slack.param.webhook_url_override,omitempty" url:"action.slack.param.webhook_url_override,omitempty"`
	ActionSlackAppAlertIntegrationParamAutoJoinChannel string       `json:"action.slack_app_alert_integration.param.auto_join_channel,omitempty" url:"action.slack_app_alert_integration.param.auto_join_channel,omitempty"`
	ActionSlackAppAlertIntegrationParamBotUsername     string       `json:"action.slack_app_alert_integration.param.bot_username,omitempty" url:"action.slack_app_alert_integration.param.bot_username,omitempty"`
	ActionSlackAppAlertIntegrationParamChannel         string       `json:"action.slack_app_alert_integration.param.channel,omitempty" url:"action.slack_app_alert_integration.param.channel,omitempty"`
	ActionSlackAppAlertIntegrationParamEmoji           string       `json:"action.slack_app_alert_integration.param.emoji,omitempty" url:"action.slack_app_alert_integration.param.emoji,omitempty"`
	ActionSlackAppAlertIntegrationParamMessage         string       `json:"action.slack_app_alert_integration.param.message,omitempty" url:"action.slack_app_alert_integration.param.message,omitempty"`
	ActionJiraServiceDeskParamAccount                  string       `json:"action.jira_service_desk.param.account,omitempty" url:"action.jira_service_desk.param.account,omitempty"`
	ActionJiraServiceDeskParamJiraProject              string       `json:"action.jira_service_desk.param.jira_project,omitempty" url:"action.jira_service_desk.param.jira_project,omitempty"`
	ActionJiraServiceDeskParamJiraIssueType            string       `json:"action.jira_service_desk.param.jira_issue_type,omitempty" url:"action.jira_service_desk.param.jira_issue_type,omitempty"`
	ActionJiraServiceDeskParamJiraSummary              string       `json:"action.jira_service_desk.param.jira_summary,omitempty" url:"action.jira_service_desk.param.jira_summary,omitempty"`
	ActionJiraServiceDeskParamJiraPriority             string       `json:"action.jira_service_desk.param.jira_priority,omitempty" url:"action.jira_service_desk.param.jira_priority,omitempty"`
	ActionJiraServiceDeskParamJiraDescription          string       `json:"action.jira_service_desk.param.jira_description,omitempty" url:"action.jira_service_desk.param.jira_description,omitempty"`
	ActionJiraServiceDeskParamJiraDedup                string       `json:"action.jira_service_desk.param.jira_dedup,omitempty" url:"action.jira_service_desk.param.jira_dedup,omitempty"`
	ActionJiraServiceDeskParamJiraCustomfields         string       `json:"action.jira_service_desk.param.jira_customfields,omitempty" url:"action.jira_service_desk.param.jira_customfields,omitempty"`
	ActionVictoropsParamMessageType                    string       `json:"action.victorops.param.message_type,omitempty" url:"action.victorops.param.message_type,omitempty"`
	ActionVictoropsParamMonitoringTool                 string       `json:"action.victorops.param.monitoring_tool,omitempty" url:"action.victorops.param.monitoring_tool,omitempty"`
	ActionVictoropsParamEntityId                       string       `json:"action.victorops.param.entity_id,omitempty" url:"action.victorops.param.entity_id,omitempty"`
	ActionVictoropsParamStateMessage                   string       `json:"action.victorops.param.state_message,omitempty" url:"action.victorops.param.state_message,omitempty"`
	ActionVictoropsParamRecordId                       string       `json:"action.victorops.param.record_id,omitempty" url:"action.victorops.param.record_id,omitempty"`
	ActionVictoropsParamRoutingKeyOverride             string       `json:"action.victorops.param.routing_key_override,omitempty" url:"action.victorops.param.routing_key_override,omitempty"`
	ActionVictoropsParamEnableRecovery                 string       `json:"action.victorops.param.enable_recovery,omitempty" url:"action.victorops.param.enable_recovery,omitempty"`
	ActionVictoropsParamPollInterval                   string       `json:"action.victorops.param.poll_interval,omitempty" url:"action.victorops.param.poll_interval,omitempty"`
	ActionVictoropsParamInactivePolls                  string       `json:"action.victorops.param.inactive_polls,omitempty" url:"action.victorops.param.inactive_polls,omitempty"`
	ActionBetterWebhookParamUrl                        string       `json:"action.better_webhook.param.url,omitempty" url:"action.better_webhook.param.url,omitempty"`
	ActionBetterWebhookParamBodyFormat                 string       `json:"action.better_webhook.param.body_format,omitempty" url:"action.better_webhook.param.body_format,omitempty"`
	ActionBetterWebhookParamCredential                 string       `json:"action.better_webhook.param.credential,omitempty" url:"action.better_webhook.param.credential,omitempty"`
	ActionBetterWebhookParamCredentials                string       `json:"action.better_webhook.param.credentials,omitempty" url:"action.better_webhook.param.credentials,omitempty"`
	ActionWebhookParamUrl                              string       `json:"action.webhook.param.url,omitempty" url:"action.webhook.param.url"`
	ActionRunAiagentParamAgentName                     string       `json:"action.run_aiagent.param.agent_name,omitempty" url:"action.run_aiagent.param.agent_name,omitempty"`
	ActionRunAiagentParamPrompt                        string       `json:"action.run_aiagent.param.prompt,omitempty" url:"action.run_aiagent.param.prompt,omitempty"`
	AlertDigestMode                                    *bool        `json:"alert.digest_mode,omitempty" url:"alert.digest_mode,omitempty"`
	AlertExpires                                       string       `json:"alert.expires,omitempty" url:"alert.expires,omitempty"`
	AlertSeverity                                      int          `json:"alert.severity,omitempty" url:"alert.severity,omitempty"`
	AlertSuppress                                      *bool        `json:"alert.suppress,omitempty" url:"alert.suppress,omitempty"`
	AlertSuppressFields                                string       `json:"alert.suppress.fields,omitempty" url:"alert.suppress.fields,omitempty"`
	AlertSuppressPeriod                                string       `json:"alert.suppress.period,omitempty" url:"alert.suppress.period,omitempty"`
	AlertTrack                                         *bool        `json:"alert.track,omitempty" url:"alert.track,omitempty"`
	AlertComparator                                    string       `json:"alert_comparator,omitempty" url:"alert_comparator,omitempty"`
	AlertCondition                                     string       `json:"alert_condition,omitempty" url:"alert_condition,omitempty"`
	AlertThreshold                                     string       `json:"alert_threshold,omitempty" url:"alert_threshold,omitempty"`
	AlertType                                          string       `json:"alert_type,omitempty" url:"alert_type,omitempty"`
	AllowSkew                                          string       `json:"allow_skew,omitempty" url:"allow_skew,omitempty"`
	AutoSummarize                                      *bool        `json:"auto_summarize,omitempty" url:"auto_summarize,omitempty"`
	AutoSummarizeCommand                               string       `json:"auto_summarize.command,omitempty" url:"auto_summarize.command,omitempty"`
	AutoSummarizeCronSchedule                          string       `json:"auto_summarize.cron_schedule,omitempty" url:"auto_summarize.cron_schedule,omitempty"`
	AutoSummarizeDispatchEarliestTime                  string       `json:"auto_summarize.dispatch.earliest_time,omitempty" url:"auto_summarize.dispatch.earliest_time,omitempty"`
	AutoSummarizeDispatchLatestTime                    string       `json:"auto_summarize.dispatch.latest_time,omitempty" url:"auto_summarize.dispatch.latest_time,omitempty"`
	AutoSummarizeDispatchTimeFormat                    string       `json:"auto_summarize.dispatch.time_format,omitempty" url:"auto_summarize.dispatch.time_format,omitempty"`
	AutoSummarizeDispatchTTL                           string       `json:"auto_summarize.dispatch.ttl,omitempty" url:"auto_summarize.dispatch.ttl,omitempty"`
	AutoSummarizeMaxDisabledBuckets                    int          `json:"auto_summarize.max_disabled_buckets,omitempty" url:"auto_summarize.max_disabled_buckets,omitempty"`
	AutoSummarizeMaxSummaryRatio                       float64      `json:"auto_summarize.max_summary_ratio,omitempty" url:"auto_summarize.max_summary_ratio,omitempty"`
	AutoSummarizeMaxSummarySize                        int          `json:"auto_summarize.max_summary_size,omitempty" url:"auto_summarize.max_summary_size,omitempty"`
	AutoSummarizeMaxTime                               FlexInt      `json:"auto_summarize.max_time,omitempty" url:"auto_summarize.max_time,omitempty"`
	AutoSummarizeSuspendPeriod                         string       `json:"auto_summarize.suspend_period,omitempty" url:"auto_summarize.suspend_period,omitempty"`
	AutoSummarizeTimespan                              string       `json:"auto_summarize.timespan,omitempty" url:"auto_summarize.timespan,omitempty"`
	CronSchedule                                       string       `json:"cron_schedule,omitempty" url:"cron_schedule,omitempty"`
	Description                                        string       `json:"description,omitempty" url:"description,omitempty"`
	Disabled                                           *bool        `json:"disabled,omitempty" url:"disabled,omitempty"`
	DispatchBuckets                                    int          `json:"dispatch.buckets,omitempty" url:"dispatch.buckets,omitempty"`
	DispatchEarliestTime                               string       `json:"dispatch.earliest_time,omitempty" url:"dispatch.earliest_time,omitempty"`
	DispatchIndexEarliest                              string       `json:"dispatch.index_earliest,omitempty" url:"dispatch.index_earliest,omitempty"`
	DispatchIndexLatest                                string       `json:"dispatch.index_latest,omitempty" url:"dispatch.index_latest,omitempty"`
	DispatchIndexedRealtime                            *bool        `json:"dispatch.indexedRealtime,omitempty" url:"dispatch.indexedRealtime,omitempty"`
	DispatchIndexedRealtimeOffset                      FlexInt      `json:"dispatch.indexedRealtimeOffset" url:"dispatch.indexedRealtimeOffset,omitempty"`
	DispatchIndexedRealtimeMinspan                     FlexInt      `json:"dispatch.indexedRealtimeMinspan" url:"dispatch.indexedRealtimeMinspan,omitempty"`
	DispatchLatestTime                                 string       `json:"dispatch.latest_time,omitempty" url:"dispatch.latest_time,omitempty"`
	DispatchLookups                                    *bool        `json:"dispatch.lookups,omitempty" url:"dispatch.lookups,omitempty"`
	DispatchMaxCount                                   int          `json:"dispatch.max_count,omitempty" url:"dispatch.max_count,omitempty"`
	DispatchMaxTime                                    int          `json:"dispatch.max_time,omitempty" url:"dispatch.max_time,omitempty"`
	DispatchReduceFreq                                 int          `json:"dispatch.reduce_freq,omitempty" url:"dispatch.reduce_freq,omitempty"`
	DispatchRtBackfill                                 *bool        `json:"dispatch.rt_backfill,omitempty" url:"dispatch.rt_backfill,omitempty"`
	DispatchRtMaximumSpan                              int          `json:"dispatch.rt_maxtimespan" url:"dispatch.rt_maxtimespan,omitempty"`
	DispatchSpawnProcess                               *bool        `json:"dispatch.spawn_process,omitempty" url:"dispatch.spawn_process,omitempty"`
	DispatchTimeFormat                                 string       `json:"dispatch.time_format,omitempty" url:"dispatch.time_format,omitempty"`
	DispatchTTL                                        string       `json:"dispatch.ttl,omitempty" url:"dispatch.ttl,omitempty"`
	DisplayView                                        string       `json:"displayview,omitempty" url:"displayview,omitempty"`
	IsScheduled                                        *bool        `json:"is_scheduled,omitempty" url:"is_scheduled,omitempty"`
	IsVisible                                          *bool        `json:"is_visible,omitempty" url:"is_visible,omitempty"`
	MaxConcurrent                                      int          `json:"max_concurrent,omitempty" url:"max_concurrent,omitempty"`
	NextScheduledTime                                  string       `json:"next_scheduled_time,omitempty" url:"next_scheduled_time,omitempty"`
	QualifiedSearch                                    string       `json:"qualifiedSearch,omitempty" url:"qualifiedSearch,omitempty"`
	RealtimeSchedule                                   *bool        `json:"realtime_schedule,omitempty" url:"realtime_schedule,omitempty"`
	RequestUIDispatchApp                               string       `json:"request.ui_dispatch_app,omitempty" url:"request.ui_dispatch_app,omitempty"`
	RequestUIDispatchView                              string       `json:"request.ui_dispatch_view,omitempty" url:"request.ui_dispatch_view,omitempty"`
	RestartOnSearchPeerAdd                             *bool        `json:"restart_on_searchpeer_add,omitempty" url:"restart_on_searchpeer_add,omitempty"`
	RunOnStartup                                       *bool        `json:"run_on_startup,omitempty" url:"run_on_startup,omitempty"`
	ScheduleWindow                                     string       `json:"schedule_window,omitempty" url:"schedule_window,omitempty"`
	SchedulePriority                                   string       `json:"schedule_priority,omitempty" url:"schedule_priority,omitempty"`
	Search                                             string       `json:"search,omitempty" url:"search,omitempty"`
	VSID                                               string       `json:"vsid,omitempty" url:"vsid,omitempty"`
	WorkloadPool                                       string       `json:"workload_pool,omitempty" url:"workload_pool,omitempty"`
}
