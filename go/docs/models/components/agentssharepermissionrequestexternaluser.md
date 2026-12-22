# AgentsSharePermissionRequestExternalUser

Share with an end user of the organization.


## Fields

| Field                                                                                                | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `GranteeType`                                                                                        | [components.GranteeTypeExternalUser](../../models/components/granteetypeexternaluser.md)             | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `ExternalUserID`                                                                                     | `string`                                                                                             | :heavy_check_mark:                                                                                   | Printable ASCII only.                                                                                |
| `Role`                                                                                               | [components.AgentsGrantablePermissionRole](../../models/components/agentsgrantablepermissionrole.md) | :heavy_check_mark:                                                                                   | The role to give. `writer` includes `reader`.                                                        |