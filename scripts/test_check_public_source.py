import json
from pathlib import Path
import tempfile
import unittest

from check_public_source import check_source


class PublicSourceTests(unittest.TestCase):
    def check_file(self, name, content):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            target = root / name
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(content)
            check_source(root, [name])

    def test_general_private_filenames_and_generated_artifacts(self):
        for name in ['team-handoff.md', 'private-review.md', 'REPORT.md',
                     'example.tfstate', 'saved.tfplan', 'local.tfvars',
                     '.env', 'artifacts/evidence.json', 'node_modules/example.js']:
            with self.subTest(name=name), self.assertRaises(ValueError):
                self.check_file(name, b'private work')

    def test_go_internal_source_remains_allowed(self):
        self.check_file('internal/provider/provider.go', b'package provider\n')

    def test_workstation_paths_are_rejected(self):
        for path in [b'/' + b'Users/' + b'person/project',
                     b'/' + b'home/' + b'person/project',
                     b'C:' + b'\\Users\\' + b'person\\project']:
            with self.subTest(path=path), self.assertRaises(ValueError):
                self.check_file('README.md', path)

    def test_nested_dependency_locks_require_public_registry(self):
        for source in ['https://packages.example.invalid/example.tgz',
                       'http://registry.npmjs.org/example.tgz',
                       'https://user:password@registry.npmjs.org/example.tgz']:
            with self.subTest(source=source), self.assertRaises(ValueError):
                self.check_file('examples/example/package-lock.json', json.dumps({
                    'packages': {'node_modules/example': {'resolved': source}}
                }).encode())
        self.check_file('validation/package-lock.json', json.dumps({
            'packages': {'node_modules/example': {'resolved': 'https://registry.npmjs.org/example/-/example-1.0.0.tgz'}}
        }).encode())


if __name__ == '__main__':
    unittest.main()
