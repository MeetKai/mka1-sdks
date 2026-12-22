# InterpreterNetworkPolicy


## Supported Types

### InterpreterAllowlistNetworkPolicy

```go
interpreterNetworkPolicy := components.CreateInterpreterNetworkPolicyAllowlist(components.InterpreterAllowlistNetworkPolicy{/* values here */})
```

### ShellPublicInternetNetworkPolicy

```go
interpreterNetworkPolicy := components.CreateInterpreterNetworkPolicyPublicInternet(components.ShellPublicInternetNetworkPolicy{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch interpreterNetworkPolicy.Type {
	case components.InterpreterNetworkPolicyTypeAllowlist:
		// interpreterNetworkPolicy.InterpreterAllowlistNetworkPolicy is populated
	case components.InterpreterNetworkPolicyTypePublicInternet:
		// interpreterNetworkPolicy.ShellPublicInternetNetworkPolicy is populated
	default:
		// Unknown type - use interpreterNetworkPolicy.GetUnknownRaw() for raw JSON
}
```
