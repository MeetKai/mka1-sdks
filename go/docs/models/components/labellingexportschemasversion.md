# LabellingExportSchemasVersion

One schema version.


## Fields

| Field                                                                          | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `Version`                                                                      | `int64`                                                                        | :heavy_check_mark:                                                             | Schema version number.                                                         |
| `Questions`                                                                    | [][components.LabellingQuestion](../../models/components/labellingquestion.md) | :heavy_check_mark:                                                             | The questions of that version.                                                 |