# UpdateClusterContentMarkingResponseBody

OK


## Fields

| Field                                                                                     | Type                                                                                      | Required                                                                                  | Description                                                                               |
| ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------- |
| `Object`                                                                                  | `string`                                                                                  | :heavy_check_mark:                                                                        | N/A                                                                                       |
| `Forced`                                                                                  | `bool`                                                                                    | :heavy_check_mark:                                                                        | Content credentials are on for every organization, whatever its own setting               |
| `ContentCredentialsAvailable`                                                             | `bool`                                                                                    | :heavy_check_mark:                                                                        | Whether this cluster holds a signing certificate, so content credentials can be turned on |