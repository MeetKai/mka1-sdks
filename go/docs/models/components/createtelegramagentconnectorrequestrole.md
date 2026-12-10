# CreateTelegramAgentConnectorRequestRole

bot_setup makes this bot a setup bot: it never runs the agent itself. Anyone may message it in a private chat to create their own Telegram bot (a managed bot), which is connected to this agent, answers only its owner, and runs as this connector's identity. Turn on bot management for the bot in BotFather first; the connector also enables it with setMySettings.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.CreateTelegramAgentConnectorRequestRoleBotSetup
```


## Values

| Name                                              | Value                                             |
| ------------------------------------------------- | ------------------------------------------------- |
| `CreateTelegramAgentConnectorRequestRoleBotSetup` | bot_setup                                         |