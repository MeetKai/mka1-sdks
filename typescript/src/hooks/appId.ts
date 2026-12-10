import { BeforeRequestContext, BeforeRequestHook } from "./types.js";

const APP_ID_HEADER = "X-App-ID";
// 1-255 printable ASCII characters: a valid header value the platform stores.
const SENDABLE_APP_ID = /^[\x20-\x7e]{1,255}$/;

/**
 * Sends the client's `appId` option as the X-App-ID header on every request,
 * so the platform attributes the request's usage cost to that app. A header
 * already on the request wins, and an appId that is not a sendable label is
 * skipped rather than failing the call.
 */
export class AppIdHook implements BeforeRequestHook {
  beforeRequest(hookCtx: BeforeRequestContext, request: Request): Request {
    const appId = hookCtx.options.appId?.trim();
    if (
      appId &&
      SENDABLE_APP_ID.test(appId) &&
      !request.headers.has(APP_ID_HEADER)
    ) {
      request.headers.set(APP_ID_HEADER, appId);
    }
    return request;
  }
}
