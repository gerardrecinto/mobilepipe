import hashlib
import http.server
import json
import os
import subprocess
import sys
import threading

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "scripts"))
sys.path.insert(0, os.path.join(os.path.dirname(__file__), "..", "scm"))
import artifactory_publish as ap  # noqa: E402
import bitbucket_webhook as wh  # noqa: E402
import versioning as ver  # noqa: E402


class Fake(http.server.BaseHTTPRequestHandler):
    """A tiny Artifactory stand-in: rejects a bad checksum on PUT, serves stored checksums on GET."""
    store = {}
    corrupt = False

    def log_message(self, *a):
        pass

    def do_PUT(self):
        body = self.rfile.read(int(self.headers["Content-Length"]))
        if self.headers.get("X-Checksum-Sha1") != hashlib.sha1(body).hexdigest():
            self.send_response(400)
            self.end_headers()
            return
        Fake.store[self.path] = body + b"x" if Fake.corrupt else body
        self.send_response(201)
        self.end_headers()

    def do_GET(self):
        path = self.path.replace("/api/storage", "", 1)
        if path not in Fake.store:
            self.send_response(404)
            self.end_headers()
            return
        b = Fake.store[path]
        out = json.dumps({"checksums": {"sha1": hashlib.sha1(b).hexdigest(), "sha256": hashlib.sha256(b).hexdigest()}}).encode()
        self.send_response(200)
        self.end_headers()
        self.wfile.write(out)


@pytest.fixture
def server():
    Fake.store, Fake.corrupt = {}, False
    s = http.server.HTTPServer(("127.0.0.1", 0), Fake)
    threading.Thread(target=s.serve_forever, daemon=True).start()
    yield f"http://127.0.0.1:{s.server_port}"
    s.shutdown()


def args(server, *files, prefix="shop/7"):
    return ["--url", server, "--repo", "builds", "--prefix", prefix, "--user", "ci", "--password-env", "ART_PASS", *files]


def test_publish_uploads_and_verifies(server, tmp_path, monkeypatch):
    (tmp_path / "a.apk").write_bytes(b"apk bytes")
    monkeypatch.setenv("ART_PASS", "pw")
    assert ap.main(args(server, str(tmp_path / "*.apk"))) == 0
    assert Fake.store["/builds/shop/7/a.apk"] == b"apk bytes"


def test_publish_fails_when_stored_copy_differs(server, tmp_path, monkeypatch):
    (tmp_path / "a.apk").write_bytes(b"apk bytes")
    monkeypatch.setenv("ART_PASS", "pw")
    Fake.corrupt = True
    assert ap.main(args(server, str(tmp_path / "a.apk"))) == 1


def test_publish_errors(server, tmp_path, monkeypatch):
    monkeypatch.setenv("ART_PASS", "pw")
    assert ap.main(args(server, str(tmp_path / "none*"))) == 1
    monkeypatch.delenv("ART_PASS")
    assert ap.main(args(server, "x")) == 2


def make_repo(path, tag="v1.4.0", commits=3):
    def g(*a):
        subprocess.run(["git", "-c", "user.name=t", "-c", "user.email=t@t", *a], cwd=path, check=True, capture_output=True)
    g("init", "-q")
    for i in range(commits):
        (path / "f").write_text(str(i))
        g("add", "f")
        g("commit", "-q", "-m", f"c{i}")
    g("tag", tag)


def test_version_from_tag_and_commit_count(tmp_path, monkeypatch):
    make_repo(tmp_path)
    monkeypatch.chdir(tmp_path)
    assert ver.current_version() == ("1.4.0", 3)


def test_android_and_ios_files_are_rewritten(tmp_path, monkeypatch):
    make_repo(tmp_path)
    monkeypatch.chdir(tmp_path)
    g = tmp_path / "build.gradle"
    g.write_text('android { defaultConfig { versionCode 1\n versionName "0.0.1" } }')
    p = tmp_path / "project.pbxproj"
    p.write_text("MARKETING_VERSION = 0.0.1;\nCURRENT_PROJECT_VERSION = 1;\nMARKETING_VERSION = 0.0.1;\nCURRENT_PROJECT_VERSION = 1;\n")
    assert ver.main(["--android", str(g), "--ios", str(p)]) == 0
    assert "versionCode 3" in g.read_text() and 'versionName "1.4.0"' in g.read_text()
    assert p.read_text().count("MARKETING_VERSION = 1.4.0;") == 2
    assert p.read_text().count("CURRENT_PROJECT_VERSION = 3;") == 2


def test_tag_that_is_not_semver_fails(tmp_path, monkeypatch):
    make_repo(tmp_path, tag="v1.4")
    monkeypatch.chdir(tmp_path)
    assert ver.main([]) == 1


def test_missing_version_lines_fail(tmp_path, monkeypatch):
    make_repo(tmp_path)
    monkeypatch.chdir(tmp_path)
    (tmp_path / "b.gradle").write_text("nothing here")
    assert ver.main(["--android", str(tmp_path / "b.gradle")]) == 1


SERVER_PUSH = {"changes": [{"ref": {"id": "refs/heads/release/2.1"}, "message": "fix crash"}]}
CLOUD_PUSH = {"push": {"changes": [{"new": {"name": "main", "target": {"message": "add tests"}}}]}}
PR = {"pullrequest": {"source": {"branch": {"name": "feature/x"}}, "title": "Add x"}}


def test_webhook_decisions():
    assert wh.decide(SERVER_PUSH)["build"] is True
    assert wh.decide(CLOUD_PUSH)["build"] is True
    assert wh.decide(PR)["build"] is True
    assert wh.decide(PR, allow_pr=False)["build"] is False
    feature = {"changes": [{"ref": {"id": "refs/heads/feature/x"}, "message": "wip"}]}
    assert wh.decide(feature)["build"] is False
    skip = {"changes": [{"ref": {"id": "refs/heads/main"}, "message": "docs [skip ci]"}]}
    assert wh.decide(skip) == {"build": False, "reason": "skip marker", "branch": "main"}


def test_webhook_rejects_unknown_payload_and_builds_urls():
    with pytest.raises(ValueError):
        wh.branch_of({"nope": 1})
    assert wh.jenkins_call("https://j/", "shop mobile", "release/2.1")["url"] == "https://j/job/shop%20mobile/job/release%2F2.1/build"
    assert wh.bamboo_call("https://b", "SHOP-MOB", "main")["url"] == "https://b/rest/api/latest/queue/SHOP-MOB"


def test_webhook_cli_exit_codes(tmp_path, capsys):
    f = tmp_path / "p.json"
    f.write_text(json.dumps(SERVER_PUSH))
    assert wh.main([str(f)]) == 0
    assert '"build": true' in capsys.readouterr().out
    assert wh.main([str(tmp_path / "missing.json")]) == 1
    assert wh.main([]) == 2
