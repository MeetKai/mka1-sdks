# Gdpr.OrgExports

## Overview

### Available Operations

* [List](#list) - List the organization's exports, newest first
* [Create](#create) - Request an export of the caller's organization
* [Get](#get) - Read one export
* [Download](#download) - Download a completed export's archive

## List

Returns at most the 50 newest exports. A cluster admin may name another organization with orgId and also sees the exports cluster admins requested.

### Example Usage

<!-- UsageSnippet language="go" operationID="listOrgExports" method="get" path="/api/v1/gdpr/org-exports" -->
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

    res, err := s.Gdpr.OrgExports.List(ctx, nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprOrgExportList != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                 | Type                                                                                                                                                                                                                                                                      | Required                                                                                                                                                                                                                                                                  | Description                                                                                                                                                                                                                                                               |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                     | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                     | :heavy_check_mark:                                                                                                                                                                                                                                                        | The context to use for the request.                                                                                                                                                                                                                                       |
| `orgID`                                                                                                                                                                                                                                                                   | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. On create and list, the organization to act on instead of the caller's own. On a single export, limits the lookup to that organization; without it a cluster admin can read any organization's export. Not allowed with scope. |
| `scope`                                                                                                                                                                                                                                                                   | [*components.GdprExportScope](../../models/components/gdprexportscope.md)                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. The only value is cluster: on create and list, the cluster-wide exports of every organization; on a single export, limits the lookup to those.                                                                                 |
| `xOnBehalfOf`                                                                                                                                                                                                                                                             | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                       |
| `opts`                                                                                                                                                                                                                                                                    | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                  | :heavy_minus_sign:                                                                                                                                                                                                                                                        | The options for this request.                                                                                                                                                                                                                                             |

### Response

**[*operations.ListOrgExportsResponse](../../models/operations/listorgexportsresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 400, 401, 403              | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |

## Create

A cluster admin may name another organization with orgId, or export every organization with scope=cluster: one archive with a folder per organization. The completion email then goes to the cluster admins.

### Example Usage

<!-- UsageSnippet language="go" operationID="createOrgExport" method="post" path="/api/v1/gdpr/org-exports" -->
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

    res, err := s.Gdpr.OrgExports.Create(ctx, nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprOrgExport != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                 | Type                                                                                                                                                                                                                                                                      | Required                                                                                                                                                                                                                                                                  | Description                                                                                                                                                                                                                                                               |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                     | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                     | :heavy_check_mark:                                                                                                                                                                                                                                                        | The context to use for the request.                                                                                                                                                                                                                                       |
| `orgID`                                                                                                                                                                                                                                                                   | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. On create and list, the organization to act on instead of the caller's own. On a single export, limits the lookup to that organization; without it a cluster admin can read any organization's export. Not allowed with scope. |
| `scope`                                                                                                                                                                                                                                                                   | [*components.GdprExportScope](../../models/components/gdprexportscope.md)                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. The only value is cluster: on create and list, the cluster-wide exports of every organization; on a single export, limits the lookup to those.                                                                                 |
| `xOnBehalfOf`                                                                                                                                                                                                                                                             | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                       |
| `opts`                                                                                                                                                                                                                                                                    | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                  | :heavy_minus_sign:                                                                                                                                                                                                                                                        | The options for this request.                                                                                                                                                                                                                                             |

### Response

**[*operations.CreateOrgExportResponse](../../models/operations/createorgexportresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 400, 401, 403, 409         | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |

## Get

Read one export

### Example Usage

<!-- UsageSnippet language="go" operationID="getOrgExport" method="get" path="/api/v1/gdpr/org-exports/{id}" -->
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

    res, err := s.Gdpr.OrgExports.Get(ctx, "6ab1043b-5f2c-4e49-9409-b3e8dbd91c44", nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GdprOrgExport != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                 | Type                                                                                                                                                                                                                                                                      | Required                                                                                                                                                                                                                                                                  | Description                                                                                                                                                                                                                                                               |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                     | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                     | :heavy_check_mark:                                                                                                                                                                                                                                                        | The context to use for the request.                                                                                                                                                                                                                                       |
| `id`                                                                                                                                                                                                                                                                      | `string`                                                                                                                                                                                                                                                                  | :heavy_check_mark:                                                                                                                                                                                                                                                        | N/A                                                                                                                                                                                                                                                                       |
| `orgID`                                                                                                                                                                                                                                                                   | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. On create and list, the organization to act on instead of the caller's own. On a single export, limits the lookup to that organization; without it a cluster admin can read any organization's export. Not allowed with scope. |
| `scope`                                                                                                                                                                                                                                                                   | [*components.GdprExportScope](../../models/components/gdprexportscope.md)                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. The only value is cluster: on create and list, the cluster-wide exports of every organization; on a single export, limits the lookup to those.                                                                                 |
| `xOnBehalfOf`                                                                                                                                                                                                                                                             | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                       |
| `opts`                                                                                                                                                                                                                                                                    | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                  | :heavy_minus_sign:                                                                                                                                                                                                                                                        | The options for this request.                                                                                                                                                                                                                                             |

### Response

**[*operations.GetOrgExportResponse](../../models/operations/getorgexportresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 400, 401, 403, 404         | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |

## Download

Download a completed export's archive

### Example Usage

<!-- UsageSnippet language="go" operationID="downloadOrgExport" method="get" path="/api/v1/gdpr/org-exports/{id}/download" -->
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

    res, err := s.Gdpr.OrgExports.Download(ctx, "e2fa7358-64cc-4c94-8cf0-50ddf8efc060", nil, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.ResponseStream != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                 | Type                                                                                                                                                                                                                                                                      | Required                                                                                                                                                                                                                                                                  | Description                                                                                                                                                                                                                                                               |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                     | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                     | :heavy_check_mark:                                                                                                                                                                                                                                                        | The context to use for the request.                                                                                                                                                                                                                                       |
| `id`                                                                                                                                                                                                                                                                      | `string`                                                                                                                                                                                                                                                                  | :heavy_check_mark:                                                                                                                                                                                                                                                        | N/A                                                                                                                                                                                                                                                                       |
| `orgID`                                                                                                                                                                                                                                                                   | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. On create and list, the organization to act on instead of the caller's own. On a single export, limits the lookup to that organization; without it a cluster admin can read any organization's export. Not allowed with scope. |
| `scope`                                                                                                                                                                                                                                                                   | [*components.GdprExportScope](../../models/components/gdprexportscope.md)                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Cluster admins only; anyone else gets 403. The only value is cluster: on create and list, the cluster-wide exports of every organization; on a single export, limits the lookup to those.                                                                                 |
| `xOnBehalfOf`                                                                                                                                                                                                                                                             | `*string`                                                                                                                                                                                                                                                                 | :heavy_minus_sign:                                                                                                                                                                                                                                                        | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                       |
| `opts`                                                                                                                                                                                                                                                                    | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                  | :heavy_minus_sign:                                                                                                                                                                                                                                                        | The options for this request.                                                                                                                                                                                                                                             |

### Response

**[*operations.DownloadOrgExportResponse](../../models/operations/downloadorgexportresponse.md), error**

### Errors

| Error Type                 | Status Code                | Content Type               |
| -------------------------- | -------------------------- | -------------------------- |
| apierrors.GdprProblemError | 400, 401, 403, 404, 409    | application/json           |
| apierrors.GdprProblemError | 503                        | application/json           |
| apierrors.APIError         | 4XX, 5XX                   | \*/\*                      |