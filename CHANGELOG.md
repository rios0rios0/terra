# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This file is not edited by hand. Every change writes its own fragment under
`.changes/unreleased/` with [chlog](https://github.com/luizjhonata/chlog), and a release compiles
the pending fragments into a version section here — so two branches each adding an entry no
longer touch the same lines, and a rebase that used to conflict on this file now conflicts on
nothing.

When a new release is proposed:

1. Create a new branch `bump/x.x.x` (this isn't a long-lived branch!!!);
2. The fragments pending under `.changes/unreleased/` are compiled into a version section by `chlog batch auto && chlog merge` ([AutoBump](https://github.com/rios0rios0/autobump) does this for you — it reads the fragments directly);
3. Open a Pull Request with the bump version changes targeting the `main` branch;
4. When the Pull Request is merged, a new Git tag must be created using [GitHub environment](https://github.com/rios0rios0/terra/tags).

Releases to productive environments should run from a tagged version.
Exceptions are acceptable depending on the circumstances (critical bug fixes that can be cherry-picked, etc.).

## [Unreleased]

## [1.20.1] - 2026-12-29

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.6.0` to `v0.7.0` and `github.com/rios0rios0/testkit` from `v0.3.11` to `v0.4.0`

### Fixed

- fixed `terra install` stopping on a machine without Terraform while the HashiCorp version service is down: when that service fails, it now looks up the latest Terraform version in the GitHub releases of Terraform

## [1.20.0] - 2026-12-23

### Added

- added `.github/CODEOWNERS` naming `@rios0rios0` the code owner of every path, so the code-owner review the default branch requires needs the owner's approval
- added a build provenance check to `install.sh`: when the GitHub CLI (`2.51.0` or later) is installed, `gh attestation verify` must prove, from the `attestation.jsonl` the release publishes, that the shared Go binary workflow of `rios0rios0/pipelines` built the archive from this repository on a GitHub-hosted runner, or nothing is installed; with such a `gh`, a release from `1.19.0` on whose `attestation.jsonl` cannot be downloaded is installed only when `gh` holds a token to verify the archive through the GitHub API, and `--attestation` (or `TERRA_ATTESTATION`) sets what happens when `gh` cannot verify it: `auto`, the default, warns and relies on the checksum alone, `require` refuses, and `skip` never verifies

### Changed

- changed `install.sh` to install the downloaded archive only when its SHA-256 matches the `checksums.txt` published with the release, failing when it does not match, the release publishes no checksums, or no SHA-256 tool is available
- changed the Go module `github.com/gabriel-vasile/mimetype` from `v1.4.16` to `v1.4.17`

### Fixed

- fixed `install.sh` failing with HTTP 403 when many installs shared one address, such as the jobs of a CI runner pool: it now finds the latest release on github.com instead of the GitHub REST API, whose anonymous limit is 60 requests an hour per address

## [1.19.0] - 2026-12-17

### Added

- added the `id-token: write` and `attestations: write` grants to the CI/CD workflow, so the shared Go binary pipeline attests the build provenance of each release's archives with GitHub artifact attestations, verifiable with `gh attestation verify <archive> --repo rios0rios0/terra --signer-workflow rios0rios0/pipelines/.github/workflows/go-binary.yaml`
- added the build provenance check to `self-update`: from `1.19.0` on, `terra self-update` installs a release only once `gh attestation verify` proves that the Go binary workflow of `rios0rios0/pipelines` built it, from the `attestation.jsonl` of the release with no token, or through the GitHub API when `gh` holds one; `TERRA_ATTESTATION` sets what happens when `gh` cannot verify it

### Changed

- changed the Go module `github.com/rios0rios0/cliforge` from `v0.5.6` to `v0.6.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.5` to `v0.5.6`, `github.com/rios0rios0/testkit` from `v0.3.10` to `v0.3.11` and `golang.org/x/crypto` from `v0.61.0` to `v0.62.0`

### Fixed

- fixed `make lint`, which golangci-lint `2.16.0` (rios0rios0/pipelines#872) failed on unchanged code: `terra` now creates its module and provider cache directories with mode `0750` instead of `0755` (gosec G301), and the `0755` mode `terra install` gives the Terraform and Terragrunt binaries states why it needs more than `0600` (gosec G302)

## [1.18.23] - 2026-12-16

### Changed

- changed the Go module `golang.org/x/text` from `v0.44.0` to `v0.45.0`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.4` to `v0.5.5`, `github.com/rios0rios0/testkit` from `v0.3.9` to `v0.3.10`, `golang.org/x/crypto` from `v0.60.0` to `v0.61.0`, `golang.org/x/sys` from `v0.50.0` to `v0.51.0` and `golang.org/x/term` from `v0.48.0` to `v0.49.0`
- changed the Go version from `1.27.4` to `1.27.5`

## [1.18.22] - 2026-12-09

### Changed

- changed the Go module `golang.org/x/crypto` from `v0.59.0` to `v0.60.0`
- corrected `AGENTS.md` and `.github/copilot-instructions.md`, which claimed the `Makefile` clones the pipelines project, and documented in `.github/copilot-instructions.md` and `README.md` that account switching auto-detects the cloud from the credential variables when `TERRA_CLOUD` is unset
- updated the shared ignore rules of `rios0rios0/pipelines` in `.gitignore`

## [1.18.21] - 2026-11-25

### Changed

- changed the Go module `github.com/rios0rios0/cliforge` from `v0.5.3` to `v0.5.4`

## [1.18.20] - 2026-11-18

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.2` to `v0.5.3` and `github.com/rios0rios0/testkit` from `v0.3.8` to `v0.3.9`

## [1.18.19] - 2026-11-16

### Changed

- changed the Go module `golang.org/x/crypto` from `v0.58.0` to `v0.59.0`
- changed the Go modules `golang.org/x/sys` from `v0.49.0` to `v0.50.0`, `golang.org/x/term` from `v0.47.0` to `v0.48.0` and `golang.org/x/text` from `v0.43.0` to `v0.44.0`
- changed the Go version from `1.27.3` to `1.27.4`

## [1.18.18] - 2026-11-09

### Changed

- changed the Go module `github.com/rios0rios0/testkit` from `v0.3.7` to `v0.3.8`
- changed the Go module `github.com/spf13/pflag` from `v1.0.10` to `v1.1.0`

### Fixed

- fixed `terra install` stopping with a regex error on any failed version lookup: it now reports the HTTP status and the start of the response, retries rate limits and server errors, keeps an already installed tool when the lookup still fails, and sends `GITHUB_TOKEN` to the GitHub API when it is set

## [1.18.17] - 2026-11-04

### Changed

- changed the Go module `github.com/go-playground/validator/v10` from `v10.30.5` to `v10.30.6`
- changed the Go module `go.yaml.in/yaml/v3` from `v3.0.5` to `v3.0.6`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.1` to `v0.5.2` and `github.com/rios0rios0/testkit` from `v0.3.6` to `v0.3.7`
- changed the imports and the module requirement of `github.com/creack/pty` to `github.com/creack/pty/v2`
- changed the race-detector run into an input of the shared Go pipeline (`extra_test_*`), so `tests > test:race` runs in its tests stage, after the security stage and before delivery, instead of as a job of its own that started at once beside the first stage
- moved the agent instructions from `CLAUDE.md` to `AGENTS.md`, keeping a `CLAUDE.md` that imports it, and refreshed `AGENTS.md`, `.github/copilot-instructions.md`, the code-review skill, `README.md` and `CONTRIBUTING.md` to match the current CAS handling, optional `TERRA_CLOUD` and build-tag policy

### Fixed

- fixed the `style:golangci-lint` CI job by removing the `//nolint:paralleltest` directives from the `DeleteCacheCommand` tests, which golangci-lint `2.15.0` reports as unused now that `paralleltest` recognises `t.Chdir` on its own

## [1.18.16] - 2026-10-21

### Changed

- changed the Go module `github.com/gabriel-vasile/mimetype` from `v1.4.15` to `v1.4.16`
- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.5.0` to `v0.5.1` and `github.com/rios0rios0/testkit` from `v0.3.5` to `v0.3.6`
- changed the Go version from `1.27.2` to `1.27.3`

### Fixed

- fixed the CI style check failing on golangci-lint paralleltest findings: the parallel-safe tests now run with t.Parallel(), and the genuinely sequential ones — tests capturing the process-wide logrus Fatal hook, tests replacing http.DefaultClient.Transport or pinning the process-wide TerraVersion, tests using t.Chdir, and test groups whose sibling subtests call t.Setenv — document that with nolint directives

## [1.18.15] - 2026-10-14

### Changed

- changed the Go modules `github.com/rios0rios0/cliforge` from `v0.4.7` to `v0.5.0` and `github.com/rios0rios0/testkit` from `v0.3.4` to `v0.3.5`
- changed the Go modules `golang.org/x/crypto` from `v0.57.0` to `v0.58.0`, `golang.org/x/sys` from `v0.48.0` to `v0.49.0`, `golang.org/x/term` from `v0.46.0` to `v0.47.0` and `golang.org/x/text` from `v0.42.0` to `v0.43.0`
- changed the Go version from `1.27.1` to `1.27.2`

## [1.18.14] - 2026-10-07

### Changed

- changed `.gitignore` to carry the block `make gitignore` generates from the shared pipeline, so the reports `make sast` writes under `reports/` and the other files the pipeline leaves in the working tree are ignored instead of waiting to be committed
- changed `install.sh` to stop using `local`, which POSIX `sh` does not define, so the script runs under any POSIX shell and passes ShellCheck
- changed archive extraction and the cross-filesystem move to close each file they write once, keeping the error of that close, instead of also deferring a second close whose error was dropped
- changed the CI workflow to grant write access only to the job that calls the shared pipeline, leaving every other job read-only, instead of granting it to the whole workflow
- changed the Go module dependencies to their latest versions
- changed the unit tests and the helpers under `test/` to build without the `unit` tag, so a plain `go test ./...`, the IDE and the linter all see them, and fixed what the linter then found in them: error assertions that kept going after a failure, unchecked type assertions in the builders, and repeated searches through recorded shell calls

### Fixed

- fixed `install.sh` ending in a 404 on 32-bit x86 and ARM machines, for a release asset that is never built: it now stops with a message that releases are published for amd64 and arm64 only
- fixed `install.sh` failing with a 404 for every pinned version: it prefixed the version given with `--version` or `TERRA_VERSION` with a `v` that the release tags do not carry, so it now accepts `1.0.0` and `v1.0.0` alike, and pointed the README example at a release that has assets
- fixed `install.sh` installing the Windows binary without its `.exe` extension, which left it unrunnable from PowerShell and cmd: it now installs `terra.exe` and checks for `unzip` before downloading
- fixed shell completion checking for a newer release: `completion`, which a shell runs from its startup file, and the `__complete` requests behind every TAB press each started a lookup that never answered before they exited, spending the day's update check where nobody could see it
- fixed the output `terra` captures to decide whether a command needs `init --upgrade` being written by two goroutines at once, which could garble it: stdout and stderr were copied into one unguarded buffer. The test double the parallel state workers share now records its calls under a lock too, and CI runs the unit tests under the race detector so neither comes back unnoticed

## [1.18.13] - 2026-09-30

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.12] - 2026-09-23

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.11] - 2026-09-14

### Changed

- documented the `TERRA_ASSUME_YES` environment variable in `.github/copilot-instructions.md`

## [1.18.10] - 2026-09-10

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.9] - 2026-09-09

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.8] - 2026-09-08

### Changed

- changed both `chlog new` examples in the AI-assistant instruction block of `CLAUDE.md` and `.github/copilot-instructions.md` to `--body '<past-tense description>'`: changelog bodies here are written in simple past tense, and the body is single-quoted because it carries backticks that a double-quoted shell argument would command-substitute, and added the line telling the reader to write an apostrophe inside the single-quoted body as `'\''`, since bodies here carry possessives, and switched the 6 other hand-written `chlog new` examples in `CLAUDE.md`, `.github/copilot-instructions.md`, `CONTRIBUTING.md`, `.github/pull_request_template.md`, `.github/pull_request_template/default.md`, and `.github/skills/code-review/SKILL.md` to the same single-quoted body argument

## [1.18.7] - 2026-09-07

### Fixed

- declared test files as test sources for SonarCloud Automatic Analysis so duplicated test setup no longer fails the quality gate
- replaced the external `unzip`, `mv`, `rm`, `move`, `del` and `file` commands with Go standard library equivalents, so archive handling no longer depends on binaries resolved through `PATH`; the copy-then-delete fallback that replaces `mv` across filesystems now also reports write-back failures raised at close, instead of deleting the source after a partial copy

### Security

- hardened ZIP extraction by validating every archive entry against the destination directory in the same step that writes it, and by creating extracted directories with owner-only permissions

## [1.18.6] - 2026-09-04

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.5] - 2026-09-03

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.4] - 2026-09-02

### Changed

- changed the Go version to `1.27.1` and updated all module dependencies

## [1.18.3] - 2026-09-01

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.2] - 2026-08-29

### Changed

- changed the Go module dependencies to their latest versions

## [1.18.1] - 2026-08-28

### Changed

- changed the Claude workflows to call the reusable workflows in `rios0rios0/pipelines` instead of `rios0rios0/.github`, which is where every other reusable workflow and composite action already lives, and renamed them to `claude-review.yaml` and `claude-mention.yaml`, matching the `reusable-claude-review.yaml` / `reusable-claude-mention.yaml` definitions they call
- changed the Go module dependencies to their latest versions

### Fixed

- changed the Claude workflow callers to single-quote every `types:` sequence entry, per the account YAML standard, and renamed the changelog fragment added by the previous change to chlog's documented `<unix-nanoseconds>-<four hex characters>.yaml` form -- its former suffix was not hexadecimal. The mention workflow is now named `Claude Mention` with a matching `claude-mention` job id.
- restored the `.changes/unreleased/` directory with a `.gitkeep`, so the release tooling keeps recognising this project as [chlog](https://github.com/luizjhonata/chlog)-based after a release consumes the last fragment. Git tracks files rather than directories, so the bump commit that removed the final fragment removed the directory too, and the next run read the empty `[Unreleased]` section as "nothing to release"
- restored the `id-token: write` permission on both Claude workflow callers. Without it the caller grants less than the reusable workflow declares, which GitHub rejects before the job starts -- runs ended in `startup_failure`. The action needs the scope because `setupGitHubToken()` exchanges a GitHub OIDC token for the GitHub App token it posts with, unless a `github_token` is passed explicitly.

### Removed

- removed the unused `id-token: write` permission from the Claude workflow callers, and changed `claude-review.yaml`'s display name to `Claude Review` so it matches its file name and its `Claude Mention` sibling. `anthropics/claude-code-action` needs `id-token: write` only for workload identity federation or the Bedrock / Vertex / Foundry OIDC paths; these authenticate with `claude_code_oauth_token`, so the scope allowed minting OIDC tokens for any audience without ever being used.

## [1.18.0] - 2026-08-26

### Added

- added a tailored `code-review` skill under `.github/skills/` so GitHub Copilot reviews changes against the [rios0rios0/guide](https://github.com/rios0rios0/guide/wiki) standards and this repository's own load-bearing invariants

### Changed

- changed the changelog to [chlog](https://github.com/luizjhonata/chlog) fragments: a change now writes its own YAML file under `.changes/unreleased/` through `chlog new --kind <Kind> --body "..."`, and `CHANGELOG.md` is GENERATED from them at release time by `chlog batch auto && chlog merge`. That is the one thing a single shared file cannot do — two branches each adding an entry no longer touch the same lines, so a rebase that used to conflict on `CHANGELOG.md` now conflicts on nothing. The `[Unreleased]` section was empty, so nothing had to be carried across. [AutoBump](https://github.com/rios0rios0/autobump) already reads the fragments directly, so the release flow is unchanged.
- changed the Go module dependencies to their latest versions

### Fixed

- corrected the contributing prerequisites to say Go 1.27+, matching the `go 1.27.0` directive in `go.mod`, and linked [AutoBump](https://github.com/rios0rios0/autobump) from the release recipe so its fragment handling is traceable
- fixed the `main` pipeline, which every repository's `sast:gitleaks` job had been failing since the code-review skill landed: the skill's own security bullet listed credential prefixes verbatim to warn against writing them, and the scanner's second pass matches those prefixes on their own, so the warning tripped the rule it was describing. The bullet now names the vendors instead, and the commit that carried the original wording is allowlisted by fingerprint in `.gitleaksignore`, because the scan walks the whole history reachable from `HEAD` and no edit at the tip can clear a past commit. No credential was ever committed.

## [1.17.11] - 2026-08-25

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.10] - 2026-08-24

### Changed

- changed the Go module dependencies to their latest versions
- changed the Go version to `1.27.0` and updated all module dependencies
- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to require Go 1.27+

## [1.17.9] - 2026-08-17

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.8] - 2026-08-16

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.7] - 2026-08-15

### Changed

- changed the Go version to `1.26.6` and updated all module dependencies

## [1.17.6] - 2026-08-12

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.5] - 2026-07-27

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.4] - 2026-07-23

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.3] - 2026-07-16

### Changed

- changed the Go module dependencies to their latest versions

### Security

- hardened test-fixture directory permissions from `0o755` to owner-only `0o700` (and the executable fake-CLI `Chmod` likewise), resolving the Semgrep `incorrect-default-permission` CI failures (a directory needs the owner execute bit, so the rule's `0o600` file threshold is documented as inapplicable and suppressed per line)

## [1.17.2] - 2026-07-14

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.1] - 2026-07-13

### Changed

- changed the Go module dependencies to their latest versions

## [1.17.0] - 2026-07-10

### Added

- added per-module log prefixing for terra-managed parallel execution (`--parallel=N`): each worker's Terragrunt/Terraform stdout and stderr is now streamed through terra and prefixed with the module's directory name (e.g. `[module-a]`), so interleaved output from concurrent modules stays attributable. The label is colorized per module when terra's stdout is an interactive terminal (honoring the [`NO_COLOR`](https://no-color.org) convention) and printed plain when redirected to a file or pipe. Lines from different modules are serialized through a shared lock so they never interleave mid-line. Implemented with a new thread-safe `LinePrefixWriter` and a focused `ParallelShellRepository` port implemented by `StdShellRepository`; the previous behavior forwarded every worker's output to the shared console unlabeled. The feature is covered end-to-end by an integration test that runs the built terra binary against fake `terragrunt`/`terraform` stubs in a fully sandboxed `HOME`/`PATH`, asserting the `[module]` prefixes and that the developer's real installed binaries are left byte-for-byte unchanged (verified by SHA-256)

### Changed

- changed the Go module dependencies to their latest versions
- changed the Go version to `1.26.5` and updated all module dependencies

### Fixed

- fixed terra emitting a `The following experiment(s) are already completed: cas` warning on every Terragrunt invocation (once per module under `--parallel`). Terragrunt graduated the Content Addressable Store (CAS) from an experiment to a stable, default-on feature in `1.1`, so `configureCacheEnvironment` no longer sets the completed `TG_EXPERIMENT=cas` opt-in. CAS is left at its default (enabled), and `TERRA_NO_CAS=true` now opts out through Terragrunt's stable `TG_NO_CAS=true` flag instead of unsetting `TG_EXPERIMENT`; any stray inherited `TG_NO_CAS` is cleared when CAS stays enabled. Additionally, a `cas` entry inherited from an exported `TG_EXPERIMENT` is stripped (preserving any other experiments) so the warning is fully silenced even for users who set it in older workflows

## [1.16.11] - 2026-07-03

### Changed

- changed the Go module dependencies to their latest versions

## [1.16.10] - 2026-07-02

### Fixed

- fixed `terra install` hanging on the dependency-update prompt (`Do you want to update? [y/N]`) in non-interactive sessions such as CI, where stdin is not a terminal and the prompt would block the job forever. `promptForUpdate` now detects a non-interactive stdin and never blocks: set `TERRA_ASSUME_YES=true` to auto-confirm updates (e.g. in a pipeline), otherwise the update is skipped with a warning; interactive sessions keep prompting as before

### Security

- scoped the `Claude Code` and `Claude Code Review` reusable-workflow calls in `.github/workflows/` to pass only the required `CLAUDE_CODE_OAUTH_TOKEN` secret instead of `secrets: inherit`, following the principle of least privilege

## [1.16.9] - 2026-06-09

### Changed

- changed the Go module dependencies to their latest versions

## [1.16.8] - 2026-06-03

### Changed

- changed the Go module dependencies to their latest versions
- changed the Go version to `1.26.4` and updated all module dependencies

## [1.16.7] - 2026-05-25

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to remove stale `.golangci.yml` reference and add missing `TERRA_NO_WORKSPACE` and `TERRA_DOWNLOAD_TIMEOUT` environment variables to the reference section

## [1.16.6] - 2026-05-22

### Changed

- changed the Go module dependencies to their latest versions

## [1.16.5] - 2026-05-20

### Changed

- changed the Go module dependencies to their latest versions

## [1.16.4] - 2026-05-19

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to fix stale SAST tool names, document `TERRA_CLOUD` auto-detection from credential variables, and add queue-scoping flag forwarding to the auto-upgrade section

## [1.16.3] - 2026-05-08

### Changed

- changed the Go version to `1.26.3`

## [1.16.2] - 2026-05-04

### Fixed

- fixed the auto `init --upgrade` detection inside `UpgradeAwareShellRepository` so it catches Terraform's `Module source has changed` diagnostic. Previously, when a module's `source` address changed (for example bumping its `?ref=` Git tag), `terra apply` failed with `Error: Module source has changed` and the reactive retry never fired -- Terraform's hint `Run "terraform init" to install all modules required by this configuration.` is split across two stderr lines by Terragrunt's per-line `<timestamp> STDERR <cmd>: │ ` prefix, so the existing `run "terraform init"` substring pattern in `getUpgradePatterns` could not match. Added two single-line patterns (`Module source has changed` and `source address was changed since this module was installed`) that survive the prefix wrap, plus BDD-style cases in `internal/infrastructure/repositories/upgrade_shell_repository_test.go` covering both a synthesized multi-line Terragrunt-prefixed sample and the standalone description sentence.

## [1.16.1] - 2026-05-04

### Fixed

- fixed the auto `init --upgrade` retry inside `UpgradeAwareShellRepository` so it propagates `--all`, `--filter`, `--queue-include-dir`, `--queue-exclude-dir`, `--queue-include-units-reading`, `--queue-strict-include`, `--queue-include-external`, and `--queue-exclude-external` from the original command (both space and `=` forms). Previously a queued run such as `terragrunt apply --all --queue-exclude-dir <unit>` that failed with a "Module not installed" diagnostic would trigger the reactive retry as `terragrunt init --upgrade` in the parent directory, and Terragrunt aborted with `You attempted to run terragrunt in a folder that does not contain a terragrunt.hcl file` because `--all` was missing. The retry now runs as `terragrunt init --upgrade --all --queue-exclude-dir <unit>` (and equivalents) so init walks the same queue and the original command is retried successfully. Added BDD-style cases in `internal/infrastructure/repositories/upgrade_shell_repository_test.go` covering the helper extraction (bare `--all`, space-form valued flags, `--flag=value` form, end-of-list valued flags, order preservation) and an end-to-end retry that asserts the propagated flags reach the wrapped script.

## [1.16.0] - 2026-05-03

### Added

- added `TERRA_DOWNLOAD_TIMEOUT` environment variable to override the per-download deadline `terra install` applies to the Terraform / Terragrunt fetch (default `10m`). Accepts any `time.ParseDuration` value (`30m`, `1h`, `20m30s`); malformed or non-positive values fall back to the default and log a warning. Resolves the silent `failed to write downloaded content to file: context deadline exceeded` failure on slow transports -- corporate proxies, low-bandwidth links, and especially QEMU-emulated multi-arch container builds where syscall overhead pushes the Terragrunt body read past the previously hardcoded 10-minute ceiling.

## [1.15.4] - 2026-05-01

### Changed

- changed `NewCLI()` in `internal/domain/entities/cli.go` to auto-detect the cloud-CLI adapter from the cloud-specific credential variables when `TERRA_CLOUD` is not set. A non-empty `TERRA_AZURE_SUBSCRIPTION_ID` selects the Azure adapter; a non-empty `TERRA_AWS_ROLE_ARN` selects the AWS adapter. Previously `NewCLI()` returned `nil` whenever `TERRA_CLOUD` was empty, so consumers had to set BOTH `TERRA_CLOUD=azure` AND `TERRA_AZURE_SUBSCRIPTION_ID=<id>` for terra to run `az account set --subscription <id>` before each command -- redundant, and easy to miss (consumer pipelines kept hitting cross-stack subscription leaks because setting `TERRA_AZURE_SUBSCRIPTION_ID` alone did nothing). Selection precedence: explicit `TERRA_CLOUD` wins (backwards-compatible); credential-variable auto-detection on fallthrough; if BOTH credential variables are populated AND `TERRA_CLOUD` is empty, log a warning and return `nil` rather than guess (operator must disambiguate). Added BDD-style cases in a new `internal/domain/entities/cli_test.go` covering each selection branch + the precedence + ambiguity scenarios; subsumed the prior 3-case `TestNewCLI` block in `settings_test.go`.

## [1.15.3] - 2026-04-30

### Changed

- changed the Go module dependencies to their latest versions

## [1.15.2] - 2026-04-29

### Changed

- changed the Go module dependencies to their latest versions

## [1.15.1] - 2026-04-28

### Changed

- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to document the `--yes`/`--no` confirmation flags and the `--reply` deprecation from v1.15.0, and removed references to non-existent test directories

## [1.15.0] - 2026-04-24

### Added

- added `--yes` / `-y` and `--no` / `-n` confirmation flags that translate to native Terraform and Terragrunt flags. `--yes` injects Terragrunt's `--non-interactive` plus Terraform's `-auto-approve` for `apply` / `destroy`; `--no` injects only `--non-interactive`, so Terraform's apply prompt aborts instead of proceeding. This aligns terra with the `apt` / `npm` / `az` convention and replaces the previous PTY-based approach with reliable flag injection.

### Changed

- changed the Go module dependencies to their latest versions
- changed the validation error for `--parallel` with `apply` / `destroy` from "`--reply` is required" to "`--yes` is required", matching the new flag names in error messages and copy-pasteable suggestions.

### Deprecated

- deprecated the `--reply` / `-r` flags. They still work and are translated to the new `--yes` / `--no` flag injection (`--reply=y` and bare `--reply` map to `--yes`; `--reply=n` maps to `--no`), but now emit a one-time migration warning. `--reply` will be removed in a future release.

### Fixed

- fixed `terra apply --reply=y` silently waiting forever on Terraform's "Do you want to perform these actions? Enter a value:" prompt. The previous PTY-based auto-responder only matched `[y/n]` and "external dependency" prompts, so Terraform's apply confirmation (which requires the literal word `yes`) was never answered. Users had to fall back to `-auto-approve`. The new flag-injection path invokes `-auto-approve` natively, so `terra apply --yes` (and the deprecated `--reply=y`) now work reliably.

## [1.14.3] - 2026-04-20

### Fixed

- fixed a flaky `TestUpgradeAwareShellRepository_ExecuteCommandWithUpgrade` subtest that intermittently failed in CI with `fork/exec ...: text file busy`. The test writes an executable shell script and immediately runs it; under `t.Parallel()` another goroutine could inherit to write fd during a fork, so `execve` saw the inode as still open-for-write and returned `ETXTBSY` (see `golang/go#22315`). Script creation now pipes through a subprocess, so no write fd for the script ever lives in the test process.
- fixed the centralized provider cache being silently bypassed: terra now sets `TG_NO_AUTO_PROVIDER_CACHE_DIR=true` whenever the Provider Cache Server is enabled, so Terragrunt `0.99+`'s CAS-auto-enabled `auto-provider-cache-dir` experiment stops overriding `TG_PROVIDER_CACHE_DIR`. Before this fix, providers were duplicated into `TG_DOWNLOAD_DIR/<hash>/.../.terraform/providers/` per go-getter source, `~/.cache/terra/providers/` stayed empty, and every new stack or concurrent terminal paid a full provider download. After the fix, providers download once and are shared across every stack, repo, and terminal until the version changes. Opt out with `TERRA_NO_PROVIDER_CACHE=true`.

## [1.14.2] - 2026-04-17

### Changed

- changed the Go module dependencies to their latest versions

## [1.14.1] - 2026-04-16

### Changed

- changed the Go module dependencies to their latest versions

## [1.14.0] - 2026-04-15

### Added

- added a non-fatal warning when Terragrunt-only flags (`--filter`, `--queue-exclude-dir`, `--queue-include-dir`) are combined with terra's `--parallel=N`, since they are silently ignored by terra's worker pool; the warning nudges users toward `--only`/`--skip` or toward switching to `--all`

### Changed

- changed the `--only`/`--skip` validation error to echo the user's command and show both valid forms (`--parallel=N --skip=mod1` and `--all --filter='!mod1'`), teaching the `--filter` alternative for the `--all` path instead of leaving users to discover terragrunt's native flags on their own
- changed the `--parallel` + `--all` conflict error to echo the user's command and offer both alternative forms as copy-pasteable examples
- changed the `terra --help` text to include a "Parallel execution strategies" block that summarizes when to use `--parallel=N` versus `--all`, making the split discoverable without reading the docs
- changed the Go version to `1.26.2` and updated all module dependencies

## [1.13.0] - 2026-04-14

### Added

- added automatic version check on CLI startup using `CheckForUpdates()`

### Changed

- changed the Go module dependencies to their latest versions

## [1.12.0] - 2026-04-03

### Added

- added `--reply` requirement when using `--parallel` with `apply` or `destroy` to prevent workers from hanging on interactive prompts; for terra-managed parallel, just `--reply` (no value) is sufficient since terra always injects `--non-interactive` when `--reply` is present and adds `-auto-approve` automatically for interactive commands like `apply` and `destroy`
- added documentation for the Git `refs/files-backend.c` race condition that occurs during parallel execution with shared dependencies, including root cause analysis and workarounds
- added validation requiring `--reply=<value>` (with explicit value) when used with `--all`, since the PTY auto-answering needs to know whether to respond "y" or "n"
- added warning when `--reply=<value>` is used with `--parallel`, informing the user the value is ignored and only meaningful with `--all` (Terragrunt-managed parallelism)

### Changed

- changed `--all` flag to always forward to Terragrunt (no longer intercepted by terra for state commands); use `--parallel=5` instead for terra-managed parallel state operations
- changed `--include` flag to `--only` and `--exclude` flag to `--skip` for terra's parallel module selection, eliminating name collisions with terragrunt's own `--include`/`--exclude` flags
- changed `cliforge` import paths to reflect upstream package restructuring
- changed self-update command to delegate to `cliforge/selfupdate` shared library, removing ~300 lines of duplicated GitHub API, archive extraction, and binary replacement logic

### Fixed

- fixed parallel `apply`/`destroy` with `--reply` not injecting `-auto-approve`, causing terraform to prompt for confirmation and hang workers
- fixed parallel module discovery descending into `.terragrunt-cache` and other hidden directories, which caused hundreds of cached dependency modules to be processed as actual targets

### Removed

- removed `--auto-answer` / `-a` flags; replaced with `--reply` / `-r` to avoid collision with Terragrunt's `-a` shorthand for `--all`
- removed `--no-parallel-bypass` flag (`--all` now always forwards to Terragrunt; use Terragrunt's `--parallelism=N` directly for Terragrunt-managed parallelism)
- removed legacy `--all` support for state commands (`import`, `state rm`, etc.); use `--parallel=N` instead

## [1.11.0] - 2026-04-01

### Added

- added validation for `--include`/`--exclude` flag combinations with `--parallel`, `--no-parallel-bypass`, and conflict detection

### Changed

- changed `--filter` flag to separate `--include` and `--exclude` flags for parallel execution, eliminating Bash shell escaping issues with the `!` exclusion prefix

## [1.10.1] - 2026-03-31

### Changed

- changed the Go module dependencies to their latest versions

## [1.10.0] - 2026-03-30

### Added

- added `TERRA_NO_PROVIDER_CACHE` environment variable to disable the Terragrunt Provider Cache Server (opt-out toggle)

### Changed

- changed provider caching strategy: replaced `TF_PLUGIN_CACHE_DIR` with Terragrunt Provider Cache Server (`TG_PROVIDER_CACHE=1` + `TG_PROVIDER_CACHE_DIR`) to fix "text file busy" errors during parallel execution (`--parallel=N`)

### Fixed

- fixed upgrade-aware retry triggering `init --upgrade` after user-canceled apply/plan/destroy operations

## [1.9.0] - 2026-03-24

### Added

- added `TERRA_NO_WORKSPACE` environment variable to disable automatic workspace selection from `TERRA_WORKSPACE`
- added unit tests for DIG container registration, self-update command, run-from-root command, upgrade-aware shell repository, version command, and OS operations

### Changed

- changed `clear` command to also remove `terragrunt-cache` (without leading dot) and `.terraform.lock.hcl` lock files

### Fixed

- fixed `clear` command not resetting found paths between iterations, causing already-deleted entries to be re-processed
- fixed `RunAdditionalBeforeCommand` tests using hard-coded `/test/path` instead of `t.TempDir()`, making them environment-dependent
- fixed auto-init running `terragrunt init` on every command even when `.terraform` directory already exists
- fixed auto-upgrade detection logging which pattern triggered the retry, aiding future debugging
- fixed overly broad auto-upgrade detection that triggered unnecessary `init --upgrade` on runtime provider errors (e.g., TLS failures)
- fixed proactive init not detecting `.terragrunt-cache` and legacy `terragrunt-cache` directories, causing unnecessary `terragrunt init` on every command when using Terragrunt
- fixed proactive init running unnecessarily when centralized caching (`TG_DOWNLOAD_DIR`) is active and cache already has content

## [1.8.0] - 2026-03-17

### Added

- added execution timing to command logs showing how long each Terragrunt invocation took

### Changed

- changed provider caching strategy: removed `TG_PROVIDER_CACHE` (Provider Cache Server) in favor of `TF_PLUGIN_CACHE_DIR` only, which benchmarks showed is faster (8.9s vs 10.6s warm) with identical disk savings via symlinks
- changed version management to use build-time `ldflags` injection instead of hardcoded constant

### Fixed

- fixed `terra self-update` failing due to incorrect asset name matching (expected `terra_os_arch` but releases use `terra-version-os-arch.tar.gz`) and missing archive extraction
- fixed Terragrunt deprecation warning by replacing `TERRAGRUNT_USE_PARTIAL_PARSE_CONFIG_CACHE` with `TG_USE_PARTIAL_PARSE_CONFIG_CACHE`

### Removed

- removed `TERRA_NO_PROVIDER_CACHE` environment variable (Provider Cache Server replaced by `TF_PLUGIN_CACHE_DIR`)

## [1.7.1] - 2026-03-14

### Changed

- changed the Go module dependencies to their latest versions

## [1.7.0] - 2026-03-12

### Added

- added Terragrunt Partial Parse Config Cache enabled by default (`TG_USE_PARTIAL_PARSE_CONFIG_CACHE=true`) for faster HCL config parsing across modules sharing the same root include; disabled with `TERRA_NO_PARTIAL_PARSE_CACHE=true`
- added Terragrunt Provider Cache Server enabled by default (`TG_PROVIDER_CACHE=1`) for localhost proxy-based provider deduplication via symlinks; disabled with `TERRA_NO_PROVIDER_CACHE=true`

### Changed

- changed the Go version to `1.26.1` and updated all module dependencies
- replaced raw struct literals in tests with `testkit` builders for consistent test data construction

### Fixed

- fixed opt-out toggles (`TERRA_NO_CAS`, `TERRA_NO_PROVIDER_CACHE`, `TERRA_NO_PARTIAL_PARSE_CACHE`) to explicitly unset the corresponding environment variables, ensuring deterministic behavior when the parent environment has pre-existing values

### Removed

- removed cross-platform file locking mechanism (`gofrs/flock`) that prevented running multiple terra instances simultaneously from the same repository; CAS and centralized caching make it unnecessary

## [1.6.1] - 2026-02-14

### Fixed

- fixed cross-compilation failure for `darwin` (macOS) targets by replacing platform-specific `os_linux.go` with `os_unix.go` using `//go:build !windows` constraint, and renamed `OSLinux` to `OSUnix`

## [1.6.0] - 2026-02-14

### Added

- added auto-initialization with upgrade detection: when Terragrunt commands fail due to uninitialized modules, backend changes, or provider version conflicts, terra automatically runs `init --upgrade` and retries the original command

### Changed

- migrated test builders to use the `testkit` library (`github.com/rios0rios0/testkit`) for standardized builder patterns
- renamed `cmd/terra/wire.go` to `cmd/terra/dig.go` to reflect the actual DI tool in use (Uber DIG, not Google Wire)

## [1.5.0] - 2026-02-13

### Added

- added `--auto-answer` flag (`-a`) to automatically handle Terragrunt prompts, with configurable responses (`--auto-answer=y` or `-a=n`; defaults to "n" for backward compatibility)
- added `--global` flag to the `clear` command to also remove centralized cache directories
- added `update` command as an alias for `install`
- added `version` command to display Terra, Terraform, and Terragrunt versions
- added centralized Terragrunt module and provider caching (`TG_DOWNLOAD_DIR`, `TF_PLUGIN_CACHE_DIR`) configured automatically before every invocation, with override via `TERRA_MODULE_CACHE_DIR` and `TERRA_PROVIDER_CACHE_DIR`
- added cross-platform file locking via `gofrs/flock` to prevent race conditions when multiple terra processes run concurrently from the same repository
- added dependency injection (first Wire, then DIG) and inverted all dependencies
- added installation shell script (`install.sh`) for automated terra installation from GitHub releases with platform detection, `--version`, `--force`, `--dry-run`, and `--install-dir` options
- added parallel execution for any command via `--parallel=N`, including state manipulation commands (`import`, `state rm`, `state mv`, `state pull`, `state push`, `state show`) with `--all`, automatic module discovery, configurable concurrency (default: 5 jobs), and error aggregation
- added self-update feature to update the CLI without any additional step
- added Terragrunt CAS (Content Addressable Store) enabled by default for Git clone deduplication via hard links; disabled with `TERRA_NO_CAS=true`
- added validation on the `settings` entity

### Changed

- changed the documentation with pipelines and minor change to template files
- corrected controllers responsibilities mapping the external to internal entities
- corrected the structure to follow best practices using DDD
- decoupled responsibilities from just one command to other layers
- moved all business logic to the domain structure
- replaced deprecated `run-all` command syntax with `--all` flag to align with Terragrunt's new syntax
- replaced Wire with DIG for dependency injection to support Go `1.25.1` and active maintenance
- updated `.editorconfig` to enforce LF line endings across all file types instead of just Go files
- updated Copilot instructions and contributing guide to enforce `LF` (Unix) line endings for all new and edited files
- updated Copilot instructions to use `rios0rios0/pipelines` project for linting and CI tools instead of direct tool installation
- updated documentation to require `CHANGELOG.md` updates for new features and bug fixes (not required for documentation-only changes)
- upgraded the project to Go `1.26` and all the dependencies

### Fixed

- fixed optional environment variables validation for `TERRA_CLOUD` to allow empty values while still enforcing valid values when provided
- fixed permission denied errors when normal users try to download dependencies via `terra install` or `terra update` by using unique temporary file creation instead of predictable file names
- fixed slice bounds error in `ArgumentsHelper` when no arguments are provided
- fixed the issue where version checks for Terraform and Terragrunt were triggered on every command execution, causing unnecessary network calls and slowdowns
- fixed version checks to only occur when explicitly running "install" or "update" commands

## [1.4.0] - 2024-08-07

### Added

- added a new environment variable to handle Azure subscriptions

### Fixed

- fixed the required workspace flag to be optional

## [1.3.0] - 2024-07-08

### Added

- added the `godotenv` to handle the environment variables

### Changed

- changed the main command to accept input from the user and wait for the `stdin` to be closed
- changed to forward unknown flags to Terraform and Terragrunt - [#3](https://github.com/rios0rios0/terra/issues/3)

## [1.2.0] - 2023-11-10

### Added

- added the `clear` command to remove the cache and temporary files
- added the `fmt` command to format all Terraform and Terragrunt files

## [1.0.0] - 2023-11-10

### Added

- created the first version working properly and installing all dependencies
