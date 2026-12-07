# LastExport


## Fields

| Field                                          | Type                                           | Required                                       | Description                                    |
| ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- | ---------------------------------------------- |
| `Version`                                      | `int64`                                        | :heavy_check_mark:                             | Version number of the newest published export. |
| `ItemCount`                                    | `int64`                                        | :heavy_check_mark:                             | How many items it holds.                       |
| `PublishedAt`                                  | [time.Time](https://pkg.go.dev/time#Time)      | :heavy_check_mark:                             | When its commit was recorded.                  |