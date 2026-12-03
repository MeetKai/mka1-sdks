# Senders

anyone: everyone who can reach the bot, meaning people in the channels it was invited to and anyone in the workspace who messages it directly. allowlist: only user_ids.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.SendersAnyone
```


## Values

| Name               | Value              |
| ------------------ | ------------------ |
| `SendersAnyone`    | anyone             |
| `SendersAllowlist` | allowlist          |