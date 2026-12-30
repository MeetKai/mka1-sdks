# ExportSecurityEventsResponse


## Fields

| Field                                                                  | Type                                                                   | Required                                                               | Description                                                            |
| ---------------------------------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| `HTTPMeta`                                                             | [components.HTTPMetadata](../../models/components/httpmetadata.md)     | :heavy_check_mark:                                                     | N/A                                                                    |
| `SecurityEvents`                                                       | [][components.SecurityEvent](../../models/components/securityevent.md) | :heavy_minus_sign:                                                     | The matching events, newest first.                                     |
| `Res`                                                                  | `*string`                                                              | :heavy_minus_sign:                                                     | The matching events, newest first.                                     |
| `Headers`                                                              | map[string][]`string`                                                  | :heavy_check_mark:                                                     | N/A                                                                    |