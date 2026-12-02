# VectorStoreConnectorBrowseListData

A folder or an object directly inside the browsed folder. Only objects say whether the rules select them: a folder's answer is that of everything beneath it.


## Supported Types

### VectorStoreConnectorBrowseFolder

```go
vectorStoreConnectorBrowseListData := components.CreateVectorStoreConnectorBrowseListDataFolder(components.VectorStoreConnectorBrowseFolder{/* values here */})
```

### VectorStoreConnectorBrowseObject

```go
vectorStoreConnectorBrowseListData := components.CreateVectorStoreConnectorBrowseListDataObject(components.VectorStoreConnectorBrowseObject{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch vectorStoreConnectorBrowseListData.Type {
	case components.VectorStoreConnectorBrowseListDataTypeFolder:
		// vectorStoreConnectorBrowseListData.VectorStoreConnectorBrowseFolder is populated
	case components.VectorStoreConnectorBrowseListDataTypeObject:
		// vectorStoreConnectorBrowseListData.VectorStoreConnectorBrowseObject is populated
	default:
		// Unknown type - use vectorStoreConnectorBrowseListData.GetUnknownRaw() for raw JSON
}
```
