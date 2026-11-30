# Changelog

## [v0.37.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.37.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.36.1...v0.37.0)

### Features

- **serverless**: show space metrics totals and add --totals-only ([c041034](https://github.com/qdrant/qcloud-cli/commit/c04103427640c0614948f99dbe3197c578474a18))
- **serverless**: add --order-by to space metrics summary (#266) ([575016d](https://github.com/qdrant/qcloud-cli/commit/575016d74b6a11a8c4746747445b6ee2fe24c1a6))
- **serverless**: add space metrics inference command (#267) ([0bd8ba7](https://github.com/qdrant/qcloud-cli/commit/0bd8ba7adb61790b1df9853198db49c412fb1e3d))
- **serverless**: add sample dataset commands for spaces (#268) ([03d218a](https://github.com/qdrant/qcloud-cli/commit/03d218a0704668d2a121e0acd66065074e1a9562))
- **serverless**: add usage command with the billed usage per space (#269) ([f48f3ab](https://github.com/qdrant/qcloud-cli/commit/f48f3ab71d35b72f8f98301ed9d73454512a238b))

### Bug Fixes

- keep the total size in paginated list output (#263) ([5d06ea2](https://github.com/qdrant/qcloud-cli/commit/5d06ea2182628d099eecde8dec9c09fd7fa0da31))
- **serverless**: keep the totals in space metrics output ([c041034](https://github.com/qdrant/qcloud-cli/commit/c04103427640c0614948f99dbe3197c578474a18))
- **release**: resolve the default branch through its full ref in the guard (#260) ([188ca5b](https://github.com/qdrant/qcloud-cli/commit/188ca5bf7678f2247a81cf30caf9ab4a8ca92369))

## [v0.36.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.36.1)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.36.0...v0.36.1)

### Bug Fixes

- **deps**: bump golang.org/x/net to v0.62.0 for CVE-2026-78661 (#250) ([ca1e470](https://github.com/qdrant/qcloud-cli/commit/ca1e470c27b886919d45063bef1a766c48aafc51))

## [v0.36.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.36.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.35.0...v0.36.0)

### Features

- **cluster**: add cluster and node metrics to CLI (#234) ([ec64a1c](https://github.com/qdrant/qcloud-cli/commit/ec64a1c17770f3cd1b9de5490397d884b187bfdd))

## [v0.35.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.35.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.34.0...v0.35.0)

### Features

- **cluster**: suggest closest packages when no package matches (#235) ([cf9832a](https://github.com/qdrant/qcloud-cli/commit/cf9832ae5d647fafd61d6e85aa68ff53032019cb))
- **serverless**: add indexed size and size warning settings for spaces (#246) ([9f6d602](https://github.com/qdrant/qcloud-cli/commit/9f6d60205dd60b03eb6393fea7abf1bcd781ffb6))
- **booking**: Use authenticated listPackages API when authenticated (#245) ([80f9c8b](https://github.com/qdrant/qcloud-cli/commit/80f9c8bf3825912bf85adbd9f44aa5c950b86e1e))

## [v0.34.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.34.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.33.0...v0.34.0)

### Features

- **auth**: add auth login, logout, status, token, and discover commands ([8b7e05f](https://github.com/qdrant/qcloud-cli/commit/8b7e05f1b5ce71ce10a76505ad5db5fa0608ff7b))
- **context**: create a context per granted account after oauth login ([8b7e05f](https://github.com/qdrant/qcloud-cli/commit/8b7e05f1b5ce71ce10a76505ad5db5fa0608ff7b))
- **auth**: built-in oauth client id for staging (#240) ([0abecd9](https://github.com/qdrant/qcloud-cli/commit/0abecd98b21a635b381a28b51bfba2beb304e807))
- **auth**: built-in oauth client id for production (#241) ([55bf0bf](https://github.com/qdrant/qcloud-cli/commit/55bf0bf53847c08cdb62951f2bd5313d40c93e88))

## [v0.33.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.33.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.32.0...v0.33.0)

### Features

- Add support for audit logging output (#231) ([450029f](https://github.com/qdrant/qcloud-cli/commit/450029faa88e8a98b64733d8a0875af27314be70))
- **disk-scale-down**: lower the cluster disk only with --allow-disk-decrease (#225) ([afef6e3](https://github.com/qdrant/qcloud-cli/commit/afef6e333cf4345a17c381fe62a0e72b0d949898))

## [v0.32.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.32.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.31.0...v0.32.0)

### Features

- **cluster**: add alerts list command ([23eaa0a](https://github.com/qdrant/qcloud-cli/commit/23eaa0a0cb083cbbc8f662094c131eabad02132f))

## [v0.31.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.31.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.30.0...v0.31.0)

### Features

- **serverless**: add cloud-region list and describe commands ([8ef136e](https://github.com/qdrant/qcloud-cli/commit/8ef136eba59c63911e1fc5a4cc9664d3bad10b4e))
- **serverless**: add quota command ([8ef136e](https://github.com/qdrant/qcloud-cli/commit/8ef136eba59c63911e1fc5a4cc9664d3bad10b4e))
- **serverless**: add space metrics summary and usage commands ([8ef136e](https://github.com/qdrant/qcloud-cli/commit/8ef136eba59c63911e1fc5a4cc9664d3bad10b4e))
- **serverless**: add space alert list command ([8ef136e](https://github.com/qdrant/qcloud-cli/commit/8ef136eba59c63911e1fc5a4cc9664d3bad10b4e))
- **cluster**: accept relative durations in logs --since and --until ([8ef136e](https://github.com/qdrant/qcloud-cli/commit/8ef136eba59c63911e1fc5a4cc9664d3bad10b4e))

## [v0.30.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.30.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.29.0...v0.30.0)

### Features

- **serverless**: Add serverless space commands (part1) (#210) ([abe70f0](https://github.com/qdrant/qcloud-cli/commit/abe70f08b60928bba2f246cb9769bf5bd348b532))

## [v0.29.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.29.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.28.1...v0.29.0)

### Features

- **inference**: add inference root command with model list ([40ffffb](https://github.com/qdrant/qcloud-cli/commit/40ffffb57d0587b9db4bce1811b130c626c648bc))

### Bug Fixes

- change list packages from using authenticated calls to the global alternative ([40ffffb](https://github.com/qdrant/qcloud-cli/commit/40ffffb57d0587b9db4bce1811b130c626c648bc))

## [v0.28.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.28.1)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.28.0...v0.28.1)

### Bug Fixes

- **hybrid**: add custom cluster-domain flag ([db13701](https://github.com/qdrant/qcloud-cli/commit/db1370110dcba722209d8e3d6f1faa78c3e73d5c))

## [v0.28.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.28.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.27.1...v0.28.0)

### Features

- Warn before scaling a cluster below its memory usage (#199) ([7ace2b9](https://github.com/qdrant/qcloud-cli/commit/7ace2b9f07349f9baafb8353e5e3ac0f616dc31c))

## [v0.27.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.27.1)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.27.0...v0.27.1)

### Bug Fixes

- **cd**: do not wait for the Apple notarization verdict (#196) ([2890c39](https://github.com/qdrant/qcloud-cli/commit/2890c39f8d2052225c46423d0eb3db086650bd97))

## [v0.27.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.27.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.26.1...v0.27.0)

### Features

- introduce macOS notarization for the darwin binary (#194) ([6ca23d8](https://github.com/qdrant/qcloud-cli/commit/6ca23d826889c05be94dfb6a6d75d3de137eb047))

## [v0.26.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.26.1)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.26.0...v0.26.1)

### Bug Fixes

- **cd**: make the docs sync job open a PR (#190) ([fc5281a](https://github.com/qdrant/qcloud-cli/commit/fc5281a83adf6854c048552adf21f3a2d6d1d822))

## [v0.26.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.26.0)

[Compare to previous version](https://github.com/qdrant/qcloud-cli/compare/v0.25.0...v0.26.0)

### Features

- add docs syncing script, but make it golang (#187) ([fc9b79d](https://github.com/qdrant/qcloud-cli/commit/fc9b79d8db080e24259d9d2f76183114ff0822e3))

## [v0.25.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.25.0)

### Features

- add qcloud user delete command (#163)
- **cluster**: add cluster dashboard command to open up a browser tab with the qdrant web ui automatically authenticated

## [v0.24.2](https://github.com/qdrant/qcloud-cli/releases/tag/v0.24.2)

### Bug Fixes

- disallow releaser-pleaser on forks (#139)

## [v0.24.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.24.1)

### Bug Fixes

- resolve named packages with multi-az flag (#131)

## [v0.24.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.24.0)

### Features

- avoid self upgrade with homebrew (#127)

## [v0.23.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.23.0)

### Features

- add e2e initial tests that check on cluster creation flow (#119)

### Bug Fixes

- **cd**: bump goreleaser and use homebrew_casks to publish homebrew (#123)

## [v0.22.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.22.0)

### Features

- include qc-trace-id in gRPC error messages (#120)

## [v0.21.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.21.0)

### Features

- add docs generation from the cobra commands so that further LLM (#116)

## [v0.20.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.20.0)

### Features

- introduce automatic registration of --no-headers on list commands and cloud-provider list to use it (#109)
- add account and account member commands (#108)
- add role management commands (#107)
- add user management commands (#102)
- use OutputTable with --no-headers support in all list commands (#112)

## [v0.19.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.19.0)

### Features

- management api key commands (#98)

## [v0.18.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.18.0)

### Features

- add cluster create-from-backup command (#96)

## [v0.17.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.17.0)

### Features

- add cluster logs command (#94)

## [v0.16.2](https://github.com/qdrant/qcloud-cli/releases/tag/v0.16.2)

### Bug Fixes

- remove multi-az flag from the cluster scale command, as that is a (#92)

## [v0.16.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.16.1)

### Bug Fixes

- remove the default string from the nodes flag help message, since it's already rendered by cobra (#90)

## [v0.16.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.15.0)

### Features

- Merged the `hybrid cluster` commands into `cluster`. This is a breaking change. e.g. `qcloud cluster list` now lists both managed cloud and hybrid cloud clusters.
- Moved the `cluster package` commands into a root `package` command. This is a breaking change. e.g. `qcloud package list`

## [v0.15.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.15.0)

### Features

- hybrid cloud environments command initial implementation (#68)

## [v0.14.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.14.0)

### Features

- add --wait flag to cluster key create command (#73)

## [v0.13.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.13.0)

### Features

- add --version flag to cluster update command (#69)

## [v0.12.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.12.1)

### Bug Fixes

- improve root command long help text and use more descriptive errors when account id or api key are missing (#66)

## [v0.12.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.12.0)

### Features

- add the option to use a helper command to retrieve api key securely instead of storing it in plain text (#59)

### Bug Fixes

- readme quickstart commands (#61)

## [v0.11.2](https://github.com/qdrant/qcloud-cli/releases/tag/v0.11.2)

### Bug Fixes

- poll immediately when waiting for cluster health (#56)

## [v0.11.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.11.1)

### Bug Fixes

- fix scale confirm prompt line order (#49)
- change ParseMillicores to use math.Round instead of truncation using a cast (#51)
- avoid double -dev in the version variable when building with make (#53)
- use getter methods to retrieve phase when scaling a cluster for nil safety (#54)

## [v0.11.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.11.0)

### Features

- add --multi-az to the cluster scale command (#45)

### Bug Fixes

- stricter context setting (#47)

## [v0.10.2](https://github.com/qdrant/qcloud-cli/releases/tag/v0.10.2)

### Bug Fixes

- add installation instructions in the readme, change the releases with a format that allows to download latest without the version in the filename (#43)

## [v0.10.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.10.1)

### Bug Fixes

- rework --label on cluster update to add/update and remove instead (#40)
- change the allow-ips to allow-ip, make it behave like the --label (#42)

## [v0.10.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.10.0)

### Features

- add remaining database configuration cluster update (#38)

## [v0.9.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.9.0)

### Features

- add --disk-performance flag to the 'cluster create' and 'cluster scale' commands (#35)

## [v0.8.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.8.0)

### Features

- cluster scale command (#33)

## [v0.7.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.7.1)

### Bug Fixes

- add command completion for cloud-provider and cloud-region flags for packages (#30)
- parse resources into a full struct so that maintaining resource quantities is easier (#32)

## [v0.7.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.7.0)

### Features

- move cloud-provider and cloud-region subcommands as root commands (#27)

## [v0.6.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.6.1)

### Bug Fixes

- package upgrade simplification (#24)

## [v0.6.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.6.0)

### Features

- add --gpu flag on cluster create that filters packages properly (#22)

## [v0.5.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.5.0)

### Features

- add self-uprade command to autoinstall releases (this won't work until the repo is public) (#20)

## [v0.4.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.4.1)

### Bug Fixes

- normalize resources to allow users to set cpu and ram in an easier (#16)
- package matching now uses cpu and ram (#18)

## [v0.4.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.4.0)

### Features

- add support for gpu and multi-az (#13)

### Bug Fixes

- clarify quick start commands for creating a cluster and hint the user to create a key (#15)

## [v0.3.1](https://github.com/qdrant/qcloud-cli/releases/tag/v0.3.1)

### Bug Fixes

- checkout so that it fetches tags in the build workflow (#10)
- correctly match dist files in the build workflow and fetch 0 to retrieve tag information so that goreleaser can see tags (#12)

## [v0.3.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.3.0)

### Features

- backup schedule commands (#5)

## [v0.2.0](https://github.com/qdrant/qcloud-cli/releases/tag/v0.2.0)

### Features

- add backup management commands (#1)
