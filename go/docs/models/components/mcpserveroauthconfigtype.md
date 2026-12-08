# McpServerOAuthConfigType

auto when the gateway discovered the provider and registered this client itself.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.McpServerOAuthConfigTypeManual

// Open enum: custom values can be created with a direct type cast
custom := components.McpServerOAuthConfigType("custom_value")
```


## Values

| Name                             | Value                            |
| -------------------------------- | -------------------------------- |
| `McpServerOAuthConfigTypeManual` | manual                           |
| `McpServerOAuthConfigTypeAuto`   | auto                             |