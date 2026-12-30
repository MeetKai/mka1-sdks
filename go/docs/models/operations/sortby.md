# SortBy

Sort by public ID, creation timestamp or release date. Missing dates sort last in both directions. Ties use ID ascending.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.SortByID
```


## Values

| Name                | Value               |
| ------------------- | ------------------- |
| `SortByID`          | id                  |
| `SortByCreated`     | created             |
| `SortByReleaseDate` | release_date        |