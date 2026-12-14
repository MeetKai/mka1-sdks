# ~~ResourcePermissionSource~~

Deprecated: read `role`, and the permission list for what is stored. `role` and the list carry the same information. Where the role comes from: the resource's owner (`owner`), a permission held by this principal (`grant`), the resource's `team` permission (`team`), or neither (`none`), which is also the value for a `manager`.

> :warning: **DEPRECATED**: This will be removed in a future release, please migrate away from it as soon as possible.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ResourcePermissionSourceOwner

// Open enum: custom values can be created with a direct type cast
custom := components.ResourcePermissionSource("custom_value")
```


## Values

| Name                            | Value                           |
| ------------------------------- | ------------------------------- |
| `ResourcePermissionSourceOwner` | owner                           |
| `ResourcePermissionSourceGrant` | grant                           |
| `ResourcePermissionSourceTeam`  | team                            |
| `ResourcePermissionSourceNone`  | none                            |