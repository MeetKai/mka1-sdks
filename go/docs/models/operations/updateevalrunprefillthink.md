# UpdateEvalRunPrefillThink


## Supported Types

### 

```go
updateEvalRunPrefillThink := operations.CreateUpdateEvalRunPrefillThinkBoolean(bool{/* values here */})
```

### 

```go
updateEvalRunPrefillThink := operations.CreateUpdateEvalRunPrefillThinkStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch updateEvalRunPrefillThink.Type {
	case operations.UpdateEvalRunPrefillThinkTypeBoolean:
		// updateEvalRunPrefillThink.Boolean is populated
	case operations.UpdateEvalRunPrefillThinkTypeStr:
		// updateEvalRunPrefillThink.Str is populated
	default:
		// Unknown type - use updateEvalRunPrefillThink.GetUnknownRaw() for raw JSON
}
```
