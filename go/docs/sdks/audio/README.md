# Llm.Audio

## Overview

### Available Operations

* [Transcribe](#transcribe) - OpenAI-compatible audio transcription

## Transcribe

Transcribe a multipart file upload using the OpenAI SDK. Supply model, language, prompt and temperature as multipart fields. Only response_format=json and stream=false are supported; unsupported fields are rejected. The native /speech/transcriptions endpoint and its query parameters are unchanged.

### Example Usage

<!-- UsageSnippet language="go" operationID="createAudioTranscription" method="post" path="/api/v1/llm/audio/transcriptions" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"os"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    example, fileErr := os.Open("example.file")
    if fileErr != nil {
        panic(fileErr)
    }

    res, err := s.Llm.Audio.Transcribe(ctx, operations.CreateAudioTranscriptionRequestBody{
        File: operations.CreateAudioTranscriptionFile{
            FileName: "example.file",
            Content: example,
        },
        Model: "auto",
        Language: mka1.Pointer("en"),
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.TranscriptionResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                        | Type                                                                                                             | Required                                                                                                         | Description                                                                                                      |
| ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                                            | :heavy_check_mark:                                                                                               | The context to use for the request.                                                                              |
| `body`                                                                                                           | [operations.CreateAudioTranscriptionRequestBody](../../models/operations/createaudiotranscriptionrequestbody.md) | :heavy_check_mark:                                                                                               | N/A                                                                                                              |
| `xOnBehalfOf`                                                                                                    | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | Optional external end-user identifier forwarded by the API gateway.                                              |
| `xAppID`                                                                                                         | `*string`                                                                                                        | :heavy_minus_sign:                                                                                               | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports.                   |
| `opts`                                                                                                           | [][operations.Option](../../models/operations/option.md)                                                         | :heavy_minus_sign:                                                                                               | The options for this request.                                                                                    |

### Response

**[*operations.CreateAudioTranscriptionResponse](../../models/operations/createaudiotranscriptionresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |