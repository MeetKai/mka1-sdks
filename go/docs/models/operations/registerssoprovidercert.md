# RegisterSsoProviderCert


## Supported Types

### 

```go
registerSsoProviderCert := operations.CreateRegisterSsoProviderCertStr(string{/* values here */})
```

### 

```go
registerSsoProviderCert := operations.CreateRegisterSsoProviderCertArrayOfStr([]string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch registerSsoProviderCert.Type {
	case operations.RegisterSsoProviderCertTypeStr:
		// registerSsoProviderCert.Str is populated
	case operations.RegisterSsoProviderCertTypeArrayOfStr:
		// registerSsoProviderCert.ArrayOfStr is populated
}
```
