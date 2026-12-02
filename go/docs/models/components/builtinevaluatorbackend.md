# BuiltinEvaluatorBackend

Scoring backend used by the built-in evaluator ('decisions' default, 'responses' fallback).

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.BuiltinEvaluatorBackendDecisions

// Open enum: custom values can be created with a direct type cast
custom := components.BuiltinEvaluatorBackend("custom_value")
```


## Values

| Name                               | Value                              |
| ---------------------------------- | ---------------------------------- |
| `BuiltinEvaluatorBackendDecisions` | decisions                          |
| `BuiltinEvaluatorBackendResponses` | responses                          |