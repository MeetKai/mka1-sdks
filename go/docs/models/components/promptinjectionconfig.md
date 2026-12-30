# PromptInjectionConfig

Configuration for prompt injection detection guardrail


## Fields

| Field                                                                          | Type                                                                           | Required                                                                       | Description                                                                    |
| ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ | ------------------------------------------------------------------------------ |
| `Threshold`                                                                    | `*float64`                                                                     | :heavy_minus_sign:                                                             | Has no effect: the check looks for fixed phrases, which either match or do not |
| `RejectionMessage`                                                             | `*string`                                                                      | :heavy_minus_sign:                                                             | The message to return when this guardrail is triggered                         |