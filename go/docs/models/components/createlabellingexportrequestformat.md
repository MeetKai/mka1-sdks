# CreateLabellingExportRequestFormat

Shape of the files the export is built into: 'items' (items with labels), 'eval' (input and target) or 'chat' (a user and an assistant message).

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.CreateLabellingExportRequestFormatItems
```


## Values

| Name                                      | Value                                     |
| ----------------------------------------- | ----------------------------------------- |
| `CreateLabellingExportRequestFormatItems` | items                                     |
| `CreateLabellingExportRequestFormatEval`  | eval                                      |
| `CreateLabellingExportRequestFormatChat`  | chat                                      |