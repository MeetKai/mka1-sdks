# UpdateVectorStoreConnectorCredentials

Replaces the stored credential, in the shape of the connector's `type`; takes effect at the next sync.


## Supported Types

### VectorStoreConnectorS3Credentials

```go
updateVectorStoreConnectorCredentials := operations.CreateUpdateVectorStoreConnectorCredentialsVectorStoreConnectorS3Credentials(components.VectorStoreConnectorS3Credentials{/* values here */})
```

### VectorStoreConnectorSharePointCredentials

```go
updateVectorStoreConnectorCredentials := operations.CreateUpdateVectorStoreConnectorCredentialsVectorStoreConnectorSharePointCredentials(components.VectorStoreConnectorSharePointCredentials{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch updateVectorStoreConnectorCredentials.Type {
	case operations.UpdateVectorStoreConnectorCredentialsTypeVectorStoreConnectorS3Credentials:
		// updateVectorStoreConnectorCredentials.VectorStoreConnectorS3Credentials is populated
	case operations.UpdateVectorStoreConnectorCredentialsTypeVectorStoreConnectorSharePointCredentials:
		// updateVectorStoreConnectorCredentials.VectorStoreConnectorSharePointCredentials is populated
}
```
