# UpdateSsoProviderCredentialsCert


## Supported Types

### 

```go
updateSsoProviderCredentialsCert := operations.CreateUpdateSsoProviderCredentialsCertStr(string{/* values here */})
```

### 

```go
updateSsoProviderCredentialsCert := operations.CreateUpdateSsoProviderCredentialsCertArrayOfStr([]string{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch updateSsoProviderCredentialsCert.Type {
	case operations.UpdateSsoProviderCredentialsCertTypeStr:
		// updateSsoProviderCredentialsCert.Str is populated
	case operations.UpdateSsoProviderCredentialsCertTypeArrayOfStr:
		// updateSsoProviderCredentialsCert.ArrayOfStr is populated
}
```
