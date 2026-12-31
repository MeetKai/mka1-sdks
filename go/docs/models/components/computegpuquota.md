# ComputeGPUQuota

The organization's GPU entitlement on this offer's resource pool. It is shared across workloads and does not report currently free devices.


## Fields

| Field                                                                         | Type                                                                          | Required                                                                      | Description                                                                   |
| ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `Assigned`                                                                    | `float64`                                                                     | :heavy_check_mark:                                                            | Assigned GPUs capped by the parent allocation.                                |
| `Initial`                                                                     | `bool`                                                                        | :heavy_check_mark:                                                            | True for the initial allocation before this organization has its own project. |
| `Limit`                                                                       | `*float64`                                                                    | :heavy_minus_sign:                                                            | Hard ceiling including borrowing. Omitted for unlimited borrowing.            |