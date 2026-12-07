# FormatOptions

The picks of an 'eval' or 'chat' export; empty for 'items'.


## Fields

| Field                                                                                                | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `InputField`                                                                                         | `*string`                                                                                            | :heavy_minus_sign:                                                                                   | The item field that is the input of an 'eval' or 'chat' line.                                        |
| `Target`                                                                                             | [*components.LabellingExportTargetUnion](../../models/components/labellingexporttargetunion.md)      | :heavy_minus_sign:                                                                                   | Where the target of an 'eval' or 'chat' line comes from: a question's final answer or an item field. |