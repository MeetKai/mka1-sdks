# SubmitOrgAppStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.SubmitOrgAppStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.SubmitOrgAppStatus("custom_value")
```


## Values

| Name                          | Value                         |
| ----------------------------- | ----------------------------- |
| `SubmitOrgAppStatusTesting`   | testing                       |
| `SubmitOrgAppStatusInReview`  | in_review                     |
| `SubmitOrgAppStatusActive`    | active                        |
| `SubmitOrgAppStatusRejected`  | rejected                      |
| `SubmitOrgAppStatusSuspended` | suspended                     |