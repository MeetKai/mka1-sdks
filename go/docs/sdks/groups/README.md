# Auth.Groups

## Overview

### Available Operations

* [Create](#create) - Create a group
* [List](#list) - List groups in an org
* [Get](#get) - Get a group
* [Update](#update) - Rename a group
* [Delete](#delete) - Delete a group
* [AddUser](#adduser) - Add a user to a group
* [ListUsers](#listusers) - List a group's users
* [RemoveUser](#removeuser) - Remove a user from a group

## Create

Organization owner/admin only; API keys and OAuth tokens need write:groups. A group is a named set of the organization's users. Its name is unique within the organization, ignoring capitals: a clash answers 409 with code group_name_taken.

### Example Usage

<!-- UsageSnippet language="go" operationID="createGroup" method="post" path="/api/v1/authentication/orgs/{orgId}/groups" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.Create(ctx, "<id>", operations.CreateGroupRequestBody{
        Name: "<value>",
    }, nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `body`                                                                                         | [operations.CreateGroupRequestBody](../../models/operations/creategrouprequestbody.md)         | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.CreateGroupResponse](../../models/operations/creategroupresponse.md), error**

### Errors

| Error Type                                | Status Code                               | Content Type                              |
| ----------------------------------------- | ----------------------------------------- | ----------------------------------------- |
| apierrors.CreateGroupBadRequestError      | 400                                       | application/json                          |
| apierrors.CreateGroupUnauthorizedError    | 401                                       | application/json                          |
| apierrors.CreateGroupForbiddenError       | 403                                       | application/json                          |
| apierrors.CreateGroupNotFoundError        | 404                                       | application/json                          |
| apierrors.CreateGroupConflictError        | 409                                       | application/json                          |
| apierrors.CreateGroupGoneError            | 410                                       | application/json                          |
| apierrors.CreateGroupTooManyRequestsError | 429                                       | application/json                          |
| apierrors.APIError                        | 4XX, 5XX                                  | \*/\*                                     |

## List

Any organization member; API keys and OAuth tokens need read:groups.

### Example Usage

<!-- UsageSnippet language="go" operationID="listGroups" method="get" path="/api/v1/authentication/orgs/{orgId}/groups" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.List(ctx, "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.ListGroupsResponse](../../models/operations/listgroupsresponse.md), error**

### Errors

| Error Type                               | Status Code                              | Content Type                             |
| ---------------------------------------- | ---------------------------------------- | ---------------------------------------- |
| apierrors.ListGroupsBadRequestError      | 400                                      | application/json                         |
| apierrors.ListGroupsUnauthorizedError    | 401                                      | application/json                         |
| apierrors.ListGroupsForbiddenError       | 403                                      | application/json                         |
| apierrors.ListGroupsNotFoundError        | 404                                      | application/json                         |
| apierrors.ListGroupsConflictError        | 409                                      | application/json                         |
| apierrors.ListGroupsGoneError            | 410                                      | application/json                         |
| apierrors.ListGroupsTooManyRequestsError | 429                                      | application/json                         |
| apierrors.APIError                       | 4XX, 5XX                                 | \*/\*                                    |

## Get

Any organization member; API keys and OAuth tokens need read:groups. `teams` lists the teams the group is attached to.

### Example Usage

<!-- UsageSnippet language="go" operationID="getGroup" method="get" path="/api/v1/authentication/orgs/{orgId}/groups/{groupId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.Get(ctx, "<id>", "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `groupID`                                                                                      | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.GetGroupResponse](../../models/operations/getgroupresponse.md), error**

### Errors

| Error Type                             | Status Code                            | Content Type                           |
| -------------------------------------- | -------------------------------------- | -------------------------------------- |
| apierrors.GetGroupBadRequestError      | 400                                    | application/json                       |
| apierrors.GetGroupUnauthorizedError    | 401                                    | application/json                       |
| apierrors.GetGroupForbiddenError       | 403                                    | application/json                       |
| apierrors.GetGroupNotFoundError        | 404                                    | application/json                       |
| apierrors.GetGroupConflictError        | 409                                    | application/json                       |
| apierrors.GetGroupGoneError            | 410                                    | application/json                       |
| apierrors.GetGroupTooManyRequestsError | 429                                    | application/json                       |
| apierrors.APIError                     | 4XX, 5XX                               | \*/\*                                  |

## Update

Organization owner/admin only; API keys and OAuth tokens need write:groups. A clash with another group's name answers 409 with code group_name_taken.

### Example Usage

<!-- UsageSnippet language="go" operationID="updateGroup" method="patch" path="/api/v1/authentication/orgs/{orgId}/groups/{groupId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.Update(ctx, operations.UpdateGroupRequest{
        OrgID: "<id>",
        GroupID: "<id>",
        Body: operations.UpdateGroupRequestBody{
            Name: "<value>",
        },
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                      | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `ctx`                                                                          | [context.Context](https://pkg.go.dev/context#Context)                          | :heavy_check_mark:                                                             | The context to use for the request.                                            |
| `request`                                                                      | [operations.UpdateGroupRequest](../../models/operations/updategrouprequest.md) | :heavy_check_mark:                                                             | The request object to use for the request.                                     |
| `opts`                                                                         | [][operations.Option](../../models/operations/option.md)                       | :heavy_minus_sign:                                                             | The options for this request.                                                  |

### Response

**[*operations.UpdateGroupResponse](../../models/operations/updategroupresponse.md), error**

### Errors

| Error Type                                | Status Code                               | Content Type                              |
| ----------------------------------------- | ----------------------------------------- | ----------------------------------------- |
| apierrors.UpdateGroupBadRequestError      | 400                                       | application/json                          |
| apierrors.UpdateGroupUnauthorizedError    | 401                                       | application/json                          |
| apierrors.UpdateGroupForbiddenError       | 403                                       | application/json                          |
| apierrors.UpdateGroupNotFoundError        | 404                                       | application/json                          |
| apierrors.UpdateGroupConflictError        | 409                                       | application/json                          |
| apierrors.UpdateGroupGoneError            | 410                                       | application/json                          |
| apierrors.UpdateGroupTooManyRequestsError | 429                                       | application/json                          |
| apierrors.APIError                        | 4XX, 5XX                                  | \*/\*                                     |

## Delete

Organization owner/admin only; API keys and OAuth tokens need write:groups. The group is removed permanently.

### Example Usage

<!-- UsageSnippet language="go" operationID="deleteGroup" method="delete" path="/api/v1/authentication/orgs/{orgId}/groups/{groupId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.Delete(ctx, "<id>", "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `groupID`                                                                                      | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.DeleteGroupResponse](../../models/operations/deletegroupresponse.md), error**

### Errors

| Error Type                                | Status Code                               | Content Type                              |
| ----------------------------------------- | ----------------------------------------- | ----------------------------------------- |
| apierrors.DeleteGroupBadRequestError      | 400                                       | application/json                          |
| apierrors.DeleteGroupUnauthorizedError    | 401                                       | application/json                          |
| apierrors.DeleteGroupForbiddenError       | 403                                       | application/json                          |
| apierrors.DeleteGroupNotFoundError        | 404                                       | application/json                          |
| apierrors.DeleteGroupConflictError        | 409                                       | application/json                          |
| apierrors.DeleteGroupGoneError            | 410                                       | application/json                          |
| apierrors.DeleteGroupTooManyRequestsError | 429                                       | application/json                          |
| apierrors.APIError                        | 4XX, 5XX                                  | \*/\*                                     |

## AddUser

Organization owner/admin only; API keys and OAuth tokens need write:groups. The user must be a human member of the group's organization: a service account answers 400 with code group_user_not_human, and a user who is not a member of the organization answers 404. Adding a user who is already in the group changes nothing and answers 200 with the existing membership.

### Example Usage

<!-- UsageSnippet language="go" operationID="addGroupUser" method="post" path="/api/v1/authentication/orgs/{orgId}/groups/{groupId}/users" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.AddUser(ctx, operations.AddGroupUserRequest{
        OrgID: "<id>",
        GroupID: "<id>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.TwoHundredApplicationJSONObject != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                        | Type                                                                             | Required                                                                         | Description                                                                      |
| -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- | -------------------------------------------------------------------------------- |
| `ctx`                                                                            | [context.Context](https://pkg.go.dev/context#Context)                            | :heavy_check_mark:                                                               | The context to use for the request.                                              |
| `request`                                                                        | [operations.AddGroupUserRequest](../../models/operations/addgroupuserrequest.md) | :heavy_check_mark:                                                               | The request object to use for the request.                                       |
| `opts`                                                                           | [][operations.Option](../../models/operations/option.md)                         | :heavy_minus_sign:                                                               | The options for this request.                                                    |

### Response

**[*operations.AddGroupUserResponse](../../models/operations/addgroupuserresponse.md), error**

### Errors

| Error Type                                 | Status Code                                | Content Type                               |
| ------------------------------------------ | ------------------------------------------ | ------------------------------------------ |
| apierrors.AddGroupUserBadRequestError      | 400                                        | application/json                           |
| apierrors.AddGroupUserUnauthorizedError    | 401                                        | application/json                           |
| apierrors.AddGroupUserForbiddenError       | 403                                        | application/json                           |
| apierrors.AddGroupUserNotFoundError        | 404                                        | application/json                           |
| apierrors.AddGroupUserConflictError        | 409                                        | application/json                           |
| apierrors.AddGroupUserGoneError            | 410                                        | application/json                           |
| apierrors.AddGroupUserTooManyRequestsError | 429                                        | application/json                           |
| apierrors.APIError                         | 4XX, 5XX                                   | \*/\*                                      |

## ListUsers

Any organization member; API keys and OAuth tokens need read:groups.

### Example Usage

<!-- UsageSnippet language="go" operationID="listGroupUsers" method="get" path="/api/v1/authentication/orgs/{orgId}/groups/{groupId}/users" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.ListUsers(ctx, "<id>", "<id>", nil, nil)
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                                      | Type                                                                                           | Required                                                                                       | Description                                                                                    |
| ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| `ctx`                                                                                          | [context.Context](https://pkg.go.dev/context#Context)                                          | :heavy_check_mark:                                                                             | The context to use for the request.                                                            |
| `orgID`                                                                                        | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `groupID`                                                                                      | `string`                                                                                       | :heavy_check_mark:                                                                             | N/A                                                                                            |
| `xOnBehalfOf`                                                                                  | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional external end-user identifier forwarded by the API gateway.                            |
| `xAppID`                                                                                       | `*string`                                                                                      | :heavy_minus_sign:                                                                             | Optional ID of your app, up to 255 characters. Usage cost is attributed to it in cost reports. |
| `opts`                                                                                         | [][operations.Option](../../models/operations/option.md)                                       | :heavy_minus_sign:                                                                             | The options for this request.                                                                  |

### Response

**[*operations.ListGroupUsersResponse](../../models/operations/listgroupusersresponse.md), error**

### Errors

| Error Type                                   | Status Code                                  | Content Type                                 |
| -------------------------------------------- | -------------------------------------------- | -------------------------------------------- |
| apierrors.ListGroupUsersBadRequestError      | 400                                          | application/json                             |
| apierrors.ListGroupUsersUnauthorizedError    | 401                                          | application/json                             |
| apierrors.ListGroupUsersForbiddenError       | 403                                          | application/json                             |
| apierrors.ListGroupUsersNotFoundError        | 404                                          | application/json                             |
| apierrors.ListGroupUsersConflictError        | 409                                          | application/json                             |
| apierrors.ListGroupUsersGoneError            | 410                                          | application/json                             |
| apierrors.ListGroupUsersTooManyRequestsError | 429                                          | application/json                             |
| apierrors.APIError                           | 4XX, 5XX                                     | \*/\*                                        |

## RemoveUser

Organization owner/admin only; API keys and OAuth tokens need write:groups. The returned id is the user's.

### Example Usage

<!-- UsageSnippet language="go" operationID="removeGroupUser" method="delete" path="/api/v1/authentication/orgs/{orgId}/groups/{groupId}/users/{userId}" -->
```go
package main

import(
	"context"
	mka1 "github.com/MeetKai/mka1-sdks/go"
	"github.com/MeetKai/mka1-sdks/go/models/operations"
	"log"
)

func main() {
    ctx := context.Background()

    s := mka1.New(
        mka1.WithSecurity("<YOUR_BEARER_TOKEN_HERE>"),
    )

    res, err := s.Auth.Groups.RemoveUser(ctx, operations.RemoveGroupUserRequest{
        OrgID: "<id>",
        GroupID: "<id>",
        UserID: "<id>",
    })
    if err != nil {
        log.Fatal(err)
    }
    if res.Object != nil {
        // handle response
    }
}
```

### Parameters

| Parameter                                                                              | Type                                                                                   | Required                                                                               | Description                                                                            |
| -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| `ctx`                                                                                  | [context.Context](https://pkg.go.dev/context#Context)                                  | :heavy_check_mark:                                                                     | The context to use for the request.                                                    |
| `request`                                                                              | [operations.RemoveGroupUserRequest](../../models/operations/removegroupuserrequest.md) | :heavy_check_mark:                                                                     | The request object to use for the request.                                             |
| `opts`                                                                                 | [][operations.Option](../../models/operations/option.md)                               | :heavy_minus_sign:                                                                     | The options for this request.                                                          |

### Response

**[*operations.RemoveGroupUserResponse](../../models/operations/removegroupuserresponse.md), error**

### Errors

| Error Type                                    | Status Code                                   | Content Type                                  |
| --------------------------------------------- | --------------------------------------------- | --------------------------------------------- |
| apierrors.RemoveGroupUserBadRequestError      | 400                                           | application/json                              |
| apierrors.RemoveGroupUserUnauthorizedError    | 401                                           | application/json                              |
| apierrors.RemoveGroupUserForbiddenError       | 403                                           | application/json                              |
| apierrors.RemoveGroupUserNotFoundError        | 404                                           | application/json                              |
| apierrors.RemoveGroupUserConflictError        | 409                                           | application/json                              |
| apierrors.RemoveGroupUserGoneError            | 410                                           | application/json                              |
| apierrors.RemoveGroupUserTooManyRequestsError | 429                                           | application/json                              |
| apierrors.APIError                            | 4XX, 5XX                                      | \*/\*                                         |