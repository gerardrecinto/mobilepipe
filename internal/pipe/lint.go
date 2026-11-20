package pipe

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type Severity string

const (
	Error Severity = "error"
	Warn  Severity = "warn"
	Info  Severity = "info"
)

type Finding struct {
	Rule     string   `json:"rule"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
	Fix      string   `json:"fix"`
}

var secretRe = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key|storepass|keypass)\s*[=:]\s*\S+`)

// Lint returns release-safety findings for a parsed spec.
func Lint(s *Spec) []Finding {
	var out []Finding
	add := func(rule string, sev Severity, msg, fix string) { out = append(out, Finding{rule, sev, msg, fix}) }

	if s.TimeoutMin > 120 {
		add("MP001", Warn, fmt.Sprintf("timeout is %d minutes: a hung build holds an agent for hours", s.TimeoutMin), "Set timeoutMinutes to 120 or less.")
	}
	for _, t := range []struct{ n, v string }{{"jdk", s.Tools.JDK}, {"gradle", s.Tools.Gradle}, {"xcode", s.Tools.Xcode}} {
		if (t.n == "jdk" || t.n == "gradle") && s.Android == nil {
			continue
		}
		if t.n == "xcode" && s.IOS == nil {
			continue
		}
		if t.v == "" || strings.EqualFold(t.v, "latest") {
			add("MP002", Error, "tools."+t.n+" is not pinned", "Pin an exact version so a build today matches a build next month.")
		}
	}
	if a := s.Android; a != nil {
		hasRelease := false
		hasTest := false
		for _, t := range a.Tasks {
			l := strings.ToLower(t)
			if strings.Contains(l, "release") || strings.Contains(l, "bundle") {
				hasRelease = true
			}
			if strings.Contains(l, "test") {
				hasTest = true
			}
			if secretRe.MatchString(t) {
				add("MP003", Error, "android.tasks has an inline secret", "Pass secrets from the credential store, never on the command line.")
			}
		}
		if hasRelease && a.Keystore == "" {
			add("MP004", Error, "android release build has no keystoreCredential", "Set keystoreCredential to a credential id so the release is signed in CI, not on a laptop.")
		}
		if !hasTest {
			add("MP005", Warn, "android.tasks runs no tests", "Add testDebugUnitTest before assembling a release.")
		}
		if len(a.Artifacts) == 0 {
			add("MP006", Warn, "android has no artifacts to keep", "List the apk or aab paths so the build output is archived.")
		}
	}
	if i := s.IOS; i != nil {
		if i.Certificate == "" || i.Profile == "" {
			add("MP007", Error, "ios has no certificateCredential or profileCredential", "Install the signing certificate and provisioning profile from credentials into a temporary keychain.")
		}
		if !i.Tests {
			add("MP005", Warn, "ios.tests is off", "Run xcodebuild test before archiving.")
		}
		if len(i.Artifacts) == 0 {
			add("MP006", Warn, "ios has no artifacts to keep", "List the ipa or xcarchive path so the build output is archived.")
		}
		if i.Export == "" {
			add("MP008", Info, "ios.exportMethod is not set", "Set app-store, ad-hoc or development so the export is explicit.")
		}
	}
	if s.Artifactory == nil {
		add("MP009", Warn, "no artifactory block: build outputs live only on the CI server", "Add artifactory.url, repo and credential to publish with checksums.")
	} else if s.Artifactory.Credential == "" {
		add("MP009", Error, "artifactory.credential is empty", "Use a credential id, not an anonymous or inline login.")
	}
	if d := s.Deploy; d != nil {
		branchOK := false
		for _, b := range s.Triggers.Branches {
			if b == d.Branch {
				branchOK = true
			}
		}
		if d.Branch == "" {
			add("MP010", Error, "deploy.branch is empty", "Deploy only from a named branch such as main.")
		} else if !branchOK {
			add("MP010", Warn, "deploy.branch is not in triggers.branches, so it never runs", "Add the branch to triggers.branches.")
		}
		if s.Triggers.PR && d.Branch == "*" {
			add("MP010", Error, "pull requests would deploy", "Never deploy from a pull request build.")
		}
	}
	if s.Android != nil && s.Android.Agent == "" || s.IOS != nil && s.IOS.Agent == "" {
		add("MP011", Warn, "agent label missing", "Label the agent so iOS jobs land on macOS and Android on a box with the SDK.")
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i].Severity) > rank(out[j].Severity) })
	return out
}

func rank(s Severity) int {
	switch s {
	case Error:
		return 3
	case Warn:
		return 2
	}
	return 1
}
