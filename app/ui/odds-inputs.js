/* Display proxies keep the editor and all persistence paths in decimal odds. */
const AurumOddsInputs=(()=>{
 const records=new WeakMap();let updating=false;
 const attr=(n,k,v)=>{if(n.getAttribute(k)!==v)n.setAttribute(k,v);};
 function refresh(){if(updating||typeof document==='undefined'||!document?.documentElement)return;updating=true;try{
  const us=I18n.oddsFormat==='american';
  for(const source of document.querySelectorAll('input[id*=odds],input[data-leg-field="odds"]')){
   if(source.dataset.oddsProxy!==undefined)continue;let r=records.get(source);if(!r&&!us)continue;
   if(!r){const proxy=document.createElement('input');proxy.type='text';proxy.inputMode='text';proxy.maxLength=20;proxy.id=source.id+'-american';proxy.dataset.oddsProxy='';proxy.autocomplete='off';proxy.placeholder='−110 / +150';source.after(proxy);r={proxy,type:source.type,labels:Array.from(source.labels||[])};records.set(source,r);
    for(const name of ['input','change'])proxy.addEventListener(name,e=>{e.stopPropagation();const value=AurumOdds.parse(proxy.value,'american');source.value=proxy.value.trim()===''?'':value===null?'US!'+proxy.value:value;attr(proxy,'aria-invalid',String(value===null&&!!proxy.value.trim()));source.dispatchEvent(new Event(name,{bubbles:true}));});
   }
   if(!us&&source.value.startsWith('US!'))source.value=source.value.slice(3);
   for(const label of r.labels){const target=us?r.proxy.id:source.id;if(label.htmlFor!==target)label.htmlFor=target;}
   const type=us?'hidden':r.type;if(source.type!==type)source.type=type;
   if(r.proxy.classList.contains('hidden')===us)r.proxy.classList.toggle('hidden',!us);
   if(r.proxy.disabled!==source.disabled)r.proxy.disabled=source.disabled;
   if(r.proxy.readOnly!==source.readOnly)r.proxy.readOnly=source.readOnly;
   attr(r.proxy,'aria-label',I18n.t('Amerikanische Quote'));attr(r.proxy,'aria-invalid',source.getAttribute('aria-invalid')||String(source.value.startsWith('US!')));
   if(source.getAttribute('aria-describedby'))attr(r.proxy,'aria-describedby',source.getAttribute('aria-describedby'));
   if(document.activeElement!==r.proxy){const value=source.value.startsWith('US!')?source.value.slice(3):source.value?AurumOdds.format(source.value,'american').replace('−','-'):'';if(r.proxy.value!==value)r.proxy.value=value;}
  }
 }finally{updating=false;}}
 function focus(source){const r=records.get(source);return I18n.oddsFormat==='american'&&r?r.proxy:source;}
 return {refresh,focus};
})();
