# ListUsageRecordsResponseBody

OK


## Fields

| Field                                                                                | Type                                                                                 | Required                                                                             | Description                                                                          |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| `Data`                                                                               | [][operations.ListUsageRecordsData](../../models/operations/listusagerecordsdata.md) | :heavy_check_mark:                                                                   | N/A                                                                                  |
| `HasMore`                                                                            | `bool`                                                                               | :heavy_check_mark:                                                                   | N/A                                                                                  |
| `NextCursor`                                                                         | `*string`                                                                            | :heavy_check_mark:                                                                   | Pass as `after` to read the next page; null on the last page                         |