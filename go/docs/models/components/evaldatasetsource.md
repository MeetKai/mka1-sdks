# EvalDatasetSource

Dataset source. Inferred from file_id, path, or red_team_category when omitted.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.EvalDatasetSourceFile
```


## Values

| Name                           | Value                          |
| ------------------------------ | ------------------------------ |
| `EvalDatasetSourceFile`        | file                           |
| `EvalDatasetSourceHuggingface` | huggingface                    |
| `EvalDatasetSourceRedTeam`     | red_team                       |