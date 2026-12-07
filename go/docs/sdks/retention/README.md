# Retention

## Overview

Org retention policy API. Org admins cap, in days, how long the organization's vector stores and files live. The cap is a ceiling, never an extension.

### Available Operations

* [GetRetentionPolicy](#getretentionpolicy) - Get the organization's retention policy
* [UpdateRetentionPolicy](#updateretentionpolicy) - Set the organization's retention policy

## GetRetentionPolicy

How many days the organization lets its vector stores and files live; `null` is no cap. A ceiling, never an extension: a vector store or file lives for the shorter of its own expiry and the organization's cap, and one with no expiry of its own gets the cap.

### Example Usage

<!-- UsageSnippet language="go" operationID="getRetentionPolicy" method="get" path="/api/v1/llm/retention_policies" -->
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

    res, err := s.Retention.GetRetentionPolicy(ctx)
    if err != nil {
        log.Fatal(err)
    }
    if res.RetentionPolicyResponse != nil {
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

**[*operations.GetRetentionPolicyResponse](../../models/operations/getretentionpolicyresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## UpdateRetentionPolicy

Replace both caps: `days` is 1 to 365, and `null` clears a cap. A ceiling, never an extension: a vector store or file lives for the shorter of its own expiry and the organization's cap, and one with no expiry of its own gets the cap. Applies within 10 seconds on every gateway replica. A lower vector-store cap applies to existing vector stores at once: every store idle for longer than it expires on this request and is deleted by the hourly cleanup (up to 1000 vector stores per run), and raising the cap again does not bring it back. A lower file cap deletes every file older than it by the hourly cleanup (up to 1000 files per run), including files attached to vector stores, whose content then leaves those stores' search results; raising or clearing it before then keeps the files not yet deleted. The response says what the change did to existing vector stores: `stores_rederived` had their expiry changed, and `stores_expired` of them expired at once. Applying the cap to existing vector stores stops once the request has run 20 seconds, or at a database error; `rederive_complete: false` means the policy is saved but some vector stores still have their old expiry, and repeating the same request continues where it stopped.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateRetentionPolicy" method="put" path="/api/v1/llm/retention_policies" -->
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

    res, err := s.Retention.UpdateRetentionPolicy(ctx, components.UpdateRetentionPolicyRequest{
        VectorStores: &components.UpdateRetentionPolicyRequestVectorStores{
            Days: 30,
        },
        Files: nil,
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.UpdateRetentionPolicyResponse != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                          | Type                                                                                               | Required                                                                                           | Description                                                                                        |
| -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                              | [context.Context](https://pkg.go.dev/context#Context)                                              | :heavy_check_mark:                                                                                 | The context to use for the request.                                                                |
| `request`                                                                                          | [components.UpdateRetentionPolicyRequest](../../models/components/updateretentionpolicyrequest.md) | :heavy_check_mark:                                                                                 | The request object to use for the request.                                                         |
| `opts`                                                                                             | [][operations.Option](../../models/operations/option.md)                                           | :heavy_minus_sign:                                                                                 | The options for this request.                                                                      |

### Response

**[*operations.UpdateRetentionPolicyResponse](../../models/operations/updateretentionpolicyresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |