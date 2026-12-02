# GetCompletionFeedbackStatsGroupBy

Count per model or per agent over the whole window instead of per UTC day. agent_id applies to response feedback only: the chat completion route answers 400 when it is sent.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.GetCompletionFeedbackStatsGroupByModel
```


## Values

| Name                                       | Value                                      |
| ------------------------------------------ | ------------------------------------------ |
| `GetCompletionFeedbackStatsGroupByModel`   | model                                      |
| `GetCompletionFeedbackStatsGroupByAgentID` | agent_id                                   |