# LimitScope

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.LimitScopeGlobal

// Open enum: custom values can be created with a direct type cast
custom := operations.LimitScope("custom_value")
```


## Values

| Name                     | Value                    |
| ------------------------ | ------------------------ |
| `LimitScopeGlobal`       | global                   |
| `LimitScopeOrg`          | org                      |
| `LimitScopeUser`         | user                     |
| `LimitScopeAPIKey`       | apiKey                   |
| `LimitScopeExternalUser` | externalUser             |