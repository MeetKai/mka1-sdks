# MKA1 Python SDK

Official Python SDK for the MKA1 API.

Use `meetkai-mka1` to call MKA1 from Python, with both synchronous and asynchronous clients. The SDK includes typed clients for responses, agents, files, vector stores, evals, usage, model registry operations, guardrails, sandbox APIs, and more.

Full product and API documentation lives at [docs.mka1.com](https://docs.mka1.com).

<!-- Start Summary [summary] -->
## Summary

MKA1 API: The MKA1 API is a RESTful API that provides access to the MKA1 platform. Learn how to get started with the API and the TypeScript SDK [here](https://mka1.apidocumentation.com/guides/getting-started).
<!-- End Summary [summary] -->

<!-- Start Table of Contents [toc] -->
## Table of Contents
<!-- $toc-max-depth=2 -->
* [MKA1 Python SDK](#mka1-python-sdk)
  * [SDK Installation](#sdk-installation)
  * [IDE Support](#ide-support)
  * [SDK Example Usage](#sdk-example-usage)
  * [Authentication](#authentication)
  * [Available Resources and Operations](#available-resources-and-operations)
  * [Server-sent event streaming](#server-sent-event-streaming)
  * [File uploads](#file-uploads)
  * [Retries](#retries)
  * [Error Handling](#error-handling)
  * [Server Selection](#server-selection)
  * [Custom HTTP Client](#custom-http-client)
  * [Resource Management](#resource-management)
  * [Debugging](#debugging)
* [Development](#development)
  * [Maturity](#maturity)
  * [Contributions](#contributions)

<!-- End Table of Contents [toc] -->

<!-- Start SDK Installation [installation] -->
## SDK Installation

> [!TIP]
> To finish publishing your SDK to PyPI you must [run your first generation action](https://www.speakeasy.com/docs/github-setup#step-by-step-guide).


> [!NOTE]
> **Python version upgrade policy**
>
> Once a Python version reaches its [official end of life date](https://devguide.python.org/versions/), a 3-month grace period is provided for users to upgrade. Following this grace period, the minimum python version supported in the SDK will be updated.

The SDK can be installed with *uv*, *pip*, or *poetry* package managers.

### uv

*uv* is a fast Python package installer and resolver, designed as a drop-in replacement for pip and pip-tools. It's recommended for its speed and modern Python tooling capabilities.

```bash
uv add git+https://github.com/MeetKai/mka1-sdks.git#subdirectory=python
```

### PIP

*PIP* is the default package installer for Python, enabling easy installation and management of packages from PyPI via the command line.

```bash
pip install git+https://github.com/MeetKai/mka1-sdks.git#subdirectory=python
```

### Poetry

*Poetry* is a modern tool that simplifies dependency management and package publishing by using a single `pyproject.toml` file to handle project metadata and dependencies.

```bash
poetry add git+https://github.com/MeetKai/mka1-sdks.git#subdirectory=python
```

### Shell and script usage with `uv`

You can use this SDK in a Python shell with [uv](https://docs.astral.sh/uv/) and the `uvx` command that comes with it like so:

```shell
uvx --from meetkai-mka1 python
```

It's also possible to write a standalone Python script without needing to set up a whole project like so:

```python
#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.10"
# dependencies = [
#     "meetkai-mka1",
# ]
# ///

from meetkai_mka1 import SDK

sdk = SDK(
  # SDK arguments
)

# Rest of script here...
```

Once that is saved to a file, you can run it with `uv run script.py` where
`script.py` can be replaced with the actual file name.
<!-- End SDK Installation [installation] -->

<!-- Start IDE Support [idesupport] -->
## IDE Support

### PyCharm

Generally, the SDK will work well with most IDEs out of the box. However, when using PyCharm, you can enjoy much better integration with Pydantic by installing an additional plugin.

- [PyCharm Pydantic Plugin](https://docs.pydantic.dev/latest/integrations/pycharm/)
<!-- End IDE Support [idesupport] -->

<!-- Start SDK Example Usage [usage] -->
## SDK Example Usage

### Example

```python
# Synchronous Example
from meetkai_mka1 import SDK


with SDK(
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.audit.get_request_trace(request_id="3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")

    # Handle response
    print(res)
```

</br>

The same SDK client can also be used to make asynchronous requests by importing asyncio.

```python
# Asynchronous Example
import asyncio
from meetkai_mka1 import SDK

async def main():

    async with SDK(
        bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
    ) as sdk:

        res = await sdk.llm.audit.get_request_trace_async(request_id="3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")

        # Handle response
        print(res)

asyncio.run(main())
```
<!-- End SDK Example Usage [usage] -->

<!-- Start Authentication [security] -->
## Authentication

### Per-Client Security Schemes

This SDK supports the following security scheme globally:

| Name          | Type | Scheme      |
| ------------- | ---- | ----------- |
| `bearer_auth` | http | HTTP Bearer |

To authenticate with the API the `bearer_auth` parameter must be set when initializing the SDK client instance. For example:
```python
from meetkai_mka1 import SDK


with SDK(
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.audit.get_request_trace(request_id="3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")

    # Handle response
    print(res)

```

### Per-Operation Security Schemes

Some operations in this SDK require the security scheme to be specified at the request level. For example:
```python
from meetkai_mka1 import SDK, models


with SDK() as sdk:

    res = sdk.auth.orgs.add_member(security=models.AddOrgMemberSecurity(

    ), org_id="<id>", email="Juwan_Gleichner@gmail.com", role="member")

    # Handle response
    print(res)

```
<!-- End Authentication [security] -->

## Available Resources and Operations

The per-operation reference, with request and response shapes and examples for every SDK, is at [docs.mka1.com/api-reference](https://docs.mka1.com/api-reference).

<!-- No Available Resources and Operations [operations] -->

<!-- Start Server-sent event streaming [eventstream] -->
## Server-sent event streaming

[Server-sent events][mdn-sse] are used to stream content from certain
operations. These operations will expose the stream as [Generator][generator] that
can be consumed using a simple `for` loop. The loop will
terminate when the server no longer has any events to send and closes the
underlying connection.  

The stream is also a [Context Manager][context-manager] and can be used with the `with` statement and will close the
underlying connection when the context is exited.

```python
from meetkai_mka1 import SDK


with SDK(
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.responses.create(model="meetkai:functionary-urdu-mini-pak", input="What is the capital of France?", stream=False, store=True, background=False, parallel_tool_calls=True, max_tool_calls=64, truncation="auto", service_tier="auto")

    with res as event_stream:
        for event in event_stream:
            # handle event
            print(event, flush=True)

```

[mdn-sse]: https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events
[generator]: https://book.pythontips.com/en/latest/generators.html
[context-manager]: https://book.pythontips.com/en/latest/context_managers.html
<!-- End Server-sent event streaming [eventstream] -->

<!-- Start File uploads [file-upload] -->
## File uploads

Certain SDK methods accept file objects as part of a request body or multi-part request. It is possible and typically recommended to upload files as a stream rather than reading the entire contents into memory. This avoids excessive memory consumption and potentially crashing with out-of-memory errors when working with very large files. The following example demonstrates how to attach a file stream to a request.

> [!TIP]
>
> For endpoints that handle file uploads bytes arrays can also be used. However, using streams is recommended for large files.
>

```python
from meetkai_mka1 import SDK


with SDK(
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.audio.transcribe(file={
        "file_name": "example.file",
        "content": open("example.file", "rb"),
    }, model="auto", language="en", response_format="json")

    # Handle response
    print(res)

```
<!-- End File uploads [file-upload] -->

<!-- Start Retries [retries] -->
## Retries

Some of the endpoints in this SDK support retries. If you use the SDK without any configuration, it will fall back to the default retry strategy provided by the API. However, the default retry strategy can be overridden on a per-operation basis, or across the entire SDK.

To change the default retry strategy for a single API call, simply provide a `RetryConfig` object to the call:
```python
from meetkai_mka1 import SDK
from meetkai_mka1.utils import BackoffStrategy, RetryConfig


with SDK(
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.audit.get_request_trace(request_id="3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12",
        RetryConfig("backoff", BackoffStrategy(1, 50, 1.1, 100), False))

    # Handle response
    print(res)

```

If you'd like to override the default retry strategy for all operations that support retries, you can use the `retry_config` optional parameter when initializing the SDK:
```python
from meetkai_mka1 import SDK
from meetkai_mka1.utils import BackoffStrategy, RetryConfig


with SDK(
    retry_config=RetryConfig("backoff", BackoffStrategy(1, 50, 1.1, 100), False),
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.audit.get_request_trace(request_id="3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")

    # Handle response
    print(res)

```
<!-- End Retries [retries] -->

<!-- Start Error Handling [errors] -->
## Error Handling

[`SDKError`](./src/meetkai_mka1/errors/sdkerror.py) is the base class for all HTTP error responses. It has the following properties:

| Property           | Type             | Description                                                                             |
| ------------------ | ---------------- | --------------------------------------------------------------------------------------- |
| `err.message`      | `str`            | Error message                                                                           |
| `err.status_code`  | `int`            | HTTP response status code eg `404`                                                      |
| `err.headers`      | `httpx.Headers`  | HTTP response headers                                                                   |
| `err.body`         | `str`            | HTTP body. Can be empty string if no body is returned.                                  |
| `err.raw_response` | `httpx.Response` | Raw HTTP response                                                                       |
| `err.data`         |                  | Optional. Some errors may contain structured data. [See Error Classes](#error-classes). |

### Example
```python
from meetkai_mka1 import SDK, errors


with SDK(
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:
    res = None
    try:

        res = sdk.llm.files.content(file_id="file-abc123")

        # Handle response
        print(res)


    except errors.SDKError as e:
        # The base class for HTTP error responses
        print(e.message)
        print(e.status_code)
        print(e.body)
        print(e.headers)
        print(e.raw_response)

        # Depending on the method different errors may be thrown
        if isinstance(e, errors.GetFileContentBadRequestError):
            print(e.data.error)  # Optional[models.BadRequestError]
```

### Error Classes
**Primary error:**
* [`SDKError`](./src/meetkai_mka1/errors/sdkerror.py): The base class for HTTP error responses.

<details><summary>Less common errors (887)</summary>

<br />

**Network errors:**
* [`httpx.RequestError`](https://www.python-httpx.org/exceptions/#httpx.RequestError): Base class for request errors.
    * [`httpx.ConnectError`](https://www.python-httpx.org/exceptions/#httpx.ConnectError): HTTP client was unable to make a request to a server.
    * [`httpx.TimeoutException`](https://www.python-httpx.org/exceptions/#httpx.TimeoutException): HTTP request timed out.


**Inherit from [`SDKError`](./src/meetkai_mka1/errors/sdkerror.py)**:
* [`ErrorEnvelope`](./src/meetkai_mka1/errors/errorenvelope.py): Applicable to 61 of 764 methods.*
* [`HTTPValidationError`](./src/meetkai_mka1/errors/httpvalidationerror.py): Validation Error. Status code `422`. Applicable to 53 of 764 methods.*
* [`FeatureFlagError`](./src/meetkai_mka1/errors/featureflagerror.py): The request is malformed or fails validation. Applicable to 22 of 764 methods.*
* [`AuditAPIError`](./src/meetkai_mka1/errors/auditapierror.py): Applicable to 19 of 764 methods.*
* [`AnalyticsError`](./src/meetkai_mka1/errors/analyticserror.py): Request failed. Applicable to 12 of 764 methods.*
* [`GdprProblemError`](./src/meetkai_mka1/errors/gdprproblemerror.py): The organization's ID cannot be exported, or scope is not cluster or was passed with orgId. Applicable to 9 of 764 methods.*
* [`SupportAPIError`](./src/meetkai_mka1/errors/supportapierror.py): Applicable to 8 of 764 methods.*
* [`RepoError`](./src/meetkai_mka1/errors/repoerror.py): The uniform error envelope. `error` is a stable machine-readable code and `correlation_id` identifies the request in logs. A single valid `X-Correlation-ID` is preserved. The service generates an ID when the header is missing or invalid. Applicable to 7 of 764 methods.*
* [`ExchangeSessionTokenBadRequestError`](./src/meetkai_mka1/errors/exchangesessiontokenbadrequesterror.py): Invalid request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetFileContentBadRequestError`](./src/meetkai_mka1/errors/getfilecontentbadrequesterror.py): Invalid request - File ID is required. Status code `400`. Applicable to 1 of 764 methods.*
* [`AddOrgMemberBadRequestError`](./src/meetkai_mka1/errors/addorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrgMembersBadRequestError`](./src/meetkai_mka1/errors/listorgmembersbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrganizationInvitationHistoryBadRequestError`](./src/meetkai_mka1/errors/listorganizationinvitationhistorybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`InviteOrgMemberBadRequestError`](./src/meetkai_mka1/errors/inviteorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgMemberBadRequestError`](./src/meetkai_mka1/errors/updateorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RemoveOrgMemberBadRequestError`](./src/meetkai_mka1/errors/removeorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrgRolesBadRequestError`](./src/meetkai_mka1/errors/listorgrolesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateOrgRoleBadRequestError`](./src/meetkai_mka1/errors/createorgrolebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsBadRequestError`](./src/meetkai_mka1/errors/listorgroleversionsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionBadRequestError`](./src/meetkai_mka1/errors/restoreorgroleversionbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsBadRequestError`](./src/meetkai_mka1/errors/listorginboundrulesversionsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionBadRequestError`](./src/meetkai_mka1/errors/restoreorginboundrulesversionbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRoleBadRequestError`](./src/meetkai_mka1/errors/updateorgrolebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteOrgRoleBadRequestError`](./src/meetkai_mka1/errors/deleteorgrolebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`SetOrgMemberRolesBadRequestError`](./src/meetkai_mka1/errors/setorgmemberrolesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgMeBadRequestError`](./src/meetkai_mka1/errors/getorgmebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListSsoProvidersBadRequestError`](./src/meetkai_mka1/errors/listssoprovidersbadrequesterror.py): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetSsoProviderBadRequestError`](./src/meetkai_mka1/errors/getssoproviderbadrequesterror.py): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 764 methods.*
* [`RegisterSsoProviderBadRequestError`](./src/meetkai_mka1/errors/registerssoproviderbadrequesterror.py): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateSsoProviderCredentialsBadRequestError`](./src/meetkai_mka1/errors/updatessoprovidercredentialsbadrequesterror.py): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteSsoProviderBadRequestError`](./src/meetkai_mka1/errors/deletessoproviderbadrequesterror.py): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 764 methods.*
* [`RequestSsoDomainVerificationBadRequestError`](./src/meetkai_mka1/errors/requestssodomainverificationbadrequesterror.py): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 764 methods.*
* [`VerifySsoDomainBadRequestError`](./src/meetkai_mka1/errors/verifyssodomainbadrequesterror.py): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetSsoPolicyBadRequestError`](./src/meetkai_mka1/errors/getssopolicybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateSsoPolicyBadRequestError`](./src/meetkai_mka1/errors/updatessopolicybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDBadRequestError`](./src/meetkai_mka1/errors/getorgbyidbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationBadRequestError`](./src/meetkai_mka1/errors/updateorganizationbadrequesterror.py): Invalid JSON or metadata patch. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgQuotaBadRequestError`](./src/meetkai_mka1/errors/getorgquotabadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgQuotaBadRequestError`](./src/meetkai_mka1/errors/updateorgquotabadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgRateLimitBadRequestError`](./src/meetkai_mka1/errors/getorgratelimitbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRateLimitBadRequestError`](./src/meetkai_mka1/errors/updateorgratelimitbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgInboundRulesBadRequestError`](./src/meetkai_mka1/errors/getorginboundrulesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgInboundRulesBadRequestError`](./src/meetkai_mka1/errors/updateorginboundrulesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgEndUserIdentityBadRequestError`](./src/meetkai_mka1/errors/getorgenduseridentitybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgEndUserIdentityBadRequestError`](./src/meetkai_mka1/errors/updateorgenduseridentitybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgServicedByBadRequestError`](./src/meetkai_mka1/errors/getorgservicedbybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgServicedByBadRequestError`](./src/meetkai_mka1/errors/updateorgservicedbybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgScimBadRequestError`](./src/meetkai_mka1/errors/getorgscimbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimBadRequestError`](./src/meetkai_mka1/errors/connectorgscimbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsBadRequestError`](./src/meetkai_mka1/errors/updateorgscimmappingsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimBadRequestError`](./src/meetkai_mka1/errors/disconnectorgscimbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenBadRequestError`](./src/meetkai_mka1/errors/createorgscimtokenbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenBadRequestError`](./src/meetkai_mka1/errors/revokeorgscimtokenbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetNetworkPolicyAccessBadRequestError`](./src/meetkai_mka1/errors/getnetworkpolicyaccessbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateTeamBadRequestError`](./src/meetkai_mka1/errors/createteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListTeamsBadRequestError`](./src/meetkai_mka1/errors/listteamsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetTeamBadRequestError`](./src/meetkai_mka1/errors/getteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateTeamBadRequestError`](./src/meetkai_mka1/errors/updateteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteTeamBadRequestError`](./src/meetkai_mka1/errors/deleteteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`AddTeamMemberBadRequestError`](./src/meetkai_mka1/errors/addteammemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListTeamMembersBadRequestError`](./src/meetkai_mka1/errors/listteammembersbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateTeamMemberBadRequestError`](./src/meetkai_mka1/errors/updateteammemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RemoveTeamMemberBadRequestError`](./src/meetkai_mka1/errors/removeteammemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`AttachTeamGroupBadRequestError`](./src/meetkai_mka1/errors/attachteamgroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListTeamGroupsBadRequestError`](./src/meetkai_mka1/errors/listteamgroupsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DetachTeamGroupBadRequestError`](./src/meetkai_mka1/errors/detachteamgroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateScopedAPIKeyBadRequestError`](./src/meetkai_mka1/errors/createscopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListScopedAPIKeysBadRequestError`](./src/meetkai_mka1/errors/listscopedapikeysbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateScopedAPIKeyBadRequestError`](./src/meetkai_mka1/errors/updatescopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 764 methods.*
* [`RegenerateScopedAPIKeyBadRequestError`](./src/meetkai_mka1/errors/regeneratescopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteScopedAPIKeyBadRequestError`](./src/meetkai_mka1/errors/deletescopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 764 methods.*
* [`ExchangeAPIKeyTokenBadRequestError`](./src/meetkai_mka1/errors/exchangeapikeytokenbadrequesterror.py): Invalid JSON or request fields. Each detail identifies the invalid field. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetJwtFromKeyBadRequestError`](./src/meetkai_mka1/errors/getjwtfromkeybadrequesterror.py): Invalid JSON or request fields. Each detail identifies the invalid field. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateGroupBadRequestError`](./src/meetkai_mka1/errors/creategroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListGroupsBadRequestError`](./src/meetkai_mka1/errors/listgroupsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetGroupBadRequestError`](./src/meetkai_mka1/errors/getgroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateGroupBadRequestError`](./src/meetkai_mka1/errors/updategroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteGroupBadRequestError`](./src/meetkai_mka1/errors/deletegroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`AddGroupUserBadRequestError`](./src/meetkai_mka1/errors/addgroupuserbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListGroupUsersBadRequestError`](./src/meetkai_mka1/errors/listgroupusersbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RemoveGroupUserBadRequestError`](./src/meetkai_mka1/errors/removegroupuserbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateServiceAccountBadRequestError`](./src/meetkai_mka1/errors/createserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountsBadRequestError`](./src/meetkai_mka1/errors/listserviceaccountsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountBadRequestError`](./src/meetkai_mka1/errors/updateserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetServiceAccountBadRequestError`](./src/meetkai_mka1/errors/getserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountBadRequestError`](./src/meetkai_mka1/errors/deleteserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountAPIKeysBadRequestError`](./src/meetkai_mka1/errors/listserviceaccountapikeysbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountAPIKeyBadRequestError`](./src/meetkai_mka1/errors/updateserviceaccountapikeybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountAPIKeyBadRequestError`](./src/meetkai_mka1/errors/deleteserviceaccountapikeybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RegenerateServiceAccountAPIKeyBadRequestError`](./src/meetkai_mka1/errors/regenerateserviceaccountapikeybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrgAppsBadRequestError`](./src/meetkai_mka1/errors/listorgappsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RegisterOrgAppBadRequestError`](./src/meetkai_mka1/errors/registerorgappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOrgAppBadRequestError`](./src/meetkai_mka1/errors/getorgappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateOrgAppBadRequestError`](./src/meetkai_mka1/errors/updateorgappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteOrgAppBadRequestError`](./src/meetkai_mka1/errors/deleteorgappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`SubmitOrgAppBadRequestError`](./src/meetkai_mka1/errors/submitorgappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RotateOrgAppSecretBadRequestError`](./src/meetkai_mka1/errors/rotateorgappsecretbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrgAppCatalogBadRequestError`](./src/meetkai_mka1/errors/listorgappcatalogbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOrgAppSubscriptionsBadRequestError`](./src/meetkai_mka1/errors/listorgappsubscriptionsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`AddOrgAppBadRequestError`](./src/meetkai_mka1/errors/addorgappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RemoveOrgAppBadRequestError`](./src/meetkai_mka1/errors/removeorgappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateClusterInviteBadRequestError`](./src/meetkai_mka1/errors/createclusterinvitebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListClusterInvitesBadRequestError`](./src/meetkai_mka1/errors/listclusterinvitesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateClusterInviteBadRequestError`](./src/meetkai_mka1/errors/updateclusterinvitebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RevokeClusterInviteBadRequestError`](./src/meetkai_mka1/errors/revokeclusterinvitebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgDefaultsBadRequestError`](./src/meetkai_mka1/errors/getclusterorgdefaultsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UpdateClusterOrgDefaultsBadRequestError`](./src/meetkai_mka1/errors/updateclusterorgdefaultsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgBadRequestError`](./src/meetkai_mka1/errors/createclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListClusterOrgsBadRequestError`](./src/meetkai_mka1/errors/listclusterorgsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgBadRequestError`](./src/meetkai_mka1/errors/getclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteClusterOrgBadRequestError`](./src/meetkai_mka1/errors/deleteclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`AddClusterOrgMemberBadRequestError`](./src/meetkai_mka1/errors/addclusterorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`InviteClusterOrgMembersBadRequestError`](./src/meetkai_mka1/errors/inviteclusterorgmembersbadrequesterror.py): Invalid body or batch size. Status code `400`. Applicable to 1 of 764 methods.*
* [`SuspendClusterOrgBadRequestError`](./src/meetkai_mka1/errors/suspendclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterOrgBadRequestError`](./src/meetkai_mka1/errors/unsuspendclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RequestOwnerKeyRecoveryBadRequestError`](./src/meetkai_mka1/errors/requestownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListOwnerKeyRecoveriesBadRequestError`](./src/meetkai_mka1/errors/listownerkeyrecoveriesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetOwnerKeyRecoveryBadRequestError`](./src/meetkai_mka1/errors/getownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ApproveOwnerKeyRecoveryBadRequestError`](./src/meetkai_mka1/errors/approveownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RejectOwnerKeyRecoveryBadRequestError`](./src/meetkai_mka1/errors/rejectownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ListClusterAppsBadRequestError`](./src/meetkai_mka1/errors/listclusterappsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetClusterAppBadRequestError`](./src/meetkai_mka1/errors/getclusterappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`ApproveClusterAppBadRequestError`](./src/meetkai_mka1/errors/approveclusterappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`RejectClusterAppBadRequestError`](./src/meetkai_mka1/errors/rejectclusterappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`SuspendClusterAppBadRequestError`](./src/meetkai_mka1/errors/suspendclusterappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterAppBadRequestError`](./src/meetkai_mka1/errors/unsuspendclusterappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`DeleteClusterAppBadRequestError`](./src/meetkai_mka1/errors/deleteclusterappbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetClusterInviteInfoBadRequestError`](./src/meetkai_mka1/errors/getclusterinviteinfobadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteBadRequestError`](./src/meetkai_mka1/errors/acceptclusterinvitebadrequesterror.py): Bad request. `code: "reserved_org_slug"` distinguishes a slug that nobody may hold from the 409 returned when another org already holds it. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetMemberModelAccessBadRequestError`](./src/meetkai_mka1/errors/getmembermodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 764 methods.*
* [`SetMemberModelAccessBadRequestError`](./src/meetkai_mka1/errors/setmembermodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetTeamModelAccessBadRequestError`](./src/meetkai_mka1/errors/getteammodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 764 methods.*
* [`SetTeamModelAccessBadRequestError`](./src/meetkai_mka1/errors/setteammodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 764 methods.*
* [`GetPendingInvitationUnauthorizedError`](./src/meetkai_mka1/errors/getpendinginvitationunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ExchangeSessionTokenUnauthorizedError`](./src/meetkai_mka1/errors/exchangesessiontokenunauthorizederror.py): Missing, invalid, revoked or expiring session. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetFileContentUnauthorizedError`](./src/meetkai_mka1/errors/getfilecontentunauthorizederror.py): Unauthorized - Invalid or missing authentication. Status code `401`. Applicable to 1 of 764 methods.*
* [`AddOrgMemberUnauthorizedError`](./src/meetkai_mka1/errors/addorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrgMembersUnauthorizedError`](./src/meetkai_mka1/errors/listorgmembersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrganizationInvitationHistoryUnauthorizedError`](./src/meetkai_mka1/errors/listorganizationinvitationhistoryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`InviteOrgMemberUnauthorizedError`](./src/meetkai_mka1/errors/inviteorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgMemberUnauthorizedError`](./src/meetkai_mka1/errors/updateorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RemoveOrgMemberUnauthorizedError`](./src/meetkai_mka1/errors/removeorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrgRolesUnauthorizedError`](./src/meetkai_mka1/errors/listorgrolesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateOrgRoleUnauthorizedError`](./src/meetkai_mka1/errors/createorgroleunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsUnauthorizedError`](./src/meetkai_mka1/errors/listorgroleversionsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionUnauthorizedError`](./src/meetkai_mka1/errors/restoreorgroleversionunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsUnauthorizedError`](./src/meetkai_mka1/errors/listorginboundrulesversionsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionUnauthorizedError`](./src/meetkai_mka1/errors/restoreorginboundrulesversionunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRoleUnauthorizedError`](./src/meetkai_mka1/errors/updateorgroleunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteOrgRoleUnauthorizedError`](./src/meetkai_mka1/errors/deleteorgroleunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`SetOrgMemberRolesUnauthorizedError`](./src/meetkai_mka1/errors/setorgmemberrolesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgMeUnauthorizedError`](./src/meetkai_mka1/errors/getorgmeunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListSsoProvidersUnauthorizedError`](./src/meetkai_mka1/errors/listssoprovidersunauthorizederror.py): No live browser session. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetSsoProviderUnauthorizedError`](./src/meetkai_mka1/errors/getssoproviderunauthorizederror.py): No live browser session. Status code `401`. Applicable to 1 of 764 methods.*
* [`RegisterSsoProviderUnauthorizedError`](./src/meetkai_mka1/errors/registerssoproviderunauthorizederror.py): No live browser session. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateSsoProviderCredentialsUnauthorizedError`](./src/meetkai_mka1/errors/updatessoprovidercredentialsunauthorizederror.py): No live browser session. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteSsoProviderUnauthorizedError`](./src/meetkai_mka1/errors/deletessoproviderunauthorizederror.py): No live browser session. Status code `401`. Applicable to 1 of 764 methods.*
* [`RequestSsoDomainVerificationUnauthorizedError`](./src/meetkai_mka1/errors/requestssodomainverificationunauthorizederror.py): No live browser session. Status code `401`. Applicable to 1 of 764 methods.*
* [`VerifySsoDomainUnauthorizedError`](./src/meetkai_mka1/errors/verifyssodomainunauthorizederror.py): No live browser session. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetSsoPolicyUnauthorizedError`](./src/meetkai_mka1/errors/getssopolicyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateSsoPolicyUnauthorizedError`](./src/meetkai_mka1/errors/updatessopolicyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDUnauthorizedError`](./src/meetkai_mka1/errors/getorgbyidunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationUnauthorizedError`](./src/meetkai_mka1/errors/updateorganizationunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgQuotaUnauthorizedError`](./src/meetkai_mka1/errors/getorgquotaunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgQuotaUnauthorizedError`](./src/meetkai_mka1/errors/updateorgquotaunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgRateLimitUnauthorizedError`](./src/meetkai_mka1/errors/getorgratelimitunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRateLimitUnauthorizedError`](./src/meetkai_mka1/errors/updateorgratelimitunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgInboundRulesUnauthorizedError`](./src/meetkai_mka1/errors/getorginboundrulesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgInboundRulesUnauthorizedError`](./src/meetkai_mka1/errors/updateorginboundrulesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgEndUserIdentityUnauthorizedError`](./src/meetkai_mka1/errors/getorgenduseridentityunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgEndUserIdentityUnauthorizedError`](./src/meetkai_mka1/errors/updateorgenduseridentityunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgServicedByUnauthorizedError`](./src/meetkai_mka1/errors/getorgservicedbyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgServicedByUnauthorizedError`](./src/meetkai_mka1/errors/updateorgservicedbyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgScimUnauthorizedError`](./src/meetkai_mka1/errors/getorgscimunauthorizederror.py): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimUnauthorizedError`](./src/meetkai_mka1/errors/connectorgscimunauthorizederror.py): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsUnauthorizedError`](./src/meetkai_mka1/errors/updateorgscimmappingsunauthorizederror.py): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimUnauthorizedError`](./src/meetkai_mka1/errors/disconnectorgscimunauthorizederror.py): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenUnauthorizedError`](./src/meetkai_mka1/errors/createorgscimtokenunauthorizederror.py): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenUnauthorizedError`](./src/meetkai_mka1/errors/revokeorgscimtokenunauthorizederror.py): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetNetworkPolicyAccessUnauthorizedError`](./src/meetkai_mka1/errors/getnetworkpolicyaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateTeamUnauthorizedError`](./src/meetkai_mka1/errors/createteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListTeamsUnauthorizedError`](./src/meetkai_mka1/errors/listteamsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetTeamUnauthorizedError`](./src/meetkai_mka1/errors/getteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateTeamUnauthorizedError`](./src/meetkai_mka1/errors/updateteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteTeamUnauthorizedError`](./src/meetkai_mka1/errors/deleteteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`AddTeamMemberUnauthorizedError`](./src/meetkai_mka1/errors/addteammemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListTeamMembersUnauthorizedError`](./src/meetkai_mka1/errors/listteammembersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateTeamMemberUnauthorizedError`](./src/meetkai_mka1/errors/updateteammemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RemoveTeamMemberUnauthorizedError`](./src/meetkai_mka1/errors/removeteammemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`AttachTeamGroupUnauthorizedError`](./src/meetkai_mka1/errors/attachteamgroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListTeamGroupsUnauthorizedError`](./src/meetkai_mka1/errors/listteamgroupsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DetachTeamGroupUnauthorizedError`](./src/meetkai_mka1/errors/detachteamgroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateScopedAPIKeyUnauthorizedError`](./src/meetkai_mka1/errors/createscopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListScopedAPIKeysUnauthorizedError`](./src/meetkai_mka1/errors/listscopedapikeysunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateScopedAPIKeyUnauthorizedError`](./src/meetkai_mka1/errors/updatescopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RegenerateScopedAPIKeyUnauthorizedError`](./src/meetkai_mka1/errors/regeneratescopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteScopedAPIKeyUnauthorizedError`](./src/meetkai_mka1/errors/deletescopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ExchangeAPIKeyTokenUnauthorizedError`](./src/meetkai_mka1/errors/exchangeapikeytokenunauthorizederror.py): Missing or invalid API key, or requested permissions exceed the key scopes. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetJwtFromKeyUnauthorizedError`](./src/meetkai_mka1/errors/getjwtfromkeyunauthorizederror.py): Missing or invalid API key, or requested permissions exceed the key scopes. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateGroupUnauthorizedError`](./src/meetkai_mka1/errors/creategroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListGroupsUnauthorizedError`](./src/meetkai_mka1/errors/listgroupsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetGroupUnauthorizedError`](./src/meetkai_mka1/errors/getgroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateGroupUnauthorizedError`](./src/meetkai_mka1/errors/updategroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteGroupUnauthorizedError`](./src/meetkai_mka1/errors/deletegroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`AddGroupUserUnauthorizedError`](./src/meetkai_mka1/errors/addgroupuserunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListGroupUsersUnauthorizedError`](./src/meetkai_mka1/errors/listgroupusersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RemoveGroupUserUnauthorizedError`](./src/meetkai_mka1/errors/removegroupuserunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateServiceAccountUnauthorizedError`](./src/meetkai_mka1/errors/createserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountsUnauthorizedError`](./src/meetkai_mka1/errors/listserviceaccountsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountUnauthorizedError`](./src/meetkai_mka1/errors/updateserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetServiceAccountUnauthorizedError`](./src/meetkai_mka1/errors/getserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountUnauthorizedError`](./src/meetkai_mka1/errors/deleteserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountAPIKeysUnauthorizedError`](./src/meetkai_mka1/errors/listserviceaccountapikeysunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountAPIKeyUnauthorizedError`](./src/meetkai_mka1/errors/updateserviceaccountapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountAPIKeyUnauthorizedError`](./src/meetkai_mka1/errors/deleteserviceaccountapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RegenerateServiceAccountAPIKeyUnauthorizedError`](./src/meetkai_mka1/errors/regenerateserviceaccountapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrgAppsUnauthorizedError`](./src/meetkai_mka1/errors/listorgappsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RegisterOrgAppUnauthorizedError`](./src/meetkai_mka1/errors/registerorgappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOrgAppUnauthorizedError`](./src/meetkai_mka1/errors/getorgappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateOrgAppUnauthorizedError`](./src/meetkai_mka1/errors/updateorgappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteOrgAppUnauthorizedError`](./src/meetkai_mka1/errors/deleteorgappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`SubmitOrgAppUnauthorizedError`](./src/meetkai_mka1/errors/submitorgappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RotateOrgAppSecretUnauthorizedError`](./src/meetkai_mka1/errors/rotateorgappsecretunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrgAppCatalogUnauthorizedError`](./src/meetkai_mka1/errors/listorgappcatalogunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOrgAppSubscriptionsUnauthorizedError`](./src/meetkai_mka1/errors/listorgappsubscriptionsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`AddOrgAppUnauthorizedError`](./src/meetkai_mka1/errors/addorgappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RemoveOrgAppUnauthorizedError`](./src/meetkai_mka1/errors/removeorgappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateClusterInviteUnauthorizedError`](./src/meetkai_mka1/errors/createclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListClusterInvitesUnauthorizedError`](./src/meetkai_mka1/errors/listclusterinvitesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateClusterInviteUnauthorizedError`](./src/meetkai_mka1/errors/updateclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RevokeClusterInviteUnauthorizedError`](./src/meetkai_mka1/errors/revokeclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgDefaultsUnauthorizedError`](./src/meetkai_mka1/errors/getclusterorgdefaultsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UpdateClusterOrgDefaultsUnauthorizedError`](./src/meetkai_mka1/errors/updateclusterorgdefaultsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgUnauthorizedError`](./src/meetkai_mka1/errors/createclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListClusterOrgsUnauthorizedError`](./src/meetkai_mka1/errors/listclusterorgsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgUnauthorizedError`](./src/meetkai_mka1/errors/getclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteClusterOrgUnauthorizedError`](./src/meetkai_mka1/errors/deleteclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`AddClusterOrgMemberUnauthorizedError`](./src/meetkai_mka1/errors/addclusterorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`InviteClusterOrgMembersUnauthorizedError`](./src/meetkai_mka1/errors/inviteclusterorgmembersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`SuspendClusterOrgUnauthorizedError`](./src/meetkai_mka1/errors/suspendclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterOrgUnauthorizedError`](./src/meetkai_mka1/errors/unsuspendclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RequestOwnerKeyRecoveryUnauthorizedError`](./src/meetkai_mka1/errors/requestownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListOwnerKeyRecoveriesUnauthorizedError`](./src/meetkai_mka1/errors/listownerkeyrecoveriesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetOwnerKeyRecoveryUnauthorizedError`](./src/meetkai_mka1/errors/getownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ApproveOwnerKeyRecoveryUnauthorizedError`](./src/meetkai_mka1/errors/approveownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RejectOwnerKeyRecoveryUnauthorizedError`](./src/meetkai_mka1/errors/rejectownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ListClusterAppsUnauthorizedError`](./src/meetkai_mka1/errors/listclusterappsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetClusterAppUnauthorizedError`](./src/meetkai_mka1/errors/getclusterappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`ApproveClusterAppUnauthorizedError`](./src/meetkai_mka1/errors/approveclusterappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`RejectClusterAppUnauthorizedError`](./src/meetkai_mka1/errors/rejectclusterappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`SuspendClusterAppUnauthorizedError`](./src/meetkai_mka1/errors/suspendclusterappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterAppUnauthorizedError`](./src/meetkai_mka1/errors/unsuspendclusterappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`DeleteClusterAppUnauthorizedError`](./src/meetkai_mka1/errors/deleteclusterappunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetClusterInviteInfoUnauthorizedError`](./src/meetkai_mka1/errors/getclusterinviteinfounauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteUnauthorizedError`](./src/meetkai_mka1/errors/acceptclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetMemberModelAccessUnauthorizedError`](./src/meetkai_mka1/errors/getmembermodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`SetMemberModelAccessUnauthorizedError`](./src/meetkai_mka1/errors/setmembermodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetTeamModelAccessUnauthorizedError`](./src/meetkai_mka1/errors/getteammodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`SetTeamModelAccessUnauthorizedError`](./src/meetkai_mka1/errors/setteammodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 764 methods.*
* [`GetPendingInvitationForbiddenError`](./src/meetkai_mka1/errors/getpendinginvitationforbiddenerror.py): Forbidden. Status code `403`. Applicable to 1 of 764 methods.*
* [`ExchangeSessionTokenForbiddenError`](./src/meetkai_mka1/errors/exchangesessiontokenforbiddenerror.py): Active organization or team is missing or inaccessible. Status code `403`. Applicable to 1 of 764 methods.*
* [`AddOrgMemberForbiddenError`](./src/meetkai_mka1/errors/addorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrgMembersForbiddenError`](./src/meetkai_mka1/errors/listorgmembersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrganizationInvitationHistoryForbiddenError`](./src/meetkai_mka1/errors/listorganizationinvitationhistoryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`InviteOrgMemberForbiddenError`](./src/meetkai_mka1/errors/inviteorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgMemberForbiddenError`](./src/meetkai_mka1/errors/updateorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RemoveOrgMemberForbiddenError`](./src/meetkai_mka1/errors/removeorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrgRolesForbiddenError`](./src/meetkai_mka1/errors/listorgrolesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateOrgRoleForbiddenError`](./src/meetkai_mka1/errors/createorgroleforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsForbiddenError`](./src/meetkai_mka1/errors/listorgroleversionsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionForbiddenError`](./src/meetkai_mka1/errors/restoreorgroleversionforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsForbiddenError`](./src/meetkai_mka1/errors/listorginboundrulesversionsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionForbiddenError`](./src/meetkai_mka1/errors/restoreorginboundrulesversionforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRoleForbiddenError`](./src/meetkai_mka1/errors/updateorgroleforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteOrgRoleForbiddenError`](./src/meetkai_mka1/errors/deleteorgroleforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`SetOrgMemberRolesForbiddenError`](./src/meetkai_mka1/errors/setorgmemberrolesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgMeForbiddenError`](./src/meetkai_mka1/errors/getorgmeforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListSsoProvidersForbiddenError`](./src/meetkai_mka1/errors/listssoprovidersforbiddenerror.py): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 764 methods.*
* [`GetSsoProviderForbiddenError`](./src/meetkai_mka1/errors/getssoproviderforbiddenerror.py): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 764 methods.*
* [`RegisterSsoProviderForbiddenError`](./src/meetkai_mka1/errors/registerssoproviderforbiddenerror.py): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateSsoProviderCredentialsForbiddenError`](./src/meetkai_mka1/errors/updatessoprovidercredentialsforbiddenerror.py): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteSsoProviderForbiddenError`](./src/meetkai_mka1/errors/deletessoproviderforbiddenerror.py): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 764 methods.*
* [`RequestSsoDomainVerificationForbiddenError`](./src/meetkai_mka1/errors/requestssodomainverificationforbiddenerror.py): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 764 methods.*
* [`VerifySsoDomainForbiddenError`](./src/meetkai_mka1/errors/verifyssodomainforbiddenerror.py): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 764 methods.*
* [`GetSsoPolicyForbiddenError`](./src/meetkai_mka1/errors/getssopolicyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateSsoPolicyForbiddenError`](./src/meetkai_mka1/errors/updatessopolicyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDForbiddenError`](./src/meetkai_mka1/errors/getorgbyidforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationForbiddenError`](./src/meetkai_mka1/errors/updateorganizationforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgQuotaForbiddenError`](./src/meetkai_mka1/errors/getorgquotaforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgQuotaForbiddenError`](./src/meetkai_mka1/errors/updateorgquotaforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgRateLimitForbiddenError`](./src/meetkai_mka1/errors/getorgratelimitforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRateLimitForbiddenError`](./src/meetkai_mka1/errors/updateorgratelimitforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgInboundRulesForbiddenError`](./src/meetkai_mka1/errors/getorginboundrulesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgInboundRulesForbiddenError`](./src/meetkai_mka1/errors/updateorginboundrulesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgEndUserIdentityForbiddenError`](./src/meetkai_mka1/errors/getorgenduseridentityforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgEndUserIdentityForbiddenError`](./src/meetkai_mka1/errors/updateorgenduseridentityforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgServicedByForbiddenError`](./src/meetkai_mka1/errors/getorgservicedbyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgServicedByForbiddenError`](./src/meetkai_mka1/errors/updateorgservicedbyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgScimForbiddenError`](./src/meetkai_mka1/errors/getorgscimforbiddenerror.py): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimForbiddenError`](./src/meetkai_mka1/errors/connectorgscimforbiddenerror.py): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsForbiddenError`](./src/meetkai_mka1/errors/updateorgscimmappingsforbiddenerror.py): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimForbiddenError`](./src/meetkai_mka1/errors/disconnectorgscimforbiddenerror.py): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenForbiddenError`](./src/meetkai_mka1/errors/createorgscimtokenforbiddenerror.py): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenForbiddenError`](./src/meetkai_mka1/errors/revokeorgscimtokenforbiddenerror.py): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetNetworkPolicyAccessForbiddenError`](./src/meetkai_mka1/errors/getnetworkpolicyaccessforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateTeamForbiddenError`](./src/meetkai_mka1/errors/createteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListTeamsForbiddenError`](./src/meetkai_mka1/errors/listteamsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetTeamForbiddenError`](./src/meetkai_mka1/errors/getteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateTeamForbiddenError`](./src/meetkai_mka1/errors/updateteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteTeamForbiddenError`](./src/meetkai_mka1/errors/deleteteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`AddTeamMemberForbiddenError`](./src/meetkai_mka1/errors/addteammemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListTeamMembersForbiddenError`](./src/meetkai_mka1/errors/listteammembersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateTeamMemberForbiddenError`](./src/meetkai_mka1/errors/updateteammemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RemoveTeamMemberForbiddenError`](./src/meetkai_mka1/errors/removeteammemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`AttachTeamGroupForbiddenError`](./src/meetkai_mka1/errors/attachteamgroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListTeamGroupsForbiddenError`](./src/meetkai_mka1/errors/listteamgroupsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DetachTeamGroupForbiddenError`](./src/meetkai_mka1/errors/detachteamgroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateScopedAPIKeyForbiddenError`](./src/meetkai_mka1/errors/createscopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListScopedAPIKeysForbiddenError`](./src/meetkai_mka1/errors/listscopedapikeysforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateScopedAPIKeyForbiddenError`](./src/meetkai_mka1/errors/updatescopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RegenerateScopedAPIKeyForbiddenError`](./src/meetkai_mka1/errors/regeneratescopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteScopedAPIKeyForbiddenError`](./src/meetkai_mka1/errors/deletescopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ExchangeAPIKeyTokenForbiddenError`](./src/meetkai_mka1/errors/exchangeapikeytokenforbiddenerror.py): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetJwtFromKeyForbiddenError`](./src/meetkai_mka1/errors/getjwtfromkeyforbiddenerror.py): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateGroupForbiddenError`](./src/meetkai_mka1/errors/creategroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListGroupsForbiddenError`](./src/meetkai_mka1/errors/listgroupsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetGroupForbiddenError`](./src/meetkai_mka1/errors/getgroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateGroupForbiddenError`](./src/meetkai_mka1/errors/updategroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteGroupForbiddenError`](./src/meetkai_mka1/errors/deletegroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`AddGroupUserForbiddenError`](./src/meetkai_mka1/errors/addgroupuserforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListGroupUsersForbiddenError`](./src/meetkai_mka1/errors/listgroupusersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RemoveGroupUserForbiddenError`](./src/meetkai_mka1/errors/removegroupuserforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateServiceAccountForbiddenError`](./src/meetkai_mka1/errors/createserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountsForbiddenError`](./src/meetkai_mka1/errors/listserviceaccountsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountForbiddenError`](./src/meetkai_mka1/errors/updateserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetServiceAccountForbiddenError`](./src/meetkai_mka1/errors/getserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountForbiddenError`](./src/meetkai_mka1/errors/deleteserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountAPIKeysForbiddenError`](./src/meetkai_mka1/errors/listserviceaccountapikeysforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountAPIKeyForbiddenError`](./src/meetkai_mka1/errors/updateserviceaccountapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountAPIKeyForbiddenError`](./src/meetkai_mka1/errors/deleteserviceaccountapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RegenerateServiceAccountAPIKeyForbiddenError`](./src/meetkai_mka1/errors/regenerateserviceaccountapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrgAppsForbiddenError`](./src/meetkai_mka1/errors/listorgappsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RegisterOrgAppForbiddenError`](./src/meetkai_mka1/errors/registerorgappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOrgAppForbiddenError`](./src/meetkai_mka1/errors/getorgappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateOrgAppForbiddenError`](./src/meetkai_mka1/errors/updateorgappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteOrgAppForbiddenError`](./src/meetkai_mka1/errors/deleteorgappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`SubmitOrgAppForbiddenError`](./src/meetkai_mka1/errors/submitorgappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RotateOrgAppSecretForbiddenError`](./src/meetkai_mka1/errors/rotateorgappsecretforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrgAppCatalogForbiddenError`](./src/meetkai_mka1/errors/listorgappcatalogforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOrgAppSubscriptionsForbiddenError`](./src/meetkai_mka1/errors/listorgappsubscriptionsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`AddOrgAppForbiddenError`](./src/meetkai_mka1/errors/addorgappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RemoveOrgAppForbiddenError`](./src/meetkai_mka1/errors/removeorgappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateClusterInviteForbiddenError`](./src/meetkai_mka1/errors/createclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListClusterInvitesForbiddenError`](./src/meetkai_mka1/errors/listclusterinvitesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateClusterInviteForbiddenError`](./src/meetkai_mka1/errors/updateclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RevokeClusterInviteForbiddenError`](./src/meetkai_mka1/errors/revokeclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgDefaultsForbiddenError`](./src/meetkai_mka1/errors/getclusterorgdefaultsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UpdateClusterOrgDefaultsForbiddenError`](./src/meetkai_mka1/errors/updateclusterorgdefaultsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgForbiddenError`](./src/meetkai_mka1/errors/createclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListClusterOrgsForbiddenError`](./src/meetkai_mka1/errors/listclusterorgsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgForbiddenError`](./src/meetkai_mka1/errors/getclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteClusterOrgForbiddenError`](./src/meetkai_mka1/errors/deleteclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`AddClusterOrgMemberForbiddenError`](./src/meetkai_mka1/errors/addclusterorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`InviteClusterOrgMembersForbiddenError`](./src/meetkai_mka1/errors/inviteclusterorgmembersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`SuspendClusterOrgForbiddenError`](./src/meetkai_mka1/errors/suspendclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterOrgForbiddenError`](./src/meetkai_mka1/errors/unsuspendclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RequestOwnerKeyRecoveryForbiddenError`](./src/meetkai_mka1/errors/requestownerkeyrecoveryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListOwnerKeyRecoveriesForbiddenError`](./src/meetkai_mka1/errors/listownerkeyrecoveriesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetOwnerKeyRecoveryForbiddenError`](./src/meetkai_mka1/errors/getownerkeyrecoveryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ApproveOwnerKeyRecoveryForbiddenError`](./src/meetkai_mka1/errors/approveownerkeyrecoveryforbiddenerror.py): `requester_cannot_approve`, `approver_too_new`, `invalid_token` (the link was sent to another admin), `untrusted_origin`, or `forbidden`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RejectOwnerKeyRecoveryForbiddenError`](./src/meetkai_mka1/errors/rejectownerkeyrecoveryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ListClusterAppsForbiddenError`](./src/meetkai_mka1/errors/listclusterappsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetClusterAppForbiddenError`](./src/meetkai_mka1/errors/getclusterappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`ApproveClusterAppForbiddenError`](./src/meetkai_mka1/errors/approveclusterappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`RejectClusterAppForbiddenError`](./src/meetkai_mka1/errors/rejectclusterappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`SuspendClusterAppForbiddenError`](./src/meetkai_mka1/errors/suspendclusterappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterAppForbiddenError`](./src/meetkai_mka1/errors/unsuspendclusterappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`DeleteClusterAppForbiddenError`](./src/meetkai_mka1/errors/deleteclusterappforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetClusterInviteInfoForbiddenError`](./src/meetkai_mka1/errors/getclusterinviteinfoforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteForbiddenError`](./src/meetkai_mka1/errors/acceptclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetMemberModelAccessForbiddenError`](./src/meetkai_mka1/errors/getmembermodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 764 methods.*
* [`SetMemberModelAccessForbiddenError`](./src/meetkai_mka1/errors/setmembermodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetTeamModelAccessForbiddenError`](./src/meetkai_mka1/errors/getteammodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 764 methods.*
* [`SetTeamModelAccessForbiddenError`](./src/meetkai_mka1/errors/setteammodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 764 methods.*
* [`GetFileContentNotFoundError`](./src/meetkai_mka1/errors/getfilecontentnotfounderror.py): File not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`AddOrgMemberNotFoundError`](./src/meetkai_mka1/errors/addorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrgMembersNotFoundError`](./src/meetkai_mka1/errors/listorgmembersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrganizationInvitationHistoryNotFoundError`](./src/meetkai_mka1/errors/listorganizationinvitationhistorynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`InviteOrgMemberNotFoundError`](./src/meetkai_mka1/errors/inviteorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgMemberNotFoundError`](./src/meetkai_mka1/errors/updateorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RemoveOrgMemberNotFoundError`](./src/meetkai_mka1/errors/removeorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrgRolesNotFoundError`](./src/meetkai_mka1/errors/listorgrolesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateOrgRoleNotFoundError`](./src/meetkai_mka1/errors/createorgrolenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsNotFoundError`](./src/meetkai_mka1/errors/listorgroleversionsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionNotFoundError`](./src/meetkai_mka1/errors/restoreorgroleversionnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsNotFoundError`](./src/meetkai_mka1/errors/listorginboundrulesversionsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionNotFoundError`](./src/meetkai_mka1/errors/restoreorginboundrulesversionnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRoleNotFoundError`](./src/meetkai_mka1/errors/updateorgrolenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteOrgRoleNotFoundError`](./src/meetkai_mka1/errors/deleteorgrolenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`SetOrgMemberRolesNotFoundError`](./src/meetkai_mka1/errors/setorgmemberrolesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgMeNotFoundError`](./src/meetkai_mka1/errors/getorgmenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListSsoProvidersNotFoundError`](./src/meetkai_mka1/errors/listssoprovidersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetSsoProviderNotFoundError`](./src/meetkai_mka1/errors/getssoprovidernotfounderror.py): No connection has this providerId. Status code `404`. Applicable to 1 of 764 methods.*
* [`RegisterSsoProviderNotFoundError`](./src/meetkai_mka1/errors/registerssoprovidernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateSsoProviderCredentialsNotFoundError`](./src/meetkai_mka1/errors/updatessoprovidercredentialsnotfounderror.py): No connection has this providerId. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteSsoProviderNotFoundError`](./src/meetkai_mka1/errors/deletessoprovidernotfounderror.py): No connection has this providerId. Status code `404`. Applicable to 1 of 764 methods.*
* [`RequestSsoDomainVerificationNotFoundError`](./src/meetkai_mka1/errors/requestssodomainverificationnotfounderror.py): No connection has this providerId, or `NO_PENDING_VERIFICATION`. Status code `404`. Applicable to 1 of 764 methods.*
* [`VerifySsoDomainNotFoundError`](./src/meetkai_mka1/errors/verifyssodomainnotfounderror.py): No connection has this providerId, or `NO_PENDING_VERIFICATION`. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetSsoPolicyNotFoundError`](./src/meetkai_mka1/errors/getssopolicynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateSsoPolicyNotFoundError`](./src/meetkai_mka1/errors/updatessopolicynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDNotFoundError`](./src/meetkai_mka1/errors/getorgbyidnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationNotFoundError`](./src/meetkai_mka1/errors/updateorganizationnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgQuotaNotFoundError`](./src/meetkai_mka1/errors/getorgquotanotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgQuotaNotFoundError`](./src/meetkai_mka1/errors/updateorgquotanotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgRateLimitNotFoundError`](./src/meetkai_mka1/errors/getorgratelimitnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRateLimitNotFoundError`](./src/meetkai_mka1/errors/updateorgratelimitnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgInboundRulesNotFoundError`](./src/meetkai_mka1/errors/getorginboundrulesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgInboundRulesNotFoundError`](./src/meetkai_mka1/errors/updateorginboundrulesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgEndUserIdentityNotFoundError`](./src/meetkai_mka1/errors/getorgenduseridentitynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgEndUserIdentityNotFoundError`](./src/meetkai_mka1/errors/updateorgenduseridentitynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgServicedByNotFoundError`](./src/meetkai_mka1/errors/getorgservicedbynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgServicedByNotFoundError`](./src/meetkai_mka1/errors/updateorgservicedbynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgScimNotFoundError`](./src/meetkai_mka1/errors/getorgscimnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimNotFoundError`](./src/meetkai_mka1/errors/connectorgscimnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsNotFoundError`](./src/meetkai_mka1/errors/updateorgscimmappingsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimNotFoundError`](./src/meetkai_mka1/errors/disconnectorgscimnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenNotFoundError`](./src/meetkai_mka1/errors/createorgscimtokennotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenNotFoundError`](./src/meetkai_mka1/errors/revokeorgscimtokennotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetNetworkPolicyAccessNotFoundError`](./src/meetkai_mka1/errors/getnetworkpolicyaccessnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateTeamNotFoundError`](./src/meetkai_mka1/errors/createteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListTeamsNotFoundError`](./src/meetkai_mka1/errors/listteamsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetTeamNotFoundError`](./src/meetkai_mka1/errors/getteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateTeamNotFoundError`](./src/meetkai_mka1/errors/updateteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteTeamNotFoundError`](./src/meetkai_mka1/errors/deleteteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`AddTeamMemberNotFoundError`](./src/meetkai_mka1/errors/addteammembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListTeamMembersNotFoundError`](./src/meetkai_mka1/errors/listteammembersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateTeamMemberNotFoundError`](./src/meetkai_mka1/errors/updateteammembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RemoveTeamMemberNotFoundError`](./src/meetkai_mka1/errors/removeteammembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`AttachTeamGroupNotFoundError`](./src/meetkai_mka1/errors/attachteamgroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListTeamGroupsNotFoundError`](./src/meetkai_mka1/errors/listteamgroupsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DetachTeamGroupNotFoundError`](./src/meetkai_mka1/errors/detachteamgroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateScopedAPIKeyNotFoundError`](./src/meetkai_mka1/errors/createscopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListScopedAPIKeysNotFoundError`](./src/meetkai_mka1/errors/listscopedapikeysnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateScopedAPIKeyNotFoundError`](./src/meetkai_mka1/errors/updatescopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RegenerateScopedAPIKeyNotFoundError`](./src/meetkai_mka1/errors/regeneratescopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteScopedAPIKeyNotFoundError`](./src/meetkai_mka1/errors/deletescopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateGroupNotFoundError`](./src/meetkai_mka1/errors/creategroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListGroupsNotFoundError`](./src/meetkai_mka1/errors/listgroupsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetGroupNotFoundError`](./src/meetkai_mka1/errors/getgroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateGroupNotFoundError`](./src/meetkai_mka1/errors/updategroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteGroupNotFoundError`](./src/meetkai_mka1/errors/deletegroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`AddGroupUserNotFoundError`](./src/meetkai_mka1/errors/addgroupusernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListGroupUsersNotFoundError`](./src/meetkai_mka1/errors/listgroupusersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RemoveGroupUserNotFoundError`](./src/meetkai_mka1/errors/removegroupusernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateServiceAccountNotFoundError`](./src/meetkai_mka1/errors/createserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountsNotFoundError`](./src/meetkai_mka1/errors/listserviceaccountsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountNotFoundError`](./src/meetkai_mka1/errors/updateserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetServiceAccountNotFoundError`](./src/meetkai_mka1/errors/getserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountNotFoundError`](./src/meetkai_mka1/errors/deleteserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountAPIKeysNotFoundError`](./src/meetkai_mka1/errors/listserviceaccountapikeysnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountAPIKeyNotFoundError`](./src/meetkai_mka1/errors/updateserviceaccountapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountAPIKeyNotFoundError`](./src/meetkai_mka1/errors/deleteserviceaccountapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RegenerateServiceAccountAPIKeyNotFoundError`](./src/meetkai_mka1/errors/regenerateserviceaccountapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrgAppsNotFoundError`](./src/meetkai_mka1/errors/listorgappsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RegisterOrgAppNotFoundError`](./src/meetkai_mka1/errors/registerorgappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOrgAppNotFoundError`](./src/meetkai_mka1/errors/getorgappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateOrgAppNotFoundError`](./src/meetkai_mka1/errors/updateorgappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteOrgAppNotFoundError`](./src/meetkai_mka1/errors/deleteorgappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`SubmitOrgAppNotFoundError`](./src/meetkai_mka1/errors/submitorgappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RotateOrgAppSecretNotFoundError`](./src/meetkai_mka1/errors/rotateorgappsecretnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrgAppCatalogNotFoundError`](./src/meetkai_mka1/errors/listorgappcatalognotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOrgAppSubscriptionsNotFoundError`](./src/meetkai_mka1/errors/listorgappsubscriptionsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`AddOrgAppNotFoundError`](./src/meetkai_mka1/errors/addorgappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RemoveOrgAppNotFoundError`](./src/meetkai_mka1/errors/removeorgappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateClusterInviteNotFoundError`](./src/meetkai_mka1/errors/createclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListClusterInvitesNotFoundError`](./src/meetkai_mka1/errors/listclusterinvitesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateClusterInviteNotFoundError`](./src/meetkai_mka1/errors/updateclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RevokeClusterInviteNotFoundError`](./src/meetkai_mka1/errors/revokeclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgDefaultsNotFoundError`](./src/meetkai_mka1/errors/getclusterorgdefaultsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UpdateClusterOrgDefaultsNotFoundError`](./src/meetkai_mka1/errors/updateclusterorgdefaultsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgNotFoundError`](./src/meetkai_mka1/errors/createclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListClusterOrgsNotFoundError`](./src/meetkai_mka1/errors/listclusterorgsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgNotFoundError`](./src/meetkai_mka1/errors/getclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteClusterOrgNotFoundError`](./src/meetkai_mka1/errors/deleteclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`AddClusterOrgMemberNotFoundError`](./src/meetkai_mka1/errors/addclusterorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`InviteClusterOrgMembersNotFoundError`](./src/meetkai_mka1/errors/inviteclusterorgmembersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`SuspendClusterOrgNotFoundError`](./src/meetkai_mka1/errors/suspendclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterOrgNotFoundError`](./src/meetkai_mka1/errors/unsuspendclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RequestOwnerKeyRecoveryNotFoundError`](./src/meetkai_mka1/errors/requestownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListOwnerKeyRecoveriesNotFoundError`](./src/meetkai_mka1/errors/listownerkeyrecoveriesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetOwnerKeyRecoveryNotFoundError`](./src/meetkai_mka1/errors/getownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ApproveOwnerKeyRecoveryNotFoundError`](./src/meetkai_mka1/errors/approveownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RejectOwnerKeyRecoveryNotFoundError`](./src/meetkai_mka1/errors/rejectownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ListClusterAppsNotFoundError`](./src/meetkai_mka1/errors/listclusterappsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetClusterAppNotFoundError`](./src/meetkai_mka1/errors/getclusterappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`ApproveClusterAppNotFoundError`](./src/meetkai_mka1/errors/approveclusterappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`RejectClusterAppNotFoundError`](./src/meetkai_mka1/errors/rejectclusterappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`SuspendClusterAppNotFoundError`](./src/meetkai_mka1/errors/suspendclusterappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterAppNotFoundError`](./src/meetkai_mka1/errors/unsuspendclusterappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`DeleteClusterAppNotFoundError`](./src/meetkai_mka1/errors/deleteclusterappnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetClusterInviteInfoNotFoundError`](./src/meetkai_mka1/errors/getclusterinviteinfonotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteNotFoundError`](./src/meetkai_mka1/errors/acceptclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetMemberModelAccessNotFoundError`](./src/meetkai_mka1/errors/getmembermodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 764 methods.*
* [`SetMemberModelAccessNotFoundError`](./src/meetkai_mka1/errors/setmembermodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 764 methods.*
* [`GetTeamModelAccessNotFoundError`](./src/meetkai_mka1/errors/getteammodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 764 methods.*
* [`SetTeamModelAccessNotFoundError`](./src/meetkai_mka1/errors/setteammodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 764 methods.*
* [`CreateVectorStoreConflictError`](./src/meetkai_mka1/errors/createvectorstoreconflicterror.py): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateVectorStoreFileConflictError`](./src/meetkai_mka1/errors/createvectorstorefileconflicterror.py): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateVectorStoreFileBatchConflictError`](./src/meetkai_mka1/errors/createvectorstorefilebatchconflicterror.py): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 764 methods.*
* [`AddOrgMemberConflictError`](./src/meetkai_mka1/errors/addorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrgMembersConflictError`](./src/meetkai_mka1/errors/listorgmembersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrganizationInvitationHistoryConflictError`](./src/meetkai_mka1/errors/listorganizationinvitationhistoryconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`InviteOrgMemberConflictError`](./src/meetkai_mka1/errors/inviteorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgMemberConflictError`](./src/meetkai_mka1/errors/updateorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RemoveOrgMemberConflictError`](./src/meetkai_mka1/errors/removeorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrgRolesConflictError`](./src/meetkai_mka1/errors/listorgrolesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateOrgRoleConflictError`](./src/meetkai_mka1/errors/createorgroleconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsConflictError`](./src/meetkai_mka1/errors/listorgroleversionsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionConflictError`](./src/meetkai_mka1/errors/restoreorgroleversionconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsConflictError`](./src/meetkai_mka1/errors/listorginboundrulesversionsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionConflictError`](./src/meetkai_mka1/errors/restoreorginboundrulesversionconflicterror.py): Conflict. `code: "inbound_rules_unavailable"` means enabling was refused because inbound rules are not enabled on this cluster; a disabled policy can still be saved. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRoleConflictError`](./src/meetkai_mka1/errors/updateorgroleconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteOrgRoleConflictError`](./src/meetkai_mka1/errors/deleteorgroleconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`SetOrgMemberRolesConflictError`](./src/meetkai_mka1/errors/setorgmemberrolesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgMeConflictError`](./src/meetkai_mka1/errors/getorgmeconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListSsoProvidersConflictError`](./src/meetkai_mka1/errors/listssoprovidersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetSsoProviderConflictError`](./src/meetkai_mka1/errors/getssoproviderconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RegisterSsoProviderConflictError`](./src/meetkai_mka1/errors/registerssoproviderconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateSsoProviderCredentialsConflictError`](./src/meetkai_mka1/errors/updatessoprovidercredentialsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteSsoProviderConflictError`](./src/meetkai_mka1/errors/deletessoproviderconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RequestSsoDomainVerificationConflictError`](./src/meetkai_mka1/errors/requestssodomainverificationconflicterror.py): `DOMAIN_VERIFIED`, or `SSO_PROVIDER_CHANGED` when the connection changed during verification. Status code `409`. Applicable to 1 of 764 methods.*
* [`VerifySsoDomainConflictError`](./src/meetkai_mka1/errors/verifyssodomainconflicterror.py): `DOMAIN_VERIFIED`, or `SSO_PROVIDER_CHANGED` when the connection changed during verification. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetSsoPolicyConflictError`](./src/meetkai_mka1/errors/getssopolicyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateSsoPolicyConflictError`](./src/meetkai_mka1/errors/updatessopolicyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDConflictError`](./src/meetkai_mka1/errors/getorgbyidconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationConflictError`](./src/meetkai_mka1/errors/updateorganizationconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgQuotaConflictError`](./src/meetkai_mka1/errors/getorgquotaconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgQuotaConflictError`](./src/meetkai_mka1/errors/updateorgquotaconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgRateLimitConflictError`](./src/meetkai_mka1/errors/getorgratelimitconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRateLimitConflictError`](./src/meetkai_mka1/errors/updateorgratelimitconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgInboundRulesConflictError`](./src/meetkai_mka1/errors/getorginboundrulesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgInboundRulesConflictError`](./src/meetkai_mka1/errors/updateorginboundrulesconflicterror.py): Conflict. `code: "inbound_rules_unavailable"` means enabling was refused because inbound rules are not enabled on this cluster; a disabled policy can still be saved. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgEndUserIdentityConflictError`](./src/meetkai_mka1/errors/getorgenduseridentityconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgEndUserIdentityConflictError`](./src/meetkai_mka1/errors/updateorgenduseridentityconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgServicedByConflictError`](./src/meetkai_mka1/errors/getorgservicedbyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgServicedByConflictError`](./src/meetkai_mka1/errors/updateorgservicedbyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgScimConflictError`](./src/meetkai_mka1/errors/getorgscimconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimConflictError`](./src/meetkai_mka1/errors/connectorgscimconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsConflictError`](./src/meetkai_mka1/errors/updateorgscimmappingsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimConflictError`](./src/meetkai_mka1/errors/disconnectorgscimconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenConflictError`](./src/meetkai_mka1/errors/createorgscimtokenconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenConflictError`](./src/meetkai_mka1/errors/revokeorgscimtokenconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetNetworkPolicyAccessConflictError`](./src/meetkai_mka1/errors/getnetworkpolicyaccessconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateTeamConflictError`](./src/meetkai_mka1/errors/createteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListTeamsConflictError`](./src/meetkai_mka1/errors/listteamsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetTeamConflictError`](./src/meetkai_mka1/errors/getteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateTeamConflictError`](./src/meetkai_mka1/errors/updateteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteTeamConflictError`](./src/meetkai_mka1/errors/deleteteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`AddTeamMemberConflictError`](./src/meetkai_mka1/errors/addteammemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListTeamMembersConflictError`](./src/meetkai_mka1/errors/listteammembersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateTeamMemberConflictError`](./src/meetkai_mka1/errors/updateteammemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RemoveTeamMemberConflictError`](./src/meetkai_mka1/errors/removeteammemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`AttachTeamGroupConflictError`](./src/meetkai_mka1/errors/attachteamgroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListTeamGroupsConflictError`](./src/meetkai_mka1/errors/listteamgroupsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DetachTeamGroupConflictError`](./src/meetkai_mka1/errors/detachteamgroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateScopedAPIKeyConflictError`](./src/meetkai_mka1/errors/createscopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListScopedAPIKeysConflictError`](./src/meetkai_mka1/errors/listscopedapikeysconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateScopedAPIKeyConflictError`](./src/meetkai_mka1/errors/updatescopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RegenerateScopedAPIKeyConflictError`](./src/meetkai_mka1/errors/regeneratescopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteScopedAPIKeyConflictError`](./src/meetkai_mka1/errors/deletescopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateGroupConflictError`](./src/meetkai_mka1/errors/creategroupconflicterror.py): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListGroupsConflictError`](./src/meetkai_mka1/errors/listgroupsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetGroupConflictError`](./src/meetkai_mka1/errors/getgroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateGroupConflictError`](./src/meetkai_mka1/errors/updategroupconflicterror.py): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteGroupConflictError`](./src/meetkai_mka1/errors/deletegroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`AddGroupUserConflictError`](./src/meetkai_mka1/errors/addgroupuserconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListGroupUsersConflictError`](./src/meetkai_mka1/errors/listgroupusersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RemoveGroupUserConflictError`](./src/meetkai_mka1/errors/removegroupuserconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateServiceAccountConflictError`](./src/meetkai_mka1/errors/createserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountsConflictError`](./src/meetkai_mka1/errors/listserviceaccountsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountConflictError`](./src/meetkai_mka1/errors/updateserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetServiceAccountConflictError`](./src/meetkai_mka1/errors/getserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountConflictError`](./src/meetkai_mka1/errors/deleteserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountAPIKeysConflictError`](./src/meetkai_mka1/errors/listserviceaccountapikeysconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountAPIKeyConflictError`](./src/meetkai_mka1/errors/updateserviceaccountapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountAPIKeyConflictError`](./src/meetkai_mka1/errors/deleteserviceaccountapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RegenerateServiceAccountAPIKeyConflictError`](./src/meetkai_mka1/errors/regenerateserviceaccountapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrgAppsConflictError`](./src/meetkai_mka1/errors/listorgappsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RegisterOrgAppConflictError`](./src/meetkai_mka1/errors/registerorgappconflicterror.py): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "app_limit_reached"` means the organization already has the most apps it may register. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOrgAppConflictError`](./src/meetkai_mka1/errors/getorgappconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateOrgAppConflictError`](./src/meetkai_mka1/errors/updateorgappconflicterror.py): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteOrgAppConflictError`](./src/meetkai_mka1/errors/deleteorgappconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`SubmitOrgAppConflictError`](./src/meetkai_mka1/errors/submitorgappconflicterror.py): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 764 methods.*
* [`RotateOrgAppSecretConflictError`](./src/meetkai_mka1/errors/rotateorgappsecretconflicterror.py): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrgAppCatalogConflictError`](./src/meetkai_mka1/errors/listorgappcatalogconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOrgAppSubscriptionsConflictError`](./src/meetkai_mka1/errors/listorgappsubscriptionsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`AddOrgAppConflictError`](./src/meetkai_mka1/errors/addorgappconflicterror.py): Conflict. `code: "app_registration_unavailable"` means apps cannot be added on this cluster. `code: "own_app"` means the app belongs to this organization, whose members can already use it. Status code `409`. Applicable to 1 of 764 methods.*
* [`RemoveOrgAppConflictError`](./src/meetkai_mka1/errors/removeorgappconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateClusterInviteConflictError`](./src/meetkai_mka1/errors/createclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListClusterInvitesConflictError`](./src/meetkai_mka1/errors/listclusterinvitesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateClusterInviteConflictError`](./src/meetkai_mka1/errors/updateclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RevokeClusterInviteConflictError`](./src/meetkai_mka1/errors/revokeclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgDefaultsConflictError`](./src/meetkai_mka1/errors/getclusterorgdefaultsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UpdateClusterOrgDefaultsConflictError`](./src/meetkai_mka1/errors/updateclusterorgdefaultsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgConflictError`](./src/meetkai_mka1/errors/createclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListClusterOrgsConflictError`](./src/meetkai_mka1/errors/listclusterorgsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgConflictError`](./src/meetkai_mka1/errors/getclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteClusterOrgConflictError`](./src/meetkai_mka1/errors/deleteclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`AddClusterOrgMemberConflictError`](./src/meetkai_mka1/errors/addclusterorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`InviteClusterOrgMembersConflictError`](./src/meetkai_mka1/errors/inviteclusterorgmembersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`SuspendClusterOrgConflictError`](./src/meetkai_mka1/errors/suspendclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterOrgConflictError`](./src/meetkai_mka1/errors/unsuspendclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`RequestOwnerKeyRecoveryConflictError`](./src/meetkai_mka1/errors/requestownerkeyrecoveryconflicterror.py): `pending_exists` (with `requestId`): the org already has a pending request. `org_inactive`: the org is suspended or deleted. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListOwnerKeyRecoveriesConflictError`](./src/meetkai_mka1/errors/listownerkeyrecoveriesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetOwnerKeyRecoveryConflictError`](./src/meetkai_mka1/errors/getownerkeyrecoveryconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ApproveOwnerKeyRecoveryConflictError`](./src/meetkai_mka1/errors/approveownerkeyrecoveryconflicterror.py): `not_pending`, `expired`, `org_inactive` or `target_invalid`, with the request. Status code `409`. Applicable to 1 of 764 methods.*
* [`RejectOwnerKeyRecoveryConflictError`](./src/meetkai_mka1/errors/rejectownerkeyrecoveryconflicterror.py): `not_pending` or `expired`, with the request. Status code `409`. Applicable to 1 of 764 methods.*
* [`ListClusterAppsConflictError`](./src/meetkai_mka1/errors/listclusterappsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetClusterAppConflictError`](./src/meetkai_mka1/errors/getclusterappconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`ApproveClusterAppConflictError`](./src/meetkai_mka1/errors/approveclusterappconflicterror.py): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 764 methods.*
* [`RejectClusterAppConflictError`](./src/meetkai_mka1/errors/rejectclusterappconflicterror.py): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 764 methods.*
* [`SuspendClusterAppConflictError`](./src/meetkai_mka1/errors/suspendclusterappconflicterror.py): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterAppConflictError`](./src/meetkai_mka1/errors/unsuspendclusterappconflicterror.py): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 764 methods.*
* [`DeleteClusterAppConflictError`](./src/meetkai_mka1/errors/deleteclusterappconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`GetClusterInviteInfoConflictError`](./src/meetkai_mka1/errors/getclusterinviteinfoconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteConflictError`](./src/meetkai_mka1/errors/acceptclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 764 methods.*
* [`AddOrgMemberGoneError`](./src/meetkai_mka1/errors/addorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrgMembersGoneError`](./src/meetkai_mka1/errors/listorgmembersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrganizationInvitationHistoryGoneError`](./src/meetkai_mka1/errors/listorganizationinvitationhistorygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`InviteOrgMemberGoneError`](./src/meetkai_mka1/errors/inviteorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgMemberGoneError`](./src/meetkai_mka1/errors/updateorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RemoveOrgMemberGoneError`](./src/meetkai_mka1/errors/removeorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrgRolesGoneError`](./src/meetkai_mka1/errors/listorgrolesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateOrgRoleGoneError`](./src/meetkai_mka1/errors/createorgrolegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsGoneError`](./src/meetkai_mka1/errors/listorgroleversionsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionGoneError`](./src/meetkai_mka1/errors/restoreorgroleversiongoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsGoneError`](./src/meetkai_mka1/errors/listorginboundrulesversionsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionGoneError`](./src/meetkai_mka1/errors/restoreorginboundrulesversiongoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRoleGoneError`](./src/meetkai_mka1/errors/updateorgrolegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteOrgRoleGoneError`](./src/meetkai_mka1/errors/deleteorgrolegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`SetOrgMemberRolesGoneError`](./src/meetkai_mka1/errors/setorgmemberrolesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgMeGoneError`](./src/meetkai_mka1/errors/getorgmegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListSsoProvidersGoneError`](./src/meetkai_mka1/errors/listssoprovidersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetSsoProviderGoneError`](./src/meetkai_mka1/errors/getssoprovidergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RegisterSsoProviderGoneError`](./src/meetkai_mka1/errors/registerssoprovidergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateSsoProviderCredentialsGoneError`](./src/meetkai_mka1/errors/updatessoprovidercredentialsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteSsoProviderGoneError`](./src/meetkai_mka1/errors/deletessoprovidergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RequestSsoDomainVerificationGoneError`](./src/meetkai_mka1/errors/requestssodomainverificationgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`VerifySsoDomainGoneError`](./src/meetkai_mka1/errors/verifyssodomaingoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetSsoPolicyGoneError`](./src/meetkai_mka1/errors/getssopolicygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateSsoPolicyGoneError`](./src/meetkai_mka1/errors/updatessopolicygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDGoneError`](./src/meetkai_mka1/errors/getorgbyidgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationGoneError`](./src/meetkai_mka1/errors/updateorganizationgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgQuotaGoneError`](./src/meetkai_mka1/errors/getorgquotagoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgQuotaGoneError`](./src/meetkai_mka1/errors/updateorgquotagoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgRateLimitGoneError`](./src/meetkai_mka1/errors/getorgratelimitgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRateLimitGoneError`](./src/meetkai_mka1/errors/updateorgratelimitgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgInboundRulesGoneError`](./src/meetkai_mka1/errors/getorginboundrulesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgInboundRulesGoneError`](./src/meetkai_mka1/errors/updateorginboundrulesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgEndUserIdentityGoneError`](./src/meetkai_mka1/errors/getorgenduseridentitygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgEndUserIdentityGoneError`](./src/meetkai_mka1/errors/updateorgenduseridentitygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgServicedByGoneError`](./src/meetkai_mka1/errors/getorgservicedbygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgServicedByGoneError`](./src/meetkai_mka1/errors/updateorgservicedbygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgScimGoneError`](./src/meetkai_mka1/errors/getorgscimgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimGoneError`](./src/meetkai_mka1/errors/connectorgscimgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsGoneError`](./src/meetkai_mka1/errors/updateorgscimmappingsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimGoneError`](./src/meetkai_mka1/errors/disconnectorgscimgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenGoneError`](./src/meetkai_mka1/errors/createorgscimtokengoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenGoneError`](./src/meetkai_mka1/errors/revokeorgscimtokengoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetNetworkPolicyAccessGoneError`](./src/meetkai_mka1/errors/getnetworkpolicyaccessgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateTeamGoneError`](./src/meetkai_mka1/errors/createteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListTeamsGoneError`](./src/meetkai_mka1/errors/listteamsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetTeamGoneError`](./src/meetkai_mka1/errors/getteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateTeamGoneError`](./src/meetkai_mka1/errors/updateteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteTeamGoneError`](./src/meetkai_mka1/errors/deleteteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`AddTeamMemberGoneError`](./src/meetkai_mka1/errors/addteammembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListTeamMembersGoneError`](./src/meetkai_mka1/errors/listteammembersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateTeamMemberGoneError`](./src/meetkai_mka1/errors/updateteammembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RemoveTeamMemberGoneError`](./src/meetkai_mka1/errors/removeteammembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`AttachTeamGroupGoneError`](./src/meetkai_mka1/errors/attachteamgroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListTeamGroupsGoneError`](./src/meetkai_mka1/errors/listteamgroupsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DetachTeamGroupGoneError`](./src/meetkai_mka1/errors/detachteamgroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateScopedAPIKeyGoneError`](./src/meetkai_mka1/errors/createscopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListScopedAPIKeysGoneError`](./src/meetkai_mka1/errors/listscopedapikeysgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateScopedAPIKeyGoneError`](./src/meetkai_mka1/errors/updatescopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RegenerateScopedAPIKeyGoneError`](./src/meetkai_mka1/errors/regeneratescopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteScopedAPIKeyGoneError`](./src/meetkai_mka1/errors/deletescopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateGroupGoneError`](./src/meetkai_mka1/errors/creategroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListGroupsGoneError`](./src/meetkai_mka1/errors/listgroupsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetGroupGoneError`](./src/meetkai_mka1/errors/getgroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateGroupGoneError`](./src/meetkai_mka1/errors/updategroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteGroupGoneError`](./src/meetkai_mka1/errors/deletegroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`AddGroupUserGoneError`](./src/meetkai_mka1/errors/addgroupusergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListGroupUsersGoneError`](./src/meetkai_mka1/errors/listgroupusersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RemoveGroupUserGoneError`](./src/meetkai_mka1/errors/removegroupusergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateServiceAccountGoneError`](./src/meetkai_mka1/errors/createserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountsGoneError`](./src/meetkai_mka1/errors/listserviceaccountsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountGoneError`](./src/meetkai_mka1/errors/updateserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetServiceAccountGoneError`](./src/meetkai_mka1/errors/getserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountGoneError`](./src/meetkai_mka1/errors/deleteserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountAPIKeysGoneError`](./src/meetkai_mka1/errors/listserviceaccountapikeysgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountAPIKeyGoneError`](./src/meetkai_mka1/errors/updateserviceaccountapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountAPIKeyGoneError`](./src/meetkai_mka1/errors/deleteserviceaccountapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RegenerateServiceAccountAPIKeyGoneError`](./src/meetkai_mka1/errors/regenerateserviceaccountapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrgAppsGoneError`](./src/meetkai_mka1/errors/listorgappsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RegisterOrgAppGoneError`](./src/meetkai_mka1/errors/registerorgappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOrgAppGoneError`](./src/meetkai_mka1/errors/getorgappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateOrgAppGoneError`](./src/meetkai_mka1/errors/updateorgappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteOrgAppGoneError`](./src/meetkai_mka1/errors/deleteorgappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`SubmitOrgAppGoneError`](./src/meetkai_mka1/errors/submitorgappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RotateOrgAppSecretGoneError`](./src/meetkai_mka1/errors/rotateorgappsecretgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrgAppCatalogGoneError`](./src/meetkai_mka1/errors/listorgappcataloggoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOrgAppSubscriptionsGoneError`](./src/meetkai_mka1/errors/listorgappsubscriptionsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`AddOrgAppGoneError`](./src/meetkai_mka1/errors/addorgappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RemoveOrgAppGoneError`](./src/meetkai_mka1/errors/removeorgappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateClusterInviteGoneError`](./src/meetkai_mka1/errors/createclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListClusterInvitesGoneError`](./src/meetkai_mka1/errors/listclusterinvitesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateClusterInviteGoneError`](./src/meetkai_mka1/errors/updateclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RevokeClusterInviteGoneError`](./src/meetkai_mka1/errors/revokeclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgDefaultsGoneError`](./src/meetkai_mka1/errors/getclusterorgdefaultsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UpdateClusterOrgDefaultsGoneError`](./src/meetkai_mka1/errors/updateclusterorgdefaultsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgGoneError`](./src/meetkai_mka1/errors/createclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListClusterOrgsGoneError`](./src/meetkai_mka1/errors/listclusterorgsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgGoneError`](./src/meetkai_mka1/errors/getclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteClusterOrgGoneError`](./src/meetkai_mka1/errors/deleteclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`AddClusterOrgMemberGoneError`](./src/meetkai_mka1/errors/addclusterorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`InviteClusterOrgMembersGoneError`](./src/meetkai_mka1/errors/inviteclusterorgmembersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`SuspendClusterOrgGoneError`](./src/meetkai_mka1/errors/suspendclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterOrgGoneError`](./src/meetkai_mka1/errors/unsuspendclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RequestOwnerKeyRecoveryGoneError`](./src/meetkai_mka1/errors/requestownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListOwnerKeyRecoveriesGoneError`](./src/meetkai_mka1/errors/listownerkeyrecoveriesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetOwnerKeyRecoveryGoneError`](./src/meetkai_mka1/errors/getownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ApproveOwnerKeyRecoveryGoneError`](./src/meetkai_mka1/errors/approveownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RejectOwnerKeyRecoveryGoneError`](./src/meetkai_mka1/errors/rejectownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ListClusterAppsGoneError`](./src/meetkai_mka1/errors/listclusterappsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetClusterAppGoneError`](./src/meetkai_mka1/errors/getclusterappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ApproveClusterAppGoneError`](./src/meetkai_mka1/errors/approveclusterappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`RejectClusterAppGoneError`](./src/meetkai_mka1/errors/rejectclusterappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`SuspendClusterAppGoneError`](./src/meetkai_mka1/errors/suspendclusterappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterAppGoneError`](./src/meetkai_mka1/errors/unsuspendclusterappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`DeleteClusterAppGoneError`](./src/meetkai_mka1/errors/deleteclusterappgoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`GetClusterInviteInfoGoneError`](./src/meetkai_mka1/errors/getclusterinviteinfogoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteGoneError`](./src/meetkai_mka1/errors/acceptclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 764 methods.*
* [`ExchangeSessionTokenRequestEntityTooLargeError`](./src/meetkai_mka1/errors/exchangesessiontokenrequestentitytoolargeerror.py): Request body exceeds the endpoint's 4 KiB limit. Status code `413`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationRequestEntityTooLargeError`](./src/meetkai_mka1/errors/updateorganizationrequestentitytoolargeerror.py): Request or merged metadata exceeds 64 KiB. Status code `413`. Applicable to 1 of 764 methods.*
* [`UnprocessableEntityError`](./src/meetkai_mka1/errors/unprocessableentityerror.py): The providerId is already in use or reserved. Status code `422`. Applicable to 1 of 764 methods.*
* [`ExchangeSessionTokenTooManyRequestsError`](./src/meetkai_mka1/errors/exchangesessiontokentoomanyrequestserror.py): Per-session or per-user mint rate exceeded. Status code `429`. Applicable to 1 of 764 methods.*
* [`AddOrgMemberTooManyRequestsError`](./src/meetkai_mka1/errors/addorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrgMembersTooManyRequestsError`](./src/meetkai_mka1/errors/listorgmemberstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrganizationInvitationHistoryTooManyRequestsError`](./src/meetkai_mka1/errors/listorganizationinvitationhistorytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`InviteOrgMemberTooManyRequestsError`](./src/meetkai_mka1/errors/inviteorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgMemberTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RemoveOrgMemberTooManyRequestsError`](./src/meetkai_mka1/errors/removeorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrgRolesTooManyRequestsError`](./src/meetkai_mka1/errors/listorgrolestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateOrgRoleTooManyRequestsError`](./src/meetkai_mka1/errors/createorgroletoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsTooManyRequestsError`](./src/meetkai_mka1/errors/listorgroleversionstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionTooManyRequestsError`](./src/meetkai_mka1/errors/restoreorgroleversiontoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsTooManyRequestsError`](./src/meetkai_mka1/errors/listorginboundrulesversionstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionTooManyRequestsError`](./src/meetkai_mka1/errors/restoreorginboundrulesversiontoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRoleTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgroletoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteOrgRoleTooManyRequestsError`](./src/meetkai_mka1/errors/deleteorgroletoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`SetOrgMemberRolesTooManyRequestsError`](./src/meetkai_mka1/errors/setorgmemberrolestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgMeTooManyRequestsError`](./src/meetkai_mka1/errors/getorgmetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListSsoProvidersTooManyRequestsError`](./src/meetkai_mka1/errors/listssoproviderstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetSsoProviderTooManyRequestsError`](./src/meetkai_mka1/errors/getssoprovidertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RegisterSsoProviderTooManyRequestsError`](./src/meetkai_mka1/errors/registerssoprovidertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateSsoProviderCredentialsTooManyRequestsError`](./src/meetkai_mka1/errors/updatessoprovidercredentialstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteSsoProviderTooManyRequestsError`](./src/meetkai_mka1/errors/deletessoprovidertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RequestSsoDomainVerificationTooManyRequestsError`](./src/meetkai_mka1/errors/requestssodomainverificationtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`VerifySsoDomainTooManyRequestsError`](./src/meetkai_mka1/errors/verifyssodomaintoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetSsoPolicyTooManyRequestsError`](./src/meetkai_mka1/errors/getssopolicytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateSsoPolicyTooManyRequestsError`](./src/meetkai_mka1/errors/updatessopolicytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDTooManyRequestsError`](./src/meetkai_mka1/errors/getorgbyidtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationTooManyRequestsError`](./src/meetkai_mka1/errors/updateorganizationtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgQuotaTooManyRequestsError`](./src/meetkai_mka1/errors/getorgquotatoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgQuotaTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgquotatoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgRateLimitTooManyRequestsError`](./src/meetkai_mka1/errors/getorgratelimittoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgRateLimitTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgratelimittoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgInboundRulesTooManyRequestsError`](./src/meetkai_mka1/errors/getorginboundrulestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgInboundRulesTooManyRequestsError`](./src/meetkai_mka1/errors/updateorginboundrulestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgEndUserIdentityTooManyRequestsError`](./src/meetkai_mka1/errors/getorgenduseridentitytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgEndUserIdentityTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgenduseridentitytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgServicedByTooManyRequestsError`](./src/meetkai_mka1/errors/getorgservicedbytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgServicedByTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgservicedbytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgScimTooManyRequestsError`](./src/meetkai_mka1/errors/getorgscimtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimTooManyRequestsError`](./src/meetkai_mka1/errors/connectorgscimtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgscimmappingstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimTooManyRequestsError`](./src/meetkai_mka1/errors/disconnectorgscimtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenTooManyRequestsError`](./src/meetkai_mka1/errors/createorgscimtokentoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenTooManyRequestsError`](./src/meetkai_mka1/errors/revokeorgscimtokentoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetNetworkPolicyAccessTooManyRequestsError`](./src/meetkai_mka1/errors/getnetworkpolicyaccesstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateTeamTooManyRequestsError`](./src/meetkai_mka1/errors/createteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListTeamsTooManyRequestsError`](./src/meetkai_mka1/errors/listteamstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetTeamTooManyRequestsError`](./src/meetkai_mka1/errors/getteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateTeamTooManyRequestsError`](./src/meetkai_mka1/errors/updateteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteTeamTooManyRequestsError`](./src/meetkai_mka1/errors/deleteteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`AddTeamMemberTooManyRequestsError`](./src/meetkai_mka1/errors/addteammembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListTeamMembersTooManyRequestsError`](./src/meetkai_mka1/errors/listteammemberstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateTeamMemberTooManyRequestsError`](./src/meetkai_mka1/errors/updateteammembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RemoveTeamMemberTooManyRequestsError`](./src/meetkai_mka1/errors/removeteammembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`AttachTeamGroupTooManyRequestsError`](./src/meetkai_mka1/errors/attachteamgrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListTeamGroupsTooManyRequestsError`](./src/meetkai_mka1/errors/listteamgroupstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DetachTeamGroupTooManyRequestsError`](./src/meetkai_mka1/errors/detachteamgrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateScopedAPIKeyTooManyRequestsError`](./src/meetkai_mka1/errors/createscopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListScopedAPIKeysTooManyRequestsError`](./src/meetkai_mka1/errors/listscopedapikeystoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateScopedAPIKeyTooManyRequestsError`](./src/meetkai_mka1/errors/updatescopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RegenerateScopedAPIKeyTooManyRequestsError`](./src/meetkai_mka1/errors/regeneratescopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteScopedAPIKeyTooManyRequestsError`](./src/meetkai_mka1/errors/deletescopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateGroupTooManyRequestsError`](./src/meetkai_mka1/errors/creategrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListGroupsTooManyRequestsError`](./src/meetkai_mka1/errors/listgroupstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetGroupTooManyRequestsError`](./src/meetkai_mka1/errors/getgrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateGroupTooManyRequestsError`](./src/meetkai_mka1/errors/updategrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteGroupTooManyRequestsError`](./src/meetkai_mka1/errors/deletegrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`AddGroupUserTooManyRequestsError`](./src/meetkai_mka1/errors/addgroupusertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListGroupUsersTooManyRequestsError`](./src/meetkai_mka1/errors/listgroupuserstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RemoveGroupUserTooManyRequestsError`](./src/meetkai_mka1/errors/removegroupusertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateServiceAccountTooManyRequestsError`](./src/meetkai_mka1/errors/createserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountsTooManyRequestsError`](./src/meetkai_mka1/errors/listserviceaccountstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountTooManyRequestsError`](./src/meetkai_mka1/errors/updateserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetServiceAccountTooManyRequestsError`](./src/meetkai_mka1/errors/getserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountTooManyRequestsError`](./src/meetkai_mka1/errors/deleteserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListServiceAccountAPIKeysTooManyRequestsError`](./src/meetkai_mka1/errors/listserviceaccountapikeystoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateServiceAccountAPIKeyTooManyRequestsError`](./src/meetkai_mka1/errors/updateserviceaccountapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteServiceAccountAPIKeyTooManyRequestsError`](./src/meetkai_mka1/errors/deleteserviceaccountapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RegenerateServiceAccountAPIKeyTooManyRequestsError`](./src/meetkai_mka1/errors/regenerateserviceaccountapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrgAppsTooManyRequestsError`](./src/meetkai_mka1/errors/listorgappstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RegisterOrgAppTooManyRequestsError`](./src/meetkai_mka1/errors/registerorgapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOrgAppTooManyRequestsError`](./src/meetkai_mka1/errors/getorgapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateOrgAppTooManyRequestsError`](./src/meetkai_mka1/errors/updateorgapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteOrgAppTooManyRequestsError`](./src/meetkai_mka1/errors/deleteorgapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`SubmitOrgAppTooManyRequestsError`](./src/meetkai_mka1/errors/submitorgapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RotateOrgAppSecretTooManyRequestsError`](./src/meetkai_mka1/errors/rotateorgappsecrettoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrgAppCatalogTooManyRequestsError`](./src/meetkai_mka1/errors/listorgappcatalogtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOrgAppSubscriptionsTooManyRequestsError`](./src/meetkai_mka1/errors/listorgappsubscriptionstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`AddOrgAppTooManyRequestsError`](./src/meetkai_mka1/errors/addorgapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RemoveOrgAppTooManyRequestsError`](./src/meetkai_mka1/errors/removeorgapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateClusterInviteTooManyRequestsError`](./src/meetkai_mka1/errors/createclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListClusterInvitesTooManyRequestsError`](./src/meetkai_mka1/errors/listclusterinvitestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateClusterInviteTooManyRequestsError`](./src/meetkai_mka1/errors/updateclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RevokeClusterInviteTooManyRequestsError`](./src/meetkai_mka1/errors/revokeclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgDefaultsTooManyRequestsError`](./src/meetkai_mka1/errors/getclusterorgdefaultstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UpdateClusterOrgDefaultsTooManyRequestsError`](./src/meetkai_mka1/errors/updateclusterorgdefaultstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgTooManyRequestsError`](./src/meetkai_mka1/errors/createclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListClusterOrgsTooManyRequestsError`](./src/meetkai_mka1/errors/listclusterorgstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetClusterOrgTooManyRequestsError`](./src/meetkai_mka1/errors/getclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteClusterOrgTooManyRequestsError`](./src/meetkai_mka1/errors/deleteclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`AddClusterOrgMemberTooManyRequestsError`](./src/meetkai_mka1/errors/addclusterorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`InviteClusterOrgMembersTooManyRequestsError`](./src/meetkai_mka1/errors/inviteclusterorgmemberstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`SuspendClusterOrgTooManyRequestsError`](./src/meetkai_mka1/errors/suspendclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterOrgTooManyRequestsError`](./src/meetkai_mka1/errors/unsuspendclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RequestOwnerKeyRecoveryTooManyRequestsError`](./src/meetkai_mka1/errors/requestownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListOwnerKeyRecoveriesTooManyRequestsError`](./src/meetkai_mka1/errors/listownerkeyrecoveriestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetOwnerKeyRecoveryTooManyRequestsError`](./src/meetkai_mka1/errors/getownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ApproveOwnerKeyRecoveryTooManyRequestsError`](./src/meetkai_mka1/errors/approveownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RejectOwnerKeyRecoveryTooManyRequestsError`](./src/meetkai_mka1/errors/rejectownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ListClusterAppsTooManyRequestsError`](./src/meetkai_mka1/errors/listclusterappstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetClusterAppTooManyRequestsError`](./src/meetkai_mka1/errors/getclusterapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ApproveClusterAppTooManyRequestsError`](./src/meetkai_mka1/errors/approveclusterapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`RejectClusterAppTooManyRequestsError`](./src/meetkai_mka1/errors/rejectclusterapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`SuspendClusterAppTooManyRequestsError`](./src/meetkai_mka1/errors/suspendclusterapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`UnsuspendClusterAppTooManyRequestsError`](./src/meetkai_mka1/errors/unsuspendclusterapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`DeleteClusterAppTooManyRequestsError`](./src/meetkai_mka1/errors/deleteclusterapptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`GetClusterInviteInfoTooManyRequestsError`](./src/meetkai_mka1/errors/getclusterinviteinfotoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteTooManyRequestsError`](./src/meetkai_mka1/errors/acceptclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 764 methods.*
* [`ExchangeSessionTokenInternalServerError`](./src/meetkai_mka1/errors/exchangesessiontokeninternalservererror.py): Internal server error. Status code `500`. Applicable to 1 of 764 methods.*
* [`GetFileContentInternalServerError`](./src/meetkai_mka1/errors/getfilecontentinternalservererror.py): Internal server error. Status code `500`. Applicable to 1 of 764 methods.*
* [`GetOrgByIDInternalServerError`](./src/meetkai_mka1/errors/getorgbyidinternalservererror.py): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 764 methods.*
* [`UpdateOrganizationInternalServerError`](./src/meetkai_mka1/errors/updateorganizationinternalservererror.py): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 764 methods.*
* [`ExchangeAPIKeyTokenInternalServerError`](./src/meetkai_mka1/errors/exchangeapikeytokeninternalservererror.py): Internal server error. Status code `500`. Applicable to 1 of 764 methods.*
* [`GetJwtFromKeyInternalServerError`](./src/meetkai_mka1/errors/getjwtfromkeyinternalservererror.py): Internal server error. Status code `500`. Applicable to 1 of 764 methods.*
* [`BadGatewayError`](./src/meetkai_mka1/errors/badgatewayerror.py): A domain does not carry the TXT record. Status code `502`. Applicable to 1 of 764 methods.*
* [`ListOrgRoleVersionsServiceUnavailableError`](./src/meetkai_mka1/errors/listorgroleversionsserviceunavailableerror.py): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 764 methods.*
* [`RestoreOrgRoleVersionServiceUnavailableError`](./src/meetkai_mka1/errors/restoreorgroleversionserviceunavailableerror.py): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 764 methods.*
* [`ListOrgInboundRulesVersionsServiceUnavailableError`](./src/meetkai_mka1/errors/listorginboundrulesversionsserviceunavailableerror.py): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 764 methods.*
* [`RestoreOrgInboundRulesVersionServiceUnavailableError`](./src/meetkai_mka1/errors/restoreorginboundrulesversionserviceunavailableerror.py): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 764 methods.*
* [`ConnectOrgScimServiceUnavailableError`](./src/meetkai_mka1/errors/connectorgscimserviceunavailableerror.py): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 764 methods.*
* [`UpdateOrgScimMappingsServiceUnavailableError`](./src/meetkai_mka1/errors/updateorgscimmappingsserviceunavailableerror.py): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 764 methods.*
* [`DisconnectOrgScimServiceUnavailableError`](./src/meetkai_mka1/errors/disconnectorgscimserviceunavailableerror.py): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 764 methods.*
* [`CreateOrgScimTokenServiceUnavailableError`](./src/meetkai_mka1/errors/createorgscimtokenserviceunavailableerror.py): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 764 methods.*
* [`RevokeOrgScimTokenServiceUnavailableError`](./src/meetkai_mka1/errors/revokeorgscimtokenserviceunavailableerror.py): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 764 methods.*
* [`CreateClusterOrgServiceUnavailableError`](./src/meetkai_mka1/errors/createclusterorgserviceunavailableerror.py): Default guardrails or default limits could not be confirmed; no organization was created. Status code `503`. Applicable to 1 of 764 methods.*
* [`AcceptClusterInviteServiceUnavailableError`](./src/meetkai_mka1/errors/acceptclusterinviteserviceunavailableerror.py): The invitation spend limit could not be confirmed. The organization and invitation claim were rolled back; retry acceptance. Status code `503`. Applicable to 1 of 764 methods.*
* [`ResponseValidationError`](./src/meetkai_mka1/errors/responsevalidationerror.py): Type mismatch between the response data and the expected Pydantic model. Provides access to the Pydantic validation error via the `cause` attribute.

</details>

\* Check [the method documentation](#available-resources-and-operations) to see if the error is applicable.
<!-- End Error Handling [errors] -->

<!-- Start Server Selection [server] -->
## Server Selection

### Select Server by Index

You can override the default server globally by passing a server index to the `server_idx: int` optional parameter when initializing the SDK client instance. The selected server will then be used as the default on the operations that use it. This table lists the indexes associated with the available servers:

| #   | Server                   | Description                                            |
| --- | ------------------------ | ------------------------------------------------------ |
| 0   | `https://apigw.mka1.com` | MKA1 API Gateway                                       |
| 1   | `/`                      | Relative server URL (configurable via SDK constructor) |

#### Example

```python
from meetkai_mka1 import SDK


with SDK(
    server_idx=0,
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.audit.get_request_trace(request_id="3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")

    # Handle response
    print(res)

```

### Override Server URL Per-Client

The default server can also be overridden globally by passing a URL to the `server_url: str` optional parameter when initializing the SDK client instance. For example:
```python
from meetkai_mka1 import SDK


with SDK(
    server_url="https://apigw.mka1.com",
    bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
) as sdk:

    res = sdk.llm.audit.get_request_trace(request_id="3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12")

    # Handle response
    print(res)

```
<!-- End Server Selection [server] -->

<!-- Start Custom HTTP Client [http-client] -->
## Custom HTTP Client

The Python SDK makes API calls using the [httpx](https://www.python-httpx.org/) HTTP library.  In order to provide a convenient way to configure timeouts, cookies, proxies, custom headers, and other low-level configuration, you can initialize the SDK client with your own HTTP client instance.
Depending on whether you are using the sync or async version of the SDK, you can pass an instance of `HttpClient` or `AsyncHttpClient` respectively, which are Protocol's ensuring that the client has the necessary methods to make API calls.
This allows you to wrap the client with your own custom logic, such as adding custom headers, logging, or error handling, or you can just pass an instance of `httpx.Client` or `httpx.AsyncClient` directly.

For example, you could specify a header for every request that this sdk makes as follows:
```python
from meetkai_mka1 import SDK
import httpx

http_client = httpx.Client(headers={"x-custom-header": "someValue"})
s = SDK(client=http_client)
```

or you could wrap the client with your own custom logic:
```python
from meetkai_mka1 import SDK
from meetkai_mka1.httpclient import AsyncHttpClient
import httpx

class CustomClient(AsyncHttpClient):
    client: AsyncHttpClient

    def __init__(self, client: AsyncHttpClient):
        self.client = client

    async def send(
        self,
        request: httpx.Request,
        *,
        stream: bool = False,
        auth: Union[
            httpx._types.AuthTypes, httpx._client.UseClientDefault, None
        ] = httpx.USE_CLIENT_DEFAULT,
        follow_redirects: Union[
            bool, httpx._client.UseClientDefault
        ] = httpx.USE_CLIENT_DEFAULT,
    ) -> httpx.Response:
        request.headers["Client-Level-Header"] = "added by client"

        return await self.client.send(
            request, stream=stream, auth=auth, follow_redirects=follow_redirects
        )

    def build_request(
        self,
        method: str,
        url: httpx._types.URLTypes,
        *,
        content: Optional[httpx._types.RequestContent] = None,
        data: Optional[httpx._types.RequestData] = None,
        files: Optional[httpx._types.RequestFiles] = None,
        json: Optional[Any] = None,
        params: Optional[httpx._types.QueryParamTypes] = None,
        headers: Optional[httpx._types.HeaderTypes] = None,
        cookies: Optional[httpx._types.CookieTypes] = None,
        timeout: Union[
            httpx._types.TimeoutTypes, httpx._client.UseClientDefault
        ] = httpx.USE_CLIENT_DEFAULT,
        extensions: Optional[httpx._types.RequestExtensions] = None,
    ) -> httpx.Request:
        return self.client.build_request(
            method,
            url,
            content=content,
            data=data,
            files=files,
            json=json,
            params=params,
            headers=headers,
            cookies=cookies,
            timeout=timeout,
            extensions=extensions,
        )

s = SDK(async_client=CustomClient(httpx.AsyncClient()))
```
### httpx2 (Pydantic's httpx fork)

[httpx2](https://httpx2.pydantic.dev/) is Pydantic's maintained fork of `httpx`. To run this SDK on httpx2, call `alias_httpx()` at your program's entry point, before importing the SDK, so every `import httpx` — including the ones inside the SDK — resolves to `httpx2`:
```python
import httpx2

httpx2.alias_httpx()

from meetkai_mka1 import SDK

s = SDK()
```

An SDK can also be generated against httpx2 directly, so it depends on the fork instead of `httpx`, by setting `python.httpClientLibrary: httpx2` in `gen.yaml`.
<!-- End Custom HTTP Client [http-client] -->

<!-- Start Resource Management [resource-management] -->
## Resource Management

The `SDK` class implements the context manager protocol and registers a finalizer function to close the underlying sync and async HTTPX clients it uses under the hood. This will close HTTP connections, release memory and free up other resources held by the SDK. In short-lived Python programs and notebooks that make a few SDK method calls, resource management may not be a concern. However, in longer-lived programs, it is beneficial to create a single SDK instance via a [context manager][context-manager] and reuse it across the application.

[context-manager]: https://docs.python.org/3/reference/datamodel.html#context-managers

```python
from meetkai_mka1 import SDK
def main():

    with SDK(
        bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
    ) as sdk:
        # Rest of application here...
        pass


# Or when using async:
async def amain():

    async with SDK(
        bearer_auth="<YOUR_BEARER_TOKEN_HERE>",
    ) as sdk:
        # Rest of application here...
        pass
```
<!-- End Resource Management [resource-management] -->

<!-- Start Debugging [debug] -->
## Debugging

You can setup your SDK to emit debug logs for SDK requests and responses.

You can pass your own logger class directly into your SDK.
```python
from meetkai_mka1 import SDK
import logging

logging.basicConfig(level=logging.DEBUG)
s = SDK(debug_logger=logging.getLogger("meetkai_mka1"))
```
<!-- End Debugging [debug] -->

<!-- Placeholder for Future Speakeasy SDK Sections -->

# Development

## Maturity

This SDK is in beta, and there may be breaking changes between versions without a major version update. Therefore, we recommend pinning usage
to a specific package version. This way, you can install the same version each time without breaking changes unless you are intentionally
looking for the latest version.

## Contributions

While we value open-source contributions to this SDK, this library is generated programmatically. Any manual changes added to internal files will be overwritten on the next generation. 

### SDK Created by [Speakeasy](https://www.speakeasy.com/?utm_source=openapi&utm_campaign=python)
