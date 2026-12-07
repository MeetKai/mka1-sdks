# GetOrgExportResponse


## Fields

| Field                                                                 | Type                                                                  | Required                                                              | Description                                                           |
| --------------------------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------- | --------------------------------------------------------------------- |
| `HTTPMeta`                                                            | [components.HTTPMetadata](../../models/components/httpmetadata.md)    | :heavy_check_mark:                                                    | N/A                                                                   |
| `GdprOrgExport`                                                       | [*components.GdprOrgExport](../../models/components/gdprorgexport.md) | :heavy_minus_sign:                                                    | The export                                                            |
| `Headers`                                                             | map[string][]`string`                                                 | :heavy_check_mark:                                                    | N/A                                                                   |