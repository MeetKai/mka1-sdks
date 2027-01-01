# Changelog

## v0.75.24 — 2027-01-01
### Other changes
* `sdk.guardrails.getGuardrails()`: `response` Changed
* `sdk.guardrails.updateGuardrails()`:
  * `request.updateGuardrailsRequest.guardrails[]` Changed
  * `response.guardrails[]` Changed
* `sdk.guardrails.listGuardrailsPolicies()`: `response` Changed
* `sdk.guardrails.getClusterDefaultGuardrails()`: `response.guardrails[]` Changed
* `sdk.guardrails.updateClusterDefaultGuardrails()`:
  * `request.guardrails[]` Changed
  * `response.guardrails[]` Changed
* `sdk.guardrails.resetClusterDefaultGuardrails()`: `response.guardrails[]` Changed
* `sdk.guardrails.getGuardrailsResourcePolicy()`: `response.policy.guardrails[]` Changed
* `sdk.guardrails.updateGuardrailsResourcePolicy()`:
  * `request.guardrails[]` Changed
  * `response.policy.guardrails[]` Changed

## v0.75.23 — 2026-12-31
### Other changes
* `sdk.audit.exportCases()`: `response.[].harmCategories` Added
* `sdk.audit.exportCase()`: `response.safetyReview.harmCategories` Added

## v0.75.22 — 2026-12-31
### Other changes
* `sdk.computeSecrets.rotateComputeSecret()`: `request.computeSecretRotate.expiresAt` Changed

## v0.75.21 — 2026-12-31
### Other changes
* `sdk.llm.models.addCatalogEntry()`: `request.decisionCapabilities.inputOverflow` Added
* `sdk.llm.models.updateCatalogEntry()`: `request.decisionCapabilities.inputOverflow` Added

## v0.75.20 — 2026-12-31
### Other changes
* `sdk.llm.models.getQuota()`: `response.requestLimits` Added

## v0.75.19 — 2026-12-31
No SDK method changes.

## v0.75.18 — 2026-12-31
### Other changes
* `sdk.llm.configVersions.list()`: Added
* `sdk.llm.configVersions.restore()`: Added
* `sdk.llm.prompts.restoreVersion()`: Added
* `sdk.llm.evals.updateSuite()`: `request.updateEvalSuiteRequest.activeVersion` Added
* `sdk.llm.prompts.create()`: `response.version.restoredFrom` Added
* `sdk.llm.prompts.createVersion()`: `response.restoredFrom` Added
* `sdk.llm.prompts.listVersions()`: `response.data[].restoredFrom` Added
* `sdk.llm.prompts.getVersion()`: `response.restoredFrom` Added

## v0.75.17 — 2026-12-31
### Other changes
* `sdk.computeCatalog.listComputeOffers()`: `response.data[].gpuQuota` Added

## v0.75.16 — 2026-12-31
### Other changes
* `sdk.llm.models.listUnpricedModels()`: Added

## v0.75.15 — 2026-12-31
### Other changes
* `sdk.agents.listFunctionToolVersions()`: `error.status[503]` Added
* `sdk.agents.listOpenApiToolSetVersions()`: `error.status[503]` Added

## v0.75.14 — 2026-12-31
### Other changes
* `sdk.agents.listAgents()`: `response.data[].routingPolicy` Added
* `sdk.agents.createAgent()`:
  * `request.createAgentRequest.routingPolicy` Added
  * `response.routingPolicy` Added
* `sdk.agents.getAgent()`: `response.routingPolicy` Added
* `sdk.agents.updateAgent()`:
  * `request.updateAgentRequest.routingPolicy` Added
  * `response.routingPolicy` Added
* `sdk.agents.restoreAgent()`: `response.routingPolicy` Added
* `sdk.agentVersions.listAgentVersions()`: `response.data[].routingPolicy` Added
* `sdk.agentVersions.getAgentVersion()`: `response.routingPolicy` Added
* `sdk.agentVersions.rollbackAgentVersion()`: `response.routingPolicy` Added

## v0.75.13 — 2026-12-31
### Other changes
* `sdk.llm.responses.create()`: `request.responsesCreateRequest.routingPolicy` Added

## v0.75.12 — 2026-12-31
No SDK method changes.

## v0.75.11 — 2026-12-31
### Other changes
* `sdk.llm.evals.updateRun()`: Added

## v0.75.10 — 2026-12-31
### Other changes
* `sdk.sandbox.networkPolicies.listVersions()`: Added
* `sdk.sandbox.networkPolicies.restoreVersion()`: Added
* `sdk.sandbox.resourcePolicies.listVersions()`: Added
* `sdk.sandbox.resourcePolicies.restoreVersion()`: Added

## v0.75.9 — 2026-12-31
### Other changes
* `sdk.auth.orgs.listRoleVersions()`: Added
* `sdk.auth.orgs.restoreRoleVersion()`: Added
* `sdk.auth.orgs.listInboundRulesVersions()`: Added
* `sdk.auth.orgs.restoreInboundRulesVersion()`: Added

## v0.75.8 — 2026-12-31
### Other changes
* `sdk.budgets.listVersions()`: Added
* `sdk.budgets.restoreVersion()`: Added
* `sdk.budgets.list()`: `response.data[]` Changed
* `sdk.budgets.getOrg()`: `response.data[]` Changed
* `sdk.budgets.setOrg()`: `response` Changed
* `sdk.budgets.getApiKey()`: `response.data[]` Changed
* `sdk.budgets.setApiKey()`: `response` Changed
* `sdk.budgets.getUser()`: `response.data[]` Changed
* `sdk.budgets.setUser()`: `response` Changed
* `sdk.budgets.getTeam()`: `response.data[]` Changed
* `sdk.budgets.setTeam()`: `response` Changed
* `sdk.budgets.getExternalUser()`: `response.data[]` Changed
* `sdk.budgets.setExternalUser()`: `response` Changed
* `sdk.budgets.getUserDefault()`: `response.data[]` Changed
* `sdk.budgets.setUserDefault()`: `response` Changed
* `sdk.budgets.getTeamDefault()`: `response.data[]` Changed
* `sdk.budgets.setTeamDefault()`: `response` Changed
* `sdk.budgets.getExternalUserDefault()`: `response.data[]` Changed
* `sdk.budgets.setExternalUserDefault()`: `response` Changed

## v0.75.7 — 2026-12-30
No SDK method changes.

## v0.75.6 — 2026-12-30
### Other changes
* `sdk.audit.listStreams()`: Added
* `sdk.audit.createStream()`: Added
* `sdk.audit.getStream()`: Added
* `sdk.audit.updateStream()`: Added
* `sdk.audit.deleteStream()`: Added
* `sdk.audit.testStream()`: Added

## v0.75.5 — 2026-12-30
### Other changes
* `sdk.agents.listFunctionToolVersions()`: Added
* `sdk.agents.restoreFunctionToolVersion()`: Added
* `sdk.agents.listOpenApiToolSetVersions()`: Added
* `sdk.agents.restoreOpenApiToolSetVersion()`: Added
* `sdk.agentVersions.listAgentVersions()`: `response.data[].createdBy` Added
* `sdk.agentVersions.getAgentVersion()`: `response.createdBy` Added

## v0.75.4 — 2026-12-29
### Other changes
* `sdk.llm.evals.createSuiteVersion()`: `response.createdBy` Added
* `sdk.llm.evals.listSuiteVersions()`: `response.data[].createdBy` Added
* `sdk.llm.evals.getSuiteVersion()`: `response.createdBy` Added
* `sdk.llm.prompts.create()`: `response.version.createdBy` Added
* `sdk.llm.prompts.createVersion()`: `response.createdBy` Added
* `sdk.llm.prompts.listVersions()`: `response.data[].createdBy` Added
* `sdk.llm.prompts.getVersion()`: `response.createdBy` Added
* `sdk.llm.skills.createVersion()`: `response.createdBy` Added
* `sdk.llm.skills.listVersions()`: `response.data[].createdBy` Added
* `sdk.llm.skills.getVersion()`: `response.createdBy` Added

## v0.75.3 — 2026-12-29
No SDK method changes.

## v0.75.2 — 2026-12-28
### Other changes
* `sdk.guardrails.getClusterDefaultGuardrails()`: `response` Changed
* `sdk.guardrails.updateClusterDefaultGuardrails()`: `response` Changed
* `sdk.guardrails.resetClusterDefaultGuardrails()`: `response` Changed

## v0.75.1 — 2026-12-28
### Other changes
* `sdk.audit.listSecurityEvents()`: Added
* `sdk.audit.exportSecurityEvents()`: Added

## v0.75.0 — 2026-12-28
### ⚠️ Breaking changes
* `sdk.audit.downloadExport()`: `response.[]` Changed

## v0.74.10 — 2026-12-28
### Other changes
* `sdk.llm.models.list()`: `request` Changed

## v0.74.9 — 2026-12-28
### Other changes
* `sdk.auth.orgs.getEndUserIdentity()`: Added
* `sdk.auth.orgs.updateEndUserIdentity()`: Added
* `sdk.auth.apiKeys.create()`:
  * `request.requestBody.refuseOnBehalfOfHeader` Added
  * `response.refuseOnBehalfOfHeader` Added
* `sdk.auth.apiKeys.list()`: `response.[].refuseOnBehalfOfHeader` Added
* `sdk.auth.apiKeys.update()`:
  * `request.requestBody.refuseOnBehalfOfHeader` Added
  * `response.refuseOnBehalfOfHeader` Added
* `sdk.auth.serviceAccounts.listApiKeys()`: `response.[].refuseOnBehalfOfHeader` Added
* `sdk.auth.serviceAccounts.updateApiKey()`: `request.requestBody.refuseOnBehalfOfHeader` Added
* `sdk.auth.cluster.acceptInvite()`: `response.apiKey.refuseOnBehalfOfHeader` Added

## v0.74.8 — 2026-12-28
No SDK method changes.

## v0.74.7 — 2026-12-28
### Other changes
* `sdk.audit.listChanges()`: Added
* `sdk.audit.exportChanges()`: Added

## v0.74.6 — 2026-12-23
No SDK method changes.

## v0.74.5 — 2026-12-22
### Other changes
* `sdk.agents.listAgentInventory()`: Added
* `sdk.agents.assignAgentInventoryGovernance()`: Added

## v0.74.4 — 2026-12-22
### Other changes
* `sdk.agents.listAgentPermissions()`: Added
* `sdk.agents.createAgentPermission()`: Added
* `sdk.agents.deleteAgentPermission()`: Added
* `sdk.agents.listFunctionToolPermissions()`: Added
* `sdk.agents.createFunctionToolPermission()`: Added
* `sdk.agents.deleteFunctionToolPermission()`: Added
* `sdk.agents.listOpenApiToolSetPermissions()`: Added
* `sdk.agents.createOpenApiToolSetPermission()`: Added
* `sdk.agents.deleteOpenApiToolSetPermission()`: Added
* `sdk.agentRuns.getAgentRunResponseId()`: Added
* `sdk.llm.responses.create()`:
  * `request.responsesCreateRequest.tools[]` Changed
  * `response` Changed
* `sdk.llm.responses.list()`: `response.data[].tools[]` Changed
* `sdk.llm.responses.get()`: `response` Changed
* `sdk.llm.responses.update()`: `response.tools[]` Changed
* `sdk.llm.responses.cancel()`: `response.tools[]` Changed
* `sdk.llm.speech.livekitToken()`: `request.livekitTokenRequest.llm.tools[]` Changed
* `sdk.agents.listOpenApiToolSets()`: `response.data[].definition` Changed
* `sdk.agents.importOpenApiToolSet()`:
  * `request.importOpenApiToolSetRequest` Changed
  * `response.definition` Changed
* `sdk.agents.getOpenApiToolSet()`: `response.definition` Changed
* `sdk.agents.reimportOpenApiToolSet()`:
  * `request.importOpenApiToolSetRequest` Changed
  * `response.definition` Changed
* `sdk.agents.listAgents()`: `response.data[].tools[].union(8).container.union(2).networkPolicy` Added
* `sdk.agents.createAgent()`:
  * `request.createAgentRequest.tools[].union(8).container.union(2).networkPolicy` Added
  * `response.tools[].union(8).container.union(2).networkPolicy` Added
* `sdk.agents.getAgent()`: `response.tools[].union(8).container.union(2).networkPolicy` Added
* `sdk.agents.updateAgent()`:
  * `request.updateAgentRequest.tools[].union(8).container.union(2).networkPolicy` Added
  * `response.tools[].union(8).container.union(2).networkPolicy` Added
* `sdk.agents.restoreAgent()`: `response.tools[].union(8).container.union(2).networkPolicy` Added
* `sdk.agentVersions.listAgentVersions()`: `response.data[].tools[].union(8).container.union(2).networkPolicy` Added
* `sdk.agentVersions.getAgentVersion()`: `response.tools[].union(8).container.union(2).networkPolicy` Added
* `sdk.agentVersions.rollbackAgentVersion()`: `response.tools[].union(8).container.union(2).networkPolicy` Added

## v0.74.3 — 2026-12-22
### Other changes
* `sdk.agents.createFunctionTool()`: `error` Changed
* `sdk.agents.importOpenApiToolSet()`: `error.status[503]` Added
* `sdk.agents.createAgent()`: `error.status[503]` Added

## v0.74.2 — 2026-12-22
### Other changes
* `sdk.llm.models.list()`: `response.data[].hostingType` Added
* `sdk.llm.models.get()`: `response.hostingType` Added
* `sdk.llm.models.addCatalogEntry()`: `request.modelCard.hostingType` Added
* `sdk.llm.models.updateCatalogEntry()`: `request.modelCard.hostingType` Added

## v0.74.1 — 2026-12-22
### Other changes
* `sdk.sandbox.create()`: `response.session` Changed
* `sdk.sandbox.list()`: `response.[]` Changed
* `sdk.sandbox.get()`: `response` Changed
* `sdk.sandbox.terminate()`: `response.session` Changed

## v0.74.0 — 2026-12-21
### ⚠️ Breaking changes
* `sdk.agentConnectors.listAgentConnectors()`: `response.data[].slackSetup` Changed
* `sdk.agentConnectors.createAgentConnector()`: `response.slackSetup` Changed
* `sdk.agentConnectors.getAgentConnector()`: `response.slackSetup` Changed
* `sdk.agentConnectors.updateAgentConnectorAccess()`:
  * `request.requestBody` Changed
  * `response.slackSetup` Changed
* `sdk.agentConnectors.activateAgentConnector()`: `response.slackSetup` Changed

## v0.73.7 — 2026-12-21
### Other changes
* `sdk.llm.models.list()`: `response.data[].metadata` Added
* `sdk.llm.models.get()`: `response.metadata` Added
* `sdk.llm.models.addCatalogEntry()`: `request.modelCard.metadata` Added
* `sdk.llm.models.updateCatalogEntry()`: `request.modelCard.metadata` Added

## v0.73.6 — 2026-12-21
No SDK method changes.

## v0.73.5 — 2026-12-20
### Other changes
* `sdk.tracking.experiments.restore()`: Added

## v0.73.4 — 2026-12-18
### Other changes
* `sdk.repos.delete()`: `error.status[503]` Added
* `sdk.repos.get()`: `error.status[503]` Added
* `sdk.repos.update()`: `error.status[503]` Added
* `sdk.repos.tags.list()`: `error.status[503]` Added
* `sdk.repos.tags.delete()`: `error.status[503]` Added

## v0.73.3 — 2026-12-18
### Other changes
* `sdk.agentTriggers.listAgentTriggers()`: Added
* `sdk.agentTriggers.createAgentTrigger()`: Added
* `sdk.agentTriggers.getAgentTrigger()`: Added
* `sdk.agentTriggers.updateAgentTrigger()`: Added
* `sdk.agentTriggers.deleteAgentTrigger()`: Added
* `sdk.agentTriggers.pauseAgentTrigger()`: Added
* `sdk.agentTriggers.resumeAgentTrigger()`: Added
* `sdk.agentTriggers.rotateAgentTriggerSecret()`: Added

## v0.73.2 — 2026-12-18
### Other changes
* `sdk.auth.cluster.getOrgDefaults()`: Added
* `sdk.auth.cluster.updateOrgDefaults()`: Added

## v0.73.1 — 2026-12-18
No SDK method changes.

## v0.73.0 — 2026-12-18
### ⚠️ Breaking changes
* `sdk.auth.apiKeys.exchangeToken()`: `error` Changed
### Other changes
* `sdk.gdpr.orgPurges.list()`: Added
* `sdk.gdpr.orgPurges.get()`: Added

## v0.72.2 — 2026-12-18
No SDK method changes.

## v0.72.1 — 2026-12-18
### Other changes
* `sdk.auth.orgs.listSsoProviders()`: Added
* `sdk.auth.orgs.getSsoProvider()`: Added
* `sdk.auth.orgs.registerSsoProvider()`: Added
* `sdk.auth.orgs.updateSsoProviderCredentials()`: Added
* `sdk.auth.orgs.deleteSsoProvider()`: Added
* `sdk.auth.orgs.requestSsoDomainVerification()`: Added
* `sdk.auth.orgs.verifySsoDomain()`: Added
* `sdk.auth.scim.get()`: Added
* `sdk.auth.scim.connect()`: Added
* `sdk.auth.scim.updateMappings()`: Added
* `sdk.auth.scim.disconnect()`: Added
* `sdk.auth.scim.createToken()`: Added
* `sdk.auth.scim.revokeToken()`: Added

## v0.72.0 — 2026-12-18
### ⚠️ Breaking changes
* `sdk.audit.exportCases()`: `response.[]` Changed
### Other changes
* `sdk.audit.exportCase()`: `response` Changed

## v0.71.4 — 2026-12-17
### Other changes
* `sdk.agents.createAgent()`: `error.status[422]` Added
* `sdk.agents.updateAgent()`: `error.status[422]` Added

## v0.71.3 — 2026-12-17
### Other changes
* `sdk.agentConnectors.createSlackSetupLink()`: Added
* `sdk.agentConnectors.createAgentConnector()`: `request.createAgentConnectorRequest.union(slack)` Changed
* `sdk.agentConnectors.updateAgentConnectorAccess()`: `request.requestBody` Changed

## v0.71.2 — 2026-12-17
### Other changes
* `sdk.llm.audio.transcribe()`: `error.status[429]` Added
* `sdk.llm.chat.createChat()`: `error.status[429]` Added
* `sdk.llm.chat.stream()`: `error.status[429]` Added
* `sdk.llm.embeddings.embed()`: `error.status[429]` Added
* `sdk.llm.images.create()`: `error.status[429]` Added
* `sdk.llm.responses.create()`: `error.status[429]` Added
* `sdk.llm.responses.compact()`: `error.status[429]` Added
* `sdk.llm.speech.transcribe()`: `error.status[429]` Added
* `sdk.llm.speech.speak()`: `error.status[429]` Added
* `sdk.llm.speech.speakStreaming()`: `error.status[429]` Added
* `sdk.llm.classify.classify()`: `error.status[429]` Added
* `sdk.llm.extract.extract()`: `error.status[429]` Added
* `sdk.llm.extract.extractWithSchema()`: `error.status[429]` Added
* `sdk.llm.vectorStores.create()`: `error.status[409]` Added
* `sdk.llm.vectorStores.createFile()`: `error.status[409]` Added
* `sdk.llm.vectorStores.createFileBatch()`: `error.status[409]` Added

## v0.71.1 — 2026-12-17
No SDK method changes.

## v0.71.0 — 2026-12-17
### ⚠️ Breaking changes
* `sdk.llm.usage.completions()`: `response.data[].results[]` Changed
* `sdk.llm.usage.responses()`: `response.data[].results[]` Changed
### Other changes
* `sdk.llm.batches.create()`: `error.status[400]` Added
* `sdk.llm.chat.createChat()`: `error` Changed
* `sdk.llm.chat.stream()`: `error` Changed
* `sdk.llm.files.delete()`: `error` Changed
* `sdk.llm.responses.create()`: `error` Changed
* `sdk.llm.speech.speak()`: `error.status[400]` Added
* `sdk.llm.speech.speakStreaming()`: `error.status[400]` Added
* `sdk.llm.vectorStores.update()`: `error.status[400]` Added

## v0.70.17 — 2026-12-17
No SDK method changes.

## v0.70.16 — 2026-12-16
No SDK method changes.

## v0.70.15 — 2026-12-16
### Other changes
* `sdk.agentConnectors.moveAgentConversation()`: Added
* `sdk.agentSchedules.listAgentSchedules()`: `response.data[].deliverToChannel` Added
* `sdk.agentSchedules.createAgentSchedule()`:
  * `request.createAgentScheduleRequest.deliverToChannel` Added
  * `response.deliverToChannel` Added
* `sdk.agentSchedules.getAgentSchedule()`: `response.deliverToChannel` Added
* `sdk.agentSchedules.updateAgentSchedule()`: `response.deliverToChannel` Added
* `sdk.agentSchedules.pauseAgentSchedule()`: `response.deliverToChannel` Added
* `sdk.agentSchedules.resumeAgentSchedule()`: `response.deliverToChannel` Added

## v0.70.14 — 2026-12-16
No SDK method changes.

## v0.70.13 — 2026-12-16
No SDK method changes.

## v0.70.12 — 2026-12-16
### Other changes
* `sdk.sandbox.listBrowserFiles()`: Added
* `sdk.sandbox.downloadBrowserFile()`: Added
* `sdk.sandbox.uploadBrowserFile()`: Added
* `sdk.sandbox.deleteBrowserFile()`: Added

## v0.70.11 — 2026-12-16
No SDK method changes.

## v0.70.10 — 2026-12-16
No SDK method changes.

## v0.70.9 — 2026-12-15
### Other changes
* `sdk.auth.apps.list()`: `response.apps[].description` Added
* `sdk.auth.apps.create()`:
  * `request.requestBody.description` Added
  * `response.app.description` Added
* `sdk.auth.apps.get()`: `response.app.description` Added
* `sdk.auth.apps.update()`:
  * `request.requestBody.description` Added
  * `response.app.description` Added
* `sdk.auth.apps.submit()`: `response.app.description` Added
* `sdk.auth.apps.catalog()`: `response.apps[].description` Added
* `sdk.auth.apps.listSubscriptions()`: `response.apps[].description` Added
* `sdk.auth.apps.subscribe()`: `response.app.description` Added
* `sdk.auth.cluster.listApps()`: `response.apps[].description` Added
* `sdk.auth.cluster.getApp()`: `response.app.description` Added
* `sdk.auth.cluster.approveApp()`: `response.app.description` Added
* `sdk.auth.cluster.rejectApp()`: `response.app.description` Added
* `sdk.auth.cluster.suspendApp()`: `response.app.description` Added
* `sdk.auth.cluster.unsuspendApp()`: `response.app.description` Added

## v0.70.8 — 2026-12-15
No SDK method changes.

## v0.70.7 — 2026-12-15
No SDK method changes.

## v0.70.6 — 2026-12-15
No SDK method changes.

## v0.70.5 — 2026-12-15
### Other changes
* `sdk.auth.apps.catalog()`: Added
* `sdk.auth.apps.listSubscriptions()`: Added
* `sdk.auth.apps.subscribe()`: Added
* `sdk.auth.apps.unsubscribe()`: Added

## v0.70.4 — 2026-12-15
No SDK method changes.

## v0.70.3 — 2026-12-15
No SDK method changes.

## v0.70.2 — 2026-12-14
No SDK method changes.

## v0.70.1 — 2026-12-14
### Other changes
* `sdk.agentConnectors.listAgentConnectors()`:
  * `request` Changed
  * `response` Changed
* `sdk.agentConnectors.createAgentConnector()`:
  * `request` Changed
  * `response.usage` Added
* `sdk.agentConnectors.getAgentConnector()`: `response.usage` Added
* `sdk.agentConnectors.updateAgentConnectorAccess()`:
  * `request.requestBody.botSetup.signupsClosed` Added
  * `response.usage` Added
* `sdk.agentConnectors.deleteAgentConnector()`: `error.status[409]` Added
* `sdk.agentConnectors.activateAgentConnector()`:
  * `request.requiredScopes` Added
  * `response.usage` Added

## v0.70.0 — 2026-12-14
### ⚠️ Breaking changes
* `sdk.llm.conversations.getPermission()`: `response` Changed
* `sdk.llm.files.getPermission()`: `response` Changed
* `sdk.llm.responses.getPermission()`: `response` Changed
* `sdk.llm.skills.getPermission()`: `response` Changed
* `sdk.llm.vectorStores.getPermission()`: `response` Changed

## v0.69.6 — 2026-12-14
No SDK method changes.

## v0.69.5 — 2026-12-14
No SDK method changes.

## v0.69.4 — 2026-12-14
### Other changes
* `sdk.auth.apps.list()`: Added
* `sdk.auth.apps.create()`: Added
* `sdk.auth.apps.get()`: Added
* `sdk.auth.apps.update()`: Added
* `sdk.auth.apps.delete()`: Added
* `sdk.auth.apps.submit()`: Added
* `sdk.auth.apps.rotateSecret()`: Added
* `sdk.auth.cluster.listApps()`: Added
* `sdk.auth.cluster.getApp()`: Added
* `sdk.auth.cluster.approveApp()`: Added
* `sdk.auth.cluster.rejectApp()`: Added
* `sdk.auth.cluster.suspendApp()`: Added
* `sdk.auth.cluster.unsuspendApp()`: Added
* `sdk.auth.cluster.deleteApp()`: Added

## v0.69.3 — 2026-12-12
No SDK method changes.

## v0.69.2 — 2026-12-11
No SDK method changes.

## v0.69.1 — 2026-12-10
### Other changes
* `sdk.agentConnectors.createAgentConnector()`: `request.createAgentConnectorRequest.union(telegram)` Changed
* `sdk.agentConnectors.updateAgentConnectorAccess()`: `request.requestBody` Changed

## v0.69.0 — 2026-12-10
### ⚠️ Breaking changes
* `sdk.llm.audio.transcribe()`: `request.xAppId` Removed
* `sdk.llm.batches.create()`: `request.xAppId` Removed
* `sdk.llm.batches.list()`: `request.xAppId` Removed
* `sdk.llm.batches.get()`: `request.xAppId` Removed
* `sdk.llm.batches.cancel()`: `request.xAppId` Removed
* `sdk.llm.chat.createChat()`: `request.xAppId` Removed
* `sdk.llm.chat.stream()`: `request.xAppId` Removed
* `sdk.llm.conversations.create()`: `request.xAppId` Removed
* `sdk.llm.conversations.list()`: `request.xAppId` Removed
* `sdk.llm.conversations.get()`: `request.xAppId` Removed
* `sdk.llm.conversations.update()`: `request.xAppId` Removed
* `sdk.llm.conversations.delete()`: `request.xAppId` Removed
* `sdk.llm.conversations.listItems()`: `request.xAppId` Removed
* `sdk.llm.conversations.createItems()`: `request.xAppId` Removed
* `sdk.llm.conversations.deleteItems()`: `request.xAppId` Removed
* `sdk.llm.conversations.getItem()`: `request.xAppId` Removed
* `sdk.llm.conversations.deleteItem()`: `request.xAppId` Removed
* `sdk.llm.conversations.listPermissions()`: `request.xAppId` Removed
* `sdk.llm.conversations.createPermission()`: `request.xAppId` Removed
* `sdk.llm.conversations.getPermission()`: `request.xAppId` Removed
* `sdk.llm.conversations.deletePermission()`: `request.xAppId` Removed
* `sdk.llm.embeddings.listModels()`: `request.xAppId` Removed
* `sdk.llm.embeddings.embed()`: `request.xAppId` Removed
* `sdk.llm.evals.createErrorAnalysis()`: `request.xAppId` Removed
* `sdk.llm.evals.listErrorAnalyses()`: `request.xAppId` Removed
* `sdk.llm.evals.getErrorAnalysis()`: `request.xAppId` Removed
* `sdk.llm.evals.deleteErrorAnalysis()`: `request.xAppId` Removed
* `sdk.llm.evals.listErrorAnalyzers()`: `request.xAppId` Removed
* `sdk.llm.evals.listQualityMonitorEvaluators()`: `request.xAppId` Removed
* `sdk.llm.evals.listAllQualityDriftAlerts()`: `request.xAppId` Removed
* `sdk.llm.evals.listQualityMonitors()`: `request.xAppId` Removed
* `sdk.llm.evals.createQualityMonitor()`: `request.xAppId` Removed
* `sdk.llm.evals.getQualityMonitor()`: `request.xAppId` Removed
* `sdk.llm.evals.updateQualityMonitor()`: `request.xAppId` Removed
* `sdk.llm.evals.deleteQualityMonitor()`: `request.xAppId` Removed
* `sdk.llm.evals.evaluateQualityMonitor()`: `request.xAppId` Removed
* `sdk.llm.evals.recalibrateQualityMonitor()`: `request.xAppId` Removed
* `sdk.llm.evals.listQualityMonitorSamples()`: `request.xAppId` Removed
* `sdk.llm.evals.listQualityMonitorAlerts()`: `request.xAppId` Removed
* `sdk.llm.evals.updateQualityDriftAlert()`: `request.xAppId` Removed
* `sdk.llm.evals.listBuiltinEvaluators()`: `request.xAppId` Removed
* `sdk.llm.evals.getRedTeamCatalog()`: `request.xAppId` Removed
* `sdk.llm.evals.createRedTeamSuite()`: `request.xAppId` Removed
* `sdk.llm.evals.createSuite()`: `request.xAppId` Removed
* `sdk.llm.evals.listSuites()`: `request.xAppId` Removed
* `sdk.llm.evals.getSuite()`: `request.xAppId` Removed
* `sdk.llm.evals.updateSuite()`: `request.xAppId` Removed
* `sdk.llm.evals.deleteSuite()`: `request.xAppId` Removed
* `sdk.llm.evals.createSuiteVersion()`: `request.xAppId` Removed
* `sdk.llm.evals.listSuiteVersions()`: `request.xAppId` Removed
* `sdk.llm.evals.getSuiteVersion()`: `request.xAppId` Removed
* `sdk.llm.evals.listSuiteShares()`: `request.xAppId` Removed
* `sdk.llm.evals.createSuiteShare()`: `request.xAppId` Removed
* `sdk.llm.evals.deleteSuiteShare()`: `request.xAppId` Removed
* `sdk.llm.evals.listSuiteLeaderboardRuns()`: `request.xAppId` Removed
* `sdk.llm.evals.getSuiteLeaderboard()`: `request.xAppId` Removed
* `sdk.llm.evals.measureSuiteTokens()`: `request.xAppId` Removed
* `sdk.llm.evals.createRun()`: `request.xAppId` Removed
* `sdk.llm.evals.listRuns()`: `request.xAppId` Removed
* `sdk.llm.evals.getRun()`: `request.xAppId` Removed
* `sdk.llm.evals.deleteRun()`: `request.xAppId` Removed
* `sdk.llm.evals.cancelRun()`: `request.xAppId` Removed
* `sdk.llm.evals.rerunFailedSamples()`: `request.xAppId` Removed
* `sdk.llm.evals.retryFailedRun()`: `request.xAppId` Removed
* `sdk.llm.evals.getRunOverview()`: `request.xAppId` Removed
* `sdk.llm.evals.listSamples()`: `request.xAppId` Removed
* `sdk.llm.evals.getSampleAudio()`: `request.xAppId` Removed
* `sdk.llm.evals.getSampleTrajectory()`: `request.xAppId` Removed
* `sdk.llm.evals.uploadSampleTrajectory()`: `request.xAppId` Removed
* `sdk.llm.evals.getArtifacts()`: `request.xAppId` Removed
* `sdk.llm.evals.importAgentRun()`: `request.xAppId` Removed
* `sdk.llm.evals.appendAgentTrials()`: `request.xAppId` Removed
* `sdk.llm.evals.importHistoricalResults()`: `request.xAppId` Removed
* `sdk.llm.evals.createSchedule()`: `request.xAppId` Removed
* `sdk.llm.evals.listSchedules()`: `request.xAppId` Removed
* `sdk.llm.evals.getSchedule()`: `request.xAppId` Removed
* `sdk.llm.evals.updateSchedule()`: `request.xAppId` Removed
* `sdk.llm.evals.deleteSchedule()`: `request.xAppId` Removed
* `sdk.llm.evals.triggerSchedule()`: `request.xAppId` Removed
* `sdk.llm.evals.listScheduleRuns()`: `request.xAppId` Removed
* `sdk.llm.feedback.createCompletionFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.listCompletionFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.getCompletionFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.updateCompletionFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.batchGetCompletionFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.createResponseFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.listResponseFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.getResponseFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.updateResponseFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.batchGetResponseFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.exportCompletionFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.exportResponseFeedback()`: `request.xAppId` Removed
* `sdk.llm.feedback.getResponseFeedbackStats()`: `request.xAppId` Removed
* `sdk.llm.feedback.getCompletionFeedbackStats()`: `request.xAppId` Removed
* `sdk.llm.files.upload()`: `request.xAppId` Removed
* `sdk.llm.files.list()`: `request.xAppId` Removed
* `sdk.llm.files.get()`: `request.xAppId` Removed
* `sdk.llm.files.delete()`: `request.xAppId` Removed
* `sdk.llm.files.content()`: `request.xAppId` Removed
* `sdk.llm.files.listPermissions()`: `request.xAppId` Removed
* `sdk.llm.files.createPermission()`: `request.xAppId` Removed
* `sdk.llm.files.getPermission()`: `request.xAppId` Removed
* `sdk.llm.files.deletePermission()`: `request.xAppId` Removed
* `sdk.llm.httpRequests.send()`: `request.xAppId` Removed
* `sdk.llm.images.create()`: `request.xAppId` Removed
* `sdk.llm.labelling.listProjects()`: `request.xAppId` Removed
* `sdk.llm.labelling.getProject()`: `request.xAppId` Removed
* `sdk.llm.labelling.assignItems()`: `request.xAppId` Removed
* `sdk.llm.labelling.getQueue()`: `request.xAppId` Removed
* `sdk.llm.labelling.getReviewNext()`: `request.xAppId` Removed
* `sdk.llm.labelling.createExport()`: `request.xAppId` Removed
* `sdk.llm.labelling.listExports()`: `request.xAppId` Removed
* `sdk.llm.labelling.listExportItems()`: `request.xAppId` Removed
* `sdk.llm.labelling.getExportSchemas()`: `request.xAppId` Removed
* `sdk.llm.labelling.publishExport()`: `request.xAppId` Removed
* `sdk.llm.labelling.saveLabel()`: `request.xAppId` Removed
* `sdk.llm.labelling.skipSlot()`: `request.xAppId` Removed
* `sdk.llm.labelling.excludeItem()`: `request.xAppId` Removed
* `sdk.llm.labelling.restoreItem()`: `request.xAppId` Removed
* `sdk.llm.labelling.reviewItem()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.createServer()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.listServers()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.getServer()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.updateServer()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.deleteServer()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.createCredential()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.listCredentials()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.deleteCredential()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.testServer()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.authorizeServerOAuth()`: `request.xAppId` Removed
* `sdk.llm.mcpVault.completeOAuth()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.create()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.list()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.get()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.update()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.delete()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.createEntry()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.listEntries()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.getEntry()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.updateEntry()`: `request.xAppId` Removed
* `sdk.llm.memoryStores.deleteEntry()`: `request.xAppId` Removed
* `sdk.llm.models.list()`: `request.xAppId` Removed
* `sdk.llm.models.get()`: `request.xAppId` Removed
* `sdk.llm.models.getQuota()`: `request.xAppId` Removed
* `sdk.llm.models.listEffectivePrices()`: `request.xAppId` Removed
* `sdk.llm.prompts.create()`: `request.xAppId` Removed
* `sdk.llm.prompts.list()`: `request.xAppId` Removed
* `sdk.llm.prompts.get()`: `request.xAppId` Removed
* `sdk.llm.prompts.update()`: `request.xAppId` Removed
* `sdk.llm.prompts.delete()`: `request.xAppId` Removed
* `sdk.llm.prompts.createVersion()`: `request.xAppId` Removed
* `sdk.llm.prompts.listVersions()`: `request.xAppId` Removed
* `sdk.llm.prompts.getVersion()`: `request.xAppId` Removed
* `sdk.llm.prompts.rollback()`: `request.xAppId` Removed
* `sdk.llm.responses.create()`: `request.xAppId` Removed
* `sdk.llm.responses.list()`: `request.xAppId` Removed
* `sdk.llm.responses.get()`: `request.xAppId` Removed
* `sdk.llm.responses.update()`: `request.xAppId` Removed
* `sdk.llm.responses.delete()`: `request.xAppId` Removed
* `sdk.llm.responses.cancel()`: `request.xAppId` Removed
* `sdk.llm.responses.wake()`: `request.xAppId` Removed
* `sdk.llm.responses.listInputItems()`: `request.xAppId` Removed
* `sdk.llm.responses.compact()`: `request.xAppId` Removed
* `sdk.llm.responses.listPermissions()`: `request.xAppId` Removed
* `sdk.llm.responses.createPermission()`: `request.xAppId` Removed
* `sdk.llm.responses.getPermission()`: `request.xAppId` Removed
* `sdk.llm.responses.deletePermission()`: `request.xAppId` Removed
* `sdk.llm.secrets.create()`: `request.xAppId` Removed
* `sdk.llm.secrets.list()`: `request.xAppId` Removed
* `sdk.llm.secrets.get()`: `request.xAppId` Removed
* `sdk.llm.secrets.update()`: `request.xAppId` Removed
* `sdk.llm.secrets.delete()`: `request.xAppId` Removed
* `sdk.llm.speech.transcribe()`: `request.xAppId` Removed
* `sdk.llm.speech.speak()`: `request.xAppId` Removed
* `sdk.llm.speech.speakStreaming()`: `request.xAppId` Removed
* `sdk.llm.speech.livekitToken()`: `request.xAppId` Removed
* `sdk.llm.speech.listTtsHistory()`: `request.xAppId` Removed
* `sdk.llm.speech.getTtsHistory()`: `request.xAppId` Removed
* `sdk.llm.speech.deleteTtsHistory()`: `request.xAppId` Removed
* `sdk.llm.speech.getTtsHistoryContent()`: `request.xAppId` Removed
* `sdk.llm.speech.listTranscriptionHistory()`: `request.xAppId` Removed
* `sdk.llm.speech.getTranscriptionHistory()`: `request.xAppId` Removed
* `sdk.llm.speech.deleteTranscriptionHistory()`: `request.xAppId` Removed
* `sdk.llm.speech.getTranscriptionHistoryContent()`: `request.xAppId` Removed
* `sdk.llm.usage.completions()`: `request.xAppId` Removed
* `sdk.llm.usage.responses()`: `request.xAppId` Removed
* `sdk.llm.usage.conversations()`: `request.xAppId` Removed
* `sdk.llm.usage.embeddings()`: `request.xAppId` Removed
* `sdk.llm.usage.rerank()`: `request.xAppId` Removed
* `sdk.llm.usage.decisions()`: `request.xAppId` Removed
* `sdk.llm.usage.extract()`: `request.xAppId` Removed
* `sdk.llm.usage.classify()`: `request.xAppId` Removed
* `sdk.llm.usage.vectorStores()`: `request.xAppId` Removed
* `sdk.llm.usage.files()`: `request.xAppId` Removed
* `sdk.llm.usage.costs()`: `request.xAppId` Removed
* `sdk.llm.classify.classify()`: `request.xAppId` Removed
* `sdk.llm.extract.extract()`: `request.xAppId` Removed
* `sdk.llm.extract.createSchema()`: `request.xAppId` Removed
* `sdk.llm.extract.getSchema()`: `request.xAppId` Removed
* `sdk.llm.extract.updateSchema()`: `request.xAppId` Removed
* `sdk.llm.extract.deleteSchema()`: `request.xAppId` Removed
* `sdk.llm.extract.extractWithSchema()`: `request.xAppId` Removed
* `sdk.llm.skills.create()`: `request.xAppId` Removed
* `sdk.llm.skills.list()`: `request.xAppId` Removed
* `sdk.llm.skills.get()`: `request.xAppId` Removed
* `sdk.llm.skills.update()`: `request.xAppId` Removed
* `sdk.llm.skills.delete()`: `request.xAppId` Removed
* `sdk.llm.skills.content()`: `request.xAppId` Removed
* `sdk.llm.skills.createVersion()`: `request.xAppId` Removed
* `sdk.llm.skills.listVersions()`: `request.xAppId` Removed
* `sdk.llm.skills.getVersion()`: `request.xAppId` Removed
* `sdk.llm.skills.deleteVersion()`: `request.xAppId` Removed
* `sdk.llm.skills.versionContent()`: `request.xAppId` Removed
* `sdk.llm.skills.listPreconfigured()`: `request.xAppId` Removed
* `sdk.llm.skills.listPermissions()`: `request.xAppId` Removed
* `sdk.llm.skills.createPermission()`: `request.xAppId` Removed
* `sdk.llm.skills.getPermission()`: `request.xAppId` Removed
* `sdk.llm.skills.deletePermission()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.create()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.list()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.get()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.update()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.delete()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.search()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.createFile()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.listFiles()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.getFile()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.updateFile()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.deleteFile()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.getFileContent()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.createFileBatch()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.getFileBatch()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.cancelFileBatch()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.listFilesInBatch()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.listPermissions()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.createPermission()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.getPermission()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.deletePermission()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.create()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.list()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.get()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.update()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.delete()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.sync()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.link()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.unlink()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.listRuns()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.getRun()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.listObjects()`: `request.xAppId` Removed
* `sdk.llm.vectorStores.connectors.browse()`: `request.xAppId` Removed
* `sdk.guardrails.getGuardrails()`: `request.xAppId` Removed
* `sdk.guardrails.updateGuardrails()`: `request.xAppId` Removed
* `sdk.guardrails.deleteGuardrails()`: `request.xAppId` Removed
* `sdk.guardrails.listGuardrailsPolicies()`: `request.xAppId` Removed
* `sdk.guardrails.testGuardrails()`: `request.xAppId` Removed
* `sdk.guardrails.getGuardrailsResourcePolicy()`: `request.xAppId` Removed
* `sdk.toolPolicy.listToolApprovals()`: `request.xAppId` Removed
* `sdk.toolPolicy.countToolApprovals()`: `request.xAppId` Removed
* `sdk.toolPolicy.getToolApproval()`: `request.xAppId` Removed
* `sdk.toolPolicy.decideToolApproval()`: `request.xAppId` Removed
* `sdk.toolPolicy.getToolPolicy()`: `request.xAppId` Removed
* `sdk.auth.orgs.addMember()`: `request.xAppId` Removed
* `sdk.auth.orgs.listMembers()`: `request.xAppId` Removed
* `sdk.auth.orgs.listInvitationHistory()`: `request.xAppId` Removed
* `sdk.auth.orgs.inviteMember()`: `request.xAppId` Removed
* `sdk.auth.orgs.updateMember()`: `request.xAppId` Removed
* `sdk.auth.orgs.removeMember()`: `request.xAppId` Removed
* `sdk.auth.orgs.listRoles()`: `request.xAppId` Removed
* `sdk.auth.orgs.createRole()`: `request.xAppId` Removed
* `sdk.auth.orgs.updateRole()`: `request.xAppId` Removed
* `sdk.auth.orgs.deleteRole()`: `request.xAppId` Removed
* `sdk.auth.orgs.setMemberRoles()`: `request.xAppId` Removed
* `sdk.auth.orgs.getMe()`: `request.xAppId` Removed
* `sdk.auth.orgs.getSsoPolicy()`: `request.xAppId` Removed
* `sdk.auth.orgs.updateSsoPolicy()`: `request.xAppId` Removed
* `sdk.auth.orgs.getById()`: `request.xAppId` Removed
* `sdk.auth.orgs.update()`: `request.xAppId` Removed
* `sdk.auth.orgs.getQuota()`: `request.xAppId` Removed
* `sdk.auth.orgs.updateQuota()`: `request.xAppId` Removed
* `sdk.auth.orgs.getRateLimit()`: `request.xAppId` Removed
* `sdk.auth.orgs.updateRateLimit()`: `request.xAppId` Removed
* `sdk.auth.orgs.getInboundRules()`: `request.xAppId` Removed
* `sdk.auth.orgs.updateInboundRules()`: `request.xAppId` Removed
* `sdk.auth.orgs.getServicedBy()`: `request.xAppId` Removed
* `sdk.auth.orgs.updateServicedBy()`: `request.xAppId` Removed
* `sdk.auth.teams.getNetworkPolicyAccess()`: `request.xAppId` Removed
* `sdk.auth.teams.create()`: `request.xAppId` Removed
* `sdk.auth.teams.list()`: `request.xAppId` Removed
* `sdk.auth.teams.get()`: `request.xAppId` Removed
* `sdk.auth.teams.update()`: `request.xAppId` Removed
* `sdk.auth.teams.delete()`: `request.xAppId` Removed
* `sdk.auth.teams.addMember()`: `request.xAppId` Removed
* `sdk.auth.teams.listMembers()`: `request.xAppId` Removed
* `sdk.auth.teams.updateMember()`: `request.xAppId` Removed
* `sdk.auth.teams.removeMember()`: `request.xAppId` Removed
* `sdk.auth.teams.attachGroup()`: `request.xAppId` Removed
* `sdk.auth.teams.listGroups()`: `request.xAppId` Removed
* `sdk.auth.teams.detachGroup()`: `request.xAppId` Removed
* `sdk.auth.apiKeys.create()`: `request.xAppId` Removed
* `sdk.auth.apiKeys.list()`: `request.xAppId` Removed
* `sdk.auth.apiKeys.update()`: `request.xAppId` Removed
* `sdk.auth.apiKeys.regenerate()`: `request.xAppId` Removed
* `sdk.auth.apiKeys.delete()`: `request.xAppId` Removed
* `sdk.auth.apiKeys.exchangeToken()`: `request.xAppId` Removed
* `sdk.auth.groups.create()`: `request.xAppId` Removed
* `sdk.auth.groups.list()`: `request.xAppId` Removed
* `sdk.auth.groups.get()`: `request.xAppId` Removed
* `sdk.auth.groups.update()`: `request.xAppId` Removed
* `sdk.auth.groups.delete()`: `request.xAppId` Removed
* `sdk.auth.groups.addUser()`: `request.xAppId` Removed
* `sdk.auth.groups.listUsers()`: `request.xAppId` Removed
* `sdk.auth.groups.removeUser()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.create()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.list()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.update()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.get()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.delete()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.listApiKeys()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.updateApiKey()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.deleteApiKey()`: `request.xAppId` Removed
* `sdk.auth.serviceAccounts.regenerateApiKey()`: `request.xAppId` Removed
* `sdk.auth.cluster.createInvite()`: `request.xAppId` Removed
* `sdk.auth.cluster.listInvites()`: `request.xAppId` Removed
* `sdk.auth.cluster.updateInvite()`: `request.xAppId` Removed
* `sdk.auth.cluster.revokeInvite()`: `request.xAppId` Removed
* `sdk.auth.cluster.createOrg()`: `request.xAppId` Removed
* `sdk.auth.cluster.listOrgs()`: `request.xAppId` Removed
* `sdk.auth.cluster.getOrg()`: `request.xAppId` Removed
* `sdk.auth.cluster.deleteOrg()`: `request.xAppId` Removed
* `sdk.auth.cluster.addOrgMember()`: `request.xAppId` Removed
* `sdk.auth.cluster.inviteOrgMembers()`: `request.xAppId` Removed
* `sdk.auth.cluster.suspendOrg()`: `request.xAppId` Removed
* `sdk.auth.cluster.unsuspendOrg()`: `request.xAppId` Removed
* `sdk.auth.cluster.requestOwnerKeyRecovery()`: `request.xAppId` Removed
* `sdk.auth.cluster.listOwnerKeyRecoveries()`: `request.xAppId` Removed
* `sdk.auth.cluster.getOwnerKeyRecovery()`: `request.xAppId` Removed
* `sdk.auth.cluster.approveOwnerKeyRecovery()`: `request.xAppId` Removed
* `sdk.auth.cluster.rejectOwnerKeyRecovery()`: `request.xAppId` Removed
* `sdk.auth.cluster.inviteInfo()`: `request.xAppId` Removed
* `sdk.auth.cluster.acceptInvite()`: `request.xAppId` Removed
* `sdk.auth.oauth.getClientConfiguration()`: `request.xAppId` Removed
* `sdk.auth.oauth.getContext()`: `request.xAppId` Removed
* `sdk.auth.apiKey.getJwtFromKey()`: `request.xAppId` Removed
* `sdk.session.getPendingInvitation()`: `request.xAppId` Removed
* `sdk.session.exchangeSessionToken()`: `request.xAppId` Removed
* `sdk.sandbox.create()`: `request.xAppId` Removed
* `sdk.sandbox.list()`: `request.xAppId` Removed
* `sdk.sandbox.get()`: `request.xAppId` Removed
* `sdk.sandbox.getBrowserUrl()`: `request.xAppId` Removed
* `sdk.sandbox.getUrl()`: `request.xAppId` Removed
* `sdk.sandbox.proxyBrowserPortRequest()`: `request.xAppId` Removed
* `sdk.sandbox.runCommand()`: `request.xAppId` Removed
* `sdk.sandbox.runCode()`: `request.xAppId` Removed
* `sdk.sandbox.terminate()`: `request.xAppId` Removed
* `sdk.sandbox.getWorkspace()`: `request.xAppId` Removed
* `sdk.sandbox.downloadFile()`: `request.xAppId` Removed
* `sdk.sandbox.uploadFile()`: `request.xAppId` Removed
* `sdk.sandbox.downloadArchive()`: `request.xAppId` Removed
* `sdk.sandbox.uploadArchive()`: `request.xAppId` Removed
* `sdk.sandbox.github.createAuthorizationIntent()`: `request.xAppId` Removed
* `sdk.sandbox.github.connect()`: `request.xAppId` Removed
* `sdk.sandbox.github.getConnection()`: `request.xAppId` Removed
* `sdk.sandbox.github.disconnect()`: `request.xAppId` Removed
* `sdk.sandbox.github.listRepositories()`: `request.xAppId` Removed
* `sdk.sandbox.github.refreshRepositories()`: `request.xAppId` Removed
* `sdk.sandbox.github.resolveReference()`: `request.xAppId` Removed
* `sdk.sandbox.github.cloneRepository()`: `request.xAppId` Removed
* `sdk.sandbox.github.listSessionRepositories()`: `request.xAppId` Removed
* `sdk.sandbox.github.addSessionRepository()`: `request.xAppId` Removed
* `sdk.sandbox.github.dismissSessionRepository()`: `request.xAppId` Removed
* `sdk.sandbox.github.push()`: `request.xAppId` Removed
* `sdk.sandbox.github.createOrUpdatePullRequest()`: `request.xAppId` Removed
* `sdk.sandbox.networkPolicies.effective()`: `request.xAppId` Removed
* `sdk.sandbox.networkPolicies.get()`: `request.xAppId` Removed
* `sdk.sandbox.resourcePolicies.get()`: `request.xAppId` Removed
* `sdk.sandbox.resourcePolicies.set()`: `request.xAppId` Removed
* `sdk.sandbox.environments.list()`: `request.xAppId` Removed
* `sdk.sandbox.environments.create()`: `request.xAppId` Removed
* `sdk.sandbox.environments.get()`: `request.xAppId` Removed
* `sdk.sandbox.environments.update()`: `request.xAppId` Removed
* `sdk.sandbox.environments.delete()`: `request.xAppId` Removed
* `sdk.sandbox.environments.runSetup()`: `request.xAppId` Removed
* `sdk.sandbox.connectors.list()`: `request.xAppId` Removed
* `sdk.sandbox.connectors.createAuthorizationIntent()`: `request.xAppId` Removed
* `sdk.sandbox.connectors.connect()`: `request.xAppId` Removed
* `sdk.sandbox.connectors.setApiKey()`: `request.xAppId` Removed
* `sdk.sandbox.connectors.disconnect()`: `request.xAppId` Removed
* `sdk.sandbox.connectors.listTools()`: `request.xAppId` Removed
* `sdk.sandbox.connectors.setTools()`: `request.xAppId` Removed
* `sdk.usage.sandbox()`: `request.xAppId` Removed
* `sdk.usage.costs()`: `request.xAppId` Removed
* `sdk.agents.listFunctionTools()`: `request.xAppId` Removed
* `sdk.agents.createFunctionTool()`: `request.xAppId` Removed
* `sdk.agents.getFunctionTool()`: `request.xAppId` Removed
* `sdk.agents.updateFunctionTool()`: `request.xAppId` Removed
* `sdk.agents.deleteFunctionTool()`: `request.xAppId` Removed
* `sdk.agents.listOpenApiToolSets()`: `request.xAppId` Removed
* `sdk.agents.importOpenApiToolSet()`: `request.xAppId` Removed
* `sdk.agents.getOpenApiToolSet()`: `request.xAppId` Removed
* `sdk.agents.reimportOpenApiToolSet()`: `request.xAppId` Removed
* `sdk.agents.deleteOpenApiToolSet()`: `request.xAppId` Removed
* `sdk.agents.listAgents()`: `request.xAppId` Removed
* `sdk.agents.createAgent()`: `request.xAppId` Removed
* `sdk.agents.getAgent()`: `request.xAppId` Removed
* `sdk.agents.updateAgent()`: `request.xAppId` Removed
* `sdk.agents.deleteAgent()`: `request.xAppId` Removed
* `sdk.agents.restoreAgent()`: `request.xAppId` Removed
* `sdk.agents.listAgentSecrets()`: `request.xAppId` Removed
* `sdk.agents.createAgentSecret()`: `request.xAppId` Removed
* `sdk.agents.getAgentSecret()`: `request.xAppId` Removed
* `sdk.agents.updateAgentSecret()`: `request.xAppId` Removed
* `sdk.agents.deleteAgentSecret()`: `request.xAppId` Removed
* `sdk.agentConnectors.listAgentConnectors()`: `request.xAppId` Removed
* `sdk.agentConnectors.createAgentConnector()`: `request.xAppId` Removed
* `sdk.agentConnectors.setupWhatsAppAppWebhook()`: `request.xAppId` Removed
* `sdk.agentConnectors.sendAgentMessage()`: `request.xAppId` Removed
* `sdk.agentConnectors.reactToAgentChatMessage()`: `request.xAppId` Removed
* `sdk.agentConnectors.getAgentConnector()`: `request.xAppId` Removed
* `sdk.agentConnectors.updateAgentConnectorAccess()`: `request.xAppId` Removed
* `sdk.agentConnectors.deleteAgentConnector()`: `request.xAppId` Removed
* `sdk.agentConnectors.activateAgentConnector()`: `request.xAppId` Removed
* `sdk.agentVersions.listAgentVersions()`: `request.xAppId` Removed
* `sdk.agentVersions.getAgentVersion()`: `request.xAppId` Removed
* `sdk.agentVersions.rollbackAgentVersion()`: `request.xAppId` Removed
* `sdk.agentSchedules.listAgentSchedules()`: `request.xAppId` Removed
* `sdk.agentSchedules.createAgentSchedule()`: `request.xAppId` Removed
* `sdk.agentSchedules.getAgentSchedule()`: `request.xAppId` Removed
* `sdk.agentSchedules.updateAgentSchedule()`: `request.xAppId` Removed
* `sdk.agentSchedules.deleteAgentSchedule()`: `request.xAppId` Removed
* `sdk.agentSchedules.pauseAgentSchedule()`: `request.xAppId` Removed
* `sdk.agentSchedules.resumeAgentSchedule()`: `request.xAppId` Removed
* `sdk.agentRuns.listAgentRuns()`: `request.xAppId` Removed
* `sdk.agentRuns.createAgentRun()`: `request.xAppId` Removed
* `sdk.agentRuns.createAgentHelperRun()`: `request.xAppId` Removed
* `sdk.agentRuns.streamAgentRunEvents()`: `request.xAppId` Removed
* `sdk.agentRuns.cancelAgentRun()`: `request.xAppId` Removed
* `sdk.agentRuns.wakeAgentRun()`: `request.xAppId` Removed
* `sdk.agentRuns.decideAgentRunMcpApproval()`: `request.xAppId` Removed
* `sdk.agentRuns.resumeAgentRunToolApproval()`: `request.xAppId` Removed
* `sdk.agentRuns.getAgentRun()`: `request.xAppId` Removed
* `sdk.computeCatalog.listAccelerators()`: `request.xAppId` Removed
* `sdk.computeCatalog.getAccelerator()`: `request.xAppId` Removed
* `sdk.computeCatalog.listComputeOffers()`: `request.xAppId` Removed
* `sdk.computeCatalog.listComputeProviders()`: `request.xAppId` Removed
* `sdk.computeCatalog.createComputeQuote()`: `request.xAppId` Removed
* `sdk.computeJobs.listJobs()`: `request.xAppId` Removed
* `sdk.computeJobs.createJob()`: `request.xAppId` Removed
* `sdk.computeJobs.getJob()`: `request.xAppId` Removed
* `sdk.computeJobs.listJobEvents()`: `request.xAppId` Removed
* `sdk.computeJobs.listJobInstances()`: `request.xAppId` Removed
* `sdk.computeJobs.listJobLogs()`: `request.xAppId` Removed
* `sdk.computeJobs.terminateJob()`: `request.xAppId` Removed
* `sdk.computePricing.getPricing()`: `request.xAppId` Removed
* `sdk.computePricing.putPricing()`: `request.xAppId` Removed
* `sdk.computeSecrets.listComputeSecrets()`: `request.xAppId` Removed
* `sdk.computeSecrets.createComputeSecret()`: `request.xAppId` Removed
* `sdk.computeSecrets.deleteComputeSecret()`: `request.xAppId` Removed
* `sdk.computeSecrets.getComputeSecret()`: `request.xAppId` Removed
* `sdk.computeSecrets.rotateComputeSecret()`: `request.xAppId` Removed
* `sdk.computeServices.listServices()`: `request.xAppId` Removed
* `sdk.computeServices.createService()`: `request.xAppId` Removed
* `sdk.computeServices.getService()`: `request.xAppId` Removed
* `sdk.computeServices.listServiceEvents()`: `request.xAppId` Removed
* `sdk.computeServices.listServiceInstances()`: `request.xAppId` Removed
* `sdk.computeServices.listServiceLogs()`: `request.xAppId` Removed
* `sdk.computeServices.updateServiceScaling()`: `request.xAppId` Removed
* `sdk.computeServices.terminateService()`: `request.xAppId` Removed
* `sdk.computeTenants.listComputeTenants()`: `request.xAppId` Removed
* `sdk.computeTenants.getComputeTenant()`: `request.xAppId` Removed
* `sdk.computeTenants.putComputeTenant()`: `request.xAppId` Removed
* `sdk.computeUsage.getComputeUsage()`: `request.xAppId` Removed
* `sdk.computeVolumes.listStandaloneVolumes()`: `request.xAppId` Removed
* `sdk.computeVolumes.createStandaloneVolume()`: `request.xAppId` Removed
* `sdk.computeVolumes.deleteStandaloneVolume()`: `request.xAppId` Removed
* `sdk.computeVolumes.getStandaloneVolume()`: `request.xAppId` Removed
* `sdk.computeVolumes.listStandaloneVolumeAttachments()`: `request.xAppId` Removed
* `sdk.repos.list()`: `request.xAppId` Removed
* `sdk.repos.create()`: `request.xAppId` Removed
* `sdk.repos.delete()`: `request.xAppId` Removed
* `sdk.repos.get()`: `request.xAppId` Removed
* `sdk.repos.update()`: `request.xAppId` Removed
* `sdk.repos.tags.list()`: `request.xAppId` Removed
* `sdk.repos.tags.delete()`: `request.xAppId` Removed
* `sdk.tracking.experiments.create()`: `request.xAppId` Removed
* `sdk.tracking.experiments.search()`: `request.xAppId` Removed
* `sdk.tracking.experiments.get()`: `request.xAppId` Removed
* `sdk.tracking.experiments.getByName()`: `request.xAppId` Removed
* `sdk.tracking.experiments.delete()`: `request.xAppId` Removed
* `sdk.tracking.runs.create()`: `request.xAppId` Removed
* `sdk.tracking.runs.get()`: `request.xAppId` Removed
* `sdk.tracking.runs.search()`: `request.xAppId` Removed
* `sdk.tracking.runs.update()`: `request.xAppId` Removed
* `sdk.tracking.runs.delete()`: `request.xAppId` Removed
* `sdk.tracking.runs.restore()`: `request.xAppId` Removed
* `sdk.tracking.runs.logMetric()`: `request.xAppId` Removed
* `sdk.tracking.runs.logParameter()`: `request.xAppId` Removed
* `sdk.tracking.runs.setTag()`: `request.xAppId` Removed
* `sdk.tracking.runs.deleteTag()`: `request.xAppId` Removed
* `sdk.tracking.runs.logBatch()`: `request.xAppId` Removed
* `sdk.tracking.runs.logInputs()`: `request.xAppId` Removed
* `sdk.tracking.runs.getMetricHistory()`: `request.xAppId` Removed
* `sdk.analytics.capture()`: `request.xAppId` Removed
* `sdk.datasets.listGenerators()`: `request.xAppId` Removed
* `sdk.datasets.getGenerator()`: `request.xAppId` Removed
* `sdk.datasets.quoteGenerator()`: `request.xAppId` Removed
* `sdk.datasets.listGenerations()`: `request.xAppId` Removed
* `sdk.datasets.createGeneration()`: `request.xAppId` Removed
* `sdk.datasets.getGeneration()`: `request.xAppId` Removed
* `sdk.datasets.getGenerationLogs()`: `request.xAppId` Removed
* `sdk.datasets.getGenerationEvents()`: `request.xAppId` Removed
* `sdk.datasets.cancelGeneration()`: `request.xAppId` Removed
* `sdk.datasets.listFormats()`: `request.xAppId` Removed
* `sdk.datasets.getFormat()`: `request.xAppId` Removed
* `sdk.flags.list()`: `request.xAppId` Removed
* `sdk.flags.create()`: `request.xAppId` Removed
* `sdk.flags.delete()`: `request.xAppId` Removed
* `sdk.flags.get()`: `request.xAppId` Removed
* `sdk.flags.update()`: `request.xAppId` Removed
* `sdk.flags.archive()`: `request.xAppId` Removed
* `sdk.flags.setEnvironmentState()`: `request.xAppId` Removed
* `sdk.flags.unarchive()`: `request.xAppId` Removed
* `sdk.flags.projects.list()`: `request.xAppId` Removed
* `sdk.flags.projects.create()`: `request.xAppId` Removed
* `sdk.flags.projects.delete()`: `request.xAppId` Removed
* `sdk.flags.projects.get()`: `request.xAppId` Removed
* `sdk.flags.projects.update()`: `request.xAppId` Removed
* `sdk.flags.audit.list()`: `request.xAppId` Removed
* `sdk.flags.environments.list()`: `request.xAppId` Removed
* `sdk.flags.environments.create()`: `request.xAppId` Removed
* `sdk.flags.environments.delete()`: `request.xAppId` Removed
* `sdk.flags.environments.update()`: `request.xAppId` Removed
* `sdk.flags.environments.evaluate()`: `request.xAppId` Removed
* `sdk.flags.environments.evaluateWithTraits()`: `request.xAppId` Removed
* `sdk.flags.environments.revokeEvaluationKey()`: `request.xAppId` Removed
* `sdk.flags.environments.generateEvaluationKey()`: `request.xAppId` Removed
* `sdk.status.get()`: `request.xAppId` Removed
* `sdk.status.incidents.list()`: `request.xAppId` Removed
* `sdk.status.incidents.get()`: `request.xAppId` Removed
* `sdk.support.cases.list()`: `request.xAppId` Removed
* `sdk.support.cases.create()`: `request.xAppId` Removed
* `sdk.support.cases.get()`: `request.xAppId` Removed
* `sdk.support.cases.comment()`: `request.xAppId` Removed
* `sdk.support.cases.resolve()`: `request.xAppId` Removed
* `sdk.audit.exportCases()`: `request.xAppId` Removed
* `sdk.audit.exportCase()`: `request.xAppId` Removed
* `sdk.audit.verifyCaseLedger()`: `request.xAppId` Removed
* `sdk.audit.exportRequests()`: `request.xAppId` Removed
* `sdk.audit.exportFindings()`: `request.xAppId` Removed
* `sdk.audit.exportFinding()`: `request.xAppId` Removed
* `sdk.audit.getExport()`: `request.xAppId` Removed
* `sdk.audit.downloadExport()`: `request.xAppId` Removed
* `sdk.audit.metrics.inference()`: `request.xAppId` Removed
* `sdk.gdpr.orgExports.list()`: `request.xAppId` Removed
* `sdk.gdpr.orgExports.create()`: `request.xAppId` Removed
* `sdk.gdpr.orgExports.get()`: `request.xAppId` Removed
* `sdk.gdpr.orgExports.download()`: `request.xAppId` Removed
* `sdk.gdpr.privacyRequests.list()`: `request.xAppId` Removed
* `sdk.gdpr.privacyRequests.create()`: `request.xAppId` Removed
* `sdk.gdpr.privacyRequests.get()`: `request.xAppId` Removed

## v0.68.0 — 2026-12-10
### Other changes
* `sdk.llm.audio.transcribe()`: `request.xAppId` Added
* `sdk.llm.batches.create()`: `request.xAppId` Added
* `sdk.llm.batches.list()`: `request.xAppId` Added
* `sdk.llm.batches.get()`: `request.xAppId` Added
* `sdk.llm.batches.cancel()`: `request.xAppId` Added
* `sdk.llm.chat.createChat()`: `request.xAppId` Added
* `sdk.llm.chat.stream()`: `request.xAppId` Added
* `sdk.llm.conversations.create()`: `request.xAppId` Added
* `sdk.llm.conversations.list()`: `request.xAppId` Added
* `sdk.llm.conversations.get()`: `request.xAppId` Added
* `sdk.llm.conversations.update()`: `request.xAppId` Added
* `sdk.llm.conversations.delete()`: `request.xAppId` Added
* `sdk.llm.conversations.listItems()`: `request.xAppId` Added
* `sdk.llm.conversations.createItems()`: `request.xAppId` Added
* `sdk.llm.conversations.deleteItems()`: `request.xAppId` Added
* `sdk.llm.conversations.getItem()`: `request.xAppId` Added
* `sdk.llm.conversations.deleteItem()`: `request.xAppId` Added
* `sdk.llm.conversations.listPermissions()`: `request.xAppId` Added
* `sdk.llm.conversations.createPermission()`: `request.xAppId` Added
* `sdk.llm.conversations.getPermission()`: `request.xAppId` Added
* `sdk.llm.conversations.deletePermission()`: `request.xAppId` Added
* `sdk.llm.embeddings.listModels()`: `request.xAppId` Added
* `sdk.llm.embeddings.embed()`: `request.xAppId` Added
* `sdk.llm.evals.createErrorAnalysis()`: `request.xAppId` Added
* `sdk.llm.evals.listErrorAnalyses()`: `request.xAppId` Added
* `sdk.llm.evals.getErrorAnalysis()`: `request.xAppId` Added
* `sdk.llm.evals.deleteErrorAnalysis()`: `request.xAppId` Added
* `sdk.llm.evals.listErrorAnalyzers()`: `request.xAppId` Added
* `sdk.llm.evals.listQualityMonitorEvaluators()`: `request.xAppId` Added
* `sdk.llm.evals.listAllQualityDriftAlerts()`: `request.xAppId` Added
* `sdk.llm.evals.listQualityMonitors()`: `request.xAppId` Added
* `sdk.llm.evals.createQualityMonitor()`: `request.xAppId` Added
* `sdk.llm.evals.getQualityMonitor()`: `request.xAppId` Added
* `sdk.llm.evals.updateQualityMonitor()`: `request.xAppId` Added
* `sdk.llm.evals.deleteQualityMonitor()`: `request.xAppId` Added
* `sdk.llm.evals.evaluateQualityMonitor()`: `request.xAppId` Added
* `sdk.llm.evals.recalibrateQualityMonitor()`: `request.xAppId` Added
* `sdk.llm.evals.listQualityMonitorSamples()`: `request.xAppId` Added
* `sdk.llm.evals.listQualityMonitorAlerts()`: `request.xAppId` Added
* `sdk.llm.evals.updateQualityDriftAlert()`: `request.xAppId` Added
* `sdk.llm.evals.listBuiltinEvaluators()`: `request.xAppId` Added
* `sdk.llm.evals.getRedTeamCatalog()`: `request.xAppId` Added
* `sdk.llm.evals.createRedTeamSuite()`: `request.xAppId` Added
* `sdk.llm.evals.createSuite()`: `request.xAppId` Added
* `sdk.llm.evals.listSuites()`: `request.xAppId` Added
* `sdk.llm.evals.getSuite()`: `request.xAppId` Added
* `sdk.llm.evals.updateSuite()`: `request.xAppId` Added
* `sdk.llm.evals.deleteSuite()`: `request.xAppId` Added
* `sdk.llm.evals.createSuiteVersion()`: `request.xAppId` Added
* `sdk.llm.evals.listSuiteVersions()`: `request.xAppId` Added
* `sdk.llm.evals.getSuiteVersion()`: `request.xAppId` Added
* `sdk.llm.evals.listSuiteShares()`: `request.xAppId` Added
* `sdk.llm.evals.createSuiteShare()`: `request.xAppId` Added
* `sdk.llm.evals.deleteSuiteShare()`: `request.xAppId` Added
* `sdk.llm.evals.listSuiteLeaderboardRuns()`: `request.xAppId` Added
* `sdk.llm.evals.getSuiteLeaderboard()`: `request.xAppId` Added
* `sdk.llm.evals.measureSuiteTokens()`: `request.xAppId` Added
* `sdk.llm.evals.createRun()`: `request.xAppId` Added
* `sdk.llm.evals.listRuns()`: `request.xAppId` Added
* `sdk.llm.evals.getRun()`: `request.xAppId` Added
* `sdk.llm.evals.deleteRun()`: `request.xAppId` Added
* `sdk.llm.evals.cancelRun()`: `request.xAppId` Added
* `sdk.llm.evals.rerunFailedSamples()`: `request.xAppId` Added
* `sdk.llm.evals.retryFailedRun()`: `request.xAppId` Added
* `sdk.llm.evals.getRunOverview()`: `request.xAppId` Added
* `sdk.llm.evals.listSamples()`: `request.xAppId` Added
* `sdk.llm.evals.getSampleAudio()`: `request.xAppId` Added
* `sdk.llm.evals.getSampleTrajectory()`: `request.xAppId` Added
* `sdk.llm.evals.uploadSampleTrajectory()`: `request.xAppId` Added
* `sdk.llm.evals.getArtifacts()`: `request.xAppId` Added
* `sdk.llm.evals.importAgentRun()`: `request.xAppId` Added
* `sdk.llm.evals.appendAgentTrials()`: `request.xAppId` Added
* `sdk.llm.evals.importHistoricalResults()`: `request.xAppId` Added
* `sdk.llm.evals.createSchedule()`: `request.xAppId` Added
* `sdk.llm.evals.listSchedules()`: `request.xAppId` Added
* `sdk.llm.evals.getSchedule()`: `request.xAppId` Added
* `sdk.llm.evals.updateSchedule()`: `request.xAppId` Added
* `sdk.llm.evals.deleteSchedule()`: `request.xAppId` Added
* `sdk.llm.evals.triggerSchedule()`: `request.xAppId` Added
* `sdk.llm.evals.listScheduleRuns()`: `request.xAppId` Added
* `sdk.llm.feedback.createCompletionFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.listCompletionFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.getCompletionFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.updateCompletionFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.batchGetCompletionFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.createResponseFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.listResponseFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.getResponseFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.updateResponseFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.batchGetResponseFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.exportCompletionFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.exportResponseFeedback()`: `request.xAppId` Added
* `sdk.llm.feedback.getResponseFeedbackStats()`: `request.xAppId` Added
* `sdk.llm.feedback.getCompletionFeedbackStats()`: `request.xAppId` Added
* `sdk.llm.files.upload()`: `request.xAppId` Added
* `sdk.llm.files.list()`: `request.xAppId` Added
* `sdk.llm.files.get()`: `request.xAppId` Added
* `sdk.llm.files.delete()`: `request.xAppId` Added
* `sdk.llm.files.content()`: `request.xAppId` Added
* `sdk.llm.files.listPermissions()`: `request.xAppId` Added
* `sdk.llm.files.createPermission()`: `request.xAppId` Added
* `sdk.llm.files.getPermission()`: `request.xAppId` Added
* `sdk.llm.files.deletePermission()`: `request.xAppId` Added
* `sdk.llm.httpRequests.send()`: `request.xAppId` Added
* `sdk.llm.images.create()`: `request.xAppId` Added
* `sdk.llm.labelling.listProjects()`: `request.xAppId` Added
* `sdk.llm.labelling.getProject()`: `request.xAppId` Added
* `sdk.llm.labelling.assignItems()`: `request.xAppId` Added
* `sdk.llm.labelling.getQueue()`: `request.xAppId` Added
* `sdk.llm.labelling.getReviewNext()`: `request.xAppId` Added
* `sdk.llm.labelling.createExport()`: `request.xAppId` Added
* `sdk.llm.labelling.listExports()`: `request.xAppId` Added
* `sdk.llm.labelling.listExportItems()`: `request.xAppId` Added
* `sdk.llm.labelling.getExportSchemas()`: `request.xAppId` Added
* `sdk.llm.labelling.publishExport()`: `request.xAppId` Added
* `sdk.llm.labelling.saveLabel()`: `request.xAppId` Added
* `sdk.llm.labelling.skipSlot()`: `request.xAppId` Added
* `sdk.llm.labelling.excludeItem()`: `request.xAppId` Added
* `sdk.llm.labelling.restoreItem()`: `request.xAppId` Added
* `sdk.llm.labelling.reviewItem()`: `request.xAppId` Added
* `sdk.llm.mcpVault.createServer()`: `request.xAppId` Added
* `sdk.llm.mcpVault.listServers()`: `request.xAppId` Added
* `sdk.llm.mcpVault.getServer()`: `request.xAppId` Added
* `sdk.llm.mcpVault.updateServer()`: `request.xAppId` Added
* `sdk.llm.mcpVault.deleteServer()`: `request.xAppId` Added
* `sdk.llm.mcpVault.createCredential()`: `request.xAppId` Added
* `sdk.llm.mcpVault.listCredentials()`: `request.xAppId` Added
* `sdk.llm.mcpVault.deleteCredential()`: `request.xAppId` Added
* `sdk.llm.mcpVault.testServer()`: `request.xAppId` Added
* `sdk.llm.mcpVault.authorizeServerOAuth()`: `request.xAppId` Added
* `sdk.llm.mcpVault.completeOAuth()`: `request.xAppId` Added
* `sdk.llm.memoryStores.create()`: `request.xAppId` Added
* `sdk.llm.memoryStores.list()`: `request.xAppId` Added
* `sdk.llm.memoryStores.get()`: `request.xAppId` Added
* `sdk.llm.memoryStores.update()`: `request.xAppId` Added
* `sdk.llm.memoryStores.delete()`: `request.xAppId` Added
* `sdk.llm.memoryStores.createEntry()`: `request.xAppId` Added
* `sdk.llm.memoryStores.listEntries()`: `request.xAppId` Added
* `sdk.llm.memoryStores.getEntry()`: `request.xAppId` Added
* `sdk.llm.memoryStores.updateEntry()`: `request.xAppId` Added
* `sdk.llm.memoryStores.deleteEntry()`: `request.xAppId` Added
* `sdk.llm.models.list()`: `request.xAppId` Added
* `sdk.llm.models.get()`: `request.xAppId` Added
* `sdk.llm.models.getQuota()`: `request.xAppId` Added
* `sdk.llm.models.listEffectivePrices()`: `request.xAppId` Added
* `sdk.llm.prompts.create()`: `request.xAppId` Added
* `sdk.llm.prompts.list()`: `request.xAppId` Added
* `sdk.llm.prompts.get()`: `request.xAppId` Added
* `sdk.llm.prompts.update()`: `request.xAppId` Added
* `sdk.llm.prompts.delete()`: `request.xAppId` Added
* `sdk.llm.prompts.createVersion()`: `request.xAppId` Added
* `sdk.llm.prompts.listVersions()`: `request.xAppId` Added
* `sdk.llm.prompts.getVersion()`: `request.xAppId` Added
* `sdk.llm.prompts.rollback()`: `request.xAppId` Added
* `sdk.llm.responses.create()`: `request.xAppId` Added
* `sdk.llm.responses.list()`: `request.xAppId` Added
* `sdk.llm.responses.get()`: `request.xAppId` Added
* `sdk.llm.responses.update()`: `request.xAppId` Added
* `sdk.llm.responses.delete()`: `request.xAppId` Added
* `sdk.llm.responses.cancel()`: `request.xAppId` Added
* `sdk.llm.responses.wake()`: `request.xAppId` Added
* `sdk.llm.responses.listInputItems()`: `request.xAppId` Added
* `sdk.llm.responses.compact()`: `request.xAppId` Added
* `sdk.llm.responses.listPermissions()`: `request.xAppId` Added
* `sdk.llm.responses.createPermission()`: `request.xAppId` Added
* `sdk.llm.responses.getPermission()`: `request.xAppId` Added
* `sdk.llm.responses.deletePermission()`: `request.xAppId` Added
* `sdk.llm.secrets.create()`: `request.xAppId` Added
* `sdk.llm.secrets.list()`: `request.xAppId` Added
* `sdk.llm.secrets.get()`: `request.xAppId` Added
* `sdk.llm.secrets.update()`: `request.xAppId` Added
* `sdk.llm.secrets.delete()`: `request.xAppId` Added
* `sdk.llm.speech.transcribe()`: `request.xAppId` Added
* `sdk.llm.speech.speak()`: `request.xAppId` Added
* `sdk.llm.speech.speakStreaming()`: `request.xAppId` Added
* `sdk.llm.speech.livekitToken()`: `request.xAppId` Added
* `sdk.llm.speech.listTtsHistory()`: `request.xAppId` Added
* `sdk.llm.speech.getTtsHistory()`: `request.xAppId` Added
* `sdk.llm.speech.deleteTtsHistory()`: `request.xAppId` Added
* `sdk.llm.speech.getTtsHistoryContent()`: `request.xAppId` Added
* `sdk.llm.speech.listTranscriptionHistory()`: `request.xAppId` Added
* `sdk.llm.speech.getTranscriptionHistory()`: `request.xAppId` Added
* `sdk.llm.speech.deleteTranscriptionHistory()`: `request.xAppId` Added
* `sdk.llm.speech.getTranscriptionHistoryContent()`: `request.xAppId` Added
* `sdk.llm.usage.completions()`: `request.xAppId` Added
* `sdk.llm.usage.responses()`: `request.xAppId` Added
* `sdk.llm.usage.conversations()`: `request.xAppId` Added
* `sdk.llm.usage.embeddings()`: `request.xAppId` Added
* `sdk.llm.usage.rerank()`: `request.xAppId` Added
* `sdk.llm.usage.decisions()`: `request.xAppId` Added
* `sdk.llm.usage.extract()`: `request.xAppId` Added
* `sdk.llm.usage.classify()`: `request.xAppId` Added
* `sdk.llm.usage.vectorStores()`: `request.xAppId` Added
* `sdk.llm.usage.files()`: `request.xAppId` Added
* `sdk.llm.usage.costs()`: `request.xAppId` Added
* `sdk.llm.classify.classify()`: `request.xAppId` Added
* `sdk.llm.extract.extract()`: `request.xAppId` Added
* `sdk.llm.extract.createSchema()`: `request.xAppId` Added
* `sdk.llm.extract.getSchema()`: `request.xAppId` Added
* `sdk.llm.extract.updateSchema()`: `request.xAppId` Added
* `sdk.llm.extract.deleteSchema()`: `request.xAppId` Added
* `sdk.llm.extract.extractWithSchema()`: `request.xAppId` Added
* `sdk.llm.skills.create()`: `request.xAppId` Added
* `sdk.llm.skills.list()`: `request.xAppId` Added
* `sdk.llm.skills.get()`: `request.xAppId` Added
* `sdk.llm.skills.update()`: `request.xAppId` Added
* `sdk.llm.skills.delete()`: `request.xAppId` Added
* `sdk.llm.skills.content()`: `request.xAppId` Added
* `sdk.llm.skills.createVersion()`: `request.xAppId` Added
* `sdk.llm.skills.listVersions()`: `request.xAppId` Added
* `sdk.llm.skills.getVersion()`: `request.xAppId` Added
* `sdk.llm.skills.deleteVersion()`: `request.xAppId` Added
* `sdk.llm.skills.versionContent()`: `request.xAppId` Added
* `sdk.llm.skills.listPreconfigured()`: `request.xAppId` Added
* `sdk.llm.skills.listPermissions()`: `request.xAppId` Added
* `sdk.llm.skills.createPermission()`: `request.xAppId` Added
* `sdk.llm.skills.getPermission()`: `request.xAppId` Added
* `sdk.llm.skills.deletePermission()`: `request.xAppId` Added
* `sdk.llm.vectorStores.create()`: `request.xAppId` Added
* `sdk.llm.vectorStores.list()`: `request.xAppId` Added
* `sdk.llm.vectorStores.get()`: `request.xAppId` Added
* `sdk.llm.vectorStores.update()`: `request.xAppId` Added
* `sdk.llm.vectorStores.delete()`: `request.xAppId` Added
* `sdk.llm.vectorStores.search()`: `request.xAppId` Added
* `sdk.llm.vectorStores.createFile()`: `request.xAppId` Added
* `sdk.llm.vectorStores.listFiles()`: `request.xAppId` Added
* `sdk.llm.vectorStores.getFile()`: `request.xAppId` Added
* `sdk.llm.vectorStores.updateFile()`: `request.xAppId` Added
* `sdk.llm.vectorStores.deleteFile()`: `request.xAppId` Added
* `sdk.llm.vectorStores.getFileContent()`: `request.xAppId` Added
* `sdk.llm.vectorStores.createFileBatch()`: `request.xAppId` Added
* `sdk.llm.vectorStores.getFileBatch()`: `request.xAppId` Added
* `sdk.llm.vectorStores.cancelFileBatch()`: `request.xAppId` Added
* `sdk.llm.vectorStores.listFilesInBatch()`: `request.xAppId` Added
* `sdk.llm.vectorStores.listPermissions()`: `request.xAppId` Added
* `sdk.llm.vectorStores.createPermission()`: `request.xAppId` Added
* `sdk.llm.vectorStores.getPermission()`: `request.xAppId` Added
* `sdk.llm.vectorStores.deletePermission()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.create()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.list()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.get()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.update()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.delete()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.sync()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.link()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.unlink()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.listRuns()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.getRun()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.listObjects()`: `request.xAppId` Added
* `sdk.llm.vectorStores.connectors.browse()`: `request.xAppId` Added
* `sdk.guardrails.getGuardrails()`: `request.xAppId` Added
* `sdk.guardrails.updateGuardrails()`: `request.xAppId` Added
* `sdk.guardrails.deleteGuardrails()`: `request.xAppId` Added
* `sdk.guardrails.listGuardrailsPolicies()`: `request.xAppId` Added
* `sdk.guardrails.testGuardrails()`: `request.xAppId` Added
* `sdk.guardrails.getGuardrailsResourcePolicy()`: `request.xAppId` Added
* `sdk.toolPolicy.listToolApprovals()`: `request.xAppId` Added
* `sdk.toolPolicy.countToolApprovals()`: `request.xAppId` Added
* `sdk.toolPolicy.getToolApproval()`: `request.xAppId` Added
* `sdk.toolPolicy.decideToolApproval()`: `request.xAppId` Added
* `sdk.toolPolicy.getToolPolicy()`: `request.xAppId` Added
* `sdk.auth.orgs.addMember()`: `request.xAppId` Added
* `sdk.auth.orgs.listMembers()`: `request.xAppId` Added
* `sdk.auth.orgs.listInvitationHistory()`: `request.xAppId` Added
* `sdk.auth.orgs.inviteMember()`: `request.xAppId` Added
* `sdk.auth.orgs.updateMember()`: `request.xAppId` Added
* `sdk.auth.orgs.removeMember()`: `request.xAppId` Added
* `sdk.auth.orgs.listRoles()`: `request.xAppId` Added
* `sdk.auth.orgs.createRole()`: `request.xAppId` Added
* `sdk.auth.orgs.updateRole()`: `request.xAppId` Added
* `sdk.auth.orgs.deleteRole()`: `request.xAppId` Added
* `sdk.auth.orgs.setMemberRoles()`: `request.xAppId` Added
* `sdk.auth.orgs.getMe()`: `request.xAppId` Added
* `sdk.auth.orgs.getSsoPolicy()`: `request.xAppId` Added
* `sdk.auth.orgs.updateSsoPolicy()`: `request.xAppId` Added
* `sdk.auth.orgs.getById()`: `request.xAppId` Added
* `sdk.auth.orgs.update()`: `request.xAppId` Added
* `sdk.auth.orgs.getQuota()`: `request.xAppId` Added
* `sdk.auth.orgs.updateQuota()`: `request.xAppId` Added
* `sdk.auth.orgs.getRateLimit()`: `request.xAppId` Added
* `sdk.auth.orgs.updateRateLimit()`: `request.xAppId` Added
* `sdk.auth.orgs.getInboundRules()`: `request.xAppId` Added
* `sdk.auth.orgs.updateInboundRules()`: `request.xAppId` Added
* `sdk.auth.orgs.getServicedBy()`: `request.xAppId` Added
* `sdk.auth.orgs.updateServicedBy()`: `request.xAppId` Added
* `sdk.auth.teams.getNetworkPolicyAccess()`: `request.xAppId` Added
* `sdk.auth.teams.create()`: `request.xAppId` Added
* `sdk.auth.teams.list()`: `request.xAppId` Added
* `sdk.auth.teams.get()`: `request.xAppId` Added
* `sdk.auth.teams.update()`: `request.xAppId` Added
* `sdk.auth.teams.delete()`: `request.xAppId` Added
* `sdk.auth.teams.addMember()`: `request.xAppId` Added
* `sdk.auth.teams.listMembers()`: `request.xAppId` Added
* `sdk.auth.teams.updateMember()`: `request.xAppId` Added
* `sdk.auth.teams.removeMember()`: `request.xAppId` Added
* `sdk.auth.teams.attachGroup()`: `request.xAppId` Added
* `sdk.auth.teams.listGroups()`: `request.xAppId` Added
* `sdk.auth.teams.detachGroup()`: `request.xAppId` Added
* `sdk.auth.apiKeys.create()`: `request.xAppId` Added
* `sdk.auth.apiKeys.list()`: `request.xAppId` Added
* `sdk.auth.apiKeys.update()`: `request.xAppId` Added
* `sdk.auth.apiKeys.regenerate()`: `request.xAppId` Added
* `sdk.auth.apiKeys.delete()`: `request.xAppId` Added
* `sdk.auth.apiKeys.exchangeToken()`: `request.xAppId` Added
* `sdk.auth.groups.create()`: `request.xAppId` Added
* `sdk.auth.groups.list()`: `request.xAppId` Added
* `sdk.auth.groups.get()`: `request.xAppId` Added
* `sdk.auth.groups.update()`: `request.xAppId` Added
* `sdk.auth.groups.delete()`: `request.xAppId` Added
* `sdk.auth.groups.addUser()`: `request.xAppId` Added
* `sdk.auth.groups.listUsers()`: `request.xAppId` Added
* `sdk.auth.groups.removeUser()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.create()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.list()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.update()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.get()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.delete()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.listApiKeys()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.updateApiKey()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.deleteApiKey()`: `request.xAppId` Added
* `sdk.auth.serviceAccounts.regenerateApiKey()`: `request.xAppId` Added
* `sdk.auth.cluster.createInvite()`: `request.xAppId` Added
* `sdk.auth.cluster.listInvites()`: `request.xAppId` Added
* `sdk.auth.cluster.updateInvite()`: `request.xAppId` Added
* `sdk.auth.cluster.revokeInvite()`: `request.xAppId` Added
* `sdk.auth.cluster.createOrg()`: `request.xAppId` Added
* `sdk.auth.cluster.listOrgs()`: `request.xAppId` Added
* `sdk.auth.cluster.getOrg()`: `request.xAppId` Added
* `sdk.auth.cluster.deleteOrg()`: `request.xAppId` Added
* `sdk.auth.cluster.addOrgMember()`: `request.xAppId` Added
* `sdk.auth.cluster.inviteOrgMembers()`: `request.xAppId` Added
* `sdk.auth.cluster.suspendOrg()`: `request.xAppId` Added
* `sdk.auth.cluster.unsuspendOrg()`: `request.xAppId` Added
* `sdk.auth.cluster.requestOwnerKeyRecovery()`: `request.xAppId` Added
* `sdk.auth.cluster.listOwnerKeyRecoveries()`: `request.xAppId` Added
* `sdk.auth.cluster.getOwnerKeyRecovery()`: `request.xAppId` Added
* `sdk.auth.cluster.approveOwnerKeyRecovery()`: `request.xAppId` Added
* `sdk.auth.cluster.rejectOwnerKeyRecovery()`: `request.xAppId` Added
* `sdk.auth.cluster.inviteInfo()`: `request.xAppId` Added
* `sdk.auth.cluster.acceptInvite()`: `request.xAppId` Added
* `sdk.auth.oauth.getClientConfiguration()`: `request.xAppId` Added
* `sdk.auth.oauth.getContext()`: `request.xAppId` Added
* `sdk.auth.apiKey.getJwtFromKey()`: `request.xAppId` Added
* `sdk.session.getPendingInvitation()`: `request.xAppId` Added
* `sdk.session.exchangeSessionToken()`: `request.xAppId` Added
* `sdk.sandbox.create()`: `request.xAppId` Added
* `sdk.sandbox.list()`: `request.xAppId` Added
* `sdk.sandbox.get()`: `request.xAppId` Added
* `sdk.sandbox.getBrowserUrl()`: `request.xAppId` Added
* `sdk.sandbox.getUrl()`: `request.xAppId` Added
* `sdk.sandbox.proxyBrowserPortRequest()`: `request.xAppId` Added
* `sdk.sandbox.runCommand()`: `request.xAppId` Added
* `sdk.sandbox.runCode()`: `request.xAppId` Added
* `sdk.sandbox.terminate()`: `request.xAppId` Added
* `sdk.sandbox.getWorkspace()`: `request.xAppId` Added
* `sdk.sandbox.downloadFile()`: `request.xAppId` Added
* `sdk.sandbox.uploadFile()`: `request.xAppId` Added
* `sdk.sandbox.downloadArchive()`: `request.xAppId` Added
* `sdk.sandbox.uploadArchive()`: `request.xAppId` Added
* `sdk.sandbox.github.createAuthorizationIntent()`: `request.xAppId` Added
* `sdk.sandbox.github.connect()`: `request.xAppId` Added
* `sdk.sandbox.github.getConnection()`: `request.xAppId` Added
* `sdk.sandbox.github.disconnect()`: `request.xAppId` Added
* `sdk.sandbox.github.listRepositories()`: `request.xAppId` Added
* `sdk.sandbox.github.refreshRepositories()`: `request.xAppId` Added
* `sdk.sandbox.github.resolveReference()`: `request.xAppId` Added
* `sdk.sandbox.github.cloneRepository()`: `request.xAppId` Added
* `sdk.sandbox.github.listSessionRepositories()`: `request.xAppId` Added
* `sdk.sandbox.github.addSessionRepository()`: `request.xAppId` Added
* `sdk.sandbox.github.dismissSessionRepository()`: `request.xAppId` Added
* `sdk.sandbox.github.push()`: `request.xAppId` Added
* `sdk.sandbox.github.createOrUpdatePullRequest()`: `request.xAppId` Added
* `sdk.sandbox.networkPolicies.effective()`: `request.xAppId` Added
* `sdk.sandbox.networkPolicies.get()`: `request.xAppId` Added
* `sdk.sandbox.resourcePolicies.get()`: `request.xAppId` Added
* `sdk.sandbox.resourcePolicies.set()`: `request.xAppId` Added
* `sdk.sandbox.environments.list()`: `request.xAppId` Added
* `sdk.sandbox.environments.create()`: `request.xAppId` Added
* `sdk.sandbox.environments.get()`: `request.xAppId` Added
* `sdk.sandbox.environments.update()`: `request.xAppId` Added
* `sdk.sandbox.environments.delete()`: `request.xAppId` Added
* `sdk.sandbox.environments.runSetup()`: `request.xAppId` Added
* `sdk.sandbox.connectors.list()`: `request.xAppId` Added
* `sdk.sandbox.connectors.createAuthorizationIntent()`: `request.xAppId` Added
* `sdk.sandbox.connectors.connect()`: `request.xAppId` Added
* `sdk.sandbox.connectors.setApiKey()`: `request.xAppId` Added
* `sdk.sandbox.connectors.disconnect()`: `request.xAppId` Added
* `sdk.sandbox.connectors.listTools()`: `request.xAppId` Added
* `sdk.sandbox.connectors.setTools()`: `request.xAppId` Added
* `sdk.usage.sandbox()`: `request.xAppId` Added
* `sdk.usage.costs()`: `request.xAppId` Added
* `sdk.agents.listFunctionTools()`: `request.xAppId` Added
* `sdk.agents.createFunctionTool()`: `request.xAppId` Added
* `sdk.agents.getFunctionTool()`: `request.xAppId` Added
* `sdk.agents.updateFunctionTool()`: `request.xAppId` Added
* `sdk.agents.deleteFunctionTool()`: `request.xAppId` Added
* `sdk.agents.listOpenApiToolSets()`: `request.xAppId` Added
* `sdk.agents.importOpenApiToolSet()`: `request.xAppId` Added
* `sdk.agents.getOpenApiToolSet()`: `request.xAppId` Added
* `sdk.agents.reimportOpenApiToolSet()`: `request.xAppId` Added
* `sdk.agents.deleteOpenApiToolSet()`: `request.xAppId` Added
* `sdk.agents.listAgents()`: `request.xAppId` Added
* `sdk.agents.createAgent()`: `request.xAppId` Added
* `sdk.agents.getAgent()`: `request.xAppId` Added
* `sdk.agents.updateAgent()`: `request.xAppId` Added
* `sdk.agents.deleteAgent()`: `request.xAppId` Added
* `sdk.agents.restoreAgent()`: `request.xAppId` Added
* `sdk.agents.listAgentSecrets()`: `request.xAppId` Added
* `sdk.agents.createAgentSecret()`: `request.xAppId` Added
* `sdk.agents.getAgentSecret()`: `request.xAppId` Added
* `sdk.agents.updateAgentSecret()`: `request.xAppId` Added
* `sdk.agents.deleteAgentSecret()`: `request.xAppId` Added
* `sdk.agentConnectors.listAgentConnectors()`: `request.xAppId` Added
* `sdk.agentConnectors.createAgentConnector()`: `request.xAppId` Added
* `sdk.agentConnectors.setupWhatsAppAppWebhook()`: `request.xAppId` Added
* `sdk.agentConnectors.sendAgentMessage()`: `request.xAppId` Added
* `sdk.agentConnectors.reactToAgentChatMessage()`: `request.xAppId` Added
* `sdk.agentConnectors.getAgentConnector()`: `request.xAppId` Added
* `sdk.agentConnectors.updateAgentConnectorAccess()`: `request.xAppId` Added
* `sdk.agentConnectors.deleteAgentConnector()`: `request.xAppId` Added
* `sdk.agentConnectors.activateAgentConnector()`: `request.xAppId` Added
* `sdk.agentVersions.listAgentVersions()`: `request.xAppId` Added
* `sdk.agentVersions.getAgentVersion()`: `request.xAppId` Added
* `sdk.agentVersions.rollbackAgentVersion()`: `request.xAppId` Added
* `sdk.agentSchedules.listAgentSchedules()`: `request.xAppId` Added
* `sdk.agentSchedules.createAgentSchedule()`: `request.xAppId` Added
* `sdk.agentSchedules.getAgentSchedule()`: `request.xAppId` Added
* `sdk.agentSchedules.updateAgentSchedule()`: `request.xAppId` Added
* `sdk.agentSchedules.deleteAgentSchedule()`: `request.xAppId` Added
* `sdk.agentSchedules.pauseAgentSchedule()`: `request.xAppId` Added
* `sdk.agentSchedules.resumeAgentSchedule()`: `request.xAppId` Added
* `sdk.agentRuns.listAgentRuns()`: `request.xAppId` Added
* `sdk.agentRuns.createAgentRun()`: `request.xAppId` Added
* `sdk.agentRuns.createAgentHelperRun()`: `request.xAppId` Added
* `sdk.agentRuns.streamAgentRunEvents()`: `request.xAppId` Added
* `sdk.agentRuns.cancelAgentRun()`: `request.xAppId` Added
* `sdk.agentRuns.wakeAgentRun()`: `request.xAppId` Added
* `sdk.agentRuns.decideAgentRunMcpApproval()`: `request.xAppId` Added
* `sdk.agentRuns.resumeAgentRunToolApproval()`: `request.xAppId` Added
* `sdk.agentRuns.getAgentRun()`: `request.xAppId` Added
* `sdk.computeCatalog.listAccelerators()`: `request.xAppId` Added
* `sdk.computeCatalog.getAccelerator()`: `request.xAppId` Added
* `sdk.computeCatalog.listComputeOffers()`: `request.xAppId` Added
* `sdk.computeCatalog.listComputeProviders()`: `request.xAppId` Added
* `sdk.computeCatalog.createComputeQuote()`: `request.xAppId` Added
* `sdk.computeJobs.listJobs()`: `request.xAppId` Added
* `sdk.computeJobs.createJob()`: `request.xAppId` Added
* `sdk.computeJobs.getJob()`: `request.xAppId` Added
* `sdk.computeJobs.listJobEvents()`: `request.xAppId` Added
* `sdk.computeJobs.listJobInstances()`: `request.xAppId` Added
* `sdk.computeJobs.listJobLogs()`: `request.xAppId` Added
* `sdk.computeJobs.terminateJob()`: `request.xAppId` Added
* `sdk.computePricing.getPricing()`: `request.xAppId` Added
* `sdk.computePricing.putPricing()`: `request.xAppId` Added
* `sdk.computeSecrets.listComputeSecrets()`: `request.xAppId` Added
* `sdk.computeSecrets.createComputeSecret()`: `request.xAppId` Added
* `sdk.computeSecrets.deleteComputeSecret()`: `request.xAppId` Added
* `sdk.computeSecrets.getComputeSecret()`: `request.xAppId` Added
* `sdk.computeSecrets.rotateComputeSecret()`: `request.xAppId` Added
* `sdk.computeServices.listServices()`: `request.xAppId` Added
* `sdk.computeServices.createService()`: `request.xAppId` Added
* `sdk.computeServices.getService()`: `request.xAppId` Added
* `sdk.computeServices.listServiceEvents()`: `request.xAppId` Added
* `sdk.computeServices.listServiceInstances()`: `request.xAppId` Added
* `sdk.computeServices.listServiceLogs()`: `request.xAppId` Added
* `sdk.computeServices.updateServiceScaling()`: `request.xAppId` Added
* `sdk.computeServices.terminateService()`: `request.xAppId` Added
* `sdk.computeTenants.listComputeTenants()`: `request.xAppId` Added
* `sdk.computeTenants.getComputeTenant()`: `request.xAppId` Added
* `sdk.computeTenants.putComputeTenant()`: `request.xAppId` Added
* `sdk.computeUsage.getComputeUsage()`: `request.xAppId` Added
* `sdk.computeVolumes.listStandaloneVolumes()`: `request.xAppId` Added
* `sdk.computeVolumes.createStandaloneVolume()`: `request.xAppId` Added
* `sdk.computeVolumes.deleteStandaloneVolume()`: `request.xAppId` Added
* `sdk.computeVolumes.getStandaloneVolume()`: `request.xAppId` Added
* `sdk.computeVolumes.listStandaloneVolumeAttachments()`: `request.xAppId` Added
* `sdk.repos.list()`: `request.xAppId` Added
* `sdk.repos.create()`: `request.xAppId` Added
* `sdk.repos.delete()`: `request.xAppId` Added
* `sdk.repos.get()`: `request.xAppId` Added
* `sdk.repos.update()`: `request.xAppId` Added
* `sdk.repos.tags.list()`: `request.xAppId` Added
* `sdk.repos.tags.delete()`: `request.xAppId` Added
* `sdk.tracking.experiments.create()`: `request.xAppId` Added
* `sdk.tracking.experiments.search()`: `request.xAppId` Added
* `sdk.tracking.experiments.get()`: `request.xAppId` Added
* `sdk.tracking.experiments.getByName()`: `request.xAppId` Added
* `sdk.tracking.experiments.delete()`: `request.xAppId` Added
* `sdk.tracking.runs.create()`: `request.xAppId` Added
* `sdk.tracking.runs.get()`: `request.xAppId` Added
* `sdk.tracking.runs.search()`: `request.xAppId` Added
* `sdk.tracking.runs.update()`: `request.xAppId` Added
* `sdk.tracking.runs.delete()`: `request.xAppId` Added
* `sdk.tracking.runs.restore()`: `request.xAppId` Added
* `sdk.tracking.runs.logMetric()`: `request.xAppId` Added
* `sdk.tracking.runs.logParameter()`: `request.xAppId` Added
* `sdk.tracking.runs.setTag()`: `request.xAppId` Added
* `sdk.tracking.runs.deleteTag()`: `request.xAppId` Added
* `sdk.tracking.runs.logBatch()`: `request.xAppId` Added
* `sdk.tracking.runs.logInputs()`: `request.xAppId` Added
* `sdk.tracking.runs.getMetricHistory()`: `request.xAppId` Added
* `sdk.analytics.capture()`: `request.xAppId` Added
* `sdk.datasets.listGenerators()`: `request.xAppId` Added
* `sdk.datasets.getGenerator()`: `request.xAppId` Added
* `sdk.datasets.quoteGenerator()`: `request.xAppId` Added
* `sdk.datasets.listGenerations()`: `request.xAppId` Added
* `sdk.datasets.createGeneration()`: `request.xAppId` Added
* `sdk.datasets.getGeneration()`: `request.xAppId` Added
* `sdk.datasets.getGenerationLogs()`: `request.xAppId` Added
* `sdk.datasets.getGenerationEvents()`: `request.xAppId` Added
* `sdk.datasets.cancelGeneration()`: `request.xAppId` Added
* `sdk.datasets.listFormats()`: `request.xAppId` Added
* `sdk.datasets.getFormat()`: `request.xAppId` Added
* `sdk.flags.list()`: `request.xAppId` Added
* `sdk.flags.create()`: `request.xAppId` Added
* `sdk.flags.delete()`: `request.xAppId` Added
* `sdk.flags.get()`: `request.xAppId` Added
* `sdk.flags.update()`: `request.xAppId` Added
* `sdk.flags.archive()`: `request.xAppId` Added
* `sdk.flags.setEnvironmentState()`: `request.xAppId` Added
* `sdk.flags.unarchive()`: `request.xAppId` Added
* `sdk.flags.projects.list()`: `request.xAppId` Added
* `sdk.flags.projects.create()`: `request.xAppId` Added
* `sdk.flags.projects.delete()`: `request.xAppId` Added
* `sdk.flags.projects.get()`: `request.xAppId` Added
* `sdk.flags.projects.update()`: `request.xAppId` Added
* `sdk.flags.audit.list()`: `request.xAppId` Added
* `sdk.flags.environments.list()`: `request.xAppId` Added
* `sdk.flags.environments.create()`: `request.xAppId` Added
* `sdk.flags.environments.delete()`: `request.xAppId` Added
* `sdk.flags.environments.update()`: `request.xAppId` Added
* `sdk.flags.environments.evaluate()`: `request.xAppId` Added
* `sdk.flags.environments.evaluateWithTraits()`: `request.xAppId` Added
* `sdk.flags.environments.revokeEvaluationKey()`: `request.xAppId` Added
* `sdk.flags.environments.generateEvaluationKey()`: `request.xAppId` Added
* `sdk.status.get()`: `request.xAppId` Added
* `sdk.status.incidents.list()`: `request.xAppId` Added
* `sdk.status.incidents.get()`: `request.xAppId` Added
* `sdk.support.cases.list()`: `request.xAppId` Added
* `sdk.support.cases.create()`: `request.xAppId` Added
* `sdk.support.cases.get()`: `request.xAppId` Added
* `sdk.support.cases.comment()`: `request.xAppId` Added
* `sdk.support.cases.resolve()`: `request.xAppId` Added
* `sdk.audit.exportCases()`: `request.xAppId` Added
* `sdk.audit.exportCase()`: `request.xAppId` Added
* `sdk.audit.verifyCaseLedger()`: `request.xAppId` Added
* `sdk.audit.exportRequests()`: `request.xAppId` Added
* `sdk.audit.exportFindings()`: `request.xAppId` Added
* `sdk.audit.exportFinding()`: `request.xAppId` Added
* `sdk.audit.getExport()`: `request.xAppId` Added
* `sdk.audit.downloadExport()`: `request.xAppId` Added
* `sdk.audit.metrics.inference()`: `request.xAppId` Added
* `sdk.gdpr.orgExports.list()`: `request.xAppId` Added
* `sdk.gdpr.orgExports.create()`: `request.xAppId` Added
* `sdk.gdpr.orgExports.get()`: `request.xAppId` Added
* `sdk.gdpr.orgExports.download()`: `request.xAppId` Added
* `sdk.gdpr.privacyRequests.list()`: `request.xAppId` Added
* `sdk.gdpr.privacyRequests.create()`: `request.xAppId` Added
* `sdk.gdpr.privacyRequests.get()`: `request.xAppId` Added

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
