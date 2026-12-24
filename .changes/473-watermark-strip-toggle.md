## Added

- New setting `watermarkStripProviders` (default: follows `watermarkEnabled`; explicit value wins) wired through `SettingsData`/`parseSettings`, `GetWatermarkConfig` (now returns `enabled, text, strip`), the router adapter, and both `middleware.WatermarkConfig`/`config` snapshots (kept in sync for the `SetWatermarkSource` conversion). The dashboard settings key allowlist and the watermark cache invalidation cover the new key. Behaviour of the footer itself is unchanged until the strip path lands.
