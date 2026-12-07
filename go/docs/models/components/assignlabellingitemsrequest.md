# AssignLabellingItemsRequest


## Supported Types

### AssignLabellingItemsSplit

```go
assignLabellingItemsRequest := components.CreateAssignLabellingItemsRequestSplit(components.AssignLabellingItemsSplit{/* values here */})
```

### AssignLabellingItemsMove

```go
assignLabellingItemsRequest := components.CreateAssignLabellingItemsRequestMove(components.AssignLabellingItemsMove{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch assignLabellingItemsRequest.Type {
	case components.AssignLabellingItemsRequestTypeSplit:
		// assignLabellingItemsRequest.AssignLabellingItemsSplit is populated
	case components.AssignLabellingItemsRequestTypeMove:
		// assignLabellingItemsRequest.AssignLabellingItemsMove is populated
}
```
