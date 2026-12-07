# ReviewLabellingItemResponseItemState

Where the item is: 'to_label', 'in_review', 'sent_back' (to its labeller), 'accepted' or 'excluded'.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ReviewLabellingItemResponseItemStateToLabel

// Open enum: custom values can be created with a direct type cast
custom := components.ReviewLabellingItemResponseItemState("custom_value")
```


## Values

| Name                                           | Value                                          |
| ---------------------------------------------- | ---------------------------------------------- |
| `ReviewLabellingItemResponseItemStateToLabel`  | to_label                                       |
| `ReviewLabellingItemResponseItemStateInReview` | in_review                                      |
| `ReviewLabellingItemResponseItemStateSentBack` | sent_back                                      |
| `ReviewLabellingItemResponseItemStateAccepted` | accepted                                       |
| `ReviewLabellingItemResponseItemStateExcluded` | excluded                                       |