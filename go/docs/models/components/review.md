# Review

How the item was accepted: a label 'accepted' by a reviewer, 'fixed' by a reviewer, or 'not_reviewed' when the review rule did not pick it.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ReviewAccepted

// Open enum: custom values can be created with a direct type cast
custom := components.Review("custom_value")
```


## Values

| Name                | Value               |
| ------------------- | ------------------- |
| `ReviewAccepted`    | accepted            |
| `ReviewFixed`       | fixed               |
| `ReviewNotReviewed` | not_reviewed        |