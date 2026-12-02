#!/usr/bin/env python3
"""Compare a complete golangci-lint JSON report with the reviewed SDK inventory."""

import argparse
from collections import Counter
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("report", type=Path)
    parser.add_argument("--inventory", action="store_true", help="print the inventory for review")
    args = parser.parse_args()
    baseline = Path(__file__).with_name("lint-baseline.tsv")
    report = json.loads(args.report.read_text())
    if report["Report"].get("Error"):
        raise SystemExit(report["Report"]["Error"])

    current = Counter()
    locations = {}
    for issue in report["Issues"] or []:
        pos = issue["Pos"]
        location = f"{pos['Filename']}:{pos['Line']}:{pos['Column']}"
        if issue["FromLinter"] == "typecheck":
            raise SystemExit(f"{location}: {issue['Text']}")
        # Match source text across line moves. Keep multiplicity for repeated findings.
        fields = (pos["Filename"], issue["FromLinter"], issue["Text"].strip(),
                  "\n".join(line.strip() for line in issue["SourceLines"]))
        key = "\t".join(json.dumps(field, ensure_ascii=False) for field in fields)
        current[key] += 1
        locations.setdefault(key, []).append(location)

    if args.inventory:
        for key in sorted(current.elements()):
            print(key)
        return 0

    known = Counter(baseline.read_text().splitlines())
    added, removed = current - known, known - current
    for key, count in sorted(added.items()):
        print(f"New ({count}) at {', '.join(locations[key])}: {key}", file=sys.stderr)
    if removed:
        print(f"Remove {sum(removed.values())} resolved entries from {baseline.name}. "
              "Use --inventory on the complete report to review the diff.", file=sys.stderr)
    print(f"{sum(current.values())} findings, {sum(added.values())} new, "
          f"{sum(removed.values())} resolved.")
    return int(bool(added or removed))


if __name__ == "__main__":
    sys.exit(main())
