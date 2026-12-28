## Fixed
- The virtual display used by headed web-logins on a displayless Linux host is
  now restartable. A `sync.Once` that never reset meant that after
  `stopVirtualDisplay` the next request got an empty `DISPLAY` with no error,
  and one transient Xvfb start failure disabled the feature for the whole
  process. The start is retried, and a stopped Xvfb process is reaped.

## Verification
- `TestAcquireVirtualDisplayRestartsAfterStopAndError` covers start, stop,
  restart, a failing start and the retry after it.
