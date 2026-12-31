# UpdateEvalRunStop


## Supported Types

### 

```go
updateEvalRunStop := operations.CreateUpdateEvalRunStopStr(string{/* values here */})
```

### 

```go
updateEvalRunStop := operations.CreateUpdateEvalRunStopArrayOfStr([]string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch updateEvalRunStop.Type {
	case operations.UpdateEvalRunStopTypeStr:
		// updateEvalRunStop.Str is populated
	case operations.UpdateEvalRunStopTypeArrayOfStr:
		// updateEvalRunStop.ArrayOfStr is populated
	default:
		// Unknown type - use updateEvalRunStop.GetUnknownRaw() for raw JSON
}
```
