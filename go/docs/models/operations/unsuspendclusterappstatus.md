# UnsuspendClusterAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.UnsuspendClusterAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.UnsuspendClusterAppStatus("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `UnsuspendClusterAppStatusTesting`   | testing                              |
| `UnsuspendClusterAppStatusInReview`  | in_review                            |
| `UnsuspendClusterAppStatusActive`    | active                               |
| `UnsuspendClusterAppStatusRejected`  | rejected                             |
| `UnsuspendClusterAppStatusSuspended` | suspended                            |