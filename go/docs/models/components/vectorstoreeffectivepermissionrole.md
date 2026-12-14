# VectorStoreEffectivePermissionRole

The highest role the principal holds on the store. `owner` is the store's creator. `manager` is an admin of the store's organization asking about itself: it can read, write, delete and share the store. Neither can be granted. `manager` includes `writer`, and `writer` includes `reader`.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.VectorStoreEffectivePermissionRoleOwner

// Open enum: custom values can be created with a direct type cast
custom := components.VectorStoreEffectivePermissionRole("custom_value")
```


## Values

| Name                                        | Value                                       |
| ------------------------------------------- | ------------------------------------------- |
| `VectorStoreEffectivePermissionRoleOwner`   | owner                                       |
| `VectorStoreEffectivePermissionRoleManager` | manager                                     |
| `VectorStoreEffectivePermissionRoleWriter`  | writer                                      |
| `VectorStoreEffectivePermissionRoleReader`  | reader                                      |