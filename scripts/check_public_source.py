#!/usr/bin/env python3
"""Reject nonportable package sources and private work files before release."""
import json
from pathlib import Path
import subprocess
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[1]
lock = json.loads((ROOT / 'validation/package-lock.json').read_text())
for name, package in lock['packages'].items():
    resolved = package.get('resolved')
    if resolved:
        url = urlsplit(resolved)
        if url.scheme != 'https' or url.hostname != 'registry.npmjs.org' or url.username or url.password:
            raise SystemExit('Validation dependencies must use the public HTTPS npm registry: ' + name)

tracked = subprocess.check_output(['git', 'ls-files', '-z'], cwd=ROOT).decode().split('\0')
for name in filter(None, tracked):
    path = Path(name)
    if any(part in {'artifacts', 'dist', 'node_modules', '.terraform'} for part in path.parts):
        raise SystemExit('Private/generated directory is tracked: ' + name)
    if path.name in {'REPORT.md', 'SHUB-AGENT-HANDOFF.md'} or '.tfstate' in path.name or path.suffix in {'.tfplan', '.tfvars', '.log'}:
        raise SystemExit('Private/generated artifact is tracked: ' + name)
    data = (ROOT / name).read_bytes()
    if path.name != 'check_public_source.py' and (b'/Users/' in data or b'socket-firewall.' in data):
        raise SystemExit('Local workstation reference is tracked: ' + name)
print('Public-source portability checks passed.')
