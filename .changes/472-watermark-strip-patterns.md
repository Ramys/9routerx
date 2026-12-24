## Added

- Watermark footer strip matcher: an allowlist of provider footer signatures (`ProviderFooterPatterns`, template `*Generated with ...*` plus documented TODO slots for verified footers) and `stripProviderFooter`, which removes one recognised footer only from the end of `message.content` (suffix match, optional `---`/`\n\n---` separator, trailing whitespace tolerated; no regex, never matches mid-content). Wiring into the non-stream and stream paths follows in the next PRs.
