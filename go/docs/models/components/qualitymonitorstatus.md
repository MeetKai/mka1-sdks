# QualityMonitorStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.QualityMonitorStatusCalibrating

// Open enum: custom values can be created with a direct type cast
custom := components.QualityMonitorStatus("custom_value")
```


## Values

| Name                                        | Value                                       |
| ------------------------------------------- | ------------------------------------------- |
| `QualityMonitorStatusCalibrating`           | calibrating                                 |
| `QualityMonitorStatusHealthy`               | healthy                                     |
| `QualityMonitorStatusDrifted`               | drifted                                     |
| `QualityMonitorStatusPaused`                | paused                                      |
| `QualityMonitorStatusPausedIdentityRevoked` | paused_identity_revoked                     |