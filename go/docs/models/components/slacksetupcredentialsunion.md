# SlackSetupCredentialsUnion

A Slack setup connector's credentials: an App Configuration refresh token or a Manager App user token.


## Supported Types

### SlackSetupCredentials1

```go
slackSetupCredentialsUnion := components.CreateSlackSetupCredentialsUnionSlackSetupCredentials1(components.SlackSetupCredentials1{/* values here */})
```

### SlackSetupCredentials2

```go
slackSetupCredentialsUnion := components.CreateSlackSetupCredentialsUnionSlackSetupCredentials2(components.SlackSetupCredentials2{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch slackSetupCredentialsUnion.Type {
	case components.SlackSetupCredentialsUnionTypeSlackSetupCredentials1:
		// slackSetupCredentialsUnion.SlackSetupCredentials1 is populated
	case components.SlackSetupCredentialsUnionTypeSlackSetupCredentials2:
		// slackSetupCredentialsUnion.SlackSetupCredentials2 is populated
}
```
