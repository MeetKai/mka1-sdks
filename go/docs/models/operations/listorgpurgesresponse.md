# ListOrgPurgesResponse


## Fields

| Field                                                                       | Type                                                                        | Required                                                                    | Description                                                                 |
| --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| `HTTPMeta`                                                                  | [components.HTTPMetadata](../../models/components/httpmetadata.md)          | :heavy_check_mark:                                                          | N/A                                                                         |
| `GdprOrgPurgeList`                                                          | [*components.GdprOrgPurgeList](../../models/components/gdprorgpurgelist.md) | :heavy_minus_sign:                                                          | The purges                                                                  |
| `Headers`                                                                   | map[string][]`string`                                                       | :heavy_check_mark:                                                          | N/A                                                                         |