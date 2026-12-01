# CreateRedTeamSuiteResponsePrefillThink


## Supported Types

### 

```go
createRedTeamSuiteResponsePrefillThink := components.CreateCreateRedTeamSuiteResponsePrefillThinkBoolean(bool{/* values here */})
```

### 

```go
createRedTeamSuiteResponsePrefillThink := components.CreateCreateRedTeamSuiteResponsePrefillThinkStr(string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch createRedTeamSuiteResponsePrefillThink.Type {
	case components.CreateRedTeamSuiteResponsePrefillThinkTypeBoolean:
		// createRedTeamSuiteResponsePrefillThink.Boolean is populated
	case components.CreateRedTeamSuiteResponsePrefillThinkTypeStr:
		// createRedTeamSuiteResponsePrefillThink.Str is populated
	default:
		// Unknown type - use createRedTeamSuiteResponsePrefillThink.GetUnknownRaw() for raw JSON
}
```
