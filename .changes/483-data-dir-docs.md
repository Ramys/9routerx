## Fixed

- Sharing `~/.9router` with another application is now called out explicitly in the README (any tool, not only legacy 9Router): point 9RouterX at its own directory with `DATA_DIR` or open a specific file with `DB_PATH`; the `core schema: database schemaVersion ... is newer than this binary supports` refusal usually signals that path conflict rather than an old build, and the error message itself now hints at `DATA_DIR`/`DB_PATH`. The refusal logic and the default data path are unchanged.
