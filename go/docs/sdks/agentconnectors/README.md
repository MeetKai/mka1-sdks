# AgentConnectors

## Overview

Connect saved agents to external messaging channels such as Telegram, including text, photo, and supported document exchange.

### Available Operations

* [ListAgentConnectors](#listagentconnectors) - List connectors for an agent
* [CreateAgentConnector](#createagentconnector) - Create a connector
* [SetupWhatsAppAppWebhook](#setupwhatsappappwebhook) - Set up a WhatsApp app webhook (Beta)
* [SendAgentMessage](#sendagentmessage) - Post a message to a chat channel
* [MoveAgentConversation](#moveagentconversation) - Move active personal conversation channel
* [ReactToAgentChatMessage](#reacttoagentchatmessage) - React to the chat message being answered
* [GetAgentConnector](#getagentconnector) - Retrieve a connector
* [UpdateAgentConnectorAccess](#updateagentconnectoraccess) - Update a connector's access, setup limits, or setup credentials
* [DeleteAgentConnector](#deleteagentconnector) - Delete a connector
* [ActivateAgentConnector](#activateagentconnector) - Activate a connector
* [CreateSlackSetupLink](#createslacksetuplink) - Create a personal Slack bot setup link

## ListAgentConnectors

Lists messaging-channel connectors configured for the agent. Connector credentials are never returned.

### Example Usage

<!-- UsageSnippet language="go" operationID="listAgentConnectors" method="get" path="/api/v1/agents/{id}/connectors" -->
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

    res, err := s.AgentConnectors.ListAgentConnectors(ctx, operations.ListAgentConnectorsRequest{
        ID: "<id>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConnectorList != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `request`                                                                                      | [operations.ListAgentConnectorsRequest](../../models/operations/listagentconnectorsrequest.md) | :heavy_check_mark:                                                                             | The request object to use for the request.                                                     |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.ListAgentConnectorsResponse](../../models/operations/listagentconnectorsresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CreateAgentConnector

Connects the agent to a Telegram bot, a WhatsApp Business phone number, a Slack app, or a web chat widget, and validates the provider credentials. What is registered with the provider depends on the provider: Telegram gets the agent's webhook (setWebhook), and WhatsApp gets the phone number's callback URL. Nothing is registered with Slack: the response's slack_setup holds the request URLs to paste into the Slack app's settings. A regular Slack connector checks bot_token with Slack (auth.test); the signing_secret is stored but not checked until Slack first calls the request URLs. A Slack setup connector (role bot_setup) checks its config_refresh_token, which Slack rotates, or its manager_token. WhatsApp connector support is beta. Text, photos, gateway-supported documents, and Telegram voice notes can invoke the agent; inbound media additionally requires write:files. A Telegram voice note is transcribed for the agent instead, which requires write:speech; without it the agent is told the voice note could not be transcribed. Managed outbound files require read:files, and generated images require both file scopes so their transient provider URLs can be materialized before delivery. The optional write:feedback scope enables native thumbs reaction synchronization to gateway response feedback. These conditional scopes are deliberately not part of x-required-scopes because text-only connectors do not need them. An API key with every listed scope is required; its identity tuple and current scopes are stored as a non-widening ceiling, then revalidated with mk-authentication before every connector run; session and delegated end-user contexts are rejected. The required access policy controls which provider users or chats may invoke the agent. A web connector (provider web) needs no provider credentials or access policy: it is active immediately and returns an embed object with an iframe URL and snippet for an anonymous web chat widget whose visitors are limited by signed sessions, rate limits and the optional allowed_origins list. Creating a web connector returns 409 when the deployment has not enabled web chat.

### Example Usage

<!-- UsageSnippet language="go" operationID="createAgentConnector" method="post" path="/api/v1/agents/{id}/connectors" -->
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

    res, err := s.AgentConnectors.CreateAgentConnector(ctx, "<id>", components.CreateCreateAgentConnectorRequestTelegram(
        components.CreateTelegramAgentConnectorRequest{
            Provider: components.CreateTelegramAgentConnectorRequestProviderTelegram,
            Name: mka1.Pointer("support-bot"),
            Credentials: components.CreateTelegramAgentConnectorRequestCredentials{
                BotToken: "123456789:replace-with-telegram-bot-token",
            },
            Access: &components.CreateTelegramAgentConnectorRequestAccess{
                Mode: components.CreateTelegramAgentConnectorRequestModeAllowlist,
                ChatIds: []int64{
                    123456789,
                },
            },
        },
    ), nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConnector != nil {
        switch res.AgentConnector.SlackSetup.Type {
            case components.SlackSetupTypeAgentConnectorSlackRequestUrls:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackRequestUrls is populated
            case components.SlackSetupTypeAgentConnectorSlackBotSetup:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackBotSetup is populated
            default:
                // Unknown type - use res.AgentConnector.SlackSetup.GetUnknownRaw() for raw JSON
        }

    }
}
```

### Parameters

| Parameter                                                                                                                                                    | Type                                                                                                                                                         | Required                                                                                                                                                     | Description                                                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                                        | :heavy_check_mark:                                                                                                                                           | The context to use for the request.                                                                                                                          |
| `id`                                                                                                                                                         | `string`                                                                                                                                                     | :heavy_check_mark:                                                                                                                                           | The agent ID.                                                                                                                                                |
| `body`                                                                                                                                                       | [components.CreateAgentConnectorRequest](../../models/components/createagentconnectorrequest.md)                                                             | :heavy_check_mark:                                                                                                                                           | N/A                                                                                                                                                          |
| `requiredScopes`                                                                                                                                             | `*string`                                                                                                                                                    | :heavy_minus_sign:                                                                                                                                           | Comma-separated additional scopes to check before activation, e.g. write:speech,write:mcp-vault. A 403 lists missing scopes. This check never grants access. |
| `xOnBehalfOf`                                                                                                                                                | `*string`                                                                                                                                                    | :heavy_minus_sign:                                                                                                                                           | Optional external end-user identifier forwarded by the API gateway.                                                                                          |
| `opts`                                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                                     | :heavy_minus_sign:                                                                                                                                           | The options for this request.                                                                                                                                |

### Response

**[*operations.CreateAgentConnectorResponse](../../models/operations/createagentconnectorresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorEnvelope | 502, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## SetupWhatsAppAppWebhook

Beta. Returns the app-level callback URL and verification token that must be saved in Meta before the first WhatsApp phone connector is created. The caller must be allowed to manage the agent. The stable verification token is returned only in this no-store response and is not a Meta access token.

### Example Usage

<!-- UsageSnippet language="go" operationID="setupWhatsAppAppWebhook" method="post" path="/api/v1/agents/{id}/connectors/whatsapp/setup" -->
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

    res, err := s.AgentConnectors.SetupWhatsAppAppWebhook(ctx, "<id>", components.WhatsAppWebhookSetupRequest{
        AppID: "<id>",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.WhatsAppWebhookSetup != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `id`                                                                                             | `string`                                                                                         | :heavy_check_mark:                                                                               | The agent ID.                                                                                    |
| `body`                                                                                           | [components.WhatsAppWebhookSetupRequest](../../models/components/whatsappwebhooksetuprequest.md) | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `xOnBehalfOf`                                                                                    | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional external end-user identifier forwarded by the API gateway.                              |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.SetupWhatsAppAppWebhookResponse](../../models/operations/setupwhatsappappwebhookresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404      | application/json        |
| apierrors.ErrorEnvelope | 503                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## SendAgentMessage

Posts a message to a Slack channel (`slack:<channel ID>` starts a new thread), a Telegram chat (`telegram:<chat ID>`), a linked personal channel (`telegram`, `slack`, `channel:<label>`), or as an interim `reply` to the chat message being answered. The same idempotency_key from the same caller returns the first post instead of posting again. The agent's message tool calls this as the caller.

### Example Usage

<!-- UsageSnippet language="go" operationID="sendAgentMessage" method="post" path="/api/v1/agents/{id}/messages" -->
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

    res, err := s.AgentConnectors.SendAgentMessage(ctx, "<id>", operations.SendAgentMessageRequestBody{
        Target: "<value>",
        Text: "<value>",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentMessage != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                        | Type                                                                                             | Required                                                                                         | Description                                                                                      |
| ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                            | [context.Context](https://pkg.go.dev/context#Context)                                            | :heavy_check_mark:                                                                               | The context to use for the request.                                                              |
| `id`                                                                                             | `string`                                                                                         | :heavy_check_mark:                                                                               | The agent ID.                                                                                    |
| `body`                                                                                           | [operations.SendAgentMessageRequestBody](../../models/operations/sendagentmessagerequestbody.md) | :heavy_check_mark:                                                                               | N/A                                                                                              |
| `xOnBehalfOf`                                                                                    | `*string`                                                                                        | :heavy_minus_sign:                                                                               | Optional external end-user identifier forwarded by the API gateway.                              |
| `opts`                                                                                           | [][operations.Option](../../models/operations/option.md)                                         | :heavy_minus_sign:                                                                               | The options for this request.                                                                    |

### Response

**[*operations.SendAgentMessageResponse](../../models/operations/sendagentmessageresponse.md), error**

### Errors

| Error Type                   | Status Code                  | Content Type                 |
| ---------------------------- | ---------------------------- | ---------------------------- |
| apierrors.ErrorEnvelope      | 400, 401, 403, 404, 409, 422 | application/json             |
| apierrors.ErrorEnvelope      | 502                          | application/json             |
| apierrors.APIError           | 4XX, 5XX                     | \*/\*                        |

## MoveAgentConversation

Switches the active channel of the caller's linked personal conversation to another linked channel (`telegram`, `slack`, or `channel:<label>`). When called with connector_event_id during an active turn, the turn's final reply and subsequent follow-ups route to the new channel.

### Example Usage

<!-- UsageSnippet language="go" operationID="moveAgentConversation" method="post" path="/api/v1/agents/{id}/conversation/move" -->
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

    res, err := s.AgentConnectors.MoveAgentConversation(ctx, "<id>", operations.MoveAgentConversationRequestBody{
        Target: "<value>",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                  | Type                                                                                                       | Required                                                                                                   | Description                                                                                                |
| ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                      | [context.Context](https://pkg.go.dev/context#Context)                                                      | :heavy_check_mark:                                                                                         | The context to use for the request.                                                                        |
| `id`                                                                                                       | `string`                                                                                                   | :heavy_check_mark:                                                                                         | The agent ID.                                                                                              |
| `body`                                                                                                     | [operations.MoveAgentConversationRequestBody](../../models/operations/moveagentconversationrequestbody.md) | :heavy_check_mark:                                                                                         | N/A                                                                                                        |
| `xOnBehalfOf`                                                                                              | `*string`                                                                                                  | :heavy_minus_sign:                                                                                         | Optional external end-user identifier forwarded by the API gateway.                                        |
| `opts`                                                                                                     | [][operations.Option](../../models/operations/option.md)                                                   | :heavy_minus_sign:                                                                                         | The options for this request.                                                                              |

### Response

**[*operations.MoveAgentConversationResponse](../../models/operations/moveagentconversationresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404, 409 | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ReactToAgentChatMessage

Adds or removes the agent's emoji reaction on the Slack message its running agent is answering, for example eyes while it works and white_check_mark when done. Only the run answering that message, as the identity it runs as, may react, and only while it runs. The Slack app needs the reactions:write scope (422 slack_missing_scope otherwise). Adding a reaction already there, or removing one that is not, succeeds. The agent's react tool calls this.

### Example Usage

<!-- UsageSnippet language="go" operationID="reactToAgentChatMessage" method="post" path="/api/v1/agents/{id}/reactions" -->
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

    res, err := s.AgentConnectors.ReactToAgentChatMessage(ctx, "<id>", operations.ReactToAgentChatMessageRequestBody{
        ConnectorEventID: "<id>",
        Emoji: "<value>",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                      | Type                                                                                                           | Required                                                                                                       | Description                                                                                                    |
| -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                                          | :heavy_check_mark:                                                                                             | The context to use for the request.                                                                            |
| `id`                                                                                                           | `string`                                                                                                       | :heavy_check_mark:                                                                                             | The agent ID.                                                                                                  |
| `body`                                                                                                         | [operations.ReactToAgentChatMessageRequestBody](../../models/operations/reacttoagentchatmessagerequestbody.md) | :heavy_check_mark:                                                                                             | N/A                                                                                                            |
| `xOnBehalfOf`                                                                                                  | `*string`                                                                                                      | :heavy_minus_sign:                                                                                             | Optional external end-user identifier forwarded by the API gateway.                                            |
| `opts`                                                                                                         | [][operations.Option](../../models/operations/option.md)                                                       | :heavy_minus_sign:                                                                                             | The options for this request.                                                                                  |

### Response

**[*operations.ReactToAgentChatMessageResponse](../../models/operations/reacttoagentchatmessageresponse.md), error**

### Errors

| Error Type                   | Status Code                  | Content Type                 |
| ---------------------------- | ---------------------------- | ---------------------------- |
| apierrors.ErrorEnvelope      | 400, 401, 403, 404, 409, 422 | application/json             |
| apierrors.ErrorEnvelope      | 502                          | application/json             |
| apierrors.APIError           | 4XX, 5XX                     | \*/\*                        |

## GetAgentConnector

Retrieves connector configuration and status without exposing credentials.

### Example Usage

<!-- UsageSnippet language="go" operationID="getAgentConnector" method="get" path="/api/v1/agents/{id}/connectors/{connectorId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.AgentConnectors.GetAgentConnector(ctx, "<id>", "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConnector != nil {
        switch res.AgentConnector.SlackSetup.Type {
            case components.SlackSetupTypeAgentConnectorSlackRequestUrls:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackRequestUrls is populated
            case components.SlackSetupTypeAgentConnectorSlackBotSetup:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackBotSetup is populated
            default:
                // Unknown type - use res.AgentConnector.SlackSetup.GetUnknownRaw() for raw JSON
        }

    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | The agent ID.                                                       |
| `connectorID`                                                       | `string`                                                            | :heavy_check_mark:                                                  | The connector ID.                                                   |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.GetAgentConnectorResponse](../../models/operations/getagentconnectorresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404           | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## UpdateAgentConnectorAccess

Replaces a Telegram, WhatsApp or Slack connector's access settings, changes a setup bot's limits (bot_setup), updates Slack app defaults (slack_bot_setup), or rotates a Slack setup connector's credentials. Web connectors and setup bots have no access settings.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateAgentConnectorAccess" method="post" path="/api/v1/agents/{id}/connectors/{connectorId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.AgentConnectors.UpdateAgentConnectorAccess(ctx, "<id>", "<id>", operations.UpdateAgentConnectorAccessRequestBody{}, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConnector != nil {
        switch res.AgentConnector.SlackSetup.Type {
            case components.SlackSetupTypeAgentConnectorSlackRequestUrls:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackRequestUrls is populated
            case components.SlackSetupTypeAgentConnectorSlackBotSetup:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackBotSetup is populated
            default:
                // Unknown type - use res.AgentConnector.SlackSetup.GetUnknownRaw() for raw JSON
        }

    }
}
```

### Parameters

| Parameter                                                                                                            | Type                                                                                                                 | Required                                                                                                             | Description                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                                | [context.Context](https://pkg.go.dev/context#Context)                                                                | :heavy_check_mark:                                                                                                   | The context to use for the request.                                                                                  |
| `id`                                                                                                                 | `string`                                                                                                             | :heavy_check_mark:                                                                                                   | The agent ID.                                                                                                        |
| `connectorID`                                                                                                        | `string`                                                                                                             | :heavy_check_mark:                                                                                                   | The connector ID.                                                                                                    |
| `body`                                                                                                               | [operations.UpdateAgentConnectorAccessRequestBody](../../models/operations/updateagentconnectoraccessrequestbody.md) | :heavy_check_mark:                                                                                                   | N/A                                                                                                                  |
| `xOnBehalfOf`                                                                                                        | `*string`                                                                                                            | :heavy_minus_sign:                                                                                                   | Optional external end-user identifier forwarded by the API gateway.                                                  |
| `opts`                                                                                                               | [][operations.Option](../../models/operations/option.md)                                                             | :heavy_minus_sign:                                                                                                   | The options for this request.                                                                                        |

### Response

**[*operations.UpdateAgentConnectorAccessResponse](../../models/operations/updateagentconnectoraccessresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404, 409 | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## DeleteAgentConnector

Deletes the stored connector credentials and stops the connector. For Telegram it also removes the bot's webhook and drops pending updates; for WhatsApp it clears only the phone-number callback and does not unsubscribe other numbers in the business account. Slack and web connectors have no provider webhook to remove: Slack requests to a deleted connector are refused, and a deleted web connector's embed stops working immediately. Signup bots with private bots must be retained to manage limits. Close signups instead.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteAgentConnector" method="delete" path="/api/v1/agents/{id}/connectors/{connectorId}" -->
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

    res, err := s.AgentConnectors.DeleteAgentConnector(ctx, "<id>", "<id>", nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConnectorDeleted != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                           | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `ctx`                                                               | [context.Context](https://pkg.go.dev/context#Context)               | :heavy_check_mark:                                                  | The context to use for the request.                                 |
| `id`                                                                | `string`                                                            | :heavy_check_mark:                                                  | The agent ID.                                                       |
| `connectorID`                                                       | `string`                                                            | :heavy_check_mark:                                                  | The connector ID.                                                   |
| `xOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |
| `opts`                                                              | [][operations.Option](../../models/operations/option.md)            | :heavy_minus_sign:                                                  | The options for this request.                                       |

### Response

**[*operations.DeleteAgentConnectorResponse](../../models/operations/deleteagentconnectorresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404, 409      | application/json        |
| apierrors.ErrorEnvelope | 502                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## ActivateAgentConnector

Revalidates the stored provider credentials and, for Telegram and WhatsApp, registers the provider webhook again. A regular Slack connector checks its bot token with Slack and registers nothing. A Slack setup connector rotates its stored config refresh token with Slack, or checks its manager token. Use this to retry a connector left in an error state. API-key authentication with every listed scope is required; session authentication is rejected, and the key must belong to the connector's original user or service-account principal so existing conversations keep the same owner. Web connectors have no provider webhook; activation only re-authorizes the stored API-key identity.

### Example Usage

<!-- UsageSnippet language="go" operationID="activateAgentConnector" method="post" path="/api/v1/agents/{id}/connectors/{connectorId}/activate" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.AgentConnectors.ActivateAgentConnector(ctx, "<id>", "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.AgentConnector != nil {
        switch res.AgentConnector.SlackSetup.Type {
            case components.SlackSetupTypeAgentConnectorSlackRequestUrls:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackRequestUrls is populated
            case components.SlackSetupTypeAgentConnectorSlackBotSetup:
                // res.AgentConnector.SlackSetup.AgentConnectorSlackBotSetup is populated
            default:
                // Unknown type - use res.AgentConnector.SlackSetup.GetUnknownRaw() for raw JSON
        }

    }
}
```

### Parameters

| Parameter                                                                                                                                                    | Type                                                                                                                                                         | Required                                                                                                                                                     | Description                                                                                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `ctx`                                                                                                                                                        | [context.Context](https://pkg.go.dev/context#Context)                                                                                                        | :heavy_check_mark:                                                                                                                                           | The context to use for the request.                                                                                                                          |
| `id`                                                                                                                                                         | `string`                                                                                                                                                     | :heavy_check_mark:                                                                                                                                           | The agent ID.                                                                                                                                                |
| `connectorID`                                                                                                                                                | `string`                                                                                                                                                     | :heavy_check_mark:                                                                                                                                           | The connector ID.                                                                                                                                            |
| `requiredScopes`                                                                                                                                             | `*string`                                                                                                                                                    | :heavy_minus_sign:                                                                                                                                           | Comma-separated additional scopes to check before activation, e.g. write:speech,write:mcp-vault. A 403 lists missing scopes. This check never grants access. |
| `xOnBehalfOf`                                                                                                                                                | `*string`                                                                                                                                                    | :heavy_minus_sign:                                                                                                                                           | Optional external end-user identifier forwarded by the API gateway.                                                                                          |
| `opts`                                                                                                                                                       | [][operations.Option](../../models/operations/option.md)                                                                                                     | :heavy_minus_sign:                                                                                                                                           | The options for this request.                                                                                                                                |

### Response

**[*operations.ActivateAgentConnectorResponse](../../models/operations/activateagentconnectorresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 401, 403, 404, 409      | application/json        |
| apierrors.ErrorEnvelope | 502, 503                | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |

## CreateSlackSetupLink

Creates a single-use signed URL that lets a user create and install their own personal Slack bot app connected to this agent.

### Example Usage

<!-- UsageSnippet language="go" operationID="createSlackSetupLink" method="post" path="/api/v1/agents/{id}/connectors/{connectorId}/slack-setup-links" -->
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

    res, err := s.AgentConnectors.CreateSlackSetupLink(ctx, "<id>", "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                                 | Type                                                                                                      | Required                                                                                                  | Description                                                                                               |
| --------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `ctx`                                                                                                     | [context.Context](https://pkg.go.dev/context#Context)                                                     | :heavy_check_mark:                                                                                        | The context to use for the request.                                                                       |
| `id`                                                                                                      | `string`                                                                                                  | :heavy_check_mark:                                                                                        | The agent ID.                                                                                             |
| `connectorID`                                                                                             | `string`                                                                                                  | :heavy_check_mark:                                                                                        | The Slack setup connector ID.                                                                             |
| `xOnBehalfOf`                                                                                             | `*string`                                                                                                 | :heavy_minus_sign:                                                                                        | Optional external end-user identifier forwarded by the API gateway.                                       |
| `body`                                                                                                    | [*operations.CreateSlackSetupLinkRequestBody](../../models/operations/createslacksetuplinkrequestbody.md) | :heavy_minus_sign:                                                                                        | N/A                                                                                                       |
| `opts`                                                                                                    | [][operations.Option](../../models/operations/option.md)                                                  | :heavy_minus_sign:                                                                                        | The options for this request.                                                                             |

### Response

**[*operations.CreateSlackSetupLinkResponse](../../models/operations/createslacksetuplinkresponse.md), error**

### Errors

| Error Type              | Status Code             | Content Type            |
| ----------------------- | ----------------------- | ----------------------- |
| apierrors.ErrorEnvelope | 400, 401, 403, 404, 409 | application/json        |
| apierrors.ErrorEnvelope | 503                     | application/json        |
| apierrors.APIError      | 4XX, 5XX                | \*/\*                   |