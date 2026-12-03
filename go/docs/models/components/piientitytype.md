# PiiEntityType

Structured personal data category: msisdn (phone numbers), card (payment cards), national_id (regional ID numbers), or iban (bank account IBANs)

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.PiiEntityTypeMsisdn

// Open enum: custom values can be created with a direct type cast
custom := components.PiiEntityType("custom_value")
```


## Values

| Name                      | Value                     |
| ------------------------- | ------------------------- |
| `PiiEntityTypeMsisdn`     | msisdn                    |
| `PiiEntityTypeCard`       | card                      |
| `PiiEntityTypeNationalID` | national_id               |
| `PiiEntityTypeIban`       | iban                      |