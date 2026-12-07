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
* [MKA1 Python SDK](https://github.com/MeetKai/mka1-sdks/blob/main/python/#mka1-python-sdk)
  * [SDK Installation](https://github.com/MeetKai/mka1-sdks/blob/main/python/#sdk-installation)
  * [IDE Support](https://github.com/MeetKai/mka1-sdks/blob/main/python/#ide-support)
  * [SDK Example Usage](https://github.com/MeetKai/mka1-sdks/blob/main/python/#sdk-example-usage)
  * [Authentication](https://github.com/MeetKai/mka1-sdks/blob/main/python/#authentication)
  * [Available Resources and Operations](https://github.com/MeetKai/mka1-sdks/blob/main/python/#available-resources-and-operations)
  * [Server-sent event streaming](https://github.com/MeetKai/mka1-sdks/blob/main/python/#server-sent-event-streaming)
  * [File uploads](https://github.com/MeetKai/mka1-sdks/blob/main/python/#file-uploads)
  * [Retries](https://github.com/MeetKai/mka1-sdks/blob/main/python/#retries)
  * [Error Handling](https://github.com/MeetKai/mka1-sdks/blob/main/python/#error-handling)
  * [Server Selection](https://github.com/MeetKai/mka1-sdks/blob/main/python/#server-selection)
  * [Custom HTTP Client](https://github.com/MeetKai/mka1-sdks/blob/main/python/#custom-http-client)
  * [Resource Management](https://github.com/MeetKai/mka1-sdks/blob/main/python/#resource-management)
  * [Debugging](https://github.com/MeetKai/mka1-sdks/blob/main/python/#debugging)
* [Development](https://github.com/MeetKai/mka1-sdks/blob/main/python/#development)
  * [Maturity](https://github.com/MeetKai/mka1-sdks/blob/main/python/#maturity)
  * [Contributions](https://github.com/MeetKai/mka1-sdks/blob/main/python/#contributions)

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

[`SDKError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/sdkerror.py) is the base class for all HTTP error responses. It has the following properties:

| Property           | Type             | Description                                                                             |
| ------------------ | ---------------- | --------------------------------------------------------------------------------------- |
| `err.message`      | `str`            | Error message                                                                           |
| `err.status_code`  | `int`            | HTTP response status code eg `404`                                                      |
| `err.headers`      | `httpx.Headers`  | HTTP response headers                                                                   |
| `err.body`         | `str`            | HTTP body. Can be empty string if no body is returned.                                  |
| `err.raw_response` | `httpx.Response` | Raw HTTP response                                                                       |
| `err.data`         |                  | Optional. Some errors may contain structured data. [See Error Classes](https://github.com/MeetKai/mka1-sdks/blob/main/python/#error-classes). |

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
* [`SDKError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/sdkerror.py): The base class for HTTP error responses.

<details><summary>Less common errors (603)</summary>

<br />

**Network errors:**
* [`httpx.RequestError`](https://www.python-httpx.org/exceptions/#httpx.RequestError): Base class for request errors.
    * [`httpx.ConnectError`](https://www.python-httpx.org/exceptions/#httpx.ConnectError): HTTP client was unable to make a request to a server.
    * [`httpx.TimeoutException`](https://www.python-httpx.org/exceptions/#httpx.TimeoutException): HTTP request timed out.


**Inherit from [`SDKError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/sdkerror.py)**:
* [`HTTPValidationError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/httpvalidationerror.py): Validation Error. Status code `422`. Applicable to 49 of 678 methods.*
* [`ErrorEnvelope`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/errorenvelope.py): Error response. Applicable to 38 of 678 methods.*
* [`FeatureFlagError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/featureflagerror.py): The request is malformed or fails validation. Applicable to 22 of 678 methods.*
* [`AnalyticsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/analyticserror.py): Request failed. Applicable to 12 of 678 methods.*
* [`AuditAPIError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/auditapierror.py): The request is invalid. Applicable to 9 of 678 methods.*
* [`SupportAPIError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/supportapierror.py): Applicable to 8 of 678 methods.*
* [`GdprProblemError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/gdprproblemerror.py): The organization's ID cannot be exported, or scope is not cluster or was passed with orgId. Applicable to 7 of 678 methods.*
* [`RepoError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/repoerror.py): The uniform error envelope. `error` is a stable machine-readable code (never an internal reason); `correlation_id` echoes the request's `X-Correlation-ID` for log correlation. Applicable to 7 of 678 methods.*
* [`ExchangeSessionTokenBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangesessiontokenbadrequesterror.py): Invalid request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetFileContentBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getfilecontentbadrequesterror.py): Invalid request - File ID is required. Status code `400`. Applicable to 1 of 678 methods.*
* [`AddOrgMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListOrgMembersBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgmembersbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListOrganizationInvitationHistoryBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorganizationinvitationhistorybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`InviteOrgMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateOrgMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`RemoveOrgMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListOrgRolesBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgrolesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`CreateOrgRoleBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createorgrolebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRoleBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgrolebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`DeleteOrgRoleBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteorgrolebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`SetOrgMemberRolesBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setorgmemberrolesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetOrgMeBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgmebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetSsoPolicyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getssopolicybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateSsoPolicyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatessopolicybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationbadrequesterror.py): Invalid JSON or metadata patch. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetOrgQuotaBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgquotabadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateOrgQuotaBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgquotabadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetOrgRateLimitBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgratelimitbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRateLimitBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgratelimitbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetOrgInboundRulesBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorginboundrulesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateOrgInboundRulesBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorginboundrulesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetOrgServicedByBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgservicedbybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateOrgServicedByBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgservicedbybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetNetworkPolicyAccessBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getnetworkpolicyaccessbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`CreateTeamBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListTeamsBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetTeamBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateTeamBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`DeleteTeamBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteteambadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`AddTeamMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addteammemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListTeamMembersBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteammembersbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateTeamMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteammemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`RemoveTeamMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeteammemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`AttachTeamGroupBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/attachteamgroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListTeamGroupsBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamgroupsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`DetachTeamGroupBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/detachteamgroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`CreateScopedAPIKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createscopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListScopedAPIKeysBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listscopedapikeysbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateScopedAPIKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatescopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 678 methods.*
* [`RegenerateScopedAPIKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regeneratescopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 678 methods.*
* [`DeleteScopedAPIKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletescopedapikeybadrequesterror.py): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 678 methods.*
* [`ExchangeAPIKeyTokenBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangeapikeytokenbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`CreateGroupBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/creategroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListGroupsBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetGroupBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getgroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateGroupBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updategroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`DeleteGroupBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletegroupbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`AddGroupUserBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addgroupuserbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListGroupUsersBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupusersbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`RemoveGroupUserBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removegroupuserbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`CreateServiceAccountBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountsBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetServiceAccountBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountAPIKeysBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountapikeysbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountAPIKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountapikeybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountAPIKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountapikeybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`RegenerateServiceAccountAPIKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regenerateserviceaccountapikeybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`CreateClusterInviteBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterinvitebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListClusterInvitesBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterinvitesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UpdateClusterInviteBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateclusterinvitebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`RevokeClusterInviteBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/revokeclusterinvitebadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListClusterOrgsBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterorgsbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetClusterOrgBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`DeleteClusterOrgBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`AddClusterOrgMemberBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addclusterorgmemberbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`InviteClusterOrgMembersBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteclusterorgmembersbadrequesterror.py): Invalid body or batch size. Status code `400`. Applicable to 1 of 678 methods.*
* [`SuspendClusterOrgBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/suspendclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`UnsuspendClusterOrgBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/unsuspendclusterorgbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`RequestOwnerKeyRecoveryBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/requestownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ListOwnerKeyRecoveriesBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listownerkeyrecoveriesbadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetOwnerKeyRecoveryBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`ApproveOwnerKeyRecoveryBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/approveownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`RejectOwnerKeyRecoveryBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/rejectownerkeyrecoverybadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetClusterInviteInfoBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterinviteinfobadrequesterror.py): Bad request. Status code `400`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinvitebadrequesterror.py): Bad request. `code: "reserved_org_slug"` distinguishes a slug that nobody may hold from the 409 returned when another org already holds it. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetMemberModelAccessBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getmembermodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 678 methods.*
* [`SetMemberModelAccessBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setmembermodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetTeamModelAccessBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteammodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 678 methods.*
* [`SetTeamModelAccessBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setteammodelaccessbadrequesterror.py): Invalid policy. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetJwtFromKeyBadRequestError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getjwtfromkeybadrequesterror.py): Invalid request body. Status code `400`. Applicable to 1 of 678 methods.*
* [`GetPendingInvitationUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getpendinginvitationunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ExchangeSessionTokenUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangesessiontokenunauthorizederror.py): Missing, invalid, revoked or expiring session. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetFileContentUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getfilecontentunauthorizederror.py): Unauthorized - Invalid or missing authentication. Status code `401`. Applicable to 1 of 678 methods.*
* [`AddOrgMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListOrgMembersUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgmembersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListOrganizationInvitationHistoryUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorganizationinvitationhistoryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`InviteOrgMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateOrgMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RemoveOrgMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListOrgRolesUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgrolesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`CreateOrgRoleUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createorgroleunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRoleUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgroleunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DeleteOrgRoleUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteorgroleunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`SetOrgMemberRolesUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setorgmemberrolesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetOrgMeUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgmeunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetSsoPolicyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getssopolicyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateSsoPolicyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatessopolicyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetOrgQuotaUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgquotaunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateOrgQuotaUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgquotaunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetOrgRateLimitUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgratelimitunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRateLimitUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgratelimitunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetOrgInboundRulesUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorginboundrulesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateOrgInboundRulesUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorginboundrulesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetOrgServicedByUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgservicedbyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateOrgServicedByUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgservicedbyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetNetworkPolicyAccessUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getnetworkpolicyaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`CreateTeamUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListTeamsUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetTeamUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateTeamUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DeleteTeamUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteteamunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`AddTeamMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addteammemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListTeamMembersUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteammembersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateTeamMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteammemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RemoveTeamMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeteammemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`AttachTeamGroupUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/attachteamgroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListTeamGroupsUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamgroupsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DetachTeamGroupUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/detachteamgroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`CreateScopedAPIKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createscopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListScopedAPIKeysUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listscopedapikeysunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateScopedAPIKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatescopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RegenerateScopedAPIKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regeneratescopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DeleteScopedAPIKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletescopedapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ExchangeAPIKeyTokenUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangeapikeytokenunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`CreateGroupUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/creategroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListGroupsUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetGroupUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getgroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateGroupUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updategroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DeleteGroupUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletegroupunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`AddGroupUserUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addgroupuserunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListGroupUsersUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupusersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RemoveGroupUserUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removegroupuserunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`CreateServiceAccountUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountsUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetServiceAccountUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountAPIKeysUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountapikeysunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountAPIKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountAPIKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RegenerateServiceAccountAPIKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regenerateserviceaccountapikeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`CreateClusterInviteUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListClusterInvitesUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterinvitesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UpdateClusterInviteUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RevokeClusterInviteUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/revokeclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListClusterOrgsUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterorgsunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetClusterOrgUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`DeleteClusterOrgUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`AddClusterOrgMemberUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addclusterorgmemberunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`InviteClusterOrgMembersUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteclusterorgmembersunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`SuspendClusterOrgUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/suspendclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`UnsuspendClusterOrgUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/unsuspendclusterorgunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RequestOwnerKeyRecoveryUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/requestownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ListOwnerKeyRecoveriesUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listownerkeyrecoveriesunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetOwnerKeyRecoveryUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`ApproveOwnerKeyRecoveryUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/approveownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`RejectOwnerKeyRecoveryUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/rejectownerkeyrecoveryunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetClusterInviteInfoUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterinviteinfounauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinviteunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetMemberModelAccessUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getmembermodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`SetMemberModelAccessUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setmembermodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetTeamModelAccessUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteammodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`SetTeamModelAccessUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setteammodelaccessunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetJwtFromKeyUnauthorizedError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getjwtfromkeyunauthorizederror.py): Unauthorized. Status code `401`. Applicable to 1 of 678 methods.*
* [`GetPendingInvitationForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getpendinginvitationforbiddenerror.py): Forbidden. Status code `403`. Applicable to 1 of 678 methods.*
* [`ExchangeSessionTokenForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangesessiontokenforbiddenerror.py): Active organization or team is missing or inaccessible. Status code `403`. Applicable to 1 of 678 methods.*
* [`AddOrgMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListOrgMembersForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgmembersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListOrganizationInvitationHistoryForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorganizationinvitationhistoryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`InviteOrgMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateOrgMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RemoveOrgMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListOrgRolesForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgrolesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`CreateOrgRoleForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createorgroleforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRoleForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgroleforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DeleteOrgRoleForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteorgroleforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`SetOrgMemberRolesForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setorgmemberrolesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetOrgMeForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgmeforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetSsoPolicyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getssopolicyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateSsoPolicyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatessopolicyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetOrgQuotaForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgquotaforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateOrgQuotaForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgquotaforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetOrgRateLimitForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgratelimitforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRateLimitForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgratelimitforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetOrgInboundRulesForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorginboundrulesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateOrgInboundRulesForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorginboundrulesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetOrgServicedByForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgservicedbyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateOrgServicedByForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgservicedbyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetNetworkPolicyAccessForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getnetworkpolicyaccessforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`CreateTeamForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListTeamsForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetTeamForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateTeamForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DeleteTeamForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteteamforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`AddTeamMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addteammemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListTeamMembersForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteammembersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateTeamMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteammemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RemoveTeamMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeteammemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`AttachTeamGroupForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/attachteamgroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListTeamGroupsForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamgroupsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DetachTeamGroupForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/detachteamgroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`CreateScopedAPIKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createscopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListScopedAPIKeysForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listscopedapikeysforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateScopedAPIKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatescopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RegenerateScopedAPIKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regeneratescopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DeleteScopedAPIKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletescopedapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ExchangeAPIKeyTokenForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangeapikeytokenforbiddenerror.py): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 678 methods.*
* [`CreateGroupForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/creategroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListGroupsForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetGroupForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getgroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateGroupForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updategroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DeleteGroupForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletegroupforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`AddGroupUserForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addgroupuserforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListGroupUsersForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupusersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RemoveGroupUserForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removegroupuserforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`CreateServiceAccountForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountsForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetServiceAccountForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountAPIKeysForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountapikeysforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountAPIKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountAPIKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RegenerateServiceAccountAPIKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regenerateserviceaccountapikeyforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`CreateClusterInviteForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListClusterInvitesForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterinvitesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UpdateClusterInviteForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RevokeClusterInviteForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/revokeclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListClusterOrgsForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterorgsforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetClusterOrgForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`DeleteClusterOrgForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`AddClusterOrgMemberForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addclusterorgmemberforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`InviteClusterOrgMembersForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteclusterorgmembersforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`SuspendClusterOrgForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/suspendclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`UnsuspendClusterOrgForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/unsuspendclusterorgforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RequestOwnerKeyRecoveryForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/requestownerkeyrecoveryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ListOwnerKeyRecoveriesForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listownerkeyrecoveriesforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetOwnerKeyRecoveryForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getownerkeyrecoveryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`ApproveOwnerKeyRecoveryForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/approveownerkeyrecoveryforbiddenerror.py): `requester_cannot_approve`, `approver_too_new`, `invalid_token` (the link was sent to another admin), `untrusted_origin`, or `forbidden`. Status code `403`. Applicable to 1 of 678 methods.*
* [`RejectOwnerKeyRecoveryForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/rejectownerkeyrecoveryforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetClusterInviteInfoForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterinviteinfoforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinviteforbiddenerror.py): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetMemberModelAccessForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getmembermodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 678 methods.*
* [`SetMemberModelAccessForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setmembermodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetTeamModelAccessForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteammodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 678 methods.*
* [`SetTeamModelAccessForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setteammodelaccessforbiddenerror.py): Organization admin required. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetJwtFromKeyForbiddenError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getjwtfromkeyforbiddenerror.py): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 678 methods.*
* [`GetFileContentNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getfilecontentnotfounderror.py): File not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`AddOrgMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListOrgMembersNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgmembersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListOrganizationInvitationHistoryNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorganizationinvitationhistorynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`InviteOrgMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateOrgMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RemoveOrgMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListOrgRolesNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgrolesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`CreateOrgRoleNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createorgrolenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRoleNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgrolenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DeleteOrgRoleNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteorgrolenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`SetOrgMemberRolesNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setorgmemberrolesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetOrgMeNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgmenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetSsoPolicyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getssopolicynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateSsoPolicyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatessopolicynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetOrgQuotaNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgquotanotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateOrgQuotaNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgquotanotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetOrgRateLimitNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgratelimitnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRateLimitNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgratelimitnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetOrgInboundRulesNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorginboundrulesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateOrgInboundRulesNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorginboundrulesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetOrgServicedByNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgservicedbynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateOrgServicedByNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgservicedbynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetNetworkPolicyAccessNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getnetworkpolicyaccessnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`CreateTeamNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListTeamsNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetTeamNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateTeamNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DeleteTeamNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteteamnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`AddTeamMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addteammembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListTeamMembersNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteammembersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateTeamMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteammembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RemoveTeamMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeteammembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`AttachTeamGroupNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/attachteamgroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListTeamGroupsNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamgroupsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DetachTeamGroupNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/detachteamgroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`CreateScopedAPIKeyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createscopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListScopedAPIKeysNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listscopedapikeysnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateScopedAPIKeyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatescopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RegenerateScopedAPIKeyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regeneratescopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DeleteScopedAPIKeyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletescopedapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ExchangeAPIKeyTokenNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangeapikeytokennotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`CreateGroupNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/creategroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListGroupsNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetGroupNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getgroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateGroupNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updategroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DeleteGroupNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletegroupnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`AddGroupUserNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addgroupusernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListGroupUsersNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupusersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RemoveGroupUserNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removegroupusernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`CreateServiceAccountNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountsNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetServiceAccountNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountAPIKeysNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountapikeysnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountAPIKeyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountAPIKeyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RegenerateServiceAccountAPIKeyNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regenerateserviceaccountapikeynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`CreateClusterInviteNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListClusterInvitesNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterinvitesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UpdateClusterInviteNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RevokeClusterInviteNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/revokeclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListClusterOrgsNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterorgsnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetClusterOrgNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`DeleteClusterOrgNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`AddClusterOrgMemberNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addclusterorgmembernotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`InviteClusterOrgMembersNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteclusterorgmembersnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`SuspendClusterOrgNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/suspendclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`UnsuspendClusterOrgNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/unsuspendclusterorgnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RequestOwnerKeyRecoveryNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/requestownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ListOwnerKeyRecoveriesNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listownerkeyrecoveriesnotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetOwnerKeyRecoveryNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`ApproveOwnerKeyRecoveryNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/approveownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`RejectOwnerKeyRecoveryNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/rejectownerkeyrecoverynotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetClusterInviteInfoNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterinviteinfonotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinvitenotfounderror.py): Not found. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetMemberModelAccessNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getmembermodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 678 methods.*
* [`SetMemberModelAccessNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setmembermodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 678 methods.*
* [`GetTeamModelAccessNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteammodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 678 methods.*
* [`SetTeamModelAccessNotFoundError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setteammodelaccessnotfounderror.py): Target not found in organization. Status code `404`. Applicable to 1 of 678 methods.*
* [`AddOrgMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListOrgMembersConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgmembersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListOrganizationInvitationHistoryConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorganizationinvitationhistoryconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`InviteOrgMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateOrgMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`RemoveOrgMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListOrgRolesConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgrolesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`CreateOrgRoleConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createorgroleconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRoleConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgroleconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`DeleteOrgRoleConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteorgroleconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`SetOrgMemberRolesConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setorgmemberrolesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetOrgMeConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgmeconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetSsoPolicyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getssopolicyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateSsoPolicyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatessopolicyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetOrgQuotaConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgquotaconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateOrgQuotaConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgquotaconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetOrgRateLimitConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgratelimitconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRateLimitConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgratelimitconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetOrgInboundRulesConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorginboundrulesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateOrgInboundRulesConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorginboundrulesconflicterror.py): Conflict. `code: "inbound_rules_unavailable"` means enabling was refused because inbound rules are not enabled on this cluster; a disabled policy can still be saved. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetOrgServicedByConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgservicedbyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateOrgServicedByConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgservicedbyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetNetworkPolicyAccessConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getnetworkpolicyaccessconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`CreateTeamConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListTeamsConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetTeamConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateTeamConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`DeleteTeamConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteteamconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`AddTeamMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addteammemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListTeamMembersConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteammembersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateTeamMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteammemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`RemoveTeamMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeteammemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`AttachTeamGroupConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/attachteamgroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListTeamGroupsConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamgroupsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`DetachTeamGroupConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/detachteamgroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`CreateScopedAPIKeyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createscopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListScopedAPIKeysConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listscopedapikeysconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateScopedAPIKeyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatescopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`RegenerateScopedAPIKeyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regeneratescopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`DeleteScopedAPIKeyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletescopedapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ExchangeAPIKeyTokenConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangeapikeytokenconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`CreateGroupConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/creategroupconflicterror.py): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListGroupsConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetGroupConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getgroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateGroupConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updategroupconflicterror.py): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 678 methods.*
* [`DeleteGroupConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletegroupconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`AddGroupUserConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addgroupuserconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListGroupUsersConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupusersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`RemoveGroupUserConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removegroupuserconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`CreateServiceAccountConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountsConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetServiceAccountConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountAPIKeysConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountapikeysconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountAPIKeyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountAPIKeyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`RegenerateServiceAccountAPIKeyConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regenerateserviceaccountapikeyconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`CreateClusterInviteConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListClusterInvitesConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterinvitesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UpdateClusterInviteConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`RevokeClusterInviteConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/revokeclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListClusterOrgsConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterorgsconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetClusterOrgConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`DeleteClusterOrgConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`AddClusterOrgMemberConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addclusterorgmemberconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`InviteClusterOrgMembersConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteclusterorgmembersconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`SuspendClusterOrgConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/suspendclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`UnsuspendClusterOrgConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/unsuspendclusterorgconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`RequestOwnerKeyRecoveryConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/requestownerkeyrecoveryconflicterror.py): `pending_exists` (with `requestId`): the org already has a pending request. `org_inactive`: the org is suspended or deleted. Status code `409`. Applicable to 1 of 678 methods.*
* [`ListOwnerKeyRecoveriesConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listownerkeyrecoveriesconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetOwnerKeyRecoveryConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getownerkeyrecoveryconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`ApproveOwnerKeyRecoveryConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/approveownerkeyrecoveryconflicterror.py): `not_pending`, `expired`, `org_inactive` or `target_invalid`, with the request. Status code `409`. Applicable to 1 of 678 methods.*
* [`RejectOwnerKeyRecoveryConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/rejectownerkeyrecoveryconflicterror.py): `not_pending` or `expired`, with the request. Status code `409`. Applicable to 1 of 678 methods.*
* [`GetClusterInviteInfoConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterinviteinfoconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteConflictError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinviteconflicterror.py): Conflict. Status code `409`. Applicable to 1 of 678 methods.*
* [`AddOrgMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListOrgMembersGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgmembersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListOrganizationInvitationHistoryGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorganizationinvitationhistorygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`InviteOrgMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateOrgMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RemoveOrgMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListOrgRolesGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgrolesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`CreateOrgRoleGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createorgrolegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRoleGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgrolegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DeleteOrgRoleGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteorgrolegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`SetOrgMemberRolesGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setorgmemberrolesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetOrgMeGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgmegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetSsoPolicyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getssopolicygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateSsoPolicyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatessopolicygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetOrgQuotaGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgquotagoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateOrgQuotaGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgquotagoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetOrgRateLimitGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgratelimitgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRateLimitGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgratelimitgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetOrgInboundRulesGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorginboundrulesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateOrgInboundRulesGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorginboundrulesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetOrgServicedByGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgservicedbygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateOrgServicedByGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgservicedbygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetNetworkPolicyAccessGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getnetworkpolicyaccessgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`CreateTeamGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListTeamsGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetTeamGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateTeamGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DeleteTeamGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteteamgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`AddTeamMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addteammembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListTeamMembersGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteammembersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateTeamMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteammembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RemoveTeamMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeteammembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`AttachTeamGroupGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/attachteamgroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListTeamGroupsGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamgroupsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DetachTeamGroupGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/detachteamgroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`CreateScopedAPIKeyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createscopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListScopedAPIKeysGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listscopedapikeysgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateScopedAPIKeyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatescopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RegenerateScopedAPIKeyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regeneratescopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DeleteScopedAPIKeyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletescopedapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ExchangeAPIKeyTokenGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangeapikeytokengoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`CreateGroupGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/creategroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListGroupsGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetGroupGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getgroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateGroupGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updategroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DeleteGroupGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletegroupgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`AddGroupUserGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addgroupusergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListGroupUsersGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupusersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RemoveGroupUserGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removegroupusergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`CreateServiceAccountGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountsGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetServiceAccountGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountAPIKeysGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountapikeysgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountAPIKeyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountAPIKeyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RegenerateServiceAccountAPIKeyGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regenerateserviceaccountapikeygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`CreateClusterInviteGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListClusterInvitesGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterinvitesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UpdateClusterInviteGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RevokeClusterInviteGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/revokeclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListClusterOrgsGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterorgsgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetClusterOrgGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`DeleteClusterOrgGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`AddClusterOrgMemberGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addclusterorgmembergoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`InviteClusterOrgMembersGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteclusterorgmembersgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`SuspendClusterOrgGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/suspendclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`UnsuspendClusterOrgGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/unsuspendclusterorggoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RequestOwnerKeyRecoveryGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/requestownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ListOwnerKeyRecoveriesGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listownerkeyrecoveriesgoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetOwnerKeyRecoveryGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ApproveOwnerKeyRecoveryGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/approveownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`RejectOwnerKeyRecoveryGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/rejectownerkeyrecoverygoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`GetClusterInviteInfoGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterinviteinfogoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteGoneError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinvitegoneerror.py): Gone. Status code `410`. Applicable to 1 of 678 methods.*
* [`ExchangeSessionTokenRequestEntityTooLargeError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangesessiontokenrequestentitytoolargeerror.py): Request body exceeds the endpoint's 4 KiB limit. Status code `413`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationRequestEntityTooLargeError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationrequestentitytoolargeerror.py): Request or merged metadata exceeds 64 KiB. Status code `413`. Applicable to 1 of 678 methods.*
* [`ExchangeSessionTokenTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangesessiontokentoomanyrequestserror.py): Per-session or per-user mint rate exceeded. Status code `429`. Applicable to 1 of 678 methods.*
* [`AddOrgMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListOrgMembersTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgmemberstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListOrganizationInvitationHistoryTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorganizationinvitationhistorytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`InviteOrgMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateOrgMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RemoveOrgMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListOrgRolesTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listorgrolestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`CreateOrgRoleTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createorgroletoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRoleTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgroletoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DeleteOrgRoleTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteorgroletoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`SetOrgMemberRolesTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/setorgmemberrolestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetOrgMeTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgmetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetSsoPolicyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getssopolicytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateSsoPolicyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatessopolicytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetOrgQuotaTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgquotatoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateOrgQuotaTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgquotatoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetOrgRateLimitTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgratelimittoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateOrgRateLimitTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgratelimittoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetOrgInboundRulesTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorginboundrulestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateOrgInboundRulesTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorginboundrulestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetOrgServicedByTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgservicedbytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateOrgServicedByTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorgservicedbytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetNetworkPolicyAccessTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getnetworkpolicyaccesstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`CreateTeamTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListTeamsTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetTeamTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateTeamTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DeleteTeamTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteteamtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`AddTeamMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addteammembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListTeamMembersTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteammemberstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateTeamMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateteammembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RemoveTeamMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removeteammembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`AttachTeamGroupTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/attachteamgrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListTeamGroupsTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listteamgroupstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DetachTeamGroupTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/detachteamgrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`CreateScopedAPIKeyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createscopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListScopedAPIKeysTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listscopedapikeystoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateScopedAPIKeyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updatescopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RegenerateScopedAPIKeyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regeneratescopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DeleteScopedAPIKeyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletescopedapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ExchangeAPIKeyTokenTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangeapikeytokentoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`CreateGroupTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/creategrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListGroupsTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetGroupTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getgrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateGroupTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updategrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DeleteGroupTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deletegrouptoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`AddGroupUserTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addgroupusertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListGroupUsersTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listgroupuserstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RemoveGroupUserTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/removegroupusertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`CreateServiceAccountTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountsTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetServiceAccountTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccounttoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListServiceAccountAPIKeysTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listserviceaccountapikeystoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateServiceAccountAPIKeyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateserviceaccountapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DeleteServiceAccountAPIKeyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteserviceaccountapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RegenerateServiceAccountAPIKeyTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/regenerateserviceaccountapikeytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`CreateClusterInviteTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListClusterInvitesTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterinvitestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UpdateClusterInviteTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RevokeClusterInviteTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/revokeclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListClusterOrgsTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listclusterorgstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetClusterOrgTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`DeleteClusterOrgTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/deleteclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`AddClusterOrgMemberTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/addclusterorgmembertoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`InviteClusterOrgMembersTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/inviteclusterorgmemberstoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`SuspendClusterOrgTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/suspendclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`UnsuspendClusterOrgTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/unsuspendclusterorgtoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RequestOwnerKeyRecoveryTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/requestownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ListOwnerKeyRecoveriesTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/listownerkeyrecoveriestoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetOwnerKeyRecoveryTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ApproveOwnerKeyRecoveryTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/approveownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`RejectOwnerKeyRecoveryTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/rejectownerkeyrecoverytoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`GetClusterInviteInfoTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getclusterinviteinfotoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteTooManyRequestsError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinvitetoomanyrequestserror.py): Rate limited. Status code `429`. Applicable to 1 of 678 methods.*
* [`ExchangeSessionTokenInternalServerError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/exchangesessiontokeninternalservererror.py): Internal server error. Status code `500`. Applicable to 1 of 678 methods.*
* [`GetFileContentInternalServerError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getfilecontentinternalservererror.py): Internal server error. Status code `500`. Applicable to 1 of 678 methods.*
* [`GetOrgByIDInternalServerError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getorgbyidinternalservererror.py): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 678 methods.*
* [`UpdateOrganizationInternalServerError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/updateorganizationinternalservererror.py): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 678 methods.*
* [`GetJwtFromKeyInternalServerError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/getjwtfromkeyinternalservererror.py): Internal server error. Status code `500`. Applicable to 1 of 678 methods.*
* [`CreateClusterOrgServiceUnavailableError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/createclusterorgserviceunavailableerror.py): Default guardrails could not be confirmed; no organization was created. Status code `503`. Applicable to 1 of 678 methods.*
* [`AcceptClusterInviteServiceUnavailableError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/acceptclusterinviteserviceunavailableerror.py): The invitation spend limit could not be confirmed. The organization and invitation claim were rolled back; retry acceptance. Status code `503`. Applicable to 1 of 678 methods.*
* [`ResponseValidationError`](https://github.com/MeetKai/mka1-sdks/blob/main/python/./src/meetkai_mka1/errors/responsevalidationerror.py): Type mismatch between the response data and the expected Pydantic model. Provides access to the Pydantic validation error via the `cause` attribute.

</details>

\* Check [the method documentation](https://github.com/MeetKai/mka1-sdks/blob/main/python/#available-resources-and-operations) to see if the error is applicable.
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
