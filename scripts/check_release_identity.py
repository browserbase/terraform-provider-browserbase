#!/usr/bin/env python3
"""Fail before release builds unless an explicit Registry identity is configured."""
import os
import re

def main():
 source=os.environ.get('PROVIDER_SOURCE','')
 match=re.fullmatch(r'registry\.terraform\.io/([a-z0-9][a-z0-9-]*)/browserbase',source)
 if not match:raise SystemExit('Set PROVIDER_SOURCE to the reviewed registry.terraform.io/<namespace>/browserbase identity before a release build.')
 repository=os.environ.get('GITHUB_REPOSITORY')
 if repository and repository.lower()!=match[1]+'/terraform-provider-browserbase':
  raise SystemExit('Registry namespace must match the approved GitHub repository owner.')
 print('Release identity structure verified; this check does not claim namespace ownership.')
if __name__=='__main__':main()
