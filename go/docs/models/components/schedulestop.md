# ScheduleStop


## Supported Types

### 

```go
scheduleStop := components.CreateScheduleStopStr(string{/* values here */})
```

### 

```go
scheduleStop := components.CreateScheduleStopArrayOfStr([]string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch scheduleStop.Type {
	case components.ScheduleStopTypeStr:
		// scheduleStop.Str is populated
	case components.ScheduleStopTypeArrayOfStr:
		// scheduleStop.ArrayOfStr is populated
	default:
		// Unknown type - use scheduleStop.GetUnknownRaw() for raw JSON
}
```
