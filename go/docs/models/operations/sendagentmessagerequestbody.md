# SendAgentMessageRequestBody


## Fields

| Field                                                                 | Type                                                                  | Required                                                              | Description                                                           |
| --------------------------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------- |
| `Target`                                                              | `string`                                                              | :heavy_check_mark:                                                    | slack:<channel ID>, such as slack:C0123ABCD.                          |
| `Text`                                                                | `string`                                                              | :heavy_check_mark:                                                    | The message, in Markdown.                                             |
| `ConnectorID`                                                         | `*string`                                                             | :heavy_minus_sign:                                                    | Which Slack connector to post with, when the agent has more than one. |
| `IdempotencyKey`                                                      | `*string`                                                             | :heavy_minus_sign:                                                    | N/A                                                                   |