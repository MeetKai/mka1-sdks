# AssignLabellingItemsSplit

Split the unassigned slots evenly, in item order.


## Fields

| Field                                                                                                         | Type                                                                                                          | Required                                                                                                      | Description                                                                                                   |
| ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| `Action`                                                                                                      | `string`                                                                                                      | :heavy_check_mark:                                                                                            | Split every unassigned slot among the given labellers.                                                        |
| `LabellerUserIds`                                                                                             | []`string`                                                                                                    | :heavy_check_mark:                                                                                            | Labellers of the project to split the unassigned slots among, in round-robin order. Repeated ids are dropped. |