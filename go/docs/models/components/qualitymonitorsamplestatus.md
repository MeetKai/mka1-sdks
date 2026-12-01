# QualityMonitorSampleStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.QualityMonitorSampleStatusPending

// Open enum: custom values can be created with a direct type cast
custom := components.QualityMonitorSampleStatus("custom_value")
```


## Values

| Name                                | Value                               |
| ----------------------------------- | ----------------------------------- |
| `QualityMonitorSampleStatusPending` | pending                             |
| `QualityMonitorSampleStatusScoring` | scoring                             |
| `QualityMonitorSampleStatusScored`  | scored                              |
| `QualityMonitorSampleStatusFailed`  | failed                              |
| `QualityMonitorSampleStatusSkipped` | skipped                             |