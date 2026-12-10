# Changelog

## v0.25.0 — 2026-12-10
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
* `Sdk.Auth.Orgs.UpdateQuota()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.ListOrgs()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CancelRun()`: `request.xAppId` Added
* `Sdk.Llm.Evals.RerunFailedSamples()`: `request.xAppId` Added
* `Sdk.Llm.Evals.RetryFailedRun()`: `request.xAppId` Added
* `Sdk.Llm.Evals.GetRunOverview()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListSamples()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetSampleAudio()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetSampleTrajectory()`: `request.XAppId` Added
* `Sdk.Llm.Evals.UploadSampleTrajectory()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetArtifacts()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ImportAgentRun()`: `request.xAppId` Added
* `Sdk.Llm.Evals.AppendAgentTrials()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ImportHistoricalResults()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateSchedule()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListSchedules()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetSchedule()`: `request.xAppId` Added
* `Sdk.Llm.Evals.UpdateSchedule()`: `request.xAppId` Added
* `Sdk.Llm.Evals.DeleteSchedule()`: `request.xAppId` Added
* `Sdk.Llm.Evals.TriggerSchedule()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListScheduleRuns()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.CreateCompletionFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.ListCompletionFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.GetCompletionFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.UpdateCompletionFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.BatchGetCompletionFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.CreateResponseFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.ListResponseFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.GetResponseFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.UpdateResponseFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.BatchGetResponseFeedback()`: `request.xAppId` Added
* `Sdk.Llm.Feedback.ExportCompletionFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.ExportResponseFeedback()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.GetResponseFeedbackStats()`: `request.XAppId` Added
* `Sdk.Llm.Feedback.GetCompletionFeedbackStats()`: `request.XAppId` Added
* `Sdk.Llm.Files.Upload()`: `request.xAppId` Added
* `Sdk.Llm.Files.List()`: `request.XAppId` Added
* `Sdk.Llm.Files.Get()`: `request.xAppId` Added
* `Sdk.Llm.Files.Delete()`: `request.xAppId` Added
* `Sdk.Llm.Files.Content()`: `request.xAppId` Added
* `Sdk.Llm.Files.ListPermissions()`: `request.xAppId` Added
* `Sdk.Llm.Files.CreatePermission()`: `request.xAppId` Added
* `Sdk.Llm.Files.GetPermission()`: `request.xAppId` Added
* `Sdk.Llm.Files.DeletePermission()`: `request.xAppId` Added
* `Sdk.Llm.HttpRequests.Send()`: `request.xAppId` Added
* `Sdk.Llm.Images.Create()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.ListProjects()`: `request.XAppId` Added
* `Sdk.Llm.Labelling.GetProject()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.AssignItems()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.GetQueue()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.GetReviewNext()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.CreateExport()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.ListExports()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetRun()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.GetExportSchemas()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.PublishExport()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.SaveLabel()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.SkipSlot()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.ExcludeItem()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.RestoreItem()`: `request.xAppId` Added
* `Sdk.Llm.Labelling.ReviewItem()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.CreateServer()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListRuns()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.GetServer()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.UpdateServer()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.DeleteServer()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.CreateCredential()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.ListCredentials()`: `request.XAppId` Added
* `Sdk.Llm.McpVault.DeleteCredential()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.TestServer()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.AuthorizeServerOAuth()`: `request.xAppId` Added
* `Sdk.Llm.McpVault.CompleteOAuth()`: `request.xAppId` Added
* `Sdk.Llm.MemoryStores.Create()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateRun()`: `request.xAppId` Added
* `Sdk.Llm.MemoryStores.Get()`: `request.xAppId` Added
* `Sdk.Llm.MemoryStores.Update()`: `request.xAppId` Added
* `Sdk.Llm.MemoryStores.Delete()`: `request.xAppId` Added
* `Sdk.Llm.MemoryStores.CreateEntry()`: `request.xAppId` Added
* `Sdk.Llm.MemoryStores.ListEntries()`: `request.XAppId` Added
* `Sdk.Llm.MemoryStores.GetEntry()`: `request.xAppId` Added
* `Sdk.Llm.Evals.MeasureSuiteTokens()`: `request.xAppId` Added
* `Sdk.Llm.Evals.EvaluateQualityMonitor()`: `request.xAppId` Added
* `Sdk.Llm.Models.List()`: `request.xAppId` Added
* `Sdk.Llm.Models.Get()`: `request.xAppId` Added
* `Sdk.Llm.Evals.GetSuiteLeaderboard()`: `request.XAppId` Added
* `Sdk.Llm.Models.ListEffectivePrices()`: `request.xAppId` Added
* `Sdk.Llm.Prompts.Create()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListSuiteLeaderboardRuns()`: `request.XAppId` Added
* `Sdk.Llm.Evals.DeleteSuiteShare()`: `request.xAppId` Added
* `Sdk.Llm.Prompts.Update()`: `request.xAppId` Added
* `Sdk.Llm.Prompts.Delete()`: `request.xAppId` Added
* `Sdk.Llm.Prompts.CreateVersion()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateSuiteShare()`: `request.xAppId` Added
* `Sdk.Llm.Prompts.GetVersion()`: `request.xAppId` Added
* `Sdk.Llm.Prompts.Rollback()`: `request.xAppId` Added
* `Sdk.Llm.Responses.Create()`: `request.xAppId` Added
* `Sdk.Llm.Responses.List()`: `request.XAppId` Added
* `Sdk.Llm.Responses.Get()`: `request.XAppId` Added
* `Sdk.Llm.Responses.Update()`: `request.xAppId` Added
* `Sdk.Llm.Responses.Delete()`: `request.xAppId` Added
* `Sdk.Llm.Responses.Cancel()`: `request.xAppId` Added
* `Sdk.Llm.Responses.Wake()`: `request.xAppId` Added
* `Sdk.Llm.Responses.ListInputItems()`: `request.XAppId` Added
* `Sdk.Llm.Responses.Compact()`: `request.xAppId` Added
* `Sdk.Llm.Responses.ListPermissions()`: `request.xAppId` Added
* `Sdk.Llm.Responses.CreatePermission()`: `request.xAppId` Added
* `Sdk.Llm.Responses.GetPermission()`: `request.xAppId` Added
* `Sdk.Llm.Responses.DeletePermission()`: `request.xAppId` Added
* `Sdk.Llm.Secrets.Create()`: `request.xAppId` Added
* `Sdk.Llm.Secrets.List()`: `request.XAppId` Added
* `Sdk.Llm.Secrets.Get()`: `request.xAppId` Added
* `Sdk.Llm.Secrets.Update()`: `request.xAppId` Added
* `Sdk.Llm.Secrets.Delete()`: `request.xAppId` Added
* `Sdk.Llm.Speech.Transcribe()`: `request.XAppId` Added
* `Sdk.Llm.Speech.Speak()`: `request.xAppId` Added
* `Sdk.Llm.Speech.SpeakStreaming()`: `request.xAppId` Added
* `Sdk.Llm.Speech.LivekitToken()`: `request.xAppId` Added
* `Sdk.Llm.Speech.ListTtsHistory()`: `request.XAppId` Added
* `Sdk.Llm.Speech.GetTtsHistory()`: `request.xAppId` Added
* `Sdk.Llm.Speech.DeleteTtsHistory()`: `request.xAppId` Added
* `Sdk.Llm.Speech.GetTtsHistoryContent()`: `request.xAppId` Added
* `Sdk.Llm.Speech.ListTranscriptionHistory()`: `request.XAppId` Added
* `Sdk.Llm.Speech.GetTranscriptionHistory()`: `request.xAppId` Added
* `Sdk.Llm.Speech.DeleteTranscriptionHistory()`: `request.xAppId` Added
* `Sdk.Llm.Speech.GetTranscriptionHistoryContent()`: `request.xAppId` Added
* `Sdk.Llm.Usage.Completions()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Responses()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Conversations()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Embeddings()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Rerank()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Decisions()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Extract()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Classify()`: `request.XAppId` Added
* `Sdk.Llm.Usage.VectorStores()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Files()`: `request.XAppId` Added
* `Sdk.Llm.Usage.Costs()`: `request.XAppId` Added
* `Sdk.Llm.Classify.Classify()`: `request.xAppId` Added
* `Sdk.Llm.Extract.Extract()`: `request.xAppId` Added
* `Sdk.Llm.Extract.CreateSchema()`: `request.xAppId` Added
* `Sdk.Llm.Extract.GetSchema()`: `request.xAppId` Added
* `Sdk.Llm.Extract.UpdateSchema()`: `request.xAppId` Added
* `Sdk.Llm.Extract.DeleteSchema()`: `request.xAppId` Added
* `Sdk.Llm.Extract.ExtractWithSchema()`: `request.xAppId` Added
* `Sdk.Llm.Skills.Create()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListSuiteShares()`: `request.xAppId` Added
* `Sdk.Llm.Skills.Get()`: `request.xAppId` Added
* `Sdk.Llm.Skills.Update()`: `request.xAppId` Added
* `Sdk.Llm.Skills.Delete()`: `request.xAppId` Added
* `Sdk.Llm.Skills.Content()`: `request.xAppId` Added
* `Sdk.Llm.Skills.CreateVersion()`: `request.xAppId` Added
* `Sdk.Llm.Skills.ListVersions()`: `request.XAppId` Added
* `Sdk.Llm.Skills.GetVersion()`: `request.xAppId` Added
* `Sdk.Llm.Skills.DeleteVersion()`: `request.xAppId` Added
* `Sdk.Llm.Skills.VersionContent()`: `request.xAppId` Added
* `Sdk.Llm.Skills.ListPreconfigured()`: `request.xAppId` Added
* `Sdk.Llm.Skills.ListPermissions()`: `request.xAppId` Added
* `Sdk.Llm.Skills.CreatePermission()`: `request.xAppId` Added
* `Sdk.Llm.Skills.GetPermission()`: `request.xAppId` Added
* `Sdk.Llm.Skills.DeletePermission()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Create()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.List()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Get()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Update()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Delete()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Search()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.CreateFile()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.ListFiles()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetSuiteVersion()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateSuiteVersion()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.DeleteFile()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.GetFileContent()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.CreateFileBatch()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.GetFileBatch()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.CancelFileBatch()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.ListFilesInBatch()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.ListPermissions()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.CreatePermission()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.GetPermission()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.DeletePermission()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Create()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.List()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Get()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Update()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Delete()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Sync()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Link()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Unlink()`: `request.xAppId` Added
* `Sdk.Llm.VectorStores.Connectors.ListRuns()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.GetRun()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.ListObjects()`: `request.XAppId` Added
* `Sdk.Llm.VectorStores.Connectors.Browse()`: `request.XAppId` Added
* `Sdk.Guardrails.GetGuardrails()`: `request.xAppId` Added
* `Sdk.Guardrails.UpdateGuardrails()`: `request.xAppId` Added
* `Sdk.Guardrails.DeleteGuardrails()`: `request.xAppId` Added
* `Sdk.Guardrails.ListGuardrailsPolicies()`: `request.xAppId` Added
* `Sdk.Guardrails.TestGuardrails()`: `request.xAppId` Added
* `Sdk.Guardrails.GetGuardrailsResourcePolicy()`: `request.xAppId` Added
* `Sdk.ToolPolicy.ListToolApprovals()`: `request.XAppId` Added
* `Sdk.ToolPolicy.CountToolApprovals()`: `request.xAppId` Added
* `Sdk.ToolPolicy.GetToolApproval()`: `request.xAppId` Added
* `Sdk.ToolPolicy.DecideToolApproval()`: `request.xAppId` Added
* `Sdk.ToolPolicy.GetToolPolicy()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.AddMember()`: `request.xAppId` Added
* `Sdk.Llm.Evals.DeleteSuite()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.ListInvitationHistory()`: `request.XAppId` Added
* `Sdk.Auth.Orgs.InviteMember()`: `request.xAppId` Added
* `Sdk.Llm.Evals.UpdateSuite()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.RemoveMember()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.ListRoles()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.CreateRole()`: `request.xAppId` Added
* `Sdk.Llm.Evals.GetSuite()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.DeleteRole()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateSuite()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.GetMe()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.GetSsoPolicy()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.UpdateSsoPolicy()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.GetById()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.Update()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.GetQuota()`: `request.xAppId` Added
* `Sdk.Llm.Audio.Transcribe()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.GetRateLimit()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.UpdateRateLimit()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.GetInboundRules()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.UpdateInboundRules()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.GetServicedBy()`: `request.xAppId` Added
* `Sdk.Auth.Orgs.UpdateServicedBy()`: `request.xAppId` Added
* `Sdk.Auth.Teams.GetNetworkPolicyAccess()`: `request.xAppId` Added
* `Sdk.Auth.Teams.Create()`: `request.xAppId` Added
* `Sdk.Auth.Teams.List()`: `request.xAppId` Added
* `Sdk.Auth.Teams.Get()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateRedTeamSuite()`: `request.xAppId` Added
* `Sdk.Auth.Teams.Delete()`: `request.xAppId` Added
* `Sdk.Llm.Evals.GetRedTeamCatalog()`: `request.xAppId` Added
* `Sdk.Auth.Teams.ListMembers()`: `request.xAppId` Added
* `Sdk.Auth.Teams.UpdateMember()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListBuiltinEvaluators()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitorAlerts()`: `request.XAppId` Added
* `Sdk.Auth.Teams.ListGroups()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitorSamples()`: `request.XAppId` Added
* `Sdk.Auth.ApiKeys.Create()`: `request.xAppId` Added
* `Sdk.Auth.ApiKeys.List()`: `request.xAppId` Added
* `Sdk.Auth.ApiKeys.Update()`: `request.xAppId` Added
* `Sdk.Auth.ApiKeys.Regenerate()`: `request.xAppId` Added
* `Sdk.Auth.ApiKeys.Delete()`: `request.xAppId` Added
* `Sdk.Auth.ApiKeys.ExchangeToken()`: `request.xAppId` Added
* `Sdk.Auth.Groups.Create()`: `request.xAppId` Added
* `Sdk.Auth.Groups.List()`: `request.xAppId` Added
* `Sdk.Auth.Groups.Get()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.RefreshRepositories()`: `request.xAppId` Added
* `Sdk.Llm.Evals.DeleteRun()`: `request.xAppId` Added
* `Sdk.Llm.MemoryStores.DeleteEntry()`: `request.XAppId` Added
* `Sdk.Auth.Groups.ListUsers()`: `request.xAppId` Added
* `Sdk.Llm.Evals.DeleteQualityMonitor()`: `request.xAppId` Added
* `Sdk.Auth.ServiceAccounts.Create()`: `request.xAppId` Added
* `Sdk.Auth.ServiceAccounts.List()`: `request.xAppId` Added
* `Sdk.Llm.Evals.UpdateQualityMonitor()`: `request.xAppId` Added
* `Sdk.Auth.ServiceAccounts.Get()`: `request.xAppId` Added
* `Sdk.Auth.ServiceAccounts.Delete()`: `request.xAppId` Added
* `Sdk.Auth.ServiceAccounts.ListApiKeys()`: `request.xAppId` Added
* `Sdk.Auth.ServiceAccounts.UpdateApiKey()`: `request.XAppId` Added
* `Sdk.Llm.Evals.GetQualityMonitor()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateQualityMonitor()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.CreateInvite()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.ListInvites()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.UpdateInvite()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.RevokeInvite()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.CreateOrg()`: `request.xAppId` Added
* `Sdk.Auth.Groups.Delete()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.GetOrg()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.DeleteOrg()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.AddOrgMember()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.InviteOrgMembers()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.SuspendOrg()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.UnsuspendOrg()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.RequestOwnerKeyRecovery()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.ListOwnerKeyRecoveries()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.GetOwnerKeyRecovery()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.ApproveOwnerKeyRecovery()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.RejectOwnerKeyRecovery()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.InviteInfo()`: `request.xAppId` Added
* `Sdk.Auth.Cluster.AcceptInvite()`: `request.xAppId` Added
* `Sdk.Auth.Oauth.GetClientConfiguration()`: `request.xAppId` Added
* `Sdk.Auth.Oauth.GetContext()`: `request.xAppId` Added
* `Sdk.Auth.ApiKey.GetJwtFromKey()`: `request.xAppId` Added
* `Sdk.Session.GetPendingInvitation()`: `request.xAppId` Added
* `Sdk.Session.ExchangeSessionToken()`: `request.xAppId` Added
* `Sdk.Sandbox.Create()`: `request.xAppId` Added
* `Sdk.Sandbox.List()`: `request.xAppId` Added
* `Sdk.Sandbox.Get()`: `request.xAppId` Added
* `Sdk.Sandbox.GetBrowserUrl()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitors()`: `request.XAppId` Added
* `Sdk.Sandbox.ProxyBrowserPortRequest()`: `request.XAppId` Added
* `Sdk.Sandbox.RunCommand()`: `request.xAppId` Added
* `Sdk.Sandbox.RunCode()`: `request.xAppId` Added
* `Sdk.Sandbox.Terminate()`: `request.xAppId` Added
* `Sdk.Sandbox.GetWorkspace()`: `request.xAppId` Added
* `Sdk.Llm.Evals.ListQualityMonitorEvaluators()`: `request.xAppId` Added
* `Sdk.Sandbox.UploadFile()`: `request.XAppId` Added
* `Sdk.Llm.Evals.ListErrorAnalyzers()`: `request.xAppId` Added
* `Sdk.Llm.Evals.DeleteErrorAnalysis()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.CreateAuthorizationIntent()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.Connect()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.GetConnection()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.Disconnect()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.ListRepositories()`: `request.xAppId` Added
* `Sdk.Llm.Evals.RecalibrateQualityMonitor()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.ResolveReference()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.CloneRepository()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.ListSessionRepositories()`: `request.xAppId` Added
* `Sdk.Llm.Evals.GetErrorAnalysis()`: `request.xAppId` Added
* `Sdk.Llm.Evals.CreateErrorAnalysis()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.Push()`: `request.xAppId` Added
* `Sdk.Sandbox.Github.CreateOrUpdatePullRequest()`: `request.xAppId` Added
* `Sdk.Sandbox.NetworkPolicies.Effective()`: `request.xAppId` Added
* `Sdk.Llm.Embeddings.Embed()`: `request.xAppId` Added
* `Sdk.Llm.Embeddings.ListModels()`: `request.xAppId` Added
* `Sdk.Sandbox.ResourcePolicies.Set()`: `request.XAppId` Added
* `Sdk.Sandbox.Environments.List()`: `request.xAppId` Added
* `Sdk.Sandbox.Environments.Create()`: `request.xAppId` Added
* `Sdk.Sandbox.Environments.Get()`: `request.xAppId` Added
* `Sdk.Sandbox.Environments.Update()`: `request.xAppId` Added
* `Sdk.Sandbox.Environments.Delete()`: `request.xAppId` Added
* `Sdk.Sandbox.Environments.RunSetup()`: `request.xAppId` Added
* `Sdk.Sandbox.Connectors.List()`: `request.xAppId` Added
* `Sdk.Sandbox.Connectors.CreateAuthorizationIntent()`: `request.xAppId` Added
* `Sdk.Sandbox.Connectors.Connect()`: `request.xAppId` Added
* `Sdk.Sandbox.Connectors.SetApiKey()`: `request.xAppId` Added
* `Sdk.Sandbox.Connectors.Disconnect()`: `request.xAppId` Added
* `Sdk.Sandbox.Connectors.ListTools()`: `request.xAppId` Added
* `Sdk.Sandbox.Connectors.SetTools()`: `request.xAppId` Added
* `Sdk.Usage.Sandbox()`: `request.XAppId` Added
* `Sdk.Usage.Costs()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.DeletePermission()`: `request.xAppId` Added
* `Sdk.Agents.CreateFunctionTool()`: `request.xAppId` Added
* `Sdk.Agents.GetFunctionTool()`: `request.xAppId` Added
* `Sdk.Agents.UpdateFunctionTool()`: `request.xAppId` Added
* `Sdk.Agents.DeleteFunctionTool()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.GetPermission()`: `request.xAppId` Added
* `Sdk.Agents.ImportOpenApiToolSet()`: `request.xAppId` Added
* `Sdk.Agents.GetOpenApiToolSet()`: `request.xAppId` Added
* `Sdk.Agents.ReimportOpenApiToolSet()`: `request.xAppId` Added
* `Sdk.Agents.DeleteOpenApiToolSet()`: `request.xAppId` Added
* `Sdk.Agents.ListAgents()`: `request.XAppId` Added
* `Sdk.Agents.CreateAgent()`: `request.xAppId` Added
* `Sdk.Agents.GetAgent()`: `request.xAppId` Added
* `Sdk.Agents.UpdateAgent()`: `request.xAppId` Added
* `Sdk.Agents.DeleteAgent()`: `request.xAppId` Added
* `Sdk.Agents.RestoreAgent()`: `request.xAppId` Added
* `Sdk.Agents.ListAgentSecrets()`: `request.xAppId` Added
* `Sdk.Agents.CreateAgentSecret()`: `request.xAppId` Added
* `Sdk.Agents.GetAgentSecret()`: `request.xAppId` Added
* `Sdk.Agents.UpdateAgentSecret()`: `request.xAppId` Added
* `Sdk.Agents.DeleteAgentSecret()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.CreatePermission()`: `request.xAppId` Added
* `Sdk.AgentConnectors.CreateAgentConnector()`: `request.xAppId` Added
* `Sdk.AgentConnectors.SetupWhatsAppAppWebhook()`: `request.xAppId` Added
* `Sdk.AgentConnectors.SendAgentMessage()`: `request.xAppId` Added
* `Sdk.AgentConnectors.ReactToAgentChatMessage()`: `request.xAppId` Added
* `Sdk.AgentConnectors.GetAgentConnector()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.ListPermissions()`: `request.xAppId` Added
* `Sdk.AgentConnectors.DeleteAgentConnector()`: `request.xAppId` Added
* `Sdk.AgentConnectors.ActivateAgentConnector()`: `request.xAppId` Added
* `Sdk.AgentVersions.ListAgentVersions()`: `request.XAppId` Added
* `Sdk.AgentVersions.GetAgentVersion()`: `request.xAppId` Added
* `Sdk.AgentVersions.RollbackAgentVersion()`: `request.xAppId` Added
* `Sdk.AgentSchedules.ListAgentSchedules()`: `request.XAppId` Added
* `Sdk.AgentSchedules.CreateAgentSchedule()`: `request.xAppId` Added
* `Sdk.AgentSchedules.GetAgentSchedule()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.DeleteItem()`: `request.xAppId` Added
* `Sdk.AgentSchedules.DeleteAgentSchedule()`: `request.xAppId` Added
* `Sdk.AgentSchedules.PauseAgentSchedule()`: `request.xAppId` Added
* `Sdk.AgentSchedules.ResumeAgentSchedule()`: `request.xAppId` Added
* `Sdk.AgentRuns.ListAgentRuns()`: `request.XAppId` Added
* `Sdk.AgentRuns.CreateAgentRun()`: `request.xAppId` Added
* `Sdk.AgentRuns.CreateAgentHelperRun()`: `request.xAppId` Added
* `Sdk.AgentRuns.StreamAgentRunEvents()`: `request.xAppId` Added
* `Sdk.AgentRuns.CancelAgentRun()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.GetItem()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.DeleteItems()`: `request.xAppId` Added
* `Sdk.AgentRuns.ResumeAgentRunToolApproval()`: `request.xAppId` Added
* `Sdk.AgentRuns.GetAgentRun()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.CreateItems()`: `request.xAppId` Added
* `Sdk.ComputeCatalog.GetAccelerator()`: `request.xAppId` Added
* `Sdk.ComputeCatalog.ListComputeOffers()`: `request.XAppId` Added
* `Sdk.ComputeCatalog.ListComputeProviders()`: `request.xAppId` Added
* `Sdk.ComputeCatalog.CreateComputeQuote()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.ListItems()`: `request.XAppId` Added
* `Sdk.ComputeJobs.CreateJob()`: `request.xAppId` Added
* `Sdk.ComputeJobs.GetJob()`: `request.xAppId` Added
* `Sdk.ComputeJobs.ListJobEvents()`: `request.XAppId` Added
* `Sdk.ComputeJobs.ListJobInstances()`: `request.XAppId` Added
* `Sdk.ComputeJobs.ListJobLogs()`: `request.XAppId` Added
* `Sdk.ComputeJobs.TerminateJob()`: `request.xAppId` Added
* `Sdk.ComputePricing.GetPricing()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.Delete()`: `request.xAppId` Added
* `Sdk.ComputeSecrets.ListComputeSecrets()`: `request.xAppId` Added
* `Sdk.ComputeSecrets.CreateComputeSecret()`: `request.xAppId` Added
* `Sdk.ComputeSecrets.DeleteComputeSecret()`: `request.xAppId` Added
* `Sdk.ComputeSecrets.GetComputeSecret()`: `request.xAppId` Added
* `Sdk.ComputeSecrets.RotateComputeSecret()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.Update()`: `request.xAppId` Added
* `Sdk.ComputeServices.CreateService()`: `request.xAppId` Added
* `Sdk.ComputeServices.GetService()`: `request.xAppId` Added
* `Sdk.ComputeServices.ListServiceEvents()`: `request.XAppId` Added
* `Sdk.ComputeServices.ListServiceInstances()`: `request.XAppId` Added
* `Sdk.ComputeServices.ListServiceLogs()`: `request.XAppId` Added
* `Sdk.ComputeServices.UpdateServiceScaling()`: `request.XAppId` Added
* `Sdk.ComputeServices.TerminateService()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.Get()`: `request.xAppId` Added
* `Sdk.ComputeTenants.GetComputeTenant()`: `request.xAppId` Added
* `Sdk.ComputeTenants.PutComputeTenant()`: `request.xAppId` Added
* `Sdk.ComputeUsage.GetComputeUsage()`: `request.XAppId` Added
* `Sdk.Llm.Conversations.List()`: `request.XAppId` Added
* `Sdk.ComputeVolumes.CreateStandaloneVolume()`: `request.xAppId` Added
* `Sdk.ComputeVolumes.DeleteStandaloneVolume()`: `request.xAppId` Added
* `Sdk.ComputeVolumes.GetStandaloneVolume()`: `request.xAppId` Added
* `Sdk.ComputeVolumes.ListStandaloneVolumeAttachments()`: `request.XAppId` Added
* `Sdk.Repos.List()`: `request.xAppId` Added
* `Sdk.Repos.Create()`: `request.xAppId` Added
* `Sdk.Repos.Delete()`: `request.xAppId` Added
* `Sdk.Repos.Get()`: `request.xAppId` Added
* `Sdk.Llm.Conversations.Create()`: `request.xAppId` Added
* `Sdk.Repos.Tags.List()`: `request.xAppId` Added
* `Sdk.Llm.Chat.Stream()`: `request.xAppId` Added
* `Sdk.Tracking.Experiments.Create()`: `request.xAppId` Added
* `Sdk.Tracking.Experiments.Search()`: `request.xAppId` Added
* `Sdk.Tracking.Experiments.Get()`: `request.xAppId` Added
* `Sdk.Tracking.Experiments.GetByName()`: `request.xAppId` Added
* `Sdk.Tracking.Experiments.Delete()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.Create()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.Get()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.Search()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.Update()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.Delete()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.Restore()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.LogMetric()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.LogParameter()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.SetTag()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.DeleteTag()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.LogBatch()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.LogInputs()`: `request.xAppId` Added
* `Sdk.Tracking.Runs.GetMetricHistory()`: `request.XAppId` Added
* `Sdk.Analytics.Capture()`: `request.xAppId` Added
* `Sdk.Datasets.ListGenerators()`: `request.xAppId` Added
* `Sdk.Datasets.GetGenerator()`: `request.xAppId` Added
* `Sdk.Datasets.QuoteGenerator()`: `request.xAppId` Added
* `Sdk.Datasets.ListGenerations()`: `request.XAppId` Added
* `Sdk.Datasets.CreateGeneration()`: `request.xAppId` Added
* `Sdk.Datasets.GetGeneration()`: `request.xAppId` Added
* `Sdk.Datasets.GetGenerationLogs()`: `request.XAppId` Added
* `Sdk.Datasets.GetGenerationEvents()`: `request.xAppId` Added
* `Sdk.Datasets.CancelGeneration()`: `request.xAppId` Added
* `Sdk.Datasets.ListFormats()`: `request.xAppId` Added
* `Sdk.Datasets.GetFormat()`: `request.xAppId` Added
* `Sdk.Flags.List()`: `request.xAppId` Added
* `Sdk.Flags.Create()`: `request.xAppId` Added
* `Sdk.Flags.Delete()`: `request.xAppId` Added
* `Sdk.Flags.Get()`: `request.xAppId` Added
* `Sdk.Flags.Update()`: `request.xAppId` Added
* `Sdk.Flags.Archive()`: `request.xAppId` Added
* `Sdk.Flags.SetEnvironmentState()`: `request.XAppId` Added
* `Sdk.Flags.Unarchive()`: `request.xAppId` Added
* `Sdk.Flags.Projects.List()`: `request.xAppId` Added
* `Sdk.Flags.Projects.Create()`: `request.xAppId` Added
* `Sdk.Flags.Projects.Delete()`: `request.xAppId` Added
* `Sdk.Flags.Projects.Get()`: `request.xAppId` Added
* `Sdk.Flags.Projects.Update()`: `request.xAppId` Added
* `Sdk.Flags.Audit.List()`: `request.xAppId` Added
* `Sdk.Flags.Environments.List()`: `request.xAppId` Added
* `Sdk.Flags.Environments.Create()`: `request.xAppId` Added
* `Sdk.Flags.Environments.Delete()`: `request.xAppId` Added
* `Sdk.Flags.Environments.Update()`: `request.xAppId` Added
* `Sdk.Flags.Environments.Evaluate()`: `request.xAppId` Added
* `Sdk.Flags.Environments.EvaluateWithTraits()`: `request.xAppId` Added
* `Sdk.Flags.Environments.RevokeEvaluationKey()`: `request.xAppId` Added
* `Sdk.Flags.Environments.GenerateEvaluationKey()`: `request.xAppId` Added
* `Sdk.Status.Get()`: `request.xAppId` Added
* `Sdk.Status.Incidents.List()`: `request.XAppId` Added
* `Sdk.Status.Incidents.Get()`: `request.xAppId` Added
* `Sdk.Llm.Chat.CreateChat()`: `request.xAppId` Added
* `Sdk.Support.Cases.Create()`: `request.xAppId` Added
* `Sdk.Support.Cases.Get()`: `request.xAppId` Added
* `Sdk.Support.Cases.Comment()`: `request.xAppId` Added
* `Sdk.Support.Cases.Resolve()`: `request.xAppId` Added
* `Sdk.Audit.ExportCases()`: `request.XAppId` Added
* `Sdk.Llm.Batches.Cancel()`: `request.xAppId` Added
* `Sdk.Audit.VerifyCaseLedger()`: `request.xAppId` Added
* `Sdk.Audit.ExportRequests()`: `request.XAppId` Added
* `Sdk.Audit.ExportFindings()`: `request.XAppId` Added
* `Sdk.Audit.ExportFinding()`: `request.xAppId` Added
* `Sdk.Audit.GetExport()`: `request.xAppId` Added
* `Sdk.Audit.DownloadExport()`: `request.xAppId` Added
* `Sdk.Llm.Batches.Get()`: `request.xAppId` Added
* `Sdk.Gdpr.OrgExports.List()`: `request.xAppId` Added
* `Sdk.Gdpr.OrgExports.Create()`: `request.xAppId` Added
* `Sdk.Llm.Batches.List()`: `request.xAppId` Added
* `Sdk.Llm.Batches.Create()`: `request.xAppId` Added
* `Sdk.Gdpr.PrivacyRequests.List()`: `request.xAppId` Added
* `Sdk.Gdpr.PrivacyRequests.Create()`: `request.xAppId` Added
* `Sdk.Gdpr.PrivacyRequests.Get()`: `request.xAppId` Added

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
