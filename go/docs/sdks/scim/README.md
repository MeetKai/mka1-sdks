# Auth.Scim

## Overview

### Available Operations

* [Get](#get) - Read an organization's directory provisioning settings
* [Connect](#connect) - Connect a directory to an organization
* [UpdateMappings](#updatemappings) - Replace a directory's group mappings
* [Disconnect](#disconnect) - Disconnect an organization's directory
* [CreateToken](#createtoken) - Create a provisioning token
* [RevokeToken](#revoketoken) - Revoke a provisioning token

## Get

Requires a live human browser session whose active organization is this one, and current owner/admin membership. API keys and OAuth tokens are not accepted. `available` is false when the cluster has no provisioning secret configured; the write operations then answer 503. `baseUrl` is the SCIM 2.0 base URL to enter in the identity provider. `connection` is null until a directory is connected.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgScim" method="get" path="/api/v1/authentication/orgs/{orgId}/scim" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New()

    res, err := s.Auth.Scim.Get(ctx, operations.GetOrgScimSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                      | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `ctx`                                                                          | [context.Context](https://pkg.go.dev/context#Context)                          | :heavy_check_mark:                                                             | The context to use for the request.                                            |
| `security`                                                                     | [operations.GetOrgScimSecurity](../../models/operations/getorgscimsecurity.md) | :heavy_check_mark:                                                             | The security requirements to use for the request.                              |
| `orgID`                                                                        | `string`                                                                       | :heavy_check_mark:                                                             | N/A                                                                            |
| `xOnBehalfOf`                                                                  | `*string`                                                                      | :heavy_minus_sign:                                                             | Optional external end-user identifier forwarded by the API gateway.            |
| `opts`                                                                         | [][operations.Option](../../models/operations/option.md)                       | :heavy_minus_sign:                                                             | The options for this request.                                                  |

### Response

**[*operations.GetOrgScimResponse](../../models/operations/getorgscimresponse.md), error**

### Errors

| Error Type                               | Status Code                              | Content Type                             |
| ---------------------------------------- | ---------------------------------------- | ---------------------------------------- |
| apierrors.GetOrgScimBadRequestError      | 400                                      | application/json                         |
| apierrors.GetOrgScimUnauthorizedError    | 401                                      | application/json                         |
| apierrors.GetOrgScimForbiddenError       | 403                                      | application/json                         |
| apierrors.GetOrgScimNotFoundError        | 404                                      | application/json                         |
| apierrors.GetOrgScimConflictError        | 409                                      | application/json                         |
| apierrors.GetOrgScimGoneError            | 410                                      | application/json                         |
| apierrors.GetOrgScimTooManyRequestsError | 429                                      | application/json                         |
| apierrors.APIError                       | 4XX, 5XX                                 | \*/\*                                    |

## Connect

Same session rules as the read, plus a trusted Origin. `providerId` names an SSO connection of this organization whose domains are verified and whose sign-in is enabled; anything else answers 400. Answers 201 with the connection and its first provisioning token, which is shown only in this response. An organization has one directory: a second one, or a different SSO connection than the directory used before, answers 409. Repeating the call after an interrupted connect finishes it, and answers 200 with a new token when the connection had already been created.

### Example Usage

<!-- UsageSnippet language="go" operationID="connectOrgScim" method="post" path="/api/v1/authentication/orgs/{orgId}/scim" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New()

    res, err := s.Auth.Scim.Connect(ctx, operations.ConnectOrgScimSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", operations.ConnectOrgScimRequestBody{
        ProviderID: "<id>",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.TwoHundredApplicationJSONObject != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `security`                                                                                   | [operations.ConnectOrgScimSecurity](../../models/operations/connectorgscimsecurity.md)       | :heavy_check_mark:                                                                           | The security requirements to use for the request.                                            |
| `orgID`                                                                                      | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `body`                                                                                       | [operations.ConnectOrgScimRequestBody](../../models/operations/connectorgscimrequestbody.md) | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `xOnBehalfOf`                                                                                | `*string`                                                                                    | :heavy_minus_sign:                                                                           | Optional external end-user identifier forwarded by the API gateway.                          |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.ConnectOrgScimResponse](../../models/operations/connectorgscimresponse.md), error**

### Errors

| Error Type                                      | Status Code                                     | Content Type                                    |
| ----------------------------------------------- | ----------------------------------------------- | ----------------------------------------------- |
| apierrors.ConnectOrgScimBadRequestError         | 400                                             | application/json                                |
| apierrors.ConnectOrgScimUnauthorizedError       | 401                                             | application/json                                |
| apierrors.ConnectOrgScimForbiddenError          | 403                                             | application/json                                |
| apierrors.ConnectOrgScimNotFoundError           | 404                                             | application/json                                |
| apierrors.ConnectOrgScimConflictError           | 409                                             | application/json                                |
| apierrors.ConnectOrgScimGoneError               | 410                                             | application/json                                |
| apierrors.ConnectOrgScimTooManyRequestsError    | 429                                             | application/json                                |
| apierrors.ConnectOrgScimServiceUnavailableError | 503                                             | application/json                                |
| apierrors.APIError                              | 4XX, 5XX                                        | \*/\*                                           |

## UpdateMappings

Same session rules as the read, plus a trusted Origin. `mappings` replaces the whole list: each entry gives one directory group a role and the teams its users join. The saved list is then applied to the users the directory has provisioned; repeating the call with the same list applies it again. A group that is not in this directory, or a team that is not in this organization, answers 400. Answers 404 when no directory is connected and 409 while the connection is still pending.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgScimMappings" method="patch" path="/api/v1/authentication/orgs/{orgId}/scim" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New()

    res, err := s.Auth.Scim.UpdateMappings(ctx, operations.UpdateOrgScimMappingsSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", operations.UpdateOrgScimMappingsRequestBody{
        Mappings: []operations.UpdateOrgScimMappingsMappingRequest{
            operations.UpdateOrgScimMappingsMappingRequest{
                GroupID: "<id>",
                Role: operations.UpdateOrgScimMappingsRoleRequestMember,
                TeamIds: []string{
                    "<value 1>",
                    "<value 2>",
                },
            },
        },
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                  | Type                                                                                                       | Required                                                                                                   | Description                                                                                                |
| ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                                      | :heavy_check_mark:                                                                                         | The context to use for the request.                                                                        |
| `security`                                                                                                 | [operations.UpdateOrgScimMappingsSecurity](../../models/operations/updateorgscimmappingssecurity.md)       | :heavy_check_mark:                                                                                         | The security requirements to use for the request.                                                          |
| `orgID`                                                                                                    | `string`                                                                                                   | :heavy_check_mark:                                                                                         | N/A                                                                                                        |
| `body`                                                                                                     | [operations.UpdateOrgScimMappingsRequestBody](../../models/operations/updateorgscimmappingsrequestbody.md) | :heavy_check_mark:                                                                                         | N/A                                                                                                        |
| `xOnBehalfOf`                                                                                              | `*string`                                                                                                  | :heavy_minus_sign:                                                                                         | Optional external end-user identifier forwarded by the API gateway.                                        |
| `opts`                                                                                                     | [][operations.Option](../../models/operations/option.md)                                                   | :heavy_minus_sign:                                                                                         | The options for this request.                                                                              |

### Response

**[*operations.UpdateOrgScimMappingsResponse](../../models/operations/updateorgscimmappingsresponse.md), error**

### Errors

| Error Type                                             | Status Code                                            | Content Type                                           |
| ------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------ |
| apierrors.UpdateOrgScimMappingsBadRequestError         | 400                                                    | application/json                                       |
| apierrors.UpdateOrgScimMappingsUnauthorizedError       | 401                                                    | application/json                                       |
| apierrors.UpdateOrgScimMappingsForbiddenError          | 403                                                    | application/json                                       |
| apierrors.UpdateOrgScimMappingsNotFoundError           | 404                                                    | application/json                                       |
| apierrors.UpdateOrgScimMappingsConflictError           | 409                                                    | application/json                                       |
| apierrors.UpdateOrgScimMappingsGoneError               | 410                                                    | application/json                                       |
| apierrors.UpdateOrgScimMappingsTooManyRequestsError    | 429                                                    | application/json                                       |
| apierrors.UpdateOrgScimMappingsServiceUnavailableError | 503                                                    | application/json                                       |
| apierrors.APIError                                     | 4XX, 5XX                                               | \*/\*                                                  |

## Disconnect

Same session rules as the read, plus a trusted Origin. Revokes every provisioning token and removes the access that provisioning granted in this organization. It cannot be undone. `reconciling` means access removal is still in progress: repeat the call, after `retryAfter` when it is present, until the status is `complete`. Answers 404 when no directory is connected and 409 while the connection is still pending.

### Example Usage

<!-- UsageSnippet language="go" operationID="disconnectOrgScim" method="delete" path="/api/v1/authentication/orgs/{orgId}/scim" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New()

    res, err := s.Auth.Scim.Disconnect(ctx, operations.DisconnectOrgScimSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `security`                                                                                   | [operations.DisconnectOrgScimSecurity](../../models/operations/disconnectorgscimsecurity.md) | :heavy_check_mark:                                                                           | The security requirements to use for the request.                                            |
| `orgID`                                                                                      | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `xOnBehalfOf`                                                                                | `*string`                                                                                    | :heavy_minus_sign:                                                                           | Optional external end-user identifier forwarded by the API gateway.                          |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.DisconnectOrgScimResponse](../../models/operations/disconnectorgscimresponse.md), error**

### Errors

| Error Type                                         | Status Code                                        | Content Type                                       |
| -------------------------------------------------- | -------------------------------------------------- | -------------------------------------------------- |
| apierrors.DisconnectOrgScimBadRequestError         | 400                                                | application/json                                   |
| apierrors.DisconnectOrgScimUnauthorizedError       | 401                                                | application/json                                   |
| apierrors.DisconnectOrgScimForbiddenError          | 403                                                | application/json                                   |
| apierrors.DisconnectOrgScimNotFoundError           | 404                                                | application/json                                   |
| apierrors.DisconnectOrgScimConflictError           | 409                                                | application/json                                   |
| apierrors.DisconnectOrgScimGoneError               | 410                                                | application/json                                   |
| apierrors.DisconnectOrgScimTooManyRequestsError    | 429                                                | application/json                                   |
| apierrors.DisconnectOrgScimServiceUnavailableError | 503                                                | application/json                                   |
| apierrors.APIError                                 | 4XX, 5XX                                           | \*/\*                                              |

## CreateToken

Same session rules as the read, plus a trusted Origin. Issues another bearer token for the identity provider and returns it only in this response. Existing tokens keep working, so a token can be replaced with no gap. No request body is read. Answers 404 when no directory is connected, and 409 while the connection is pending, once it is being disconnected, or when it already holds its maximum number of active tokens.

### Example Usage

<!-- UsageSnippet language="go" operationID="createOrgScimToken" method="post" path="/api/v1/authentication/orgs/{orgId}/scim/credentials" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New()

    res, err := s.Auth.Scim.CreateToken(ctx, operations.CreateOrgScimTokenSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `security`                                                                                     | [operations.CreateOrgScimTokenSecurity](../../models/operations/createorgscimtokensecurity.md) | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.CreateOrgScimTokenResponse](../../models/operations/createorgscimtokenresponse.md), error**

### Errors

| Error Type                                          | Status Code                                         | Content Type                                        |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| apierrors.CreateOrgScimTokenBadRequestError         | 400                                                 | application/json                                    |
| apierrors.CreateOrgScimTokenUnauthorizedError       | 401                                                 | application/json                                    |
| apierrors.CreateOrgScimTokenForbiddenError          | 403                                                 | application/json                                    |
| apierrors.CreateOrgScimTokenNotFoundError           | 404                                                 | application/json                                    |
| apierrors.CreateOrgScimTokenConflictError           | 409                                                 | application/json                                    |
| apierrors.CreateOrgScimTokenGoneError               | 410                                                 | application/json                                    |
| apierrors.CreateOrgScimTokenTooManyRequestsError    | 429                                                 | application/json                                    |
| apierrors.CreateOrgScimTokenServiceUnavailableError | 503                                                 | application/json                                    |
| apierrors.APIError                                  | 4XX, 5XX                                            | \*/\*                                               |

## RevokeToken

Same session rules as the read, plus a trusted Origin. The identity provider can no longer use the token; other tokens keep working. Answers 404 when the directory or the token does not exist and 409 when the token is no longer active.

### Example Usage

<!-- UsageSnippet language="go" operationID="revokeOrgScimToken" method="delete" path="/api/v1/authentication/orgs/{orgId}/scim/credentials/{credentialId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New()

    res, err := s.Auth.Scim.RevokeToken(ctx, operations.RevokeOrgScimTokenSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `security`                                                                                     | [operations.RevokeOrgScimTokenSecurity](../../models/operations/revokeorgscimtokensecurity.md) | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `credentialID`                                                                                 | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.RevokeOrgScimTokenResponse](../../models/operations/revokeorgscimtokenresponse.md), error**

### Errors

| Error Type                                          | Status Code                                         | Content Type                                        |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| apierrors.RevokeOrgScimTokenBadRequestError         | 400                                                 | application/json                                    |
| apierrors.RevokeOrgScimTokenUnauthorizedError       | 401                                                 | application/json                                    |
| apierrors.RevokeOrgScimTokenForbiddenError          | 403                                                 | application/json                                    |
| apierrors.RevokeOrgScimTokenNotFoundError           | 404                                                 | application/json                                    |
| apierrors.RevokeOrgScimTokenConflictError           | 409                                                 | application/json                                    |
| apierrors.RevokeOrgScimTokenGoneError               | 410                                                 | application/json                                    |
| apierrors.RevokeOrgScimTokenTooManyRequestsError    | 429                                                 | application/json                                    |
| apierrors.RevokeOrgScimTokenServiceUnavailableError | 503                                                 | application/json                                    |
| apierrors.APIError                                  | 4XX, 5XX                                            | \*/\*                                               |