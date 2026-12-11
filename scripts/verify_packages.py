#!/usr/bin/env python3
"""Offline archive integrity and clean-install smoke; never applies resources."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import zipfile

ROOT=Path(__file__).resolve().parents[1]
ADDRESS=os.environ.get('PROVIDER_SOURCE', 'registry.terraform.io/browserbase/browserbase-policies-webhooks')
VERSION=os.environ.get('VERSION', '0.2.0-beta.1')

def main():
 dist=ROOT/'dist'/VERSION
 (ROOT/'artifacts').mkdir(exist_ok=True)
 checks=[]
 for line in (dist/('terraform-provider-browserbase-policies-webhooks_'+VERSION+'_SHA256SUMS')).read_text().splitlines():
  digest,name=line.split();assert hashlib.sha256((dist/name).read_bytes()).hexdigest()==digest
  checks.append({'check':'checksum','file':name,'passed':True})
 archives=list(dist.glob('*.zip'));assert len(archives)==5
 for path in archives:
  with zipfile.ZipFile(path) as z:
   names=z.namelist();assert len(names)==2 and 'LICENSE' in names
   executable=next(x for x in names if x!='LICENSE')
   assert executable == 'terraform-provider-browserbase-policies-webhooks_v'+VERSION+('.exe' if '_windows_' in path.name else '')
   assert z.getinfo(executable).external_attr>>16&0o111
   checks.append({'check':'archive-layout','file':path.name,'passed':True})
 parser=argparse.ArgumentParser()
 parser.add_argument('--terraform',action='append',dest='terraform_paths',help='Terraform executable for smoke checks; repeat for a version matrix')
 args=parser.parse_args()
 versions=args.terraform_paths or [shutil.which('terraform')]
 native_platform=None
 with tempfile.TemporaryDirectory(prefix='package-smoke-',dir=ROOT/'artifacts') as temp:
  base=Path(temp)
  for tf in versions:
   platform=json.loads(subprocess.check_output([tf,'version','-json'],text=True))['platform'];native_platform=platform
   version=json.loads(subprocess.check_output([tf,'version','-json'],text=True))['terraform_version']
   work=base/version;work.mkdir();mirror=work/'mirror'/ADDRESS/VERSION/platform;mirror.mkdir(parents=True)
   archive=dist/('terraform-provider-browserbase-policies-webhooks_'+VERSION+'_'+platform+'.zip')
   with zipfile.ZipFile(archive) as z:z.extractall(mirror)
   binary=mirror/('terraform-provider-browserbase-policies-webhooks_v'+VERSION+('.exe' if platform.startswith('windows_') else ''));binary.chmod(0o755)
   rc=work/'terraform.rc';rc.write_text('provider_installation {\n filesystem_mirror {\n path = '+json.dumps(str(work/'mirror'))+'\n include = ["'+ADDRESS+'"]\n }\n}\n')
   env={k:v for k,v in os.environ.items() if not k.startswith(('TF_','BROWSERBASE_'))}
   env.update(TF_CLI_CONFIG_FILE=str(rc),TF_IN_AUTOMATION='1',TF_INPUT='0',CHECKPOINT_DISABLE='1',BROWSERBASE_API_KEY='offline-dummy-key',TF_VAR_project_a_key='offline-a',TF_VAR_project_b_key='offline-b')
   for example in sorted((ROOT/'examples').iterdir()):
    if not (example/'main.tf').exists():continue
    dest=work/example.name;dest.mkdir();shutil.copy2(example/'main.tf',dest/'main.tf')
    def run(*args):
     p=subprocess.run([tf,*args],cwd=dest,env=env,capture_output=True,text=True,timeout=90)
     if p.returncode!=0:raise RuntimeError('Package smoke failed '+version+' '+example.name+' '+str(args)+': '+p.stdout+p.stderr)
     return p.stdout
    run('init','-backend=false','-input=false','-no-color');run('validate','-no-color')
    if example.name in ['create','webhook','multi-project']:
     run('plan','-refresh=false','-input=false','-no-color') # fresh state: zero API requests
    schema=json.loads(run('providers','schema','-json'))['provider_schemas'][ADDRESS]
    assert set(schema['resource_schemas'])=={'browserbase_navigation_policy','browserbase_webhook'}
    assert schema['provider']['block']['attributes']['api_key']['sensitive']
    assert schema['resource_schemas']['browserbase_webhook']['block']['attributes']['signing_secret']['sensitive']
    checks.append({'check':'native-package-install-validate-plan','terraform':version,'example':example.name,'passed':True})
 result={'passed':True,'checks':checks,'native_platform':native_platform,'cross_platform_execution':'not performed','live_API_calls':0}
 (ROOT/'artifacts').mkdir(exist_ok=True)
 (ROOT/'artifacts/package-verification.json').write_text(json.dumps(result,indent=2)+'\n')
 print(json.dumps({'passed':True,'checks':len(checks),'live_API_calls':0}))
if __name__=='__main__':main()
