## Added

- Non-stream chat responses now strip a recognised upstream provider footer from the end of `choices[0].message.content` before the 9RouterX footer is injected when `watermarkStripProviders` is on (default follows the watermark): the content ends with the 9RouterX footer only. Content without a recognised footer stays byte-identical, and a 9RouterX footer already present is not duplicated after a strip. The Claude Messages and Responses lanes are untouched.
