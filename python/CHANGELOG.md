# Changelog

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
