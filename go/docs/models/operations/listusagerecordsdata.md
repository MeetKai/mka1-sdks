# ListUsageRecordsData


## Fields

| Field                                                       | Type                                                        | Required                                                    | Description                                                 |
| ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- | ----------------------------------------------------------- |
| `ID`                                                        | `string`                                                    | :heavy_check_mark:                                          | Stable record id                                            |
| `OccurredAt`                                                | `string`                                                    | :heavy_check_mark:                                          | When the usage occurred, ISO 8601                           |
| `OrgID`                                                     | `string`                                                    | :heavy_check_mark:                                          | N/A                                                         |
| `Service`                                                   | `string`                                                    | :heavy_check_mark:                                          | N/A                                                         |
| `TaskType`                                                  | `string`                                                    | :heavy_check_mark:                                          | N/A                                                         |
| `Model`                                                     | `*string`                                                   | :heavy_check_mark:                                          | N/A                                                         |
| `APIKeyID`                                                  | `*string`                                                   | :heavy_check_mark:                                          | N/A                                                         |
| `TeamID`                                                    | `*string`                                                   | :heavy_check_mark:                                          | N/A                                                         |
| `UserID`                                                    | `*string`                                                   | :heavy_check_mark:                                          | N/A                                                         |
| `RequestID`                                                 | `*string`                                                   | :heavy_check_mark:                                          | N/A                                                         |
| `Metrics`                                                   | map[string]`float64`                                        | :heavy_check_mark:                                          | Quantities, e.g. input_tokens, output_tokens, seconds       |
| `Cost`                                                      | `*float64`                                                  | :heavy_check_mark:                                          | Cost frozen when the usage was recorded; null when unpriced |
| `Currency`                                                  | `*string`                                                   | :heavy_check_mark:                                          | N/A                                                         |