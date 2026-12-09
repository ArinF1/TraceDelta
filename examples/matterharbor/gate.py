"""Enforce the two released Action results after artifact upload."""

import json
from pathlib import Path
import sys


def gate(directory, control_code, slowed_code):
    for label, code in (("control", control_code), ("slowed", slowed_code)):
        if code not in ("0", "1"):
            raise ValueError(f"{label}: capture or comparison did not complete (code {code!r})")
        report = json.loads((directory / label / "tracedelta-reports/tracedelta-report.json").read_bytes())
        expected = 0 if label == "control" else 1
        if int(code) != expected or report["result"]["exitCode"] != expected:
            raise ValueError(f"{label}: expected comparison code {expected}, got {code} (check reports)")
        findings = [(f["kind"], f["field"], f["span"]["serviceName"], f["span"]["name"])
                    for f in report["findings"]]
        target = ("CHANGED", "duration", "MatterHarbor.Api", "GET /api/cases/")
        if findings != ([] if label == "control" else [target]):
            raise ValueError(f"{label}: unexpected findings (check reports)")
    print("Control passed. Regression detected on GET /api/cases/.")
    return 1


if __name__ == "__main__":
    try:
        sys.exit(gate(Path(sys.argv[1]), *sys.argv[2:]))
    except (OSError, ValueError, KeyError, TypeError) as error:
        print(f"Demo verification failed: {error}", file=sys.stderr)
        sys.exit(2)
