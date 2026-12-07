# GetPrivacyRequestResponse


## Fields

| Field                                                                           | Type                                                                            | Required                                                                        | Description                                                                     |
| ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `HTTPMeta`                                                                      | [components.HTTPMetadata](../../models/components/httpmetadata.md)              | :heavy_check_mark:                                                              | N/A                                                                             |
| `GdprPrivacyRequest`                                                            | [*components.GdprPrivacyRequest](../../models/components/gdprprivacyrequest.md) | :heavy_minus_sign:                                                              | The request, with the outcome of each cleanup activity so far                   |
| `Headers`                                                                       | map[string][]`string`                                                           | :heavy_check_mark:                                                              | N/A                                                                             |