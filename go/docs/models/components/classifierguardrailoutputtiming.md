# ClassifierGuardrailOutputTiming

When this rule checks model output: final (default) checks the finished text once, after it has streamed; streaming holds text until every streaming rule clears it. Final rules do not delay those releases, and later checks cannot retract earlier text

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ClassifierGuardrailOutputTimingFinal

// Open enum: custom values can be created with a direct type cast
custom := components.ClassifierGuardrailOutputTiming("custom_value")
```


## Values

| Name                                       | Value                                      |
| ------------------------------------------ | ------------------------------------------ |
| `ClassifierGuardrailOutputTimingFinal`     | final                                      |
| `ClassifierGuardrailOutputTimingStreaming` | streaming                                  |