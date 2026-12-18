# RequestSsoDomainVerificationForbiddenError

The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`)


## Fields

| Field                                                              | Type                                                               | Required                                                           | Description                                                        |
| ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ |
| `Message`                                                          | `string`                                                           | :heavy_check_mark:                                                 | N/A                                                                |
| `Code`                                                             | `*string`                                                          | :heavy_minus_sign:                                                 | N/A                                                                |
| `HTTPMeta`                                                         | [components.HTTPMetadata](../../models/components/httpmetadata.md) | :heavy_check_mark:                                                 | N/A                                                                |