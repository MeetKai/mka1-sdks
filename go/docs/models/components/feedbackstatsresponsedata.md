# FeedbackStatsResponseData


## Supported Types

### FeedbackStatsDay

```go
feedbackStatsResponseData := components.CreateFeedbackStatsResponseDataFeedbackStatsDay(components.FeedbackStatsDay{/* values here */})
```

### FeedbackStatsGroup

```go
feedbackStatsResponseData := components.CreateFeedbackStatsResponseDataFeedbackStatsGroup(components.FeedbackStatsGroup{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch feedbackStatsResponseData.Type {
	case components.FeedbackStatsResponseDataTypeFeedbackStatsDay:
		// feedbackStatsResponseData.FeedbackStatsDay is populated
	case components.FeedbackStatsResponseDataTypeFeedbackStatsGroup:
		// feedbackStatsResponseData.FeedbackStatsGroup is populated
	default:
		// Unknown type - use feedbackStatsResponseData.GetUnknownRaw() for raw JSON
}
```
