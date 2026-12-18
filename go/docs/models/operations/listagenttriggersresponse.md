# ListAgentTriggersResponse


## Fields

| Field                                                                       | Type                                                                        | Required                                                                    | Description                                                                 |
| --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `HTTPMeta`                                                                  | [components.HTTPMetadata](../../models/components/httpmetadata.md)          | :heavy_check_mark:                                                          | N/A                                                                         |
| `AgentTriggerList`                                                          | [*components.AgentTriggerList](../../models/components/agenttriggerlist.md) | :heavy_minus_sign:                                                          | A list of the agent's triggers. No secret is included.                      |