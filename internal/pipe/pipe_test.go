package pipe

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func load(t *testing.T, path string) *Spec {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func rules(fs []Finding) map[string]Severity {
	m := map[string]Severity{}
	for _, f := range fs {
		m[f.Rule] = f.Severity
	}
	return m
}

func TestGoodSpecHasNoFindings(t *testing.T) {
	if fs := Lint(load(t, "../../examples/shop.yaml")); len(fs) != 0 {
		t.Fatalf("want none, got %+v", fs)
	}
}

func TestBrokenSpecHitsEachRule(t *testing.T) {
	got := rules(Lint(load(t, "../../examples/broken.yaml")))
	for _, id := range []string{"MP001", "MP002", "MP004", "MP005", "MP006", "MP007", "MP009", "MP010"} {
		if got[id] == "" {
			t.Errorf("missing %s in %v", id, got)
		}
	}
}

func TestParseRejectsTyposAndBadKeys(t *testing.T) {
	cases := map[string]string{
		"unknown field": "name: a\nkey: AB\nprojectKey: PK\nandroid: {tasks: [x], agnet: y}\n",
		"lower key":     "name: a\nkey: ab\nprojectKey: PK\nandroid: {tasks: [x]}\n",
		"no platform":   "name: a\nkey: AB\nprojectKey: PK\n",
		"empty tasks":   "name: a\nkey: AB\nprojectKey: PK\nandroid: {tasks: []}\n",
	}
	for n, c := range cases {
		if _, err := Parse([]byte(c)); err == nil {
			t.Errorf("%s: want an error", n)
		}
	}
}

func TestJenkinsfileShape(t *testing.T) {
	j := Jenkinsfile(load(t, "../../examples/shop.yaml"))
	for _, want := range []string{
		"agent none", "parallel {", "stage('Android')", "stage('iOS')", "label 'macos'",
		"disableConcurrentBuilds(abortPrevious: true)", "timeout(time: 60, unit: 'MINUTES')",
		"credentialsId: 'android-release-keystore'", "Xcode 26.2 required", "Gradle 8.10.2 required",
		"junit allowEmptyResults", "archiveArtifacts", "when { branch 'main' }", "fastlane ios beta",
		"artifactory_publish.py",
	} {
		if !strings.Contains(j, want) {
			t.Errorf("Jenkinsfile missing %q", want)
		}
	}
	if strings.Contains(j, `"""`) {
		t.Error("secrets must be in single quoted sh blocks, no interpolation")
	}
}

func TestSecretsNeverInlinedInEitherOutput(t *testing.T) {
	s := load(t, "../../examples/shop.yaml")
	b, err := BambooSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	// A password may only be assigned from a variable (starts with $ or a quote then $), never a literal.
	literal := regexp.MustCompile(`(?i)(password|passwd|secret|token)\s*=\s*["']?[^$"'\s]`)
	for _, out := range []string{Jenkinsfile(s), b} {
		if m := literal.FindString(out); m != "" {
			t.Errorf("literal secret-looking assignment: %q", m)
		}
		if strings.Contains(out, "BEGIN PRIVATE") {
			t.Error("private key material in output")
		}
	}
}

func TestBambooIsValidYAMLWithBothJobs(t *testing.T) {
	b, err := BambooSpec(load(t, "../../examples/shop.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal([]byte(b), &doc); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"version", "plan", "stages", "Android", "iOS", "Deploy", "triggers", "branches"} {
		if _, ok := doc[k]; !ok {
			t.Errorf("missing %s", k)
		}
	}
	if !strings.HasPrefix(b, "---\n") {
		t.Error("Bamboo YAML specs start with ---")
	}
	if !strings.Contains(b, "${bamboo.buildNumber}") {
		t.Error("build number should use the Bamboo variable")
	}
}

func TestIOSWorkspaceFlagAndSigningCleanup(t *testing.T) {
	s := load(t, "../../examples/shop.yaml")
	s.IOS.Project = "Shop.xcworkspace"
	j := Jenkinsfile(s)
	if !strings.Contains(j, "-workspace Shop.xcworkspace") {
		t.Error("want -workspace for a workspace")
	}
	if !strings.Contains(j, "security delete-keychain") {
		t.Error("temporary keychain must be deleted on exit")
	}
}

func TestVersionChecksAvoidGrepQuietUnderPipefail(t *testing.T) {
	// grep -q exits on the first match, which makes the upstream command die of SIGPIPE and fail a pipefail pipeline.
	s := load(t, "../../examples/shop.yaml")
	for _, out := range []string{Jenkinsfile(s), mustBamboo(t, s)} {
		if strings.Contains(out, "grep -q") || strings.Contains(out, "version | head") || strings.Contains(out, "2>&1 | head") {
			t.Error("version checks must not pipe into grep -q or head: SIGPIPE fails a pipefail pipeline")
		}
		if !strings.Contains(out, "case \"$v\"") {
			t.Error("expected a case-based version check")
		}
	}
}

func mustBamboo(t *testing.T, s *Spec) string {
	t.Helper()
	b, err := BambooSpec(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
