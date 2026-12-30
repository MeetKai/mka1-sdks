# DataModelType

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/operations"
)

value := operations.DataModelTypeLlm

// Open enum: custom values can be created with a direct type cast
custom := operations.DataModelType("custom_value")
```


## Values

| Name                        | Value                       |
| --------------------------- | --------------------------- |
| `DataModelTypeLlm`          | llm                         |
| `DataModelTypeEmbeddings`   | embeddings                  |
| `DataModelTypeImages`       | images                      |
| `DataModelTypeSpeechToText` | speech_to_text              |
| `DataModelTypeTextToSpeech` | text_to_speech              |
| `DataModelTypeRerank`       | rerank                      |
| `DataModelTypeDecisions`    | decisions                   |