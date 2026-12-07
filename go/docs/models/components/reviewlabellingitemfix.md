# ReviewLabellingItemFix

Fix and accept: the reviewer's answers become final; the labellers' labels stay as they are.


## Fields

| Field                                                                                                            | Type                                                                                                             | Required                                                                                                         | Description                                                                                                      |
| ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `Decision`                                                                                                       | `string`                                                                                                         | :heavy_check_mark:                                                                                               | Accept the reviewer's own answers as the item's final label.                                                     |
| `Answers`                                                                                                        | map[string]`any`                                                                                                 | :heavy_check_mark:                                                                                               | The final label: answers by question id, checked against the project's current questions (see LabellingAnswers). |