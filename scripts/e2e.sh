#!/usr/bin/env bash
# Tests, render, validate against a real Jenkins controller and the Bamboo schema, build the sample
# Android and iOS apps by running the generated stage scripts, and publish to Artifactory.
# Set ARTIFACTORY_URL (for example http://localhost:8082/artifactory) to also publish and verify.
set -euo pipefail
cd "$(dirname "$0")/.."
pass() { echo "PASS  $*"; }
fail() { echo "FAIL  $*"; exit 1; }
trap 'command -v docker >/dev/null && docker rm -f mp-jenkins >/dev/null 2>&1 || true' EXIT
mkdir -p bin build

go build -o bin/mobilepipe ./cmd/mobilepipe
go vet ./... && go test ./... >/dev/null && pass "go: vet and tests"
[ -d .venv ] || python3 -m venv .venv
.venv/bin/pip install -q -r requirements.txt
.venv/bin/python -m pytest -q tests >/dev/null && pass "python: versioning, webhook and Artifactory upload tests"

bin/mobilepipe lint examples/shop.yaml >/dev/null && pass "lint: examples/shop.yaml is clean"
if bin/mobilepipe lint examples/broken.yaml >/dev/null; then fail "lint should reject examples/broken.yaml"; fi
pass "lint: examples/broken.yaml is rejected"

bin/mobilepipe jenkins examples/shop.yaml > build/Jenkinsfile
bin/mobilepipe bamboo examples/shop.yaml > build/bamboo.yaml
.venv/bin/python scripts/validate_bamboo.py build/bamboo.yaml >/dev/null && pass "bamboo: spec matches Atlassian's published schema"

if command -v docker >/dev/null && docker info >/dev/null 2>&1; then
  docker build -q -t mobilepipe/jenkins:dev scripts/jenkins >/dev/null
  docker rm -f mp-jenkins >/dev/null 2>&1 || true
  docker run -d --name mp-jenkins -p 18080:8080 mobilepipe/jenkins:dev >/dev/null
  for _ in $(seq 1 60); do curl -s -o /dev/null -w '%{http_code}' http://localhost:18080/login | grep -q 200 && break; sleep 3; done
  J=http://localhost:18080; CJ=build/jcj; rm -f "$CJ"
  CRUMB=$(curl -s -c "$CJ" -b "$CJ" $J/crumbIssuer/api/json | python3 -c "import sys,json;d=json.load(sys.stdin);print(d['crumbRequestField']+':'+d['crumb'])")
  validate() { curl -s -c "$CJ" -b "$CJ" -H "$CRUMB" -F "jenkinsfile=<$1" $J/pipeline-model-converter/validate; }
  validate build/Jenkinsfile | grep -q "successfully validated" && pass "jenkins: a real controller validated the generated Jenkinsfile"
  printf "pipeline { agent none  stages { stage('x') { steps { sh 'echo' } } } }\n" > build/bad.Jenkinsfile
  validate build/bad.Jenkinsfile | grep -q "Errors encountered" && pass "jenkins: the same controller rejects a broken Jenkinsfile"
else
  echo "SKIP  jenkins: Docker is not available here"
fi

JDK=$(java -version 2>&1 | head -1 | sed 's/.*"\([0-9]*\)[."].*/\1/')
XC=$(xcodebuild -version 2>/dev/null | head -1 | sed 's/Xcode //' || true)
sed "s/__JDK__/$JDK/; s/__XCODE__/${XC:-0}/" examples/e2e.yaml > build/e2e.yaml
[ -n "${ARTIFACTORY_URL:-}" ] || sed -i.bak '/^artifactory:/d' build/e2e.yaml
[ -z "${ARTIFACTORY_URL:-}" ] || sed -i.bak "s#http://localhost:8082/artifactory#$ARTIFACTORY_URL#" build/e2e.yaml
export ART_USER="${ART_USER:-admin}" ART_PASS="${ART_PASS:-password}" BUILD_ID="${BUILD_ID:-$(date +%s)}"

stage() { # stage NAME SAMPLE_DIR
  local w; w=$(mktemp -d); cp -R "$2/." "$w/"; cp -R scripts "$w/scripts"
  bin/mobilepipe script "$1" build/e2e.yaml > "$w/stage.sh"
  (cd "$w" && bash stage.sh >&2) && pass "$1: generated stage script ran against the sample app" >&2 || { echo "FAIL  $1 stage" >&2; exit 1; }
  echo "$w"
}
if [ -n "${ANDROID_HOME:-}" ] || [ -d /usr/local/share/android-commandlinetools ]; then
  export ANDROID_HOME="${ANDROID_HOME:-/usr/local/share/android-commandlinetools}"
  echo "sdk.dir=$ANDROID_HOME" > sample/android/local.properties
  W=$(stage android sample/android)
  ls "$W"/app/build/outputs/apk/release/*.apk >/dev/null && pass "android: release apk produced"
else
  echo "SKIP  android: no Android SDK found (set ANDROID_HOME)"
fi
if [ "$(uname -s)" = Darwin ] && command -v xcodegen >/dev/null; then
  (cd sample/ios && xcodegen generate >/dev/null)
  (cd sample/ios && swift test 2>&1 | grep -q "Executed 2 tests, with 0 failures") && pass "ios: swift test, 2 XCTests passed"
  W=$(stage ios sample/ios)
  ls "$W"/build/*.zip >/dev/null && pass "ios: unsigned archive built with xcodebuild"
else
  echo "SKIP  ios: needs macOS with Xcode and xcodegen"
fi
echo "ALL PASS"
