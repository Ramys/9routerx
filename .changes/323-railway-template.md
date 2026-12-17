## Added
- Railway template configuration (`railway.json`) for the Dockerfile, with a `/health` check, a single replica and restart-on-failure policy; the Railway deployment notes now cover the `20128` port, the `/data` volume and the required variables (#313).

## Verification
- Parsed `railway.json`, checked the referenced Dockerfile exists, and cross-checked the documented port, volume, health path and env vars against the Render deployment notes.
