# GetOrgPurgeResponse


## Fields

| Field                                                               | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `HTTPMeta`                                                          | [components.HTTPMetadata](../../models/components/httpmetadata.md)  | :heavy_check_mark:                                                  | N/A                                                                 |
| `GdprOrgPurge`                                                      | [*components.GdprOrgPurge](../../models/components/gdprorgpurge.md) | :heavy_minus_sign:                                                  | The purge, with the report of each service that has run so far      |
| `Headers`                                                           | map[string][]`string`                                               | :heavy_check_mark:                                                  | N/A                                                                 |