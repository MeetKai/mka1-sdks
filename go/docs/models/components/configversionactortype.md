# ConfigVersionActorType

Whether a person, a service account or the platform made the change

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ConfigVersionActorTypeUser

// Open enum: custom values can be created with a direct type cast
custom := components.ConfigVersionActorType("custom_value")
```


## Values

| Name                                   | Value                                  |
| -------------------------------------- | -------------------------------------- |
| `ConfigVersionActorTypeUser`           | user                                   |
| `ConfigVersionActorTypeServiceAccount` | service-account                        |
| `ConfigVersionActorTypeSystem`         | system                                 |