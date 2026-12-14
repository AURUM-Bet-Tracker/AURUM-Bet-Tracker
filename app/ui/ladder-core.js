/* Independent planning arithmetic. Never reads or creates journal bets. */
const AurumLadderCore=(()=>{
 const MAX=1000000000000,MAX_STAGES=80,MAX_PLANS=20;
 const fail=s=>{throw Error(s);};
 const integer=(n,min,max)=>Number.isSafeInteger(n)&&n>=min&&n<=max;
 function decimal(s,places=4){s=String(s).trim().replace(',','.');if(s.length>24||!new RegExp('^\\d+(?:\\.\\d{1,'+places+'})?$').test(s))return null;const [a,b='']=s.split('.');return {numerator:BigInt(a+b.padEnd(places,'0')),denominator:10n**BigInt(places),text:s};}
 function cents(s){const d=decimal(s,2);if(!d)return null;const n=Number(d.numerator);return integer(n,1,MAX)?n:null;}
 const amount=(n,factor)=>Number(BigInt(n)*BigInt(factor)/1000n);
 function quote(value){const q=decimal(value);if(!q||q.text.length>20||q.numerator*100n<101n*q.denominator||q.numerator>10n*q.denominator)fail('Bitte eine Quote von 1,01 bis 10 eingeben.');return q;}
 function preset(startCents=500,variant='1.50'){
  return {variant,odds:variant,startCents,goalCents:amount(startCents,100200),checkpoints:[[5060,1000],[9134,1000],[27450,1450],[39000,3000],[54000,4000],[75000,8200]].map(([at,take])=>({atCents:amount(startCents,at),takeCents:amount(startCents,take)}))};
 }
 function config(input){
  if(!input||!['1.30','1.50'].includes(input.variant))fail('Bitte eine Leiter-Variante wählen.');
  if(!integer(input.startCents,1,100000000)||!integer(input.goalCents,input.startCents+1,MAX))fail('Bitte gültige Start- und Zielbeträge eingeben.');
  const q=quote(input.odds);
  const values=input.stageOdds===undefined?[]:input.stageOdds;
  if(!Array.isArray(values)||values.length>MAX_STAGES)fail('Ungültige Einzelquoten.');
  const stageOdds=values.map(x=>{if(!x||!integer(x.stage,1,MAX_STAGES))fail('Ungültige Einzelquoten.');return {stage:x.stage,odds:quote(x.odds).text};}).sort((a,b)=>a.stage-b.stage);
  if(new Set(stageOdds.map(x=>x.stage)).size!==stageOdds.length)fail('Jede Stufe darf nur eine eigene Quote haben.');
  if(!Array.isArray(input.checkpoints)||input.checkpoints.length>20)fail('Maximal 20 Checkpoints sind möglich.');
  const checkpoints=input.checkpoints.map(c=>{
   if(!c||!integer(c.atCents,1,input.goalCents-1)||!integer(c.takeCents,1,c.atCents))fail('Checkpoint-Beträge müssen positiv sein und unter dem Ziel liegen.');
   return {atCents:c.atCents,takeCents:c.takeCents};
  }).sort((a,b)=>a.atCents-b.atCents);
  if(new Set(checkpoints.map(c=>c.atCents)).size!==checkpoints.length)fail('Jeder Checkpoint braucht einen eigenen Schwellenbetrag.');
  return {variant:input.variant,odds:q.text,startCents:input.startCents,goalCents:input.goalCents,checkpoints,stageOdds};
 }
 function project(input){
  const c=config(input),overrides=new Map(c.stageOdds.map(x=>[x.stage,x.odds]));let stake=c.startCents,bank=0,index=0;const rows=[];
  for(let stage=1;stage<=MAX_STAGES;stage++){
   const odds=overrides.get(stage)||c.odds,q=decimal(odds);
   const raw=BigInt(stake)*q.numerator/q.denominator;if(raw>BigInt(MAX))fail('Der geplante Betrag ist zu groß. Bitte das Ziel verkleinern.');
   const payout=Number(raw),crossed=[];let take=0;
   while(index<c.checkpoints.length&&payout>=c.checkpoints[index].atCents){take+=c.checkpoints[index].takeCents;crossed.push(index++);}
   if(take>=payout)fail('Die Sicherungen lassen keinen Betrag für die nächste Stufe übrig.');
   bank+=take;const next=payout-take,finish=next>=c.goalCents&&index===c.checkpoints.length;
   rows.push({stage,odds,customOdds:overrides.has(stage),stakeCents:stake,payoutCents:payout,takeCents:take,nextCents:next,bankCents:bank,checkpoints:crossed,finish});
   if(finish)return rows;
   if(next<=stake&&!take&&payout===stake&&!c.stageOdds.some(x=>x.stage>stage))fail('Mit dieser Quote wächst der Betrag nach Cent-Rundung nicht.');
   stake=next;
  }
  fail('Dieser Plan benötigt mehr als 80 Stufen. Bitte das Ziel verkleinern.');
 }
 function plan(input){
  const c=config(input);
  if(typeof input.id!=='string'||!/^[a-zA-Z0-9_-]{1,80}$/.test(input.id))fail('Ungültige Leiter-ID.');
  if(typeof input.name!=='string'||!input.name.trim()||input.name.trim().length>60)fail('Bitte einen Namen mit höchstens 60 Zeichen eingeben.');
  const rows=project(c);if(!integer(input.completed,0,rows.length))fail('Ungültiger Leiterfortschritt.');
  if(c.stageOdds.some(x=>x.stage>rows.length))fail('Einzelquoten liegen außerhalb des Leiterplans.');
  return {id:input.id,name:input.name.trim(),...c,completed:input.completed};
 }
 function rebuild(input){const rows=project(input);if(input.completed>rows.length)fail('Die Änderung würde bereits abgehakte Stufen entfernen. Nimm zuerst die letzten Stufen zurück.');const stageOdds=(input.stageOdds||[]).filter(x=>x.stage<=rows.length);return {plan:plan({...input,stageOdds}),removed:(input.stageOdds||[]).length-stageOdds.length};}
 function updateStage(input,stage,value){const p=plan(input);if(!integer(stage,1,project(p).length))fail('Ungültige Stufe.');const q=quote(value),base=quote(p.odds),stageOdds=p.stageOdds.filter(x=>x.stage!==stage);if(q.numerator!==base.numerator)stageOdds.push({stage,odds:q.text});return rebuild({...p,stageOdds});}
 function document(input){
  if(!input||input.app!=='AURUM.Leiter'||![1,2].includes(input.version)||!Array.isArray(input.ladders)||input.ladders.length>MAX_PLANS)fail('Dies ist keine unterstützte Leiter-Sicherung.');
  if(input.version===1&&input.ladders.some(x=>x?.stageOdds!==undefined))fail('Einzelquoten benötigen das neue Leiterformat.');
  const ladders=input.ladders.map(plan);if(new Set(ladders.map(x=>x.id)).size!==ladders.length)fail('Die Leiter-Sicherung enthält doppelte IDs.');
  return {app:'AURUM.Leiter',version:2,ladders};
 }
 function progress(input){const p=plan(input),rows=project(p),last=rows[p.completed-1],next=rows[p.completed],upcoming=rows.slice(p.completed).find(r=>r.takeCents);return {rows,completed:p.completed,finished:!next,activeCents:last?last.nextCents:p.startCents,bankCents:last?.bankCents||0,next,upcoming};}
 return {MAX,MAX_STAGES,MAX_PLANS,decimal,cents,preset,config,project,plan,rebuild,updateStage,document,progress};
})();
if(typeof module!=='undefined')module.exports=AurumLadderCore;
