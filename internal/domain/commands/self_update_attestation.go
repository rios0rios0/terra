package commands

import "github.com/rios0rios0/cliforge/pkg/selfupdate"

const (
	// releaseSignerWorkflow is the workflow that builds, attests and publishes every release of
	// terra, the one .github/workflows/default.yaml calls.
	releaseSignerWorkflow = "rios0rios0/pipelines/.github/workflows/go-binary.yaml"
	// attestationBundledSince is the first release that publishes its attestation as
	// attestation.jsonl, the release this check ships in: every release from it on is cut by a
	// release workflow that holds the attestation permissions and attaches that file. An empty
	// value would turn the floor off.
	attestationBundledSince = "1.19.0"
)

// selfUpdateAttestation is how self-update verifies the build provenance of the release it
// installs: gh attestation verify has to prove that the release workflow built the archive, and
// from attestationBundledSince on, a release whose attestation.jsonl cannot be downloaded is
// refused when gh holds no token.
func selfUpdateAttestation() selfupdate.AttestationPolicy {
	return selfupdate.AttestationPolicy{
		SignerWorkflow: releaseSignerWorkflow,
		BundledSince:   attestationBundledSince,
	}
}
