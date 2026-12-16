/* One local preference/draft store. Never writes journal bets. */
const AurumEntryWorkflow=(()=>{
 const empty=()=>({app:'AURUM.Entry',version:1,favorites:[],recent:[],draft:null});
 const key=m=>[m.sport,m.kind,m.market].join('\u001f');
 const validRef=m=>m&&Core.sportOptions.includes(m.sport)&&['match','player'].includes(m.kind)&&typeof m.market==='string'&&m.market.length<=180;
 function validate(raw){
  if(!raw||raw.app!=='AURUM.Entry'||raw.version!==1||!Array.isArray(raw.favorites)||raw.favorites.length>100||!Array.isArray(raw.recent)||raw.recent.length>60)throw Error('Eingabe-Einstellungen sind beschädigt.');
  const refs=list=>{if(list.some(m=>!validRef(m))||new Set(list.map(key)).size!==list.length)throw Error('Ungültige Wettmarkt-Favoriten.');return list.map(({sport,kind,market})=>({sport,kind,market}));};
  const d=raw.draft;if(d&&(typeof d!=='object'||!d.fields||!['single','combo'].includes(d.fields['bet-type'])||!['match','player'].includes(d.eventDraft?.kind)||!Array.isArray(d.legs)||d.legs.length>Core.maxLegs||d.legs.some(l=>!l||!/^[a-zA-Z0-9_-]{1,100}$/.test(l.id)||!['match','player'].includes(l.eventDraft?.kind))||typeof d.savedAt!=='string'||!Number.isFinite(Date.parse(d.savedAt))))throw Error('Eingabeentwurf ist beschädigt.');
  return {app:'AURUM.Entry',version:1,favorites:refs(raw.favorites),recent:refs(raw.recent),draft:d?JSON.parse(JSON.stringify(d)):null};
 }
 function create({native,isDemo,getBets,capture,restore,isOpen,toast}){
  const capable=typeof native?.entryLoad==='function'&&typeof native?.entrySave==='function',browser=!native;
  let real=empty(),demo=empty(),loaded=false,blocked=false,revision=0,serial=0,written=0,task=null,timer=0,draftTimer=0,resuming=false,issue='';
  const state=()=>isDemo()?demo:real,t=I18n.t;
  const notify=message=>{if(window.document?.documentElement)toast(message);};
  const banner=documentElement('aside','entry-resume hidden');banner.id='entry-resume';banner.setAttribute('aria-label','Eingabeentwurf');
  banner.innerHTML='<div><strong id="entry-draft-title"></strong><span id="entry-draft-description" data-user-text></span><small id="entry-draft-storage" role="status"></small></div><div class="entry-resume-actions"><button type="button" class="btn small" data-entry-draft="resume">Entwurf fortsetzen</button><button type="button" class="btn small ghost" data-entry-draft="discard">Verwerfen</button><button type="button" class="btn small ghost hidden" data-entry-draft="retry">Erneut versuchen</button></div>';
  document.getElementById('inline-editor-host').before(banner);
  function refresh(){
   if(!window.document?.documentElement||!banner.isConnected)return;
   const d=state().draft;banner.classList.toggle('hidden',isDemo()||!d||isOpen());
   document.getElementById('entry-draft-title').textContent=t('Ungespeicherter Entwurf');
   document.getElementById('entry-draft-description').textContent=d?(d.fields['bet-type']==='combo'?(d.comboName||t('Kombiwette')):d.fields['bet-event']||[d.fields['bet-home-team'],d.fields['bet-away-team']].filter(Boolean).join(' - ')||t('Neue Wette')):'';
   const status=document.getElementById('entry-draft-status');if(status)status.textContent=isDemo()?t('Demo · Entwurf bleibt in der Demo'):issue?t('Entwurf nicht gespeichert. Bitte erneut versuchen.'):task||timer?t('Entwurf wird gespeichert …'):d?(capable||browser?t('Entwurf lokal gespeichert'):t('Entwurf in dieser Sitzung')):'';
   if(status)status.classList.toggle('negative',!!issue);
   document.getElementById('entry-draft-storage').textContent=issue?t('Entwurf nicht gespeichert. Bitte erneut versuchen.'):d?new Date(d.savedAt).toLocaleString(I18n.locale()):'';
   banner.querySelector('[data-entry-draft=retry]').classList.toggle('hidden',!issue);I18n.localize(banner);
  }
  function documentElement(tag,cls){const n=document.createElement(tag);n.className=cls;return n;}
  async function flush(){
   clearTimeout(timer);timer=0;if(!loaded||blocked)return false;if(isDemo())return true;if(task)return task;if(written===serial)return true;
   task=(async()=>{await Promise.resolve();try{while(written<serial){const at=serial,data=JSON.stringify(real);if(capable)await native.entrySave(data);else if(browser)localStorage.setItem('aurum.entry.v1',data);written=at;}issue='';return true;}catch(e){issue=String(e?.message||e);return false;}finally{task=null;refresh();}})();refresh();return task;
  }
  function changed(){if(!isDemo()){serial++;clearTimeout(timer);timer=setTimeout(()=>{timer=0;void flush();},220);}refresh();}
  function captureNow(){if(!window.document?.documentElement)return;clearTimeout(draftTimer);draftTimer=0;if(!loaded||blocked)return;const d=capture();if(d===undefined)return;const s=state(),before=JSON.stringify(s.draft&&{...s.draft,savedAt:''}),after=JSON.stringify(d&&{...d,savedAt:''});if(before===after)return;s.draft=d;changed();}
  function toggle(ref){if(!validRef(ref)||blocked||!loaded)return;const s=state(),k=key(ref),found=s.favorites.some(x=>key(x)===k);if(!found&&s.favorites.length>=100){notify('Maximal 100 Wettmarkt-Favoriten sind möglich.');return;}s.favorites=found?s.favorites.filter(x=>key(x)!==k):[...s.favorites,ref];changed();document.dispatchEvent(new CustomEvent('aurum-market-tools-changed'));}
  function remember(bet){const items=bet.type==='combo'?bet.legs:[bet],s=state();for(const b of items){const kind=Core.eventParts(b).kind,ref={sport:Core.sportLabel(b.sport),kind,market:b.market};if(!validRef(ref))continue;s.recent=[ref,...s.recent.filter(x=>key(x)!==key(ref))].slice(0,60);}changed();document.dispatchEvent(new CustomEvent('aurum-market-tools-changed'));}
  function saved(bet){clearTimeout(draftTimer);draftTimer=0;clearTimeout(timer);timer=0;state().draft=null;remember(bet);void flush();refresh();}
  function canOpen(){if(resuming||isDemo()||!loaded)return true;captureNow();if(!state().draft)return true;refresh();notify('Bitte den vorhandenen Entwurf fortsetzen oder verwerfen.');if(!isOpen())banner.scrollIntoView?.({behavior:'smooth',block:'nearest'});return false;}
  banner.addEventListener('click',async e=>{const action=e.target.closest('[data-entry-draft]')?.dataset.entryDraft;if(!action||document.body.classList.contains('is-saving'))return;if(action==='retry'){await flush();return;}if(action==='discard'){real.draft=null;changed();await flush();notify('Entwurf verworfen.');return;}const d=real.draft;if(!d)return;const id=d.fields['bet-id'];if(id){const b=getBets().find(b=>b.id===id);if(!b||JSON.stringify(b)!==d.source){notify('Die gespeicherte Wette wurde inzwischen geändert. Bitte den Entwurf verwerfen und die aktuelle Wette öffnen.');return;}}resuming=true;try{restore(JSON.parse(JSON.stringify(d)));}catch(e){notify('Entwurf konnte nicht geöffnet werden: '+e.message);}finally{resuming=false;refresh();}});
  const ready=(async()=>{try{let raw;if(capable)raw=(await native.entryLoad()).data;else if(browser)raw=localStorage.getItem('aurum.entry.v1');real=raw?validate(JSON.parse(raw)):empty();loaded=true;if(real.draft?.newID&&getBets().some(b=>b.id===real.draft.newID)){real.draft=null;changed();await flush();}}catch(e){loaded=true;blocked=true;issue=String(e?.message||e);notify('Eingabe-Einstellungen konnten nicht geladen werden. Dein Journal bleibt unverändert.');}refresh();})();
  document.addEventListener('input',e=>{if(e.target.closest('#bet-form')&&!document.body.classList.contains('is-saving')){clearTimeout(draftTimer);draftTimer=setTimeout(()=>{draftTimer=0;captureNow();},160);}});
  document.addEventListener('change',e=>{if(e.target.closest('#bet-form')&&!document.body.classList.contains('is-saving'))queueMicrotask(captureNow);});
  document.addEventListener('click',e=>{if(e.target.closest('#bet-form button')&&!e.target.closest('[type=submit]'))queueMicrotask(()=>{if(window.document?.body&&!document.body.classList.contains('is-saving'))captureNow();});});
  window.addEventListener('beforeunload',event=>{captureNow();if(!isDemo()&&(task||serial>written)){event.preventDefault();event.returnValue='';void flush();}});
  return {ready,flush:async()=>{captureNow();return flush();},captureNow,refresh,canOpen,saved,get resuming(){return resuming;},get busy(){return !!task;},exportDemo:()=>empty(),tools:(sport,kind)=>{const s=state();return{favorites:s.favorites.filter(x=>x.sport===sport&&x.kind===kind).map(x=>x.market),recent:s.recent.filter(x=>x.sport===sport&&x.kind===kind).slice(0,5).map(x=>x.market),toggle:market=>toggle({sport,kind,market})};}};
 }
 return {create,document:validate};
})();
