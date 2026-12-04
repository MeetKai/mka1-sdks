# UpdateContentMarkingResponseBody

OK


## Fields

| Field                                                                                         | Type                                                                                          | Required                                                                                      | Description                                                                                   |
| --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| `Object`                                                                                      | `string`                                                                                      | :heavy_check_mark:                                                                            | N/A                                                                                           |
| `ContentCredentials`                                                                          | `bool`                                                                                        | :heavy_check_mark:                                                                            | The organization's own setting: embed signed C2PA content credentials in its generated output |
| `ForcedByCluster`                                                                             | `bool`                                                                                        | :heavy_check_mark:                                                                            | A cluster admin forced content credentials on for every organization, whatever this setting   |
| `ContentCredentialsAvailable`                                                                 | `bool`                                                                                        | :heavy_check_mark:                                                                            | Whether this cluster holds a signing certificate, so content credentials can be turned on     |