package pipe

import (
	"fmt"
	"strings"
)

// names are the variable names a CI server uses for secrets, so one script body serves Jenkins and Bamboo.
type names struct {
	keystoreFile, keystorePass           string
	certP12, certPass, profile, keychain string
	artUser, artPass                     string
}

var jenkinsNames = names{"KEYSTORE_FILE", "KEYSTORE_PASSWORD", "CERT_P12", "CERT_PASSWORD", "PROFILE_FILE", "KEYCHAIN_PASSWORD", "ART_USER", "ART_PASS"}
var bambooNames = names{"KEYSTORE_FILE", "bamboo_KEYSTORE_PASSWORD", "CERT_P12", "bamboo_CERT_PASSWORD", "PROFILE_FILE", "bamboo_KEYCHAIN_PASSWORD", "bamboo_ARTIFACTORY_USER", "bamboo_ARTIFACTORY_PASSWORD"}

func androidBuild(s *Spec) string {

	var b strings.Builder
	b.WriteString("set -euo pipefail\n")
	if s.Tools.JDK != "" {
		fmt.Fprintf(&b, "v=$(java -version 2>&1); case \"$v\" in *'\"%s'*) ;; *) echo 'JDK %s required'; exit 1 ;; esac\n", s.Tools.JDK, s.Tools.JDK)
	}
	if s.Tools.Gradle != "" {
		fmt.Fprintf(&b, "v=$(./gradlew --version); case \"$v\" in *'Gradle %s'*) ;; *) echo 'Gradle %s required'; exit 1 ;; esac\n", s.Tools.Gradle, s.Tools.Gradle)
	}
	return b.String()
}

func androidGradle(s *Spec, n names) string {
	a := s.Android
	sign := ""
	if a.Keystore != "" {
		sign = fmt.Sprintf(` -Pandroid.injected.signing.store.file="$%s" -Pandroid.injected.signing.store.password="$%s"`, n.keystoreFile, n.keystorePass)
	}
	return fmt.Sprintf("./gradlew --no-daemon --console=plain %s%s\n", strings.Join(a.Tasks, " "), sign)
}

func iosSign(s *Spec, n names) string {
	return fmt.Sprintf(`KC="$PWD/ci.keychain-db"
security create-keychain -p "$%[1]s" "$KC"
trap 'security delete-keychain "$KC" || true; rm -f "$HOME/Library/MobileDevice/Provisioning Profiles/ci.mobileprovision"' EXIT
security set-keychain-settings -lut 3600 "$KC"
security unlock-keychain -p "$%[1]s" "$KC"
security import "$%[2]s" -k "$KC" -P "$%[3]s" -T /usr/bin/codesign
security set-key-partition-list -S apple-tool:,apple: -s -k "$%[1]s" "$KC" >/dev/null
security list-keychains -d user -s "$KC" $(security list-keychains -d user | tr -d '"')
mkdir -p "$HOME/Library/MobileDevice/Provisioning Profiles"
cp "$%[4]s" "$HOME/Library/MobileDevice/Provisioning Profiles/ci.mobileprovision"
`, n.keychain, n.certP12, n.certPass, n.profile)
}

func iosBuild(s *Spec, n names) string {
	i := s.IOS
	var b strings.Builder
	b.WriteString("set -euo pipefail\n")
	if s.Tools.Xcode != "" {
		fmt.Fprintf(&b, "v=$(xcodebuild -version); case \"$v\" in *'Xcode %s'*) ;; *) echo 'Xcode %s required'; exit 1 ;; esac\n", s.Tools.Xcode, s.Tools.Xcode)
	}
	proj := "-project " + i.Project
	if strings.HasSuffix(i.Project, ".xcworkspace") {
		proj = "-workspace " + i.Project
	}
	if i.Tests {
		fmt.Fprintf(&b, "xcodebuild test %s -scheme %s -destination '%s' -resultBundlePath build/tests.xcresult\n", proj, i.Scheme, i.TestDest)
	}
	signed := i.Certificate != "" && i.Profile != ""
	if signed {
		b.WriteString(iosSign(s, n))
	}
	extra := ""
	if !signed {
		extra = " CODE_SIGNING_ALLOWED=NO"
	}
	fmt.Fprintf(&b, "xcodebuild archive %s -scheme %s -configuration %s -destination '%s' -archivePath build/%s.xcarchive%s\n", proj, i.Scheme, i.Config, i.Destination, i.Scheme, extra)
	if signed {
		fmt.Fprintf(&b, "printf '<?xml version=\"1.0\" encoding=\"UTF-8\"?>\\n<plist version=\"1.0\"><dict><key>method</key><string>%s</string></dict></plist>\\n' > build/ExportOptions.plist\n", i.Export)
		fmt.Fprintf(&b, "xcodebuild -exportArchive -archivePath build/%s.xcarchive -exportPath build -exportOptionsPlist build/ExportOptions.plist\n", i.Scheme)
	} else {
		fmt.Fprintf(&b, "ditto -c -k --keepParent build/%[1]s.xcarchive/Products/Applications/%[1]s.app build/%[1]s-unsigned.app.zip\n", i.Scheme)
	}
	return b.String()
}

func publish(s *Spec, n names, paths []string) string {
	if s.Artifactory == nil || len(paths) == 0 {
		return ""
	}
	a := s.Artifactory
	return fmt.Sprintf("python3 scripts/artifactory_publish.py --url '%s' --repo '%s' --prefix '%s/'\"$BUILD_ID\" --user \"$%s\" --password-env %s %s\n",
		a.URL, a.Repo, s.Name, n.artUser, n.artPass, quoteAll(paths))
}

func quoteAll(ss []string) string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = "'" + s + "'"
	}
	return strings.Join(out, " ")
}
