# ReactToAgentChatMessageRequestBody


## Fields

| Field                                                                           | Type                                                                            | Required                                                                        | Description                                                                     |
| ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `ConnectorEventID`                                                              | `string`                                                                        | :heavy_check_mark:                                                              | The chat message being answered.                                                |
| `Emoji`                                                                         | `string`                                                                        | :heavy_check_mark:                                                              | A Slack emoji name, with or without colons, such as eyes or :white_check_mark:. |
| `Remove`                                                                        | `*bool`                                                                         | :heavy_minus_sign:                                                              | Take the reaction away instead.                                                 |