# BrowserToolDefinition

Browser tool definition: Gives the model the caller's own web browser in the sandbox, which keeps their logins between conversations. The model opens pages, reads them as an accessibility outline (or captures an on-demand screenshot when visual layout matters), clicks, hovers, types, or selects options by ref, and moves files between the browser and the caller's computer or file storage (downloads, save_download, upload_file); the model supplies no JavaScript and never sees password field values. When a page needs the user, such as a sign-in, it asks them to take over (request_takeover), and its function_call_output (type browser_takeover_request) tells the caller to send them a way to open the browser. With a saved login (a secret of the caller named login:<domain>), fill_password types the password into that site's password field without the model seeing it; request_login's function_call_output (type browser_login_request, with site) tells the caller to send the user a way to save one. Saved login values are masked out of every page the model reads, and screenshots check the DOM, accessibility trees, frame URLs, and tracked withheld fields to refuse captures when a saved password appears in plain text or an unchecked frame has active logins.


## Fields

| Field              | Type               | Required           | Description        |
| ------------------ | ------------------ | ------------------ | ------------------ |
| `Type`             | `string`           | :heavy_check_mark: | N/A                |