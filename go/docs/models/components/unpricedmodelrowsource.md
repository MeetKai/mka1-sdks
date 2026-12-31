# UnpricedModelRowSource

Where the model comes from.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.UnpricedModelRowSourceCluster

// Open enum: custom values can be created with a direct type cast
custom := components.UnpricedModelRowSource("custom_value")
```


## Values

| Name                            | Value                           |
| ------------------------------- | ------------------------------- |
| `UnpricedModelRowSourceCluster` | cluster                         |
| `UnpricedModelRowSourceByo`     | byo                             |
| `UnpricedModelRowSourceServing` | serving                         |