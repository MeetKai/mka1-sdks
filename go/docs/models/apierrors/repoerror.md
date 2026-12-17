# RepoError

The uniform error envelope. `error` is a stable machine-readable code
and `correlation_id` identifies the request in logs. A single valid
`X-Correlation-ID` is preserved. The service generates an ID when
the header is missing or invalid.



## Fields

| Field                                                              | Type                                                               | Required                                                           | Description                                                        | Example                                                            |
| ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ |
| `CorrelationID`                                                    | `string`                                                           | :heavy_check_mark:                                                 | N/A                                                                |                                                                    |
| `Error`                                                            | `string`                                                           | :heavy_check_mark:                                                 | N/A                                                                | not_found                                                          |
| `HTTPMeta`                                                         | [components.HTTPMetadata](../../models/components/httpmetadata.md) | :heavy_check_mark:                                                 | N/A                                                                |                                                                    |