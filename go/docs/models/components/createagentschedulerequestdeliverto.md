# CreateAgentScheduleRequestDeliverTo

chat: each run replies in the caller's own private chat (or active linked personal channel) with this agent, in its conversation. The caller must be a chat user or linked PersonOwner of this agent. The input must be a single text message, conversation, previous_response_id and context_management cannot be set, a repeat can be at most once an hour (interval_seconds of at least 3600, or a five-field cron with a single minute), and a chat holds at most 20 schedules (409 beyond that).

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.CreateAgentScheduleRequestDeliverToChat
```


## Values

| Name                                      | Value                                     |
| ----------------------------------------- | ----------------------------------------- |
| `CreateAgentScheduleRequestDeliverToChat` | chat                                      |