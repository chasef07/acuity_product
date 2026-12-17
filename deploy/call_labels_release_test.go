package deploy_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProductReleaseDoesNotConfigureJudgeCredential(t *testing.T) {
	root := filepath.Dir(releaseDeployDirectory(t))
	for _, name := range []string{
		".github/workflows/release.yml", "cloudbuild.release.yaml",
		"deploy/deploy-production-release.sh", "deploy/cloud-run-commands.example.sh",
	} {
		raw, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "OPENROUTER") {
			t.Errorf("%s still configures a Product judge credential", name)
		}
	}
}
