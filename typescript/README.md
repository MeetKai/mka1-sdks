# MKA1 TypeScript SDK

Official TypeScript SDK for the MKA1 API.

Use `@meetkai/mka1` to call MKA1 from Node.js, browsers, React apps, and agent tooling. The SDK includes typed clients for responses, agents, files, vector stores, evals, usage, model registry operations, guardrails, sandbox APIs, and more.

Full product and API documentation lives at [docs.mka1.com](https://docs.mka1.com).

## Install

```bash
npm add @meetkai/mka1
```

```bash
pnpm add @meetkai/mka1
```

```bash
bun add @meetkai/mka1
```

```bash
yarn add @meetkai/mka1
```

The package ships both ESM and CommonJS builds. For supported runtimes, see [RUNTIMES.md](RUNTIMES.md).

## Quick Start

```typescript
import { SDK } from "@meetkai/mka1";

const mka1 = new SDK({
  bearerAuth: process.env.MKA1_API_KEY,
});

const models = await mka1.llm.models.list({});

console.log(models.data.map((model) => model.id));
```

Most write APIs use the same client:

```typescript
import { SDK } from "@meetkai/mka1";

const mka1 = new SDK({
  bearerAuth: process.env.MKA1_API_KEY,
});

const response = await mka1.llm.responses.create({
  responsesCreateRequest: {
    model: "<MODEL_ID>",
    input: "Summarize the latest MKA1 eval run.",
  },
});

console.log(response);
```

## Authentication

Pass an MKA1 API key or bearer token when constructing the client:

```typescript
const mka1 = new SDK({
  bearerAuth: process.env.MKA1_API_KEY,
});
```

You can also provide an async token resolver:

```typescript
const mka1 = new SDK({
  bearerAuth: async () => refreshMka1Token(),
});
```

For account setup, API keys, and endpoint-specific examples, see [docs.mka1.com](https://docs.mka1.com).

## Common Entry Points

```typescript
mka1.llm.responses
mka1.llm.conversations
mka1.llm.files
mka1.llm.vectorStores
mka1.llm.evals
mka1.llm.models
mka1.llm.usage
mka1.agents
mka1.agentRuns
mka1.sandbox
```

The generated method reference below lists every resource and operation included in this SDK.

## React Query

React hooks are available from `@meetkai/mka1/react-query`. Install the optional peer dependencies only if you plan to use those hooks:

```bash
npm add @tanstack/react-query react react-dom
```

See [REACT_QUERY.md](REACT_QUERY.md) for provider setup, suspense hooks, invalidation helpers, and mutation examples.

## MCP Server

This package also exposes the MKA1 API as an installable Model Context Protocol server.

Node.js v20 or newer is required for the MCP server.

```json
{
  "mcpServers": {
    "mka1": {
      "command": "npx",
      "args": [
        "-y",
        "--package",
        "@meetkai/mka1",
        "--",
        "mcp",
        "start",
        "--bearer-auth",
        "..."
      ]
    }
  }
}
```

For available server flags:

```bash
npx -y --package @meetkai/mka1 -- mcp start --help
```

<!-- Start Summary [summary] -->
## Summary

MKA1 API: The MKA1 API is a RESTful API that provides access to the MKA1 platform. Learn how to get started with the API and the TypeScript SDK [here](https://mka1.apidocumentation.com/guides/getting-started).
<!-- End Summary [summary] -->

<!-- Start Table of Contents [toc] -->
## Table of Contents
<!-- $toc-max-depth=2 -->
* [MKA1 TypeScript SDK](#mka1-typescript-sdk)
  * [Install](#install)
  * [Quick Start](#quick-start)
  * [Authentication](#authentication)
  * [Common Entry Points](#common-entry-points)
  * [React Query](#react-query)
  * [MCP Server](#mcp-server)
  * [SDK Installation](#sdk-installation)
  * [Requirements](#requirements)
  * [SDK Example Usage](#sdk-example-usage)
  * [Authentication](#authentication-1)
  * [Available Resources and Operations](#available-resources-and-operations)
  * [Standalone functions](#standalone-functions)
  * [React hooks with TanStack Query](#react-hooks-with-tanstack-query)
  * [Server-sent event streaming](#server-sent-event-streaming)
  * [File uploads](#file-uploads)
  * [Retries](#retries)
  * [Error Handling](#error-handling)
  * [Server Selection](#server-selection)
  * [Custom HTTP Client](#custom-http-client)
  * [Debugging](#debugging)
  * [Versioning](#versioning)
  * [Generated Code](#generated-code)

<!-- End Table of Contents [toc] -->

<!-- Start SDK Installation [installation] -->
## SDK Installation

> [!TIP]
> To finish publishing your SDK to npm and others you must [run your first generation action](https://www.speakeasy.com/docs/github-setup#step-by-step-guide).


The SDK can be installed with either [npm](https://www.npmjs.com/), [pnpm](https://pnpm.io/), [bun](https://bun.sh/) or [yarn](https://classic.yarnpkg.com/en/) package managers.

### NPM

```bash
npm add git+https://github.com/MeetKai/mka1-sdks.git?subdir=typescript
# Install optional peer dependencies if you plan to use React hooks
npm add @tanstack/react-query react react-dom
```

### PNPM

```bash
pnpm add https://github.com/MeetKai/mka1-sdks#path:typescript
# Install optional peer dependencies if you plan to use React hooks
pnpm add @tanstack/react-query react react-dom
```

### Bun

```bash
bun add https://github.com/MeetKai/mka1-sdks
# Install optional peer dependencies if you plan to use React hooks
bun add @tanstack/react-query react react-dom
```

### Yarn

```bash
yarn add https://github.com/MeetKai/mka1-sdks
# Install optional peer dependencies if you plan to use React hooks
yarn add @tanstack/react-query react react-dom
```

> [!NOTE]
> This package is published with CommonJS and ES Modules (ESM) support.


### Model Context Protocol (MCP) Server

This SDK is also an installable MCP server where the various SDK methods are
exposed as tools that can be invoked by AI applications.

> Node.js v20 or greater is required to run the MCP server from npm.

<details>
<summary>Claude installation steps</summary>

Add the following server definition to your `claude_desktop_config.json` file:

```json
{
  "mcpServers": {
    "SDK": {
      "command": "npx",
      "args": [
        "-y", "--package", "@meetkai/mka1",
        "--",
        "mcp", "start",
        "--bearer-auth", "...",
        "--app-id", "..."
      ]
    }
  }
}
```

</details>

<details>
<summary>Cursor installation steps</summary>

Create a `.cursor/mcp.json` file in your project root with the following content:

```json
{
  "mcpServers": {
    "SDK": {
      "command": "npx",
      "args": [
        "-y", "--package", "@meetkai/mka1",
        "--",
        "mcp", "start",
        "--bearer-auth", "...",
        "--app-id", "..."
      ]
    }
  }
}
```

</details>

You can also run MCP servers as a standalone binary with no additional dependencies. You must pull these binaries from available Github releases:

```bash
curl -L -o mcp-server \
    https://github.com/{org}/{repo}/releases/download/{tag}/mcp-server-bun-darwin-arm64 && \
chmod +x mcp-server
```

If the repo is a private repo you must add your Github PAT to download a release `-H "Authorization: Bearer {GITHUB_PAT}"`.


```json
{
  "mcpServers": {
    "Todos": {
      "command": "./DOWNLOAD/PATH/mcp-server",
      "args": [
        "start"
      ]
    }
  }
}
```

For a full list of server arguments, run:

```sh
npx -y --package @meetkai/mka1 -- mcp start --help
```
<!-- End SDK Installation [installation] -->

<!-- Start Requirements [requirements] -->
## Requirements

For supported JavaScript runtimes, please consult [RUNTIMES.md](RUNTIMES.md).

### Lazy operation loading in Node.js

The `/node` entry point and its lazy SDK classes are generated for every SDK. No `gen.yaml` flag is needed; Node.js applications opt in to loading operation functions on first use by changing their import:

```typescript
import { SDK } from "@meetkai/mka1/node";

const sdk = new SDK();
```

The `/node` entry point keeps the same method signatures, pagination behaviour, and response helpers. Operation modules load through dynamic imports when a method is called. Models and error classes are shared with the standard entry points, rather than bundled into separate copies.

The standard package entry point and SDK subpaths retain their static imports. Keep using those entry points in browser bundles, including IIFE and UMD builds, to avoid dynamic-import chunks. Custom root exports may still load additional modules.

The Node SDK classes live in `src/sdk/*.lazy.ts`. Custom code regions in the standard SDK classes are not copied to these classes; apply any required customisations to their separate regions. Accept-header enums have the same values, but their enum objects are specific to each entry point.

Generated model schemas are constructed synchronously and cached on first use with either entry point. Importing a model does not construct its schema; parsing or inspecting a schema does. This does not require changing the configured Zod version.

`Object.freeze`, `Object.seal`, and `Object.preventExtensions` construct the schema and apply to the cached Zod object. Zod's own restrictions on frozen schemas still apply, including methods that install properties on first access.
<!-- End Requirements [requirements] -->

<!-- Start SDK Example Usage [usage] -->
## SDK Example Usage

### Example

```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.audit.getRequestTrace({
    requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12",
  });

  console.log(result);
}

run();

```
<!-- End SDK Example Usage [usage] -->

<!-- Start Authentication [security] -->
## Authentication

### Per-Client Security Schemes

This SDK supports the following security scheme globally:

| Name         | Type | Scheme      |
| ------------ | ---- | ----------- |
| `bearerAuth` | http | HTTP Bearer |

To authenticate with the API the `bearerAuth` parameter must be set when initializing the SDK client instance. For example:
```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.audit.getRequestTrace({
    requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12",
  });

  console.log(result);
}

run();

```

### Per-Operation Security Schemes

Some operations in this SDK require the security scheme to be specified at the request level. For example:
```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK();

async function run() {
  const result = await sdk.auth.orgs.addMember({}, {
    orgId: "<id>",
    requestBody: {
      email: "Juwan_Gleichner@gmail.com",
    },
  });

  console.log(result);
}

run();

```
<!-- End Authentication [security] -->

## Available Resources and Operations

The per-operation reference, with request and response shapes and examples for every SDK, is at [docs.mka1.com/api-reference](https://docs.mka1.com/api-reference).

<!-- No Available Resources and Operations [operations] -->

## Standalone functions

Every SDK method is also available as a standalone function under `@meetkai/mka1/funcs`. These are ideal for browsers, serverless runtimes, and other bundle-size-sensitive environments: unused functions are tree-shaken away. See [FUNCTIONS.md](./FUNCTIONS.md) for the pattern, and the [API reference](https://docs.mka1.com/api-reference) for the per-operation signatures.

<!-- No Standalone functions [standalone-funcs] -->

## React hooks with TanStack Query

Every SDK method has a matching React hook built on [TanStack Query](https://tanstack.com/query/latest) under `@meetkai/mka1/react-query`. See [REACT_QUERY.md](./REACT_QUERY.md) for setup, caching, and invalidation, and the [API reference](https://docs.mka1.com/api-reference) for the per-operation hooks.

<!-- No React hooks with TanStack Query [react-query] -->

<!-- Start Server-sent event streaming [eventstream] -->
## Server-sent event streaming

[Server-sent events][mdn-sse] are used to stream content from certain
operations. These operations will expose the stream as an async iterable that
can be consumed using a [`for await...of`][mdn-for-await-of] loop. The loop will
terminate when the server no longer has any events to send and closes the
underlying connection.

```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.responses.create({
    responsesCreateRequest: {
      model: "meetkai:functionary-urdu-mini-pak",
      input: "What is the capital of France?",
    },
  });

  console.log(result);
}

run();

```

[mdn-sse]: https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events
[mdn-for-await-of]: https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/for-await...of
<!-- End Server-sent event streaming [eventstream] -->

<!-- Start File uploads [file-upload] -->
## File uploads

Certain SDK methods accept files as part of a multi-part request. It is possible and typically recommended to upload files as a stream rather than reading the entire contents into memory. This avoids excessive memory consumption and potentially crashing with out-of-memory errors when working with very large files. The following example demonstrates how to attach a file stream to a request.

> [!TIP]
>
> Depending on your JavaScript runtime, there are convenient utilities that return a handle to a file without reading the entire contents into memory:
>
> - **Node.js v20+:** Since v20, Node.js comes with a native `openAsBlob` function in [`node:fs`](https://nodejs.org/docs/latest-v20.x/api/fs.html#fsopenasblobpath-options).
> - **Bun:** The native [`Bun.file`](https://bun.sh/docs/api/file-io#reading-files-bun-file) function produces a file handle that can be used for streaming file uploads.
> - **Browsers:** All supported browsers return an instance to a [`File`](https://developer.mozilla.org/en-US/docs/Web/API/File) when reading the value from an `<input type="file">` element.
> - **Node.js v18:** A file stream can be created using the `fileFrom` helper from [`fetch-blob/from.js`](https://www.npmjs.com/package/fetch-blob).

```typescript
import { SDK } from "@meetkai/mka1";
import { openAsBlob } from "node:fs";

const sdk = new SDK({
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.audio.transcribe({
    requestBody: {
      file: await openAsBlob("example.file"),
      model: "auto",
      language: "en",
    },
  });

  console.log(result);
}

run();

```
<!-- End File uploads [file-upload] -->

<!-- Start Retries [retries] -->
## Retries

Some of the endpoints in this SDK support retries.  If you use the SDK without any configuration, it will fall back to the default retry strategy provided by the API.  However, the default retry strategy can be overridden on a per-operation basis, or across the entire SDK.

To change the default retry strategy for a single API call, simply provide a retryConfig object to the call:
```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.audit.getRequestTrace({
    requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12",
  }, {
    retries: {
      strategy: "backoff",
      backoff: {
        initialInterval: 1,
        maxInterval: 50,
        exponent: 1.1,
        maxElapsedTime: 100,
      },
      retryConnectionErrors: false,
    },
  });

  console.log(result);
}

run();

```

If you'd like to override the default retry strategy for all operations that support retries, you can provide a retryConfig at SDK initialization:
```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({
  retryConfig: {
    strategy: "backoff",
    backoff: {
      initialInterval: 1,
      maxInterval: 50,
      exponent: 1.1,
      maxElapsedTime: 100,
    },
    retryConnectionErrors: false,
  },
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.audit.getRequestTrace({
    requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12",
  });

  console.log(result);
}

run();

```
<!-- End Retries [retries] -->

<!-- Start Error Handling [errors] -->
## Error Handling

[`SDKError`](./src/models/errors/sdkerror.ts) is the base class for all HTTP error responses. It has the following properties:

| Property            | Type       | Description                                                                             |
| ------------------- | ---------- | --------------------------------------------------------------------------------------- |
| `error.message`     | `string`   | Error message                                                                           |
| `error.statusCode`  | `number`   | HTTP response status code eg `404`                                                      |
| `error.headers`     | `Headers`  | HTTP response headers                                                                   |
| `error.body`        | `string`   | HTTP body. Can be empty string if no body is returned.                                  |
| `error.rawResponse` | `Response` | Raw HTTP response                                                                       |
| `error.data$`       |            | Optional. Some errors may contain structured data. [See Error Classes](#error-classes). |

### Example
```typescript
import { SDK } from "@meetkai/mka1";
import * as errors from "@meetkai/mka1/models/errors";

const sdk = new SDK({
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  try {
    const result = await sdk.llm.files.content({
      fileId: "file-abc123",
    });

    console.log(result);
  } catch (error) {
    // The base class for HTTP error responses
    if (error instanceof errors.SDKError) {
      console.log(error.message);
      console.log(error.statusCode);
      console.log(error.body);
      console.log(error.headers);

      // Depending on the method different errors may be thrown
      if (error instanceof errors.GetFileContentResponseBody) {
        console.log(error.data$.error); // errors.GetFileContentLlmFilesResponse400Error
      }
    }
  }
}

run();

```

### Error Classes
**Primary error:**
* [`SDKError`](./src/models/errors/sdkerror.ts): The base class for HTTP error responses.

<details><summary>Less common errors (888)</summary>

<br />

**Network errors:**
* [`ConnectionError`](./src/models/errors/httpclienterrors.ts): HTTP client was unable to make a request to a server.
* [`RequestTimeoutError`](./src/models/errors/httpclienterrors.ts): HTTP request timed out due to an AbortSignal signal.
* [`RequestAbortedError`](./src/models/errors/httpclienterrors.ts): HTTP request was aborted by the client.
* [`InvalidRequestError`](./src/models/errors/httpclienterrors.ts): Any input used to create a request is invalid.
* [`UnexpectedClientError`](./src/models/errors/httpclienterrors.ts): Unrecognised or unexpected error.


**Inherit from [`SDKError`](./src/models/errors/sdkerror.ts)**:
* [`ErrorEnvelope`](./src/models/errors/errorenvelope.ts): Applicable to 61 of 768 methods.*
* [`HTTPValidationError`](./src/models/errors/httpvalidationerror.ts): Validation Error. Status code `422`. Applicable to 57 of 768 methods.*
* [`FeatureFlagError`](./src/models/errors/featureflagerror.ts): The request is malformed or fails validation. Applicable to 22 of 768 methods.*
* [`AuditApiError`](./src/models/errors/auditapierror.ts): Applicable to 19 of 768 methods.*
* [`AnalyticsError`](./src/models/errors/analyticserror.ts): Request failed. Applicable to 12 of 768 methods.*
* [`GdprProblem`](./src/models/errors/gdprproblem.ts): The organization's ID cannot be exported, or scope is not cluster or was passed with orgId. Applicable to 9 of 768 methods.*
* [`SupportApiError`](./src/models/errors/supportapierror.ts): Applicable to 8 of 768 methods.*
* [`RepoError`](./src/models/errors/repoerror.ts): The uniform error envelope. `error` is a stable machine-readable code and `correlation_id` identifies the request in logs. A single valid `X-Correlation-ID` is preserved. The service generates an ID when the header is missing or invalid. Applicable to 7 of 768 methods.*
* [`ExchangeSessionTokenResponseBody`](./src/models/errors/exchangesessiontokenresponsebody.ts): Invalid request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetFileContentResponseBody`](./src/models/errors/getfilecontentresponsebody.ts): Invalid request - File ID is required. Status code `400`. Applicable to 1 of 768 methods.*
* [`AddOrgMemberResponseBody`](./src/models/errors/addorgmemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrgMembersResponseBody`](./src/models/errors/listorgmembersresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrganizationInvitationHistoryResponseBody`](./src/models/errors/listorganizationinvitationhistoryresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`InviteOrgMemberResponseBody`](./src/models/errors/inviteorgmemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgMemberResponseBody`](./src/models/errors/updateorgmemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RemoveOrgMemberResponseBody`](./src/models/errors/removeorgmemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrgRolesResponseBody`](./src/models/errors/listorgrolesresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateOrgRoleResponseBody`](./src/models/errors/createorgroleresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsResponseBody`](./src/models/errors/listorgroleversionsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionResponseBody`](./src/models/errors/restoreorgroleversionresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsResponseBody`](./src/models/errors/listorginboundrulesversionsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionResponseBody`](./src/models/errors/restoreorginboundrulesversionresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRoleResponseBody`](./src/models/errors/updateorgroleresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteOrgRoleResponseBody`](./src/models/errors/deleteorgroleresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`SetOrgMemberRolesResponseBody`](./src/models/errors/setorgmemberrolesresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgMeResponseBody`](./src/models/errors/getorgmeresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListSsoProvidersResponseBody`](./src/models/errors/listssoprovidersresponsebody.ts): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetSsoProviderResponseBody`](./src/models/errors/getssoproviderresponsebody.ts): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderResponseBody`](./src/models/errors/registerssoproviderresponsebody.ts): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateSsoProviderCredentialsResponseBody`](./src/models/errors/updatessoprovidercredentialsresponsebody.ts): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteSsoProviderResponseBody`](./src/models/errors/deletessoproviderresponsebody.ts): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
* [`RequestSsoDomainVerificationResponseBody`](./src/models/errors/requestssodomainverificationresponsebody.ts): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainResponseBody`](./src/models/errors/verifyssodomainresponsebody.ts): Invalid request. `INVALID_SSO_CONFIGURATION` names the broken rule in `message`. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetSsoPolicyResponseBody`](./src/models/errors/getssopolicyresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateSsoPolicyResponseBody`](./src/models/errors/updatessopolicyresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdResponseBody`](./src/models/errors/getorgbyidresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationResponseBody`](./src/models/errors/updateorganizationresponsebody.ts): Invalid JSON or metadata patch. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgQuotaResponseBody`](./src/models/errors/getorgquotaresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgQuotaResponseBody`](./src/models/errors/updateorgquotaresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgRateLimitResponseBody`](./src/models/errors/getorgratelimitresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRateLimitResponseBody`](./src/models/errors/updateorgratelimitresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgInboundRulesResponseBody`](./src/models/errors/getorginboundrulesresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgInboundRulesResponseBody`](./src/models/errors/updateorginboundrulesresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgEndUserIdentityResponseBody`](./src/models/errors/getorgenduseridentityresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgEndUserIdentityResponseBody`](./src/models/errors/updateorgenduseridentityresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgServicedByResponseBody`](./src/models/errors/getorgservicedbyresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgServicedByResponseBody`](./src/models/errors/updateorgservicedbyresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgScimResponseBody`](./src/models/errors/getorgscimresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimResponseBody`](./src/models/errors/connectorgscimresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsResponseBody`](./src/models/errors/updateorgscimmappingsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimResponseBody`](./src/models/errors/disconnectorgscimresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenResponseBody`](./src/models/errors/createorgscimtokenresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenResponseBody`](./src/models/errors/revokeorgscimtokenresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetNetworkPolicyAccessResponseBody`](./src/models/errors/getnetworkpolicyaccessresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateTeamResponseBody`](./src/models/errors/createteamresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListTeamsResponseBody`](./src/models/errors/listteamsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetTeamResponseBody`](./src/models/errors/getteamresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateTeamResponseBody`](./src/models/errors/updateteamresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteTeamResponseBody`](./src/models/errors/deleteteamresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`AddTeamMemberResponseBody`](./src/models/errors/addteammemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListTeamMembersResponseBody`](./src/models/errors/listteammembersresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateTeamMemberResponseBody`](./src/models/errors/updateteammemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RemoveTeamMemberResponseBody`](./src/models/errors/removeteammemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`AttachTeamGroupResponseBody`](./src/models/errors/attachteamgroupresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListTeamGroupsResponseBody`](./src/models/errors/listteamgroupsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DetachTeamGroupResponseBody`](./src/models/errors/detachteamgroupresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateScopedApiKeyResponseBody`](./src/models/errors/createscopedapikeyresponsebody.ts): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListScopedApiKeysResponseBody`](./src/models/errors/listscopedapikeysresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateScopedApiKeyResponseBody`](./src/models/errors/updatescopedapikeyresponsebody.ts): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
* [`RegenerateScopedApiKeyResponseBody`](./src/models/errors/regeneratescopedapikeyresponsebody.ts): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteScopedApiKeyResponseBody`](./src/models/errors/deletescopedapikeyresponsebody.ts): Bad request. Schema validation failures include field-level details. Status code `400`. Applicable to 1 of 768 methods.*
* [`ExchangeApiKeyTokenResponseBody`](./src/models/errors/exchangeapikeytokenresponsebody.ts): Invalid JSON or request fields. Each detail identifies the invalid field. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetJwtFromKeyResponseBody`](./src/models/errors/getjwtfromkeyresponsebody.ts): Invalid JSON or request fields. Each detail identifies the invalid field. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateGroupResponseBody`](./src/models/errors/creategroupresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListGroupsResponseBody`](./src/models/errors/listgroupsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetGroupResponseBody`](./src/models/errors/getgroupresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateGroupResponseBody`](./src/models/errors/updategroupresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteGroupResponseBody`](./src/models/errors/deletegroupresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`AddGroupUserResponseBody`](./src/models/errors/addgroupuserresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListGroupUsersResponseBody`](./src/models/errors/listgroupusersresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RemoveGroupUserResponseBody`](./src/models/errors/removegroupuserresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateServiceAccountResponseBody`](./src/models/errors/createserviceaccountresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountsResponseBody`](./src/models/errors/listserviceaccountsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountResponseBody`](./src/models/errors/updateserviceaccountresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetServiceAccountResponseBody`](./src/models/errors/getserviceaccountresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountResponseBody`](./src/models/errors/deleteserviceaccountresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountApiKeysResponseBody`](./src/models/errors/listserviceaccountapikeysresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountApiKeyResponseBody`](./src/models/errors/updateserviceaccountapikeyresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountApiKeyResponseBody`](./src/models/errors/deleteserviceaccountapikeyresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RegenerateServiceAccountApiKeyResponseBody`](./src/models/errors/regenerateserviceaccountapikeyresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrgAppsResponseBody`](./src/models/errors/listorgappsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RegisterOrgAppResponseBody`](./src/models/errors/registerorgappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOrgAppResponseBody`](./src/models/errors/getorgappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateOrgAppResponseBody`](./src/models/errors/updateorgappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteOrgAppResponseBody`](./src/models/errors/deleteorgappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`SubmitOrgAppResponseBody`](./src/models/errors/submitorgappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RotateOrgAppSecretResponseBody`](./src/models/errors/rotateorgappsecretresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrgAppCatalogResponseBody`](./src/models/errors/listorgappcatalogresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOrgAppSubscriptionsResponseBody`](./src/models/errors/listorgappsubscriptionsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`AddOrgAppResponseBody`](./src/models/errors/addorgappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RemoveOrgAppResponseBody`](./src/models/errors/removeorgappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateClusterInviteResponseBody`](./src/models/errors/createclusterinviteresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListClusterInvitesResponseBody`](./src/models/errors/listclusterinvitesresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateClusterInviteResponseBody`](./src/models/errors/updateclusterinviteresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RevokeClusterInviteResponseBody`](./src/models/errors/revokeclusterinviteresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgDefaultsResponseBody`](./src/models/errors/getclusterorgdefaultsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UpdateClusterOrgDefaultsResponseBody`](./src/models/errors/updateclusterorgdefaultsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgResponseBody`](./src/models/errors/createclusterorgresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListClusterOrgsResponseBody`](./src/models/errors/listclusterorgsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgResponseBody`](./src/models/errors/getclusterorgresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteClusterOrgResponseBody`](./src/models/errors/deleteclusterorgresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`AddClusterOrgMemberResponseBody`](./src/models/errors/addclusterorgmemberresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`InviteClusterOrgMembersResponseBody`](./src/models/errors/inviteclusterorgmembersresponsebody.ts): Invalid body or batch size. Status code `400`. Applicable to 1 of 768 methods.*
* [`SuspendClusterOrgResponseBody`](./src/models/errors/suspendclusterorgresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterOrgResponseBody`](./src/models/errors/unsuspendclusterorgresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RequestOwnerKeyRecoveryResponseBody`](./src/models/errors/requestownerkeyrecoveryresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListOwnerKeyRecoveriesResponseBody`](./src/models/errors/listownerkeyrecoveriesresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetOwnerKeyRecoveryResponseBody`](./src/models/errors/getownerkeyrecoveryresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ApproveOwnerKeyRecoveryResponseBody`](./src/models/errors/approveownerkeyrecoveryresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RejectOwnerKeyRecoveryResponseBody`](./src/models/errors/rejectownerkeyrecoveryresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ListClusterAppsResponseBody`](./src/models/errors/listclusterappsresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetClusterAppResponseBody`](./src/models/errors/getclusterappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`ApproveClusterAppResponseBody`](./src/models/errors/approveclusterappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`RejectClusterAppResponseBody`](./src/models/errors/rejectclusterappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`SuspendClusterAppResponseBody`](./src/models/errors/suspendclusterappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterAppResponseBody`](./src/models/errors/unsuspendclusterappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`DeleteClusterAppResponseBody`](./src/models/errors/deleteclusterappresponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetClusterInviteInfoResponseBody`](./src/models/errors/getclusterinviteinforesponsebody.ts): Bad request. Status code `400`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteResponseBody`](./src/models/errors/acceptclusterinviteresponsebody.ts): Bad request. `code: "reserved_org_slug"` distinguishes a slug that nobody may hold from the 409 returned when another org already holds it. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetMemberModelAccessResponseBody`](./src/models/errors/getmembermodelaccessresponsebody.ts): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
* [`SetMemberModelAccessResponseBody`](./src/models/errors/setmembermodelaccessresponsebody.ts): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetTeamModelAccessResponseBody`](./src/models/errors/getteammodelaccessresponsebody.ts): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
* [`SetTeamModelAccessResponseBody`](./src/models/errors/setteammodelaccessresponsebody.ts): Invalid policy. Status code `400`. Applicable to 1 of 768 methods.*
* [`GetPendingInvitationResponseBody`](./src/models/errors/getpendinginvitationresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ExchangeSessionTokenSessionResponseBody`](./src/models/errors/exchangesessiontokensessionresponsebody.ts): Missing, invalid, revoked or expiring session. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetFileContentLlmFilesResponseBody`](./src/models/errors/getfilecontentllmfilesresponsebody.ts): Unauthorized - Invalid or missing authentication. Status code `401`. Applicable to 1 of 768 methods.*
* [`AddOrgMemberAuthOrgsResponseBody`](./src/models/errors/addorgmemberauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrgMembersAuthOrgsResponseBody`](./src/models/errors/listorgmembersauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrganizationInvitationHistoryAuthOrgsResponseBody`](./src/models/errors/listorganizationinvitationhistoryauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`InviteOrgMemberAuthOrgsResponseBody`](./src/models/errors/inviteorgmemberauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgMemberAuthOrgsResponseBody`](./src/models/errors/updateorgmemberauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RemoveOrgMemberAuthOrgsResponseBody`](./src/models/errors/removeorgmemberauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrgRolesAuthOrgsResponseBody`](./src/models/errors/listorgrolesauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateOrgRoleAuthOrgsResponseBody`](./src/models/errors/createorgroleauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsAuthOrgsResponseBody`](./src/models/errors/listorgroleversionsauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionAuthOrgsResponseBody`](./src/models/errors/restoreorgroleversionauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsAuthOrgsResponseBody`](./src/models/errors/listorginboundrulesversionsauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionAuthOrgsResponseBody`](./src/models/errors/restoreorginboundrulesversionauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRoleAuthOrgsResponseBody`](./src/models/errors/updateorgroleauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteOrgRoleAuthOrgsResponseBody`](./src/models/errors/deleteorgroleauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`SetOrgMemberRolesAuthOrgsResponseBody`](./src/models/errors/setorgmemberrolesauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgMeAuthOrgsResponseBody`](./src/models/errors/getorgmeauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListSsoProvidersAuthOrgsResponseBody`](./src/models/errors/listssoprovidersauthorgsresponsebody.ts): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetSsoProviderAuthOrgsResponseBody`](./src/models/errors/getssoproviderauthorgsresponsebody.ts): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderAuthOrgsResponseBody`](./src/models/errors/registerssoproviderauthorgsresponsebody.ts): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateSsoProviderCredentialsAuthOrgsResponseBody`](./src/models/errors/updatessoprovidercredentialsauthorgsresponsebody.ts): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteSsoProviderAuthOrgsResponseBody`](./src/models/errors/deletessoproviderauthorgsresponsebody.ts): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
* [`RequestSsoDomainVerificationAuthOrgsResponseBody`](./src/models/errors/requestssodomainverificationauthorgsresponsebody.ts): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainAuthOrgsResponseBody`](./src/models/errors/verifyssodomainauthorgsresponsebody.ts): No live browser session. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetSsoPolicyAuthOrgsResponseBody`](./src/models/errors/getssopolicyauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateSsoPolicyAuthOrgsResponseBody`](./src/models/errors/updatessopolicyauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdAuthOrgsResponseBody`](./src/models/errors/getorgbyidauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponseBody`](./src/models/errors/updateorganizationauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgQuotaAuthOrgsResponseBody`](./src/models/errors/getorgquotaauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgQuotaAuthOrgsResponseBody`](./src/models/errors/updateorgquotaauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgRateLimitAuthOrgsResponseBody`](./src/models/errors/getorgratelimitauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRateLimitAuthOrgsResponseBody`](./src/models/errors/updateorgratelimitauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgInboundRulesAuthOrgsResponseBody`](./src/models/errors/getorginboundrulesauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgInboundRulesAuthOrgsResponseBody`](./src/models/errors/updateorginboundrulesauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgEndUserIdentityAuthOrgsResponseBody`](./src/models/errors/getorgenduseridentityauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgEndUserIdentityAuthOrgsResponseBody`](./src/models/errors/updateorgenduseridentityauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgServicedByAuthOrgsResponseBody`](./src/models/errors/getorgservicedbyauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgServicedByAuthOrgsResponseBody`](./src/models/errors/updateorgservicedbyauthorgsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgScimAuthScimResponseBody`](./src/models/errors/getorgscimauthscimresponsebody.ts): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimAuthScimResponseBody`](./src/models/errors/connectorgscimauthscimresponsebody.ts): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsAuthScimResponseBody`](./src/models/errors/updateorgscimmappingsauthscimresponsebody.ts): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimAuthScimResponseBody`](./src/models/errors/disconnectorgscimauthscimresponsebody.ts): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenAuthScimResponseBody`](./src/models/errors/createorgscimtokenauthscimresponsebody.ts): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenAuthScimResponseBody`](./src/models/errors/revokeorgscimtokenauthscimresponsebody.ts): No live browser session, or the request carries an Authorization or x-api-key header. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetNetworkPolicyAccessAuthTeamsResponseBody`](./src/models/errors/getnetworkpolicyaccessauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateTeamAuthTeamsResponseBody`](./src/models/errors/createteamauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListTeamsAuthTeamsResponseBody`](./src/models/errors/listteamsauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetTeamAuthTeamsResponseBody`](./src/models/errors/getteamauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateTeamAuthTeamsResponseBody`](./src/models/errors/updateteamauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteTeamAuthTeamsResponseBody`](./src/models/errors/deleteteamauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`AddTeamMemberAuthTeamsResponseBody`](./src/models/errors/addteammemberauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListTeamMembersAuthTeamsResponseBody`](./src/models/errors/listteammembersauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateTeamMemberAuthTeamsResponseBody`](./src/models/errors/updateteammemberauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RemoveTeamMemberAuthTeamsResponseBody`](./src/models/errors/removeteammemberauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`AttachTeamGroupAuthTeamsResponseBody`](./src/models/errors/attachteamgroupauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListTeamGroupsAuthTeamsResponseBody`](./src/models/errors/listteamgroupsauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DetachTeamGroupAuthTeamsResponseBody`](./src/models/errors/detachteamgroupauthteamsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateScopedApiKeyAuthApiKeysResponseBody`](./src/models/errors/createscopedapikeyauthapikeysresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListScopedApiKeysAuthApiKeysResponseBody`](./src/models/errors/listscopedapikeysauthapikeysresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateScopedApiKeyAuthApiKeysResponseBody`](./src/models/errors/updatescopedapikeyauthapikeysresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RegenerateScopedApiKeyAuthApiKeysResponseBody`](./src/models/errors/regeneratescopedapikeyauthapikeysresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteScopedApiKeyAuthApiKeysResponseBody`](./src/models/errors/deletescopedapikeyauthapikeysresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ExchangeApiKeyTokenAuthApiKeysResponseBody`](./src/models/errors/exchangeapikeytokenauthapikeysresponsebody.ts): Missing or invalid API key, or requested permissions exceed the key scopes. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetJwtFromKeyAuthApiKeyResponseBody`](./src/models/errors/getjwtfromkeyauthapikeyresponsebody.ts): Missing or invalid API key, or requested permissions exceed the key scopes. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateGroupAuthGroupsResponseBody`](./src/models/errors/creategroupauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListGroupsAuthGroupsResponseBody`](./src/models/errors/listgroupsauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetGroupAuthGroupsResponseBody`](./src/models/errors/getgroupauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateGroupAuthGroupsResponseBody`](./src/models/errors/updategroupauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteGroupAuthGroupsResponseBody`](./src/models/errors/deletegroupauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`AddGroupUserAuthGroupsResponseBody`](./src/models/errors/addgroupuserauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListGroupUsersAuthGroupsResponseBody`](./src/models/errors/listgroupusersauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RemoveGroupUserAuthGroupsResponseBody`](./src/models/errors/removegroupuserauthgroupsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateServiceAccountAuthServiceAccountsResponseBody`](./src/models/errors/createserviceaccountauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountsAuthServiceAccountsResponseBody`](./src/models/errors/listserviceaccountsauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountAuthServiceAccountsResponseBody`](./src/models/errors/updateserviceaccountauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetServiceAccountAuthServiceAccountsResponseBody`](./src/models/errors/getserviceaccountauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountAuthServiceAccountsResponseBody`](./src/models/errors/deleteserviceaccountauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountApiKeysAuthServiceAccountsResponseBody`](./src/models/errors/listserviceaccountapikeysauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountApiKeyAuthServiceAccountsResponseBody`](./src/models/errors/updateserviceaccountapikeyauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountApiKeyAuthServiceAccountsResponseBody`](./src/models/errors/deleteserviceaccountapikeyauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RegenerateServiceAccountApiKeyAuthServiceAccountsResponseBody`](./src/models/errors/regenerateserviceaccountapikeyauthserviceaccountsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrgAppsAuthAppsResponseBody`](./src/models/errors/listorgappsauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RegisterOrgAppAuthAppsResponseBody`](./src/models/errors/registerorgappauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOrgAppAuthAppsResponseBody`](./src/models/errors/getorgappauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateOrgAppAuthAppsResponseBody`](./src/models/errors/updateorgappauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteOrgAppAuthAppsResponseBody`](./src/models/errors/deleteorgappauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`SubmitOrgAppAuthAppsResponseBody`](./src/models/errors/submitorgappauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RotateOrgAppSecretAuthAppsResponseBody`](./src/models/errors/rotateorgappsecretauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrgAppCatalogAuthAppsResponseBody`](./src/models/errors/listorgappcatalogauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOrgAppSubscriptionsAuthAppsResponseBody`](./src/models/errors/listorgappsubscriptionsauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`AddOrgAppAuthAppsResponseBody`](./src/models/errors/addorgappauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RemoveOrgAppAuthAppsResponseBody`](./src/models/errors/removeorgappauthappsresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateClusterInviteAuthClusterResponseBody`](./src/models/errors/createclusterinviteauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListClusterInvitesAuthClusterResponseBody`](./src/models/errors/listclusterinvitesauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateClusterInviteAuthClusterResponseBody`](./src/models/errors/updateclusterinviteauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RevokeClusterInviteAuthClusterResponseBody`](./src/models/errors/revokeclusterinviteauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgDefaultsAuthClusterResponseBody`](./src/models/errors/getclusterorgdefaultsauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UpdateClusterOrgDefaultsAuthClusterResponseBody`](./src/models/errors/updateclusterorgdefaultsauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgAuthClusterResponseBody`](./src/models/errors/createclusterorgauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListClusterOrgsAuthClusterResponseBody`](./src/models/errors/listclusterorgsauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgAuthClusterResponseBody`](./src/models/errors/getclusterorgauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteClusterOrgAuthClusterResponseBody`](./src/models/errors/deleteclusterorgauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`AddClusterOrgMemberAuthClusterResponseBody`](./src/models/errors/addclusterorgmemberauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`InviteClusterOrgMembersAuthClusterResponseBody`](./src/models/errors/inviteclusterorgmembersauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`SuspendClusterOrgAuthClusterResponseBody`](./src/models/errors/suspendclusterorgauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterOrgAuthClusterResponseBody`](./src/models/errors/unsuspendclusterorgauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RequestOwnerKeyRecoveryAuthClusterResponseBody`](./src/models/errors/requestownerkeyrecoveryauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListOwnerKeyRecoveriesAuthClusterResponseBody`](./src/models/errors/listownerkeyrecoveriesauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetOwnerKeyRecoveryAuthClusterResponseBody`](./src/models/errors/getownerkeyrecoveryauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ApproveOwnerKeyRecoveryAuthClusterResponseBody`](./src/models/errors/approveownerkeyrecoveryauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RejectOwnerKeyRecoveryAuthClusterResponseBody`](./src/models/errors/rejectownerkeyrecoveryauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ListClusterAppsAuthClusterResponseBody`](./src/models/errors/listclusterappsauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetClusterAppAuthClusterResponseBody`](./src/models/errors/getclusterappauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`ApproveClusterAppAuthClusterResponseBody`](./src/models/errors/approveclusterappauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`RejectClusterAppAuthClusterResponseBody`](./src/models/errors/rejectclusterappauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`SuspendClusterAppAuthClusterResponseBody`](./src/models/errors/suspendclusterappauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterAppAuthClusterResponseBody`](./src/models/errors/unsuspendclusterappauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`DeleteClusterAppAuthClusterResponseBody`](./src/models/errors/deleteclusterappauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetClusterInviteInfoAuthClusterResponseBody`](./src/models/errors/getclusterinviteinfoauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteAuthClusterResponseBody`](./src/models/errors/acceptclusterinviteauthclusterresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetMemberModelAccessAuthModelAccessResponseBody`](./src/models/errors/getmembermodelaccessauthmodelaccessresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`SetMemberModelAccessAuthModelAccessResponseBody`](./src/models/errors/setmembermodelaccessauthmodelaccessresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetTeamModelAccessAuthModelAccessResponseBody`](./src/models/errors/getteammodelaccessauthmodelaccessresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`SetTeamModelAccessAuthModelAccessResponseBody`](./src/models/errors/setteammodelaccessauthmodelaccessresponsebody.ts): Unauthorized. Status code `401`. Applicable to 1 of 768 methods.*
* [`GetPendingInvitationSessionResponseBody`](./src/models/errors/getpendinginvitationsessionresponsebody.ts): Forbidden. Status code `403`. Applicable to 1 of 768 methods.*
* [`ExchangeSessionTokenSessionResponseResponseBody`](./src/models/errors/exchangesessiontokensessionresponseresponsebody.ts): Active organization or team is missing or inaccessible. Status code `403`. Applicable to 1 of 768 methods.*
* [`AddOrgMemberAuthOrgsResponseResponseBody`](./src/models/errors/addorgmemberauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrgMembersAuthOrgsResponseResponseBody`](./src/models/errors/listorgmembersauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrganizationInvitationHistoryAuthOrgsResponseResponseBody`](./src/models/errors/listorganizationinvitationhistoryauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`InviteOrgMemberAuthOrgsResponseResponseBody`](./src/models/errors/inviteorgmemberauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgMemberAuthOrgsResponseResponseBody`](./src/models/errors/updateorgmemberauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RemoveOrgMemberAuthOrgsResponseResponseBody`](./src/models/errors/removeorgmemberauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrgRolesAuthOrgsResponseResponseBody`](./src/models/errors/listorgrolesauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateOrgRoleAuthOrgsResponseResponseBody`](./src/models/errors/createorgroleauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsAuthOrgsResponseResponseBody`](./src/models/errors/listorgroleversionsauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionAuthOrgsResponseResponseBody`](./src/models/errors/restoreorgroleversionauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsAuthOrgsResponseResponseBody`](./src/models/errors/listorginboundrulesversionsauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionAuthOrgsResponseResponseBody`](./src/models/errors/restoreorginboundrulesversionauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRoleAuthOrgsResponseResponseBody`](./src/models/errors/updateorgroleauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteOrgRoleAuthOrgsResponseResponseBody`](./src/models/errors/deleteorgroleauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`SetOrgMemberRolesAuthOrgsResponseResponseBody`](./src/models/errors/setorgmemberrolesauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgMeAuthOrgsResponseResponseBody`](./src/models/errors/getorgmeauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListSsoProvidersAuthOrgsResponseResponseBody`](./src/models/errors/listssoprovidersauthorgsresponseresponsebody.ts): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
* [`GetSsoProviderAuthOrgsResponseResponseBody`](./src/models/errors/getssoproviderauthorgsresponseresponsebody.ts): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderAuthOrgsResponseResponseBody`](./src/models/errors/registerssoproviderauthorgsresponseresponsebody.ts): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateSsoProviderCredentialsAuthOrgsResponseResponseBody`](./src/models/errors/updatessoprovidercredentialsauthorgsresponseresponsebody.ts): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteSsoProviderAuthOrgsResponseResponseBody`](./src/models/errors/deletessoproviderauthorgsresponseresponsebody.ts): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
* [`RequestSsoDomainVerificationAuthOrgsResponseResponseBody`](./src/models/errors/requestssodomainverificationauthorgsresponseresponsebody.ts): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainAuthOrgsResponseResponseBody`](./src/models/errors/verifyssodomainauthorgsresponseresponsebody.ts): The request carries an Authorization or x-api-key header, the caller is not a current human owner or admin of the connection's active organization, directory sync deactivated the caller, or a POST came from an untrusted Origin (`INVALID_ORIGIN`). Status code `403`. Applicable to 1 of 768 methods.*
* [`GetSsoPolicyAuthOrgsResponseResponseBody`](./src/models/errors/getssopolicyauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateSsoPolicyAuthOrgsResponseResponseBody`](./src/models/errors/updatessopolicyauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdAuthOrgsResponseResponseBody`](./src/models/errors/getorgbyidauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponseResponseBody`](./src/models/errors/updateorganizationauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgQuotaAuthOrgsResponseResponseBody`](./src/models/errors/getorgquotaauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgQuotaAuthOrgsResponseResponseBody`](./src/models/errors/updateorgquotaauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgRateLimitAuthOrgsResponseResponseBody`](./src/models/errors/getorgratelimitauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRateLimitAuthOrgsResponseResponseBody`](./src/models/errors/updateorgratelimitauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgInboundRulesAuthOrgsResponseResponseBody`](./src/models/errors/getorginboundrulesauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgInboundRulesAuthOrgsResponseResponseBody`](./src/models/errors/updateorginboundrulesauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgEndUserIdentityAuthOrgsResponseResponseBody`](./src/models/errors/getorgenduseridentityauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgEndUserIdentityAuthOrgsResponseResponseBody`](./src/models/errors/updateorgenduseridentityauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgServicedByAuthOrgsResponseResponseBody`](./src/models/errors/getorgservicedbyauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgServicedByAuthOrgsResponseResponseBody`](./src/models/errors/updateorgservicedbyauthorgsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgScimAuthScimResponseResponseBody`](./src/models/errors/getorgscimauthscimresponseresponsebody.ts): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimAuthScimResponseResponseBody`](./src/models/errors/connectorgscimauthscimresponseresponsebody.ts): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsAuthScimResponseResponseBody`](./src/models/errors/updateorgscimmappingsauthscimresponseresponsebody.ts): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimAuthScimResponseResponseBody`](./src/models/errors/disconnectorgscimauthscimresponseresponsebody.ts): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenAuthScimResponseResponseBody`](./src/models/errors/createorgscimtokenauthscimresponseresponsebody.ts): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenAuthScimResponseResponseBody`](./src/models/errors/revokeorgscimtokenauthscimresponseresponsebody.ts): The session's active organization is not this one, the caller is not a current owner or admin of it, directory sync deactivated the caller, or a write came without a trusted Origin. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetNetworkPolicyAccessAuthTeamsResponseResponseBody`](./src/models/errors/getnetworkpolicyaccessauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateTeamAuthTeamsResponseResponseBody`](./src/models/errors/createteamauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListTeamsAuthTeamsResponseResponseBody`](./src/models/errors/listteamsauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetTeamAuthTeamsResponseResponseBody`](./src/models/errors/getteamauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateTeamAuthTeamsResponseResponseBody`](./src/models/errors/updateteamauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteTeamAuthTeamsResponseResponseBody`](./src/models/errors/deleteteamauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`AddTeamMemberAuthTeamsResponseResponseBody`](./src/models/errors/addteammemberauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListTeamMembersAuthTeamsResponseResponseBody`](./src/models/errors/listteammembersauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateTeamMemberAuthTeamsResponseResponseBody`](./src/models/errors/updateteammemberauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RemoveTeamMemberAuthTeamsResponseResponseBody`](./src/models/errors/removeteammemberauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`AttachTeamGroupAuthTeamsResponseResponseBody`](./src/models/errors/attachteamgroupauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListTeamGroupsAuthTeamsResponseResponseBody`](./src/models/errors/listteamgroupsauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DetachTeamGroupAuthTeamsResponseResponseBody`](./src/models/errors/detachteamgroupauthteamsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateScopedApiKeyAuthApiKeysResponseResponseBody`](./src/models/errors/createscopedapikeyauthapikeysresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListScopedApiKeysAuthApiKeysResponseResponseBody`](./src/models/errors/listscopedapikeysauthapikeysresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateScopedApiKeyAuthApiKeysResponseResponseBody`](./src/models/errors/updatescopedapikeyauthapikeysresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RegenerateScopedApiKeyAuthApiKeysResponseResponseBody`](./src/models/errors/regeneratescopedapikeyauthapikeysresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteScopedApiKeyAuthApiKeysResponseResponseBody`](./src/models/errors/deletescopedapikeyauthapikeysresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ExchangeApiKeyTokenAuthApiKeysResponseResponseBody`](./src/models/errors/exchangeapikeytokenauthapikeysresponseresponsebody.ts): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetJwtFromKeyAuthApiKeyResponseResponseBody`](./src/models/errors/getjwtfromkeyauthapikeyresponseresponsebody.ts): `inbound_ip_denied`: the organization's inbound IP rules reject the caller's source address. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateGroupAuthGroupsResponseResponseBody`](./src/models/errors/creategroupauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListGroupsAuthGroupsResponseResponseBody`](./src/models/errors/listgroupsauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetGroupAuthGroupsResponseResponseBody`](./src/models/errors/getgroupauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateGroupAuthGroupsResponseResponseBody`](./src/models/errors/updategroupauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteGroupAuthGroupsResponseResponseBody`](./src/models/errors/deletegroupauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`AddGroupUserAuthGroupsResponseResponseBody`](./src/models/errors/addgroupuserauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListGroupUsersAuthGroupsResponseResponseBody`](./src/models/errors/listgroupusersauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RemoveGroupUserAuthGroupsResponseResponseBody`](./src/models/errors/removegroupuserauthgroupsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateServiceAccountAuthServiceAccountsResponseResponseBody`](./src/models/errors/createserviceaccountauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountsAuthServiceAccountsResponseResponseBody`](./src/models/errors/listserviceaccountsauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountAuthServiceAccountsResponseResponseBody`](./src/models/errors/updateserviceaccountauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetServiceAccountAuthServiceAccountsResponseResponseBody`](./src/models/errors/getserviceaccountauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountAuthServiceAccountsResponseResponseBody`](./src/models/errors/deleteserviceaccountauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountApiKeysAuthServiceAccountsResponseResponseBody`](./src/models/errors/listserviceaccountapikeysauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountApiKeyAuthServiceAccountsResponseResponseBody`](./src/models/errors/updateserviceaccountapikeyauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountApiKeyAuthServiceAccountsResponseResponseBody`](./src/models/errors/deleteserviceaccountapikeyauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RegenerateServiceAccountApiKeyAuthServiceAccountsResponseResponseBody`](./src/models/errors/regenerateserviceaccountapikeyauthserviceaccountsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrgAppsAuthAppsResponseResponseBody`](./src/models/errors/listorgappsauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RegisterOrgAppAuthAppsResponseResponseBody`](./src/models/errors/registerorgappauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOrgAppAuthAppsResponseResponseBody`](./src/models/errors/getorgappauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateOrgAppAuthAppsResponseResponseBody`](./src/models/errors/updateorgappauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteOrgAppAuthAppsResponseResponseBody`](./src/models/errors/deleteorgappauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`SubmitOrgAppAuthAppsResponseResponseBody`](./src/models/errors/submitorgappauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RotateOrgAppSecretAuthAppsResponseResponseBody`](./src/models/errors/rotateorgappsecretauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrgAppCatalogAuthAppsResponseResponseBody`](./src/models/errors/listorgappcatalogauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOrgAppSubscriptionsAuthAppsResponseResponseBody`](./src/models/errors/listorgappsubscriptionsauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`AddOrgAppAuthAppsResponseResponseBody`](./src/models/errors/addorgappauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RemoveOrgAppAuthAppsResponseResponseBody`](./src/models/errors/removeorgappauthappsresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateClusterInviteAuthClusterResponseResponseBody`](./src/models/errors/createclusterinviteauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListClusterInvitesAuthClusterResponseResponseBody`](./src/models/errors/listclusterinvitesauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateClusterInviteAuthClusterResponseResponseBody`](./src/models/errors/updateclusterinviteauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RevokeClusterInviteAuthClusterResponseResponseBody`](./src/models/errors/revokeclusterinviteauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgDefaultsAuthClusterResponseResponseBody`](./src/models/errors/getclusterorgdefaultsauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UpdateClusterOrgDefaultsAuthClusterResponseResponseBody`](./src/models/errors/updateclusterorgdefaultsauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgAuthClusterResponseResponseBody`](./src/models/errors/createclusterorgauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListClusterOrgsAuthClusterResponseResponseBody`](./src/models/errors/listclusterorgsauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgAuthClusterResponseResponseBody`](./src/models/errors/getclusterorgauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteClusterOrgAuthClusterResponseResponseBody`](./src/models/errors/deleteclusterorgauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`AddClusterOrgMemberAuthClusterResponseResponseBody`](./src/models/errors/addclusterorgmemberauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`InviteClusterOrgMembersAuthClusterResponseResponseBody`](./src/models/errors/inviteclusterorgmembersauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`SuspendClusterOrgAuthClusterResponseResponseBody`](./src/models/errors/suspendclusterorgauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterOrgAuthClusterResponseResponseBody`](./src/models/errors/unsuspendclusterorgauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RequestOwnerKeyRecoveryAuthClusterResponseResponseBody`](./src/models/errors/requestownerkeyrecoveryauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListOwnerKeyRecoveriesAuthClusterResponseResponseBody`](./src/models/errors/listownerkeyrecoveriesauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetOwnerKeyRecoveryAuthClusterResponseResponseBody`](./src/models/errors/getownerkeyrecoveryauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ApproveOwnerKeyRecoveryAuthClusterResponseResponseBody`](./src/models/errors/approveownerkeyrecoveryauthclusterresponseresponsebody.ts): `requester_cannot_approve`, `approver_too_new`, `invalid_token` (the link was sent to another admin), `untrusted_origin`, or `forbidden`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RejectOwnerKeyRecoveryAuthClusterResponseResponseBody`](./src/models/errors/rejectownerkeyrecoveryauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ListClusterAppsAuthClusterResponseResponseBody`](./src/models/errors/listclusterappsauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetClusterAppAuthClusterResponseResponseBody`](./src/models/errors/getclusterappauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`ApproveClusterAppAuthClusterResponseResponseBody`](./src/models/errors/approveclusterappauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`RejectClusterAppAuthClusterResponseResponseBody`](./src/models/errors/rejectclusterappauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`SuspendClusterAppAuthClusterResponseResponseBody`](./src/models/errors/suspendclusterappauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterAppAuthClusterResponseResponseBody`](./src/models/errors/unsuspendclusterappauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`DeleteClusterAppAuthClusterResponseResponseBody`](./src/models/errors/deleteclusterappauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetClusterInviteInfoAuthClusterResponseResponseBody`](./src/models/errors/getclusterinviteinfoauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteAuthClusterResponseResponseBody`](./src/models/errors/acceptclusterinviteauthclusterresponseresponsebody.ts): Forbidden. An `mk-` key presented from a source address outside the organization's inbound IP rules gets `{"message":"inbound_ip_denied","code":"inbound_ip_denied"}`. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetMemberModelAccessAuthModelAccessResponseResponseBody`](./src/models/errors/getmembermodelaccessauthmodelaccessresponseresponsebody.ts): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
* [`SetMemberModelAccessAuthModelAccessResponseResponseBody`](./src/models/errors/setmembermodelaccessauthmodelaccessresponseresponsebody.ts): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetTeamModelAccessAuthModelAccessResponseResponseBody`](./src/models/errors/getteammodelaccessauthmodelaccessresponseresponsebody.ts): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
* [`SetTeamModelAccessAuthModelAccessResponseResponseBody`](./src/models/errors/setteammodelaccessauthmodelaccessresponseresponsebody.ts): Organization admin required. Status code `403`. Applicable to 1 of 768 methods.*
* [`GetFileContentLlmFilesResponseResponseBody`](./src/models/errors/getfilecontentllmfilesresponseresponsebody.ts): File not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`AddOrgMemberAuthOrgsResponse404ResponseBody`](./src/models/errors/addorgmemberauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrgMembersAuthOrgsResponse404ResponseBody`](./src/models/errors/listorgmembersauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrganizationInvitationHistoryAuthOrgsResponse404ResponseBody`](./src/models/errors/listorganizationinvitationhistoryauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`InviteOrgMemberAuthOrgsResponse404ResponseBody`](./src/models/errors/inviteorgmemberauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgMemberAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorgmemberauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RemoveOrgMemberAuthOrgsResponse404ResponseBody`](./src/models/errors/removeorgmemberauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrgRolesAuthOrgsResponse404ResponseBody`](./src/models/errors/listorgrolesauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateOrgRoleAuthOrgsResponse404ResponseBody`](./src/models/errors/createorgroleauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsAuthOrgsResponse404ResponseBody`](./src/models/errors/listorgroleversionsauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionAuthOrgsResponse404ResponseBody`](./src/models/errors/restoreorgroleversionauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsAuthOrgsResponse404ResponseBody`](./src/models/errors/listorginboundrulesversionsauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionAuthOrgsResponse404ResponseBody`](./src/models/errors/restoreorginboundrulesversionauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRoleAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorgroleauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteOrgRoleAuthOrgsResponse404ResponseBody`](./src/models/errors/deleteorgroleauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`SetOrgMemberRolesAuthOrgsResponse404ResponseBody`](./src/models/errors/setorgmemberrolesauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgMeAuthOrgsResponse404ResponseBody`](./src/models/errors/getorgmeauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListSsoProvidersAuthOrgsResponse404ResponseBody`](./src/models/errors/listssoprovidersauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetSsoProviderAuthOrgsResponse404ResponseBody`](./src/models/errors/getssoproviderauthorgsresponse404responsebody.ts): No connection has this providerId. Status code `404`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderAuthOrgsResponse404ResponseBody`](./src/models/errors/registerssoproviderauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateSsoProviderCredentialsAuthOrgsResponse404ResponseBody`](./src/models/errors/updatessoprovidercredentialsauthorgsresponse404responsebody.ts): No connection has this providerId. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteSsoProviderAuthOrgsResponse404ResponseBody`](./src/models/errors/deletessoproviderauthorgsresponse404responsebody.ts): No connection has this providerId. Status code `404`. Applicable to 1 of 768 methods.*
* [`RequestSsoDomainVerificationAuthOrgsResponse404ResponseBody`](./src/models/errors/requestssodomainverificationauthorgsresponse404responsebody.ts): No connection has this providerId, or `NO_PENDING_VERIFICATION`. Status code `404`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainAuthOrgsResponse404ResponseBody`](./src/models/errors/verifyssodomainauthorgsresponse404responsebody.ts): No connection has this providerId, or `NO_PENDING_VERIFICATION`. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetSsoPolicyAuthOrgsResponse404ResponseBody`](./src/models/errors/getssopolicyauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateSsoPolicyAuthOrgsResponse404ResponseBody`](./src/models/errors/updatessopolicyauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdAuthOrgsResponse404ResponseBody`](./src/models/errors/getorgbyidauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorganizationauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgQuotaAuthOrgsResponse404ResponseBody`](./src/models/errors/getorgquotaauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgQuotaAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorgquotaauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgRateLimitAuthOrgsResponse404ResponseBody`](./src/models/errors/getorgratelimitauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRateLimitAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorgratelimitauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgInboundRulesAuthOrgsResponse404ResponseBody`](./src/models/errors/getorginboundrulesauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgInboundRulesAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorginboundrulesauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgEndUserIdentityAuthOrgsResponse404ResponseBody`](./src/models/errors/getorgenduseridentityauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgEndUserIdentityAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorgenduseridentityauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgServicedByAuthOrgsResponse404ResponseBody`](./src/models/errors/getorgservicedbyauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgServicedByAuthOrgsResponse404ResponseBody`](./src/models/errors/updateorgservicedbyauthorgsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgScimAuthScimResponse404ResponseBody`](./src/models/errors/getorgscimauthscimresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimAuthScimResponse404ResponseBody`](./src/models/errors/connectorgscimauthscimresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsAuthScimResponse404ResponseBody`](./src/models/errors/updateorgscimmappingsauthscimresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimAuthScimResponse404ResponseBody`](./src/models/errors/disconnectorgscimauthscimresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenAuthScimResponse404ResponseBody`](./src/models/errors/createorgscimtokenauthscimresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenAuthScimResponse404ResponseBody`](./src/models/errors/revokeorgscimtokenauthscimresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetNetworkPolicyAccessAuthTeamsResponse404ResponseBody`](./src/models/errors/getnetworkpolicyaccessauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateTeamAuthTeamsResponse404ResponseBody`](./src/models/errors/createteamauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListTeamsAuthTeamsResponse404ResponseBody`](./src/models/errors/listteamsauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetTeamAuthTeamsResponse404ResponseBody`](./src/models/errors/getteamauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateTeamAuthTeamsResponse404ResponseBody`](./src/models/errors/updateteamauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteTeamAuthTeamsResponse404ResponseBody`](./src/models/errors/deleteteamauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`AddTeamMemberAuthTeamsResponse404ResponseBody`](./src/models/errors/addteammemberauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListTeamMembersAuthTeamsResponse404ResponseBody`](./src/models/errors/listteammembersauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateTeamMemberAuthTeamsResponse404ResponseBody`](./src/models/errors/updateteammemberauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RemoveTeamMemberAuthTeamsResponse404ResponseBody`](./src/models/errors/removeteammemberauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`AttachTeamGroupAuthTeamsResponse404ResponseBody`](./src/models/errors/attachteamgroupauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListTeamGroupsAuthTeamsResponse404ResponseBody`](./src/models/errors/listteamgroupsauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DetachTeamGroupAuthTeamsResponse404ResponseBody`](./src/models/errors/detachteamgroupauthteamsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateScopedApiKeyAuthApiKeysResponse404ResponseBody`](./src/models/errors/createscopedapikeyauthapikeysresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListScopedApiKeysAuthApiKeysResponse404ResponseBody`](./src/models/errors/listscopedapikeysauthapikeysresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateScopedApiKeyAuthApiKeysResponse404ResponseBody`](./src/models/errors/updatescopedapikeyauthapikeysresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RegenerateScopedApiKeyAuthApiKeysResponse404ResponseBody`](./src/models/errors/regeneratescopedapikeyauthapikeysresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteScopedApiKeyAuthApiKeysResponse404ResponseBody`](./src/models/errors/deletescopedapikeyauthapikeysresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateGroupAuthGroupsResponse404ResponseBody`](./src/models/errors/creategroupauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListGroupsAuthGroupsResponse404ResponseBody`](./src/models/errors/listgroupsauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetGroupAuthGroupsResponse404ResponseBody`](./src/models/errors/getgroupauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateGroupAuthGroupsResponse404ResponseBody`](./src/models/errors/updategroupauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteGroupAuthGroupsResponse404ResponseBody`](./src/models/errors/deletegroupauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`AddGroupUserAuthGroupsResponse404ResponseBody`](./src/models/errors/addgroupuserauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListGroupUsersAuthGroupsResponse404ResponseBody`](./src/models/errors/listgroupusersauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RemoveGroupUserAuthGroupsResponse404ResponseBody`](./src/models/errors/removegroupuserauthgroupsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateServiceAccountAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/createserviceaccountauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountsAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/listserviceaccountsauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/updateserviceaccountauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetServiceAccountAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/getserviceaccountauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/deleteserviceaccountauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountApiKeysAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/listserviceaccountapikeysauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountApiKeyAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/updateserviceaccountapikeyauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountApiKeyAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/deleteserviceaccountapikeyauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RegenerateServiceAccountApiKeyAuthServiceAccountsResponse404ResponseBody`](./src/models/errors/regenerateserviceaccountapikeyauthserviceaccountsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrgAppsAuthAppsResponse404ResponseBody`](./src/models/errors/listorgappsauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RegisterOrgAppAuthAppsResponse404ResponseBody`](./src/models/errors/registerorgappauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOrgAppAuthAppsResponse404ResponseBody`](./src/models/errors/getorgappauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateOrgAppAuthAppsResponse404ResponseBody`](./src/models/errors/updateorgappauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteOrgAppAuthAppsResponse404ResponseBody`](./src/models/errors/deleteorgappauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`SubmitOrgAppAuthAppsResponse404ResponseBody`](./src/models/errors/submitorgappauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RotateOrgAppSecretAuthAppsResponse404ResponseBody`](./src/models/errors/rotateorgappsecretauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrgAppCatalogAuthAppsResponse404ResponseBody`](./src/models/errors/listorgappcatalogauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOrgAppSubscriptionsAuthAppsResponse404ResponseBody`](./src/models/errors/listorgappsubscriptionsauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`AddOrgAppAuthAppsResponse404ResponseBody`](./src/models/errors/addorgappauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RemoveOrgAppAuthAppsResponse404ResponseBody`](./src/models/errors/removeorgappauthappsresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateClusterInviteAuthClusterResponse404ResponseBody`](./src/models/errors/createclusterinviteauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListClusterInvitesAuthClusterResponse404ResponseBody`](./src/models/errors/listclusterinvitesauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateClusterInviteAuthClusterResponse404ResponseBody`](./src/models/errors/updateclusterinviteauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RevokeClusterInviteAuthClusterResponse404ResponseBody`](./src/models/errors/revokeclusterinviteauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgDefaultsAuthClusterResponse404ResponseBody`](./src/models/errors/getclusterorgdefaultsauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UpdateClusterOrgDefaultsAuthClusterResponse404ResponseBody`](./src/models/errors/updateclusterorgdefaultsauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgAuthClusterResponse404ResponseBody`](./src/models/errors/createclusterorgauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListClusterOrgsAuthClusterResponse404ResponseBody`](./src/models/errors/listclusterorgsauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgAuthClusterResponse404ResponseBody`](./src/models/errors/getclusterorgauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteClusterOrgAuthClusterResponse404ResponseBody`](./src/models/errors/deleteclusterorgauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`AddClusterOrgMemberAuthClusterResponse404ResponseBody`](./src/models/errors/addclusterorgmemberauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`InviteClusterOrgMembersAuthClusterResponse404ResponseBody`](./src/models/errors/inviteclusterorgmembersauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`SuspendClusterOrgAuthClusterResponse404ResponseBody`](./src/models/errors/suspendclusterorgauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterOrgAuthClusterResponse404ResponseBody`](./src/models/errors/unsuspendclusterorgauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RequestOwnerKeyRecoveryAuthClusterResponse404ResponseBody`](./src/models/errors/requestownerkeyrecoveryauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListOwnerKeyRecoveriesAuthClusterResponse404ResponseBody`](./src/models/errors/listownerkeyrecoveriesauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetOwnerKeyRecoveryAuthClusterResponse404ResponseBody`](./src/models/errors/getownerkeyrecoveryauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ApproveOwnerKeyRecoveryAuthClusterResponse404ResponseBody`](./src/models/errors/approveownerkeyrecoveryauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RejectOwnerKeyRecoveryAuthClusterResponse404ResponseBody`](./src/models/errors/rejectownerkeyrecoveryauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ListClusterAppsAuthClusterResponse404ResponseBody`](./src/models/errors/listclusterappsauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetClusterAppAuthClusterResponse404ResponseBody`](./src/models/errors/getclusterappauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`ApproveClusterAppAuthClusterResponse404ResponseBody`](./src/models/errors/approveclusterappauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`RejectClusterAppAuthClusterResponse404ResponseBody`](./src/models/errors/rejectclusterappauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`SuspendClusterAppAuthClusterResponse404ResponseBody`](./src/models/errors/suspendclusterappauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterAppAuthClusterResponse404ResponseBody`](./src/models/errors/unsuspendclusterappauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`DeleteClusterAppAuthClusterResponse404ResponseBody`](./src/models/errors/deleteclusterappauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetClusterInviteInfoAuthClusterResponse404ResponseBody`](./src/models/errors/getclusterinviteinfoauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteAuthClusterResponse404ResponseBody`](./src/models/errors/acceptclusterinviteauthclusterresponse404responsebody.ts): Not found. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetMemberModelAccessAuthModelAccessResponse404ResponseBody`](./src/models/errors/getmembermodelaccessauthmodelaccessresponse404responsebody.ts): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
* [`SetMemberModelAccessAuthModelAccessResponse404ResponseBody`](./src/models/errors/setmembermodelaccessauthmodelaccessresponse404responsebody.ts): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
* [`GetTeamModelAccessAuthModelAccessResponse404ResponseBody`](./src/models/errors/getteammodelaccessauthmodelaccessresponse404responsebody.ts): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
* [`SetTeamModelAccessAuthModelAccessResponse404ResponseBody`](./src/models/errors/setteammodelaccessauthmodelaccessresponse404responsebody.ts): Target not found in organization. Status code `404`. Applicable to 1 of 768 methods.*
* [`CreateVectorStoreResponseBody`](./src/models/errors/createvectorstoreresponsebody.ts): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateVectorStoreFileResponseBody`](./src/models/errors/createvectorstorefileresponsebody.ts): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateVectorStoreFileBatchResponseBody`](./src/models/errors/createvectorstorefilebatchresponsebody.ts): Another file ID has the same SHA-256 in this store or request. Use the original ID or set skip_duplicates on a file batch. Status code `409`. Applicable to 1 of 768 methods.*
* [`AddOrgMemberAuthOrgsResponse409ResponseBody`](./src/models/errors/addorgmemberauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrgMembersAuthOrgsResponse409ResponseBody`](./src/models/errors/listorgmembersauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrganizationInvitationHistoryAuthOrgsResponse409ResponseBody`](./src/models/errors/listorganizationinvitationhistoryauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`InviteOrgMemberAuthOrgsResponse409ResponseBody`](./src/models/errors/inviteorgmemberauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgMemberAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorgmemberauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RemoveOrgMemberAuthOrgsResponse409ResponseBody`](./src/models/errors/removeorgmemberauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrgRolesAuthOrgsResponse409ResponseBody`](./src/models/errors/listorgrolesauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateOrgRoleAuthOrgsResponse409ResponseBody`](./src/models/errors/createorgroleauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsAuthOrgsResponse409ResponseBody`](./src/models/errors/listorgroleversionsauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionAuthOrgsResponse409ResponseBody`](./src/models/errors/restoreorgroleversionauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsAuthOrgsResponse409ResponseBody`](./src/models/errors/listorginboundrulesversionsauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionAuthOrgsResponse409ResponseBody`](./src/models/errors/restoreorginboundrulesversionauthorgsresponse409responsebody.ts): Conflict. `code: "inbound_rules_unavailable"` means enabling was refused because inbound rules are not enabled on this cluster; a disabled policy can still be saved. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRoleAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorgroleauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteOrgRoleAuthOrgsResponse409ResponseBody`](./src/models/errors/deleteorgroleauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`SetOrgMemberRolesAuthOrgsResponse409ResponseBody`](./src/models/errors/setorgmemberrolesauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgMeAuthOrgsResponse409ResponseBody`](./src/models/errors/getorgmeauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListSsoProvidersAuthOrgsResponse409ResponseBody`](./src/models/errors/listssoprovidersauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetSsoProviderAuthOrgsResponse409ResponseBody`](./src/models/errors/getssoproviderauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderAuthOrgsResponse409ResponseBody`](./src/models/errors/registerssoproviderauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateSsoProviderCredentialsAuthOrgsResponse409ResponseBody`](./src/models/errors/updatessoprovidercredentialsauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteSsoProviderAuthOrgsResponse409ResponseBody`](./src/models/errors/deletessoproviderauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RequestSsoDomainVerificationAuthOrgsResponse409ResponseBody`](./src/models/errors/requestssodomainverificationauthorgsresponse409responsebody.ts): `DOMAIN_VERIFIED`, or `SSO_PROVIDER_CHANGED` when the connection changed during verification. Status code `409`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainAuthOrgsResponse409ResponseBody`](./src/models/errors/verifyssodomainauthorgsresponse409responsebody.ts): `DOMAIN_VERIFIED`, or `SSO_PROVIDER_CHANGED` when the connection changed during verification. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetSsoPolicyAuthOrgsResponse409ResponseBody`](./src/models/errors/getssopolicyauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateSsoPolicyAuthOrgsResponse409ResponseBody`](./src/models/errors/updatessopolicyauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdAuthOrgsResponse409ResponseBody`](./src/models/errors/getorgbyidauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorganizationauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgQuotaAuthOrgsResponse409ResponseBody`](./src/models/errors/getorgquotaauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgQuotaAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorgquotaauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgRateLimitAuthOrgsResponse409ResponseBody`](./src/models/errors/getorgratelimitauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRateLimitAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorgratelimitauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgInboundRulesAuthOrgsResponse409ResponseBody`](./src/models/errors/getorginboundrulesauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgInboundRulesAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorginboundrulesauthorgsresponse409responsebody.ts): Conflict. `code: "inbound_rules_unavailable"` means enabling was refused because inbound rules are not enabled on this cluster; a disabled policy can still be saved. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgEndUserIdentityAuthOrgsResponse409ResponseBody`](./src/models/errors/getorgenduseridentityauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgEndUserIdentityAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorgenduseridentityauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgServicedByAuthOrgsResponse409ResponseBody`](./src/models/errors/getorgservicedbyauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgServicedByAuthOrgsResponse409ResponseBody`](./src/models/errors/updateorgservicedbyauthorgsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgScimAuthScimResponse409ResponseBody`](./src/models/errors/getorgscimauthscimresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimAuthScimResponse409ResponseBody`](./src/models/errors/connectorgscimauthscimresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsAuthScimResponse409ResponseBody`](./src/models/errors/updateorgscimmappingsauthscimresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimAuthScimResponse409ResponseBody`](./src/models/errors/disconnectorgscimauthscimresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenAuthScimResponse409ResponseBody`](./src/models/errors/createorgscimtokenauthscimresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenAuthScimResponse409ResponseBody`](./src/models/errors/revokeorgscimtokenauthscimresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetNetworkPolicyAccessAuthTeamsResponse409ResponseBody`](./src/models/errors/getnetworkpolicyaccessauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateTeamAuthTeamsResponse409ResponseBody`](./src/models/errors/createteamauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListTeamsAuthTeamsResponse409ResponseBody`](./src/models/errors/listteamsauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetTeamAuthTeamsResponse409ResponseBody`](./src/models/errors/getteamauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateTeamAuthTeamsResponse409ResponseBody`](./src/models/errors/updateteamauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteTeamAuthTeamsResponse409ResponseBody`](./src/models/errors/deleteteamauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`AddTeamMemberAuthTeamsResponse409ResponseBody`](./src/models/errors/addteammemberauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListTeamMembersAuthTeamsResponse409ResponseBody`](./src/models/errors/listteammembersauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateTeamMemberAuthTeamsResponse409ResponseBody`](./src/models/errors/updateteammemberauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RemoveTeamMemberAuthTeamsResponse409ResponseBody`](./src/models/errors/removeteammemberauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`AttachTeamGroupAuthTeamsResponse409ResponseBody`](./src/models/errors/attachteamgroupauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListTeamGroupsAuthTeamsResponse409ResponseBody`](./src/models/errors/listteamgroupsauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DetachTeamGroupAuthTeamsResponse409ResponseBody`](./src/models/errors/detachteamgroupauthteamsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateScopedApiKeyAuthApiKeysResponse409ResponseBody`](./src/models/errors/createscopedapikeyauthapikeysresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListScopedApiKeysAuthApiKeysResponse409ResponseBody`](./src/models/errors/listscopedapikeysauthapikeysresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateScopedApiKeyAuthApiKeysResponse409ResponseBody`](./src/models/errors/updatescopedapikeyauthapikeysresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RegenerateScopedApiKeyAuthApiKeysResponse409ResponseBody`](./src/models/errors/regeneratescopedapikeyauthapikeysresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteScopedApiKeyAuthApiKeysResponse409ResponseBody`](./src/models/errors/deletescopedapikeyauthapikeysresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateGroupAuthGroupsResponse409ResponseBody`](./src/models/errors/creategroupauthgroupsresponse409responsebody.ts): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListGroupsAuthGroupsResponse409ResponseBody`](./src/models/errors/listgroupsauthgroupsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetGroupAuthGroupsResponse409ResponseBody`](./src/models/errors/getgroupauthgroupsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateGroupAuthGroupsResponse409ResponseBody`](./src/models/errors/updategroupauthgroupsresponse409responsebody.ts): `group_name_taken`: the organization already has a group with this name. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteGroupAuthGroupsResponse409ResponseBody`](./src/models/errors/deletegroupauthgroupsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`AddGroupUserAuthGroupsResponse409ResponseBody`](./src/models/errors/addgroupuserauthgroupsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListGroupUsersAuthGroupsResponse409ResponseBody`](./src/models/errors/listgroupusersauthgroupsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RemoveGroupUserAuthGroupsResponse409ResponseBody`](./src/models/errors/removegroupuserauthgroupsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateServiceAccountAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/createserviceaccountauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountsAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/listserviceaccountsauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/updateserviceaccountauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetServiceAccountAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/getserviceaccountauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/deleteserviceaccountauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountApiKeysAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/listserviceaccountapikeysauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountApiKeyAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/updateserviceaccountapikeyauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountApiKeyAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/deleteserviceaccountapikeyauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RegenerateServiceAccountApiKeyAuthServiceAccountsResponse409ResponseBody`](./src/models/errors/regenerateserviceaccountapikeyauthserviceaccountsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrgAppsAuthAppsResponse409ResponseBody`](./src/models/errors/listorgappsauthappsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RegisterOrgAppAuthAppsResponse409ResponseBody`](./src/models/errors/registerorgappauthappsresponse409responsebody.ts): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "app_limit_reached"` means the organization already has the most apps it may register. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOrgAppAuthAppsResponse409ResponseBody`](./src/models/errors/getorgappauthappsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateOrgAppAuthAppsResponse409ResponseBody`](./src/models/errors/updateorgappauthappsresponse409responsebody.ts): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteOrgAppAuthAppsResponse409ResponseBody`](./src/models/errors/deleteorgappauthappsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`SubmitOrgAppAuthAppsResponse409ResponseBody`](./src/models/errors/submitorgappauthappsresponse409responsebody.ts): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
* [`RotateOrgAppSecretAuthAppsResponse409ResponseBody`](./src/models/errors/rotateorgappsecretauthappsresponse409responsebody.ts): Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrgAppCatalogAuthAppsResponse409ResponseBody`](./src/models/errors/listorgappcatalogauthappsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOrgAppSubscriptionsAuthAppsResponse409ResponseBody`](./src/models/errors/listorgappsubscriptionsauthappsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`AddOrgAppAuthAppsResponse409ResponseBody`](./src/models/errors/addorgappauthappsresponse409responsebody.ts): Conflict. `code: "app_registration_unavailable"` means apps cannot be added on this cluster. `code: "own_app"` means the app belongs to this organization, whose members can already use it. Status code `409`. Applicable to 1 of 768 methods.*
* [`RemoveOrgAppAuthAppsResponse409ResponseBody`](./src/models/errors/removeorgappauthappsresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateClusterInviteAuthClusterResponse409ResponseBody`](./src/models/errors/createclusterinviteauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListClusterInvitesAuthClusterResponse409ResponseBody`](./src/models/errors/listclusterinvitesauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateClusterInviteAuthClusterResponse409ResponseBody`](./src/models/errors/updateclusterinviteauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RevokeClusterInviteAuthClusterResponse409ResponseBody`](./src/models/errors/revokeclusterinviteauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgDefaultsAuthClusterResponse409ResponseBody`](./src/models/errors/getclusterorgdefaultsauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UpdateClusterOrgDefaultsAuthClusterResponse409ResponseBody`](./src/models/errors/updateclusterorgdefaultsauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgAuthClusterResponse409ResponseBody`](./src/models/errors/createclusterorgauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListClusterOrgsAuthClusterResponse409ResponseBody`](./src/models/errors/listclusterorgsauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgAuthClusterResponse409ResponseBody`](./src/models/errors/getclusterorgauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteClusterOrgAuthClusterResponse409ResponseBody`](./src/models/errors/deleteclusterorgauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`AddClusterOrgMemberAuthClusterResponse409ResponseBody`](./src/models/errors/addclusterorgmemberauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`InviteClusterOrgMembersAuthClusterResponse409ResponseBody`](./src/models/errors/inviteclusterorgmembersauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`SuspendClusterOrgAuthClusterResponse409ResponseBody`](./src/models/errors/suspendclusterorgauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterOrgAuthClusterResponse409ResponseBody`](./src/models/errors/unsuspendclusterorgauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`RequestOwnerKeyRecoveryAuthClusterResponse409ResponseBody`](./src/models/errors/requestownerkeyrecoveryauthclusterresponse409responsebody.ts): `pending_exists` (with `requestId`): the org already has a pending request. `org_inactive`: the org is suspended or deleted. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListOwnerKeyRecoveriesAuthClusterResponse409ResponseBody`](./src/models/errors/listownerkeyrecoveriesauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetOwnerKeyRecoveryAuthClusterResponse409ResponseBody`](./src/models/errors/getownerkeyrecoveryauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ApproveOwnerKeyRecoveryAuthClusterResponse409ResponseBody`](./src/models/errors/approveownerkeyrecoveryauthclusterresponse409responsebody.ts): `not_pending`, `expired`, `org_inactive` or `target_invalid`, with the request. Status code `409`. Applicable to 1 of 768 methods.*
* [`RejectOwnerKeyRecoveryAuthClusterResponse409ResponseBody`](./src/models/errors/rejectownerkeyrecoveryauthclusterresponse409responsebody.ts): `not_pending` or `expired`, with the request. Status code `409`. Applicable to 1 of 768 methods.*
* [`ListClusterAppsAuthClusterResponse409ResponseBody`](./src/models/errors/listclusterappsauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetClusterAppAuthClusterResponse409ResponseBody`](./src/models/errors/getclusterappauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`ApproveClusterAppAuthClusterResponse409ResponseBody`](./src/models/errors/approveclusterappauthclusterresponse409responsebody.ts): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
* [`RejectClusterAppAuthClusterResponse409ResponseBody`](./src/models/errors/rejectclusterappauthclusterresponse409responsebody.ts): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
* [`SuspendClusterAppAuthClusterResponse409ResponseBody`](./src/models/errors/suspendclusterappauthclusterresponse409responsebody.ts): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterAppAuthClusterResponse409ResponseBody`](./src/models/errors/unsuspendclusterappauthclusterresponse409responsebody.ts): Conflict. `code: "invalid_app_status"` means the app's status does not allow this change. Status code `409`. Applicable to 1 of 768 methods.*
* [`DeleteClusterAppAuthClusterResponse409ResponseBody`](./src/models/errors/deleteclusterappauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`GetClusterInviteInfoAuthClusterResponse409ResponseBody`](./src/models/errors/getclusterinviteinfoauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteAuthClusterResponse409ResponseBody`](./src/models/errors/acceptclusterinviteauthclusterresponse409responsebody.ts): Conflict. Status code `409`. Applicable to 1 of 768 methods.*
* [`AddOrgMemberAuthOrgsResponse410ResponseBody`](./src/models/errors/addorgmemberauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrgMembersAuthOrgsResponse410ResponseBody`](./src/models/errors/listorgmembersauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrganizationInvitationHistoryAuthOrgsResponse410ResponseBody`](./src/models/errors/listorganizationinvitationhistoryauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`InviteOrgMemberAuthOrgsResponse410ResponseBody`](./src/models/errors/inviteorgmemberauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgMemberAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorgmemberauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RemoveOrgMemberAuthOrgsResponse410ResponseBody`](./src/models/errors/removeorgmemberauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrgRolesAuthOrgsResponse410ResponseBody`](./src/models/errors/listorgrolesauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateOrgRoleAuthOrgsResponse410ResponseBody`](./src/models/errors/createorgroleauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsAuthOrgsResponse410ResponseBody`](./src/models/errors/listorgroleversionsauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionAuthOrgsResponse410ResponseBody`](./src/models/errors/restoreorgroleversionauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsAuthOrgsResponse410ResponseBody`](./src/models/errors/listorginboundrulesversionsauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionAuthOrgsResponse410ResponseBody`](./src/models/errors/restoreorginboundrulesversionauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRoleAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorgroleauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteOrgRoleAuthOrgsResponse410ResponseBody`](./src/models/errors/deleteorgroleauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`SetOrgMemberRolesAuthOrgsResponse410ResponseBody`](./src/models/errors/setorgmemberrolesauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgMeAuthOrgsResponse410ResponseBody`](./src/models/errors/getorgmeauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListSsoProvidersAuthOrgsResponse410ResponseBody`](./src/models/errors/listssoprovidersauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetSsoProviderAuthOrgsResponse410ResponseBody`](./src/models/errors/getssoproviderauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderAuthOrgsResponse410ResponseBody`](./src/models/errors/registerssoproviderauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateSsoProviderCredentialsAuthOrgsResponse410ResponseBody`](./src/models/errors/updatessoprovidercredentialsauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteSsoProviderAuthOrgsResponse410ResponseBody`](./src/models/errors/deletessoproviderauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RequestSsoDomainVerificationAuthOrgsResponse410ResponseBody`](./src/models/errors/requestssodomainverificationauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainAuthOrgsResponse410ResponseBody`](./src/models/errors/verifyssodomainauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetSsoPolicyAuthOrgsResponse410ResponseBody`](./src/models/errors/getssopolicyauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateSsoPolicyAuthOrgsResponse410ResponseBody`](./src/models/errors/updatessopolicyauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdAuthOrgsResponse410ResponseBody`](./src/models/errors/getorgbyidauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorganizationauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgQuotaAuthOrgsResponse410ResponseBody`](./src/models/errors/getorgquotaauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgQuotaAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorgquotaauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgRateLimitAuthOrgsResponse410ResponseBody`](./src/models/errors/getorgratelimitauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRateLimitAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorgratelimitauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgInboundRulesAuthOrgsResponse410ResponseBody`](./src/models/errors/getorginboundrulesauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgInboundRulesAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorginboundrulesauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgEndUserIdentityAuthOrgsResponse410ResponseBody`](./src/models/errors/getorgenduseridentityauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgEndUserIdentityAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorgenduseridentityauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgServicedByAuthOrgsResponse410ResponseBody`](./src/models/errors/getorgservicedbyauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgServicedByAuthOrgsResponse410ResponseBody`](./src/models/errors/updateorgservicedbyauthorgsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgScimAuthScimResponse410ResponseBody`](./src/models/errors/getorgscimauthscimresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimAuthScimResponse410ResponseBody`](./src/models/errors/connectorgscimauthscimresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsAuthScimResponse410ResponseBody`](./src/models/errors/updateorgscimmappingsauthscimresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimAuthScimResponse410ResponseBody`](./src/models/errors/disconnectorgscimauthscimresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenAuthScimResponse410ResponseBody`](./src/models/errors/createorgscimtokenauthscimresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenAuthScimResponse410ResponseBody`](./src/models/errors/revokeorgscimtokenauthscimresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetNetworkPolicyAccessAuthTeamsResponse410ResponseBody`](./src/models/errors/getnetworkpolicyaccessauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateTeamAuthTeamsResponse410ResponseBody`](./src/models/errors/createteamauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListTeamsAuthTeamsResponse410ResponseBody`](./src/models/errors/listteamsauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetTeamAuthTeamsResponse410ResponseBody`](./src/models/errors/getteamauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateTeamAuthTeamsResponse410ResponseBody`](./src/models/errors/updateteamauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteTeamAuthTeamsResponse410ResponseBody`](./src/models/errors/deleteteamauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`AddTeamMemberAuthTeamsResponse410ResponseBody`](./src/models/errors/addteammemberauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListTeamMembersAuthTeamsResponse410ResponseBody`](./src/models/errors/listteammembersauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateTeamMemberAuthTeamsResponse410ResponseBody`](./src/models/errors/updateteammemberauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RemoveTeamMemberAuthTeamsResponse410ResponseBody`](./src/models/errors/removeteammemberauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`AttachTeamGroupAuthTeamsResponse410ResponseBody`](./src/models/errors/attachteamgroupauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListTeamGroupsAuthTeamsResponse410ResponseBody`](./src/models/errors/listteamgroupsauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DetachTeamGroupAuthTeamsResponse410ResponseBody`](./src/models/errors/detachteamgroupauthteamsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateScopedApiKeyAuthApiKeysResponse410ResponseBody`](./src/models/errors/createscopedapikeyauthapikeysresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListScopedApiKeysAuthApiKeysResponse410ResponseBody`](./src/models/errors/listscopedapikeysauthapikeysresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateScopedApiKeyAuthApiKeysResponse410ResponseBody`](./src/models/errors/updatescopedapikeyauthapikeysresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RegenerateScopedApiKeyAuthApiKeysResponse410ResponseBody`](./src/models/errors/regeneratescopedapikeyauthapikeysresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteScopedApiKeyAuthApiKeysResponse410ResponseBody`](./src/models/errors/deletescopedapikeyauthapikeysresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateGroupAuthGroupsResponse410ResponseBody`](./src/models/errors/creategroupauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListGroupsAuthGroupsResponse410ResponseBody`](./src/models/errors/listgroupsauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetGroupAuthGroupsResponse410ResponseBody`](./src/models/errors/getgroupauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateGroupAuthGroupsResponse410ResponseBody`](./src/models/errors/updategroupauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteGroupAuthGroupsResponse410ResponseBody`](./src/models/errors/deletegroupauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`AddGroupUserAuthGroupsResponse410ResponseBody`](./src/models/errors/addgroupuserauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListGroupUsersAuthGroupsResponse410ResponseBody`](./src/models/errors/listgroupusersauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RemoveGroupUserAuthGroupsResponse410ResponseBody`](./src/models/errors/removegroupuserauthgroupsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateServiceAccountAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/createserviceaccountauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountsAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/listserviceaccountsauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/updateserviceaccountauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetServiceAccountAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/getserviceaccountauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/deleteserviceaccountauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountApiKeysAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/listserviceaccountapikeysauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountApiKeyAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/updateserviceaccountapikeyauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountApiKeyAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/deleteserviceaccountapikeyauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RegenerateServiceAccountApiKeyAuthServiceAccountsResponse410ResponseBody`](./src/models/errors/regenerateserviceaccountapikeyauthserviceaccountsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrgAppsAuthAppsResponse410ResponseBody`](./src/models/errors/listorgappsauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RegisterOrgAppAuthAppsResponse410ResponseBody`](./src/models/errors/registerorgappauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOrgAppAuthAppsResponse410ResponseBody`](./src/models/errors/getorgappauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateOrgAppAuthAppsResponse410ResponseBody`](./src/models/errors/updateorgappauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteOrgAppAuthAppsResponse410ResponseBody`](./src/models/errors/deleteorgappauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`SubmitOrgAppAuthAppsResponse410ResponseBody`](./src/models/errors/submitorgappauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RotateOrgAppSecretAuthAppsResponse410ResponseBody`](./src/models/errors/rotateorgappsecretauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrgAppCatalogAuthAppsResponse410ResponseBody`](./src/models/errors/listorgappcatalogauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOrgAppSubscriptionsAuthAppsResponse410ResponseBody`](./src/models/errors/listorgappsubscriptionsauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`AddOrgAppAuthAppsResponse410ResponseBody`](./src/models/errors/addorgappauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RemoveOrgAppAuthAppsResponse410ResponseBody`](./src/models/errors/removeorgappauthappsresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateClusterInviteAuthClusterResponse410ResponseBody`](./src/models/errors/createclusterinviteauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListClusterInvitesAuthClusterResponse410ResponseBody`](./src/models/errors/listclusterinvitesauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateClusterInviteAuthClusterResponse410ResponseBody`](./src/models/errors/updateclusterinviteauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RevokeClusterInviteAuthClusterResponse410ResponseBody`](./src/models/errors/revokeclusterinviteauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgDefaultsAuthClusterResponse410ResponseBody`](./src/models/errors/getclusterorgdefaultsauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UpdateClusterOrgDefaultsAuthClusterResponse410ResponseBody`](./src/models/errors/updateclusterorgdefaultsauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgAuthClusterResponse410ResponseBody`](./src/models/errors/createclusterorgauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListClusterOrgsAuthClusterResponse410ResponseBody`](./src/models/errors/listclusterorgsauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgAuthClusterResponse410ResponseBody`](./src/models/errors/getclusterorgauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteClusterOrgAuthClusterResponse410ResponseBody`](./src/models/errors/deleteclusterorgauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`AddClusterOrgMemberAuthClusterResponse410ResponseBody`](./src/models/errors/addclusterorgmemberauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`InviteClusterOrgMembersAuthClusterResponse410ResponseBody`](./src/models/errors/inviteclusterorgmembersauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`SuspendClusterOrgAuthClusterResponse410ResponseBody`](./src/models/errors/suspendclusterorgauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterOrgAuthClusterResponse410ResponseBody`](./src/models/errors/unsuspendclusterorgauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RequestOwnerKeyRecoveryAuthClusterResponse410ResponseBody`](./src/models/errors/requestownerkeyrecoveryauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListOwnerKeyRecoveriesAuthClusterResponse410ResponseBody`](./src/models/errors/listownerkeyrecoveriesauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetOwnerKeyRecoveryAuthClusterResponse410ResponseBody`](./src/models/errors/getownerkeyrecoveryauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ApproveOwnerKeyRecoveryAuthClusterResponse410ResponseBody`](./src/models/errors/approveownerkeyrecoveryauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RejectOwnerKeyRecoveryAuthClusterResponse410ResponseBody`](./src/models/errors/rejectownerkeyrecoveryauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ListClusterAppsAuthClusterResponse410ResponseBody`](./src/models/errors/listclusterappsauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetClusterAppAuthClusterResponse410ResponseBody`](./src/models/errors/getclusterappauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ApproveClusterAppAuthClusterResponse410ResponseBody`](./src/models/errors/approveclusterappauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`RejectClusterAppAuthClusterResponse410ResponseBody`](./src/models/errors/rejectclusterappauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`SuspendClusterAppAuthClusterResponse410ResponseBody`](./src/models/errors/suspendclusterappauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterAppAuthClusterResponse410ResponseBody`](./src/models/errors/unsuspendclusterappauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`DeleteClusterAppAuthClusterResponse410ResponseBody`](./src/models/errors/deleteclusterappauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`GetClusterInviteInfoAuthClusterResponse410ResponseBody`](./src/models/errors/getclusterinviteinfoauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteAuthClusterResponse410ResponseBody`](./src/models/errors/acceptclusterinviteauthclusterresponse410responsebody.ts): Gone. Status code `410`. Applicable to 1 of 768 methods.*
* [`ExchangeSessionTokenSessionResponse413ResponseBody`](./src/models/errors/exchangesessiontokensessionresponse413responsebody.ts): Request body exceeds the endpoint's 4 KiB limit. Status code `413`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponse413ResponseBody`](./src/models/errors/updateorganizationauthorgsresponse413responsebody.ts): Request or merged metadata exceeds 64 KiB. Status code `413`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderAuthOrgsResponse422ResponseBody`](./src/models/errors/registerssoproviderauthorgsresponse422responsebody.ts): The providerId is already in use or reserved. Status code `422`. Applicable to 1 of 768 methods.*
* [`ExchangeSessionTokenSessionResponse429ResponseBody`](./src/models/errors/exchangesessiontokensessionresponse429responsebody.ts): Per-session or per-user mint rate exceeded. Status code `429`. Applicable to 1 of 768 methods.*
* [`AddOrgMemberAuthOrgsResponse429ResponseBody`](./src/models/errors/addorgmemberauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrgMembersAuthOrgsResponse429ResponseBody`](./src/models/errors/listorgmembersauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrganizationInvitationHistoryAuthOrgsResponse429ResponseBody`](./src/models/errors/listorganizationinvitationhistoryauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`InviteOrgMemberAuthOrgsResponse429ResponseBody`](./src/models/errors/inviteorgmemberauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgMemberAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorgmemberauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RemoveOrgMemberAuthOrgsResponse429ResponseBody`](./src/models/errors/removeorgmemberauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrgRolesAuthOrgsResponse429ResponseBody`](./src/models/errors/listorgrolesauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateOrgRoleAuthOrgsResponse429ResponseBody`](./src/models/errors/createorgroleauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsAuthOrgsResponse429ResponseBody`](./src/models/errors/listorgroleversionsauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionAuthOrgsResponse429ResponseBody`](./src/models/errors/restoreorgroleversionauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsAuthOrgsResponse429ResponseBody`](./src/models/errors/listorginboundrulesversionsauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionAuthOrgsResponse429ResponseBody`](./src/models/errors/restoreorginboundrulesversionauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRoleAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorgroleauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteOrgRoleAuthOrgsResponse429ResponseBody`](./src/models/errors/deleteorgroleauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`SetOrgMemberRolesAuthOrgsResponse429ResponseBody`](./src/models/errors/setorgmemberrolesauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgMeAuthOrgsResponse429ResponseBody`](./src/models/errors/getorgmeauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListSsoProvidersAuthOrgsResponse429ResponseBody`](./src/models/errors/listssoprovidersauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetSsoProviderAuthOrgsResponse429ResponseBody`](./src/models/errors/getssoproviderauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RegisterSsoProviderAuthOrgsResponse429ResponseBody`](./src/models/errors/registerssoproviderauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateSsoProviderCredentialsAuthOrgsResponse429ResponseBody`](./src/models/errors/updatessoprovidercredentialsauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteSsoProviderAuthOrgsResponse429ResponseBody`](./src/models/errors/deletessoproviderauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RequestSsoDomainVerificationAuthOrgsResponse429ResponseBody`](./src/models/errors/requestssodomainverificationauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainAuthOrgsResponse429ResponseBody`](./src/models/errors/verifyssodomainauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetSsoPolicyAuthOrgsResponse429ResponseBody`](./src/models/errors/getssopolicyauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateSsoPolicyAuthOrgsResponse429ResponseBody`](./src/models/errors/updatessopolicyauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdAuthOrgsResponse429ResponseBody`](./src/models/errors/getorgbyidauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorganizationauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgQuotaAuthOrgsResponse429ResponseBody`](./src/models/errors/getorgquotaauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgQuotaAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorgquotaauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgRateLimitAuthOrgsResponse429ResponseBody`](./src/models/errors/getorgratelimitauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgRateLimitAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorgratelimitauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgInboundRulesAuthOrgsResponse429ResponseBody`](./src/models/errors/getorginboundrulesauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgInboundRulesAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorginboundrulesauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgEndUserIdentityAuthOrgsResponse429ResponseBody`](./src/models/errors/getorgenduseridentityauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgEndUserIdentityAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorgenduseridentityauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgServicedByAuthOrgsResponse429ResponseBody`](./src/models/errors/getorgservicedbyauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgServicedByAuthOrgsResponse429ResponseBody`](./src/models/errors/updateorgservicedbyauthorgsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgScimAuthScimResponse429ResponseBody`](./src/models/errors/getorgscimauthscimresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimAuthScimResponse429ResponseBody`](./src/models/errors/connectorgscimauthscimresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsAuthScimResponse429ResponseBody`](./src/models/errors/updateorgscimmappingsauthscimresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimAuthScimResponse429ResponseBody`](./src/models/errors/disconnectorgscimauthscimresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenAuthScimResponse429ResponseBody`](./src/models/errors/createorgscimtokenauthscimresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenAuthScimResponse429ResponseBody`](./src/models/errors/revokeorgscimtokenauthscimresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetNetworkPolicyAccessAuthTeamsResponse429ResponseBody`](./src/models/errors/getnetworkpolicyaccessauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateTeamAuthTeamsResponse429ResponseBody`](./src/models/errors/createteamauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListTeamsAuthTeamsResponse429ResponseBody`](./src/models/errors/listteamsauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetTeamAuthTeamsResponse429ResponseBody`](./src/models/errors/getteamauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateTeamAuthTeamsResponse429ResponseBody`](./src/models/errors/updateteamauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteTeamAuthTeamsResponse429ResponseBody`](./src/models/errors/deleteteamauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`AddTeamMemberAuthTeamsResponse429ResponseBody`](./src/models/errors/addteammemberauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListTeamMembersAuthTeamsResponse429ResponseBody`](./src/models/errors/listteammembersauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateTeamMemberAuthTeamsResponse429ResponseBody`](./src/models/errors/updateteammemberauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RemoveTeamMemberAuthTeamsResponse429ResponseBody`](./src/models/errors/removeteammemberauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`AttachTeamGroupAuthTeamsResponse429ResponseBody`](./src/models/errors/attachteamgroupauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListTeamGroupsAuthTeamsResponse429ResponseBody`](./src/models/errors/listteamgroupsauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DetachTeamGroupAuthTeamsResponse429ResponseBody`](./src/models/errors/detachteamgroupauthteamsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateScopedApiKeyAuthApiKeysResponse429ResponseBody`](./src/models/errors/createscopedapikeyauthapikeysresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListScopedApiKeysAuthApiKeysResponse429ResponseBody`](./src/models/errors/listscopedapikeysauthapikeysresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateScopedApiKeyAuthApiKeysResponse429ResponseBody`](./src/models/errors/updatescopedapikeyauthapikeysresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RegenerateScopedApiKeyAuthApiKeysResponse429ResponseBody`](./src/models/errors/regeneratescopedapikeyauthapikeysresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteScopedApiKeyAuthApiKeysResponse429ResponseBody`](./src/models/errors/deletescopedapikeyauthapikeysresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateGroupAuthGroupsResponse429ResponseBody`](./src/models/errors/creategroupauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListGroupsAuthGroupsResponse429ResponseBody`](./src/models/errors/listgroupsauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetGroupAuthGroupsResponse429ResponseBody`](./src/models/errors/getgroupauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateGroupAuthGroupsResponse429ResponseBody`](./src/models/errors/updategroupauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteGroupAuthGroupsResponse429ResponseBody`](./src/models/errors/deletegroupauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`AddGroupUserAuthGroupsResponse429ResponseBody`](./src/models/errors/addgroupuserauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListGroupUsersAuthGroupsResponse429ResponseBody`](./src/models/errors/listgroupusersauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RemoveGroupUserAuthGroupsResponse429ResponseBody`](./src/models/errors/removegroupuserauthgroupsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateServiceAccountAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/createserviceaccountauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountsAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/listserviceaccountsauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/updateserviceaccountauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetServiceAccountAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/getserviceaccountauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/deleteserviceaccountauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListServiceAccountApiKeysAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/listserviceaccountapikeysauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateServiceAccountApiKeyAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/updateserviceaccountapikeyauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteServiceAccountApiKeyAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/deleteserviceaccountapikeyauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RegenerateServiceAccountApiKeyAuthServiceAccountsResponse429ResponseBody`](./src/models/errors/regenerateserviceaccountapikeyauthserviceaccountsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrgAppsAuthAppsResponse429ResponseBody`](./src/models/errors/listorgappsauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RegisterOrgAppAuthAppsResponse429ResponseBody`](./src/models/errors/registerorgappauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOrgAppAuthAppsResponse429ResponseBody`](./src/models/errors/getorgappauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateOrgAppAuthAppsResponse429ResponseBody`](./src/models/errors/updateorgappauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteOrgAppAuthAppsResponse429ResponseBody`](./src/models/errors/deleteorgappauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`SubmitOrgAppAuthAppsResponse429ResponseBody`](./src/models/errors/submitorgappauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RotateOrgAppSecretAuthAppsResponse429ResponseBody`](./src/models/errors/rotateorgappsecretauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrgAppCatalogAuthAppsResponse429ResponseBody`](./src/models/errors/listorgappcatalogauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOrgAppSubscriptionsAuthAppsResponse429ResponseBody`](./src/models/errors/listorgappsubscriptionsauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`AddOrgAppAuthAppsResponse429ResponseBody`](./src/models/errors/addorgappauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RemoveOrgAppAuthAppsResponse429ResponseBody`](./src/models/errors/removeorgappauthappsresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateClusterInviteAuthClusterResponse429ResponseBody`](./src/models/errors/createclusterinviteauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListClusterInvitesAuthClusterResponse429ResponseBody`](./src/models/errors/listclusterinvitesauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateClusterInviteAuthClusterResponse429ResponseBody`](./src/models/errors/updateclusterinviteauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RevokeClusterInviteAuthClusterResponse429ResponseBody`](./src/models/errors/revokeclusterinviteauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgDefaultsAuthClusterResponse429ResponseBody`](./src/models/errors/getclusterorgdefaultsauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UpdateClusterOrgDefaultsAuthClusterResponse429ResponseBody`](./src/models/errors/updateclusterorgdefaultsauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgAuthClusterResponse429ResponseBody`](./src/models/errors/createclusterorgauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListClusterOrgsAuthClusterResponse429ResponseBody`](./src/models/errors/listclusterorgsauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetClusterOrgAuthClusterResponse429ResponseBody`](./src/models/errors/getclusterorgauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteClusterOrgAuthClusterResponse429ResponseBody`](./src/models/errors/deleteclusterorgauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`AddClusterOrgMemberAuthClusterResponse429ResponseBody`](./src/models/errors/addclusterorgmemberauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`InviteClusterOrgMembersAuthClusterResponse429ResponseBody`](./src/models/errors/inviteclusterorgmembersauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`SuspendClusterOrgAuthClusterResponse429ResponseBody`](./src/models/errors/suspendclusterorgauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterOrgAuthClusterResponse429ResponseBody`](./src/models/errors/unsuspendclusterorgauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RequestOwnerKeyRecoveryAuthClusterResponse429ResponseBody`](./src/models/errors/requestownerkeyrecoveryauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListOwnerKeyRecoveriesAuthClusterResponse429ResponseBody`](./src/models/errors/listownerkeyrecoveriesauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetOwnerKeyRecoveryAuthClusterResponse429ResponseBody`](./src/models/errors/getownerkeyrecoveryauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ApproveOwnerKeyRecoveryAuthClusterResponse429ResponseBody`](./src/models/errors/approveownerkeyrecoveryauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RejectOwnerKeyRecoveryAuthClusterResponse429ResponseBody`](./src/models/errors/rejectownerkeyrecoveryauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ListClusterAppsAuthClusterResponse429ResponseBody`](./src/models/errors/listclusterappsauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetClusterAppAuthClusterResponse429ResponseBody`](./src/models/errors/getclusterappauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ApproveClusterAppAuthClusterResponse429ResponseBody`](./src/models/errors/approveclusterappauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`RejectClusterAppAuthClusterResponse429ResponseBody`](./src/models/errors/rejectclusterappauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`SuspendClusterAppAuthClusterResponse429ResponseBody`](./src/models/errors/suspendclusterappauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`UnsuspendClusterAppAuthClusterResponse429ResponseBody`](./src/models/errors/unsuspendclusterappauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`DeleteClusterAppAuthClusterResponse429ResponseBody`](./src/models/errors/deleteclusterappauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`GetClusterInviteInfoAuthClusterResponse429ResponseBody`](./src/models/errors/getclusterinviteinfoauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteAuthClusterResponse429ResponseBody`](./src/models/errors/acceptclusterinviteauthclusterresponse429responsebody.ts): Rate limited. Status code `429`. Applicable to 1 of 768 methods.*
* [`ExchangeSessionTokenSessionResponse500ResponseBody`](./src/models/errors/exchangesessiontokensessionresponse500responsebody.ts): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
* [`GetFileContentLlmFilesResponse500ResponseBody`](./src/models/errors/getfilecontentllmfilesresponse500responsebody.ts): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
* [`GetOrgByIdAuthOrgsResponse500ResponseBody`](./src/models/errors/getorgbyidauthorgsresponse500responsebody.ts): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 768 methods.*
* [`UpdateOrganizationAuthOrgsResponse500ResponseBody`](./src/models/errors/updateorganizationauthorgsresponse500responsebody.ts): Stored organization metadata is invalid. Status code `500`. Applicable to 1 of 768 methods.*
* [`ExchangeApiKeyTokenAuthApiKeysResponse500ResponseBody`](./src/models/errors/exchangeapikeytokenauthapikeysresponse500responsebody.ts): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
* [`GetJwtFromKeyAuthApiKeyResponse500ResponseBody`](./src/models/errors/getjwtfromkeyauthapikeyresponse500responsebody.ts): Internal server error. Status code `500`. Applicable to 1 of 768 methods.*
* [`VerifySsoDomainAuthOrgsResponse502ResponseBody`](./src/models/errors/verifyssodomainauthorgsresponse502responsebody.ts): A domain does not carry the TXT record. Status code `502`. Applicable to 1 of 768 methods.*
* [`ListOrgRoleVersionsAuthOrgsResponse503ResponseBody`](./src/models/errors/listorgroleversionsauthorgsresponse503responsebody.ts): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
* [`RestoreOrgRoleVersionAuthOrgsResponse503ResponseBody`](./src/models/errors/restoreorgroleversionauthorgsresponse503responsebody.ts): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
* [`ListOrgInboundRulesVersionsAuthOrgsResponse503ResponseBody`](./src/models/errors/listorginboundrulesversionsauthorgsresponse503responsebody.ts): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
* [`RestoreOrgInboundRulesVersionAuthOrgsResponse503ResponseBody`](./src/models/errors/restoreorginboundrulesversionauthorgsresponse503responsebody.ts): The version history is unavailable. Try again later. Status code `503`. Applicable to 1 of 768 methods.*
* [`ConnectOrgScimAuthScimResponse503ResponseBody`](./src/models/errors/connectorgscimauthscimresponse503responsebody.ts): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
* [`UpdateOrgScimMappingsAuthScimResponse503ResponseBody`](./src/models/errors/updateorgscimmappingsauthscimresponse503responsebody.ts): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
* [`DisconnectOrgScimAuthScimResponse503ResponseBody`](./src/models/errors/disconnectorgscimauthscimresponse503responsebody.ts): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
* [`CreateOrgScimTokenAuthScimResponse503ResponseBody`](./src/models/errors/createorgscimtokenauthscimresponse503responsebody.ts): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
* [`RevokeOrgScimTokenAuthScimResponse503ResponseBody`](./src/models/errors/revokeorgscimtokenauthscimresponse503responsebody.ts): Directory provisioning is not configured on this cluster. Status code `503`. Applicable to 1 of 768 methods.*
* [`CreateClusterOrgAuthClusterResponse503ResponseBody`](./src/models/errors/createclusterorgauthclusterresponse503responsebody.ts): Default guardrails or default limits could not be confirmed; no organization was created. Status code `503`. Applicable to 1 of 768 methods.*
* [`AcceptClusterInviteAuthClusterResponse503ResponseBody`](./src/models/errors/acceptclusterinviteauthclusterresponse503responsebody.ts): The invitation spend limit could not be confirmed. The organization and invitation claim were rolled back; retry acceptance. Status code `503`. Applicable to 1 of 768 methods.*
* [`ResponseValidationError`](./src/models/errors/responsevalidationerror.ts): Type mismatch between the data returned from the server and the structure expected by the SDK. See `error.rawValue` for the raw value and `error.pretty()` for a nicely formatted multi-line string.

</details>

\* Check [the method documentation](#available-resources-and-operations) to see if the error is applicable.
<!-- End Error Handling [errors] -->

<!-- Start Server Selection [server] -->
## Server Selection

### Select Server by Index

You can override the default server globally by passing a server index to the `serverIdx: number` optional parameter when initializing the SDK client instance. The selected server will then be used as the default on the operations that use it. This table lists the indexes associated with the available servers:

| #   | Server                   | Description                                            |
| --- | ------------------------ | ------------------------------------------------------ |
| 0   | `https://apigw.mka1.com` | MKA1 API Gateway                                       |
| 1   | `/`                      | Relative server URL (configurable via SDK constructor) |

#### Example

```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({
  serverIdx: 0,
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.audit.getRequestTrace({
    requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12",
  });

  console.log(result);
}

run();

```

### Override Server URL Per-Client

The default server can also be overridden globally by passing a URL to the `serverURL: string` optional parameter when initializing the SDK client instance. For example:
```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({
  serverURL: "https://apigw.mka1.com",
  bearerAuth: "<YOUR_BEARER_TOKEN_HERE>",
});

async function run() {
  const result = await sdk.llm.audit.getRequestTrace({
    requestId: "3f6c1b2e-8d4a-4c1e-9b7f-2a5d6e8f9c01#12",
  });

  console.log(result);
}

run();

```
<!-- End Server Selection [server] -->

<!-- Start Custom HTTP Client [http-client] -->
## Custom HTTP Client

The TypeScript SDK makes API calls using an `HTTPClient` that wraps the native
[Fetch API](https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API). This
client is a thin wrapper around `fetch` and provides the ability to attach hooks
around the request lifecycle that can be used to modify the request or handle
errors and response.

The `HTTPClient` constructor takes an optional `fetcher` argument that can be
used to integrate a third-party HTTP client or when writing tests to mock out
the HTTP client and feed in fixtures.

The following example shows how to:
- route requests through a proxy server using [undici](https://www.npmjs.com/package/undici)'s ProxyAgent
- use the `"beforeRequest"` hook to add a custom header and a timeout to requests
- use the `"requestError"` hook to log errors

```typescript
import { SDK } from "@meetkai/mka1";
import { ProxyAgent } from "undici";
import { HTTPClient } from "@meetkai/mka1/lib/http";

const dispatcher = new ProxyAgent("http://proxy.example.com:8080");

const httpClient = new HTTPClient({
  // 'fetcher' takes a function that has the same signature as native 'fetch'.
  fetcher: (input, init) =>
    // 'dispatcher' is specific to undici and not part of the standard Fetch API.
    fetch(input, { ...init, dispatcher } as RequestInit),
});

httpClient.addHook("beforeRequest", (request) => {
  const nextRequest = new Request(request, {
    signal: request.signal || AbortSignal.timeout(5000)
  });

  nextRequest.headers.set("x-custom-header", "custom value");

  return nextRequest;
});

httpClient.addHook("requestError", (error, request) => {
  console.group("Request Error");
  console.log("Reason:", `${error}`);
  console.log("Endpoint:", `${request.method} ${request.url}`);
  console.groupEnd();
});

const sdk = new SDK({ httpClient: httpClient });
```
<!-- End Custom HTTP Client [http-client] -->

<!-- Start Debugging [debug] -->
## Debugging

You can setup your SDK to emit debug logs for SDK requests and responses.

You can pass a logger that matches `console`'s interface as an SDK option.

> [!WARNING]
> Beware that debug logging will reveal secrets, like API tokens in headers, in log messages printed to a console or files. It's recommended to use this feature only during local development and not in production.

```typescript
import { SDK } from "@meetkai/mka1";

const sdk = new SDK({ debugLogger: console });
```
<!-- End Debugging [debug] -->

## Versioning

The SDK is generated from the MKA1 OpenAPI schema and may gain new endpoints frequently. Pin an exact package version when deploying production applications, then upgrade intentionally after reviewing the generated type changes.

## Generated Code

Most files under `src/`, `docs/`, and the generated reference sections in this README are produced from the API schema. Changes to generated implementation files are likely to be overwritten by the next SDK generation. For API behavior questions, integration support, or documentation issues, use the support channels listed at [docs.mka1.com](https://docs.mka1.com).

Generated with [Speakeasy](https://www.speakeasy.com/).

<!-- Placeholder for Future Speakeasy SDK Sections -->
