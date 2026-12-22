# AgentsSharePermissionRequestTeam

Share with every member of a team of the organization.


## Fields

| Field                                                                                                | Type                                                                                                 | Required                                                                                             | Description                                                                                          |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `GranteeType`                                                                                        | [components.GranteeTypeTeam](../../models/components/granteetypeteam.md)                             | :heavy_check_mark:                                                                                   | N/A                                                                                                  |
| `TeamID`                                                                                             | `string`                                                                                             | :heavy_check_mark:                                                                                   | Printable ASCII only.                                                                                |
| `Role`                                                                                               | [components.AgentsGrantablePermissionRole](../../models/components/agentsgrantablepermissionrole.md) | :heavy_check_mark:                                                                                   | The role to give. `writer` includes `reader`.                                                        |