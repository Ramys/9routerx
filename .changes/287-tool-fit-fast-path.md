## Fixed
- `FitToolNames` skimmed the body for tool-related tokens before unmarshaling, but the branch was empty: every request paid the unmarshal/marshal round trip even when nothing needed fitting. The body is now returned unchanged when none of the tokens is present.
- Review follow-up (yanstd888, coderabbitai): the restored fast path was too broad — it checked only quoted declaration tokens, so a history-only request with a long tool-result name (`role:"tool"` with `tool_call_id`, legacy `role:"function"`, or a Responses `custom_tool_call` input item) returned early and skipped fitting, letting >64-char names reach upstream (HTTP 400) with no restore map. The early return now fires only when no name-bearing shape can exist: every such shape contains the substring `tool` or `function`, and the Responses `input` array is gated explicitly because `applyName` records the `name` of any input item.

## Verification
- `go test ./internal/translator/` passes, including the existing `TestFitToolNames_NoTools` and the fuzz entrypoints; `go build ./...` is clean.
- New regression tests (`TestFitToolNames_LongToolResultNameWithoutDeclarationTokens`, `TestFitToolNames_LongLegacyFunctionResultName`, `TestFitToolNames_LongCustomToolCallInputName`) fail against the previous token list and pass with the substring gate.
