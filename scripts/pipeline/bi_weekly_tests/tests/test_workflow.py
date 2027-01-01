"""Tests for the bi-weekly tests workflow."""

import unittest
from pathlib import Path

import yaml

WORKFLOW = Path(__file__).resolve().parents[4] / ".github/workflows/bi-weekly-tests.yml"
EXPORT = 'TF_ACC_TERRAFORM_PATH="$(command -v terraform)"'


def acceptance_step_index(steps):
    """Return the index of the step that runs acceptance tests, or None."""
    return next((i for i, step in enumerate(steps) if str(step.get("env", {}).get("TF_ACC")) == "1"), None)


class BiWeeklyWorkflowTests(unittest.TestCase):
    """Check the bi-weekly workflow."""

    def test_acceptance_jobs_use_the_preinstalled_terraform_binary(self):
        """Each acceptance job installs Terraform once, so test processes never download it (issue #5441)."""
        jobs = yaml.safe_load(WORKFLOW.read_text(encoding="utf-8"))["jobs"]
        acceptance_jobs = {name: job for name, job in jobs.items() if acceptance_step_index(job.get("steps", [])) is not None}
        self.assertTrue(acceptance_jobs, "no job sets TF_ACC")

        for name, job in acceptance_jobs.items():
            with self.subTest(job=name):
                steps = job["steps"]
                test_index = acceptance_step_index(steps)
                setup_index = next(
                    (i for i, step in enumerate(steps) if step.get("uses", "").startswith("hashicorp/setup-terraform@")),
                    None,
                )
                self.assertIsNotNone(setup_index, "no hashicorp/setup-terraform step")
                self.assertLess(setup_index, test_index, "setup-terraform must run before the test step")

                setup, test = steps[setup_index], steps[test_index]
                self.assertEqual(setup["with"]["terraform_version"], "latest")
                self.assertFalse(setup["with"]["terraform_wrapper"])
                self.assertEqual(setup.get("if"), test.get("if"), "setup-terraform must run exactly when the tests run")
                self.assertIn(EXPORT, test["run"])
                self.assertIn("export TF_ACC_TERRAFORM_PATH", test["run"])


if __name__ == "__main__":
    unittest.main()
