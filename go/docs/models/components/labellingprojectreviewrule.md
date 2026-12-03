# LabellingProjectReviewRule

Which items go to review: 'all', a 'sample' (needs labels_per_item 1) or 'disagreements' (needs labels_per_item 2).

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.LabellingProjectReviewRuleAll

// Open enum: custom values can be created with a direct type cast
custom := components.LabellingProjectReviewRule("custom_value")
```


## Values

| Name                                      | Value                                     |
| ----------------------------------------- | ----------------------------------------- |
| `LabellingProjectReviewRuleAll`           | all                                       |
| `LabellingProjectReviewRuleSample`        | sample                                    |
| `LabellingProjectReviewRuleDisagreements` | disagreements                             |