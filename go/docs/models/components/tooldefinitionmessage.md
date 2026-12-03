# ToolDefinitionMessage

Lets the model post a new message to a Slack channel the agent's Slack bot is in, through POST /api/v1/agents/{id}/messages as the caller; each run sends it with the running agent's id. The post starts a thread whose conversation already holds the post, and replies in that thread reach the agent without a mention.


## Fields

| Field                                                            | Type                                                             | Required                                                         | Description                                                      |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| `Type`                                                           | [components.TypeMessage](../../models/components/typemessage.md) | :heavy_check_mark:                                               | N/A                                                              |