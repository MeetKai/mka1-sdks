# AgentsSharePermissionRequestServiceAccount

Share with a service account of the organization.


## Fields

| Field                                                                                                | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `GranteeType`                                                                                        | [components.GranteeTypeServiceAccount](../../models/components/granteetypeserviceaccount.md)         | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `UserID`                                                                                             | `string`                                                                                             | :heavy_check_mark:                                                                                   | Printable ASCII only.                                                                                |
| `Role`                                                                                               | [components.AgentsGrantablePermissionRole](../../models/components/agentsgrantablepermissionrole.md) | :heavy_check_mark:                                                                                   | The role to give. `writer` includes `reader`.                                                        |