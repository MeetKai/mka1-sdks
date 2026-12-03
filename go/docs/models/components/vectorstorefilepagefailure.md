# VectorStoreFilePageFailure


## Fields

| Field                                             | Type                                              | Required                                          | Description                                       |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| `PageNumber`                                      | `int64`                                           | :heavy_check_mark:                                | The physical document page, starting at 1.        |
| `Reason`                                          | `string`                                          | :heavy_check_mark:                                | A sanitized reason the page could not be indexed. |