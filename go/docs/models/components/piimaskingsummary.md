# PiiMaskingSummary

Summary of masked personal data (counts only, never raw values)


## Fields

| Field                                                                                    | Type                                                                                     | Required                                                                                 | Description                                                                              |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| `Masked`                                                                                 | `bool`                                                                                   | :heavy_check_mark:                                                                       | Whether any personal data was detected and replaced with placeholders                    |
| `TotalMatches`                                                                           | `int64`                                                                                  | :heavy_check_mark:                                                                       | Total number of personal data spans replaced                                             |
| `Counts`                                                                                 | [components.PiiMaskingSummaryCounts](../../models/components/piimaskingsummarycounts.md) | :heavy_check_mark:                                                                       | Per-category counts of masked personal data spans                                        |