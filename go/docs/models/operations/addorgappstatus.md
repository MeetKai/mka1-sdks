# AddOrgAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.AddOrgAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.AddOrgAppStatus("custom_value")
```


## Values

| Name                       | Value                      |
| -------------------------- | -------------------------- |
| `AddOrgAppStatusTesting`   | testing                    |
| `AddOrgAppStatusInReview`  | in_review                  |
| `AddOrgAppStatusActive`    | active                     |
| `AddOrgAppStatusRejected`  | rejected                   |
| `AddOrgAppStatusSuspended` | suspended                  |