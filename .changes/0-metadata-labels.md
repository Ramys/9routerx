## Changed

- The README badge that counts GitHub release asset downloads is now labelled "Downloads (release assets)" and links to the releases page, instead of claiming to count Docker pulls.
- The runtime image carries OCI labels (`title`, `description`, `source`, `url`, `licenses`, `version`), so GHCR and Docker Hub show what 9RouterX is and where it comes from.
- The release workflow passes the resolved version to the image build, keeping `org.opencontainers.image.version` in step with the tag.
