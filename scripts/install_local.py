#!/usr/bin/env python3
"""Build a project-local provider mirror; never changes ~/.terraformrc."""
import json
from pathlib import Path
import shutil
import subprocess

root = Path(__file__).resolve().parents[1]
platform = json.loads(subprocess.check_output(["terraform", "version", "-json"], text=True))["platform"]
address = "registry.terraform.io/browserbase/browserbase-policies-webhooks"
mirror = root / "bin/mirror" / address / "0.2.0-beta.1" / platform
mirror.mkdir(parents=True, exist_ok=True)
shutil.copy2(root / "bin/terraform-provider-browserbase-policies-webhooks", mirror / "terraform-provider-browserbase-policies-webhooks_v0.2.0-beta.1")
config = root / "bin/terraform.rc"
config.write_text('''provider_installation {
  filesystem_mirror {
    path = ''' + json.dumps(str(root / "bin/mirror")) + '''
    include = ["''' + address + '''"]
  }
  direct {
    exclude = ["''' + address + '''"]
  }
}
''')
print("Local mirror ready. Set TF_CLI_CONFIG_FILE to " + str(config))
