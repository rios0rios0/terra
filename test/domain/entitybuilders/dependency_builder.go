package entitybuilders

import (
	"github.com/rios0rios0/terra/internal/domain/entities"
	testkit "github.com/rios0rios0/testkit/pkg/test"
)

// DependencyBuilder helps create test dependencies with a fluent interface.
type DependencyBuilder struct {
	*testkit.BaseBuilder

	name                 string
	cli                  string
	binaryURL            string
	versionURL           string
	regexVersion         string
	fallbackVersionURL   string
	fallbackRegexVersion string
	formattingCommand    []string
}

// NewDependencyBuilder creates a new dependency builder.
func NewDependencyBuilder() *DependencyBuilder {
	return &DependencyBuilder{
		BaseBuilder:       testkit.NewBaseBuilder(),
		name:              "TestDependency",
		cli:               "test-dependency",
		regexVersion:      `"version":"([^"]+)"`,
		formattingCommand: []string{"format"},
	}
}

// WithName sets the dependency name.
func (b *DependencyBuilder) WithName(name string) *DependencyBuilder {
	b.name = name
	return b
}

// WithCLI sets the CLI name.
func (b *DependencyBuilder) WithCLI(cli string) *DependencyBuilder {
	b.cli = cli
	return b
}

// WithBinaryURL sets the binary URL.
func (b *DependencyBuilder) WithBinaryURL(url string) *DependencyBuilder {
	b.binaryURL = url
	return b
}

// WithVersionURL sets the version URL.
func (b *DependencyBuilder) WithVersionURL(url string) *DependencyBuilder {
	b.versionURL = url
	return b
}

// WithRegexVersion sets the regex version pattern.
func (b *DependencyBuilder) WithRegexVersion(regex string) *DependencyBuilder {
	b.regexVersion = regex
	return b
}

// WithFallbackVersion sets the second version source and the pattern that reads it.
func (b *DependencyBuilder) WithFallbackVersion(url, regex string) *DependencyBuilder {
	b.fallbackVersionURL = url
	b.fallbackRegexVersion = regex
	return b
}

// WithFormattingCommand sets the formatting command.
func (b *DependencyBuilder) WithFormattingCommand(cmd []string) *DependencyBuilder {
	fmtCmd := make([]string, len(cmd))
	copy(fmtCmd, cmd)
	b.formattingCommand = fmtCmd
	return b
}

// WithTerraformPattern sets up Terraform-like patterns.
func (b *DependencyBuilder) WithTerraformPattern() *DependencyBuilder {
	return b.WithRegexVersion(`"current_version":"([^"]+)"`)
}

// WithTerragruntPattern sets up Terragrunt-like patterns.
func (b *DependencyBuilder) WithTerragruntPattern() *DependencyBuilder {
	return b.WithRegexVersion(`"tag_name":"v([^"]+)"`)
}

// Build creates the dependency (satisfies testkit.Builder interface).
func (b *DependencyBuilder) Build() any {
	return b.BuildDependency()
}

// BuildDependency creates the dependency with a concrete return type for convenience.
func (b *DependencyBuilder) BuildDependency() entities.Dependency {
	return entities.Dependency{
		Name:                 b.name,
		CLI:                  b.cli,
		BinaryURL:            b.binaryURL,
		VersionURL:           b.versionURL,
		RegexVersion:         b.regexVersion,
		FallbackVersionURL:   b.fallbackVersionURL,
		FallbackRegexVersion: b.fallbackRegexVersion,
		FormattingCommand:    b.formattingCommand,
	}
}

// Reset clears the builder state, allowing it to be reused.
func (b *DependencyBuilder) Reset() testkit.Builder {
	b.BaseBuilder.Reset()
	b.name = "TestDependency"
	b.cli = "test-dependency"
	b.binaryURL = ""
	b.versionURL = ""
	b.regexVersion = `"version":"([^"]+)"`
	b.fallbackVersionURL = ""
	b.fallbackRegexVersion = ""
	b.formattingCommand = []string{"format"}
	return b
}

// Clone creates a deep copy of the DependencyBuilder.
func (b *DependencyBuilder) Clone() testkit.Builder {
	fmtCmd := make([]string, len(b.formattingCommand))
	copy(fmtCmd, b.formattingCommand)
	return &DependencyBuilder{
		BaseBuilder:          cloneBase(b.BaseBuilder),
		name:                 b.name,
		cli:                  b.cli,
		binaryURL:            b.binaryURL,
		versionURL:           b.versionURL,
		regexVersion:         b.regexVersion,
		fallbackVersionURL:   b.fallbackVersionURL,
		fallbackRegexVersion: b.fallbackRegexVersion,
		formattingCommand:    fmtCmd,
	}
}
