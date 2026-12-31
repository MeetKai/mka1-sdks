# Auth.Orgs

## Overview

### Available Operations

* [AddMember](#addmember) - Add an organization member directly
* [ListMembers](#listmembers) - List organization members
* [ListInvitationHistory](#listinvitationhistory) - List organization invitation history
* [InviteMember](#invitemember) - Invite an organization member
* [UpdateMember](#updatemember) - Change an organization member's role
* [RemoveMember](#removemember) - Remove an organization member
* [ListRoles](#listroles) - List an organization's custom roles
* [CreateRole](#createrole) - Create a custom role
* [ListRoleVersions](#listroleversions) - List custom role versions
* [RestoreRoleVersion](#restoreroleversion) - Restore a custom role version
* [ListInboundRulesVersions](#listinboundrulesversions) - List inbound IP rule versions
* [RestoreInboundRulesVersion](#restoreinboundrulesversion) - Restore inbound IP rules
* [UpdateRole](#updaterole) - Edit a custom role
* [DeleteRole](#deleterole) - Delete a custom role
* [SetMemberRoles](#setmemberroles) - Set a member's custom roles
* [GetMe](#getme) - Read the caller's role and scopes in an organization
* [ListSsoProviders](#listssoproviders) - List SSO connections
* [GetSsoProvider](#getssoprovider) - Read an SSO connection
* [RegisterSsoProvider](#registerssoprovider) - Create an SSO connection
* [UpdateSsoProviderCredentials](#updatessoprovidercredentials) - Replace an SSO connection's credentials
* [DeleteSsoProvider](#deletessoprovider) - Delete an SSO connection
* [RequestSsoDomainVerification](#requestssodomainverification) - Get an SSO connection's domain verification token
* [VerifySsoDomain](#verifyssodomain) - Verify an SSO connection's domains
* [GetSsoPolicy](#getssopolicy) - Read enterprise SSO role mapping policy
* [UpdateSsoPolicy](#updatessopolicy) - Update enterprise SSO role mapping policy
* [GetByID](#getbyid) - Get basic organization details
* [Update](#update) - Patch organization metadata (cluster-admin)
* [GetQuota](#getquota) - Get an org's usage quota
* [UpdateQuota](#updatequota) - Set an org's usage quota (cluster-admin)
* [GetRateLimit](#getratelimit) - Get an org's rate limit
* [UpdateRateLimit](#updateratelimit) - Set an org's rate limit (cluster-admin)
* [GetInboundRules](#getinboundrules) - Get an org's inbound IP rules
* [UpdateInboundRules](#updateinboundrules) - Replace an org's inbound IP rules (org owner/admin, browser session)
* [GetEndUserIdentity](#getenduseridentity) - Get an org's end-user identity setting
* [UpdateEndUserIdentity](#updateenduseridentity) - Set an org's end-user identity setting (org owner/admin, browser session)
* [GetServicedBy](#getservicedby) - Get an org's servicing organization and the orgs it services
* [UpdateServicedBy](#updateservicedby) - Set or clear the organization that services an org (cluster-admin)

## AddMember

Requires a current human organization owner/admin or an administrative service account enabled for this resource, plus write:org for OAuth tokens and API keys. Adds an existing human user or creates an unverified passwordless user when the email has no account, then adds membership to the organization and its oldest team. No invitation, acceptance, email, password, API key or browser session is created. Optional name applies only to new users and defaults to the email local part. Role defaults to member; admin is also supported. Existing members return already_member without role or profile changes. Directory-managed accounts must be managed at their directory. A matching pending invitation is canceled; a different pending role or team causes a conflict. Use the invitation endpoint when recipient acceptance is desired.

### Example Usage

<!-- UsageSnippet language="go" operationID="addOrgMember" method="post" path="/api/v1/authentication/orgs/{orgId}/members" -->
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

    res, err := s.Auth.Orgs.AddMember(ctx, operations.AddOrgMemberSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", operations.AddOrgMemberRequestBody{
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

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `security`                                                                               | [operations.AddOrgMemberSecurity](../../models/operations/addorgmembersecurity.md)       | :heavy_check_mark:                                                                       | The security requirements to use for the request.                                        |
| `orgID`                                                                                  | `string`                                                                                 | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `body`                                                                                   | [operations.AddOrgMemberRequestBody](../../models/operations/addorgmemberrequestbody.md) | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `xOnBehalfOf`                                                                            | `*string`                                                                                | :heavy_minus_sign:                                                                       | Optional external end-user identifier forwarded by the API gateway.                      |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.AddOrgMemberResponse](../../models/operations/addorgmemberresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.AddOrgMemberBadRequestError      | 400                                        | application/json                           |
| apierrors.AddOrgMemberUnauthorizedError    | 401                                        | application/json                           |
| apierrors.AddOrgMemberForbiddenError       | 403                                        | application/json                           |
| apierrors.AddOrgMemberNotFoundError        | 404                                        | application/json                           |
| apierrors.AddOrgMemberConflictError        | 409                                        | application/json                           |
| apierrors.AddOrgMemberGoneError            | 410                                        | application/json                           |
| apierrors.AddOrgMemberTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## ListMembers

Requires human organization membership or an admin-enabled service account allowed on this resource, plus read:org for delegated credentials. Returns up to 100 members with directory-management status. Each member also carries customRoles, the custom roles held next to role, and scopes: what the role may put on an API key for an owner, an admin or a member without a custom role, and the custom role's scopes instead for a member who holds one. For a service account, scopes is what its member role allows, not what its keys carry. No API enforces a custom role yet.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgMembers" method="get" path="/api/v1/authentication/orgs/{orgId}/members" -->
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

    res, err := s.Auth.Orgs.ListMembers(ctx, operations.ListOrgMembersSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `security`                                                                             | [operations.ListOrgMembersSecurity](../../models/operations/listorgmemberssecurity.md) | :heavy_check_mark:                                                                     | The security requirements to use for the request.                                      |
| `orgID`                                                                                | `string`                                                                               | :heavy_check_mark:                                                                     | N/A                                                                                    |
| `limit`                                                                                | `*string`                                                                              | :heavy_minus_sign:                                                                     | N/A                                                                                    |
| `offset`                                                                               | `*string`                                                                              | :heavy_minus_sign:                                                                     | N/A                                                                                    |
| `xOnBehalfOf`                                                                          | `*string`                                                                              | :heavy_minus_sign:                                                                     | Optional external end-user identifier forwarded by the API gateway.                    |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.ListOrgMembersResponse](../../models/operations/listorgmembersresponse.md), error**

### Errors

| Error Type                                   | Status Code                                  | Content Type                                 |
| -------------------------------------------- | -------------------------------------------- | -------------------------------------------- |
| apierrors.ListOrgMembersBadRequestError      | 400                                          | application/json                             |
| apierrors.ListOrgMembersUnauthorizedError    | 401                                          | application/json                             |
| apierrors.ListOrgMembersForbiddenError       | 403                                          | application/json                             |
| apierrors.ListOrgMembersNotFoundError        | 404                                          | application/json                             |
| apierrors.ListOrgMembersConflictError        | 409                                          | application/json                             |
| apierrors.ListOrgMembersGoneError            | 410                                          | application/json                             |
| apierrors.ListOrgMembersTooManyRequestsError | 429                                          | application/json                             |
| apierrors.APIError                           | 4XX, 5XX                                     | \*/\*                                        |

## ListInvitationHistory

Requires a live browser session with the target organization active and a current human owner/admin membership. Cluster membership does not grant access to another organization. Returns all invitation lifecycle states, including expired pending records, with stored role and every assigned team ID in the comma-separated teamId field. Ordered by createdAt descending, then id descending. limit defaults to 20 (1–100), offset defaults to 0. status is all, pending (unexpired), expired, accepted, canceled, or rejected. query searches email case-insensitively; invitationId selects an exact record. This read never changes invitation status, expiry, or links. API keys are not supported.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrganizationInvitationHistory" method="get" path="/api/v1/authentication/orgs/{orgId}/invitations" -->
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

    res, err := s.Auth.Orgs.ListInvitationHistory(ctx, operations.ListOrganizationInvitationHistoryRequest{
        OrgID: "<id>",
    }, operations.ListOrganizationInvitationHistorySecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                    | Type                                                                                                                         | Required                                                                                                                     | Description                                                                                                                  |
| ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                        | :heavy_check_mark:                                                                                                           | The context to use for the request.                                                                                          |
| `request`                                                                                                                    | [operations.ListOrganizationInvitationHistoryRequest](../../models/operations/listorganizationinvitationhistoryrequest.md)   | :heavy_check_mark:                                                                                                           | The request object to use for the request.                                                                                   |
| `security`                                                                                                                   | [operations.ListOrganizationInvitationHistorySecurity](../../models/operations/listorganizationinvitationhistorysecurity.md) | :heavy_check_mark:                                                                                                           | The security requirements to use for the request.                                                                            |
| `opts`                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                     | :heavy_minus_sign:                                                                                                           | The options for this request.                                                                                                |

### Response

**[*operations.ListOrganizationInvitationHistoryResponse](../../models/operations/listorganizationinvitationhistoryresponse.md), error**

### Errors

| Error Type                                                      | Status Code                                                     | Content Type                                                    |
| --------------------------------------------------------------- | --------------------------------------------------------------- | --------------------------------------------------------------- |
| apierrors.ListOrganizationInvitationHistoryBadRequestError      | 400                                                             | application/json                                                |
| apierrors.ListOrganizationInvitationHistoryUnauthorizedError    | 401                                                             | application/json                                                |
| apierrors.ListOrganizationInvitationHistoryForbiddenError       | 403                                                             | application/json                                                |
| apierrors.ListOrganizationInvitationHistoryNotFoundError        | 404                                                             | application/json                                                |
| apierrors.ListOrganizationInvitationHistoryConflictError        | 409                                                             | application/json                                                |
| apierrors.ListOrganizationInvitationHistoryGoneError            | 410                                                             | application/json                                                |
| apierrors.ListOrganizationInvitationHistoryTooManyRequestsError | 429                                                             | application/json                                                |
| apierrors.APIError                                              | 4XX, 5XX                                                        | \*/\*                                                           |

## InviteMember

Requires current organization owner/admin and write:org for API keys. Invites member/admin to the default team. A matching retry preserves the invitation role; resend explicitly retries delivery. Directory-managed users must be managed at their directory. email_failed means the invitation was saved and can be resent.

### Example Usage

<!-- UsageSnippet language="go" operationID="inviteOrgMember" method="post" path="/api/v1/authentication/orgs/{orgId}/invitations" -->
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

    res, err := s.Auth.Orgs.InviteMember(ctx, operations.InviteOrgMemberSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", operations.InviteOrgMemberRequestBody{
        Email: "Justen94@gmail.com",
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

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `security`                                                                                     | [operations.InviteOrgMemberSecurity](../../models/operations/inviteorgmembersecurity.md)       | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `body`                                                                                         | [operations.InviteOrgMemberRequestBody](../../models/operations/inviteorgmemberrequestbody.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.InviteOrgMemberResponse](../../models/operations/inviteorgmemberresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.InviteOrgMemberBadRequestError      | 400                                           | application/json                              |
| apierrors.InviteOrgMemberUnauthorizedError    | 401                                           | application/json                              |
| apierrors.InviteOrgMemberForbiddenError       | 403                                           | application/json                              |
| apierrors.InviteOrgMemberNotFoundError        | 404                                           | application/json                              |
| apierrors.InviteOrgMemberConflictError        | 409                                           | application/json                              |
| apierrors.InviteOrgMemberGoneError            | 410                                           | application/json                              |
| apierrors.InviteOrgMemberTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## UpdateMember

Requires a current human owner/admin or an administrative service account enabled for members, plus write:org for delegated credentials. Assigns member/admin to human members. Owners and directory-managed members cannot be changed through this endpoint. A member promoted to admin loses any custom role.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgMember" method="patch" path="/api/v1/authentication/orgs/{orgId}/members/{memberId}" -->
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

    res, err := s.Auth.Orgs.UpdateMember(ctx, operations.UpdateOrgMemberSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", "<id>", operations.UpdateOrgMemberRequestBody{
        Role: operations.UpdateOrgMemberRoleAdmin,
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

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `security`                                                                                     | [operations.UpdateOrgMemberSecurity](../../models/operations/updateorgmembersecurity.md)       | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `memberID`                                                                                     | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `body`                                                                                         | [operations.UpdateOrgMemberRequestBody](../../models/operations/updateorgmemberrequestbody.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.UpdateOrgMemberResponse](../../models/operations/updateorgmemberresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.UpdateOrgMemberBadRequestError      | 400                                           | application/json                              |
| apierrors.UpdateOrgMemberUnauthorizedError    | 401                                           | application/json                              |
| apierrors.UpdateOrgMemberForbiddenError       | 403                                           | application/json                              |
| apierrors.UpdateOrgMemberNotFoundError        | 404                                           | application/json                              |
| apierrors.UpdateOrgMemberConflictError        | 409                                           | application/json                              |
| apierrors.UpdateOrgMemberGoneError            | 410                                           | application/json                              |
| apierrors.UpdateOrgMemberTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## RemoveMember

Requires a current human owner/admin or an administrative service account enabled for members, plus write:org for delegated credentials. Removes the human member's organization/team memberships and cancels pending invitations in this organization. Owners and directory-managed members are protected; other organizations are unchanged.

### Example Usage

<!-- UsageSnippet language="go" operationID="removeOrgMember" method="delete" path="/api/v1/authentication/orgs/{orgId}/members/{memberId}" -->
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

    res, err := s.Auth.Orgs.RemoveMember(ctx, operations.RemoveOrgMemberSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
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

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `security`                                                                               | [operations.RemoveOrgMemberSecurity](../../models/operations/removeorgmembersecurity.md) | :heavy_check_mark:                                                                       | The security requirements to use for the request.                                        |
| `orgID`                                                                                  | `string`                                                                                 | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `memberID`                                                                               | `string`                                                                                 | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `xOnBehalfOf`                                                                            | `*string`                                                                                | :heavy_minus_sign:                                                                       | Optional external end-user identifier forwarded by the API gateway.                      |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.RemoveOrgMemberResponse](../../models/operations/removeorgmemberresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.RemoveOrgMemberBadRequestError      | 400                                           | application/json                              |
| apierrors.RemoveOrgMemberUnauthorizedError    | 401                                           | application/json                              |
| apierrors.RemoveOrgMemberForbiddenError       | 403                                           | application/json                              |
| apierrors.RemoveOrgMemberNotFoundError        | 404                                           | application/json                              |
| apierrors.RemoveOrgMemberConflictError        | 409                                           | application/json                              |
| apierrors.RemoveOrgMemberGoneError            | 410                                           | application/json                              |
| apierrors.RemoveOrgMemberTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## ListRoles

Requires a current human organization owner or admin, plus read:org for OAuth tokens and API keys. Service accounts are refused, including administrative ones. Returns every custom role of the organization (at most 100) and supportedScopes, the scopes custom roles support for now. Clients read that list here and do not keep their own copy. Custom roles are stored and managed only: no API enforces them yet.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgRoles" method="get" path="/api/v1/authentication/orgs/{orgId}/roles" -->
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

    res, err := s.Auth.Orgs.ListRoles(ctx, operations.ListOrgRolesSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `security`                                                                         | [operations.ListOrgRolesSecurity](../../models/operations/listorgrolessecurity.md) | :heavy_check_mark:                                                                 | The security requirements to use for the request.                                  |
| `orgID`                                                                            | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `xOnBehalfOf`                                                                      | `*string`                                                                          | :heavy_minus_sign:                                                                 | Optional external end-user identifier forwarded by the API gateway.                |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.ListOrgRolesResponse](../../models/operations/listorgrolesresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.ListOrgRolesBadRequestError      | 400                                        | application/json                           |
| apierrors.ListOrgRolesUnauthorizedError    | 401                                        | application/json                           |
| apierrors.ListOrgRolesForbiddenError       | 403                                        | application/json                           |
| apierrors.ListOrgRolesNotFoundError        | 404                                        | application/json                           |
| apierrors.ListOrgRolesConflictError        | 409                                        | application/json                           |
| apierrors.ListOrgRolesGoneError            | 410                                        | application/json                           |
| apierrors.ListOrgRolesTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## CreateRole

Requires a current human organization owner or admin, plus write:org for OAuth tokens and API keys. Service accounts are refused, including administrative ones. Browser writes require a live uncached session and trusted Origin. A role is a name and a set of scopes. The name is 1 to 64 characters after Unicode NFKC normalization, has no comma, control or invisible character, is unique in the organization ignoring case, and cannot be owner, admin or member. Every scope must be in supportedScopes; any other scope returns 400 ROLE_SCOPES_UNSUPPORTED. A taken name returns 409 ROLE_NAME_TAKEN, and the 101st role returns 409 ROLE_LIMIT_REACHED.

### Example Usage

<!-- UsageSnippet language="go" operationID="createOrgRole" method="post" path="/api/v1/authentication/orgs/{orgId}/roles" -->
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

    res, err := s.Auth.Orgs.CreateRole(ctx, operations.CreateOrgRoleSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", operations.CreateOrgRoleRequestBody{
        Name: "<value>",
        Scopes: []string{
            "<value 1>",
            "<value 2>",
            "<value 3>",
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

| Parameter                                                                                  | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `ctx`                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                      | :heavy_check_mark:                                                                         | The context to use for the request.                                                        |
| `security`                                                                                 | [operations.CreateOrgRoleSecurity](../../models/operations/createorgrolesecurity.md)       | :heavy_check_mark:                                                                         | The security requirements to use for the request.                                          |
| `orgID`                                                                                    | `string`                                                                                   | :heavy_check_mark:                                                                         | N/A                                                                                        |
| `body`                                                                                     | [operations.CreateOrgRoleRequestBody](../../models/operations/createorgrolerequestbody.md) | :heavy_check_mark:                                                                         | N/A                                                                                        |
| `xOnBehalfOf`                                                                              | `*string`                                                                                  | :heavy_minus_sign:                                                                         | Optional external end-user identifier forwarded by the API gateway.                        |
| `opts`                                                                                     | [][operations.Option](../../models/operations/option.md)                                   | :heavy_minus_sign:                                                                         | The options for this request.                                                              |

### Response

**[*operations.CreateOrgRoleResponse](../../models/operations/createorgroleresponse.md), error**

### Errors

| Error Type                                  | Status Code                                 | Content Type                                |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| apierrors.CreateOrgRoleBadRequestError      | 400                                         | application/json                            |
| apierrors.CreateOrgRoleUnauthorizedError    | 401                                         | application/json                            |
| apierrors.CreateOrgRoleForbiddenError       | 403                                         | application/json                            |
| apierrors.CreateOrgRoleNotFoundError        | 404                                         | application/json                            |
| apierrors.CreateOrgRoleConflictError        | 409                                         | application/json                            |
| apierrors.CreateOrgRoleGoneError            | 410                                         | application/json                            |
| apierrors.CreateOrgRoleTooManyRequestsError | 429                                         | application/json                            |
| apierrors.APIError                          | 4XX, 5XX                                    | \*/\*                                       |

## ListRoleVersions

Requires the same permission as reading roles. Returns newest first, including history for deleted roles. limit is 1 to 100 and defaults to 100; offset defaults to 0. Other values return 400.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgRoleVersions" method="get" path="/api/v1/authentication/orgs/{orgId}/roles/{roleId}/versions" -->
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

    res, err := s.Auth.Orgs.ListRoleVersions(ctx, operations.ListOrgRoleVersionsRequest{
        OrgID: "<id>",
        RoleID: "<id>",
    }, operations.ListOrgRoleVersionsSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [operations.ListOrgRoleVersionsRequest](../../models/operations/listorgroleversionsrequest.md)   | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `security`                                                                                       | [operations.ListOrgRoleVersionsSecurity](../../models/operations/listorgroleversionssecurity.md) | :heavy_check_mark:                                                                               | The security requirements to use for the request.                                                |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.ListOrgRoleVersionsResponse](../../models/operations/listorgroleversionsresponse.md), error**

### Errors

| Error Type                                           | Status Code                                          | Content Type                                         |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| apierrors.ListOrgRoleVersionsBadRequestError         | 400                                                  | application/json                                     |
| apierrors.ListOrgRoleVersionsUnauthorizedError       | 401                                                  | application/json                                     |
| apierrors.ListOrgRoleVersionsForbiddenError          | 403                                                  | application/json                                     |
| apierrors.ListOrgRoleVersionsNotFoundError           | 404                                                  | application/json                                     |
| apierrors.ListOrgRoleVersionsConflictError           | 409                                                  | application/json                                     |
| apierrors.ListOrgRoleVersionsGoneError               | 410                                                  | application/json                                     |
| apierrors.ListOrgRoleVersionsTooManyRequestsError    | 429                                                  | application/json                                     |
| apierrors.ListOrgRoleVersionsServiceUnavailableError | 503                                                  | application/json                                     |
| apierrors.APIError                                   | 4XX, 5XX                                             | \*/\*                                                |

## RestoreRoleVersion

Requires the same permission as updating roles. Restores content as a new version and checks current scope permissions, name uniqueness and the role limit. A deleted role is recreated with its original ID. Member assignments do not return.

### Example Usage

<!-- UsageSnippet language="go" operationID="restoreOrgRoleVersion" method="post" path="/api/v1/authentication/orgs/{orgId}/roles/{roleId}/versions/{version}/restore" -->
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

    res, err := s.Auth.Orgs.RestoreRoleVersion(ctx, operations.RestoreOrgRoleVersionSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", "<id>", "<value>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `security`                                                                                           | [operations.RestoreOrgRoleVersionSecurity](../../models/operations/restoreorgroleversionsecurity.md) | :heavy_check_mark:                                                                                   | The security requirements to use for the request.                                                    |
| `orgID`                                                                                              | `string`                                                                                             | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `roleID`                                                                                             | `string`                                                                                             | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `version`                                                                                            | `string`                                                                                             | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `xOnBehalfOf`                                                                                        | `*string`                                                                                            | :heavy_minus_sign:                                                                                   | Optional external end-user identifier forwarded by the API gateway.                                  |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.RestoreOrgRoleVersionResponse](../../models/operations/restoreorgroleversionresponse.md), error**

### Errors

| Error Type                                             | Status Code                                            | Content Type                                           |
| ------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------ |
| apierrors.RestoreOrgRoleVersionBadRequestError         | 400                                                    | application/json                                       |
| apierrors.RestoreOrgRoleVersionUnauthorizedError       | 401                                                    | application/json                                       |
| apierrors.RestoreOrgRoleVersionForbiddenError          | 403                                                    | application/json                                       |
| apierrors.RestoreOrgRoleVersionNotFoundError           | 404                                                    | application/json                                       |
| apierrors.RestoreOrgRoleVersionConflictError           | 409                                                    | application/json                                       |
| apierrors.RestoreOrgRoleVersionGoneError               | 410                                                    | application/json                                       |
| apierrors.RestoreOrgRoleVersionTooManyRequestsError    | 429                                                    | application/json                                       |
| apierrors.RestoreOrgRoleVersionServiceUnavailableError | 503                                                    | application/json                                       |
| apierrors.APIError                                     | 4XX, 5XX                                               | \*/\*                                                  |

## ListInboundRulesVersions

Requires the same permission as reading inbound rules. Returns newest first. limit is 1 to 100 and defaults to 100; offset defaults to 0. Other values return 400.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgInboundRulesVersions" method="get" path="/api/v1/authentication/orgs/{orgId}/inbound-rules/versions" -->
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

    res, err := s.Auth.Orgs.ListInboundRulesVersions(ctx, operations.ListOrgInboundRulesVersionsSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                        | Type                                                                                                             | Required                                                                                                         | Description                                                                                                      |
| ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                            | :heavy_check_mark:                                                                                               | The context to use for the request.                                                                              |
| `security`                                                                                                       | [operations.ListOrgInboundRulesVersionsSecurity](../../models/operations/listorginboundrulesversionssecurity.md) | :heavy_check_mark:                                                                                               | The security requirements to use for the request.                                                                |
| `orgID`                                                                                                          | `string`                                                                                                         | :heavy_check_mark:                                                                                               | N/A                                                                                                              |
| `limit`                                                                                                          | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | N/A                                                                                                              |
| `offset`                                                                                                         | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | N/A                                                                                                              |
| `xOnBehalfOf`                                                                                                    | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                              |
| `opts`                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                         | :heavy_minus_sign:                                                                                               | The options for this request.                                                                                    |

### Response

**[*operations.ListOrgInboundRulesVersionsResponse](../../models/operations/listorginboundrulesversionsresponse.md), error**

### Errors

| Error Type                                                   | Status Code                                                  | Content Type                                                 |
| ------------------------------------------------------------ | ------------------------------------------------------------ | ------------------------------------------------------------ |
| apierrors.ListOrgInboundRulesVersionsBadRequestError         | 400                                                          | application/json                                             |
| apierrors.ListOrgInboundRulesVersionsUnauthorizedError       | 401                                                          | application/json                                             |
| apierrors.ListOrgInboundRulesVersionsForbiddenError          | 403                                                          | application/json                                             |
| apierrors.ListOrgInboundRulesVersionsNotFoundError           | 404                                                          | application/json                                             |
| apierrors.ListOrgInboundRulesVersionsConflictError           | 409                                                          | application/json                                             |
| apierrors.ListOrgInboundRulesVersionsGoneError               | 410                                                          | application/json                                             |
| apierrors.ListOrgInboundRulesVersionsTooManyRequestsError    | 429                                                          | application/json                                             |
| apierrors.ListOrgInboundRulesVersionsServiceUnavailableError | 503                                                          | application/json                                             |
| apierrors.APIError                                           | 4XX, 5XX                                                     | \*/\*                                                        |

## RestoreInboundRulesVersion

Requires a live browser session, a trusted Origin and the current organization owner or admin role. Any Authorization header is refused. Restores the policy as a new version using the same validation as replacing rules. Enabling is refused when inbound rules are unavailable.

### Example Usage

<!-- UsageSnippet language="go" operationID="restoreOrgInboundRulesVersion" method="post" path="/api/v1/authentication/orgs/{orgId}/inbound-rules/versions/{version}/restore" -->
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

    res, err := s.Auth.Orgs.RestoreInboundRulesVersion(ctx, operations.RestoreOrgInboundRulesVersionSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", "<value>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                            | Type                                                                                                                 | Required                                                                                                             | Description                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                | :heavy_check_mark:                                                                                                   | The context to use for the request.                                                                                  |
| `security`                                                                                                           | [operations.RestoreOrgInboundRulesVersionSecurity](../../models/operations/restoreorginboundrulesversionsecurity.md) | :heavy_check_mark:                                                                                                   | The security requirements to use for the request.                                                                    |
| `orgID`                                                                                                              | `string`                                                                                                             | :heavy_check_mark:                                                                                                   | N/A                                                                                                                  |
| `version`                                                                                                            | `string`                                                                                                             | :heavy_check_mark:                                                                                                   | N/A                                                                                                                  |
| `xOnBehalfOf`                                                                                                        | `*string`                                                                                                            | :heavy_minus_sign:                                                                                                   | Optional external end-user identifier forwarded by the API gateway.                                                  |
| `opts`                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                             | :heavy_minus_sign:                                                                                                   | The options for this request.                                                                                        |

### Response

**[*operations.RestoreOrgInboundRulesVersionResponse](../../models/operations/restoreorginboundrulesversionresponse.md), error**

### Errors

| Error Type                                                     | Status Code                                                    | Content Type                                                   |
| -------------------------------------------------------------- | -------------------------------------------------------------- | -------------------------------------------------------------- |
| apierrors.RestoreOrgInboundRulesVersionBadRequestError         | 400                                                            | application/json                                               |
| apierrors.RestoreOrgInboundRulesVersionUnauthorizedError       | 401                                                            | application/json                                               |
| apierrors.RestoreOrgInboundRulesVersionForbiddenError          | 403                                                            | application/json                                               |
| apierrors.RestoreOrgInboundRulesVersionNotFoundError           | 404                                                            | application/json                                               |
| apierrors.RestoreOrgInboundRulesVersionConflictError           | 409                                                            | application/json                                               |
| apierrors.RestoreOrgInboundRulesVersionGoneError               | 410                                                            | application/json                                               |
| apierrors.RestoreOrgInboundRulesVersionTooManyRequestsError    | 429                                                            | application/json                                               |
| apierrors.RestoreOrgInboundRulesVersionServiceUnavailableError | 503                                                            | application/json                                               |
| apierrors.APIError                                             | 4XX, 5XX                                                       | \*/\*                                                          |

## UpdateRole

Requires a current human organization owner or admin, plus write:org for OAuth tokens and API keys. Service accounts are refused, including administrative ones. Browser writes require a live uncached session and trusted Origin. Changes the name, the scopes or both; scopes replaces the whole set. The create rules for names and scopes apply, except that a scope the role already holds is kept even if it has left supportedScopes.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgRole" method="patch" path="/api/v1/authentication/orgs/{orgId}/roles/{roleId}" -->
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

    res, err := s.Auth.Orgs.UpdateRole(ctx, operations.UpdateOrgRoleSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", "<id>", operations.UpdateOrgRoleRequestBody{}, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                  | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `ctx`                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                      | :heavy_check_mark:                                                                         | The context to use for the request.                                                        |
| `security`                                                                                 | [operations.UpdateOrgRoleSecurity](../../models/operations/updateorgrolesecurity.md)       | :heavy_check_mark:                                                                         | The security requirements to use for the request.                                          |
| `orgID`                                                                                    | `string`                                                                                   | :heavy_check_mark:                                                                         | N/A                                                                                        |
| `roleID`                                                                                   | `string`                                                                                   | :heavy_check_mark:                                                                         | N/A                                                                                        |
| `body`                                                                                     | [operations.UpdateOrgRoleRequestBody](../../models/operations/updateorgrolerequestbody.md) | :heavy_check_mark:                                                                         | N/A                                                                                        |
| `xOnBehalfOf`                                                                              | `*string`                                                                                  | :heavy_minus_sign:                                                                         | Optional external end-user identifier forwarded by the API gateway.                        |
| `opts`                                                                                     | [][operations.Option](../../models/operations/option.md)                                   | :heavy_minus_sign:                                                                         | The options for this request.                                                              |

### Response

**[*operations.UpdateOrgRoleResponse](../../models/operations/updateorgroleresponse.md), error**

### Errors

| Error Type                                  | Status Code                                 | Content Type                                |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| apierrors.UpdateOrgRoleBadRequestError      | 400                                         | application/json                            |
| apierrors.UpdateOrgRoleUnauthorizedError    | 401                                         | application/json                            |
| apierrors.UpdateOrgRoleForbiddenError       | 403                                         | application/json                            |
| apierrors.UpdateOrgRoleNotFoundError        | 404                                         | application/json                            |
| apierrors.UpdateOrgRoleConflictError        | 409                                         | application/json                            |
| apierrors.UpdateOrgRoleGoneError            | 410                                         | application/json                            |
| apierrors.UpdateOrgRoleTooManyRequestsError | 429                                         | application/json                            |
| apierrors.APIError                          | 4XX, 5XX                                    | \*/\*                                       |

## DeleteRole

Requires a current human organization owner or admin, plus write:org for OAuth tokens and API keys. Service accounts are refused, including administrative ones. Browser writes require a live uncached session and trusted Origin. A role of another organization returns 404. A role that a member still holds returns 409 ROLE_IN_USE; remove it from those members first.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteOrgRole" method="delete" path="/api/v1/authentication/orgs/{orgId}/roles/{roleId}" -->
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

    res, err := s.Auth.Orgs.DeleteRole(ctx, operations.DeleteOrgRoleSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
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

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `security`                                                                           | [operations.DeleteOrgRoleSecurity](../../models/operations/deleteorgrolesecurity.md) | :heavy_check_mark:                                                                   | The security requirements to use for the request.                                    |
| `orgID`                                                                              | `string`                                                                             | :heavy_check_mark:                                                                   | N/A                                                                                  |
| `roleID`                                                                             | `string`                                                                             | :heavy_check_mark:                                                                   | N/A                                                                                  |
| `xOnBehalfOf`                                                                        | `*string`                                                                            | :heavy_minus_sign:                                                                   | Optional external end-user identifier forwarded by the API gateway.                  |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.DeleteOrgRoleResponse](../../models/operations/deleteorgroleresponse.md), error**

### Errors

| Error Type                                  | Status Code                                 | Content Type                                |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| apierrors.DeleteOrgRoleBadRequestError      | 400                                         | application/json                            |
| apierrors.DeleteOrgRoleUnauthorizedError    | 401                                         | application/json                            |
| apierrors.DeleteOrgRoleForbiddenError       | 403                                         | application/json                            |
| apierrors.DeleteOrgRoleNotFoundError        | 404                                         | application/json                            |
| apierrors.DeleteOrgRoleConflictError        | 409                                         | application/json                            |
| apierrors.DeleteOrgRoleGoneError            | 410                                         | application/json                            |
| apierrors.DeleteOrgRoleTooManyRequestsError | 429                                         | application/json                            |
| apierrors.APIError                          | 4XX, 5XX                                    | \*/\*                                       |

## SetMemberRoles

Requires a current human organization owner or admin, plus write:org for OAuth tokens and API keys. Service accounts are refused, including administrative ones. Browser writes require a live uncached session and trusted Origin. roleIds replaces the member's custom roles; an empty list removes them. At most one role is accepted for now; more returns 400 CUSTOM_ROLE_LIMIT. Only a human whose organization role is member can hold a custom role: an owner, an admin or a service account returns 409 CUSTOM_ROLE_REQUIRES_MEMBER, so change the role to member first. An empty list is accepted for any member. The organization role stays member. A role of another organization returns 404. A member later promoted or removed loses the custom role. Custom roles are not enforced by any API yet: scopes is what the platform shows, not what a key or a request is limited to.

### Example Usage

<!-- UsageSnippet language="go" operationID="setOrgMemberRoles" method="put" path="/api/v1/authentication/orgs/{orgId}/members/{memberId}/roles" -->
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

    res, err := s.Auth.Orgs.SetMemberRoles(ctx, operations.SetOrgMemberRolesSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", "<id>", operations.SetOrgMemberRolesRequestBody{
        RoleIds: []string{
            "<value 1>",
            "<value 2>",
            "<value 3>",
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

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `security`                                                                                         | [operations.SetOrgMemberRolesSecurity](../../models/operations/setorgmemberrolessecurity.md)       | :heavy_check_mark:                                                                                 | The security requirements to use for the request.                                                  |
| `orgID`                                                                                            | `string`                                                                                           | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `memberID`                                                                                         | `string`                                                                                           | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `body`                                                                                             | [operations.SetOrgMemberRolesRequestBody](../../models/operations/setorgmemberrolesrequestbody.md) | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `xOnBehalfOf`                                                                                      | `*string`                                                                                          | :heavy_minus_sign:                                                                                 | Optional external end-user identifier forwarded by the API gateway.                                |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.SetOrgMemberRolesResponse](../../models/operations/setorgmemberrolesresponse.md), error**

### Errors

| Error Type                                      | Status Code                                     | Content Type                                    |
| ----------------------------------------------- | ----------------------------------------------- | ----------------------------------------------- |
| apierrors.SetOrgMemberRolesBadRequestError      | 400                                             | application/json                                |
| apierrors.SetOrgMemberRolesUnauthorizedError    | 401                                             | application/json                                |
| apierrors.SetOrgMemberRolesForbiddenError       | 403                                             | application/json                                |
| apierrors.SetOrgMemberRolesNotFoundError        | 404                                             | application/json                                |
| apierrors.SetOrgMemberRolesConflictError        | 409                                             | application/json                                |
| apierrors.SetOrgMemberRolesGoneError            | 410                                             | application/json                                |
| apierrors.SetOrgMemberRolesTooManyRequestsError | 429                                             | application/json                                |
| apierrors.APIError                              | 4XX, 5XX                                        | \*/\*                                           |

## GetMe

Requires current human membership of the organization, plus read:org for OAuth tokens and API keys. Service accounts are refused. Returns the caller's organization role, the custom roles held next to it and scopes. For an owner, an admin or a member without a custom role, scopes is what that role may put on an API key. For a member with a custom role it is that role's scopes instead, read live, so an edit to the role shows on the next call. Clients decide what to show from scopes and never from a custom role's name. No API enforces a custom role yet.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgMe" method="get" path="/api/v1/authentication/orgs/{orgId}/me" -->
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

    res, err := s.Auth.Orgs.GetMe(ctx, operations.GetOrgMeSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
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

| Parameter                                                                  | Type                                                                       | Required                                                                   | Description                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `ctx`                                                                      | [context.Context](https://pkg.go.dev/context#Context)                      | :heavy_check_mark:                                                         | The context to use for the request.                                        |
| `security`                                                                 | [operations.GetOrgMeSecurity](../../models/operations/getorgmesecurity.md) | :heavy_check_mark:                                                         | The security requirements to use for the request.                          |
| `orgID`                                                                    | `string`                                                                   | :heavy_check_mark:                                                         | N/A                                                                        |
| `xOnBehalfOf`                                                              | `*string`                                                                  | :heavy_minus_sign:                                                         | Optional external end-user identifier forwarded by the API gateway.        |
| `opts`                                                                     | [][operations.Option](../../models/operations/option.md)                   | :heavy_minus_sign:                                                         | The options for this request.                                              |

### Response

**[*operations.GetOrgMeResponse](../../models/operations/getorgmeresponse.md), error**

### Errors

| Error Type                             | Status Code                            | Content Type                           |
| -------------------------------------- | -------------------------------------- | -------------------------------------- |
| apierrors.GetOrgMeBadRequestError      | 400                                    | application/json                       |
| apierrors.GetOrgMeUnauthorizedError    | 401                                    | application/json                       |
| apierrors.GetOrgMeForbiddenError       | 403                                    | application/json                       |
| apierrors.GetOrgMeNotFoundError        | 404                                    | application/json                       |
| apierrors.GetOrgMeConflictError        | 409                                    | application/json                       |
| apierrors.GetOrgMeGoneError            | 410                                    | application/json                       |
| apierrors.GetOrgMeTooManyRequestsError | 429                                    | application/json                       |
| apierrors.APIError                     | 4XX, 5XX                               | \*/\*                                  |

## ListSsoProviders

Requires a live human browser session. API keys are not accepted. Returns the connections of every active organization the caller currently owns or administers, without their secrets. `redirectURI` is the callback URL (OIDC) or assertion consumer URL (SAML) to register at the identity provider.

### Example Usage

<!-- UsageSnippet language="go" operationID="listSsoProviders" method="get" path="/api/v1/authentication/sso/providers" -->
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

    res, err := s.Auth.Orgs.ListSsoProviders(ctx, operations.ListSsoProvidersSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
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

| Parameter                                                                                  | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `ctx`                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                      | :heavy_check_mark:                                                                         | The context to use for the request.                                                        |
| `security`                                                                                 | [operations.ListSsoProvidersSecurity](../../models/operations/listssoproviderssecurity.md) | :heavy_check_mark:                                                                         | The security requirements to use for the request.                                          |
| `xOnBehalfOf`                                                                              | `*string`                                                                                  | :heavy_minus_sign:                                                                         | Optional external end-user identifier forwarded by the API gateway.                        |
| `opts`                                                                                     | [][operations.Option](../../models/operations/option.md)                                   | :heavy_minus_sign:                                                                         | The options for this request.                                                              |

### Response

**[*operations.ListSsoProvidersResponse](../../models/operations/listssoprovidersresponse.md), error**

### Errors

| Error Type                                     | Status Code                                    | Content Type                                   |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| apierrors.ListSsoProvidersBadRequestError      | 400                                            | application/json                               |
| apierrors.ListSsoProvidersUnauthorizedError    | 401                                            | application/json                               |
| apierrors.ListSsoProvidersForbiddenError       | 403                                            | application/json                               |
| apierrors.ListSsoProvidersNotFoundError        | 404                                            | application/json                               |
| apierrors.ListSsoProvidersConflictError        | 409                                            | application/json                               |
| apierrors.ListSsoProvidersGoneError            | 410                                            | application/json                               |
| apierrors.ListSsoProvidersTooManyRequestsError | 429                                            | application/json                               |
| apierrors.APIError                             | 4XX, 5XX                                       | \*/\*                                          |

## GetSsoProvider

Requires a live human browser session and current owner/admin membership in the connection's active organization. API keys are not accepted. Secrets are never returned: an OIDC connection shows the last four characters of its client ID, a SAML connection the fingerprint and validity of each signing certificate.

### Example Usage

<!-- UsageSnippet language="go" operationID="getSsoProvider" method="get" path="/api/v1/authentication/sso/get-provider" -->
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

    res, err := s.Auth.Orgs.GetSsoProvider(ctx, operations.GetSsoProviderSecurity{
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

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `security`                                                                             | [operations.GetSsoProviderSecurity](../../models/operations/getssoprovidersecurity.md) | :heavy_check_mark:                                                                     | The security requirements to use for the request.                                      |
| `providerID`                                                                           | `string`                                                                               | :heavy_check_mark:                                                                     | N/A                                                                                    |
| `xOnBehalfOf`                                                                          | `*string`                                                                              | :heavy_minus_sign:                                                                     | Optional external end-user identifier forwarded by the API gateway.                    |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.GetSsoProviderResponse](../../models/operations/getssoproviderresponse.md), error**

### Errors

| Error Type                                   | Status Code                                  | Content Type                                 |
| -------------------------------------------- | -------------------------------------------- | -------------------------------------------- |
| apierrors.GetSsoProviderBadRequestError      | 400                                          | application/json                             |
| apierrors.GetSsoProviderUnauthorizedError    | 401                                          | application/json                             |
| apierrors.GetSsoProviderForbiddenError       | 403                                          | application/json                             |
| apierrors.GetSsoProviderNotFoundError        | 404                                          | application/json                             |
| apierrors.GetSsoProviderConflictError        | 409                                          | application/json                             |
| apierrors.GetSsoProviderGoneError            | 410                                          | application/json                             |
| apierrors.GetSsoProviderTooManyRequestsError | 429                                          | application/json                             |
| apierrors.APIError                           | 4XX, 5XX                                     | \*/\*                                        |

## RegisterSsoProvider

Requires a live human browser session and current owner/admin membership in `organizationId`. Give exactly one of `oidcConfig` and `samlConfig`. `domain` is one corporate domain or several separated by commas. `issuer` and every identity provider endpoint must be public HTTPS URLs. An OIDC connection reads its endpoints from discovery, at `discoveryEndpoint` or the issuer's `/.well-known/openid-configuration`, and always uses PKCE. A SAML connection is SP-initiated with signed assertions, `idpMetadata.entityID` must equal `issuer`, and `cert` is the identity provider's signing certificate. The connection starts unverified and disabled: publish `domainVerificationToken` in DNS, verify the domain, then enable the connection through the SSO policy. A request outside these rules answers 400 `INVALID_SSO_CONFIGURATION`; a `providerId` that is taken or reserved answers 422. One person can create at most ten connections.

### Example Usage

<!-- UsageSnippet language="go" operationID="registerSsoProvider" method="post" path="/api/v1/authentication/sso/register" -->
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

    res, err := s.Auth.Orgs.RegisterSsoProvider(ctx, operations.RegisterSsoProviderSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, operations.RegisterSsoProviderRequestBody{
        ProviderID: "<id>",
        OrganizationID: "<id>",
        Domain: "content-skeleton.org",
        Issuer: "https://mean-alligator.org",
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

| Parameter                                                                                              | Type                                                                                                   | Required                                                                                               | Description                                                                                            |
| ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                                  | :heavy_check_mark:                                                                                     | The context to use for the request.                                                                    |
| `security`                                                                                             | [operations.RegisterSsoProviderSecurity](../../models/operations/registerssoprovidersecurity.md)       | :heavy_check_mark:                                                                                     | The security requirements to use for the request.                                                      |
| `body`                                                                                                 | [operations.RegisterSsoProviderRequestBody](../../models/operations/registerssoproviderrequestbody.md) | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `xOnBehalfOf`                                                                                          | `*string`                                                                                              | :heavy_minus_sign:                                                                                     | Optional external end-user identifier forwarded by the API gateway.                                    |
| `opts`                                                                                                 | [][operations.Option](../../models/operations/option.md)                                               | :heavy_minus_sign:                                                                                     | The options for this request.                                                                          |

### Response

**[*operations.RegisterSsoProviderResponse](../../models/operations/registerssoproviderresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.RegisterSsoProviderBadRequestError      | 400                                               | application/json                                  |
| apierrors.RegisterSsoProviderUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.RegisterSsoProviderForbiddenError       | 403                                               | application/json                                  |
| apierrors.RegisterSsoProviderNotFoundError        | 404                                               | application/json                                  |
| apierrors.RegisterSsoProviderConflictError        | 409                                               | application/json                                  |
| apierrors.RegisterSsoProviderGoneError            | 410                                               | application/json                                  |
| apierrors.UnprocessableEntityError                | 422                                               | application/json                                  |
| apierrors.RegisterSsoProviderTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## UpdateSsoProviderCredentials

Same session rules as reading the connection. Only the OIDC client secret or the SAML signing certificate can change, and only while the connection is disabled in its SSO policy: send exactly one of `oidcConfig.clientSecret` and `samlConfig.cert`. Anything else answers 400 `INVALID_SSO_CONFIGURATION`; create a new connection to change the rest.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateSsoProviderCredentials" method="post" path="/api/v1/authentication/sso/update-provider" -->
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

    res, err := s.Auth.Orgs.UpdateSsoProviderCredentials(ctx, operations.UpdateSsoProviderCredentialsSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, operations.UpdateSsoProviderCredentialsRequestBody{
        ProviderID: "<id>",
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

| Parameter                                                                                                                | Type                                                                                                                     | Required                                                                                                                 | Description                                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                                    | :heavy_check_mark:                                                                                                       | The context to use for the request.                                                                                      |
| `security`                                                                                                               | [operations.UpdateSsoProviderCredentialsSecurity](../../models/operations/updatessoprovidercredentialssecurity.md)       | :heavy_check_mark:                                                                                                       | The security requirements to use for the request.                                                                        |
| `body`                                                                                                                   | [operations.UpdateSsoProviderCredentialsRequestBody](../../models/operations/updatessoprovidercredentialsrequestbody.md) | :heavy_check_mark:                                                                                                       | N/A                                                                                                                      |
| `xOnBehalfOf`                                                                                                            | `*string`                                                                                                                | :heavy_minus_sign:                                                                                                       | Optional external end-user identifier forwarded by the API gateway.                                                      |
| `opts`                                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                                 | :heavy_minus_sign:                                                                                                       | The options for this request.                                                                                            |

### Response

**[*operations.UpdateSsoProviderCredentialsResponse](../../models/operations/updatessoprovidercredentialsresponse.md), error**

### Errors

| Error Type                                                 | Status Code                                                | Content Type                                               |
| ---------------------------------------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------- |
| apierrors.UpdateSsoProviderCredentialsBadRequestError      | 400                                                        | application/json                                           |
| apierrors.UpdateSsoProviderCredentialsUnauthorizedError    | 401                                                        | application/json                                           |
| apierrors.UpdateSsoProviderCredentialsForbiddenError       | 403                                                        | application/json                                           |
| apierrors.UpdateSsoProviderCredentialsNotFoundError        | 404                                                        | application/json                                           |
| apierrors.UpdateSsoProviderCredentialsConflictError        | 409                                                        | application/json                                           |
| apierrors.UpdateSsoProviderCredentialsGoneError            | 410                                                        | application/json                                           |
| apierrors.UpdateSsoProviderCredentialsTooManyRequestsError | 429                                                        | application/json                                           |
| apierrors.APIError                                         | 4XX, 5XX                                                   | \*/\*                                                      |

## DeleteSsoProvider

Same session rules as reading the connection. Sign-in through the connection stops, and its SSO policy and the sign-in links of its users are removed. It cannot be undone.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteSsoProvider" method="post" path="/api/v1/authentication/sso/delete-provider" -->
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

    res, err := s.Auth.Orgs.DeleteSsoProvider(ctx, operations.DeleteSsoProviderSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, operations.DeleteSsoProviderRequestBody{
        ProviderID: "<id>",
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

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `security`                                                                                         | [operations.DeleteSsoProviderSecurity](../../models/operations/deletessoprovidersecurity.md)       | :heavy_check_mark:                                                                                 | The security requirements to use for the request.                                                  |
| `body`                                                                                             | [operations.DeleteSsoProviderRequestBody](../../models/operations/deletessoproviderrequestbody.md) | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `xOnBehalfOf`                                                                                      | `*string`                                                                                          | :heavy_minus_sign:                                                                                 | Optional external end-user identifier forwarded by the API gateway.                                |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.DeleteSsoProviderResponse](../../models/operations/deletessoproviderresponse.md), error**

### Errors

| Error Type                                      | Status Code                                     | Content Type                                    |
| ----------------------------------------------- | ----------------------------------------------- | ----------------------------------------------- |
| apierrors.DeleteSsoProviderBadRequestError      | 400                                             | application/json                                |
| apierrors.DeleteSsoProviderUnauthorizedError    | 401                                             | application/json                                |
| apierrors.DeleteSsoProviderForbiddenError       | 403                                             | application/json                                |
| apierrors.DeleteSsoProviderNotFoundError        | 404                                             | application/json                                |
| apierrors.DeleteSsoProviderConflictError        | 409                                             | application/json                                |
| apierrors.DeleteSsoProviderGoneError            | 410                                             | application/json                                |
| apierrors.DeleteSsoProviderTooManyRequestsError | 429                                             | application/json                                |
| apierrors.APIError                              | 4XX, 5XX                                        | \*/\*                                           |

## RequestSsoDomainVerification

Same session rules as reading the connection. Returns the token to publish as a TXT record named `_better-auth-token-{providerId}` under every domain of the connection. The same token is returned until it expires, seven days after it was issued. Answers 409 `DOMAIN_VERIFIED` once the connection is verified.

### Example Usage

<!-- UsageSnippet language="go" operationID="requestSsoDomainVerification" method="post" path="/api/v1/authentication/sso/request-domain-verification" -->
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

    res, err := s.Auth.Orgs.RequestSsoDomainVerification(ctx, operations.RequestSsoDomainVerificationSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, operations.RequestSsoDomainVerificationRequestBody{
        ProviderID: "<id>",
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

| Parameter                                                                                                                | Type                                                                                                                     | Required                                                                                                                 | Description                                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                                    | :heavy_check_mark:                                                                                                       | The context to use for the request.                                                                                      |
| `security`                                                                                                               | [operations.RequestSsoDomainVerificationSecurity](../../models/operations/requestssodomainverificationsecurity.md)       | :heavy_check_mark:                                                                                                       | The security requirements to use for the request.                                                                        |
| `body`                                                                                                                   | [operations.RequestSsoDomainVerificationRequestBody](../../models/operations/requestssodomainverificationrequestbody.md) | :heavy_check_mark:                                                                                                       | N/A                                                                                                                      |
| `xOnBehalfOf`                                                                                                            | `*string`                                                                                                                | :heavy_minus_sign:                                                                                                       | Optional external end-user identifier forwarded by the API gateway.                                                      |
| `opts`                                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                                 | :heavy_minus_sign:                                                                                                       | The options for this request.                                                                                            |

### Response

**[*operations.RequestSsoDomainVerificationResponse](../../models/operations/requestssodomainverificationresponse.md), error**

### Errors

| Error Type                                                 | Status Code                                                | Content Type                                               |
| ---------------------------------------------------------- | ---------------------------------------------------------- | ---------------------------------------------------------- |
| apierrors.RequestSsoDomainVerificationBadRequestError      | 400                                                        | application/json                                           |
| apierrors.RequestSsoDomainVerificationUnauthorizedError    | 401                                                        | application/json                                           |
| apierrors.RequestSsoDomainVerificationForbiddenError       | 403                                                        | application/json                                           |
| apierrors.RequestSsoDomainVerificationNotFoundError        | 404                                                        | application/json                                           |
| apierrors.RequestSsoDomainVerificationConflictError        | 409                                                        | application/json                                           |
| apierrors.RequestSsoDomainVerificationGoneError            | 410                                                        | application/json                                           |
| apierrors.RequestSsoDomainVerificationTooManyRequestsError | 429                                                        | application/json                                           |
| apierrors.APIError                                         | 4XX, 5XX                                                   | \*/\*                                                      |

## VerifySsoDomain

Same session rules as reading the connection. Looks up the TXT record under every domain of the connection and marks the connection verified when each carries the token. Answers 404 `NO_PENDING_VERIFICATION` when there is no unexpired token, 409 `DOMAIN_VERIFIED` when the connection is already verified, and 502 `DOMAIN_VERIFICATION_FAILED` when a domain does not carry the record.

### Example Usage

<!-- UsageSnippet language="go" operationID="verifySsoDomain" method="post" path="/api/v1/authentication/sso/verify-domain" -->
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

    res, err := s.Auth.Orgs.VerifySsoDomain(ctx, operations.VerifySsoDomainSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, operations.VerifySsoDomainRequestBody{
        ProviderID: "<id>",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `security`                                                                                     | [operations.VerifySsoDomainSecurity](../../models/operations/verifyssodomainsecurity.md)       | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `body`                                                                                         | [operations.VerifySsoDomainRequestBody](../../models/operations/verifyssodomainrequestbody.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.VerifySsoDomainResponse](../../models/operations/verifyssodomainresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.VerifySsoDomainBadRequestError      | 400                                           | application/json                              |
| apierrors.VerifySsoDomainUnauthorizedError    | 401                                           | application/json                              |
| apierrors.VerifySsoDomainForbiddenError       | 403                                           | application/json                              |
| apierrors.VerifySsoDomainNotFoundError        | 404                                           | application/json                              |
| apierrors.VerifySsoDomainConflictError        | 409                                           | application/json                              |
| apierrors.VerifySsoDomainGoneError            | 410                                           | application/json                              |
| apierrors.VerifySsoDomainTooManyRequestsError | 429                                           | application/json                              |
| apierrors.BadGatewayError                     | 502                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## GetSsoPolicy

Requires a live human browser session and current owner/admin membership in the connection's active customer organization. API keys are not accepted.

### Example Usage

<!-- UsageSnippet language="go" operationID="getSsoPolicy" method="get" path="/api/v1/authentication/sso/policy" -->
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

    res, err := s.Auth.Orgs.GetSsoPolicy(ctx, operations.GetSsoPolicySecurity{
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `security`                                                                         | [operations.GetSsoPolicySecurity](../../models/operations/getssopolicysecurity.md) | :heavy_check_mark:                                                                 | The security requirements to use for the request.                                  |
| `providerID`                                                                       | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `xOnBehalfOf`                                                                      | `*string`                                                                          | :heavy_minus_sign:                                                                 | Optional external end-user identifier forwarded by the API gateway.                |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.GetSsoPolicyResponse](../../models/operations/getssopolicyresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.GetSsoPolicyBadRequestError      | 400                                        | application/json                           |
| apierrors.GetSsoPolicyUnauthorizedError    | 401                                        | application/json                           |
| apierrors.GetSsoPolicyForbiddenError       | 403                                        | application/json                           |
| apierrors.GetSsoPolicyNotFoundError        | 404                                        | application/json                           |
| apierrors.GetSsoPolicyConflictError        | 409                                        | application/json                           |
| apierrors.GetSsoPolicyGoneError            | 410                                        | application/json                           |
| apierrors.GetSsoPolicyTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## UpdateSsoPolicy

Requires a live human browser session and current owner/admin membership. Enabling a connection requires verified domain ownership. Exact IdP group mappings grant member or admin on subsequent SSO logins; owners are preserved.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateSsoPolicy" method="post" path="/api/v1/authentication/sso/policy" -->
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

    res, err := s.Auth.Orgs.UpdateSsoPolicy(ctx, operations.UpdateSsoPolicySecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, operations.UpdateSsoPolicyRequestBody{
        ProviderID: "<id>",
        Enabled: false,
        GroupsClaim: "<value>",
        Mappings: []operations.UpdateSsoPolicyMappingRequest{
            operations.UpdateSsoPolicyMappingRequest{
                GroupValue: "<value>",
                Role: operations.UpdateSsoPolicyRoleRequestMember,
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

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `security`                                                                                     | [operations.UpdateSsoPolicySecurity](../../models/operations/updatessopolicysecurity.md)       | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `body`                                                                                         | [operations.UpdateSsoPolicyRequestBody](../../models/operations/updatessopolicyrequestbody.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.UpdateSsoPolicyResponse](../../models/operations/updatessopolicyresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.UpdateSsoPolicyBadRequestError      | 400                                           | application/json                              |
| apierrors.UpdateSsoPolicyUnauthorizedError    | 401                                           | application/json                              |
| apierrors.UpdateSsoPolicyForbiddenError       | 403                                           | application/json                              |
| apierrors.UpdateSsoPolicyNotFoundError        | 404                                           | application/json                              |
| apierrors.UpdateSsoPolicyConflictError        | 409                                           | application/json                              |
| apierrors.UpdateSsoPolicyGoneError            | 410                                           | application/json                              |
| apierrors.UpdateSsoPolicyTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## GetByID

Returns basic fields and the full metadata object to a member of the organization or a cluster admin. It never includes member identities, invitations, or API-key details.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgById" method="get" path="/api/v1/authentication/orgs/{orgId}" -->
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

    res, err := s.Auth.Orgs.GetByID(ctx, operations.GetOrgByIDSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.BasicOrganization != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                      | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `ctx`                                                                          | [context.Context](https://pkg.go.dev/context#Context)                          | :heavy_check_mark:                                                             | The context to use for the request.                                            |
| `security`                                                                     | [operations.GetOrgByIDSecurity](../../models/operations/getorgbyidsecurity.md) | :heavy_check_mark:                                                             | The security requirements to use for the request.                              |
| `orgID`                                                                        | `string`                                                                       | :heavy_check_mark:                                                             | N/A                                                                            |
| `xOnBehalfOf`                                                                  | `*string`                                                                      | :heavy_minus_sign:                                                             | Optional external end-user identifier forwarded by the API gateway.            |
| `opts`                                                                         | [][operations.Option](../../models/operations/option.md)                       | :heavy_minus_sign:                                                             | The options for this request.                                                  |

### Response

**[*operations.GetOrgByIDResponse](../../models/operations/getorgbyidresponse.md), error**

### Errors

| Error Type                               | Status Code                              | Content Type                             |
| ---------------------------------------- | ---------------------------------------- | ---------------------------------------- |
| apierrors.GetOrgByIDBadRequestError      | 400                                      | application/json                         |
| apierrors.GetOrgByIDUnauthorizedError    | 401                                      | application/json                         |
| apierrors.GetOrgByIDForbiddenError       | 403                                      | application/json                         |
| apierrors.GetOrgByIDNotFoundError        | 404                                      | application/json                         |
| apierrors.GetOrgByIDConflictError        | 409                                      | application/json                         |
| apierrors.GetOrgByIDGoneError            | 410                                      | application/json                         |
| apierrors.GetOrgByIDTooManyRequestsError | 429                                      | application/json                         |
| apierrors.GetOrgByIDInternalServerError  | 500                                      | application/json                         |
| apierrors.APIError                       | 4XX, 5XX                                 | \*/\*                                    |

## Update

Merges supplied top-level metadata keys while preserving omitted siblings. metadata.codeConfig accepts one releaseManifestUrl; codeConfig:null removes that override.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrganization" method="patch" path="/api/v1/authentication/orgs/{orgId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"github.com/MeetKai/mka1-sdks/go/models/components"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New()

    res, err := s.Auth.Orgs.Update(ctx, operations.UpdateOrganizationSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", components.UpdateOrganizationBody{
        Metadata: components.OrganizationMetadata{},
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.BasicOrganization != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `security`                                                                                     | [operations.UpdateOrganizationSecurity](../../models/operations/updateorganizationsecurity.md) | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `body`                                                                                         | [components.UpdateOrganizationBody](../../models/components/updateorganizationbody.md)         | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.UpdateOrganizationResponse](../../models/operations/updateorganizationresponse.md), error**

### Errors

| Error Type                                             | Status Code                                            | Content Type                                           |
| ------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------ |
| apierrors.UpdateOrganizationBadRequestError            | 400                                                    | application/json                                       |
| apierrors.UpdateOrganizationUnauthorizedError          | 401                                                    | application/json                                       |
| apierrors.UpdateOrganizationForbiddenError             | 403                                                    | application/json                                       |
| apierrors.UpdateOrganizationNotFoundError              | 404                                                    | application/json                                       |
| apierrors.UpdateOrganizationConflictError              | 409                                                    | application/json                                       |
| apierrors.UpdateOrganizationGoneError                  | 410                                                    | application/json                                       |
| apierrors.UpdateOrganizationRequestEntityTooLargeError | 413                                                    | application/json                                       |
| apierrors.UpdateOrganizationTooManyRequestsError       | 429                                                    | application/json                                       |
| apierrors.UpdateOrganizationInternalServerError        | 500                                                    | application/json                                       |
| apierrors.APIError                                     | 4XX, 5XX                                               | \*/\*                                                  |

## GetQuota

Get an org's usage quota

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgQuota" method="get" path="/api/v1/authentication/orgs/{orgId}/quota" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Orgs.GetQuota(ctx, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `orgID`                                                             | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetOrgQuotaResponse](../../models/operations/getorgquotaresponse.md), error**

### Errors

| Error Type                                | Status Code                               | Content Type                              |
| ----------------------------------------- | ----------------------------------------- | ----------------------------------------- |
| apierrors.GetOrgQuotaBadRequestError      | 400                                       | application/json                          |
| apierrors.GetOrgQuotaUnauthorizedError    | 401                                       | application/json                          |
| apierrors.GetOrgQuotaForbiddenError       | 403                                       | application/json                          |
| apierrors.GetOrgQuotaNotFoundError        | 404                                       | application/json                          |
| apierrors.GetOrgQuotaConflictError        | 409                                       | application/json                          |
| apierrors.GetOrgQuotaGoneError            | 410                                       | application/json                          |
| apierrors.GetOrgQuotaTooManyRequestsError | 429                                       | application/json                          |
| apierrors.APIError                        | 4XX, 5XX                                  | \*/\*                                     |

## UpdateQuota

Set an org's usage quota (cluster-admin)

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgQuota" method="patch" path="/api/v1/authentication/orgs/{orgId}/quota" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Orgs.UpdateQuota(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                     | Type                                                                                          | Required                                                                                      | Description                                                                                   |
| --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `ctx`                                                                                         | [context.Context](https://pkg.go.dev/context#Context)                                         | :heavy_check_mark:                                                                            | The context to use for the request.                                                           |
| `orgID`                                                                                       | `string`                                                                                      | :heavy_check_mark:                                                                            | N/A                                                                                           |
| `xOnBehalfOf`                                                                                 | `*string`                                                                                     | :heavy_minus_sign:                                                                            | Optional external end-user identifier forwarded by the API gateway.                           |
| `body`                                                                                        | [*operations.UpdateOrgQuotaRequestBody](../../models/operations/updateorgquotarequestbody.md) | :heavy_minus_sign:                                                                            | N/A                                                                                           |
| `opts`                                                                                        | [][operations.Option](../../models/operations/option.md)                                      | :heavy_minus_sign:                                                                            | The options for this request.                                                                 |

### Response

**[*operations.UpdateOrgQuotaResponse](../../models/operations/updateorgquotaresponse.md), error**

### Errors

| Error Type                                   | Status Code                                  | Content Type                                 |
| -------------------------------------------- | -------------------------------------------- | -------------------------------------------- |
| apierrors.UpdateOrgQuotaBadRequestError      | 400                                          | application/json                             |
| apierrors.UpdateOrgQuotaUnauthorizedError    | 401                                          | application/json                             |
| apierrors.UpdateOrgQuotaForbiddenError       | 403                                          | application/json                             |
| apierrors.UpdateOrgQuotaNotFoundError        | 404                                          | application/json                             |
| apierrors.UpdateOrgQuotaConflictError        | 409                                          | application/json                             |
| apierrors.UpdateOrgQuotaGoneError            | 410                                          | application/json                             |
| apierrors.UpdateOrgQuotaTooManyRequestsError | 429                                          | application/json                             |
| apierrors.APIError                           | 4XX, 5XX                                     | \*/\*                                        |

## GetRateLimit

Get an org's rate limit

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgRateLimit" method="get" path="/api/v1/authentication/orgs/{orgId}/rate-limit" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Orgs.GetRateLimit(ctx, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `orgID`                                                             | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetOrgRateLimitResponse](../../models/operations/getorgratelimitresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.GetOrgRateLimitBadRequestError      | 400                                           | application/json                              |
| apierrors.GetOrgRateLimitUnauthorizedError    | 401                                           | application/json                              |
| apierrors.GetOrgRateLimitForbiddenError       | 403                                           | application/json                              |
| apierrors.GetOrgRateLimitNotFoundError        | 404                                           | application/json                              |
| apierrors.GetOrgRateLimitConflictError        | 409                                           | application/json                              |
| apierrors.GetOrgRateLimitGoneError            | 410                                           | application/json                              |
| apierrors.GetOrgRateLimitTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## UpdateRateLimit

Set an org's rate limit (cluster-admin)

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgRateLimit" method="patch" path="/api/v1/authentication/orgs/{orgId}/rate-limit" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Orgs.UpdateRateLimit(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                             | Type                                                                                                  | Required                                                                                              | Description                                                                                           |
| ----------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                 | [context.Context](https://pkg.go.dev/context#Context)                                                 | :heavy_check_mark:                                                                                    | The context to use for the request.                                                                   |
| `orgID`                                                                                               | `string`                                                                                              | :heavy_check_mark:                                                                                    | N/A                                                                                                   |
| `xOnBehalfOf`                                                                                         | `*string`                                                                                             | :heavy_minus_sign:                                                                                    | Optional external end-user identifier forwarded by the API gateway.                                   |
| `body`                                                                                                | [*operations.UpdateOrgRateLimitRequestBody](../../models/operations/updateorgratelimitrequestbody.md) | :heavy_minus_sign:                                                                                    | N/A                                                                                                   |
| `opts`                                                                                                | [][operations.Option](../../models/operations/option.md)                                              | :heavy_minus_sign:                                                                                    | The options for this request.                                                                         |

### Response

**[*operations.UpdateOrgRateLimitResponse](../../models/operations/updateorgratelimitresponse.md), error**

### Errors

| Error Type                                       | Status Code                                      | Content Type                                     |
| ------------------------------------------------ | ------------------------------------------------ | ------------------------------------------------ |
| apierrors.UpdateOrgRateLimitBadRequestError      | 400                                              | application/json                                 |
| apierrors.UpdateOrgRateLimitUnauthorizedError    | 401                                              | application/json                                 |
| apierrors.UpdateOrgRateLimitForbiddenError       | 403                                              | application/json                                 |
| apierrors.UpdateOrgRateLimitNotFoundError        | 404                                              | application/json                                 |
| apierrors.UpdateOrgRateLimitConflictError        | 409                                              | application/json                                 |
| apierrors.UpdateOrgRateLimitGoneError            | 410                                              | application/json                                 |
| apierrors.UpdateOrgRateLimitTooManyRequestsError | 429                                              | application/json                                 |
| apierrors.APIError                               | 4XX, 5XX                                         | \*/\*                                            |

## GetInboundRules

Source-IP allowlist for the org's API keys. `available` mirrors the cluster's INBOUND_RULES_ENABLED flag. Rules are ordered by createdAt, then id.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgInboundRules" method="get" path="/api/v1/authentication/orgs/{orgId}/inbound-rules" -->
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

    res, err := s.Auth.Orgs.GetInboundRules(ctx, operations.GetOrgInboundRulesSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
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
| `security`                                                                                     | [operations.GetOrgInboundRulesSecurity](../../models/operations/getorginboundrulessecurity.md) | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.GetOrgInboundRulesResponse](../../models/operations/getorginboundrulesresponse.md), error**

### Errors

| Error Type                                       | Status Code                                      | Content Type                                     |
| ------------------------------------------------ | ------------------------------------------------ | ------------------------------------------------ |
| apierrors.GetOrgInboundRulesBadRequestError      | 400                                              | application/json                                 |
| apierrors.GetOrgInboundRulesUnauthorizedError    | 401                                              | application/json                                 |
| apierrors.GetOrgInboundRulesForbiddenError       | 403                                              | application/json                                 |
| apierrors.GetOrgInboundRulesNotFoundError        | 404                                              | application/json                                 |
| apierrors.GetOrgInboundRulesConflictError        | 409                                              | application/json                                 |
| apierrors.GetOrgInboundRulesGoneError            | 410                                              | application/json                                 |
| apierrors.GetOrgInboundRulesTooManyRequestsError | 429                                              | application/json                                 |
| apierrors.APIError                               | 4XX, 5XX                                         | \*/\*                                            |

## UpdateInboundRules

Replaces the whole policy atomically. Each cidr is normalized (bare 0.0.0.0 / :: mean /0, other bare addresses are /32 or /128, host bits are cleared); duplicates after normalization are a 400. A request carrying an Authorization header is refused with 403.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgInboundRules" method="put" path="/api/v1/authentication/orgs/{orgId}/inbound-rules" -->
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

    res, err := s.Auth.Orgs.UpdateInboundRules(ctx, operations.UpdateOrgInboundRulesSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", operations.UpdateOrgInboundRulesRequestBody{
        Enabled: false,
        Rules: []operations.RuleRequest{
            operations.RuleRequest{
                Cidr: "<value>",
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
| `security`                                                                                                 | [operations.UpdateOrgInboundRulesSecurity](../../models/operations/updateorginboundrulessecurity.md)       | :heavy_check_mark:                                                                                         | The security requirements to use for the request.                                                          |
| `orgID`                                                                                                    | `string`                                                                                                   | :heavy_check_mark:                                                                                         | N/A                                                                                                        |
| `body`                                                                                                     | [operations.UpdateOrgInboundRulesRequestBody](../../models/operations/updateorginboundrulesrequestbody.md) | :heavy_check_mark:                                                                                         | N/A                                                                                                        |
| `xOnBehalfOf`                                                                                              | `*string`                                                                                                  | :heavy_minus_sign:                                                                                         | Optional external end-user identifier forwarded by the API gateway.                                        |
| `opts`                                                                                                     | [][operations.Option](../../models/operations/option.md)                                                   | :heavy_minus_sign:                                                                                         | The options for this request.                                                                              |

### Response

**[*operations.UpdateOrgInboundRulesResponse](../../models/operations/updateorginboundrulesresponse.md), error**

### Errors

| Error Type                                          | Status Code                                         | Content Type                                        |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| apierrors.UpdateOrgInboundRulesBadRequestError      | 400                                                 | application/json                                    |
| apierrors.UpdateOrgInboundRulesUnauthorizedError    | 401                                                 | application/json                                    |
| apierrors.UpdateOrgInboundRulesForbiddenError       | 403                                                 | application/json                                    |
| apierrors.UpdateOrgInboundRulesNotFoundError        | 404                                                 | application/json                                    |
| apierrors.UpdateOrgInboundRulesConflictError        | 409                                                 | application/json                                    |
| apierrors.UpdateOrgInboundRulesGoneError            | 410                                                 | application/json                                    |
| apierrors.UpdateOrgInboundRulesTooManyRequestsError | 429                                                 | application/json                                    |
| apierrors.APIError                                  | 4XX, 5XX                                            | \*/\*                                               |

## GetEndUserIdentity

Whether the gateway refuses end users that callers name in the `X-On-Behalf-Of` header. Off by default.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgEndUserIdentity" method="get" path="/api/v1/authentication/orgs/{orgId}/end-user-identity" -->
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

    res, err := s.Auth.Orgs.GetEndUserIdentity(ctx, operations.GetOrgEndUserIdentitySecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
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

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `security`                                                                                           | [operations.GetOrgEndUserIdentitySecurity](../../models/operations/getorgenduseridentitysecurity.md) | :heavy_check_mark:                                                                                   | The security requirements to use for the request.                                                    |
| `orgID`                                                                                              | `string`                                                                                             | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `xOnBehalfOf`                                                                                        | `*string`                                                                                            | :heavy_minus_sign:                                                                                   | Optional external end-user identifier forwarded by the API gateway.                                  |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.GetOrgEndUserIdentityResponse](../../models/operations/getorgenduseridentityresponse.md), error**

### Errors

| Error Type                                          | Status Code                                         | Content Type                                        |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| apierrors.GetOrgEndUserIdentityBadRequestError      | 400                                                 | application/json                                    |
| apierrors.GetOrgEndUserIdentityUnauthorizedError    | 401                                                 | application/json                                    |
| apierrors.GetOrgEndUserIdentityForbiddenError       | 403                                                 | application/json                                    |
| apierrors.GetOrgEndUserIdentityNotFoundError        | 404                                                 | application/json                                    |
| apierrors.GetOrgEndUserIdentityConflictError        | 409                                                 | application/json                                    |
| apierrors.GetOrgEndUserIdentityGoneError            | 410                                                 | application/json                                    |
| apierrors.GetOrgEndUserIdentityTooManyRequestsError | 429                                                 | application/json                                    |
| apierrors.APIError                                  | 4XX, 5XX                                            | \*/\*                                               |

## UpdateEndUserIdentity

With `refuseOnBehalfOfHeader` on, an API-key request that carries `X-On-Behalf-Of` gets 403 `end_user_header_refused`, and only a signed short-lived token can name an end user. A change applies within about two minutes. A request carrying an Authorization header is refused with 403.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgEndUserIdentity" method="put" path="/api/v1/authentication/orgs/{orgId}/end-user-identity" -->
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

    res, err := s.Auth.Orgs.UpdateEndUserIdentity(ctx, operations.UpdateOrgEndUserIdentitySecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", operations.UpdateOrgEndUserIdentityRequestBody{
        RefuseOnBehalfOfHeader: false,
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

| Parameter                                                                                                        | Type                                                                                                             | Required                                                                                                         | Description                                                                                                      |
| ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                            | :heavy_check_mark:                                                                                               | The context to use for the request.                                                                              |
| `security`                                                                                                       | [operations.UpdateOrgEndUserIdentitySecurity](../../models/operations/updateorgenduseridentitysecurity.md)       | :heavy_check_mark:                                                                                               | The security requirements to use for the request.                                                                |
| `orgID`                                                                                                          | `string`                                                                                                         | :heavy_check_mark:                                                                                               | N/A                                                                                                              |
| `body`                                                                                                           | [operations.UpdateOrgEndUserIdentityRequestBody](../../models/operations/updateorgenduseridentityrequestbody.md) | :heavy_check_mark:                                                                                               | N/A                                                                                                              |
| `xOnBehalfOf`                                                                                                    | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                              |
| `opts`                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                         | :heavy_minus_sign:                                                                                               | The options for this request.                                                                                    |

### Response

**[*operations.UpdateOrgEndUserIdentityResponse](../../models/operations/updateorgenduseridentityresponse.md), error**

### Errors

| Error Type                                             | Status Code                                            | Content Type                                           |
| ------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------ |
| apierrors.UpdateOrgEndUserIdentityBadRequestError      | 400                                                    | application/json                                       |
| apierrors.UpdateOrgEndUserIdentityUnauthorizedError    | 401                                                    | application/json                                       |
| apierrors.UpdateOrgEndUserIdentityForbiddenError       | 403                                                    | application/json                                       |
| apierrors.UpdateOrgEndUserIdentityNotFoundError        | 404                                                    | application/json                                       |
| apierrors.UpdateOrgEndUserIdentityConflictError        | 409                                                    | application/json                                       |
| apierrors.UpdateOrgEndUserIdentityGoneError            | 410                                                    | application/json                                       |
| apierrors.UpdateOrgEndUserIdentityTooManyRequestsError | 429                                                    | application/json                                       |
| apierrors.APIError                                     | 4XX, 5XX                                               | \*/\*                                                  |

## GetServicedBy

`servicedBy` is the organization a cluster admin tagged as servicing this one; `servicedOrgs` are the organizations this one services, whose usage records its owners and admins may export. Cluster admins, or owners/admins of the org.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgServicedBy" method="get" path="/api/v1/authentication/orgs/{orgId}/serviced-by" -->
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

    res, err := s.Auth.Orgs.GetServicedBy(ctx, operations.GetOrgServicedBySecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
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

| Parameter                                                                                  | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `ctx`                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                      | :heavy_check_mark:                                                                         | The context to use for the request.                                                        |
| `security`                                                                                 | [operations.GetOrgServicedBySecurity](../../models/operations/getorgservicedbysecurity.md) | :heavy_check_mark:                                                                         | The security requirements to use for the request.                                          |
| `orgID`                                                                                    | `string`                                                                                   | :heavy_check_mark:                                                                         | N/A                                                                                        |
| `xOnBehalfOf`                                                                              | `*string`                                                                                  | :heavy_minus_sign:                                                                         | Optional external end-user identifier forwarded by the API gateway.                        |
| `opts`                                                                                     | [][operations.Option](../../models/operations/option.md)                                   | :heavy_minus_sign:                                                                         | The options for this request.                                                              |

### Response

**[*operations.GetOrgServicedByResponse](../../models/operations/getorgservicedbyresponse.md), error**

### Errors

| Error Type                                     | Status Code                                    | Content Type                                   |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| apierrors.GetOrgServicedByBadRequestError      | 400                                            | application/json                               |
| apierrors.GetOrgServicedByUnauthorizedError    | 401                                            | application/json                               |
| apierrors.GetOrgServicedByForbiddenError       | 403                                            | application/json                               |
| apierrors.GetOrgServicedByNotFoundError        | 404                                            | application/json                               |
| apierrors.GetOrgServicedByConflictError        | 409                                            | application/json                               |
| apierrors.GetOrgServicedByGoneError            | 410                                            | application/json                               |
| apierrors.GetOrgServicedByTooManyRequestsError | 429                                            | application/json                               |
| apierrors.APIError                             | 4XX, 5XX                                       | \*/\*                                          |

## UpdateServicedBy

An organization has at most one servicer, and the relation is not transitive. Setting requires both organizations to be active. The cluster organization may service others but cannot be serviced; `null` clears the tag.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgServicedBy" method="put" path="/api/v1/authentication/orgs/{orgId}/serviced-by" -->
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

    res, err := s.Auth.Orgs.UpdateServicedBy(ctx, operations.UpdateOrgServicedBySecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", operations.UpdateOrgServicedByRequestBody{
        ServicedByOrgID: nil,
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

| Parameter                                                                                              | Type                                                                                                   | Required                                                                                               | Description                                                                                            |
| ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                                  | :heavy_check_mark:                                                                                     | The context to use for the request.                                                                    |
| `security`                                                                                             | [operations.UpdateOrgServicedBySecurity](../../models/operations/updateorgservicedbysecurity.md)       | :heavy_check_mark:                                                                                     | The security requirements to use for the request.                                                      |
| `orgID`                                                                                                | `string`                                                                                               | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `body`                                                                                                 | [operations.UpdateOrgServicedByRequestBody](../../models/operations/updateorgservicedbyrequestbody.md) | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `xOnBehalfOf`                                                                                          | `*string`                                                                                              | :heavy_minus_sign:                                                                                     | Optional external end-user identifier forwarded by the API gateway.                                    |
| `opts`                                                                                                 | [][operations.Option](../../models/operations/option.md)                                               | :heavy_minus_sign:                                                                                     | The options for this request.                                                                          |

### Response

**[*operations.UpdateOrgServicedByResponse](../../models/operations/updateorgservicedbyresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.UpdateOrgServicedByBadRequestError      | 400                                               | application/json                                  |
| apierrors.UpdateOrgServicedByUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.UpdateOrgServicedByForbiddenError       | 403                                               | application/json                                  |
| apierrors.UpdateOrgServicedByNotFoundError        | 404                                               | application/json                                  |
| apierrors.UpdateOrgServicedByConflictError        | 409                                               | application/json                                  |
| apierrors.UpdateOrgServicedByGoneError            | 410                                               | application/json                                  |
| apierrors.UpdateOrgServicedByTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |