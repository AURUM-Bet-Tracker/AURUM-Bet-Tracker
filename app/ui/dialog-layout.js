/* Only a genuine backdrop click dismisses these read-only/settings dialogs.
   Trigger their existing close controls so focus/scroll cleanup stays identical. */
(()=>{
 for(const [id,closeSelector] of [['settings-dialog','[data-close="settings-dialog"]'],['profit-chart-dialog','[data-action="profit-close"]'],['studio-dialog','[data-studio-action="close"]'],['statistics-dialog','[data-statistics="close"]']]){
  const dialog=document.getElementById(id);if(!dialog)continue;let gesture=null;
  const outside=e=>{const r=dialog.getBoundingClientRect();return e.clientX<r.left||e.clientX>r.right||e.clientY<r.top||e.clientY>r.bottom;};
  function blocked(){
   if(!dialog.open||document.body.classList.contains('is-saving'))return true;
   if(id==='studio-dialog'&&document.getElementById('studio-export')?.getAttribute('aria-busy')==='true')return true;
   if([...document.querySelectorAll('dialog[open]')].some(node=>node!==dialog))return true;
   try{if(document.querySelector('[popover]:popover-open:not(.is-closing)'))return true;}catch{}
   return !!document.querySelector('.select-menu:not(.is-closing),.date-picker:not(.is-closing),.context-menu:not(.is-closing)');
  }
  window.addEventListener('pointerdown',e=>{gesture=e.button===0&&!blocked()&&e.target===dialog&&outside(e)?{id:e.pointerId,x:e.clientX,y:e.clientY,up:false}:null;},true);
  window.addEventListener('pointerup',e=>{if(gesture)gesture.up=e.pointerId===gesture.id&&e.target===dialog&&outside(e)&&Math.hypot(e.clientX-gesture.x,e.clientY-gesture.y)<8;},true);
  window.addEventListener('pointercancel',()=>{gesture=null;},true);
  dialog.addEventListener('click',e=>{const dismiss=gesture?.up&&e.target===dialog&&outside(e)&&!blocked();gesture=null;if(dismiss){e.preventDefault();dialog.querySelector(closeSelector)?.click();}});
  dialog.addEventListener('close',()=>{gesture=null;});
 }
})();
