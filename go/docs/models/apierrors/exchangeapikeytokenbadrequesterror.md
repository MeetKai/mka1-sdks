# ExchangeAPIKeyTokenBadRequestError

Invalid JSON or request fields. Each detail identifies the invalid field.


## Fields

| Field                                                                                          | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `Message`                                                                                      | `string`                                                                                       | :heavy_check_mark:                                                                             | Top-level validation error summary for the request body.                                       |
| `Details`                                                                                      | [][operations.ExchangeAPIKeyTokenDetail](../../models/operations/exchangeapikeytokendetail.md) | :heavy_check_mark:                                                                             | List of field-level validation errors.                                                         |
| `HTTPMeta`                                                                                     | [components.HTTPMetadata](../../models/components/httpmetadata.md)                             | :heavy_check_mark:                                                                             | N/A                                                                                            |