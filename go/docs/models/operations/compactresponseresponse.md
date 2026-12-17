# CompactResponseResponse


## Fields

| Field                                                                          | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `HTTPMeta`                                                                     | [components.HTTPMetadata](../../models/components/httpmetadata.md)             | :heavy_check_mark:                                                             | N/A                                                                            |
| `CompactedResponse`                                                            | [*components.CompactedResponse](../../models/components/compactedresponse.md)  | :heavy_minus_sign:                                                             | The compacted response object containing user messages and compaction summary. |
| `Headers`                                                                      | map[string][]`string`                                                          | :heavy_check_mark:                                                             | N/A                                                                            |