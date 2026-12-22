# AgentsSharePermissionRequestUser

Share with a person of the organization.


## Fields

| Field                                                                                                | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `GranteeType`                                                                                        | [*components.GranteeTypeUser](../../models/components/granteetypeuser.md)                            | :heavy_minus_sign:                                                                                   | N/A                                                                                                  |
| `UserID`                                                                                             | `string`                                                                                             | :heavy_check_mark:                                                                                   | Printable ASCII only.                                                                                |
| `Role`                                                                                               | [components.AgentsGrantablePermissionRole](../../models/components/agentsgrantablepermissionrole.md) | :heavy_check_mark:                                                                                   | The role to give. `writer` includes `reader`.                                                        |