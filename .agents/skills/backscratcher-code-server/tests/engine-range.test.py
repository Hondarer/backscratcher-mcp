#!/usr/bin/env python3
"""Checks resolve_extensions.py satisfies against engine-range-cases.json, the table that
engine-range.test.ps1 uses for download.ps1 Test-EngineRange.
Usage: python3 tests/engine-range.test.py
"""

import importlib.util
import json
import pathlib
import sys

sys.dont_write_bytecode = True
here = pathlib.Path(__file__).resolve().parent
spec = importlib.util.spec_from_file_location("resolve_extensions", here.parent / "scripts" / "lib" / "resolve_extensions.py")
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)

cases = json.loads((here / "engine-range-cases.json").read_text(encoding="utf-8"))["cases"]
if not cases:
    print("FAIL no cases")
    sys.exit(1)
fails = 0
for c in cases:
    got = module.satisfies(c["range"], c["version"])
    if got == c["want"]:
        print("ok   satisfies({!r}, {!r}) = {}".format(c["range"], c["version"], got))
    else:
        print("FAIL satisfies({!r}, {!r}) = {}, want {}".format(c["range"], c["version"], got, c["want"]))
        fails += 1
print(f"{len(cases)} cases, {fails} failed")
sys.exit(1 if fails else 0)
