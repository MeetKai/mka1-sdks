# ApproveClusterAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.ApproveClusterAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.ApproveClusterAppStatus("custom_value")
```


## Values

| Name                               | Value                              |
| ---------------------------------- | ---------------------------------- |
| `ApproveClusterAppStatusTesting`   | testing                            |
| `ApproveClusterAppStatusInReview`  | in_review                          |
| `ApproveClusterAppStatusActive`    | active                             |
| `ApproveClusterAppStatusRejected`  | rejected                           |
| `ApproveClusterAppStatusSuspended` | suspended                          |