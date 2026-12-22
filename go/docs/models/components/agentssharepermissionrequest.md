# AgentsSharePermissionRequest


## Supported Types

### AgentsSharePermissionRequestUser

```go
agentsSharePermissionRequest := components.CreateAgentsSharePermissionRequestAgentsSharePermissionRequestUser(components.AgentsSharePermissionRequestUser{/* values here */})
```

### AgentsSharePermissionRequestServiceAccount

```go
agentsSharePermissionRequest := components.CreateAgentsSharePermissionRequestAgentsSharePermissionRequestServiceAccount(components.AgentsSharePermissionRequestServiceAccount{/* values here */})
```

### AgentsSharePermissionRequestExternalUser

```go
agentsSharePermissionRequest := components.CreateAgentsSharePermissionRequestAgentsSharePermissionRequestExternalUser(components.AgentsSharePermissionRequestExternalUser{/* values here */})
```

### AgentsSharePermissionRequestTeam

```go
agentsSharePermissionRequest := components.CreateAgentsSharePermissionRequestAgentsSharePermissionRequestTeam(components.AgentsSharePermissionRequestTeam{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch agentsSharePermissionRequest.Type {
	case components.AgentsSharePermissionRequestTypeAgentsSharePermissionRequestUser:
		// agentsSharePermissionRequest.AgentsSharePermissionRequestUser is populated
	case components.AgentsSharePermissionRequestTypeAgentsSharePermissionRequestServiceAccount:
		// agentsSharePermissionRequest.AgentsSharePermissionRequestServiceAccount is populated
	case components.AgentsSharePermissionRequestTypeAgentsSharePermissionRequestExternalUser:
		// agentsSharePermissionRequest.AgentsSharePermissionRequestExternalUser is populated
	case components.AgentsSharePermissionRequestTypeAgentsSharePermissionRequestTeam:
		// agentsSharePermissionRequest.AgentsSharePermissionRequestTeam is populated
}
```
