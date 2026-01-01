#!/usr/bin/env python3
"""Checks every file listed in manifest.json (size and sha256): python3 scripts/verify_repo.py"""
import hashlib
import json
import os
import sys

root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
manifest = json.load(open(os.path.join(root, "manifest.json")))
bad = 0
for rel, m in manifest.items():
    p = os.path.join(root, *rel.split("/"))
    if not os.path.isfile(p):
        print("MISSING", rel); bad += 1; continue
    d = open(p, "rb").read()
    if len(d) != m["bytes"] or hashlib.sha256(d).hexdigest() != m["sha256"]:
        print("CHANGED", rel); bad += 1
print(f"{len(manifest)} files checked, {bad} problem(s)")
sys.exit(1 if bad else 0)
