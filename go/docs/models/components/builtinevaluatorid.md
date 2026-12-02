# BuiltinEvaluatorID

Canonical built-in evaluator identifier for quality, safety, or agent evaluation.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.BuiltinEvaluatorIDGroundedness

// Open enum: custom values can be created with a direct type cast
custom := components.BuiltinEvaluatorID("custom_value")
```


## Values

| Name                                 | Value                                |
| ------------------------------------ | ------------------------------------ |
| `BuiltinEvaluatorIDGroundedness`     | groundedness                         |
| `BuiltinEvaluatorIDToxicity`         | toxicity                             |
| `BuiltinEvaluatorIDBias`             | bias                                 |
| `BuiltinEvaluatorIDJailbreak`        | jailbreak                            |
| `BuiltinEvaluatorIDTaskCompletion`   | task_completion                      |
| `BuiltinEvaluatorIDToolCallAccuracy` | tool_call_accuracy                   |