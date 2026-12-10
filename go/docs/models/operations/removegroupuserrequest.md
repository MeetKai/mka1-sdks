# RemoveGroupUserRequest


## Fields

| Field                                                               | Type                                                                | Required                                                            | Description                                                         |
| ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- | ------------------------------------------------------------------- |
| `OrgID`                                                             | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `GroupID`                                                           | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `UserID`                                                            | `string`                                                            | :heavy_check_mark:                                                  | N/A                                                                 |
| `XOnBehalfOf`                                                       | `*string`                                                           | :heavy_minus_sign:                                                  | Optional external end-user identifier forwarded by the API gateway. |