# ConfigVersionObjectType

Kind of settings

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ConfigVersionObjectTypeGuardrailsPolicy

// Open enum: custom values can be created with a direct type cast
custom := components.ConfigVersionObjectType("custom_value")
```


## Values

| Name                                              | Value                                             |
| ------------------------------------------------- | ------------------------------------------------- |
| `ConfigVersionObjectTypeGuardrailsPolicy`         | guardrails_policy                                 |
| `ConfigVersionObjectTypeGuardrailsDefaultPolicy`  | guardrails_default_policy                         |
| `ConfigVersionObjectTypeGuardrailsResourcePolicy` | guardrails_resource_policy                        |
| `ConfigVersionObjectTypeToolPolicy`               | tool_policy                                       |
| `ConfigVersionObjectTypeMcpServer`                | mcp_server                                        |
| `ConfigVersionObjectTypeModelAlias`               | model_alias                                       |
| `ConfigVersionObjectTypeAutoModel`                | auto_model                                        |
| `ConfigVersionObjectTypeTokenQuota`               | token_quota                                       |
| `ConfigVersionObjectTypeBudgetEnforcement`        | budget_enforcement                                |
| `ConfigVersionObjectTypeRetentionPolicy`          | retention_policy                                  |
| `ConfigVersionObjectTypeContentMarking`           | content_marking                                   |