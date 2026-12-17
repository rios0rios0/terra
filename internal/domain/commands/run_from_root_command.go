package commands

import (
	"os"
	"strings"

	"github.com/rios0rios0/terra/internal/domain/entities"
	"github.com/rios0rios0/terra/internal/domain/repositories"
	logger "github.com/sirupsen/logrus"
)

const (
	// ReplyFlag represents the --reply flag for auto-answering terragrunt prompts.
	ReplyFlag = "--reply"
	// ReplyShortFlag represents the -r short flag for --reply.
	ReplyShortFlag = "-r"
	// DeprecatedAutoAnswerFlag is the renamed --auto-answer flag (now --reply).
	DeprecatedAutoAnswerFlag = "--auto-answer"
	// DeprecatedAutoAnswerShortFlag is the removed -a short flag (collides with terragrunt's -a for --all).
	DeprecatedAutoAnswerShortFlag = "-a"
)

type RunFromRootCommand struct {
	settings              *entities.Settings
	installCommand        InstallDependencies
	formatCommand         FormatFiles
	additionalBefore      RunAdditionalBefore
	parallelState         ParallelState
	repository            repositories.ShellRepository
	upgradeRepository     repositories.UpgradeShellRepository
	interactiveRepository repositories.InteractiveShellRepository
}

func NewRunFromRootCommand(
	settings *entities.Settings,
	installCommand InstallDependencies,
	formatCommand FormatFiles,
	additionalBefore RunAdditionalBefore,
	parallelState ParallelState,
	repository repositories.ShellRepository,
	upgradeRepository repositories.UpgradeShellRepository,
	interactiveRepository repositories.InteractiveShellRepository,
) *RunFromRootCommand {
	return &RunFromRootCommand{
		settings:              settings,
		installCommand:        installCommand,
		formatCommand:         formatCommand,
		additionalBefore:      additionalBefore,
		parallelState:         parallelState,
		repository:            repository,
		upgradeRepository:     upgradeRepository,
		interactiveRepository: interactiveRepository,
	}
}

func (it *RunFromRootCommand) Execute(
	targetPath string,
	arguments []string,
	dependencies []entities.Dependency,
) {
	// Configure centralized cache directories before any Terragrunt invocation
	it.configureCacheEnvironment()

	// Skip formatting for state commands: state operations (mv, rm, etc.) don't modify
	// source code, so formatting is unnecessary. Skipping it also avoids file contention
	// when multiple terra processes run concurrently from the same repository.
	if !IsStateManipulationCommand(arguments) {
		it.formatCommand.Execute(dependencies)
	}

	// Validate flag combinations before execution
	it.validateFlagCombinations(arguments, targetPath)

	// Check if this is a parallel command (either state command with --all or any command with --parallel=N)
	if it.isParallelCommand(arguments) {
		// For parallel commands, skip additional before steps as they don't make sense
		// when running across multiple directories
		err := it.parallelState.Execute(targetPath, arguments, dependencies)
		if err != nil {
			logger.Fatalf("Parallel command failed: %s", err)
		}
		return
	}

	// Normal execution path for non-parallel commands
	it.additionalBefore.Execute(targetPath, arguments)

	// Translate terra confirmation flags (--yes/-y, --no/-n, legacy --reply/-r)
	// into native Terraform/Terragrunt flags, then strip the terra-level flags.
	it.warnDeprecatedReplyFlag(arguments)
	injected := BuildConfirmationInjection(arguments)
	filteredArguments := RemoveConfirmationFlags(arguments)
	filteredArguments = append(filteredArguments, injected...)

	// Use upgrade-aware repository: automatically detects when init --upgrade
	// is needed, runs it, and retries the original command.
	err := it.upgradeRepository.ExecuteCommandWithUpgrade(
		"terragrunt", filteredArguments, targetPath)
	if err != nil {
		logger.Fatalf("Terragrunt command failed: %s", err)
	}
}

// warnDeprecatedReplyFlag emits a migration warning when --reply/-r is used.
// The flag keeps working (mapped via BuildConfirmationInjection), but users should
// migrate to --yes/-y or --no/-n. Execute runs once per CLI invocation, so this
// fires at most once per process, but the warning is not deduplicated across
// repeated Execute calls within the same process (e.g., in tests).
func (it *RunFromRootCommand) warnDeprecatedReplyFlag(arguments []string) {
	if !HasReplyFlag(arguments) {
		return
	}
	yes, _ := ResolveConfirmation(arguments)
	replacement := NoFlag
	injection := "Terragrunt's --non-interactive (so the Terraform apply prompt aborts instead of proceeding)"
	if yes {
		replacement = YesFlag
		injection = "Terragrunt's --non-interactive plus Terraform's -auto-approve for apply/destroy"
	}
	logger.Warnf(
		"--reply/-r is deprecated and will be removed in a future release. "+
			"Use %s instead. It maps to %s, which reliably skips prompts without PTY pattern matching.",
		replacement, injection,
	)
}

func (it *RunFromRootCommand) hasReplyFlag(arguments []string) bool {
	return HasReplyFlag(arguments)
}

func (it *RunFromRootCommand) getReplyValue(arguments []string) string {
	return GetReplyValue(arguments)
}

func (it *RunFromRootCommand) removeReplyFlag(arguments []string) []string {
	return RemoveReplyFlag(arguments)
}

// validateFlagCombinations validates that flag combinations are correct.
// Errors and exits if invalid combinations are detected.
func (it *RunFromRootCommand) validateFlagCombinations(arguments []string, targetPath string) {
	it.validateDeprecatedFlags(arguments)

	hasParallelFlag := HasParallelFlag(arguments)
	hasAllFlag := HasAllFlag(arguments)

	// --parallel and --all cannot be used together (competing execution strategies)
	if hasParallelFlag && hasAllFlag {
		logger.Fatalf("%s", BuildParallelAllConflictError(arguments, targetPath))
	}

	// A confirmation flag (--yes/-y, --no/-n, or the deprecated --reply/-r) is
	// required when --parallel is used with interactive commands (apply, destroy)
	// because parallel workers cannot share stdin for prompts.
	if hasParallelFlag && IsInteractiveCommand(arguments) && !HasConfirmationFlag(arguments) {
		logger.Fatalf(
			"Error: a confirmation flag is required when using --parallel with apply or destroy. " +
				"Parallel workers cannot share stdin for prompts. Use --yes (or -y), --no (or -n), or --reply (or -r).",
		)
	}

	// Warn when terragrunt queue/filter flags are combined with --parallel: they are
	// silently ignored by terra's worker pool, which is the inverse misuse of the
	// --only/--skip + --all error path. The warning nudges users to the right tool.
	if hasParallelFlag && hasTerragruntQueueFlag(arguments) {
		logger.Warnf(
			"--filter, --queue-exclude-dir, and --queue-include-dir are terragrunt flags " +
				"and have no effect with --parallel=N (terra-managed parallelism). " +
				"Use --only=mod1,mod2 or --skip=mod1,mod2 for module selection, " +
				"or switch to --all to let terragrunt handle filtering natively.",
		)
	}

	it.validateSelectionFlags(arguments, hasParallelFlag, targetPath)
}

// hasTerragruntQueueFlag returns true when any terragrunt-only queue/filter flag is
// present. Used to warn when these flags are combined with terra's --parallel=N,
// where they are silently ignored because terra manages module selection itself.
func hasTerragruntQueueFlag(arguments []string) bool {
	return HasFilterFlag(arguments) ||
		HasQueueExcludeDirFlag(arguments) ||
		HasQueueIncludeDirFlag(arguments)
}

// validateDeprecatedFlags detects removed/renamed flags and exits with migration guidance.
func (it *RunFromRootCommand) validateDeprecatedFlags(arguments []string) {
	// Detect -a short flag (removed: collides with terragrunt's -a for --all)
	for _, arg := range arguments {
		if arg == DeprecatedAutoAnswerShortFlag || strings.HasPrefix(arg, DeprecatedAutoAnswerShortFlag+"=") {
			logger.Fatalf(
				"Error: the -a short flag has been removed (conflicts with terragrunt's -a for --all). " +
					"Use --yes or -y instead.",
			)
		}
	}

	// Detect --auto-answer (renamed to --yes)
	for _, arg := range arguments {
		if arg == DeprecatedAutoAnswerFlag || strings.HasPrefix(arg, DeprecatedAutoAnswerFlag+"=") {
			logger.Fatalf(
				"Error: --auto-answer has been replaced by --yes. " +
					"Use --yes or -y instead.",
			)
		}
	}

	// Detect --all with state commands (no longer intercepted by terra)
	if HasAllFlag(arguments) && IsStateManipulationCommand(arguments) {
		logger.Fatalf(
			"Error: --all cannot be used with state commands (terragrunt does not support this). " +
				"Use --parallel=5 instead. Example: terra import --parallel=5 <address> <id> <directory>",
		)
	}

	// Detect --no-parallel-bypass (removed entirely)
	if HasDeprecatedNoParallelBypassFlag(arguments) {
		logger.Fatalf(
			"Error: --no-parallel-bypass has been removed. " +
				"Use terragrunt's --parallelism=N directly for terragrunt-managed parallelism.",
		)
	}

	// Detect --include= (renamed to --only=)
	if HasDeprecatedIncludeFlag(arguments) {
		logger.Fatalf(
			"Error: --include has been renamed to --only. " +
				"Use --only=mod1,mod2 instead.",
		)
	}

	// Detect --exclude= (renamed to --skip=)
	if HasDeprecatedExcludeFlag(arguments) {
		logger.Fatalf(
			"Error: --exclude has been renamed to --skip. " +
				"Use --skip=mod1,mod2 instead.",
		)
	}
}

// validateSelectionFlags validates --only/--skip flag usage.
func (it *RunFromRootCommand) validateSelectionFlags(
	arguments []string,
	hasParallelFlag bool,
	targetPath string,
) {
	hasOnlyFlag := HasOnlyFlag(arguments)
	hasSkipFlag := HasSkipFlag(arguments)

	if !hasOnlyFlag && !hasSkipFlag {
		return
	}

	it.validateSelectionFlagValues(arguments, hasOnlyFlag, hasSkipFlag)

	// --only/--skip require --parallel=N
	if !hasParallelFlag {
		logger.Fatalf("%s", BuildSelectionFlagsError(arguments, targetPath))
	}

	it.validateSelectionFlagConflicts(arguments, hasOnlyFlag, hasSkipFlag)
}

// validateSelectionFlagValues ensures present --only/--skip flags have non-empty values.
func (it *RunFromRootCommand) validateSelectionFlagValues(
	arguments []string,
	hasOnlyFlag, hasSkipFlag bool,
) {
	if hasOnlyFlag {
		if values, found := GetOnlyValues(arguments); !found || len(values) == 0 {
			logger.Fatalf("Error: --only flag is present but has no values. " +
				"Provide comma-separated module names, e.g. --only=mod1,mod2.")
		}
	}

	if hasSkipFlag {
		if values, found := GetSkipValues(arguments); !found || len(values) == 0 {
			logger.Fatalf("Error: --skip flag is present but has no values. " +
				"Provide comma-separated module names, e.g. --skip=mod1,mod2.")
		}
	}
}

// validateSelectionFlagConflicts detects modules appearing in both --only and --skip.
func (it *RunFromRootCommand) validateSelectionFlagConflicts(
	arguments []string,
	hasOnlyFlag, hasSkipFlag bool,
) {
	if !hasOnlyFlag || !hasSkipFlag {
		return
	}

	onlyValues, _ := GetOnlyValues(arguments)
	skipValues, _ := GetSkipValues(arguments)

	for _, only := range onlyValues {
		for _, skip := range skipValues {
			if only == skip {
				logger.Fatalf(
					"Error: module %q appears in both --only and --skip. Remove it from one flag.", only,
				)
			}
		}
	}
}

// isParallelCommand checks if the command should be executed in parallel by terra.
// Returns true if --parallel=N flag is present.
func (it *RunFromRootCommand) isParallelCommand(arguments []string) bool {
	return HasParallelFlag(arguments)
}

// configureCacheEnvironment sets environment variables for centralized Terragrunt module
// and provider caching. This ensures all stacks share a single download directory and
// provider cache, avoiding redundant downloads. It enables the Terragrunt Provider Cache
// Server (TG_PROVIDER_CACHE) by default for concurrent-safe provider deduplication, and
// relies on Terragrunt's default-on CAS (Content Addressable Store) for Git clone
// deduplication.
func (it *RunFromRootCommand) configureCacheEnvironment() {
	// Owner and group only: the caches hold nothing anyone else needs to read, and an
	// existing directory keeps its own mode, since MkdirAll changes only those it creates.
	const dirPermissions = 0o750

	moduleDir, moduleDirErr := it.settings.GetModuleCacheDir()
	if moduleDirErr != nil {
		logger.Warnf("Could not determine module cache directory: %s", moduleDirErr)
	} else if mkdirErr := os.MkdirAll(moduleDir, dirPermissions); mkdirErr != nil { // nosemgrep: go.lang.correctness.permissions.file_permission.incorrect-default-permission
		logger.Warnf("Could not create module cache directory %s: %s", moduleDir, mkdirErr)
	} else if setenvErr := os.Setenv("TG_DOWNLOAD_DIR", moduleDir); setenvErr != nil {
		logger.Warnf("Could not set TG_DOWNLOAD_DIR: %s", setenvErr)
	} else {
		logger.Debugf("Module cache directory set to %s", moduleDir)
	}

	providerDir, providerDirErr := it.settings.GetProviderCacheDir()
	if providerDirErr != nil {
		logger.Warnf("Could not determine provider cache directory: %s", providerDirErr)
	} else if mkdirErr := os.MkdirAll(providerDir, dirPermissions); mkdirErr != nil { // nosemgrep: go.lang.correctness.permissions.file_permission.incorrect-default-permission
		logger.Warnf("Could not create provider cache directory %s: %s", providerDir, mkdirErr)
	} else if setenvErr := os.Setenv("TG_PROVIDER_CACHE_DIR", providerDir); setenvErr != nil {
		logger.Warnf("Could not set TG_PROVIDER_CACHE_DIR: %s", setenvErr)
	} else {
		logger.Debugf("Provider cache directory set to %s", providerDir)
	}

	// Explicitly unset TF_PLUGIN_CACHE_DIR to prevent conflicts from inherited environment.
	// TF_PLUGIN_CACHE_DIR causes "text file busy" errors during parallel execution because
	// Terraform directly creates symlinks without file locking.
	if err := os.Unsetenv("TF_PLUGIN_CACHE_DIR"); err != nil {
		logger.Warnf("Could not unset TF_PLUGIN_CACHE_DIR: %s", err)
	}

	// Enable Terragrunt Provider Cache Server by default.
	// The server starts a localhost proxy that downloads each provider once with file
	// locking and creates symlinks for subsequent modules. This is safe for concurrent
	// access from parallel goroutines, unlike TF_PLUGIN_CACHE_DIR which causes "text
	// file busy" errors during parallel execution.
	setOrUnsetEnv("TG_PROVIDER_CACHE", "1", it.settings.TerraNoProviderCache)

	// Force Terragrunt to honor TG_PROVIDER_CACHE_DIR when the Provider Cache Server
	// is enabled. Terragrunt 0.99+ ships an "auto-provider-cache-dir"
	// feature (auto-enabled together with CAS) that ignores
	// TG_PROVIDER_CACHE_DIR and writes providers into a per-module directory inside
	// TG_DOWNLOAD_DIR. That defeats the whole point of the centralized provider cache:
	// the path terra advertises stays empty and each new go-getter source hash pays
	// the full provider download cost, even across two terminals pointed at the same
	// cache. Setting TG_NO_AUTO_PROVIDER_CACHE_DIR=true keeps the Provider Cache
	// Server writing to the path terra just configured, so one download serves every
	// stack, repo, and terminal until the provider version changes.
	setOrUnsetEnv("TG_NO_AUTO_PROVIDER_CACHE_DIR", "true", it.settings.TerraNoProviderCache)

	// CAS (Content Addressable Store) deduplicates Git clones via hard links, reducing
	// disk usage and clone times. Terragrunt graduated CAS from an experiment to a
	// stable, default-on feature in 1.1, so the former TG_EXPERIMENT=cas opt-in is
	// unnecessary and now emits an "experiment(s) already completed: cas" warning on
	// every run. CAS is therefore left at its default (enabled); TERRA_NO_CAS is honored
	// through the stable TG_NO_CAS opt-out flag, whose inverse polarity (setting it
	// DISABLES CAS) is why the disabled argument is negated here. Any stray TG_NO_CAS
	// inherited from the parent environment is cleared when CAS is left enabled.
	setOrUnsetEnv("TG_NO_CAS", "true", !it.settings.TerraNoCAS)

	// A user may still export TG_EXPERIMENT=cas from an older workflow. Because cas is a
	// completed experiment, Terragrunt keeps warning about it no matter what terra sets,
	// so strip just the cas entry from any inherited TG_EXPERIMENT to silence the warning
	// while leaving other experiments the user configured intact.
	pruneCompletedExperiment("cas")

	// Enable Terragrunt Partial Parse Config Cache by default.
	// Caches parsed HCL configs across modules sharing the same root include,
	// speeding up config parsing in large codebases.
	setOrUnsetEnv(
		"TG_USE_PARTIAL_PARSE_CONFIG_CACHE",
		"true",
		it.settings.TerraNoPartialParseCache,
	)
}

// setOrUnsetEnv sets the environment variable to the given value when disabled is false,
// or unsets it when disabled is true to ensure the opt-out is deterministic.
func setOrUnsetEnv(key, value string, disabled bool) {
	if disabled {
		if err := os.Unsetenv(key); err != nil {
			logger.Warnf("Could not unset %s: %s", key, err)
		}
		return
	}

	if err := os.Setenv(key, value); err != nil {
		logger.Warnf("Could not set %s: %s", key, err)
	} else {
		logger.Debugf("%s set to %s", key, value)
	}
}

// pruneCompletedExperiment removes a single completed experiment from an inherited
// TG_EXPERIMENT value so Terragrunt stops warning that it is "already completed", while
// preserving any other experiments the user configured. It is a no-op when TG_EXPERIMENT
// is unset or does not contain the experiment.
func pruneCompletedExperiment(name string) {
	raw, ok := os.LookupEnv("TG_EXPERIMENT")
	if !ok {
		return
	}

	parts := strings.Split(raw, ",")
	kept := make([]string, 0, len(parts))
	for _, experiment := range parts {
		trimmed := strings.TrimSpace(experiment)
		if trimmed != "" && trimmed != name {
			kept = append(kept, trimmed)
		}
	}

	joined := strings.Join(kept, ",")
	if joined == raw {
		return
	}

	if joined == "" {
		if err := os.Unsetenv("TG_EXPERIMENT"); err != nil {
			logger.Warnf("Could not unset TG_EXPERIMENT: %s", err)
		}
		return
	}

	if err := os.Setenv("TG_EXPERIMENT", joined); err != nil {
		logger.Warnf("Could not set TG_EXPERIMENT: %s", err)
	}
}

// ConfigureCacheEnvironmentPublic is a public wrapper for testing the private configureCacheEnvironment method.
func (it *RunFromRootCommand) ConfigureCacheEnvironmentPublic() {
	it.configureCacheEnvironment()
}

// HasReplyFlagPublic is a public wrapper for testing the private hasReplyFlag method.
func (it *RunFromRootCommand) HasReplyFlagPublic(arguments []string) bool {
	return it.hasReplyFlag(arguments)
}

// GetReplyValuePublic is a public wrapper for testing the private getReplyValue method.
func (it *RunFromRootCommand) GetReplyValuePublic(arguments []string) string {
	return it.getReplyValue(arguments)
}

// RemoveReplyFlagPublic is a public wrapper for testing the private removeReplyFlag method.
func (it *RunFromRootCommand) RemoveReplyFlagPublic(arguments []string) []string {
	return it.removeReplyFlag(arguments)
}
