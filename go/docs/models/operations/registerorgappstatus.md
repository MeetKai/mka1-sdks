# RegisterOrgAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.RegisterOrgAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.RegisterOrgAppStatus("custom_value")
```


## Values

| Name                            | Value                           |
| ------------------------------- | ------------------------------- |
| `RegisterOrgAppStatusTesting`   | testing                         |
| `RegisterOrgAppStatusInReview`  | in_review                       |
| `RegisterOrgAppStatusActive`    | active                          |
| `RegisterOrgAppStatusRejected`  | rejected                        |
| `RegisterOrgAppStatusSuspended` | suspended                       |