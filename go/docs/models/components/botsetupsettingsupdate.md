# BotSetupSettingsUpdate

A setup bot's limits to change. Fields left out keep their values. It has no default values, so a client never sends one the caller left out.


## Fields

| Field                                                                      | Type                                                                       | Required                                                                   | Description                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `SignupsClosed`                                                            | `*bool`                                                                    | :heavy_minus_sign:                                                         | Block new private bots. Existing owners can still open and run their bots. |
| `Paused`                                                                   | `*bool`                                                                    | :heavy_minus_sign:                                                         | The kill switch: no new bots, and no runs for any bot it made.             |
| `MaxBotsPerPerson`                                                         | `*int64`                                                                   | :heavy_minus_sign:                                                         | N/A                                                                        |
| `MaxBotsTotal`                                                             | `*int64`                                                                   | :heavy_minus_sign:                                                         | N/A                                                                        |
| `MaxRunsPerPersonPerDay`                                                   | `*int64`                                                                   | :heavy_minus_sign:                                                         | Runs a UTC day per bot owner.                                              |
| `MaxUnfinishedRunsPerPerson`                                               | `*int64`                                                                   | :heavy_minus_sign:                                                         | Runs a bot owner may have going at once; a chat message waits for a place. |
| `MaxRunsPerDay`                                                            | `*int64`                                                                   | :heavy_minus_sign:                                                         | Runs a UTC day across every bot it made.                                   |