# Changelog

## v0.55.113 — 2026-12-01
### Other changes
* `sdk.llm.evals.getRedTeamCatalog()`: Added
* `sdk.llm.evals.createRedTeamSuite()`: Added
* `sdk.llm.evals.createSuite()`: `request.createEvalSuiteRequest.manifest.tasks[]` Changed
* `sdk.llm.evals.createSuiteVersion()`: `request.createEvalSuiteVersionRequest.manifest.tasks[]` Changed
* `sdk.llm.evals.listSamples()`: `response.data[].candidateTrace` Added
* `sdk.llm.evals.createSchedule()`:
  * `request.createEvalScheduleRequest.triggerMode` Added
  * `response` Changed
* `sdk.llm.evals.listSchedules()`: `response.data[]` Changed
* `sdk.llm.evals.getSchedule()`: `response` Changed
* `sdk.llm.evals.updateSchedule()`:
  * `request.updateEvalScheduleRequest.triggerMode` Added
  * `response` Changed
* `sdk.llm.evals.triggerSchedule()`: `response` Changed

## v0.55.112 — 2026-11-30
### Other changes
* `sdk.auth.orgs.listRoles()`: Added
* `sdk.auth.orgs.createRole()`: Added
* `sdk.auth.orgs.updateRole()`: Added
* `sdk.auth.orgs.deleteRole()`: Added
* `sdk.auth.orgs.setMemberRoles()`: Added
* `sdk.auth.orgs.getMe()`: Added
* `sdk.auth.orgs.listMembers()`: `response.members[]` Changed
* `sdk.auth.orgs.updateMember()`: `response.member` Changed

## v0.55.111 — 2026-11-30
### Other changes
* `sdk.llm.audio.transcribe()`: Added
