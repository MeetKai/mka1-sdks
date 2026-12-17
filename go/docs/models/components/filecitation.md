# FileCitation

Marks a position in one output_text part. A file ID and optional page can match several retrieved passages. The annotation does not identify a unique chunk.


## Fields

| Field                                                               | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `Type`                                                              | `string`                                                            | :heavy_check_mark:                                                  | The annotation type identifier for file citations.                  |
| `FileID`                                                            | `string`                                                            | :heavy_check_mark:                                                  | The ID of the file being cited.                                     |
| `Filename`                                                          | `string`                                                            | :heavy_check_mark:                                                  | The name of the file being cited.                                   |
| `Index`                                                             | `int64`                                                             | :heavy_check_mark:                                                  | The character index in the output text where this citation applies. |
| `PageNumber`                                                        | `*int64`                                                            | :heavy_minus_sign:                                                  | One-based source page of the cited passage, when available.         |