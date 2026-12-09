# ComputeProviderKind

What drives a backend: kubernetes, the cluster Compute runs in; runai, a Run:ai cluster; or runpod, a RunPod account. A deployment registers the kubernetes kind at most once and any other as often as it has something for it to drive, each under its own name. No request names a kind: a backend is selected by its name.

## Example Usage

```go
import (
	"github.com/MeetKai/mka1-sdks/go/models/components"
)

value := components.ComputeProviderKindKubernetes

// Open enum: custom values can be created with a direct type cast
custom := components.ComputeProviderKind("custom_value")
```


## Values

| Name                            | Value                           |
| ------------------------------- | ------------------------------- |
| `ComputeProviderKindKubernetes` | kubernetes                      |
| `ComputeProviderKindRunai`      | runai                           |
| `ComputeProviderKindRunpod`     | runpod                          |