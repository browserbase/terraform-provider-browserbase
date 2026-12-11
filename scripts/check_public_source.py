#!/usr/bin/env python3
"""Reject nonportable dependency sources and private/generated work files."""
import json
from pathlib import Path
import re
import subprocess
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[1]
PRIVATE_FILENAME = re.compile(r'(?:^|[-_])(?:handoff|internal|private|report)(?:[-_.]|$)', re.I)
WORKSTATION_PATH = re.compile(rb'(?:/(?:Users|home)/[^/\s]+/|[A-Za-z]:\\Users\\[^\\\s]+\\)')


def check_source(root, tracked):
    for name in tracked:
        path = Path(name)
        if any(part in {'artifacts', 'dist', 'node_modules', '.terraform'} for part in path.parts):
            raise ValueError('Private/generated directory is tracked: ' + name)
        if (PRIVATE_FILENAME.search(path.name) or '.tfstate' in path.name
                or path.suffix in {'.tfplan', '.tfvars', '.log'} or path.name.startswith('.env')):
            raise ValueError('Private/generated artifact is tracked: ' + name)
        data = (root / name).read_bytes()
        if WORKSTATION_PATH.search(data):
            raise ValueError('Local workstation path is tracked: ' + name)
        if path.name == 'package-lock.json':
            lock = json.loads(data)
            for package_name, package in lock['packages'].items():
                resolved = package.get('resolved')
                if resolved:
                    url = urlsplit(resolved)
                    if (url.scheme != 'https' or url.hostname != 'registry.npmjs.org'
                            or url.username or url.password):
                        raise ValueError('Dependencies must use the public HTTPS npm registry: '
                                         + name + ': ' + package_name)


def main():
    tracked = subprocess.check_output(['git', 'ls-files', '-z'], cwd=ROOT).decode().split('\0')
    try:
        check_source(ROOT, list(filter(None, tracked)))
    except ValueError as error:
        raise SystemExit(str(error)) from error
    print('Public-source portability checks passed.')


if __name__ == '__main__':
    main()
