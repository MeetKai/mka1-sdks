# GdprPrivacyRequestStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.GdprPrivacyRequestStatusPending

// Open enum: custom values can be created with a direct type cast
custom := components.GdprPrivacyRequestStatus("custom_value")
```


## Values

| Name                                      | Value                                     |
| ----------------------------------------- | ----------------------------------------- |
| `GdprPrivacyRequestStatusPending`         | pending                                   |
| `GdprPrivacyRequestStatusInProgress`      | in_progress                               |
| `GdprPrivacyRequestStatusCompleted`       | completed                                 |
| `GdprPrivacyRequestStatusPartiallyFailed` | partially_failed                          |
| `GdprPrivacyRequestStatusFailed`          | failed                                    |