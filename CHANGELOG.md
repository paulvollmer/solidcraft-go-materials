# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.0] - 2026-12-31

### Changed

- Require `github.com/paulvollmer/solidcraft-go` `v0.2.1`.
- Bump the SolidCraft CLI pin in CI from `0.65.0` to `0.78.0`.

## [0.1.0] - 2026-12-25

### Added

- Material functions for metals, polymers, ceramics, composites, and other.
  Each function returns `material.Create` for `MaterialCreate` and `MaterialAssign`.
  The first set was 101 materials.
- A schema 1 physical card on each material, filled only for properties the spec records.
  Density, colour, opacity, and an opaque PBR look come from the same spec.
- Godoc on each material function. The comment has the spec description and every recorded property.
  A missing field is omitted. A recorded zero is kept. The returned `material.Create` value is unchanged.
- `option.WithColor` to replace the spec colour. Each function takes `opts ...option.Option`.
  A call with no options still uses the spec colour. Density, opacity, PBR, and the physical card stay as they are.
- Eighteen grades that had no counterpart in the Fieldcraft material set:
  structural steels S235, S275JR, S355, and S460N;
  engineering steels C45+QT and 42CrMo4+QT;
  SA-106 Grade B, SA-516 Grade 70, API 5L X52, API 5L X65, SA-387 Grade 11 Class 2, and SA-387 Grade 22 Class 2;
  gray cast iron EN-GJL-250 and ductile cast iron EN-GJS-400-15;
  aluminium 5083-H111, 6063-T6, and 6082-T6;
  brass CuZn37 R350.
  The library now has 119 materials.
- `examples/showcase`, with one box per material and a `make showcase` target.
- `internal/gen`, run with `make gen`, which writes one `*.gen.go` file per YAML spec.
- Dual license: MIT and Apache-2.0.
- GitHub Actions CI on push to `main` and on pull requests.
- Dependabot for Go modules and GitHub Actions.

### Changed

- Require `github.com/paulvollmer/solidcraft-go` `v0.0.0-20261217182415-baea6f487b83`.
- Bump `actions/checkout` from 4 to 7 and `actions/setup-go` from 5 to 7.

[unreleased]: https://github.com/paulvollmer/solidcraft-go-materials/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/paulvollmer/solidcraft-go-materials/releases/tag/v0.2.0
[0.1.0]: https://github.com/paulvollmer/solidcraft-go-materials/releases/tag/v0.1.0
