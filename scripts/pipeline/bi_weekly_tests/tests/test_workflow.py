"""Tests for the bi-weekly tests workflow."""

import unittest
from pathlib import Path

import yaml

WORKFLOW = Path(__file__).resolve().parents[4] / ".github/workflows/bi-weekly-tests.yml"
TEST_JOBS = [
    "test-provider-core",
    "test-resources",
    "test-datasources",
    "test-actions",
    "test-list-resources",
    "test-ephemerals",
]


class BiWeeklyWorkflowTests(unittest.TestCase):
    """Check the bi-weekly workflow."""

    def test_test_jobs_use_the_preinstalled_terraform_binary(self):
        """Each test job installs Terraform once, so test processes do not download it (issue #5441)."""
        jobs = yaml.safe_load(WORKFLOW.read_text(encoding="utf-8"))["jobs"]
        for name in TEST_JOBS:
            with self.subTest(job=name):
                steps = jobs[name]["steps"]
                setup_index, setup = next(
                    (i, step)
                    for i, step in enumerate(steps)
                    if step.get("uses", "").startswith("hashicorp/setup-terraform@")
                )
                self.assertEqual(setup["with"]["terraform_version"], "latest")
                self.assertFalse(setup["with"]["terraform_wrapper"])
                run_index, run_step = next(
                    (i, step)
                    for i, step in enumerate(steps)
                    if step.get("env", {}).get("TF_ACC") == 1
                )
                self.assertLess(setup_index, run_index)
                self.assertIn('export TF_ACC_TERRAFORM_PATH="$(command -v terraform)"', run_step["run"])


if __name__ == "__main__":
    unittest.main()
