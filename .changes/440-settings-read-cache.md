### Performance

- The per-request settings reads — the guardrail kill-switch (`GetGuardrailsEnabled`) and the global rate-limit fallback (`GetRateLimitDefaults`) — are cached against a settings generation counter that every settings write bumps, so the chat hot path pays an atomic load instead of a settings SELECT plus JSON parse; writers that touch the row outside the normal path (backup restore, provider-node rename) invalidate it immediately, with a 5 s TTL as a backstop.
