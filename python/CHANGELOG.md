# Changelog

## v0.31.24 — 2027-01-01
### Other changes
* `sdk.guardrails.get_guardrails()`: `response` Changed
* `sdk.guardrails.update_guardrails()`:
  * `request.guardrails[]` Changed
  * `response.guardrails[]` Changed
* `sdk.guardrails.list_guardrails_policies()`: `response` Changed
* `sdk.guardrails.get_cluster_default_guardrails()`: `response.guardrails[]` Changed
* `sdk.guardrails.update_cluster_default_guardrails()`:
  * `request.guardrails[]` Changed
  * `response.guardrails[]` Changed
* `sdk.guardrails.reset_cluster_default_guardrails()`: `response.guardrails[]` Changed
* `sdk.guardrails.get_guardrails_resource_policy()`: `response.policy.guardrails[]` Changed
* `sdk.guardrails.update_guardrails_resource_policy()`:
  * `request.guardrails[]` Changed
  * `response.policy.guardrails[]` Changed

## v0.31.23 — 2026-12-31
### Other changes
* `sdk.audit.export_cases()`: `response.[].harm_categories` Added
* `sdk.audit.export_case()`: `response.safety_review.harm_categories` Added

## v0.31.22 — 2026-12-31
### Other changes
* `sdk.compute_secrets.rotate_compute_secret()`: `request.expires_at` Changed

## v0.31.21 — 2026-12-31
### Other changes
* `sdk.llm.models.add_catalog_entry()`: `request.decision_capabilities.input_overflow` Added
* `sdk.llm.models.update_catalog_entry()`: `request.decision_capabilities.input_overflow` Added

## v0.31.20 — 2026-12-31
### Other changes
* `sdk.llm.models.get_quota()`: `response.request_limits` Added

## v0.31.19 — 2026-12-31
No SDK method changes.

## v0.31.18 — 2026-12-31
### Other changes
* `sdk.llm.config_versions.list()`: Added
* `sdk.llm.config_versions.restore()`: Added
* `sdk.llm.prompts.restore_version()`: Added
* `sdk.llm.evals.update_suite()`: `request.active_version` Added
* `sdk.llm.prompts.create()`: `response.version.restored_from` Added
* `sdk.llm.prompts.create_version()`: `response.restored_from` Added
* `sdk.llm.prompts.list_versions()`: `response.data[].restored_from` Added
* `sdk.llm.prompts.get_version()`: `response.restored_from` Added

## v0.31.17 — 2026-12-31
### Other changes
* `sdk.compute_catalog.list_compute_offers()`: `response.data[].gpu_quota` Added

## v0.31.16 — 2026-12-31
### Other changes
* `sdk.llm.models.list_unpriced_models()`: Added

## v0.31.15 — 2026-12-31
### Other changes
* `sdk.agents.list_function_tool_versions()`: `error.status[503]` Added
* `sdk.agents.list_open_api_tool_set_versions()`: `error.status[503]` Added

## v0.31.14 — 2026-12-31
### Other changes
* `sdk.agents.list_agents()`: `response.data[].routing_policy` Added
* `sdk.agents.create_agent()`:
  * `request.routing_policy` Added
  * `response.routing_policy` Added
* `sdk.agents.get_agent()`: `response.routing_policy` Added
* `sdk.agents.update_agent()`:
  * `request.routing_policy` Added
  * `response.routing_policy` Added
* `sdk.agents.restore_agent()`: `response.routing_policy` Added
* `sdk.agent_versions.list_agent_versions()`: `response.data[].routing_policy` Added
* `sdk.agent_versions.get_agent_version()`: `response.routing_policy` Added
* `sdk.agent_versions.rollback_agent_version()`: `response.routing_policy` Added

## v0.31.13 — 2026-12-31
### Other changes
* `sdk.llm.responses.create()`: `request.routing_policy` Added

## v0.31.12 — 2026-12-31
No SDK method changes.

## v0.31.11 — 2026-12-31
### Other changes
* `sdk.llm.evals.update_run()`: Added

## v0.31.10 — 2026-12-31
### Other changes
* `sdk.sandbox.network_policies.list_versions()`: Added
* `sdk.sandbox.network_policies.restore_version()`: Added
* `sdk.sandbox.resource_policies.list_versions()`: Added
* `sdk.sandbox.resource_policies.restore_version()`: Added

## v0.31.9 — 2026-12-31
### Other changes
* `sdk.auth.orgs.list_role_versions()`: Added
* `sdk.auth.orgs.restore_role_version()`: Added
* `sdk.auth.orgs.list_inbound_rules_versions()`: Added
* `sdk.auth.orgs.restore_inbound_rules_version()`: Added

## v0.31.8 — 2026-12-31
### Other changes
* `sdk.budgets.list_versions()`: Added
* `sdk.budgets.restore_version()`: Added
* `sdk.budgets.list()`: `response.data[]` Changed
* `sdk.budgets.get_org()`: `response.data[]` Changed
* `sdk.budgets.set_org()`: `response` Changed
* `sdk.budgets.get_api_key()`: `response.data[]` Changed
* `sdk.budgets.set_api_key()`: `response` Changed
* `sdk.budgets.get_user()`: `response.data[]` Changed
* `sdk.budgets.set_user()`: `response` Changed
* `sdk.budgets.get_team()`: `response.data[]` Changed
* `sdk.budgets.set_team()`: `response` Changed
* `sdk.budgets.get_external_user()`: `response.data[]` Changed
* `sdk.budgets.set_external_user()`: `response` Changed
* `sdk.budgets.get_user_default()`: `response.data[]` Changed
* `sdk.budgets.set_user_default()`: `response` Changed
* `sdk.budgets.get_team_default()`: `response.data[]` Changed
* `sdk.budgets.set_team_default()`: `response` Changed
* `sdk.budgets.get_external_user_default()`: `response.data[]` Changed
* `sdk.budgets.set_external_user_default()`: `response` Changed

## v0.31.7 — 2026-12-30
No SDK method changes.

## v0.31.6 — 2026-12-30
### Other changes
* `sdk.audit.list_streams()`: Added
* `sdk.audit.create_stream()`: Added
* `sdk.audit.get_stream()`: Added
* `sdk.audit.update_stream()`: Added
* `sdk.audit.delete_stream()`: Added
* `sdk.audit.test_stream()`: Added

## v0.31.5 — 2026-12-30
### Other changes
* `sdk.agents.list_function_tool_versions()`: Added
* `sdk.agents.restore_function_tool_version()`: Added
* `sdk.agents.list_open_api_tool_set_versions()`: Added
* `sdk.agents.restore_open_api_tool_set_version()`: Added
* `sdk.agent_versions.list_agent_versions()`: `response.data[].created_by` Added
* `sdk.agent_versions.get_agent_version()`: `response.created_by` Added

## v0.31.4 — 2026-12-29
### Other changes
* `sdk.llm.evals.create_suite_version()`: `response.created_by` Added
* `sdk.llm.evals.list_suite_versions()`: `response.data[].created_by` Added
* `sdk.llm.evals.get_suite_version()`: `response.created_by` Added
* `sdk.llm.prompts.create()`: `response.version.created_by` Added
* `sdk.llm.prompts.create_version()`: `response.created_by` Added
* `sdk.llm.prompts.list_versions()`: `response.data[].created_by` Added
* `sdk.llm.prompts.get_version()`: `response.created_by` Added
* `sdk.llm.skills.create_version()`: `response.created_by` Added
* `sdk.llm.skills.list_versions()`: `response.data[].created_by` Added
* `sdk.llm.skills.get_version()`: `response.created_by` Added

## v0.31.3 — 2026-12-29
No SDK method changes.

## v0.31.2 — 2026-12-28
### Other changes
* `sdk.guardrails.get_cluster_default_guardrails()`: `response` Changed
* `sdk.guardrails.update_cluster_default_guardrails()`: `response` Changed
* `sdk.guardrails.reset_cluster_default_guardrails()`: `response` Changed

## v0.31.1 — 2026-12-28
### Other changes
* `sdk.audit.list_security_events()`: Added
* `sdk.audit.export_security_events()`: Added

## v0.31.0 — 2026-12-28
### ⚠️ Breaking changes
* `sdk.audit.download_export()`: `response.[]` Changed

## v0.30.16 — 2026-12-28
### Other changes
* `sdk.llm.models.list()`: `request` Changed

## v0.30.15 — 2026-12-28
### Other changes
* `sdk.auth.orgs.get_end_user_identity()`: Added
* `sdk.auth.orgs.update_end_user_identity()`: Added
* `sdk.auth.api_keys.create()`:
  * `request.body.refuse_on_behalf_of_header` Added
  * `response.refuse_on_behalf_of_header` Added
* `sdk.auth.api_keys.list()`: `response.[].refuse_on_behalf_of_header` Added
* `sdk.auth.api_keys.update()`:
  * `request.body.refuse_on_behalf_of_header` Added
  * `response.refuse_on_behalf_of_header` Added
* `sdk.auth.service_accounts.list_api_keys()`: `response.[].refuse_on_behalf_of_header` Added
* `sdk.auth.service_accounts.update_api_key()`: `request.refuse_on_behalf_of_header` Added
* `sdk.auth.cluster.accept_invite()`: `response.api_key.refuse_on_behalf_of_header` Added

## v0.30.14 — 2026-12-28
No SDK method changes.

## v0.30.13 — 2026-12-28
### Other changes
* `sdk.audit.list_changes()`: Added
* `sdk.audit.export_changes()`: Added

## v0.30.12 — 2026-12-23
No SDK method changes.

## v0.30.11 — 2026-12-22
### Other changes
* `sdk.agents.list_agent_inventory()`: Added
* `sdk.agents.assign_agent_inventory_governance()`: Added

## v0.30.10 — 2026-12-22
No SDK method changes.

## v0.30.9 — 2026-12-22
### Other changes
* `sdk.agents.list_agent_permissions()`: Added
* `sdk.agents.create_agent_permission()`: Added
* `sdk.agents.delete_agent_permission()`: Added
* `sdk.agents.list_function_tool_permissions()`: Added
* `sdk.agents.create_function_tool_permission()`: Added
* `sdk.agents.delete_function_tool_permission()`: Added
* `sdk.agents.list_open_api_tool_set_permissions()`: Added
* `sdk.agents.create_open_api_tool_set_permission()`: Added
* `sdk.agents.delete_open_api_tool_set_permission()`: Added

## v0.30.8 — 2026-12-22
### Other changes
* `sdk.agents.list_open_api_tool_sets()`: `response.data[].definition` Changed
* `sdk.agents.import_open_api_tool_set()`:
  * `request` Changed
  * `response.definition` Changed
* `sdk.agents.get_open_api_tool_set()`: `response.definition` Changed
* `sdk.agents.reimport_open_api_tool_set()`:
  * `request` Changed
  * `response.definition` Changed

## v0.30.7 — 2026-12-22
### Other changes
* `sdk.llm.responses.create()`:
  * `request.tools[].union(OpenApiToolDefinition)` Changed
  * `response` Changed
* `sdk.llm.responses.list()`: `response.data[].tools[].union(OpenApiToolDefinition)` Changed
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.tools[].union(OpenApiToolDefinition)` Changed
* `sdk.llm.responses.cancel()`: `response.tools[].union(OpenApiToolDefinition)` Changed
* `sdk.llm.speech.livekit_token()`: `request.llm.tools[].union(OpenApiToolDefinition)` Changed

## v0.30.6 — 2026-12-22
### Other changes
* `sdk.agent_runs.get_agent_run_response_id()`: Added

## v0.30.5 — 2026-12-22
### Other changes
* `sdk.agents.list_agents()`: `response.data[].tools[].union(class (7)).container.union(class (1)).network_policy` Added
* `sdk.agents.create_agent()`:
  * `request.tools[].union(class (7)).container.union(class (1)).network_policy` Added
  * `response.tools[].union(class (7)).container.union(class (1)).network_policy` Added
* `sdk.agents.get_agent()`: `response.tools[].union(class (7)).container.union(class (1)).network_policy` Added
* `sdk.agents.update_agent()`:
  * `request.tools[].union(class (7)).container.union(class (1)).network_policy` Added
  * `response.tools[].union(class (7)).container.union(class (1)).network_policy` Added
* `sdk.agents.restore_agent()`: `response.tools[].union(class (7)).container.union(class (1)).network_policy` Added
* `sdk.agent_versions.list_agent_versions()`: `response.data[].tools[].union(class (7)).container.union(class (1)).network_policy` Added
* `sdk.agent_versions.get_agent_version()`: `response.tools[].union(class (7)).container.union(class (1)).network_policy` Added
* `sdk.agent_versions.rollback_agent_version()`: `response.tools[].union(class (7)).container.union(class (1)).network_policy` Added

## v0.30.4 — 2026-12-22
### Other changes
* `sdk.llm.responses.create()`:
  * `request.tools[].union(CodeInterpreterToolRequest).container.union(class (1)).network_policy` Added
  * `response` Changed
* `sdk.llm.responses.list()`: `response.data[].tools[].union(CodeInterpreterToolDefinition).container.union(CodeInterpreterContainerAuto).network_policy` Added
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.tools[].union(CodeInterpreterToolDefinition).container.union(CodeInterpreterContainerAuto).network_policy` Added
* `sdk.llm.responses.cancel()`: `response.tools[].union(CodeInterpreterToolDefinition).container.union(CodeInterpreterContainerAuto).network_policy` Added
* `sdk.llm.speech.livekit_token()`: `request.llm.tools[].union(CodeInterpreterToolRequest).container.union(class (1)).network_policy` Added

## v0.30.3 — 2026-12-22
### Other changes
* `sdk.agents.create_function_tool()`: `error` Changed
* `sdk.agents.import_open_api_tool_set()`: `error.status[503]` Added
* `sdk.agents.create_agent()`: `error.status[503]` Added

## v0.30.2 — 2026-12-22
### Other changes
* `sdk.llm.models.list()`: `response.data[].hosting_type` Added
* `sdk.llm.models.get()`: `response.hosting_type` Added
* `sdk.llm.models.add_catalog_entry()`: `request.model_card.hosting_type` Added
* `sdk.llm.models.update_catalog_entry()`: `request.model_card.hosting_type` Added

## v0.30.1 — 2026-12-22
### Other changes
* `sdk.sandbox.create()`: `response.session` Changed
* `sdk.sandbox.list()`: `response.[]` Changed
* `sdk.sandbox.get()`: `response` Changed
* `sdk.sandbox.terminate()`: `response.session` Changed

## v0.30.0 — 2026-12-21
### ⚠️ Breaking changes
* `sdk.agent_connectors.list_agent_connectors()`: `response.data[].slack_setup` Changed
* `sdk.agent_connectors.create_agent_connector()`: `response.slack_setup` Changed
* `sdk.agent_connectors.get_agent_connector()`: `response.slack_setup` Changed
* `sdk.agent_connectors.update_agent_connector_access()`:
  * `request` Changed
  * `response.slack_setup` Changed
* `sdk.agent_connectors.activate_agent_connector()`: `response.slack_setup` Changed

## v0.29.6 — 2026-12-21
### Other changes
* `sdk.llm.models.list()`: `response.data[].metadata` Added
* `sdk.llm.models.get()`: `response.metadata` Added
* `sdk.llm.models.add_catalog_entry()`: `request.model_card.metadata` Added
* `sdk.llm.models.update_catalog_entry()`: `request.model_card.metadata` Added

## v0.29.5 — 2026-12-21
No SDK method changes.

## v0.29.4 — 2026-12-20
### Other changes
* `sdk.tracking.experiments.restore()`: Added

## v0.29.3 — 2026-12-18
### Other changes
* `sdk.repos.delete()`: `error.status[503]` Added
* `sdk.repos.get()`: `error.status[503]` Added
* `sdk.repos.update()`: `error.status[503]` Added
* `sdk.repos.tags.list()`: `error.status[503]` Added
* `sdk.repos.tags.delete()`: `error.status[503]` Added

## v0.29.2 — 2026-12-18
### Other changes
* `sdk.agent_triggers.list_agent_triggers()`: Added
* `sdk.agent_triggers.create_agent_trigger()`: Added
* `sdk.agent_triggers.get_agent_trigger()`: Added
* `sdk.agent_triggers.update_agent_trigger()`: Added
* `sdk.agent_triggers.delete_agent_trigger()`: Added
* `sdk.agent_triggers.pause_agent_trigger()`: Added
* `sdk.agent_triggers.resume_agent_trigger()`: Added
* `sdk.agent_triggers.rotate_agent_trigger_secret()`: Added

## v0.29.1 — 2026-12-18
### Other changes
* `sdk.auth.cluster.get_org_defaults()`: Added
* `sdk.auth.cluster.update_org_defaults()`: Added

## v0.29.0 — 2026-12-18
No SDK method changes.

## v0.28.1 — 2026-12-18
No SDK method changes.

## v0.28.0 — 2026-12-18
### ⚠️ Breaking changes
* `sdk.auth.api_keys.exchange_token()`: `error` Changed
### Other changes
* `sdk.gdpr.org_purges.list()`: Added
* `sdk.gdpr.org_purges.get()`: Added

## v0.27.2 — 2026-12-18
No SDK method changes.

## v0.27.1 — 2026-12-18
### Other changes
* `sdk.auth.orgs.list_sso_providers()`: Added
* `sdk.auth.orgs.get_sso_provider()`: Added
* `sdk.auth.orgs.register_sso_provider()`: Added
* `sdk.auth.orgs.update_sso_provider_credentials()`: Added
* `sdk.auth.orgs.delete_sso_provider()`: Added
* `sdk.auth.orgs.request_sso_domain_verification()`: Added
* `sdk.auth.orgs.verify_sso_domain()`: Added
* `sdk.auth.scim.get()`: Added
* `sdk.auth.scim.connect()`: Added
* `sdk.auth.scim.update_mappings()`: Added
* `sdk.auth.scim.disconnect()`: Added
* `sdk.auth.scim.create_token()`: Added
* `sdk.auth.scim.revoke_token()`: Added

## v0.27.0 — 2026-12-18
### ⚠️ Breaking changes
* `sdk.audit.export_cases()`: `response.[]` Changed

## v0.26.5 — 2026-12-18
### Other changes
* `sdk.audit.export_case()`: `response` Changed

## v0.26.4 — 2026-12-17
### Other changes
* `sdk.agents.create_agent()`: `error.status[422]` Added
* `sdk.agents.update_agent()`: `error.status[422]` Added

## v0.26.3 — 2026-12-17
### Other changes
* `sdk.agent_connectors.create_slack_setup_link()`: Added
* `sdk.agent_connectors.create_agent_connector()`: `request.body.union(slack)` Changed
* `sdk.agent_connectors.update_agent_connector_access()`: `request` Changed

## v0.26.2 — 2026-12-17
### Other changes
* `sdk.llm.audio.transcribe()`: `error.status[429]` Added
* `sdk.llm.chat.create_chat()`: `error.status[429]` Added
* `sdk.llm.chat.stream()`: `error.status[429]` Added
* `sdk.llm.embeddings.embed()`: `error.status[429]` Added
* `sdk.llm.images.create()`: `error.status[429]` Added
* `sdk.llm.responses.create()`: `error.status[429]` Added
* `sdk.llm.responses.compact()`: `error.status[429]` Added
* `sdk.llm.speech.transcribe()`: `error.status[429]` Added
* `sdk.llm.speech.speak()`: `error.status[429]` Added
* `sdk.llm.speech.speak_streaming()`: `error.status[429]` Added
* `sdk.llm.classify.classify()`: `error.status[429]` Added
* `sdk.llm.extract.extract()`: `error.status[429]` Added
* `sdk.llm.extract.extract_with_schema()`: `error.status[429]` Added
* `sdk.llm.vector_stores.create()`: `error.status[409]` Added
* `sdk.llm.vector_stores.create_file()`: `error.status[409]` Added
* `sdk.llm.vector_stores.create_file_batch()`: `error.status[409]` Added

## v0.26.1 — 2026-12-17
No SDK method changes.

## v0.26.0 — 2026-12-17
### ⚠️ Breaking changes
* `sdk.llm.usage.completions()`: `response.data[].results[]` Changed
* `sdk.llm.usage.responses()`: `response.data[].results[]` Changed
### Other changes
* `sdk.llm.batches.create()`: `error.status[400]` Added
* `sdk.llm.chat.create_chat()`: `error` Changed
* `sdk.llm.chat.stream()`: `error` Changed
* `sdk.llm.files.delete()`: `error` Changed
* `sdk.llm.responses.create()`: `error` Changed
* `sdk.llm.speech.speak()`: `error.status[400]` Added
* `sdk.llm.speech.speak_streaming()`: `error.status[400]` Added
* `sdk.llm.vector_stores.update()`: `error.status[400]` Added

## v0.25.25 — 2026-12-17
No SDK method changes.

## v0.25.24 — 2026-12-16
No SDK method changes.

## v0.25.23 — 2026-12-16
### Other changes
* `sdk.agent_connectors.move_agent_conversation()`: Added
* `sdk.agent_schedules.list_agent_schedules()`: `response.data[].deliver_to_channel` Added
* `sdk.agent_schedules.create_agent_schedule()`:
  * `request.deliver_to_channel` Added
  * `response.deliver_to_channel` Added
* `sdk.agent_schedules.get_agent_schedule()`: `response.deliver_to_channel` Added
* `sdk.agent_schedules.update_agent_schedule()`: `response.deliver_to_channel` Added
* `sdk.agent_schedules.pause_agent_schedule()`: `response.deliver_to_channel` Added
* `sdk.agent_schedules.resume_agent_schedule()`: `response.deliver_to_channel` Added

## v0.25.22 — 2026-12-16
No SDK method changes.

## v0.25.21 — 2026-12-16
No SDK method changes.

## v0.25.20 — 2026-12-16
### Other changes
* `sdk.sandbox.list_browser_files()`: Added
* `sdk.sandbox.download_browser_file()`: Added
* `sdk.sandbox.upload_browser_file()`: Added
* `sdk.sandbox.delete_browser_file()`: Added

## v0.25.19 — 2026-12-16
No SDK method changes.

## v0.25.18 — 2026-12-16
No SDK method changes.

## v0.25.17 — 2026-12-15
### Other changes
* `sdk.auth.apps.list()`: `response.apps[].description` Added
* `sdk.auth.apps.create()`:
  * `request.description` Added
  * `response.app.description` Added
* `sdk.auth.apps.get()`: `response.app.description` Added
* `sdk.auth.apps.update()`:
  * `request.description` Added
  * `response.app.description` Added
* `sdk.auth.apps.submit()`: `response.app.description` Added
* `sdk.auth.apps.catalog()`: `response.apps[].description` Added
* `sdk.auth.apps.list_subscriptions()`: `response.apps[].description` Added
* `sdk.auth.apps.subscribe()`: `response.app.description` Added
* `sdk.auth.cluster.list_apps()`: `response.apps[].description` Added
* `sdk.auth.cluster.get_app()`: `response.app.description` Added
* `sdk.auth.cluster.approve_app()`: `response.app.description` Added
* `sdk.auth.cluster.reject_app()`: `response.app.description` Added
* `sdk.auth.cluster.suspend_app()`: `response.app.description` Added
* `sdk.auth.cluster.unsuspend_app()`: `response.app.description` Added

## v0.25.16 — 2026-12-15
No SDK method changes.

## v0.25.15 — 2026-12-15
No SDK method changes.

## v0.25.14 — 2026-12-15
No SDK method changes.

## v0.25.13 — 2026-12-15
No SDK method changes.

## v0.25.12 — 2026-12-15
### Other changes
* `sdk.auth.apps.catalog()`: Added
* `sdk.auth.apps.list_subscriptions()`: Added
* `sdk.auth.apps.subscribe()`: Added
* `sdk.auth.apps.unsubscribe()`: Added

## v0.25.11 — 2026-12-15
No SDK method changes.

## v0.25.10 — 2026-12-15
No SDK method changes.

## v0.25.9 — 2026-12-14
No SDK method changes.

## v0.25.8 — 2026-12-14
### Other changes
* `sdk.agent_connectors.list_agent_connectors()`:
  * `request` Changed
  * `response` Changed
* `sdk.agent_connectors.create_agent_connector()`:
  * `request` Changed
  * `response.usage` Added
* `sdk.agent_connectors.get_agent_connector()`: `response.usage` Added
* `sdk.agent_connectors.update_agent_connector_access()`:
  * `request.bot_setup.signups_closed` Added
  * `response.usage` Added
* `sdk.agent_connectors.delete_agent_connector()`: `error.status[409]` Added
* `sdk.agent_connectors.activate_agent_connector()`:
  * `request.required_scopes` Added
  * `response.usage` Added

## v0.25.7 — 2026-12-14
### Other changes
* `sdk.llm.conversations.get_permission()`: `response` Changed
* `sdk.llm.files.get_permission()`: `response` Changed
* `sdk.llm.responses.get_permission()`: `response` Changed
* `sdk.llm.skills.get_permission()`: `response` Changed
* `sdk.llm.vector_stores.get_permission()`: `response` Changed

## v0.25.6 — 2026-12-14
No SDK method changes.

## v0.25.5 — 2026-12-14
No SDK method changes.

## v0.25.4 — 2026-12-14
### Other changes
* `sdk.auth.apps.list()`: Added
* `sdk.auth.apps.create()`: Added
* `sdk.auth.apps.get()`: Added
* `sdk.auth.apps.update()`: Added
* `sdk.auth.apps.delete()`: Added
* `sdk.auth.apps.submit()`: Added
* `sdk.auth.apps.rotate_secret()`: Added
* `sdk.auth.cluster.list_apps()`: Added
* `sdk.auth.cluster.get_app()`: Added
* `sdk.auth.cluster.approve_app()`: Added
* `sdk.auth.cluster.reject_app()`: Added
* `sdk.auth.cluster.suspend_app()`: Added
* `sdk.auth.cluster.unsuspend_app()`: Added
* `sdk.auth.cluster.delete_app()`: Added

## v0.25.3 — 2026-12-12
No SDK method changes.

## v0.25.2 — 2026-12-11
No SDK method changes.

## v0.25.1 — 2026-12-10
### Other changes
* `sdk.agent_connectors.create_agent_connector()`: `request.body.union(telegram)` Changed
* `sdk.agent_connectors.update_agent_connector_access()`: `request` Changed

## v0.25.0 — 2026-12-10
### ⚠️ Breaking changes
* `sdk.llm.audio.transcribe()`: `request.x_app_id` Removed
* `sdk.llm.batches.create()`: `request.x_app_id` Removed
* `sdk.llm.batches.list()`: `request.x_app_id` Removed
* `sdk.llm.batches.get()`: `request.x_app_id` Removed
* `sdk.llm.batches.cancel()`: `request.x_app_id` Removed
* `sdk.llm.chat.create_chat()`: `request.x_app_id` Removed
* `sdk.llm.chat.stream()`: `request.x_app_id` Removed
* `sdk.llm.conversations.create()`: `request.x_app_id` Removed
* `sdk.llm.conversations.list()`: `request.x_app_id` Removed
* `sdk.llm.conversations.get()`: `request.x_app_id` Removed
* `sdk.llm.conversations.update()`: `request.x_app_id` Removed
* `sdk.llm.conversations.delete()`: `request.x_app_id` Removed
* `sdk.llm.conversations.list_items()`: `request.x_app_id` Removed
* `sdk.llm.conversations.create_items()`: `request.x_app_id` Removed
* `sdk.llm.conversations.delete_items()`: `request.x_app_id` Removed
* `sdk.llm.conversations.get_item()`: `request.x_app_id` Removed
* `sdk.llm.conversations.delete_item()`: `request.x_app_id` Removed
* `sdk.llm.conversations.list_permissions()`: `request.x_app_id` Removed
* `sdk.llm.conversations.create_permission()`: `request.x_app_id` Removed
* `sdk.llm.conversations.get_permission()`: `request.x_app_id` Removed
* `sdk.llm.conversations.delete_permission()`: `request.x_app_id` Removed
* `sdk.llm.embeddings.list_models()`: `request.x_app_id` Removed
* `sdk.llm.embeddings.embed()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_error_analysis()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_error_analyses()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_error_analysis()`: `request.x_app_id` Removed
* `sdk.llm.evals.delete_error_analysis()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_error_analyzers()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_quality_monitor_evaluators()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_all_quality_drift_alerts()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_quality_monitors()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_quality_monitor()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_quality_monitor()`: `request.x_app_id` Removed
* `sdk.llm.evals.update_quality_monitor()`: `request.x_app_id` Removed
* `sdk.llm.evals.delete_quality_monitor()`: `request.x_app_id` Removed
* `sdk.llm.evals.evaluate_quality_monitor()`: `request.x_app_id` Removed
* `sdk.llm.evals.recalibrate_quality_monitor()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_quality_monitor_samples()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_quality_monitor_alerts()`: `request.x_app_id` Removed
* `sdk.llm.evals.update_quality_drift_alert()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_builtin_evaluators()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_red_team_catalog()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_red_team_suite()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_suite()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_suites()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_suite()`: `request.x_app_id` Removed
* `sdk.llm.evals.update_suite()`: `request.x_app_id` Removed
* `sdk.llm.evals.delete_suite()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_suite_version()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_suite_versions()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_suite_version()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_suite_shares()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_suite_share()`: `request.x_app_id` Removed
* `sdk.llm.evals.delete_suite_share()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_suite_leaderboard_runs()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_suite_leaderboard()`: `request.x_app_id` Removed
* `sdk.llm.evals.measure_suite_tokens()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_run()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_runs()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_run()`: `request.x_app_id` Removed
* `sdk.llm.evals.delete_run()`: `request.x_app_id` Removed
* `sdk.llm.evals.cancel_run()`: `request.x_app_id` Removed
* `sdk.llm.evals.rerun_failed_samples()`: `request.x_app_id` Removed
* `sdk.llm.evals.retry_failed_run()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_run_overview()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_samples()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_sample_audio()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_sample_trajectory()`: `request.x_app_id` Removed
* `sdk.llm.evals.upload_sample_trajectory()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_artifacts()`: `request.x_app_id` Removed
* `sdk.llm.evals.import_agent_run()`: `request.x_app_id` Removed
* `sdk.llm.evals.append_agent_trials()`: `request.x_app_id` Removed
* `sdk.llm.evals.import_historical_results()`: `request.x_app_id` Removed
* `sdk.llm.evals.create_schedule()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_schedules()`: `request.x_app_id` Removed
* `sdk.llm.evals.get_schedule()`: `request.x_app_id` Removed
* `sdk.llm.evals.update_schedule()`: `request.x_app_id` Removed
* `sdk.llm.evals.delete_schedule()`: `request.x_app_id` Removed
* `sdk.llm.evals.trigger_schedule()`: `request.x_app_id` Removed
* `sdk.llm.evals.list_schedule_runs()`: `request.x_app_id` Removed
* `sdk.llm.feedback.create_completion_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.list_completion_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.get_completion_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.update_completion_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.batch_get_completion_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.create_response_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.list_response_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.get_response_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.update_response_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.batch_get_response_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.export_completion_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.export_response_feedback()`: `request.x_app_id` Removed
* `sdk.llm.feedback.get_response_feedback_stats()`: `request.x_app_id` Removed
* `sdk.llm.feedback.get_completion_feedback_stats()`: `request.x_app_id` Removed
* `sdk.llm.files.upload()`: `request.x_app_id` Removed
* `sdk.llm.files.list()`: `request.x_app_id` Removed
* `sdk.llm.files.get()`: `request.x_app_id` Removed
* `sdk.llm.files.delete()`: `request.x_app_id` Removed
* `sdk.llm.files.content()`: `request.x_app_id` Removed
* `sdk.llm.files.list_permissions()`: `request.x_app_id` Removed
* `sdk.llm.files.create_permission()`: `request.x_app_id` Removed
* `sdk.llm.files.get_permission()`: `request.x_app_id` Removed
* `sdk.llm.files.delete_permission()`: `request.x_app_id` Removed
* `sdk.llm.http_requests.send()`: `request.x_app_id` Removed
* `sdk.llm.images.create()`: `request.x_app_id` Removed
* `sdk.llm.labelling.list_projects()`: `request.x_app_id` Removed
* `sdk.llm.labelling.get_project()`: `request.x_app_id` Removed
* `sdk.llm.labelling.assign_items()`: `request.x_app_id` Removed
* `sdk.llm.labelling.get_queue()`: `request.x_app_id` Removed
* `sdk.llm.labelling.get_review_next()`: `request.x_app_id` Removed
* `sdk.llm.labelling.create_export()`: `request.x_app_id` Removed
* `sdk.llm.labelling.list_exports()`: `request.x_app_id` Removed
* `sdk.llm.labelling.list_export_items()`: `request.x_app_id` Removed
* `sdk.llm.labelling.get_export_schemas()`: `request.x_app_id` Removed
* `sdk.llm.labelling.publish_export()`: `request.x_app_id` Removed
* `sdk.llm.labelling.save_label()`: `request.x_app_id` Removed
* `sdk.llm.labelling.skip_slot()`: `request.x_app_id` Removed
* `sdk.llm.labelling.exclude_item()`: `request.x_app_id` Removed
* `sdk.llm.labelling.restore_item()`: `request.x_app_id` Removed
* `sdk.llm.labelling.review_item()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.create_server()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.list_servers()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.get_server()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.update_server()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.delete_server()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.create_credential()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.list_credentials()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.delete_credential()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.test_server()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.authorize_server_o_auth()`: `request.x_app_id` Removed
* `sdk.llm.mcp_vault.complete_o_auth()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.create()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.list()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.get()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.update()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.delete()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.create_entry()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.list_entries()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.get_entry()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.update_entry()`: `request.x_app_id` Removed
* `sdk.llm.memory_stores.delete_entry()`: `request.x_app_id` Removed
* `sdk.llm.models.list()`: `request.x_app_id` Removed
* `sdk.llm.models.get()`: `request.x_app_id` Removed
* `sdk.llm.models.get_quota()`: `request.x_app_id` Removed
* `sdk.llm.models.list_effective_prices()`: `request.x_app_id` Removed
* `sdk.llm.prompts.create()`: `request.x_app_id` Removed
* `sdk.llm.prompts.list()`: `request.x_app_id` Removed
* `sdk.llm.prompts.get()`: `request.x_app_id` Removed
* `sdk.llm.prompts.update()`: `request.x_app_id` Removed
* `sdk.llm.prompts.delete()`: `request.x_app_id` Removed
* `sdk.llm.prompts.create_version()`: `request.x_app_id` Removed
* `sdk.llm.prompts.list_versions()`: `request.x_app_id` Removed
* `sdk.llm.prompts.get_version()`: `request.x_app_id` Removed
* `sdk.llm.prompts.rollback()`: `request.x_app_id` Removed
* `sdk.llm.responses.create()`: `request.x_app_id` Removed
* `sdk.llm.responses.list()`: `request.x_app_id` Removed
* `sdk.llm.responses.get()`: `request.x_app_id` Removed
* `sdk.llm.responses.update()`: `request.x_app_id` Removed
* `sdk.llm.responses.delete()`: `request.x_app_id` Removed
* `sdk.llm.responses.cancel()`: `request.x_app_id` Removed
* `sdk.llm.responses.wake()`: `request.x_app_id` Removed
* `sdk.llm.responses.list_input_items()`: `request.x_app_id` Removed
* `sdk.llm.responses.compact()`: `request.x_app_id` Removed
* `sdk.llm.responses.list_permissions()`: `request.x_app_id` Removed
* `sdk.llm.responses.create_permission()`: `request.x_app_id` Removed
* `sdk.llm.responses.get_permission()`: `request.x_app_id` Removed
* `sdk.llm.responses.delete_permission()`: `request.x_app_id` Removed
* `sdk.llm.secrets.create()`: `request.x_app_id` Removed
* `sdk.llm.secrets.list()`: `request.x_app_id` Removed
* `sdk.llm.secrets.get()`: `request.x_app_id` Removed
* `sdk.llm.secrets.update()`: `request.x_app_id` Removed
* `sdk.llm.secrets.delete()`: `request.x_app_id` Removed
* `sdk.llm.speech.transcribe()`: `request.x_app_id` Removed
* `sdk.llm.speech.speak()`: `request.x_app_id` Removed
* `sdk.llm.speech.speak_streaming()`: `request.x_app_id` Removed
* `sdk.llm.speech.livekit_token()`: `request.x_app_id` Removed
* `sdk.llm.speech.list_tts_history()`: `request.x_app_id` Removed
* `sdk.llm.speech.get_tts_history()`: `request.x_app_id` Removed
* `sdk.llm.speech.delete_tts_history()`: `request.x_app_id` Removed
* `sdk.llm.speech.get_tts_history_content()`: `request.x_app_id` Removed
* `sdk.llm.speech.list_transcription_history()`: `request.x_app_id` Removed
* `sdk.llm.speech.get_transcription_history()`: `request.x_app_id` Removed
* `sdk.llm.speech.delete_transcription_history()`: `request.x_app_id` Removed
* `sdk.llm.speech.get_transcription_history_content()`: `request.x_app_id` Removed
* `sdk.llm.usage.completions()`: `request.x_app_id` Removed
* `sdk.llm.usage.responses()`: `request.x_app_id` Removed
* `sdk.llm.usage.conversations()`: `request.x_app_id` Removed
* `sdk.llm.usage.embeddings()`: `request.x_app_id` Removed
* `sdk.llm.usage.rerank()`: `request.x_app_id` Removed
* `sdk.llm.usage.decisions()`: `request.x_app_id` Removed
* `sdk.llm.usage.extract()`: `request.x_app_id` Removed
* `sdk.llm.usage.classify()`: `request.x_app_id` Removed
* `sdk.llm.usage.vector_stores()`: `request.x_app_id` Removed
* `sdk.llm.usage.files()`: `request.x_app_id` Removed
* `sdk.llm.usage.costs()`: `request.x_app_id` Removed
* `sdk.llm.classify.classify()`: `request.x_app_id` Removed
* `sdk.llm.extract.extract()`: `request.x_app_id` Removed
* `sdk.llm.extract.create_schema()`: `request.x_app_id` Removed
* `sdk.llm.extract.get_schema()`: `request.x_app_id` Removed
* `sdk.llm.extract.update_schema()`: `request.x_app_id` Removed
* `sdk.llm.extract.delete_schema()`: `request.x_app_id` Removed
* `sdk.llm.extract.extract_with_schema()`: `request.x_app_id` Removed
* `sdk.llm.skills.create()`: `request.x_app_id` Removed
* `sdk.llm.skills.list()`: `request.x_app_id` Removed
* `sdk.llm.skills.get()`: `request.x_app_id` Removed
* `sdk.llm.skills.update()`: `request.x_app_id` Removed
* `sdk.llm.skills.delete()`: `request.x_app_id` Removed
* `sdk.llm.skills.content()`: `request.x_app_id` Removed
* `sdk.llm.skills.create_version()`: `request.x_app_id` Removed
* `sdk.llm.skills.list_versions()`: `request.x_app_id` Removed
* `sdk.llm.skills.get_version()`: `request.x_app_id` Removed
* `sdk.llm.skills.delete_version()`: `request.x_app_id` Removed
* `sdk.llm.skills.version_content()`: `request.x_app_id` Removed
* `sdk.llm.skills.list_preconfigured()`: `request.x_app_id` Removed
* `sdk.llm.skills.list_permissions()`: `request.x_app_id` Removed
* `sdk.llm.skills.create_permission()`: `request.x_app_id` Removed
* `sdk.llm.skills.get_permission()`: `request.x_app_id` Removed
* `sdk.llm.skills.delete_permission()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.create()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.list()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.get()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.update()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.delete()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.search()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.create_file()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.list_files()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.get_file()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.update_file()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.delete_file()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.get_file_content()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.create_file_batch()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.get_file_batch()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.cancel_file_batch()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.list_files_in_batch()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.list_permissions()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.create_permission()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.get_permission()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.delete_permission()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.create()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.list()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.get()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.update()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.delete()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.sync()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.link()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.unlink()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.list_runs()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.get_run()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.list_objects()`: `request.x_app_id` Removed
* `sdk.llm.vector_stores.connectors.browse()`: `request.x_app_id` Removed
* `sdk.guardrails.get_guardrails()`: `request.x_app_id` Removed
* `sdk.guardrails.update_guardrails()`: `request.x_app_id` Removed
* `sdk.guardrails.delete_guardrails()`: `request.x_app_id` Removed
* `sdk.guardrails.list_guardrails_policies()`: `request.x_app_id` Removed
* `sdk.guardrails.test_guardrails()`: `request.x_app_id` Removed
* `sdk.guardrails.get_guardrails_resource_policy()`: `request.x_app_id` Removed
* `sdk.tool_policy.list_tool_approvals()`: `request.x_app_id` Removed
* `sdk.tool_policy.count_tool_approvals()`: `request.x_app_id` Removed
* `sdk.tool_policy.get_tool_approval()`: `request.x_app_id` Removed
* `sdk.tool_policy.decide_tool_approval()`: `request.x_app_id` Removed
* `sdk.tool_policy.get_tool_policy()`: `request.x_app_id` Removed
* `sdk.auth.orgs.add_member()`: `request.x_app_id` Removed
* `sdk.auth.orgs.list_members()`: `request.x_app_id` Removed
* `sdk.auth.orgs.list_invitation_history()`: `request.x_app_id` Removed
* `sdk.auth.orgs.invite_member()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update_member()`: `request.x_app_id` Removed
* `sdk.auth.orgs.remove_member()`: `request.x_app_id` Removed
* `sdk.auth.orgs.list_roles()`: `request.x_app_id` Removed
* `sdk.auth.orgs.create_role()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update_role()`: `request.x_app_id` Removed
* `sdk.auth.orgs.delete_role()`: `request.x_app_id` Removed
* `sdk.auth.orgs.set_member_roles()`: `request.x_app_id` Removed
* `sdk.auth.orgs.get_me()`: `request.x_app_id` Removed
* `sdk.auth.orgs.get_sso_policy()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update_sso_policy()`: `request.x_app_id` Removed
* `sdk.auth.orgs.get_by_id()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update()`: `request.x_app_id` Removed
* `sdk.auth.orgs.get_quota()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update_quota()`: `request.x_app_id` Removed
* `sdk.auth.orgs.get_rate_limit()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update_rate_limit()`: `request.x_app_id` Removed
* `sdk.auth.orgs.get_inbound_rules()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update_inbound_rules()`: `request.x_app_id` Removed
* `sdk.auth.orgs.get_serviced_by()`: `request.x_app_id` Removed
* `sdk.auth.orgs.update_serviced_by()`: `request.x_app_id` Removed
* `sdk.auth.teams.get_network_policy_access()`: `request.x_app_id` Removed
* `sdk.auth.teams.create()`: `request.x_app_id` Removed
* `sdk.auth.teams.list()`: `request.x_app_id` Removed
* `sdk.auth.teams.get()`: `request.x_app_id` Removed
* `sdk.auth.teams.update()`: `request.x_app_id` Removed
* `sdk.auth.teams.delete()`: `request.x_app_id` Removed
* `sdk.auth.teams.add_member()`: `request.x_app_id` Removed
* `sdk.auth.teams.list_members()`: `request.x_app_id` Removed
* `sdk.auth.teams.update_member()`: `request.x_app_id` Removed
* `sdk.auth.teams.remove_member()`: `request.x_app_id` Removed
* `sdk.auth.teams.attach_group()`: `request.x_app_id` Removed
* `sdk.auth.teams.list_groups()`: `request.x_app_id` Removed
* `sdk.auth.teams.detach_group()`: `request.x_app_id` Removed
* `sdk.auth.api_keys.create()`: `request.x_app_id` Removed
* `sdk.auth.api_keys.list()`: `request.x_app_id` Removed
* `sdk.auth.api_keys.update()`: `request.x_app_id` Removed
* `sdk.auth.api_keys.regenerate()`: `request.x_app_id` Removed
* `sdk.auth.api_keys.delete()`: `request.x_app_id` Removed
* `sdk.auth.api_keys.exchange_token()`: `request.x_app_id` Removed
* `sdk.auth.groups.create()`: `request.x_app_id` Removed
* `sdk.auth.groups.list()`: `request.x_app_id` Removed
* `sdk.auth.groups.get()`: `request.x_app_id` Removed
* `sdk.auth.groups.update()`: `request.x_app_id` Removed
* `sdk.auth.groups.delete()`: `request.x_app_id` Removed
* `sdk.auth.groups.add_user()`: `request.x_app_id` Removed
* `sdk.auth.groups.list_users()`: `request.x_app_id` Removed
* `sdk.auth.groups.remove_user()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.create()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.list()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.update()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.get()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.delete()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.list_api_keys()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.update_api_key()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.delete_api_key()`: `request.x_app_id` Removed
* `sdk.auth.service_accounts.regenerate_api_key()`: `request.x_app_id` Removed
* `sdk.auth.cluster.create_invite()`: `request.x_app_id` Removed
* `sdk.auth.cluster.list_invites()`: `request.x_app_id` Removed
* `sdk.auth.cluster.update_invite()`: `request.x_app_id` Removed
* `sdk.auth.cluster.revoke_invite()`: `request.x_app_id` Removed
* `sdk.auth.cluster.create_org()`: `request.x_app_id` Removed
* `sdk.auth.cluster.list_orgs()`: `request.x_app_id` Removed
* `sdk.auth.cluster.get_org()`: `request.x_app_id` Removed
* `sdk.auth.cluster.delete_org()`: `request.x_app_id` Removed
* `sdk.auth.cluster.add_org_member()`: `request.x_app_id` Removed
* `sdk.auth.cluster.invite_org_members()`: `request.x_app_id` Removed
* `sdk.auth.cluster.suspend_org()`: `request.x_app_id` Removed
* `sdk.auth.cluster.unsuspend_org()`: `request.x_app_id` Removed
* `sdk.auth.cluster.request_owner_key_recovery()`: `request.x_app_id` Removed
* `sdk.auth.cluster.list_owner_key_recoveries()`: `request.x_app_id` Removed
* `sdk.auth.cluster.get_owner_key_recovery()`: `request.x_app_id` Removed
* `sdk.auth.cluster.approve_owner_key_recovery()`: `request.x_app_id` Removed
* `sdk.auth.cluster.reject_owner_key_recovery()`: `request.x_app_id` Removed
* `sdk.auth.cluster.invite_info()`: `request.x_app_id` Removed
* `sdk.auth.cluster.accept_invite()`: `request.x_app_id` Removed
* `sdk.auth.oauth.get_client_configuration()`: `request.x_app_id` Removed
* `sdk.auth.oauth.get_context()`: `request.x_app_id` Removed
* `sdk.auth.api_key.get_jwt_from_key()`: `request.x_app_id` Removed
* `sdk.session.get_pending_invitation()`: `request.x_app_id` Removed
* `sdk.session.exchange_session_token()`: `request.x_app_id` Removed
* `sdk.sandbox.create()`: `request.x_app_id` Removed
* `sdk.sandbox.list()`: `request.x_app_id` Removed
* `sdk.sandbox.get()`: `request.x_app_id` Removed
* `sdk.sandbox.get_browser_url()`: `request.x_app_id` Removed
* `sdk.sandbox.get_url()`: `request.x_app_id` Removed
* `sdk.sandbox.proxy_browser_port_request()`: `request.x_app_id` Removed
* `sdk.sandbox.run_command()`: `request.x_app_id` Removed
* `sdk.sandbox.run_code()`: `request.x_app_id` Removed
* `sdk.sandbox.terminate()`: `request.x_app_id` Removed
* `sdk.sandbox.get_workspace()`: `request.x_app_id` Removed
* `sdk.sandbox.download_file()`: `request.x_app_id` Removed
* `sdk.sandbox.upload_file()`: `request.x_app_id` Removed
* `sdk.sandbox.download_archive()`: `request.x_app_id` Removed
* `sdk.sandbox.upload_archive()`: `request.x_app_id` Removed
* `sdk.sandbox.github.create_authorization_intent()`: `request.x_app_id` Removed
* `sdk.sandbox.github.connect()`: `request.x_app_id` Removed
* `sdk.sandbox.github.get_connection()`: `request.x_app_id` Removed
* `sdk.sandbox.github.disconnect()`: `request.x_app_id` Removed
* `sdk.sandbox.github.list_repositories()`: `request.x_app_id` Removed
* `sdk.sandbox.github.refresh_repositories()`: `request.x_app_id` Removed
* `sdk.sandbox.github.resolve_reference()`: `request.x_app_id` Removed
* `sdk.sandbox.github.clone_repository()`: `request.x_app_id` Removed
* `sdk.sandbox.github.list_session_repositories()`: `request.x_app_id` Removed
* `sdk.sandbox.github.add_session_repository()`: `request.x_app_id` Removed
* `sdk.sandbox.github.dismiss_session_repository()`: `request.x_app_id` Removed
* `sdk.sandbox.github.push()`: `request.x_app_id` Removed
* `sdk.sandbox.github.create_or_update_pull_request()`: `request.x_app_id` Removed
* `sdk.sandbox.network_policies.effective()`: `request.x_app_id` Removed
* `sdk.sandbox.network_policies.get()`: `request.x_app_id` Removed
* `sdk.sandbox.resource_policies.get()`: `request.x_app_id` Removed
* `sdk.sandbox.resource_policies.set()`: `request.x_app_id` Removed
* `sdk.sandbox.environments.list()`: `request.x_app_id` Removed
* `sdk.sandbox.environments.create()`: `request.x_app_id` Removed
* `sdk.sandbox.environments.get()`: `request.x_app_id` Removed
* `sdk.sandbox.environments.update()`: `request.x_app_id` Removed
* `sdk.sandbox.environments.delete()`: `request.x_app_id` Removed
* `sdk.sandbox.environments.run_setup()`: `request.x_app_id` Removed
* `sdk.sandbox.connectors.list()`: `request.x_app_id` Removed
* `sdk.sandbox.connectors.create_authorization_intent()`: `request.x_app_id` Removed
* `sdk.sandbox.connectors.connect()`: `request.x_app_id` Removed
* `sdk.sandbox.connectors.set_api_key()`: `request.x_app_id` Removed
* `sdk.sandbox.connectors.disconnect()`: `request.x_app_id` Removed
* `sdk.sandbox.connectors.list_tools()`: `request.x_app_id` Removed
* `sdk.sandbox.connectors.set_tools()`: `request.x_app_id` Removed
* `sdk.usage.sandbox()`: `request.x_app_id` Removed
* `sdk.usage.costs()`: `request.x_app_id` Removed
* `sdk.agents.list_function_tools()`: `request.x_app_id` Removed
* `sdk.agents.create_function_tool()`: `request.x_app_id` Removed
* `sdk.agents.get_function_tool()`: `request.x_app_id` Removed
* `sdk.agents.update_function_tool()`: `request.x_app_id` Removed
* `sdk.agents.delete_function_tool()`: `request.x_app_id` Removed
* `sdk.agents.list_open_api_tool_sets()`: `request.x_app_id` Removed
* `sdk.agents.import_open_api_tool_set()`: `request.x_app_id` Removed
* `sdk.agents.get_open_api_tool_set()`: `request.x_app_id` Removed
* `sdk.agents.reimport_open_api_tool_set()`: `request.x_app_id` Removed
* `sdk.agents.delete_open_api_tool_set()`: `request.x_app_id` Removed
* `sdk.agents.list_agents()`: `request.x_app_id` Removed
* `sdk.agents.create_agent()`: `request.x_app_id` Removed
* `sdk.agents.get_agent()`: `request.x_app_id` Removed
* `sdk.agents.update_agent()`: `request.x_app_id` Removed
* `sdk.agents.delete_agent()`: `request.x_app_id` Removed
* `sdk.agents.restore_agent()`: `request.x_app_id` Removed
* `sdk.agents.list_agent_secrets()`: `request.x_app_id` Removed
* `sdk.agents.create_agent_secret()`: `request.x_app_id` Removed
* `sdk.agents.get_agent_secret()`: `request.x_app_id` Removed
* `sdk.agents.update_agent_secret()`: `request.x_app_id` Removed
* `sdk.agents.delete_agent_secret()`: `request.x_app_id` Removed
* `sdk.agent_connectors.list_agent_connectors()`: `request.x_app_id` Removed
* `sdk.agent_connectors.create_agent_connector()`: `request.x_app_id` Removed
* `sdk.agent_connectors.setup_whats_app_app_webhook()`: `request.x_app_id` Removed
* `sdk.agent_connectors.send_agent_message()`: `request.x_app_id` Removed
* `sdk.agent_connectors.react_to_agent_chat_message()`: `request.x_app_id` Removed
* `sdk.agent_connectors.get_agent_connector()`: `request.x_app_id` Removed
* `sdk.agent_connectors.update_agent_connector_access()`: `request.x_app_id` Removed
* `sdk.agent_connectors.delete_agent_connector()`: `request.x_app_id` Removed
* `sdk.agent_connectors.activate_agent_connector()`: `request.x_app_id` Removed
* `sdk.agent_versions.list_agent_versions()`: `request.x_app_id` Removed
* `sdk.agent_versions.get_agent_version()`: `request.x_app_id` Removed
* `sdk.agent_versions.rollback_agent_version()`: `request.x_app_id` Removed
* `sdk.agent_schedules.list_agent_schedules()`: `request.x_app_id` Removed
* `sdk.agent_schedules.create_agent_schedule()`: `request.x_app_id` Removed
* `sdk.agent_schedules.get_agent_schedule()`: `request.x_app_id` Removed
* `sdk.agent_schedules.update_agent_schedule()`: `request.x_app_id` Removed
* `sdk.agent_schedules.delete_agent_schedule()`: `request.x_app_id` Removed
* `sdk.agent_schedules.pause_agent_schedule()`: `request.x_app_id` Removed
* `sdk.agent_schedules.resume_agent_schedule()`: `request.x_app_id` Removed
* `sdk.agent_runs.list_agent_runs()`: `request.x_app_id` Removed
* `sdk.agent_runs.create_agent_run()`: `request.x_app_id` Removed
* `sdk.agent_runs.create_agent_helper_run()`: `request.x_app_id` Removed
* `sdk.agent_runs.stream_agent_run_events()`: `request.x_app_id` Removed
* `sdk.agent_runs.cancel_agent_run()`: `request.x_app_id` Removed
* `sdk.agent_runs.wake_agent_run()`: `request.x_app_id` Removed
* `sdk.agent_runs.decide_agent_run_mcp_approval()`: `request.x_app_id` Removed
* `sdk.agent_runs.resume_agent_run_tool_approval()`: `request.x_app_id` Removed
* `sdk.agent_runs.get_agent_run()`: `request.x_app_id` Removed
* `sdk.compute_catalog.list_accelerators()`: `request.x_app_id` Removed
* `sdk.compute_catalog.get_accelerator()`: `request.x_app_id` Removed
* `sdk.compute_catalog.list_compute_offers()`: `request.x_app_id` Removed
* `sdk.compute_catalog.list_compute_providers()`: `request.x_app_id` Removed
* `sdk.compute_catalog.create_compute_quote()`: `request.x_app_id` Removed
* `sdk.compute_jobs.list_jobs()`: `request.x_app_id` Removed
* `sdk.compute_jobs.create_job()`: `request.x_app_id` Removed
* `sdk.compute_jobs.get_job()`: `request.x_app_id` Removed
* `sdk.compute_jobs.list_job_events()`: `request.x_app_id` Removed
* `sdk.compute_jobs.list_job_instances()`: `request.x_app_id` Removed
* `sdk.compute_jobs.list_job_logs()`: `request.x_app_id` Removed
* `sdk.compute_jobs.terminate_job()`: `request.x_app_id` Removed
* `sdk.compute_pricing.get_pricing()`: `request.x_app_id` Removed
* `sdk.compute_pricing.put_pricing()`: `request.x_app_id` Removed
* `sdk.compute_secrets.list_compute_secrets()`: `request.x_app_id` Removed
* `sdk.compute_secrets.create_compute_secret()`: `request.x_app_id` Removed
* `sdk.compute_secrets.delete_compute_secret()`: `request.x_app_id` Removed
* `sdk.compute_secrets.get_compute_secret()`: `request.x_app_id` Removed
* `sdk.compute_secrets.rotate_compute_secret()`: `request.x_app_id` Removed
* `sdk.compute_services.list_services()`: `request.x_app_id` Removed
* `sdk.compute_services.create_service()`: `request.x_app_id` Removed
* `sdk.compute_services.get_service()`: `request.x_app_id` Removed
* `sdk.compute_services.list_service_events()`: `request.x_app_id` Removed
* `sdk.compute_services.list_service_instances()`: `request.x_app_id` Removed
* `sdk.compute_services.list_service_logs()`: `request.x_app_id` Removed
* `sdk.compute_services.update_service_scaling()`: `request.x_app_id` Removed
* `sdk.compute_services.terminate_service()`: `request.x_app_id` Removed
* `sdk.compute_tenants.list_compute_tenants()`: `request.x_app_id` Removed
* `sdk.compute_tenants.get_compute_tenant()`: `request.x_app_id` Removed
* `sdk.compute_tenants.put_compute_tenant()`: `request.x_app_id` Removed
* `sdk.compute_usage.get_compute_usage()`: `request.x_app_id` Removed
* `sdk.compute_volumes.list_standalone_volumes()`: `request.x_app_id` Removed
* `sdk.compute_volumes.create_standalone_volume()`: `request.x_app_id` Removed
* `sdk.compute_volumes.delete_standalone_volume()`: `request.x_app_id` Removed
* `sdk.compute_volumes.get_standalone_volume()`: `request.x_app_id` Removed
* `sdk.compute_volumes.list_standalone_volume_attachments()`: `request.x_app_id` Removed
* `sdk.repos.list()`: `request.x_app_id` Removed
* `sdk.repos.create()`: `request.x_app_id` Removed
* `sdk.repos.delete()`: `request.x_app_id` Removed
* `sdk.repos.get()`: `request.x_app_id` Removed
* `sdk.repos.update()`: `request.x_app_id` Removed
* `sdk.repos.tags.list()`: `request.x_app_id` Removed
* `sdk.repos.tags.delete()`: `request.x_app_id` Removed
* `sdk.tracking.experiments.create()`: `request.x_app_id` Removed
* `sdk.tracking.experiments.search()`: `request.x_app_id` Removed
* `sdk.tracking.experiments.get()`: `request.x_app_id` Removed
* `sdk.tracking.experiments.get_by_name()`: `request.x_app_id` Removed
* `sdk.tracking.experiments.delete()`: `request.x_app_id` Removed
* `sdk.tracking.runs.create()`: `request.x_app_id` Removed
* `sdk.tracking.runs.get()`: `request.x_app_id` Removed
* `sdk.tracking.runs.search()`: `request.x_app_id` Removed
* `sdk.tracking.runs.update()`: `request.x_app_id` Removed
* `sdk.tracking.runs.delete()`: `request.x_app_id` Removed
* `sdk.tracking.runs.restore()`: `request.x_app_id` Removed
* `sdk.tracking.runs.log_metric()`: `request.x_app_id` Removed
* `sdk.tracking.runs.log_parameter()`: `request.x_app_id` Removed
* `sdk.tracking.runs.set_tag()`: `request.x_app_id` Removed
* `sdk.tracking.runs.delete_tag()`: `request.x_app_id` Removed
* `sdk.tracking.runs.log_batch()`: `request.x_app_id` Removed
* `sdk.tracking.runs.log_inputs()`: `request.x_app_id` Removed
* `sdk.tracking.runs.get_metric_history()`: `request.x_app_id` Removed
* `sdk.analytics.capture()`: `request.x_app_id` Removed
* `sdk.datasets.list_generators()`: `request.x_app_id` Removed
* `sdk.datasets.get_generator()`: `request.x_app_id` Removed
* `sdk.datasets.quote_generator()`: `request.x_app_id` Removed
* `sdk.datasets.list_generations()`: `request.x_app_id` Removed
* `sdk.datasets.create_generation()`: `request.x_app_id` Removed
* `sdk.datasets.get_generation()`: `request.x_app_id` Removed
* `sdk.datasets.get_generation_logs()`: `request.x_app_id` Removed
* `sdk.datasets.get_generation_events()`: `request.x_app_id` Removed
* `sdk.datasets.cancel_generation()`: `request.x_app_id` Removed
* `sdk.datasets.list_formats()`: `request.x_app_id` Removed
* `sdk.datasets.get_format()`: `request.x_app_id` Removed
* `sdk.flags.list()`: `request.x_app_id` Removed
* `sdk.flags.create()`: `request.x_app_id` Removed
* `sdk.flags.delete()`: `request.x_app_id` Removed
* `sdk.flags.get()`: `request.x_app_id` Removed
* `sdk.flags.update()`: `request.x_app_id` Removed
* `sdk.flags.archive()`: `request.x_app_id` Removed
* `sdk.flags.set_environment_state()`: `request.x_app_id` Removed
* `sdk.flags.unarchive()`: `request.x_app_id` Removed
* `sdk.flags.projects.list()`: `request.x_app_id` Removed
* `sdk.flags.projects.create()`: `request.x_app_id` Removed
* `sdk.flags.projects.delete()`: `request.x_app_id` Removed
* `sdk.flags.projects.get()`: `request.x_app_id` Removed
* `sdk.flags.projects.update()`: `request.x_app_id` Removed
* `sdk.flags.audit.list()`: `request.x_app_id` Removed
* `sdk.flags.environments.list()`: `request.x_app_id` Removed
* `sdk.flags.environments.create()`: `request.x_app_id` Removed
* `sdk.flags.environments.delete()`: `request.x_app_id` Removed
* `sdk.flags.environments.update()`: `request.x_app_id` Removed
* `sdk.flags.environments.evaluate()`: `request.x_app_id` Removed
* `sdk.flags.environments.evaluate_with_traits()`: `request.x_app_id` Removed
* `sdk.flags.environments.revoke_evaluation_key()`: `request.x_app_id` Removed
* `sdk.flags.environments.generate_evaluation_key()`: `request.x_app_id` Removed
* `sdk.status.get()`: `request.x_app_id` Removed
* `sdk.status.incidents.list()`: `request.x_app_id` Removed
* `sdk.status.incidents.get()`: `request.x_app_id` Removed
* `sdk.support.cases.list()`: `request.x_app_id` Removed
* `sdk.support.cases.create()`: `request.x_app_id` Removed
* `sdk.support.cases.get()`: `request.x_app_id` Removed
* `sdk.support.cases.comment()`: `request.x_app_id` Removed
* `sdk.support.cases.resolve()`: `request.x_app_id` Removed
* `sdk.audit.export_cases()`: `request.x_app_id` Removed
* `sdk.audit.export_case()`: `request.x_app_id` Removed
* `sdk.audit.verify_case_ledger()`: `request.x_app_id` Removed
* `sdk.audit.export_requests()`: `request.x_app_id` Removed
* `sdk.audit.export_findings()`: `request.x_app_id` Removed
* `sdk.audit.export_finding()`: `request.x_app_id` Removed
* `sdk.audit.get_export()`: `request.x_app_id` Removed
* `sdk.audit.download_export()`: `request.x_app_id` Removed
* `sdk.audit.metrics.inference()`: `request.x_app_id` Removed
* `sdk.gdpr.org_exports.list()`: `request.x_app_id` Removed
* `sdk.gdpr.org_exports.create()`: `request.x_app_id` Removed
* `sdk.gdpr.org_exports.get()`: `request.x_app_id` Removed
* `sdk.gdpr.org_exports.download()`: `request.x_app_id` Removed
* `sdk.gdpr.privacy_requests.list()`: `request.x_app_id` Removed
* `sdk.gdpr.privacy_requests.create()`: `request.x_app_id` Removed
* `sdk.gdpr.privacy_requests.get()`: `request.x_app_id` Removed

## v0.24.0 — 2026-12-10
### Other changes
* `sdk.llm.audio.transcribe()`: `request.x_app_id` Added
* `sdk.llm.batches.create()`: `request.x_app_id` Added
* `sdk.llm.batches.list()`: `request.x_app_id` Added
* `sdk.llm.batches.get()`: `request.x_app_id` Added
* `sdk.llm.batches.cancel()`: `request.x_app_id` Added
* `sdk.llm.chat.create_chat()`: `request.x_app_id` Added
* `sdk.llm.chat.stream()`: `request.x_app_id` Added
* `sdk.llm.conversations.create()`: `request.x_app_id` Added
* `sdk.llm.conversations.list()`: `request.x_app_id` Added
* `sdk.llm.conversations.get()`: `request.x_app_id` Added
* `sdk.llm.conversations.update()`: `request.x_app_id` Added
* `sdk.llm.conversations.delete()`: `request.x_app_id` Added
* `sdk.llm.conversations.list_items()`: `request.x_app_id` Added
* `sdk.llm.conversations.create_items()`: `request.x_app_id` Added
* `sdk.llm.conversations.delete_items()`: `request.x_app_id` Added
* `sdk.llm.conversations.get_item()`: `request.x_app_id` Added
* `sdk.llm.conversations.delete_item()`: `request.x_app_id` Added
* `sdk.llm.conversations.list_permissions()`: `request.x_app_id` Added
* `sdk.llm.conversations.create_permission()`: `request.x_app_id` Added
* `sdk.llm.conversations.get_permission()`: `request.x_app_id` Added
* `sdk.llm.conversations.delete_permission()`: `request.x_app_id` Added
* `sdk.llm.embeddings.list_models()`: `request.x_app_id` Added
* `sdk.llm.embeddings.embed()`: `request.x_app_id` Added
* `sdk.llm.evals.create_error_analysis()`: `request.x_app_id` Added
* `sdk.llm.evals.list_error_analyses()`: `request.x_app_id` Added
* `sdk.llm.evals.get_error_analysis()`: `request.x_app_id` Added
* `sdk.llm.evals.delete_error_analysis()`: `request.x_app_id` Added
* `sdk.llm.evals.list_error_analyzers()`: `request.x_app_id` Added
* `sdk.llm.evals.list_quality_monitor_evaluators()`: `request.x_app_id` Added
* `sdk.llm.evals.list_all_quality_drift_alerts()`: `request.x_app_id` Added
* `sdk.llm.evals.list_quality_monitors()`: `request.x_app_id` Added
* `sdk.llm.evals.create_quality_monitor()`: `request.x_app_id` Added
* `sdk.llm.evals.get_quality_monitor()`: `request.x_app_id` Added
* `sdk.llm.evals.update_quality_monitor()`: `request.x_app_id` Added
* `sdk.llm.evals.delete_quality_monitor()`: `request.x_app_id` Added
* `sdk.llm.evals.evaluate_quality_monitor()`: `request.x_app_id` Added
* `sdk.llm.evals.recalibrate_quality_monitor()`: `request.x_app_id` Added
* `sdk.llm.evals.list_quality_monitor_samples()`: `request.x_app_id` Added
* `sdk.llm.evals.list_quality_monitor_alerts()`: `request.x_app_id` Added
* `sdk.llm.evals.update_quality_drift_alert()`: `request.x_app_id` Added
* `sdk.llm.evals.list_builtin_evaluators()`: `request.x_app_id` Added
* `sdk.llm.evals.get_red_team_catalog()`: `request.x_app_id` Added
* `sdk.llm.evals.create_red_team_suite()`: `request.x_app_id` Added
* `sdk.llm.evals.create_suite()`: `request.x_app_id` Added
* `sdk.llm.evals.list_suites()`: `request.x_app_id` Added
* `sdk.llm.evals.get_suite()`: `request.x_app_id` Added
* `sdk.llm.evals.update_suite()`: `request.x_app_id` Added
* `sdk.llm.evals.delete_suite()`: `request.x_app_id` Added
* `sdk.llm.evals.create_suite_version()`: `request.x_app_id` Added
* `sdk.llm.evals.list_suite_versions()`: `request.x_app_id` Added
* `sdk.llm.evals.get_suite_version()`: `request.x_app_id` Added
* `sdk.llm.evals.list_suite_shares()`: `request.x_app_id` Added
* `sdk.llm.evals.create_suite_share()`: `request.x_app_id` Added
* `sdk.llm.evals.delete_suite_share()`: `request.x_app_id` Added
* `sdk.llm.evals.list_suite_leaderboard_runs()`: `request.x_app_id` Added
* `sdk.llm.evals.get_suite_leaderboard()`: `request.x_app_id` Added
* `sdk.llm.evals.measure_suite_tokens()`: `request.x_app_id` Added
* `sdk.llm.evals.create_run()`: `request.x_app_id` Added
* `sdk.llm.evals.list_runs()`: `request.x_app_id` Added
* `sdk.llm.evals.get_run()`: `request.x_app_id` Added
* `sdk.llm.evals.delete_run()`: `request.x_app_id` Added
* `sdk.llm.evals.cancel_run()`: `request.x_app_id` Added
* `sdk.llm.evals.rerun_failed_samples()`: `request.x_app_id` Added
* `sdk.llm.evals.retry_failed_run()`: `request.x_app_id` Added
* `sdk.llm.evals.get_run_overview()`: `request.x_app_id` Added
* `sdk.llm.evals.list_samples()`: `request.x_app_id` Added
* `sdk.llm.evals.get_sample_audio()`: `request.x_app_id` Added
* `sdk.llm.evals.get_sample_trajectory()`: `request.x_app_id` Added
* `sdk.llm.evals.upload_sample_trajectory()`: `request.x_app_id` Added
* `sdk.llm.evals.get_artifacts()`: `request.x_app_id` Added
* `sdk.llm.evals.import_agent_run()`: `request.x_app_id` Added
* `sdk.llm.evals.append_agent_trials()`: `request.x_app_id` Added
* `sdk.llm.evals.import_historical_results()`: `request.x_app_id` Added
* `sdk.llm.evals.create_schedule()`: `request.x_app_id` Added
* `sdk.llm.evals.list_schedules()`: `request.x_app_id` Added
* `sdk.llm.evals.get_schedule()`: `request.x_app_id` Added
* `sdk.llm.evals.update_schedule()`: `request.x_app_id` Added
* `sdk.llm.evals.delete_schedule()`: `request.x_app_id` Added
* `sdk.llm.evals.trigger_schedule()`: `request.x_app_id` Added
* `sdk.llm.evals.list_schedule_runs()`: `request.x_app_id` Added
* `sdk.llm.feedback.create_completion_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.list_completion_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.get_completion_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.update_completion_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.batch_get_completion_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.create_response_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.list_response_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.get_response_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.update_response_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.batch_get_response_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.export_completion_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.export_response_feedback()`: `request.x_app_id` Added
* `sdk.llm.feedback.get_response_feedback_stats()`: `request.x_app_id` Added
* `sdk.llm.feedback.get_completion_feedback_stats()`: `request.x_app_id` Added
* `sdk.llm.files.upload()`: `request.x_app_id` Added
* `sdk.llm.files.list()`: `request.x_app_id` Added
* `sdk.llm.files.get()`: `request.x_app_id` Added
* `sdk.llm.files.delete()`: `request.x_app_id` Added
* `sdk.llm.files.content()`: `request.x_app_id` Added
* `sdk.llm.files.list_permissions()`: `request.x_app_id` Added
* `sdk.llm.files.create_permission()`: `request.x_app_id` Added
* `sdk.llm.files.get_permission()`: `request.x_app_id` Added
* `sdk.llm.files.delete_permission()`: `request.x_app_id` Added
* `sdk.llm.http_requests.send()`: `request.x_app_id` Added
* `sdk.llm.images.create()`: `request.x_app_id` Added
* `sdk.llm.labelling.list_projects()`: `request.x_app_id` Added
* `sdk.llm.labelling.get_project()`: `request.x_app_id` Added
* `sdk.llm.labelling.assign_items()`: `request.x_app_id` Added
* `sdk.llm.labelling.get_queue()`: `request.x_app_id` Added
* `sdk.llm.labelling.get_review_next()`: `request.x_app_id` Added
* `sdk.llm.labelling.create_export()`: `request.x_app_id` Added
* `sdk.llm.labelling.list_exports()`: `request.x_app_id` Added
* `sdk.llm.labelling.list_export_items()`: `request.x_app_id` Added
* `sdk.llm.labelling.get_export_schemas()`: `request.x_app_id` Added
* `sdk.llm.labelling.publish_export()`: `request.x_app_id` Added
* `sdk.llm.labelling.save_label()`: `request.x_app_id` Added
* `sdk.llm.labelling.skip_slot()`: `request.x_app_id` Added
* `sdk.llm.labelling.exclude_item()`: `request.x_app_id` Added
* `sdk.llm.labelling.restore_item()`: `request.x_app_id` Added
* `sdk.llm.labelling.review_item()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.create_server()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.list_servers()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.get_server()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.update_server()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.delete_server()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.create_credential()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.list_credentials()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.delete_credential()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.test_server()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.authorize_server_o_auth()`: `request.x_app_id` Added
* `sdk.llm.mcp_vault.complete_o_auth()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.create()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.list()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.get()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.update()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.delete()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.create_entry()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.list_entries()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.get_entry()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.update_entry()`: `request.x_app_id` Added
* `sdk.llm.memory_stores.delete_entry()`: `request.x_app_id` Added
* `sdk.llm.models.list()`: `request.x_app_id` Added
* `sdk.llm.models.get()`: `request.x_app_id` Added
* `sdk.llm.models.get_quota()`: `request.x_app_id` Added
* `sdk.llm.models.list_effective_prices()`: `request.x_app_id` Added
* `sdk.llm.prompts.create()`: `request.x_app_id` Added
* `sdk.llm.prompts.list()`: `request.x_app_id` Added
* `sdk.llm.prompts.get()`: `request.x_app_id` Added
* `sdk.llm.prompts.update()`: `request.x_app_id` Added
* `sdk.llm.prompts.delete()`: `request.x_app_id` Added
* `sdk.llm.prompts.create_version()`: `request.x_app_id` Added
* `sdk.llm.prompts.list_versions()`: `request.x_app_id` Added
* `sdk.llm.prompts.get_version()`: `request.x_app_id` Added
* `sdk.llm.prompts.rollback()`: `request.x_app_id` Added
* `sdk.llm.responses.create()`: `request.x_app_id` Added
* `sdk.llm.responses.list()`: `request.x_app_id` Added
* `sdk.llm.responses.get()`: `request.x_app_id` Added
* `sdk.llm.responses.update()`: `request.x_app_id` Added
* `sdk.llm.responses.delete()`: `request.x_app_id` Added
* `sdk.llm.responses.cancel()`: `request.x_app_id` Added
* `sdk.llm.responses.wake()`: `request.x_app_id` Added
* `sdk.llm.responses.list_input_items()`: `request.x_app_id` Added
* `sdk.llm.responses.compact()`: `request.x_app_id` Added
* `sdk.llm.responses.list_permissions()`: `request.x_app_id` Added
* `sdk.llm.responses.create_permission()`: `request.x_app_id` Added
* `sdk.llm.responses.get_permission()`: `request.x_app_id` Added
* `sdk.llm.responses.delete_permission()`: `request.x_app_id` Added
* `sdk.llm.secrets.create()`: `request.x_app_id` Added
* `sdk.llm.secrets.list()`: `request.x_app_id` Added
* `sdk.llm.secrets.get()`: `request.x_app_id` Added
* `sdk.llm.secrets.update()`: `request.x_app_id` Added
* `sdk.llm.secrets.delete()`: `request.x_app_id` Added
* `sdk.llm.speech.transcribe()`: `request.x_app_id` Added
* `sdk.llm.speech.speak()`: `request.x_app_id` Added
* `sdk.llm.speech.speak_streaming()`: `request.x_app_id` Added
* `sdk.llm.speech.livekit_token()`: `request.x_app_id` Added
* `sdk.llm.speech.list_tts_history()`: `request.x_app_id` Added
* `sdk.llm.speech.get_tts_history()`: `request.x_app_id` Added
* `sdk.llm.speech.delete_tts_history()`: `request.x_app_id` Added
* `sdk.llm.speech.get_tts_history_content()`: `request.x_app_id` Added
* `sdk.llm.speech.list_transcription_history()`: `request.x_app_id` Added
* `sdk.llm.speech.get_transcription_history()`: `request.x_app_id` Added
* `sdk.llm.speech.delete_transcription_history()`: `request.x_app_id` Added
* `sdk.llm.speech.get_transcription_history_content()`: `request.x_app_id` Added
* `sdk.llm.usage.completions()`: `request.x_app_id` Added
* `sdk.llm.usage.responses()`: `request.x_app_id` Added
* `sdk.llm.usage.conversations()`: `request.x_app_id` Added
* `sdk.llm.usage.embeddings()`: `request.x_app_id` Added
* `sdk.llm.usage.rerank()`: `request.x_app_id` Added
* `sdk.llm.usage.decisions()`: `request.x_app_id` Added
* `sdk.llm.usage.extract()`: `request.x_app_id` Added
* `sdk.llm.usage.classify()`: `request.x_app_id` Added
* `sdk.llm.usage.vector_stores()`: `request.x_app_id` Added
* `sdk.llm.usage.files()`: `request.x_app_id` Added
* `sdk.llm.usage.costs()`: `request.x_app_id` Added
* `sdk.llm.classify.classify()`: `request.x_app_id` Added
* `sdk.llm.extract.extract()`: `request.x_app_id` Added
* `sdk.llm.extract.create_schema()`: `request.x_app_id` Added
* `sdk.llm.extract.get_schema()`: `request.x_app_id` Added
* `sdk.llm.extract.update_schema()`: `request.x_app_id` Added
* `sdk.llm.extract.delete_schema()`: `request.x_app_id` Added
* `sdk.llm.extract.extract_with_schema()`: `request.x_app_id` Added
* `sdk.llm.skills.create()`: `request.x_app_id` Added
* `sdk.llm.skills.list()`: `request.x_app_id` Added
* `sdk.llm.skills.get()`: `request.x_app_id` Added
* `sdk.llm.skills.update()`: `request.x_app_id` Added
* `sdk.llm.skills.delete()`: `request.x_app_id` Added
* `sdk.llm.skills.content()`: `request.x_app_id` Added
* `sdk.llm.skills.create_version()`: `request.x_app_id` Added
* `sdk.llm.skills.list_versions()`: `request.x_app_id` Added
* `sdk.llm.skills.get_version()`: `request.x_app_id` Added
* `sdk.llm.skills.delete_version()`: `request.x_app_id` Added
* `sdk.llm.skills.version_content()`: `request.x_app_id` Added
* `sdk.llm.skills.list_preconfigured()`: `request.x_app_id` Added
* `sdk.llm.skills.list_permissions()`: `request.x_app_id` Added
* `sdk.llm.skills.create_permission()`: `request.x_app_id` Added
* `sdk.llm.skills.get_permission()`: `request.x_app_id` Added
* `sdk.llm.skills.delete_permission()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.create()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.list()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.get()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.update()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.delete()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.search()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.create_file()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.list_files()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.get_file()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.update_file()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.delete_file()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.get_file_content()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.create_file_batch()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.get_file_batch()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.cancel_file_batch()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.list_files_in_batch()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.list_permissions()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.create_permission()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.get_permission()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.delete_permission()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.create()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.list()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.get()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.update()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.delete()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.sync()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.link()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.unlink()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.list_runs()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.get_run()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.list_objects()`: `request.x_app_id` Added
* `sdk.llm.vector_stores.connectors.browse()`: `request.x_app_id` Added
* `sdk.guardrails.get_guardrails()`: `request.x_app_id` Added
* `sdk.guardrails.update_guardrails()`: `request.x_app_id` Added
* `sdk.guardrails.delete_guardrails()`: `request.x_app_id` Added
* `sdk.guardrails.list_guardrails_policies()`: `request.x_app_id` Added
* `sdk.guardrails.test_guardrails()`: `request.x_app_id` Added
* `sdk.guardrails.get_guardrails_resource_policy()`: `request.x_app_id` Added
* `sdk.tool_policy.list_tool_approvals()`: `request.x_app_id` Added
* `sdk.tool_policy.count_tool_approvals()`: `request.x_app_id` Added
* `sdk.tool_policy.get_tool_approval()`: `request.x_app_id` Added
* `sdk.tool_policy.decide_tool_approval()`: `request.x_app_id` Added
* `sdk.tool_policy.get_tool_policy()`: `request.x_app_id` Added
* `sdk.auth.orgs.add_member()`: `request.x_app_id` Added
* `sdk.auth.orgs.list_members()`: `request.x_app_id` Added
* `sdk.auth.orgs.list_invitation_history()`: `request.x_app_id` Added
* `sdk.auth.orgs.invite_member()`: `request.x_app_id` Added
* `sdk.auth.orgs.update_member()`: `request.x_app_id` Added
* `sdk.auth.orgs.remove_member()`: `request.x_app_id` Added
* `sdk.auth.orgs.list_roles()`: `request.x_app_id` Added
* `sdk.auth.orgs.create_role()`: `request.x_app_id` Added
* `sdk.auth.orgs.update_role()`: `request.x_app_id` Added
* `sdk.auth.orgs.delete_role()`: `request.x_app_id` Added
* `sdk.auth.orgs.set_member_roles()`: `request.x_app_id` Added
* `sdk.auth.orgs.get_me()`: `request.x_app_id` Added
* `sdk.auth.orgs.get_sso_policy()`: `request.x_app_id` Added
* `sdk.auth.orgs.update_sso_policy()`: `request.x_app_id` Added
* `sdk.auth.orgs.get_by_id()`: `request.x_app_id` Added
* `sdk.auth.orgs.update()`: `request.x_app_id` Added
* `sdk.auth.orgs.get_quota()`: `request.x_app_id` Added
* `sdk.auth.orgs.update_quota()`: `request.x_app_id` Added
* `sdk.auth.orgs.get_rate_limit()`: `request.x_app_id` Added
* `sdk.auth.orgs.update_rate_limit()`: `request.x_app_id` Added
* `sdk.auth.orgs.get_inbound_rules()`: `request.x_app_id` Added
* `sdk.auth.orgs.update_inbound_rules()`: `request.x_app_id` Added
* `sdk.auth.orgs.get_serviced_by()`: `request.x_app_id` Added
* `sdk.auth.orgs.update_serviced_by()`: `request.x_app_id` Added
* `sdk.auth.teams.get_network_policy_access()`: `request.x_app_id` Added
* `sdk.auth.teams.create()`: `request.x_app_id` Added
* `sdk.auth.teams.list()`: `request.x_app_id` Added
* `sdk.auth.teams.get()`: `request.x_app_id` Added
* `sdk.auth.teams.update()`: `request.x_app_id` Added
* `sdk.auth.teams.delete()`: `request.x_app_id` Added
* `sdk.auth.teams.add_member()`: `request.x_app_id` Added
* `sdk.auth.teams.list_members()`: `request.x_app_id` Added
* `sdk.auth.teams.update_member()`: `request.x_app_id` Added
* `sdk.auth.teams.remove_member()`: `request.x_app_id` Added
* `sdk.auth.teams.attach_group()`: `request.x_app_id` Added
* `sdk.auth.teams.list_groups()`: `request.x_app_id` Added
* `sdk.auth.teams.detach_group()`: `request.x_app_id` Added
* `sdk.auth.api_keys.create()`: `request.x_app_id` Added
* `sdk.auth.api_keys.list()`: `request.x_app_id` Added
* `sdk.auth.api_keys.update()`: `request.x_app_id` Added
* `sdk.auth.api_keys.regenerate()`: `request.x_app_id` Added
* `sdk.auth.api_keys.delete()`: `request.x_app_id` Added
* `sdk.auth.api_keys.exchange_token()`: `request.x_app_id` Added
* `sdk.auth.groups.create()`: `request.x_app_id` Added
* `sdk.auth.groups.list()`: `request.x_app_id` Added
* `sdk.auth.groups.get()`: `request.x_app_id` Added
* `sdk.auth.groups.update()`: `request.x_app_id` Added
* `sdk.auth.groups.delete()`: `request.x_app_id` Added
* `sdk.auth.groups.add_user()`: `request.x_app_id` Added
* `sdk.auth.groups.list_users()`: `request.x_app_id` Added
* `sdk.auth.groups.remove_user()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.create()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.list()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.update()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.get()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.delete()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.list_api_keys()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.update_api_key()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.delete_api_key()`: `request.x_app_id` Added
* `sdk.auth.service_accounts.regenerate_api_key()`: `request.x_app_id` Added
* `sdk.auth.cluster.create_invite()`: `request.x_app_id` Added
* `sdk.auth.cluster.list_invites()`: `request.x_app_id` Added
* `sdk.auth.cluster.update_invite()`: `request.x_app_id` Added
* `sdk.auth.cluster.revoke_invite()`: `request.x_app_id` Added
* `sdk.auth.cluster.create_org()`: `request.x_app_id` Added
* `sdk.auth.cluster.list_orgs()`: `request.x_app_id` Added
* `sdk.auth.cluster.get_org()`: `request.x_app_id` Added
* `sdk.auth.cluster.delete_org()`: `request.x_app_id` Added
* `sdk.auth.cluster.add_org_member()`: `request.x_app_id` Added
* `sdk.auth.cluster.invite_org_members()`: `request.x_app_id` Added
* `sdk.auth.cluster.suspend_org()`: `request.x_app_id` Added
* `sdk.auth.cluster.unsuspend_org()`: `request.x_app_id` Added
* `sdk.auth.cluster.request_owner_key_recovery()`: `request.x_app_id` Added
* `sdk.auth.cluster.list_owner_key_recoveries()`: `request.x_app_id` Added
* `sdk.auth.cluster.get_owner_key_recovery()`: `request.x_app_id` Added
* `sdk.auth.cluster.approve_owner_key_recovery()`: `request.x_app_id` Added
* `sdk.auth.cluster.reject_owner_key_recovery()`: `request.x_app_id` Added
* `sdk.auth.cluster.invite_info()`: `request.x_app_id` Added
* `sdk.auth.cluster.accept_invite()`: `request.x_app_id` Added
* `sdk.auth.oauth.get_client_configuration()`: `request.x_app_id` Added
* `sdk.auth.oauth.get_context()`: `request.x_app_id` Added
* `sdk.auth.api_key.get_jwt_from_key()`: `request.x_app_id` Added
* `sdk.session.get_pending_invitation()`: `request.x_app_id` Added
* `sdk.session.exchange_session_token()`: `request.x_app_id` Added
* `sdk.sandbox.create()`: `request.x_app_id` Added
* `sdk.sandbox.list()`: `request.x_app_id` Added
* `sdk.sandbox.get()`: `request.x_app_id` Added
* `sdk.sandbox.get_browser_url()`: `request.x_app_id` Added
* `sdk.sandbox.get_url()`: `request.x_app_id` Added
* `sdk.sandbox.proxy_browser_port_request()`: `request.x_app_id` Added
* `sdk.sandbox.run_command()`: `request.x_app_id` Added
* `sdk.sandbox.run_code()`: `request.x_app_id` Added
* `sdk.sandbox.terminate()`: `request.x_app_id` Added
* `sdk.sandbox.get_workspace()`: `request.x_app_id` Added
* `sdk.sandbox.download_file()`: `request.x_app_id` Added
* `sdk.sandbox.upload_file()`: `request.x_app_id` Added
* `sdk.sandbox.download_archive()`: `request.x_app_id` Added
* `sdk.sandbox.upload_archive()`: `request.x_app_id` Added
* `sdk.sandbox.github.create_authorization_intent()`: `request.x_app_id` Added
* `sdk.sandbox.github.connect()`: `request.x_app_id` Added
* `sdk.sandbox.github.get_connection()`: `request.x_app_id` Added
* `sdk.sandbox.github.disconnect()`: `request.x_app_id` Added
* `sdk.sandbox.github.list_repositories()`: `request.x_app_id` Added
* `sdk.sandbox.github.refresh_repositories()`: `request.x_app_id` Added
* `sdk.sandbox.github.resolve_reference()`: `request.x_app_id` Added
* `sdk.sandbox.github.clone_repository()`: `request.x_app_id` Added
* `sdk.sandbox.github.list_session_repositories()`: `request.x_app_id` Added
* `sdk.sandbox.github.add_session_repository()`: `request.x_app_id` Added
* `sdk.sandbox.github.dismiss_session_repository()`: `request.x_app_id` Added
* `sdk.sandbox.github.push()`: `request.x_app_id` Added
* `sdk.sandbox.github.create_or_update_pull_request()`: `request.x_app_id` Added
* `sdk.sandbox.network_policies.effective()`: `request.x_app_id` Added
* `sdk.sandbox.network_policies.get()`: `request.x_app_id` Added
* `sdk.sandbox.resource_policies.get()`: `request.x_app_id` Added
* `sdk.sandbox.resource_policies.set()`: `request.x_app_id` Added
* `sdk.sandbox.environments.list()`: `request.x_app_id` Added
* `sdk.sandbox.environments.create()`: `request.x_app_id` Added
* `sdk.sandbox.environments.get()`: `request.x_app_id` Added
* `sdk.sandbox.environments.update()`: `request.x_app_id` Added
* `sdk.sandbox.environments.delete()`: `request.x_app_id` Added
* `sdk.sandbox.environments.run_setup()`: `request.x_app_id` Added
* `sdk.sandbox.connectors.list()`: `request.x_app_id` Added
* `sdk.sandbox.connectors.create_authorization_intent()`: `request.x_app_id` Added
* `sdk.sandbox.connectors.connect()`: `request.x_app_id` Added
* `sdk.sandbox.connectors.set_api_key()`: `request.x_app_id` Added
* `sdk.sandbox.connectors.disconnect()`: `request.x_app_id` Added
* `sdk.sandbox.connectors.list_tools()`: `request.x_app_id` Added
* `sdk.sandbox.connectors.set_tools()`: `request.x_app_id` Added
* `sdk.usage.sandbox()`: `request.x_app_id` Added
* `sdk.usage.costs()`: `request.x_app_id` Added
* `sdk.agents.list_function_tools()`: `request.x_app_id` Added
* `sdk.agents.create_function_tool()`: `request.x_app_id` Added
* `sdk.agents.get_function_tool()`: `request.x_app_id` Added
* `sdk.agents.update_function_tool()`: `request.x_app_id` Added
* `sdk.agents.delete_function_tool()`: `request.x_app_id` Added
* `sdk.agents.list_open_api_tool_sets()`: `request.x_app_id` Added
* `sdk.agents.import_open_api_tool_set()`: `request.x_app_id` Added
* `sdk.agents.get_open_api_tool_set()`: `request.x_app_id` Added
* `sdk.agents.reimport_open_api_tool_set()`: `request.x_app_id` Added
* `sdk.agents.delete_open_api_tool_set()`: `request.x_app_id` Added
* `sdk.agents.list_agents()`: `request.x_app_id` Added
* `sdk.agents.create_agent()`: `request.x_app_id` Added
* `sdk.agents.get_agent()`: `request.x_app_id` Added
* `sdk.agents.update_agent()`: `request.x_app_id` Added
* `sdk.agents.delete_agent()`: `request.x_app_id` Added
* `sdk.agents.restore_agent()`: `request.x_app_id` Added
* `sdk.agents.list_agent_secrets()`: `request.x_app_id` Added
* `sdk.agents.create_agent_secret()`: `request.x_app_id` Added
* `sdk.agents.get_agent_secret()`: `request.x_app_id` Added
* `sdk.agents.update_agent_secret()`: `request.x_app_id` Added
* `sdk.agents.delete_agent_secret()`: `request.x_app_id` Added
* `sdk.agent_connectors.list_agent_connectors()`: `request.x_app_id` Added
* `sdk.agent_connectors.create_agent_connector()`: `request.x_app_id` Added
* `sdk.agent_connectors.setup_whats_app_app_webhook()`: `request.x_app_id` Added
* `sdk.agent_connectors.send_agent_message()`: `request.x_app_id` Added
* `sdk.agent_connectors.react_to_agent_chat_message()`: `request.x_app_id` Added
* `sdk.agent_connectors.get_agent_connector()`: `request.x_app_id` Added
* `sdk.agent_connectors.update_agent_connector_access()`: `request.x_app_id` Added
* `sdk.agent_connectors.delete_agent_connector()`: `request.x_app_id` Added
* `sdk.agent_connectors.activate_agent_connector()`: `request.x_app_id` Added
* `sdk.agent_versions.list_agent_versions()`: `request.x_app_id` Added
* `sdk.agent_versions.get_agent_version()`: `request.x_app_id` Added
* `sdk.agent_versions.rollback_agent_version()`: `request.x_app_id` Added
* `sdk.agent_schedules.list_agent_schedules()`: `request.x_app_id` Added
* `sdk.agent_schedules.create_agent_schedule()`: `request.x_app_id` Added
* `sdk.agent_schedules.get_agent_schedule()`: `request.x_app_id` Added
* `sdk.agent_schedules.update_agent_schedule()`: `request.x_app_id` Added
* `sdk.agent_schedules.delete_agent_schedule()`: `request.x_app_id` Added
* `sdk.agent_schedules.pause_agent_schedule()`: `request.x_app_id` Added
* `sdk.agent_schedules.resume_agent_schedule()`: `request.x_app_id` Added
* `sdk.agent_runs.list_agent_runs()`: `request.x_app_id` Added
* `sdk.agent_runs.create_agent_run()`: `request.x_app_id` Added
* `sdk.agent_runs.create_agent_helper_run()`: `request.x_app_id` Added
* `sdk.agent_runs.stream_agent_run_events()`: `request.x_app_id` Added
* `sdk.agent_runs.cancel_agent_run()`: `request.x_app_id` Added
* `sdk.agent_runs.wake_agent_run()`: `request.x_app_id` Added
* `sdk.agent_runs.decide_agent_run_mcp_approval()`: `request.x_app_id` Added
* `sdk.agent_runs.resume_agent_run_tool_approval()`: `request.x_app_id` Added
* `sdk.agent_runs.get_agent_run()`: `request.x_app_id` Added
* `sdk.compute_catalog.list_accelerators()`: `request.x_app_id` Added
* `sdk.compute_catalog.get_accelerator()`: `request.x_app_id` Added
* `sdk.compute_catalog.list_compute_offers()`: `request.x_app_id` Added
* `sdk.compute_catalog.list_compute_providers()`: `request.x_app_id` Added
* `sdk.compute_catalog.create_compute_quote()`: `request.x_app_id` Added
* `sdk.compute_jobs.list_jobs()`: `request.x_app_id` Added
* `sdk.compute_jobs.create_job()`: `request.x_app_id` Added
* `sdk.compute_jobs.get_job()`: `request.x_app_id` Added
* `sdk.compute_jobs.list_job_events()`: `request.x_app_id` Added
* `sdk.compute_jobs.list_job_instances()`: `request.x_app_id` Added
* `sdk.compute_jobs.list_job_logs()`: `request.x_app_id` Added
* `sdk.compute_jobs.terminate_job()`: `request.x_app_id` Added
* `sdk.compute_pricing.get_pricing()`: `request.x_app_id` Added
* `sdk.compute_pricing.put_pricing()`: `request.x_app_id` Added
* `sdk.compute_secrets.list_compute_secrets()`: `request.x_app_id` Added
* `sdk.compute_secrets.create_compute_secret()`: `request.x_app_id` Added
* `sdk.compute_secrets.delete_compute_secret()`: `request.x_app_id` Added
* `sdk.compute_secrets.get_compute_secret()`: `request.x_app_id` Added
* `sdk.compute_secrets.rotate_compute_secret()`: `request.x_app_id` Added
* `sdk.compute_services.list_services()`: `request.x_app_id` Added
* `sdk.compute_services.create_service()`: `request.x_app_id` Added
* `sdk.compute_services.get_service()`: `request.x_app_id` Added
* `sdk.compute_services.list_service_events()`: `request.x_app_id` Added
* `sdk.compute_services.list_service_instances()`: `request.x_app_id` Added
* `sdk.compute_services.list_service_logs()`: `request.x_app_id` Added
* `sdk.compute_services.update_service_scaling()`: `request.x_app_id` Added
* `sdk.compute_services.terminate_service()`: `request.x_app_id` Added
* `sdk.compute_tenants.list_compute_tenants()`: `request.x_app_id` Added
* `sdk.compute_tenants.get_compute_tenant()`: `request.x_app_id` Added
* `sdk.compute_tenants.put_compute_tenant()`: `request.x_app_id` Added
* `sdk.compute_usage.get_compute_usage()`: `request.x_app_id` Added
* `sdk.compute_volumes.list_standalone_volumes()`: `request.x_app_id` Added
* `sdk.compute_volumes.create_standalone_volume()`: `request.x_app_id` Added
* `sdk.compute_volumes.delete_standalone_volume()`: `request.x_app_id` Added
* `sdk.compute_volumes.get_standalone_volume()`: `request.x_app_id` Added
* `sdk.compute_volumes.list_standalone_volume_attachments()`: `request.x_app_id` Added
* `sdk.repos.list()`: `request.x_app_id` Added
* `sdk.repos.create()`: `request.x_app_id` Added
* `sdk.repos.delete()`: `request.x_app_id` Added
* `sdk.repos.get()`: `request.x_app_id` Added
* `sdk.repos.update()`: `request.x_app_id` Added
* `sdk.repos.tags.list()`: `request.x_app_id` Added
* `sdk.repos.tags.delete()`: `request.x_app_id` Added
* `sdk.tracking.experiments.create()`: `request.x_app_id` Added
* `sdk.tracking.experiments.search()`: `request.x_app_id` Added
* `sdk.tracking.experiments.get()`: `request.x_app_id` Added
* `sdk.tracking.experiments.get_by_name()`: `request.x_app_id` Added
* `sdk.tracking.experiments.delete()`: `request.x_app_id` Added
* `sdk.tracking.runs.create()`: `request.x_app_id` Added
* `sdk.tracking.runs.get()`: `request.x_app_id` Added
* `sdk.tracking.runs.search()`: `request.x_app_id` Added
* `sdk.tracking.runs.update()`: `request.x_app_id` Added
* `sdk.tracking.runs.delete()`: `request.x_app_id` Added
* `sdk.tracking.runs.restore()`: `request.x_app_id` Added
* `sdk.tracking.runs.log_metric()`: `request.x_app_id` Added
* `sdk.tracking.runs.log_parameter()`: `request.x_app_id` Added
* `sdk.tracking.runs.set_tag()`: `request.x_app_id` Added
* `sdk.tracking.runs.delete_tag()`: `request.x_app_id` Added
* `sdk.tracking.runs.log_batch()`: `request.x_app_id` Added
* `sdk.tracking.runs.log_inputs()`: `request.x_app_id` Added
* `sdk.tracking.runs.get_metric_history()`: `request.x_app_id` Added
* `sdk.analytics.capture()`: `request.x_app_id` Added
* `sdk.datasets.list_generators()`: `request.x_app_id` Added
* `sdk.datasets.get_generator()`: `request.x_app_id` Added
* `sdk.datasets.quote_generator()`: `request.x_app_id` Added
* `sdk.datasets.list_generations()`: `request.x_app_id` Added
* `sdk.datasets.create_generation()`: `request.x_app_id` Added
* `sdk.datasets.get_generation()`: `request.x_app_id` Added
* `sdk.datasets.get_generation_logs()`: `request.x_app_id` Added
* `sdk.datasets.get_generation_events()`: `request.x_app_id` Added
* `sdk.datasets.cancel_generation()`: `request.x_app_id` Added
* `sdk.datasets.list_formats()`: `request.x_app_id` Added
* `sdk.datasets.get_format()`: `request.x_app_id` Added
* `sdk.flags.list()`: `request.x_app_id` Added
* `sdk.flags.create()`: `request.x_app_id` Added
* `sdk.flags.delete()`: `request.x_app_id` Added
* `sdk.flags.get()`: `request.x_app_id` Added
* `sdk.flags.update()`: `request.x_app_id` Added
* `sdk.flags.archive()`: `request.x_app_id` Added
* `sdk.flags.set_environment_state()`: `request.x_app_id` Added
* `sdk.flags.unarchive()`: `request.x_app_id` Added
* `sdk.flags.projects.list()`: `request.x_app_id` Added
* `sdk.flags.projects.create()`: `request.x_app_id` Added
* `sdk.flags.projects.delete()`: `request.x_app_id` Added
* `sdk.flags.projects.get()`: `request.x_app_id` Added
* `sdk.flags.projects.update()`: `request.x_app_id` Added
* `sdk.flags.audit.list()`: `request.x_app_id` Added
* `sdk.flags.environments.list()`: `request.x_app_id` Added
* `sdk.flags.environments.create()`: `request.x_app_id` Added
* `sdk.flags.environments.delete()`: `request.x_app_id` Added
* `sdk.flags.environments.update()`: `request.x_app_id` Added
* `sdk.flags.environments.evaluate()`: `request.x_app_id` Added
* `sdk.flags.environments.evaluate_with_traits()`: `request.x_app_id` Added
* `sdk.flags.environments.revoke_evaluation_key()`: `request.x_app_id` Added
* `sdk.flags.environments.generate_evaluation_key()`: `request.x_app_id` Added
* `sdk.status.get()`: `request.x_app_id` Added
* `sdk.status.incidents.list()`: `request.x_app_id` Added
* `sdk.status.incidents.get()`: `request.x_app_id` Added
* `sdk.support.cases.list()`: `request.x_app_id` Added
* `sdk.support.cases.create()`: `request.x_app_id` Added
* `sdk.support.cases.get()`: `request.x_app_id` Added
* `sdk.support.cases.comment()`: `request.x_app_id` Added
* `sdk.support.cases.resolve()`: `request.x_app_id` Added
* `sdk.audit.export_cases()`: `request.x_app_id` Added
* `sdk.audit.export_case()`: `request.x_app_id` Added
* `sdk.audit.verify_case_ledger()`: `request.x_app_id` Added
* `sdk.audit.export_requests()`: `request.x_app_id` Added
* `sdk.audit.export_findings()`: `request.x_app_id` Added
* `sdk.audit.export_finding()`: `request.x_app_id` Added
* `sdk.audit.get_export()`: `request.x_app_id` Added
* `sdk.audit.download_export()`: `request.x_app_id` Added
* `sdk.audit.metrics.inference()`: `request.x_app_id` Added
* `sdk.gdpr.org_exports.list()`: `request.x_app_id` Added
* `sdk.gdpr.org_exports.create()`: `request.x_app_id` Added
* `sdk.gdpr.org_exports.get()`: `request.x_app_id` Added
* `sdk.gdpr.org_exports.download()`: `request.x_app_id` Added
* `sdk.gdpr.privacy_requests.list()`: `request.x_app_id` Added
* `sdk.gdpr.privacy_requests.create()`: `request.x_app_id` Added
* `sdk.gdpr.privacy_requests.get()`: `request.x_app_id` Added

## v0.23.0 — 2026-12-10
### ⚠️ Breaking changes
* `sdk.llm.responses.create()`: `response` Changed
* `sdk.llm.responses.list()`: `response.data[].tools[].union(HelpersToolDefinition)` Added
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.tools[].union(HelpersToolDefinition)` Added
* `sdk.llm.responses.cancel()`: `response.tools[].union(HelpersToolDefinition)` Added
### Other changes
* `sdk.llm.responses.create()`: `request.tools[].union(HelpersToolDefinition)` Added
* `sdk.llm.speech.livekit_token()`: `request.llm.tools[].union(HelpersToolDefinition)` Added
* `sdk.tool_policy.update_tool_policy()`: `request.rules[].type.enum(helpers)` Added

## v0.22.0 — 2026-12-10
### ⚠️ Breaking changes
* `sdk.agent_versions.list_agent_versions()`: `response.data[].tools[]` Changed
* `sdk.agent_versions.get_agent_version()`: `response.tools[]` Changed
* `sdk.agents.create_agent()`:
  * `request.tools[]` Changed
  * `response.tools[]` Changed
* `sdk.agents.get_agent()`: `response.tools[]` Changed
* `sdk.agents.update_agent()`:
  * `request.tools[]` Changed
  * `response.tools[]` Changed
* `sdk.agents.restore_agent()`: `response.tools[]` Changed
* `sdk.agents.list_agents()`: `response.data[].tools[]` Changed
* `sdk.agent_versions.rollback_agent_version()`: `response.tools[]` Changed
### Other changes
* `sdk.agent_runs.create_agent_helper_run()`: Added
* `sdk.agent_runs.list_agent_runs()`: `response.data[].parent_run_id` Added
* `sdk.agent_runs.create_agent_run()`: `response.parent_run_id` Added
* `sdk.agent_runs.cancel_agent_run()`: `response.parent_run_id` Added
* `sdk.agent_runs.decide_agent_run_mcp_approval()`: `response.continuation_run.parent_run_id` Added
* `sdk.agent_runs.resume_agent_run_tool_approval()`: `response.continuation_run.parent_run_id` Added
* `sdk.agent_runs.get_agent_run()`: `response.parent_run_id` Added

## v0.21.2 — 2026-12-09
No SDK method changes.

## v0.21.1 — 2026-12-09
### Other changes
* `sdk.usage.costs()`: `response.data[]` Changed

## v0.21.0 — 2026-12-09
### ⚠️ Breaking changes
* `sdk.compute_pricing.get_pricing()`: `response` Changed
* `sdk.compute_pricing.put_pricing()`:
  * `request` Changed
  * `response` Changed

## v0.20.6 — 2026-12-09
### Other changes
* `sdk.compute_catalog.list_compute_offers()`: `response.data[].kind` Added
* `sdk.compute_catalog.list_compute_providers()`: `response.data[].kind` Added

## v0.20.5 — 2026-12-09
### Other changes
* `sdk.auth.cluster.invite_org_members()`: `request.security` Changed

## v0.20.4 — 2026-12-08
No SDK method changes.

## v0.20.3 — 2026-12-08
No SDK method changes.

## v0.20.2 — 2026-12-08
No SDK method changes.

## v0.20.1 — 2026-12-08
No SDK method changes.

## v0.20.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.llm.mcp_vault.create_server()`: `request.oauth` Changed
* `sdk.llm.mcp_vault.update_server()`: `request.oauth` Changed
### Other changes
* `sdk.llm.mcp_vault.create_server()`: `response` Changed
* `sdk.llm.mcp_vault.update_server()`: `response` Changed
* `sdk.llm.evals.update_suite()`: Added
* `sdk.llm.mcp_vault.list_servers()`: `response.data[]` Changed
* `sdk.llm.mcp_vault.get_server()`: `response` Changed

## v0.19.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.compute_services.create_service()`:
  * `request.service.volume` Removed
  * `response.volume` Removed
* `sdk.compute_volumes.delete_standalone_volume()`: `response` Changed
* `sdk.compute_catalog.create_compute_quote()`:
  * `request.service.volume` Removed
  * `response.price_breakdown_usd_hr` Removed
* `sdk.compute_pricing.get_pricing()`: `response` Changed
* `sdk.compute_pricing.put_pricing()`:
  * `request` Changed
  * `response` Changed
* `sdk.compute_services.list_services()`: `response.data[].volume` Removed
* `sdk.compute_services.update_service_scaling()`: `response.volume` Removed
* `sdk.compute_volumes.get_standalone_volume()`: `response` Changed
* `sdk.compute_services.get_service()`: `response.volume` Removed
* `sdk.compute_services.terminate_service()`: `response.volume` Removed
* `sdk.compute_volumes.list_standalone_volumes()`: `response.data[]` Changed
* `sdk.compute_volumes.create_standalone_volume()`: `response` Changed
### Other changes
* `sdk.compute_volumes.create_standalone_volume()`: `request` Changed
* `sdk.compute_catalog.list_compute_providers()`: `response.data[].volumes` Added
* `sdk.compute_catalog.list_compute_offers()`: `response.data[].capabilities` Changed

## v0.18.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.compute_pricing.put_pricing()`: `request` Changed
### Other changes
* `sdk.compute_pricing.put_pricing()`: `response` Changed
* `sdk.compute_pricing.get_pricing()`: `response` Changed

## v0.17.2 — 2026-12-08
No SDK method changes.

## v0.17.1 — 2026-12-08
### Other changes
* `sdk.llm.responses.create()`: `response.[].data` Changed
* `sdk.llm.responses.get()`: `response.[].data` Changed

## v0.17.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.compute_jobs.list_jobs()`: `response.data[]` Changed
* `sdk.compute_jobs.create_job()`: `response` Changed
* `sdk.compute_jobs.get_job()`: `response` Changed
* `sdk.compute_jobs.list_job_instances()`: `response.data[]` Changed
* `sdk.compute_jobs.terminate_job()`: `response` Changed
* `sdk.compute_services.list_services()`: `response.data[]` Changed
* `sdk.compute_services.create_service()`: `response` Changed
* `sdk.compute_services.get_service()`: `response` Changed
* `sdk.compute_services.list_service_instances()`:
  * `request.history` Removed
  * `response.data[]` Changed
* `sdk.compute_services.update_service_scaling()`: `response` Changed
* `sdk.compute_services.terminate_service()`: `response` Changed

## v0.16.7 — 2026-12-07
### Other changes
* `sdk.gdpr.org_exports.list()`: Added
* `sdk.gdpr.org_exports.create()`: Added
* `sdk.gdpr.org_exports.get()`: Added
* `sdk.gdpr.org_exports.download()`: Added
* `sdk.gdpr.privacy_requests.list()`: Added
* `sdk.gdpr.privacy_requests.create()`: Added
* `sdk.gdpr.privacy_requests.get()`: Added

## v0.16.6 — 2026-12-07
### Other changes
* `sdk.retention.get_retention_policy()`: Added
* `sdk.retention.update_retention_policy()`: Added

## v0.16.5 — 2026-12-07
### Other changes
* `sdk.llm.labelling.assign_items()`: Added
* `sdk.llm.labelling.get_queue()`: Added
* `sdk.llm.labelling.get_review_next()`: Added
* `sdk.llm.labelling.create_export()`: Added
* `sdk.llm.labelling.list_exports()`: Added
* `sdk.llm.labelling.list_export_items()`: Added
* `sdk.llm.labelling.get_export_schemas()`: Added
* `sdk.llm.labelling.publish_export()`: Added
* `sdk.llm.labelling.save_label()`: Added
* `sdk.llm.labelling.skip_slot()`: Added
* `sdk.llm.labelling.exclude_item()`: Added
* `sdk.llm.labelling.restore_item()`: Added
* `sdk.llm.labelling.review_item()`: Added
* `sdk.agent_connectors.react_to_agent_chat_message()`: Added
* `sdk.agent_connectors.send_agent_message()`: `request` Changed

## v0.16.4 — 2026-12-04
### Other changes
* `sdk.content_marking.get_content_marking()`: Added
* `sdk.content_marking.update_content_marking()`: Added
* `sdk.content_marking.get_cluster_content_marking()`: Added
* `sdk.content_marking.update_cluster_content_marking()`: Added

## v0.16.3 — 2026-12-04
### Other changes
* `sdk.agents.list_agent_secrets()`: Added
* `sdk.agents.create_agent_secret()`: Added
* `sdk.agents.get_agent_secret()`: Added
* `sdk.agents.update_agent_secret()`: Added
* `sdk.agents.delete_agent_secret()`: Added

## v0.16.2 — 2026-12-04
No SDK method changes.

## v0.16.1 — 2026-12-04
No SDK method changes.

## v0.16.0 — 2026-12-03
### ⚠️ Breaking changes
* `sdk.llm.responses.create()`: `response` Changed
* `sdk.llm.responses.list()`: `response.data[].tools[].union(MessageToolDefinition)` Added
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.tools[].union(MessageToolDefinition)` Added
* `sdk.llm.responses.cancel()`: `response.tools[].union(MessageToolDefinition)` Added
### Other changes
* `sdk.llm.responses.create()`: `request.tools[].union(MessageToolDefinition)` Added
* `sdk.llm.speech.livekit_token()`: `request.llm.tools[].union(MessageToolDefinition)` Added
* `sdk.tool_policy.update_tool_policy()`: `request.rules[].type.enum(message)` Added

## v0.15.0 — 2026-12-03
### ⚠️ Breaking changes
* `sdk.agent_versions.list_agent_versions()`: `response.data[].tools[]` Changed
* `sdk.agent_versions.rollback_agent_version()`: `response` Changed
* `sdk.agents.list_agents()`: `response.data[]` Changed
* `sdk.agents.create_agent()`:
  * `request` Changed
  * `response` Changed
* `sdk.agents.get_agent()`: `response` Changed
* `sdk.agents.update_agent()`:
  * `request` Changed
  * `response` Changed
* `sdk.agents.restore_agent()`: `response` Changed
* `sdk.agent_versions.get_agent_version()`: `response.tools[]` Changed
### Other changes
* `sdk.agent_connectors.activate_agent_connector()`: `response` Changed
* `sdk.agent_connectors.get_agent_connector()`: `response` Changed
* `sdk.agent_connectors.send_agent_message()`: Added
* `sdk.agent_connectors.create_agent_connector()`:
  * `request.body.union(slack)` Added
  * `response` Changed
* `sdk.agent_connectors.list_agent_connectors()`: `response.data[]` Changed
* `sdk.agent_connectors.update_agent_connector_access()`: Added
* `sdk.agent_runs.list_agent_runs()`: `response.data[].triggered_by` Added
* `sdk.agent_runs.create_agent_run()`: `response.triggered_by` Added
* `sdk.agent_runs.cancel_agent_run()`: `response.triggered_by` Added
* `sdk.agent_runs.decide_agent_run_mcp_approval()`: `response.continuation_run.triggered_by` Added
* `sdk.agent_runs.resume_agent_run_tool_approval()`: `response.continuation_run.triggered_by` Added
* `sdk.agent_runs.get_agent_run()`: `response.triggered_by` Added

## v0.14.2 — 2026-12-03
No SDK method changes.

## v0.14.1 — 2026-12-03
### Other changes
* `sdk.llm.labelling.create_project()`: Added
* `sdk.llm.labelling.list_projects()`: Added
* `sdk.llm.labelling.get_project()`: Added

## v0.14.0 — 2026-12-03
### ⚠️ Breaking changes
* `sdk.compute_catalog.create_compute_quote()`: `request.container.ports[].protocol` Changed
* `sdk.compute_jobs.create_job()`: `request.container.union(class (0)).ports[].protocol` Changed
* `sdk.compute_services.create_service()`: `request.container.union(class (0)).ports[].protocol` Changed
### Other changes
* `sdk.compute_catalog.list_compute_offers()`: `response.data[].capabilities.tcp_ports` Deprecated

## v0.13.5 — 2026-12-03
### Other changes
* `sdk.llm.vector_stores.create_file()`: `response` Changed
* `sdk.llm.vector_stores.list_files()`: `response.data[]` Changed
* `sdk.llm.vector_stores.get_file()`:
  * `request.failed_pages_after` Added
  * `response` Changed
* `sdk.llm.vector_stores.update_file()`: `response` Changed
* `sdk.llm.vector_stores.list_files_in_batch()`: `response.data[]` Changed

## v0.13.4 — 2026-12-03
### Other changes
* `sdk.auth.orgs.get_serviced_by()`: Added
* `sdk.auth.orgs.update_serviced_by()`: Added
* `sdk.usage.list_records()`: Added
* `sdk.llm.fine_tuning.create()`:
  * `request.pii_masking` Added
  * `response` Changed
* `sdk.llm.fine_tuning.list()`: `response.data[]` Changed
* `sdk.llm.fine_tuning.retrieve()`: `response` Changed
* `sdk.llm.fine_tuning.cancel()`: `response` Changed
* `sdk.llm.fine_tuning.pause()`: `response` Changed
* `sdk.llm.fine_tuning.resume()`: `response` Changed
* `sdk.llm.vector_stores.create()`:
  * `request.pii_masking` Added
  * `response.pii_masking` Added
* `sdk.llm.vector_stores.list()`: `response.data[].pii_masking` Added
* `sdk.llm.vector_stores.get()`: `response.pii_masking` Added
* `sdk.llm.vector_stores.update()`:
  * `request.pii_masking` Added
  * `response.pii_masking` Added
* `sdk.llm.vector_stores.create_file()`: `response.pii_masking_summary` Added
* `sdk.llm.vector_stores.list_files()`: `response.data[].pii_masking_summary` Added
* `sdk.llm.vector_stores.get_file()`: `response.pii_masking_summary` Added
* `sdk.llm.vector_stores.update_file()`: `response.pii_masking_summary` Added
* `sdk.llm.vector_stores.list_files_in_batch()`: `response.data[].pii_masking_summary` Added
* `sdk.guardrails.get_guardrails()`: `response` Changed
* `sdk.guardrails.update_guardrails()`:
  * `request.guardrails[].union(pii)` Added
  * `response.guardrails[].union(pii)` Added
* `sdk.guardrails.list_guardrails_policies()`: `response` Changed
* `sdk.guardrails.test_guardrails()`: `response` Changed
* `sdk.guardrails.get_cluster_default_guardrails()`: `response.guardrails[].union(pii)` Added
* `sdk.guardrails.update_cluster_default_guardrails()`:
  * `request.guardrails[].union(pii)` Added
  * `response.guardrails[].union(pii)` Added
* `sdk.guardrails.reset_cluster_default_guardrails()`: `response.guardrails[].union(pii)` Added
* `sdk.guardrails.get_guardrails_resource_policy()`: `response.policy.guardrails[].union(pii)` Added
* `sdk.guardrails.update_guardrails_resource_policy()`:
  * `request.guardrails[].union(pii)` Added
  * `response.policy.guardrails[].union(pii)` Added

## v0.13.3 — 2026-12-02
### Other changes
* `sdk.llm.conversations.create()`: `request.items[]` Changed
* `sdk.llm.conversations.list_items()`: `response.data[]` Changed
* `sdk.llm.conversations.create_items()`:
  * `request.items[]` Changed
  * `response.data[]` Changed
* `sdk.llm.conversations.get_item()`: `response` Changed
* `sdk.llm.responses.create()`:
  * `request.input.union(Array<Item>)[]` Changed
  * `response` Changed
* `sdk.llm.responses.list()`: `response.data[].instructions.union(Array<Item>)[]` Changed
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.instructions.union(Array<Item>)[]` Changed
* `sdk.llm.responses.cancel()`: `response.instructions.union(Array<Item>)[]` Changed
* `sdk.llm.responses.list_input_items()`: `response.data[]` Changed
* `sdk.llm.responses.compact()`:
  * `request.input.union(Array<Item>)[]` Changed
  * `response.output[]` Changed
* `sdk.llm.vector_stores.search()`: `response.data[].page_number` Added

## v0.13.2 — 2026-12-02
No SDK method changes.

## v0.13.1 — 2026-12-02
### Other changes
* `sdk.llm.feedback.get_response_feedback_stats()`: Added
* `sdk.llm.feedback.get_completion_feedback_stats()`: Added
* `sdk.llm.feedback.list_completion_feedback()`:
  * `request` Changed
  * `response.data[].agent_id` Added
* `sdk.llm.feedback.list_response_feedback()`:
  * `request` Changed
  * `response.data[].agent_id` Added
* `sdk.llm.feedback.export_completion_feedback()`: `request` Changed
* `sdk.llm.feedback.export_response_feedback()`: `request` Changed

## v0.13.0 — 2026-12-02
### ⚠️ Breaking changes
* `sdk.llm.evals.create_suite()`: `request.manifest.tasks[].grader` Changed
* `sdk.llm.evals.create_suite_version()`: `request.manifest.tasks[].grader` Changed
### Other changes
* `sdk.llm.evals.list_builtin_evaluators()`: Added
* `sdk.llm.evals.list_samples()`: `response.data[].candidate_trace` Changed

## v0.12.213 — 2026-12-01
### Other changes
* `sdk.llm.evals.list_quality_monitor_evaluators()`: Added
* `sdk.llm.evals.list_all_quality_drift_alerts()`: Added
* `sdk.llm.evals.list_quality_monitors()`: Added
* `sdk.llm.evals.create_quality_monitor()`: Added
* `sdk.llm.evals.get_quality_monitor()`: Added
* `sdk.llm.evals.update_quality_monitor()`: Added
* `sdk.llm.evals.delete_quality_monitor()`: Added
* `sdk.llm.evals.evaluate_quality_monitor()`: Added
* `sdk.llm.evals.recalibrate_quality_monitor()`: Added
* `sdk.llm.evals.list_quality_monitor_samples()`: Added
* `sdk.llm.evals.list_quality_monitor_alerts()`: Added
* `sdk.llm.evals.update_quality_drift_alert()`: Added

## v0.12.212 — 2026-12-01
### Other changes
* `sdk.llm.http_requests.send()`: `request` Changed

## v0.12.211 — 2026-12-01
### Other changes
* `sdk.auth.teams.attach_group()`: Added
* `sdk.auth.teams.list_groups()`: Added
* `sdk.auth.teams.detach_group()`: Added
* `sdk.auth.groups.create()`: Added
* `sdk.auth.groups.list()`: Added
* `sdk.auth.groups.get()`: Added
* `sdk.auth.groups.update()`: Added
* `sdk.auth.groups.delete()`: Added
* `sdk.auth.groups.add_user()`: Added
* `sdk.auth.groups.list_users()`: Added
* `sdk.auth.groups.remove_user()`: Added

## v0.12.210 — 2026-12-01
### Other changes
* `sdk.llm.evals.get_red_team_catalog()`: Added
* `sdk.llm.evals.create_red_team_suite()`: Added
* `sdk.llm.evals.create_suite()`: `request.manifest.tasks[]` Changed
* `sdk.llm.evals.create_suite_version()`: `request.manifest.tasks[]` Changed
* `sdk.llm.evals.list_samples()`: `response.data[].candidate_trace` Added
* `sdk.llm.evals.create_schedule()`:
  * `request.trigger_mode` Added
  * `response` Changed
* `sdk.llm.evals.list_schedules()`: `response.data[]` Changed
* `sdk.llm.evals.get_schedule()`: `response` Changed
* `sdk.llm.evals.update_schedule()`:
  * `request.trigger_mode` Added
  * `response` Changed
* `sdk.llm.evals.trigger_schedule()`: `response` Changed

## v0.12.209 — 2026-11-30
### Other changes
* `sdk.auth.orgs.list_roles()`: Added
* `sdk.auth.orgs.create_role()`: Added
* `sdk.auth.orgs.update_role()`: Added
* `sdk.auth.orgs.delete_role()`: Added
* `sdk.auth.orgs.set_member_roles()`: Added
* `sdk.auth.orgs.get_me()`: Added
* `sdk.auth.orgs.list_members()`: `response.members[]` Changed
* `sdk.auth.orgs.update_member()`: `response.member` Changed

## v0.12.208 — 2026-11-30
### Other changes
* `sdk.llm.audio.transcribe()`: Added
