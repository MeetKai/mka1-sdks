package hooks

import (
	"net/http"
	"strings"
)

const appIDHeader = "X-App-ID"

// appIDHook sends the client's WithAppID option as the X-App-ID header on
// every request, so the platform attributes the request's usage cost to that
// app. A header already on the request wins, even an empty one, and an app ID
// that is not a sendable label is skipped rather than failing the call.
type appIDHook struct{}

func (appIDHook) BeforeRequest(hookCtx BeforeRequestContext, req *http.Request) (*http.Request, error) {
	appID := hookCtx.SDKConfiguration.Globals.GetAppID()
	if appID == nil {
		return req, nil
	}
	if _, set := req.Header[http.CanonicalHeaderKey(appIDHeader)]; set {
		return req, nil
	}
	if value := strings.TrimSpace(*appID); sendableAppID(value) {
		req.Header.Set(appIDHeader, value)
	}
	return req, nil
}

// sendableAppID reports whether value is 1-255 printable ASCII characters: a
// valid header value the platform stores.
func sendableAppID(value string) bool {
	if len(value) == 0 || len(value) > 255 {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x20 || value[i] > 0x7e {
			return false
		}
	}
	return true
}
