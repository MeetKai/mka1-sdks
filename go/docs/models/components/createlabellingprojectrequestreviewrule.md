# CreateLabellingProjectRequestReviewRule

Which items go to review: 'all', a 'sample' (needs labels_per_item 1) or 'disagreements' (needs labels_per_item 2).

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.CreateLabellingProjectRequestReviewRuleAll
```


## Values

| Name                                                   | Value                                                  |
| ------------------------------------------------------ | ------------------------------------------------------ |
| `CreateLabellingProjectRequestReviewRuleAll`           | all                                                    |
| `CreateLabellingProjectRequestReviewRuleSample`        | sample                                                 |
| `CreateLabellingProjectRequestReviewRuleDisagreements` | disagreements                                          |