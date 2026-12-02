# GetCostsUsageGroupBy

Group cost by model / api_key_id (tenant key) / team_id (sub-tenant within an org) / external_user_id (caller-supplied end user, X-On-Behalf-Of, for resale chargeback) / org_id


## Supported Types

### 

```go
getCostsUsageGroupBy := operations.CreateGetCostsUsageGroupByArrayOfCostsUsageGroupBy([]components.CostsUsageGroupBy{/* values here */})
```

### CostsUsageGroupBy

```go
getCostsUsageGroupBy := operations.CreateGetCostsUsageGroupByCostsUsageGroupBy(components.CostsUsageGroupBy{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch getCostsUsageGroupBy.Type {
	case operations.GetCostsUsageGroupByTypeArrayOfCostsUsageGroupBy:
		// getCostsUsageGroupBy.ArrayOfCostsUsageGroupBy is populated
	case operations.GetCostsUsageGroupByTypeCostsUsageGroupBy:
		// getCostsUsageGroupBy.CostsUsageGroupBy is populated
}
```
