# AssignLabellingItemsMove

Move up to `count` of one person's unlabelled slots to another labeller, in item order.


## Fields

| Field                                             | Type                                              | Required                                          | Description                                       |
| ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- | ------------------------------------------------- |
| `Action`                                          | `string`                                          | :heavy_check_mark:                                | Move unlabelled slots from one person to another. |
| `FromUserID`                                      | `string`                                          | :heavy_check_mark:                                | User id whose unlabelled slots are moved.         |
| `ToUserID`                                        | `string`                                          | :heavy_check_mark:                                | Labeller of the project who receives them.        |
| `Count`                                           | `int64`                                           | :heavy_check_mark:                                | How many slots to move, 1 to 20000.               |