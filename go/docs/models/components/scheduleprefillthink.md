# SchedulePrefillThink


## Supported Types

### 

```go
schedulePrefillThink := components.CreateSchedulePrefillThinkBoolean(bool{/* values here */})
```

### 

```go
schedulePrefillThink := components.CreateSchedulePrefillThinkStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch schedulePrefillThink.Type {
	case components.SchedulePrefillThinkTypeBoolean:
		// schedulePrefillThink.Boolean is populated
	case components.SchedulePrefillThinkTypeStr:
		// schedulePrefillThink.Str is populated
	default:
		// Unknown type - use schedulePrefillThink.GetUnknownRaw() for raw JSON
}
```
