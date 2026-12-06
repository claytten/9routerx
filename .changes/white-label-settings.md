## Added
- White-label branding card in Settings (new card after Global System Prompt).
  Seven keys replace the hard-coded `9RouterX` branding: `appName`, `appLogoUrl`,
  `appDescription`, `appTagline`, `loginLogo`, `trayAppName`, `trayIcon` — each
  normalised on write and read (trim, rune/char cap, non-string rejected) and a
  logo URL accepted only as `https://` or an absolute local path (`/`, not `//`).
- Logo upload (`POST /api/settings/logo`, multipart `file`; PNG/SVG/WebP/JPEG,
  max 2 MB). Saved as a fixed `logo.<ext>` under `DATA_DIR/uploads`, old
  extension removed on replace, client filename never used as a path component;
  `appLogoUrl` is auto-written to `/uploads/logo.<ext>`. `GET /uploads/*` serves
  only that fixed file (other paths 404) with `nosniff` and an SVG-scoped CSP.
- Branding reaches the consumers: Sidebar and `LoginView` (name/tagline/logo via
  auth status), and the tray companion reads `trayAppName`/`trayIcon` from the
  loopback `GET /api/settings`, falling back to the embedded defaults.

## Why
- Parity with `upstream 9router-go white-label branding` — behaviour ported from
  the upstream reference, not a code transliteration. `9routerx` originally
  removed this feature on purpose; this reverses that decision at full scope.

## Notes
- Task 5 finding: `SettingsData` was deliberately **not** given branding fields.
  The upstream fields exist but their fill path is dead in the reference; the raw
  settings map is the real carrier here.

## Verification
- Full gate suite run by the controller once all tasks land: `go test ./...`,
  `make vet-svelte`, `go test ./web/...`, and the cross-build with
  `CGO_ENABLED=0`. `CHANGELOG.md` untouched (fragment only, §7.6).
