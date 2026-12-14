# Release checklist

Run before a tag `vX.Y.Z`. Tick a line with the date and what was seen; a line that cannot be done says why and what unblocks it.

## 0.1.0 alpha (2026-11-15)

- [x] `make check` green (gofmt, vet, `go test -race`, and the same with `-tags release`), 2026-11-15, macOS.
- [x] `make shot` looked at: default window, a gRPC request (dividers, Stream chip), the header with the gear icon.
- [x] README current: features, install, build, collections, client configs, shortcuts, known limitations.
- [x] `CHANGELOG.md` has the version.
- [x] `release.yml` has a dry run (`workflow_dispatch`, builds, no release) and the release job runs only for a tag.
- [x] Golden PNGs regenerated for the gear icon, the gRPC strip and the dialog style, 2026-11-15, in a container like CI; the PNGs looked at, the whole set green and identical over three runs.
- [x] Golden PNGs regenerated for the bold collection root and Ctrl+Shift+W on the Shortcuts page (every scene that shows the tree), and `tree-two-collections` and `tree-empty` added, 2026-11-15, in a container like CI; the new PNGs and the changed ones looked at, the whole set green and identical over three runs.
- [x] Golden `file-browser` added (the in-app file browser with its footer hint, path field masked), 2026-11-15, in a container like CI; the PNG looked at, no other PNG changed, the whole set green and identical over three runs.
- [x] Golden PNGs regenerated for the sample's new gRPC request (every scene that shows the sample tree, and the Proto tab in `request-grpc` and `request-tabs`), and `grpc-proto-files` and `grpc-proto-error` added (task 070), 2026-11-15, in a container like CI; the new and changed PNGs looked at, `sent-log` kept (only masked times differed), the whole set green and identical over three runs.
- [ ] **Blocked: run the dry run on GitHub.** Needs the branch pushed; the program never pushes. Unblock: push, Actions, release, Run workflow; download the three artifacts.
- [ ] **Blocked: run the program on Windows and macOS** (the user closed task 031 unrun on 2026-11-07, so both stay untested until this is done): window, HiDPI, clipboard, file dialogs, browser opener, fonts, shortcuts. Unblock: a machine or a CI runner with a display.
- [x] Welcome dialog (`-welcome` screenshot) looked at, 2026-11-16, Linux; its golden scene is not added yet: goldens are drawn in a container like CI (see below).
- [ ] Tag and push `v0.1.0-alpha` (the user's step).

## 0.1.0 beta.1

- [x] Golden PNGs and dumps regenerated for the version in the status bar, 2026-12-08, in a container like CI (podman, `--init`, else `xvfb-run` hangs as the first process); only the version, the Log button and masked times differ, green over two more runs.
- [x] Dry run of `release.yml` (run 47957795149), 2026-12-08: four archives, `checksums.txt` (all OK) and the library pin; brew install, test and audit green on macOS arm64 and Linux amd64; Linux arm64 built, not install-tested. The Linux amd64 binary drew its window under Xvfb.
- [x] `TAP_TOKEN` secret set on the repository (contents write on `gascoigne-ai/tap`), 2026-12-08.
- [x] `backend/wgpu/v0.0.1` tagged in `uitoolkit` and required by that tag, branch merged to `main`, 2026-12-08.
- [x] Tag and push `v0.1.0-beta.1`, 2026-12-08: pre-release published with its files, `gascoigne-workshop-beta` written to the tap.

## 0.1.0 beta.2

- [x] `make check` green on Linux under `xvfb-run -a`, 2026-12-12.
- [x] Golden PNGs regenerated for the version in the status bar, 2026-12-12, in the `workshop-gold` container (podman, `--init`); text dumps and the settings dialog digest follow the version.
- [x] `CHANGELOG.md` and the welcome notes have the version.
- [ ] No dry run of `release.yml` before the tag: the tag push ran the release directly.

## Next release

- [x] `uitoolkit` root required at `v0.0.2` (drops `markup`, `Sizes.Scope` renamed `Sizes.Named`), backends kept at `v0.0.1`, 2026-12-10.

## Every release

- [ ] `make check` green, on Linux under `xvfb-run -a` so the golden scenes run.

Goldens are drawn under software GL, so they are regenerated on Linux like CI, not on macOS: an `ubuntu:24.04` image with the apt packages of `.github/actions/ebitengine-deps/action.yml` (`xvfb` included) and Go from `go.mod`, run `--platform linux/amd64` with the repo mounted, then `xvfb-run -a go test ./e2e -run TestGoldenScenes -update`.
Look at every changed PNG, then run the set three times without `-update`: all green.
- [ ] `version` in `internal/ui/window/window.go` is the tag.
- [ ] `CHANGELOG.md` and the README's feature list match what the program does.
- [ ] The dry run of `release.yml` produced both Linux tarballs, the macOS zip (the app with `libwgpu_native.dylib` in `Contents/Frameworks`, signed ad hoc) and `checksums.txt`, and its `brew` jobs passed: the formula on Linux, the cask on macOS (app signed, not quarantined, `gascoigne-workshop` on the PATH, library loads).
