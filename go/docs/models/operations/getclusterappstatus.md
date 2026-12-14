# GetClusterAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.GetClusterAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.GetClusterAppStatus("custom_value")
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `GetClusterAppStatusTesting`   | testing                        |
| `GetClusterAppStatusInReview`  | in_review                      |
| `GetClusterAppStatusActive`    | active                         |
| `GetClusterAppStatusRejected`  | rejected                       |
| `GetClusterAppStatusSuspended` | suspended                      |