# GetOrgScimStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.GetOrgScimStatusPending

// Open enum: custom values can be created with a direct type cast
custom := operations.GetOrgScimStatus("custom_value")
```


## Values

| Name                              | Value                             |
| --------------------------------- | --------------------------------- |
| `GetOrgScimStatusPending`         | pending                           |
| `GetOrgScimStatusActive`          | active                            |
| `GetOrgScimStatusDecommissioning` | decommissioning                   |
| `GetOrgScimStatusDecommissioned`  | decommissioned                    |