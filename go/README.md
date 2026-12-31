# MKA1 Go SDK

Official Go SDK for the MKA1 API.

Use `github.com/MeetKai/mka1-sdks/go` to call MKA1 from Go.
Set the API server URL with `mka1.WithServerURL` when creating the client.

Full product and API documentation lives at [docs.mka1.com](https://docs.mka1.com).

<!-- Start Summary [summary] -->
## Summary

MKA1 API: The MKA1 API is a RESTful API that provides access to the MKA1 platform. Learn how to get started with the API and the TypeScript SDK [here](https://mka1.apidocumentation.com/guides/getting-started).
<!-- End Summary [summary] -->

<!-- Start Table of Contents [toc] -->
## Table of Contents
<!-- $toc-max-depth=2 -->
* [MKA1 Go SDK](#mka1-go-sdk)
  * [SDK Installation](#sdk-installation)
  * [SDK Example Usage](#sdk-example-usage)
  * [Authentication](#authentication)
  * [Available Resources and Operations](#available-resources-and-operations)
  * [Server-sent event streaming](#server-sent-event-streaming)
  * [Retries](#retries)
  * [Error Handling](#error-handling)
  * [Server Selection](#server-selection)
  * [Custom HTTP Client](#custom-http-client)
  * [Special Types](#special-types)
* [Development](#development)
  * [Maturity](#maturity)
  * [Contributions](#contributions)

<!-- End Table of Contents [toc] -->

<!-- Start SDK Installation [installation] -->
## SDK Installation

To add the SDK as a dependency to your project:
```bash
go get github.com/MeetKai/mka1-sdks/go
```
<!-- End SDK Installation [installation] -->

<!-- Start SDK Example Usage [usage] -->
## SDK Example Usage

### Example

```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Audit.GetRequestTrace(ctx, "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")
	if err != nil {
		log.Fatal(err)
	}
	if res.Object != nil {
		// handle response
	}
}

```
<!-- End SDK Example Usage [usage] -->

<!-- Start Authentication [security] -->
## Authentication

### Per-Client Security Schemes

This SDK supports the following security scheme globally:

| Name         | Type | Scheme      |
| ------------ | ---- | ----------- |
| `BearerAuth` | http | HTTP Bearer |

You can configure it using the `WithSecurity` option when initializing the SDK client instance. For example:
```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Audit.GetRequestTrace(ctx, "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")
	if err != nil {
		log.Fatal(err)
	}
	if res.Object != nil {
		// handle response
	}
}

```

### Per-Operation Security Schemes

Some operations in this SDK require the security scheme to be specified at the request level. For example:
```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New()

	res, err := s.Auth.Orgs.AddMember(ctx, operations.AddOrgMemberSecurity{}, "<id>", operations.AddOrgMemberRequestBody{
		Email: "Juwan_Gleichner@gmail.com",
	}, nil)
	if err != nil {
		log.Fatal(err)
	}
	if res.TwoHundredApplicationJSONObject != nil {
		// handle response
	}
}

```
<!-- End Authentication [security] -->

<!-- Start Available Resources and Operations [operations] -->
## Available Resources and Operations

<details open>
<summary>Available methods</summary>

### [AgentConnectors](docs/sdks/agentconnectors/README.md)

* [ListAgentConnectors](docs/sdks/agentconnectors/README.md#listagentconnectors) - List connectors for an agent
* [CreateAgentConnector](docs/sdks/agentconnectors/README.md#createagentconnector) - Create a connector
* [SetupWhatsAppAppWebhook](docs/sdks/agentconnectors/README.md#setupwhatsappappwebhook) - Set up a WhatsApp app webhook (Beta)
* [SendAgentMessage](docs/sdks/agentconnectors/README.md#sendagentmessage) - Post a message to a chat channel
* [MoveAgentConversation](docs/sdks/agentconnectors/README.md#moveagentconversation) - Move active personal conversation channel
* [ReactToAgentChatMessage](docs/sdks/agentconnectors/README.md#reacttoagentchatmessage) - React to the chat message being answered
* [GetAgentConnector](docs/sdks/agentconnectors/README.md#getagentconnector) - Retrieve a connector
* [UpdateAgentConnectorAccess](docs/sdks/agentconnectors/README.md#updateagentconnectoraccess) - Update a connector's access, setup limits, or setup credentials
* [DeleteAgentConnector](docs/sdks/agentconnectors/README.md#deleteagentconnector) - Delete a connector
* [ActivateAgentConnector](docs/sdks/agentconnectors/README.md#activateagentconnector) - Activate a connector
* [CreateSlackSetupLink](docs/sdks/agentconnectors/README.md#createslacksetuplink) - Create a personal Slack bot setup link

### [AgentRuns](docs/sdks/agentruns/README.md)

* [ListAgentRuns](docs/sdks/agentruns/README.md#listagentruns) - List runs for an agent
* [CreateAgentRun](docs/sdks/agentruns/README.md#createagentrun) - Start a saved agent run
* [CreateAgentHelperRun](docs/sdks/agentruns/README.md#createagenthelperrun) - Start a helper run
* [StreamAgentRunEvents](docs/sdks/agentruns/README.md#streamagentrunevents) - Stream agent run events
* [CancelAgentRun](docs/sdks/agentruns/README.md#cancelagentrun) - Cancel a saved-agent run
* [WakeAgentRun](docs/sdks/agentruns/README.md#wakeagentrun) - Wake a sleeping agent run
* [DecideAgentRunMcpApproval](docs/sdks/agentruns/README.md#decideagentrunmcpapproval) - Approve or deny a run's pending tool calls
* [ResumeAgentRunToolApproval](docs/sdks/agentruns/README.md#resumeagentruntoolapproval) - Continue a run after its approvers decided
* [GetAgentRunResponseID](docs/sdks/agentruns/README.md#getagentrunresponseid) - Look up the gateway response ID for a visible agent run
* [GetAgentRun](docs/sdks/agentruns/README.md#getagentrun) - Retrieve an agent run

### [AgentSchedules](docs/sdks/agentschedules/README.md)

* [ListAgentSchedules](docs/sdks/agentschedules/README.md#listagentschedules) - List schedules for an agent
* [CreateAgentSchedule](docs/sdks/agentschedules/README.md#createagentschedule) - Create an agent schedule
* [GetAgentSchedule](docs/sdks/agentschedules/README.md#getagentschedule) - Retrieve an agent schedule
* [UpdateAgentSchedule](docs/sdks/agentschedules/README.md#updateagentschedule) - Update an agent schedule
* [DeleteAgentSchedule](docs/sdks/agentschedules/README.md#deleteagentschedule) - Delete an agent schedule
* [PauseAgentSchedule](docs/sdks/agentschedules/README.md#pauseagentschedule) - Pause an agent schedule
* [ResumeAgentSchedule](docs/sdks/agentschedules/README.md#resumeagentschedule) - Resume an agent schedule

### [AgentTriggers](docs/sdks/agenttriggers/README.md)

* [ListAgentTriggers](docs/sdks/agenttriggers/README.md#listagenttriggers) - List webhook triggers for an agent
* [CreateAgentTrigger](docs/sdks/agenttriggers/README.md#createagenttrigger) - Create a webhook trigger
* [GetAgentTrigger](docs/sdks/agenttriggers/README.md#getagenttrigger) - Retrieve a webhook trigger
* [UpdateAgentTrigger](docs/sdks/agenttriggers/README.md#updateagenttrigger) - Update a webhook trigger
* [DeleteAgentTrigger](docs/sdks/agenttriggers/README.md#deleteagenttrigger) - Delete a webhook trigger
* [PauseAgentTrigger](docs/sdks/agenttriggers/README.md#pauseagenttrigger) - Pause a webhook trigger
* [ResumeAgentTrigger](docs/sdks/agenttriggers/README.md#resumeagenttrigger) - Resume a webhook trigger
* [RotateAgentTriggerSecret](docs/sdks/agenttriggers/README.md#rotateagenttriggersecret) - Replace a webhook trigger's secret

### [AgentVersions](docs/sdks/agentversions/README.md)

* [ListAgentVersions](docs/sdks/agentversions/README.md#listagentversions) - List agent versions
* [GetAgentVersion](docs/sdks/agentversions/README.md#getagentversion) - Retrieve an agent version
* [RollbackAgentVersion](docs/sdks/agentversions/README.md#rollbackagentversion) - Roll back an agent to a version

### [Agents](docs/sdks/agents/README.md)

* [ListFunctionToolVersions](docs/sdks/agents/README.md#listfunctiontoolversions) - List function tool versions
* [RestoreFunctionToolVersion](docs/sdks/agents/README.md#restorefunctiontoolversion) - Restore a function tool version
* [ListFunctionTools](docs/sdks/agents/README.md#listfunctiontools) - List reusable function tools
* [CreateFunctionTool](docs/sdks/agents/README.md#createfunctiontool) - Create a reusable function tool
* [GetFunctionTool](docs/sdks/agents/README.md#getfunctiontool) - Get a reusable function tool
* [UpdateFunctionTool](docs/sdks/agents/README.md#updatefunctiontool) - Replace a reusable function definition
* [DeleteFunctionTool](docs/sdks/agents/README.md#deletefunctiontool) - Delete a reusable function tool
* [ListOpenAPIToolSetVersions](docs/sdks/agents/README.md#listopenapitoolsetversions) - List OpenAPI tool set versions
* [RestoreOpenAPIToolSetVersion](docs/sdks/agents/README.md#restoreopenapitoolsetversion) - Restore an OpenAPI tool set version
* [ListOpenAPIToolSets](docs/sdks/agents/README.md#listopenapitoolsets) - List imported OpenAPI tool sets
* [ImportOpenAPIToolSet](docs/sdks/agents/README.md#importopenapitoolset) - Import an OpenAPI document as a tool set
* [GetOpenAPIToolSet](docs/sdks/agents/README.md#getopenapitoolset) - Get an imported OpenAPI tool set
* [ReimportOpenAPIToolSet](docs/sdks/agents/README.md#reimportopenapitoolset) - Replace an OpenAPI tool set with a new import
* [DeleteOpenAPIToolSet](docs/sdks/agents/README.md#deleteopenapitoolset) - Delete an OpenAPI tool set
* [ListAgentPermissions](docs/sdks/agents/README.md#listagentpermissions) - List who an agent is shared with
* [CreateAgentPermission](docs/sdks/agents/README.md#createagentpermission) - Share an agent
* [DeleteAgentPermission](docs/sdks/agents/README.md#deleteagentpermission) - Stop sharing an agent with one person, end user or team
* [ListFunctionToolPermissions](docs/sdks/agents/README.md#listfunctiontoolpermissions) - List who a function tool is shared with
* [CreateFunctionToolPermission](docs/sdks/agents/README.md#createfunctiontoolpermission) - Share a function tool
* [DeleteFunctionToolPermission](docs/sdks/agents/README.md#deletefunctiontoolpermission) - Stop sharing a function tool with one person, end user or team
* [ListOpenAPIToolSetPermissions](docs/sdks/agents/README.md#listopenapitoolsetpermissions) - List who an OpenAPI tool set is shared with
* [CreateOpenAPIToolSetPermission](docs/sdks/agents/README.md#createopenapitoolsetpermission) - Share an OpenAPI tool set
* [DeleteOpenAPIToolSetPermission](docs/sdks/agents/README.md#deleteopenapitoolsetpermission) - Stop sharing an OpenAPI tool set with one person, end user or team
* [ListAgentInventory](docs/sdks/agents/README.md#listagentinventory) - List the organization's agents and models with their governance
* [AssignAgentInventoryGovernance](docs/sdks/agents/README.md#assignagentinventorygovernance) - Set the owner, card, status and next review date of an agent or model
* [ListAgents](docs/sdks/agents/README.md#listagents) - List agents
* [CreateAgent](docs/sdks/agents/README.md#createagent) - Create an agent
* [GetAgent](docs/sdks/agents/README.md#getagent) - Retrieve an agent
* [UpdateAgent](docs/sdks/agents/README.md#updateagent) - Update an agent
* [DeleteAgent](docs/sdks/agents/README.md#deleteagent) - Soft-delete an agent
* [RestoreAgent](docs/sdks/agents/README.md#restoreagent) - Restore a soft-deleted agent
* [ListAgentSecrets](docs/sdks/agents/README.md#listagentsecrets) - List an agent's own secrets
* [CreateAgentSecret](docs/sdks/agents/README.md#createagentsecret) - Store a secret for an agent
* [GetAgentSecret](docs/sdks/agents/README.md#getagentsecret) - Retrieve one of an agent's secrets
* [UpdateAgentSecret](docs/sdks/agents/README.md#updateagentsecret) - Update or rotate one of an agent's secrets
* [DeleteAgentSecret](docs/sdks/agents/README.md#deleteagentsecret) - Delete one of an agent's secrets

### [Analytics](docs/sdks/analytics/README.md)

* [Capture](docs/sdks/analytics/README.md#capture) - Durably accept a batch of events
* [Query](docs/sdks/analytics/README.md#query) - Query event counts or unique visitors

#### [Analytics.Events](docs/sdks/events/README.md)

* [Search](docs/sdks/events/README.md#search) - Search events in a time range

#### [Analytics.Keys](docs/sdks/keys/README.md)

* [Create](docs/sdks/keys/README.md#create) - Create a capture key and return its secret once
* [List](docs/sdks/keys/README.md#list) - List capture key metadata
* [Revoke](docs/sdks/keys/README.md#revoke) - Revoke a capture key

#### [Analytics.Projects](docs/sdks/analyticsprojects/README.md)

* [Create](docs/sdks/analyticsprojects/README.md#create) - Create an analytics project
* [List](docs/sdks/analyticsprojects/README.md#list) - List accessible analytics projects
* [Get](docs/sdks/analyticsprojects/README.md#get) - Get an analytics project
* [Update](docs/sdks/analyticsprojects/README.md#update) - Rename an active analytics project
* [Archive](docs/sdks/analyticsprojects/README.md#archive) - Archive an analytics project

#### [Analytics.Visitors](docs/sdks/visitors/README.md)

* [Search](docs/sdks/visitors/README.md#search) - Search visitors in a time range

### [Audit](docs/sdks/audit/README.md)

* [ListChanges](docs/sdks/audit/README.md#listchanges) - List configuration changes
* [ExportChanges](docs/sdks/audit/README.md#exportchanges) - Export configuration changes
* [ListSecurityEvents](docs/sdks/audit/README.md#listsecurityevents) - List runtime security events
* [ExportSecurityEvents](docs/sdks/audit/README.md#exportsecurityevents) - Export runtime security events
* [ListStreams](docs/sdks/audit/README.md#liststreams) - List audit streams
* [CreateStream](docs/sdks/audit/README.md#createstream) - Create an audit stream
* [GetStream](docs/sdks/audit/README.md#getstream) - Get an audit stream
* [UpdateStream](docs/sdks/audit/README.md#updatestream) - Update an audit stream
* [DeleteStream](docs/sdks/audit/README.md#deletestream) - Delete an audit stream
* [TestStream](docs/sdks/audit/README.md#teststream) - Test an audit stream
* [ExportCases](docs/sdks/audit/README.md#exportcases) - Export audit cases
* [ExportCase](docs/sdks/audit/README.md#exportcase) - Export one audit case
* [VerifyCaseLedger](docs/sdks/audit/README.md#verifycaseledger) - Verify a case's ledger
* [ExportRequests](docs/sdks/audit/README.md#exportrequests) - Export gateway requests
* [ExportFindings](docs/sdks/audit/README.md#exportfindings) - Export misuse findings
* [ExportFinding](docs/sdks/audit/README.md#exportfinding) - Export one misuse finding
* [GetExport](docs/sdks/audit/README.md#getexport) - Get a queued export
* [DownloadExport](docs/sdks/audit/README.md#downloadexport) - Download a queued export

#### [Audit.Metrics](docs/sdks/metrics/README.md)

* [Inference](docs/sdks/metrics/README.md#inference) - Get inference metrics

### [~~Auth.ApiKey~~](docs/sdks/apikey/README.md)

* [~~GetJwtFromKey~~](docs/sdks/apikey/README.md#getjwtfromkey) - Exchange API key for a JWT token (legacy) :warning: **Deprecated** Use [ExchangeToken](docs/sdks/apikeys/README.md#exchangetoken) instead.

### [Auth.ApiKeys](docs/sdks/apikeys/README.md)

* [Create](docs/sdks/apikeys/README.md#create) - Mint a scoped API key
* [List](docs/sdks/apikeys/README.md#list) - List scoped API keys
* [Update](docs/sdks/apikeys/README.md#update) - Update a scoped API key
* [Regenerate](docs/sdks/apikeys/README.md#regenerate) - Rotate a scoped API key's secret
* [Delete](docs/sdks/apikeys/README.md#delete) - Delete a scoped API key
* [ExchangeToken](docs/sdks/apikeys/README.md#exchangetoken) - Exchange API key for a JWT token

### [Auth.Apps](docs/sdks/apps/README.md)

* [List](docs/sdks/apps/README.md#list) - List the OAuth apps an organization registered
* [Create](docs/sdks/apps/README.md#create) - Register an OAuth app
* [Get](docs/sdks/apps/README.md#get) - Get an OAuth app the organization registered
* [Update](docs/sdks/apps/README.md#update) - Change an OAuth app
* [Delete](docs/sdks/apps/README.md#delete) - Delete an OAuth app
* [Submit](docs/sdks/apps/README.md#submit) - Submit an OAuth app for review
* [RotateSecret](docs/sdks/apps/README.md#rotatesecret) - Issue a new client secret for an OAuth app
* [Catalog](docs/sdks/apps/README.md#catalog) - List other organizations' apps the organization can add
* [ListSubscriptions](docs/sdks/apps/README.md#listsubscriptions) - List the apps an organization added
* [Subscribe](docs/sdks/apps/README.md#subscribe) - Add another organization's app
* [Unsubscribe](docs/sdks/apps/README.md#unsubscribe) - Remove an app the organization added

### [Auth.Cluster](docs/sdks/cluster/README.md)

* [CreateInvite](docs/sdks/cluster/README.md#createinvite) - Create a cluster invitation
* [ListInvites](docs/sdks/cluster/README.md#listinvites) - List cluster invitations
* [UpdateInvite](docs/sdks/cluster/README.md#updateinvite) - Update a pending cluster invitation
* [RevokeInvite](docs/sdks/cluster/README.md#revokeinvite) - Revoke a cluster invitation
* [GetOrgDefaults](docs/sdks/cluster/README.md#getorgdefaults) - Get the default limits for new organizations
* [UpdateOrgDefaults](docs/sdks/cluster/README.md#updateorgdefaults) - Set the default limits for new organizations
* [CreateOrg](docs/sdks/cluster/README.md#createorg) - Create an empty organization
* [ListOrgs](docs/sdks/cluster/README.md#listorgs) - List all organizations
* [GetOrg](docs/sdks/cluster/README.md#getorg) - Get an organization
* [DeleteOrg](docs/sdks/cluster/README.md#deleteorg) - Soft-delete an organization and schedule its purge
* [AddOrgMember](docs/sdks/cluster/README.md#addorgmember) - Add an organization member as Cluster admin
* [InviteOrgMembers](docs/sdks/cluster/README.md#inviteorgmembers) - Invite members on behalf of an organization
* [SuspendOrg](docs/sdks/cluster/README.md#suspendorg) - Suspend an organization
* [UnsuspendOrg](docs/sdks/cluster/README.md#unsuspendorg) - Unsuspend an organization
* [RequestOwnerKeyRecovery](docs/sdks/cluster/README.md#requestownerkeyrecovery) - Request an org owner-key recovery
* [ListOwnerKeyRecoveries](docs/sdks/cluster/README.md#listownerkeyrecoveries) - List owner-key recovery requests
* [GetOwnerKeyRecovery](docs/sdks/cluster/README.md#getownerkeyrecovery) - Get an owner-key recovery request
* [ApproveOwnerKeyRecovery](docs/sdks/cluster/README.md#approveownerkeyrecovery) - Approve an owner-key recovery
* [RejectOwnerKeyRecovery](docs/sdks/cluster/README.md#rejectownerkeyrecovery) - Reject an owner-key recovery
* [ListApps](docs/sdks/cluster/README.md#listapps) - List org-registered OAuth apps for review
* [GetApp](docs/sdks/cluster/README.md#getapp) - Get an org-registered OAuth app
* [ApproveApp](docs/sdks/cluster/README.md#approveapp) - Approve an OAuth app
* [RejectApp](docs/sdks/cluster/README.md#rejectapp) - Reject an OAuth app
* [SuspendApp](docs/sdks/cluster/README.md#suspendapp) - Suspend an OAuth app
* [UnsuspendApp](docs/sdks/cluster/README.md#unsuspendapp) - Reinstate a suspended OAuth app
* [DeleteApp](docs/sdks/cluster/README.md#deleteapp) - Delete an org-registered OAuth app
* [InviteInfo](docs/sdks/cluster/README.md#inviteinfo) - Read cluster-invite info (public)
* [AcceptInvite](docs/sdks/cluster/README.md#acceptinvite) - Accept a cluster invitation (public)

### [Auth.Groups](docs/sdks/groups/README.md)

* [Create](docs/sdks/groups/README.md#create) - Create a group
* [List](docs/sdks/groups/README.md#list) - List groups in an org
* [Get](docs/sdks/groups/README.md#get) - Get a group
* [Update](docs/sdks/groups/README.md#update) - Rename a group
* [Delete](docs/sdks/groups/README.md#delete) - Delete a group
* [AddUser](docs/sdks/groups/README.md#adduser) - Add a user to a group
* [ListUsers](docs/sdks/groups/README.md#listusers) - List a group's users
* [RemoveUser](docs/sdks/groups/README.md#removeuser) - Remove a user from a group

### [Auth.ModelAccess](docs/sdks/modelaccess/README.md)

* [GetMemberModelAccess](docs/sdks/modelaccess/README.md#getmembermodelaccess) - Get member model access
* [SetMemberModelAccess](docs/sdks/modelaccess/README.md#setmembermodelaccess) - Replace member model access
* [GetTeamModelAccess](docs/sdks/modelaccess/README.md#getteammodelaccess) - Get team model access
* [SetTeamModelAccess](docs/sdks/modelaccess/README.md#setteammodelaccess) - Replace team model access

### [Auth.Oauth](docs/sdks/oauth/README.md)

* [GetClientConfiguration](docs/sdks/oauth/README.md#getclientconfiguration) - Read public native OAuth client configuration
* [GetContext](docs/sdks/oauth/README.md#getcontext) - Read the authenticated OAuth user and workspace

### [Auth.Orgs](docs/sdks/orgs/README.md)

* [AddMember](docs/sdks/orgs/README.md#addmember) - Add an organization member directly
* [ListMembers](docs/sdks/orgs/README.md#listmembers) - List organization members
* [ListInvitationHistory](docs/sdks/orgs/README.md#listinvitationhistory) - List organization invitation history
* [InviteMember](docs/sdks/orgs/README.md#invitemember) - Invite an organization member
* [UpdateMember](docs/sdks/orgs/README.md#updatemember) - Change an organization member's role
* [RemoveMember](docs/sdks/orgs/README.md#removemember) - Remove an organization member
* [ListRoles](docs/sdks/orgs/README.md#listroles) - List an organization's custom roles
* [CreateRole](docs/sdks/orgs/README.md#createrole) - Create a custom role
* [ListRoleVersions](docs/sdks/orgs/README.md#listroleversions) - List custom role versions
* [RestoreRoleVersion](docs/sdks/orgs/README.md#restoreroleversion) - Restore a custom role version
* [ListInboundRulesVersions](docs/sdks/orgs/README.md#listinboundrulesversions) - List inbound IP rule versions
* [RestoreInboundRulesVersion](docs/sdks/orgs/README.md#restoreinboundrulesversion) - Restore inbound IP rules
* [UpdateRole](docs/sdks/orgs/README.md#updaterole) - Edit a custom role
* [DeleteRole](docs/sdks/orgs/README.md#deleterole) - Delete a custom role
* [SetMemberRoles](docs/sdks/orgs/README.md#setmemberroles) - Set a member's custom roles
* [GetMe](docs/sdks/orgs/README.md#getme) - Read the caller's role and scopes in an organization
* [ListSsoProviders](docs/sdks/orgs/README.md#listssoproviders) - List SSO connections
* [GetSsoProvider](docs/sdks/orgs/README.md#getssoprovider) - Read an SSO connection
* [RegisterSsoProvider](docs/sdks/orgs/README.md#registerssoprovider) - Create an SSO connection
* [UpdateSsoProviderCredentials](docs/sdks/orgs/README.md#updatessoprovidercredentials) - Replace an SSO connection's credentials
* [DeleteSsoProvider](docs/sdks/orgs/README.md#deletessoprovider) - Delete an SSO connection
* [RequestSsoDomainVerification](docs/sdks/orgs/README.md#requestssodomainverification) - Get an SSO connection's domain verification token
* [VerifySsoDomain](docs/sdks/orgs/README.md#verifyssodomain) - Verify an SSO connection's domains
* [GetSsoPolicy](docs/sdks/orgs/README.md#getssopolicy) - Read enterprise SSO role mapping policy
* [UpdateSsoPolicy](docs/sdks/orgs/README.md#updatessopolicy) - Update enterprise SSO role mapping policy
* [GetByID](docs/sdks/orgs/README.md#getbyid) - Get basic organization details
* [Update](docs/sdks/orgs/README.md#update) - Patch organization metadata (cluster-admin)
* [GetQuota](docs/sdks/orgs/README.md#getquota) - Get an org's usage quota
* [UpdateQuota](docs/sdks/orgs/README.md#updatequota) - Set an org's usage quota (cluster-admin)
* [GetRateLimit](docs/sdks/orgs/README.md#getratelimit) - Get an org's rate limit
* [UpdateRateLimit](docs/sdks/orgs/README.md#updateratelimit) - Set an org's rate limit (cluster-admin)
* [GetInboundRules](docs/sdks/orgs/README.md#getinboundrules) - Get an org's inbound IP rules
* [UpdateInboundRules](docs/sdks/orgs/README.md#updateinboundrules) - Replace an org's inbound IP rules (org owner/admin, browser session)
* [GetEndUserIdentity](docs/sdks/orgs/README.md#getenduseridentity) - Get an org's end-user identity setting
* [UpdateEndUserIdentity](docs/sdks/orgs/README.md#updateenduseridentity) - Set an org's end-user identity setting (org owner/admin, browser session)
* [GetServicedBy](docs/sdks/orgs/README.md#getservicedby) - Get an org's servicing organization and the orgs it services
* [UpdateServicedBy](docs/sdks/orgs/README.md#updateservicedby) - Set or clear the organization that services an org (cluster-admin)

### [Auth.Scim](docs/sdks/scim/README.md)

* [Get](docs/sdks/scim/README.md#get) - Read an organization's directory provisioning settings
* [Connect](docs/sdks/scim/README.md#connect) - Connect a directory to an organization
* [UpdateMappings](docs/sdks/scim/README.md#updatemappings) - Replace a directory's group mappings
* [Disconnect](docs/sdks/scim/README.md#disconnect) - Disconnect an organization's directory
* [CreateToken](docs/sdks/scim/README.md#createtoken) - Create a provisioning token
* [RevokeToken](docs/sdks/scim/README.md#revoketoken) - Revoke a provisioning token

### [Auth.ServiceAccounts](docs/sdks/serviceaccounts/README.md)

* [Create](docs/sdks/serviceaccounts/README.md#create) - Create a service account
* [List](docs/sdks/serviceaccounts/README.md#list) - List service accounts
* [Update](docs/sdks/serviceaccounts/README.md#update) - Change a service account's administrative access
* [Get](docs/sdks/serviceaccounts/README.md#get) - Get a service account
* [Delete](docs/sdks/serviceaccounts/README.md#delete) - Delete a service account
* [ListAPIKeys](docs/sdks/serviceaccounts/README.md#listapikeys) - List a service account's API keys
* [UpdateAPIKey](docs/sdks/serviceaccounts/README.md#updateapikey) - Update a service-account API key
* [DeleteAPIKey](docs/sdks/serviceaccounts/README.md#deleteapikey) - Delete a service-account API key
* [RegenerateAPIKey](docs/sdks/serviceaccounts/README.md#regenerateapikey) - Rotate a service-account API key's secret

### [Auth.Teams](docs/sdks/teams/README.md)

* [GetNetworkPolicyAccess](docs/sdks/teams/README.md#getnetworkpolicyaccess) - Read current network policy management access
* [Create](docs/sdks/teams/README.md#create) - Create a team
* [List](docs/sdks/teams/README.md#list) - List teams in an org
* [Get](docs/sdks/teams/README.md#get) - Get a team
* [Update](docs/sdks/teams/README.md#update) - Rename a team
* [Delete](docs/sdks/teams/README.md#delete) - Delete a team
* [AddMember](docs/sdks/teams/README.md#addmember) - Add a team member
* [ListMembers](docs/sdks/teams/README.md#listmembers) - List team members
* [UpdateMember](docs/sdks/teams/README.md#updatemember) - Set a team member role
* [RemoveMember](docs/sdks/teams/README.md#removemember) - Remove a team member
* [AttachGroup](docs/sdks/teams/README.md#attachgroup) - Attach a group to a team
* [ListGroups](docs/sdks/teams/README.md#listgroups) - List the groups attached to a team
* [DetachGroup](docs/sdks/teams/README.md#detachgroup) - Detach a group from a team

### [Billing](docs/sdks/billing/README.md)

* [GetOrganizationBilling](docs/sdks/billing/README.md#getorganizationbilling) - Get organization billing
* [SetOrganizationBillingEnabled](docs/sdks/billing/README.md#setorganizationbillingenabled) - Enable or disable organization billing
* [UpdateOrganizationBillingProfile](docs/sdks/billing/README.md#updateorganizationbillingprofile) - Update billing profile
* [CreateOrganizationBillingSetup](docs/sdks/billing/README.md#createorganizationbillingsetup) - Create billing setup session
* [CreateOrganizationBillingPortal](docs/sdks/billing/README.md#createorganizationbillingportal) - Create billing portal session
* [ListOrganizationBillingInvoices](docs/sdks/billing/README.md#listorganizationbillinginvoices) - List invoices

### [Budgets](docs/sdks/budgets/README.md)

* [ListVersions](docs/sdks/budgets/README.md#listversions) - List budget versions
* [RestoreVersion](docs/sdks/budgets/README.md#restoreversion) - Restore a budget version
* [List](docs/sdks/budgets/README.md#list) - List budgets
* [GetOrg](docs/sdks/budgets/README.md#getorg) - List org budgets
* [SetOrg](docs/sdks/budgets/README.md#setorg) - Set an org budget
* [DeleteOrg](docs/sdks/budgets/README.md#deleteorg) - Delete an org budget
* [OrgEvents](docs/sdks/budgets/README.md#orgevents) - List org budget events
* [GetAPIKey](docs/sdks/budgets/README.md#getapikey) - List apikey budgets
* [SetAPIKey](docs/sdks/budgets/README.md#setapikey) - Set an apikey budget
* [DeleteAPIKey](docs/sdks/budgets/README.md#deleteapikey) - Delete an apikey budget
* [APIKeyEvents](docs/sdks/budgets/README.md#apikeyevents) - List apikey budget events
* [GetUser](docs/sdks/budgets/README.md#getuser) - List user budgets
* [SetUser](docs/sdks/budgets/README.md#setuser) - Set a user budget
* [DeleteUser](docs/sdks/budgets/README.md#deleteuser) - Delete a user budget
* [UserEvents](docs/sdks/budgets/README.md#userevents) - List user budget events
* [GetTeam](docs/sdks/budgets/README.md#getteam) - List team budgets
* [SetTeam](docs/sdks/budgets/README.md#setteam) - Set a team budget
* [DeleteTeam](docs/sdks/budgets/README.md#deleteteam) - Delete a team budget
* [TeamEvents](docs/sdks/budgets/README.md#teamevents) - List team budget events
* [GetExternalUser](docs/sdks/budgets/README.md#getexternaluser) - List external user budgets
* [SetExternalUser](docs/sdks/budgets/README.md#setexternaluser) - Set a external user budget
* [DeleteExternalUser](docs/sdks/budgets/README.md#deleteexternaluser) - Delete a external user budget
* [ExternalUserEvents](docs/sdks/budgets/README.md#externaluserevents) - List external user budget events
* [GetUserDefault](docs/sdks/budgets/README.md#getuserdefault) - List per-user default budgets
* [SetUserDefault](docs/sdks/budgets/README.md#setuserdefault) - Set a per-user default budget
* [DeleteUserDefault](docs/sdks/budgets/README.md#deleteuserdefault) - Delete a per-user default budget
* [UserDefaultEvents](docs/sdks/budgets/README.md#userdefaultevents) - List per-user default budget events
* [GetTeamDefault](docs/sdks/budgets/README.md#getteamdefault) - List per-team default budgets
* [SetTeamDefault](docs/sdks/budgets/README.md#setteamdefault) - Set a per-team default budget
* [DeleteTeamDefault](docs/sdks/budgets/README.md#deleteteamdefault) - Delete a per-team default budget
* [TeamDefaultEvents](docs/sdks/budgets/README.md#teamdefaultevents) - List per-team default budget events
* [GetExternalUserDefault](docs/sdks/budgets/README.md#getexternaluserdefault) - List per-external user default budgets
* [SetExternalUserDefault](docs/sdks/budgets/README.md#setexternaluserdefault) - Set a per-external user default budget
* [DeleteExternalUserDefault](docs/sdks/budgets/README.md#deleteexternaluserdefault) - Delete a per-external user default budget
* [ExternalUserDefaultEvents](docs/sdks/budgets/README.md#externaluserdefaultevents) - List per-external user default budget events
* [GetCurrency](docs/sdks/budgets/README.md#getcurrency) - Get display currency
* [SetCurrency](docs/sdks/budgets/README.md#setcurrency) - Set display currency

### [ComputeCatalog](docs/sdks/computecatalog/README.md)

* [ListAccelerators](docs/sdks/computecatalog/README.md#listaccelerators) - List accelerators
* [GetAccelerator](docs/sdks/computecatalog/README.md#getaccelerator) - Get an accelerator
* [ListComputeOffers](docs/sdks/computecatalog/README.md#listcomputeoffers) - List provider offers
* [ListComputeProviders](docs/sdks/computecatalog/README.md#listcomputeproviders) - List provider health
* [CreateComputeQuote](docs/sdks/computecatalog/README.md#createcomputequote) - Create a quote

### [ComputeJobs](docs/sdks/computejobs/README.md)

* [ListJobs](docs/sdks/computejobs/README.md#listjobs) - List jobs
* [CreateJob](docs/sdks/computejobs/README.md#createjob) - Create a job
* [GetJob](docs/sdks/computejobs/README.md#getjob) - Get a job
* [ListJobEvents](docs/sdks/computejobs/README.md#listjobevents) - List job events
* [ListJobInstances](docs/sdks/computejobs/README.md#listjobinstances) - List observed job instances
* [ListJobLogs](docs/sdks/computejobs/README.md#listjoblogs) - List job logs
* [TerminateJob](docs/sdks/computejobs/README.md#terminatejob) - Terminate a job

### [ComputePricing](docs/sdks/computepricing/README.md)

* [GetPricing](docs/sdks/computepricing/README.md#getpricing) - Get the latest committed pricing version
* [PutPricing](docs/sdks/computepricing/README.md#putpricing) - Create an immutable pricing version

### [ComputeSecrets](docs/sdks/computesecrets/README.md)

* [ListComputeSecrets](docs/sdks/computesecrets/README.md#listcomputesecrets) - List secrets
* [CreateComputeSecret](docs/sdks/computesecrets/README.md#createcomputesecret) - Create a secret
* [DeleteComputeSecret](docs/sdks/computesecrets/README.md#deletecomputesecret) - Delete a secret
* [GetComputeSecret](docs/sdks/computesecrets/README.md#getcomputesecret) - Get a secret
* [RotateComputeSecret](docs/sdks/computesecrets/README.md#rotatecomputesecret) - Rotate a secret

### [ComputeServices](docs/sdks/computeservices/README.md)

* [ListServices](docs/sdks/computeservices/README.md#listservices) - List services
* [CreateService](docs/sdks/computeservices/README.md#createservice) - Create a service
* [GetService](docs/sdks/computeservices/README.md#getservice) - Get a service
* [ListServiceEvents](docs/sdks/computeservices/README.md#listserviceevents) - List service events
* [ListServiceInstances](docs/sdks/computeservices/README.md#listserviceinstances) - List observed service instances
* [ListServiceLogs](docs/sdks/computeservices/README.md#listservicelogs) - List service logs
* [UpdateServiceScaling](docs/sdks/computeservices/README.md#updateservicescaling) - Replace a service scaling policy
* [TerminateService](docs/sdks/computeservices/README.md#terminateservice) - Terminate a service

### [ComputeTenants](docs/sdks/computetenants/README.md)

* [ListComputeTenants](docs/sdks/computetenants/README.md#listcomputetenants) - List tenants
* [GetComputeTenant](docs/sdks/computetenants/README.md#getcomputetenant) - Get a tenant
* [PutComputeTenant](docs/sdks/computetenants/README.md#putcomputetenant) - Update a tenant

### [ComputeUsage](docs/sdks/computeusage/README.md)

* [GetComputeUsage](docs/sdks/computeusage/README.md#getcomputeusage) - Get usage

### [ComputeVolumes](docs/sdks/computevolumes/README.md)

* [ListStandaloneVolumes](docs/sdks/computevolumes/README.md#liststandalonevolumes) - List organization volumes
* [CreateStandaloneVolume](docs/sdks/computevolumes/README.md#createstandalonevolume) - Create a standalone shared volume
* [DeleteStandaloneVolume](docs/sdks/computevolumes/README.md#deletestandalonevolume) - Permanently delete a standalone volume
* [GetStandaloneVolume](docs/sdks/computevolumes/README.md#getstandalonevolume) - Get a standalone volume
* [ListStandaloneVolumeAttachments](docs/sdks/computevolumes/README.md#liststandalonevolumeattachments) - List volume attachments

### [ContentMarking](docs/sdks/contentmarking/README.md)

* [GetContentMarking](docs/sdks/contentmarking/README.md#getcontentmarking) - Get the organization's AI-content marking
* [UpdateContentMarking](docs/sdks/contentmarking/README.md#updatecontentmarking) - Set the organization's AI-content marking
* [GetClusterContentMarking](docs/sdks/contentmarking/README.md#getclustercontentmarking) - Get the cluster's forced AI-content marking
* [UpdateClusterContentMarking](docs/sdks/contentmarking/README.md#updateclustercontentmarking) - Force AI-content marking on for every organization

### [Datasets](docs/sdks/datasets/README.md)

* [ListGenerators](docs/sdks/datasets/README.md#listgenerators) - List Generators
* [GetGenerator](docs/sdks/datasets/README.md#getgenerator) - Get Generator
* [QuoteGenerator](docs/sdks/datasets/README.md#quotegenerator) - Quote Generator
* [ListGenerations](docs/sdks/datasets/README.md#listgenerations) - List Generations
* [CreateGeneration](docs/sdks/datasets/README.md#creategeneration) - Create Generation
* [GetGeneration](docs/sdks/datasets/README.md#getgeneration) - Get Generation
* [GetGenerationLogs](docs/sdks/datasets/README.md#getgenerationlogs) - Get Logs
* [GetGenerationEvents](docs/sdks/datasets/README.md#getgenerationevents) - Get Events
* [CancelGeneration](docs/sdks/datasets/README.md#cancelgeneration) - Cancel Generation
* [ListFormats](docs/sdks/datasets/README.md#listformats) - List Formats
* [GetFormat](docs/sdks/datasets/README.md#getformat) - Get Format

### [Flags](docs/sdks/flags/README.md)

* [List](docs/sdks/flags/README.md#list) - List flags
* [Create](docs/sdks/flags/README.md#create) - Create a flag
* [Delete](docs/sdks/flags/README.md#delete) - Delete a flag and its settings in every environment
* [Get](docs/sdks/flags/README.md#get) - Get a flag
* [Update](docs/sdks/flags/README.md#update) - Update a flag's name, description, default value, or project
* [Archive](docs/sdks/flags/README.md#archive) - Archive a flag
* [SetEnvironmentState](docs/sdks/flags/README.md#setenvironmentstate) - Replace a flag's settings in one environment
* [Unarchive](docs/sdks/flags/README.md#unarchive) - Restore an archived flag

#### [Flags.Audit](docs/sdks/flagsaudit/README.md)

* [List](docs/sdks/flagsaudit/README.md#list) - List audit entries, newest first

#### [Flags.Environments](docs/sdks/flagsenvironments/README.md)

* [List](docs/sdks/flagsenvironments/README.md#list) - List environments
* [Create](docs/sdks/flagsenvironments/README.md#create) - Create an environment
* [Delete](docs/sdks/flagsenvironments/README.md#delete) - Delete an environment and every flag setting in it
* [Update](docs/sdks/flagsenvironments/README.md#update) - Rename an environment
* [Evaluate](docs/sdks/flagsenvironments/README.md#evaluate) - Evaluate every flag for an identity
* [EvaluateWithTraits](docs/sdks/flagsenvironments/README.md#evaluatewithtraits) - Evaluate every flag for an identity with traits
* [RevokeEvaluationKey](docs/sdks/flagsenvironments/README.md#revokeevaluationkey) - Revoke an environment evaluation key
* [GenerateEvaluationKey](docs/sdks/flagsenvironments/README.md#generateevaluationkey) - Generate or replace an environment evaluation key

#### [Flags.Projects](docs/sdks/flagsprojects/README.md)

* [List](docs/sdks/flagsprojects/README.md#list) - List projects
* [Create](docs/sdks/flagsprojects/README.md#create) - Create a project
* [Delete](docs/sdks/flagsprojects/README.md#delete) - Delete an empty project
* [Get](docs/sdks/flagsprojects/README.md#get) - Get a project
* [Update](docs/sdks/flagsprojects/README.md#update) - Rename a project

### [Gdpr.OrgExports](docs/sdks/orgexports/README.md)

* [List](docs/sdks/orgexports/README.md#list) - List the organization's exports, newest first
* [Create](docs/sdks/orgexports/README.md#create) - Request an export of the caller's organization
* [Get](docs/sdks/orgexports/README.md#get) - Read one export
* [Download](docs/sdks/orgexports/README.md#download) - Download a completed export's archive

### [Gdpr.OrgPurges](docs/sdks/orgpurges/README.md)

* [List](docs/sdks/orgpurges/README.md#list) - List organization purges, newest first
* [Get](docs/sdks/orgpurges/README.md#get) - Read one organization purge

### [Gdpr.PrivacyRequests](docs/sdks/privacyrequests/README.md)

* [List](docs/sdks/privacyrequests/README.md#list) - List the organization's erase requests, newest first
* [Create](docs/sdks/privacyrequests/README.md#create) - Request erasure of one end user's data in the caller's organization
* [Get](docs/sdks/privacyrequests/README.md#get) - Read one erase request

### [Guardrails](docs/sdks/guardrails/README.md)

* [GetGuardrails](docs/sdks/guardrails/README.md#getguardrails) - Get effective guardrails
* [UpdateGuardrails](docs/sdks/guardrails/README.md#updateguardrails) - Update guardrails policy
* [DeleteGuardrails](docs/sdks/guardrails/README.md#deleteguardrails) - Delete guardrails policy
* [ListGuardrailsPolicies](docs/sdks/guardrails/README.md#listguardrailspolicies) - List guardrails policies
* [TestGuardrails](docs/sdks/guardrails/README.md#testguardrails) - Test content against guardrails
* [GetClusterDefaultGuardrails](docs/sdks/guardrails/README.md#getclusterdefaultguardrails) - Get the cluster default guardrails
* [UpdateClusterDefaultGuardrails](docs/sdks/guardrails/README.md#updateclusterdefaultguardrails) - Update the cluster default guardrails
* [ResetClusterDefaultGuardrails](docs/sdks/guardrails/README.md#resetclusterdefaultguardrails) - Reset the cluster default guardrails
* [GetClusterDefaultGuardrailsOrg](docs/sdks/guardrails/README.md#getclusterdefaultguardrailsorg) - Get an organization's cluster default enrollment
* [UpdateClusterDefaultGuardrailsOrg](docs/sdks/guardrails/README.md#updateclusterdefaultguardrailsorg) - Enroll an organization in the cluster default
* [GetGuardrailsResourcePolicy](docs/sdks/guardrails/README.md#getguardrailsresourcepolicy) - Get a resource guardrails policy
* [UpdateGuardrailsResourcePolicy](docs/sdks/guardrails/README.md#updateguardrailsresourcepolicy) - Set a resource guardrails policy
* [DeleteGuardrailsResourcePolicy](docs/sdks/guardrails/README.md#deleteguardrailsresourcepolicy) - Remove a resource guardrails policy

### [Llm.Audio](docs/sdks/audio/README.md)

* [Transcribe](docs/sdks/audio/README.md#transcribe) - OpenAI-compatible audio transcription

### [Llm.Audit](docs/sdks/llmaudit/README.md)

* [GetRequestTrace](docs/sdks/llmaudit/README.md#getrequesttrace) - Get a request trace

### [Llm.Batches](docs/sdks/batches/README.md)

* [Create](docs/sdks/batches/README.md#create) - Create a batch
* [List](docs/sdks/batches/README.md#list) - List batches
* [Get](docs/sdks/batches/README.md#get) - Get a batch
* [Cancel](docs/sdks/batches/README.md#cancel) - Cancel a batch

### [~~Llm.Chat~~](docs/sdks/chat/README.md)

* [~~CreateChat~~](docs/sdks/chat/README.md#createchat) - [Deprecated] Chat completions for OpenAI SDK/client usage :warning: **Deprecated**
* [~~Stream~~](docs/sdks/chat/README.md#stream) - [Deprecated] Streaming chat completions for generated SDK usage :warning: **Deprecated**

### [Llm.Classify](docs/sdks/classify/README.md)

* [Classify](docs/sdks/classify/README.md#classify) - Classify text into predefined categories

### [Llm.ConfigVersions](docs/sdks/configversions/README.md)

* [List](docs/sdks/configversions/README.md#list) - List configuration versions
* [Restore](docs/sdks/configversions/README.md#restore) - Restore configuration settings

### [Llm.Conversations](docs/sdks/conversations/README.md)

* [Create](docs/sdks/conversations/README.md#create) - Create a conversation
* [List](docs/sdks/conversations/README.md#list) - List conversations
* [Get](docs/sdks/conversations/README.md#get) - Retrieve a conversation
* [Update](docs/sdks/conversations/README.md#update) - Update a conversation
* [Delete](docs/sdks/conversations/README.md#delete) - Delete a conversation
* [ListItems](docs/sdks/conversations/README.md#listitems) - List conversation items
* [CreateItems](docs/sdks/conversations/README.md#createitems) - Create conversation items
* [DeleteItems](docs/sdks/conversations/README.md#deleteitems) - Delete multiple conversation items
* [GetItem](docs/sdks/conversations/README.md#getitem) - Retrieve a conversation item
* [DeleteItem](docs/sdks/conversations/README.md#deleteitem) - Delete a conversation item
* [ListPermissions](docs/sdks/conversations/README.md#listpermissions) - List conversation permissions
* [CreatePermission](docs/sdks/conversations/README.md#createpermission) - Grant a conversation permission
* [GetPermission](docs/sdks/conversations/README.md#getpermission) - Retrieve a conversation permission
* [DeletePermission](docs/sdks/conversations/README.md#deletepermission) - Remove a conversation permission

### [Llm.Embeddings](docs/sdks/embeddings/README.md)

* [ListModels](docs/sdks/embeddings/README.md#listmodels) - List available embedding models
* [Embed](docs/sdks/embeddings/README.md#embed) - Create text embeddings

### [Llm.Evals](docs/sdks/evals/README.md)

* [CreateErrorAnalysis](docs/sdks/evals/README.md#createerroranalysis) - Start an error analysis of a leaderboard row
* [ListErrorAnalyses](docs/sdks/evals/README.md#listerroranalyses) - List error analyses of an eval suite
* [GetErrorAnalysis](docs/sdks/evals/README.md#geterroranalysis) - Get an error analysis
* [DeleteErrorAnalysis](docs/sdks/evals/README.md#deleteerroranalysis) - Delete an error analysis
* [ListErrorAnalyzers](docs/sdks/evals/README.md#listerroranalyzers) - List the analyzer models an error analysis may use
* [ListQualityMonitorEvaluators](docs/sdks/evals/README.md#listqualitymonitorevaluators) - List built-in reference-free quality monitor evaluators
* [ListAllQualityDriftAlerts](docs/sdks/evals/README.md#listallqualitydriftalerts) - List quality drift alerts across visible monitors
* [ListQualityMonitors](docs/sdks/evals/README.md#listqualitymonitors) - List production quality monitors
* [CreateQualityMonitor](docs/sdks/evals/README.md#createqualitymonitor) - Create a production quality monitor
* [GetQualityMonitor](docs/sdks/evals/README.md#getqualitymonitor) - Get a production quality monitor
* [UpdateQualityMonitor](docs/sdks/evals/README.md#updatequalitymonitor) - Update a production quality monitor
* [DeleteQualityMonitor](docs/sdks/evals/README.md#deletequalitymonitor) - Delete a production quality monitor
* [EvaluateQualityMonitor](docs/sdks/evals/README.md#evaluatequalitymonitor) - Score pending samples and evaluate drift immediately
* [RecalibrateQualityMonitor](docs/sdks/evals/README.md#recalibratequalitymonitor) - Recalibrate a quality monitor baseline
* [ListQualityMonitorSamples](docs/sdks/evals/README.md#listqualitymonitorsamples) - List sampled interactions for a quality monitor
* [ListQualityMonitorAlerts](docs/sdks/evals/README.md#listqualitymonitoralerts) - List drift alerts for a quality monitor
* [UpdateQualityDriftAlert](docs/sdks/evals/README.md#updatequalitydriftalert) - Acknowledge or resolve a quality drift alert
* [ListBuiltinEvaluators](docs/sdks/evals/README.md#listbuiltinevaluators) - List versioned built-in evaluators
* [GetRedTeamCatalog](docs/sdks/evals/README.md#getredteamcatalog) - List red-teaming risk categories and languages
* [CreateRedTeamSuite](docs/sdks/evals/README.md#createredteamsuite) - Create a tenant red-teaming suite for a saved agent
* [CreateSuite](docs/sdks/evals/README.md#createsuite) - Create an eval suite
* [ListSuites](docs/sdks/evals/README.md#listsuites) - List eval suites
* [GetSuite](docs/sdks/evals/README.md#getsuite) - Get an eval suite
* [UpdateSuite](docs/sdks/evals/README.md#updatesuite) - Update an eval suite
* [DeleteSuite](docs/sdks/evals/README.md#deletesuite) - Delete an eval suite
* [CreateSuiteVersion](docs/sdks/evals/README.md#createsuiteversion) - Create an eval suite version
* [ListSuiteVersions](docs/sdks/evals/README.md#listsuiteversions) - List eval suite versions
* [GetSuiteVersion](docs/sdks/evals/README.md#getsuiteversion) - Get an eval suite version
* [ListSuiteShares](docs/sdks/evals/README.md#listsuiteshares) - List eval suite shares
* [CreateSuiteShare](docs/sdks/evals/README.md#createsuiteshare) - Share an eval suite with an org
* [DeleteSuiteShare](docs/sdks/evals/README.md#deletesuiteshare) - Unshare an eval suite from an org
* [ListSuiteLeaderboardRuns](docs/sdks/evals/README.md#listsuiteleaderboardruns) - List leaderboard runs for an eval suite
* [GetSuiteLeaderboard](docs/sdks/evals/README.md#getsuiteleaderboard) - Get the coding-agent leaderboard for an eval suite
* [MeasureSuiteTokens](docs/sdks/evals/README.md#measuresuitetokens) - Count tokens from stored text for a suite's unmeasured samples
* [CreateRun](docs/sdks/evals/README.md#createrun) - Create an eval run
* [ListRuns](docs/sdks/evals/README.md#listruns) - List eval runs
* [GetRun](docs/sdks/evals/README.md#getrun) - Get an eval run
* [UpdateRun](docs/sdks/evals/README.md#updaterun) - Update an eval run's metadata
* [DeleteRun](docs/sdks/evals/README.md#deleterun) - Delete an eval run
* [CancelRun](docs/sdks/evals/README.md#cancelrun) - Cancel an eval run
* [RerunFailedSamples](docs/sdks/evals/README.md#rerunfailedsamples) - Rerun failed eval samples
* [RetryFailedRun](docs/sdks/evals/README.md#retryfailedrun) - Retry an eval run
* [GetRunOverview](docs/sdks/evals/README.md#getrunoverview) - Get an eval run overview
* [ListSamples](docs/sdks/evals/README.md#listsamples) - List eval samples
* [GetSampleAudio](docs/sdks/evals/README.md#getsampleaudio) - Get eval sample audio
* [GetSampleTrajectory](docs/sdks/evals/README.md#getsampletrajectory) - Get an eval sample trajectory
* [UploadSampleTrajectory](docs/sdks/evals/README.md#uploadsampletrajectory) - Upload an eval sample trajectory
* [GetArtifacts](docs/sdks/evals/README.md#getartifacts) - Get eval run artifacts
* [ImportAgentRun](docs/sdks/evals/README.md#importagentrun) - Import a finished coding-agent run
* [AppendAgentTrials](docs/sdks/evals/README.md#appendagenttrials) - Append trials to an open coding-agent run
* [ImportHistoricalResults](docs/sdks/evals/README.md#importhistoricalresults) - Import historical eval results from Hugging Face
* [CreateSchedule](docs/sdks/evals/README.md#createschedule) - Create an eval schedule
* [ListSchedules](docs/sdks/evals/README.md#listschedules) - List eval schedules
* [GetSchedule](docs/sdks/evals/README.md#getschedule) - Get an eval schedule
* [UpdateSchedule](docs/sdks/evals/README.md#updateschedule) - Update an eval schedule
* [DeleteSchedule](docs/sdks/evals/README.md#deleteschedule) - Delete an eval schedule
* [TriggerSchedule](docs/sdks/evals/README.md#triggerschedule) - Trigger an eval schedule now
* [ListScheduleRuns](docs/sdks/evals/README.md#listscheduleruns) - List runs created by an eval schedule

### [Llm.Extract](docs/sdks/extract/README.md)

* [Extract](docs/sdks/extract/README.md#extract) - Extract structured data with inline JSON Schema
* [CreateSchema](docs/sdks/extract/README.md#createschema) - Create reusable extraction schema template
* [GetSchema](docs/sdks/extract/README.md#getschema) - Get extraction schema by ID
* [UpdateSchema](docs/sdks/extract/README.md#updateschema) - Update extraction schema by ID
* [DeleteSchema](docs/sdks/extract/README.md#deleteschema) - Delete extraction schema by ID
* [ExtractWithSchema](docs/sdks/extract/README.md#extractwithschema) - Extract data using saved schema template

### [Llm.Feedback](docs/sdks/feedback/README.md)

* [CreateCompletionFeedback](docs/sdks/feedback/README.md#createcompletionfeedback) - Submit feedback for chat completion
* [ListCompletionFeedback](docs/sdks/feedback/README.md#listcompletionfeedback) - List chat completion feedback
* [GetCompletionFeedback](docs/sdks/feedback/README.md#getcompletionfeedback) - Retrieve feedback by completion ID
* [UpdateCompletionFeedback](docs/sdks/feedback/README.md#updatecompletionfeedback) - Update existing completion feedback
* [BatchGetCompletionFeedback](docs/sdks/feedback/README.md#batchgetcompletionfeedback) - Batch retrieve feedback for multiple completions
* [CreateResponseFeedback](docs/sdks/feedback/README.md#createresponsefeedback) - Submit feedback for response
* [ListResponseFeedback](docs/sdks/feedback/README.md#listresponsefeedback) - List response feedback
* [GetResponseFeedback](docs/sdks/feedback/README.md#getresponsefeedback) - Retrieve feedback by response ID
* [UpdateResponseFeedback](docs/sdks/feedback/README.md#updateresponsefeedback) - Update existing response feedback
* [BatchGetResponseFeedback](docs/sdks/feedback/README.md#batchgetresponsefeedback) - Batch retrieve feedback for multiple responses
* [ExportCompletionFeedback](docs/sdks/feedback/README.md#exportcompletionfeedback) - Export completion feedback as CSV
* [ExportResponseFeedback](docs/sdks/feedback/README.md#exportresponsefeedback) - Export response feedback as CSV
* [StartExport](docs/sdks/feedback/README.md#startexport) - Start feedback export
* [GetExportStatus](docs/sdks/feedback/README.md#getexportstatus) - Get feedback export status
* [GetResponseFeedbackStats](docs/sdks/feedback/README.md#getresponsefeedbackstats) - Count response feedback ratings
* [GetCompletionFeedbackStats](docs/sdks/feedback/README.md#getcompletionfeedbackstats) - Count completion feedback ratings

### [Llm.Files](docs/sdks/files/README.md)

* [Upload](docs/sdks/files/README.md#upload) - Upload file
* [List](docs/sdks/files/README.md#list) - List files
* [Get](docs/sdks/files/README.md#get) - Retrieve file
* [Delete](docs/sdks/files/README.md#delete) - Delete file
* [Content](docs/sdks/files/README.md#content) - Retrieve file content
* [ListPermissions](docs/sdks/files/README.md#listpermissions) - List file permissions
* [CreatePermission](docs/sdks/files/README.md#createpermission) - Grant a file permission
* [GetPermission](docs/sdks/files/README.md#getpermission) - Retrieve a file permission
* [DeletePermission](docs/sdks/files/README.md#deletepermission) - Remove a file permission

### [~~Llm.FineTuning~~](docs/sdks/finetuning/README.md)

* [~~Create~~](docs/sdks/finetuning/README.md#create) - [Deprecated] Create a fine-tuning job :warning: **Deprecated**
* [~~List~~](docs/sdks/finetuning/README.md#list) - [Deprecated] List fine-tuning jobs :warning: **Deprecated**
* [~~Retrieve~~](docs/sdks/finetuning/README.md#retrieve) - [Deprecated] Retrieve a fine-tuning job :warning: **Deprecated**
* [~~Cancel~~](docs/sdks/finetuning/README.md#cancel) - [Deprecated] Cancel a fine-tuning job :warning: **Deprecated**
* [~~Pause~~](docs/sdks/finetuning/README.md#pause) - [Deprecated] Pause a fine-tuning job :warning: **Deprecated**
* [~~Resume~~](docs/sdks/finetuning/README.md#resume) - [Deprecated] Resume a fine-tuning job :warning: **Deprecated**
* [~~ListEvents~~](docs/sdks/finetuning/README.md#listevents) - [Deprecated] List fine-tuning events :warning: **Deprecated**
* [~~ListCheckpoints~~](docs/sdks/finetuning/README.md#listcheckpoints) - [Deprecated] List fine-tuning checkpoints :warning: **Deprecated**

### [Llm.HttpRequests](docs/sdks/httprequests/README.md)

* [Send](docs/sdks/httprequests/README.md#send) - Send HTTP request

### [Llm.Images](docs/sdks/images/README.md)

* [Create](docs/sdks/images/README.md#create) - Generate images from text descriptions

### [Llm.Labelling](docs/sdks/labelling/README.md)

* [CreateProject](docs/sdks/labelling/README.md#createproject) - Create a labelling project
* [ListProjects](docs/sdks/labelling/README.md#listprojects) - List labelling projects
* [GetProject](docs/sdks/labelling/README.md#getproject) - Get a labelling project
* [AssignItems](docs/sdks/labelling/README.md#assignitems) - Assign a labelling project's items
* [GetQueue](docs/sdks/labelling/README.md#getqueue) - Get the caller's labelling queue
* [GetReviewNext](docs/sdks/labelling/README.md#getreviewnext) - Get the next item to review
* [CreateExport](docs/sdks/labelling/README.md#createexport) - Freeze a labelling export
* [ListExports](docs/sdks/labelling/README.md#listexports) - List a labelling project's versions
* [ListExportItems](docs/sdks/labelling/README.md#listexportitems) - Read a labelling export's items
* [GetExportSchemas](docs/sdks/labelling/README.md#getexportschemas) - Read a labelling export's question schemas
* [PublishExport](docs/sdks/labelling/README.md#publishexport) - Record a labelling export's commit
* [SaveLabel](docs/sdks/labelling/README.md#savelabel) - Save a label
* [SkipSlot](docs/sdks/labelling/README.md#skipslot) - Skip a slot
* [ExcludeItem](docs/sdks/labelling/README.md#excludeitem) - Exclude an item
* [RestoreItem](docs/sdks/labelling/README.md#restoreitem) - Restore an excluded item
* [ReviewItem](docs/sdks/labelling/README.md#reviewitem) - Review an item

### [Llm.McpVault](docs/sdks/mcpvault/README.md)

* [CreateServer](docs/sdks/mcpvault/README.md#createserver) - Create MCP server
* [ListServers](docs/sdks/mcpvault/README.md#listservers) - List MCP servers
* [GetServer](docs/sdks/mcpvault/README.md#getserver) - Retrieve MCP server
* [UpdateServer](docs/sdks/mcpvault/README.md#updateserver) - Update MCP server
* [DeleteServer](docs/sdks/mcpvault/README.md#deleteserver) - Delete MCP server
* [CreateCredential](docs/sdks/mcpvault/README.md#createcredential) - Create MCP credential
* [ListCredentials](docs/sdks/mcpvault/README.md#listcredentials) - List MCP credentials
* [DeleteCredential](docs/sdks/mcpvault/README.md#deletecredential) - Delete MCP credential
* [TestServer](docs/sdks/mcpvault/README.md#testserver) - Test MCP server
* [AuthorizeServerOAuth](docs/sdks/mcpvault/README.md#authorizeserveroauth) - Start MCP server OAuth authorization
* [CompleteOAuth](docs/sdks/mcpvault/README.md#completeoauth) - Complete MCP server OAuth authorization

### [Llm.MemoryStores](docs/sdks/memorystores/README.md)

* [Create](docs/sdks/memorystores/README.md#create) - Create memory store
* [List](docs/sdks/memorystores/README.md#list) - List memory stores
* [Get](docs/sdks/memorystores/README.md#get) - Retrieve memory store
* [Update](docs/sdks/memorystores/README.md#update) - Update memory store
* [Delete](docs/sdks/memorystores/README.md#delete) - Delete memory store
* [CreateEntry](docs/sdks/memorystores/README.md#createentry) - Create memory entry
* [ListEntries](docs/sdks/memorystores/README.md#listentries) - List memory entries
* [GetEntry](docs/sdks/memorystores/README.md#getentry) - Retrieve memory entry
* [UpdateEntry](docs/sdks/memorystores/README.md#updateentry) - Update memory entry
* [DeleteEntry](docs/sdks/memorystores/README.md#deleteentry) - Delete memory entry

### [Llm.Models](docs/sdks/models/README.md)

* [List](docs/sdks/models/README.md#list) - List available models
* [Get](docs/sdks/models/README.md#get) - Retrieve a model
* [GetQuota](docs/sdks/models/README.md#getquota) - Read a model's token quota
* [GetOrgTokenQuota](docs/sdks/models/README.md#getorgtokenquota) - Get an organization's token quota
* [SetOrgTokenQuota](docs/sdks/models/README.md#setorgtokenquota) - Set an organization's token quota
* [ListOrgBudgetEnforcements](docs/sdks/models/README.md#listorgbudgetenforcements) - List every organization's budget-enforcement override
* [GetOrgBudgetEnforcement](docs/sdks/models/README.md#getorgbudgetenforcement) - Get an organization's budget-enforcement setting
* [SetOrgBudgetEnforcement](docs/sdks/models/README.md#setorgbudgetenforcement) - Set an organization's budget-enforcement setting
* [ListCatalog](docs/sdks/models/README.md#listcatalog) - List the organization's model catalog
* [AddCatalogEntry](docs/sdks/models/README.md#addcatalogentry) - Define a BYO catalog model
* [UpdateCatalogEntry](docs/sdks/models/README.md#updatecatalogentry) - Update a BYO catalog model
* [DeleteCatalogEntry](docs/sdks/models/README.md#deletecatalogentry) - Remove a BYO catalog model
* [CheckCatalogHealth](docs/sdks/models/README.md#checkcataloghealth) - Check a BYO catalog model's health
* [ListCatalogOrgAccess](docs/sdks/models/README.md#listcatalogorgaccess) - List an organization's cluster model access
* [AddCatalogOrgAccess](docs/sdks/models/README.md#addcatalogorgaccess) - Add cluster model access for an organization
* [ReplaceCatalogOrgAccess](docs/sdks/models/README.md#replacecatalogorgaccess) - Replace an organization's cluster model access
* [ListCatalogModelAccess](docs/sdks/models/README.md#listcatalogmodelaccess) - List organizations with access to a cluster model
* [ListRegistry](docs/sdks/models/README.md#listregistry) - List the organization's active model registry
* [ActivateRegistryEntry](docs/sdks/models/README.md#activateregistryentry) - Activate a catalog entry
* [DeactivateRegistryEntry](docs/sdks/models/README.md#deactivateregistryentry) - Deactivate a model registry name
* [ListOrgAutoModels](docs/sdks/models/README.md#listorgautomodels) - List this org's auto-model overrides
* [PutOrgAutoModel](docs/sdks/models/README.md#putorgautomodel) - Set this org's auto policy for an endpoint
* [DeleteOrgAutoModel](docs/sdks/models/README.md#deleteorgautomodel) - Clear this org's auto-model override for an endpoint
* [ListAliases](docs/sdks/models/README.md#listaliases) - List this org's model aliases
* [CreateAlias](docs/sdks/models/README.md#createalias) - Create a model alias
* [UpdateAlias](docs/sdks/models/README.md#updatealias) - Update a model alias
* [DeleteAlias](docs/sdks/models/README.md#deletealias) - Delete a model alias
* [ListAliasHistory](docs/sdks/models/README.md#listaliashistory) - List the changes to what a model alias serves
* [RecomputeAlias](docs/sdks/models/README.md#recomputealias) - Rank a model alias's candidates now
* [GetClusterCurrency](docs/sdks/models/README.md#getclustercurrency) - Get the cluster currency
* [SetClusterCurrency](docs/sdks/models/README.md#setclustercurrency) - Set the cluster currency
* [ListClusterPrices](docs/sdks/models/README.md#listclusterprices) - List cluster-default model prices
* [SetClusterPrice](docs/sdks/models/README.md#setclusterprice) - Set a cluster-default model price
* [ClearClusterPrice](docs/sdks/models/README.md#clearclusterprice) - Clear a cluster-default model price
* [ListUnpricedModels](docs/sdks/models/README.md#listunpricedmodels) - List models with no price
* [ListOrgPrices](docs/sdks/models/README.md#listorgprices) - List an org's price overrides
* [SetOrgPrice](docs/sdks/models/README.md#setorgprice) - Set an org price override
* [ClearOrgPrice](docs/sdks/models/README.md#clearorgprice) - Clear an org price override
* [ListEffectivePrices](docs/sdks/models/README.md#listeffectiveprices) - List effective prices for the caller's models

### [Llm.Prompts](docs/sdks/prompts/README.md)

* [Create](docs/sdks/prompts/README.md#create) - Create a prompt
* [List](docs/sdks/prompts/README.md#list) - List prompts
* [Get](docs/sdks/prompts/README.md#get) - Get a prompt
* [Update](docs/sdks/prompts/README.md#update) - Update a prompt
* [Delete](docs/sdks/prompts/README.md#delete) - Delete a prompt
* [CreateVersion](docs/sdks/prompts/README.md#createversion) - Create a new version
* [ListVersions](docs/sdks/prompts/README.md#listversions) - List versions
* [GetVersion](docs/sdks/prompts/README.md#getversion) - Get a specific version
* [RestoreVersion](docs/sdks/prompts/README.md#restoreversion) - Restore a prompt version
* [Rollback](docs/sdks/prompts/README.md#rollback) - Rollback to a version

### [Llm.Responses](docs/sdks/responses/README.md)

* [Create](docs/sdks/responses/README.md#create) - Create an agent-powered response with tool support
* [List](docs/sdks/responses/README.md#list) - List all responses with pagination
* [Get](docs/sdks/responses/README.md#get) - Retrieve response by ID with status and results
* [Update](docs/sdks/responses/README.md#update) - Update a response
* [Delete](docs/sdks/responses/README.md#delete) - Permanently delete a response and its data
* [Cancel](docs/sdks/responses/README.md#cancel) - Cancel an in-progress background response
* [Wake](docs/sdks/responses/README.md#wake) - Wake a sleeping background response
* [ListInputItems](docs/sdks/responses/README.md#listinputitems) - List paginated input items for a response
* [Compact](docs/sdks/responses/README.md#compact) - Compact a conversation
* [ListPermissions](docs/sdks/responses/README.md#listpermissions) - List response permissions
* [CreatePermission](docs/sdks/responses/README.md#createpermission) - Grant a response permission
* [GetPermission](docs/sdks/responses/README.md#getpermission) - Retrieve a response permission
* [DeletePermission](docs/sdks/responses/README.md#deletepermission) - Remove a response permission

### [Llm.Secrets](docs/sdks/secrets/README.md)

* [Create](docs/sdks/secrets/README.md#create) - Create secret
* [List](docs/sdks/secrets/README.md#list) - List secrets
* [Get](docs/sdks/secrets/README.md#get) - Retrieve secret
* [Update](docs/sdks/secrets/README.md#update) - Update or rotate secret
* [Delete](docs/sdks/secrets/README.md#delete) - Delete secret

### [Llm.Skills](docs/sdks/skills/README.md)

* [Create](docs/sdks/skills/README.md#create) - Create skill
* [List](docs/sdks/skills/README.md#list) - List skills
* [Get](docs/sdks/skills/README.md#get) - Retrieve skill
* [Update](docs/sdks/skills/README.md#update) - Update skill
* [Delete](docs/sdks/skills/README.md#delete) - Delete skill
* [Content](docs/sdks/skills/README.md#content) - Download skill content
* [CreateVersion](docs/sdks/skills/README.md#createversion) - Create skill version
* [ListVersions](docs/sdks/skills/README.md#listversions) - List skill versions
* [GetVersion](docs/sdks/skills/README.md#getversion) - Retrieve skill version
* [DeleteVersion](docs/sdks/skills/README.md#deleteversion) - Delete skill version
* [VersionContent](docs/sdks/skills/README.md#versioncontent) - Download skill version content
* [ListPreconfigured](docs/sdks/skills/README.md#listpreconfigured) - List preconfigured skills
* [ListPermissions](docs/sdks/skills/README.md#listpermissions) - List skill permissions
* [CreatePermission](docs/sdks/skills/README.md#createpermission) - Grant a skill permission
* [GetPermission](docs/sdks/skills/README.md#getpermission) - Retrieve a skill permission
* [DeletePermission](docs/sdks/skills/README.md#deletepermission) - Remove a skill permission

### [Llm.Speech](docs/sdks/speech/README.md)

* [Transcribe](docs/sdks/speech/README.md#transcribe) - Speech to text transcription
* [Speak](docs/sdks/speech/README.md#speak) - Text to speech
* [SpeakStreaming](docs/sdks/speech/README.md#speakstreaming) - Streaming text to speech
* [LivekitToken](docs/sdks/speech/README.md#livekittoken) - Generate LiveKit room token
* [ListTtsHistory](docs/sdks/speech/README.md#listttshistory) - List text-to-speech history
* [GetTtsHistory](docs/sdks/speech/README.md#getttshistory) - Retrieve text-to-speech history item
* [DeleteTtsHistory](docs/sdks/speech/README.md#deletettshistory) - Delete text-to-speech history item
* [GetTtsHistoryContent](docs/sdks/speech/README.md#getttshistorycontent) - Retrieve text-to-speech audio
* [ListTranscriptionHistory](docs/sdks/speech/README.md#listtranscriptionhistory) - List speech-to-text history
* [GetTranscriptionHistory](docs/sdks/speech/README.md#gettranscriptionhistory) - Retrieve speech-to-text history item
* [DeleteTranscriptionHistory](docs/sdks/speech/README.md#deletetranscriptionhistory) - Delete speech-to-text history item
* [GetTranscriptionHistoryContent](docs/sdks/speech/README.md#gettranscriptionhistorycontent) - Retrieve speech-to-text audio

### [Llm.Usage](docs/sdks/llmusage/README.md)

* [Completions](docs/sdks/llmusage/README.md#completions) - Get completions usage
* [Responses](docs/sdks/llmusage/README.md#responses) - Get responses usage
* [Conversations](docs/sdks/llmusage/README.md#conversations) - Get conversations usage
* [Embeddings](docs/sdks/llmusage/README.md#embeddings) - Get embeddings usage
* [Rerank](docs/sdks/llmusage/README.md#rerank) - Get rerank usage
* [Decisions](docs/sdks/llmusage/README.md#decisions) - Get decisions usage
* [Extract](docs/sdks/llmusage/README.md#extract) - Get extract usage
* [Classify](docs/sdks/llmusage/README.md#classify) - Get classify usage
* [VectorStores](docs/sdks/llmusage/README.md#vectorstores) - Get vector stores usage
* [Files](docs/sdks/llmusage/README.md#files) - Get files usage
* [Costs](docs/sdks/llmusage/README.md#costs) - Get cost by model

### [Llm.VectorStores](docs/sdks/vectorstores/README.md)

* [Create](docs/sdks/vectorstores/README.md#create) - Create a vector store
* [List](docs/sdks/vectorstores/README.md#list) - List vector stores
* [Get](docs/sdks/vectorstores/README.md#get) - Retrieve a vector store
* [Update](docs/sdks/vectorstores/README.md#update) - Modify a vector store
* [Delete](docs/sdks/vectorstores/README.md#delete) - Delete a vector store
* [Search](docs/sdks/vectorstores/README.md#search) - Search a vector store
* [CreateFile](docs/sdks/vectorstores/README.md#createfile) - Add a file to a vector store
* [ListFiles](docs/sdks/vectorstores/README.md#listfiles) - List files in a vector store
* [GetFile](docs/sdks/vectorstores/README.md#getfile) - Retrieve a vector store file
* [UpdateFile](docs/sdks/vectorstores/README.md#updatefile) - Update file attributes
* [DeleteFile](docs/sdks/vectorstores/README.md#deletefile) - Remove file from vector store
* [GetFileContent](docs/sdks/vectorstores/README.md#getfilecontent) - Retrieve parsed file content
* [CreateFileBatch](docs/sdks/vectorstores/README.md#createfilebatch) - Batch add multiple files to vector store
* [GetFileBatch](docs/sdks/vectorstores/README.md#getfilebatch) - Retrieve file batch status
* [CancelFileBatch](docs/sdks/vectorstores/README.md#cancelfilebatch) - Cancel batch file processing
* [ListFilesInBatch](docs/sdks/vectorstores/README.md#listfilesinbatch) - List files in a batch
* [ListPermissions](docs/sdks/vectorstores/README.md#listpermissions) - List vector store permissions
* [CreatePermission](docs/sdks/vectorstores/README.md#createpermission) - Grant a vector store permission
* [GetPermission](docs/sdks/vectorstores/README.md#getpermission) - Retrieve a vector store permission
* [DeletePermission](docs/sdks/vectorstores/README.md#deletepermission) - Remove a vector store permission

#### [Llm.VectorStores.Connectors](docs/sdks/vectorstoresconnectors/README.md)

* [Create](docs/sdks/vectorstoresconnectors/README.md#create) - Create a vector store connector
* [List](docs/sdks/vectorstoresconnectors/README.md#list) - List vector store connectors
* [Get](docs/sdks/vectorstoresconnectors/README.md#get) - Get a vector store connector
* [Update](docs/sdks/vectorstoresconnectors/README.md#update) - Update a vector store connector
* [Delete](docs/sdks/vectorstoresconnectors/README.md#delete) - Delete a vector store connector
* [Sync](docs/sdks/vectorstoresconnectors/README.md#sync) - Sync a vector store connector once
* [Link](docs/sdks/vectorstoresconnectors/README.md#link) - Link a vector store to a connector
* [Unlink](docs/sdks/vectorstoresconnectors/README.md#unlink) - Unsync a connector from a vector store
* [ListRuns](docs/sdks/vectorstoresconnectors/README.md#listruns) - List a connector's sync runs
* [GetRun](docs/sdks/vectorstoresconnectors/README.md#getrun) - Get a sync run with its skipped and failed objects
* [ListObjects](docs/sdks/vectorstoresconnectors/README.md#listobjects) - List what a connector has mirrored
* [Browse](docs/sdks/vectorstoresconnectors/README.md#browse) - Browse a connector's location

### [Repos](docs/sdks/repos/README.md)

* [List](docs/sdks/repos/README.md#list) - List the caller's org's repositories
* [Create](docs/sdks/repos/README.md#create) - Create a repository
* [Delete](docs/sdks/repos/README.md#delete) - Delete a repository
* [Get](docs/sdks/repos/README.md#get) - Get a repository
* [Update](docs/sdks/repos/README.md#update) - Update a repository's labels

#### [Repos.Tags](docs/sdks/tags/README.md)

* [List](docs/sdks/tags/README.md#list) - List an image repository's tags
* [Delete](docs/sdks/tags/README.md#delete) - Delete an image tag

### [Retention](docs/sdks/retention/README.md)

* [GetRetentionPolicy](docs/sdks/retention/README.md#getretentionpolicy) - Get the organization's retention policy
* [UpdateRetentionPolicy](docs/sdks/retention/README.md#updateretentionpolicy) - Set the organization's retention policy

### [Sandbox](docs/sdks/sandbox/README.md)

* [Create](docs/sdks/sandbox/README.md#create) - Create Session
* [List](docs/sdks/sandbox/README.md#list) - List Sessions
* [Get](docs/sdks/sandbox/README.md#get) - Get Session
* [GetPricing](docs/sdks/sandbox/README.md#getpricing) - Get Sandbox Pricing
* [SetPricing](docs/sdks/sandbox/README.md#setpricing) - Set Sandbox Pricing
* [GetBrowserURL](docs/sdks/sandbox/README.md#getbrowserurl) - Get Browser Session URL
* [~~GetURL~~](docs/sdks/sandbox/README.md#geturl) - Get Browser Session URL (Deprecated) :warning: **Deprecated** Use [GetBrowserURL](docs/sdks/sandbox/README.md#getbrowserurl) instead.
* [ListBrowserFiles](docs/sdks/sandbox/README.md#listbrowserfiles) - List Browser Session Files
* [DownloadBrowserFile](docs/sdks/sandbox/README.md#downloadbrowserfile) - Download Browser Session File
* [UploadBrowserFile](docs/sdks/sandbox/README.md#uploadbrowserfile) - Upload Browser Session File
* [DeleteBrowserFile](docs/sdks/sandbox/README.md#deletebrowserfile) - Delete Browser Session File
* [ProxyBrowserPortRequest](docs/sdks/sandbox/README.md#proxybrowserportrequest) - Proxy Browser Port Request
* [RunCommand](docs/sdks/sandbox/README.md#runcommand) - Run Command
* [RunCode](docs/sdks/sandbox/README.md#runcode) - Run Code
* [Terminate](docs/sdks/sandbox/README.md#terminate) - Terminate Session
* [GetWorkspace](docs/sdks/sandbox/README.md#getworkspace) - Get Workspace Manifest
* [DownloadFile](docs/sdks/sandbox/README.md#downloadfile) - Download Workspace File
* [UploadFile](docs/sdks/sandbox/README.md#uploadfile) - Upload Workspace File
* [DownloadArchive](docs/sdks/sandbox/README.md#downloadarchive) - Download Workspace Archive
* [UploadArchive](docs/sdks/sandbox/README.md#uploadarchive) - Upload Workspace Archive

#### [Sandbox.Connectors](docs/sdks/sandboxconnectors/README.md)

* [List](docs/sdks/sandboxconnectors/README.md#list) - List Connectors
* [CreateAuthorizationIntent](docs/sdks/sandboxconnectors/README.md#createauthorizationintent) - Start Connector Sign-In
* [Connect](docs/sdks/sandboxconnectors/README.md#connect) - Finish Connector Sign-In
* [SetAPIKey](docs/sdks/sandboxconnectors/README.md#setapikey) - Set Connector API Key
* [Disconnect](docs/sdks/sandboxconnectors/README.md#disconnect) - Disconnect Connector
* [ListTools](docs/sdks/sandboxconnectors/README.md#listtools) - List Connector Tools
* [SetTools](docs/sdks/sandboxconnectors/README.md#settools) - Set Connector Tool Allowlist

#### [Sandbox.Environments](docs/sdks/sandboxenvironments/README.md)

* [List](docs/sdks/sandboxenvironments/README.md#list) - List Environments
* [Create](docs/sdks/sandboxenvironments/README.md#create) - Create Environment
* [Get](docs/sdks/sandboxenvironments/README.md#get) - Get Environment
* [Update](docs/sdks/sandboxenvironments/README.md#update) - Update Environment
* [Delete](docs/sdks/sandboxenvironments/README.md#delete) - Delete Environment
* [RunSetup](docs/sdks/sandboxenvironments/README.md#runsetup) - Run Environment Setup

#### [Sandbox.Github](docs/sdks/github/README.md)

* [CreateAuthorizationIntent](docs/sdks/github/README.md#createauthorizationintent) - Start GitHub Authorization
* [Connect](docs/sdks/github/README.md#connect) - Connect GitHub Account
* [GetConnection](docs/sdks/github/README.md#getconnection) - Get GitHub Connection
* [Disconnect](docs/sdks/github/README.md#disconnect) - Disconnect GitHub Account
* [ListRepositories](docs/sdks/github/README.md#listrepositories) - List GitHub Repositories
* [RefreshRepositories](docs/sdks/github/README.md#refreshrepositories) - Refresh GitHub Repositories
* [ResolveReference](docs/sdks/github/README.md#resolvereference) - Resolve GitHub Reference
* [CloneRepository](docs/sdks/github/README.md#clonerepository) - Clone GitHub Repository into Session
* [ListSessionRepositories](docs/sdks/github/README.md#listsessionrepositories) - List Session Repositories
* [AddSessionRepository](docs/sdks/github/README.md#addsessionrepository) - Add Session Repository
* [DismissSessionRepository](docs/sdks/github/README.md#dismisssessionrepository) - Dismiss Failed Session Repository
* [Push](docs/sdks/github/README.md#push) - Push Session to GitHub
* [CreateOrUpdatePullRequest](docs/sdks/github/README.md#createorupdatepullrequest) - Create or Update Pull Request

#### [Sandbox.NetworkPolicies](docs/sdks/networkpolicies/README.md)

* [Effective](docs/sdks/networkpolicies/README.md#effective) - Get Effective Network Policy
* [Get](docs/sdks/networkpolicies/README.md#get) - Get Tenant Network Policy
* [Set](docs/sdks/networkpolicies/README.md#set) - Set Tenant Network Policy
* [ListVersions](docs/sdks/networkpolicies/README.md#listversions) - List tenant network policy versions
* [RestoreVersion](docs/sdks/networkpolicies/README.md#restoreversion) - Restore a tenant network policy version

#### [Sandbox.ResourcePolicies](docs/sdks/resourcepolicies/README.md)

* [Get](docs/sdks/resourcepolicies/README.md#get) - Get Tenant Resource Policy
* [Set](docs/sdks/resourcepolicies/README.md#set) - Set Tenant Resource Policy
* [ListVersions](docs/sdks/resourcepolicies/README.md#listversions) - List tenant resource policy versions
* [RestoreVersion](docs/sdks/resourcepolicies/README.md#restoreversion) - Restore a tenant resource policy version

### [Session](docs/sdks/session/README.md)

* [GetPendingInvitation](docs/sdks/session/README.md#getpendinginvitation) - Find an unfinished invitation for the signed-in recipient
* [ExchangeSessionToken](docs/sdks/session/README.md#exchangesessiontoken) - Exchange a live session for a delegated access token

### [Status](docs/sdks/status/README.md)

* [Get](docs/sdks/status/README.md#get) - Get the service status

#### [Status.Incidents](docs/sdks/incidents/README.md)

* [List](docs/sdks/incidents/README.md#list) - List incidents
* [Get](docs/sdks/incidents/README.md#get) - Get an incident

### [Support.Cases](docs/sdks/cases/README.md)

* [List](docs/sdks/cases/README.md#list) - List support cases
* [Create](docs/sdks/cases/README.md#create) - Open a support case
* [Get](docs/sdks/cases/README.md#get) - Get a support case
* [Comment](docs/sdks/cases/README.md#comment) - Comment on a support case
* [Resolve](docs/sdks/cases/README.md#resolve) - Resolve a support case

### [ToolPolicy](docs/sdks/toolpolicy/README.md)

* [ListToolApprovals](docs/sdks/toolpolicy/README.md#listtoolapprovals) - List tool approvals
* [CountToolApprovals](docs/sdks/toolpolicy/README.md#counttoolapprovals) - Count pending tool approvals
* [GetToolApproval](docs/sdks/toolpolicy/README.md#gettoolapproval) - Retrieve a tool approval
* [DecideToolApproval](docs/sdks/toolpolicy/README.md#decidetoolapproval) - Decide a tool approval
* [GetToolPolicy](docs/sdks/toolpolicy/README.md#gettoolpolicy) - Get the tool policy
* [UpdateToolPolicy](docs/sdks/toolpolicy/README.md#updatetoolpolicy) - Replace the tool policy
* [DeleteToolPolicy](docs/sdks/toolpolicy/README.md#deletetoolpolicy) - Delete the tool policy

### [Tracking.Experiments](docs/sdks/experiments/README.md)

* [Create](docs/sdks/experiments/README.md#create) - Create
* [Search](docs/sdks/experiments/README.md#search) - Search
* [Get](docs/sdks/experiments/README.md#get) - Get
* [GetByName](docs/sdks/experiments/README.md#getbyname) - GetByName
* [Delete](docs/sdks/experiments/README.md#delete) - Delete
* [Restore](docs/sdks/experiments/README.md#restore) - Restore

### [Tracking.Runs](docs/sdks/runs/README.md)

* [Create](docs/sdks/runs/README.md#create) - Create
* [Get](docs/sdks/runs/README.md#get) - Get
* [Search](docs/sdks/runs/README.md#search) - Search
* [Update](docs/sdks/runs/README.md#update) - Update
* [Delete](docs/sdks/runs/README.md#delete) - Delete
* [Restore](docs/sdks/runs/README.md#restore) - Restore
* [LogMetric](docs/sdks/runs/README.md#logmetric) - LogMetric
* [LogParameter](docs/sdks/runs/README.md#logparameter) - LogParameter
* [SetTag](docs/sdks/runs/README.md#settag) - SetTag
* [DeleteTag](docs/sdks/runs/README.md#deletetag) - DeleteTag
* [LogBatch](docs/sdks/runs/README.md#logbatch) - LogBatch
* [LogInputs](docs/sdks/runs/README.md#loginputs) - LogInputs
* [GetMetricHistory](docs/sdks/runs/README.md#getmetrichistory) - GetMetricHistory

### [Usage](docs/sdks/usage/README.md)

* [Sandbox](docs/sdks/usage/README.md#sandbox) - Get Sandbox Usage
* [Costs](docs/sdks/usage/README.md#costs) - Aggregate cost by dimension
* [ListRecords](docs/sdks/usage/README.md#listrecords) - List usage records

</details>
<!-- End Available Resources and Operations [operations] -->

<!-- Start Server-sent event streaming [eventstream] -->
## Server-sent event streaming

[Server-sent events][mdn-sse] are used to stream content from certain
operations. These operations will expose the stream as an iterable that
can be consumed using a simple `for` loop. The loop will
terminate when the server no longer has any events to send and closes the
underlying connection.

```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/components"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Responses.Create(ctx, components.ResponsesCreateRequest{
		Model: "meetkai:functionary-urdu-mini-pak",
		Input: mka1.Pointer(components.CreateResponsesCreateRequestInputStr(
			"What is the capital of France?",
		)),
	}, nil)
	if err != nil {
		log.Fatal(err)
	}
	if res.ResponseObject != nil {
		defer res.Object.Close()

		for res.Object.Next() {
			event := res.Object.Value()
			log.Print(event)
			// Handle the event
		}
	}
}

```

[mdn-sse]: https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events
<!-- End Server-sent event streaming [eventstream] -->

<!-- Start Retries [retries] -->
## Retries

Some of the endpoints in this SDK support retries. If you use the SDK without any configuration, it will fall back to the default retry strategy provided by the API. However, the default retry strategy can be overridden on a per-operation basis, or across the entire SDK.

To change the default retry strategy for a single API call, simply provide a `retry.Config` object to the call by using the `WithRetries` option:
```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/retry"
	"log"
	"models/operations"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Audit.GetRequestTrace(ctx, "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12", operations.WithRetries(
		retry.Config{
			Strategy: "backoff",
			Backoff: &retry.BackoffStrategy{
				InitialInterval: 1,
				MaxInterval:     50,
				Exponent:        1.1,
				MaxElapsedTime:  100,
			},
			RetryConnectionErrors: false,
		}))
	if err != nil {
		log.Fatal(err)
	}
	if res.Object != nil {
		// handle response
	}
}

```

If you'd like to override the default retry strategy for all operations that support retries, you can use the `WithRetryConfig` option at SDK initialization:
```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/retry"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithRetryConfig(
			retry.Config{
				Strategy: "backoff",
				Backoff: &retry.BackoffStrategy{
					InitialInterval: 1,
					MaxInterval:     50,
					Exponent:        1.1,
					MaxElapsedTime:  100,
				},
				RetryConnectionErrors: false,
			}),
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Audit.GetRequestTrace(ctx, "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")
	if err != nil {
		log.Fatal(err)
	}
	if res.Object != nil {
		// handle response
	}
}

```
<!-- End Retries [retries] -->

<!-- Start Error Handling [errors] -->
## Error Handling

Handling errors in this SDK should largely match your expectations. All operations return a response object or an error, they will never return both.

By Default, an API error will return `apierrors.APIError`. When custom error responses are specified for an operation, the SDK may also return their associated error. You can refer to respective *Errors* tables in SDK docs for more details on possible error types for each operation.

For example, the `Content` function may return the following errors:

| Error Type                                  | Status Code | Content Type     |
| ------------------------------------------- | ----------- | ---------------- |
| apierrors.GetFileContentBadRequestError     | 400         | application/json |
| apierrors.GetFileContentUnauthorizedError   | 401         | application/json |
| apierrors.GetFileContentNotFoundError       | 404         | application/json |
| apierrors.GetFileContentInternalServerError | 500         | application/json |
| apierrors.APIError                          | 4XX, 5XX    | \*/\*            |

### Example

```go
package main

import (
	"context"
	"errors"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/apierrors"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Files.Content(ctx, "file-abc123", nil)
	if err != nil {

		var e *apierrors.GetFileContentBadRequestError
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.GetFileContentUnauthorizedError
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.GetFileContentNotFoundError
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.GetFileContentInternalServerError
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}

		var e *apierrors.APIError
		if errors.As(err, &e) {
			// handle error
			log.Fatal(e.Error())
		}
	}
}

```
<!-- End Error Handling [errors] -->

<!-- Start Server Selection [server] -->
## Server Selection

### Select Server by Index

You can override the default server globally using the `WithServerIndex(serverIndex int)` option when initializing the SDK client instance. The selected server will then be used as the default on the operations that use it. This table lists the indexes associated with the available servers:

| #   | Server                   | Description                                            |
| --- | ------------------------ | ------------------------------------------------------ |
| 0   | `https://apigw.mka1.com` | MKA1 API Gateway                                       |
| 1   | `/`                      | Relative server URL (configurable via SDK constructor) |

#### Example

```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithServerIndex(0),
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Audit.GetRequestTrace(ctx, "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")
	if err != nil {
		log.Fatal(err)
	}
	if res.Object != nil {
		// handle response
	}
}

```

### Override Server URL Per-Client

The default server can also be overridden globally using the `WithServerURL(serverURL string)` option when initializing the SDK client instance. For example:
```go
package main

import (
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
	ctx := context.Background()

	s := mka1.New(
		mka1.WithServerURL("https://apigw.mka1.com"),
		mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
	)

	res, err := s.Llm.Audit.GetRequestTrace(ctx, "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")
	if err != nil {
		log.Fatal(err)
	}
	if res.Object != nil {
		// handle response
	}
}

```
<!-- End Server Selection [server] -->

<!-- Start Custom HTTP Client [http-client] -->
## Custom HTTP Client

The Go SDK makes API calls that wrap an internal HTTP client. The requirements for the HTTP client are very simple. It must match this interface:

```go
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}
```

The built-in `net/http` client satisfies this interface and a default client based on the built-in is provided by default. To replace this default with a client of your own, you can implement this interface yourself or provide your own client configured as desired. Here's a simple example, which adds a client with a 30 second timeout.

```go
import (
	"net/http"
	"time"

	"github.com/MeetKai/mka1-sdks/go"
)

var (
	httpClient = &http.Client{Timeout: 30 * time.Second}
	sdkClient  = mka1.New(mka1.WithClient(httpClient))
)
```

This can be a convenient way to configure timeouts, cookies, proxies, custom headers, and other low-level configuration.
<!-- End Custom HTTP Client [http-client] -->

<!-- Start Special Types [types] -->
## Special Types

This SDK defines the following custom types to assist with marshalling and unmarshalling data.

### Date

`types.Date` is a wrapper around time.Time that allows for JSON marshaling a date string formatted as "2006-01-02".

#### Usage

```go
d1 := types.NewDate(time.Now()) // returns *types.Date

d2 := types.DateFromTime(time.Now()) // returns types.Date

d3, err := types.NewDateFromString("2019-01-01") // returns *types.Date, error

d4, err := types.DateFromString("2019-01-01") // returns types.Date, error

d5 := types.MustNewDateFromString("2019-01-01") // returns *types.Date and panics on error

d6 := types.MustDateFromString("2019-01-01") // returns types.Date and panics on error
```
<!-- End Special Types [types] -->

<!-- Placeholder for Future Speakeasy SDK Sections -->

# Development

## Maturity

This SDK is in beta, and there may be breaking changes between versions without a major version update. Therefore, we recommend pinning usage
to a specific package version. This way, you can install the same version each time without breaking changes unless you are intentionally
looking for the latest version.

## Contributions

While we value open-source contributions to this SDK, this library is generated programmatically. Any manual changes added to internal files will be overwritten on the next generation. 
We look forward to hearing your feedback. Feel free to open a PR or an issue with a proof of concept and we'll do our best to include it in a future release. 

### SDK Created by [Speakeasy](https://www.speakeasy.com/?utm_source=mka1&utm_campaign=go)
