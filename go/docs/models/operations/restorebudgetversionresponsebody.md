# RestoreBudgetVersionResponseBody

OK


## Supported Types

### RestoreBudgetVersionResponseBody1

```go
restoreBudgetVersionResponseBody := operations.CreateRestoreBudgetVersionResponseBodyRestoreBudgetVersionResponseBody1(operations.RestoreBudgetVersionResponseBody1{/* values here */})
```

### RestoreBudgetVersionResponseBody2

```go
restoreBudgetVersionResponseBody := operations.CreateRestoreBudgetVersionResponseBodyRestoreBudgetVersionResponseBody2(operations.RestoreBudgetVersionResponseBody2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch restoreBudgetVersionResponseBody.Type {
	case operations.RestoreBudgetVersionResponseBodyTypeRestoreBudgetVersionResponseBody1:
		// restoreBudgetVersionResponseBody.RestoreBudgetVersionResponseBody1 is populated
	case operations.RestoreBudgetVersionResponseBodyTypeRestoreBudgetVersionResponseBody2:
		// restoreBudgetVersionResponseBody.RestoreBudgetVersionResponseBody2 is populated
	default:
		// Unknown type - use restoreBudgetVersionResponseBody.GetUnknownRaw() for raw JSON
}
```
