# PiiAction

Action taken when personal data is detected: mask (replace with irreversible placeholder tags) or block (refuse the request or answer)

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.PiiActionMask

// Open enum: custom values can be created with a direct type cast
custom := components.PiiAction("custom_value")
```


## Values

| Name             | Value            |
| ---------------- | ---------------- |
| `PiiActionMask`  | mask             |
| `PiiActionBlock` | block            |