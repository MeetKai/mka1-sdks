# ShownWhen

Show this question only when an earlier single_choice question is answered with one of the listed options.


## Fields

| Field                                                                                   | Type                                                                                    | Required                                                                                | Description                                                                             |
| --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------- |
| `Question`                                                                              | `string`                                                                                | :heavy_check_mark:                                                                      | Id of an earlier single_choice question.                                                |
| `In`                                                                                    | []`string`                                                                              | :heavy_check_mark:                                                                      | 1 to 20 option ids of that question; this question is shown when one of them is chosen. |