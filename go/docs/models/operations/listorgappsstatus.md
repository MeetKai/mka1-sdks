# ListOrgAppsStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.ListOrgAppsStatusTesting

// Open enum: custom values can be created with a direct type cast
custom := operations.ListOrgAppsStatus("custom_value")
```


## Values

| Name                         | Value                        |
| ---------------------------- | ---------------------------- |
| `ListOrgAppsStatusTesting`   | testing                      |
| `ListOrgAppsStatusInReview`  | in_review                    |
| `ListOrgAppsStatusActive`    | active                       |
| `ListOrgAppsStatusRejected`  | rejected                     |
| `ListOrgAppsStatusSuspended` | suspended                    |