# QualityMonitorDailyUsage


## Fields

| Field                   | Type                    | Required                | Description             |
| ----------------------- | ----------------------- | ----------------------- | ----------------------- |
| `Date`                  | `string`                | :heavy_check_mark:      | N/A                     |
| `SamplesToday`          | `int64`                 | :heavy_check_mark:      | N/A                     |
| `MaxSamplesPerDay`      | `int64`                 | :heavy_check_mark:      | N/A                     |
| `JudgeTokensToday`      | `int64`                 | :heavy_check_mark:      | N/A                     |
| `MaxJudgeTokensPerDay`  | `*int64`                | :heavy_check_mark:      | N/A                     |
| `EstimatedCostUsdToday` | `float64`               | :heavy_check_mark:      | N/A                     |
| `MaxDailyCostUsd`       | `*float64`              | :heavy_check_mark:      | N/A                     |
| `CapReached`            | `bool`                  | :heavy_check_mark:      | N/A                     |