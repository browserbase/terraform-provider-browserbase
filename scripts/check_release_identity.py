#!/usr/bin/env python3
"""Fail before release builds unless an explicit Registry identity is configured."""
import os
import re

def main():
 source=os.environ.get('PROVIDER_SOURCE','')
 match=re.fullmatch(r'registry\.terraform\.io/([a-z0-9][a-z0-9-]*)/browserbase-policies-webhooks',source)
 if not match:raise SystemExit('Set PROVIDER_SOURCE to the reviewed registry.terraform.io/<namespace>/browserbase-policies-webhooks identity before a release build.')
 repository=os.environ.get('GITHUB_REPOSITORY')
 if repository and repository.lower()!=match[1]+'/terraform-provider-browserbase-policies-webhooks':
  raise SystemExit('Registry namespace and provider name must match the approved GitHub repository owner and name.')
 print('Release identity structure verified; this check does not claim namespace ownership.')
if __name__=='__main__':main()
