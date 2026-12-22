# AgentsInventoryReviewState

missing: nothing is assigned yet. overdue: the next review date is before today (UTC). current: assigned, and not overdue.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.AgentsInventoryReviewStateMissing

// Open enum: custom values can be created with a direct type cast
custom := components.AgentsInventoryReviewState("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `AgentsInventoryReviewStateMissing` | missing                             |
| `AgentsInventoryReviewStateOverdue` | overdue                             |
| `AgentsInventoryReviewStateCurrent` | current                             |