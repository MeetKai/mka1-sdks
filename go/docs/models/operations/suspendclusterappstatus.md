# SuspendClusterAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.SuspendClusterAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.SuspendClusterAppStatus("custom_value")
```


## Values

| Name                               | Value                              |
| ---------------------------------- | ---------------------------------- |
| `SuspendClusterAppStatusTesting`   | testing                            |
| `SuspendClusterAppStatusInReview`  | in_review                          |
| `SuspendClusterAppStatusActive`    | active                             |
| `SuspendClusterAppStatusRejected`  | rejected                           |
| `SuspendClusterAppStatusSuspended` | suspended                          |