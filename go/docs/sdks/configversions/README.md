# Llm.ConfigVersions

## Overview

### Available Operations

* [List](#list) - List configuration versions
* [Restore](#restore) - Restore configuration settings

## List

Returns saved settings, newest first. Requires the same read scope and access as the object's settings. Stored credentials are omitted. Deleted and erased versions have no restorable snapshot. Only token quotas and budget enforcement accept org_id for another organization, with the same cluster permissions as their settings routes.

### Example Usage

<!-- UsageSnippet language="go" operationID="listConfigVersions" method="get" path="/api/v1/llm/config_versions" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/components"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.ConfigVersions.List(ctx, operations.ListConfigVersionsRequest{
        ObjectType: components.ConfigVersionObjectTypeRetentionPolicy,
        ObjectID: "organization",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ListConfigVersionsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `request`                                                                                    | [operations.ListConfigVersionsRequest](../../models/operations/listconfigversionsrequest.md) | :heavy_check_mark:                                                                           | The request object to use for the request.                                                   |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.ListConfigVersionsResponse](../../models/operations/listconfigversionsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## Restore

Writes an earlier snapshot as a new version and keeps existing history. Requires the object's current write scope and permission, and applies its current validation. Returns the newest version when settings already match. A deleted object can be restored from an earlier snapshot; deletion and erased snapshots return 409. Restoring an MCP server brings back its settings, never its credentials: a deleted server comes back without them, and going back to another OAuth client revokes the server's OAuth credentials, as an update does. If that client needs a secret that is no longer stored, restore returns 422, and you set the client and its secret with an update. An automatically registered client is never registered again: restore keeps the current registration, or returns 409 when the saved server URL, issuer or redirect URIs need another one. After you restore a retention policy, send the same limits to PUT /retention_policies until it returns `rederive_complete: true`, so that every existing vector store follows them.

### Example Usage

<!-- UsageSnippet language="go" operationID="restoreConfigVersion" method="post" path="/api/v1/llm/config_versions/{version_id}/restore" -->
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

    res, err := s.Llm.ConfigVersions.Restore(ctx, "a072609f-5358-47d1-b922-bcf1cbe051ed", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.ConfigVersion != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         | Example                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |                                                                     |
| `versionID`                                                         | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 | a072609f-5358-47d1-b922-bcf1cbe051ed                                |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |                                                                     |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |                                                                     |

### Response

**[*operations.RestoreConfigVersionResponse](../../models/operations/restoreconfigversionresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |