# AgentsPermissionGranteeType

Who a share names: a person of the organization (`user`), a service account of the organization (`service_account`), an end user that requests are made on behalf of with `X-On-Behalf-Of` (`external_user`), or every member of a team of the organization (`team`).

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.AgentsPermissionGranteeTypeUser

// Open enum: custom values can be created with a direct type cast
custom := components.AgentsPermissionGranteeType("custom_value")
```


## Values

| Name                                        | Value                                       |
| ------------------------------------------- | ------------------------------------------- |
| `AgentsPermissionGranteeTypeUser`           | user                                        |
| `AgentsPermissionGranteeTypeServiceAccount` | service_account                             |
| `AgentsPermissionGranteeTypeExternalUser`   | external_user                               |
| `AgentsPermissionGranteeTypeTeam`           | team                                        |