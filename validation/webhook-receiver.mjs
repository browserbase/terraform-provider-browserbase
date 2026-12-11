// TEST HARNESS ONLY. Do not deploy this as a production webhook receiver.
// Discards events outside configured test conditions and deliberately returns
// 503 for the first matching delivery to exercise retry and deduplication.
// Uses random routes, loopback binding, and no raw request/secret logs.
import http from 'node:http';
import readline from 'node:readline';
import {Webhook} from 'standardwebhooks';
import {randomBytes} from 'node:crypto';
import assert from 'node:assert/strict';

const emit=value=>process.stdout.write('@@RESULT '+JSON.stringify(value)+'\n');
console.log=console.warn=console.error=()=>{};

export function createReceiver(paths){
 let verifier, expected, failOnce=true, lastReal;
 const processed=new Set(), deliveries=[];
 let invalid=0, unmatched=0;
 const server=http.createServer(async(req,res)=>{
  if(req.method!=='POST'||!paths.includes(req.url)){res.writeHead(404).end();return;}
  let length=0;const chunks=[];
  try {
   for await(const chunk of req){length+=chunk.length;if(length>65536){res.writeHead(413).end();return;}chunks.push(chunk);}
   const raw=Buffer.concat(chunks);
   const headers=Object.fromEntries(['webhook-id','webhook-timestamp','webhook-signature'].map(k=>[k,String(req.headers[k]||'')]));
   let event;
   try {if(!verifier)throw Error('Not configured');event=verifier.verify(raw,headers);}catch{invalid++;res.writeHead(400).end();return;}
   if(!expected||event.type!=='sessions.navigations.blocked'||event.data?.sessionId!==expected.sessionId||(expected.urls&&!expected.urls.includes(event.data?.url))){unmatched++;res.writeHead(204).end();return;}
   const data=event.data||{};
   const matched=event.resourceId===expected.sessionId&&data.reason==='domain_override'&&data.frameType==='top_frame'&&(!data.policyId||data.policyId===expected.policyId)&&Number.isFinite(Date.parse(data.decidedAt));
   if(!matched){res.writeHead(422).end();return;}
   const duplicate=processed.has(event.id);processed.add(event.id);
   const code=failOnce?503:204;failOnce=false;
   const safe={eventId:event.id,type:event.type,resourceId:event.resourceId,sessionId:data.sessionId,url:data.url,policyId:data.policyId||null,reason:data.reason,frameType:data.frameType,decidedAt:data.decidedAt,path:req.url,signatureVerified:true,duplicate,status:code,receivedAt:new Date().toISOString()};
   deliveries.push(safe);lastReal={raw,headers,path:req.url};
   res.writeHead(code).end();
  }catch{if(!res.headersSent)res.writeHead(400);res.end();}
 });
 server.requestTimeout=10000;server.headersTimeout=10000;
 return {server,
  configure(secret){verifier=new Webhook(secret);},
  expect(value){expected=value;},
  status(){return {deliveries:[...deliveries],processed:processed.size,invalid,unmatched};},
  async negative(){
   assert.ok(lastReal);
   const before=processed.size;
   const response=await fetch('http://127.0.0.1:'+server.address().port+lastReal.path,{method:'POST',headers:lastReal.headers,body:Buffer.concat([lastReal.raw,Buffer.from(' ')]),signal:AbortSignal.timeout(5000)});
   await response.arrayBuffer();assert.equal(response.status,400);assert.equal(processed.size,before);
   return {tamperedRejected:true,status:response.status};
  },
  async replay(){
   assert.ok(lastReal);const before=processed.size;
   const response=await fetch('http://127.0.0.1:'+server.address().port+lastReal.path,{method:'POST',headers:lastReal.headers,body:lastReal.raw,signal:AbortSignal.timeout(5000)});
   await response.arrayBuffer();assert.equal(response.status,204);assert.equal(processed.size,before);
   return {replayDeduplicated:true,status:response.status};
  },
 };
}
async function selftest(){
 const r=createReceiver(['/test']);await new Promise(resolve=>r.server.listen(0,'127.0.0.1',resolve));
 try{
  const secret='whsec_'+randomBytes(32).toString('base64');r.configure(secret);
  const expected={sessionId:'test-session',policyId:'test-policy'};r.expect(expected);
  const now=new Date();const payload=JSON.stringify({id:'test-event',type:'sessions.navigations.blocked',resourceId:expected.sessionId,data:{...expected,url:'https://example.org/test',reason:'domain_override',frameType:'top_frame',decidedAt:now.toISOString()}});
  const signer=new Webhook(secret);const headers={'webhook-id':'test-message','webhook-timestamp':String(Math.floor(now.getTime()/1000)),'webhook-signature':signer.sign('test-message',now,payload)};
  const url='http://127.0.0.1:'+r.server.address().port+'/test';
  for(const code of [503,204]){const response=await fetch(url,{method:'POST',headers,body:payload});await response.arrayBuffer();assert.equal(response.status,code);}
  assert.equal(r.status().processed,1);assert.equal(r.status().deliveries.length,2);
  await r.negative();await r.replay();
  const stale=new Date(Date.now()-600000);const staleHeaders={...headers,'webhook-timestamp':String(Math.floor(stale.getTime()/1000)),'webhook-signature':signer.sign('test-message',stale,payload)};
  const response=await fetch(url,{method:'POST',headers:staleHeaders,body:payload});await response.arrayBuffer();assert.equal(response.status,400);
  emit({ok:true,offlineSelftest:true,checks:['valid-signature','503-then-204','deduplication','tampered-body','stale-timestamp'],liveSessions:0});
 }finally{await new Promise(resolve=>r.server.close(resolve));}
}
if(process.argv[2]==='selftest')await selftest();
else if(process.argv[2]==='serve'){
 const paths=JSON.parse(process.argv[3]);const r=createReceiver(paths);await new Promise(resolve=>r.server.listen(0,'127.0.0.1',resolve));emit({ok:true,port:r.server.address().port});
 for await(const line of readline.createInterface({input:process.stdin,terminal:false})){
  try{const c=JSON.parse(line);let result={};
   if(c.action==='configure')r.configure(c.secret);
   else if(c.action==='expect')r.expect(c.expected);
   else if(c.action==='status')result=r.status();
   else if(c.action==='negative')result=await r.negative();
   else if(c.action==='replay')result=await r.replay();
   else if(c.action==='close'){await new Promise(resolve=>r.server.close(resolve));emit({ok:true,closed:true});break;}
   else throw Error('Unknown command');emit({ok:true,...result});
  }catch{emit({ok:false,error:'Receiver operation failed; raw payloads and secrets are not logged'});}
 }
}
