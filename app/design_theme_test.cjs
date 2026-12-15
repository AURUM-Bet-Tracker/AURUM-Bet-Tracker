const A=require('node:assert/strict'),C=require('./ui/core.js'),{boot,until,legacy}=require('./ui_test.cjs');
(async()=>{
 const base={app:'AURUM',version:5,currency:'EUR',language:'de',accent:'blue',bets:[legacy]},old=C.validateBackup(base);
 A.deepEqual(C.designThemes.map(t=>t.id),['classic','court']);
 A.ok(!Object.hasOwn(old,'designTheme'));A.ok(!Object.hasOwn(old,'designAccents'));
 const enriched=C.validateBackup({...base,designTheme:'court',designAccents:{classic:'blue',court:'cyan',unknown:'pink'}});
 A.equal(enriched.designTheme,'court');A.deepEqual(enriched.designAccents,{classic:'blue',court:'cyan'});A.deepEqual(enriched.bets,old.bets);A.deepEqual(C.stats(enriched.bets),C.stats(old.bets));
 for(const id of ['bogus','porcelain','graphite'])A.equal(C.validateBackup({...base,designTheme:id}).designTheme,'classic');
 const disk={data:JSON.stringify(base),revision:'one'},app=boot(disk);await until(()=>app.$('#global-stats').children.length===5);
 A.equal(app.writes(),0);A.equal(app.d.documentElement.dataset.designTheme,'classic');A.equal(app.d.querySelectorAll('[data-design-choice]').length,2);
 const before=old.bets;app.click('[data-design-choice=court]');await until(()=>app.saved().designTheme==='court'&&!app.d.body.classList.contains('is-saving'));
 A.equal(app.saved().accent,'cyan');A.deepEqual(app.saved().bets,before);
 app.click('[data-design-choice=classic]');await until(()=>app.saved().designTheme==='classic'&&!app.d.body.classList.contains('is-saving'));A.equal(app.saved().accent,'blue');
 app.fail(true);app.click('[data-design-choice=court]');await until(()=>!app.d.body.classList.contains('is-saving'));
 A.equal(app.saved().designTheme,'classic');A.equal(app.d.documentElement.dataset.designTheme,'classic');A.equal(app.$('[data-design-choice=court]').disabled,false);app.fail(false);
 app.click('[data-design-choice=court]');await until(()=>app.saved().designTheme==='court'&&!app.d.body.classList.contains('is-saving'));A.deepEqual(app.saved().bets,before);A.deepEqual(app.errors,[]);app.w.close();
 const restarted=boot(disk);await until(()=>restarted.$('#global-stats').children.length===5);A.equal(restarted.writes(),0);A.equal(restarted.d.documentElement.dataset.designTheme,'court');A.deepEqual(restarted.saved().bets,before);restarted.w.close();
 console.log('PASS two designs, old/removed theme fallback, per-theme accents, rejected save, accounting and restart.');
})().catch(e=>{console.error(e);process.exit(1)});
