# SlackSetup

Slack setup details. A regular Slack connector has the two request URLs to paste into the Slack app's settings. A Slack setup connector (role bot_setup) has mode bot_setup, its Slack team ID and the setup callback URL instead. Null for other providers, and when the deployment has no public connector base URL.


## Supported Types

### AgentConnectorSlackRequestUrls

```go
slackSetup := components.CreateSlackSetupAgentConnectorSlackRequestUrls(components.AgentConnectorSlackRequestUrls{/* values here */})
```

### AgentConnectorSlackBotSetup

```go
slackSetup := components.CreateSlackSetupAgentConnectorSlackBotSetup(components.AgentConnectorSlackBotSetup{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch slackSetup.Type {
	case components.SlackSetupTypeAgentConnectorSlackRequestUrls:
		// slackSetup.AgentConnectorSlackRequestUrls is populated
	case components.SlackSetupTypeAgentConnectorSlackBotSetup:
		// slackSetup.AgentConnectorSlackBotSetup is populated
	default:
		// Unknown type - use slackSetup.GetUnknownRaw() for raw JSON
}
```
