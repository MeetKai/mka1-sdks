# ListLabellingExportsResponse

A page of a project's published exports.


## Fields

| Field                                                                      | Type                                                                       | Required                                                                   | Description                                                                |
| -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
| `Object`                                                                   | `string`                                                                   | :heavy_check_mark:                                                         | Always 'list'.                                                             |
| `Data`                                                                     | [][components.LabellingExport](../../models/components/labellingexport.md) | :heavy_check_mark:                                                         | The published exports of this page.                                        |
| `FirstID`                                                                  | `*string`                                                                  | :heavy_minus_sign:                                                         | Id of the first export of the page.                                        |
| `LastID`                                                                   | `*string`                                                                  | :heavy_minus_sign:                                                         | Id of the last export of the page; pass it as `after` for the next page.   |
| `HasMore`                                                                  | `bool`                                                                     | :heavy_check_mark:                                                         | Whether more exports follow.                                               |