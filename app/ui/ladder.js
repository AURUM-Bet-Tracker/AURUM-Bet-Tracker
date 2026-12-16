/* Local planning UI. Its store, backups and progress never touch journal bets. */
const AurumLadder=(()=>{
 function create({native,toast,confirm,getPrefs,isDemo=()=>false}){
  const C=AurumLadderCore,$=id=>document.getElementById(id),root=$('ladder-section'),empty=()=>({app:'AURUM.Leiter',version:2,ladders:[]});
  const capable=typeof native?.ladderLoad==='function'&&typeof native?.ladderSave==='function';
  const STORE='aurum.ladders.v1',PREVIOUS='aurum.ladders.previous.v1';
  let saved=empty(),demo=empty(),selected='',busy=false,ready=false,snapshot=null,raw='',problem='',editing=null,custom=false,stageEdit=null,stagePlan='',stageText='',stageIssue='';
  const esc=s=>String(s??'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
  const t=s=>I18n.t(s),state=()=>isDemo()?demo:saved,current=()=>state().ladders.find(x=>x.id===selected)||state().ladders[0];
  const money=n=>new Intl.NumberFormat(I18n.locale(),{style:'currency',currency:getPrefs().currency||'EUR'}).format(n/100);
  const input=n=>(n/100).toFixed(2).replace('.',I18n.language==='de'?',':'.');
  const id=()=>crypto.randomUUID?.()||'ladder_'+Date.now().toString(36)+Math.random().toString(36).slice(2,10);
  function error(s=''){problem=s;$('ladder-error').textContent=t(s);$('ladder-error').classList.toggle('hidden',!s);}
  function formError(s=''){$('ladder-form-error').textContent=t(s);}
  function points(values){$('ladder-checkpoint-inputs').innerHTML=values.map((p,i)=>`<div class="ladder-point" data-point="${i}"><input aria-label="${esc(t('Ab Auszahlung'))}" data-point-at inputmode="decimal" maxlength="20" value="${esc(input(p.atCents))}"><input aria-label="${esc(t('Beiseitelegen'))}" data-point-take inputmode="decimal" maxlength="20" value="${esc(input(p.takeCents))}"><button class="icon-btn" type="button" data-ladder="point-remove" aria-label="${esc(t('Checkpoint entfernen'))}">×</button></div>`).join('');}
  function getDraft(){return {id:editing||id(),name:$('ladder-name').value.trim(),variant:$('ladder-variant').value,odds:$('ladder-odds').value.replace(',','.'),startCents:C.cents($('ladder-start').value),goalCents:C.cents($('ladder-goal').value),completed:0,stageOdds:editing?(state().ladders.find(x=>x.id===editing)?.stageOdds||[]):[],checkpoints:Array.from($('ladder-checkpoint-inputs').children,n=>({atCents:C.cents(n.querySelector('[data-point-at]').value),takeCents:C.cents(n.querySelector('[data-point-take]').value)}))};}
  function quotePresets(){const q=C.decimal($('ladder-odds').value);for(const button of root.querySelectorAll('[data-ladder="set-quote"]')){button.textContent=I18n.number(Number(button.dataset.variant),{minimumFractionDigits:2});button.setAttribute('aria-pressed',String(!!q&&q.numerator===C.decimal(button.dataset.variant).numerator));}for(const button of root.querySelectorAll('[data-ladder="preset"]'))button.querySelector('strong').textContent=I18n.number(Number(button.dataset.variant),{minimumFractionDigits:2});}
  function draftPreview(){quotePresets();try{const draft=C.rebuild(getDraft()),p=draft.plan,r=C.project(p);$('ladder-draft-summary').innerHTML=[['Geplante Stufen',String(r.length)],['Geplant beiseitegelegt',money(r.at(-1).bankCents)],['Restbetrag am Ziel',money(r.at(-1).nextCents)]].map(([label,value])=>`<div><span>${esc(t(label))}</span><strong data-user-text>${esc(value)}</strong></div>`).join('')+(draft.removed?`<p>${esc(t('Spätere Einzelquoten entfallen'))}: ${draft.removed}</p>`:'');formError();}catch(e){$('ladder-draft-summary').replaceChildren();formError(e.message);}}
  function applyDefaults(){const start=C.cents($('ladder-start').value);if(!start||start>100000000)return;const p=C.preset(start,$('ladder-variant').value);$('ladder-goal').value=input(p.goalCents);points(p.checkpoints);custom=false;draftPreview();}
  function open(variant='1.30',p=null,ownOdds=null){
   if(busy||(!isDemo()&&!ready))return;
   if(!p&&state().ladders.length>=C.MAX_PLANS){toast('Maximal 20 Leitern sind möglich.');return;}
   if(p?.completed){toast('Bitte den Fortschritt zurücksetzen, bevor du den Plan änderst.');return;}
   stageEdit=null;editing=p?.id||null;const data=p||{...C.preset(500,variant),odds:ownOdds||variant,name:t('Leiter')+' '+(state().ladders.length+1)};custom=!!p;
   $('ladder-editor-title').textContent=t(p?'Leiter bearbeiten':'Neue Leiter');$('ladder-name').value=data.name;$('ladder-variant').value=data.variant;$('ladder-start').value=input(data.startCents);$('ladder-odds').value=data.odds.replace('.',I18n.language==='de'?',':'.');$('ladder-goal').value=input(data.goalCents);points(data.checkpoints);$('ladder-editor').classList.remove('hidden');$('ladder-editor').querySelector('details').open=false;draftPreview();SelectMenus.refresh();UIChrome.refresh();$('ladder-start').focus({preventScroll:true});
   render();$('ladder-editor').scrollIntoView?.({behavior:window.matchMedia?.('(prefers-reduced-motion: reduce)')?.matches?'instant':'smooth',block:'nearest'});
  }
  function render(){
   const data=state(),p=current(),available=isDemo()||ready;
   if(p)selected=p.id;if(!p||p.id!==stagePlan)stageEdit=null;
   const editorOpen=!$('ladder-editor').classList.contains('hidden');
   $('ladder-empty').classList.toggle('hidden',!available||!!p||editorOpen);$('ladder-content').classList.toggle('hidden',!available||!p||editorOpen);
   $('ladder-recovery').classList.toggle('hidden',isDemo()||!problem);$('ladder-recover').disabled=busy||!snapshot?.recovery;
   root.querySelector('[data-ladder="new"]').disabled=busy||!available;
   root.querySelector('[data-ladder="new"]').classList.toggle('hidden',editorOpen);
   for(const el of root.querySelectorAll('#ladder-editor input,#ladder-editor select,#ladder-editor button,#ladder-content button,#ladder-content input,#ladder-empty input,#ladder-empty button'))el.disabled=busy;
   quotePresets();
   if(!p){I18n.localize(root);return;}
   const s=C.progress(p);$('ladder-plan-name').textContent=p.name;
   $('ladder-plan-description').textContent=t('Startbetrag')+' '+money(p.startCents)+' · '+t('Geplante Quote')+' '+I18n.number(Number(p.odds),{minimumFractionDigits:2,maximumFractionDigits:4})+' · '+s.rows.length+' '+t('Stufen');
   $('ladder-tabs').innerHTML=data.ladders.map(x=>`<button class="${x.id===p.id?'is-active':''}" data-ladder="select" data-plan="${esc(x.id)}" aria-pressed="${x.id===p.id}" ${busy?'disabled':''}><span data-user-text>${esc(x.name)}</span><small data-user-text>${x.completed} / ${C.project(x).length}</small></button>`).join('');
   const metric=(label,value)=>`<article><span>${esc(t(label))}</span><strong data-user-text>${esc(value)}</strong></article>`;
   $('ladder-summary').innerHTML=metric('Gewonnene Stufen',s.completed+' / '+s.rows.length)+metric('Aktueller Leiterbetrag',money(s.activeCents))+metric('Als beiseitegelegt markiert',money(s.bankCents));
   $('ladder-next').classList.toggle('is-checkpoint',!!s.next?.takeCents);
   $('ladder-next').innerHTML=s.finished?`<strong>${esc(t('Alle Stufen abgehakt.'))}</strong><span>${esc(t('Der Plan ist abgeschlossen.'))}</span>`:`<div><span>${esc(t('Stufe')+' '+s.next.stage+' · '+t('Nächster Einsatz'))}</span><strong data-user-text>${esc(money(s.next.stakeCents))}</strong></div><div><span>${esc(t('Nach Gewinn · inkl. Einsatz'))}</span><strong data-user-text>${esc(money(s.next.payoutCents))}</strong></div><div><span>${esc(t('Davon beiseitelegen'))}</span><strong data-user-text>${esc(money(s.next.takeCents))}</strong>${!s.next.takeCents&&s.upcoming?`<small>${esc(t('Nächste Entnahme')+': '+t('Stufe')+' '+s.upcoming.stage+' · '+money(s.upcoming.takeCents))}</small>`:''}</div>`;
   $('ladder-step-count').textContent=s.rows.length+' '+t('Stufen');
   $('ladder-advance').textContent=t(s.next?.takeCents?'Gewinn und Entnahme abhaken':'Gewonnene Stufe abhaken');$('ladder-advance').disabled=busy||s.finished||stageEdit!==null;root.querySelector('[data-ladder="undo"]').disabled=busy||!s.completed||stageEdit!==null;
   root.querySelector('[data-ladder="edit"]').disabled=busy||!!s.completed;root.querySelector('[data-ladder="edit"]').title=s.completed?t('Bitte den Fortschritt zurücksetzen, bevor du den Plan änderst.'):'';
   $('ladder-steps').innerHTML=s.rows.map((r,i)=>`<li class="ladder-step ${i<s.completed?'is-done':i===s.completed?'is-current':''} ${r.takeCents?'has-checkpoint':''}"><span class="ladder-stage" aria-label="${esc(t(i<s.completed?'Erledigt':i===s.completed?'Aktuelle Stufe':'Geplant'))}">${i<s.completed?'✓':r.stage}</span><button type="button" class="ladder-quote ${r.customOdds?'is-custom':''}" data-ladder="stage-edit" data-stage="${r.stage}" aria-label="${esc(t('Quote anpassen')+' · '+t('Stufe')+' '+r.stage)}" ${busy?'disabled':''}><span data-user-text>${esc(I18n.number(Number(r.odds),{minimumFractionDigits:2,maximumFractionDigits:4}))}</span><svg viewBox="0 0 16 16" aria-hidden="true"><path d="m10.5 2.5 3 3-7.5 7.5-3.5.5.5-3.5zM9 4l3 3"/></svg></button><span data-user-text>${esc(money(r.stakeCents))}</span><span data-user-text>${esc(money(r.payoutCents))}</span><span class="ladder-reserve" data-user-text>${r.takeCents?esc(money(r.takeCents)):'—'}</span><strong data-user-text>${esc(money(r.nextCents))}</strong>${r.takeCents?`<div class="ladder-bank-line">${esc(t(i<s.completed?'Als gesichert markiert':'Geplant gesichert'))}: <b data-user-text>${esc(money(r.bankCents))}</b></div>`:''}${stageEdit===r.stage?stageEditor(p,r):''}</li>`).join('');
   I18n.localize(root);SelectMenus.refresh();UIChrome.refresh();if(stageEdit!==null)stagePreview();if(busy)for(const el of root.querySelectorAll('input,button,select'))el.disabled=true;
  }
  function stageEditor(p,r){return `<form class="ladder-stage-editor" data-stage-form><div class="ladder-stage-form-head"><label for="ladder-stage-odds">${esc(t('Quote für diese Stufe'))} · ${r.stage}</label><button type="button" class="icon-btn" data-ladder="stage-cancel" aria-label="${esc(t('Schließen'))}">×</button></div><p>${esc(t('Die folgenden Einsätze und Checkpoints werden neu berechnet.'))}</p>${r.stage<=p.completed?`<p class="ladder-stage-warning">${esc(t('Du korrigierst eine abgehakte Stufe. Auch als gesichert markierte Beträge werden neu berechnet.'))}</p>`:''}<div class="ladder-stage-input-row"><input id="ladder-stage-odds" inputmode="decimal" maxlength="20" autocomplete="off" value="${esc(stageText)}" aria-describedby="ladder-stage-error"><button type="button" class="btn ghost small" data-ladder="stage-default">Standardquote verwenden</button></div><div id="ladder-stage-preview" class="ladder-stage-preview" aria-live="polite"></div><p id="ladder-stage-error" class="form-error" role="alert">${esc(t(stageIssue))}</p><div class="ladder-stage-actions"><button class="btn ghost small" type="button" data-ladder="stage-cancel">Abbrechen</button><button class="btn primary small" id="ladder-stage-save" type="submit" ${busy?'disabled':''}>Quote speichern</button></div></form>`;}
  function stagePreview(){const p=current(),preview=$('ladder-stage-preview'),field=$('ladder-stage-odds');if(!p||!preview||!field)return;try{const changed=C.updateStage(p,stageEdit,field.value.replace(',','.')),rows=C.project(changed.plan),r=rows[stageEdit-1],before=C.project(p);preview.innerHTML=[['Auszahlung dieser Stufe',money(r.payoutCents)],['Danach in der Leiter',money(r.nextCents)],['Geplanter Verlauf',before.length+' → '+rows.length+' '+t('Stufen')]].map(([label,value])=>`<div><span>${esc(t(label))}</span><strong data-user-text>${esc(value)}</strong></div>`).join('')+(changed.removed?`<p>${esc(t('Spätere Einzelquoten entfallen'))}: ${changed.removed}. ${esc(t('Das Ziel wird früher erreicht.'))}</p>`:'');$('ladder-stage-error').textContent=t(stageIssue);$('ladder-stage-save').disabled=busy;}catch(e){preview.innerHTML='';$('ladder-stage-error').textContent=t(e.message);$('ladder-stage-save').disabled=true;}}
  function closeStage(){const n=stageEdit;stageEdit=null;stageIssue='';render();root.querySelector(`[data-ladder="stage-edit"][data-stage="${n}"]`)?.focus({preventScroll:true});}
  root.addEventListener('input',e=>{if(e.target.id==='ladder-stage-odds'){stageText=e.target.value;stageIssue='';stagePreview();}});
  root.addEventListener('keydown',e=>{if(e.key==='Escape'&&e.target.closest('[data-stage-form]')&&!busy){e.preventDefault();e.stopPropagation();closeStage();}});
  root.addEventListener('submit',async e=>{if(!e.target.matches('[data-stage-form]'))return;e.preventDefault();if(busy||document.body.classList.contains('is-saving'))return;try{const p=current(),changed=C.updateStage(p,stageEdit,stageText.replace(',','.'));if(await save({...state(),ladders:state().ladders.map(x=>x.id===p.id?changed.plan:x)}))closeStage();else{stageIssue=problem;stagePreview();}}catch(e){stageIssue=e.message;stagePreview();}});
  async function load(){
   if(busy)return;ready=false;error();
   try{
    if(native&&!capable)throw Error('Diese Programmversion unterstützt den Leiter-Speicher nicht.');
    if(capable){snapshot=await native.ladderLoad();if(snapshot.error)throw Error(snapshot.error);saved=snapshot.data?C.document(JSON.parse(snapshot.data)):empty();}
    else{raw=localStorage.getItem(STORE)||'';saved=raw?C.document(JSON.parse(raw)):empty();snapshot={recovery:localStorage.getItem(PREVIOUS)||''};if(!raw&&snapshot.recovery)throw Error('Leiterdatei fehlt, aber eine Sicherung ist vorhanden.');}
    ready=true;
   }catch(e){error(e.message||String(e));}render();
  }
  let saveTask=null;
  function save(next,recover=false){if(saveTask)return Promise.resolve(false);saveTask=performSave(next,recover).finally(()=>{saveTask=null});return saveTask;}
  async function performSave(next,recover=false){
   if(busy)return false;busy=true;render();
   try{
    const checked=C.document(next),text=JSON.stringify(checked);if(new TextEncoder().encode(text).length>2*1024*1024)throw Error('Leiterdatei ist zu groß');
    if(isDemo())demo=checked;
    else if(capable){snapshot=await native.ladderSave(text,recover);if(snapshot.error)throw Error(snapshot.error);saved=C.document(JSON.parse(snapshot.data));}
    else if(!native){const current=localStorage.getItem(STORE)||'';if(current!==raw)throw Error('Leiterdatei wurde außerhalb geändert. Bitte neu laden.');if(!ready&&!recover)throw Error('Bitte zuerst eine Leiter-Sicherung wiederherstellen.');if(raw){try{C.document(JSON.parse(raw));localStorage.setItem(PREVIOUS,raw);}catch(e){if(!recover)throw e;}}localStorage.setItem(STORE,text);raw=text;saved=checked;}
    else throw Error('Diese Programmversion unterstützt den Leiter-Speicher nicht.');
    if(!isDemo())ready=true;error();return true;
   }catch(e){error(e.message||String(e));return false;}finally{busy=false;render();}
  }
  async function editProgress(delta){const p=current();if(!p)return;const next=state().ladders.map(x=>x.id===p.id?{...x,completed:x.completed+delta}:x);await save({...state(),ladders:next});}
  $('ladder-form').addEventListener('submit',async e=>{e.preventDefault();if(busy)return;try{const p=C.rebuild(getDraft()).plan,ladders=editing?state().ladders.map(x=>x.id===editing?p:x):[...state().ladders,p];if(await save({...state(),ladders})){selected=p.id;$('ladder-editor').classList.add('hidden');render();}}catch(e){formError(e.message);}});
  $('ladder-form').addEventListener('input',e=>{if(e.target.matches('[data-point-at],[data-point-take],#ladder-goal'))custom=true;if(e.target.id==='ladder-start'&&!custom)applyDefaults();else draftPreview();});
  $('ladder-custom-form').addEventListener('submit',e=>{e.preventDefault();if(busy||document.body.classList.contains('is-saving'))return;try{const q=C.config({...C.preset(500,'1.30'),odds:$('ladder-custom-odds').value.trim().replace(',','.')}).odds;$('ladder-custom-error').textContent='';$('ladder-custom-odds').removeAttribute('aria-invalid');open('1.30',null,q);}catch(error){$('ladder-custom-error').textContent=t(error.message);$('ladder-custom-odds').setAttribute('aria-invalid','true');$('ladder-custom-odds').focus({preventScroll:true});}});
  $('ladder-custom-odds').addEventListener('input',()=>{$('ladder-custom-error').textContent='';$('ladder-custom-odds').removeAttribute('aria-invalid');});
  root.addEventListener('click',async e=>{
   const b=e.target.closest('[data-ladder]');if(!b||b.disabled||busy||document.body.classList.contains('is-saving'))return;const p=current();
   switch(b.dataset.ladder){
    case 'new':open();break;case 'preset':open(b.dataset.variant);break;case 'edit':if(p)open(p.variant,p);break;case 'cancel':$('ladder-editor').classList.add('hidden');render();break;
    case 'set-quote':$('ladder-variant').value=b.dataset.variant;$('ladder-odds').value=b.dataset.variant.replace('.',I18n.language==='de'?',':'.');draftPreview();break;
    case 'select':stageEdit=null;selected=b.dataset.plan;render();break;
    case 'defaults':applyDefaults();break;
    case 'point-remove':b.closest('.ladder-point').remove();custom=true;draftPreview();break;
    case 'point-add':{const values=Array.from($('ladder-checkpoint-inputs').children,n=>({atCents:C.cents(n.querySelector('[data-point-at]').value)||1,takeCents:C.cents(n.querySelector('[data-point-take]').value)||1}));if(values.length<20){values.push({atCents:10000,takeCents:1000});points(values);custom=true;draftPreview();}break;}
    case 'stage-edit':if(p){stageEdit=Number(b.dataset.stage);stagePlan=p.id;stageText=C.project(p)[stageEdit-1].odds.replace('.',I18n.language==='de'?',':'.');stageIssue='';render();const field=$('ladder-stage-odds');field.focus({preventScroll:true});field.select();}break;
    case 'stage-cancel':closeStage();break;
    case 'stage-default':if(p){stageText=p.odds.replace('.',I18n.language==='de'?',':'.');$('ladder-stage-odds').value=stageText;stageIssue='';stagePreview();}break;
    case 'advance':if(stageEdit===null&&p&&p.completed<C.project(p).length)await editProgress(1);break;
    case 'undo':if(stageEdit===null&&p?.completed)await editProgress(-1);break;
    case 'reset':if(p&&await confirm('Leiterfortschritt zurücksetzen?','Nur die abgehakten Leiterstufen werden zurückgesetzt. Deine Wetten bleiben unverändert.'))await save({...state(),ladders:state().ladders.map(x=>x.id===p.id?{...x,completed:0}:x)});break;
    case 'delete':if(p&&await confirm('Leiter löschen?',p.name))await save({...state(),ladders:state().ladders.filter(x=>x.id!==p.id)});break;
    case 'reload':await load();break;
    case 'recover':if(snapshot?.recovery&&await confirm('Vorigen Leiterstand wiederherstellen?','Nur die Leiterpläne werden ersetzt. Deine Wetten bleiben unverändert.')){try{await save(C.document(JSON.parse(snapshot.recovery)),true);}catch(e){error(e.message);}}break;
   }
  });
  window.addEventListener('beforeunload',event=>{if(busy){event.preventDefault();event.returnValue='';}});
  const initialLoad=load();return {refresh:render,prepareBackup:async(requireValid=true)=>{await initialLoad;if(saveTask)await saveTask;if(requireValid&&!isDemo()&&(!ready||problem))throw Error(problem||'Die Leiterpläne sind noch nicht geladen.');return C.document(state());}};
 }
 return {create};
})();
