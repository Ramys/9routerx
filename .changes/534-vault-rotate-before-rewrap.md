## Fixed
- Vault rotation now installs the new master key before re-wrapping the stored
  DEKs. The old order wrote rows under the new key while the vault still held
  only the old one, so an error or crash mid-pass left those rows permanently
  unreadable. With the old key in the previous slot, every partial state stays
  readable.
- `Vault.Rotate` to the key that is already current is a no-op, so a retried
  rotation does not push the still-needed old key out of the previous slot.

## Verification
- `TestRotateToCurrentKeyIsNoOp`, plus the existing vault and rewrap tests.
