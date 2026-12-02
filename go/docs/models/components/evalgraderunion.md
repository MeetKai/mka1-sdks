# EvalGraderUnion


## Supported Types

### EvalGrader1

```go
evalGraderUnion := components.CreateEvalGraderUnionPython(components.EvalGrader1{/* values here */})
```

### EvalGrader2

```go
evalGraderUnion := components.CreateEvalGraderUnionBuiltin(components.EvalGrader2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch evalGraderUnion.Type {
	case components.EvalGraderUnionTypePython:
		// evalGraderUnion.EvalGrader1 is populated
	case components.EvalGraderUnionTypeBuiltin:
		// evalGraderUnion.EvalGrader2 is populated
}
```
