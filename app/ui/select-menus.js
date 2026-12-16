/* Market inputs support search; native selects remain the value/event model. */
const SelectMenus=(()=>{
  let marketTools=null;
  const entries=new Map();let serial=0,active=null,queued=false,positionFrame=0,started=false,prepareJob=0;
  const reduced=window.matchMedia?.('(prefers-reduced-motion: reduce)');
  const $=tag=>document.createElement(tag);
  const chevron='<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m7 10 5 5 5-5"/></svg>';
  const check='<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m5 12 4 4L19 6"/></svg>';
  function attr(node,name,value){if(value===null){if(node.hasAttribute(name))node.removeAttribute(name);}else if(node.getAttribute(name)!==String(value))node.setAttribute(name,String(value));}
  function text(node,value){if(node.textContent!==value)node.textContent=value;}
  const normalize=value=>String(value).normalize('NFD').replace(/[\u0300-\u036f]/g,'').replace(/ß/g,'ss').toLocaleLowerCase().trim();
  function options(select){return Array.from(select.options,(o,index)=>({index,value:o.value,label:o.label||o.textContent,terms:o.dataset.searchTerms||'',group:o.parentElement?.tagName==='OPTGROUP'?o.parentElement.label:'',disabled:o.disabled||o.parentElement?.disabled===true}));}
  function available(entry){return entry.select.isConnected&&!entry.select.disabled&&!entry.select.closest('.hidden,[hidden],dialog:not([open])')&&!document.body.classList.contains('is-saving');}
  function enable(entry){return entry.items.filter(item=>!item.disabled).map(item=>item.index);}
  const navigable=state=>state.visible.filter(item=>!item.disabled).map(item=>item.index);
  function close({focus=false,instant=false}={}){
    const state=active;if(!state)return;active=null;
    attr(state.entry.button,'aria-expanded','false');attr(state.entry.button,'aria-activedescendant',null);attr(state.entry.button,'aria-controls',null);
    if(state.entry.editable)state.entry.button.value=state.entry.items.find(item=>item.index===state.entry.select.selectedIndex)?.label||'';
    state.menu.classList.add('is-closing');state.menu.inert=true;state.menu.setAttribute('aria-hidden','true');
    const computed=getComputedStyle(state.menu),from={opacity:computed.opacity,transform:computed.transform==='none'?'translateY(0) scale(1)':computed.transform};
    state.openAnimation?.cancel();
    const remove=()=>{try{state.menu.hidePopover?.();}catch{}state.menu.remove();};
    if(!instant&&!reduced?.matches&&state.menu.animate){
      const animation=state.menu.animate([from,{opacity:0,transform:`translateY(${state.above?2:-2}px) scale(.98)`}],{duration:110,easing:'ease-out',fill:'forwards'});
      const timer=setTimeout(remove,160);animation?.finished?.then(()=>{clearTimeout(timer);remove();},()=>{clearTimeout(timer);remove();});
    }else remove();
    if(focus&&state.entry.button.isConnected&&!state.entry.button.disabled)state.entry.button.focus({preventScroll:true});
    queuePreparation();
  }
  function position(){
    if(!active)return;
    const state=active,{button}=state.entry;
    if(!available(state.entry)){close({instant:true});return;}
    const modal=Array.from(document.querySelectorAll('dialog[open]')).at(-1);
    if(modal&&!modal.contains(button)){close({instant:true});return;}
    const rect=button.getBoundingClientRect(),vw=window.visualViewport?.width||innerWidth,vh=window.visualViewport?.height||innerHeight;
    // Test DOMs have no layout. Real windows close a menu whose control left view.
    if((rect.width||rect.height)&&(rect.bottom<0||rect.top>vh||rect.right<0||rect.left>vw)){close({instant:true});return;}
    const width=Math.max(0,Math.min(vw-16,Math.max(rect.width,state.entry.widthHint)));
    const below=vh-rect.bottom-14,above=rect.top-14;
    state.menu.style.width=width+'px';
    const contentHeight=state.menu.scrollHeight;
    state.above=below<Math.min(220,contentHeight||220)&&above>below;
    const room=Math.max(40,Math.min(320,state.above?above:below));
    state.menu.style.maxHeight=room+'px';
    // Border-box height from one content measurement; do not force a second
    // layout between the max-height and position writes.
    const height=Math.min(room,contentHeight+2);
    const left=Math.max(8,Math.min(vw-width-8,rect.left));
    const top=Math.max(8,Math.min(vh-height-8,state.above?rect.top-height-6:rect.bottom+6));
    state.menu.style.left=left+'px';state.menu.style.top=top+'px';state.menu.style.transformOrigin=state.above?'bottom left':'top left';
    state.menu.dataset.side=state.above?'above':'below';
  }
  function queuePosition(){if(!positionFrame)positionFrame=requestAnimationFrame(()=>{positionFrame=0;position();});}
  function highlight(index,{scroll=true}={}){
    if(!active)return;
    const state=active,item=state.visible.find(item=>item.index===index);if(!item||item.disabled)return;
    state.index=index;
    for(const row of state.menu.querySelectorAll('[data-index]'))row.classList.toggle('is-highlighted',Number(row.dataset.index)===index);
    const row=state.menu.querySelector(`[data-index="${index}"]`);if(!row)return;
    attr(state.entry.button,'aria-activedescendant',row.id);
    if(scroll){const r=row.getBoundingClientRect(),m=state.menu.getBoundingClientRect();if(r.top<m.top+6)state.menu.scrollTop-=m.top+6-r.top;else if(r.bottom>m.bottom-6)state.menu.scrollTop+=r.bottom-m.bottom+6;}
  }
  function paint(state){
    state.menu.replaceChildren();
    const tokens=normalize(state.query||'').split(/\s+/).filter(Boolean);
    state.visible=state.entry.items.filter(item=>!tokens.length||tokens.every(token=>normalize(item.label+' '+item.value+' '+item.terms).includes(token)));
    if(tokens.length){const query=normalize(state.query),rank=item=>{const label=normalize(item.label),value=normalize(item.value);return label===query||value===query?0:label.startsWith(query)||value.startsWith(query)?1:tokens.every(t=>normalize(item.label+' '+item.value).includes(t))?2:3;};state.visible.sort((a,b)=>rank(a)-rank(b)||a.index-b.index);}
    const custom=state.entry.editable&&tokens.length&&state.entry.items.find(item=>item.value==='Eigener Wettmarkt'&&!item.disabled);
    if(custom)state.visible.push({index:-2,value:custom.value,label:I18n.t('Als eigenen Wettmarkt erfassen'),group:'',customText:state.query.trim()});
    if(!state.visible.some(item=>!item.disabled&&item.index!==-2)){
      const empty=$('div');empty.className='select-empty';empty.setAttribute('role','status');empty.textContent=I18n.t('Keine passenden Wettmärkte');state.menu.append(empty);
    }
    const tools=state.entry.editable&&marketTools?.(state.entry.select);
    if(tools&&!tokens.length){
      const remaining=new Map(state.visible.map(item=>[item.value,item])),ordered=[];
      for(const [label,values]of [['Favoriten',tools.favorites],['Zuletzt verwendet',tools.recent]])for(const value of values){const item=remaining.get(value);if(item&&!item.disabled){ordered.push({...item,group:label});remaining.delete(value);}}
      state.visible=[...ordered,...remaining.values()];
    }
    let group='';for(const item of state.visible){
      if(!tokens.length&&item.group&&item.group!==group){const title=$('div');title.className='select-group';title.setAttribute('role','presentation');title.setAttribute('aria-hidden','true');title.textContent=I18n.t(item.group);state.menu.append(title);group=item.group;}
      const row=$('div');row.className='select-option';row.id=state.id+'-'+item.index;row.dataset.index=String(item.index);row.setAttribute('role','option');row.setAttribute('aria-selected',String(item.index===state.entry.select.selectedIndex));
      if(item.disabled)row.setAttribute('aria-disabled','true');
      const mark=$('span');mark.className='select-option-check';mark.innerHTML=check;
      const label=$('span');label.className='select-option-text';label.dataset.userText='';label.textContent=item.label;
      if(item.index===-2){row.classList.add('select-custom');const hint=$('small');hint.textContent=item.customText;label.append(hint);}
      row.append(mark,label);
      if(tools&&!item.disabled&&item.index>=0){const star=$('button');star.type='button';star.tabIndex=-1;star.className='market-favorite-toggle';star.dataset.favoriteIndex=String(item.index);const yes=tools.favorites.includes(item.value);star.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="m12 3 2.8 5.7 6.3.9-4.6 4.4 1.1 6.3-5.6-3-5.6 3 1.1-6.3L2.9 9.6l6.3-.9Z"/></svg>';star.setAttribute('aria-pressed',String(yes));star.setAttribute('aria-label',I18n.t(yes?'Aus Favoriten entfernen':'Als Favorit merken')+': '+item.label);star.title=I18n.t(yes?'Aus Favoriten entfernen':'Als Favorit merken')+' · F2';row.append(star);}
      state.menu.append(row);
    }
  }
  function prepare(entry){
    if(entry.prepared||active?.entry===entry||!available(entry)||entry.button.disabled)return;
    const menu=$('div'),id='aurum-select-menu-'+(++serial);menu.className='select-menu';menu.id=id;menu.setAttribute('role','listbox');menu.setAttribute('aria-labelledby',entry.label.id);menu.setAttribute('popover','manual');
    const state={entry,menu,id,index:entry.select.selectedIndex,above:false,typed:'',typedAt:0,query:''};paint(state);
    menu.addEventListener('pointerdown',event=>{if(active===state&&event.target.closest('[role="option"]'))event.preventDefault();});
    menu.addEventListener('pointermove',event=>{const row=event.target.closest('[role="option"]');if(active===state&&row)highlight(Number(row.dataset.index),{scroll:false});});
    menu.addEventListener('click',event=>{const favorite=event.target.closest('[data-favorite-index]');if(favorite&&active===state){event.preventDefault();event.stopPropagation();toggleFavorite(state,Number(favorite.dataset.favoriteIndex));return;}const row=event.target.closest('[role="option"]');if(active===state&&row)choose(Number(row.dataset.index));});
    entry.prepared=state;
  }
  function queuePreparation(){
    if(prepareJob||document.hidden)return;
    const run=deadline=>{
      prepareJob=0;if(!window.document?.documentElement)return;
      const candidates=Array.from(entries.values()).filter(entry=>!entry.prepared&&active?.entry!==entry&&available(entry)&&!entry.button.disabled&&entry.button.getClientRects().length);
      let count=0;
      for(const entry of candidates){
        if(count>=2||count&&deadline?.timeRemaining()<3)break;
        const rect=entry.button.getBoundingClientRect();
        if(rect.bottom<0||rect.top>innerHeight)continue;
        prepare(entry);count++;
      }
      if(candidates.some(entry=>!entry.prepared&&entry.button.getBoundingClientRect().bottom>=0&&entry.button.getBoundingClientRect().top<=innerHeight))queuePreparation();
    };
    prepareJob=window.requestIdleCallback?window.requestIdleCallback(run,{timeout:500}):setTimeout(run,80);
  }
  function toggleFavorite(state,index){const item=state.entry.items.find(item=>item.index===index);if(!item||item.disabled)return;marketTools?.(state.entry.select)?.toggle(item.value);paint(state);highlight(index,{scroll:false});state.entry.button.focus({preventScroll:true});queuePosition();}
  function choose(index){
    const state=active,item=state?.visible.find(item=>item.index===index&&!item.disabled);if(!state||!available(state.entry)||!item)return;
    const select=state.entry.select,custom=index===-2,selectedIndex=custom?state.entry.items.find(item=>item.value==='Eigener Wettmarkt'&&!item.disabled).index:index,changed=select.selectedIndex!==selectedIndex;
    close({focus:true});
    if(changed){select.selectedIndex=selectedIndex;sync(state.entry);select.dispatchEvent(new Event('input',{bubbles:true}));select.dispatchEvent(new Event('change',{bubbles:true}));}
    if(custom)document.dispatchEvent(new CustomEvent('aurum-custom-market',{detail:{selectId:select.id,text:item.customText}}));
    refresh();
    const replacement=document.getElementById(select.id+'-control');if(!custom&&replacement&&available(entries.get(document.getElementById(select.id))||state.entry))replacement.focus({preventScroll:true});
  }
  function open(entry,{toggle=true}={}){
    if(!available(entry)||entry.button.disabled)return;
    if(active?.entry===entry){if(toggle)close({focus:true});return;}
    document.dispatchEvent(new CustomEvent('aurum-overlay-opening',{detail:{owner:'select'}}));close({instant:true});sync(entry);
    prepare(entry);const state=entry.prepared;if(!state)return;entry.prepared=null;
    const {menu,id}=state;active=state;state.index=entry.select.selectedIndex;
    for(const row of menu.querySelectorAll('[data-index]'))attr(row,'aria-selected',String(Number(row.dataset.index)===entry.select.selectedIndex));
    (entry.select.closest('dialog[open]')||document.body).append(menu);
    try{if(menu.showPopover)menu.showPopover();else menu.removeAttribute('popover');}catch{menu.removeAttribute('popover');}
    attr(entry.button,'aria-expanded','true');attr(entry.button,'aria-controls',id);
    position();if(active!==state)return;
    const enabled=enable(entry);if(!enabled.includes(state.index))state.index=enabled[0]??-1;
    highlight(state.index);entry.button.focus({preventScroll:true});if(entry.editable)entry.button.select();
    if(!reduced?.matches)state.openAnimation=menu.animate?.([{opacity:0,transform:`translateY(${state.above?4:-4}px) scale(.965)`},{opacity:1,transform:'translateY(0) scale(1)'}],{duration:185,easing:'cubic-bezier(.16,1,.3,1)'});
  }
  function key(entry,event){
    if(event.key==='F2'&&entry.editable&&active?.entry===entry){event.preventDefault();toggleFavorite(active,active.index);return;}
    if(event.isComposing||event.altKey||event.ctrlKey||event.metaKey||!available(entry))return;
    const navigation=(entry.editable?['ArrowDown','ArrowUp','PageDown','PageUp']:['ArrowDown','ArrowUp','Home','End','PageDown','PageUp']).includes(event.key);
    const commit=event.key==='Enter'||!entry.editable&&event.key===' ';
    const printable=event.key.length===1&&!commit;
    if(entry.editable&&!navigation&&!commit)return;
    if(!navigation&&!commit&&!printable)return;
    event.preventDefault();
    const wasOpen=active?.entry===entry;
    if(!wasOpen){open(entry);if(!active)return;}
    const ids=navigable(active),at=ids.indexOf(active.index);
    if(commit){if(wasOpen)choose(active.index);return;}
    if(printable){
      const now=performance.now();active.typed=(now-active.typedAt<650?active.typed:'')+event.key.toLocaleLowerCase();active.typedAt=now;
      const query=Array.from(active.typed).every(c=>c===active.typed[0])?active.typed[0]:active.typed;
      const start=query.length===1?at+1:at;
      for(let offset=0;offset<ids.length;offset++){const index=ids[(Math.max(0,start)+offset)%ids.length],item=entry.items[index];if(item.label.toLocaleLowerCase().startsWith(query)){highlight(index);break;}}
      return;
    }
    if(event.key==='Home')highlight(ids[0]);else if(event.key==='End')highlight(ids.at(-1));
    else if(wasOpen||event.key.startsWith('Page'))highlight(ids[Math.max(0,Math.min(ids.length-1,at+(event.key==='ArrowUp'?-1:event.key==='PageUp'?-5:event.key==='PageDown'?5:1)))]);
  }
  function sync(entry){
    const {select,button}=entry;entry.items=options(select);
    const signature=JSON.stringify(entry.items),changed=signature!==entry.signature;entry.signature=signature;
    if(changed){entry.prepared=null;entry.widthHint=Math.min(360,Math.max(180,Math.max(0,...entry.items.map(item=>item.label.length))*6.6+54));}
    const chosen=select.options[select.selectedIndex],selectedLabel=chosen?.label||chosen?.textContent||I18n.t('Bitte wählen');
    if(entry.editable){if(active?.entry!==entry)entry.button.value=selectedLabel;entry.button.placeholder=I18n.t('Wettmarkt suchen oder eingeben');entry.toggle.disabled=select.disabled;attr(entry.toggle,'aria-label',I18n.t('Wettmärkte anzeigen'));}
    else text(entry.value,selectedLabel);
    const label=select.getAttribute('aria-label')||Array.from(select.labels||[],l=>l.textContent.trim()).join(' ')||I18n.t('Auswahl');text(entry.label,label);
    const disabled=select.disabled||!enable(entry).length;if(button.disabled!==disabled)button.disabled=disabled;
    attr(button,'aria-describedby',select.getAttribute('aria-describedby'));attr(button,'aria-invalid',select.getAttribute('aria-invalid'));attr(button,'aria-required',select.required?'true':null);
    const hidden=select.hidden||select.classList.contains('hidden');if(entry.wrapper.hidden!==hidden)entry.wrapper.hidden=hidden;
    if(active?.entry===entry){if(!available(entry)||disabled){close({instant:true});return;}if(changed){paint(active);const ids=navigable(active);highlight(ids.includes(active.index)?active.index:ids[0]);}else for(const row of active.menu.querySelectorAll('[data-index]'))attr(row,'aria-selected',String(Number(row.dataset.index)===select.selectedIndex));}
  }
  function enhance(select){
    const editable=select.hasAttribute('data-searchable'),wrapper=$('span'),button=$(editable?'input':'button'),value=$('span'),label=$('span'),arrow=$('span'),toggle=editable?$('button'):null;
    if(!select.id)select.id='aurum-select-'+(++serial);
    wrapper.className='select-field';wrapper.dataset.selectId=select.id;
    button.className='select-trigger';button.type=editable?'text':'button';button.id=select.id+'-control';button.setAttribute('role','combobox');button.setAttribute('aria-haspopup','listbox');button.setAttribute('aria-expanded','false');button.dataset.userText='';
    value.className='select-trigger-value';value.id='aurum-select-value-'+select.id;label.className='sr-only';label.id='aurum-select-label-'+select.id;label.dataset.userText='';
    arrow.className='select-trigger-arrow';arrow.innerHTML=chevron;
    button.setAttribute('aria-labelledby',label.id+(editable?'':' '+value.id));if(!editable)button.append(value,arrow);
    select.before(wrapper);wrapper.append(select,label,button);select.classList.add('select-native');select.tabIndex=-1;select.setAttribute('aria-hidden','true');
    const entry={select,wrapper,button,value,label,editable,toggle,signature:'',items:[]};entries.set(select,entry);
    if(editable){
      wrapper.classList.add('select-search-field');button.autocomplete='off';button.spellcheck=false;button.maxLength=180;button.setAttribute('aria-autocomplete','list');
      toggle.type='button';toggle.className='select-search-toggle';toggle.tabIndex=-1;toggle.append(arrow);wrapper.append(toggle);
      toggle.addEventListener('pointerdown',event=>event.preventDefault());toggle.addEventListener('click',()=>open(entry));
      button.addEventListener('input',()=>{const query=button.value;if(active?.entry!==entry)open(entry,{toggle:false});if(active?.entry!==entry)return;button.value=query;active.query=query;paint(active);active.index=-1;attr(button,'aria-activedescendant',null);highlight(navigable(active)[0]);queuePosition();});
    }
    button.addEventListener('click',()=>open(entry,{toggle:!editable}));button.addEventListener('keydown',event=>key(entry,event));
    button.addEventListener('pointerenter',()=>prepare(entry));button.addEventListener('focus',()=>prepare(entry));
    select.addEventListener('focus',()=>button.focus({preventScroll:true}));
    select.addEventListener('click',event=>{event.preventDefault();open(entry);});
    select.addEventListener('change',()=>sync(entry));select.addEventListener('input',()=>sync(entry));sync(entry);
  }
  function refresh(){
    if(!window.document?.documentElement)return;started=true;
    for(const [select,entry]of entries)if(!select.isConnected){if(active?.entry===entry)close({instant:true});entries.delete(select);}
    for(const select of document.querySelectorAll('select:not([multiple])'))if(!entries.has(select)&&select.size<=1&&!select.hidden&&!select.classList.contains('hidden'))enhance(select);
    for(const entry of entries.values())sync(entry);
    if(active)queuePosition();
    queuePreparation();
  }
  function schedule(){if(!window.document?.documentElement)return;if(!queued){queued=true;queueMicrotask(()=>{queued=false;refresh();});}}
  new MutationObserver(records=>{if(!started)return;if(records.some(record=>{const changed=[...record.addedNodes,...record.removedNodes];if(record.type==='childList'&&changed.length&&changed.every(node=>node.nodeType===1&&node.matches('.select-menu')))return false;const node=record.target.nodeType===1?record.target:record.target.parentElement;if(!node)return true;if(node.closest('.select-menu,.stat-value-previous'))return false;if(node.closest('.select-field')&&!node.closest('select'))return false;return true;}))schedule();}).observe(document.body,{subtree:true,childList:true,characterData:true,attributes:true,attributeFilter:['disabled','selected','value','label','class','hidden','open','aria-label','aria-describedby','aria-invalid']});
  document.addEventListener('pointerdown',event=>{if(active&&!active.entry.wrapper.contains(event.target)&&!active.menu.contains(event.target))close();},true);
  document.addEventListener('focusin',event=>{if(active&&!active.entry.wrapper.contains(event.target)&&!active.menu.contains(event.target))close();});
  document.addEventListener('keydown',event=>{if(!active)return;if(event.key==='Escape'){event.preventDefault();event.stopImmediatePropagation();close({focus:true});}else if(event.key==='Tab'){
      const state=active;if(!state.entry.editable||!state.query.trim()){close();return;}
      event.preventDefault();const id=state.entry.button.id,back=event.shiftKey;
      if(navigable(state).includes(state.index))choose(state.index);else close();
      const anchor=document.getElementById(id),scope=anchor?.closest('dialog[open]')||document;
      const nodes=Array.from(scope.querySelectorAll('button,input,select,textarea,a[href]')).filter(n=>!n.disabled&&n.tabIndex>=0&&!n.closest('.hidden,[hidden],dialog:not([open])')&&n.getClientRects().length);
      const index=nodes.indexOf(anchor),next=nodes[index+(back?-1:1)];next?.focus({preventScroll:true});
    }},true);
  document.addEventListener('scroll',event=>{if(active&&!active.menu.contains(event.target))queuePosition();else if(!active)queuePreparation();},true);
  document.addEventListener('close',event=>{if(active&&event.target.contains?.(active.entry.button))close({instant:true});},true);
  document.addEventListener('aurum-overlay-opening',event=>{if(event.detail?.owner!=='select')close({instant:true});});
  document.addEventListener('reset',()=>queueMicrotask(refresh));window.addEventListener('blur',()=>close({instant:true}));window.addEventListener('resize',queuePosition);window.visualViewport?.addEventListener('resize',queuePosition);
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)queuePreparation();});
  document.addEventListener('aurum-market-tools-changed',()=>{for(const entry of entries.values())entry.prepared=null;});
  return {refresh,close,setMarketTools:provider=>{marketTools=provider;for(const entry of entries.values())entry.prepared=null;}};
})();
