# McpServerOAuthRequest


## Supported Types

### McpServerOAuthAutoConfigRequest

```go
mcpServerOAuthRequest := components.CreateMcpServerOAuthRequestMcpServerOAuthAutoConfigRequest(components.McpServerOAuthAutoConfigRequest{/* values here */})
```

### McpServerOAuthConfigRequest

```go
mcpServerOAuthRequest := components.CreateMcpServerOAuthRequestMcpServerOAuthConfigRequest(components.McpServerOAuthConfigRequest{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch mcpServerOAuthRequest.Type {
	case components.McpServerOAuthRequestTypeMcpServerOAuthAutoConfigRequest:
		// mcpServerOAuthRequest.McpServerOAuthAutoConfigRequest is populated
	case components.McpServerOAuthRequestTypeMcpServerOAuthConfigRequest:
		// mcpServerOAuthRequest.McpServerOAuthConfigRequest is populated
}
```
