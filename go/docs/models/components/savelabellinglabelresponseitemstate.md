# SaveLabellingLabelResponseItemState

Where the item is: 'to_label', 'in_review', 'sent_back' (to its labeller), 'accepted' or 'excluded'.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.SaveLabellingLabelResponseItemStateToLabel

// Open enum: custom values can be created with a direct type cast
custom := components.SaveLabellingLabelResponseItemState("custom_value")
```


## Values

| Name                                          | Value                                         |
| --------------------------------------------- | --------------------------------------------- |
| `SaveLabellingLabelResponseItemStateToLabel`  | to_label                                      |
| `SaveLabellingLabelResponseItemStateInReview` | in_review                                     |
| `SaveLabellingLabelResponseItemStateSentBack` | sent_back                                     |
| `SaveLabellingLabelResponseItemStateAccepted` | accepted                                      |
| `SaveLabellingLabelResponseItemStateExcluded` | excluded                                      |