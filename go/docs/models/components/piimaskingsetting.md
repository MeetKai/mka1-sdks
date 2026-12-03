# PiiMaskingSetting

Personal data masking configuration for vector store ingestion or fine-tuning datasets


## Fields

| Field                                                                  | Type                                                                   | Required                                                               | Description                                                            |
| ---------------------------------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| `Enabled`                                                              | `bool`                                                                 | :heavy_check_mark:                                                     | Whether to mask structured personal data during ingestion or training  |
| `Entities`                                                             | [][components.PiiEntityType](../../models/components/piientitytype.md) | :heavy_minus_sign:                                                     | Personal data categories to mask; defaults to all supported categories |
| `Markets`                                                              | [][components.PiiMarket](../../models/components/piimarket.md)         | :heavy_minus_sign:                                                     | Regional format profiles to apply; defaults to UA and PK               |