# HelpersToolDefinition

Helpers tool definition: Lets the model start 1 to 4 helper agents at once with the function run_helpers. Each helper is a run of the same saved agent with instructions the model writes, a subset of this run's tools and a task; the gateway starts them together through MKA1 Agents as the same caller, waits for all of them, and returns each one's answer. Stored background responses only.


## Fields

| Field                                                                                    | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `Type`                                                                                   | `string`                                                                                 | :heavy_check_mark:                                                                       | N/A                                                                                      |
| `AgentID`                                                                                | `string`                                                                                 | :heavy_check_mark:                                                                       | ID of the saved agent the helpers are runs of. MKA1 Agents sets it to the running agent. |