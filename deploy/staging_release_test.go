package deploy_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/oasdiff/yaml3"
)

type releaseWorkflowStep struct {
	ID              string            `yaml:"id"`
	If              string            `yaml:"if"`
	With            map[string]string `yaml:"with"`
	Run             string            `yaml:"run"`
	ContinueOnError bool              `yaml:"continue-on-error"`
	TimeoutMinutes  int               `yaml:"timeout-minutes"`
}

type releaseWorkflowJob struct {
	If          string   `yaml:"if"`
	Needs       []string `yaml:"needs"`
	Environment struct {
		Name string `yaml:"name"`
	} `yaml:"environment"`
	Steps []releaseWorkflowStep `yaml:"steps"`
}

func readReleaseWorkflowJobs(t *testing.T) map[string]releaseWorkflowJob {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(releaseDeployDirectory(t)), ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]releaseWorkflowJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(raw, &workflow); err != nil {
		t.Fatal(err)
	}
	return workflow.Jobs
}

func TestStagingDeploysEveryVerifiedMainPushBeforeProduction(t *testing.T) {
	jobs := readReleaseWorkflowJobs(t)
	staging, ok := jobs["staging"]
	if !ok {
		t.Fatal("release workflow has no staging job")
	}
	if staging.If != jobs["release-please"].If {
		t.Errorf("staging runs on %q, want every verified push to main like release-please (%q)", staging.If, jobs["release-please"].If)
	}
	if staging.Environment.Name != "staging" {
		t.Errorf("staging job environment = %q", staging.Environment.Name)
	}
	var script string
	var checkoutRef string
	var auth map[string]string
	for _, step := range staging.Steps {
		script += step.Run
		if ref, ok := step.With["ref"]; ok {
			checkoutRef = ref
		}
		if _, ok := step.With["workload_identity_provider"]; ok {
			auth = step.With
		}
	}
	if checkoutRef != "${{ github.event.workflow_run.head_sha }}" {
		t.Errorf("staging checks out %q, want the verified push", checkoutRef)
	}
	if auth["workload_identity_provider"] != "projects/730635653216/locations/global/workloadIdentityPools/github-actions/providers/github" ||
		auth["service_account"] != "acuity-product-cloud-deploy@acuity-health-staging.iam.gserviceaccount.com" {
		t.Errorf("staging must authenticate only to the staging project, got %v", auth)
	}
	for _, required := range []string{
		"--project=acuity-health-staging",
		"_RELEASE_ENVIRONMENT=staging",
		"_PORTAL_API_URL=https://acuity-portal-api-2tl3beo4pq-ue.a.run.app",
		"_REALTIME_URL=https://acuity-realtime-2tl3beo4pq-ue.a.run.app",
	} {
		if !strings.Contains(script, required) {
			t.Errorf("staging release omits %q", required)
		}
	}
	for _, forbidden := range []string{"vars.", "MIDDLEWARE", "cbuqwpsdsq", "acuity-health-prod"} {
		if strings.Contains(script, forbidden) {
			t.Errorf("staging release reads %q, which can resolve to production", forbidden)
		}
	}

	deploy := jobs["deploy"]
	if !strings.Contains(strings.Join(deploy.Needs, ","), "staging") ||
		!strings.Contains(deploy.If, "needs.staging.result == 'success'") {
		t.Errorf("production deploys without staging passing: needs %v, if %q", deploy.Needs, deploy.If)
	}
}

func TestStagingScalesToZeroOnlyAfterItsReleasePasses(t *testing.T) {
	steps := readReleaseWorkflowJobs(t)["staging"].Steps
	release := slices.IndexFunc(steps, func(step releaseWorkflowStep) bool {
		return strings.Contains(step.Run, "gcloud builds submit")
	})
	scale := slices.IndexFunc(steps, func(step releaseWorkflowStep) bool {
		return strings.Contains(step.Run, "worker-pools update")
	})
	if release < 0 || scale <= release {
		t.Fatalf("staging scales down at step %d, want after its release at step %d", scale, release)
	}
	if steps[scale].If != "" {
		t.Errorf("staging scales down on %q, want only after a passing release", steps[scale].If)
	}
	if !steps[scale].ContinueOnError || steps[scale].TimeoutMinutes == 0 {
		t.Error("a failed or hung staging scale-down would block the production deploy")
	}

	path, gcloudCapture, _ := installReleaseFakes(t)
	command := exec.Command("bash", "-e", "-c", steps[scale].Run)
	command.Env = []string{"PATH=" + path, "GCLOUD_CAPTURE=" + gcloudCapture}
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("scale staging down: %v\n%s", err, output)
	}
	const target = "\t--project=acuity-health-staging\t--region=us-east1\t"
	want := []string{
		"run\tworker-pools\tupdate\tacuity-worker" + target + "--instances=0\t--quiet",
		"run\tservices\tupdate\tacuity-portal-api" + target + "--min=0\t--quiet",
		"run\tservices\tupdate\tacuity-provider-ingress" + target + "--min=0\t--quiet",
		"run\tservices\tupdate\tacuity-realtime" + target + "--min=0\t--quiet",
		"run\tservices\tupdate\tacuity-web" + target + "--min=0\t--quiet",
	}
	if got := capturedGcloudCommands(t, gcloudCapture); !slices.Equal(got, want) {
		t.Errorf("scale-down commands:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestStagingSkipsOnlyTheReleaseStepAndOnlyWhenTheCheckSaysSo(t *testing.T) {
	for _, step := range readReleaseWorkflowJobs(t)["staging"].Steps {
		switch {
		case step.ID == "check":
			if step.If != "github.run_attempt == 1" {
				t.Errorf("staging check runs on %q, want a re-run to always deploy", step.If)
			}
			if !step.ContinueOnError {
				t.Error("a broken staging check would block the release instead of deploying")
			}
			if step.Run != `./deploy/staging-release-needed.sh >>"$GITHUB_OUTPUT"` {
				t.Errorf("staging check runs %q", step.Run)
			}
		case strings.Contains(step.Run, "gcloud builds submit"):
			if step.If != "steps.check.outputs.needed != 'false'" {
				t.Errorf("staging releases on %q, want every case the check does not clear", step.If)
			}
		case step.If != "":
			t.Errorf("staging step %q is conditional on %q", step.Run, step.If)
		}
	}
}

func TestStagingReleaseIsSkippedOnlyForVersionFilesOnAPassingBuild(t *testing.T) {
	const packageJSON = `{"name":"web","version":"1.0.0","dependencies":{"next":"1"}}`
	for _, test := range []struct {
		name    string
		changes map[string]string
		build   string
		want    string
	}{
		{name: "release commit", changes: map[string]string{
			"CHANGELOG.md": "1.1.0", "version.txt": "1.1.0", ".release-please-manifest.json": "1.1.0",
			"web/package.json": strings.Replace(packageJSON, "1.0.0", "1.1.0", 1),
		}, want: "needed=false"},
		{name: "same commit", want: "needed=false"},
		{name: "code beside version files", changes: map[string]string{"version.txt": "1.1.0", "backend/main.go": "new"}, want: "needed=true"},
		{name: "version file name in another directory", changes: map[string]string{"backend/version.txt": "1.1.0"}, want: "needed=true"},
		{name: "code renamed to a version file", changes: map[string]string{"backend/main.go": "", "CHANGELOG.md": "old"}, want: "needed=true"},
		{name: "dependency change", changes: map[string]string{"web/package.json": strings.Replace(packageJSON, `"next":"1"`, `"next":"2"`, 1)}, want: "needed=true"},
		{name: "unreadable package file", changes: map[string]string{"web/package.json": "{"}, want: "needed=true"},
		{name: "deleted package file", changes: map[string]string{"web/package.json": ""}, want: "needed=true"},
		{name: "failed build", build: "FAILURE\tstaging\tSTAGED", want: "needed=true"},
		{name: "unfinished build", build: "WORKING\tstaging\tSTAGED", want: "needed=true"},
		{name: "production build", build: "SUCCESS\tproduction\tSTAGED", want: "needed=true"},
		{name: "other build", build: "SUCCESS\t\t", want: "needed=true"},
		{name: "unknown commit", build: "SUCCESS\tstaging\t" + strings.Repeat("0", 40), want: "needed=true"},
		{name: "no builds", build: "NONE", want: "needed=true"},
		{name: "failed lookup", build: "ERROR", want: "needed=true"},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository := t.TempDir()
			git := func(arguments ...string) string {
				t.Helper()
				command := exec.Command("git", append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.test", "-c", "commit.gpgsign=false"}, arguments...)...)
				command.Dir = repository
				output, err := command.CombinedOutput()
				if err != nil {
					t.Fatalf("git %v: %v\n%s", arguments, err, output)
				}
				return strings.TrimSpace(string(output))
			}
			commit := func(files map[string]string) string {
				t.Helper()
				for name, content := range files {
					path := filepath.Join(repository, name)
					if content == "" {
						if err := os.Remove(path); err != nil {
							t.Fatal(err)
						}
						continue
					}
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				git("add", "--all")
				git("commit", "--quiet", "--allow-empty", "--message", "change")
				return git("rev-parse", "HEAD")
			}
			git("init", "--quiet")
			staged := commit(map[string]string{
				"CHANGELOG.md": "1.0.0", "version.txt": "1.0.0", ".release-please-manifest.json": "1.0.0",
				"web/package.json": packageJSON, "backend/main.go": "old",
			})
			release := staged
			if test.changes != nil {
				release = commit(test.changes)
			}

			build := test.build
			if build == "" {
				build = "SUCCESS\tstaging\tSTAGED"
			}
			fakes := t.TempDir()
			gcloud := `#!/bin/sh
case "$*" in
  "builds list --project=acuity-health-staging --region=us-east1 --sort-by=~createTime --limit=1 --format="*) ;;
  *) exit 2 ;;
esac
[ "$NEWEST_BUILD" != ERROR ] || exit 1
[ "$NEWEST_BUILD" = NONE ] || printf '%s\n' "$NEWEST_BUILD"
`
			if err := os.WriteFile(filepath.Join(fakes, "gcloud"), []byte(gcloud), 0o700); err != nil {
				t.Fatal(err)
			}
			command := exec.Command(filepath.Join(releaseDeployDirectory(t), "staging-release-needed.sh"))
			command.Dir = repository
			command.Env = append(os.Environ(),
				"PATH="+fakes+string(os.PathListSeparator)+os.Getenv("PATH"),
				"RELEASE_SHA="+release,
				"NEWEST_BUILD="+strings.ReplaceAll(build, "STAGED", staged),
			)
			output, err := command.Output()
			if err != nil {
				t.Fatalf("staging check must never fail the job: %v", err)
			}
			if got := strings.TrimSpace(string(output)); got != test.want {
				t.Errorf("staging check printed %q, want %q", got, test.want)
			}
		})
	}
}
