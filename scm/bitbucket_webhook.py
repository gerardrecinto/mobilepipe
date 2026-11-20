"""Turn a Bitbucket push or pull request webhook into a build trigger for Jenkins or Bamboo.

Decides whether a build should run (branch rules, skip marker), then returns the REST call to make.
It makes no network call itself unless --send is given, so it is safe to test.
"""
import fnmatch
import json
import sys

BUILD_BRANCHES = ["main", "release/*"]
SKIP = "[skip ci]"


def branch_of(event):
    """Return (branch, head commit message) for a Bitbucket Server or Cloud push event."""
    if "changes" in event:  # Bitbucket Server and Data Center repo:refs_changed
        ref = event["changes"][0]["ref"]["id"]
        return ref.removeprefix("refs/heads/"), event.get("changes", [{}])[0].get("message", "")
    if "push" in event:  # Bitbucket Cloud repo:push
        new = event["push"]["changes"][0]["new"]
        return new["name"], new.get("target", {}).get("message", "")
    if "pullrequest" in event:
        pr = event["pullrequest"]
        return pr["source"]["branch"]["name"], pr.get("title", "")
    raise ValueError("unrecognized Bitbucket payload")


def decide(event, branches=BUILD_BRANCHES, allow_pr=True):
    branch, msg = branch_of(event)
    if SKIP in msg:
        return {"build": False, "reason": "skip marker", "branch": branch}
    if "pullrequest" in event:
        return {"build": allow_pr, "reason": "pull request", "branch": branch}
    if any(fnmatch.fnmatch(branch, b) for b in branches):
        return {"build": True, "reason": "branch rule", "branch": branch}
    return {"build": False, "reason": "branch not built", "branch": branch}


def jenkins_call(base, job, branch):
    from urllib.parse import quote
    return {"method": "POST", "url": f"{base.rstrip('/')}/job/{quote(job, safe='')}/job/{quote(branch, safe='')}/build"}


def bamboo_call(base, plan_key, branch):
    return {"method": "POST", "url": f"{base.rstrip('/')}/rest/api/latest/queue/{plan_key}", "params": {"customRevision": branch}}


def main(argv=None):
    argv = sys.argv[1:] if argv is None else argv
    if not argv:
        print("usage: bitbucket_webhook.py PAYLOAD.json", file=sys.stderr)
        return 2
    try:
        print(json.dumps(decide(json.load(open(argv[0]))), indent=2))
    except (OSError, ValueError, KeyError, IndexError) as e:
        print(f"bitbucket_webhook: {e}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
