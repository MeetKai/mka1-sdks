# LabellingExportTargetUnion

Where the target of an 'eval' or 'chat' line comes from: a question's final answer or an item field.


## Supported Types

### LabellingExportTarget1

```go
labellingExportTargetUnion := components.CreateLabellingExportTargetUnionLabellingExportTarget1(components.LabellingExportTarget1{/* values here */})
```

### LabellingExportTarget2

```go
labellingExportTargetUnion := components.CreateLabellingExportTargetUnionLabellingExportTarget2(components.LabellingExportTarget2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch labellingExportTargetUnion.Type {
	case components.LabellingExportTargetUnionTypeLabellingExportTarget1:
		// labellingExportTargetUnion.LabellingExportTarget1 is populated
	case components.LabellingExportTargetUnionTypeLabellingExportTarget2:
		// labellingExportTargetUnion.LabellingExportTarget2 is populated
	default:
		// Unknown type - use labellingExportTargetUnion.GetUnknownRaw() for raw JSON
}
```
