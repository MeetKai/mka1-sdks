# SecretHeader

Authorization sends a Bearer token (default). X-API-Key sends the raw key.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.SecretHeaderAuthorization

// Open enum: custom values can be created with a direct type cast
custom := components.SecretHeader("custom_value")
```


## Values

| Name                        | Value                       |
| --------------------------- | --------------------------- |
| `SecretHeaderAuthorization` | Authorization               |
| `SecretHeaderXAPIKey`       | X-API-Key                   |