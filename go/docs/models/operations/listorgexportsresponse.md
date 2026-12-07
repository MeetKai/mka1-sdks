# ListOrgExportsResponse


## Fields

| Field                                                                         | Type                                                                          | Required                                                                      | Description                                                                   |
| ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `HTTPMeta`                                                                    | [components.HTTPMetadata](../../models/components/httpmetadata.md)            | :heavy_check_mark:                                                            | N/A                                                                           |
| `GdprOrgExportList`                                                           | [*components.GdprOrgExportList](../../models/components/gdprorgexportlist.md) | :heavy_minus_sign:                                                            | The organization's exports                                                    |
| `Headers`                                                                     | map[string][]`string`                                                         | :heavy_check_mark:                                                            | N/A                                                                           |