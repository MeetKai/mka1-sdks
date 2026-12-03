# ~~Protocol~~

Deprecated and ignored: every port is HTTP. Omit it. Any other value is refused with 422.

> :warning: **DEPRECATED**: This will be removed in a future release, please migrate away from it as soon as possible.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ProtocolHTTP
```


## Values

| Name           | Value          |
| -------------- | -------------- |
| `ProtocolHTTP` | http           |