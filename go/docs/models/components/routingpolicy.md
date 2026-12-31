# RoutingPolicy


## Supported Types

### WeightedRoutingPolicy

```go
routingPolicy := components.CreateRoutingPolicyWeighted(components.WeightedRoutingPolicy{/* values here */})
```

### BalancedRoutingPolicy

```go
routingPolicy := components.CreateRoutingPolicyBalanced(components.BalancedRoutingPolicy{/* values here */})
```

### PriceRoutingPolicy

```go
routingPolicy := components.CreateRoutingPolicyPrice(components.PriceRoutingPolicy{/* values here */})
```

### QualityRoutingPolicy

```go
routingPolicy := components.CreateRoutingPolicyQuality(components.QualityRoutingPolicy{/* values here */})
```

### SpeedRoutingPolicy

```go
routingPolicy := components.CreateRoutingPolicySpeed(components.SpeedRoutingPolicy{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch routingPolicy.Type {
	case components.RoutingPolicyTypeWeighted:
		// routingPolicy.WeightedRoutingPolicy is populated
	case components.RoutingPolicyTypeBalanced:
		// routingPolicy.BalancedRoutingPolicy is populated
	case components.RoutingPolicyTypePrice:
		// routingPolicy.PriceRoutingPolicy is populated
	case components.RoutingPolicyTypeQuality:
		// routingPolicy.QualityRoutingPolicy is populated
	case components.RoutingPolicyTypeSpeed:
		// routingPolicy.SpeedRoutingPolicy is populated
}
```
