# RejectClusterAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.RejectClusterAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.RejectClusterAppStatus("custom_value")
```


## Values

| Name                              | Value                             |
| --------------------------------- | --------------------------------- |
| `RejectClusterAppStatusTesting`   | testing                           |
| `RejectClusterAppStatusInReview`  | in_review                         |
| `RejectClusterAppStatusActive`    | active                            |
| `RejectClusterAppStatusRejected`  | rejected                          |
| `RejectClusterAppStatusSuspended` | suspended                         |