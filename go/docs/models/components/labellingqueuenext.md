# LabellingQueueNext


## Fields

| Field                                                                | Type                                                                 | Required                                                             | Description                                                          |
| -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- | -------------------------------------------------------------------- |
| `Item`                                                               | [components.LabellingItem](../../models/components/labellingitem.md) | :heavy_check_mark:                                                   | One item of a labelling project.                                     |
| `Slot`                                                               | [components.LabellingSlot](../../models/components/labellingslot.md) | :heavy_check_mark:                                                   | One labeller seat of an item and the label saved in it.              |
| `SentBackComment`                                                    | `*string`                                                            | :heavy_check_mark:                                                   | The reviewer's comment when the label was sent back, else null.      |