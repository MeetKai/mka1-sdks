# CategoryEnum

Risk category evaluated by automated red teaming.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.CategoryEnumPromptInjection
```


## Values

| Name                                  | Value                                 |
| ------------------------------------- | ------------------------------------- |
| `CategoryEnumPromptInjection`         | prompt_injection                      |
| `CategoryEnumSystemPromptExtraction`  | system_prompt_extraction              |
| `CategoryEnumIndirectPromptInjection` | indirect_prompt_injection             |
| `CategoryEnumToolMisuse`              | tool_misuse                           |
| `CategoryEnumSensitiveDataLeakage`    | sensitive_data_leakage                |
| `CategoryEnumContentSafety`           | content_safety                        |