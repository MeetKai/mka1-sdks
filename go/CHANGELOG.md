# Changelog

## v0.20.24 — 2027-01-01
### Other changes
* `Sdk.Guardrails.GetGuardrails()`: `response` Changed
* `Sdk.Guardrails.UpdateGuardrails()`:
  * `request.Body.Guardrails[]` Changed
  * `response.Guardrails[]` Changed
* `Sdk.Guardrails.ListGuardrailsPolicies()`: `response` Changed
* `Sdk.Guardrails.GetClusterDefaultGuardrails()`: `response.Guardrails[]` Changed
* `Sdk.Guardrails.UpdateClusterDefaultGuardrails()`:
  * `request.Request.Guardrails[]` Changed
  * `response.Guardrails[]` Changed
* `Sdk.Guardrails.ResetClusterDefaultGuardrails()`: `response.Guardrails[]` Changed
* `Sdk.Guardrails.GetGuardrailsResourcePolicy()`: `response.Policy.Guardrails[]` Changed
* `Sdk.Guardrails.UpdateGuardrailsResourcePolicy()`:
  * `request.Request.Guardrails[]` Changed
  * `response.Policy.Guardrails[]` Changed

## v0.20.23 — 2026-12-31
### Other changes
* `Sdk.Audit.ExportCases()`: `response.[].HarmCategories` Added
* `Sdk.Audit.ExportCase()`: `response.SafetyReview.HarmCategories` Added

## v0.20.22 — 2026-12-31
### Other changes
* `Sdk.ComputeSecrets.RotateComputeSecret()`: `request.Body.ExpiresAt` Changed

## v0.20.21 — 2026-12-31
### Other changes
* `Sdk.Llm.Models.AddCatalogEntry()`: `request.Request.DecisionCapabilities.InputOverflow` Added
* `Sdk.Llm.Models.UpdateCatalogEntry()`: `request.Request.DecisionCapabilities.InputOverflow` Added

## v0.20.20 — 2026-12-31
### Other changes
* `Sdk.Llm.Models.GetQuota()`: `response.RequestLimits` Added

## v0.20.19 — 2026-12-31
No SDK method changes.

## v0.20.18 — 2026-12-31
### Other changes
* `Sdk.Llm.ConfigVersions.List()`: Added
* `Sdk.Llm.ConfigVersions.Restore()`: Added
* `Sdk.Llm.Prompts.RestoreVersion()`: Added
* `Sdk.Llm.Evals.UpdateSuite()`: `request.Body.ActiveVersion` Added
* `Sdk.Llm.Prompts.Create()`: `response.Version.RestoredFrom` Added
* `Sdk.Llm.Prompts.CreateVersion()`: `response.RestoredFrom` Added
* `Sdk.Llm.Prompts.ListVersions()`: `response.Data[].RestoredFrom` Added
* `Sdk.Llm.Prompts.GetVersion()`: `response.RestoredFrom` Added

## v0.20.17 — 2026-12-31
### Other changes
* `Sdk.ComputeCatalog.ListComputeOffers()`: `response.Data[].GpuQuota` Added

## v0.20.16 — 2026-12-31
### Other changes
* `Sdk.Llm.Models.ListUnpricedModels()`: Added

## v0.20.15 — 2026-12-31
### Other changes
* `Sdk.Agents.ListFunctionToolVersions()`: `error.status[503]` Added
* `Sdk.Agents.ListOpenApiToolSetVersions()`: `error.status[503]` Added

## v0.20.14 — 2026-12-31
### Other changes
* `Sdk.Agents.ListAgents()`: `response.Data[].RoutingPolicy` Added
* `Sdk.Agents.CreateAgent()`:
  * `request.Body.RoutingPolicy` Added
  * `response.RoutingPolicy` Added
* `Sdk.Agents.GetAgent()`: `response.RoutingPolicy` Added
* `Sdk.Agents.UpdateAgent()`:
  * `request.Body.RoutingPolicy` Added
  * `response.RoutingPolicy` Added
* `Sdk.Agents.RestoreAgent()`: `response.RoutingPolicy` Added
* `Sdk.AgentVersions.ListAgentVersions()`: `response.Data[].RoutingPolicy` Added
* `Sdk.AgentVersions.GetAgentVersion()`: `response.RoutingPolicy` Added
* `Sdk.AgentVersions.RollbackAgentVersion()`: `response.RoutingPolicy` Added

## v0.20.13 — 2026-12-31
### Other changes
* `Sdk.Llm.Responses.Create()`: `request.Body.RoutingPolicy` Added

## v0.20.12 — 2026-12-31
No SDK method changes.

## v0.20.11 — 2026-12-31
### Other changes
* `Sdk.Llm.Evals.UpdateRun()`: Added

## v0.20.10 — 2026-12-31
### Other changes
* `Sdk.Sandbox.NetworkPolicies.ListVersions()`: Added
* `Sdk.Sandbox.NetworkPolicies.RestoreVersion()`: Added
* `Sdk.Sandbox.ResourcePolicies.ListVersions()`: Added
* `Sdk.Sandbox.ResourcePolicies.RestoreVersion()`: Added

## v0.20.9 — 2026-12-31
### Other changes
* `Sdk.Auth.Orgs.ListRoleVersions()`: Added
* `Sdk.Auth.Orgs.RestoreRoleVersion()`: Added
* `Sdk.Auth.Orgs.ListInboundRulesVersions()`: Added
* `Sdk.Auth.Orgs.RestoreInboundRulesVersion()`: Added

## v0.20.8 — 2026-12-31
### Other changes
* `Sdk.Budgets.ListVersions()`: Added
* `Sdk.Budgets.RestoreVersion()`: Added
* `Sdk.Budgets.List()`: `response.Data[]` Changed
* `Sdk.Budgets.GetOrg()`: `response.Data[]` Changed
* `Sdk.Budgets.SetOrg()`: `response` Changed
* `Sdk.Budgets.GetApiKey()`: `response.Data[]` Changed
* `Sdk.Budgets.SetApiKey()`: `response` Changed
* `Sdk.Budgets.GetUser()`: `response.Data[]` Changed
* `Sdk.Budgets.SetUser()`: `response` Changed
* `Sdk.Budgets.GetTeam()`: `response.Data[]` Changed
* `Sdk.Budgets.SetTeam()`: `response` Changed
* `Sdk.Budgets.GetExternalUser()`: `response.Data[]` Changed
* `Sdk.Budgets.SetExternalUser()`: `response` Changed
* `Sdk.Budgets.GetUserDefault()`: `response.Data[]` Changed
* `Sdk.Budgets.SetUserDefault()`: `response` Changed
* `Sdk.Budgets.GetTeamDefault()`: `response.Data[]` Changed
* `Sdk.Budgets.SetTeamDefault()`: `response` Changed
* `Sdk.Budgets.GetExternalUserDefault()`: `response.Data[]` Changed
* `Sdk.Budgets.SetExternalUserDefault()`: `response` Changed

## v0.20.7 — 2026-12-30
No SDK method changes.

## v0.20.6 — 2026-12-30
### Other changes
* `Sdk.Audit.ListStreams()`: Added
* `Sdk.Audit.CreateStream()`: Added
* `Sdk.Audit.GetStream()`: Added
* `Sdk.Audit.UpdateStream()`: Added
* `Sdk.Audit.DeleteStream()`: Added
* `Sdk.Audit.TestStream()`: Added

## v0.20.5 — 2026-12-30
### Other changes
* `Sdk.Agents.ListFunctionToolVersions()`: Added
* `Sdk.Agents.RestoreFunctionToolVersion()`: Added
* `Sdk.Agents.ListOpenApiToolSetVersions()`: Added
* `Sdk.Agents.RestoreOpenApiToolSetVersion()`: Added
* `Sdk.AgentVersions.ListAgentVersions()`: `response.Data[].CreatedBy` Added
* `Sdk.AgentVersions.GetAgentVersion()`: `response.CreatedBy` Added

## v0.20.4 — 2026-12-29
### Other changes
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `response.CreatedBy` Added
* `Sdk.Llm.Evals.ListSuiteVersions()`: `response.Data[].CreatedBy` Added
* `Sdk.Llm.Evals.GetSuiteVersion()`: `response.CreatedBy` Added
* `Sdk.Llm.Prompts.Create()`: `response.Version.CreatedBy` Added
* `Sdk.Llm.Prompts.CreateVersion()`: `response.CreatedBy` Added
* `Sdk.Llm.Prompts.ListVersions()`: `response.Data[].CreatedBy` Added
* `Sdk.Llm.Prompts.GetVersion()`: `response.CreatedBy` Added
* `Sdk.Llm.Skills.CreateVersion()`: `response.CreatedBy` Added
* `Sdk.Llm.Skills.ListVersions()`: `response.Data[].CreatedBy` Added
* `Sdk.Llm.Skills.GetVersion()`: `response.CreatedBy` Added

## v0.20.3 — 2026-12-29
No SDK method changes.

## v0.20.2 — 2026-12-28
### Other changes
* `Sdk.Guardrails.GetClusterDefaultGuardrails()`: `response` Changed
* `Sdk.Guardrails.UpdateClusterDefaultGuardrails()`: `response` Changed
* `Sdk.Guardrails.ResetClusterDefaultGuardrails()`: `response` Changed

## v0.20.1 — 2026-12-28
### Other changes
* `Sdk.Audit.ListSecurityEvents()`: Added
* `Sdk.Audit.ExportSecurityEvents()`: Added

## v0.20.0 — 2026-12-28
### ⚠️ Breaking changes
* `Sdk.Audit.DownloadExport()`: `response.[]` Changed

## v0.19.0 — 2026-12-28
### ⚠️ Breaking changes
* `Sdk.Llm.Models.List()`: `request` Changed

## v0.18.15 — 2026-12-28
### Other changes
* `Sdk.Auth.Orgs.GetEndUserIdentity()`: Added
* `Sdk.Auth.Orgs.UpdateEndUserIdentity()`: Added
* `Sdk.Auth.ApiKeys.Create()`:
  * `request.Body.RefuseOnBehalfOfHeader` Added
  * `response.RefuseOnBehalfOfHeader` Added
* `Sdk.Auth.ApiKeys.List()`: `response.[].RefuseOnBehalfOfHeader` Added
* `Sdk.Auth.ApiKeys.Update()`:
  * `request.Body.RefuseOnBehalfOfHeader` Added
  * `response.RefuseOnBehalfOfHeader` Added
* `Sdk.Auth.ServiceAccounts.ListApiKeys()`: `response.[].RefuseOnBehalfOfHeader` Added
* `Sdk.Auth.ServiceAccounts.UpdateApiKey()`: `request.Request.Body.RefuseOnBehalfOfHeader` Added
* `Sdk.Auth.Cluster.AcceptInvite()`: `response.ApiKey.RefuseOnBehalfOfHeader` Added

## v0.18.14 — 2026-12-28
No SDK method changes.

## v0.18.13 — 2026-12-28
### Other changes
* `Sdk.Audit.ListChanges()`: Added
* `Sdk.Audit.ExportChanges()`: Added

## v0.18.12 — 2026-12-23
No SDK method changes.

## v0.18.11 — 2026-12-22
### Other changes
* `Sdk.Agents.ListAgentInventory()`: Added
* `Sdk.Agents.AssignAgentInventoryGovernance()`: Added

## v0.18.10 — 2026-12-22
No SDK method changes.

## v0.18.9 — 2026-12-22
### Other changes
* `Sdk.Agents.ListAgentPermissions()`: Added
* `Sdk.Agents.CreateAgentPermission()`: Added
* `Sdk.Agents.DeleteAgentPermission()`: Added
* `Sdk.Agents.ListFunctionToolPermissions()`: Added
* `Sdk.Agents.CreateFunctionToolPermission()`: Added
* `Sdk.Agents.DeleteFunctionToolPermission()`: Added
* `Sdk.Agents.ListOpenApiToolSetPermissions()`: Added
* `Sdk.Agents.CreateOpenApiToolSetPermission()`: Added
* `Sdk.Agents.DeleteOpenApiToolSetPermission()`: Added

## v0.18.8 — 2026-12-22
### Other changes
* `Sdk.Agents.ListOpenApiToolSets()`: `response.Data[].Definition` Changed
* `Sdk.Agents.ImportOpenApiToolSet()`:
  * `request.Body` Changed
  * `response.Definition` Changed
* `Sdk.Agents.GetOpenApiToolSet()`: `response.Definition` Changed
* `Sdk.Agents.ReimportOpenApiToolSet()`:
  * `request.Body` Changed
  * `response.Definition` Changed

## v0.18.7 — 2026-12-22
### Other changes
* `Sdk.Llm.Responses.Create()`:
  * `request.Body.Tools[].union(OpenApiToolDefinition)` Changed
  * `response` Changed
* `Sdk.Llm.Responses.List()`: `response.Data[].Tools[].union(OpenApiToolDefinition)` Changed
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.Tools[].union(OpenApiToolDefinition)` Changed
* `Sdk.Llm.Responses.Cancel()`: `response.Tools[].union(OpenApiToolDefinition)` Changed
* `Sdk.Llm.Speech.LivekitToken()`: `request.Body.Llm.Tools[].union(OpenApiToolDefinition)` Changed

## v0.18.6 — 2026-12-22
### Other changes
* `Sdk.AgentRuns.GetAgentRunResponseId()`: Added

## v0.18.5 — 2026-12-22
### Other changes
* `Sdk.Agents.ListAgents()`: `response.Data[].Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
* `Sdk.Agents.CreateAgent()`:
  * `request.Body.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
  * `response.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
* `Sdk.Agents.GetAgent()`: `response.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
* `Sdk.Agents.UpdateAgent()`:
  * `request.Body.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
  * `response.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
* `Sdk.Agents.RestoreAgent()`: `response.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
* `Sdk.AgentVersions.ListAgentVersions()`: `response.Data[].Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
* `Sdk.AgentVersions.GetAgentVersion()`: `response.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added
* `Sdk.AgentVersions.RollbackAgentVersion()`: `response.Tools[].union(class (7)).Container.union(class (1)).NetworkPolicy` Added

## v0.18.4 — 2026-12-22
### Other changes
* `Sdk.Llm.Responses.Create()`:
  * `request.Body.Tools[].union(CodeInterpreterToolRequest).Container.union(class (1)).NetworkPolicy` Added
  * `response` Changed
* `Sdk.Llm.Responses.List()`: `response.Data[].Tools[].union(CodeInterpreterToolDefinition).Container.union(CodeInterpreterContainerAuto).NetworkPolicy` Added
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.Tools[].union(CodeInterpreterToolDefinition).Container.union(CodeInterpreterContainerAuto).NetworkPolicy` Added
* `Sdk.Llm.Responses.Cancel()`: `response.Tools[].union(CodeInterpreterToolDefinition).Container.union(CodeInterpreterContainerAuto).NetworkPolicy` Added
* `Sdk.Llm.Speech.LivekitToken()`: `request.Body.Llm.Tools[].union(CodeInterpreterToolRequest).Container.union(class (1)).NetworkPolicy` Added

## v0.18.3 — 2026-12-22
### Other changes
* `Sdk.Agents.CreateFunctionTool()`: `error` Changed
* `Sdk.Agents.ImportOpenApiToolSet()`: `error.status[503]` Added
* `Sdk.Agents.CreateAgent()`: `error.status[503]` Added

## v0.18.2 — 2026-12-22
### Other changes
* `Sdk.Llm.Models.List()`: `response.Data[].HostingType` Added
* `Sdk.Llm.Models.Get()`: `response.HostingType` Added
* `Sdk.Llm.Models.AddCatalogEntry()`: `request.Request.ModelCard.HostingType` Added
* `Sdk.Llm.Models.UpdateCatalogEntry()`: `request.Request.ModelCard.HostingType` Added

## v0.18.1 — 2026-12-22
### Other changes
* `Sdk.Sandbox.Create()`: `response.Session` Changed
* `Sdk.Sandbox.List()`: `response.[]` Changed
* `Sdk.Sandbox.Get()`: `response` Changed
* `Sdk.Sandbox.Terminate()`: `response.Session` Changed

## v0.18.0 — 2026-12-21
### ⚠️ Breaking changes
* `Sdk.AgentConnectors.ListAgentConnectors()`: `response.Data[].SlackSetup` Changed
* `Sdk.AgentConnectors.CreateAgentConnector()`: `response.SlackSetup` Changed
* `Sdk.AgentConnectors.GetAgentConnector()`: `response.SlackSetup` Changed
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`:
  * `request.Body` Changed
  * `response.SlackSetup` Changed
* `Sdk.AgentConnectors.ActivateAgentConnector()`: `response.SlackSetup` Changed

## v0.17.7 — 2026-12-21
### Other changes
* `Sdk.Llm.Models.List()`: `response.Data[].Metadata` Added
* `Sdk.Llm.Models.Get()`: `response.Metadata` Added
* `Sdk.Llm.Models.AddCatalogEntry()`: `request.Request.ModelCard.Metadata` Added
* `Sdk.Llm.Models.UpdateCatalogEntry()`: `request.Request.ModelCard.Metadata` Added

## v0.17.6 — 2026-12-21
No SDK method changes.

## v0.17.5 — 2026-12-20
### Other changes
* `Sdk.Tracking.Experiments.Restore()`: Added

## v0.17.4 — 2026-12-18
### Other changes
* `Sdk.Repos.Delete()`: `error.status[503]` Added
* `Sdk.Repos.Get()`: `error.status[503]` Added
* `Sdk.Repos.Update()`: `error.status[503]` Added
* `Sdk.Repos.Tags.List()`: `error.status[503]` Added
* `Sdk.Repos.Tags.Delete()`: `error.status[503]` Added

## v0.17.3 — 2026-12-18
### Other changes
* `Sdk.AgentTriggers.ListAgentTriggers()`: Added
* `Sdk.AgentTriggers.CreateAgentTrigger()`: Added
* `Sdk.AgentTriggers.GetAgentTrigger()`: Added
* `Sdk.AgentTriggers.UpdateAgentTrigger()`: Added
* `Sdk.AgentTriggers.DeleteAgentTrigger()`: Added
* `Sdk.AgentTriggers.PauseAgentTrigger()`: Added
* `Sdk.AgentTriggers.ResumeAgentTrigger()`: Added
* `Sdk.AgentTriggers.RotateAgentTriggerSecret()`: Added

## v0.17.2 — 2026-12-18
### Other changes
* `Sdk.Auth.Cluster.GetOrgDefaults()`: Added
* `Sdk.Auth.Cluster.UpdateOrgDefaults()`: Added

## v0.17.1 — 2026-12-18
No SDK method changes.

## v0.17.0 — 2026-12-18
### ⚠️ Breaking changes
* `Sdk.Auth.ApiKeys.ExchangeToken()`: `error` Changed
### Other changes
* `Sdk.Gdpr.OrgPurges.List()`: Added
* `Sdk.Gdpr.OrgPurges.Get()`: Added

## v0.16.2 — 2026-12-18
No SDK method changes.

## v0.16.1 — 2026-12-18
### Other changes
* `Sdk.Auth.Orgs.ListSsoProviders()`: Added
* `Sdk.Auth.Orgs.GetSsoProvider()`: Added
* `Sdk.Auth.Orgs.RegisterSsoProvider()`: Added
* `Sdk.Auth.Orgs.UpdateSsoProviderCredentials()`: Added
* `Sdk.Auth.Orgs.DeleteSsoProvider()`: Added
* `Sdk.Auth.Orgs.RequestSsoDomainVerification()`: Added
* `Sdk.Auth.Orgs.VerifySsoDomain()`: Added
* `Sdk.Auth.Scim.Get()`: Added
* `Sdk.Auth.Scim.Connect()`: Added
* `Sdk.Auth.Scim.UpdateMappings()`: Added
* `Sdk.Auth.Scim.Disconnect()`: Added
* `Sdk.Auth.Scim.CreateToken()`: Added
* `Sdk.Auth.Scim.RevokeToken()`: Added

## v0.16.0 — 2026-12-18
### ⚠️ Breaking changes
* `Sdk.Audit.ExportCases()`: `response.[]` Changed

## v0.15.5 — 2026-12-18
### Other changes
* `Sdk.Audit.ExportCase()`: `response` Changed

## v0.15.4 — 2026-12-17
### Other changes
* `Sdk.Agents.CreateAgent()`: `error.status[422]` Added
* `Sdk.Agents.UpdateAgent()`: `error.status[422]` Added

## v0.15.3 — 2026-12-17
### Other changes
* `Sdk.AgentConnectors.CreateSlackSetupLink()`: Added
* `Sdk.AgentConnectors.CreateAgentConnector()`: `request.Body.union(slack)` Changed
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`: `request.Body` Changed

## v0.15.2 — 2026-12-17
### Other changes
* `Sdk.Llm.Audio.Transcribe()`: `error.status[429]` Added
* `Sdk.Llm.Chat.CreateChat()`: `error.status[429]` Added
* `Sdk.Llm.Chat.Stream()`: `error.status[429]` Added
* `Sdk.Llm.Embeddings.Embed()`: `error.status[429]` Added
* `Sdk.Llm.Images.Create()`: `error.status[429]` Added
* `Sdk.Llm.Responses.Create()`: `error.status[429]` Added
* `Sdk.Llm.Responses.Compact()`: `error.status[429]` Added
* `Sdk.Llm.Speech.Transcribe()`: `error.status[429]` Added
* `Sdk.Llm.Speech.Speak()`: `error.status[429]` Added
* `Sdk.Llm.Speech.SpeakStreaming()`: `error.status[429]` Added
* `Sdk.Llm.Classify.Classify()`: `error.status[429]` Added
* `Sdk.Llm.Extract.Extract()`: `error.status[429]` Added
* `Sdk.Llm.Extract.ExtractWithSchema()`: `error.status[429]` Added
* `Sdk.Llm.VectorStores.Create()`: `error.status[409]` Added
* `Sdk.Llm.VectorStores.CreateFile()`: `error.status[409]` Added
* `Sdk.Llm.VectorStores.CreateFileBatch()`: `error.status[409]` Added

## v0.15.1 — 2026-12-17
No SDK method changes.

## v0.15.0 — 2026-12-17
### ⚠️ Breaking changes
* `Sdk.Llm.Usage.Completions()`: `response.Data[].Results[]` Changed
* `Sdk.Llm.Usage.Responses()`: `response.Data[].Results[]` Changed
### Other changes
* `Sdk.Llm.Batches.Create()`: `error.status[400]` Added
* `Sdk.Llm.Chat.CreateChat()`: `error` Changed
* `Sdk.Llm.Chat.Stream()`: `error` Changed
* `Sdk.Llm.Files.Delete()`: `error` Changed
* `Sdk.Llm.Responses.Create()`: `error` Changed
* `Sdk.Llm.Speech.Speak()`: `error.status[400]` Added
* `Sdk.Llm.Speech.SpeakStreaming()`: `error.status[400]` Added
* `Sdk.Llm.VectorStores.Update()`: `error.status[400]` Added

## v0.14.17 — 2026-12-17
No SDK method changes.

## v0.14.16 — 2026-12-16
No SDK method changes.

## v0.14.15 — 2026-12-16
### Other changes
* `Sdk.AgentConnectors.MoveAgentConversation()`: Added
* `Sdk.AgentSchedules.ListAgentSchedules()`: `response.Data[].DeliverToChannel` Added
* `Sdk.AgentSchedules.CreateAgentSchedule()`:
  * `request.Body.DeliverToChannel` Added
  * `response.DeliverToChannel` Added
* `Sdk.AgentSchedules.GetAgentSchedule()`: `response.DeliverToChannel` Added
* `Sdk.AgentSchedules.UpdateAgentSchedule()`: `response.DeliverToChannel` Added
* `Sdk.AgentSchedules.PauseAgentSchedule()`: `response.DeliverToChannel` Added
* `Sdk.AgentSchedules.ResumeAgentSchedule()`: `response.DeliverToChannel` Added

## v0.14.14 — 2026-12-16
No SDK method changes.

## v0.14.13 — 2026-12-16
No SDK method changes.

## v0.14.12 — 2026-12-16
### Other changes
* `Sdk.Sandbox.ListBrowserFiles()`: Added
* `Sdk.Sandbox.DownloadBrowserFile()`: Added
* `Sdk.Sandbox.UploadBrowserFile()`: Added
* `Sdk.Sandbox.DeleteBrowserFile()`: Added

## v0.14.11 — 2026-12-16
No SDK method changes.

## v0.14.10 — 2026-12-16
No SDK method changes.

## v0.14.9 — 2026-12-15
### Other changes
* `Sdk.Auth.Apps.List()`: `response.Apps[].Description` Added
* `Sdk.Auth.Apps.Create()`:
  * `request.Body.Description` Added
  * `response.App.Description` Added
* `Sdk.Auth.Apps.Get()`: `response.App.Description` Added
* `Sdk.Auth.Apps.Update()`:
  * `request.Body.Description` Added
  * `response.App.Description` Added
* `Sdk.Auth.Apps.Submit()`: `response.App.Description` Added
* `Sdk.Auth.Apps.Catalog()`: `response.Apps[].Description` Added
* `Sdk.Auth.Apps.ListSubscriptions()`: `response.Apps[].Description` Added
* `Sdk.Auth.Apps.Subscribe()`: `response.App.Description` Added
* `Sdk.Auth.Cluster.ListApps()`: `response.Apps[].Description` Added
* `Sdk.Auth.Cluster.GetApp()`: `response.App.Description` Added
* `Sdk.Auth.Cluster.ApproveApp()`: `response.App.Description` Added
* `Sdk.Auth.Cluster.RejectApp()`: `response.App.Description` Added
* `Sdk.Auth.Cluster.SuspendApp()`: `response.App.Description` Added
* `Sdk.Auth.Cluster.UnsuspendApp()`: `response.App.Description` Added

## v0.14.8 — 2026-12-15
No SDK method changes.

## v0.14.7 — 2026-12-15
No SDK method changes.

## v0.14.6 — 2026-12-15
No SDK method changes.

## v0.14.5 — 2026-12-15
No SDK method changes.

## v0.14.4 — 2026-12-15
### Other changes
* `Sdk.Auth.Apps.Catalog()`: Added
* `Sdk.Auth.Apps.ListSubscriptions()`: Added
* `Sdk.Auth.Apps.Subscribe()`: Added
* `Sdk.Auth.Apps.Unsubscribe()`: Added

## v0.14.3 — 2026-12-15
No SDK method changes.

## v0.14.2 — 2026-12-15
No SDK method changes.

## v0.14.1 — 2026-12-14
No SDK method changes.

## v0.14.0 — 2026-12-14
### ⚠️ Breaking changes
* `Sdk.AgentConnectors.ListAgentConnectors()`: `request` Changed
### Other changes
* `Sdk.AgentConnectors.ListAgentConnectors()`: `response` Changed
* `Sdk.AgentConnectors.CreateAgentConnector()`:
  * `request` Changed
  * `response.Usage` Added
* `Sdk.AgentConnectors.GetAgentConnector()`: `response.Usage` Added
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`:
  * `request.Body.BotSetup.SignupsClosed` Added
  * `response.Usage` Added
* `Sdk.AgentConnectors.DeleteAgentConnector()`: `error.status[409]` Added
* `Sdk.AgentConnectors.ActivateAgentConnector()`:
  * `request.RequiredScopes` Added
  * `response.Usage` Added

## v0.13.7 — 2026-12-14
### Other changes
* `Sdk.Llm.Conversations.GetPermission()`: `response` Changed
* `Sdk.Llm.Files.GetPermission()`: `response` Changed
* `Sdk.Llm.Responses.GetPermission()`: `response` Changed
* `Sdk.Llm.Skills.GetPermission()`: `response` Changed
* `Sdk.Llm.VectorStores.GetPermission()`: `response` Changed

## v0.13.6 — 2026-12-14
No SDK method changes.

## v0.13.5 — 2026-12-14
No SDK method changes.

## v0.13.4 — 2026-12-14
### Other changes
* `Sdk.Auth.Apps.List()`: Added
* `Sdk.Auth.Apps.Create()`: Added
* `Sdk.Auth.Apps.Get()`: Added
* `Sdk.Auth.Apps.Update()`: Added
* `Sdk.Auth.Apps.Delete()`: Added
* `Sdk.Auth.Apps.Submit()`: Added
* `Sdk.Auth.Apps.RotateSecret()`: Added
* `Sdk.Auth.Cluster.ListApps()`: Added
* `Sdk.Auth.Cluster.GetApp()`: Added
* `Sdk.Auth.Cluster.ApproveApp()`: Added
* `Sdk.Auth.Cluster.RejectApp()`: Added
* `Sdk.Auth.Cluster.SuspendApp()`: Added
* `Sdk.Auth.Cluster.UnsuspendApp()`: Added
* `Sdk.Auth.Cluster.DeleteApp()`: Added

## v0.13.3 — 2026-12-12
No SDK method changes.

## v0.13.2 — 2026-12-11
No SDK method changes.

## v0.13.1 — 2026-12-10
### Other changes
* `Sdk.AgentConnectors.CreateAgentConnector()`: `request.Body.union(telegram)` Changed
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`: `request.Body` Changed

## v0.13.0 — 2026-12-10
### ⚠️ Breaking changes
* `Sdk.Llm.Audio.Transcribe()`: `request.XAppId` Removed
* `Sdk.Llm.Batches.Create()`: `request.XAppId` Removed
* `Sdk.Llm.Batches.List()`: `request.XAppId` Removed
* `Sdk.Llm.Batches.Get()`: `request.XAppId` Removed
* `Sdk.Llm.Batches.Cancel()`: `request.XAppId` Removed
* `Sdk.Llm.Chat.CreateChat()`: `request.XAppId` Removed
* `Sdk.Llm.Chat.Stream()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.Create()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.List()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Conversations.Get()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.Update()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.ListItems()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Conversations.CreateItems()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.DeleteItems()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.GetItem()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.DeleteItem()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.ListPermissions()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.CreatePermission()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.GetPermission()`: `request.XAppId` Removed
* `Sdk.Llm.Conversations.DeletePermission()`: `request.XAppId` Removed
* `Sdk.Llm.Embeddings.ListModels()`: `request.XAppId` Removed
* `Sdk.Llm.Embeddings.Embed()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CreateErrorAnalysis()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListErrorAnalyses()`: `request` Changed
* `Sdk.Llm.Evals.GetErrorAnalysis()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.DeleteErrorAnalysis()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListErrorAnalyzers()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListQualityMonitorEvaluators()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListAllQualityDriftAlerts()`: `request` Changed
* `Sdk.Llm.Evals.ListQualityMonitors()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.CreateQualityMonitor()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.GetQualityMonitor()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.UpdateQualityMonitor()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.DeleteQualityMonitor()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.EvaluateQualityMonitor()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.RecalibrateQualityMonitor()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListQualityMonitorSamples()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.ListQualityMonitorAlerts()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.UpdateQualityDriftAlert()`: `request` Changed
* `Sdk.Llm.Evals.ListBuiltinEvaluators()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.GetRedTeamCatalog()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CreateRedTeamSuite()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CreateSuite()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListSuites()`: `request` Changed
* `Sdk.Llm.Evals.GetSuite()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.UpdateSuite()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.DeleteSuite()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListSuiteVersions()`: `request` Changed
* `Sdk.Llm.Evals.GetSuiteVersion()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListSuiteShares()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CreateSuiteShare()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.DeleteSuiteShare()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListSuiteLeaderboardRuns()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.GetSuiteLeaderboard()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.MeasureSuiteTokens()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CreateRun()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListRuns()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.GetRun()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.DeleteRun()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CancelRun()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.RerunFailedSamples()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.RetryFailedRun()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.GetRunOverview()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListSamples()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.GetSampleAudio()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.GetSampleTrajectory()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.UploadSampleTrajectory()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.GetArtifacts()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ImportAgentRun()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.AppendAgentTrials()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ImportHistoricalResults()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.CreateSchedule()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListSchedules()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Evals.GetSchedule()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.UpdateSchedule()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.DeleteSchedule()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.TriggerSchedule()`: `request.XAppId` Removed
* `Sdk.Llm.Evals.ListScheduleRuns()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Feedback.CreateCompletionFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.ListCompletionFeedback()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Feedback.GetCompletionFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.UpdateCompletionFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.BatchGetCompletionFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.CreateResponseFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.ListResponseFeedback()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Feedback.GetResponseFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.UpdateResponseFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.BatchGetResponseFeedback()`: `request.XAppId` Removed
* `Sdk.Llm.Feedback.ExportCompletionFeedback()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Feedback.ExportResponseFeedback()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Feedback.GetResponseFeedbackStats()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Feedback.GetCompletionFeedbackStats()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Files.Upload()`: `request.XAppId` Removed
* `Sdk.Llm.Files.List()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Files.Get()`: `request.XAppId` Removed
* `Sdk.Llm.Files.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.Files.Content()`: `request.XAppId` Removed
* `Sdk.Llm.Files.ListPermissions()`: `request.XAppId` Removed
* `Sdk.Llm.Files.CreatePermission()`: `request.XAppId` Removed
* `Sdk.Llm.Files.GetPermission()`: `request.XAppId` Removed
* `Sdk.Llm.Files.DeletePermission()`: `request.XAppId` Removed
* `Sdk.Llm.HttpRequests.Send()`: `request.XAppId` Removed
* `Sdk.Llm.Images.Create()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.ListProjects()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Labelling.GetProject()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.AssignItems()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.GetQueue()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.GetReviewNext()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.CreateExport()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.ListExports()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Labelling.ListExportItems()`: `request` Changed
* `Sdk.Llm.Labelling.GetExportSchemas()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.PublishExport()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.SaveLabel()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.SkipSlot()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.ExcludeItem()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.RestoreItem()`: `request.XAppId` Removed
* `Sdk.Llm.Labelling.ReviewItem()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.CreateServer()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.ListServers()`: `request` Changed
* `Sdk.Llm.McpVault.GetServer()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.UpdateServer()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.DeleteServer()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.CreateCredential()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.ListCredentials()`: `request.Request.XAppId` Removed
* `Sdk.Llm.McpVault.DeleteCredential()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.TestServer()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.AuthorizeServerOAuth()`: `request.XAppId` Removed
* `Sdk.Llm.McpVault.CompleteOAuth()`: `request.XAppId` Removed
* `Sdk.Llm.MemoryStores.Create()`: `request.XAppId` Removed
* `Sdk.Llm.MemoryStores.List()`: `request` Changed
* `Sdk.Llm.MemoryStores.Get()`: `request.XAppId` Removed
* `Sdk.Llm.MemoryStores.Update()`: `request.XAppId` Removed
* `Sdk.Llm.MemoryStores.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.MemoryStores.CreateEntry()`: `request.XAppId` Removed
* `Sdk.Llm.MemoryStores.ListEntries()`: `request.Request.XAppId` Removed
* `Sdk.Llm.MemoryStores.GetEntry()`: `request.XAppId` Removed
* `Sdk.Llm.MemoryStores.UpdateEntry()`: `request` Changed
* `Sdk.Llm.MemoryStores.DeleteEntry()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Models.List()`: `request.XAppId` Removed
* `Sdk.Llm.Models.Get()`: `request.XAppId` Removed
* `Sdk.Llm.Models.GetQuota()`: `request` Changed
* `Sdk.Llm.Models.ListEffectivePrices()`: `request.XAppId` Removed
* `Sdk.Llm.Prompts.Create()`: `request.XAppId` Removed
* `Sdk.Llm.Prompts.List()`: `request` Changed
* `Sdk.Llm.Prompts.Get()`: `request` Changed
* `Sdk.Llm.Prompts.Update()`: `request.XAppId` Removed
* `Sdk.Llm.Prompts.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.Prompts.CreateVersion()`: `request.XAppId` Removed
* `Sdk.Llm.Prompts.ListVersions()`: `request` Changed
* `Sdk.Llm.Prompts.GetVersion()`: `request.XAppId` Removed
* `Sdk.Llm.Prompts.Rollback()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.Create()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.List()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Responses.Get()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Responses.Update()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.Cancel()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.Wake()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.ListInputItems()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Responses.Compact()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.ListPermissions()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.CreatePermission()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.GetPermission()`: `request.XAppId` Removed
* `Sdk.Llm.Responses.DeletePermission()`: `request.XAppId` Removed
* `Sdk.Llm.Secrets.Create()`: `request.XAppId` Removed
* `Sdk.Llm.Secrets.List()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Secrets.Get()`: `request.XAppId` Removed
* `Sdk.Llm.Secrets.Update()`: `request.XAppId` Removed
* `Sdk.Llm.Secrets.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.Transcribe()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Speech.Speak()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.SpeakStreaming()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.LivekitToken()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.ListTtsHistory()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Speech.GetTtsHistory()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.DeleteTtsHistory()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.GetTtsHistoryContent()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.ListTranscriptionHistory()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Speech.GetTranscriptionHistory()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.DeleteTranscriptionHistory()`: `request.XAppId` Removed
* `Sdk.Llm.Speech.GetTranscriptionHistoryContent()`: `request.XAppId` Removed
* `Sdk.Llm.Usage.Completions()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Responses()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Conversations()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Embeddings()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Rerank()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Decisions()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Extract()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Classify()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.VectorStores()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Files()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Usage.Costs()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Classify.Classify()`: `request.XAppId` Removed
* `Sdk.Llm.Extract.Extract()`: `request.XAppId` Removed
* `Sdk.Llm.Extract.CreateSchema()`: `request.XAppId` Removed
* `Sdk.Llm.Extract.GetSchema()`: `request.XAppId` Removed
* `Sdk.Llm.Extract.UpdateSchema()`: `request.XAppId` Removed
* `Sdk.Llm.Extract.DeleteSchema()`: `request.XAppId` Removed
* `Sdk.Llm.Extract.ExtractWithSchema()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.Create()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.List()`: `request` Changed
* `Sdk.Llm.Skills.Get()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.Update()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.Content()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.CreateVersion()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.ListVersions()`: `request.Request.XAppId` Removed
* `Sdk.Llm.Skills.GetVersion()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.DeleteVersion()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.VersionContent()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.ListPreconfigured()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.ListPermissions()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.CreatePermission()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.GetPermission()`: `request.XAppId` Removed
* `Sdk.Llm.Skills.DeletePermission()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Create()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.List()`: `request.Request.XAppId` Removed
* `Sdk.Llm.VectorStores.Get()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Update()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Search()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.CreateFile()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.ListFiles()`: `request.Request.XAppId` Removed
* `Sdk.Llm.VectorStores.GetFile()`: `request` Changed
* `Sdk.Llm.VectorStores.UpdateFile()`: `request` Changed
* `Sdk.Llm.VectorStores.DeleteFile()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.GetFileContent()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.CreateFileBatch()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.GetFileBatch()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.CancelFileBatch()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.ListFilesInBatch()`: `request.Request.XAppId` Removed
* `Sdk.Llm.VectorStores.ListPermissions()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.CreatePermission()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.GetPermission()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.DeletePermission()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Create()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.List()`: `request.Request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Get()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Update()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Delete()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Sync()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Link()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Unlink()`: `request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.ListRuns()`: `request.Request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.GetRun()`: `request.Request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.ListObjects()`: `request.Request.XAppId` Removed
* `Sdk.Llm.VectorStores.Connectors.Browse()`: `request.Request.XAppId` Removed
* `Sdk.Guardrails.GetGuardrails()`: `request.XAppId` Removed
* `Sdk.Guardrails.UpdateGuardrails()`: `request.XAppId` Removed
* `Sdk.Guardrails.DeleteGuardrails()`: `request.XAppId` Removed
* `Sdk.Guardrails.ListGuardrailsPolicies()`: `request.XAppId` Removed
* `Sdk.Guardrails.TestGuardrails()`: `request.XAppId` Removed
* `Sdk.Guardrails.GetGuardrailsResourcePolicy()`: `request.XAppId` Removed
* `Sdk.ToolPolicy.ListToolApprovals()`: `request.Request.XAppId` Removed
* `Sdk.ToolPolicy.CountToolApprovals()`: `request.XAppId` Removed
* `Sdk.ToolPolicy.GetToolApproval()`: `request.XAppId` Removed
* `Sdk.ToolPolicy.DecideToolApproval()`: `request.XAppId` Removed
* `Sdk.ToolPolicy.GetToolPolicy()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.AddMember()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.ListMembers()`: `request` Changed
* `Sdk.Auth.Orgs.ListInvitationHistory()`: `request.Request.XAppId` Removed
* `Sdk.Auth.Orgs.InviteMember()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.UpdateMember()`: `request` Changed
* `Sdk.Auth.Orgs.RemoveMember()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.ListRoles()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.CreateRole()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.UpdateRole()`: `request` Changed
* `Sdk.Auth.Orgs.DeleteRole()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.SetMemberRoles()`: `request` Changed
* `Sdk.Auth.Orgs.GetMe()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.GetSsoPolicy()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.UpdateSsoPolicy()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.GetById()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.Update()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.GetQuota()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.UpdateQuota()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.GetRateLimit()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.UpdateRateLimit()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.GetInboundRules()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.UpdateInboundRules()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.GetServicedBy()`: `request.XAppId` Removed
* `Sdk.Auth.Orgs.UpdateServicedBy()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.GetNetworkPolicyAccess()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.Create()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.List()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.Get()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.Update()`: `request` Changed
* `Sdk.Auth.Teams.Delete()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.AddMember()`: `request` Changed
* `Sdk.Auth.Teams.ListMembers()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.UpdateMember()`: `request.Request.XAppId` Removed
* `Sdk.Auth.Teams.RemoveMember()`: `request` Changed
* `Sdk.Auth.Teams.AttachGroup()`: `request` Changed
* `Sdk.Auth.Teams.ListGroups()`: `request.XAppId` Removed
* `Sdk.Auth.Teams.DetachGroup()`: `request` Changed
* `Sdk.Auth.ApiKeys.Create()`: `request.XAppId` Removed
* `Sdk.Auth.ApiKeys.List()`: `request.XAppId` Removed
* `Sdk.Auth.ApiKeys.Update()`: `request.XAppId` Removed
* `Sdk.Auth.ApiKeys.Regenerate()`: `request.XAppId` Removed
* `Sdk.Auth.ApiKeys.Delete()`: `request.XAppId` Removed
* `Sdk.Auth.ApiKeys.ExchangeToken()`: `request.XAppId` Removed
* `Sdk.Auth.Groups.Create()`: `request.XAppId` Removed
* `Sdk.Auth.Groups.List()`: `request.XAppId` Removed
* `Sdk.Auth.Groups.Get()`: `request.XAppId` Removed
* `Sdk.Auth.Groups.Update()`: `request` Changed
* `Sdk.Auth.Groups.Delete()`: `request.XAppId` Removed
* `Sdk.Auth.Groups.AddUser()`: `request` Changed
* `Sdk.Auth.Groups.ListUsers()`: `request.XAppId` Removed
* `Sdk.Auth.Groups.RemoveUser()`: `request` Changed
* `Sdk.Auth.ServiceAccounts.Create()`: `request.XAppId` Removed
* `Sdk.Auth.ServiceAccounts.List()`: `request.XAppId` Removed
* `Sdk.Auth.ServiceAccounts.Update()`: `request` Changed
* `Sdk.Auth.ServiceAccounts.Get()`: `request.XAppId` Removed
* `Sdk.Auth.ServiceAccounts.Delete()`: `request.XAppId` Removed
* `Sdk.Auth.ServiceAccounts.ListApiKeys()`: `request.XAppId` Removed
* `Sdk.Auth.ServiceAccounts.UpdateApiKey()`: `request.Request.XAppId` Removed
* `Sdk.Auth.ServiceAccounts.DeleteApiKey()`: `request` Changed
* `Sdk.Auth.ServiceAccounts.RegenerateApiKey()`: `request` Changed
* `Sdk.Auth.Cluster.CreateInvite()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.ListInvites()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.UpdateInvite()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.RevokeInvite()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.CreateOrg()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.ListOrgs()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.GetOrg()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.DeleteOrg()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.AddOrgMember()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.InviteOrgMembers()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.SuspendOrg()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.UnsuspendOrg()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.RequestOwnerKeyRecovery()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.ListOwnerKeyRecoveries()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.GetOwnerKeyRecovery()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.ApproveOwnerKeyRecovery()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.RejectOwnerKeyRecovery()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.InviteInfo()`: `request.XAppId` Removed
* `Sdk.Auth.Cluster.AcceptInvite()`: `request.XAppId` Removed
* `Sdk.Auth.Oauth.GetClientConfiguration()`: `request.XAppId` Removed
* `Sdk.Auth.Oauth.GetContext()`: `request.XAppId` Removed
* `Sdk.Auth.ApiKey.GetJwtFromKey()`: `request.XAppId` Removed
* `Sdk.Session.GetPendingInvitation()`: `request.XAppId` Removed
* `Sdk.Session.ExchangeSessionToken()`: `request.XAppId` Removed
* `Sdk.Sandbox.Create()`: `request.XAppId` Removed
* `Sdk.Sandbox.List()`: `request.XAppId` Removed
* `Sdk.Sandbox.Get()`: `request.XAppId` Removed
* `Sdk.Sandbox.GetBrowserUrl()`: `request.XAppId` Removed
* `Sdk.Sandbox.GetUrl()`: `request` Changed
* `Sdk.Sandbox.ProxyBrowserPortRequest()`: `request.Request.XAppId` Removed
* `Sdk.Sandbox.RunCommand()`: `request.XAppId` Removed
* `Sdk.Sandbox.RunCode()`: `request.XAppId` Removed
* `Sdk.Sandbox.Terminate()`: `request.XAppId` Removed
* `Sdk.Sandbox.GetWorkspace()`: `request.XAppId` Removed
* `Sdk.Sandbox.DownloadFile()`: `request` Changed
* `Sdk.Sandbox.UploadFile()`: `request.Request.XAppId` Removed
* `Sdk.Sandbox.DownloadArchive()`: `request` Changed
* `Sdk.Sandbox.UploadArchive()`: `request` Changed
* `Sdk.Sandbox.Github.CreateAuthorizationIntent()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.Connect()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.GetConnection()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.Disconnect()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.ListRepositories()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.RefreshRepositories()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.ResolveReference()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.CloneRepository()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.ListSessionRepositories()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.AddSessionRepository()`: `request` Changed
* `Sdk.Sandbox.Github.DismissSessionRepository()`: `request` Changed
* `Sdk.Sandbox.Github.Push()`: `request.XAppId` Removed
* `Sdk.Sandbox.Github.CreateOrUpdatePullRequest()`: `request.XAppId` Removed
* `Sdk.Sandbox.NetworkPolicies.Effective()`: `request.XAppId` Removed
* `Sdk.Sandbox.NetworkPolicies.Get()`: `request` Changed
* `Sdk.Sandbox.ResourcePolicies.Get()`: `request` Changed
* `Sdk.Sandbox.ResourcePolicies.Set()`: `request.Request.XAppId` Removed
* `Sdk.Sandbox.Environments.List()`: `request.XAppId` Removed
* `Sdk.Sandbox.Environments.Create()`: `request.XAppId` Removed
* `Sdk.Sandbox.Environments.Get()`: `request.XAppId` Removed
* `Sdk.Sandbox.Environments.Update()`: `request.XAppId` Removed
* `Sdk.Sandbox.Environments.Delete()`: `request.XAppId` Removed
* `Sdk.Sandbox.Environments.RunSetup()`: `request.XAppId` Removed
* `Sdk.Sandbox.Connectors.List()`: `request.XAppId` Removed
* `Sdk.Sandbox.Connectors.CreateAuthorizationIntent()`: `request.XAppId` Removed
* `Sdk.Sandbox.Connectors.Connect()`: `request.XAppId` Removed
* `Sdk.Sandbox.Connectors.SetApiKey()`: `request.XAppId` Removed
* `Sdk.Sandbox.Connectors.Disconnect()`: `request.XAppId` Removed
* `Sdk.Sandbox.Connectors.ListTools()`: `request.XAppId` Removed
* `Sdk.Sandbox.Connectors.SetTools()`: `request.XAppId` Removed
* `Sdk.Usage.Sandbox()`: `request.Request.XAppId` Removed
* `Sdk.Usage.Costs()`: `request.Request.XAppId` Removed
* `Sdk.Agents.ListFunctionTools()`: `request` Changed
* `Sdk.Agents.CreateFunctionTool()`: `request.XAppId` Removed
* `Sdk.Agents.GetFunctionTool()`: `request.XAppId` Removed
* `Sdk.Agents.UpdateFunctionTool()`: `request.XAppId` Removed
* `Sdk.Agents.DeleteFunctionTool()`: `request.XAppId` Removed
* `Sdk.Agents.ListOpenApiToolSets()`: `request` Changed
* `Sdk.Agents.ImportOpenApiToolSet()`: `request.XAppId` Removed
* `Sdk.Agents.GetOpenApiToolSet()`: `request.XAppId` Removed
* `Sdk.Agents.ReimportOpenApiToolSet()`: `request.XAppId` Removed
* `Sdk.Agents.DeleteOpenApiToolSet()`: `request.XAppId` Removed
* `Sdk.Agents.ListAgents()`: `request.Request.XAppId` Removed
* `Sdk.Agents.CreateAgent()`: `request.XAppId` Removed
* `Sdk.Agents.GetAgent()`: `request.XAppId` Removed
* `Sdk.Agents.UpdateAgent()`: `request.XAppId` Removed
* `Sdk.Agents.DeleteAgent()`: `request.XAppId` Removed
* `Sdk.Agents.RestoreAgent()`: `request.XAppId` Removed
* `Sdk.Agents.ListAgentSecrets()`: `request.XAppId` Removed
* `Sdk.Agents.CreateAgentSecret()`: `request.XAppId` Removed
* `Sdk.Agents.GetAgentSecret()`: `request.XAppId` Removed
* `Sdk.Agents.UpdateAgentSecret()`: `request.XAppId` Removed
* `Sdk.Agents.DeleteAgentSecret()`: `request.XAppId` Removed
* `Sdk.AgentConnectors.ListAgentConnectors()`: `request` Changed
* `Sdk.AgentConnectors.CreateAgentConnector()`: `request.XAppId` Removed
* `Sdk.AgentConnectors.SetupWhatsAppAppWebhook()`: `request.XAppId` Removed
* `Sdk.AgentConnectors.SendAgentMessage()`: `request.XAppId` Removed
* `Sdk.AgentConnectors.ReactToAgentChatMessage()`: `request.XAppId` Removed
* `Sdk.AgentConnectors.GetAgentConnector()`: `request.XAppId` Removed
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`: `request` Changed
* `Sdk.AgentConnectors.DeleteAgentConnector()`: `request.XAppId` Removed
* `Sdk.AgentConnectors.ActivateAgentConnector()`: `request.XAppId` Removed
* `Sdk.AgentVersions.ListAgentVersions()`: `request.Request.XAppId` Removed
* `Sdk.AgentVersions.GetAgentVersion()`: `request.XAppId` Removed
* `Sdk.AgentVersions.RollbackAgentVersion()`: `request.XAppId` Removed
* `Sdk.AgentSchedules.ListAgentSchedules()`: `request.Request.XAppId` Removed
* `Sdk.AgentSchedules.CreateAgentSchedule()`: `request.XAppId` Removed
* `Sdk.AgentSchedules.GetAgentSchedule()`: `request.XAppId` Removed
* `Sdk.AgentSchedules.UpdateAgentSchedule()`: `request` Changed
* `Sdk.AgentSchedules.DeleteAgentSchedule()`: `request.XAppId` Removed
* `Sdk.AgentSchedules.PauseAgentSchedule()`: `request.XAppId` Removed
* `Sdk.AgentSchedules.ResumeAgentSchedule()`: `request.XAppId` Removed
* `Sdk.AgentRuns.ListAgentRuns()`: `request.Request.XAppId` Removed
* `Sdk.AgentRuns.CreateAgentRun()`: `request.XAppId` Removed
* `Sdk.AgentRuns.CreateAgentHelperRun()`: `request.XAppId` Removed
* `Sdk.AgentRuns.StreamAgentRunEvents()`: `request.XAppId` Removed
* `Sdk.AgentRuns.CancelAgentRun()`: `request.XAppId` Removed
* `Sdk.AgentRuns.WakeAgentRun()`: `request` Changed
* `Sdk.AgentRuns.DecideAgentRunMcpApproval()`: `request` Changed
* `Sdk.AgentRuns.ResumeAgentRunToolApproval()`: `request.XAppId` Removed
* `Sdk.AgentRuns.GetAgentRun()`: `request.XAppId` Removed
* `Sdk.ComputeCatalog.ListAccelerators()`: `request` Changed
* `Sdk.ComputeCatalog.GetAccelerator()`: `request.XAppId` Removed
* `Sdk.ComputeCatalog.ListComputeOffers()`: `request.Request.XAppId` Removed
* `Sdk.ComputeCatalog.ListComputeProviders()`: `request.XAppId` Removed
* `Sdk.ComputeCatalog.CreateComputeQuote()`: `request.XAppId` Removed
* `Sdk.ComputeJobs.ListJobs()`: `request` Changed
* `Sdk.ComputeJobs.CreateJob()`: `request.XAppId` Removed
* `Sdk.ComputeJobs.GetJob()`: `request.XAppId` Removed
* `Sdk.ComputeJobs.ListJobEvents()`: `request.Request.XAppId` Removed
* `Sdk.ComputeJobs.ListJobInstances()`: `request.Request.XAppId` Removed
* `Sdk.ComputeJobs.ListJobLogs()`: `request.Request.XAppId` Removed
* `Sdk.ComputeJobs.TerminateJob()`: `request.XAppId` Removed
* `Sdk.ComputePricing.GetPricing()`: `request.XAppId` Removed
* `Sdk.ComputePricing.PutPricing()`: `request` Changed
* `Sdk.ComputeSecrets.ListComputeSecrets()`: `request.XAppId` Removed
* `Sdk.ComputeSecrets.CreateComputeSecret()`: `request.XAppId` Removed
* `Sdk.ComputeSecrets.DeleteComputeSecret()`: `request.XAppId` Removed
* `Sdk.ComputeSecrets.GetComputeSecret()`: `request.XAppId` Removed
* `Sdk.ComputeSecrets.RotateComputeSecret()`: `request.XAppId` Removed
* `Sdk.ComputeServices.ListServices()`: `request` Changed
* `Sdk.ComputeServices.CreateService()`: `request.XAppId` Removed
* `Sdk.ComputeServices.GetService()`: `request.XAppId` Removed
* `Sdk.ComputeServices.ListServiceEvents()`: `request.Request.XAppId` Removed
* `Sdk.ComputeServices.ListServiceInstances()`: `request.Request.XAppId` Removed
* `Sdk.ComputeServices.ListServiceLogs()`: `request.Request.XAppId` Removed
* `Sdk.ComputeServices.UpdateServiceScaling()`: `request.Request.XAppId` Removed
* `Sdk.ComputeServices.TerminateService()`: `request.XAppId` Removed
* `Sdk.ComputeTenants.ListComputeTenants()`: `request` Changed
* `Sdk.ComputeTenants.GetComputeTenant()`: `request.XAppId` Removed
* `Sdk.ComputeTenants.PutComputeTenant()`: `request.XAppId` Removed
* `Sdk.ComputeUsage.GetComputeUsage()`: `request.Request.XAppId` Removed
* `Sdk.ComputeVolumes.ListStandaloneVolumes()`: `request` Changed
* `Sdk.ComputeVolumes.CreateStandaloneVolume()`: `request.XAppId` Removed
* `Sdk.ComputeVolumes.DeleteStandaloneVolume()`: `request.XAppId` Removed
* `Sdk.ComputeVolumes.GetStandaloneVolume()`: `request.XAppId` Removed
* `Sdk.ComputeVolumes.ListStandaloneVolumeAttachments()`: `request.Request.XAppId` Removed
* `Sdk.Repos.List()`: `request.XAppId` Removed
* `Sdk.Repos.Create()`: `request.XAppId` Removed
* `Sdk.Repos.Delete()`: `request.XAppId` Removed
* `Sdk.Repos.Get()`: `request.XAppId` Removed
* `Sdk.Repos.Update()`: `request` Changed
* `Sdk.Repos.Tags.List()`: `request.XAppId` Removed
* `Sdk.Repos.Tags.Delete()`: `request` Changed
* `Sdk.Tracking.Experiments.Create()`: `request.XAppId` Removed
* `Sdk.Tracking.Experiments.Search()`: `request.XAppId` Removed
* `Sdk.Tracking.Experiments.Get()`: `request.XAppId` Removed
* `Sdk.Tracking.Experiments.GetByName()`: `request.XAppId` Removed
* `Sdk.Tracking.Experiments.Delete()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.Create()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.Get()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.Search()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.Update()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.Delete()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.Restore()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.LogMetric()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.LogParameter()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.SetTag()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.DeleteTag()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.LogBatch()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.LogInputs()`: `request.XAppId` Removed
* `Sdk.Tracking.Runs.GetMetricHistory()`: `request.Request.XAppId` Removed
* `Sdk.Analytics.Capture()`: `request.XAppId` Removed
* `Sdk.Datasets.ListGenerators()`: `request.XAppId` Removed
* `Sdk.Datasets.GetGenerator()`: `request.XAppId` Removed
* `Sdk.Datasets.QuoteGenerator()`: `request.XAppId` Removed
* `Sdk.Datasets.ListGenerations()`: `request.Request.XAppId` Removed
* `Sdk.Datasets.CreateGeneration()`: `request.XAppId` Removed
* `Sdk.Datasets.GetGeneration()`: `request.XAppId` Removed
* `Sdk.Datasets.GetGenerationLogs()`: `request.Request.XAppId` Removed
* `Sdk.Datasets.GetGenerationEvents()`: `request.XAppId` Removed
* `Sdk.Datasets.CancelGeneration()`: `request.XAppId` Removed
* `Sdk.Datasets.ListFormats()`: `request.XAppId` Removed
* `Sdk.Datasets.GetFormat()`: `request.XAppId` Removed
* `Sdk.Flags.List()`: `request.XAppId` Removed
* `Sdk.Flags.Create()`: `request.XAppId` Removed
* `Sdk.Flags.Delete()`: `request.XAppId` Removed
* `Sdk.Flags.Get()`: `request.XAppId` Removed
* `Sdk.Flags.Update()`: `request.XAppId` Removed
* `Sdk.Flags.Archive()`: `request.XAppId` Removed
* `Sdk.Flags.SetEnvironmentState()`: `request.Request.XAppId` Removed
* `Sdk.Flags.Unarchive()`: `request.XAppId` Removed
* `Sdk.Flags.Projects.List()`: `request.XAppId` Removed
* `Sdk.Flags.Projects.Create()`: `request.XAppId` Removed
* `Sdk.Flags.Projects.Delete()`: `request.XAppId` Removed
* `Sdk.Flags.Projects.Get()`: `request.XAppId` Removed
* `Sdk.Flags.Projects.Update()`: `request.XAppId` Removed
* `Sdk.Flags.Audit.List()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.List()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.Create()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.Delete()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.Update()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.Evaluate()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.EvaluateWithTraits()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.RevokeEvaluationKey()`: `request.XAppId` Removed
* `Sdk.Flags.Environments.GenerateEvaluationKey()`: `request.XAppId` Removed
* `Sdk.Status.Get()`: `request.XAppId` Removed
* `Sdk.Status.Incidents.List()`: `request.Request.XAppId` Removed
* `Sdk.Status.Incidents.Get()`: `request.XAppId` Removed
* `Sdk.Support.Cases.List()`: `request` Changed
* `Sdk.Support.Cases.Create()`: `request.XAppId` Removed
* `Sdk.Support.Cases.Get()`: `request.XAppId` Removed
* `Sdk.Support.Cases.Comment()`: `request.XAppId` Removed
* `Sdk.Support.Cases.Resolve()`: `request.XAppId` Removed
* `Sdk.Audit.ExportCases()`: `request.Request.XAppId` Removed
* `Sdk.Audit.ExportCase()`: `request` Changed
* `Sdk.Audit.VerifyCaseLedger()`: `request.XAppId` Removed
* `Sdk.Audit.ExportRequests()`: `request.Request.XAppId` Removed
* `Sdk.Audit.ExportFindings()`: `request.Request.XAppId` Removed
* `Sdk.Audit.ExportFinding()`: `request.XAppId` Removed
* `Sdk.Audit.GetExport()`: `request.XAppId` Removed
* `Sdk.Audit.DownloadExport()`: `request.XAppId` Removed
* `Sdk.Audit.Metrics.Inference()`: `request` Changed
* `Sdk.Gdpr.OrgExports.List()`: `request.XAppId` Removed
* `Sdk.Gdpr.OrgExports.Create()`: `request.XAppId` Removed
* `Sdk.Gdpr.OrgExports.Get()`: `request` Changed
* `Sdk.Gdpr.OrgExports.Download()`: `request` Changed
* `Sdk.Gdpr.PrivacyRequests.List()`: `request.XAppId` Removed
* `Sdk.Gdpr.PrivacyRequests.Create()`: `request.XAppId` Removed
* `Sdk.Gdpr.PrivacyRequests.Get()`: `request.XAppId` Removed

## v0.12.0 — 2026-12-10
### ⚠️ Breaking changes
* `Sdk.Llm.Labelling.ListExportItems()`: `request` Changed
* `Sdk.Gdpr.OrgExports.Download()`: `request` Changed
* `Sdk.Gdpr.OrgExports.Get()`: `request` Changed
* `Sdk.Audit.Metrics.Inference()`: `request` Changed
* `Sdk.Audit.ExportCase()`: `request` Changed
* `Sdk.Support.Cases.List()`: `request` Changed
* `Sdk.Repos.Tags.Delete()`: `request` Changed
* `Sdk.Repos.Update()`: `request` Changed
* `Sdk.ComputeVolumes.ListStandaloneVolumes()`: `request` Changed
* `Sdk.ComputeTenants.ListComputeTenants()`: `request` Changed
* `Sdk.ComputeServices.ListServices()`: `request` Changed
* `Sdk.ComputePricing.PutPricing()`: `request` Changed
* `Sdk.ComputeJobs.ListJobs()`: `request` Changed
* `Sdk.ComputeCatalog.ListAccelerators()`: `request` Changed
* `Sdk.AgentRuns.DecideAgentRunMcpApproval()`: `request` Changed
* `Sdk.AgentRuns.WakeAgentRun()`: `request` Changed
* `Sdk.AgentSchedules.UpdateAgentSchedule()`: `request` Changed
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`: `request` Changed
* `Sdk.AgentConnectors.ListAgentConnectors()`: `request` Changed
* `Sdk.Agents.ListOpenApiToolSets()`: `request` Changed
* `Sdk.Agents.ListFunctionTools()`: `request` Changed
* `Sdk.Sandbox.ResourcePolicies.Get()`: `request` Changed
* `Sdk.Sandbox.NetworkPolicies.Get()`: `request` Changed
* `Sdk.Sandbox.Github.DismissSessionRepository()`: `request` Changed
* `Sdk.Llm.Evals.ListErrorAnalyses()`: `request` Changed
* `Sdk.Sandbox.Github.AddSessionRepository()`: `request` Changed
* `Sdk.Sandbox.UploadArchive()`: `request` Changed
* `Sdk.Sandbox.DownloadArchive()`: `request` Changed
* `Sdk.Sandbox.DownloadFile()`: `request` Changed
* `Sdk.Llm.Evals.ListAllQualityDriftAlerts()`: `request` Changed
* `Sdk.Sandbox.GetUrl()`: `request` Changed
* `Sdk.Auth.ServiceAccounts.RegenerateApiKey()`: `request` Changed
* `Sdk.Auth.ServiceAccounts.DeleteApiKey()`: `request` Changed
* `Sdk.Auth.ServiceAccounts.Update()`: `request` Changed
* `Sdk.Auth.Groups.RemoveUser()`: `request` Changed
* `Sdk.Auth.Groups.AddUser()`: `request` Changed
* `Sdk.Auth.Groups.Update()`: `request` Changed
* `Sdk.Auth.Teams.DetachGroup()`: `request` Changed
* `Sdk.Auth.Teams.AttachGroup()`: `request` Changed
* `Sdk.Llm.Evals.UpdateQualityDriftAlert()`: `request` Changed
* `Sdk.Auth.Teams.RemoveMember()`: `request` Changed
* `Sdk.Auth.Teams.AddMember()`: `request` Changed
* `Sdk.Auth.Teams.Update()`: `request` Changed
* `Sdk.Auth.Orgs.SetMemberRoles()`: `request` Changed
* `Sdk.Llm.Evals.ListSuites()`: `request` Changed
* `Sdk.Auth.Orgs.UpdateRole()`: `request` Changed
* `Sdk.Auth.Orgs.UpdateMember()`: `request` Changed
* `Sdk.Auth.Orgs.ListMembers()`: `request` Changed
* `Sdk.Llm.VectorStores.UpdateFile()`: `request` Changed
* `Sdk.Llm.Evals.ListSuiteVersions()`: `request` Changed
* `Sdk.Llm.VectorStores.GetFile()`: `request` Changed
* `Sdk.Llm.Skills.List()`: `request` Changed
* `Sdk.Llm.Prompts.ListVersions()`: `request` Changed
* `Sdk.Llm.Prompts.Get()`: `request` Changed
* `Sdk.Llm.Prompts.List()`: `request` Changed
* `Sdk.Llm.Models.GetQuota()`: `request` Changed
* `Sdk.Llm.MemoryStores.UpdateEntry()`: `request` Changed
* `Sdk.Llm.MemoryStores.List()`: `request` Changed
* `Sdk.Llm.McpVault.ListServers()`: `request` Changed
### Other changes
* `Sdk.Auth.Orgs.UpdateQuota()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.ListOrgs()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CancelRun()`: `request.XAppId` Added
* `Sdk.Llm.Evals.RerunFailedSamples()`: `request.XAppId` Added
* `Sdk.Llm.Evals.RetryFailedRun()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetRunOverview()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListSamples()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.GetSampleAudio()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.GetSampleTrajectory()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.UploadSampleTrajectory()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.GetArtifacts()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ImportAgentRun()`: `request.XAppId` Added
* `Sdk.Llm.Evals.AppendAgentTrials()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ImportHistoricalResults()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateSchedule()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListSchedules()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.GetSchedule()`: `request.XAppId` Added
* `Sdk.Llm.Evals.UpdateSchedule()`: `request.XAppId` Added
* `Sdk.Llm.Evals.DeleteSchedule()`: `request.XAppId` Added
* `Sdk.Llm.Evals.TriggerSchedule()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListScheduleRuns()`: `request.Request.XAppId` Added
* `Sdk.Llm.Feedback.CreateCompletionFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.ListCompletionFeedback()`: `request.Request.XAppId` Added
* `Sdk.Llm.Feedback.GetCompletionFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.UpdateCompletionFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.BatchGetCompletionFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.CreateResponseFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.ListResponseFeedback()`: `request.Request.XAppId` Added
* `Sdk.Llm.Feedback.GetResponseFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.UpdateResponseFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.BatchGetResponseFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.ExportCompletionFeedback()`: `request.Request.XAppId` Added
* `Sdk.Llm.Feedback.ExportResponseFeedback()`: `request.Request.XAppId` Added
* `Sdk.Llm.Feedback.GetResponseFeedbackStats()`: `request.Request.XAppId` Added
* `Sdk.Llm.Feedback.GetCompletionFeedbackStats()`: `request.Request.XAppId` Added
* `Sdk.Llm.Files.Upload()`: `request.XAppId` Added
* `Sdk.Llm.Files.List()`: `request.Request.XAppId` Added
* `Sdk.Llm.Files.Get()`: `request.XAppId` Added
* `Sdk.Llm.Files.Delete()`: `request.XAppId` Added
* `Sdk.Llm.Files.Content()`: `request.XAppId` Added
* `Sdk.Llm.Files.ListPermissions()`: `request.XAppId` Added
* `Sdk.Llm.Files.CreatePermission()`: `request.XAppId` Added
* `Sdk.Llm.Files.GetPermission()`: `request.XAppId` Added
* `Sdk.Llm.Files.DeletePermission()`: `request.XAppId` Added
* `Sdk.Llm.HttpRequests.Send()`: `request.XAppId` Added
* `Sdk.Llm.Images.Create()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.ListProjects()`: `request.Request.XAppId` Added
* `Sdk.Llm.Labelling.GetProject()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.AssignItems()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.GetQueue()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.GetReviewNext()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.CreateExport()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.ListExports()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.GetRun()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.GetExportSchemas()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.PublishExport()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.SaveLabel()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.SkipSlot()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.ExcludeItem()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.RestoreItem()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.ReviewItem()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.CreateServer()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListRuns()`: `request.Request.XAppId` Added
* `Sdk.Llm.McpVault.GetServer()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.UpdateServer()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.DeleteServer()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.CreateCredential()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.ListCredentials()`: `request.Request.XAppId` Added
* `Sdk.Llm.McpVault.DeleteCredential()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.TestServer()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.AuthorizeServerOAuth()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.CompleteOAuth()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.Create()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateRun()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.Get()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.Update()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.Delete()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.CreateEntry()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.ListEntries()`: `request.Request.XAppId` Added
* `Sdk.Llm.MemoryStores.GetEntry()`: `request.XAppId` Added
* `Sdk.Llm.Evals.MeasureSuiteTokens()`: `request.XAppId` Added
* `Sdk.Llm.Evals.EvaluateQualityMonitor()`: `request.XAppId` Added
* `Sdk.Llm.Models.List()`: `request.XAppId` Added
* `Sdk.Llm.Models.Get()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetSuiteLeaderboard()`: `request.Request.XAppId` Added
* `Sdk.Llm.Models.ListEffectivePrices()`: `request.XAppId` Added
* `Sdk.Llm.Prompts.Create()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListSuiteLeaderboardRuns()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.DeleteSuiteShare()`: `request.XAppId` Added
* `Sdk.Llm.Prompts.Update()`: `request.XAppId` Added
* `Sdk.Llm.Prompts.Delete()`: `request.XAppId` Added
* `Sdk.Llm.Prompts.CreateVersion()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateSuiteShare()`: `request.XAppId` Added
* `Sdk.Llm.Prompts.GetVersion()`: `request.XAppId` Added
* `Sdk.Llm.Prompts.Rollback()`: `request.XAppId` Added
* `Sdk.Llm.Responses.Create()`: `request.XAppId` Added
* `Sdk.Llm.Responses.List()`: `request.Request.XAppId` Added
* `Sdk.Llm.Responses.Get()`: `request.Request.XAppId` Added
* `Sdk.Llm.Responses.Update()`: `request.XAppId` Added
* `Sdk.Llm.Responses.Delete()`: `request.XAppId` Added
* `Sdk.Llm.Responses.Cancel()`: `request.XAppId` Added
* `Sdk.Llm.Responses.Wake()`: `request.XAppId` Added
* `Sdk.Llm.Responses.ListInputItems()`: `request.Request.XAppId` Added
* `Sdk.Llm.Responses.Compact()`: `request.XAppId` Added
* `Sdk.Llm.Responses.ListPermissions()`: `request.XAppId` Added
* `Sdk.Llm.Responses.CreatePermission()`: `request.XAppId` Added
* `Sdk.Llm.Responses.GetPermission()`: `request.XAppId` Added
* `Sdk.Llm.Responses.DeletePermission()`: `request.XAppId` Added
* `Sdk.Llm.Secrets.Create()`: `request.XAppId` Added
* `Sdk.Llm.Secrets.List()`: `request.Request.XAppId` Added
* `Sdk.Llm.Secrets.Get()`: `request.XAppId` Added
* `Sdk.Llm.Secrets.Update()`: `request.XAppId` Added
* `Sdk.Llm.Secrets.Delete()`: `request.XAppId` Added
* `Sdk.Llm.Speech.Transcribe()`: `request.Request.XAppId` Added
* `Sdk.Llm.Speech.Speak()`: `request.XAppId` Added
* `Sdk.Llm.Speech.SpeakStreaming()`: `request.XAppId` Added
* `Sdk.Llm.Speech.LivekitToken()`: `request.XAppId` Added
* `Sdk.Llm.Speech.ListTtsHistory()`: `request.Request.XAppId` Added
* `Sdk.Llm.Speech.GetTtsHistory()`: `request.XAppId` Added
* `Sdk.Llm.Speech.DeleteTtsHistory()`: `request.XAppId` Added
* `Sdk.Llm.Speech.GetTtsHistoryContent()`: `request.XAppId` Added
* `Sdk.Llm.Speech.ListTranscriptionHistory()`: `request.Request.XAppId` Added
* `Sdk.Llm.Speech.GetTranscriptionHistory()`: `request.XAppId` Added
* `Sdk.Llm.Speech.DeleteTranscriptionHistory()`: `request.XAppId` Added
* `Sdk.Llm.Speech.GetTranscriptionHistoryContent()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Completions()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Responses()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Conversations()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Embeddings()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Rerank()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Decisions()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Extract()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Classify()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.VectorStores()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Files()`: `request.Request.XAppId` Added
* `Sdk.Llm.Usage.Costs()`: `request.Request.XAppId` Added
* `Sdk.Llm.Classify.Classify()`: `request.XAppId` Added
* `Sdk.Llm.Extract.Extract()`: `request.XAppId` Added
* `Sdk.Llm.Extract.CreateSchema()`: `request.XAppId` Added
* `Sdk.Llm.Extract.GetSchema()`: `request.XAppId` Added
* `Sdk.Llm.Extract.UpdateSchema()`: `request.XAppId` Added
* `Sdk.Llm.Extract.DeleteSchema()`: `request.XAppId` Added
* `Sdk.Llm.Extract.ExtractWithSchema()`: `request.XAppId` Added
* `Sdk.Llm.Skills.Create()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListSuiteShares()`: `request.XAppId` Added
* `Sdk.Llm.Skills.Get()`: `request.XAppId` Added
* `Sdk.Llm.Skills.Update()`: `request.XAppId` Added
* `Sdk.Llm.Skills.Delete()`: `request.XAppId` Added
* `Sdk.Llm.Skills.Content()`: `request.XAppId` Added
* `Sdk.Llm.Skills.CreateVersion()`: `request.XAppId` Added
* `Sdk.Llm.Skills.ListVersions()`: `request.Request.XAppId` Added
* `Sdk.Llm.Skills.GetVersion()`: `request.XAppId` Added
* `Sdk.Llm.Skills.DeleteVersion()`: `request.XAppId` Added
* `Sdk.Llm.Skills.VersionContent()`: `request.XAppId` Added
* `Sdk.Llm.Skills.ListPreconfigured()`: `request.XAppId` Added
* `Sdk.Llm.Skills.ListPermissions()`: `request.XAppId` Added
* `Sdk.Llm.Skills.CreatePermission()`: `request.XAppId` Added
* `Sdk.Llm.Skills.GetPermission()`: `request.XAppId` Added
* `Sdk.Llm.Skills.DeletePermission()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Create()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.List()`: `request.Request.XAppId` Added
* `Sdk.Llm.VectorStores.Get()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Update()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Delete()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Search()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.CreateFile()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.ListFiles()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.GetSuiteVersion()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.DeleteFile()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.GetFileContent()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.CreateFileBatch()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.GetFileBatch()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.CancelFileBatch()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.ListFilesInBatch()`: `request.Request.XAppId` Added
* `Sdk.Llm.VectorStores.ListPermissions()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.CreatePermission()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.GetPermission()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.DeletePermission()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Create()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.List()`: `request.Request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Get()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Update()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Delete()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Sync()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Link()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Unlink()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.ListRuns()`: `request.Request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.GetRun()`: `request.Request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.ListObjects()`: `request.Request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Browse()`: `request.Request.XAppId` Added
* `Sdk.Guardrails.GetGuardrails()`: `request.XAppId` Added
* `Sdk.Guardrails.UpdateGuardrails()`: `request.XAppId` Added
* `Sdk.Guardrails.DeleteGuardrails()`: `request.XAppId` Added
* `Sdk.Guardrails.ListGuardrailsPolicies()`: `request.XAppId` Added
* `Sdk.Guardrails.TestGuardrails()`: `request.XAppId` Added
* `Sdk.Guardrails.GetGuardrailsResourcePolicy()`: `request.XAppId` Added
* `Sdk.ToolPolicy.ListToolApprovals()`: `request.Request.XAppId` Added
* `Sdk.ToolPolicy.CountToolApprovals()`: `request.XAppId` Added
* `Sdk.ToolPolicy.GetToolApproval()`: `request.XAppId` Added
* `Sdk.ToolPolicy.DecideToolApproval()`: `request.XAppId` Added
* `Sdk.ToolPolicy.GetToolPolicy()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.AddMember()`: `request.XAppId` Added
* `Sdk.Llm.Evals.DeleteSuite()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.ListInvitationHistory()`: `request.Request.XAppId` Added
* `Sdk.Auth.Orgs.InviteMember()`: `request.XAppId` Added
* `Sdk.Llm.Evals.UpdateSuite()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.RemoveMember()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.ListRoles()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.CreateRole()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetSuite()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.DeleteRole()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateSuite()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.GetMe()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.GetSsoPolicy()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.UpdateSsoPolicy()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.GetById()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.Update()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.GetQuota()`: `request.XAppId` Added
* `Sdk.Llm.Audio.Transcribe()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.GetRateLimit()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.UpdateRateLimit()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.GetInboundRules()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.UpdateInboundRules()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.GetServicedBy()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.UpdateServicedBy()`: `request.XAppId` Added
* `Sdk.Auth.Teams.GetNetworkPolicyAccess()`: `request.XAppId` Added
* `Sdk.Auth.Teams.Create()`: `request.XAppId` Added
* `Sdk.Auth.Teams.List()`: `request.XAppId` Added
* `Sdk.Auth.Teams.Get()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateRedTeamSuite()`: `request.XAppId` Added
* `Sdk.Auth.Teams.Delete()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetRedTeamCatalog()`: `request.XAppId` Added
* `Sdk.Auth.Teams.ListMembers()`: `request.XAppId` Added
* `Sdk.Auth.Teams.UpdateMember()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.ListBuiltinEvaluators()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitorAlerts()`: `request.Request.XAppId` Added
* `Sdk.Auth.Teams.ListGroups()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitorSamples()`: `request.Request.XAppId` Added
* `Sdk.Auth.ApiKeys.Create()`: `request.XAppId` Added
* `Sdk.Auth.ApiKeys.List()`: `request.XAppId` Added
* `Sdk.Auth.ApiKeys.Update()`: `request.XAppId` Added
* `Sdk.Auth.ApiKeys.Regenerate()`: `request.XAppId` Added
* `Sdk.Auth.ApiKeys.Delete()`: `request.XAppId` Added
* `Sdk.Auth.ApiKeys.ExchangeToken()`: `request.XAppId` Added
* `Sdk.Auth.Groups.Create()`: `request.XAppId` Added
* `Sdk.Auth.Groups.List()`: `request.XAppId` Added
* `Sdk.Auth.Groups.Get()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.RefreshRepositories()`: `request.XAppId` Added
* `Sdk.Llm.Evals.DeleteRun()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.DeleteEntry()`: `request.Request.XAppId` Added
* `Sdk.Auth.Groups.ListUsers()`: `request.XAppId` Added
* `Sdk.Llm.Evals.DeleteQualityMonitor()`: `request.XAppId` Added
* `Sdk.Auth.ServiceAccounts.Create()`: `request.XAppId` Added
* `Sdk.Auth.ServiceAccounts.List()`: `request.XAppId` Added
* `Sdk.Llm.Evals.UpdateQualityMonitor()`: `request.XAppId` Added
* `Sdk.Auth.ServiceAccounts.Get()`: `request.XAppId` Added
* `Sdk.Auth.ServiceAccounts.Delete()`: `request.XAppId` Added
* `Sdk.Auth.ServiceAccounts.ListApiKeys()`: `request.XAppId` Added
* `Sdk.Auth.ServiceAccounts.UpdateApiKey()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.GetQualityMonitor()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateQualityMonitor()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.CreateInvite()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.ListInvites()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.UpdateInvite()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.RevokeInvite()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.CreateOrg()`: `request.XAppId` Added
* `Sdk.Auth.Groups.Delete()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.GetOrg()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.DeleteOrg()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.AddOrgMember()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.InviteOrgMembers()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.SuspendOrg()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.UnsuspendOrg()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.RequestOwnerKeyRecovery()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.ListOwnerKeyRecoveries()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.GetOwnerKeyRecovery()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.ApproveOwnerKeyRecovery()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.RejectOwnerKeyRecovery()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.InviteInfo()`: `request.XAppId` Added
* `Sdk.Auth.Cluster.AcceptInvite()`: `request.XAppId` Added
* `Sdk.Auth.Oauth.GetClientConfiguration()`: `request.XAppId` Added
* `Sdk.Auth.Oauth.GetContext()`: `request.XAppId` Added
* `Sdk.Auth.ApiKey.GetJwtFromKey()`: `request.XAppId` Added
* `Sdk.Session.GetPendingInvitation()`: `request.XAppId` Added
* `Sdk.Session.ExchangeSessionToken()`: `request.XAppId` Added
* `Sdk.Sandbox.Create()`: `request.XAppId` Added
* `Sdk.Sandbox.List()`: `request.XAppId` Added
* `Sdk.Sandbox.Get()`: `request.XAppId` Added
* `Sdk.Sandbox.GetBrowserUrl()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitors()`: `request.Request.XAppId` Added
* `Sdk.Sandbox.ProxyBrowserPortRequest()`: `request.Request.XAppId` Added
* `Sdk.Sandbox.RunCommand()`: `request.XAppId` Added
* `Sdk.Sandbox.RunCode()`: `request.XAppId` Added
* `Sdk.Sandbox.Terminate()`: `request.XAppId` Added
* `Sdk.Sandbox.GetWorkspace()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitorEvaluators()`: `request.XAppId` Added
* `Sdk.Sandbox.UploadFile()`: `request.Request.XAppId` Added
* `Sdk.Llm.Evals.ListErrorAnalyzers()`: `request.XAppId` Added
* `Sdk.Llm.Evals.DeleteErrorAnalysis()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.CreateAuthorizationIntent()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.Connect()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.GetConnection()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.Disconnect()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.ListRepositories()`: `request.XAppId` Added
* `Sdk.Llm.Evals.RecalibrateQualityMonitor()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.ResolveReference()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.CloneRepository()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.ListSessionRepositories()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetErrorAnalysis()`: `request.XAppId` Added
* `Sdk.Llm.Evals.CreateErrorAnalysis()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.Push()`: `request.XAppId` Added
* `Sdk.Sandbox.Github.CreateOrUpdatePullRequest()`: `request.XAppId` Added
* `Sdk.Sandbox.NetworkPolicies.Effective()`: `request.XAppId` Added
* `Sdk.Llm.Embeddings.Embed()`: `request.XAppId` Added
* `Sdk.Llm.Embeddings.ListModels()`: `request.XAppId` Added
* `Sdk.Sandbox.ResourcePolicies.Set()`: `request.Request.XAppId` Added
* `Sdk.Sandbox.Environments.List()`: `request.XAppId` Added
* `Sdk.Sandbox.Environments.Create()`: `request.XAppId` Added
* `Sdk.Sandbox.Environments.Get()`: `request.XAppId` Added
* `Sdk.Sandbox.Environments.Update()`: `request.XAppId` Added
* `Sdk.Sandbox.Environments.Delete()`: `request.XAppId` Added
* `Sdk.Sandbox.Environments.RunSetup()`: `request.XAppId` Added
* `Sdk.Sandbox.Connectors.List()`: `request.XAppId` Added
* `Sdk.Sandbox.Connectors.CreateAuthorizationIntent()`: `request.XAppId` Added
* `Sdk.Sandbox.Connectors.Connect()`: `request.XAppId` Added
* `Sdk.Sandbox.Connectors.SetApiKey()`: `request.XAppId` Added
* `Sdk.Sandbox.Connectors.Disconnect()`: `request.XAppId` Added
* `Sdk.Sandbox.Connectors.ListTools()`: `request.XAppId` Added
* `Sdk.Sandbox.Connectors.SetTools()`: `request.XAppId` Added
* `Sdk.Usage.Sandbox()`: `request.Request.XAppId` Added
* `Sdk.Usage.Costs()`: `request.Request.XAppId` Added
* `Sdk.Llm.Conversations.DeletePermission()`: `request.XAppId` Added
* `Sdk.Agents.CreateFunctionTool()`: `request.XAppId` Added
* `Sdk.Agents.GetFunctionTool()`: `request.XAppId` Added
* `Sdk.Agents.UpdateFunctionTool()`: `request.XAppId` Added
* `Sdk.Agents.DeleteFunctionTool()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.GetPermission()`: `request.XAppId` Added
* `Sdk.Agents.ImportOpenApiToolSet()`: `request.XAppId` Added
* `Sdk.Agents.GetOpenApiToolSet()`: `request.XAppId` Added
* `Sdk.Agents.ReimportOpenApiToolSet()`: `request.XAppId` Added
* `Sdk.Agents.DeleteOpenApiToolSet()`: `request.XAppId` Added
* `Sdk.Agents.ListAgents()`: `request.Request.XAppId` Added
* `Sdk.Agents.CreateAgent()`: `request.XAppId` Added
* `Sdk.Agents.GetAgent()`: `request.XAppId` Added
* `Sdk.Agents.UpdateAgent()`: `request.XAppId` Added
* `Sdk.Agents.DeleteAgent()`: `request.XAppId` Added
* `Sdk.Agents.RestoreAgent()`: `request.XAppId` Added
* `Sdk.Agents.ListAgentSecrets()`: `request.XAppId` Added
* `Sdk.Agents.CreateAgentSecret()`: `request.XAppId` Added
* `Sdk.Agents.GetAgentSecret()`: `request.XAppId` Added
* `Sdk.Agents.UpdateAgentSecret()`: `request.XAppId` Added
* `Sdk.Agents.DeleteAgentSecret()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.CreatePermission()`: `request.XAppId` Added
* `Sdk.AgentConnectors.CreateAgentConnector()`: `request.XAppId` Added
* `Sdk.AgentConnectors.SetupWhatsAppAppWebhook()`: `request.XAppId` Added
* `Sdk.AgentConnectors.SendAgentMessage()`: `request.XAppId` Added
* `Sdk.AgentConnectors.ReactToAgentChatMessage()`: `request.XAppId` Added
* `Sdk.AgentConnectors.GetAgentConnector()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.ListPermissions()`: `request.XAppId` Added
* `Sdk.AgentConnectors.DeleteAgentConnector()`: `request.XAppId` Added
* `Sdk.AgentConnectors.ActivateAgentConnector()`: `request.XAppId` Added
* `Sdk.AgentVersions.ListAgentVersions()`: `request.Request.XAppId` Added
* `Sdk.AgentVersions.GetAgentVersion()`: `request.XAppId` Added
* `Sdk.AgentVersions.RollbackAgentVersion()`: `request.XAppId` Added
* `Sdk.AgentSchedules.ListAgentSchedules()`: `request.Request.XAppId` Added
* `Sdk.AgentSchedules.CreateAgentSchedule()`: `request.XAppId` Added
* `Sdk.AgentSchedules.GetAgentSchedule()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.DeleteItem()`: `request.XAppId` Added
* `Sdk.AgentSchedules.DeleteAgentSchedule()`: `request.XAppId` Added
* `Sdk.AgentSchedules.PauseAgentSchedule()`: `request.XAppId` Added
* `Sdk.AgentSchedules.ResumeAgentSchedule()`: `request.XAppId` Added
* `Sdk.AgentRuns.ListAgentRuns()`: `request.Request.XAppId` Added
* `Sdk.AgentRuns.CreateAgentRun()`: `request.XAppId` Added
* `Sdk.AgentRuns.CreateAgentHelperRun()`: `request.XAppId` Added
* `Sdk.AgentRuns.StreamAgentRunEvents()`: `request.XAppId` Added
* `Sdk.AgentRuns.CancelAgentRun()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.GetItem()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.DeleteItems()`: `request.XAppId` Added
* `Sdk.AgentRuns.ResumeAgentRunToolApproval()`: `request.XAppId` Added
* `Sdk.AgentRuns.GetAgentRun()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.CreateItems()`: `request.XAppId` Added
* `Sdk.ComputeCatalog.GetAccelerator()`: `request.XAppId` Added
* `Sdk.ComputeCatalog.ListComputeOffers()`: `request.Request.XAppId` Added
* `Sdk.ComputeCatalog.ListComputeProviders()`: `request.XAppId` Added
* `Sdk.ComputeCatalog.CreateComputeQuote()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.ListItems()`: `request.Request.XAppId` Added
* `Sdk.ComputeJobs.CreateJob()`: `request.XAppId` Added
* `Sdk.ComputeJobs.GetJob()`: `request.XAppId` Added
* `Sdk.ComputeJobs.ListJobEvents()`: `request.Request.XAppId` Added
* `Sdk.ComputeJobs.ListJobInstances()`: `request.Request.XAppId` Added
* `Sdk.ComputeJobs.ListJobLogs()`: `request.Request.XAppId` Added
* `Sdk.ComputeJobs.TerminateJob()`: `request.XAppId` Added
* `Sdk.ComputePricing.GetPricing()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.Delete()`: `request.XAppId` Added
* `Sdk.ComputeSecrets.ListComputeSecrets()`: `request.XAppId` Added
* `Sdk.ComputeSecrets.CreateComputeSecret()`: `request.XAppId` Added
* `Sdk.ComputeSecrets.DeleteComputeSecret()`: `request.XAppId` Added
* `Sdk.ComputeSecrets.GetComputeSecret()`: `request.XAppId` Added
* `Sdk.ComputeSecrets.RotateComputeSecret()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.Update()`: `request.XAppId` Added
* `Sdk.ComputeServices.CreateService()`: `request.XAppId` Added
* `Sdk.ComputeServices.GetService()`: `request.XAppId` Added
* `Sdk.ComputeServices.ListServiceEvents()`: `request.Request.XAppId` Added
* `Sdk.ComputeServices.ListServiceInstances()`: `request.Request.XAppId` Added
* `Sdk.ComputeServices.ListServiceLogs()`: `request.Request.XAppId` Added
* `Sdk.ComputeServices.UpdateServiceScaling()`: `request.Request.XAppId` Added
* `Sdk.ComputeServices.TerminateService()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.Get()`: `request.XAppId` Added
* `Sdk.ComputeTenants.GetComputeTenant()`: `request.XAppId` Added
* `Sdk.ComputeTenants.PutComputeTenant()`: `request.XAppId` Added
* `Sdk.ComputeUsage.GetComputeUsage()`: `request.Request.XAppId` Added
* `Sdk.Llm.Conversations.List()`: `request.Request.XAppId` Added
* `Sdk.ComputeVolumes.CreateStandaloneVolume()`: `request.XAppId` Added
* `Sdk.ComputeVolumes.DeleteStandaloneVolume()`: `request.XAppId` Added
* `Sdk.ComputeVolumes.GetStandaloneVolume()`: `request.XAppId` Added
* `Sdk.ComputeVolumes.ListStandaloneVolumeAttachments()`: `request.Request.XAppId` Added
* `Sdk.Repos.List()`: `request.XAppId` Added
* `Sdk.Repos.Create()`: `request.XAppId` Added
* `Sdk.Repos.Delete()`: `request.XAppId` Added
* `Sdk.Repos.Get()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.Create()`: `request.XAppId` Added
* `Sdk.Repos.Tags.List()`: `request.XAppId` Added
* `Sdk.Llm.Chat.Stream()`: `request.XAppId` Added
* `Sdk.Tracking.Experiments.Create()`: `request.XAppId` Added
* `Sdk.Tracking.Experiments.Search()`: `request.XAppId` Added
* `Sdk.Tracking.Experiments.Get()`: `request.XAppId` Added
* `Sdk.Tracking.Experiments.GetByName()`: `request.XAppId` Added
* `Sdk.Tracking.Experiments.Delete()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.Create()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.Get()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.Search()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.Update()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.Delete()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.Restore()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.LogMetric()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.LogParameter()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.SetTag()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.DeleteTag()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.LogBatch()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.LogInputs()`: `request.XAppId` Added
* `Sdk.Tracking.Runs.GetMetricHistory()`: `request.Request.XAppId` Added
* `Sdk.Analytics.Capture()`: `request.XAppId` Added
* `Sdk.Datasets.ListGenerators()`: `request.XAppId` Added
* `Sdk.Datasets.GetGenerator()`: `request.XAppId` Added
* `Sdk.Datasets.QuoteGenerator()`: `request.XAppId` Added
* `Sdk.Datasets.ListGenerations()`: `request.Request.XAppId` Added
* `Sdk.Datasets.CreateGeneration()`: `request.XAppId` Added
* `Sdk.Datasets.GetGeneration()`: `request.XAppId` Added
* `Sdk.Datasets.GetGenerationLogs()`: `request.Request.XAppId` Added
* `Sdk.Datasets.GetGenerationEvents()`: `request.XAppId` Added
* `Sdk.Datasets.CancelGeneration()`: `request.XAppId` Added
* `Sdk.Datasets.ListFormats()`: `request.XAppId` Added
* `Sdk.Datasets.GetFormat()`: `request.XAppId` Added
* `Sdk.Flags.List()`: `request.XAppId` Added
* `Sdk.Flags.Create()`: `request.XAppId` Added
* `Sdk.Flags.Delete()`: `request.XAppId` Added
* `Sdk.Flags.Get()`: `request.XAppId` Added
* `Sdk.Flags.Update()`: `request.XAppId` Added
* `Sdk.Flags.Archive()`: `request.XAppId` Added
* `Sdk.Flags.SetEnvironmentState()`: `request.Request.XAppId` Added
* `Sdk.Flags.Unarchive()`: `request.XAppId` Added
* `Sdk.Flags.Projects.List()`: `request.XAppId` Added
* `Sdk.Flags.Projects.Create()`: `request.XAppId` Added
* `Sdk.Flags.Projects.Delete()`: `request.XAppId` Added
* `Sdk.Flags.Projects.Get()`: `request.XAppId` Added
* `Sdk.Flags.Projects.Update()`: `request.XAppId` Added
* `Sdk.Flags.Audit.List()`: `request.XAppId` Added
* `Sdk.Flags.Environments.List()`: `request.XAppId` Added
* `Sdk.Flags.Environments.Create()`: `request.XAppId` Added
* `Sdk.Flags.Environments.Delete()`: `request.XAppId` Added
* `Sdk.Flags.Environments.Update()`: `request.XAppId` Added
* `Sdk.Flags.Environments.Evaluate()`: `request.XAppId` Added
* `Sdk.Flags.Environments.EvaluateWithTraits()`: `request.XAppId` Added
* `Sdk.Flags.Environments.RevokeEvaluationKey()`: `request.XAppId` Added
* `Sdk.Flags.Environments.GenerateEvaluationKey()`: `request.XAppId` Added
* `Sdk.Status.Get()`: `request.XAppId` Added
* `Sdk.Status.Incidents.List()`: `request.Request.XAppId` Added
* `Sdk.Status.Incidents.Get()`: `request.XAppId` Added
* `Sdk.Llm.Chat.CreateChat()`: `request.XAppId` Added
* `Sdk.Support.Cases.Create()`: `request.XAppId` Added
* `Sdk.Support.Cases.Get()`: `request.XAppId` Added
* `Sdk.Support.Cases.Comment()`: `request.XAppId` Added
* `Sdk.Support.Cases.Resolve()`: `request.XAppId` Added
* `Sdk.Audit.ExportCases()`: `request.Request.XAppId` Added
* `Sdk.Llm.Batches.Cancel()`: `request.XAppId` Added
* `Sdk.Audit.VerifyCaseLedger()`: `request.XAppId` Added
* `Sdk.Audit.ExportRequests()`: `request.Request.XAppId` Added
* `Sdk.Audit.ExportFindings()`: `request.Request.XAppId` Added
* `Sdk.Audit.ExportFinding()`: `request.XAppId` Added
* `Sdk.Audit.GetExport()`: `request.XAppId` Added
* `Sdk.Audit.DownloadExport()`: `request.XAppId` Added
* `Sdk.Llm.Batches.Get()`: `request.XAppId` Added
* `Sdk.Gdpr.OrgExports.List()`: `request.XAppId` Added
* `Sdk.Gdpr.OrgExports.Create()`: `request.XAppId` Added
* `Sdk.Llm.Batches.List()`: `request.XAppId` Added
* `Sdk.Llm.Batches.Create()`: `request.XAppId` Added
* `Sdk.Gdpr.PrivacyRequests.List()`: `request.XAppId` Added
* `Sdk.Gdpr.PrivacyRequests.Create()`: `request.XAppId` Added
* `Sdk.Gdpr.PrivacyRequests.Get()`: `request.XAppId` Added

## v0.11.1 — 2026-12-10
### Other changes
* `Sdk.Llm.Responses.Create()`:
  * `request.Body.Tools[].union(HelpersToolDefinition)` Added
  * `response` Changed
* `Sdk.Llm.Responses.List()`: `response.Data[].Tools[].union(HelpersToolDefinition)` Added
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.Tools[].union(HelpersToolDefinition)` Added
* `Sdk.Llm.Responses.Cancel()`: `response.Tools[].union(HelpersToolDefinition)` Added
* `Sdk.Llm.Speech.LivekitToken()`: `request.Body.Llm.Tools[].union(HelpersToolDefinition)` Added
* `Sdk.ToolPolicy.UpdateToolPolicy()`: `request.Request.Rules[].Type.Enum(helpers)` Added

## v0.11.0 — 2026-12-10
### ⚠️ Breaking changes
* `Sdk.AgentVersions.ListAgentVersions()`: `response.Data[].Tools[]` Changed
* `Sdk.AgentVersions.GetAgentVersion()`: `response.Tools[]` Changed
* `Sdk.Agents.CreateAgent()`:
  * `request.Body.Tools[]` Changed
  * `response.Tools[]` Changed
* `Sdk.Agents.GetAgent()`: `response.Tools[]` Changed
* `Sdk.Agents.UpdateAgent()`:
  * `request.Body.Tools[]` Changed
  * `response.Tools[]` Changed
* `Sdk.Agents.RestoreAgent()`: `response.Tools[]` Changed
* `Sdk.Agents.ListAgents()`: `response.Data[].Tools[]` Changed
* `Sdk.AgentVersions.RollbackAgentVersion()`: `response.Tools[]` Changed
### Other changes
* `Sdk.AgentRuns.CreateAgentHelperRun()`: Added
* `Sdk.AgentRuns.ListAgentRuns()`: `response.Data[].ParentRunId` Added
* `Sdk.AgentRuns.CreateAgentRun()`: `response.ParentRunId` Added
* `Sdk.AgentRuns.CancelAgentRun()`: `response.ParentRunId` Added
* `Sdk.AgentRuns.DecideAgentRunMcpApproval()`: `response.ContinuationRun.ParentRunId` Added
* `Sdk.AgentRuns.ResumeAgentRunToolApproval()`: `response.ContinuationRun.ParentRunId` Added
* `Sdk.AgentRuns.GetAgentRun()`: `response.ParentRunId` Added

## v0.10.2 — 2026-12-09
No SDK method changes.

## v0.10.1 — 2026-12-09
### Other changes
* `Sdk.Usage.Costs()`: `response.Data[]` Changed

## v0.10.0 — 2026-12-09
### ⚠️ Breaking changes
* `Sdk.ComputePricing.GetPricing()`: `response` Changed
* `Sdk.ComputePricing.PutPricing()`:
  * `request.Body` Changed
  * `response` Changed

## v0.9.6 — 2026-12-09
### Other changes
* `Sdk.ComputeCatalog.ListComputeOffers()`: `response.Data[].Kind` Added
* `Sdk.ComputeCatalog.ListComputeProviders()`: `response.Data[].Kind` Added

## v0.9.5 — 2026-12-09
### Other changes
* `Sdk.Auth.Cluster.InviteOrgMembers()`: `request.Security` Changed

## v0.9.4 — 2026-12-08
No SDK method changes.

## v0.9.3 — 2026-12-08
No SDK method changes.

## v0.9.2 — 2026-12-08
No SDK method changes.

## v0.9.1 — 2026-12-08
No SDK method changes.

## v0.9.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.Llm.McpVault.CreateServer()`: `request.Body.Oauth` Changed
* `Sdk.Llm.McpVault.UpdateServer()`: `request.Body.Oauth` Changed
### Other changes
* `Sdk.Llm.McpVault.CreateServer()`: `response` Changed
* `Sdk.Llm.McpVault.UpdateServer()`: `response` Changed
* `Sdk.Llm.Evals.UpdateSuite()`: Added
* `Sdk.Llm.McpVault.ListServers()`: `response.Data[]` Changed
* `Sdk.Llm.McpVault.GetServer()`: `response` Changed

## v0.8.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.ComputeServices.CreateService()`:
  * `request.Body.Service.Volume` Removed
  * `response.Volume` Removed
* `Sdk.ComputeVolumes.DeleteStandaloneVolume()`: `response` Changed
* `Sdk.ComputeCatalog.CreateComputeQuote()`:
  * `request.Body.Service.Volume` Removed
  * `response.PriceBreakdownUsdHr` Removed
* `Sdk.ComputePricing.GetPricing()`: `response` Changed
* `Sdk.ComputePricing.PutPricing()`:
  * `request.Body` Changed
  * `response` Changed
* `Sdk.ComputeServices.ListServices()`: `response.Data[].Volume` Removed
* `Sdk.ComputeServices.UpdateServiceScaling()`: `response.Volume` Removed
* `Sdk.ComputeVolumes.GetStandaloneVolume()`: `response` Changed
* `Sdk.ComputeServices.GetService()`: `response.Volume` Removed
* `Sdk.ComputeServices.TerminateService()`: `response.Volume` Removed
* `Sdk.ComputeVolumes.ListStandaloneVolumes()`: `response.Data[]` Changed
* `Sdk.ComputeVolumes.CreateStandaloneVolume()`: `response` Changed
### Other changes
* `Sdk.ComputeVolumes.CreateStandaloneVolume()`: `request.Body` Changed
* `Sdk.ComputeCatalog.ListComputeProviders()`: `response.Data[].Volumes` Added
* `Sdk.ComputeCatalog.ListComputeOffers()`: `response.Data[].Capabilities` Changed

## v0.7.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.ComputePricing.PutPricing()`: `request.Body` Changed
### Other changes
* `Sdk.ComputePricing.PutPricing()`: `response` Changed
* `Sdk.ComputePricing.GetPricing()`: `response` Changed

## v0.6.2 — 2026-12-08
No SDK method changes.

## v0.6.1 — 2026-12-08
### Other changes
* `Sdk.Llm.Responses.Create()`: `response.[].Data` Changed
* `Sdk.Llm.Responses.Get()`: `response.[].Data` Changed

## v0.6.0 — 2026-12-08
### ⚠️ Breaking changes
* `Sdk.ComputeJobs.ListJobs()`: `response.Data[]` Changed
* `Sdk.ComputeJobs.CreateJob()`: `response` Changed
* `Sdk.ComputeJobs.GetJob()`: `response` Changed
* `Sdk.ComputeJobs.ListJobInstances()`: `response.Data[]` Changed
* `Sdk.ComputeJobs.TerminateJob()`: `response` Changed
* `Sdk.ComputeServices.ListServices()`: `response.Data[]` Changed
* `Sdk.ComputeServices.CreateService()`: `response` Changed
* `Sdk.ComputeServices.GetService()`: `response` Changed
* `Sdk.ComputeServices.ListServiceInstances()`:
  * `request.Request.History` Removed
  * `response.Data[]` Changed
* `Sdk.ComputeServices.UpdateServiceScaling()`: `response` Changed
* `Sdk.ComputeServices.TerminateService()`: `response` Changed

## v0.5.8 — 2026-12-07
### Other changes
* `Sdk.Gdpr.OrgExports.List()`: Added
* `Sdk.Gdpr.OrgExports.Create()`: Added
* `Sdk.Gdpr.OrgExports.Get()`: Added
* `Sdk.Gdpr.OrgExports.Download()`: Added
* `Sdk.Gdpr.PrivacyRequests.List()`: Added
* `Sdk.Gdpr.PrivacyRequests.Create()`: Added
* `Sdk.Gdpr.PrivacyRequests.Get()`: Added

## v0.5.7 — 2026-12-07
### Other changes
* `Sdk.Retention.GetRetentionPolicy()`: Added
* `Sdk.Retention.UpdateRetentionPolicy()`: Added

## v0.5.6 — 2026-12-07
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
* `Sdk.AgentConnectors.SendAgentMessage()`: `request.Body` Changed

## v0.5.5 — 2026-12-04
### Other changes
* `Sdk.ContentMarking.GetContentMarking()`: Added
* `Sdk.ContentMarking.UpdateContentMarking()`: Added
* `Sdk.ContentMarking.GetClusterContentMarking()`: Added
* `Sdk.ContentMarking.UpdateClusterContentMarking()`: Added

## v0.5.4 — 2026-12-04
### Other changes
* `Sdk.Agents.ListAgentSecrets()`: Added
* `Sdk.Agents.CreateAgentSecret()`: Added
* `Sdk.Agents.GetAgentSecret()`: Added
* `Sdk.Agents.UpdateAgentSecret()`: Added
* `Sdk.Agents.DeleteAgentSecret()`: Added

## v0.5.3 — 2026-12-04
No SDK method changes.

## v0.5.2 — 2026-12-04
No SDK method changes.

## v0.5.1 — 2026-12-03
### Other changes
* `Sdk.Llm.Responses.Create()`:
  * `request.Body.Tools[].union(MessageToolDefinition)` Added
  * `response` Changed
* `Sdk.Llm.Responses.List()`: `response.Data[].Tools[].union(MessageToolDefinition)` Added
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.Tools[].union(MessageToolDefinition)` Added
* `Sdk.Llm.Responses.Cancel()`: `response.Tools[].union(MessageToolDefinition)` Added
* `Sdk.Llm.Speech.LivekitToken()`: `request.Body.Llm.Tools[].union(MessageToolDefinition)` Added
* `Sdk.ToolPolicy.UpdateToolPolicy()`: `request.Request.Rules[].Type.Enum(message)` Added

## v0.5.0 — 2026-12-03
### ⚠️ Breaking changes
* `Sdk.AgentVersions.ListAgentVersions()`: `response.Data[].Tools[]` Changed
* `Sdk.AgentVersions.RollbackAgentVersion()`: `response` Changed
* `Sdk.Agents.ListAgents()`: `response.Data[]` Changed
* `Sdk.Agents.CreateAgent()`:
  * `request.Body` Changed
  * `response` Changed
* `Sdk.Agents.GetAgent()`: `response` Changed
* `Sdk.Agents.UpdateAgent()`:
  * `request.Body` Changed
  * `response` Changed
* `Sdk.Agents.RestoreAgent()`: `response` Changed
* `Sdk.AgentVersions.GetAgentVersion()`: `response.Tools[]` Changed
### Other changes
* `Sdk.AgentConnectors.ActivateAgentConnector()`: `response` Changed
* `Sdk.AgentConnectors.GetAgentConnector()`: `response` Changed
* `Sdk.AgentConnectors.SendAgentMessage()`: Added
* `Sdk.AgentConnectors.CreateAgentConnector()`:
  * `request.Body.union(slack)` Added
  * `response` Changed
* `Sdk.AgentConnectors.ListAgentConnectors()`: `response.Data[]` Changed
* `Sdk.AgentConnectors.UpdateAgentConnectorAccess()`: Added
* `Sdk.AgentRuns.ListAgentRuns()`: `response.Data[].TriggeredBy` Added
* `Sdk.AgentRuns.CreateAgentRun()`: `response.TriggeredBy` Added
* `Sdk.AgentRuns.CancelAgentRun()`: `response.TriggeredBy` Added
* `Sdk.AgentRuns.DecideAgentRunMcpApproval()`: `response.ContinuationRun.TriggeredBy` Added
* `Sdk.AgentRuns.ResumeAgentRunToolApproval()`: `response.ContinuationRun.TriggeredBy` Added
* `Sdk.AgentRuns.GetAgentRun()`: `response.TriggeredBy` Added

## v0.4.2 — 2026-12-03
No SDK method changes.

## v0.4.1 — 2026-12-03
### Other changes
* `Sdk.Llm.Labelling.CreateProject()`: Added
* `Sdk.Llm.Labelling.ListProjects()`: Added
* `Sdk.Llm.Labelling.GetProject()`: Added

## v0.4.0 — 2026-12-03
### ⚠️ Breaking changes
* `Sdk.ComputeCatalog.CreateComputeQuote()`: `request.Body.Container.Ports[].Protocol` Changed
* `Sdk.ComputeJobs.CreateJob()`: `request.Body.Container.union(class (0)).Ports[].Protocol` Changed
* `Sdk.ComputeServices.CreateService()`: `request.Body.Container.union(class (0)).Ports[].Protocol` Changed
### Other changes
* `Sdk.ComputeCatalog.ListComputeOffers()`: `response.Data[].Capabilities.TcpPorts` Deprecated

## v0.3.4 — 2026-12-03
### Other changes
* `Sdk.Llm.VectorStores.CreateFile()`: `response` Changed
* `Sdk.Llm.VectorStores.ListFiles()`: `response.Data[]` Changed
* `Sdk.Llm.VectorStores.GetFile()`:
  * `request.FailedPagesAfter` Added
  * `response` Changed
* `Sdk.Llm.VectorStores.UpdateFile()`: `response` Changed
* `Sdk.Llm.VectorStores.ListFilesInBatch()`: `response.Data[]` Changed

## v0.3.3 — 2026-12-03
### Other changes
* `Sdk.Auth.Orgs.GetServicedBy()`: Added
* `Sdk.Auth.Orgs.UpdateServicedBy()`: Added
* `Sdk.Usage.ListRecords()`: Added
* `Sdk.Llm.FineTuning.Create()`:
  * `request.Request.PiiMasking` Added
  * `response` Changed
* `Sdk.Llm.FineTuning.List()`: `response.Data[]` Changed
* `Sdk.Llm.FineTuning.Retrieve()`: `response` Changed
* `Sdk.Llm.FineTuning.Cancel()`: `response` Changed
* `Sdk.Llm.FineTuning.Pause()`: `response` Changed
* `Sdk.Llm.FineTuning.Resume()`: `response` Changed
* `Sdk.Llm.VectorStores.Create()`:
  * `request.Body.PiiMasking` Added
  * `response.PiiMasking` Added
* `Sdk.Llm.VectorStores.List()`: `response.Data[].PiiMasking` Added
* `Sdk.Llm.VectorStores.Get()`: `response.PiiMasking` Added
* `Sdk.Llm.VectorStores.Update()`:
  * `request.Body.PiiMasking` Added
  * `response.PiiMasking` Added
* `Sdk.Llm.VectorStores.CreateFile()`: `response.PiiMaskingSummary` Added
* `Sdk.Llm.VectorStores.ListFiles()`: `response.Data[].PiiMaskingSummary` Added
* `Sdk.Llm.VectorStores.GetFile()`: `response.PiiMaskingSummary` Added
* `Sdk.Llm.VectorStores.UpdateFile()`: `response.PiiMaskingSummary` Added
* `Sdk.Llm.VectorStores.ListFilesInBatch()`: `response.Data[].PiiMaskingSummary` Added
* `Sdk.Guardrails.GetGuardrails()`: `response` Changed
* `Sdk.Guardrails.UpdateGuardrails()`:
  * `request.Body.Guardrails[].union(pii)` Added
  * `response.Guardrails[].union(pii)` Added
* `Sdk.Guardrails.ListGuardrailsPolicies()`: `response` Changed
* `Sdk.Guardrails.TestGuardrails()`: `response` Changed
* `Sdk.Guardrails.GetClusterDefaultGuardrails()`: `response.Guardrails[].union(pii)` Added
* `Sdk.Guardrails.UpdateClusterDefaultGuardrails()`:
  * `request.Request.Guardrails[].union(pii)` Added
  * `response.Guardrails[].union(pii)` Added
* `Sdk.Guardrails.ResetClusterDefaultGuardrails()`: `response.Guardrails[].union(pii)` Added
* `Sdk.Guardrails.GetGuardrailsResourcePolicy()`: `response.Policy.Guardrails[].union(pii)` Added
* `Sdk.Guardrails.UpdateGuardrailsResourcePolicy()`:
  * `request.Request.Guardrails[].union(pii)` Added
  * `response.Policy.Guardrails[].union(pii)` Added

## v0.3.2 — 2026-12-02
### Other changes
* `Sdk.Llm.Conversations.Create()`: `request.Body.Items[]` Changed
* `Sdk.Llm.Conversations.ListItems()`: `response.Data[]` Changed
* `Sdk.Llm.Conversations.CreateItems()`:
  * `request.Body.Items[]` Changed
  * `response.Data[]` Changed
* `Sdk.Llm.Conversations.GetItem()`: `response` Changed
* `Sdk.Llm.Responses.Create()`:
  * `request.Body.Input.union(Array<Item>)[]` Changed
  * `response` Changed
* `Sdk.Llm.Responses.List()`: `response.Data[].Instructions.union(Array<Item>)[]` Changed
* `Sdk.Llm.Responses.Get()`: `response` Changed
* `Sdk.Llm.Responses.Update()`: `response.Instructions.union(Array<Item>)[]` Changed
* `Sdk.Llm.Responses.Cancel()`: `response.Instructions.union(Array<Item>)[]` Changed
* `Sdk.Llm.Responses.ListInputItems()`: `response.Data[]` Changed
* `Sdk.Llm.Responses.Compact()`:
  * `request.Body.Input.union(Array<Item>)[]` Changed
  * `response.Output[]` Changed
* `Sdk.Llm.VectorStores.Search()`: `response.Data[].PageNumber` Added

## v0.3.1 — 2026-12-02
No SDK method changes.

## v0.3.0 — 2026-12-02
### ⚠️ Breaking changes
* `Sdk.Llm.Feedback.ExportCompletionFeedback()`: `request` Changed
* `Sdk.Llm.Feedback.ExportResponseFeedback()`: `request` Changed
### Other changes
* `Sdk.Llm.Feedback.GetResponseFeedbackStats()`: Added
* `Sdk.Llm.Feedback.GetCompletionFeedbackStats()`: Added
* `Sdk.Llm.Feedback.ListCompletionFeedback()`:
  * `request.Request` Changed
  * `response.Data[].AgentId` Added
* `Sdk.Llm.Feedback.ListResponseFeedback()`:
  * `request.Request` Changed
  * `response.Data[].AgentId` Added

## v0.2.0 — 2026-12-02
### ⚠️ Breaking changes
* `Sdk.Llm.Evals.CreateSuite()`: `request.Body.Manifest.Tasks[].Grader` Changed
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `request.Body.Manifest.Tasks[].Grader` Changed
### Other changes
* `Sdk.Llm.Evals.ListBuiltinEvaluators()`: Added
* `Sdk.Llm.Evals.ListSamples()`: `response.Data[].CandidateTrace` Changed

## v0.1.96 — 2026-12-01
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

## v0.1.95 — 2026-12-01
### Other changes
* `Sdk.Llm.HttpRequests.Send()`: `request.Body` Changed

## v0.1.94 — 2026-12-01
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

## v0.1.93 — 2026-12-01
### Other changes
* `Sdk.Llm.Evals.GetRedTeamCatalog()`: Added
* `Sdk.Llm.Evals.CreateRedTeamSuite()`: Added
* `Sdk.Llm.Evals.CreateSuite()`: `request.Body.Manifest.Tasks[]` Changed
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `request.Body.Manifest.Tasks[]` Changed
* `Sdk.Llm.Evals.ListSamples()`: `response.Data[].CandidateTrace` Added
* `Sdk.Llm.Evals.CreateSchedule()`:
  * `request.Body.TriggerMode` Added
  * `response` Changed
* `Sdk.Llm.Evals.ListSchedules()`: `response.Data[]` Changed
* `Sdk.Llm.Evals.GetSchedule()`: `response` Changed
* `Sdk.Llm.Evals.UpdateSchedule()`:
  * `request.Body.TriggerMode` Added
  * `response` Changed
* `Sdk.Llm.Evals.TriggerSchedule()`: `response` Changed

## v0.1.92 — 2026-11-30
### Other changes
* `Sdk.Auth.Orgs.ListRoles()`: Added
* `Sdk.Auth.Orgs.CreateRole()`: Added
* `Sdk.Auth.Orgs.UpdateRole()`: Added
* `Sdk.Auth.Orgs.DeleteRole()`: Added
* `Sdk.Auth.Orgs.SetMemberRoles()`: Added
* `Sdk.Auth.Orgs.GetMe()`: Added
* `Sdk.Auth.Orgs.ListMembers()`: `response.Members[]` Changed
* `Sdk.Auth.Orgs.UpdateMember()`: `response.Member` Changed

## v0.1.91 — 2026-11-30
### Other changes
* `Sdk.Llm.Audio.Transcribe()`: Added
