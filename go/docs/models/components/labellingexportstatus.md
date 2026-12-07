# LabellingExportStatus

'pending' until its commit is recorded, then 'published'.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.LabellingExportStatusPending

// Open enum: custom values can be created with a direct type cast
custom := components.LabellingExportStatus("custom_value")
```


## Values

| Name                             | Value                            |
| -------------------------------- | -------------------------------- |
| `LabellingExportStatusPending`   | pending                          |
| `LabellingExportStatusPublished` | published                        |