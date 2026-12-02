#!/usr/bin/env python3
"""Load and validate the registry of acceptance tests excused from the scheduled run.

A test is excused only when the test tenant cannot satisfy a prerequisite that no provider
change can provide: a licence the tenant lacks, missing infrastructure (for example an
on-premises connector), a tenant feature Microsoft has not enabled, or an API restriction
on the credentials CI uses. Every entry records its evidence, the incidents it explains
and a review date. After that date the exception lapses, the tests run again and any
failure is reported as usual, so an exception cannot hide a regression indefinitely.

The registry is ``test_exceptions.json`` beside this script. ``run_tests.py`` passes the
active exceptions to ``go test -skip`` and ``manage_test_issues.py`` closes their open
incidents as not planned.

Usage:
    ./test_exceptions.py --check    Validate the registry against the Go test sources.
"""

import json
import re
import sys
from dataclasses import dataclass
from datetime import date, datetime, timezone
from pathlib import Path

from generate_test_matrix import discover_test_names

REGISTRY = Path(__file__).resolve().with_name("test_exceptions.json")
SCHEMA_VERSION = 1
CATEGORIES = {
    "licensing": "The test tenant lacks the licence the API requires.",
    "missing_infrastructure": "The test needs infrastructure the test tenant does not have.",
    "global_secure_access": "The test needs Global Secure Access infrastructure or a preview the"
    " test tenant has not deployed.",
    "delegated_auth_required": "The API accepts the operation only from a signed-in user, and CI"
    " authenticates as an application.",
}
PACKAGE_PATTERN = re.compile(r"^\./internal/[A-Za-z0-9_./-]+$")
TEST_PATTERN = re.compile(r"^(?:Test|Fuzz|Example)\w*$")
ENTRY_FIELDS = {"id", "category", "reason", "evidence", "issues", "review_by", "tests"}


class RegistryError(ValueError):
    """The exception registry is malformed; the scheduled run must not guess its intent."""


@dataclass(frozen=True)
class ExceptionEntry:
    """One documented reason for excusing a set of acceptance tests."""

    identifier: str
    category: str
    reason: str
    evidence: str
    issues: tuple[int, ...]
    review_by: date
    tests: tuple[tuple[str, str], ...]

    def active(self, today: date) -> bool:
        """An exception applies up to and including its review date."""
        return today <= self.review_by


def _require(condition: bool, message: str) -> None:
    if not condition:
        raise RegistryError(message)


def _parse_tests(entry_id: str, groups) -> tuple[tuple[str, str], ...]:
    _require(isinstance(groups, list) and groups, f"{entry_id}: tests must be a non-empty list")
    identities = []
    for group in groups:
        _require(
            isinstance(group, dict) and set(group) == {"package", "names"},
            f"{entry_id}: each tests item needs exactly package and names",
        )
        package, names = group["package"], group["names"]
        _require(
            isinstance(package, str) and PACKAGE_PATTERN.match(package) is not None,
            f"{entry_id}: invalid package {package!r}",
        )
        _require(isinstance(names, list) and names, f"{entry_id}: {package} needs test names")
        for name in names:
            _require(
                isinstance(name, str) and TEST_PATTERN.match(name) is not None,
                f"{entry_id}: invalid top-level test name {name!r}",
            )
            identities.append((package, name))
    return tuple(identities)


def _parse_entry(entry) -> ExceptionEntry:
    _require(isinstance(entry, dict), "Each exception must be an object")
    entry_id = entry.get("id")
    _require(isinstance(entry_id, str) and bool(entry_id.strip()), "Each exception needs an id")
    _require(set(entry) == ENTRY_FIELDS, f"{entry_id}: fields must be {sorted(ENTRY_FIELDS)}")
    _require(entry["category"] in CATEGORIES, f"{entry_id}: unknown category")
    for key in ("reason", "evidence"):
        _require(
            isinstance(entry[key], str) and bool(entry[key].strip()),
            f"{entry_id}: {key} must be a non-empty string",
        )
    issues = entry["issues"]
    _require(
        isinstance(issues, list)
        and issues
        and all(isinstance(number, int) and number > 0 for number in issues),
        f"{entry_id}: issues must list the incident numbers it explains",
    )
    try:
        review_by = date.fromisoformat(entry["review_by"])
    except (TypeError, ValueError) as error:
        raise RegistryError(f"{entry_id}: review_by must be an ISO date") from error
    return ExceptionEntry(
        entry_id,
        entry["category"],
        entry["reason"].strip(),
        entry["evidence"].strip(),
        tuple(issues),
        review_by,
        _parse_tests(entry_id, entry["tests"]),
    )


def parse_registry(document) -> list[ExceptionEntry]:
    """Validate the whole registry; a test may be excused by only one exception."""
    _require(
        isinstance(document, dict) and set(document) == {"schema_version", "exceptions"},
        "Registry needs exactly schema_version and exceptions",
    )
    _require(document["schema_version"] == SCHEMA_VERSION, "Unsupported registry schema")
    _require(isinstance(document["exceptions"], list), "exceptions must be a list")
    exceptions = [_parse_entry(entry) for entry in document["exceptions"]]
    ids, identities = set(), set()
    for exception in exceptions:
        _require(exception.identifier not in ids, f"Duplicate exception id {exception.identifier}")
        ids.add(exception.identifier)
        for identity in exception.tests:
            _require(identity not in identities, f"{identity[1]} is excused more than once")
            identities.add(identity)
    return exceptions


def load_registry(path: Path = REGISTRY) -> list[ExceptionEntry]:
    """Read and validate the registry; a missing file means no exceptions."""
    if not path.exists():
        return []
    try:
        document = json.loads(path.read_text(encoding="utf-8"))
    except ValueError as error:
        raise RegistryError(f"{path.name} is not valid JSON: {error}") from error
    return parse_registry(document)


def today_utc() -> date:
    """The scheduled run evaluates review dates in UTC."""
    return datetime.now(timezone.utc).date()


def active_exceptions(path: Path = REGISTRY, today: date | None = None) -> list[ExceptionEntry]:
    """Return the exceptions in force, reporting any that have lapsed."""
    today = today or today_utc()
    exceptions = load_registry(path)
    for exception in exceptions:
        if not exception.active(today):
            print(
                f"⚠️  [EXCEPTION] {exception.identifier} lapsed on"
                f" {exception.review_by.isoformat()}; its tests run and report again until it is"
                " reviewed",
                flush=True,
            )
    active = [exception for exception in exceptions if exception.active(today)]
    print(f"⚙️  [CONFIG] Active test exceptions: {len(active)}", flush=True)
    return active


def excused(exceptions: list[ExceptionEntry]) -> dict[tuple[str, str], ExceptionEntry]:
    """Map each excused package and test identity to the exception that excuses it."""
    return {identity: exception for exception in exceptions for identity in exception.tests}


def skip_expression(exceptions: list[ExceptionEntry], package: str) -> str | None:
    """Build an anchored ``go test -skip`` expression for one package's excused tests."""
    names = sorted(name for owner, name in excused(exceptions) if owner == package)
    return f"^(?:{'|'.join(names)})$" if names else None


def check_against_sources(exceptions: list[ExceptionEntry], root: Path) -> list[str]:
    """Report excused packages or tests that no longer exist in the Go sources.

    The matrix generator's source inventory is reused so both agree on test identity.
    """
    problems, inventory = [], {}
    for exception in exceptions:
        for package, name in exception.tests:
            directory = root / package.removeprefix("./")
            if package not in inventory:
                inventory[package] = (
                    set(discover_test_names(directory)) if directory.is_dir() else None
                )
                if inventory[package] is None:
                    problems.append(f"{exception.identifier}: package {package} does not exist")
            if inventory[package] is not None and name not in inventory[package]:
                problems.append(f"{exception.identifier}: {package} has no top-level test {name}")
    return problems


def main() -> int:
    """Validate the registry against the Go sources of this checkout."""
    if sys.argv[1:] != ["--check"]:
        print(__doc__, file=sys.stderr)
        return 2
    try:
        exceptions = load_registry()
    except RegistryError as error:
        print(f"❌ {error}", file=sys.stderr)
        return 1
    problems = check_against_sources(exceptions, Path(__file__).resolve().parents[3])
    for problem in problems:
        print(f"❌ {problem}", file=sys.stderr)
    if not problems:
        count = sum(len(exception.tests) for exception in exceptions)
        print(f"✅ {len(exceptions)} exceptions excuse {count} tests; all exist in the sources")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
