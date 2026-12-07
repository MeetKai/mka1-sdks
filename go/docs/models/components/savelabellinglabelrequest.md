# SaveLabellingLabelRequest

Save the caller's label in a slot.


## Fields

| Field                                                                                                      | Type                                                                                                       | Required                                                                                                   | Description                                                                                                |
| ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `Answers`                                                                                                  | map[string]`any`                                                                                           | :heavy_check_mark:                                                                                         | The label: answers by question id, checked against the project's current questions (see LabellingAnswers). |