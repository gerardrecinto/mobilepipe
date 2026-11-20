"""Upload build outputs to JFrog Artifactory with checksums, then verify the stored copy.

Each file is PUT with X-Checksum-Sha1 and X-Checksum-Sha256 headers, so Artifactory rejects a
corrupt upload. After the upload the stored checksum is read back and compared. Exit 1 on any mismatch.
"""
import argparse
import base64
import glob
import hashlib
import json
import os
import sys
import urllib.error
import urllib.request


def digests(path):
    sha1, sha256 = hashlib.sha1(), hashlib.sha256()
    with open(path, "rb") as f:
        for chunk in iter(lambda: f.read(1 << 20), b""):
            sha1.update(chunk)
            sha256.update(chunk)
    return sha1.hexdigest(), sha256.hexdigest()


def request(method, url, auth, data=None, headers=None):
    req = urllib.request.Request(url, data=data, method=method, headers=headers or {})
    req.add_header("Authorization", "Basic " + base64.b64encode(auth.encode()).decode())
    return urllib.request.urlopen(req, timeout=60)


def publish(base, repo, prefix, user, password, patterns):
    files = []
    for p in patterns:
        files += [f for f in glob.glob(p, recursive=True) if os.path.isfile(f)]
    if not files:
        print("artifactory_publish: no files match " + " ".join(patterns), file=sys.stderr)
        return 1
    auth = f"{user}:{password}"
    for f in sorted(set(files)):
        sha1, sha256 = digests(f)
        url = f"{base.rstrip('/')}/{repo}/{prefix.strip('/')}/{os.path.basename(f)}"
        with open(f, "rb") as fh:
            body = fh.read()
        try:
            request("PUT", url, auth, body, {"X-Checksum-Sha1": sha1, "X-Checksum-Sha256": sha256,
                                             "Content-Type": "application/octet-stream"})
            info = json.load(request("GET", f"{base.rstrip('/')}/api/storage/{repo}/{prefix.strip('/')}/{os.path.basename(f)}", auth))
        except urllib.error.HTTPError as e:
            print(f"artifactory_publish: {url}: HTTP {e.code}", file=sys.stderr)
            return 1
        stored = info.get("checksums", {})
        if stored.get("sha1") != sha1 or stored.get("sha256") != sha256:
            print(f"artifactory_publish: checksum mismatch for {f}", file=sys.stderr)
            return 1
        print(f"published {f} -> {url} sha256={sha256[:12]}")
    return 0


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--url", required=True)
    ap.add_argument("--repo", required=True)
    ap.add_argument("--prefix", required=True, help="path inside the repo, for example app/42")
    ap.add_argument("--user", required=True)
    ap.add_argument("--password-env", required=True, help="name of the environment variable that holds the password")
    ap.add_argument("files", nargs="+", help="paths or globs")
    a = ap.parse_args(argv)
    password = os.environ.get(a.password_env)
    if not password:
        print(f"artifactory_publish: environment variable {a.password_env} is empty", file=sys.stderr)
        return 2
    return publish(a.url, a.repo, a.prefix, a.user, password, a.files)


if __name__ == "__main__":
    sys.exit(main())
