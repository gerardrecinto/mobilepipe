"""Validate a Bamboo YAML spec against Atlassian's published JSON schema (SchemaStore).

The published schema checks shape and types only (it accepts a missing plan key or an unknown
interpreter), so this is a floor, not a Bamboo server import. Two broken copies (tasks as a string,
stages as a string) must be rejected, which proves the check is not a no-op.
"""
import copy
import json
import sys
import urllib.request

import jsonschema
import yaml

SCHEMA_URL = "https://www.schemastore.org/bamboo-spec.json"


def main(path):
    schema = json.load(urllib.request.urlopen(SCHEMA_URL, timeout=30))
    doc = yaml.safe_load(open(path))
    v = jsonschema.Draft7Validator(schema)
    errs = sorted(v.iter_errors(doc), key=lambda e: list(e.path))
    for e in errs:
        print(f"FAIL {list(e.path)}: {e.message[:140]}")
    if errs:
        return 1
    bad_tasks = copy.deepcopy(doc)
    bad_tasks["Android"]["tasks"] = "not a list"
    bad_stages = copy.deepcopy(doc)
    bad_stages["stages"] = "not a list"
    for name, bad in (("tasks as a string", bad_tasks), ("stages as a string", bad_stages)):
        if not list(v.iter_errors(bad)):
            print(f"FAIL schema accepted a spec with {name}")
            return 1
    print(f"ok: {path} matches the Bamboo spec schema; two deliberately broken copies are rejected")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
