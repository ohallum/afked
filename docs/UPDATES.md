# Automatic updates

AFKed updates itself without a reinstall (founder, 2026-12-11).

## How it works

1. A new version reaches `main` → `.github/workflows/publish-update.yml` builds `AFKed.exe`, signs a manifest (`update.json`: version, download address, SHA-256, Ed25519 signature) with the `UPDATE_SIGNING_KEY` secret and publishes both as a GitHub Release `vX.Y.Z`.
2. Every installed AFKed checks `https://github.com/ohallum/afked/releases/latest/download/update.json` 3–8 minutes after start, then every 6–7 hours (and from the tray's "Check for updates").
3. It accepts the manifest only if the signature matches the public key built into the app (`internal/update.PublicKey`) and the download is on AFKed's own releases page; the downloaded file must match the SHA-256.
4. It swaps the file only when no game is running and AFKed is closed: the running `AFKed.exe` is renamed `AFKed.old.exe`, the new build takes its name, starts with `-after-update`, asks the old copy to exit and deletes it. Any failure puts the old file back.
5. Microsoft Store builds skip all of this (the Store updates them).

Cost: $0 (GitHub Releases on a public repository; one small manifest request per PC every ~6 h, plus a ~9 MB download per release).

## One-time setup (founder)

Updates stay off until both steps are done. Claude can't do these: they involve a secret and making builds publicly downloadable.

1. **Make the key** (on your PC, in the repo folder): `go run ./cmd/updatesign -genkey`
   - The long line it prints is the **private key**. In GitHub open the repo › Settings › Secrets and variables › Actions › New repository secret, name it `UPDATE_SIGNING_KEY`, and paste that line as the value. Don't share or save it anywhere else.
   - Send Claude the **public key** it shows (safe to share); it gets built into AFKed's next release.
2. **Allow publishing:** in the same Actions settings page, under Variables, add `UPDATES_PUBLISH` = `true`. This makes each release's `AFKed.exe` downloadable from the public repo's Releases page.

The first release built with the public key installs by hand (test kit); every release after it updates on its own.
