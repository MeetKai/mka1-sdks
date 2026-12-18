# Gdpr.OrgPurges

## Overview

### Available Operations

* [List](#list) - List organization purges, newest first
* [Get](#get) - Read one organization purge

## List

Returns at most the 200 newest purges, of every organization or of the one named with orgId. Deleting an organization schedules its purge; one that failed and was resubmitted has a purge per attempt.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgPurges" method="get" path="/api/v1/gdpr/org-purges" -->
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

    res, err := s.Gdpr.OrgPurges.List(ctx, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprOrgPurgeList != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `orgID`                                                             | `*string`                                                           | :heavy_minus_sign:                                                  | Only this organization's purges.                                    |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.ListOrgPurgesResponse](../../models/operations/listorgpurgesresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 401, 403                   | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |

## Get

Read one organization purge

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgPurge" method="get" path="/api/v1/gdpr/org-purges/{id}" -->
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

    res, err := s.Gdpr.OrgPurges.Get(ctx, "61d2e226-4519-4f12-8460-1e0ebed3e55d", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprOrgPurge != nil {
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

**[*operations.GetOrgPurgeResponse](../../models/operations/getorgpurgeresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 401, 403, 404              | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |