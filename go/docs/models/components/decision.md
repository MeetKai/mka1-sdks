# Decision

approve lets the caller's continuation run the call; deny lets it only record the denial.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.DecisionApprove
```


## Values

| Name              | Value             |
| ----------------- | ----------------- |
| `DecisionApprove` | approve           |
| `DecisionDeny`    | deny              |