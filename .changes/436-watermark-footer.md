## Added

- API-key `/v1/chat/completions` responses now carry an operator-configurable footer line (`watermarkText`, default `9RouterX - https://yanstd888.github.io/9routerx/`; `watermarkEnabled`, default on) appended to non-streaming content and as one delta chunk before `data: [DONE]` when streaming; live-updatable via `/api/settings` without restart.
