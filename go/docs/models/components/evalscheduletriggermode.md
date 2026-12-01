# EvalScheduleTriggerMode

When this schedule fires: 'cadence' (cron/interval), 'on_agent_version' (automatically whenever a new saved-agent version is created), or 'both'.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.EvalScheduleTriggerModeCadence

// Open enum: custom values can be created with a direct type cast
custom := components.EvalScheduleTriggerMode("custom_value")
```


## Values

| Name                                    | Value                                   |
| --------------------------------------- | --------------------------------------- |
| `EvalScheduleTriggerModeCadence`        | cadence                                 |
| `EvalScheduleTriggerModeOnAgentVersion` | on_agent_version                        |
| `EvalScheduleTriggerModeBoth`           | both                                    |