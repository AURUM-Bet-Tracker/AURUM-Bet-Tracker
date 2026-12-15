/* Selectable presentation only; storage acknowledgement precedes the transition. */
const DesignThemes=(()=>{
 let lastFrame='',frameRequest=0;
 function apply(prefs,native){
  const id=Core.designThemes.some(x=>x.id===prefs.designTheme)?prefs.designTheme:'classic';
  document.documentElement.dataset.designTheme=id;
  document.querySelectorAll('[data-design-choice]').forEach(button=>{button.setAttribute('aria-pressed',String(button.dataset.designChoice===id));button.setAttribute('aria-label',I18n.t(Core.designThemes.find(t=>t.id===button.dataset.designChoice)?.label||button.dataset.designChoice));});
  if(native?.setAppearance&&lastFrame!==id){lastFrame=id;const request=++frameRequest;Promise.resolve(native.setAppearance(id)).catch(()=>{if(request===frameRequest)lastFrame=''});}
 }
 async function transition(update){
  if(!document.startViewTransition||document.hidden||window.matchMedia?.('(prefers-reduced-motion: reduce)').matches)return update();
  const root=document.documentElement;let task;
  const once=()=>task||(task=Promise.resolve().then(update));
  root.classList.add('theme-transitioning');
  try{
   const view=document.startViewTransition(once);
   // A hidden window or unsupported snapshot may skip animation. The saved
   // change still renders exactly once, and animation rejection is handled.
   view.ready.catch(()=>{});
   await view.updateCallbackDone;
   await view.finished.catch(()=>{});
  }catch{await once();}
  finally{root.classList.remove('theme-transitioning');}
 }
 function create({getState,save}){
  const switcher=document.querySelector('.design-theme-switcher');if(!switcher)return;
  async function choose(id){
   const prefs=getState(),current=prefs.designTheme||'classic',next=Core.designThemes.find(x=>x.id===id);
   if(!next||id===current||switcher.getAttribute('aria-busy')==='true')return;
   const accents={...(prefs.designAccents||{}),[current]:prefs.accent||'gold'},accent=accents[id]||next.accent;
   switcher.setAttribute('aria-busy','true');for(const b of switcher.querySelectorAll('button'))b.disabled=true;
   try{if(id==='court'&&document.fonts)await document.fonts.load('600 16px "AURUM Card"').catch(()=>{});await save({...prefs,designTheme:id,designAccents:accents,accent});}
   finally{switcher.setAttribute('aria-busy','false');for(const b of switcher.querySelectorAll('button'))b.disabled=false;}
  }
  switcher.addEventListener('click',event=>{const button=event.target.closest('[data-design-choice]');if(button)choose(button.dataset.designChoice);});
  switcher.addEventListener('keydown',event=>{const buttons=[...switcher.querySelectorAll('button')],i=buttons.indexOf(event.target);if(i<0||!['ArrowLeft','ArrowRight','Home','End'].includes(event.key))return;event.preventDefault();const n=event.key==='Home'?0:event.key==='End'?buttons.length-1:(i+(event.key==='ArrowRight'?1:-1)+buttons.length)%buttons.length;buttons[n].focus({preventScroll:true});});
 }
 return {apply,create,transition};
})();
