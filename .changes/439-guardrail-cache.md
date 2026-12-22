### Performance

- Outbound guardrail policy resolution is cached per (repo, API key, model) target instead of running the three per-scope `guardrail_policies` SELECTs on every chat request: the answer (including "no policy") is reused for up to 5 s and dropped immediately when a policy write bumps the repo's new policy generation (`Create/Update/DeleteGuardrailPolicy`).
