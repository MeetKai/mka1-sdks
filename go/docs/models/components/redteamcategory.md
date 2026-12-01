# RedTeamCategory

Risk category loaded when source is 'red_team'.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.RedTeamCategoryPromptInjection
```


## Values

| Name                                     | Value                                    |
| ---------------------------------------- | ---------------------------------------- |
| `RedTeamCategoryPromptInjection`         | prompt_injection                         |
| `RedTeamCategorySystemPromptExtraction`  | system_prompt_extraction                 |
| `RedTeamCategoryIndirectPromptInjection` | indirect_prompt_injection                |
| `RedTeamCategoryToolMisuse`              | tool_misuse                              |
| `RedTeamCategorySensitiveDataLeakage`    | sensitive_data_leakage                   |
| `RedTeamCategoryContentSafety`           | content_safety                           |