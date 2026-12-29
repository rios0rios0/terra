package controllers_test

import (
	"net/url"
	"regexp"
	"testing"

	"github.com/rios0rios0/terra/internal/domain/entities"
	"github.com/rios0rios0/terra/internal/infrastructure/controllers"
	"github.com/rios0rios0/terra/test/domain/commanddoubles"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/dig"
)

func TestRegisterProviders(t *testing.T) {
	t.Parallel()

	t.Run("should register all controller providers when container is valid", func(t *testing.T) {
		t.Parallel()
		// GIVEN: A fresh DIG container
		container := dig.New()

		// WHEN: Registering all controller providers
		err := controllers.RegisterProviders(container)

		// THEN: Should succeed without error
		assert.NoError(t, err)
	})

	t.Run("should return error when called twice on same container", func(t *testing.T) {
		t.Parallel()
		// GIVEN: A container that already has all providers registered
		container := dig.New()
		firstErr := controllers.RegisterProviders(container)
		require.NoError(t, firstErr)

		// WHEN: Attempting to register all providers again
		err := controllers.RegisterProviders(container)

		// THEN: Should return an error due to duplicate registration
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already provided")
	})

	t.Run("should give Terraform a fallback version source when dependencies are provided", func(t *testing.T) {
		t.Parallel()
		// GIVEN: A container with all providers registered
		container := dig.New()
		require.NoError(t, controllers.RegisterProviders(container))

		// WHEN: Reading the Terraform dependency
		var terraform entities.Dependency
		err := container.Invoke(func(dependencies []entities.Dependency) {
			for _, dependency := range dependencies {
				if dependency.CLI == "terraform" {
					terraform = dependency
				}
			}
		})

		// THEN: Should point the fallback outside HashiCorp, whose services fail together
		require.NoError(t, err)
		fallback, err := url.Parse(terraform.FallbackVersionURL)
		require.NoError(t, err)
		assert.Equal(t, "api.github.com", fallback.Host)

		// THEN: Should read a stable version from it, and never a prerelease
		pattern := regexp.MustCompile(terraform.FallbackRegexVersion)
		assert.Equal(t, "1.17.3", pattern.FindStringSubmatch(`{"tag_name":"v1.17.3","draft":false}`)[1])
		assert.Nil(t, pattern.FindStringSubmatch(`{"tag_name":"v1.18.0-rc1","draft":false}`))
	})
}

func TestNewControllers(t *testing.T) {
	t.Parallel()

	t.Run("should create controllers list when all controllers provided", func(t *testing.T) {
		t.Parallel()
		// given
		deps := []entities.Dependency{}
		deleteCache := controllers.NewDeleteCacheController(&commanddoubles.StubDeleteCacheCommand{})
		formatFiles := controllers.NewFormatFilesController(&commanddoubles.StubFormatFilesCommand{}, deps)
		installDeps := controllers.NewInstallDependenciesController(
			&commanddoubles.StubInstallDependenciesCommand{}, deps,
		)
		updateDeps := controllers.NewUpdateDependenciesController(
			&commanddoubles.StubInstallDependenciesCommand{}, deps,
		)
		selfUpdate := controllers.NewSelfUpdateController(&commanddoubles.StubSelfUpdateCommand{})
		version := controllers.NewVersionController(&commanddoubles.StubVersionCommand{})

		// when
		result := controllers.NewControllers(
			deleteCache, formatFiles, installDeps, updateDeps, selfUpdate, version,
		)

		// then
		require.NotNil(t, result)
		assert.Len(t, *result, 6)
	})
}
