# ContentMarking

## Overview

AI-content marking API. Org admins turn on signed C2PA content credentials for the organization's generated images, TTS audio and shell-tool files; a cluster admin can force them on for every organization.

### Available Operations

* [GetContentMarking](#getcontentmarking) - Get the organization's AI-content marking
* [UpdateContentMarking](#updatecontentmarking) - Set the organization's AI-content marking
* [GetClusterContentMarking](#getclustercontentmarking) - Get the cluster's forced AI-content marking
* [UpdateClusterContentMarking](#updateclustercontentmarking) - Force AI-content marking on for every organization

## GetContentMarking

Whether the organization marks its AI-generated output with content credentials, and whether a cluster admin forced them on for every organization. Generated images (`/images` and the `image_generation` tool), non-streaming TTS audio and files the shell tool delivers (PDF, DOCX, XLSX, PPTX, PNG, JPEG, WebP, WAV, MP3) carry a signed C2PA manifest that records them as created by the model. A URL-delivered image is then stored as the caller's file and served from a signed gateway URL. Streamed TTS is not marked.

### Example Usage

<!-- UsageSnippet language="go" operationID="getContentMarking" method="get" path="/api/v1/llm/content_marking" -->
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

    res, err := s.ContentMarking.GetContentMarking(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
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

**[*operations.GetContentMarkingResponse](../../models/operations/getcontentmarkingresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## UpdateContentMarking

Turn content credentials on or off for the organization. Generated images (`/images` and the `image_generation` tool), non-streaming TTS audio and files the shell tool delivers (PDF, DOCX, XLSX, PPTX, PNG, JPEG, WebP, WAV, MP3) carry a signed C2PA manifest that records them as created by the model. A URL-delivered image is then stored as the caller's file and served from a signed gateway URL. Streamed TTS is not marked. Turning them on needs a signing certificate on the cluster (400 otherwise); turning them off while a cluster admin forces them on is a 409. Applies within 10 seconds on every gateway replica.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateContentMarking" method="put" path="/api/v1/llm/content_marking" -->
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

    res, err := s.ContentMarking.UpdateContentMarking(ctx, operations.UpdateContentMarkingRequest{
        ContentCredentials: true,
    })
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
| `request`                                                                                        | [operations.UpdateContentMarkingRequest](../../models/operations/updatecontentmarkingrequest.md) | :heavy_check_mark:                                                                               | The request object to use for the request.                                                       |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.UpdateContentMarkingResponse](../../models/operations/updatecontentmarkingresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## GetClusterContentMarking

Whether content credentials are forced on for every organization on this cluster. Generated images (`/images` and the `image_generation` tool), non-streaming TTS audio and files the shell tool delivers (PDF, DOCX, XLSX, PPTX, PNG, JPEG, WebP, WAV, MP3) carry a signed C2PA manifest that records them as created by the model. A URL-delivered image is then stored as the caller's file and served from a signed gateway URL. Streamed TTS is not marked.

### Example Usage

<!-- UsageSnippet language="go" operationID="getClusterContentMarking" method="get" path="/api/v1/llm/content_marking/cluster" -->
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

    res, err := s.ContentMarking.GetClusterContentMarking(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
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

**[*operations.GetClusterContentMarkingResponse](../../models/operations/getclustercontentmarkingresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## UpdateClusterContentMarking

With `forced` on, every organization's generated output carries content credentials, and no organization can turn them off. With it off, each organization's own setting decides. Generated images (`/images` and the `image_generation` tool), non-streaming TTS audio and files the shell tool delivers (PDF, DOCX, XLSX, PPTX, PNG, JPEG, WebP, WAV, MP3) carry a signed C2PA manifest that records them as created by the model. A URL-delivered image is then stored as the caller's file and served from a signed gateway URL. Streamed TTS is not marked. Forcing needs a signing certificate on the cluster (400 otherwise). Applies within 10 seconds on every gateway replica.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateClusterContentMarking" method="put" path="/api/v1/llm/content_marking/cluster" -->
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

    res, err := s.ContentMarking.UpdateClusterContentMarking(ctx, operations.UpdateClusterContentMarkingRequest{
        Forced: true,
    })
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
| `request`                                                                                                      | [operations.UpdateClusterContentMarkingRequest](../../models/operations/updateclustercontentmarkingrequest.md) | :heavy_check_mark:                                                                                             | The request object to use for the request.                                                                     |
| `opts`                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                       | :heavy_minus_sign:                                                                                             | The options for this request.                                                                                  |

### Response

**[*operations.UpdateClusterContentMarkingResponse](../../models/operations/updateclustercontentmarkingresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |