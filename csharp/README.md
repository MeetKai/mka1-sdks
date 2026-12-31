# MKA1 C# SDK

Official C# SDK for the MKA1 API.

Use `MeetKai.MKA1` to call MKA1 from .NET applications. The SDK includes typed clients for responses, agents, files, vector stores, evals, usage, model registry operations, guardrails, sandbox APIs, and more.

Full product and API documentation lives at [docs.mka1.com](https://docs.mka1.com).

<!-- Start Summary [summary] -->
## Summary

MKA1 API: The MKA1 API is a RESTful API that provides access to the MKA1 platform. Learn how to get started with the API and the TypeScript SDK [here](https://mka1.apidocumentation.com/guides/getting-started).
<!-- End Summary [summary] -->

<!-- Start Table of Contents [toc] -->
## Table of Contents
<!-- $toc-max-depth=2 -->
* [MKA1 C# SDK](#mka1-c-sdk)
  * [SDK Installation](#sdk-installation)
  * [SDK Example Usage](#sdk-example-usage)
  * [Authentication](#authentication)
  * [Available Resources and Operations](#available-resources-and-operations)
  * [Server-sent event streaming](#server-sent-event-streaming)
  * [Retries](#retries)
  * [Error Handling](#error-handling)
  * [Server Selection](#server-selection)
  * [Custom HTTP Client](#custom-http-client)
* [Development](#development)
  * [Maturity](#maturity)
  * [Contributions](#contributions)

<!-- End Table of Contents [toc] -->

<!-- Start SDK Installation [installation] -->
## SDK Installation

To add a reference to a local instance of the SDK in a .NET project:
```bash
dotnet add reference src/MeetKai/MKA1/MeetKai.MKA1.csproj
```
<!-- End SDK Installation [installation] -->

<!-- Start SDK Example Usage [usage] -->
## SDK Example Usage

### Example

```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;

var sdk = new SDK(bearerAuth: "<YOUR_BEARER_TOKEN_HERE>");

var res = await sdk.Llm.Audit.GetRequestTraceAsync(requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12");

// handle response
```
<!-- End SDK Example Usage [usage] -->

<!-- Start Authentication [security] -->
## Authentication

### Per-Client Security Schemes

This SDK supports the following security scheme globally:

| Name         | Type | Scheme      |
| ------------ | ---- | ----------- |
| `BearerAuth` | http | HTTP Bearer |

To authenticate with the API the `BearerAuth` parameter must be set when initializing the SDK client instance. For example:
```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;

var sdk = new SDK(bearerAuth: "<YOUR_BEARER_TOKEN_HERE>");

var res = await sdk.Llm.Audit.GetRequestTraceAsync(requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12");

// handle response
```

### Per-Operation Security Schemes

Some operations in this SDK require the security scheme to be specified at the request level. For example:
```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Requests;

var sdk = new SDK();

var res = await sdk.Auth.Orgs.AddMemberAsync(
    security: new AddOrgMemberSecurity() {

    }, orgId: "<id>", body: new AddOrgMemberRequestBody() {
        Email = "Juwan_Gleichner@gmail.com",
    }
);

// handle response
```
<!-- End Authentication [security] -->

## Available Resources and Operations

The per-operation reference, with request and response shapes and examples for every SDK, is at [docs.mka1.com/api-reference](https://docs.mka1.com/api-reference).

<!-- No Available Resources and Operations [operations] -->

<!-- Start Server-sent event streaming [eventstream] -->
## Server-sent event streaming

Server-sent events (SSE) are used to stream content from certain operations. SSE is a web standard that allows a server to push data to a client over a single HTTP connection in real-time.

These operations return an instance of `EventStream`, which implements `IAsyncEnumerable<T>`, `IAsyncDisposable` and `IDisposable`. An `EventStream` can only be consumed once and cannot be replayed.

Consume the stream with `await foreach`, which reads events as they arrive and disposes the stream when enumeration ends. To cancel iteration, pass the same `CancellationToken` to the operation and to `eventStream.WithCancellation(cancellationToken)`.

```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;
using MeetKai.MKA1.Types.Requests;

var sdk = new SDK(bearerAuth: "<YOUR_BEARER_TOKEN_HERE>");

var res = await sdk.Llm.Responses.CreateAsync(body: new ResponsesCreateRequest() {
    Model = "meetkai:functionary-urdu-mini-pak",
    Input = ResponsesCreateRequestInput.CreateStr(
        "What is the capital of France?"
    ),
});

// Handle event stream response
var eventStream = res.Object;
if (eventStream != null)
{
    await foreach (CreateResponseResponseBody eventData in eventStream)
    {
        // handle eventData
    }
}
// Handle JSON response
else if (res.ResponseObject != null)
{
    // handle JSON response
    var jsonResponse = res.ResponseObject;
}
```

For finer-grained control, you may call `Next()` until it returns `null`. `Next()` never disposes the `EventStream`, so wrap it in `using`/`await using` or dispose it explicitly.
<!-- End Server-sent event streaming [eventstream] -->

<!-- Start Retries [retries] -->
## Retries

Some of the endpoints in this SDK support retries. If you use the SDK without any configuration, it will fall back to the default retry strategy provided by the API. However, the default retry strategy can be overridden on a per-operation basis, or across the entire SDK.

To change the default retry strategy for a single API call, simply pass a `RetryConfig` to the call:
```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;

var sdk = new SDK(bearerAuth: "<YOUR_BEARER_TOKEN_HERE>");

var res = await sdk.Llm.Audit.GetRequestTraceAsync(
    retryConfig: new RetryConfig(
        strategy: RetryConfig.RetryStrategy.BACKOFF,
        backoff: new BackoffStrategy(
            initialIntervalMs: 1L,
            maxIntervalMs: 50L,
            maxElapsedTimeMs: 100L,
            exponent: 1.1
        ),
        retryConnectionErrors: false
    ),
    requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12"
);

// handle response
```

If you'd like to override the default retry strategy for all operations that support retries, you can use the `RetryConfig` optional parameter when intitializing the SDK:
```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;

var sdk = new SDK(
    retryConfig: new RetryConfig(
        strategy: RetryConfig.RetryStrategy.BACKOFF,
        backoff: new BackoffStrategy(
            initialIntervalMs: 1L,
            maxIntervalMs: 50L,
            maxElapsedTimeMs: 100L,
            exponent: 1.1
        ),
        retryConnectionErrors: false
    ),
    bearerAuth: "<YOUR_BEARER_TOKEN_HERE>"
);

var res = await sdk.Llm.Audit.GetRequestTraceAsync(requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12");

// handle response
```
<!-- End Retries [retries] -->

<!-- Start Error Handling [errors] -->
## Error Handling

[`SDKException`](./src/MeetKai/MKA1/Types/Errors/SDKException.cs) is the base exception class for all HTTP error responses. It has the following properties:

| Property      | Type                  | Description           |
|---------------|-----------------------|-----------------------|
| `Message`     | *string*              | Error message         |
| `Request`     | *HttpRequestMessage*  | HTTP request object   |
| `Response`    | *HttpResponseMessage* | HTTP response object  |

Some exceptions in this SDK include an additional `Payload` field, which will contain deserialized custom error data when present. Possible exceptions are listed in the [Error Classes](#error-classes) section.

### Example

```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;
using MeetKai.MKA1.Types.Errors;
using MeetKai.MKA1.Types.Requests;

var sdk = new SDK(bearerAuth: "<YOUR_BEARER_TOKEN_HERE>");

try
{
    var res = await sdk.Llm.Files.ContentAsync(fileId: "file-abc123");

    // handle response
}
catch (SDKException ex) // all SDK exceptions inherit from SDKException
{
    // ex.ToString() provides a detailed error message
    System.Console.WriteLine(ex);

    // Base exception fields
    HttpRequestMessage request = ex.Request;
    HttpResponseMessage response = ex.Response;
    var statusCode = (int)response.StatusCode;
    var responseBody = ex.Body;

    if (ex is GetFileContentBadRequestException) // different exceptions may be thrown depending on the method
    {
        // Check error data fields
        GetFileContentBadRequestExceptionPayload payload = ex.Payload;
        BadRequestError Error = payload.Error;
        HTTPMetadata HttpMeta = payload.HttpMeta;
    }

    // An underlying cause may be provided
    if (ex.InnerException != null)
    {
        Exception cause = ex.InnerException;
    }
}
catch (OperationCanceledException ex)
{
    // CancellationToken was cancelled
}
catch (System.Net.Http.HttpRequestException ex)
{
    // Check ex.InnerException for Network connectivity errors
}
```

### Error Classes

**Primary exception:**
* [`SDKException`](./src/MeetKai/MKA1/Types/Errors/SDKException.cs): The base class for HTTP error responses.

<details><summary>Less common exceptions (884)</summary>

* [`System.Net.Http.HttpRequestException`](https://learn.microsoft.com/en-us/dotnet/api/system.net.http.httprequestexception): Network connectivity error. For more details about the underlying cause, inspect the `ex.InnerException`.

* Inheriting from [`SDKException`](./src/MeetKai/MKA1/Types/Errors/SDKException.cs):
  * [`ErrorEnvelope`](./src/MeetKai/MKA1/Types/Errors/ErrorEnvelope.cs): Applicable to 61 of 768 methods.*
  * [`HTTPValidationError`](./src/MeetKai/MKA1/Types/Errors/HTTPValidationError.cs): Validation Error. Status code `422`. Applicable to 57 of 768 methods.*
  * [`FeatureFlagError`](./src/MeetKai/MKA1/Types/Errors/FeatureFlagError.cs): The request is malformed or fails validation. Applicable to 22 of 768 methods.*
  * [`AuditApiError`](./src/MeetKai/MKA1/Types/Errors/AuditApiError.cs): Applicable to 19 of 768 methods.*
  * [`AnalyticsError`](./src/MeetKai/MKA1/Types/Errors/AnalyticsError.cs): Request failed. Applicable to 12 of 768 methods.*
  * [`GdprProblemException`](./src/MeetKai/MKA1/Types/Errors/GdprProblemException.cs): The organization's ID cannot be exported, or scope is not cluster or was passed with orgId. Applicable to 9 of 768 methods.*
  * [`SupportApiError`](./src/MeetKai/MKA1/Types/Errors/SupportApiError.cs): Applicable to 8 of 768 methods.*
  * [`RepoError`](./src/MeetKai/MKA1/Types/Errors/RepoError.cs): The uniform error envelope. `error` is a stable machine-readable code and `correlation_id` identifies the request in logs. A single valid `X-Correlation-ID` is preserved. The service generates an ID when the header is missing or invalid. Applicable to 7 of 768 methods.*
  * [`ExchangeSessionTokenBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ExchangeSessionTokenBadRequestException.cs): Invalid request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetFileContentBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetFileContentBadRequestException.cs): Invalid request - File ID is required. Status code `400`. Applicable to 1 of 768 methods.*
  * [`AddOrgMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/AddOrgMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrgMembersBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrgMembersBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrganizationInvitationHistoryBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrganizationInvitationHistoryBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`InviteOrgMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/InviteOrgMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrgRolesBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRolesBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateOrgRoleBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgRoleBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRoleBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRoleBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgRoleBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgRoleBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`SetOrgMemberRolesBadRequestException`](./src/MeetKai/MKA1/Types/Errors/SetOrgMemberRolesBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgMeBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgMeBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListSsoProvidersBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListSsoProvidersBadRequestException.cs): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetSsoProviderBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetSsoProviderBadRequestException.cs): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RegisterSsoProviderBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RegisterSsoProviderBadRequestException.cs): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoProviderCredentialsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoProviderCredentialsBadRequestException.cs): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteSsoProviderBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteSsoProviderBadRequestException.cs): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RequestSsoDomainVerificationBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RequestSsoDomainVerificationBadRequestException.cs): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
  * [`VerifySsoDomainBadRequestException`](./src/MeetKai/MKA1/Types/Errors/VerifySsoDomainBadRequestException.cs): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetSsoPolicyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetSsoPolicyBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoPolicyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoPolicyBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationBadRequestException.cs): Invalid JSON or metadata patch. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgQuotaBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgQuotaBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgQuotaBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgQuotaBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgRateLimitBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgRateLimitBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRateLimitBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRateLimitBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgInboundRulesBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgInboundRulesBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgInboundRulesBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgInboundRulesBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgEndUserIdentityBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgEndUserIdentityBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgEndUserIdentityBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgEndUserIdentityBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgServicedByBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgServicedByBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgServicedByBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgServicedByBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgScimBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgScimBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetNetworkPolicyAccessBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetNetworkPolicyAccessBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateTeamBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateTeamBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListTeamsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListTeamsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetTeamBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetTeamBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteTeamBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteTeamBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`AddTeamMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/AddTeamMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListTeamMembersBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListTeamMembersBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RemoveTeamMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RemoveTeamMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`AttachTeamGroupBadRequestException`](./src/MeetKai/MKA1/Types/Errors/AttachTeamGroupBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListTeamGroupsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListTeamGroupsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DetachTeamGroupBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DetachTeamGroupBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateScopedApiKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateScopedApiKeyBadRequestException.cs): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListScopedApiKeysBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListScopedApiKeysBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateScopedApiKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateScopedApiKeyBadRequestException.cs): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RegenerateScopedApiKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RegenerateScopedApiKeyBadRequestException.cs): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteScopedApiKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteScopedApiKeyBadRequestException.cs): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ExchangeApiKeyTokenBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ExchangeApiKeyTokenBadRequestException.cs): Invalid JSON or request fields. Each detail identifies the invalid field. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetJwtFromKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetJwtFromKeyBadRequestException.cs): Invalid JSON or request fields. Each detail identifies the invalid field. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateGroupBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateGroupBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListGroupsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListGroupsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetGroupBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetGroupBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateGroupBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateGroupBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteGroupBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteGroupBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`AddGroupUserBadRequestException`](./src/MeetKai/MKA1/Types/Errors/AddGroupUserBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListGroupUsersBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListGroupUsersBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RemoveGroupUserBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RemoveGroupUserBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateServiceAccountBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateServiceAccountBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetServiceAccountBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetServiceAccountBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountApiKeysBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountApiKeysBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountApiKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountApiKeyBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountApiKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountApiKeyBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RegenerateServiceAccountApiKeyBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RegenerateServiceAccountApiKeyBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RegisterOrgAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RegisterOrgAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOrgAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOrgAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`SubmitOrgAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/SubmitOrgAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RotateOrgAppSecretBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RotateOrgAppSecretBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppCatalogBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppCatalogBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppSubscriptionsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppSubscriptionsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`AddOrgAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/AddOrgAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateClusterInviteBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterInviteBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListClusterInvitesBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListClusterInvitesBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterInviteBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterInviteBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RevokeClusterInviteBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RevokeClusterInviteBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgDefaultsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgDefaultsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterOrgDefaultsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterOrgDefaultsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgBadRequestException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListClusterOrgsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListClusterOrgsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterOrgBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterOrgBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`AddClusterOrgMemberBadRequestException`](./src/MeetKai/MKA1/Types/Errors/AddClusterOrgMemberBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`InviteClusterOrgMembersBadRequestException`](./src/MeetKai/MKA1/Types/Errors/InviteClusterOrgMembersBadRequestException.cs): Invalid body or batch size. Status code `400`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterOrgBadRequestException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterOrgBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterOrgBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterOrgBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RequestOwnerKeyRecoveryBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RequestOwnerKeyRecoveryBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListOwnerKeyRecoveriesBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListOwnerKeyRecoveriesBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetOwnerKeyRecoveryBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetOwnerKeyRecoveryBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ApproveOwnerKeyRecoveryBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ApproveOwnerKeyRecoveryBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RejectOwnerKeyRecoveryBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RejectOwnerKeyRecoveryBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ListClusterAppsBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ListClusterAppsBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetClusterAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetClusterAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`ApproveClusterAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/ApproveClusterAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`RejectClusterAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/RejectClusterAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterAppBadRequestException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterAppBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetClusterInviteInfoBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetClusterInviteInfoBadRequestException.cs): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteBadRequestException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteBadRequestException.cs): Bad request. `code: "reserved_org_slug"` distinguishes a slug that nobody may hold from the 409 returned when another org already holds it. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetMemberModelAccessBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetMemberModelAccessBadRequestException.cs): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
  * [`SetMemberModelAccessBadRequestException`](./src/MeetKai/MKA1/Types/Errors/SetMemberModelAccessBadRequestException.cs): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetTeamModelAccessBadRequestException`](./src/MeetKai/MKA1/Types/Errors/GetTeamModelAccessBadRequestException.cs): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
  * [`SetTeamModelAccessBadRequestException`](./src/MeetKai/MKA1/Types/Errors/SetTeamModelAccessBadRequestException.cs): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
  * [`GetPendingInvitationUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetPendingInvitationUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ExchangeSessionTokenUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ExchangeSessionTokenUnauthorizedException.cs): Missing, invalid, revoked or expiring session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetFileContentUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetFileContentUnauthorizedException.cs): Unauthorized - Invalid or missing authentication. Status code `401`. Applicable to 1 of 768 methods.*
  * [`AddOrgMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/AddOrgMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrgMembersUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrgMembersUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrganizationInvitationHistoryUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrganizationInvitationHistoryUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`InviteOrgMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/InviteOrgMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrgRolesUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRolesUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateOrgRoleUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgRoleUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRoleUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRoleUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgRoleUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgRoleUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`SetOrgMemberRolesUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/SetOrgMemberRolesUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgMeUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgMeUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListSsoProvidersUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListSsoProvidersUnauthorizedException.cs): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetSsoProviderUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetSsoProviderUnauthorizedException.cs): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RegisterSsoProviderUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RegisterSsoProviderUnauthorizedException.cs): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoProviderCredentialsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoProviderCredentialsUnauthorizedException.cs): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteSsoProviderUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteSsoProviderUnauthorizedException.cs): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RequestSsoDomainVerificationUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RequestSsoDomainVerificationUnauthorizedException.cs): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`VerifySsoDomainUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/VerifySsoDomainUnauthorizedException.cs): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetSsoPolicyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetSsoPolicyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoPolicyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoPolicyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgQuotaUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgQuotaUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgQuotaUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgQuotaUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgRateLimitUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgRateLimitUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRateLimitUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRateLimitUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgInboundRulesUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgInboundRulesUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgInboundRulesUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgInboundRulesUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgEndUserIdentityUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgEndUserIdentityUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgEndUserIdentityUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgEndUserIdentityUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgServicedByUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgServicedByUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgServicedByUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgServicedByUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgScimUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgScimUnauthorizedException.cs): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimUnauthorizedException.cs): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsUnauthorizedException.cs): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimUnauthorizedException.cs): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenUnauthorizedException.cs): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenUnauthorizedException.cs): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetNetworkPolicyAccessUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetNetworkPolicyAccessUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateTeamUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateTeamUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListTeamsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListTeamsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetTeamUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetTeamUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteTeamUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteTeamUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`AddTeamMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/AddTeamMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListTeamMembersUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListTeamMembersUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RemoveTeamMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RemoveTeamMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`AttachTeamGroupUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/AttachTeamGroupUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListTeamGroupsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListTeamGroupsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DetachTeamGroupUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DetachTeamGroupUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateScopedApiKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateScopedApiKeyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListScopedApiKeysUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListScopedApiKeysUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateScopedApiKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateScopedApiKeyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RegenerateScopedApiKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RegenerateScopedApiKeyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteScopedApiKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteScopedApiKeyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ExchangeApiKeyTokenUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ExchangeApiKeyTokenUnauthorizedException.cs): Missing or invalid API key, or requested permissions exceed the key scopes. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetJwtFromKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetJwtFromKeyUnauthorizedException.cs): Missing or invalid API key, or requested permissions exceed the key scopes. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateGroupUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateGroupUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListGroupsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListGroupsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetGroupUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetGroupUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateGroupUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateGroupUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteGroupUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteGroupUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`AddGroupUserUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/AddGroupUserUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListGroupUsersUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListGroupUsersUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RemoveGroupUserUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RemoveGroupUserUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateServiceAccountUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateServiceAccountUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetServiceAccountUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetServiceAccountUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountApiKeysUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountApiKeysUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountApiKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountApiKeyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountApiKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountApiKeyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RegenerateServiceAccountApiKeyUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RegenerateServiceAccountApiKeyUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RegisterOrgAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RegisterOrgAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOrgAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOrgAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`SubmitOrgAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/SubmitOrgAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RotateOrgAppSecretUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RotateOrgAppSecretUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppCatalogUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppCatalogUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppSubscriptionsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppSubscriptionsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`AddOrgAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/AddOrgAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateClusterInviteUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterInviteUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListClusterInvitesUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListClusterInvitesUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterInviteUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterInviteUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RevokeClusterInviteUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RevokeClusterInviteUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgDefaultsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgDefaultsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterOrgDefaultsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterOrgDefaultsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListClusterOrgsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListClusterOrgsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterOrgUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterOrgUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`AddClusterOrgMemberUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/AddClusterOrgMemberUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`InviteClusterOrgMembersUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/InviteClusterOrgMembersUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterOrgUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterOrgUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterOrgUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterOrgUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RequestOwnerKeyRecoveryUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RequestOwnerKeyRecoveryUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListOwnerKeyRecoveriesUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListOwnerKeyRecoveriesUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetOwnerKeyRecoveryUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetOwnerKeyRecoveryUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ApproveOwnerKeyRecoveryUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ApproveOwnerKeyRecoveryUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RejectOwnerKeyRecoveryUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RejectOwnerKeyRecoveryUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ListClusterAppsUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ListClusterAppsUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetClusterAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetClusterAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`ApproveClusterAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/ApproveClusterAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`RejectClusterAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/RejectClusterAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterAppUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterAppUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetClusterInviteInfoUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetClusterInviteInfoUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetMemberModelAccessUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetMemberModelAccessUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`SetMemberModelAccessUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/SetMemberModelAccessUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetTeamModelAccessUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/GetTeamModelAccessUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`SetTeamModelAccessUnauthorizedException`](./src/MeetKai/MKA1/Types/Errors/SetTeamModelAccessUnauthorizedException.cs): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
  * [`GetPendingInvitationForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetPendingInvitationForbiddenException.cs): Forbidden. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ExchangeSessionTokenForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ExchangeSessionTokenForbiddenException.cs): Active organization or team is missing or inaccessible. Status code `403`. Applicable to 1 of 768 methods.*
  * [`AddOrgMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/AddOrgMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrgMembersForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrgMembersForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrganizationInvitationHistoryForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrganizationInvitationHistoryForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`InviteOrgMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/InviteOrgMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrgRolesForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRolesForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateOrgRoleForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgRoleForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRoleForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRoleForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgRoleForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgRoleForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`SetOrgMemberRolesForbiddenException`](./src/MeetKai/MKA1/Types/Errors/SetOrgMemberRolesForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgMeForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgMeForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListSsoProvidersForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListSsoProvidersForbiddenException.cs): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetSsoProviderForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetSsoProviderForbiddenException.cs): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
  * [`RegisterSsoProviderForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RegisterSsoProviderForbiddenException.cs): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoProviderCredentialsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoProviderCredentialsForbiddenException.cs): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteSsoProviderForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteSsoProviderForbiddenException.cs): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
  * [`RequestSsoDomainVerificationForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RequestSsoDomainVerificationForbiddenException.cs): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
  * [`VerifySsoDomainForbiddenException`](./src/MeetKai/MKA1/Types/Errors/VerifySsoDomainForbiddenException.cs): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetSsoPolicyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetSsoPolicyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoPolicyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoPolicyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgQuotaForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgQuotaForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgQuotaForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgQuotaForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgRateLimitForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgRateLimitForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRateLimitForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRateLimitForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgInboundRulesForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgInboundRulesForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgInboundRulesForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgInboundRulesForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgEndUserIdentityForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgEndUserIdentityForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgEndUserIdentityForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgEndUserIdentityForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgServicedByForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgServicedByForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgServicedByForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgServicedByForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgScimForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgScimForbiddenException.cs): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimForbiddenException.cs): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsForbiddenException.cs): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimForbiddenException.cs): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenForbiddenException.cs): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenForbiddenException.cs): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetNetworkPolicyAccessForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetNetworkPolicyAccessForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateTeamForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateTeamForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListTeamsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListTeamsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetTeamForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetTeamForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteTeamForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteTeamForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`AddTeamMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/AddTeamMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListTeamMembersForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListTeamMembersForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RemoveTeamMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RemoveTeamMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`AttachTeamGroupForbiddenException`](./src/MeetKai/MKA1/Types/Errors/AttachTeamGroupForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListTeamGroupsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListTeamGroupsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DetachTeamGroupForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DetachTeamGroupForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateScopedApiKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateScopedApiKeyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListScopedApiKeysForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListScopedApiKeysForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateScopedApiKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateScopedApiKeyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RegenerateScopedApiKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RegenerateScopedApiKeyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteScopedApiKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteScopedApiKeyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ExchangeApiKeyTokenForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ExchangeApiKeyTokenForbiddenException.cs): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetJwtFromKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetJwtFromKeyForbiddenException.cs): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateGroupForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateGroupForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListGroupsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListGroupsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetGroupForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetGroupForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateGroupForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateGroupForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteGroupForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteGroupForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`AddGroupUserForbiddenException`](./src/MeetKai/MKA1/Types/Errors/AddGroupUserForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListGroupUsersForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListGroupUsersForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RemoveGroupUserForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RemoveGroupUserForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateServiceAccountForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateServiceAccountForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetServiceAccountForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetServiceAccountForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountApiKeysForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountApiKeysForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountApiKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountApiKeyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountApiKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountApiKeyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RegenerateServiceAccountApiKeyForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RegenerateServiceAccountApiKeyForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RegisterOrgAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RegisterOrgAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOrgAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOrgAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`SubmitOrgAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/SubmitOrgAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RotateOrgAppSecretForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RotateOrgAppSecretForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppCatalogForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppCatalogForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppSubscriptionsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppSubscriptionsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`AddOrgAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/AddOrgAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateClusterInviteForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterInviteForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListClusterInvitesForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListClusterInvitesForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterInviteForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterInviteForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RevokeClusterInviteForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RevokeClusterInviteForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgDefaultsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgDefaultsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterOrgDefaultsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterOrgDefaultsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgForbiddenException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListClusterOrgsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListClusterOrgsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterOrgForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterOrgForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`AddClusterOrgMemberForbiddenException`](./src/MeetKai/MKA1/Types/Errors/AddClusterOrgMemberForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`InviteClusterOrgMembersForbiddenException`](./src/MeetKai/MKA1/Types/Errors/InviteClusterOrgMembersForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterOrgForbiddenException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterOrgForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterOrgForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterOrgForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RequestOwnerKeyRecoveryForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RequestOwnerKeyRecoveryForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListOwnerKeyRecoveriesForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListOwnerKeyRecoveriesForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetOwnerKeyRecoveryForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetOwnerKeyRecoveryForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ApproveOwnerKeyRecoveryForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ApproveOwnerKeyRecoveryForbiddenException.cs): `requester_cannot_approve`, `approver_too_new`, `invalid_token` (the link was sent to another admin), `untrusted_origin`, or `forbidden`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RejectOwnerKeyRecoveryForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RejectOwnerKeyRecoveryForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ListClusterAppsForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ListClusterAppsForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetClusterAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetClusterAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`ApproveClusterAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/ApproveClusterAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`RejectClusterAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/RejectClusterAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterAppForbiddenException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterAppForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetClusterInviteInfoForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetClusterInviteInfoForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteForbiddenException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteForbiddenException.cs): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetMemberModelAccessForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetMemberModelAccessForbiddenException.cs): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
  * [`SetMemberModelAccessForbiddenException`](./src/MeetKai/MKA1/Types/Errors/SetMemberModelAccessForbiddenException.cs): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetTeamModelAccessForbiddenException`](./src/MeetKai/MKA1/Types/Errors/GetTeamModelAccessForbiddenException.cs): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
  * [`SetTeamModelAccessForbiddenException`](./src/MeetKai/MKA1/Types/Errors/SetTeamModelAccessForbiddenException.cs): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
  * [`GetFileContentNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetFileContentNotFoundException.cs): File not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`AddOrgMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/AddOrgMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrgMembersNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrgMembersNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrganizationInvitationHistoryNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrganizationInvitationHistoryNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`InviteOrgMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/InviteOrgMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrgRolesNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRolesNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateOrgRoleNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgRoleNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRoleNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRoleNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgRoleNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgRoleNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`SetOrgMemberRolesNotFoundException`](./src/MeetKai/MKA1/Types/Errors/SetOrgMemberRolesNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgMeNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgMeNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListSsoProvidersNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListSsoProvidersNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetSsoProviderNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetSsoProviderNotFoundException.cs): No connection has this providerId. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RegisterSsoProviderNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RegisterSsoProviderNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoProviderCredentialsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoProviderCredentialsNotFoundException.cs): No connection has this providerId. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteSsoProviderNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteSsoProviderNotFoundException.cs): No connection has this providerId. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RequestSsoDomainVerificationNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RequestSsoDomainVerificationNotFoundException.cs): No connection has this providerId, or `NO_PENDING_VERIFICATION`. Status code `404`. Applicable to 1 of 768 methods.*
  * [`VerifySsoDomainNotFoundException`](./src/MeetKai/MKA1/Types/Errors/VerifySsoDomainNotFoundException.cs): No connection has this providerId, or `NO_PENDING_VERIFICATION`. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetSsoPolicyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetSsoPolicyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoPolicyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoPolicyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgQuotaNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgQuotaNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgQuotaNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgQuotaNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgRateLimitNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgRateLimitNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRateLimitNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRateLimitNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgInboundRulesNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgInboundRulesNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgInboundRulesNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgInboundRulesNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgEndUserIdentityNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgEndUserIdentityNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgEndUserIdentityNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgEndUserIdentityNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgServicedByNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgServicedByNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgServicedByNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgServicedByNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgScimNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgScimNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetNetworkPolicyAccessNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetNetworkPolicyAccessNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateTeamNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateTeamNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListTeamsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListTeamsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetTeamNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetTeamNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteTeamNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteTeamNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`AddTeamMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/AddTeamMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListTeamMembersNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListTeamMembersNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RemoveTeamMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RemoveTeamMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`AttachTeamGroupNotFoundException`](./src/MeetKai/MKA1/Types/Errors/AttachTeamGroupNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListTeamGroupsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListTeamGroupsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DetachTeamGroupNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DetachTeamGroupNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateScopedApiKeyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateScopedApiKeyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListScopedApiKeysNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListScopedApiKeysNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateScopedApiKeyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateScopedApiKeyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RegenerateScopedApiKeyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RegenerateScopedApiKeyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteScopedApiKeyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteScopedApiKeyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateGroupNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateGroupNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListGroupsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListGroupsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetGroupNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetGroupNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateGroupNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateGroupNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteGroupNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteGroupNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`AddGroupUserNotFoundException`](./src/MeetKai/MKA1/Types/Errors/AddGroupUserNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListGroupUsersNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListGroupUsersNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RemoveGroupUserNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RemoveGroupUserNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateServiceAccountNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateServiceAccountNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetServiceAccountNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetServiceAccountNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountApiKeysNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountApiKeysNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountApiKeyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountApiKeyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountApiKeyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountApiKeyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RegenerateServiceAccountApiKeyNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RegenerateServiceAccountApiKeyNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RegisterOrgAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RegisterOrgAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOrgAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOrgAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`SubmitOrgAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/SubmitOrgAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RotateOrgAppSecretNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RotateOrgAppSecretNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppCatalogNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppCatalogNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppSubscriptionsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppSubscriptionsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`AddOrgAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/AddOrgAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateClusterInviteNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterInviteNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListClusterInvitesNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListClusterInvitesNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterInviteNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterInviteNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RevokeClusterInviteNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RevokeClusterInviteNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgDefaultsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgDefaultsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterOrgDefaultsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterOrgDefaultsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgNotFoundException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListClusterOrgsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListClusterOrgsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterOrgNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterOrgNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`AddClusterOrgMemberNotFoundException`](./src/MeetKai/MKA1/Types/Errors/AddClusterOrgMemberNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`InviteClusterOrgMembersNotFoundException`](./src/MeetKai/MKA1/Types/Errors/InviteClusterOrgMembersNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterOrgNotFoundException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterOrgNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterOrgNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterOrgNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RequestOwnerKeyRecoveryNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RequestOwnerKeyRecoveryNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListOwnerKeyRecoveriesNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListOwnerKeyRecoveriesNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetOwnerKeyRecoveryNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetOwnerKeyRecoveryNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ApproveOwnerKeyRecoveryNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ApproveOwnerKeyRecoveryNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RejectOwnerKeyRecoveryNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RejectOwnerKeyRecoveryNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ListClusterAppsNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ListClusterAppsNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetClusterAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetClusterAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`ApproveClusterAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/ApproveClusterAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`RejectClusterAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/RejectClusterAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterAppNotFoundException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterAppNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetClusterInviteInfoNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetClusterInviteInfoNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteNotFoundException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteNotFoundException.cs): Not found. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetMemberModelAccessNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetMemberModelAccessNotFoundException.cs): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
  * [`SetMemberModelAccessNotFoundException`](./src/MeetKai/MKA1/Types/Errors/SetMemberModelAccessNotFoundException.cs): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
  * [`GetTeamModelAccessNotFoundException`](./src/MeetKai/MKA1/Types/Errors/GetTeamModelAccessNotFoundException.cs): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
  * [`SetTeamModelAccessNotFoundException`](./src/MeetKai/MKA1/Types/Errors/SetTeamModelAccessNotFoundException.cs): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
  * [`CreateVectorStoreConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateVectorStoreConflictException.cs): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateVectorStoreFileConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateVectorStoreFileConflictException.cs): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateVectorStoreFileBatchConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateVectorStoreFileBatchConflictException.cs): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AddOrgMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/AddOrgMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrgMembersConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrgMembersConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrganizationInvitationHistoryConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrganizationInvitationHistoryConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`InviteOrgMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/InviteOrgMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrgRolesConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRolesConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateOrgRoleConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgRoleConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionConflictException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionConflictException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionConflictException.cs): Conflict. `code: "inbound_rules_unavailable"` means enabling was refused because inbound rules are not enabled on this cluster; a disabled policy can still be saved. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRoleConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRoleConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgRoleConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgRoleConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`SetOrgMemberRolesConflictException`](./src/MeetKai/MKA1/Types/Errors/SetOrgMemberRolesConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgMeConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgMeConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListSsoProvidersConflictException`](./src/MeetKai/MKA1/Types/Errors/ListSsoProvidersConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetSsoProviderConflictException`](./src/MeetKai/MKA1/Types/Errors/GetSsoProviderConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RegisterSsoProviderConflictException`](./src/MeetKai/MKA1/Types/Errors/RegisterSsoProviderConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoProviderCredentialsConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoProviderCredentialsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteSsoProviderConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteSsoProviderConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RequestSsoDomainVerificationConflictException`](./src/MeetKai/MKA1/Types/Errors/RequestSsoDomainVerificationConflictException.cs): `DOMAIN_VERIFIED`, or `SSO_PROVIDER_CHANGED` when the connection changed during verification. Status code `409`. Applicable to 1 of 768 methods.*
  * [`VerifySsoDomainConflictException`](./src/MeetKai/MKA1/Types/Errors/VerifySsoDomainConflictException.cs): `DOMAIN_VERIFIED`, or `SSO_PROVIDER_CHANGED` when the connection changed during verification. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetSsoPolicyConflictException`](./src/MeetKai/MKA1/Types/Errors/GetSsoPolicyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoPolicyConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoPolicyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgQuotaConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgQuotaConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgQuotaConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgQuotaConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgRateLimitConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgRateLimitConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRateLimitConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRateLimitConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgInboundRulesConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgInboundRulesConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgInboundRulesConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgInboundRulesConflictException.cs): Conflict. `code: "inbound_rules_unavailable"` means enabling was refused because inbound rules are not enabled on this cluster; a disabled policy can still be saved. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgEndUserIdentityConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgEndUserIdentityConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgEndUserIdentityConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgEndUserIdentityConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgServicedByConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgServicedByConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgServicedByConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgServicedByConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgScimConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgScimConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimConflictException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimConflictException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenConflictException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetNetworkPolicyAccessConflictException`](./src/MeetKai/MKA1/Types/Errors/GetNetworkPolicyAccessConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateTeamConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateTeamConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListTeamsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListTeamsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetTeamConflictException`](./src/MeetKai/MKA1/Types/Errors/GetTeamConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteTeamConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteTeamConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AddTeamMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/AddTeamMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListTeamMembersConflictException`](./src/MeetKai/MKA1/Types/Errors/ListTeamMembersConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RemoveTeamMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/RemoveTeamMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AttachTeamGroupConflictException`](./src/MeetKai/MKA1/Types/Errors/AttachTeamGroupConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListTeamGroupsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListTeamGroupsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DetachTeamGroupConflictException`](./src/MeetKai/MKA1/Types/Errors/DetachTeamGroupConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateScopedApiKeyConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateScopedApiKeyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListScopedApiKeysConflictException`](./src/MeetKai/MKA1/Types/Errors/ListScopedApiKeysConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateScopedApiKeyConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateScopedApiKeyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RegenerateScopedApiKeyConflictException`](./src/MeetKai/MKA1/Types/Errors/RegenerateScopedApiKeyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteScopedApiKeyConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteScopedApiKeyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateGroupConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateGroupConflictException.cs): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListGroupsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListGroupsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetGroupConflictException`](./src/MeetKai/MKA1/Types/Errors/GetGroupConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateGroupConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateGroupConflictException.cs): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteGroupConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteGroupConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AddGroupUserConflictException`](./src/MeetKai/MKA1/Types/Errors/AddGroupUserConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListGroupUsersConflictException`](./src/MeetKai/MKA1/Types/Errors/ListGroupUsersConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RemoveGroupUserConflictException`](./src/MeetKai/MKA1/Types/Errors/RemoveGroupUserConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateServiceAccountConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateServiceAccountConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetServiceAccountConflictException`](./src/MeetKai/MKA1/Types/Errors/GetServiceAccountConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountApiKeysConflictException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountApiKeysConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountApiKeyConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountApiKeyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountApiKeyConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountApiKeyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RegenerateServiceAccountApiKeyConflictException`](./src/MeetKai/MKA1/Types/Errors/RegenerateServiceAccountApiKeyConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RegisterOrgAppConflictException`](./src/MeetKai/MKA1/Types/Errors/RegisterOrgAppConflictException.cs): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "app_limit_reached"` means the organization already has the most apps it may register. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOrgAppConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOrgAppConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgAppConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgAppConflictException.cs): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgAppConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgAppConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`SubmitOrgAppConflictException`](./src/MeetKai/MKA1/Types/Errors/SubmitOrgAppConflictException.cs): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RotateOrgAppSecretConflictException`](./src/MeetKai/MKA1/Types/Errors/RotateOrgAppSecretConflictException.cs): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppCatalogConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppCatalogConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppSubscriptionsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppSubscriptionsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AddOrgAppConflictException`](./src/MeetKai/MKA1/Types/Errors/AddOrgAppConflictException.cs): Conflict. `code: "app_registration_unavailable"` means apps cannot be added on this cluster. `code: "own_app"` means the app belongs to this organization, whose members can already use it. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgAppConflictException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgAppConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateClusterInviteConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterInviteConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListClusterInvitesConflictException`](./src/MeetKai/MKA1/Types/Errors/ListClusterInvitesConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterInviteConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterInviteConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RevokeClusterInviteConflictException`](./src/MeetKai/MKA1/Types/Errors/RevokeClusterInviteConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgDefaultsConflictException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgDefaultsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterOrgDefaultsConflictException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterOrgDefaultsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgConflictException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListClusterOrgsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListClusterOrgsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgConflictException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterOrgConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterOrgConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AddClusterOrgMemberConflictException`](./src/MeetKai/MKA1/Types/Errors/AddClusterOrgMemberConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`InviteClusterOrgMembersConflictException`](./src/MeetKai/MKA1/Types/Errors/InviteClusterOrgMembersConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterOrgConflictException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterOrgConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterOrgConflictException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterOrgConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RequestOwnerKeyRecoveryConflictException`](./src/MeetKai/MKA1/Types/Errors/RequestOwnerKeyRecoveryConflictException.cs): `pending_exists` (with `requestId`): the org already has a pending request. `org_inactive`: the org is suspended or deleted. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListOwnerKeyRecoveriesConflictException`](./src/MeetKai/MKA1/Types/Errors/ListOwnerKeyRecoveriesConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetOwnerKeyRecoveryConflictException`](./src/MeetKai/MKA1/Types/Errors/GetOwnerKeyRecoveryConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ApproveOwnerKeyRecoveryConflictException`](./src/MeetKai/MKA1/Types/Errors/ApproveOwnerKeyRecoveryConflictException.cs): `not_pending`, `expired`, `org_inactive` or `target_invalid`, with the request. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RejectOwnerKeyRecoveryConflictException`](./src/MeetKai/MKA1/Types/Errors/RejectOwnerKeyRecoveryConflictException.cs): `not_pending` or `expired`, with the request. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ListClusterAppsConflictException`](./src/MeetKai/MKA1/Types/Errors/ListClusterAppsConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetClusterAppConflictException`](./src/MeetKai/MKA1/Types/Errors/GetClusterAppConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`ApproveClusterAppConflictException`](./src/MeetKai/MKA1/Types/Errors/ApproveClusterAppConflictException.cs): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
  * [`RejectClusterAppConflictException`](./src/MeetKai/MKA1/Types/Errors/RejectClusterAppConflictException.cs): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterAppConflictException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterAppConflictException.cs): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterAppConflictException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterAppConflictException.cs): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterAppConflictException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterAppConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`GetClusterInviteInfoConflictException`](./src/MeetKai/MKA1/Types/Errors/GetClusterInviteInfoConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteConflictException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteConflictException.cs): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
  * [`AddOrgMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/AddOrgMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrgMembersGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrgMembersGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrganizationInvitationHistoryGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrganizationInvitationHistoryGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`InviteOrgMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/InviteOrgMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrgRolesGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRolesGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateOrgRoleGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgRoleGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionGoneException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionGoneException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRoleGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRoleGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgRoleGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgRoleGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`SetOrgMemberRolesGoneException`](./src/MeetKai/MKA1/Types/Errors/SetOrgMemberRolesGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgMeGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgMeGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListSsoProvidersGoneException`](./src/MeetKai/MKA1/Types/Errors/ListSsoProvidersGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetSsoProviderGoneException`](./src/MeetKai/MKA1/Types/Errors/GetSsoProviderGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RegisterSsoProviderGoneException`](./src/MeetKai/MKA1/Types/Errors/RegisterSsoProviderGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoProviderCredentialsGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoProviderCredentialsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteSsoProviderGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteSsoProviderGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RequestSsoDomainVerificationGoneException`](./src/MeetKai/MKA1/Types/Errors/RequestSsoDomainVerificationGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`VerifySsoDomainGoneException`](./src/MeetKai/MKA1/Types/Errors/VerifySsoDomainGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetSsoPolicyGoneException`](./src/MeetKai/MKA1/Types/Errors/GetSsoPolicyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoPolicyGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoPolicyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgQuotaGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgQuotaGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgQuotaGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgQuotaGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgRateLimitGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgRateLimitGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRateLimitGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRateLimitGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgInboundRulesGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgInboundRulesGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgInboundRulesGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgInboundRulesGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgEndUserIdentityGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgEndUserIdentityGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgEndUserIdentityGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgEndUserIdentityGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgServicedByGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgServicedByGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgServicedByGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgServicedByGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgScimGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgScimGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimGoneException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimGoneException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenGoneException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetNetworkPolicyAccessGoneException`](./src/MeetKai/MKA1/Types/Errors/GetNetworkPolicyAccessGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateTeamGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateTeamGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListTeamsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListTeamsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetTeamGoneException`](./src/MeetKai/MKA1/Types/Errors/GetTeamGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteTeamGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteTeamGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`AddTeamMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/AddTeamMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListTeamMembersGoneException`](./src/MeetKai/MKA1/Types/Errors/ListTeamMembersGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RemoveTeamMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/RemoveTeamMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`AttachTeamGroupGoneException`](./src/MeetKai/MKA1/Types/Errors/AttachTeamGroupGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListTeamGroupsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListTeamGroupsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DetachTeamGroupGoneException`](./src/MeetKai/MKA1/Types/Errors/DetachTeamGroupGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateScopedApiKeyGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateScopedApiKeyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListScopedApiKeysGoneException`](./src/MeetKai/MKA1/Types/Errors/ListScopedApiKeysGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateScopedApiKeyGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateScopedApiKeyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RegenerateScopedApiKeyGoneException`](./src/MeetKai/MKA1/Types/Errors/RegenerateScopedApiKeyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteScopedApiKeyGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteScopedApiKeyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateGroupGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateGroupGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListGroupsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListGroupsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetGroupGoneException`](./src/MeetKai/MKA1/Types/Errors/GetGroupGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateGroupGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateGroupGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteGroupGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteGroupGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`AddGroupUserGoneException`](./src/MeetKai/MKA1/Types/Errors/AddGroupUserGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListGroupUsersGoneException`](./src/MeetKai/MKA1/Types/Errors/ListGroupUsersGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RemoveGroupUserGoneException`](./src/MeetKai/MKA1/Types/Errors/RemoveGroupUserGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateServiceAccountGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateServiceAccountGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetServiceAccountGoneException`](./src/MeetKai/MKA1/Types/Errors/GetServiceAccountGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountApiKeysGoneException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountApiKeysGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountApiKeyGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountApiKeyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountApiKeyGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountApiKeyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RegenerateServiceAccountApiKeyGoneException`](./src/MeetKai/MKA1/Types/Errors/RegenerateServiceAccountApiKeyGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RegisterOrgAppGoneException`](./src/MeetKai/MKA1/Types/Errors/RegisterOrgAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOrgAppGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOrgAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgAppGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgAppGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`SubmitOrgAppGoneException`](./src/MeetKai/MKA1/Types/Errors/SubmitOrgAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RotateOrgAppSecretGoneException`](./src/MeetKai/MKA1/Types/Errors/RotateOrgAppSecretGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppCatalogGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppCatalogGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppSubscriptionsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppSubscriptionsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`AddOrgAppGoneException`](./src/MeetKai/MKA1/Types/Errors/AddOrgAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgAppGoneException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateClusterInviteGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterInviteGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListClusterInvitesGoneException`](./src/MeetKai/MKA1/Types/Errors/ListClusterInvitesGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterInviteGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterInviteGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RevokeClusterInviteGoneException`](./src/MeetKai/MKA1/Types/Errors/RevokeClusterInviteGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgDefaultsGoneException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgDefaultsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterOrgDefaultsGoneException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterOrgDefaultsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgGoneException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListClusterOrgsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListClusterOrgsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgGoneException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterOrgGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterOrgGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`AddClusterOrgMemberGoneException`](./src/MeetKai/MKA1/Types/Errors/AddClusterOrgMemberGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`InviteClusterOrgMembersGoneException`](./src/MeetKai/MKA1/Types/Errors/InviteClusterOrgMembersGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterOrgGoneException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterOrgGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterOrgGoneException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterOrgGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RequestOwnerKeyRecoveryGoneException`](./src/MeetKai/MKA1/Types/Errors/RequestOwnerKeyRecoveryGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListOwnerKeyRecoveriesGoneException`](./src/MeetKai/MKA1/Types/Errors/ListOwnerKeyRecoveriesGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetOwnerKeyRecoveryGoneException`](./src/MeetKai/MKA1/Types/Errors/GetOwnerKeyRecoveryGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ApproveOwnerKeyRecoveryGoneException`](./src/MeetKai/MKA1/Types/Errors/ApproveOwnerKeyRecoveryGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RejectOwnerKeyRecoveryGoneException`](./src/MeetKai/MKA1/Types/Errors/RejectOwnerKeyRecoveryGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ListClusterAppsGoneException`](./src/MeetKai/MKA1/Types/Errors/ListClusterAppsGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetClusterAppGoneException`](./src/MeetKai/MKA1/Types/Errors/GetClusterAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ApproveClusterAppGoneException`](./src/MeetKai/MKA1/Types/Errors/ApproveClusterAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`RejectClusterAppGoneException`](./src/MeetKai/MKA1/Types/Errors/RejectClusterAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterAppGoneException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterAppGoneException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterAppGoneException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterAppGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`GetClusterInviteInfoGoneException`](./src/MeetKai/MKA1/Types/Errors/GetClusterInviteInfoGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteGoneException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteGoneException.cs): Gone. Status code `410`. Applicable to 1 of 768 methods.*
  * [`ExchangeSessionTokenRequestEntityTooLargeException`](./src/MeetKai/MKA1/Types/Errors/ExchangeSessionTokenRequestEntityTooLargeException.cs): Request body exceeds the endpoint's 4 KiB limit. Status code `413`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationRequestEntityTooLargeException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationRequestEntityTooLargeException.cs): Request or merged metadata exceeds 64 KiB. Status code `413`. Applicable to 1 of 768 methods.*
  * [`UnprocessableEntityException`](./src/MeetKai/MKA1/Types/Errors/UnprocessableEntityException.cs): The providerId is already in use or reserved. Status code `422`. Applicable to 1 of 768 methods.*
  * [`ExchangeSessionTokenTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ExchangeSessionTokenTooManyRequestsException.cs): Per-session or per-user mint rate exceeded. Status code `429`. Applicable to 1 of 768 methods.*
  * [`AddOrgMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/AddOrgMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrgMembersTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrgMembersTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrganizationInvitationHistoryTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrganizationInvitationHistoryTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`InviteOrgMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/InviteOrgMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrgRolesTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRolesTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateOrgRoleTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgRoleTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRoleTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRoleTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgRoleTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgRoleTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`SetOrgMemberRolesTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/SetOrgMemberRolesTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgMeTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgMeTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListSsoProvidersTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListSsoProvidersTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetSsoProviderTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetSsoProviderTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RegisterSsoProviderTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RegisterSsoProviderTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoProviderCredentialsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoProviderCredentialsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteSsoProviderTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteSsoProviderTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RequestSsoDomainVerificationTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RequestSsoDomainVerificationTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`VerifySsoDomainTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/VerifySsoDomainTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetSsoPolicyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetSsoPolicyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateSsoPolicyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateSsoPolicyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgQuotaTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgQuotaTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgQuotaTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgQuotaTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgRateLimitTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgRateLimitTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgRateLimitTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgRateLimitTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgInboundRulesTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgInboundRulesTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgInboundRulesTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgInboundRulesTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgEndUserIdentityTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgEndUserIdentityTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgEndUserIdentityTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgEndUserIdentityTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgServicedByTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgServicedByTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgServicedByTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgServicedByTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgScimTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgScimTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetNetworkPolicyAccessTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetNetworkPolicyAccessTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateTeamTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateTeamTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListTeamsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListTeamsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetTeamTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetTeamTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteTeamTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteTeamTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`AddTeamMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/AddTeamMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListTeamMembersTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListTeamMembersTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateTeamMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateTeamMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RemoveTeamMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RemoveTeamMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`AttachTeamGroupTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/AttachTeamGroupTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListTeamGroupsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListTeamGroupsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DetachTeamGroupTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DetachTeamGroupTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateScopedApiKeyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateScopedApiKeyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListScopedApiKeysTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListScopedApiKeysTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateScopedApiKeyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateScopedApiKeyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RegenerateScopedApiKeyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RegenerateScopedApiKeyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteScopedApiKeyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteScopedApiKeyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateGroupTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateGroupTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListGroupsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListGroupsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetGroupTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetGroupTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateGroupTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateGroupTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteGroupTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteGroupTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`AddGroupUserTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/AddGroupUserTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListGroupUsersTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListGroupUsersTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RemoveGroupUserTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RemoveGroupUserTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateServiceAccountTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateServiceAccountTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetServiceAccountTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetServiceAccountTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListServiceAccountApiKeysTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListServiceAccountApiKeysTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateServiceAccountApiKeyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateServiceAccountApiKeyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteServiceAccountApiKeyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteServiceAccountApiKeyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RegenerateServiceAccountApiKeyTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RegenerateServiceAccountApiKeyTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RegisterOrgAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RegisterOrgAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOrgAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOrgAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteOrgAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteOrgAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`SubmitOrgAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/SubmitOrgAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RotateOrgAppSecretTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RotateOrgAppSecretTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppCatalogTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppCatalogTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOrgAppSubscriptionsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOrgAppSubscriptionsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`AddOrgAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/AddOrgAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RemoveOrgAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RemoveOrgAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateClusterInviteTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterInviteTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListClusterInvitesTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListClusterInvitesTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterInviteTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterInviteTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RevokeClusterInviteTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RevokeClusterInviteTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgDefaultsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgDefaultsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UpdateClusterOrgDefaultsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UpdateClusterOrgDefaultsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListClusterOrgsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListClusterOrgsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetClusterOrgTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetClusterOrgTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterOrgTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterOrgTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`AddClusterOrgMemberTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/AddClusterOrgMemberTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`InviteClusterOrgMembersTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/InviteClusterOrgMembersTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterOrgTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterOrgTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterOrgTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterOrgTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RequestOwnerKeyRecoveryTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RequestOwnerKeyRecoveryTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListOwnerKeyRecoveriesTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListOwnerKeyRecoveriesTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetOwnerKeyRecoveryTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetOwnerKeyRecoveryTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ApproveOwnerKeyRecoveryTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ApproveOwnerKeyRecoveryTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RejectOwnerKeyRecoveryTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RejectOwnerKeyRecoveryTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ListClusterAppsTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ListClusterAppsTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetClusterAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetClusterAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ApproveClusterAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/ApproveClusterAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`RejectClusterAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/RejectClusterAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`SuspendClusterAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/SuspendClusterAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`UnsuspendClusterAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/UnsuspendClusterAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`DeleteClusterAppTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/DeleteClusterAppTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`GetClusterInviteInfoTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/GetClusterInviteInfoTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteTooManyRequestsException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteTooManyRequestsException.cs): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
  * [`ExchangeSessionTokenInternalServerError`](./src/MeetKai/MKA1/Types/Errors/ExchangeSessionTokenInternalServerError.cs): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
  * [`GetFileContentInternalServerError`](./src/MeetKai/MKA1/Types/Errors/GetFileContentInternalServerError.cs): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
  * [`GetOrgByIdInternalServerError`](./src/MeetKai/MKA1/Types/Errors/GetOrgByIdInternalServerError.cs): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 768 methods.*
  * [`UpdateOrganizationInternalServerError`](./src/MeetKai/MKA1/Types/Errors/UpdateOrganizationInternalServerError.cs): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 768 methods.*
  * [`ExchangeApiKeyTokenInternalServerError`](./src/MeetKai/MKA1/Types/Errors/ExchangeApiKeyTokenInternalServerError.cs): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
  * [`GetJwtFromKeyInternalServerError`](./src/MeetKai/MKA1/Types/Errors/GetJwtFromKeyInternalServerError.cs): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
  * [`BadGatewayException`](./src/MeetKai/MKA1/Types/Errors/BadGatewayException.cs): A domain does not carry the TXT record. Status code `502`. Applicable to 1 of 768 methods.*
  * [`ListOrgRoleVersionsServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/ListOrgRoleVersionsServiceUnavailableException.cs): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgRoleVersionServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgRoleVersionServiceUnavailableException.cs): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
  * [`ListOrgInboundRulesVersionsServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/ListOrgInboundRulesVersionsServiceUnavailableException.cs): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
  * [`RestoreOrgInboundRulesVersionServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/RestoreOrgInboundRulesVersionServiceUnavailableException.cs): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
  * [`ConnectOrgScimServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/ConnectOrgScimServiceUnavailableException.cs): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
  * [`UpdateOrgScimMappingsServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/UpdateOrgScimMappingsServiceUnavailableException.cs): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
  * [`DisconnectOrgScimServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/DisconnectOrgScimServiceUnavailableException.cs): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
  * [`CreateOrgScimTokenServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/CreateOrgScimTokenServiceUnavailableException.cs): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
  * [`RevokeOrgScimTokenServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/RevokeOrgScimTokenServiceUnavailableException.cs): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
  * [`CreateClusterOrgServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/CreateClusterOrgServiceUnavailableException.cs): Default guardrails or default limits could not be confirmed; no organization was created. Status code `503`. Applicable to 1 of 768 methods.*
  * [`AcceptClusterInviteServiceUnavailableException`](./src/MeetKai/MKA1/Types/Errors/AcceptClusterInviteServiceUnavailableException.cs): The invitation spend limit could not be confirmed. The organization and invitation claim were rolled back; retry acceptance. Status code `503`. Applicable to 1 of 768 methods.*
  * [`ResponseValidationError`](./src/MeetKai/MKA1/Types/Errors/ResponseValidationError.cs): Thrown when the response data could not be deserialized into the expected type.
</details>

\* Refer to the [relevant documentation](#available-resources-and-operations) to determine whether an exception applies to a specific operation.
<!-- End Error Handling [errors] -->

<!-- Start Server Selection [server] -->
## Server Selection

### Select Server by Index

You can override the default server globally by passing a server index to the `serverIndex: int` optional parameter when initializing the SDK client instance. The selected server will then be used as the default on the operations that use it. This table lists the indexes associated with the available servers:

| #   | Server                   | Description                                            |
| --- | ------------------------ | ------------------------------------------------------ |
| 0   | `https://apigw.mka1.com` | MKA1 API Gateway                                       |
| 1   | `/`                      | Relative server URL (configurable via SDK constructor) |

#### Example

```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;

var sdk = new SDK(
    serverIndex: 0,
    bearerAuth: "<YOUR_BEARER_TOKEN_HERE>"
);

var res = await sdk.Llm.Audit.GetRequestTraceAsync(requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12");

// handle response
```

### Override Server URL Per-Client

The default server can also be overridden globally by passing a URL to the `serverUrl: string` optional parameter when initializing the SDK client instance. For example:
```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Types.Components;

var sdk = new SDK(
    serverUrl: "https://apigw.mka1.com",
    bearerAuth: "<YOUR_BEARER_TOKEN_HERE>"
);

var res = await sdk.Llm.Audit.GetRequestTraceAsync(requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12");

// handle response
```
<!-- End Server Selection [server] -->

<!-- Start Custom HTTP Client [http-client] -->
## Custom HTTP Client

The C# SDK makes API calls using an `ISpeakeasyHttpClient` that wraps the native
[HttpClient](https://docs.microsoft.com/en-us/dotnet/api/system.net.http.httpclient). This
client provides the ability to attach hooks around the request lifecycle that can be used to modify the request or handle
errors and response.

The `ISpeakeasyHttpClient` interface allows you to either use the default `SpeakeasyHttpClient` that comes with the SDK,
or provide your own custom implementation with customized configuration such as custom message handlers, timeouts,
connection pooling, and other HTTP client settings.

The following example shows how to create a custom HTTP client with request modification and error handling:

```csharp
using MeetKai.MKA1;
using MeetKai.MKA1.Utils;
using System.Net.Http;
using System.Threading;
using System.Threading.Tasks;

// Create a custom HTTP client
public class CustomHttpClient : ISpeakeasyHttpClient
{
    private readonly ISpeakeasyHttpClient _defaultClient;

    public CustomHttpClient()
    {
        _defaultClient = new SpeakeasyHttpClient();
    }

    public async Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken? cancellationToken = null)
    {
        // Add custom header and timeout
        request.Headers.Add("x-custom-header", "custom value");
        request.Headers.Add("x-request-timeout", "30");
        
        try
        {
            var response = await _defaultClient.SendAsync(request, cancellationToken);
            // Log successful response
            Console.WriteLine($"Request successful: {response.StatusCode}");
            return response;
        }
        catch (Exception error)
        {
            // Log error
            Console.WriteLine($"Request failed: {error.Message}");
            throw;
        }
    }

    public void Dispose()
    {
        _httpClient?.Dispose();
        _defaultClient?.Dispose();
    }
}

// Use the custom HTTP client with the SDK
var customHttpClient = new CustomHttpClient();
var sdk = new SDK(client: customHttpClient);
```

<details>
<summary>You can also provide a completely custom HTTP client with your own configuration:</summary>

```csharp
using MeetKai.MKA1.Utils;
using System.Net.Http;
using System.Threading;
using System.Threading.Tasks;

// Custom HTTP client with custom configuration
public class AdvancedHttpClient : ISpeakeasyHttpClient
{
    private readonly HttpClient _httpClient;

    public AdvancedHttpClient()
    {
        var handler = new HttpClientHandler()
        {
            MaxConnectionsPerServer = 10,
            // ServerCertificateCustomValidationCallback = customCertValidation, // Custom SSL validation if needed
        };

        _httpClient = new HttpClient(handler)
        {
            Timeout = TimeSpan.FromSeconds(30)
        };
    }

    public async Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken? cancellationToken = null)
    {
        return await _httpClient.SendAsync(request, cancellationToken ?? CancellationToken.None);
    }

    public void Dispose()
    {
        _httpClient?.Dispose();
    }
}

var sdk = SDK.Builder()
    .WithClient(new AdvancedHttpClient())
    .Build();
```
</details>

<details>
<summary>For simple debugging, you can enable request/response logging by implementing a custom client:</summary>

```csharp
public class LoggingHttpClient : ISpeakeasyHttpClient
{
    private readonly ISpeakeasyHttpClient _innerClient;

    public LoggingHttpClient(ISpeakeasyHttpClient innerClient = null)
    {
        _innerClient = innerClient ?? new SpeakeasyHttpClient();
    }

    public async Task<HttpResponseMessage> SendAsync(HttpRequestMessage request, CancellationToken? cancellationToken = null)
    {
        // Log request
        Console.WriteLine($"Sending {request.Method} request to {request.RequestUri}");
        
        var response = await _innerClient.SendAsync(request, cancellationToken);
        
        // Log response
        Console.WriteLine($"Received {response.StatusCode} response");
        
        return response;
    }

    public void Dispose() => _innerClient?.Dispose();
}

var sdk = new SDK(client: new LoggingHttpClient());
```
</details>

The SDK also provides built-in hook support through the `SDKConfiguration.Hooks` system, which automatically handles
`BeforeRequestAsync`, `AfterSuccessAsync`, and `AfterErrorAsync` hooks for advanced request lifecycle management.
<!-- End Custom HTTP Client [http-client] -->

<!-- Placeholder for Future Speakeasy SDK Sections -->

# Development

## Maturity

This SDK is in beta, and there may be breaking changes between versions without a major version update. Therefore, we recommend pinning usage
to a specific package version. This way, you can install the same version each time without breaking changes unless you are intentionally
looking for the latest version.

## Contributions

While we value open-source contributions to this SDK, this library is generated programmatically. Any manual changes added to internal files will be overwritten on the next generation. 

### SDK Created by [Speakeasy](https://www.speakeasy.com/?utm_source=mka1&utm_campaign=csharp)
