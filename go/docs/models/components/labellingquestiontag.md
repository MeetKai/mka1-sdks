# LabellingQuestionTag

One tag a spans question can put on a marked part of the text.


## Fields

| Field                                                                                 | Type                                                                                  | Required                                                                              | Description                                                                           |
| ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------- |
| `ID`                                                                                  | `string`                                                                              | :heavy_check_mark:                                                                    | Tag id, like a question id; unique in the question, it is what a marked span records. |
| `Label`                                                                               | `string`                                                                              | :heavy_check_mark:                                                                    | Text shown to the labeller for this tag, at most 200 characters.                      |