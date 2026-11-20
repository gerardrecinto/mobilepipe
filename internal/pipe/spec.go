// Package pipe reads one mobile pipeline spec and renders it for Jenkins and Bamboo.
package pipe

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

type Spec struct {
	Name        string       `yaml:"name"`
	Key         string       `yaml:"key"`        // Bamboo plan key, upper case letters and digits
	ProjectKey  string       `yaml:"projectKey"` // Bamboo project key
	Triggers    Triggers     `yaml:"triggers"`
	TimeoutMin  int          `yaml:"timeoutMinutes"`
	Tools       Tools        `yaml:"tools"`
	Artifactory *Artifactory `yaml:"artifactory"`
	Android     *Android     `yaml:"android"`
	IOS         *IOS         `yaml:"ios"`
	Deploy      *Deploy      `yaml:"deploy"`
}

type Triggers struct {
	Branches []string `yaml:"branches"`
	PR       bool     `yaml:"pullRequests"`
}

type Tools struct {
	JDK    string `yaml:"jdk"`
	Gradle string `yaml:"gradle"`
	Xcode  string `yaml:"xcode"`
}

type Artifactory struct {
	URL        string `yaml:"url"`
	Repo       string `yaml:"repo"`
	Credential string `yaml:"credential"`
}

type Android struct {
	Agent     string   `yaml:"agent"`
	Module    string   `yaml:"module"`
	Tasks     []string `yaml:"tasks"`
	Keystore  string   `yaml:"keystoreCredential"`
	Artifacts []string `yaml:"artifacts"`
}

type IOS struct {
	Agent       string   `yaml:"agent"`
	Project     string   `yaml:"project"`
	Scheme      string   `yaml:"scheme"`
	Config      string   `yaml:"configuration"`
	Destination string   `yaml:"destination"`
	TestDest    string   `yaml:"testDestination"`
	Tests       bool     `yaml:"tests"`
	Certificate string   `yaml:"certificateCredential"`
	Profile     string   `yaml:"profileCredential"`
	Export      string   `yaml:"exportMethod"`
	Artifacts   []string `yaml:"artifacts"`
}

type Deploy struct {
	Branch  string `yaml:"branch"`
	Android string `yaml:"android"` // firebase or play
	IOS     string `yaml:"ios"`     // testflight
}

var (
	keyRe  = regexp.MustCompile(`^[A-Z][A-Z0-9]{1,9}$`)
	nameRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9 _.-]{0,60}$`)
)

// Parse reads a spec. Unknown fields are an error so a typo does not silently drop a setting.
func Parse(data []byte) (*Spec, error) {
	var s Spec
	dec := yaml.NewDecoder(strings.NewReader(string(data)))
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("spec: %w", err)
	}
	if err := s.check(); err != nil {
		return nil, err
	}
	s.defaults()
	return &s, nil
}

func (s *Spec) check() error {
	var errs []string
	if !nameRe.MatchString(s.Name) {
		errs = append(errs, "name is required (letters, digits, space, dot, dash, underscore)")
	}
	if !keyRe.MatchString(s.Key) {
		errs = append(errs, "key must be 2 to 10 upper case letters or digits, starting with a letter")
	}
	if !keyRe.MatchString(s.ProjectKey) {
		errs = append(errs, "projectKey must be 2 to 10 upper case letters or digits, starting with a letter")
	}
	if s.Android == nil && s.IOS == nil {
		errs = append(errs, "define android, ios or both")
	}
	if s.Android != nil && len(s.Android.Tasks) == 0 {
		errs = append(errs, "android.tasks is empty")
	}
	if s.IOS != nil && (s.IOS.Project == "" || s.IOS.Scheme == "") {
		errs = append(errs, "ios.project and ios.scheme are required")
	}
	if len(errs) > 0 {
		return errors.New("spec: " + strings.Join(errs, "; "))
	}
	return nil
}

func (s *Spec) defaults() {
	if s.TimeoutMin == 0 {
		s.TimeoutMin = 60
	}
	if len(s.Triggers.Branches) == 0 {
		s.Triggers.Branches = []string{"main"}
	}
	if a := s.Android; a != nil {
		if a.Agent == "" {
			a.Agent = "android"
		}
		if a.Module == "" {
			a.Module = "app"
		}
	}
	if i := s.IOS; i != nil {
		if i.Agent == "" {
			i.Agent = "macos"
		}
		if i.Config == "" {
			i.Config = "Release"
		}
		if i.Destination == "" {
			i.Destination = "generic/platform=iOS"
		}
		if i.TestDest == "" {
			i.TestDest = "platform=iOS Simulator,name=iPhone 16"
		}
		if i.Export == "" {
			i.Export = "development"
		}
	}
}
