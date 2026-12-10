# ComputePricing

## Overview

### Available Operations

* [GetPricing](#getpricing) - Get the latest committed pricing version
* [PutPricing](#putpricing) - Create an immutable pricing version

## GetPricing

The latest version may be scheduled for the next UTC hour. Before the first version is written this route returns pricing_not_configured.

### Example Usage

<!-- UsageSnippet language="go" operationID="getPricing" method="get" path="/api/v1/compute/pricing" -->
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

    res, err := s.ComputePricing.GetPricing(ctx, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.ComputePricing != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.GetPricingResponse](../../models/operations/getpricingresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |

## PutPricing

Cluster administrators only. A version holds every rate the deployment charges and replaces the one before it whole: a rate left out is a rate removed. Every rate belongs to one backend and is keyed by that backend's name; a compute rate is keyed by its backend, then by SKU. Refused with validation_failed: a rate under a name that is no registered backend, a compute rate under a backend whose compute rates Compute does not own, a rate for a GPU model the hardware catalogue does not hold, and a compute table keyed by SKU alone. If-Match: 0 performs the explicit bootstrap. Every version activates at the next UTC-hour boundary; equivalent idempotent replay precedes version comparison.

### Example Usage

<!-- UsageSnippet language="go" operationID="putPricing" method="put" path="/api/v1/compute/pricing" -->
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

    res, err := s.ComputePricing.PutPricing(ctx, operations.PutPricingRequest{
        IdempotencyKey: "<value>",
        IfMatch: "<value>",
        Body: components.ComputePricingUpdate{
            CPUUsdPerVcpuHour: map[string]map[string]float64{
                "key": map[string]float64{
                    "key": 8369.02,
                    "key1": 846.45,
                },
                "key1": map[string]float64{
                    "key": 9195.51,
                    "key1": 2877.91,
                    "key2": 8725.9,
                },
            },
            GpuUsdPerGpuHour: map[string]map[string]float64{
                "key": map[string]float64{
                    "key": 3987.78,
                    "key1": 8910.55,
                },
                "key1": map[string]float64{
                    "key": 5664.62,
                    "key1": 7829.91,
                },
                "key2": map[string]float64{
                    "key": 7869.23,
                    "key1": 8968.95,
                    "key2": 8181.94,
                },
            },
            VolumeUsdPerGibHour: map[string]float64{
                "key": 8369.02,
                "key1": 846.45,
            },
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.ComputePricing != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                    | Type                                                                         | Required                                                                     | Description                                                                  |
| ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- | ---------------------------------------------------------------------------- |
| `ctx`                                                                        | [context.Context](https://pkg.go.dev/context#Context)                        | :heavy_check_mark:                                                           | The context to use for the request.                                          |
| `request`                                                                    | [operations.PutPricingRequest](../../models/operations/putpricingrequest.md) | :heavy_check_mark:                                                           | The request object to use for the request.                                   |
| `opts`                                                                       | [][operations.Option](../../models/operations/option.md)                     | :heavy_minus_sign:                                                           | The options for this request.                                                |

### Response

**[*operations.PutPricingResponse](../../models/operations/putpricingresponse.md), error**

### Errors

| Error Type         | Status Code        | Content Type       |
| ------------------ | ------------------ | ------------------ |
| apierrors.APIError | 4XX, 5XX           | \*/\*              |