# Access

The connector's new access settings, replacing the old ones. Use the connector's own provider's shape; another provider's shape returns 400. A setup bot or a web connector has none (409).


## Supported Types

### TelegramConnectorAccess

```go
access := operations.CreateAccessTelegramConnectorAccess(components.TelegramConnectorAccess{/* values here */})
```

### WhatsAppConnectorAccess

```go
access := operations.CreateAccessWhatsAppConnectorAccess(components.WhatsAppConnectorAccess{/* values here */})
```

### SlackConnectorAccess

```go
access := operations.CreateAccessSlackConnectorAccess(components.SlackConnectorAccess{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch access.Type {
	case operations.AccessTypeTelegramConnectorAccess:
		// access.TelegramConnectorAccess is populated
	case operations.AccessTypeWhatsAppConnectorAccess:
		// access.WhatsAppConnectorAccess is populated
	case operations.AccessTypeSlackConnectorAccess:
		// access.SlackConnectorAccess is populated
}
```
