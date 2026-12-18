# Auth.Cluster

## Overview

### Available Operations

* [CreateInvite](#createinvite) - Create a cluster invitation
* [ListInvites](#listinvites) - List cluster invitations
* [UpdateInvite](#updateinvite) - Update a pending cluster invitation
* [RevokeInvite](#revokeinvite) - Revoke a cluster invitation
* [GetOrgDefaults](#getorgdefaults) - Get the default limits for new organizations
* [UpdateOrgDefaults](#updateorgdefaults) - Set the default limits for new organizations
* [CreateOrg](#createorg) - Create an empty organization
* [ListOrgs](#listorgs) - List all organizations
* [GetOrg](#getorg) - Get an organization
* [DeleteOrg](#deleteorg) - Soft-delete an organization and schedule its purge
* [AddOrgMember](#addorgmember) - Add an organization member as Cluster admin
* [InviteOrgMembers](#inviteorgmembers) - Invite members on behalf of an organization
* [SuspendOrg](#suspendorg) - Suspend an organization
* [UnsuspendOrg](#unsuspendorg) - Unsuspend an organization
* [RequestOwnerKeyRecovery](#requestownerkeyrecovery) - Request an org owner-key recovery
* [ListOwnerKeyRecoveries](#listownerkeyrecoveries) - List owner-key recovery requests
* [GetOwnerKeyRecovery](#getownerkeyrecovery) - Get an owner-key recovery request
* [ApproveOwnerKeyRecovery](#approveownerkeyrecovery) - Approve an owner-key recovery
* [RejectOwnerKeyRecovery](#rejectownerkeyrecovery) - Reject an owner-key recovery
* [ListApps](#listapps) - List org-registered OAuth apps for review
* [GetApp](#getapp) - Get an org-registered OAuth app
* [ApproveApp](#approveapp) - Approve an OAuth app
* [RejectApp](#rejectapp) - Reject an OAuth app
* [SuspendApp](#suspendapp) - Suspend an OAuth app
* [UnsuspendApp](#unsuspendapp) - Reinstate a suspended OAuth app
* [DeleteApp](#deleteapp) - Delete an org-registered OAuth app
* [InviteInfo](#inviteinfo) - Read cluster-invite info (public)
* [AcceptInvite](#acceptinvite) - Accept a cluster invitation (public)

## CreateInvite

Issue a one-shot invite that provisions a new org on acceptance. Email-bound invites can be accepted headless (passwordless + issueApiKey). A seedQuota, seedTokenQuota or seedBudget that is left out takes the cluster default for new organizations; the response shows the policy the invitation stored.

### Example Usage

<!-- UsageSnippet language="go" operationID="createClusterInvite" method="post" path="/api/v1/authentication/admin/cluster/invitations" -->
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

    res, err := s.Auth.Cluster.CreateInvite(ctx, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                               | Type                                                                                                    | Required                                                                                                | Description                                                                                             |
| ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                   | [context.Context](https://pkg.go.dev/context#Context)                                                   | :heavy_check_mark:                                                                                      | The context to use for the request.                                                                     |
| `xOnBehalfOf`                                                                                           | `*string`                                                                                               | :heavy_minus_sign:                                                                                      | Optional external end-user identifier forwarded by the API gateway.                                     |
| `body`                                                                                                  | [*operations.CreateClusterInviteRequestBody](../../models/operations/createclusterinviterequestbody.md) | :heavy_minus_sign:                                                                                      | N/A                                                                                                     |
| `opts`                                                                                                  | [][operations.Option](../../models/operations/option.md)                                                | :heavy_minus_sign:                                                                                      | The options for this request.                                                                           |

### Response

**[*operations.CreateClusterInviteResponse](../../models/operations/createclusterinviteresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.CreateClusterInviteBadRequestError      | 400                                               | application/json                                  |
| apierrors.CreateClusterInviteUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.CreateClusterInviteForbiddenError       | 403                                               | application/json                                  |
| apierrors.CreateClusterInviteNotFoundError        | 404                                               | application/json                                  |
| apierrors.CreateClusterInviteConflictError        | 409                                               | application/json                                  |
| apierrors.CreateClusterInviteGoneError            | 410                                               | application/json                                  |
| apierrors.CreateClusterInviteTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## ListInvites

List cluster invitations

### Example Usage

<!-- UsageSnippet language="go" operationID="listClusterInvites" method="get" path="/api/v1/authentication/admin/cluster/invitations" -->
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

    res, err := s.Auth.Cluster.ListInvites(ctx, nil)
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
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.ListClusterInvitesResponse](../../models/operations/listclusterinvitesresponse.md), error**

### Errors

| Error Type                                       | Status Code                                      | Content Type                                     |
| ------------------------------------------------ | ------------------------------------------------ | ------------------------------------------------ |
| apierrors.ListClusterInvitesBadRequestError      | 400                                              | application/json                                 |
| apierrors.ListClusterInvitesUnauthorizedError    | 401                                              | application/json                                 |
| apierrors.ListClusterInvitesForbiddenError       | 403                                              | application/json                                 |
| apierrors.ListClusterInvitesNotFoundError        | 404                                              | application/json                                 |
| apierrors.ListClusterInvitesConflictError        | 409                                              | application/json                                 |
| apierrors.ListClusterInvitesGoneError            | 410                                              | application/json                                 |
| apierrors.ListClusterInvitesTooManyRequestsError | 429                                              | application/json                                 |
| apierrors.APIError                               | 4XX, 5XX                                         | \*/\*                                            |

## UpdateInvite

Extend the expiry or atomically replace the available-model, API-quota, or compute policy of an unclaimed, unexpired invitation. Omitted top-level fields are preserved.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateClusterInvite" method="patch" path="/api/v1/authentication/admin/cluster/invitations/{id}" -->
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

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Cluster.UpdateInvite(ctx, "<id>", operations.UpdateClusterInviteRequestBody{}, nil)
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
| `id`                                                                                                   | `string`                                                                                               | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `body`                                                                                                 | [operations.UpdateClusterInviteRequestBody](../../models/operations/updateclusterinviterequestbody.md) | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `xOnBehalfOf`                                                                                          | `*string`                                                                                              | :heavy_minus_sign:                                                                                     | Optional external end-user identifier forwarded by the API gateway.                                    |
| `opts`                                                                                                 | [][operations.Option](../../models/operations/option.md)                                               | :heavy_minus_sign:                                                                                     | The options for this request.                                                                          |

### Response

**[*operations.UpdateClusterInviteResponse](../../models/operations/updateclusterinviteresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.UpdateClusterInviteBadRequestError      | 400                                               | application/json                                  |
| apierrors.UpdateClusterInviteUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.UpdateClusterInviteForbiddenError       | 403                                               | application/json                                  |
| apierrors.UpdateClusterInviteNotFoundError        | 404                                               | application/json                                  |
| apierrors.UpdateClusterInviteConflictError        | 409                                               | application/json                                  |
| apierrors.UpdateClusterInviteGoneError            | 410                                               | application/json                                  |
| apierrors.UpdateClusterInviteTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## RevokeInvite

Revoke a cluster invitation

### Example Usage

<!-- UsageSnippet language="go" operationID="revokeClusterInvite" method="delete" path="/api/v1/authentication/admin/cluster/invitations/{id}" -->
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

    res, err := s.Auth.Cluster.RevokeInvite(ctx, "<id>", nil)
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
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.RevokeClusterInviteResponse](../../models/operations/revokeclusterinviteresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.RevokeClusterInviteBadRequestError      | 400                                               | application/json                                  |
| apierrors.RevokeClusterInviteUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.RevokeClusterInviteForbiddenError       | 403                                               | application/json                                  |
| apierrors.RevokeClusterInviteNotFoundError        | 404                                               | application/json                                  |
| apierrors.RevokeClusterInviteConflictError        | 409                                               | application/json                                  |
| apierrors.RevokeClusterInviteGoneError            | 410                                               | application/json                                  |
| apierrors.RevokeClusterInviteTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## GetOrgDefaults

Returns the request quota, token quota and spend limit a new organization starts with. Requires read:cluster. A cluster that never set a default returns that policy disabled, with updatedAt null.

### Example Usage

<!-- UsageSnippet language="go" operationID="getClusterOrgDefaults" method="get" path="/api/v1/authentication/admin/cluster/org-defaults" -->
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

    res, err := s.Auth.Cluster.GetOrgDefaults(ctx, nil)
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
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetClusterOrgDefaultsResponse](../../models/operations/getclusterorgdefaultsresponse.md), error**

### Errors

| Error Type                                          | Status Code                                         | Content Type                                        |
| --------------------------------------------------- | --------------------------------------------------- | --------------------------------------------------- |
| apierrors.GetClusterOrgDefaultsBadRequestError      | 400                                                 | application/json                                    |
| apierrors.GetClusterOrgDefaultsUnauthorizedError    | 401                                                 | application/json                                    |
| apierrors.GetClusterOrgDefaultsForbiddenError       | 403                                                 | application/json                                    |
| apierrors.GetClusterOrgDefaultsNotFoundError        | 404                                                 | application/json                                    |
| apierrors.GetClusterOrgDefaultsConflictError        | 409                                                 | application/json                                    |
| apierrors.GetClusterOrgDefaultsGoneError            | 410                                                 | application/json                                    |
| apierrors.GetClusterOrgDefaultsTooManyRequestsError | 429                                                 | application/json                                    |
| apierrors.APIError                                  | 4XX, 5XX                                            | \*/\*                                               |

## UpdateOrgDefaults

Sets the request quota, token quota and spend limit a new organization starts with. Requires write:cluster. A cluster invitation created without seedQuota, seedTokenQuota or seedBudget takes the default for it, and an organization created with the create-organization endpoint takes all three. A policy set on the invitation wins, also when it is disabled. Existing organizations and invitations that already exist do not change.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateClusterOrgDefaults" method="patch" path="/api/v1/authentication/admin/cluster/org-defaults" -->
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

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Cluster.UpdateOrgDefaults(ctx, operations.UpdateClusterOrgDefaultsRequestBody{}, nil)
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
| `body`                                                                                                           | [operations.UpdateClusterOrgDefaultsRequestBody](../../models/operations/updateclusterorgdefaultsrequestbody.md) | :heavy_check_mark:                                                                                               | N/A                                                                                                              |
| `xOnBehalfOf`                                                                                                    | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                              |
| `opts`                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                         | :heavy_minus_sign:                                                                                               | The options for this request.                                                                                    |

### Response

**[*operations.UpdateClusterOrgDefaultsResponse](../../models/operations/updateclusterorgdefaultsresponse.md), error**

### Errors

| Error Type                                             | Status Code                                            | Content Type                                           |
| ------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------ |
| apierrors.UpdateClusterOrgDefaultsBadRequestError      | 400                                                    | application/json                                       |
| apierrors.UpdateClusterOrgDefaultsUnauthorizedError    | 401                                                    | application/json                                       |
| apierrors.UpdateClusterOrgDefaultsForbiddenError       | 403                                                    | application/json                                       |
| apierrors.UpdateClusterOrgDefaultsNotFoundError        | 404                                                    | application/json                                       |
| apierrors.UpdateClusterOrgDefaultsConflictError        | 409                                                    | application/json                                       |
| apierrors.UpdateClusterOrgDefaultsGoneError            | 410                                                    | application/json                                       |
| apierrors.UpdateClusterOrgDefaultsTooManyRequestsError | 429                                                    | application/json                                       |
| apierrors.APIError                                     | 4XX, 5XX                                               | \*/\*                                                  |

## CreateOrg

Requires a current human Cluster owner/admin or an administrative service account bound to Cluster, plus write:cluster for delegated credentials. Browser writes require a live uncached session and trusted Origin. orgName and orgSlug are both required. Creates an active organization with zero users and an empty Default team. No logo input, owner, invitation, email, API key or browser session is required or created. The logo remains null and can be configured later. The organization starts with no model grants, the cluster default guardrails and the cluster default limits for new organizations (request quota, token quota and spend limit); guardrails and limits must be confirmed before creation commits. Duplicate slugs return 409 and reserved slugs return 400. Use the separate add-member endpoint to enroll members or the first administrator later. Invitation-based onboarding remains available at the cluster invitation endpoint.

### Example Usage

<!-- UsageSnippet language="go" operationID="createClusterOrg" method="post" path="/api/v1/authentication/admin/cluster/orgs" -->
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

    res, err := s.Auth.Cluster.CreateOrg(ctx, operations.CreateClusterOrgSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, operations.CreateClusterOrgRequestBody{
        OrgName: "<value>",
        OrgSlug: "<value>",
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

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `security`                                                                                       | [operations.CreateClusterOrgSecurity](../../models/operations/createclusterorgsecurity.md)       | :heavy_check_mark:                                                                               | The security requirements to use for the request.                                                |
| `body`                                                                                           | [operations.CreateClusterOrgRequestBody](../../models/operations/createclusterorgrequestbody.md) | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `xOnBehalfOf`                                                                                    | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional external end-user identifier forwarded by the API gateway.                              |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.CreateClusterOrgResponse](../../models/operations/createclusterorgresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.CreateClusterOrgBadRequestError         | 400                                               | application/json                                  |
| apierrors.CreateClusterOrgUnauthorizedError       | 401                                               | application/json                                  |
| apierrors.CreateClusterOrgForbiddenError          | 403                                               | application/json                                  |
| apierrors.CreateClusterOrgNotFoundError           | 404                                               | application/json                                  |
| apierrors.CreateClusterOrgConflictError           | 409                                               | application/json                                  |
| apierrors.CreateClusterOrgGoneError               | 410                                               | application/json                                  |
| apierrors.CreateClusterOrgTooManyRequestsError    | 429                                               | application/json                                  |
| apierrors.CreateClusterOrgServiceUnavailableError | 503                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## ListOrgs

List all organizations

### Example Usage

<!-- UsageSnippet language="go" operationID="listClusterOrgs" method="get" path="/api/v1/authentication/admin/cluster/orgs" -->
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

    res, err := s.Auth.Cluster.ListOrgs(ctx, nil)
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
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.ListClusterOrgsResponse](../../models/operations/listclusterorgsresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.ListClusterOrgsBadRequestError      | 400                                           | application/json                              |
| apierrors.ListClusterOrgsUnauthorizedError    | 401                                           | application/json                              |
| apierrors.ListClusterOrgsForbiddenError       | 403                                           | application/json                              |
| apierrors.ListClusterOrgsNotFoundError        | 404                                           | application/json                              |
| apierrors.ListClusterOrgsConflictError        | 409                                           | application/json                              |
| apierrors.ListClusterOrgsGoneError            | 410                                           | application/json                              |
| apierrors.ListClusterOrgsTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## GetOrg

Get an organization

### Example Usage

<!-- UsageSnippet language="go" operationID="getClusterOrg" method="get" path="/api/v1/authentication/admin/cluster/orgs/{id}" -->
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

    res, err := s.Auth.Cluster.GetOrg(ctx, "<id>", nil)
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
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetClusterOrgResponse](../../models/operations/getclusterorgresponse.md), error**

### Errors

| Error Type                                  | Status Code                                 | Content Type                                |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| apierrors.GetClusterOrgBadRequestError      | 400                                         | application/json                            |
| apierrors.GetClusterOrgUnauthorizedError    | 401                                         | application/json                            |
| apierrors.GetClusterOrgForbiddenError       | 403                                         | application/json                            |
| apierrors.GetClusterOrgNotFoundError        | 404                                         | application/json                            |
| apierrors.GetClusterOrgConflictError        | 409                                         | application/json                            |
| apierrors.GetClusterOrgGoneError            | 410                                         | application/json                            |
| apierrors.GetClusterOrgTooManyRequestsError | 429                                         | application/json                            |
| apierrors.APIError                          | 4XX, 5XX                                    | \*/\*                                       |

## DeleteOrg

Marks the organization deleted, closes its billing and asks Dory to hard-delete its data after the purge grace period (`purgeAfter`). The delete commits even when billing or Dory cannot be reached: `scheduling` reports each call, and repeating the delete resubmits them.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteClusterOrg" method="delete" path="/api/v1/authentication/admin/cluster/orgs/{id}" -->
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

    res, err := s.Auth.Cluster.DeleteOrg(ctx, "<id>", nil)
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
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.DeleteClusterOrgResponse](../../models/operations/deleteclusterorgresponse.md), error**

### Errors

| Error Type                                     | Status Code                                    | Content Type                                   |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| apierrors.DeleteClusterOrgBadRequestError      | 400                                            | application/json                               |
| apierrors.DeleteClusterOrgUnauthorizedError    | 401                                            | application/json                               |
| apierrors.DeleteClusterOrgForbiddenError       | 403                                            | application/json                               |
| apierrors.DeleteClusterOrgNotFoundError        | 404                                            | application/json                               |
| apierrors.DeleteClusterOrgConflictError        | 409                                            | application/json                               |
| apierrors.DeleteClusterOrgGoneError            | 410                                            | application/json                               |
| apierrors.DeleteClusterOrgTooManyRequestsError | 429                                            | application/json                               |
| apierrors.APIError                             | 4XX, 5XX                                       | \*/\*                                          |

## AddOrgMember

Requires a current human Cluster owner/admin or an administrative service account bound to Cluster, plus write:cluster for delegated credentials. Browser writes require a live uncached session and trusted Origin. Adds a member or administrator to an active tenant without joining that organization or switching the caller's session. Can enroll the first administrator of an empty organization. The target cannot be Cluster. An unknown email creates a passwordless human account with unverified email. Existing users keep their profile and verification state. The user joins the default team. No invitation, acceptance, email, password, API key or browser session is created. Role defaults to member; admin is also supported. Existing members return already_member with no role change. Directory-managed accounts and conflicting pending invitation roles or teams are protected. Optional name applies only to new accounts and defaults to the email local part.

### Example Usage

<!-- UsageSnippet language="go" operationID="addClusterOrgMember" method="post" path="/api/v1/authentication/admin/cluster/orgs/{id}/members" -->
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

    res, err := s.Auth.Cluster.AddOrgMember(ctx, operations.AddClusterOrgMemberSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", operations.AddClusterOrgMemberRequestBody{
        Email: "Robb.Morissette57@yahoo.com",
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

| Parameter                                                                                              | Type                                                                                                   | Required                                                                                               | Description                                                                                            |
| ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                                  | :heavy_check_mark:                                                                                     | The context to use for the request.                                                                    |
| `security`                                                                                             | [operations.AddClusterOrgMemberSecurity](../../models/operations/addclusterorgmembersecurity.md)       | :heavy_check_mark:                                                                                     | The security requirements to use for the request.                                                      |
| `id`                                                                                                   | `string`                                                                                               | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `body`                                                                                                 | [operations.AddClusterOrgMemberRequestBody](../../models/operations/addclusterorgmemberrequestbody.md) | :heavy_check_mark:                                                                                     | N/A                                                                                                    |
| `xOnBehalfOf`                                                                                          | `*string`                                                                                              | :heavy_minus_sign:                                                                                     | Optional external end-user identifier forwarded by the API gateway.                                    |
| `opts`                                                                                                 | [][operations.Option](../../models/operations/option.md)                                               | :heavy_minus_sign:                                                                                     | The options for this request.                                                                          |

### Response

**[*operations.AddClusterOrgMemberResponse](../../models/operations/addclusterorgmemberresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.AddClusterOrgMemberBadRequestError      | 400                                               | application/json                                  |
| apierrors.AddClusterOrgMemberUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.AddClusterOrgMemberForbiddenError       | 403                                               | application/json                                  |
| apierrors.AddClusterOrgMemberNotFoundError        | 404                                               | application/json                                  |
| apierrors.AddClusterOrgMemberConflictError        | 409                                               | application/json                                  |
| apierrors.AddClusterOrgMemberGoneError            | 410                                               | application/json                                  |
| apierrors.AddClusterOrgMemberTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## InviteOrgMembers

Requires a Cluster owner/admin session with Cluster active and a trusted Origin, or an API key bound to an administrative Cluster service account with write:cluster. Service-account keys do not require Origin. The target must be active and cannot be Cluster. Sends up to 20 organization invitations without switching the admin's session or joining the target organization. Each row accepts role member or admin, defaulting to member; owner and custom roles are not supported. New invitations include the target's oldest team when one exists. Results follow input order; invalid emails, duplicates, existing members, pending invitations, and delivery failures are reported per row. An existing pending invitation must match the requested role, including when resend is false. An explicit resend reuses a matching pending invitation with no team or the target's oldest team, preserving its inviter, role, and team. Invitation expiry is 48 hours; at most 100 unexpired pending invitations are allowed per organization.

### Example Usage

<!-- UsageSnippet language="go" operationID="inviteClusterOrgMembers" method="post" path="/api/v1/authentication/admin/cluster/orgs/{id}/invitations" -->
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

    res, err := s.Auth.Cluster.InviteOrgMembers(ctx, operations.InviteClusterOrgMembersSecurity{
        BearerAuth: mka1.Pointer("<YOUR_BEARER_TOKEN_HERE>"),
    }, "<id>", operations.InviteClusterOrgMembersRequestBody{
        Invitations: []operations.InviteClusterOrgMembersInvitation{
            operations.InviteClusterOrgMembersInvitation{
                Email: "Aurelio1@yahoo.com",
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

| Parameter                                                                                                      | Type                                                                                                           | Required                                                                                                       | Description                                                                                                    |
| -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                                          | :heavy_check_mark:                                                                                             | The context to use for the request.                                                                            |
| `security`                                                                                                     | [operations.InviteClusterOrgMembersSecurity](../../models/operations/inviteclusterorgmemberssecurity.md)       | :heavy_check_mark:                                                                                             | The security requirements to use for the request.                                                              |
| `id`                                                                                                           | `string`                                                                                                       | :heavy_check_mark:                                                                                             | N/A                                                                                                            |
| `body`                                                                                                         | [operations.InviteClusterOrgMembersRequestBody](../../models/operations/inviteclusterorgmembersrequestbody.md) | :heavy_check_mark:                                                                                             | N/A                                                                                                            |
| `xOnBehalfOf`                                                                                                  | `*string`                                                                                                      | :heavy_minus_sign:                                                                                             | Optional external end-user identifier forwarded by the API gateway.                                            |
| `opts`                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                       | :heavy_minus_sign:                                                                                             | The options for this request.                                                                                  |

### Response

**[*operations.InviteClusterOrgMembersResponse](../../models/operations/inviteclusterorgmembersresponse.md), error**

### Errors

| Error Type                                            | Status Code                                           | Content Type                                          |
| ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- |
| apierrors.InviteClusterOrgMembersBadRequestError      | 400                                                   | application/json                                      |
| apierrors.InviteClusterOrgMembersUnauthorizedError    | 401                                                   | application/json                                      |
| apierrors.InviteClusterOrgMembersForbiddenError       | 403                                                   | application/json                                      |
| apierrors.InviteClusterOrgMembersNotFoundError        | 404                                                   | application/json                                      |
| apierrors.InviteClusterOrgMembersConflictError        | 409                                                   | application/json                                      |
| apierrors.InviteClusterOrgMembersGoneError            | 410                                                   | application/json                                      |
| apierrors.InviteClusterOrgMembersTooManyRequestsError | 429                                                   | application/json                                      |
| apierrors.APIError                                    | 4XX, 5XX                                              | \*/\*                                                 |

## SuspendOrg

Suspend an organization

### Example Usage

<!-- UsageSnippet language="go" operationID="suspendClusterOrg" method="post" path="/api/v1/authentication/admin/cluster/orgs/{id}/suspend" -->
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

    res, err := s.Auth.Cluster.SuspendOrg(ctx, "<id>", nil)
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
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.SuspendClusterOrgResponse](../../models/operations/suspendclusterorgresponse.md), error**

### Errors

| Error Type                                      | Status Code                                     | Content Type                                    |
| ----------------------------------------------- | ----------------------------------------------- | ----------------------------------------------- |
| apierrors.SuspendClusterOrgBadRequestError      | 400                                             | application/json                                |
| apierrors.SuspendClusterOrgUnauthorizedError    | 401                                             | application/json                                |
| apierrors.SuspendClusterOrgForbiddenError       | 403                                             | application/json                                |
| apierrors.SuspendClusterOrgNotFoundError        | 404                                             | application/json                                |
| apierrors.SuspendClusterOrgConflictError        | 409                                             | application/json                                |
| apierrors.SuspendClusterOrgGoneError            | 410                                             | application/json                                |
| apierrors.SuspendClusterOrgTooManyRequestsError | 429                                             | application/json                                |
| apierrors.APIError                              | 4XX, 5XX                                        | \*/\*                                           |

## UnsuspendOrg

Unsuspend an organization

### Example Usage

<!-- UsageSnippet language="go" operationID="unsuspendClusterOrg" method="post" path="/api/v1/authentication/admin/cluster/orgs/{id}/unsuspend" -->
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

    res, err := s.Auth.Cluster.UnsuspendOrg(ctx, "<id>", nil)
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
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.UnsuspendClusterOrgResponse](../../models/operations/unsuspendclusterorgresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.UnsuspendClusterOrgBadRequestError      | 400                                               | application/json                                  |
| apierrors.UnsuspendClusterOrgUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.UnsuspendClusterOrgForbiddenError       | 403                                               | application/json                                  |
| apierrors.UnsuspendClusterOrgNotFoundError        | 404                                               | application/json                                  |
| apierrors.UnsuspendClusterOrgConflictError        | 409                                               | application/json                                  |
| apierrors.UnsuspendClusterOrgGoneError            | 410                                               | application/json                                  |
| apierrors.UnsuspendClusterOrgTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## RequestOwnerKeyRecovery

Open a request to re-issue an owner key for an org whose credential was lost. Mints nothing: a different cluster admin must approve it, and every other cluster admin is emailed. Cluster-admin only (`write:cluster`). Defaults to the org's oldest human owner and oldest team; `userId` / `teamId` override. Expires after 24 hours; an org has at most one pending request.

### Example Usage

<!-- UsageSnippet language="go" operationID="requestOwnerKeyRecovery" method="post" path="/api/v1/authentication/admin/cluster/orgs/{id}/owner-key" -->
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

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Cluster.RequestOwnerKeyRecovery(ctx, "<id>", operations.RequestOwnerKeyRecoveryRequestBody{
        Reason: "<value>",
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

| Parameter                                                                                                      | Type                                                                                                           | Required                                                                                                       | Description                                                                                                    |
| -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                                          | :heavy_check_mark:                                                                                             | The context to use for the request.                                                                            |
| `id`                                                                                                           | `string`                                                                                                       | :heavy_check_mark:                                                                                             | N/A                                                                                                            |
| `body`                                                                                                         | [operations.RequestOwnerKeyRecoveryRequestBody](../../models/operations/requestownerkeyrecoveryrequestbody.md) | :heavy_check_mark:                                                                                             | N/A                                                                                                            |
| `xOnBehalfOf`                                                                                                  | `*string`                                                                                                      | :heavy_minus_sign:                                                                                             | Optional external end-user identifier forwarded by the API gateway.                                            |
| `opts`                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                       | :heavy_minus_sign:                                                                                             | The options for this request.                                                                                  |

### Response

**[*operations.RequestOwnerKeyRecoveryResponse](../../models/operations/requestownerkeyrecoveryresponse.md), error**

### Errors

| Error Type                                            | Status Code                                           | Content Type                                          |
| ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- |
| apierrors.RequestOwnerKeyRecoveryBadRequestError      | 400                                                   | application/json                                      |
| apierrors.RequestOwnerKeyRecoveryUnauthorizedError    | 401                                                   | application/json                                      |
| apierrors.RequestOwnerKeyRecoveryForbiddenError       | 403                                                   | application/json                                      |
| apierrors.RequestOwnerKeyRecoveryNotFoundError        | 404                                                   | application/json                                      |
| apierrors.RequestOwnerKeyRecoveryConflictError        | 409                                                   | application/json                                      |
| apierrors.RequestOwnerKeyRecoveryGoneError            | 410                                                   | application/json                                      |
| apierrors.RequestOwnerKeyRecoveryTooManyRequestsError | 429                                                   | application/json                                      |
| apierrors.APIError                                    | 4XX, 5XX                                              | \*/\*                                                 |

## ListOwnerKeyRecoveries

Newest first. Cluster-admin only (`read:cluster`).

### Example Usage

<!-- UsageSnippet language="go" operationID="listOwnerKeyRecoveries" method="get" path="/api/v1/authentication/admin/cluster/owner-key-recoveries" -->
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

    res, err := s.Auth.Cluster.ListOwnerKeyRecoveries(ctx, nil, nil)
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
| `status`                                                            | `*string`                                                           | :heavy_minus_sign:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.ListOwnerKeyRecoveriesResponse](../../models/operations/listownerkeyrecoveriesresponse.md), error**

### Errors

| Error Type                                           | Status Code                                          | Content Type                                         |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| apierrors.ListOwnerKeyRecoveriesBadRequestError      | 400                                                  | application/json                                     |
| apierrors.ListOwnerKeyRecoveriesUnauthorizedError    | 401                                                  | application/json                                     |
| apierrors.ListOwnerKeyRecoveriesForbiddenError       | 403                                                  | application/json                                     |
| apierrors.ListOwnerKeyRecoveriesNotFoundError        | 404                                                  | application/json                                     |
| apierrors.ListOwnerKeyRecoveriesConflictError        | 409                                                  | application/json                                     |
| apierrors.ListOwnerKeyRecoveriesGoneError            | 410                                                  | application/json                                     |
| apierrors.ListOwnerKeyRecoveriesTooManyRequestsError | 429                                                  | application/json                                     |
| apierrors.APIError                                   | 4XX, 5XX                                             | \*/\*                                                |

## GetOwnerKeyRecovery

Cluster-admin only (`read:cluster`).

### Example Usage

<!-- UsageSnippet language="go" operationID="getOwnerKeyRecovery" method="get" path="/api/v1/authentication/admin/cluster/owner-key-recoveries/{id}" -->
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

    res, err := s.Auth.Cluster.GetOwnerKeyRecovery(ctx, "<id>", nil)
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
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetOwnerKeyRecoveryResponse](../../models/operations/getownerkeyrecoveryresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.GetOwnerKeyRecoveryBadRequestError      | 400                                               | application/json                                  |
| apierrors.GetOwnerKeyRecoveryUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.GetOwnerKeyRecoveryForbiddenError       | 403                                               | application/json                                  |
| apierrors.GetOwnerKeyRecoveryNotFoundError        | 404                                               | application/json                                  |
| apierrors.GetOwnerKeyRecoveryConflictError        | 409                                               | application/json                                  |
| apierrors.GetOwnerKeyRecoveryGoneError            | 410                                               | application/json                                  |
| apierrors.GetOwnerKeyRecoveryTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## ApproveOwnerKeyRecovery

Mint the owner key and mark the request approved. Needs a cluster admin's signed-in session; API keys are refused. The requester, and anyone who joined the Cluster org after the request was made, cannot approve. `token` is the per-recipient token from the approval email; when present it must belong to the caller.

### Example Usage

<!-- UsageSnippet language="go" operationID="approveOwnerKeyRecovery" method="post" path="/api/v1/authentication/admin/cluster/owner-key-recoveries/{id}/approve" -->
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

    res, err := s.Auth.Cluster.ApproveOwnerKeyRecovery(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                       | Type                                                                                                            | Required                                                                                                        | Description                                                                                                     |
| --------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                           | [context.Context](https://pkg.go.dev/context#Context)                                                           | :heavy_check_mark:                                                                                              | The context to use for the request.                                                                             |
| `id`                                                                                                            | `string`                                                                                                        | :heavy_check_mark:                                                                                              | N/A                                                                                                             |
| `xOnBehalfOf`                                                                                                   | `*string`                                                                                                       | :heavy_minus_sign:                                                                                              | Optional external end-user identifier forwarded by the API gateway.                                             |
| `body`                                                                                                          | [*operations.ApproveOwnerKeyRecoveryRequestBody](../../models/operations/approveownerkeyrecoveryrequestbody.md) | :heavy_minus_sign:                                                                                              | N/A                                                                                                             |
| `opts`                                                                                                          | [][operations.Option](../../models/operations/option.md)                                                        | :heavy_minus_sign:                                                                                              | The options for this request.                                                                                   |

### Response

**[*operations.ApproveOwnerKeyRecoveryResponse](../../models/operations/approveownerkeyrecoveryresponse.md), error**

### Errors

| Error Type                                            | Status Code                                           | Content Type                                          |
| ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- |
| apierrors.ApproveOwnerKeyRecoveryBadRequestError      | 400                                                   | application/json                                      |
| apierrors.ApproveOwnerKeyRecoveryUnauthorizedError    | 401                                                   | application/json                                      |
| apierrors.ApproveOwnerKeyRecoveryForbiddenError       | 403                                                   | application/json                                      |
| apierrors.ApproveOwnerKeyRecoveryNotFoundError        | 404                                                   | application/json                                      |
| apierrors.ApproveOwnerKeyRecoveryConflictError        | 409                                                   | application/json                                      |
| apierrors.ApproveOwnerKeyRecoveryGoneError            | 410                                                   | application/json                                      |
| apierrors.ApproveOwnerKeyRecoveryTooManyRequestsError | 429                                                   | application/json                                      |
| apierrors.APIError                                    | 4XX, 5XX                                              | \*/\*                                                 |

## RejectOwnerKeyRecovery

Any cluster admin may reject a pending request; the requester rejecting it cancels it. Cluster-admin only (`write:cluster`).

### Example Usage

<!-- UsageSnippet language="go" operationID="rejectOwnerKeyRecovery" method="post" path="/api/v1/authentication/admin/cluster/owner-key-recoveries/{id}/reject" -->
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

    res, err := s.Auth.Cluster.RejectOwnerKeyRecovery(ctx, "<id>", nil)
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
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.RejectOwnerKeyRecoveryResponse](../../models/operations/rejectownerkeyrecoveryresponse.md), error**

### Errors

| Error Type                                           | Status Code                                          | Content Type                                         |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| apierrors.RejectOwnerKeyRecoveryBadRequestError      | 400                                                  | application/json                                     |
| apierrors.RejectOwnerKeyRecoveryUnauthorizedError    | 401                                                  | application/json                                     |
| apierrors.RejectOwnerKeyRecoveryForbiddenError       | 403                                                  | application/json                                     |
| apierrors.RejectOwnerKeyRecoveryNotFoundError        | 404                                                  | application/json                                     |
| apierrors.RejectOwnerKeyRecoveryConflictError        | 409                                                  | application/json                                     |
| apierrors.RejectOwnerKeyRecoveryGoneError            | 410                                                  | application/json                                     |
| apierrors.RejectOwnerKeyRecoveryTooManyRequestsError | 429                                                  | application/json                                     |
| apierrors.APIError                                   | 4XX, 5XX                                             | \*/\*                                                |

## ListApps

Cluster owners/admins on a browser session. Newest first; filter with `status`.

### Example Usage

<!-- UsageSnippet language="go" operationID="listClusterApps" method="get" path="/api/v1/authentication/admin/cluster/apps" -->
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

    res, err := s.Auth.Cluster.ListApps(ctx, operations.ListClusterAppsSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, nil, nil)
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
| `security`                                                                               | [operations.ListClusterAppsSecurity](../../models/operations/listclusterappssecurity.md) | :heavy_check_mark:                                                                       | The security requirements to use for the request.                                        |
| `status`                                                                                 | `*string`                                                                                | :heavy_minus_sign:                                                                       | N/A                                                                                      |
| `xOnBehalfOf`                                                                            | `*string`                                                                                | :heavy_minus_sign:                                                                       | Optional external end-user identifier forwarded by the API gateway.                      |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.ListClusterAppsResponse](../../models/operations/listclusterappsresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.ListClusterAppsBadRequestError      | 400                                           | application/json                              |
| apierrors.ListClusterAppsUnauthorizedError    | 401                                           | application/json                              |
| apierrors.ListClusterAppsForbiddenError       | 403                                           | application/json                              |
| apierrors.ListClusterAppsNotFoundError        | 404                                           | application/json                              |
| apierrors.ListClusterAppsConflictError        | 409                                           | application/json                              |
| apierrors.ListClusterAppsGoneError            | 410                                           | application/json                              |
| apierrors.ListClusterAppsTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |

## GetApp

Cluster owners/admins on a browser session.

### Example Usage

<!-- UsageSnippet language="go" operationID="getClusterApp" method="get" path="/api/v1/authentication/admin/cluster/apps/{clientId}" -->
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

    res, err := s.Auth.Cluster.GetApp(ctx, operations.GetClusterAppSecurity{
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

| Parameter                                                                            | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `ctx`                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                | :heavy_check_mark:                                                                   | The context to use for the request.                                                  |
| `security`                                                                           | [operations.GetClusterAppSecurity](../../models/operations/getclusterappsecurity.md) | :heavy_check_mark:                                                                   | The security requirements to use for the request.                                    |
| `clientID`                                                                           | `string`                                                                             | :heavy_check_mark:                                                                   | N/A                                                                                  |
| `xOnBehalfOf`                                                                        | `*string`                                                                            | :heavy_minus_sign:                                                                   | Optional external end-user identifier forwarded by the API gateway.                  |
| `opts`                                                                               | [][operations.Option](../../models/operations/option.md)                             | :heavy_minus_sign:                                                                   | The options for this request.                                                        |

### Response

**[*operations.GetClusterAppResponse](../../models/operations/getclusterappresponse.md), error**

### Errors

| Error Type                                  | Status Code                                 | Content Type                                |
| ------------------------------------------- | ------------------------------------------- | ------------------------------------------- |
| apierrors.GetClusterAppBadRequestError      | 400                                         | application/json                            |
| apierrors.GetClusterAppUnauthorizedError    | 401                                         | application/json                            |
| apierrors.GetClusterAppForbiddenError       | 403                                         | application/json                            |
| apierrors.GetClusterAppNotFoundError        | 404                                         | application/json                            |
| apierrors.GetClusterAppConflictError        | 409                                         | application/json                            |
| apierrors.GetClusterAppGoneError            | 410                                         | application/json                            |
| apierrors.GetClusterAppTooManyRequestsError | 429                                         | application/json                            |
| apierrors.APIError                          | 4XX, 5XX                                    | \*/\*                                       |

## ApproveApp

Cluster owners/admins on a browser session. Moves an `in_review` app to `active`. The app's organization owners/admins are emailed.

### Example Usage

<!-- UsageSnippet language="go" operationID="approveClusterApp" method="post" path="/api/v1/authentication/admin/cluster/apps/{clientId}/approve" -->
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

    res, err := s.Auth.Cluster.ApproveApp(ctx, operations.ApproveClusterAppSecurity{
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
| `security`                                                                                   | [operations.ApproveClusterAppSecurity](../../models/operations/approveclusterappsecurity.md) | :heavy_check_mark:                                                                           | The security requirements to use for the request.                                            |
| `clientID`                                                                                   | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `xOnBehalfOf`                                                                                | `*string`                                                                                    | :heavy_minus_sign:                                                                           | Optional external end-user identifier forwarded by the API gateway.                          |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.ApproveClusterAppResponse](../../models/operations/approveclusterappresponse.md), error**

### Errors

| Error Type                                      | Status Code                                     | Content Type                                    |
| ----------------------------------------------- | ----------------------------------------------- | ----------------------------------------------- |
| apierrors.ApproveClusterAppBadRequestError      | 400                                             | application/json                                |
| apierrors.ApproveClusterAppUnauthorizedError    | 401                                             | application/json                                |
| apierrors.ApproveClusterAppForbiddenError       | 403                                             | application/json                                |
| apierrors.ApproveClusterAppNotFoundError        | 404                                             | application/json                                |
| apierrors.ApproveClusterAppConflictError        | 409                                             | application/json                                |
| apierrors.ApproveClusterAppGoneError            | 410                                             | application/json                                |
| apierrors.ApproveClusterAppTooManyRequestsError | 429                                             | application/json                                |
| apierrors.APIError                              | 4XX, 5XX                                        | \*/\*                                           |

## RejectApp

Cluster owners/admins on a browser session. Moves an `in_review` app to `rejected`; the note is shown to the organization. The app's organization owners/admins are emailed.

### Example Usage

<!-- UsageSnippet language="go" operationID="rejectClusterApp" method="post" path="/api/v1/authentication/admin/cluster/apps/{clientId}/reject" -->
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

    res, err := s.Auth.Cluster.RejectApp(ctx, operations.RejectClusterAppSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", operations.RejectClusterAppRequestBody{
        Note: "<value>",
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

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `security`                                                                                       | [operations.RejectClusterAppSecurity](../../models/operations/rejectclusterappsecurity.md)       | :heavy_check_mark:                                                                               | The security requirements to use for the request.                                                |
| `clientID`                                                                                       | `string`                                                                                         | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `body`                                                                                           | [operations.RejectClusterAppRequestBody](../../models/operations/rejectclusterapprequestbody.md) | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `xOnBehalfOf`                                                                                    | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional external end-user identifier forwarded by the API gateway.                              |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.RejectClusterAppResponse](../../models/operations/rejectclusterappresponse.md), error**

### Errors

| Error Type                                     | Status Code                                    | Content Type                                   |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| apierrors.RejectClusterAppBadRequestError      | 400                                            | application/json                               |
| apierrors.RejectClusterAppUnauthorizedError    | 401                                            | application/json                               |
| apierrors.RejectClusterAppForbiddenError       | 403                                            | application/json                               |
| apierrors.RejectClusterAppNotFoundError        | 404                                            | application/json                               |
| apierrors.RejectClusterAppConflictError        | 409                                            | application/json                               |
| apierrors.RejectClusterAppGoneError            | 410                                            | application/json                               |
| apierrors.RejectClusterAppTooManyRequestsError | 429                                            | application/json                               |
| apierrors.APIError                             | 4XX, 5XX                                       | \*/\*                                          |

## SuspendApp

Cluster owners/admins on a browser session. Moves an `active` app to `suspended`, which blocks sign-ins and requests. The app's organization owners/admins are emailed.

### Example Usage

<!-- UsageSnippet language="go" operationID="suspendClusterApp" method="post" path="/api/v1/authentication/admin/cluster/apps/{clientId}/suspend" -->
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

    res, err := s.Auth.Cluster.SuspendApp(ctx, operations.SuspendClusterAppSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                           | Type                                                                                                | Required                                                                                            | Description                                                                                         |
| --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                               | :heavy_check_mark:                                                                                  | The context to use for the request.                                                                 |
| `security`                                                                                          | [operations.SuspendClusterAppSecurity](../../models/operations/suspendclusterappsecurity.md)        | :heavy_check_mark:                                                                                  | The security requirements to use for the request.                                                   |
| `clientID`                                                                                          | `string`                                                                                            | :heavy_check_mark:                                                                                  | N/A                                                                                                 |
| `xOnBehalfOf`                                                                                       | `*string`                                                                                           | :heavy_minus_sign:                                                                                  | Optional external end-user identifier forwarded by the API gateway.                                 |
| `body`                                                                                              | [*operations.SuspendClusterAppRequestBody](../../models/operations/suspendclusterapprequestbody.md) | :heavy_minus_sign:                                                                                  | N/A                                                                                                 |
| `opts`                                                                                              | [][operations.Option](../../models/operations/option.md)                                            | :heavy_minus_sign:                                                                                  | The options for this request.                                                                       |

### Response

**[*operations.SuspendClusterAppResponse](../../models/operations/suspendclusterappresponse.md), error**

### Errors

| Error Type                                      | Status Code                                     | Content Type                                    |
| ----------------------------------------------- | ----------------------------------------------- | ----------------------------------------------- |
| apierrors.SuspendClusterAppBadRequestError      | 400                                             | application/json                                |
| apierrors.SuspendClusterAppUnauthorizedError    | 401                                             | application/json                                |
| apierrors.SuspendClusterAppForbiddenError       | 403                                             | application/json                                |
| apierrors.SuspendClusterAppNotFoundError        | 404                                             | application/json                                |
| apierrors.SuspendClusterAppConflictError        | 409                                             | application/json                                |
| apierrors.SuspendClusterAppGoneError            | 410                                             | application/json                                |
| apierrors.SuspendClusterAppTooManyRequestsError | 429                                             | application/json                                |
| apierrors.APIError                              | 4XX, 5XX                                        | \*/\*                                           |

## UnsuspendApp

Cluster owners/admins on a browser session. Moves a `suspended` app back to `active`. The app's organization owners/admins are emailed.

### Example Usage

<!-- UsageSnippet language="go" operationID="unsuspendClusterApp" method="post" path="/api/v1/authentication/admin/cluster/apps/{clientId}/unsuspend" -->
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

    res, err := s.Auth.Cluster.UnsuspendApp(ctx, operations.UnsuspendClusterAppSecurity{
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

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `security`                                                                                       | [operations.UnsuspendClusterAppSecurity](../../models/operations/unsuspendclusterappsecurity.md) | :heavy_check_mark:                                                                               | The security requirements to use for the request.                                                |
| `clientID`                                                                                       | `string`                                                                                         | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `xOnBehalfOf`                                                                                    | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional external end-user identifier forwarded by the API gateway.                              |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.UnsuspendClusterAppResponse](../../models/operations/unsuspendclusterappresponse.md), error**

### Errors

| Error Type                                        | Status Code                                       | Content Type                                      |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| apierrors.UnsuspendClusterAppBadRequestError      | 400                                               | application/json                                  |
| apierrors.UnsuspendClusterAppUnauthorizedError    | 401                                               | application/json                                  |
| apierrors.UnsuspendClusterAppForbiddenError       | 403                                               | application/json                                  |
| apierrors.UnsuspendClusterAppNotFoundError        | 404                                               | application/json                                  |
| apierrors.UnsuspendClusterAppConflictError        | 409                                               | application/json                                  |
| apierrors.UnsuspendClusterAppGoneError            | 410                                               | application/json                                  |
| apierrors.UnsuspendClusterAppTooManyRequestsError | 429                                               | application/json                                  |
| apierrors.APIError                                | 4XX, 5XX                                          | \*/\*                                             |

## DeleteApp

Cluster owners/admins on a browser session. Its client ID, tokens and consents stop working at once. The optional note goes in the email to the app's organization owners/admins.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteClusterApp" method="post" path="/api/v1/authentication/admin/cluster/apps/{clientId}/delete" -->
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

    res, err := s.Auth.Cluster.DeleteApp(ctx, operations.DeleteClusterAppSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                         | Type                                                                                              | Required                                                                                          | Description                                                                                       |
| ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                             | [context.Context](https://pkg.go.dev/context#Context)                                             | :heavy_check_mark:                                                                                | The context to use for the request.                                                               |
| `security`                                                                                        | [operations.DeleteClusterAppSecurity](../../models/operations/deleteclusterappsecurity.md)        | :heavy_check_mark:                                                                                | The security requirements to use for the request.                                                 |
| `clientID`                                                                                        | `string`                                                                                          | :heavy_check_mark:                                                                                | N/A                                                                                               |
| `xOnBehalfOf`                                                                                     | `*string`                                                                                         | :heavy_minus_sign:                                                                                | Optional external end-user identifier forwarded by the API gateway.                               |
| `body`                                                                                            | [*operations.DeleteClusterAppRequestBody](../../models/operations/deleteclusterapprequestbody.md) | :heavy_minus_sign:                                                                                | N/A                                                                                               |
| `opts`                                                                                            | [][operations.Option](../../models/operations/option.md)                                          | :heavy_minus_sign:                                                                                | The options for this request.                                                                     |

### Response

**[*operations.DeleteClusterAppResponse](../../models/operations/deleteclusterappresponse.md), error**

### Errors

| Error Type                                     | Status Code                                    | Content Type                                   |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| apierrors.DeleteClusterAppBadRequestError      | 400                                            | application/json                               |
| apierrors.DeleteClusterAppUnauthorizedError    | 401                                            | application/json                               |
| apierrors.DeleteClusterAppForbiddenError       | 403                                            | application/json                               |
| apierrors.DeleteClusterAppNotFoundError        | 404                                            | application/json                               |
| apierrors.DeleteClusterAppConflictError        | 409                                            | application/json                               |
| apierrors.DeleteClusterAppGoneError            | 410                                            | application/json                               |
| apierrors.DeleteClusterAppTooManyRequestsError | 429                                            | application/json                               |
| apierrors.APIError                             | 4XX, 5XX                                       | \*/\*                                          |

## InviteInfo

Read cluster-invite info (public)

### Example Usage

<!-- UsageSnippet language="go" operationID="getClusterInviteInfo" method="get" path="/api/v1/authentication/cluster-invite/info" -->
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

    res, err := s.Auth.Cluster.InviteInfo(ctx, "<value>", nil)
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
| `token`                                                             | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetClusterInviteInfoResponse](../../models/operations/getclusterinviteinforesponse.md), error**

### Errors

| Error Type                                         | Status Code                                        | Content Type                                       |
| -------------------------------------------------- | -------------------------------------------------- | -------------------------------------------------- |
| apierrors.GetClusterInviteInfoBadRequestError      | 400                                                | application/json                                   |
| apierrors.GetClusterInviteInfoUnauthorizedError    | 401                                                | application/json                                   |
| apierrors.GetClusterInviteInfoForbiddenError       | 403                                                | application/json                                   |
| apierrors.GetClusterInviteInfoNotFoundError        | 404                                                | application/json                                   |
| apierrors.GetClusterInviteInfoConflictError        | 409                                                | application/json                                   |
| apierrors.GetClusterInviteInfoGoneError            | 410                                                | application/json                                   |
| apierrors.GetClusterInviteInfoTooManyRequestsError | 429                                                | application/json                                   |
| apierrors.APIError                                 | 4XX, 5XX                                           | \*/\*                                              |

## AcceptInvite

Accept an invite and create the org. Existing signed-in user, new email/password owner, or (email-bound) headless machine owner with `passwordless: true, issueApiKey: true`. A reserved slug (`api`, whether supplied as `orgSlug` or derived from `orgName`) is refused with 400 `reserved_org_slug`; a slug another org already holds is refused with 409. Note `POST /organization/check-slug` does not know about reserved slugs and will report `api` as available.

### Example Usage

<!-- UsageSnippet language="go" operationID="acceptClusterInvite" method="post" path="/api/v1/authentication/cluster-invite/accept" -->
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

    res, err := s.Auth.Cluster.AcceptInvite(ctx, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                               | Type                                                                                                    | Required                                                                                                | Description                                                                                             |
| ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                   | [context.Context](https://pkg.go.dev/context#Context)                                                   | :heavy_check_mark:                                                                                      | The context to use for the request.                                                                     |
| `xOnBehalfOf`                                                                                           | `*string`                                                                                               | :heavy_minus_sign:                                                                                      | Optional external end-user identifier forwarded by the API gateway.                                     |
| `body`                                                                                                  | [*operations.AcceptClusterInviteRequestBody](../../models/operations/acceptclusterinviterequestbody.md) | :heavy_minus_sign:                                                                                      | N/A                                                                                                     |
| `opts`                                                                                                  | [][operations.Option](../../models/operations/option.md)                                                | :heavy_minus_sign:                                                                                      | The options for this request.                                                                           |

### Response

**[*operations.AcceptClusterInviteResponse](../../models/operations/acceptclusterinviteresponse.md), error**

### Errors

| Error Type                                           | Status Code                                          | Content Type                                         |
| ---------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------------- |
| apierrors.AcceptClusterInviteBadRequestError         | 400                                                  | application/json                                     |
| apierrors.AcceptClusterInviteUnauthorizedError       | 401                                                  | application/json                                     |
| apierrors.AcceptClusterInviteForbiddenError          | 403                                                  | application/json                                     |
| apierrors.AcceptClusterInviteNotFoundError           | 404                                                  | application/json                                     |
| apierrors.AcceptClusterInviteConflictError           | 409                                                  | application/json                                     |
| apierrors.AcceptClusterInviteGoneError               | 410                                                  | application/json                                     |
| apierrors.AcceptClusterInviteTooManyRequestsError    | 429                                                  | application/json                                     |
| apierrors.AcceptClusterInviteServiceUnavailableError | 503                                                  | application/json                                     |
| apierrors.APIError                                   | 4XX, 5XX                                             | \*/\*                                                |