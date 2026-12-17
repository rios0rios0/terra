package controllers

import (
	"github.com/rios0rios0/terra/internal/domain/commands"
	"github.com/rios0rios0/terra/internal/domain/entities"
	logger "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

type SelfUpdateController struct {
	command commands.SelfUpdate
}

func NewSelfUpdateController(command commands.SelfUpdate) *SelfUpdateController {
	return &SelfUpdateController{command: command}
}

func (it *SelfUpdateController) GetBind() entities.ControllerBind {
	return entities.ControllerBind{
		Use:   "self-update",
		Short: "Update terra to the latest version",
		Long: "Download the latest version of terra from GitHub releases and install it once the archive " +
			"matches the release's checksums and gh attestation verify proves its build provenance. " +
			"TERRA_ATTESTATION (auto, require or skip) sets what happens when gh cannot verify it.",
	}
}

func (it *SelfUpdateController) Execute(cmd *cobra.Command, _ []string) {
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	force, _ := cmd.Flags().GetBool("force")

	err := it.command.Execute(dryRun, force)
	if err != nil {
		logger.Fatalf("Self-update failed: %s", err)
	}
}
