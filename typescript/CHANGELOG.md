# Changelog

## v0.67.0 — 2026-12-10
### ⚠️ Breaking changes
* `sdk.llm.responses.create()`: `response` Changed
* `sdk.llm.responses.list()`: `response.data[].tools[].union(HelpersToolDefinition)` Added
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.tools[].union(HelpersToolDefinition)` Added
* `sdk.llm.responses.cancel()`: `response.tools[].union(HelpersToolDefinition)` Added
### Other changes
* `sdk.llm.responses.create()`: `request.responsesCreateRequest.tools[].union(HelpersToolDefinition)` Added
* `sdk.llm.speech.livekitToken()`: `request.livekitTokenRequest.llm.tools[].union(HelpersToolDefinition)` Added
* `sdk.toolPolicy.updateToolPolicy()`: `request.rules[].type.enum(helpers)` Added

## v0.66.0 — 2026-12-10
### ⚠️ Breaking changes
* `sdk.agentVersions.listAgentVersions()`: `response.data[].tools[]` Changed
* `sdk.agentVersions.getAgentVersion()`: `response.tools[]` Changed
* `sdk.agents.createAgent()`:
  * `request.createAgentRequest.tools[]` Changed
  * `response.tools[]` Changed
* `sdk.agents.getAgent()`: `response.tools[]` Changed
* `sdk.agents.updateAgent()`:
  * `request.updateAgentRequest.tools[]` Changed
  * `response.tools[]` Changed
* `sdk.agents.restoreAgent()`: `response.tools[]` Changed
* `sdk.agents.listAgents()`: `response.data[].tools[]` Changed
* `sdk.agentVersions.rollbackAgentVersion()`: `response.tools[]` Changed
### Other changes
* `sdk.agentRuns.createAgentHelperRun()`: Added
* `sdk.agentRuns.listAgentRuns()`: `response.data[].parentRunId` Added
* `sdk.agentRuns.createAgentRun()`: `response.parentRunId` Added
* `sdk.agentRuns.cancelAgentRun()`: `response.parentRunId` Added
* `sdk.agentRuns.decideAgentRunMcpApproval()`: `response.continuationRun.parentRunId` Added
* `sdk.agentRuns.resumeAgentRunToolApproval()`: `response.continuationRun.parentRunId` Added
* `sdk.agentRuns.getAgentRun()`: `response.parentRunId` Added

## v0.65.2 — 2026-12-09
No SDK method changes.

## v0.65.1 — 2026-12-09
### Other changes
* `sdk.usage.costs()`: `response.data[]` Changed

## v0.65.0 — 2026-12-09
### ⚠️ Breaking changes
* `sdk.computePricing.getPricing()`: `response` Changed
* `sdk.computePricing.putPricing()`:
  * `request.computePricingUpdate` Changed
  * `response` Changed

## v0.64.6 — 2026-12-09
### Other changes
* `sdk.computeCatalog.listComputeOffers()`: `response.data[].kind` Added
* `sdk.computeCatalog.listComputeProviders()`: `response.data[].kind` Added

## v0.64.5 — 2026-12-09
### Other changes
* `sdk.auth.cluster.inviteOrgMembers()`: `request.security` Changed

## v0.64.4 — 2026-12-08
No SDK method changes.

## v0.64.3 — 2026-12-08
No SDK method changes.

## v0.64.2 — 2026-12-08
No SDK method changes.

## v0.64.1 — 2026-12-08
No SDK method changes.

## v0.64.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.llm.mcpVault.createServer()`: `request.createMcpServerRequest.oauth` Changed
* `sdk.llm.mcpVault.updateServer()`: `request.updateMcpServerRequest.oauth` Changed
### Other changes
* `sdk.llm.mcpVault.createServer()`: `response` Changed
* `sdk.llm.mcpVault.updateServer()`: `response` Changed
* `sdk.llm.evals.updateSuite()`: Added
* `sdk.llm.mcpVault.listServers()`: `response.data[]` Changed
* `sdk.llm.mcpVault.getServer()`: `response` Changed

## v0.63.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.computeServices.createService()`:
  * `request.computeResourceCreate.service.volume` Removed
  * `response.volume` Removed
* `sdk.computeVolumes.deleteStandaloneVolume()`: `response` Changed
* `sdk.computeCatalog.createComputeQuote()`:
  * `request.computeQuoteRequest.service.volume` Removed
  * `response.priceBreakdownUsdHr` Removed
* `sdk.computePricing.getPricing()`: `response` Changed
* `sdk.computePricing.putPricing()`:
  * `request.computePricingUpdate` Changed
  * `response` Changed
* `sdk.computeServices.listServices()`: `response.data[].volume` Removed
* `sdk.computeServices.updateServiceScaling()`: `response.volume` Removed
* `sdk.computeVolumes.getStandaloneVolume()`: `response` Changed
* `sdk.computeServices.getService()`: `response.volume` Removed
* `sdk.computeServices.terminateService()`: `response.volume` Removed
* `sdk.computeVolumes.listStandaloneVolumes()`: `response.data[]` Changed
* `sdk.computeVolumes.createStandaloneVolume()`: `response` Changed
### Other changes
* `sdk.computeVolumes.createStandaloneVolume()`: `request.computeStandaloneVolumeCreate` Changed
* `sdk.computeCatalog.listComputeProviders()`: `response.data[].volumes` Added
* `sdk.computeCatalog.listComputeOffers()`: `response.data[].capabilities` Changed

## v0.62.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.computePricing.putPricing()`: `request.computePricingUpdate` Changed
### Other changes
* `sdk.computePricing.putPricing()`: `response` Changed
* `sdk.computePricing.getPricing()`: `response` Changed

## v0.61.2 — 2026-12-08
No SDK method changes.

## v0.61.1 — 2026-12-08
### Other changes
* `sdk.llm.responses.create()`: `response.[].data` Changed
* `sdk.llm.responses.get()`: `response.[].data` Changed

## v0.61.0 — 2026-12-08
### ⚠️ Breaking changes
* `sdk.computeJobs.listJobs()`: `response.data[]` Changed
* `sdk.computeJobs.createJob()`: `response` Changed
* `sdk.computeJobs.getJob()`: `response` Changed
* `sdk.computeJobs.listJobInstances()`: `response.data[]` Changed
* `sdk.computeJobs.terminateJob()`: `response` Changed
* `sdk.computeServices.listServices()`: `response.data[]` Changed
* `sdk.computeServices.createService()`: `response` Changed
* `sdk.computeServices.getService()`: `response` Changed
* `sdk.computeServices.listServiceInstances()`:
  * `request.history` Removed
  * `response.data[]` Changed
* `sdk.computeServices.updateServiceScaling()`: `response` Changed
* `sdk.computeServices.terminateService()`: `response` Changed

## v0.60.7 — 2026-12-07
### Other changes
* `sdk.gdpr.orgExports.list()`: Added
* `sdk.gdpr.orgExports.create()`: Added
* `sdk.gdpr.orgExports.get()`: Added
* `sdk.gdpr.orgExports.download()`: Added
* `sdk.gdpr.privacyRequests.list()`: Added
* `sdk.gdpr.privacyRequests.create()`: Added
* `sdk.gdpr.privacyRequests.get()`: Added

## v0.60.6 — 2026-12-07
### Other changes
* `sdk.retention.getRetentionPolicy()`: Added
* `sdk.retention.updateRetentionPolicy()`: Added

## v0.60.5 — 2026-12-07
### Other changes
* `sdk.llm.labelling.assignItems()`: Added
* `sdk.llm.labelling.getQueue()`: Added
* `sdk.llm.labelling.getReviewNext()`: Added
* `sdk.llm.labelling.createExport()`: Added
* `sdk.llm.labelling.listExports()`: Added
* `sdk.llm.labelling.listExportItems()`: Added
* `sdk.llm.labelling.getExportSchemas()`: Added
* `sdk.llm.labelling.publishExport()`: Added
* `sdk.llm.labelling.saveLabel()`: Added
* `sdk.llm.labelling.skipSlot()`: Added
* `sdk.llm.labelling.excludeItem()`: Added
* `sdk.llm.labelling.restoreItem()`: Added
* `sdk.llm.labelling.reviewItem()`: Added
* `sdk.agentConnectors.reactToAgentChatMessage()`: Added
* `sdk.agentConnectors.sendAgentMessage()`: `request.requestBody` Changed

## v0.60.4 — 2026-12-04
### Other changes
* `sdk.contentMarking.getContentMarking()`: Added
* `sdk.contentMarking.updateContentMarking()`: Added
* `sdk.contentMarking.getClusterContentMarking()`: Added
* `sdk.contentMarking.updateClusterContentMarking()`: Added

## v0.60.3 — 2026-12-04
### Other changes
* `sdk.agents.listAgentSecrets()`: Added
* `sdk.agents.createAgentSecret()`: Added
* `sdk.agents.getAgentSecret()`: Added
* `sdk.agents.updateAgentSecret()`: Added
* `sdk.agents.deleteAgentSecret()`: Added

## v0.60.2 — 2026-12-04
No SDK method changes.

## v0.60.1 — 2026-12-04
No SDK method changes.

## v0.60.0 — 2026-12-03
### ⚠️ Breaking changes
* `sdk.llm.responses.create()`: `response` Changed
* `sdk.llm.responses.list()`: `response.data[].tools[].union(MessageToolDefinition)` Added
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.tools[].union(MessageToolDefinition)` Added
* `sdk.llm.responses.cancel()`: `response.tools[].union(MessageToolDefinition)` Added
### Other changes
* `sdk.llm.responses.create()`: `request.responsesCreateRequest.tools[].union(MessageToolDefinition)` Added
* `sdk.llm.speech.livekitToken()`: `request.livekitTokenRequest.llm.tools[].union(MessageToolDefinition)` Added
* `sdk.toolPolicy.updateToolPolicy()`: `request.rules[].type.enum(message)` Added

## v0.59.0 — 2026-12-03
### ⚠️ Breaking changes
* `sdk.agentConnectors.activateAgentConnector()`: `response` Changed
* `sdk.agentVersions.rollbackAgentVersion()`: `response` Changed
* `sdk.agents.listAgents()`: `response.data[]` Changed
* `sdk.agents.createAgent()`:
  * `request.createAgentRequest` Changed
  * `response` Changed
* `sdk.agents.getAgent()`: `response` Changed
* `sdk.agents.updateAgent()`:
  * `request.updateAgentRequest` Changed
  * `response` Changed
* `sdk.agents.restoreAgent()`: `response` Changed
* `sdk.agentConnectors.listAgentConnectors()`: `response.data[]` Changed
* `sdk.agentConnectors.getAgentConnector()`: `response` Changed
* `sdk.agentConnectors.createAgentConnector()`: `response` Changed
* `sdk.agentVersions.getAgentVersion()`: `response.tools[]` Changed
* `sdk.agentVersions.listAgentVersions()`: `response.data[].tools[]` Changed
### Other changes
* `sdk.agentConnectors.createAgentConnector()`: `request.createAgentConnectorRequest.union(slack)` Added
* `sdk.agentConnectors.sendAgentMessage()`: Added
* `sdk.agentConnectors.updateAgentConnectorAccess()`: Added
* `sdk.agentRuns.listAgentRuns()`: `response.data[].triggeredBy` Added
* `sdk.agentRuns.createAgentRun()`: `response.triggeredBy` Added
* `sdk.agentRuns.cancelAgentRun()`: `response.triggeredBy` Added
* `sdk.agentRuns.decideAgentRunMcpApproval()`: `response.continuationRun.triggeredBy` Added
* `sdk.agentRuns.resumeAgentRunToolApproval()`: `response.continuationRun.triggeredBy` Added
* `sdk.agentRuns.getAgentRun()`: `response.triggeredBy` Added

## v0.58.2 — 2026-12-03
No SDK method changes.

## v0.58.1 — 2026-12-03
### Other changes
* `sdk.llm.labelling.createProject()`: Added
* `sdk.llm.labelling.listProjects()`: Added
* `sdk.llm.labelling.getProject()`: Added

## v0.58.0 — 2026-12-03
### ⚠️ Breaking changes
* `sdk.computeCatalog.createComputeQuote()`: `request.computeQuoteRequest.container.ports[].protocol` Changed
* `sdk.computeJobs.createJob()`: `request.computeJobCreate.container.union(1).ports[].protocol` Changed
* `sdk.computeServices.createService()`: `request.computeResourceCreate.container.union(1).ports[].protocol` Changed
### Other changes
* `sdk.computeCatalog.listComputeOffers()`: `response.data[].capabilities.tcpPorts` Deprecated

## v0.57.1 — 2026-12-03
### Other changes
* `sdk.llm.vectorStores.createFile()`: `response` Changed
* `sdk.llm.vectorStores.listFiles()`: `response.data[]` Changed
* `sdk.llm.vectorStores.getFile()`:
  * `request.failedPagesAfter` Added
  * `response` Changed
* `sdk.llm.vectorStores.updateFile()`: `response` Changed
* `sdk.llm.vectorStores.listFilesInBatch()`: `response.data[]` Changed

## v0.57.0 — 2026-12-03
### ⚠️ Breaking changes
* `sdk.guardrails.getGuardrails()`: `response` Changed
* `sdk.guardrails.testGuardrails()`: `response` Changed
* `sdk.guardrails.listGuardrailsPolicies()`: `response` Changed
### Other changes
* `sdk.llm.fineTuning.cancel()`: `response` Changed
* `sdk.llm.vectorStores.listFiles()`: `response.data[].piiMaskingSummary` Added
* `sdk.llm.fineTuning.retrieve()`: `response` Changed
* `sdk.auth.orgs.getServicedBy()`: Added
* `sdk.llm.fineTuning.pause()`: `response` Changed
* `sdk.llm.fineTuning.resume()`: `response` Changed
* `sdk.llm.vectorStores.create()`:
  * `request.createVectorStoreRequest.piiMasking` Added
  * `response.piiMasking` Added
* `sdk.llm.vectorStores.list()`: `response.data[].piiMasking` Added
* `sdk.llm.vectorStores.get()`: `response.piiMasking` Added
* `sdk.llm.vectorStores.update()`:
  * `request.modifyVectorStoreRequest.piiMasking` Added
  * `response.piiMasking` Added
* `sdk.llm.vectorStores.createFile()`: `response.piiMaskingSummary` Added
* `sdk.llm.fineTuning.list()`: `response.data[]` Changed
* `sdk.llm.vectorStores.getFile()`: `response.piiMaskingSummary` Added
* `sdk.llm.vectorStores.updateFile()`: `response.piiMaskingSummary` Added
* `sdk.llm.vectorStores.listFilesInBatch()`: `response.data[].piiMaskingSummary` Added
* `sdk.llm.fineTuning.create()`:
  * `request.piiMasking` Added
  * `response` Changed
* `sdk.guardrails.updateGuardrails()`:
  * `request.updateGuardrailsRequest.guardrails[].union(pii)` Added
  * `response.guardrails[].union(pii)` Added
* `sdk.usage.listRecords()`: Added
* `sdk.auth.orgs.updateServicedBy()`: Added
* `sdk.guardrails.getClusterDefaultGuardrails()`: `response.guardrails[].union(pii)` Added
* `sdk.guardrails.updateClusterDefaultGuardrails()`:
  * `request.guardrails[].union(pii)` Added
  * `response.guardrails[].union(pii)` Added
* `sdk.guardrails.resetClusterDefaultGuardrails()`: `response.guardrails[].union(pii)` Added
* `sdk.guardrails.getGuardrailsResourcePolicy()`: `response.policy.guardrails[].union(pii)` Added
* `sdk.guardrails.updateGuardrailsResourcePolicy()`:
  * `request.guardrails[].union(pii)` Added
  * `response.policy.guardrails[].union(pii)` Added

## v0.56.3 — 2026-12-02
### Other changes
* `sdk.llm.conversations.create()`: `request.createConversationRequest.items[]` Changed
* `sdk.llm.conversations.listItems()`: `response.data[]` Changed
* `sdk.llm.conversations.createItems()`:
  * `request.createItemsRequest.items[]` Changed
  * `response.data[]` Changed
* `sdk.llm.conversations.getItem()`: `response` Changed
* `sdk.llm.responses.create()`:
  * `request.responsesCreateRequest.input.union(Array<Item>)[]` Changed
  * `response` Changed
* `sdk.llm.responses.list()`: `response.data[].instructions.union(Array<Item>)[]` Changed
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.instructions.union(Array<Item>)[]` Changed
* `sdk.llm.responses.cancel()`: `response.instructions.union(Array<Item>)[]` Changed
* `sdk.llm.responses.listInputItems()`: `response.data[]` Changed
* `sdk.llm.responses.compact()`:
  * `request.compactResponseRequest.input.union(Array<Item>)[]` Changed
  * `response.output[]` Changed
* `sdk.llm.vectorStores.search()`: `response.data[].pageNumber` Added

## v0.56.2 — 2026-12-02
No SDK method changes.

## v0.56.1 — 2026-12-02
### Other changes
* `sdk.llm.feedback.getResponseFeedbackStats()`: Added
* `sdk.llm.feedback.getCompletionFeedbackStats()`: Added
* `sdk.llm.feedback.listCompletionFeedback()`:
  * `request` Changed
  * `response.data[].agentId` Added
* `sdk.llm.feedback.listResponseFeedback()`:
  * `request` Changed
  * `response.data[].agentId` Added
* `sdk.llm.feedback.exportCompletionFeedback()`: `request` Changed
* `sdk.llm.feedback.exportResponseFeedback()`: `request` Changed

## v0.56.0 — 2026-12-02
### ⚠️ Breaking changes
* `sdk.llm.evals.createSuite()`: `request.createEvalSuiteRequest.manifest.tasks[].grader` Changed
* `sdk.llm.evals.createSuiteVersion()`: `request.createEvalSuiteVersionRequest.manifest.tasks[].grader` Changed
### Other changes
* `sdk.llm.evals.listBuiltinEvaluators()`: Added
* `sdk.llm.evals.listSamples()`: `response.data[].candidateTrace` Changed

## v0.55.116 — 2026-12-01
### Other changes
* `sdk.llm.evals.listQualityMonitorEvaluators()`: Added
* `sdk.llm.evals.listAllQualityDriftAlerts()`: Added
* `sdk.llm.evals.listQualityMonitors()`: Added
* `sdk.llm.evals.createQualityMonitor()`: Added
* `sdk.llm.evals.getQualityMonitor()`: Added
* `sdk.llm.evals.updateQualityMonitor()`: Added
* `sdk.llm.evals.deleteQualityMonitor()`: Added
* `sdk.llm.evals.evaluateQualityMonitor()`: Added
* `sdk.llm.evals.recalibrateQualityMonitor()`: Added
* `sdk.llm.evals.listQualityMonitorSamples()`: Added
* `sdk.llm.evals.listQualityMonitorAlerts()`: Added
* `sdk.llm.evals.updateQualityDriftAlert()`: Added

## v0.55.115 — 2026-12-01
### Other changes
* `sdk.llm.httpRequests.send()`: `request.sendHttpRequestRequest` Changed

## v0.55.114 — 2026-12-01
### Other changes
* `sdk.auth.teams.attachGroup()`: Added
* `sdk.auth.teams.listGroups()`: Added
* `sdk.auth.teams.detachGroup()`: Added
* `sdk.auth.groups.create()`: Added
* `sdk.auth.groups.list()`: Added
* `sdk.auth.groups.get()`: Added
* `sdk.auth.groups.update()`: Added
* `sdk.auth.groups.delete()`: Added
* `sdk.auth.groups.addUser()`: Added
* `sdk.auth.groups.listUsers()`: Added
* `sdk.auth.groups.removeUser()`: Added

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
