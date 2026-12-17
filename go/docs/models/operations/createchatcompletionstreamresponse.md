# CreateChatCompletionStreamResponse


## Fields

| Field                                                                    | Type                                                                     | Required                                                                 | Description                                                              |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ | ------------------------------------------------------------------------ |
| `HTTPMeta`                                                               | [components.HTTPMetadata](../../models/components/httpmetadata.md)       | :heavy_check_mark:                                                       | N/A                                                                      |
| `OneOf`                                                                  | `*stream.EventStream[operations.CreateChatCompletionStreamResponseBody]` | :heavy_minus_sign:                                                       | OK                                                                       |
| `Headers`                                                                | map[string][]`string`                                                    | :heavy_check_mark:                                                       | N/A                                                                      |