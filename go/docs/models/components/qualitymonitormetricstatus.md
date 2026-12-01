# QualityMonitorMetricStatus

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.QualityMonitorMetricStatusCalibrating

// Open enum: custom values can be created with a direct type cast
custom := components.QualityMonitorMetricStatus("custom_value")
```


## Values

| Name                                    | Value                                   |
| --------------------------------------- | --------------------------------------- |
| `QualityMonitorMetricStatusCalibrating` | calibrating                             |
| `QualityMonitorMetricStatusHealthy`     | healthy                                 |
| `QualityMonitorMetricStatusDrifted`     | drifted                                 |