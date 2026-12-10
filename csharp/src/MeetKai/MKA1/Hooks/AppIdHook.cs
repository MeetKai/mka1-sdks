namespace MeetKai.MKA1.Hooks
{
    using System.Net.Http;
    using System.Text.RegularExpressions;
    using System.Threading.Tasks;

    /// <summary>
    /// Sends the client's <c>AppId</c> option as the X-App-ID header on every request,
    /// so the platform attributes the request's usage cost to that app. A header
    /// already on the request wins, and an AppId that is not a sendable label is
    /// skipped rather than failing the call.
    /// </summary>
    internal class AppIdHook : IBeforeRequestHook
    {
        private const string AppIdHeader = "X-App-ID";

        // 1-255 printable ASCII characters: a valid header value the platform stores.
        private static readonly Regex SendableAppId = new Regex("^[\\x20-\\x7e]{1,255}$");

        public Task<HttpRequestMessage> BeforeRequestAsync(BeforeRequestContext hookCtx, HttpRequestMessage request)
        {
            var appId = hookCtx.SDKConfiguration.AppId?.Trim();
            if (appId != null && SendableAppId.IsMatch(appId) && !request.Headers.Contains(AppIdHeader))
            {
                request.Headers.TryAddWithoutValidation(AppIdHeader, appId);
            }
            return Task.FromResult(request);
        }
    }
}
