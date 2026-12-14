# SubmitOrgAppConflictError

Conflict. `code: "app_registration_unavailable"` means app registration is not enabled on this cluster. `code: "invalid_app_status"` means the app's status does not allow this change.


## Fields

| Field                                                              | Type                                                               | Required                                                           | Description                                                        |
| ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------ |
| `Message`                                                          | `string`                                                           | :heavy_check_mark:                                                 | N/A                                                                |
| `Code`                                                             | `*string`                                                          | :heavy_minus_sign:                                                 | N/A                                                                |
| `HTTPMeta`                                                         | [components.HTTPMetadata](../../models/components/httpmetadata.md) | :heavy_check_mark:                                                 | N/A                                                                |