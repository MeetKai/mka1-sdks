# OpenAPIToolDefinitionSecretHeader

Authorization sends a Bearer token (default). X-API-Key sends the raw key.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.OpenAPIToolDefinitionSecretHeaderAuthorization

// Open enum: custom values can be created with a direct type cast
custom := components.OpenAPIToolDefinitionSecretHeader("custom_value")
```


## Values

| Name                                             | Value                                            |
| ------------------------------------------------ | ------------------------------------------------ |
| `OpenAPIToolDefinitionSecretHeaderAuthorization` | Authorization                                    |
| `OpenAPIToolDefinitionSecretHeaderXAPIKey`       | X-API-Key                                        |