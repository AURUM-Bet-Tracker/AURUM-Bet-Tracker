const A=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),{chromium}=require('playwright'),C=require('./ui/ladder-core.js');
(async()=>{
 const browser=await chromium.launch({executablePath:process.env.AURUM_CHROMIUM_PATH,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
 const errors=[],html=fs.readFileSync(path.join(__dirname,'ui.html'),'utf8');
 try{
  const c=await browser.newContext({viewport:{width:1366,height:1000},timezoneId:'Europe/Berlin'});
  await c.addInitScript(()=>{
   let ladder='',revision=0,journal=JSON.stringify({app:'AURUM',version:5,currency:'EUR',language:'de',accent:'gold',bets:[]});window.host={ladderWrites:0,journalWrites:0};Object.defineProperty(host,'ladder',{get:()=>ladder});
   window.aurumDesktop={load:async()=>({data:journal,revision:'1',file:'Test/journal.json'}),save:async data=>{journal=data;host.journalWrites++;return {data:journal,revision:'2'};},ladderLoad:async()=>({data:ladder,revision:String(revision),recovery:''}),ladderSave:async data=>{ladder=data;host.ladderWrites++;return {data:ladder,revision:String(++revision),recovery:''};},setLanguage:async()=>true};
  });
  await c.route('**/*',r=>r.request().url()==='http://aurum-ladder-clarity.test/'?r.fulfill({contentType:'text/html',body:html}):r.abort());const p=await c.newPage();p.on('pageerror',error=>errors.push(String(error)));await p.goto('http://aurum-ladder-clarity.test/');await p.locator('#filter-sport-control').waitFor();await p.locator('[data-action=view-ladder]').click();await p.locator('#ladder-empty:not(.hidden)').waitFor();
  const shot=async name=>{if(process.env.AURUM_SCREENSHOT_DIR){await p.waitForTimeout(230);await p.screenshot({path:path.join(process.env.AURUM_SCREENSHOT_DIR,name+'.png'),fullPage:true});}};
  const overflow=async()=>A.equal(await p.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false,'Horizontal page overflow');
  A.equal(await p.locator('[data-ladder=export],[data-ladder=import],#ladder-import-file,select#ladder-variant').count(),0);
  for(const [width,theme,reduced]of [[1366,'classic',false],[1024,'court',false],[760,'classic',false],[390,'court',true]]){
   await p.setViewportSize({width,height:1000});await p.emulateMedia({reducedMotion:reduced?'reduce':'no-preference'});await p.evaluate(theme=>document.documentElement.dataset.designTheme=theme,theme);await overflow();
   const templates=await p.locator('.ladder-variants').boundingBox(),custom=await p.locator('.ladder-custom-start').boundingBox();A.ok(Math.abs(templates.width-custom.width)<2);A.ok(custom.y>=templates.y+templates.height);
   if(width===1366)await shot('ladder-start');if(width===390)await shot('ladder-start-small');
  }
  await p.setViewportSize({width:1366,height:1000});await p.evaluate(()=>document.documentElement.dataset.designTheme='classic');await p.locator('#ladder-custom-odds').fill('1,42');await p.locator('#ladder-custom-odds').press('Enter');await p.locator('#ladder-editor:not(.hidden)').waitFor();A.equal(await p.locator('#ladder-empty').isVisible(),false);A.equal(await p.locator('#ladder-odds').inputValue(),'1,42');A.equal(await p.locator('[data-ladder=set-quote][aria-pressed=true]').count(),0);A.equal(await p.evaluate(()=>host.ladderWrites),0);
  await p.locator('#ladder-name').fill('Mein erster Plan');await shot('ladder-own-odds');await p.locator('#ladder-form button[type=submit]').click();await p.locator('#ladder-content:not(.hidden)').waitFor();let doc=await p.evaluate(()=>JSON.parse(host.ladder));C.document(doc);A.equal(doc.ladders[0].odds,'1.42');A.equal(await p.locator('#ladder-full-plan').evaluate(n=>n.open),false);
  await p.locator('[data-ladder=edit]').click();await p.locator('[data-ladder=set-quote][data-variant="1.50"]').click();A.equal(await p.locator('#ladder-name').inputValue(),'Mein erster Plan');await p.locator('#ladder-form button[type=submit]').click();await p.locator('#ladder-content:not(.hidden)').waitFor();
  for(let n=1;n<=3;n++){await p.locator('#ladder-advance').click();await p.waitForFunction(n=>JSON.parse(host.ladder).ladders[0].completed===n,n);}
  A.match(await p.locator('#ladder-next').textContent(),/16,87/);A.match(await p.locator('#ladder-next').textContent(),/25,30/);A.match(await p.locator('#ladder-next').textContent(),/5,00/);await shot('ladder-next-checkpoint');
  for(const [width,theme]of [[1366,'classic'],[1024,'court'],[760,'classic'],[390,'court']]){
   await p.setViewportSize({width,height:1000});await p.evaluate(theme=>document.documentElement.dataset.designTheme=theme,theme);await overflow();await p.locator('#ladder-full-plan>summary').click();await p.locator('[data-ladder=stage-edit][data-stage="4"]').click();await p.locator('#ladder-stage-odds').fill('1,42');await overflow();A.equal(await p.locator('#ladder-stage-save').isDisabled(),false);await p.locator('#ladder-stage-odds').press('Escape');await p.locator('#ladder-full-plan>summary').click();
   if(width===390)await shot('ladder-overview-small');
  }
  await p.locator('#ladder-advance').click();await p.waitForFunction(()=>JSON.parse(host.ladder).ladders[0].completed===4);A.match(await p.locator('#ladder-summary').textContent(),/5,00/);A.equal(await p.evaluate(()=>host.journalWrites),0);
  await p.setViewportSize({width:1366,height:1000});await p.locator('#language-en').click();await p.waitForFunction(()=>!document.body.classList.contains('is-saving'));A.match(await p.locator('#ladder-next').textContent(),/Next stake/);A.match(await p.locator('#ladder-next').textContent(),/After a win/);await p.locator('[data-ladder=new]').click();A.equal(await p.locator('label[for=ladder-odds]').textContent(),'Your odds per stage');A.equal(await p.locator('[data-ladder=set-quote][data-variant="1.30"]').textContent(),'1.30');A.doesNotMatch(await p.locator('#ladder-editor').textContent(),/Odds around|Variante|Quote um/);await p.locator('[data-ladder=cancel]').last().click();A.equal(await p.evaluate(()=>host.journalWrites),1,'Only explicit language preference saves the journal');A.deepEqual(errors,[]);
  await c.close();console.log('PASS real Chromium: custom-odds Enter, clear preset state, save/checkpoint flow, collapsed full plan, editable stage odds, DE/EN, native model and isolated journal; Classic/Court at 1366/1024/760/390px and reduced motion.');
 }finally{await browser.close();}
})().catch(error=>{console.error(error);process.exit(1)});
