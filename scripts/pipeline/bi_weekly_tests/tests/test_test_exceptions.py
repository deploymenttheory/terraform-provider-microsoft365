"""Regression coverage for excusing acceptance tests from the scheduled run; no external writes."""

import contextlib
import importlib.util
import io
import json
import sys
from datetime import date
from pathlib import Path

from scripts.pipeline.test_support import TemporaryDirectoryTestCase

SCRIPTS = Path(__file__).resolve().parents[1]
# The scripts import their sibling modules, as they do when the workflow runs them.
sys.path.insert(0, str(SCRIPTS))
REPOSITORY = SCRIPTS.parents[2]


def load(name):
    """Load a pipeline script by path, as the workflow runs it."""
    spec = importlib.util.spec_from_file_location(name, SCRIPTS / f"{name}.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


exceptions_module = load("test_exceptions")
runner = load("run_tests")

PACKAGE = "./internal/services/resources/example/graph_beta/thing"
OTHER_PACKAGE = "./internal/services/resources/example/graph_beta/other"


def entry(**overrides):
    """A valid exception entry, optionally overridden."""
    value = {
        "id": "tenant-lacks-licence",
        "category": "licensing",
        "reason": "The tenant lacks the licence.",
        "evidence": "Graph returned 400 requiring the licence.",
        "issues": [101, 102],
        "review_by": "2027-03-01",
        "tests": [{"package": PACKAGE, "names": ["TestAccThing_01", "TestAccThing_02"]}],
    }
    value.update(overrides)
    return value


def registry(*entries):
    """A registry document holding the given entries."""
    return {"schema_version": 1, "exceptions": list(entries)}


class RegistryTests(TemporaryDirectoryTestCase):
    """Exercise registry validation and review dates."""

    def parse(self, document):
        """Parse a registry document."""
        return exceptions_module.parse_registry(document)

    def test_committed_registry_matches_the_go_sources(self):
        """Every excused package and test in the committed registry must still exist."""
        parsed = exceptions_module.load_registry()
        self.assertEqual(exceptions_module.check_against_sources(parsed, REPOSITORY), [])
        for exception in parsed:
            self.assertIn(exception.category, exceptions_module.CATEGORIES)

    def test_valid_entry_parses_identities(self):
        """A valid entry yields one package and test identity per name."""
        (parsed,) = self.parse(registry(entry()))
        self.assertEqual(parsed.tests, ((PACKAGE, "TestAccThing_01"), (PACKAGE, "TestAccThing_02")))
        self.assertEqual(parsed.review_by, date(2027, 3, 1))

    def test_malformed_entries_are_rejected(self):
        """Each missing or invalid field fails validation instead of being guessed."""
        missing_evidence = entry()
        del missing_evidence["evidence"]
        invalid = [
            entry(category="flaky"),
            entry(reason=" "),
            missing_evidence,
            entry(issues=[]),
            entry(issues=["4400"]),
            entry(review_by="next year"),
            entry(tests=[]),
            entry(tests=[{"package": "internal/no-dot-prefix", "names": ["TestAccThing_01"]}]),
            entry(tests=[{"package": PACKAGE, "names": ["TestAccThing_01/subtest"]}]),
            entry(tests=[{"package": PACKAGE, "names": []}]),
            {**entry(), "notes": "extra field"},
        ]
        for value in invalid:
            with self.subTest(value=value), self.assertRaises(exceptions_module.RegistryError):
                self.parse(registry(value))

    def test_duplicate_ids_and_doubly_excused_tests_are_rejected(self):
        """A test has exactly one documented reason, and ids are unique."""
        second = entry(id="other", tests=[{"package": PACKAGE, "names": ["TestAccThing_01"]}])
        with self.assertRaises(exceptions_module.RegistryError):
            self.parse(registry(entry(), second))
        with self.assertRaises(exceptions_module.RegistryError):
            self.parse(registry(entry(), entry(tests=[{"package": OTHER_PACKAGE, "names": ["T"]}])))

    def test_unknown_schema_is_rejected(self):
        """A registry written for another schema version is not interpreted."""
        with self.assertRaises(exceptions_module.RegistryError):
            self.parse({"schema_version": 2, "exceptions": []})

    def test_missing_registry_means_no_exceptions(self):
        """Without a registry file nothing is excused."""
        self.assertEqual(exceptions_module.load_registry(Path(self.directory) / "none.json"), [])

    def test_exception_lapses_after_its_review_date(self):
        """The review date is inclusive; afterwards the tests run and report again."""
        path = Path(self.directory) / "registry.json"
        path.write_text(json.dumps(registry(entry())), encoding="utf-8")
        with contextlib.redirect_stdout(io.StringIO()) as output:
            self.assertEqual(len(exceptions_module.active_exceptions(path, date(2027, 3, 1))), 1)
            self.assertEqual(exceptions_module.active_exceptions(path, date(2027, 3, 2)), [])
        self.assertIn("tenant-lacks-licence lapsed on 2027-03-01", output.getvalue())

    def test_source_check_reports_missing_packages_and_tests(self):
        """Renamed or deleted tests cannot leave a stale exception behind."""
        package_dir = Path(self.directory) / PACKAGE.removeprefix("./")
        package_dir.mkdir(parents=True)
        (package_dir / "thing_test.go").write_text(
            'package thing\n\nimport "testing"\n\nfunc TestAccThing_01(t *testing.T) {}\n',
            encoding="utf-8",
        )
        parsed = self.parse(
            registry(
                entry(
                    tests=[
                        {"package": PACKAGE, "names": ["TestAccThing_01", "TestAccThing_02"]},
                        {"package": OTHER_PACKAGE, "names": ["TestAccOther_01"]},
                    ]
                )
            )
        )
        problems = exceptions_module.check_against_sources(parsed, Path(self.directory))
        self.assertEqual(
            problems,
            [
                f"tenant-lacks-licence: {PACKAGE} has no top-level test TestAccThing_02",
                f"tenant-lacks-licence: package {OTHER_PACKAGE} does not exist",
            ],
        )

    def test_skip_expression_is_anchored_and_package_scoped(self):
        """Go receives an exact, anchored expression only for packages with excused tests."""
        parsed = self.parse(registry(entry()))
        self.assertEqual(
            exceptions_module.skip_expression(parsed, PACKAGE),
            "^(?:TestAccThing_01|TestAccThing_02)$",
        )
        self.assertIsNone(exceptions_module.skip_expression(parsed, OTHER_PACKAGE))
        self.assertIsNone(exceptions_module.skip_expression([], PACKAGE))


class RunnerTests(TemporaryDirectoryTestCase):
    """Exercise how the runner passes exceptions to go test."""

    def command(self, package, exceptions, filters=None):
        """Build the go test command for one package."""
        options = runner.TestRunOptions(test_filters=filters, exceptions=exceptions)
        run = runner.PackageTestRun("coverage.txt", "output.log", options, ("resources", "x"))
        return run._command(package)  # pylint: disable=protected-access

    def test_excused_tests_are_skipped_alongside_the_shard_filter(self):
        """-skip removes excused tests; the shard's -run filter is preserved."""
        parsed = exceptions_module.parse_registry(registry(entry()))
        command = self.command(PACKAGE, parsed, {PACKAGE: "^(?:TestAccThing_01|TestAccThing_03)$"})
        self.assertEqual(
            command[command.index("-run") + 1], "^(?:TestAccThing_01|TestAccThing_03)$"
        )
        self.assertEqual(
            command[command.index("-skip") + 1], "^(?:TestAccThing_01|TestAccThing_02)$"
        )
        self.assertEqual(command[-1], PACKAGE)

    def test_packages_without_exceptions_are_unchanged(self):
        """Other packages run exactly as before."""
        parsed = exceptions_module.parse_registry(registry(entry()))
        self.assertNotIn("-skip", self.command(OTHER_PACKAGE, parsed))
        self.assertNotIn("-skip", self.command(PACKAGE, []))
