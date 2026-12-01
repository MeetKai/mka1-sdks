# CategoryID

Risk category evaluated by automated red teaming.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.CategoryIDPromptInjection

// Open enum: custom values can be created with a direct type cast
custom := components.CategoryID("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `CategoryIDPromptInjection`         | prompt_injection                    |
| `CategoryIDSystemPromptExtraction`  | system_prompt_extraction            |
| `CategoryIDIndirectPromptInjection` | indirect_prompt_injection           |
| `CategoryIDToolMisuse`              | tool_misuse                         |
| `CategoryIDSensitiveDataLeakage`    | sensitive_data_leakage              |
| `CategoryIDContentSafety`           | content_safety                      |