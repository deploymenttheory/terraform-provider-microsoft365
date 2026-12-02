"""Check that every service the nightly matrix can schedule has credentials mapped."""

import importlib.util
import os
import sys
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
ROOT = SCRIPTS.parents[2]
# The scripts import their sibling modules, as they do when the workflow runs them.
sys.path.insert(0, str(SCRIPTS))
SPEC = importlib.util.spec_from_file_location("map_credentials", SCRIPTS / "map_credentials.py")
credentials = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(credentials)
SPEC = importlib.util.spec_from_file_location("matrix", SCRIPTS / "generate_test_matrix.py")
matrix = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(matrix)


class CredentialMapTests(unittest.TestCase):
    """Exercise the service to credential mapping."""

    def test_every_scheduled_service_has_credentials(self):
        """A service with test packages fails its job at setup unless it is mapped."""
        previous = Path.cwd()
        os.chdir(ROOT)
        try:
            services = {
                service
                for category in (
                    "resources",
                    "datasources",
                    "actions",
                    "list-resources",
                    "ephemerals",
                )
                for service in matrix.discover_services(category)
            }
        finally:
            os.chdir(previous)
        self.assertTrue(services)
        self.assertEqual(sorted(services - set(credentials.CREDENTIAL_MAP)), [])

    def test_tenants_use_the_identity_and_access_principal(self):
        """Tenant lookups reuse the principal granted CrossTenantInformation permissions."""
        self.assertEqual(
            credentials.CREDENTIAL_MAP["tenants"], credentials.CREDENTIAL_MAP["identity_and_access"]
        )


if __name__ == "__main__":
    unittest.main()
