# LabellingExportFormat

Shape of the files the export is built into: 'items' (items with labels), 'eval' (input and target) or 'chat' (a user and an assistant message).

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.LabellingExportFormatItems

// Open enum: custom values can be created with a direct type cast
custom := components.LabellingExportFormat("custom_value")
```


## Values

| Name                         | Value                        |
| ---------------------------- | ---------------------------- |
| `LabellingExportFormatItems` | items                        |
| `LabellingExportFormatEval`  | eval                         |
| `LabellingExportFormatChat`  | chat                         |