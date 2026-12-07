# LabellingQueue

The caller's queue in a project.


## Fields

| Field                                                                           | Type                                                                            | Required                                                                        | Description                                                                     |
| ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| `Total`                                                                         | `int64`                                                                         | :heavy_check_mark:                                                              | The caller's slots on items that are not excluded.                              |
| `Done`                                                                          | `int64`                                                                         | :heavy_check_mark:                                                              | Of those, the ones with nothing left to do: total minus remaining.              |
| `Remaining`                                                                     | `int64`                                                                         | :heavy_check_mark:                                                              | Unlabelled slots on items to label, plus labels sent back to the caller.        |
| `Next`                                                                          | [*components.LabellingQueueNext](../../models/components/labellingqueuenext.md) | :heavy_check_mark:                                                              | The next slot to work on, or null when nothing remains.                         |