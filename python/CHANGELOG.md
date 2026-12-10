# Changelog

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
