# mobilepipe

One mobile CI spec for Android and iOS. It renders a Jenkinsfile and a Bamboo YAML spec, lints the pipeline for release mistakes, and publishes builds to Artifactory with checksums.

Site and in-browser demo: https://gerardrecinto.github.io/mobilepipe/

## Try it

Needs Go 1.23 or later.

```bash
git clone https://github.com/gerardrecinto/mobilepipe.git && cd mobilepipe
go run ./cmd/mobilepipe lint examples/broken.yaml     # 4 errors, 7 warnings, exit 1
go run ./cmd/mobilepipe lint examples/shop.yaml       # clean, exit 0
go run ./cmd/mobilepipe jenkins examples/shop.yaml    # the Jenkinsfile
go run ./cmd/mobilepipe bamboo examples/shop.yaml     # the Bamboo YAML spec
go run ./cmd/mobilepipe script android examples/shop.yaml   # the shell steps, to run a stage by hand
```

`lint` exits 1 on an error finding. Specs reject unknown fields, so a typo is an error, not a silent no-op.

## What is in it

```
cmd/, internal/pipe   spec, lint rules, Jenkinsfile and Bamboo renderers (Go), plus the WebAssembly build
examples/             shop.yaml (clean), broken.yaml, e2e.yaml
sample/android        Android app: Gradle 8.10.2, JUnit tests, release APK
sample/ios            iOS app (XcodeGen project.yml, SwiftUI, XCTests, SwiftPM package for swift test)
scripts/              artifactory_publish.py, validate_bamboo.py, e2e.sh, a Jenkins image for validation
scm/                  versioning.py (version from git tags), bitbucket_webhook.py
tests/                pytest, including a fake Artifactory that rejects bad checksums
docs/                 the GitHub Pages site
```

## Checked

```bash
bash scripts/e2e.sh     # Go and Python tests, lint, Bamboo schema, a real Jenkins controller, Android and iOS builds
```

Needs Docker. Android needs the Android SDK (`ANDROID_HOME`); iOS needs macOS, Xcode and `xcodegen`. A step that cannot run on your machine prints `SKIP`. Set `ARTIFACTORY_URL` to also publish to an Artifactory (default login admin and password, or set `ART_USER` and `ART_PASS`) and verify checksums.

## Limits

- The Bamboo spec is checked against Atlassian's published schema, which checks shape only. It was not imported into a Bamboo server, which needs a license.
- The Jenkinsfile is validated by a real Jenkins controller. It was not run on a build agent.
- iOS unit tests run with `swift test`. The iOS Simulator test run hung on the machine used, so it is not claimed. The iOS archive is unsigned; the signing steps (temporary keychain, profile install, export) are generated but not run.
- The Artifactory upload script is tested against a fake server that rejects bad checksums. It was not run against a real Artifactory: the OSS image did not start on the machine used. Set `ARTIFACTORY_URL` to try it on yours.
- Fastlane deploy lanes are named in the spec, not run.

MIT license.
