# CreateOrgScimTokenStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.CreateOrgScimTokenStatusActive

// Open enum: custom values can be created with a direct type cast
custom := operations.CreateOrgScimTokenStatus("custom_value")
```


## Values

| Name                                     | Value                                    |
| ---------------------------------------- | ---------------------------------------- |
| `CreateOrgScimTokenStatusActive`         | active                                   |
| `CreateOrgScimTokenStatusExpired`        | expired                                  |
| `CreateOrgScimTokenStatusRevoked`        | revoked                                  |
| `CreateOrgScimTokenStatusDecommissioned` | decommissioned                           |