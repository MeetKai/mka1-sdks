# PublishLabellingExportRequest

Record the commit that holds a pending export's files, which numbers it.


## Fields

| Field                                                                                      | Type                                                                                       | Required                                                                                   | Description                                                                                |
| ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------ |
| `Repository`                                                                               | `string`                                                                                   | :heavy_check_mark:                                                                         | The dataset repository the files were committed to, as org/name, at most 255 characters.   |
| `Branch`                                                                                   | `string`                                                                                   | :heavy_check_mark:                                                                         | The branch committed to, 1 to 255 characters.                                              |
| `CommitSha`                                                                                | `string`                                                                                   | :heavy_check_mark:                                                                         | The commit that holds the export's files: 40 hexadecimal characters, stored in lower case. |