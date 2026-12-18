# UpdateOrgScimMappingsCredentialStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.UpdateOrgScimMappingsCredentialStatusActive

// Open enum: custom values can be created with a direct type cast
custom := operations.UpdateOrgScimMappingsCredentialStatus("custom_value")
```


## Values

| Name                                                  | Value                                                 |
| ----------------------------------------------------- | ----------------------------------------------------- |
| `UpdateOrgScimMappingsCredentialStatusActive`         | active                                                |
| `UpdateOrgScimMappingsCredentialStatusExpired`        | expired                                               |
| `UpdateOrgScimMappingsCredentialStatusRevoked`        | revoked                                               |
| `UpdateOrgScimMappingsCredentialStatusDecommissioned` | decommissioned                                        |