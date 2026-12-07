# CreateLabellingExportRequestTargetUnion

Where the target of an 'eval' or 'chat' line comes from: a question's final answer or an item field.


## Supported Types

### CreateLabellingExportRequestTarget1

```go
createLabellingExportRequestTargetUnion := components.CreateCreateLabellingExportRequestTargetUnionCreateLabellingExportRequestTarget1(components.CreateLabellingExportRequestTarget1{/* values here */})
```

### CreateLabellingExportRequestTarget2

```go
createLabellingExportRequestTargetUnion := components.CreateCreateLabellingExportRequestTargetUnionCreateLabellingExportRequestTarget2(components.CreateLabellingExportRequestTarget2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch createLabellingExportRequestTargetUnion.Type {
	case components.CreateLabellingExportRequestTargetUnionTypeCreateLabellingExportRequestTarget1:
		// createLabellingExportRequestTargetUnion.CreateLabellingExportRequestTarget1 is populated
	case components.CreateLabellingExportRequestTargetUnionTypeCreateLabellingExportRequestTarget2:
		// createLabellingExportRequestTargetUnion.CreateLabellingExportRequestTarget2 is populated
}
```
