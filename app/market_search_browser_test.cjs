const A=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path'),{chromium}=require('playwright');
(async()=>{
 const browser=await chromium.launch({executablePath:process.env.AURUM_CHROMIUM_PATH,headless:true,args:['--no-sandbox','--disable-dev-shm-usage']});
 const html=fs.readFileSync(path.join(__dirname,'ui.html'),'utf8'),errors=[];
 try{
  const c=await browser.newContext({viewport:{width:1366,height:900},timezoneId:'Europe/Berlin'});
  await c.addInitScript(()=>{
   let data=JSON.stringify({app:'AURUM',version:5,currency:'EUR',language:'de',accent:'gold',bets:[{id:'sample',date:'2026-12-15',eventType:'match',homeTeam:'Hertha BSC',awayTeam:'Bayern München',event:'Hertha BSC - Bayern München',selection:'Hertha BSC',market:'Sieger',side:'none',line:'',sport:'Fußball',status:'pending',stakeCents:2500,odds:'1.5'}]});
   window.testDisk={writes:0};window.aurumDesktop={load:async()=>({data,revision:'1',file:'Test/journal.json'}),save:async next=>{data=next;testDisk.writes++;return {data,revision:String(testDisk.writes+1)};},setLanguage:async()=>true};
  });
  await c.route('**/*',r=>r.request().url()==='http://aurum-markets.test/'?r.fulfill({contentType:'text/html',body:html}):r.abort());
  const p=await c.newPage();p.on('pageerror',e=>errors.push(String(e)));await p.goto('http://aurum-markets.test/');await p.locator('#filter-sport-control').waitFor();
  const menu=()=>p.locator('.select-menu:not(.is-closing)'),field=id=>p.locator('#'+id+'-control');
  const search=async(id,q)=>{await field(id).click();await field(id).fill(q);await menu().waitFor();};
  const bounds=async(id)=>{
   const rect=await menu().boundingBox(),viewport=p.viewportSize();A.ok(rect.x>=0&&rect.y>=0&&rect.x+rect.width<=viewport.width+1&&rect.y+rect.height<=viewport.height+1,JSON.stringify(rect));
   const input=await field(id).boundingBox(),toggle=await p.locator(`[data-select-id="${id}"] .select-search-toggle`).boundingBox();A.ok(toggle.x>input.x&&toggle.x+toggle.width<=input.x+input.width+1);A.ok(toggle.y>=input.y&&toggle.y+toggle.height<=input.y+input.height+1);
   A.equal(await p.evaluate(()=>document.documentElement.scrollWidth>innerWidth),false);
  };
  await p.locator('.tracker-actions [data-action=add]').click();await search('bet-market','BTTS');await menu().getByRole('option',{name:'Beide Teams treffen',exact:true}).click();A.equal(await p.locator('#bet-market').inputValue(),'Beide Teams treffen');
  await p.locator('#bet-sport').selectOption('Basketball');await p.locator('[data-event-kind=player]').click();await search('bet-market','pts reb');await menu().getByRole('option',{name:'PTS+REB+AST',exact:true}).click();A.equal(await p.locator('#bet-market').inputValue(),'PRA');
  for(const [width,height,theme,reduced]of [[1366,900,'classic',false],[1024,768,'court',false],[760,800,'classic',false],[390,844,'court',true]]){
   await p.setViewportSize({width,height});await p.emulateMedia({reducedMotion:reduced?'reduce':'no-preference'});await p.evaluate(theme=>document.documentElement.dataset.designTheme=theme,theme);
   await search('bet-market','assist');await bounds('bet-market');A.equal(await field('bet-market').getAttribute('aria-autocomplete'),'list');
   if(process.env.AURUM_SCREENSHOT_DIR&&width===1366)await p.screenshot({path:path.join(process.env.AURUM_SCREENSHOT_DIR,'market-search.png')});
   await p.keyboard.press('Escape');A.equal(await field('bet-market').inputValue(),'PTS+REB+AST');
  }
  await p.setViewportSize({width:1366,height:900});await search('bet-market','Punkte im 3. Viertel — Tatum Über 5,5');await p.keyboard.press('Enter');A.equal(await p.locator('#bet-pick').inputValue(),'Punkte im 3. Viertel — Tatum Über 5,5');A.ok(await p.locator('#bet-pick').evaluate(n=>n===document.activeElement));A.equal(await p.evaluate(()=>testDisk.writes),0);
  await p.locator('[data-action=editor-close]').first().click();await p.locator('[data-action=edit][data-id=sample]').click();await search('bet-market','Ecken');await bounds('bet-market');A.equal(await menu().evaluate(n=>n.parentElement.id),'bet-edit-dialog');await p.keyboard.press('Escape');A.ok(await p.locator('#bet-edit-dialog').evaluate(n=>n.open));await p.keyboard.press('Escape');A.equal(await p.locator('#bet-edit-dialog').evaluate(n=>n.open),false);
  await p.locator('.tracker-actions [data-action=add]').click();await p.locator('[data-bet-type=combo]').click();const leg=p.locator('.leg-editor').first();await leg.locator('[data-leg-field=sport]').selectOption('Tennis');const marketId=await leg.locator('[data-leg-field=market]').getAttribute('id');await search(marketId,'Asse');A.equal(await menu().getByRole('option',{name:'Asse',exact:true}).count(),0,'No player stats in match list');await p.keyboard.press('Escape');await leg.locator('[data-leg-kind=player]').click();await search(marketId,'Asse');await p.keyboard.press('Enter');A.equal(await leg.locator('[data-leg-field=market]').inputValue(),'Asse');
  await search(marketId,'Break im 2. Satz: Ja');await p.keyboard.press('Enter');A.equal(await leg.locator('[data-leg-field=choice]').inputValue(),'Break im 2. Satz: Ja');A.ok(await leg.locator('[data-leg-field=choice]').evaluate(n=>n===document.activeElement));
  await p.locator('[data-action=editor-close]').first().click();await p.locator('#language-en').click();await p.waitForFunction(()=>!document.body.classList.contains('is-saving'));await p.locator('.tracker-actions [data-action=add]').click();await p.locator('[data-bet-type=single]').click();await p.locator('[data-event-kind=match]').click();await p.locator('#bet-sport').selectOption('Basketball');await search('bet-market','moneyline');await p.keyboard.press('Enter');A.equal(await field('bet-market').inputValue(),'Match winner');A.equal(await p.evaluate(()=>testDisk.writes),1);
  A.deepEqual(errors,[]);await c.close();console.log('PASS real Chromium: direct typing and aliases; custom single/combo; keyboard and nested modal Escape; scoped lists; zero browsing saves; DE/EN; Classic/Court and reduced motion; menu/input bounds at 1366/1024/760/390px.');
 }finally{await browser.close();}
})().catch(e=>{console.error(e);process.exit(1)});
