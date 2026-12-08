# ComputeProviderVolumesKind

An elastic volume grows with what is written to it and takes no size. A sized volume is created with a size and never holds more.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ComputeProviderVolumesKindElastic

// Open enum: custom values can be created with a direct type cast
custom := components.ComputeProviderVolumesKind("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `ComputeProviderVolumesKindElastic` | elastic                             |
| `ComputeProviderVolumesKindSized`   | sized                               |