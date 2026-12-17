## Added
- Unraid Community Apps template for the published GHCR image (`packaging/unraid/9routerx.xml`), mapping port `20128` and persisting `/data` (#311).

## Verification
- Parsed the XML and asserted the port, volume and environment against `Dockerfile` and `docker-compose.yml`.
