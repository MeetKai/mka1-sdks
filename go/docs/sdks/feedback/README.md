# Llm.Feedback

## Overview

### Available Operations

* [CreateCompletionFeedback](#createcompletionfeedback) - Submit feedback for chat completion
* [ListCompletionFeedback](#listcompletionfeedback) - List chat completion feedback
* [GetCompletionFeedback](#getcompletionfeedback) - Retrieve feedback by completion ID
* [UpdateCompletionFeedback](#updatecompletionfeedback) - Update existing completion feedback
* [BatchGetCompletionFeedback](#batchgetcompletionfeedback) - Batch retrieve feedback for multiple completions
* [CreateResponseFeedback](#createresponsefeedback) - Submit feedback for response
* [ListResponseFeedback](#listresponsefeedback) - List response feedback
* [GetResponseFeedback](#getresponsefeedback) - Retrieve feedback by response ID
* [UpdateResponseFeedback](#updateresponsefeedback) - Update existing response feedback
* [BatchGetResponseFeedback](#batchgetresponsefeedback) - Batch retrieve feedback for multiple responses
* [ExportCompletionFeedback](#exportcompletionfeedback) - Export completion feedback as CSV
* [ExportResponseFeedback](#exportresponsefeedback) - Export response feedback as CSV
* [StartExport](#startexport) - Start feedback export
* [GetExportStatus](#getexportstatus) - Get feedback export status
* [GetResponseFeedbackStats](#getresponsefeedbackstats) - Count response feedback ratings
* [GetCompletionFeedbackStats](#getcompletionfeedbackstats) - Count completion feedback ratings

## CreateCompletionFeedback

Submit user feedback for a specific chat completion to track satisfaction and model performance. Each completion can only receive feedback once.

### Example Usage

<!-- UsageSnippet language="go" operationID="createCompletionFeedback" method="post" path="/api/v1/llm/feedback/completions" -->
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

    res, err := s.Llm.Feedback.CreateCompletionFeedback(ctx, components.CreateFeedbackRequest{
        ID: "chatcmpl-abc123def456",
        Rating: components.CreateFeedbackRequestRatingThumbsUp.ToPointer(),
        Description: mka1.Pointer("The response was accurate and helpful."),
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.CreateFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                         | Type                                                                                                              | Required                                                                                                          | Description                                                                                                       | Example                                                                                                           |
| ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                             | [context.Context](https://pkg.go.dev/context#Context)                                                             | :heavy_check_mark:                                                                                                | The context to use for the request.                                                                               |                                                                                                                   |
| `body`                                                                                                            | [components.CreateFeedbackRequest](../../models/components/createfeedbackrequest.md)                              | :heavy_check_mark:                                                                                                | N/A                                                                                                               | {<br/>"id": "chatcmpl-abc123def456",<br/>"rating": "thumbs_up",<br/>"description": "The response was accurate and helpful."<br/>} |
| `xOnBehalfOf`                                                                                                     | `*string`                                                                                                         | :heavy_minus_sign:                                                                                                | Optional external end-user identifier forwarded by the API gateway.                                               |                                                                                                                   |
| `xAppID`                                                                                                          | `*string`                                                                                                         | :heavy_minus_sign:                                                                                                | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.                    |                                                                                                                   |
| `opts`                                                                                                            | [][operations.Option](../../models/operations/option.md)                                                          | :heavy_minus_sign:                                                                                                | The options for this request.                                                                                     |                                                                                                                   |

### Response

**[*operations.CreateCompletionFeedbackResponse](../../models/operations/createcompletionfeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ListCompletionFeedback

Retrieves a paginated list of feedback entries recorded on the caller's chat completions, ordered by the completion's creation date. Filter by rating, exact model ID and creation time (`created_from` inclusive, `created_to` exclusive). A non-empty `agent_id` applies to response feedback only and answers 400 here. An `after` cursor that no longer resolves to a completion visible to the caller returns 400; restart pagination from the first page.

### Example Usage

<!-- UsageSnippet language="go" operationID="listCompletionFeedback" method="get" path="/api/v1/llm/feedback/completions" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/types"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.ListCompletionFeedback(ctx, operations.ListCompletionFeedbackRequest{
        Model: mka1.Pointer("meetkai:functionary-urdu-mini-pak"),
        CreatedFrom: types.MustNewTimeFromString("2024-01-15T00:00:00Z"),
        CreatedTo: types.MustNewTimeFromString("2024-01-16T00:00:00Z"),
        After: mka1.Pointer("chatcmpl-abc123def456"),
        Limit: mka1.Pointer[int64](25),
        Rating: operations.ListCompletionFeedbackRatingThumbsUp.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ListFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `request`                                                                                            | [operations.ListCompletionFeedbackRequest](../../models/operations/listcompletionfeedbackrequest.md) | :heavy_check_mark:                                                                                   | The request object to use for the request.                                                           |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.ListCompletionFeedbackResponse](../../models/operations/listcompletionfeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetCompletionFeedback

Retrieves the existing feedback rating and description for a specific chat completion.

### Example Usage

<!-- UsageSnippet language="go" operationID="getCompletionFeedback" method="get" path="/api/v1/llm/feedback/completions/{id}" -->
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

    res, err := s.Llm.Feedback.GetCompletionFeedback(ctx, "chatcmpl-abc123def456", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GetFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `id`                                                                                           | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            | chatcmpl-abc123def456                                                                          |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |                                                                                                |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |                                                                                                |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.GetCompletionFeedbackResponse](../../models/operations/getcompletionfeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## UpdateCompletionFeedback

Updates or modifies existing feedback for a specific chat completion. Useful for allowing users to revise their initial submissions.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateCompletionFeedback" method="put" path="/api/v1/llm/feedback/completions/{id}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"github.com/MeetKai/mka1-sdks/go/optionalnullable"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.UpdateCompletionFeedback(ctx, "chatcmpl-abc123def456", operations.UpdateCompletionFeedbackRequestBody{
        Rating: optionalnullable.From(mka1.Pointer(operations.UpdateCompletionFeedbackRatingThumbsDown)),
        Description: optionalnullable.From(mka1.Pointer("Could be more detailed.")),
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.UpdateFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                        | Type                                                                                                             | Required                                                                                                         | Description                                                                                                      | Example                                                                                                          |
| ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                            | :heavy_check_mark:                                                                                               | The context to use for the request.                                                                              |                                                                                                                  |
| `id`                                                                                                             | `string`                                                                                                         | :heavy_check_mark:                                                                                               | N/A                                                                                                              | chatcmpl-abc123def456                                                                                            |
| `body`                                                                                                           | [operations.UpdateCompletionFeedbackRequestBody](../../models/operations/updatecompletionfeedbackrequestbody.md) | :heavy_check_mark:                                                                                               | N/A                                                                                                              |                                                                                                                  |
| `xOnBehalfOf`                                                                                                    | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                              |                                                                                                                  |
| `xAppID`                                                                                                         | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.                   |                                                                                                                  |
| `opts`                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                         | :heavy_minus_sign:                                                                                               | The options for this request.                                                                                    |                                                                                                                  |

### Response

**[*operations.UpdateCompletionFeedbackResponse](../../models/operations/updatecompletionfeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## BatchGetCompletionFeedback

Retrieves feedback for multiple chat completions in a single batch request.

### Example Usage

<!-- UsageSnippet language="go" operationID="batchGetCompletionFeedback" method="post" path="/api/v1/llm/feedback/completions/batch" -->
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

    res, err := s.Llm.Feedback.BatchGetCompletionFeedback(ctx, components.BatchGetFeedbackRequest{
        Ids: []string{
            "chatcmpl-abc123def456",
            "chatcmpl-missing123",
        },
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.BatchGetFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `body`                                                                                         | [components.BatchGetFeedbackRequest](../../models/components/batchgetfeedbackrequest.md)       | :heavy_check_mark:                                                                             | N/A                                                                                            | {<br/>"ids": [<br/>"chatcmpl-abc123",<br/>"chatcmpl-def456",<br/>"resp-xyz789"<br/>]<br/>}     |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |                                                                                                |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |                                                                                                |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.BatchGetCompletionFeedbackResponse](../../models/operations/batchgetcompletionfeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## CreateResponseFeedback

Submit user feedback for a specific agent response to track satisfaction and model performance. Each response can only receive feedback once.

### Example Usage

<!-- UsageSnippet language="go" operationID="createResponseFeedback" method="post" path="/api/v1/llm/feedback/responses" -->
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

    res, err := s.Llm.Feedback.CreateResponseFeedback(ctx, components.CreateFeedbackRequest{
        ID: "resp-xyz789",
        Rating: components.CreateFeedbackRequestRatingThumbsDown.ToPointer(),
        Description: mka1.Pointer("The response missed key details."),
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.CreateFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                         | Type                                                                                                              | Required                                                                                                          | Description                                                                                                       | Example                                                                                                           |
| ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                             | [context.Context](https://pkg.go.dev/context#Context)                                                             | :heavy_check_mark:                                                                                                | The context to use for the request.                                                                               |                                                                                                                   |
| `body`                                                                                                            | [components.CreateFeedbackRequest](../../models/components/createfeedbackrequest.md)                              | :heavy_check_mark:                                                                                                | N/A                                                                                                               | {<br/>"id": "chatcmpl-abc123def456",<br/>"rating": "thumbs_up",<br/>"description": "The response was accurate and helpful."<br/>} |
| `xOnBehalfOf`                                                                                                     | `*string`                                                                                                         | :heavy_minus_sign:                                                                                                | Optional external end-user identifier forwarded by the API gateway.                                               |                                                                                                                   |
| `xAppID`                                                                                                          | `*string`                                                                                                         | :heavy_minus_sign:                                                                                                | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.                    |                                                                                                                   |
| `opts`                                                                                                            | [][operations.Option](../../models/operations/option.md)                                                          | :heavy_minus_sign:                                                                                                | The options for this request.                                                                                     |                                                                                                                   |

### Response

**[*operations.CreateResponseFeedbackResponse](../../models/operations/createresponsefeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ListResponseFeedback

Retrieves a paginated list of feedback entries recorded on the caller's agent responses, ordered by the response's creation date. Filter by rating, exact model ID, agent ID and creation time (`created_from` inclusive, `created_to` exclusive); each item carries its `agent_id`. An `after` cursor that no longer resolves to a response visible to the caller — including responses that have since been deleted — returns 400; restart pagination from the first page.

### Example Usage

<!-- UsageSnippet language="go" operationID="listResponseFeedback" method="get" path="/api/v1/llm/feedback/responses" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/types"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.ListResponseFeedback(ctx, operations.ListResponseFeedbackRequest{
        Model: mka1.Pointer("meetkai:functionary-urdu-mini-pak"),
        CreatedFrom: types.MustNewTimeFromString("2024-01-15T00:00:00Z"),
        CreatedTo: types.MustNewTimeFromString("2024-01-16T00:00:00Z"),
        AgentID: mka1.Pointer("agent_support_bot"),
        After: mka1.Pointer("resp-xyz789"),
        Limit: mka1.Pointer[int64](25),
        Rating: operations.ListResponseFeedbackRatingThumbsDown.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ListFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `request`                                                                                        | [operations.ListResponseFeedbackRequest](../../models/operations/listresponsefeedbackrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.ListResponseFeedbackResponse](../../models/operations/listresponsefeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetResponseFeedback

Retrieves the existing feedback rating and description for a specific agent response.

### Example Usage

<!-- UsageSnippet language="go" operationID="getResponseFeedback" method="get" path="/api/v1/llm/feedback/responses/{id}" -->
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

    res, err := s.Llm.Feedback.GetResponseFeedback(ctx, "resp-xyz789", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.GetFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `id`                                                                                           | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            | resp-xyz789                                                                                    |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |                                                                                                |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |                                                                                                |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.GetResponseFeedbackResponse](../../models/operations/getresponsefeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## UpdateResponseFeedback

Updates or modifies existing feedback for a specific agent response. Useful for allowing users to revise their initial submissions.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateResponseFeedback" method="put" path="/api/v1/llm/feedback/responses/{id}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"github.com/MeetKai/mka1-sdks/go/optionalnullable"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.UpdateResponseFeedback(ctx, "resp-xyz789", operations.UpdateResponseFeedbackRequestBody{
        Rating: optionalnullable.From(mka1.Pointer(operations.UpdateResponseFeedbackRatingThumbsUp)),
        Description: optionalnullable.From(mka1.Pointer("Updated after retry, now good.")),
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.UpdateFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                    | Type                                                                                                         | Required                                                                                                     | Description                                                                                                  | Example                                                                                                      |
| ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                        | :heavy_check_mark:                                                                                           | The context to use for the request.                                                                          |                                                                                                              |
| `id`                                                                                                         | `string`                                                                                                     | :heavy_check_mark:                                                                                           | N/A                                                                                                          | resp-xyz789                                                                                                  |
| `body`                                                                                                       | [operations.UpdateResponseFeedbackRequestBody](../../models/operations/updateresponsefeedbackrequestbody.md) | :heavy_check_mark:                                                                                           | N/A                                                                                                          |                                                                                                              |
| `xOnBehalfOf`                                                                                                | `*string`                                                                                                    | :heavy_minus_sign:                                                                                           | Optional external end-user identifier forwarded by the API gateway.                                          |                                                                                                              |
| `xAppID`                                                                                                     | `*string`                                                                                                    | :heavy_minus_sign:                                                                                           | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.               |                                                                                                              |
| `opts`                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                     | :heavy_minus_sign:                                                                                           | The options for this request.                                                                                |                                                                                                              |

### Response

**[*operations.UpdateResponseFeedbackResponse](../../models/operations/updateresponsefeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## BatchGetResponseFeedback

Retrieves feedback for multiple agent responses in a single batch request.

### Example Usage

<!-- UsageSnippet language="go" operationID="batchGetResponseFeedback" method="post" path="/api/v1/llm/feedback/responses/batch" -->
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

    res, err := s.Llm.Feedback.BatchGetResponseFeedback(ctx, components.BatchGetFeedbackRequest{
        Ids: []string{
            "resp-xyz789",
            "resp-missing123",
        },
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.BatchGetFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    | Example                                                                                        |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |                                                                                                |
| `body`                                                                                         | [components.BatchGetFeedbackRequest](../../models/components/batchgetfeedbackrequest.md)       | :heavy_check_mark:                                                                             | N/A                                                                                            | {<br/>"ids": [<br/>"chatcmpl-abc123",<br/>"chatcmpl-def456",<br/>"resp-xyz789"<br/>]<br/>}     |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |                                                                                                |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |                                                                                                |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |                                                                                                |

### Response

**[*operations.BatchGetResponseFeedbackResponse](../../models/operations/batchgetresponsefeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ExportCompletionFeedback

Synchronously exports the completion feedback entries visible to the caller as a CSV file, ordered by the creation date of the underlying request. Visibility matches the list endpoint: callers see their own feedback; org owners and admins see their whole team. Filter by rating, exact model ID and creation time (`created_from` inclusive, `created_to` exclusive); a non-empty `agent_id` applies to response feedback only and answers 400 here. The export is capped at 50,000 rows; when the cap is hit the response carries an X-Export-Truncated header and older rows (with the default descending order) are omitted.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportCompletionFeedback" method="get" path="/api/v1/llm/feedback/export/completions" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/types"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.ExportCompletionFeedback(ctx, operations.ExportCompletionFeedbackRequest{
        Model: mka1.Pointer("meetkai:functionary-urdu-mini-pak"),
        CreatedFrom: types.MustNewTimeFromString("2024-01-15T00:00:00Z"),
        CreatedTo: types.MustNewTimeFromString("2024-01-16T00:00:00Z"),
        Rating: operations.ExportCompletionFeedbackRatingThumbsUp.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ResponseStream != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                | Type                                                                                                     | Required                                                                                                 | Description                                                                                              |
| -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                    | :heavy_check_mark:                                                                                       | The context to use for the request.                                                                      |
| `request`                                                                                                | [operations.ExportCompletionFeedbackRequest](../../models/operations/exportcompletionfeedbackrequest.md) | :heavy_check_mark:                                                                                       | The request object to use for the request.                                                               |
| `opts`                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                 | :heavy_minus_sign:                                                                                       | The options for this request.                                                                            |

### Response

**[*operations.ExportCompletionFeedbackResponse](../../models/operations/exportcompletionfeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## ExportResponseFeedback

Synchronously exports the response feedback entries visible to the caller as a CSV file, ordered by the creation date of the underlying request. Visibility matches the list endpoint: callers see their own feedback; org owners and admins see their whole team. Filter by rating, exact model ID and creation time (`created_from` inclusive, `created_to` exclusive); `agent_id` filters by agent and the CSV ends with an agent_id column. The export is capped at 50,000 rows; when the cap is hit the response carries an X-Export-Truncated header and older rows (with the default descending order) are omitted.

### Example Usage

<!-- UsageSnippet language="go" operationID="exportResponseFeedback" method="get" path="/api/v1/llm/feedback/export/responses" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/types"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.ExportResponseFeedback(ctx, operations.ExportResponseFeedbackRequest{
        Model: mka1.Pointer("meetkai:functionary-urdu-mini-pak"),
        CreatedFrom: types.MustNewTimeFromString("2024-01-15T00:00:00Z"),
        CreatedTo: types.MustNewTimeFromString("2024-01-16T00:00:00Z"),
        AgentID: mka1.Pointer("agent_support_bot"),
        Rating: operations.ExportResponseFeedbackRatingThumbsDown.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ResponseStream != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                            | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                | :heavy_check_mark:                                                                                   | The context to use for the request.                                                                  |
| `request`                                                                                            | [operations.ExportResponseFeedbackRequest](../../models/operations/exportresponsefeedbackrequest.md) | :heavy_check_mark:                                                                                   | The request object to use for the request.                                                           |
| `opts`                                                                                               | [][operations.Option](../../models/operations/option.md)                                             | :heavy_minus_sign:                                                                                   | The options for this request.                                                                        |

### Response

**[*operations.ExportResponseFeedbackResponse](../../models/operations/exportresponsefeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## StartExport

Starts a background job to export all feedback data across every tenant to parquet files in S3/R2. Only one export can run simultaneously. Restricted to cluster administrators.

### Example Usage

<!-- UsageSnippet language="go" operationID="startExportFeedback" method="post" path="/api/v1/llm/feedback/export" -->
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

    res, err := s.Llm.Feedback.StartExport(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.StartExportFeedbackResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.StartExportFeedbackResponse](../../models/operations/startexportfeedbackresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetExportStatus

Checks the status and progress of the currently running or most recently completed feedback export job. Restricted to cluster administrators.

### Example Usage

<!-- UsageSnippet language="go" operationID="getExportStatus" method="get" path="/api/v1/llm/feedback/export/status" -->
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

    res, err := s.Llm.Feedback.GetExportStatus(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.GetExportStatusResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                | Type                                                     | Required                                                 | Description                                              |
| -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- | -------------------------------------------------------- |
| `ctx`                                                    | [context.Context](https://pkg.go.dev/context#Context)    | :heavy_check_mark:                                       | The context to use for the request.                      |
| `opts`                                                   | [][operations.Option](../../models/operations/option.md) | :heavy_minus_sign:                                       | The options for this request.                            |

### Response

**[*operations.GetExportStatusResponse](../../models/operations/getexportstatusresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetResponseFeedbackStats

Counts the rated response feedback entries visible to the caller (same visibility as the list endpoint; entries with only a description are not counted). `created_from` (inclusive) and `created_to` (exclusive) are required and at most 92 days apart. Without `group_by`, returns one entry per UTC day that has ratings, oldest first; with `group_by`, one entry per model or agent over the whole window, the 50 largest first, with `group: null` for entries without the value. A query that runs past the 10-second time budget answers 504 with code `feedback_stats_timeout`; ask for a narrower window or add a filter.

### Example Usage

<!-- UsageSnippet language="go" operationID="getResponseFeedbackStats" method="get" path="/api/v1/llm/feedback/stats/responses" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/types"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.GetResponseFeedbackStats(ctx, operations.GetResponseFeedbackStatsRequest{
        Model: mka1.Pointer("meetkai:functionary-urdu-mini-pak"),
        CreatedFrom: types.MustTimeFromString("2024-01-15T00:00:00Z"),
        CreatedTo: types.MustTimeFromString("2024-01-16T00:00:00Z"),
        AgentID: mka1.Pointer("agent_support_bot"),
        GroupBy: operations.GetResponseFeedbackStatsGroupByAgentID.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.FeedbackStatsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                | Type                                                                                                     | Required                                                                                                 | Description                                                                                              |
| -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                    | [context.Context](https://pkg.go.dev/context#Context)                                                    | :heavy_check_mark:                                                                                       | The context to use for the request.                                                                      |
| `request`                                                                                                | [operations.GetResponseFeedbackStatsRequest](../../models/operations/getresponsefeedbackstatsrequest.md) | :heavy_check_mark:                                                                                       | The request object to use for the request.                                                               |
| `opts`                                                                                                   | [][operations.Option](../../models/operations/option.md)                                                 | :heavy_minus_sign:                                                                                       | The options for this request.                                                                            |

### Response

**[*operations.GetResponseFeedbackStatsResponse](../../models/operations/getresponsefeedbackstatsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetCompletionFeedbackStats

Counts the rated completion feedback entries visible to the caller (same visibility as the list endpoint; entries with only a description are not counted). `created_from` (inclusive) and `created_to` (exclusive) are required and at most 92 days apart. Without `group_by`, returns one entry per UTC day that has ratings, oldest first; with `group_by`, one entry per model over the whole window, the 50 largest first, with `group: null` for entries without the value; a non-empty `agent_id` and `group_by=agent_id` apply to response feedback only and answer 400 here. A query that runs past the 10-second time budget answers 504 with code `feedback_stats_timeout`; ask for a narrower window or add a filter.

### Example Usage

<!-- UsageSnippet language="go" operationID="getCompletionFeedbackStats" method="get" path="/api/v1/llm/feedback/stats/completions" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/types"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Llm.Feedback.GetCompletionFeedbackStats(ctx, operations.GetCompletionFeedbackStatsRequest{
        Model: mka1.Pointer("meetkai:functionary-urdu-mini-pak"),
        CreatedFrom: types.MustTimeFromString("2024-01-15T00:00:00Z"),
        CreatedTo: types.MustTimeFromString("2024-01-16T00:00:00Z"),
        GroupBy: operations.GetCompletionFeedbackStatsGroupByModel.ToPointer(),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.FeedbackStatsResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                    | Type                                                                                                         | Required                                                                                                     | Description                                                                                                  |
| ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                        | :heavy_check_mark:                                                                                           | The context to use for the request.                                                                          |
| `request`                                                                                                    | [operations.GetCompletionFeedbackStatsRequest](../../models/operations/getcompletionfeedbackstatsrequest.md) | :heavy_check_mark:                                                                                           | The request object to use for the request.                                                                   |
| `opts`                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                     | :heavy_minus_sign:                                                                                           | The options for this request.                                                                                |

### Response

**[*operations.GetCompletionFeedbackStatsResponse](../../models/operations/getcompletionfeedbackstatsresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |