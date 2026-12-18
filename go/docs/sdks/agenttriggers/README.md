# AgentTriggers

## Overview

Start a saved agent's run from an external system by calling a URL. Each trigger has its own URL and secret. Sending a delivery: POST a JSON object or array, with Content-Type application/json and at most 256 KiB, to the trigger's url. The request carries no API key. It must prove it holds the trigger's secret in one of two ways. Signed: the header X-Hub-Signature-256: sha256=<hex>, where <hex> is the HMAC-SHA256 of the exact request body bytes keyed with the secret. This is the signature GitHub webhooks send, so a GitHub webhook set to content type application/json with the secret as its secret can deliver to the url directly. Unsigned, for senders that cannot sign: the secret itself in Authorization: Bearer <secret> or X-Trigger-Secret: <secret>. A request with a signature header is judged by the signature alone. An accepted delivery answers 202 with a JSON object holding object (agent.trigger.delivery), id (the delivery's id), status (accepted) and duplicate (false). The run starts afterwards; the response does not wait for it and never contains its output. Send X-GitHub-Delivery or Idempotency-Key to make a delivery safe to retry: a repeat of the same value within 24 hours answers 202 with duplicate true and starts nothing. The event name is read from X-GitHub-Event or X-Event-Type. A GitHub ping, and an event that allowed_events does not list, answers 200 with status ignored and starts nothing. Other answers: 401 for a missing or wrong signature or secret, and for a url that names no trigger (the two are deliberately indistinguishable); 409 when the trigger is paused; 400 for a body that is not a JSON object or array; 413 for a body over the limit; 415 for another content type; 429 above 60 deliveries a minute; 503 when the delivery could not be started and should be sent again. The run acts as the identity that created the trigger, with the permissions that identity has when the delivery arrives. Nothing in a delivery changes who the run acts as. The delivery's body and event name are untrusted input: they reach the agent as a clearly marked block of data after the trigger's own input, and the agent is told not to follow instructions inside it. Anyone who can influence what the sending system posts (for example the text of an issue or a commit message) can put text in front of the agent, so give the agent only the tools and permissions that are safe with that in mind. A delivery that arrives while the agent is at max_concurrent_runs follows concurrency_overflow: it waits when that is queue and is dropped when that is reject.

### Available Operations

* [ListAgentTriggers](#listagenttriggers) - List webhook triggers for an agent
* [CreateAgentTrigger](#createagenttrigger) - Create a webhook trigger
* [GetAgentTrigger](#getagenttrigger) - Retrieve a webhook trigger
* [UpdateAgentTrigger](#updateagenttrigger) - Update a webhook trigger
* [DeleteAgentTrigger](#deleteagenttrigger) - Delete a webhook trigger
* [PauseAgentTrigger](#pauseagenttrigger) - Pause a webhook trigger
* [ResumeAgentTrigger](#resumeagenttrigger) - Resume a webhook trigger
* [RotateAgentTriggerSecret](#rotateagenttriggersecret) - Replace a webhook trigger's secret

## ListAgentTriggers

List webhook triggers for an agent

### Example Usage

<!-- UsageSnippet language="go" operationID="listAgentTriggers" method="get" path="/api/v1/agents/{agent_id}/triggers" -->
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

    res, err := s.AgentTriggers.ListAgentTriggers(ctx, operations.ListAgentTriggersRequest{
        AgentID: "<id>",
        Status: mka1.Pointer("active,paused"),
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentTriggerList != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                  | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `ctx`                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                      | :heavy_check_mark:                                                                         | The context to use for the request.                                                        |
| `request`                                                                                  | [operations.ListAgentTriggersRequest](../../models/operations/listagenttriggersrequest.md) | :heavy_check_mark:                                                                         | The request object to use for the request.                                                 |
| `opts`                                                                                     | [][operations.Option](../../models/operations/option.md)                                   | :heavy_minus_sign:                                                                         | The options for this request.                                                              |

### Response

**[*operations.ListAgentTriggersResponse](../../models/operations/listagenttriggersresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CreateAgentTrigger

Creates a URL that an external system can POST to in order to start one run of this agent. The response is the only time the trigger's secret is returned: store it then. The caller's identity and permissions are saved with the trigger and every run it starts acts as that identity. Sending a delivery: POST a JSON object or array, with Content-Type application/json and at most 256 KiB, to the trigger's url. The request carries no API key. It must prove it holds the trigger's secret in one of two ways. Signed: the header X-Hub-Signature-256: sha256=<hex>, where <hex> is the HMAC-SHA256 of the exact request body bytes keyed with the secret. This is the signature GitHub webhooks send, so a GitHub webhook set to content type application/json with the secret as its secret can deliver to the url directly. Unsigned, for senders that cannot sign: the secret itself in Authorization: Bearer <secret> or X-Trigger-Secret: <secret>. A request with a signature header is judged by the signature alone. An accepted delivery answers 202 with a JSON object holding object (agent.trigger.delivery), id (the delivery's id), status (accepted) and duplicate (false). The run starts afterwards; the response does not wait for it and never contains its output. Send X-GitHub-Delivery or Idempotency-Key to make a delivery safe to retry: a repeat of the same value within 24 hours answers 202 with duplicate true and starts nothing. The event name is read from X-GitHub-Event or X-Event-Type. A GitHub ping, and an event that allowed_events does not list, answers 200 with status ignored and starts nothing. Other answers: 401 for a missing or wrong signature or secret, and for a url that names no trigger (the two are deliberately indistinguishable); 409 when the trigger is paused; 400 for a body that is not a JSON object or array; 413 for a body over the limit; 415 for another content type; 429 above 60 deliveries a minute; 503 when the delivery could not be started and should be sent again. The run acts as the identity that created the trigger, with the permissions that identity has when the delivery arrives. Nothing in a delivery changes who the run acts as. The delivery's body and event name are untrusted input: they reach the agent as a clearly marked block of data after the trigger's own input, and the agent is told not to follow instructions inside it. Anyone who can influence what the sending system posts (for example the text of an issue or a commit message) can put text in front of the agent, so give the agent only the tools and permissions that are safe with that in mind. A delivery that arrives while the agent is at max_concurrent_runs follows concurrency_overflow: it waits when that is queue and is dropped when that is reject.

### Example Usage

<!-- UsageSnippet language="go" operationID="createAgentTrigger" method="post" path="/api/v1/agents/{agent_id}/triggers" -->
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

    res, err := s.AgentTriggers.CreateAgentTrigger(ctx, "<id>", components.CreateAgentTriggerRequest{
        Name: mka1.Pointer("Triage new issues"),
        Input: "A GitHub issue was opened. Read it, label it, and post a short first reply.",
        AllowedEvents: []string{
            "issues",
        },
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentTriggerWithSecret != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |
| `agentID`                                                                                    | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `body`                                                                                       | [components.CreateAgentTriggerRequest](../../models/components/createagenttriggerrequest.md) | :heavy_check_mark:                                                                           | N/A                                                                                          |
| `xOnBehalfOf`                                                                                | `*string`                                                                                    | :heavy_minus_sign:                                                                           | Optional external end-user identifier forwarded by the API gateway.                          |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |

### Response

**[*operations.CreateAgentTriggerResponse](../../models/operations/createagenttriggerresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorEnvelope | 503                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## GetAgentTrigger

Retrieve a webhook trigger

### Example Usage

<!-- UsageSnippet language="go" operationID="getAgentTrigger" method="get" path="/api/v1/agents/{agent_id}/triggers/{trigger_id}" -->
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

    res, err := s.AgentTriggers.GetAgentTrigger(ctx, "<id>", "trig_8f3k2m9x1q7w5e4r6t", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentTrigger != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         | Example                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |                                                                     |
| `agentID`                                                           | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |                                                                     |
| `triggerID`                                                         | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 | trig_8f3k2m9x1q7w5e4r6t                                             |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |                                                                     |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |                                                                     |

### Response

**[*operations.GetAgentTriggerResponse](../../models/operations/getagenttriggerresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateAgentTrigger

Changes the trigger's name, input, allowed events or metadata. The URL, the secret and the identity its runs act as do not change.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateAgentTrigger" method="post" path="/api/v1/agents/{agent_id}/triggers/{trigger_id}" -->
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

    res, err := s.AgentTriggers.UpdateAgentTrigger(ctx, "<id>", "trig_8f3k2m9x1q7w5e4r6t", components.UpdateAgentTriggerRequest{}, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentTrigger != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                    | Type                                                                                         | Required                                                                                     | Description                                                                                  | Example                                                                                      |
| -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------- |
| `ctx`                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                        | :heavy_check_mark:                                                                           | The context to use for the request.                                                          |                                                                                              |
| `agentID`                                                                                    | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          |                                                                                              |
| `triggerID`                                                                                  | `string`                                                                                     | :heavy_check_mark:                                                                           | N/A                                                                                          | trig_8f3k2m9x1q7w5e4r6t                                                                      |
| `body`                                                                                       | [components.UpdateAgentTriggerRequest](../../models/components/updateagenttriggerrequest.md) | :heavy_check_mark:                                                                           | N/A                                                                                          |                                                                                              |
| `xOnBehalfOf`                                                                                | `*string`                                                                                    | :heavy_minus_sign:                                                                           | Optional external end-user identifier forwarded by the API gateway.                          |                                                                                              |
| `opts`                                                                                       | [][operations.Option](../../models/operations/option.md)                                     | :heavy_minus_sign:                                                                           | The options for this request.                                                                |                                                                                              |

### Response

**[*operations.UpdateAgentTriggerResponse](../../models/operations/updateagenttriggerresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404, 409 | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DeleteAgentTrigger

The trigger's URL stops accepting deliveries at once and its secret is destroyed. Runs it already started are kept.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteAgentTrigger" method="delete" path="/api/v1/agents/{agent_id}/triggers/{trigger_id}" -->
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

    res, err := s.AgentTriggers.DeleteAgentTrigger(ctx, "<id>", "trig_8f3k2m9x1q7w5e4r6t", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         | Example                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |                                                                     |
| `agentID`                                                           | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |                                                                     |
| `triggerID`                                                         | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 | trig_8f3k2m9x1q7w5e4r6t                                             |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |                                                                     |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |                                                                     |

### Response

**[*operations.DeleteAgentTriggerResponse](../../models/operations/deleteagenttriggerresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## PauseAgentTrigger

A paused trigger answers 409 to deliveries that carry a valid signature or secret and starts no runs. Deleting the agent pauses its triggers.

### Example Usage

<!-- UsageSnippet language="go" operationID="pauseAgentTrigger" method="post" path="/api/v1/agents/{agent_id}/triggers/{trigger_id}/pause" -->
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

    res, err := s.AgentTriggers.PauseAgentTrigger(ctx, "<id>", "trig_8f3k2m9x1q7w5e4r6t", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentTrigger != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         | Example                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |                                                                     |
| `agentID`                                                           | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |                                                                     |
| `triggerID`                                                         | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 | trig_8f3k2m9x1q7w5e4r6t                                             |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |                                                                     |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |                                                                     |

### Response

**[*operations.PauseAgentTriggerResponse](../../models/operations/pauseagenttriggerresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ResumeAgentTrigger

Restoring a deleted agent leaves its triggers paused; resume each one after reviewing the restored agent.

### Example Usage

<!-- UsageSnippet language="go" operationID="resumeAgentTrigger" method="post" path="/api/v1/agents/{agent_id}/triggers/{trigger_id}/resume" -->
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

    res, err := s.AgentTriggers.ResumeAgentTrigger(ctx, "<id>", "trig_8f3k2m9x1q7w5e4r6t", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentTrigger != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         | Example                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |                                                                     |
| `agentID`                                                           | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |                                                                     |
| `triggerID`                                                         | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 | trig_8f3k2m9x1q7w5e4r6t                                             |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |                                                                     |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |                                                                     |

### Response

**[*operations.ResumeAgentTriggerResponse](../../models/operations/resumeagenttriggerresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404, 409      | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## RotateAgentTriggerSecret

Generates a new secret and returns it once. The previous secret stops working immediately, so update the sending system right away.

### Example Usage

<!-- UsageSnippet language="go" operationID="rotateAgentTriggerSecret" method="post" path="/api/v1/agents/{agent_id}/triggers/{trigger_id}/rotate-secret" -->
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

    res, err := s.AgentTriggers.RotateAgentTriggerSecret(ctx, "<id>", "trig_8f3k2m9x1q7w5e4r6t", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentTriggerWithSecret != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         | Example                                                             |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |                                                                     |
| `agentID`                                                           | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |                                                                     |
| `triggerID`                                                         | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 | trig_8f3k2m9x1q7w5e4r6t                                             |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |                                                                     |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |                                                                     |

### Response

**[*operations.RotateAgentTriggerSecretResponse](../../models/operations/rotateagenttriggersecretresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404, 409      | application/json        |
| apierrors.ErrorEnvelope | 503                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |