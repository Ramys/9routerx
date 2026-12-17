## Changed
- The optional Docker Hub mirror now copies the GHCR manifest with `docker buildx imagetools create` instead of rebuilding the image, so both registries serve the same digest and GHCR stays the source of truth; the README lists both pull commands (#314).

## Verification
- Parsed `release.yml` as YAML, checked the mirror step stays gated on the Docker Hub secrets and a successful login with `continue-on-error`, and exercised the `type=raw,value=...` tag parsing. The real push needs the owner's Docker Hub secrets.
