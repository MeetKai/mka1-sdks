# ListClusterAppsStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.ListClusterAppsStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.ListClusterAppsStatus("custom_value")
```


## Values

| Name                             | Value                            |
| -------------------------------- | -------------------------------- |
| `ListClusterAppsStatusTesting`   | testing                          |
| `ListClusterAppsStatusInReview`  | in_review                        |
| `ListClusterAppsStatusActive`    | active                           |
| `ListClusterAppsStatusRejected`  | rejected                         |
| `ListClusterAppsStatusSuspended` | suspended                        |