# OpenAPIToolSetPermissionRole

`manager` is the creator: it is never given and cannot be removed. `writer` includes `reader`.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.OpenAPIToolSetPermissionRoleManager

// Open enum: custom values can be created with a direct type cast
custom := components.OpenAPIToolSetPermissionRole("custom_value")
```


## Values

| Name                                  | Value                                 |
| ------------------------------------- | ------------------------------------- |
| `OpenAPIToolSetPermissionRoleManager` | manager                               |
| `OpenAPIToolSetPermissionRoleWriter`  | writer                                |
| `OpenAPIToolSetPermissionRoleReader`  | reader                                |