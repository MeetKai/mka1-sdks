# Labels

By question kind: single_choice an option id; multi_choice a list of option ids; text the text, at most 16000 characters; spans a list of spans.


## Supported Types

### 

```go
labels := components.CreateLabelsStr(string{/* values here */})
```

### 

```go
labels := components.CreateLabelsArrayOfStr([]string{/* values here */})
```

### 

```go
labels := components.CreateLabelsArrayOfLabellingSpan([]components.LabellingSpan{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch labels.Type {
	case components.LabelsTypeStr:
		// labels.Str is populated
	case components.LabelsTypeArrayOfStr:
		// labels.ArrayOfStr is populated
	case components.LabelsTypeArrayOfLabellingSpan:
		// labels.ArrayOfLabellingSpan is populated
	default:
		// Unknown type - use labels.GetUnknownRaw() for raw JSON
}
```
