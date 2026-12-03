# LabellingQuestionKind

Kind of question. 'single_choice' is answered with one option id, 'multi_choice' with zero or more option ids, 'text' with free text, 'spans' with marked parts of one item field.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.LabellingQuestionKindSingleChoice

// Open enum: custom values can be created with a direct type cast
custom := components.LabellingQuestionKind("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `LabellingQuestionKindSingleChoice` | single_choice                       |
| `LabellingQuestionKindMultiChoice`  | multi_choice                        |
| `LabellingQuestionKindText`         | text                                |
| `LabellingQuestionKindSpans`        | spans                               |