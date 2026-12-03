# SendAgentMessageResponse


## Fields

| Field                                                               | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `HTTPMeta`                                                          | [components.HTTPMetadata](../../models/components/httpmetadata.md)  | :heavy_check_mark:                                                  | N/A                                                                 |
| `AgentMessage`                                                      | [*components.AgentMessage](../../models/components/agentmessage.md) | :heavy_minus_sign:                                                  | Already posted under this idempotency key.                          |