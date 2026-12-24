## Added

- Provider footer strip now covers all three completion lanes — Chat Completions (`/v1/chat/completions`), Claude Messages (`/v1/messages`) and OpenAI Responses (`/v1/responses`) — for both non-stream and streaming responses. Non-stream responses remove a recognised provider footer from the answer before the 9RouterX footer is added; streaming responses strip per event with no new holdback, and a provider footer split across two deltas passes through unchanged (fail-open) on every lane. Patterns remain an allowlist, suffix-only, with no regex.
