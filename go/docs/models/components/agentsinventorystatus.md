# AgentsInventoryStatus

The governance status an admin assigned. It is not the model's activation state and changes nothing at run time.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.AgentsInventoryStatusDraft

// Open enum: custom values can be created with a direct type cast
custom := components.AgentsInventoryStatus("custom_value")
```


## Values

| Name                               | Value                              |
| ---------------------------------- | ---------------------------------- |
| `AgentsInventoryStatusDraft`       | draft                              |
| `AgentsInventoryStatusActive`      | active                             |
| `AgentsInventoryStatusUnderReview` | under_review                       |
| `AgentsInventoryStatusRetired`     | retired                            |