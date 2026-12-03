# Llm.Labelling

## Overview

### Available Operations

* [CreateProject](#createproject) - Create a labelling project
* [ListProjects](#listprojects) - List labelling projects
* [GetProject](#getproject) - Get a labelling project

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

    res, err := s.Llm.Labelling.GetProject(ctx, "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.LabellingProject != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `projectID`                                                         | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetLabellingProjectResponse](../../models/operations/getlabellingprojectresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |