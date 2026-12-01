# CreateRedTeamSuiteResponseStop


## Supported Types

### 

```go
createRedTeamSuiteResponseStop := components.CreateCreateRedTeamSuiteResponseStopStr(string{/* values here */})
```

### 

```go
createRedTeamSuiteResponseStop := components.CreateCreateRedTeamSuiteResponseStopArrayOfStr([]string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch createRedTeamSuiteResponseStop.Type {
	case components.CreateRedTeamSuiteResponseStopTypeStr:
		// createRedTeamSuiteResponseStop.Str is populated
	case components.CreateRedTeamSuiteResponseStopTypeArrayOfStr:
		// createRedTeamSuiteResponseStop.ArrayOfStr is populated
	default:
		// Unknown type - use createRedTeamSuiteResponseStop.GetUnknownRaw() for raw JSON
}
```
