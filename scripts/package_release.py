#!/usr/bin/env python3
"""Build unsigned LOCAL review packages. Never uploads or signs anything."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import zipfile

ROOT=Path(__file__).resolve().parents[1]
VERSION=os.environ.get('VERSION', '0.2.0-beta.1')
ADDRESS=os.environ.get('PROVIDER_SOURCE', 'registry.terraform.io/browserbase/browserbase-policies-webhooks')
TARGETS=[('darwin','arm64'),('darwin','amd64'),('linux','amd64'),('linux','arm64'),('windows','amd64')]

def main():
 out=ROOT/'dist'/VERSION
 out.mkdir(parents=True,exist_ok=True)
 for goos,arch in TARGETS:
  suffix='.exe' if goos=='windows' else ''
  binary=ROOT/'bin'/'release'/(goos+'_'+arch)/('terraform-provider-browserbase-policies-webhooks_v'+VERSION+suffix)
  binary.parent.mkdir(parents=True,exist_ok=True)
  env=dict(os.environ,CGO_ENABLED='0',GOOS=goos,GOARCH=arch)
  subprocess.run(['go','build','-trimpath','-ldflags=-s -w -X main.version='+VERSION+' -X main.providerAddress='+ADDRESS,'-o',str(binary),'.'],cwd=ROOT,env=env,check=True)
  archive=out/('terraform-provider-browserbase-policies-webhooks_'+VERSION+'_'+goos+'_'+arch+'.zip')
  with zipfile.ZipFile(archive,'w',zipfile.ZIP_DEFLATED) as z:
   for path in [binary,ROOT/'LICENSE']:
    info=zipfile.ZipInfo(path.name,(2026,12,9,0,0,0));info.create_system=3
    info.external_attr=(0o100755 if path==binary else 0o100644)<<16
    z.writestr(info,path.read_bytes(),compress_type=zipfile.ZIP_DEFLATED)
  print(archive.name,flush=True)
 manifest=out/('terraform-provider-browserbase-policies-webhooks_'+VERSION+'_manifest.json')
 manifest.write_text(json.dumps({'version':1,'metadata':{'protocol_versions':['6.0']}},indent=2)+'\n')
 files=sorted(out.glob('*.zip'))+[manifest]
 checksum=out/('terraform-provider-browserbase-policies-webhooks_'+VERSION+'_SHA256SUMS')
 checksum.write_text(''.join(hashlib.sha256(p.read_bytes()).hexdigest()+'  '+p.name+'\n' for p in sorted(files)))
 print('Unsigned local packages and checksums ready; no publication performed.')
if __name__=='__main__':main()
