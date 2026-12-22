# InterpreterNetworkPolicyUnion


## Supported Types

### ShellPublicInternetNetworkPolicy

```go
interpreterNetworkPolicyUnion := components.CreateInterpreterNetworkPolicyUnionPublicInternet(components.ShellPublicInternetNetworkPolicy{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch interpreterNetworkPolicyUnion.Type {
	case components.InterpreterNetworkPolicyUnionTypePublicInternet:
		// interpreterNetworkPolicyUnion.ShellPublicInternetNetworkPolicy is populated
	default:
		// Unknown type - use interpreterNetworkPolicyUnion.GetUnknownRaw() for raw JSON
}
```
