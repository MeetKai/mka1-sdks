# AgentConnectorUsage

List responses include daily charges across a signup bot or a private bot owner's bots. Total bots and distinct owners appear only on the signup bot.


## Fields

| Field                            | Type                             | Required                         | Description                      |
| -------------------------------- | -------------------------------- | -------------------------------- | -------------------------------- |
| `RunsToday`                      | `int64`                          | :heavy_check_mark:               | Runs charged since midnight UTC. |
| `BotsTotal`                      | `*int64`                         | :heavy_minus_sign:               | N/A                              |
| `PeopleTotal`                    | `*int64`                         | :heavy_minus_sign:               | N/A                              |