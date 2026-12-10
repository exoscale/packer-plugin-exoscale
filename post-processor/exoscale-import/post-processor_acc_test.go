package exoscaleimport

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/hashicorp/packer-plugin-sdk/acctest"
	"github.com/hashicorp/packer-plugin-sdk/packer"
	"github.com/stretchr/testify/require"

	exoapi "github.com/exoscale/egoscale/v2/api"
	egoscalev3 "github.com/exoscale/egoscale/v3"
)

var (
	// /!\/!\/!\ The SOS bucket used in the acceptance tests is located in CH-DK-2 /!\/!\/!\
	testAccImageBucket   = "eat-template-images"
	testAccTemplateZones = []string{"ch-dk-2", "ch-gva-2"}

	testAccTemplateName        = "packer-plugin-test-" + new(testSuite).randomString(6)
	testAccTemplateDescription = new(testSuite).randomString(10)
	testAccTemplateUsername    = strings.ToLower(new(testSuite).randomString(10))
	testAccTemplateMaintainer  = "Exoscale"
	testAccTemplateVersion     = "0.acceptance"
	testAccTemplateBuild       = new(testSuite).randomString(8)
	testAccImageFile           = "./testdata/test-packer-post-processor-exoscale-import.qcow2"
)

type testMockArtifact struct {
	files []string
}

func (a *testMockArtifact) BuilderId() string          { return qemuBuilderID }
func (a *testMockArtifact) Files() []string            { return a.files }
func (a *testMockArtifact) Id() string                 { return "" }
func (a *testMockArtifact) String() string             { return "" }
func (a *testMockArtifact) State(_ string) interface{} { return nil }
func (a *testMockArtifact) Destroy() error             { return nil }

func TestAccPostProcessor(t *testing.T) {
	var postProcessor PostProcessor

	if v := os.Getenv(acctest.TestEnvVar); v == "" {
		t.Skipf("Acceptance tests skipped unless env '%s' set", acctest.TestEnvVar)
		return
	}

	require.NotEmpty(t, os.Getenv("EXOSCALE_API_KEY"),
		"EXOSCALE_API_KEY environment variable must be set for acceptance tests")
	require.NotEmpty(t, os.Getenv("EXOSCALE_API_SECRET"),
		"EXOSCALE_API_SECRET environment variable must be set for acceptance tests")

	err := postProcessor.Configure([]interface{}{map[string]interface{}{
		"api_key":              os.Getenv("EXOSCALE_API_KEY"),
		"api_secret":           os.Getenv("EXOSCALE_API_SECRET"),
		"image_bucket":         testAccImageBucket,
		"template_zones":       testAccTemplateZones,
		"template_name":        testAccTemplateName,
		"template_description": testAccTemplateDescription,
		"template_username":    testAccTemplateUsername,
		"template_maintainer":  testAccTemplateMaintainer,
		"template_version":     testAccTemplateVersion,
		"template_build":       testAccTemplateBuild,
		"template_application_consistent_snapshot_enabled": true,
	}}...)
	require.NoError(t, err)

	artifact, _, _, err := postProcessor.PostProcess(
		context.Background(),
		packer.TestUi(t),
		&testMockArtifact{files: []string{testAccImageFile}})
	require.NoError(t, err)
	require.NotNil(t, artifact)
	t.Cleanup(func() { require.NoError(t, artifact.Destroy()) })

	a := artifact.(*Artifact)
	require.Equal(t, len(a.templates), len(testAccTemplateZones))
	for _, template := range a.templates {
		require.NotNil(t, template.ID)
		require.Equal(t, testAccTemplateName, *template.Name)
		require.Equal(t, testAccTemplateDescription, *template.Description)
		require.Equal(t, defaultTemplateBootMode, *template.BootMode)
		require.Equal(t, testAccTemplateUsername, *template.DefaultUser)
		require.Equal(t, testAccTemplateMaintainer, *template.Maintainer)
		require.Equal(t, testAccTemplateVersion, *template.Version)
		require.Equal(t, testAccTemplateBuild, *template.Build)
		require.NotNil(t, template.Zone)
		endpoint := exoapi.NewReqEndpoint(postProcessor.config.APIEnvironment, *template.Zone)
		client := postProcessor.registration.WithEndpoint(egoscalev3.Endpoint("https://" + endpoint.Host() + "/" + exoapi.Prefix))
		registered, err := client.GetTemplate(t.Context(), egoscalev3.UUID(*template.ID))
		require.NoError(t, err)
		require.NotNil(t, registered.ApplicationConsistentSnapshotEnabled)
		require.True(t, *registered.ApplicationConsistentSnapshotEnabled, "ACS disabled in %s", *template.Zone)
	}
}
