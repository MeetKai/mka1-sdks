# Changelog

## v0.24.0 — 2026-12-10
### ⚠️ Breaking changes
* `Sdk.Llm.Responses.Create()`: `response` Changed
* `Sdk.Llm.Responses.List()`: `response.data[].Tools[].union(HelpersToolDefinition)` Added
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.tools[].union(HelpersToolDefinition)` Added
* `Sdk.Llm.Responses.Cancel()`: `response.tools[].union(HelpersToolDefinition)` Added
### Other changes
* `Sdk.Llm.Responses.Create()`: `request.body.Tools[].union(HelpersToolDefinition)` Added
* `Sdk.Llm.Speech.LivekitToken()`: `request.body.Llm.Tools[].union(HelpersToolDefinition)` Added
* `Sdk.ToolPolicy.UpdateToolPolicy()`: `request.Rules[].Type.Enum(helpers)` Added

## v0.23.0 — 2026-12-10
### ⚠️ Breaking changes
* `Sdk.AgentVersions.ListAgentVersions()`: `response.data[].Tools[]` Changed
* `Sdk.AgentVersions.GetAgentVersion()`: `response.tools[]` Changed
* `Sdk.Agents.CreateAgent()`:
  * `request.body.Tools[]` Changed
  * `response.tools[]` Changed
* `Sdk.Agents.GetAgent()`: `response.tools[]` Changed
* `Sdk.Agents.UpdateAgent()`:
  * `request.body.Tools[]` Changed
  * `response.tools[]` Changed
* `Sdk.Agents.RestoreAgent()`: `response.tools[]` Changed
* `Sdk.Agents.ListAgents()`: `response.data[].Tools[]` Changed
* `Sdk.AgentVersions.RollbackAgentVersion()`: `response.tools[]` Changed
### Other changes
* `Sdk.AgentRuns.CreateAgentHelperRun()`: Added
* `Sdk.AgentRuns.ListAgentRuns()`: `response.data[].ParentRunId` Added
* `Sdk.AgentRuns.CreateAgentRun()`: `response.parentRunId` Added
* `Sdk.AgentRuns.CancelAgentRun()`: `response.parentRunId` Added
* `Sdk.AgentRuns.DecideAgentRunMcpApproval()`: `response.continuationRun.ParentRunId` Added
* `Sdk.AgentRuns.ResumeAgentRunToolApproval()`: `response.continuationRun.ParentRunId` Added
* `Sdk.AgentRuns.GetAgentRun()`: `response.parentRunId` Added

## v0.22.2 — 2026-12-09
No SDK method changes.

## v0.22.1 — 2026-12-09
### Other changes
* `Sdk.Usage.Costs()`: `response.data[]` Changed

## v0.22.0 — 2026-12-09
### ⚠️ Breaking changes
* `Sdk.ComputePricing.GetPricing()`: `response` Changed
* `Sdk.ComputePricing.PutPricing()`:
  * `request.body` Changed
  * `response` Changed

## v0.21.6 — 2026-12-09
### Other changes
* `Sdk.ComputeCatalog.ListComputeOffers()`: `response.data[].Kind` Added
* `Sdk.ComputeCatalog.ListComputeProviders()`: `response.data[].Kind` Added

## v0.21.5 — 2026-12-09
### Other changes
* `Sdk.Auth.Cluster.InviteOrgMembers()`: `request.security` Changed

## v0.21.4 — 2026-12-08
No SDK method changes.

## v0.21.3 — 2026-12-08
No SDK method changes.

## v0.21.2 — 2026-12-08
No SDK method changes.

## v0.21.1 — 2026-12-08
No SDK method changes.

## v0.21.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.Llm.McpVault.CreateServer()`: `request.body.Oauth` Changed
* `Sdk.Llm.McpVault.UpdateServer()`: `request.body.Oauth` Changed
### Other changes
* `Sdk.Llm.McpVault.CreateServer()`: `response` Changed
* `Sdk.Llm.McpVault.UpdateServer()`: `response` Changed
* `Sdk.Llm.Evals.UpdateSuite()`: Added
* `Sdk.Llm.McpVault.ListServers()`: `response.data[]` Changed
* `Sdk.Llm.McpVault.GetServer()`: `response` Changed

## v0.20.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.ComputeServices.CreateService()`:
  * `request.body.Service.Volume` Removed
  * `response.volume` Removed
* `Sdk.ComputeVolumes.DeleteStandaloneVolume()`: `response` Changed
* `Sdk.ComputeCatalog.CreateComputeQuote()`:
  * `request.body.Service.Volume` Removed
  * `response.priceBreakdownUsdHr` Removed
* `Sdk.ComputePricing.GetPricing()`: `response` Changed
* `Sdk.ComputePricing.PutPricing()`:
  * `request.body` Changed
  * `response` Changed
* `Sdk.ComputeServices.ListServices()`: `response.data[].Volume` Removed
* `Sdk.ComputeServices.UpdateServiceScaling()`: `response.volume` Removed
* `Sdk.ComputeVolumes.GetStandaloneVolume()`: `response` Changed
* `Sdk.ComputeServices.GetService()`: `response.volume` Removed
* `Sdk.ComputeServices.TerminateService()`: `response.volume` Removed
* `Sdk.ComputeVolumes.ListStandaloneVolumes()`: `response.data[]` Changed
* `Sdk.ComputeVolumes.CreateStandaloneVolume()`: `response` Changed
### Other changes
* `Sdk.ComputeVolumes.CreateStandaloneVolume()`: `request.body` Changed
* `Sdk.ComputeCatalog.ListComputeProviders()`: `response.data[].Volumes` Added
* `Sdk.ComputeCatalog.ListComputeOffers()`: `response.data[].Capabilities` Changed

## v0.19.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.ComputePricing.PutPricing()`: `request.body` Changed
### Other changes
* `Sdk.ComputePricing.PutPricing()`: `response` Changed
* `Sdk.ComputePricing.GetPricing()`: `response` Changed

## v0.18.2 — 2026-12-08
No SDK method changes.

## v0.18.1 — 2026-12-08
### Other changes
* `Sdk.Llm.Responses.Create()`: `response.[].Data` Changed
* `Sdk.Llm.Responses.Get()`: `response.[].Data` Changed

## v0.18.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.ComputeJobs.ListJobs()`: `response.data[]` Changed
* `Sdk.ComputeJobs.CreateJob()`: `response` Changed
* `Sdk.ComputeJobs.GetJob()`: `response` Changed
* `Sdk.ComputeJobs.ListJobInstances()`: `response.data[]` Changed
* `Sdk.ComputeJobs.TerminateJob()`: `response` Changed
* `Sdk.ComputeServices.ListServices()`: `response.data[]` Changed
* `Sdk.ComputeServices.CreateService()`: `response` Changed
* `Sdk.ComputeServices.GetService()`: `response` Changed
* `Sdk.ComputeServices.ListServiceInstances()`:
  * `request.History` Removed
  * `response.data[]` Changed
* `Sdk.ComputeServices.UpdateServiceScaling()`: `response` Changed
* `Sdk.ComputeServices.TerminateService()`: `response` Changed

## v0.17.7 — 2026-12-07
### Other changes
* `Sdk.Gdpr.OrgExports.List()`: Added
* `Sdk.Gdpr.OrgExports.Create()`: Added
* `Sdk.Gdpr.OrgExports.Get()`: Added
* `Sdk.Gdpr.OrgExports.Download()`: Added
* `Sdk.Gdpr.PrivacyRequests.List()`: Added
* `Sdk.Gdpr.PrivacyRequests.Create()`: Added
* `Sdk.Gdpr.PrivacyRequests.Get()`: Added

## v0.17.6 — 2026-12-07
### Other changes
* `Sdk.Retention.GetRetentionPolicy()`: Added
* `Sdk.Retention.UpdateRetentionPolicy()`: Added

## v0.17.5 — 2026-12-07
### Other changes
* `Sdk.Llm.Labelling.AssignItems()`: Added
* `Sdk.Llm.Labelling.GetQueue()`: Added
* `Sdk.Llm.Labelling.GetReviewNext()`: Added
* `Sdk.Llm.Labelling.CreateExport()`: Added
* `Sdk.Llm.Labelling.ListExports()`: Added
* `Sdk.Llm.Labelling.ListExportItems()`: Added
* `Sdk.Llm.Labelling.GetExportSchemas()`: Added
* `Sdk.Llm.Labelling.PublishExport()`: Added
* `Sdk.Llm.Labelling.SaveLabel()`: Added
* `Sdk.Llm.Labelling.SkipSlot()`: Added
* `Sdk.Llm.Labelling.ExcludeItem()`: Added
* `Sdk.Llm.Labelling.RestoreItem()`: Added
* `Sdk.Llm.Labelling.ReviewItem()`: Added
* `Sdk.AgentConnectors.ReactToAgentChatMessage()`: Added
* `Sdk.AgentConnectors.SendAgentMessage()`: `request.body` Changed

## v0.17.4 — 2026-12-04
### Other changes
* `Sdk.ContentMarking.GetContentMarking()`: Added
* `Sdk.ContentMarking.UpdateContentMarking()`: Added
* `Sdk.ContentMarking.GetClusterContentMarking()`: Added
* `Sdk.ContentMarking.UpdateClusterContentMarking()`: Added

## v0.17.3 — 2026-12-04
### Other changes
* `Sdk.Agents.ListAgentSecrets()`: Added
* `Sdk.Agents.CreateAgentSecret()`: Added
* `Sdk.Agents.GetAgentSecret()`: Added
* `Sdk.Agents.UpdateAgentSecret()`: Added
* `Sdk.Agents.DeleteAgentSecret()`: Added

## v0.17.2 — 2026-12-04
No SDK method changes.

## v0.17.1 — 2026-12-04
No SDK method changes.

## v0.17.0 — 2026-12-03
### ⚠️ Breaking changes
* `Sdk.Llm.Responses.Create()`: `response` Changed
* `Sdk.Llm.Responses.List()`: `response.data[].Tools[].union(MessageToolDefinition)` Added
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.tools[].union(MessageToolDefinition)` Added
* `Sdk.Llm.Responses.Cancel()`: `response.tools[].union(MessageToolDefinition)` Added
### Other changes
* `Sdk.Llm.Responses.Create()`: `request.body.Tools[].union(MessageToolDefinition)` Added
* `Sdk.Llm.Speech.LivekitToken()`: `request.body.Llm.Tools[].union(MessageToolDefinition)` Added
* `Sdk.ToolPolicy.UpdateToolPolicy()`: `request.Rules[].Type.Enum(message)` Added

## v0.16.0 — 2026-12-03
### ⚠️ Breaking changes
* `Sdk.AgentConnectors.ActivateAgentConnector()`: `response` Changed
* `Sdk.AgentVersions.RollbackAgentVersion()`: `response` Changed
* `Sdk.Agents.ListAgents()`: `response.data[]` Changed
* `Sdk.Agents.CreateAgent()`:
  * `request.body` Changed
  * `response` Changed
* `Sdk.Agents.GetAgent()`: `response` Changed
* `Sdk.Agents.UpdateAgent()`:
  * `request.body` Changed
  * `response` Changed
* `Sdk.Agents.RestoreAgent()`: `response` Changed
* `Sdk.AgentConnectors.ListAgentConnectors()`: `response.data[]` Changed
* `Sdk.AgentConnectors.GetAgentConnector()`: `response` Changed
* `Sdk.AgentConnectors.CreateAgentConnector()`: `response` Changed
* `Sdk.AgentVersions.GetAgentVersion()`: `response.tools[]` Changed
* `Sdk.AgentVersions.ListAgentVersions()`: `response.data[].Tools[]` Changed
### Other changes
* `Sdk.AgentConnectors.CreateAgentConnector()`: `request.body.union(slack)` Added
* `Sdk.AgentConnectors.SendAgentMessage()`: Added
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`: Added
* `Sdk.AgentRuns.ListAgentRuns()`: `response.data[].TriggeredBy` Added
* `Sdk.AgentRuns.CreateAgentRun()`: `response.triggeredBy` Added
* `Sdk.AgentRuns.CancelAgentRun()`: `response.triggeredBy` Added
* `Sdk.AgentRuns.DecideAgentRunMcpApproval()`: `response.continuationRun.TriggeredBy` Added
* `Sdk.AgentRuns.ResumeAgentRunToolApproval()`: `response.continuationRun.TriggeredBy` Added
* `Sdk.AgentRuns.GetAgentRun()`: `response.triggeredBy` Added

## v0.15.2 — 2026-12-03
No SDK method changes.

## v0.15.1 — 2026-12-03
### Other changes
* `Sdk.Llm.Labelling.CreateProject()`: Added
* `Sdk.Llm.Labelling.ListProjects()`: Added
* `Sdk.Llm.Labelling.GetProject()`: Added

## v0.15.0 — 2026-12-03
### ⚠️ Breaking changes
* `Sdk.ComputeCatalog.CreateComputeQuote()`: `request.body.Container.Ports[].Protocol` Changed
* `Sdk.ComputeJobs.CreateJob()`: `request.body.Container.union(class (0)).Ports[].Protocol` Changed
* `Sdk.ComputeServices.CreateService()`: `request.body.Container.union(class (0)).Ports[].Protocol` Changed
### Other changes
* `Sdk.ComputeCatalog.ListComputeOffers()`: `response.data[].Capabilities.TcpPorts` Deprecated

## v0.14.1 — 2026-12-03
### Other changes
* `Sdk.Llm.VectorStores.CreateFile()`: `response` Changed
* `Sdk.Llm.VectorStores.ListFiles()`: `response.data[]` Changed
* `Sdk.Llm.VectorStores.GetFile()`:
  * `request.failedPagesAfter` Added
  * `response` Changed
* `Sdk.Llm.VectorStores.UpdateFile()`: `response` Changed
* `Sdk.Llm.VectorStores.ListFilesInBatch()`: `response.data[]` Changed

## v0.14.0 — 2026-12-03
### ⚠️ Breaking changes
* `Sdk.Guardrails.GetGuardrails()`: `response` Changed
* `Sdk.Guardrails.TestGuardrails()`: `response` Changed
* `Sdk.Guardrails.ListGuardrailsPolicies()`: `response` Changed
### Other changes
* `Sdk.Llm.FineTuning.Cancel()`: `response` Changed
* `Sdk.Llm.VectorStores.ListFiles()`: `response.data[].PiiMaskingSummary` Added
* `Sdk.Llm.FineTuning.Retrieve()`: `response` Changed
* `Sdk.Auth.Orgs.GetServicedBy()`: Added
* `Sdk.Llm.FineTuning.Pause()`: `response` Changed
* `Sdk.Llm.FineTuning.Resume()`: `response` Changed
* `Sdk.Llm.VectorStores.Create()`:
  * `request.body.PiiMasking` Added
  * `response.piiMasking` Added
* `Sdk.Llm.VectorStores.List()`: `response.data[].PiiMasking` Added
* `Sdk.Llm.VectorStores.Get()`: `response.piiMasking` Added
* `Sdk.Llm.VectorStores.Update()`:
  * `request.body.PiiMasking` Added
  * `response.piiMasking` Added
* `Sdk.Llm.VectorStores.CreateFile()`: `response.piiMaskingSummary` Added
* `Sdk.Llm.FineTuning.List()`: `response.data[]` Changed
* `Sdk.Llm.VectorStores.GetFile()`: `response.piiMaskingSummary` Added
* `Sdk.Llm.VectorStores.UpdateFile()`: `response.piiMaskingSummary` Added
* `Sdk.Llm.VectorStores.ListFilesInBatch()`: `response.data[].PiiMaskingSummary` Added
* `Sdk.Llm.FineTuning.Create()`:
  * `request.PiiMasking` Added
  * `response` Changed
* `Sdk.Guardrails.UpdateGuardrails()`:
  * `request.body.Guardrails[].union(pii)` Added
  * `response.guardrails[].union(pii)` Added
* `Sdk.Usage.ListRecords()`: Added
* `Sdk.Auth.Orgs.UpdateServicedBy()`: Added
* `Sdk.Guardrails.GetClusterDefaultGuardrails()`: `response.guardrails[].union(pii)` Added
* `Sdk.Guardrails.UpdateClusterDefaultGuardrails()`:
  * `request.Guardrails[].union(pii)` Added
  * `response.guardrails[].union(pii)` Added
* `Sdk.Guardrails.ResetClusterDefaultGuardrails()`: `response.guardrails[].union(pii)` Added
* `Sdk.Guardrails.GetGuardrailsResourcePolicy()`: `response.policy.Guardrails[].union(pii)` Added
* `Sdk.Guardrails.UpdateGuardrailsResourcePolicy()`:
  * `request.Guardrails[].union(pii)` Added
  * `response.policy.Guardrails[].union(pii)` Added

## v0.13.2 — 2026-12-02
### Other changes
* `Sdk.Llm.Conversations.Create()`: `request.body.Items[]` Changed
* `Sdk.Llm.Conversations.ListItems()`: `response.data[]` Changed
* `Sdk.Llm.Conversations.CreateItems()`:
  * `request.body.Items[]` Changed
  * `response.data[]` Changed
* `Sdk.Llm.Conversations.GetItem()`: `response` Changed
* `Sdk.Llm.Responses.Create()`:
  * `request.body.Input.union(Array<Item>)[]` Changed
  * `response` Changed
* `Sdk.Llm.Responses.List()`: `response.data[].Instructions.union(Array<Item>)[]` Changed
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.instructions.union(Array<Item>)[]` Changed
* `Sdk.Llm.Responses.Cancel()`: `response.instructions.union(Array<Item>)[]` Changed
* `Sdk.Llm.Responses.ListInputItems()`: `response.data[]` Changed
* `Sdk.Llm.Responses.Compact()`:
  * `request.body.Input.union(Array<Item>)[]` Changed
  * `response.output[]` Changed
* `Sdk.Llm.VectorStores.Search()`: `response.data[].PageNumber` Added

## v0.13.1 — 2026-12-02
No SDK method changes.

## v0.13.0 — 2026-12-02
### ⚠️ Breaking changes
* `Sdk.Llm.Feedback.ExportCompletionFeedback()`: `request` Changed
* `Sdk.Llm.Feedback.ExportResponseFeedback()`: `request` Changed
### Other changes
* `Sdk.Llm.Feedback.GetResponseFeedbackStats()`: Added
* `Sdk.Llm.Feedback.GetCompletionFeedbackStats()`: Added
* `Sdk.Llm.Feedback.ListCompletionFeedback()`:
  * `request` Changed
  * `response.data[].AgentId` Added
* `Sdk.Llm.Feedback.ListResponseFeedback()`:
  * `request` Changed
  * `response.data[].AgentId` Added

## v0.12.0 — 2026-12-02
### ⚠️ Breaking changes
* `Sdk.Llm.Evals.CreateSuite()`: `request.body.Manifest.Tasks[].Grader` Changed
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `request.body.Manifest.Tasks[].Grader` Changed
### Other changes
* `Sdk.Llm.Evals.ListBuiltinEvaluators()`: Added
* `Sdk.Llm.Evals.ListSamples()`: `response.data[].CandidateTrace` Changed

## v0.11.241 — 2026-12-01
### Other changes
* `Sdk.Llm.Evals.ListQualityMonitorEvaluators()`: Added
* `Sdk.Llm.Evals.ListAllQualityDriftAlerts()`: Added
* `Sdk.Llm.Evals.ListQualityMonitors()`: Added
* `Sdk.Llm.Evals.CreateQualityMonitor()`: Added
* `Sdk.Llm.Evals.GetQualityMonitor()`: Added
* `Sdk.Llm.Evals.UpdateQualityMonitor()`: Added
* `Sdk.Llm.Evals.DeleteQualityMonitor()`: Added
* `Sdk.Llm.Evals.EvaluateQualityMonitor()`: Added
* `Sdk.Llm.Evals.RecalibrateQualityMonitor()`: Added
* `Sdk.Llm.Evals.ListQualityMonitorSamples()`: Added
* `Sdk.Llm.Evals.ListQualityMonitorAlerts()`: Added
* `Sdk.Llm.Evals.UpdateQualityDriftAlert()`: Added

## v0.11.240 — 2026-12-01
### Other changes
* `Sdk.Llm.HttpRequests.Send()`: `request.body` Changed

## v0.11.239 — 2026-12-01
### Other changes
* `Sdk.Auth.Teams.AttachGroup()`: Added
* `Sdk.Auth.Teams.ListGroups()`: Added
* `Sdk.Auth.Teams.DetachGroup()`: Added
* `Sdk.Auth.Groups.Create()`: Added
* `Sdk.Auth.Groups.List()`: Added
* `Sdk.Auth.Groups.Get()`: Added
* `Sdk.Auth.Groups.Update()`: Added
* `Sdk.Auth.Groups.Delete()`: Added
* `Sdk.Auth.Groups.AddUser()`: Added
* `Sdk.Auth.Groups.ListUsers()`: Added
* `Sdk.Auth.Groups.RemoveUser()`: Added

## v0.11.238 — 2026-12-01
### Other changes
* `Sdk.Llm.Evals.GetRedTeamCatalog()`: Added
* `Sdk.Llm.Evals.CreateRedTeamSuite()`: Added
* `Sdk.Llm.Evals.CreateSuite()`: `request.body.Manifest.Tasks[]` Changed
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `request.body.Manifest.Tasks[]` Changed
* `Sdk.Llm.Evals.ListSamples()`: `response.data[].CandidateTrace` Added
* `Sdk.Llm.Evals.CreateSchedule()`:
  * `request.body.TriggerMode` Added
  * `response` Changed
* `Sdk.Llm.Evals.ListSchedules()`: `response.data[]` Changed
* `Sdk.Llm.Evals.GetSchedule()`: `response` Changed
* `Sdk.Llm.Evals.UpdateSchedule()`:
  * `request.body.TriggerMode` Added
  * `response` Changed
* `Sdk.Llm.Evals.TriggerSchedule()`: `response` Changed

## v0.11.237 — 2026-11-30
### Other changes
* `Sdk.Auth.Orgs.ListRoles()`: Added
* `Sdk.Auth.Orgs.CreateRole()`: Added
* `Sdk.Auth.Orgs.UpdateRole()`: Added
* `Sdk.Auth.Orgs.DeleteRole()`: Added
* `Sdk.Auth.Orgs.SetMemberRoles()`: Added
* `Sdk.Auth.Orgs.GetMe()`: Added
* `Sdk.Auth.Orgs.ListMembers()`: `response.members[]` Changed
* `Sdk.Auth.Orgs.UpdateMember()`: `response.member` Changed

## v0.11.236 — 2026-11-30
### Other changes
* `Sdk.Llm.Audio.Transcribe()`: Added
