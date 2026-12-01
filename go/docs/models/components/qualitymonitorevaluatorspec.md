# QualityMonitorEvaluatorSpec


## Supported Types

### QualityMonitorBuiltinEvaluatorSpec

```go
qualityMonitorEvaluatorSpec := components.CreateQualityMonitorEvaluatorSpecBuiltin(components.QualityMonitorBuiltinEvaluatorSpec{/* values here */})
```

### QualityMonitorCustomEvaluatorSpec

```go
qualityMonitorEvaluatorSpec := components.CreateQualityMonitorEvaluatorSpecCustomRubric(components.QualityMonitorCustomEvaluatorSpec{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch qualityMonitorEvaluatorSpec.Type {
	case components.QualityMonitorEvaluatorSpecTypeBuiltin:
		// qualityMonitorEvaluatorSpec.QualityMonitorBuiltinEvaluatorSpec is populated
	case components.QualityMonitorEvaluatorSpecTypeCustomRubric:
		// qualityMonitorEvaluatorSpec.QualityMonitorCustomEvaluatorSpec is populated
	default:
		// Unknown type - use qualityMonitorEvaluatorSpec.GetUnknownRaw() for raw JSON
}
```
