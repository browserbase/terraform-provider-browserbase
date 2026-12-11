"""Guard the Registry/repository match before any signed release is built."""
import os
from pathlib import Path
import subprocess
import sys
import unittest


class ReleaseIdentityTests(unittest.TestCase):
    def check(self, source, repository):
        env = dict(os.environ, PROVIDER_SOURCE=source, GITHUB_REPOSITORY=repository)
        return subprocess.run(
            [sys.executable, str(Path(__file__).with_name('check_release_identity.py'))],
            env=env, capture_output=True, text=True, check=False,
        )

    def test_scoped_identity_matches_renamed_repository(self):
        result = self.check(
            'registry.terraform.io/browserbase/browserbase-policies-webhooks',
            'browserbase/terraform-provider-browserbase-policies-webhooks',
        )
        self.assertEqual(result.returncode, 0, result.stderr)

    def test_old_registry_identity_is_rejected(self):
        result = self.check(
            'registry.terraform.io/browserbase/browserbase',
            'browserbase/terraform-provider-browserbase',
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('Set PROVIDER_SOURCE', result.stderr)

    def test_repository_must_match_both_owner_and_scoped_name(self):
        for repository in (
            'browserbase/terraform-provider-browserbase',
            'other-owner/terraform-provider-browserbase-policies-webhooks',
        ):
            with self.subTest(repository=repository):
                result = self.check(
                    'registry.terraform.io/browserbase/browserbase-policies-webhooks', repository,
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertIn('must match', result.stderr)


if __name__ == '__main__':
    unittest.main()
