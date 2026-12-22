# NetworkPolicy

Public web access or a hostname allowlist for Code Interpreter. An empty list blocks outbound access. Shell domain secrets are never accepted.


## Supported Types

### NetworkPolicyPublicInternet

```go
networkPolicy := components.CreateNetworkPolicyPublicInternet(components.NetworkPolicyPublicInternet{/* values here */})
```

### NetworkPolicyAllowlist

```go
networkPolicy := components.CreateNetworkPolicyAllowlist(components.NetworkPolicyAllowlist{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch networkPolicy.Type {
	case components.NetworkPolicyTypePublicInternet:
		// networkPolicy.NetworkPolicyPublicInternet is populated
	case components.NetworkPolicyTypeAllowlist:
		// networkPolicy.NetworkPolicyAllowlist is populated
	default:
		// Unknown type - use networkPolicy.GetUnknownRaw() for raw JSON
}
```
