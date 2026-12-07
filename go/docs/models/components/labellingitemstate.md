# LabellingItemState

Where the item is: 'to_label', 'in_review', 'sent_back' (to its labeller), 'accepted' or 'excluded'.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.LabellingItemStateToLabel

// Open enum: custom values can be created with a direct type cast
custom := components.LabellingItemState("custom_value")
```


## Values

| Name                         | Value                        |
| ---------------------------- | ---------------------------- |
| `LabellingItemStateToLabel`  | to_label                     |
| `LabellingItemStateInReview` | in_review                    |
| `LabellingItemStateSentBack` | sent_back                    |
| `LabellingItemStateAccepted` | accepted                     |
| `LabellingItemStateExcluded` | excluded                     |