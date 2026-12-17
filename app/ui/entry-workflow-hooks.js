  // Scoped entry helpers; these functions share the editor's existing model.
  const entryDraftFields=['bet-id','bet-type','bet-date','bet-sport','bet-event','bet-home-team','bet-away-team','bet-selection','bet-market','bet-pick','bet-side','bet-line','bet-odds','bet-stake','bet-status','bet-profit-override','bet-profit-input-mode','bet-settlement-reason','combo-rest-odds','combo-odds-mode','combo-settlement'];
  function cleanSubject(d){return {kind:d?.kind||'match',home:d?.home||'',away:d?.away||'',player:d?.player||'',dirty:!!d?.dirty,...(d?.marketDrafts?{marketDrafts:Object.fromEntries(Object.entries(d.marketDrafts).map(([k,v])=>[k,{market:v.market||'',choice:v.choice||'',line:v.line||'',side:v.side||'none'}]))}:{})};}
  function draftSignature(d){return JSON.stringify(d?{...d,savedAt:''}:null);}
  function captureEntryDraft(force=false){
    if(!eventDraft||!force&&$('bet-editor').classList.contains('hidden'))return undefined;
    const fields=Object.fromEntries(entryDraftFields.map(name=>[name,$(name).value]));
    const d={savedAt:new Date().toISOString(),newID:editorNewId,source:editorSource?JSON.stringify(editorSource):'',fields,profitCustom:$('bet-profit-custom').checked,eventDraft:cleanSubject(eventDraft),legs:editorLegs.map(l=>({id:l.id,event:l.event||'',choice:l.choice||'',sport:l.sport,market:l.market,side:l.side,line:String(l.line||''),odds:String(l.odds||''),status:l.status,selection:l.selection||'',selectionDirty:!!l.selectionDirty,eventDraft:cleanSubject(l.eventDraft)})),comboName:comboNameDraft,selectionDirty:editorSelectionDirty,sportDirty:editorSportDirty};
    return !force&&draftSignature(d)===editorBaseline?null:d;
  }
  function restoreEntryDraft(d){
    openBet(d.fields['bet-id']||undefined);
    if(!d.fields['bet-id']&&d.source)editorSource=Core.validateBet(JSON.parse(d.source));
    editorNewId=d.newID||editorNewId;
    eventDraft={...eventDraft,...d.eventDraft};editorLegs=d.legs.map(l=>{const before=editorSource?.type==='combo'?editorSource.legs.find(x=>x.id===l.id):null;return {...l,eventDraft:{...initEventDraft(before),...l.eventDraft}};});
    comboNameDraft=d.comboName;editorSelectionDirty=d.selectionDirty;editorSportDirty=d.sportDirty;
    for(const name of entryDraftFields)if(!['bet-market','bet-type'].includes(name))$(name).value=d.fields[name]??({'bet-profit-input-mode':'net','bet-settlement-reason':'adjustment'}[name]||'');
    configureMarkets($('bet-sport').value,d.fields['bet-market'],!!editorSource);
    $('bet-market').value=d.fields['bet-market'];$('bet-profit-custom').checked=!!d.profitCustom;
    renderLegs();setEditorType(d.fields['bet-type']);
    // Rule setup must not replace an unfinished pick/line or a signed amount.
    for(const name of ['bet-pick','bet-line','bet-side','bet-odds','bet-stake','bet-profit-override'])$(name).value=d.fields[name]??({'bet-profit-input-mode':'net','bet-settlement-reason':'adjustment'}[name]||'');
    $('bet-status').value=d.fields['bet-status']||'pending';lastProfitMode=$('bet-profit-input-mode').value||'net';structuredSelection();preview();DateFields.refresh();SelectMenus.refresh();refreshEntryKeyboard();
    clearEntryErrors();focusEntrySubject();toast('Entwurf fortgesetzt.');
  }
  function focusEntrySubject(){const target=$('bet-type').value==='combo'?$('bet-event'):eventDraft.kind==='match'?$('bet-home-team'):$('bet-event');target.focus({preventScroll:true});}
  function openNextEntry(b){
    openBet();$('bet-date').value=b.date;
    const sample=b.type==='combo'?b.legs[0]:b,parts=Core.eventParts(sample);
    $('bet-sport').value=editableSport(sample.sport);eventDraft=initEventDraft(null);eventDraft.kind=parts.kind;eventDraft.dirty=true;
    configureMarkets($('bet-sport').value,sample.market);applyMarketRules(true);
    if(b.type==='combo'){
      editorLegs=b.legs.slice(0,2).map(l=>{const fresh=blankLeg();fresh.sport=editableSport(l.sport);fresh.eventDraft.kind=Core.eventParts(l).kind;fresh.market=Core.marketForSport(fresh.sport,l.market,fresh.eventDraft.kind);fresh.side=Core.marketRule(fresh.market).choice?'none':'over';fresh.selection=draftSelection(fresh);return fresh;});
    }
    $('bet-profit-custom').checked=false;$('bet-profit-override').value='';$('bet-status').value='pending';$('bet-odds').value='';renderLegs();setEditorType(b.type==='combo'?'combo':'single');structuredSelection();preview();DateFields.refresh();SelectMenus.refresh();
    editorBaseline=draftSignature(captureEntryDraft(true));$('bet-editor-title').focus({preventScroll:true});
  }
  function entryFieldError(message,field){const error=new Error(message);error.field=field;return error;}
  function legProblem(leg){
    try{
      const existing=editorSource?.type==='combo'&&editorSource.legs.find(item=>item.id===leg.id);
      if((!existing||leg.selectionDirty)&&!marketsFor(leg.sport,marketKind(leg.eventDraft)).includes(leg.market))throw entryFieldError('Bitte einen passenden Wettmarkt auswählen.','market');
      const rule=Core.marketRule(leg.market);
      if(rule.line&&!String(leg.line).trim())throw entryFieldError('Bitte eine Linie für diesen Wettmarkt eingeben.','line');
      if(rule.choice&&(!existing||leg.selectionDirty)&&!Core.validMarketChoice(leg.market,Core.chosenTip({...leg,selection:draftSelection(leg)})))throw entryFieldError('Bitte die passende Auswahl eintragen.','selection');
      Core.validateLeg({...legFromDraft(leg),line:String(leg.line).replace(',','.'),selection:draftSelection(leg)});return null;
    }catch(error){error.legId=leg.id;return error;}
  }
  function legIssue(leg){return legProblem(leg)?.message||'';}
  let markedEntryError=null;
  const entryErrorDescriptions=new Map();
  function errorFieldId(error){
    if(!error?.field)return '';
    if(error.legId){const field={selection:'choice',kind:'kind'}[error.field]||error.field;return 'leg-'+error.legId+'-'+field;}
    return {date:'bet-date',home:'bet-home-team',away:'bet-away-team',event:'bet-event',selection:'bet-pick',sport:'bet-sport',market:'bet-market',line:'bet-line',odds:'bet-odds',stake:'bet-stake',side:'bet-side',status:'bet-status',profit:'bet-profit-override',restOdds:'combo-rest-odds',kind:'event-kind-label'}[error.field]||'';
  }
  function fieldProxy(id){
    const source=$(id);if(!source)return null;if(source.id.includes('odds'))return AurumOddsInputs.focus(source);
    if(id==='bet-status')return $('bet-form').querySelector('.result-options');
    if(id==='bet-side')return $('bet-form').querySelector('.side-options');
    if(id==='bet-pick'&&!$('bet-choice-controls').classList.contains('hidden'))return $('bet-choice-controls');
    if(id==='event-kind-label')return $('bet-form').querySelector('.event-kind-options');
    return $(id+'-control')||source;
  }
  function clearEntryErrors(){
    for(const [node,original]of entryErrorDescriptions){node.removeAttribute('aria-invalid');node.classList.remove('entry-invalid-control');if(original===null)node.removeAttribute('aria-describedby');else node.setAttribute('aria-describedby',original);}
    entryErrorDescriptions.clear();markedEntryError=null;
    $('bet-editor').querySelectorAll('.entry-field-error').forEach(node=>node.remove());
    SelectMenus.refresh();DateFields.refresh();
  }
  function markEntryErrors(error,{focus=true}={}){
    const id=errorFieldId(error),source=$(id),proxy=fieldProxy(id);if(!source||!proxy)return false;
    if(source.value?.startsWith('US!'))error.message='Bitte eine gültige amerikanische Quote eingeben, z. B. −110 oder +150.';markedEntryError=error;const messageId=id+'-error';
    const note=document.createElement('p');note.id=messageId;note.className='entry-field-error';note.setAttribute('role','alert');note.textContent=I18n.t(error.message);
    const host=proxy.closest('.select-field,.date-field')||proxy;host.after(note);
    for(const node of new Set([source,proxy])){entryErrorDescriptions.set(node,node.getAttribute('aria-describedby'));node.setAttribute('aria-invalid','true');node.classList.add('entry-invalid-control');node.setAttribute('aria-describedby',[node.getAttribute('aria-describedby'),messageId].filter(Boolean).join(' '));}
    SelectMenus.refresh();DateFields.refresh();
    if(focus){proxy.scrollIntoView?.({behavior:scrollBehavior(),block:'nearest'});(proxy.matches('input,button,select')?proxy:proxy.querySelector('button:not(:disabled),input:not(:disabled)'))?.focus({preventScroll:true});}
    return true;
  }
  function refreshEntryError(){
    if(!window.document?.documentElement||!markedEntryError)return;
    const previous=markedEntryError,oldId=errorFieldId(previous);let issue=null;
    try{if(previous.legId){const leg=editorLegs.find(l=>l.id===previous.legId);issue=leg?legProblem(leg):null;}else if($('bet-type').value==='combo')comboFromEditor();else singleFromEditor();}catch(error){issue=error;}
    clearEntryErrors();
    // Corrected fields clear immediately. Another field is shown on the next save.
    if(issue&&errorFieldId(issue)===oldId)markEntryErrors(issue,{focus:false});
    else $('form-error').textContent='';
  }
  function focusLeg(legId){const card=$('combo-legs').querySelector(`[data-leg-id="${legId}"]`);if(!card)return;const field=card.querySelector('.leg-teams:not(.hidden) input,.leg-event:not(.hidden) input');field?.focus({preventScroll:true});card.scrollIntoView?.({behavior:scrollBehavior(),block:'nearest'});}
  function refreshEntryKeyboard(){
    if(!window.document?.documentElement)return;
    for(const group of $('bet-form').querySelectorAll('.segmented,.stake-presets')){
      const buttons=Array.from(group.querySelectorAll('button')).filter(b=>!b.disabled),selected=buttons.find(b=>b.getAttribute('aria-pressed')==='true')||buttons.find(b=>b===document.activeElement)||buttons[0];
      for(const b of buttons)b.tabIndex=b===selected?0:-1;
    }
  }
  $('bet-form').addEventListener('keydown',event=>{
    const group=event.target.closest('.segmented,.stake-presets');
    if(group&&event.target.matches('button')&&['ArrowLeft','ArrowRight','Home','End'].includes(event.key)){
      event.preventDefault();const buttons=Array.from(group.querySelectorAll('button')).filter(b=>!b.disabled),at=buttons.indexOf(event.target),n=event.key==='Home'?0:event.key==='End'?buttons.length-1:(at+(event.key==='ArrowLeft'?-1:1)+buttons.length)%buttons.length;buttons[n]?.click();buttons[n]?.focus({preventScroll:true});refreshEntryKeyboard();return;
    }
    if(event.ctrlKey&&event.shiftKey&&event.key==='Enter'&&$('bet-type').value==='combo'){
      event.preventDefault();$('combo-editor').querySelector('[data-action=leg-add]').click();
    }
  });
  for(const name of ['input','change','click'])$('bet-form').addEventListener(name,()=>queueMicrotask(refreshEntryError));
  $('bet-form').addEventListener('click',()=>queueMicrotask(refreshEntryKeyboard));

