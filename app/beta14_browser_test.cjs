const A=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),{chromium}=require('playwright');
(async()=>{
 const browser=await chromium.launch({executablePath:process.env.AURUM_CHROMIUM_PATH,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
 const context=await browser.newContext({viewport:{width:1366,height:1000},timezoneId:'Europe/Berlin'}),p=await context.newPage();
 const token='a'.repeat(64),errors=[],exports=[],operations=[];
 const bet=(id,status,stakeCents,odds,sport='Fußball')=>({id,date:'2026-12-10',event:id,selection:'Home',sport,status,stakeCents,odds});
 const journal=JSON.stringify({app:'AURUM',version:5,currency:'EUR',language:'de',bets:[bet('won','won',5000,'2'),bet('lost','lost',2500,'1.5'),bet('open','pending',9000,'1.7'),bet('basket','won',1000,'1.5','Basketball')]});
 const offer={version:'v0.1.0-beta.15',size:600,notes:'English release.\n<details><summary>Deutsch</summary>Deutscher Release.</details>',publishedAt:'2026-12-16T12:00:00Z'};
 let finishCheck,finishTransfer,cancelled=false,installs=0;
 const checkResult=new Promise(resolve=>finishCheck=resolve);
 const bridge=fs.readFileSync(path.join(__dirname,'native_bridge.js'),'utf8').replace('/*__SESSION_TOKEN__*/""',JSON.stringify(token));
 const html=fs.readFileSync(path.join(__dirname,'ui.html'),'utf8').replace('/*__NATIVE_BOOTSTRAP__*/',bridge);
 const choose=async(id,value)=>p.locator('#'+id).selectOption(value,{force:true});
 p.on('pageerror',e=>errors.push(String(e)));
 try{
  await p.exposeFunction('aurumRPC',async(t,op,payload)=>{
   A.equal(t,token);operations.push(op);
   if(op==='load')return {data:journal,revision:'journal1'};
   if(op==='entry-load')return {data:'',revision:'entry1'};
   if(op==='live-load'||op==='ladder-load')return {data:'',revision:'empty'};
   if(op==='analysis-catalog-load')return {sites:[],revision:'sites1'};
   if(op==='updates-status')return {current:'0.1.0-beta.14',enabled:true};
   if(op==='updates-check'){const request=JSON.parse(payload);void (request.manual?Promise.resolve({current:'0.1.0-beta.14',enabled:true,status:'available',offer}):checkResult).then(result=>p.evaluate(detail=>window.dispatchEvent(new CustomEvent('aurum-updates-result',{detail})),{requestId:request.requestId,result}));return true;}
   if(op==='updates-download'){const request=JSON.parse(payload);finishTransfer=async state=>p.evaluate(detail=>window.dispatchEvent(new CustomEvent('aurum-update-transfer',{detail})),{requestId:request.requestId,state,received:600,total:600});await p.evaluate(detail=>window.dispatchEvent(new CustomEvent('aurum-update-transfer',{detail})),{requestId:request.requestId,state:'downloading',received:150,total:600});return true;}
   if(op==='updates-cancel'){cancelled=true;await finishTransfer('cancelled');return true;}
   if(op==='updates-install'){installs++;return true;}
   if(op==='export'){const r=JSON.parse(payload);exports.push(r);return {saved:true};}
   if(op==='save')throw Error('Read-only test must not save the journal');
   return true;
  });
  await p.route('https://aurum.local.test/',route=>route.fulfill({contentType:'text/html',body:html}));
  await p.goto('https://aurum.local.test/');await p.locator('#global-stats .stat').first().waitFor();
  A.ok(operations.indexOf('updates-check')<operations.indexOf('app-ready'),'Check starts during app loading');
  await p.locator('.tracker-actions [data-action=add]').click();
  finishCheck({current:'0.1.0-beta.14',enabled:true,status:'available',offer});
  await p.waitForFunction(()=>document.querySelector('[data-action=settings]').classList.contains('has-update'));
  A.equal(await p.locator('#update-dialog').evaluate(n=>n.open),false,'Late result must not interrupt entry');
  A.equal(await p.evaluate(()=>document.activeElement.id),'bet-editor-title');
  A.ok(await p.locator('#bet-date-control').inputValue());
  await p.locator('#bet-editor .entry-head [data-action=editor-close]').click();
  await p.locator('[data-statistics=open]').click();
  A.equal(await p.locator('#stats-period').inputValue(),'all');
  A.match(await p.locator('#stats-primary').innerText(),/3\.000,00|30,00/);
  await choose('stats-sport','Basketball');
  A.match(await p.locator('#stats-primary').innerText(),/5,00/);
  await choose('stats-type','single');
  await p.locator('#stats-share').click();
  await p.waitForFunction(()=>document.querySelector('#studio-canvas').dataset.profit==='500');
  A.equal(await p.locator('#studio-sport').inputValue(),'Basketball');
  A.equal(await p.locator('#studio-type').inputValue(),'single');
  A.equal(await p.locator('#studio-template').inputValue(),'statistics');
  for(const [width,theme,language] of [[1366,'classic','de'],[1024,'court','en'],[760,'classic','de']]){
   await p.setViewportSize({width,height:1000});
   await p.evaluate(({theme,language})=>{document.documentElement.dataset.designTheme=theme;I18n.setLanguage(language);}, {theme,language});
   for(const format of ['square','story']){
    await choose('studio-format',format);
    await p.waitForFunction(height=>document.querySelector('#studio-canvas').height===height,format==='story'?1920:1080);
    A.equal(await p.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false,'Page overflow at '+width);
    A.equal(await p.locator('#studio-dialog').evaluate(n=>n.scrollWidth>n.clientWidth),false,'Studio overflow at '+width);
   }
  }
  await p.locator('#studio-export').click();await p.waitForFunction(()=>!document.querySelector('#studio-export').disabled);
  A.equal(exports.length,1);
  const png=Buffer.from(exports[0].base64,'base64');A.equal(png.subarray(1,4).toString(),'PNG');A.equal(png.readUInt32BE(16),1080);A.equal(png.readUInt32BE(20),1920);
  await choose('studio-period','custom');await p.locator('#studio-from-control').fill('20.12.2026');await p.locator('#studio-to-control').fill('10.12.2026');
  A.equal(await p.locator('#studio-export').isDisabled(),true);
  await p.locator('[data-studio-action=close]').click();
  await p.locator('[data-action=settings]').click();await p.locator('#updates-check').click();await p.locator('#update-dialog').waitFor({state:'visible'});
  await p.locator('[data-update-action=download]').click();await p.waitForFunction(()=>document.querySelector('#update-meter').getAttribute('aria-valuenow')==='25');
  await p.locator('[data-update-action=cancel]').click();await p.waitForFunction(()=>document.querySelector('[data-update-action=download]').disabled===false);A.equal(cancelled,true);
  await p.locator('[data-update-action=download]').click();await p.waitForFunction(()=>document.querySelector('#update-meter').getAttribute('aria-valuenow')==='25');await finishTransfer('ready');
  await p.waitForFunction(()=>document.querySelector('[data-update-action=download]').textContent==='Jetzt neu starten');
  A.equal(installs,0,'A completed download must await explicit restart');
  await p.locator('[data-update-action=later]').first().click();
  A.equal(operations.includes('save'),false);A.deepEqual(errors,[]);
  console.log('PASS real Chromium: early/late update check, date/focus, independent statistics filters, exact Studio handoff, Classic/Court DE/EN layouts, square/story PNG, invalid range, download progress/cancel/retry and explicit restart gate.');
 }finally{await context.close();await browser.close();}
})().catch(error=>{console.error(error);process.exit(1);});
