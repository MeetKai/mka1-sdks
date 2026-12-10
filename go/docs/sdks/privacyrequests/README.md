# Gdpr.PrivacyRequests

## Overview

### Available Operations

* [List](#list) - List the organization's erase requests, newest first
* [Create](#create) - Request erasure of one end user's data in the caller's organization
* [Get](#get) - Read one erase request

## List

Returns at most the 200 newest erase requests of the organization, however they were filed. Organization purge requests are not listed.

### Example Usage

<!-- UsageSnippet language="go" operationID="listPrivacyRequests" method="get" path="/api/v1/gdpr/privacy-requests" -->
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

    res, err := s.Gdpr.PrivacyRequests.List(ctx, nil, nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprPrivacyRequestList != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                           | Type                                                                                                                                                                                | Required                                                                                                                                                                            | Description                                                                                                                                                                         |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                               | :heavy_check_mark:                                                                                                                                                                  | The context to use for the request.                                                                                                                                                 |
| `orgID`                                                                                                                                                                             | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Cluster admins only; anyone else gets 403. On create and list, the organization to act on instead of the caller's own. On a single request, limits the lookup to that organization. |
| `status`                                                                                                                                                                            | [*components.GdprPrivacyRequestStatus](../../models/components/gdprprivacyrequeststatus.md)                                                                                         | :heavy_minus_sign:                                                                                                                                                                  | N/A                                                                                                                                                                                 |
| `xOnBehalfOf`                                                                                                                                                                       | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Optional external end-user identifier forwarded by the API gateway.                                                                                                                 |
| `xAppID`                                                                                                                                                                            | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.                                                                                      |
| `opts`                                                                                                                                                                              | [][operations.Option](../../models/operations/option.md)                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                  | The options for this request.                                                                                                                                                       |

### Response

**[*operations.ListPrivacyRequestsResponse](../../models/operations/listprivacyrequestsresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 400, 401, 403              | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |

## Create

Files an erase request for the subject. When the subject already has a pending or in-progress request, that request is returned unchanged with 200 instead of a new one.

### Example Usage

<!-- UsageSnippet language="go" operationID="createPrivacyRequest" method="post" path="/api/v1/gdpr/privacy-requests" -->
```go
package main

import(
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

    res, err := s.Gdpr.PrivacyRequests.Create(ctx, components.GdprCreatePrivacyRequest{
        ExternalUserID: "<id>",
    }, nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprPrivacyRequest != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                           | Type                                                                                                                                                                                | Required                                                                                                                                                                            | Description                                                                                                                                                                         |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                               | :heavy_check_mark:                                                                                                                                                                  | The context to use for the request.                                                                                                                                                 |
| `body`                                                                                                                                                                              | [components.GdprCreatePrivacyRequest](../../models/components/gdprcreateprivacyrequest.md)                                                                                          | :heavy_check_mark:                                                                                                                                                                  | N/A                                                                                                                                                                                 |
| `orgID`                                                                                                                                                                             | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Cluster admins only; anyone else gets 403. On create and list, the organization to act on instead of the caller's own. On a single request, limits the lookup to that organization. |
| `xOnBehalfOf`                                                                                                                                                                       | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Optional external end-user identifier forwarded by the API gateway.                                                                                                                 |
| `xAppID`                                                                                                                                                                            | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.                                                                                      |
| `opts`                                                                                                                                                                              | [][operations.Option](../../models/operations/option.md)                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                  | The options for this request.                                                                                                                                                       |

### Response

**[*operations.CreatePrivacyRequestResponse](../../models/operations/createprivacyrequestresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 400, 401, 403, 413, 415    | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |

## Get

Read one erase request

### Example Usage

<!-- UsageSnippet language="go" operationID="getPrivacyRequest" method="get" path="/api/v1/gdpr/privacy-requests/{id}" -->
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

    res, err := s.Gdpr.PrivacyRequests.Get(ctx, "c28162e7-d742-4898-9fd0-a4df62718596", nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprPrivacyRequest != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                           | Type                                                                                                                                                                                | Required                                                                                                                                                                            | Description                                                                                                                                                                         |
| ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                               | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                               | :heavy_check_mark:                                                                                                                                                                  | The context to use for the request.                                                                                                                                                 |
| `id`                                                                                                                                                                                | `string`                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                  | N/A                                                                                                                                                                                 |
| `orgID`                                                                                                                                                                             | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Cluster admins only; anyone else gets 403. On create and list, the organization to act on instead of the caller's own. On a single request, limits the lookup to that organization. |
| `xOnBehalfOf`                                                                                                                                                                       | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Optional external end-user identifier forwarded by the API gateway.                                                                                                                 |
| `xAppID`                                                                                                                                                                            | `*string`                                                                                                                                                                           | :heavy_minus_sign:                                                                                                                                                                  | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.                                                                                      |
| `opts`                                                                                                                                                                              | [][operations.Option](../../models/operations/option.md)                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                  | The options for this request.                                                                                                                                                       |

### Response

**[*operations.GetPrivacyRequestResponse](../../models/operations/getprivacyrequestresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 400, 401, 403, 404         | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |