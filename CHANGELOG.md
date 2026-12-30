## Unreleased
* Fix: `splunk_saved_searches` no longer plans a change for whitespace that Splunk does not store (#167). Splunk drops whitespace around a value and turns CRLF into LF, so a heredoc, which ends with a newline, showed as changed with no visible difference. After an update the change appeared only once Splunk had reloaded its configuration, often days later. `search`, `description`, the email messages, and the other message, description, and custom field attributes of alert actions ignore this difference. Whitespace inside a value is still compared

## 1.6.4
* Fix: `splunk_saved_searches` no longer sends `false` for boolean attributes that are not set (#260). A new saved search was created with `realtime_schedule`, `restart_on_searchpeer_add`, `dispatch_spawn_process`, `dispatch_lookups`, `action_summary_index_inline`, `alert_digest_mode`, `action_email_track_alert`, `action_email_width_sort_columns`, `action_script_track_alert`, and `action_email_report_include_splunk_logo` set to `false`, which overrides Splunk's default of `true`. Unset booleans are now omitted so Splunk applies its default; an explicit `false` is still sent. Searches already created by an earlier provider version keep the stored `false` until the attribute is set to `true`. `action_populate_lookup`, `action_rss`, and `action_script` are no longer posted as `false` on every apply

## 1.6.3
* Fix: object names that contain `+` are sent as `%2B` on read, update, delete, and ACL. splunkd treats a bare `+` in a path as a space, so a saved search such as `Test 30+ days` was refreshed as `Test 30  days` and the read after import returned 404 (#246). The same encoding applies to dashboards, `splunk_configs_conf` stanzas, federated indexes and providers, and SAML and ProxySSO groups. A space in those names is still `%20`. Import keeps a bare `+` and `%2B` as a literal plus; encode a space as `%20`
* Fix: `splunk_inputs_monitor`, `splunk_inputs_script`, and `splunk_inputs_tcp_splunktcptoken` encode a literal `+` as well. Slashes and spaces in those names stay on the encoding they already used
* Fix: `splunk_saved_searches` `action_snow_event_param_severity` is a string, so Splunk tokens such as `$result.severity$` are accepted and expanded by Splunk when the alert triggers. Numeric values such as `3` still work and existing state is read as before. `0` is now sent as `"0"`; before, it was dropped. Expressions that compare the attribute to a number (`== 3`) no longer match. An empty value or a boolean `false` from Splunk Cloud is stored as `""`

## 1.6.2
* Fix: `splunk_saved_searches` clears `dispatch_index_earliest` and `dispatch_index_latest` when they are removed from the configuration or set to `null` or `""`. A value set outside Terraform and missing from the configuration is cleared on the next apply

## 1.6.1
* Fix: `splunk_saved_searches` omits modular-alert add-on arguments unless they are set (#256). A default `action.better_webhook.param.body_format` was posted on every create and update, and Splunk returned 400 when that add-on was not installed. Slack and VictorOps defaults were posted the same way. Built-in actions such as email, webhook, and logevent are unchanged. Set an add-on argument in the resource when that add-on should receive it. Existing state that still has the old provider defaults does not plan a change
* Fix: `splunk_data_ui_views` and `splunk_saved_searches` creates on a search head cluster retry while the read back returns 404 or the create returns 409 (an object deleted by a replace still exists on another member), so the apply no longer fails and taints the resource (#243). The ACL call after create uses the object's owner, because the object is still private and `servicesNS/nobody` returns 404. That call retries only a 404. `timeouts { create = "..." }` is one budget for the create, the ACL update, and the read back, and defaults to `1m`. A 400 or 403 from the ACL update fails on the first response
* Fix: `splunk_data_ui_views` and `splunk_saved_searches` deleted outside Terraform are removed from state on refresh after a 404 persists for 15s, so one lagged search head during plan does not drop the resource. A delete that still returns 404 after that same wait succeeds
* Fix: `splunk_saved_searches` with sharing other than `user` are read, deleted, and ACL-updated through the `nobody` namespace, as dashboards already are, so saved searches owned by other users no longer fail with 403
* Fix: `splunk_data_ui_views` and `splunk_saved_searches` updates send the ACL only when `acl` changes. Changing an ACL needs the owner or an admin, so users with write access can now update dashboards and saved searches owned by others

## 1.6.0
* Fix: `splunk_indexes` reads `max_hot_buckets`, `bucket_rebuild_memory_hint`, and `rep_factor` when Splunk returns them as JSON numbers or strings. `max_hot_buckets = 6` stays a number, including when Splunk returns `"auto"` (stored as 3). `bucket_rebuild_memory_hint` still accepts `auto` and sizes such as `16MB`. `rep_factor` still sends `0` and `auto`, and a refresh does not plan a change between them
* Fix: `splunk_indexes` and `splunk_saved_searches` drop state when Splunk no longer has the object, so the next apply recreates an index or saved search deleted outside Terraform
* Fix: HTTP Event Collector `indexes` is stored as a set, so plans ignore order and show only added or removed index names. Existing state is migrated
* Feature: `splunk_admin_proxysso_groups` manages Splunk Enterprise Proxy SSO group-to-role mappings (`admin/ProxySSO-groups`)
* Feature: saved searches can configure Jira Service Desk ticket deduplication with `action_jira_service_desk_param_jira_dedup`
* Fix: `splunk_authorization_roles` lowercases role names in API calls and state. A refresh rewrites a mixed-case id to the role name Splunk stored, so later reads, updates, and deletes find the role

## 1.5.8
* Fix: saved search reads accept Splunk 10 values that are no longer JSON booleans or integers: `action.email.reportIncludeSplunkLogo` (`"1"` / `"0"`), action `maxtime` durations such as `5m`, `auto_summarize.max_time`, and empty `dispatch.indexedRealtimeOffset` / `dispatch.indexedRealtimeMinSpan`
* Fix: saved search reads accept an empty `action.snow_event.param.severity` from the ServiceNow add-on, decoding it as 0 so later fields such as `search` stay in state. A response that still fails to decode is returned as an error
* Feature: `splunk_lookup_table_file` accepts `file_path` for large CSVs. The provider reads the file where Terraform runs and stores a SHA-256 hash of the parsed rows instead of the CSV. `file_contents` remains supported
* Fix: `splunk_configs_conf` keeps `/` in stanza names, so stanzas such as `monitor:///var/log/`, `splunktcp://9997`, and `source::/var/log/...` can be created, imported, updated, and deleted
* Fix: `splunk_configs_conf` reads numeric and boolean values as strings, so `inputs.conf` stanzas no longer fail on `_rcvbuf`. A refresh still lists inherited settings such as `_rcvbuf` for removal; Splunk does not delete those defaults
* Fix: ACL updates escape resource names that end with `/`

## 1.5.7
* Feature: saved searches can configure the Splunk AI Toolkit `run_aiagent` alert action with `action_run_aiagent_param_agent_name` and `action_run_aiagent_param_prompt`
* Fix: `splunk_configs_conf` reads the stanza in its configured ACL namespace, so the same stanza name in another app no longer overwrites `acl.app` or `acl.sharing`
* Fix: saved search create and update send `allow_skew` and `action_email_command`, so configured values persist and plans converge
* Fix: HTTP Event Collector `use_ack` reads Splunk Cloud values returned as a boolean or as `"true"` / `"false"`
* Fix: SAML group names are URL-encoded once, so names with special characters work on read, update, and delete

## 1.5.6
* Feature: Federated Search resources `splunk_federated_providers` and `splunk_federated_indexes`

## 1.5.5
* Security: mark credential attributes (tokens, passwords, webhook URLs, Splunkbase auth/session) as Sensitive so Terraform plan and CLI output redact them

## 1.5.4
* Fix: Splunk Cloud saved search updates that fail on `schedule_priority` — set `ignore_schedule_priority = true` on the resource and omit `schedule_priority` from your config. No change required for Splunk Enterprise.

## 1.5.3
* Fix: release pipeline pins provider binary and artifact names to `terraform-provider-splunk` so installs work with registry address `splunk/splunk` (v1.5.2 release artifacts used incorrect names after the GitHub repo rename)

## 1.5.2
* Fix: saved search `action_email_include_*`, `action_email_send_csv`, and `action_snow_event_param_severity` handle boolean JSON from Splunk Cloud API responses
* Support for namespaced REST import of saved searches and data ui views
* Fix: URL-encode saved search and dashboard names in read, update, delete, and ACL API calls

## 1.5.1
* Fix: generic_acl app ACL updates on Splunk Cloud

## 1.5.0
* New resource: `splunk_saved_event_types` for managing saved event types knowledge objects.
* Fix: saved search `action_email_include_*` fields (results_link, view_link, search, trigger, trigger_time) — removed omitempty from URL parameters so value 0 is sent to Splunk and can be set in config
* Change: saved search `action_email_include_results_link` and `action_email_include_view_link` now default to 1 to match Splunk savedsearches.conf; removed Computed so defaults apply
* Fix: HEC token list uses GET /services/data/inputs/http so tokens are found after create.
* Fix: `splunk_generic_acl` ACL GET for Splunk Cloud vs Enterprise; add provider `acl_get_mode` / env `SPLUNK_ACL_GET_MODE` (`enterprise` default, or `cloud` when required).

## 1.4.36
* Fix: saved search action_email_include_results_link handles 0 value 
* Fix: saved search action_email_include_view_link handles 0 value

## 1.4.35
* Fix: lookup_table_file - handle nil values in file_contents by converting to empty strings before JSON marshaling
* Fix: lookup_table_file - properly URL-encode form parameters in Create/Read/Update operations

## 1.4.34
* Support for Slack alert params in saved_Searches

## 1.4.33
* Support for Victorops params in saved_Searches

## 1.4.32
* Support for Log Event action fields in saved_searches

## 1.4.31
* Fix: URL parsing of Splunk client path

## 1.4.30
* Suppress defaults when planning changes to Jira service desk params

## 1.4.29
* Support ':' and '/' characters in configs_conf stanza name
* Fix: Add retry mechanism to configs_conf acl endpoint

## 1.4.28 
* Support for lookup definition

## 1.4.27
* Support for lookup table files

## 1.4.26
* Fix: Add retry mechanism to dashboard's acl endpoint

## 1.4.25
* Support for customfields in Jira service desk params

## 1.4.24
* Fix goreleaser configuration

## 1.4.23
* Upgrade: golang.org/x/crypto to remediate CVE-2020-928

## 1.4.22
* Fix: Encode name parameter of URI for Admin SAML Groups.

## 1.4.21
* Fix: pagerduty integration key, custom details.

## 1.4.20
* Support for defining pagerduty integration key, custom details.
* Fix: Better error handling for non 20X error codes.

## 1.4.19
* Support for Pager Duty fields in saved_searches

## 1.4.18
* Support for SNOW alert actions
* Prerequisite: Install ServiceNow Addon into Splunk instance.

## 1.4.17
* Support for XSOAR alert actions

## 1.4.16
* Fix incorrect revert in v1.4.15

## 1.4.15
* Support for jira service desk actions in saved_searches

## 1.4.14
* Fix: Omit auto_summarize field in saved_searches when empty

## 1.4.13
* Fix: configs_conf permits underscores in conf filename

## 1.4.12
* Fix: Don't read all searches just to find one search

## 1.4.11
* Fix: Don't read all views just to find one view

## 1.4.10
Role Capabilities are unordered (#95)

## 1.4.9 (Sep 29, 2021)
Handle missing SAML groups (#89)

## 1.4.8 (Aug 23, 2021)
* Added splunk_generic_acl resource

## 1.4.7 (Aug 06, 2021)
* Support for webhook alert action in saved_searches

## 1.4.6 (June 22, 2021)
* Fix:  Adds Cookie handling (fixes #49) (#75)
* Primarily helps with sending subsequent requests to the same SH when SH cluster is enabled with ELB.
* Example: With AWS, `lb_cookie_stickiness_policy` has to configured for requests to be sent to the same SH.

## 1.4.5 (June 14, 2021)
* Fix: Enabling to explicitly set values to roles attributes #76

## 1.4.4 (April 12, 2021)
* Fix: use_ack disable update failure

## 1.4.3 (April 6, 2021)
* Fix: State migration for alert_track #66

## 1.4.2 (April 1, 2021)
* Support to create indexes on Splunk Cloud (Beta)

## 1.4.1 (March 9, 2021)
* Fix: State not accurate w/r/t splunk_saved_searches->alert_track #65

## 1.4.0 (March 9, 2021)
* Data UI Views does not persist permissions on creation #59
* Updated Examples

## 1.3.9 (January 6, 2021)
* Support to create dashboards and views resource #45

## 1.3.8 (January 5, 2021)
* Fix: Unable to create a Metric index (#48)
* Fix: TestAccCreateSplunkIndex is randomly failing (#39)

## 1.3.7 (December 8, 2020)
* Fix: http client overrides default transport and no longer supports environment proxy settings. (#46)

## 1.3.6 (December 8, 2020)
* Fix: Pass HEC token as input with http event collector resource

## 1.3.5 (December 1, 2020)
Add email message field for reports & alerts #38

## 1.3.4 (November 18, 2020)
* Fix: Adding Slack actions to saved_searches resource #33
* Revert go mod path update

## 1.3.3 (November 13, 2020)
* Fix: Fix URL encoding for resource names #32
* Enhancements: Added linting `golangci-lint`
* go mod path update to `github.com/terraform-providers/terraform-provider-splunk`

## 1.3.2 (October 21, 2020)
* Fix: Feature Request for saved search to support additional attributes #24
* Fix: `saved_search` default is_visible to true #3

## 1.3.1 (October 6, 2020)
* Support for admin/SAML-groups API endpoint #23

## 1.3.0 (October 6, 2020)
* Fix: authorization/roles srchIndexesAllowed and srchIndexesDefault should be lists #20
* Fix: Support for saved_search argument dispatch.index_earliest #15
* github action workflow for integration tests
* Additional examples in the examples folder

## 1.2.1 (September 30, 2020)
* Bug fix for authorization header

## 1.2.0 (September 29, 2020)
* Change provider configuration - support for splunk auth token

## 1.1.0 (September 25, 2020)
* Change HTTP inputs resource attribute types (`use_ack` and `use_deployment_server`) to `int`
* Creating examples folder
* Adding AWS firehose + Splunk integration example under `examples/aws`

## 1.0.2 (September 21, 2020)
* Adding Github actions workflow

## 1.0.1 (September 21, 2020)
* Adding CHANGELOG.MD
