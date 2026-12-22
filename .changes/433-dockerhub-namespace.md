## Fixed
- README and the Docker Hub mirror notes now name the real Docker Hub repository `yanstd88/9routerx` instead of `yanstd888/9routerx`; the mirror has always pushed to the account in `DOCKERHUB_USERNAME`, and GHCR (`ghcr.io/yanstd888/9routerx`) stays canonical.

## Verification
- Docker Hub API: `yanstd88/9routerx` lists tags `latest`, `1.11`, `1.11.0` (2026-12-22T13:12Z); `yanstd888/9routerx` returns 404.
- Release run `51065360723` mirrors `docker.io/***/9routerx:{latest,1.11,1.11.0}` from the matching GHCR manifest.
