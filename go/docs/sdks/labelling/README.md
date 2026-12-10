# Llm.Labelling

## Overview

### Available Operations

* [CreateProject](#createproject) - Create a labelling project
* [ListProjects](#listprojects) - List labelling projects
* [GetProject](#getproject) - Get a labelling project
* [AssignItems](#assignitems) - Assign a labelling project's items
* [GetQueue](#getqueue) - Get the caller's labelling queue
* [GetReviewNext](#getreviewnext) - Get the next item to review
* [CreateExport](#createexport) - Freeze a labelling export
* [ListExports](#listexports) - List a labelling project's versions
* [ListExportItems](#listexportitems) - Read a labelling export's items
* [GetExportSchemas](#getexportschemas) - Read a labelling export's question schemas
* [PublishExport](#publishexport) - Record a labelling export's commit
* [SaveLabel](#savelabel) - Save a label
* [SkipSlot](#skipslot) - Skip a slot
* [ExcludeItem](#excludeitem) - Exclude an item
* [RestoreItem](#restoreitem) - Restore an excluded item
* [ReviewItem](#reviewitem) - Review an item

## CreateProject

Creates a labelling project from a question schema and a JSONL items file the caller uploaded with purpose `user_data`. Needs `can_write_llm_labelling` on the organization (403 `labelling_manager_required`); the creator manages the project. Every labeller and reviewer must be a member of the organization (400 `labelling_person_not_member`). One import runs per organization at a time; a second answers 409 `labelling_import_in_progress`.

### Example Usage

<!-- UsageSnippet language="go" operationID="createLabellingProject" method="post" path="/api/v1/llm/labelling/projects" -->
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

    res, err := s.Llm.Labelling.CreateProject(ctx, components.CreateLabellingProjectRequest{
        Name: "<value>",
        Questions: []any{
            "<value 1>",
            "<value 2>",
            "<value 3>",
        },
        LabelsPerItem: components.CreateLabellingProjectRequestLabelsPerItemOne,
        ReviewRule: components.CreateLabellingProjectRequestReviewRuleAll,
        LabellerUserIds: []string{
            "<value 1>",
            "<value 2>",
        },
        ReviewerUserIds: []string{
            "<value 1>",
            "<value 2>",
            "<value 3>",
        },
        Source: components.CreateLabellingProjectRequestSource{
            Type: components.CreateLabellingProjectRequestTypeEvalRun,
        },
        ItemsFileID: "<id>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingProject != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `request`                                                                                            | [components.CreateLabellingProjectRequest](../../models/components/createlabellingprojectrequest.md) | :heavy_check_mark:                                                                                   | The request object to use for the request.                                                           |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.CreateLabellingProjectResponse](../../models/operations/createlabellingprojectresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ListProjects

Lists the labelling projects the caller can see, by creation date. A holder of `can_list_llm_resources` sees every project of the organization; anyone else sees the projects they created or that name them as labeller or reviewer.

### Example Usage

<!-- UsageSnippet language="go" operationID="listLabellingProjects" method="get" path="/api/v1/llm/labelling/projects" -->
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

    res, err := s.Llm.Labelling.ListProjects(ctx, operations.ListLabellingProjectsRequest{})
    if err != nil {
        log.Fatal(err)
    }
    if res.ListLabellingProjectsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `request`                                                                                          | [operations.ListLabellingProjectsRequest](../../models/operations/listlabellingprojectsrequest.md) | :heavy_check_mark:                                                                                 | The request object to use for the request.                                                         |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.ListLabellingProjectsResponse](../../models/operations/listlabellingprojectsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetProject

Returns a labelling project the caller reads: a manager of it (its creator or an organization admin) or a person named on it. Any other id answers 404.

### Example Usage

<!-- UsageSnippet language="go" operationID="getLabellingProject" method="get" path="/api/v1/llm/labelling/projects/{project_id}" -->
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

    res, err := s.Llm.Labelling.GetProject(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingProject != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `projectID`                                                                                    | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.GetLabellingProjectResponse](../../models/operations/getlabellingprojectresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## AssignItems

A manager of the project assigns labeller slots. `split` fills every unassigned slot of the items that are not excluded, in item order, round-robin over the given labellers, never giving a person two slots of one item. `move` gives up to `count` of one person's unlabelled slots on items to label to another labeller, in item order, skipping items the target already holds; saved labels never move. Answers how many slots were assigned. Errors: 403 `labelling_manager_required`; 400 `labelling_invalid_assignment` (with `user_id`) when a receiving person is not a labeller of the project, or a move names the same person twice; 409 `labelling_project_archived`; 404 for a project the caller does not read.

### Example Usage

<!-- UsageSnippet language="go" operationID="assignLabellingItems" method="post" path="/api/v1/llm/labelling/projects/{project_id}/assignments" -->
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

    res, err := s.Llm.Labelling.AssignItems(ctx, "<id>", components.CreateAssignLabellingItemsRequestSplit(
        components.AssignLabellingItemsSplit{
            LabellerUserIds: []string{
                "<value 1>",
                "<value 2>",
                "<value 3>",
            },
        },
    ), nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AssignLabellingItemsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `projectID`                                                                                      | `string`                                                                                         | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `body`                                                                                           | [components.AssignLabellingItemsRequest](../../models/components/assignlabellingitemsrequest.md) | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `xOnBehalfOf`                                                                                    | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional external end-user identifier forwarded by the API gateway.                              |
| `xAppID`                                                                                         | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.   |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.AssignLabellingItemsResponse](../../models/operations/assignlabellingitemsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetQueue

The caller's counts in a project and the next slot to label: labels sent back to the caller first, then unlabelled slots in item order, then skipped slots in the order they were skipped. Errors: 403 `labelling_person_required` for an API key, a service account or an exchanged end-user session; 403 `labelling_not_assigned` for a caller who is not a labeller of the project; 404 for a project the caller does not read.

### Example Usage

<!-- UsageSnippet language="go" operationID="getLabellingQueue" method="get" path="/api/v1/llm/labelling/projects/{project_id}/queue" -->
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

    res, err := s.Llm.Labelling.GetQueue(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingQueue != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `projectID`                                                                                    | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.GetLabellingQueueResponse](../../models/operations/getlabellingqueueresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetReviewNext

Holds for the caller, for 15 minutes, the oldest item in review (by position) that they did not label and that no other reviewer holds, and returns it with its labels and the questions the two labels answer differently. An item the caller already holds comes first. An item sent back and labelled again goes to the reviewer who sent it back, while they are still a reviewer of the project. `waiting` counts the items the caller may review; `blocked_own_labels` the items in review they labelled, which wait for another reviewer. `next` is null when none is left. Errors: 403 `labelling_person_required` for an API key, a service account or an exchanged end-user session; 403 `labelling_not_assigned` for a caller who is not a reviewer of the project; 409 `labelling_project_archived` (holding is a write); 404 for a project the caller does not read.

### Example Usage

<!-- UsageSnippet language="go" operationID="getLabellingReviewNext" method="get" path="/api/v1/llm/labelling/projects/{project_id}/review/next" -->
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

    res, err := s.Llm.Labelling.GetReviewNext(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingReviewNext != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `projectID`                                                                                    | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.GetLabellingReviewNextResponse](../../models/operations/getlabellingreviewnextresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## CreateExport

A manager of the project freezes the items accepted now into a pending export, with the schema versions of their final labels. Several pending exports may exist; one can be published for 24 hours after its snapshot. 'eval' and 'chat' need `input_field` and `target`; a target question must be a text or single_choice question of a schema version in the snapshot. Errors: 403 `labelling_manager_required`; 400 `labelling_export_empty` when no item is accepted; 400 `labelling_invalid_export` (with `reason`: `options_not_allowed`, `input_field_required`, `target_required`, `target_question`); 404 for a project the caller does not read.

### Example Usage

<!-- UsageSnippet language="go" operationID="createLabellingExport" method="post" path="/api/v1/llm/labelling/projects/{project_id}/exports" -->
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

    res, err := s.Llm.Labelling.CreateExport(ctx, "<id>", components.CreateLabellingExportRequest{
        Format: components.CreateLabellingExportRequestFormatItems,
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingExport != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `projectID`                                                                                        | `string`                                                                                           | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `body`                                                                                             | [components.CreateLabellingExportRequest](../../models/components/createlabellingexportrequest.md) | :heavy_check_mark:                                                                                 | N/A                                                                                                |
| `xOnBehalfOf`                                                                                      | `*string`                                                                                          | :heavy_minus_sign:                                                                                 | Optional external end-user identifier forwarded by the API gateway.                                |
| `xAppID`                                                                                           | `*string`                                                                                          | :heavy_minus_sign:                                                                                 | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.     |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.CreateLabellingExportResponse](../../models/operations/createlabellingexportresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ListExports

The project's published exports by version, newest first by default. Pending exports are not listed. Errors: 403 `labelling_manager_required`; 400 for an `after` that is not a published export of the project; 404 for a project the caller does not read.

### Example Usage

<!-- UsageSnippet language="go" operationID="listLabellingExports" method="get" path="/api/v1/llm/labelling/projects/{project_id}/exports" -->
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

    res, err := s.Llm.Labelling.ListExports(ctx, operations.ListLabellingExportsRequest{
        ProjectID: "<id>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ListLabellingExportsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [operations.ListLabellingExportsRequest](../../models/operations/listlabellingexportsrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.ListLabellingExportsResponse](../../models/operations/listlabellingexportsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ListExportItems

A page of the items an export holds (accepted at or before its snapshot), in position order, each with its final label, its schema version, who labelled it, who reviewed it and how it was accepted. Works on pending and published exports. Errors: 403 `labelling_manager_required`; 400 for an `after` that is not an item of the export; 404 for an export the caller does not see.

### Example Usage

<!-- UsageSnippet language="go" operationID="listLabellingExportItems" method="get" path="/api/v1/llm/labelling/exports/{export_id}/items" -->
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

    res, err := s.Llm.Labelling.ListExportItems(ctx, operations.ListLabellingExportItemsRequest{
        ExportID: "<id>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ListLabellingExportItemsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                | Type                                                                                                     | Required                                                                                                 | Description                                                                                              |
| -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                    | :heavy_check_mark:                                                                                       | The context to use for the request.                                                                      |
| `request`                                                                                                | [operations.ListLabellingExportItemsRequest](../../models/operations/listlabellingexportitemsrequest.md) | :heavy_check_mark:                                                                                       | The request object to use for the request.                                                               |
| `opts`                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                 | :heavy_minus_sign:                                                                                       | The options for this request.                                                                            |

### Response

**[*operations.ListLabellingExportItemsResponse](../../models/operations/listlabellingexportitemsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetExportSchemas

The questions of every schema version the export's items were labelled with, ascending. Errors: 403 `labelling_manager_required`; 404 for an export the caller does not see.

### Example Usage

<!-- UsageSnippet language="go" operationID="getLabellingExportSchemas" method="get" path="/api/v1/llm/labelling/exports/{export_id}/schemas" -->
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

    res, err := s.Llm.Labelling.GetExportSchemas(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingExportSchemas != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `exportID`                                                                                     | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.GetLabellingExportSchemasResponse](../../models/operations/getlabellingexportschemasresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## PublishExport

Records the repository, branch and commit that hold a pending export's files and gives it the project's next version number. The gateway does not read the repository: it records what the caller committed. Publishing a published export again with the same commit returns it unchanged. Errors: 403 `labelling_manager_required`; 400 when `repository` is not org/name or `commit_sha` is not 40 hexadecimal characters; 409 `labelling_export_not_pending` for an export published with another commit, or pending for more than 24 hours since its snapshot; 404 for an export the caller does not see.

### Example Usage

<!-- UsageSnippet language="go" operationID="publishLabellingExport" method="post" path="/api/v1/llm/labelling/exports/{export_id}/publish" -->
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

    res, err := s.Llm.Labelling.PublishExport(ctx, "<id>", components.PublishLabellingExportRequest{
        Repository: "<value>",
        Branch: "<value>",
        CommitSha: "<value>",
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingExport != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `exportID`                                                                                           | `string`                                                                                             | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `body`                                                                                               | [components.PublishLabellingExportRequest](../../models/components/publishlabellingexportrequest.md) | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `xOnBehalfOf`                                                                                        | `*string`                                                                                            | :heavy_minus_sign:                                                                                   | Optional external end-user identifier forwarded by the API gateway.                                  |
| `xAppID`                                                                                             | `*string`                                                                                            | :heavy_minus_sign:                                                                                   | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.       |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.PublishLabellingExportResponse](../../models/operations/publishlabellingexportresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## SaveLabel

Saves the caller's answers in a slot they hold, checked against the project's current questions, and answers the item's state afterwards. A label can be changed until a review decision exists on it. Errors: 403 `labelling_person_required`; 403 `labelling_not_assigned` when the slot is not the caller's or the caller is no longer a labeller of the project; 400 `labelling_invalid_answers` (with `question_id` and `reason`); 409 `labelling_label_locked` when the item is accepted or excluded, in review with a decision on this label, or sent back on another label; 409 `labelling_project_archived`; 404 for a slot the caller does not see.

### Example Usage

<!-- UsageSnippet language="go" operationID="saveLabellingLabel" method="put" path="/api/v1/llm/labelling/slots/{slot_id}/label" -->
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

    res, err := s.Llm.Labelling.SaveLabel(ctx, "<id>", components.SaveLabellingLabelRequest{
        Answers: map[string]any{
            "key": "<value>",
        },
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.SaveLabellingLabelResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `slotID`                                                                                       | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `body`                                                                                         | [components.SaveLabellingLabelRequest](../../models/components/savelabellinglabelrequest.md)   | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.SaveLabellingLabelResponse](../../models/operations/savelabellinglabelresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## SkipSlot

Moves an unlabelled slot the caller holds, on an item to label, to the end of their queue. The item stays assigned to them. Errors: 403 `labelling_person_required`; 403 `labelling_not_assigned`; 409 `labelling_label_locked` for a labelled slot or an item not to label; 409 `labelling_project_archived`; 404 for a slot the caller does not see.

### Example Usage

<!-- UsageSnippet language="go" operationID="skipLabellingSlot" method="post" path="/api/v1/llm/labelling/slots/{slot_id}/skip" -->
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

    res, err := s.Llm.Labelling.SkipSlot(ctx, "<id>", nil, nil)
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
| `slotID`                                                                                       | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.SkipLabellingSlotResponse](../../models/operations/skiplabellingslotresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ExcludeItem

Reports a problem with an item: it leaves every queue and is never exported until a manager restores it. A manager of the project, or a labeller of it who holds a slot of the item. Excluding an excluded item returns it unchanged. Errors: 403 `labelling_person_required`; 403 `labelling_not_assigned` for anyone else who reads the project; 409 `labelling_item_accepted`; 409 `labelling_project_archived`; 404 for an item the caller does not see.

### Example Usage

<!-- UsageSnippet language="go" operationID="excludeLabellingItem" method="post" path="/api/v1/llm/labelling/items/{item_id}/exclude" -->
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

    res, err := s.Llm.Labelling.ExcludeItem(ctx, "<id>", components.ExcludeLabellingItemRequest{
        Reason: "<value>",
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingItem != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `itemID`                                                                                         | `string`                                                                                         | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `body`                                                                                           | [components.ExcludeLabellingItemRequest](../../models/components/excludelabellingitemrequest.md) | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `xOnBehalfOf`                                                                                    | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional external end-user identifier forwarded by the API gateway.                              |
| `xAppID`                                                                                         | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.   |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.ExcludeLabellingItemResponse](../../models/operations/excludelabellingitemresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## RestoreItem

Puts an excluded item back in the state it had when it was excluded. A manager of the project only. An item that is not excluded is returned unchanged. Errors: 403 `labelling_manager_required`; 409 `labelling_project_archived`; 404 for an item the caller does not see.

### Example Usage

<!-- UsageSnippet language="go" operationID="restoreLabellingItem" method="post" path="/api/v1/llm/labelling/items/{item_id}/restore" -->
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

    res, err := s.Llm.Labelling.RestoreItem(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingItem != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `itemID`                                                                                       | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.RestoreLabellingItemResponse](../../models/operations/restorelabellingitemresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ReviewItem

A reviewer's decision on an item in review: `accept` one label as final, `fix` (the reviewer's answers become final; the labellers' labels stay as they are) or `send_back` one label to its labeller with a comment. No earlier call to the next-item route is needed. Accept and send back carry the `labelled_at` the reviewer saw on the slot. Answers the item's state afterwards. Errors: 403 `labelling_person_required`; 403 `labelling_not_assigned` for a caller who is not a reviewer of the project; 403 `labelling_own_label` when the caller labelled the item; 400 `labelling_invalid_answers` (with `question_id` and `reason`); 400 `labelling_comment_required` or `labelling_comment_too_long` for a send back; 409 `labelling_not_in_review` when the item is not in review or another reviewer holds it; 409 `labelling_label_changed` when the label was saved again since the reviewer saw it; 409 `labelling_project_archived`; 404 for an item the caller does not see, or a slot not of the item.

### Example Usage

<!-- UsageSnippet language="go" operationID="reviewLabellingItem" method="post" path="/api/v1/llm/labelling/items/{item_id}/review" -->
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

    res, err := s.Llm.Labelling.ReviewItem(ctx, "<id>", components.CreateReviewLabellingItemRequestFix(
        components.ReviewLabellingItemFix{
            Answers: map[string]any{
                "key": "<value>",
            },
        },
    ), nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.ReviewLabellingItemResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `itemID`                                                                                       | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `body`                                                                                         | [components.ReviewLabellingItemRequest](../../models/components/reviewlabellingitemrequest.md) | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.ReviewLabellingItemResponse](../../models/operations/reviewlabellingitemresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |