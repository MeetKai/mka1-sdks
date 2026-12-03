# MessageToolDefinition

Message tool definition: Lets the model post a new message to a Slack channel the saved agent's Slack bot is in, through MKA1 Agents' message API as the caller. The post starts a thread whose replies reach the agent. Each call is posted at most once.


## Fields

| Field                                                                                                 | Type                                                                                                  | Required                                                                                              | Description                                                                                           |
| ----------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- |
| `Type`                                                                                                | `string`                                                                                              | :heavy_check_mark:                                                                                    | N/A                                                                                                   |
| `AgentID`                                                                                             | `string`                                                                                              | :heavy_check_mark:                                                                                    | ID of the saved agent whose chat channels post the message. MKA1 Agents sets it to the running agent. |