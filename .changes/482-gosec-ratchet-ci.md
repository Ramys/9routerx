## Added

- CI now ratchets gosec: the Lint job installs gosec pinned to `v2.31.0` and runs `scripts/gosec-ratchet.sh`, which compares the JSON report's issue count against `.gosec-baseline` (652 on the linux CI tree after the two justified `//#nosec` annotations) — a PR fails when the count grows, and dropping below the baseline prints a reminder to lower the pin in the same PR. The baseline file is one line with the regenerate command in a trailing comment.
