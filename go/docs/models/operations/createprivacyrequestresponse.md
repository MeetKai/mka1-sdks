# CreatePrivacyRequestResponse


## Fields

| Field                                                                           | Type                                                                            | Required                                                                        | Description                                                                     |
| ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `HTTPMeta`                                                                      | [components.HTTPMetadata](../../models/components/httpmetadata.md)              | :heavy_check_mark:                                                              | N/A                                                                             |
| `GdprPrivacyRequest`                                                            | [*components.GdprPrivacyRequest](../../models/components/gdprprivacyrequest.md) | :heavy_minus_sign:                                                              | The subject already had an active request; it is returned as it is              |
| `Headers`                                                                       | map[string][]`string`                                                           | :heavy_check_mark:                                                              | N/A                                                                             |