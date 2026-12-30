# Audit

## Overview

### Available Operations

* [ListChanges](#listchanges) - List configuration changes
* [ExportChanges](#exportchanges) - Export configuration changes
* [ListSecurityEvents](#listsecurityevents) - List runtime security events
* [ExportSecurityEvents](#exportsecurityevents) - Export runtime security events
* [ListStreams](#liststreams) - List audit streams
* [CreateStream](#createstream) - Create an audit stream
* [GetStream](#getstream) - Get an audit stream
* [UpdateStream](#updatestream) - Update an audit stream
* [DeleteStream](#deletestream) - Delete an audit stream
* [TestStream](#teststream) - Test an audit stream
* [ExportCases](#exportcases) - Export audit cases
* [ExportCase](#exportcase) - Export one audit case
* [VerifyCaseLedger](#verifycaseledger) - Verify a case's ledger
* [ExportRequests](#exportrequests) - Export gateway requests
* [ExportFindings](#exportfindings) - Export misuse findings
* [ExportFinding](#exportfinding) - Export one misuse finding
* [GetExport](#getexport) - Get a queued export
* [DownloadExport](#downloadexport) - Download a queued export

## ListChanges

Configuration, credential and workflow configuration changes, newest first. Defaults to your organization. Cluster admins may choose another organization or scope=cluster. Requires read:audit and an organization owner or admin role.

### Example Usage

<!-- UsageSnippet language="go" operationID="listConfigChanges" method="get" path="/api/v1/audit/changes" -->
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

    res, err := s.Audit.ListChanges(ctx, operations.ListConfigChangesRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.ConfigChangeList != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                  | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `ctx`                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                      | :heavy_check_mark:                                                                         | The context to use for the request.                                                        |
| `request`                                                                                  | [operations.ListConfigChangesRequest](../../models/operations/listconfigchangesrequest.md) | :heavy_check_mark:                                                                         | The request object to use for the request.                                                 |
| `opts`                                                                                     | [][operations.Option](../../models/operations/option.md)                                   | :heavy_minus_sign:                                                                         | The options for this request.                                                              |

### Response

**[*operations.ListConfigChangesResponse](../../models/operations/listconfigchangesresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ExportChanges

Download configuration, credential and workflow configuration changes as JSON or CSV. CSV stores actor, target and changes as JSON cells. Large exports use the background export job. Requesting or downloading an export is recorded in the audit ledger.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportConfigChanges" method="get" path="/api/v1/audit/changes/export" -->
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

    res, err := s.Audit.ExportChanges(ctx, operations.ExportConfigChangesRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.ConfigChanges != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `request`                                                                                      | [operations.ExportConfigChangesRequest](../../models/operations/exportconfigchangesrequest.md) | :heavy_check_mark:                                                                             | The request object to use for the request.                                                     |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.ExportConfigChangesResponse](../../models/operations/exportconfigchangesresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ListSecurityEvents

Falco runtime security events from the whole cluster, newest first. Cluster admins only: the events belong to no organization and include process command lines. Requires read:audit. Events are kept as long as the deployment keeps its logs.

### Example Usage

<!-- UsageSnippet language="go" operationID="listSecurityEvents" method="get" path="/api/v1/audit/security-events" -->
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

    res, err := s.Audit.ListSecurityEvents(ctx, operations.ListSecurityEventsRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.SecurityEventList != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `request`                                                                                    | [operations.ListSecurityEventsRequest](../../models/operations/listsecurityeventsrequest.md) | :heavy_check_mark:                                                                           | The request object to use for the request.                                                   |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.ListSecurityEventsResponse](../../models/operations/listsecurityeventsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.AuditAPIError | 501, 502                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ExportSecurityEvents

Download Falco runtime security events from the whole cluster as JSON or CSV, newest first. Cluster admins only. CSV stores outputFields as a JSON cell. An export over the row limit is cut off, never queued: x-export-truncated is then true. Each export is recorded in the audit ledger.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportSecurityEvents" method="get" path="/api/v1/audit/security-events/export" -->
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

    res, err := s.Audit.ExportSecurityEvents(ctx, operations.ExportSecurityEventsRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.SecurityEvents != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [operations.ExportSecurityEventsRequest](../../models/operations/exportsecurityeventsrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.ExportSecurityEventsResponse](../../models/operations/exportsecurityeventsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.AuditAPIError | 501, 502                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ListStreams

Your organization's audit streams, oldest first. Requires read:audit and an organization owner or admin role.

### Example Usage

<!-- UsageSnippet language="go" operationID="listAuditStreams" method="get" path="/api/v1/audit/streams" -->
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

    res, err := s.Audit.ListStreams(ctx, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditStreamList != nil {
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

**[*operations.ListAuditStreamsResponse](../../models/operations/listauditstreamsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 401, 403                | application/json        |
| apierrors.AuditAPIError | 501                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CreateStream

Sends your organization's new audit records to an OTLP/HTTP logs endpoint, such as a SIEM or an OpenTelemetry Collector, about 30 seconds after they are written. Records from before the stream existed are not sent; use the exports for those. Delivery is at least once: a retry can repeat a record, with the same mka1.audit.event_id. An organization can have 5 streams. Requires write:audit and an organization owner or admin role.

### Example Usage

<!-- UsageSnippet language="go" operationID="createAuditStream" method="post" path="/api/v1/audit/streams" -->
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

    res, err := s.Audit.CreateStream(ctx, components.AuditStreamInput{
        Name: "Security SIEM",
        Endpoint: "https://siem.example.com/v1/logs",
        Headers: map[string]string{
            "Authorization": "Bearer <siem-token>",
        },
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditStream != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                    | Type                                                                                                                                         | Required                                                                                                                                     | Description                                                                                                                                  | Example                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                        | :heavy_check_mark:                                                                                                                           | The context to use for the request.                                                                                                          |                                                                                                                                              |
| `body`                                                                                                                                       | [components.AuditStreamInput](../../models/components/auditstreaminput.md)                                                                   | :heavy_check_mark:                                                                                                                           | N/A                                                                                                                                          | {<br/>"name": "Security SIEM",<br/>"endpoint": "https://siem.example.com/v1/logs",<br/>"headers": {<br/>"Authorization": "Bearer \u003csiem-token\u003e"<br/>}<br/>} |
| `xOnBehalfOf`                                                                                                                                | `*string`                                                                                                                                    | :heavy_minus_sign:                                                                                                                           | Optional external end-user identifier forwarded by the API gateway.                                                                          |                                                                                                                                              |
| `opts`                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                     | :heavy_minus_sign:                                                                                                                           | The options for this request.                                                                                                                |                                                                                                                                              |

### Response

**[*operations.CreateAuditStreamResponse](../../models/operations/createauditstreamresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.AuditAPIError | 501                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetStream

One stream, with its last delivery and last error. Requires read:audit and an organization owner or admin role.

### Example Usage

<!-- UsageSnippet language="go" operationID="getAuditStream" method="get" path="/api/v1/audit/streams/{stream_id}" -->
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

    res, err := s.Audit.GetStream(ctx, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditStream != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `streamID`                                                          | `string`                                                            | :heavy_check_mark:                                                  | The stream's id.                                                    |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetAuditStreamResponse](../../models/operations/getauditstreamresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 401, 403, 404           | application/json        |
| apierrors.AuditAPIError | 501                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateStream

Changes the fields you send. A record type you add starts from now. Requires write:audit and an organization owner or admin role.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateAuditStream" method="patch" path="/api/v1/audit/streams/{stream_id}" -->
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

    res, err := s.Audit.UpdateStream(ctx, "<id>", components.AuditStreamPatch{
        Enabled: mka1.Pointer(false),
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditStream != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                  | Type                                                                       | Required                                                                   | Description                                                                | Example                                                                    |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `ctx`                                                                      | [context.Context](https://pkg.go.dev/context#Context)                      | :heavy_check_mark:                                                         | The context to use for the request.                                        |                                                                            |
| `streamID`                                                                 | `string`                                                                   | :heavy_check_mark:                                                         | The stream's id.                                                           |                                                                            |
| `body`                                                                     | [components.AuditStreamPatch](../../models/components/auditstreampatch.md) | :heavy_check_mark:                                                         | N/A                                                                        | {<br/>"enabled": false<br/>}                                               |
| `xOnBehalfOf`                                                              | `*string`                                                                  | :heavy_minus_sign:                                                         | Optional external end-user identifier forwarded by the API gateway.        |                                                                            |
| `opts`                                                                     | [][operations.Option](../../models/operations/option.md)                   | :heavy_minus_sign:                                                         | The options for this request.                                              |                                                                            |

### Response

**[*operations.UpdateAuditStreamResponse](../../models/operations/updateauditstreamresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403, 404      | application/json        |
| apierrors.AuditAPIError | 501                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DeleteStream

Stops the stream and deletes its stored headers. Requires write:audit and an organization owner or admin role.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteAuditStream" method="delete" path="/api/v1/audit/streams/{stream_id}" -->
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

    res, err := s.Audit.DeleteStream(ctx, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `streamID`                                                          | `string`                                                            | :heavy_check_mark:                                                  | The stream's id.                                                    |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.DeleteAuditStreamResponse](../../models/operations/deleteauditstreamresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 401, 403, 404           | application/json        |
| apierrors.AuditAPIError | 501                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## TestStream

Sends one test record to the endpoint now, even when the stream is paused, and reports whether the endpoint accepted it. Requires write:audit and an organization owner or admin role.

### Example Usage

<!-- UsageSnippet language="go" operationID="testAuditStream" method="post" path="/api/v1/audit/streams/{stream_id}/test" -->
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

    res, err := s.Audit.TestStream(ctx, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditStreamTest != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `streamID`                                                          | `string`                                                            | :heavy_check_mark:                                                  | The stream's id.                                                    |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.TestAuditStreamResponse](../../models/operations/testauditstreamresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 401, 403, 404           | application/json        |
| apierrors.AuditAPIError | 501                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ExportCases

The organization's audit cases: one row per model response.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportAuditCases" method="get" path="/api/v1/audit/cases/export" -->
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

    res, err := s.Audit.ExportCases(ctx, operations.ExportAuditCasesRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditCaseExportRows != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `ctx`                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                    | :heavy_check_mark:                                                                       | The context to use for the request.                                                      |
| `request`                                                                                | [operations.ExportAuditCasesRequest](../../models/operations/exportauditcasesrequest.md) | :heavy_check_mark:                                                                       | The request object to use for the request.                                               |
| `opts`                                                                                   | [][operations.Option](../../models/operations/option.md)                                 | :heavy_minus_sign:                                                                       | The options for this request.                                                            |

### Response

**[*operations.ExportAuditCasesResponse](../../models/operations/exportauditcasesresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ExportCase

One case. json and html return the case with its timeline and artifacts; csv and ndjson return its ledger entries. In json, whatModelSaw holds the complete input each model call received.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportAuditCase" method="get" path="/api/v1/audit/cases/{response_id}/export" -->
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

    res, err := s.Audit.ExportCase(ctx, "<id>", operations.ExportAuditCaseFormatJSON.ToPointer(), nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditCaseDetail != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                        | Type                                                                                                                                                                                                                                                                             | Required                                                                                                                                                                                                                                                                         | Description                                                                                                                                                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                               | The context to use for the request.                                                                                                                                                                                                                                              |
| `responseID`                                                                                                                                                                                                                                                                     | `string`                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                               | The response id of the case.                                                                                                                                                                                                                                                     |
| `format`                                                                                                                                                                                                                                                                         | [*operations.ExportAuditCaseFormat](../../models/operations/exportauditcaseformat.md)                                                                                                                                                                                            | :heavy_minus_sign:                                                                                                                                                                                                                                                               | N/A                                                                                                                                                                                                                                                                              |
| `orgID`                                                                                                                                                                                                                                                                          | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Target organization ID. Cluster admins may pass another organization's ID (omitting it defaults to the caller's org on list/metrics endpoints, or searches across all organizations on single-resource lookups); non-cluster-admin callers may only pass their own organization. |
| `xOnBehalfOf`                                                                                                                                                                                                                                                                    | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                              |
| `opts`                                                                                                                                                                                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                               | The options for this request.                                                                                                                                                                                                                                                    |

### Response

**[*operations.ExportAuditCaseResponse](../../models/operations/exportauditcaseresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403, 404      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## VerifyCaseLedger

Recomputes the hash chain of every ledger chain the case's entries belong to. A changed, missing or reordered entry makes the chain invalid. Chains are checked from the last entry retention deleted, if any.

### Example Usage

<!-- UsageSnippet language="go" operationID="verifyAuditCaseLedger" method="get" path="/api/v1/audit/cases/{response_id}/ledger/verify" -->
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

    res, err := s.Audit.VerifyCaseLedger(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LedgerVerification != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                        | Type                                                                                                                                                                                                                                                                             | Required                                                                                                                                                                                                                                                                         | Description                                                                                                                                                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                               | The context to use for the request.                                                                                                                                                                                                                                              |
| `responseID`                                                                                                                                                                                                                                                                     | `string`                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                               | The response id of the case.                                                                                                                                                                                                                                                     |
| `orgID`                                                                                                                                                                                                                                                                          | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Target organization ID. Cluster admins may pass another organization's ID (omitting it defaults to the caller's org on list/metrics endpoints, or searches across all organizations on single-resource lookups); non-cluster-admin callers may only pass their own organization. |
| `xOnBehalfOf`                                                                                                                                                                                                                                                                    | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                              |
| `opts`                                                                                                                                                                                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                               | The options for this request.                                                                                                                                                                                                                                                    |

### Response

**[*operations.VerifyAuditCaseLedgerResponse](../../models/operations/verifyauditcaseledgerresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403, 404      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ExportRequests

The organization's API requests as the gateway logged them: one row per request.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportGatewayRequests" method="get" path="/api/v1/audit/requests/export" -->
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

    res, err := s.Audit.ExportRequests(ctx, operations.ExportGatewayRequestsRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.GatewayRequestExportRows != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `request`                                                                                          | [operations.ExportGatewayRequestsRequest](../../models/operations/exportgatewayrequestsrequest.md) | :heavy_check_mark:                                                                                 | The request object to use for the request.                                                         |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.ExportGatewayRequestsResponse](../../models/operations/exportgatewayrequestsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ExportFindings

The organization's misuse findings, newest first.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportMisuseFindings" method="get" path="/api/v1/audit/misuse/findings/export" -->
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

    res, err := s.Audit.ExportFindings(ctx, operations.ExportMisuseFindingsRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.MisuseFindingExportRows != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [operations.ExportMisuseFindingsRequest](../../models/operations/exportmisusefindingsrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.ExportMisuseFindingsResponse](../../models/operations/exportmisusefindingsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ExportFinding

One finding with its actions and ledger events, as CSV.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportMisuseFinding" method="get" path="/api/v1/audit/misuse/findings/{finding_id}/export" -->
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

    res, err := s.Audit.ExportFinding(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                        | Type                                                                                                                                                                                                                                                                             | Required                                                                                                                                                                                                                                                                         | Description                                                                                                                                                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                               | The context to use for the request.                                                                                                                                                                                                                                              |
| `findingID`                                                                                                                                                                                                                                                                      | `string`                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                               | The finding id.                                                                                                                                                                                                                                                                  |
| `orgID`                                                                                                                                                                                                                                                                          | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Target organization ID. Cluster admins may pass another organization's ID (omitting it defaults to the caller's org on list/metrics endpoints, or searches across all organizations on single-resource lookups); non-cluster-admin callers may only pass their own organization. |
| `xOnBehalfOf`                                                                                                                                                                                                                                                                    | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                              |
| `opts`                                                                                                                                                                                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                               | The options for this request.                                                                                                                                                                                                                                                    |

### Response

**[*operations.ExportMisuseFindingResponse](../../models/operations/exportmisusefindingresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403, 404      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetExport

The status of a list export that was queued because it matched more rows than one response returns.

### Example Usage

<!-- UsageSnippet language="go" operationID="getAuditExport" method="get" path="/api/v1/audit/exports/{export_id}" -->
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

    res, err := s.Audit.GetExport(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AuditExport != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                        | Type                                                                                                                                                                                                                                                                             | Required                                                                                                                                                                                                                                                                         | Description                                                                                                                                                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                               | The context to use for the request.                                                                                                                                                                                                                                              |
| `exportID`                                                                                                                                                                                                                                                                       | `string`                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                               | The export_id a list export returned with 202.                                                                                                                                                                                                                                   |
| `orgID`                                                                                                                                                                                                                                                                          | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Target organization ID. Cluster admins may pass another organization's ID (omitting it defaults to the caller's org on list/metrics endpoints, or searches across all organizations on single-resource lookups); non-cluster-admin callers may only pass their own organization. |
| `xOnBehalfOf`                                                                                                                                                                                                                                                                    | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                              |
| `opts`                                                                                                                                                                                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                               | The options for this request.                                                                                                                                                                                                                                                    |

### Response

**[*operations.GetAuditExportResponse](../../models/operations/getauditexportresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403, 404      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DownloadExport

The file of a completed export, with every matching row in the format the export was requested in. Files are deleted seven days after they complete.

### Example Usage

<!-- UsageSnippet language="go" operationID="downloadAuditExport" method="get" path="/api/v1/audit/exports/{export_id}/download" -->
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

    res, err := s.Audit.DownloadExport(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Maps != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                                                                                                                                                                                        | Type                                                                                                                                                                                                                                                                             | Required                                                                                                                                                                                                                                                                         | Description                                                                                                                                                                                                                                                                      |
| -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                                                                                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                                                                                                                                                                                            | :heavy_check_mark:                                                                                                                                                                                                                                                               | The context to use for the request.                                                                                                                                                                                                                                              |
| `exportID`                                                                                                                                                                                                                                                                       | `string`                                                                                                                                                                                                                                                                         | :heavy_check_mark:                                                                                                                                                                                                                                                               | The export_id a list export returned with 202.                                                                                                                                                                                                                                   |
| `orgID`                                                                                                                                                                                                                                                                          | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Target organization ID. Cluster admins may pass another organization's ID (omitting it defaults to the caller's org on list/metrics endpoints, or searches across all organizations on single-resource lookups); non-cluster-admin callers may only pass their own organization. |
| `xOnBehalfOf`                                                                                                                                                                                                                                                                    | `*string`                                                                                                                                                                                                                                                                        | :heavy_minus_sign:                                                                                                                                                                                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                                                                                                                                                                                              |
| `opts`                                                                                                                                                                                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                                                                                                                                                                                         | :heavy_minus_sign:                                                                                                                                                                                                                                                               | The options for this request.                                                                                                                                                                                                                                                    |

### Response

**[*operations.DownloadAuditExportResponse](../../models/operations/downloadauditexportresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.AuditAPIError | 400, 401, 403, 404, 409 | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |