package commands_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rios0rios0/terra/internal/domain/commands"
)

// installScriptValue is the value install.sh assigns to variable, read from its source, whose
// lines may end in CRLF where a Windows checkout converted them.
func installScriptValue(t *testing.T, variable string) string {
	t.Helper()
	script, err := os.ReadFile(filepath.Join("..", "..", "..", "install.sh"))
	require.NoError(t, err)
	match := regexp.MustCompile(`(?m)^` + variable + `="([^"]*)"\r?$`).FindSubmatch(script)
	require.NotNil(t, match, "install.sh assigns no %s", variable)
	return string(match[1])
}

func TestSelfUpdateAttestation(t *testing.T) {
	t.Parallel()

	t.Run("should trust the signer workflow install.sh trusts", func(t *testing.T) {
		t.Parallel()
		// given
		want := installScriptValue(t, "SIGNER_WORKFLOW")

		// when
		policy := commands.SelfUpdateAttestation()

		// then
		assert.Equal(t, want, policy.SignerWorkflow)
	})

	t.Run("should trust the workflow that releases terra", func(t *testing.T) {
		t.Parallel()
		// given
		workflow, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "workflows", "default.yaml"))
		require.NoError(t, err)

		// when
		policy := commands.SelfUpdateAttestation()

		// then
		assert.Contains(t, string(workflow), "uses: '"+policy.SignerWorkflow+"@")
	})

	t.Run("should expect attestation.jsonl from the release install.sh expects it from", func(t *testing.T) {
		t.Parallel()
		// given
		want := installScriptValue(t, "BUNDLED_SINCE")

		// when
		policy := commands.SelfUpdateAttestation()

		// then
		assert.Equal(t, want, policy.BundledSince)
	})

	t.Run("should name the first release with attestation.jsonl as major.minor.patch", func(t *testing.T) {
		t.Parallel()
		// given
		release := regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

		// when
		policy := commands.SelfUpdateAttestation()

		// then
		assert.Regexp(t, release, policy.BundledSince)
	})
}
