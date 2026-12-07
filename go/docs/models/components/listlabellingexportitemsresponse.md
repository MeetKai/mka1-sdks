# ListLabellingExportItemsResponse

A page of an export's items.


## Fields

| Field                                                                              | Type                                                                               | Required                                                                           | Description                                                                        |
| ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------- |
| `Object`                                                                           | `string`                                                                           | :heavy_check_mark:                                                                 | Always 'list'.                                                                     |
| `Data`                                                                             | [][components.LabellingExportItem](../../models/components/labellingexportitem.md) | :heavy_check_mark:                                                                 | The items of this page, in position order.                                         |
| `FirstID`                                                                          | `*string`                                                                          | :heavy_minus_sign:                                                                 | Id of the first item of the page.                                                  |
| `LastID`                                                                           | `*string`                                                                          | :heavy_minus_sign:                                                                 | Id of the last item of the page; pass it as `after` for the next page.             |
| `HasMore`                                                                          | `bool`                                                                             | :heavy_check_mark:                                                                 | Whether more items follow.                                                         |