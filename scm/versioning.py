"""Set the Android and iOS version from git, so a build number is never typed by hand.

versionName comes from the latest tag (v1.4.0 -> 1.4.0). versionCode and the iOS build number are
the commit count, which only goes up on a branch. Run before the build; it edits the files in place.
"""
import argparse
import re
import subprocess
import sys


def git(*args):
    return subprocess.run(["git", *args], capture_output=True, text=True, check=True).stdout.strip()


def current_version():
    tag = git("describe", "--tags", "--abbrev=0", "--match", "v[0-9]*")
    m = re.fullmatch(r"v(\d+\.\d+\.\d+)", tag)
    if not m:
        raise ValueError(f"tag {tag!r} is not vMAJOR.MINOR.PATCH")
    return m.group(1), int(git("rev-list", "--count", "HEAD"))


def set_android(path, name, code):
    text = open(path).read()
    text, n1 = re.subn(r"(versionName\s*=?\s*)[\"'][^\"']*[\"']", rf'\g<1>"{name}"', text)
    text, n2 = re.subn(r"(versionCode\s*=?\s*)\d+", rf"\g<1>{code}", text)
    if n1 != 1 or n2 != 1:
        raise ValueError(f"{path}: expected one versionName and one versionCode, found {n1} and {n2}")
    open(path, "w").write(text)


def set_ios(path, name, code):
    text = open(path).read()
    text, n1 = re.subn(r"(MARKETING_VERSION = )[^;]+;", rf"\g<1>{name};", text)
    text, n2 = re.subn(r"(CURRENT_PROJECT_VERSION = )[^;]+;", rf"\g<1>{code};", text)
    if n1 < 1 or n2 < 1:
        raise ValueError(f"{path}: MARKETING_VERSION or CURRENT_PROJECT_VERSION not found")
    open(path, "w").write(text)


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--android", help="path to app/build.gradle")
    ap.add_argument("--ios", help="path to project.pbxproj")
    a = ap.parse_args(argv)
    try:
        name, code = current_version()
        if a.android:
            set_android(a.android, name, code)
        if a.ios:
            set_ios(a.ios, name, code)
    except (ValueError, subprocess.CalledProcessError) as e:
        print(f"versioning: {e}", file=sys.stderr)
        return 1
    print(f"version {name} build {code}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
