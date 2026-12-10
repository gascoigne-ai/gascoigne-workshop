status: blocked
kind: chore
commit: build(deps): require uitoolkit v0.0.2, which drops markup
scope: go.mod,go.sum,.harness/release.md
depends_on: 232-drop-sizes-build

# Require the toolkit without templates

Goal: uitoolkit v0.0.2 deletes `markup` (its task 024). Move the workshop to it so the two repos agree.

## Blocked: needs uitoolkit v0.0.2 tagged and pushed (the user's step)
Unblock: the user tags the uitoolkit root module `v0.0.2` after its task 024 and sets this task to `todo`.

## Items
- [ ] `go get github.com/gascoigne-ai/uitoolkit@v0.0.2`, then `go mod tidy`; the backends stay at v0.0.1.
- [ ] `go list -m all | grep uitoolkit` shows the root at v0.0.2 and both backends at v0.0.1 (minimum version selection, no backend retag); paste it in the report.
- [ ] `release.md`: a line for the toolkit bump under the next release.

Model: unchanged

## Acceptance
- `make check` green in the CI-like container (`xvfb-run -a`), with a temp `HOME` and `XDG_*`; `.dump` files and golden PNGs unchanged.
