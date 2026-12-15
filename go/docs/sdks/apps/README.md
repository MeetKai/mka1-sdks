# Auth.Apps

## Overview

### Available Operations

* [List](#list) - List the OAuth apps an organization registered
* [Create](#create) - Register an OAuth app
* [Get](#get) - Get an OAuth app the organization registered
* [Update](#update) - Change an OAuth app
* [Delete](#delete) - Delete an OAuth app
* [Submit](#submit) - Submit an OAuth app for review
* [RotateSecret](#rotatesecret) - Issue a new client secret for an OAuth app
* [Catalog](#catalog) - List other organizations' apps the organization can add
* [ListSubscriptions](#listsubscriptions) - List the apps an organization added
* [Subscribe](#subscribe) - Add another organization's app
* [Unsubscribe](#unsubscribe) - Remove an app the organization added

## List

Organization owners/admins on a browser session. `available` is false when app registration is not enabled on this cluster.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgApps" method="get" path="/api/v1/authentication/orgs/{orgId}/apps" -->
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

    res, err := s.Auth.Apps.List(ctx, operations.ListOrgAppsSecurity{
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

| Parameter                                                                        | Type                                                                             | Required                                                                         | Description                                                                      |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `ctx`                                                                            | [context.Context](https://pkg.go.dev/context#Context)                            | :heavy_check_mark:                                                               | The context to use for the request.                                              |
| `security`                                                                       | [operations.ListOrgAppsSecurity](../../models/operations/listorgappssecurity.md) | :heavy_check_mark:                                                               | The security requirements to use for the request.                                |
| `orgID`                                                                          | `string`                                                                         | :heavy_check_mark:                                                               | N/A                                                                              |
| `xOnBehalfOf`                                                                    | `*string`                                                                        | :heavy_minus_sign:                                                               | Optional external end-user identifier forwarded by the API gateway.              |
| `opts`                                                                           | [][operations.Option](../../models/operations/option.md)                         | :heavy_minus_sign:                                                               | The options for this request.                                                    |

### Response

**[*operations.ListOrgAppsResponse](../../models/operations/listorgappsresponse.md), error**

### Errors

| Error Type                                | Status Code                               | Content Type                              |
| ----------------------------------------- | ----------------------------------------- | ----------------------------------------- |
| apierrors.ListOrgAppsBadRequestError      | 400                                       | application/json                          |
| apierrors.ListOrgAppsUnauthorizedError    | 401                                       | application/json                          |
| apierrors.ListOrgAppsForbiddenError       | 403                                       | application/json                          |
| apierrors.ListOrgAppsNotFoundError        | 404                                       | application/json                          |
| apierrors.ListOrgAppsConflictError        | 409                                       | application/json                          |
| apierrors.ListOrgAppsGoneError            | 410                                       | application/json                          |
| apierrors.ListOrgAppsTooManyRequestsError | 429                                       | application/json                          |
| apierrors.APIError                        | 4XX, 5XX                                  | \*/\*                                     |

## Create

Organization owners/admins on a browser session. The app starts in `testing` and cannot be used until a cluster admin approves it. The client secret is returned once. Cluster owners/admins are emailed.

### Example Usage

<!-- UsageSnippet language="go" operationID="registerOrgApp" method="post" path="/api/v1/authentication/orgs/{orgId}/apps" -->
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

    res, err := s.Auth.Apps.Create(ctx, operations.RegisterOrgAppSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", operations.RegisterOrgAppRequestBody{
        Name: "<value>",
        RedirectUris: []string{
            "https://jittery-pliers.biz/",
            "https://warmhearted-whack.name",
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

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `security`                                                                                   | [operations.RegisterOrgAppSecurity](../../models/operations/registerorgappsecurity.md)       | :heavy_check_mark:                                                                           | The security requirements to use for the request.                                            |
| `orgID`                                                                                      | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `body`                                                                                       | [operations.RegisterOrgAppRequestBody](../../models/operations/registerorgapprequestbody.md) | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `xOnBehalfOf`                                                                                | `*string`                                                                                    | :heavy_minus_sign:                                                                           | Optional external end-user identifier forwarded by the API gateway.                          |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.RegisterOrgAppResponse](../../models/operations/registerorgappresponse.md), error**

### Errors

| Error Type                                   | Status Code                                  | Content Type                                 |
| -------------------------------------------- | -------------------------------------------- | -------------------------------------------- |
| apierrors.RegisterOrgAppBadRequestError      | 400                                          | application/json                             |
| apierrors.RegisterOrgAppUnauthorizedError    | 401                                          | application/json                             |
| apierrors.RegisterOrgAppForbiddenError       | 403                                          | application/json                             |
| apierrors.RegisterOrgAppNotFoundError        | 404                                          | application/json                             |
| apierrors.RegisterOrgAppConflictError        | 409                                          | application/json                             |
| apierrors.RegisterOrgAppGoneError            | 410                                          | application/json                             |
| apierrors.RegisterOrgAppTooManyRequestsError | 429                                          | application/json                             |
| apierrors.APIError                           | 4XX, 5XX                                     | \*/\*                                        |

## Get

Organization owners/admins on a browser session.

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgApp" method="get" path="/api/v1/authentication/orgs/{orgId}/apps/{clientId}" -->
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

    res, err := s.Auth.Apps.Get(ctx, operations.GetOrgAppSecurity{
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

| Parameter                                                                    | Type                                                                         | Required                                                                     | Description                                                                  |
| ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `ctx`                                                                        | [context.Context](https://pkg.go.dev/context#Context)                        | :heavy_check_mark:                                                           | The context to use for the request.                                          |
| `security`                                                                   | [operations.GetOrgAppSecurity](../../models/operations/getorgappsecurity.md) | :heavy_check_mark:                                                           | The security requirements to use for the request.                            |
| `orgID`                                                                      | `string`                                                                     | :heavy_check_mark:                                                           | N/A                                                                          |
| `clientID`                                                                   | `string`                                                                     | :heavy_check_mark:                                                           | N/A                                                                          |
| `xOnBehalfOf`                                                                | `*string`                                                                    | :heavy_minus_sign:                                                           | Optional external end-user identifier forwarded by the API gateway.          |
| `opts`                                                                       | [][operations.Option](../../models/operations/option.md)                     | :heavy_minus_sign:                                                           | The options for this request.                                                |

### Response

**[*operations.GetOrgAppResponse](../../models/operations/getorgappresponse.md), error**

### Errors

| Error Type                              | Status Code                             | Content Type                            |
| --------------------------------------- | --------------------------------------- | --------------------------------------- |
| apierrors.GetOrgAppBadRequestError      | 400                                     | application/json                        |
| apierrors.GetOrgAppUnauthorizedError    | 401                                     | application/json                        |
| apierrors.GetOrgAppForbiddenError       | 403                                     | application/json                        |
| apierrors.GetOrgAppNotFoundError        | 404                                     | application/json                        |
| apierrors.GetOrgAppConflictError        | 409                                     | application/json                        |
| apierrors.GetOrgAppGoneError            | 410                                     | application/json                        |
| apierrors.GetOrgAppTooManyRequestsError | 429                                     | application/json                        |
| apierrors.APIError                      | 4XX, 5XX                                | \*/\*                                   |

## Update

Organization owners/admins on a browser session. Changing an active app's redirect URIs sends it back to `in_review`, where it cannot be used until approved again, and emails cluster owners/admins. Redirect URIs cannot change while the app is `in_review` or `suspended`.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateOrgApp" method="patch" path="/api/v1/authentication/orgs/{orgId}/apps/{clientId}" -->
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

    res, err := s.Auth.Apps.Update(ctx, operations.UpdateOrgAppSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", "<id>", operations.UpdateOrgAppRequestBody{}, nil)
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
| `security`                                                                               | [operations.UpdateOrgAppSecurity](../../models/operations/updateorgappsecurity.md)       | :heavy_check_mark:                                                                       | The security requirements to use for the request.                                        |
| `orgID`                                                                                  | `string`                                                                                 | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `clientID`                                                                               | `string`                                                                                 | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `body`                                                                                   | [operations.UpdateOrgAppRequestBody](../../models/operations/updateorgapprequestbody.md) | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `xOnBehalfOf`                                                                            | `*string`                                                                                | :heavy_minus_sign:                                                                       | Optional external end-user identifier forwarded by the API gateway.                      |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.UpdateOrgAppResponse](../../models/operations/updateorgappresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.UpdateOrgAppBadRequestError      | 400                                        | application/json                           |
| apierrors.UpdateOrgAppUnauthorizedError    | 401                                        | application/json                           |
| apierrors.UpdateOrgAppForbiddenError       | 403                                        | application/json                           |
| apierrors.UpdateOrgAppNotFoundError        | 404                                        | application/json                           |
| apierrors.UpdateOrgAppConflictError        | 409                                        | application/json                           |
| apierrors.UpdateOrgAppGoneError            | 410                                        | application/json                           |
| apierrors.UpdateOrgAppTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## Delete

Organization owners/admins on a browser session. Its client ID, tokens and consents stop working at once.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteOrgApp" method="delete" path="/api/v1/authentication/orgs/{orgId}/apps/{clientId}" -->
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

    res, err := s.Auth.Apps.Delete(ctx, operations.DeleteOrgAppSecurity{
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `security`                                                                         | [operations.DeleteOrgAppSecurity](../../models/operations/deleteorgappsecurity.md) | :heavy_check_mark:                                                                 | The security requirements to use for the request.                                  |
| `orgID`                                                                            | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `clientID`                                                                         | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `xOnBehalfOf`                                                                      | `*string`                                                                          | :heavy_minus_sign:                                                                 | Optional external end-user identifier forwarded by the API gateway.                |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.DeleteOrgAppResponse](../../models/operations/deleteorgappresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.DeleteOrgAppBadRequestError      | 400                                        | application/json                           |
| apierrors.DeleteOrgAppUnauthorizedError    | 401                                        | application/json                           |
| apierrors.DeleteOrgAppForbiddenError       | 403                                        | application/json                           |
| apierrors.DeleteOrgAppNotFoundError        | 404                                        | application/json                           |
| apierrors.DeleteOrgAppConflictError        | 409                                        | application/json                           |
| apierrors.DeleteOrgAppGoneError            | 410                                        | application/json                           |
| apierrors.DeleteOrgAppTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## Submit

Organization owners/admins on a browser session. Moves a `testing` or `rejected` app to `in_review` and emails cluster owners/admins.

### Example Usage

<!-- UsageSnippet language="go" operationID="submitOrgApp" method="post" path="/api/v1/authentication/orgs/{orgId}/apps/{clientId}/submit" -->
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

    res, err := s.Auth.Apps.Submit(ctx, operations.SubmitOrgAppSecurity{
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `security`                                                                         | [operations.SubmitOrgAppSecurity](../../models/operations/submitorgappsecurity.md) | :heavy_check_mark:                                                                 | The security requirements to use for the request.                                  |
| `orgID`                                                                            | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `clientID`                                                                         | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `xOnBehalfOf`                                                                      | `*string`                                                                          | :heavy_minus_sign:                                                                 | Optional external end-user identifier forwarded by the API gateway.                |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.SubmitOrgAppResponse](../../models/operations/submitorgappresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.SubmitOrgAppBadRequestError      | 400                                        | application/json                           |
| apierrors.SubmitOrgAppUnauthorizedError    | 401                                        | application/json                           |
| apierrors.SubmitOrgAppForbiddenError       | 403                                        | application/json                           |
| apierrors.SubmitOrgAppNotFoundError        | 404                                        | application/json                           |
| apierrors.SubmitOrgAppConflictError        | 409                                        | application/json                           |
| apierrors.SubmitOrgAppGoneError            | 410                                        | application/json                           |
| apierrors.SubmitOrgAppTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## RotateSecret

Organization owners/admins on a browser session. The old secret stops working and the new one is returned once.

### Example Usage

<!-- UsageSnippet language="go" operationID="rotateOrgAppSecret" method="post" path="/api/v1/authentication/orgs/{orgId}/apps/{clientId}/rotate-secret" -->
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

    res, err := s.Auth.Apps.RotateSecret(ctx, operations.RotateOrgAppSecretSecurity{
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
| `security`                                                                                     | [operations.RotateOrgAppSecretSecurity](../../models/operations/rotateorgappsecretsecurity.md) | :heavy_check_mark:                                                                             | The security requirements to use for the request.                                              |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `clientID`                                                                                     | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.RotateOrgAppSecretResponse](../../models/operations/rotateorgappsecretresponse.md), error**

### Errors

| Error Type                                       | Status Code                                      | Content Type                                     |
| ------------------------------------------------ | ------------------------------------------------ | ------------------------------------------------ |
| apierrors.RotateOrgAppSecretBadRequestError      | 400                                              | application/json                                 |
| apierrors.RotateOrgAppSecretUnauthorizedError    | 401                                              | application/json                                 |
| apierrors.RotateOrgAppSecretForbiddenError       | 403                                              | application/json                                 |
| apierrors.RotateOrgAppSecretNotFoundError        | 404                                              | application/json                                 |
| apierrors.RotateOrgAppSecretConflictError        | 409                                              | application/json                                 |
| apierrors.RotateOrgAppSecretGoneError            | 410                                              | application/json                                 |
| apierrors.RotateOrgAppSecretTooManyRequestsError | 429                                              | application/json                                 |
| apierrors.APIError                               | 4XX, 5XX                                         | \*/\*                                            |

## Catalog

Organization owners/admins on a browser session. Active apps other organizations registered, by name; `addedAt` is set on the ones this organization added. `available` is false when apps cannot be added on this cluster.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgAppCatalog" method="get" path="/api/v1/authentication/orgs/{orgId}/app-catalog" -->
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

    res, err := s.Auth.Apps.Catalog(ctx, operations.ListOrgAppCatalogSecurity{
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
| `security`                                                                                   | [operations.ListOrgAppCatalogSecurity](../../models/operations/listorgappcatalogsecurity.md) | :heavy_check_mark:                                                                           | The security requirements to use for the request.                                            |
| `orgID`                                                                                      | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `xOnBehalfOf`                                                                                | `*string`                                                                                    | :heavy_minus_sign:                                                                           | Optional external end-user identifier forwarded by the API gateway.                          |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.ListOrgAppCatalogResponse](../../models/operations/listorgappcatalogresponse.md), error**

### Errors

| Error Type                                      | Status Code                                     | Content Type                                    |
| ----------------------------------------------- | ----------------------------------------------- | ----------------------------------------------- |
| apierrors.ListOrgAppCatalogBadRequestError      | 400                                             | application/json                                |
| apierrors.ListOrgAppCatalogUnauthorizedError    | 401                                             | application/json                                |
| apierrors.ListOrgAppCatalogForbiddenError       | 403                                             | application/json                                |
| apierrors.ListOrgAppCatalogNotFoundError        | 404                                             | application/json                                |
| apierrors.ListOrgAppCatalogConflictError        | 409                                             | application/json                                |
| apierrors.ListOrgAppCatalogGoneError            | 410                                             | application/json                                |
| apierrors.ListOrgAppCatalogTooManyRequestsError | 429                                             | application/json                                |
| apierrors.APIError                              | 4XX, 5XX                                        | \*/\*                                           |

## ListSubscriptions

Any member of the organization on a browser session. Newest first, in any status: an app that is no longer active stays listed so owners/admins can remove it, but nobody can use it. A member can authorize an active one when their role grants the scopes it requires.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgAppSubscriptions" method="get" path="/api/v1/authentication/orgs/{orgId}/app-subscriptions" -->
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

    res, err := s.Auth.Apps.ListSubscriptions(ctx, operations.ListOrgAppSubscriptionsSecurity{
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

| Parameter                                                                                                | Type                                                                                                     | Required                                                                                                 | Description                                                                                              |
| -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                    | :heavy_check_mark:                                                                                       | The context to use for the request.                                                                      |
| `security`                                                                                               | [operations.ListOrgAppSubscriptionsSecurity](../../models/operations/listorgappsubscriptionssecurity.md) | :heavy_check_mark:                                                                                       | The security requirements to use for the request.                                                        |
| `orgID`                                                                                                  | `string`                                                                                                 | :heavy_check_mark:                                                                                       | N/A                                                                                                      |
| `xOnBehalfOf`                                                                                            | `*string`                                                                                                | :heavy_minus_sign:                                                                                       | Optional external end-user identifier forwarded by the API gateway.                                      |
| `opts`                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                 | :heavy_minus_sign:                                                                                       | The options for this request.                                                                            |

### Response

**[*operations.ListOrgAppSubscriptionsResponse](../../models/operations/listorgappsubscriptionsresponse.md), error**

### Errors

| Error Type                                            | Status Code                                           | Content Type                                          |
| ----------------------------------------------------- | ----------------------------------------------------- | ----------------------------------------------------- |
| apierrors.ListOrgAppSubscriptionsBadRequestError      | 400                                                   | application/json                                      |
| apierrors.ListOrgAppSubscriptionsUnauthorizedError    | 401                                                   | application/json                                      |
| apierrors.ListOrgAppSubscriptionsForbiddenError       | 403                                                   | application/json                                      |
| apierrors.ListOrgAppSubscriptionsNotFoundError        | 404                                                   | application/json                                      |
| apierrors.ListOrgAppSubscriptionsConflictError        | 409                                                   | application/json                                      |
| apierrors.ListOrgAppSubscriptionsGoneError            | 410                                                   | application/json                                      |
| apierrors.ListOrgAppSubscriptionsTooManyRequestsError | 429                                                   | application/json                                      |
| apierrors.APIError                                    | 4XX, 5XX                                              | \*/\*                                                 |

## Subscribe

Organization owners/admins on a browser session. The organization's members can then authorize and use the app. Only an active app from the catalog can be added; adding one again keeps the first `addedAt`.

### Example Usage

<!-- UsageSnippet language="go" operationID="addOrgApp" method="post" path="/api/v1/authentication/orgs/{orgId}/app-subscriptions" -->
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

    res, err := s.Auth.Apps.Subscribe(ctx, operations.AddOrgAppSecurity{
        SessionCookie: "<YOUR_API_KEY_HERE>",
    }, "<id>", operations.AddOrgAppRequestBody{
        ClientID: "<id>",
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `security`                                                                         | [operations.AddOrgAppSecurity](../../models/operations/addorgappsecurity.md)       | :heavy_check_mark:                                                                 | The security requirements to use for the request.                                  |
| `orgID`                                                                            | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `body`                                                                             | [operations.AddOrgAppRequestBody](../../models/operations/addorgapprequestbody.md) | :heavy_check_mark:                                                                 | N/A                                                                                |
| `xOnBehalfOf`                                                                      | `*string`                                                                          | :heavy_minus_sign:                                                                 | Optional external end-user identifier forwarded by the API gateway.                |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.AddOrgAppResponse](../../models/operations/addorgappresponse.md), error**

### Errors

| Error Type                              | Status Code                             | Content Type                            |
| --------------------------------------- | --------------------------------------- | --------------------------------------- |
| apierrors.AddOrgAppBadRequestError      | 400                                     | application/json                        |
| apierrors.AddOrgAppUnauthorizedError    | 401                                     | application/json                        |
| apierrors.AddOrgAppForbiddenError       | 403                                     | application/json                        |
| apierrors.AddOrgAppNotFoundError        | 404                                     | application/json                        |
| apierrors.AddOrgAppConflictError        | 409                                     | application/json                        |
| apierrors.AddOrgAppGoneError            | 410                                     | application/json                        |
| apierrors.AddOrgAppTooManyRequestsError | 429                                     | application/json                        |
| apierrors.APIError                      | 4XX, 5XX                                | \*/\*                                   |

## Unsubscribe

Organization owners/admins on a browser session. The organization's members stop being able to use the app at once, including tokens already issued.

### Example Usage

<!-- UsageSnippet language="go" operationID="removeOrgApp" method="delete" path="/api/v1/authentication/orgs/{orgId}/app-subscriptions/{clientId}" -->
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

    res, err := s.Auth.Apps.Unsubscribe(ctx, operations.RemoveOrgAppSecurity{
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

| Parameter                                                                          | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `ctx`                                                                              | [context.Context](https://pkg.go.dev/context#Context)                              | :heavy_check_mark:                                                                 | The context to use for the request.                                                |
| `security`                                                                         | [operations.RemoveOrgAppSecurity](../../models/operations/removeorgappsecurity.md) | :heavy_check_mark:                                                                 | The security requirements to use for the request.                                  |
| `orgID`                                                                            | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `clientID`                                                                         | `string`                                                                           | :heavy_check_mark:                                                                 | N/A                                                                                |
| `xOnBehalfOf`                                                                      | `*string`                                                                          | :heavy_minus_sign:                                                                 | Optional external end-user identifier forwarded by the API gateway.                |
| `opts`                                                                             | [][operations.Option](../../models/operations/option.md)                           | :heavy_minus_sign:                                                                 | The options for this request.                                                      |

### Response

**[*operations.RemoveOrgAppResponse](../../models/operations/removeorgappresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.RemoveOrgAppBadRequestError      | 400                                        | application/json                           |
| apierrors.RemoveOrgAppUnauthorizedError    | 401                                        | application/json                           |
| apierrors.RemoveOrgAppForbiddenError       | 403                                        | application/json                           |
| apierrors.RemoveOrgAppNotFoundError        | 404                                        | application/json                           |
| apierrors.RemoveOrgAppConflictError        | 409                                        | application/json                           |
| apierrors.RemoveOrgAppGoneError            | 410                                        | application/json                           |
| apierrors.RemoveOrgAppTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |