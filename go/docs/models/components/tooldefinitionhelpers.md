# ToolDefinitionHelpers

Lets the model start up to four helper runs of its own agent at once and wait for their answers. Each helper gets the instructions and input the model writes and only the tools it names, out of the agent's own; helpers never get the helpers, agent, schedule or message tools, and keep the approval tool when the agent has it. Each run sends the tool with the running agent's id.


## Fields

| Field                                                            | Type                                                             | Required                                                         | Description                                                      |
| ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- | ---------------------------------------------------------------- |
| `Type`                                                           | [components.TypeHelpers](../../models/components/typehelpers.md) | :heavy_check_mark:                                               | N/A                                                              |