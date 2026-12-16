const A = require('node:assert/strict');
const {boot, until, delay} = require('./ui_test.cjs');

const offer = {version:'v0.1.0-beta.15',size:600,notes:'Future release',publishedAt:'2026-12-16T12:00:00Z'};
async function scenario(failure = '') {
  let installs = 0, downloads = 0;
  let releaseLiveSave;
  const pendingLiveSave = new Promise(resolve=>{releaseLiveSave=resolve;});
  const app = boot({data:JSON.stringify({app:'AURUM',version:5,currency:'EUR',language:'de',bets:[]})}, {
    beforeParse(w) {
      w.matchMedia=()=>({matches:true,addEventListener(){},removeEventListener(){}});
      Object.assign(w.aurumDesktop, {
        updatesStatus:async()=>({current:'0.1.0-beta.14',enabled:false}),
        updatesCheck:async()=>({current:'0.1.0-beta.14',enabled:false,status:'available',offer}),
        updatesDownload:async progress=>{downloads++;progress({received:300,total:600});return {state:'ready',received:600,total:600};},
        updatesInstall:async()=>{installs++;return {started:true};}
      });
      if (failure === 'live') w.aurumDesktop.liveLoad = async()=>({error:'Live disk error'});
      if (failure === 'ladder') w.aurumDesktop.ladderLoad = async()=>({error:'Ladder disk error'});
      if (failure === 'draft') w.aurumDesktop.entrySave = async()=>{throw Error('Draft disk error');};
      if (failure.startsWith('pending-')) {
        w.aurumDesktop.liveLoad = async()=>({data:JSON.stringify({app:'AURUM.Live',version:2,entries:[],props:[{id:'p_1',player:'Jayson Tatum #0',date:'2026-12-16',market:'Punkte',side:'over',line:'20.5'}]}),revision:'live1'});
        w.aurumDesktop.liveSave = async data=>{await pendingLiveSave;if(failure==='pending-error')throw Error('Counter write failed');return {data,revision:'live2'};};
      }
    }
  });
  try {
    await until(()=>app.$('#global-stats').children.length===5);
    if (failure === 'draft') {
      app.click('.tracker-actions [data-action=add]');
      app.fill('#bet-home-team','Unsaved home');
    }
    if (failure.startsWith('pending-')) {
      app.click('[data-action=view-live]');app.change('#live-scope','all');
      await until(()=>app.$('[data-live-delta="1"]'));
      app.click('[data-live-delta="1"]');
    }
    app.click('[data-action=settings]');
    app.click('#updates-check');
    await until(()=>app.$('#update-dialog').open);
    A.equal(downloads,0,'Opening the offer must not download');
    app.click('[data-update-action=download]');
    await until(()=>app.$('[data-update-action=download]').textContent==='Jetzt neu starten');
    A.equal(installs,0,'Downloading must not install');
    app.click('[data-update-action=download]');
    if (failure.startsWith('pending-')) {
      await delay(30);A.equal(installs,0,'Pending counter write must finish before install');
      releaseLiveSave();
    }
    if (failure && failure!=='pending-success') {
      await delay(50);
      A.equal(installs,0, failure+' error must prevent installation');
      A.equal(app.$('#update-error').classList.contains('hidden'),false);
      A.equal(app.d.body.classList.contains('update-installing'),false);
    } else await until(()=>installs===1);
    A.equal(downloads,1);
    A.deepEqual(app.errors,[]);
  } finally {app.w.close();}
}
(async()=>{
  for (const failure of ['live','ladder','draft','pending-error','pending-success','']) await scenario(failure);
  console.log('PASS explicit download/restart, awaiting pending counter writes and blocked installation on Live, Ladder or draft persistence errors.');
})().then(()=>process.exit(0),error=>{console.error(error);process.exit(1);});
