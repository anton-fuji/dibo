# Changelog

All notable changes to this project are documented in this file.

## [0.4.3](https://github.com/anton-fuji/dibo/compare/v0.4.2...v0.4.3) (2026-12-26)


### Bug Fixes

* **cli:** scope recursive rules and preserve CLI paths and output ([#36](https://github.com/anton-fuji/dibo/issues/36)) ([8582264](https://github.com/anton-fuji/dibo/commit/85822643143b65610a6a69c5cb6f193f4fee00c0))
* **homebrew:** install published binaries without Go ([003007f](https://github.com/anton-fuji/dibo/commit/003007f0674c01a27fb05db1aad587635ee4eb97))
* **homebrew:** install published binaries without Go ([32a8820](https://github.com/anton-fuji/dibo/commit/32a88203baf63394ed2b9d750cd82a6fb313457b))
* preserve .dockerignore exclusions and check nested projects ([#35](https://github.com/anton-fuji/dibo/issues/35)) ([cdb238c](https://github.com/anton-fuji/dibo/commit/cdb238c8186d3327a5458cbb70e53200aa866ed2))

## [0.4.2](https://github.com/anton-fuji/dibo/compare/v0.4.1...v0.4.2) (2026-12-09)


### Features

* add C Elixir Dart Swift and Scala templates ([73c9444](https://github.com/anton-fuji/dibo/commit/73c94443310bc4f057d6d5eb5c128e237d57c7e6))
* add native template completion and selection ([835e81f](https://github.com/anton-fuji/dibo/commit/835e81f30870b93254e17a082add5b1b135a405f))
* add safe automatic and recursive detection ([e5496cf](https://github.com/anton-fuji/dibo/commit/e5496cf3788631af385b72e78ea6b3eeb41bf52b))
* add version command ([39e0f6b](https://github.com/anton-fuji/dibo/commit/39e0f6b362f173429eee34cd895fcfb9ac80f30f))
* detect additional project types ([0699f38](https://github.com/anton-fuji/dibo/commit/0699f38b88a10781a1b7d48b933780512f07b703))
* evaluate and explain Docker ignore rules ([bee019f](https://github.com/anton-fuji/dibo/commit/bee019fd5399c997682c5341e9a2e30a67270551))
* expose project detection evidence ([1f4e2c3](https://github.com/anton-fuji/dibo/commit/1f4e2c3bf957509959128892a03a16d4b3f7fa27))
* improve template selection and Docker ignore diagnostics ([31b6520](https://github.com/anton-fuji/dibo/commit/31b652080337e5948ef169c96116a4c5f99563f3))
* show detection evidence in detect ([fc42704](https://github.com/anton-fuji/dibo/commit/fc4270443c98c5dbda73fcdbee0d044988411167))


### Bug Fixes

* normalize embedded template line endings ([547c632](https://github.com/anton-fuji/dibo/commit/547c632911e62f6e10dc13158ca99be1a4bd27ab))
* satisfy golangci lint for auto detection ([86ba616](https://github.com/anton-fuji/dibo/commit/86ba6163269047cfed92f5111098cd43db162886))

## [0.4.1](https://github.com/anton-fuji/dibo/compare/v0.4.0...v0.4.1) (2026-08-01)


### Bug Fixes

* display dibo version ([4d309c7](https://github.com/anton-fuji/dibo/commit/4d309c79b5fbf7e234804e3cbfc3203623420503))
* display dibo version ([11bbb0d](https://github.com/anton-fuji/dibo/commit/11bbb0d86e01e070c00dbb81ab90b4538c44191f))

## [0.4.0](https://github.com/anton-fuji/dibo/compare/v0.3.1...v0.4.0) (2026-08-01)


### Features

* **homebrew:** publish source-built formula ([2ed891e](https://github.com/anton-fuji/dibo/commit/2ed891e8db4cb78d17dac402cecae981a6523edb))
* **homebrew:** publish source-built formula ([62e3b54](https://github.com/anton-fuji/dibo/commit/62e3b549437257b2cd902007684cb21393781bf0))

## [0.3.1](https://github.com/anton-fuji/dibo/compare/v0.3.0...v0.3.1) (2026-08-01)


### Bug Fixes

* **release:** replace existing assets on retry ([97d12b4](https://github.com/anton-fuji/dibo/commit/97d12b40078982df7887f79094745fb45642a2ee))
* **release:** replace existing assets on retry ([b7bbd12](https://github.com/anton-fuji/dibo/commit/b7bbd12ec7843f580fb3add8563807a65b8a7bbd))

## [0.3.0](https://github.com/anton-fuji/dibo/compare/v0.2.0...v0.3.0) (2026-08-01)


### Features

* **cmd:** add detect command and dockerignore validations ([bb4e78c](https://github.com/anton-fuji/dibo/commit/bb4e78c728042d6bd9dca04220a12f2082230e9e))
* **cmd:** add interactive mode ([d432fc1](https://github.com/anton-fuji/dibo/commit/d432fc11ebe309b8e5a0ca8167d186dd00090a96))
* **devops:** release automation ([9923c8c](https://github.com/anton-fuji/dibo/commit/9923c8c9c7cb7b04d20fe4068074948f50bef8d2))

## [0.2.0] - 2026-05-30

### Added

- Nix Flake packaging and shell completions.
- Built-in templates for common languages and sensitive files.
