package pipe

import "fmt"

// StageScript returns the shell steps Jenkins runs for one stage, so a stage can be run by hand.
// Secrets come from the same environment variable names the Jenkinsfile binds.
func StageScript(s *Spec, stage string) (string, error) {
	switch stage {
	case "android":
		if s.Android == nil {
			return "", fmt.Errorf("spec has no android section")
		}
		return androidBuild(s) + androidGradle(s, jenkinsNames) + publish(s, jenkinsNames, s.Android.Artifacts), nil
	case "ios":
		if s.IOS == nil {
			return "", fmt.Errorf("spec has no ios section")
		}
		return iosBuild(s, jenkinsNames) + publish(s, jenkinsNames, s.IOS.Artifacts), nil
	}
	return "", fmt.Errorf("stage must be android or ios, got %q", stage)
}
