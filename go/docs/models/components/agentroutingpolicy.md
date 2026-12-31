# AgentRoutingPolicy

How model auto chooses a model for this agent, in an organization whose admins have set no auto policy for Responses. balanced, price, quality and speed have a judge model choose among the candidates for each response, using current prices, measured latency and comparable evaluation results. weighted splits responses across the targets in proportion to their weights.


## Supported Types

### AgentWeightedRoutingPolicy

```go
agentRoutingPolicy := components.CreateAgentRoutingPolicyWeighted(components.AgentWeightedRoutingPolicy{/* values here */})
```

### AgentBalancedRoutingPolicy

```go
agentRoutingPolicy := components.CreateAgentRoutingPolicyBalanced(components.AgentBalancedRoutingPolicy{/* values here */})
```

### AgentPriceRoutingPolicy

```go
agentRoutingPolicy := components.CreateAgentRoutingPolicyPrice(components.AgentPriceRoutingPolicy{/* values here */})
```

### AgentQualityRoutingPolicy

```go
agentRoutingPolicy := components.CreateAgentRoutingPolicyQuality(components.AgentQualityRoutingPolicy{/* values here */})
```

### AgentSpeedRoutingPolicy

```go
agentRoutingPolicy := components.CreateAgentRoutingPolicySpeed(components.AgentSpeedRoutingPolicy{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch agentRoutingPolicy.Type {
	case components.AgentRoutingPolicyTypeWeighted:
		// agentRoutingPolicy.AgentWeightedRoutingPolicy is populated
	case components.AgentRoutingPolicyTypeBalanced:
		// agentRoutingPolicy.AgentBalancedRoutingPolicy is populated
	case components.AgentRoutingPolicyTypePrice:
		// agentRoutingPolicy.AgentPriceRoutingPolicy is populated
	case components.AgentRoutingPolicyTypeQuality:
		// agentRoutingPolicy.AgentQualityRoutingPolicy is populated
	case components.AgentRoutingPolicyTypeSpeed:
		// agentRoutingPolicy.AgentSpeedRoutingPolicy is populated
	default:
		// Unknown type - use agentRoutingPolicy.GetUnknownRaw() for raw JSON
}
```
