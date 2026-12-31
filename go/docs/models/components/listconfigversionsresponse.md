# ListConfigVersionsResponse


## Fields

| Field                                                                  | Type                                                                   | Required                                                               | Description                                                            |
| ---------------------------------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| `Object`                                                               | `string`                                                               | :heavy_check_mark:                                                     | N/A                                                                    |
| `Data`                                                                 | [][components.ConfigVersion](../../models/components/configversion.md) | :heavy_check_mark:                                                     | Versions, newest first                                                 |
| `HasMore`                                                              | `bool`                                                                 | :heavy_check_mark:                                                     | Whether older versions follow                                          |
| `FirstID`                                                              | `*string`                                                              | :heavy_minus_sign:                                                     | ID of the first version in the list                                    |
| `LastID`                                                               | `*string`                                                              | :heavy_minus_sign:                                                     | ID of the last version in the list. Send it as `after` to read on      |