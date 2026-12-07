# ReviewLabellingItemRequest


## Supported Types

### ReviewLabellingItemAccept

```go
reviewLabellingItemRequest := components.CreateReviewLabellingItemRequestAccept(components.ReviewLabellingItemAccept{/* values here */})
```

### ReviewLabellingItemFix

```go
reviewLabellingItemRequest := components.CreateReviewLabellingItemRequestFix(components.ReviewLabellingItemFix{/* values here */})
```

### ReviewLabellingItemSendBack

```go
reviewLabellingItemRequest := components.CreateReviewLabellingItemRequestSendBack(components.ReviewLabellingItemSendBack{/* values here */})
```

## Union Discrimination

Use the `Type` field to determine which variant is active, then access the corresponding field:

```go
switch reviewLabellingItemRequest.Type {
	case components.ReviewLabellingItemRequestTypeAccept:
		// reviewLabellingItemRequest.ReviewLabellingItemAccept is populated
	case components.ReviewLabellingItemRequestTypeFix:
		// reviewLabellingItemRequest.ReviewLabellingItemFix is populated
	case components.ReviewLabellingItemRequestTypeSendBack:
		// reviewLabellingItemRequest.ReviewLabellingItemSendBack is populated
}
```
