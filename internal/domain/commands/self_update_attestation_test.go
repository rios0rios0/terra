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

func TestSelfUpdateAttestation(t *testing.T) {
	t.Parallel()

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
