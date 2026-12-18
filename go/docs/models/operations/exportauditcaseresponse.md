# ExportAuditCaseResponse


## Fields

| Field                                                                     | Type                                                                      | Required                                                                  | Description                                                               |
| ------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `HTTPMeta`                                                                | [components.HTTPMetadata](../../models/components/httpmetadata.md)        | :heavy_check_mark:                                                        | N/A                                                                       |
| `AuditCaseDetail`                                                         | [*components.AuditCaseDetail](../../models/components/auditcasedetail.md) | :heavy_minus_sign:                                                        | The case in the requested format.                                         |
| `TwoHundredTextCsvRes`                                                    | `*string`                                                                 | :heavy_minus_sign:                                                        | The case in the requested format.                                         |
| `TwoHundredApplicationXNdjsonRes`                                         | `*string`                                                                 | :heavy_minus_sign:                                                        | The case in the requested format.                                         |
| `TwoHundredTextHTMLRes`                                                   | `*string`                                                                 | :heavy_minus_sign:                                                        | The case in the requested format.                                         |