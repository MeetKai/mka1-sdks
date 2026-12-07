# LabellingAnswers

By question kind: single_choice an option id; multi_choice a list of option ids; text the text, at most 16000 characters; spans a list of spans.


## Supported Types

### 

```go
labellingAnswers := components.CreateLabellingAnswersStr(string{/* values here */})
```

### 

```go
labellingAnswers := components.CreateLabellingAnswersArrayOfStr([]string{/* values here */})
```

### 

```go
labellingAnswers := components.CreateLabellingAnswersArrayOfLabellingSpan([]components.LabellingSpan{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch labellingAnswers.Type {
	case components.LabellingAnswersTypeStr:
		// labellingAnswers.Str is populated
	case components.LabellingAnswersTypeArrayOfStr:
		// labellingAnswers.ArrayOfStr is populated
	case components.LabellingAnswersTypeArrayOfLabellingSpan:
		// labellingAnswers.ArrayOfLabellingSpan is populated
	default:
		// Unknown type - use labellingAnswers.GetUnknownRaw() for raw JSON
}
```
