# AgentsOpenAPIToolDefinitionSecretHeader

Authorization sends a Bearer token by default. X-API-Key sends the raw key. Requires secret_id.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.AgentsOpenAPIToolDefinitionSecretHeaderAuthorization

// Open enum: custom values can be created with a direct type cast
custom := components.AgentsOpenAPIToolDefinitionSecretHeader("custom_value")
```


## Values

| Name                                                   | Value                                                  |
| ------------------------------------------------------ | ------------------------------------------------------ |
| `AgentsOpenAPIToolDefinitionSecretHeaderAuthorization` | Authorization                                          |
| `AgentsOpenAPIToolDefinitionSecretHeaderXAPIKey`       | X-API-Key                                              |