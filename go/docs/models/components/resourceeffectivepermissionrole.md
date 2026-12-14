# ResourceEffectivePermissionRole

The highest role the principal holds on the resource. `owner` is the resource's creator. `manager` is an admin of the resource's organization asking about itself: it can read, write, delete and share the resource. Neither can be granted. `manager` includes `writer`, and `writer` includes `reader`.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ResourceEffectivePermissionRoleOwner

// Open enum: custom values can be created with a direct type cast
custom := components.ResourceEffectivePermissionRole("custom_value")
```


## Values

| Name                                     | Value                                    |
| ---------------------------------------- | ---------------------------------------- |
| `ResourceEffectivePermissionRoleOwner`   | owner                                    |
| `ResourceEffectivePermissionRoleManager` | manager                                  |
| `ResourceEffectivePermissionRoleWriter`  | writer                                   |
| `ResourceEffectivePermissionRoleReader`  | reader                                   |