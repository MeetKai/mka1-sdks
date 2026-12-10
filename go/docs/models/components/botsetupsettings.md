# BotSetupSettings

A setup bot's limits. Every field is optional and has a default. Runs of every bot it made count against them, whatever starts the run (a message, a schedule, a helper, an approval).


## Fields

| Field                                                                      | Type                                                                       | Required                                                                   | Description                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `Paused`                                                                   | `*bool`                                                                    | :heavy_minus_sign:                                                         | The kill switch: no new bots, and no runs for any bot it made.             |
| `MaxBotsPerPerson`                                                         | `*int64`                                                                   | :heavy_minus_sign:                                                         | N/A                                                                        |
| `MaxBotsTotal`                                                             | `*int64`                                                                   | :heavy_minus_sign:                                                         | N/A                                                                        |
| `MaxRunsPerPersonPerDay`                                                   | `*int64`                                                                   | :heavy_minus_sign:                                                         | Runs a UTC day per bot owner.                                              |
| `MaxUnfinishedRunsPerPerson`                                               | `*int64`                                                                   | :heavy_minus_sign:                                                         | Runs a bot owner may have going at once; a chat message waits for a place. |
| `MaxRunsPerDay`                                                            | `*int64`                                                                   | :heavy_minus_sign:                                                         | Runs a UTC day across every bot it made.                                   |