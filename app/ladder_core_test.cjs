const A=require('node:assert/strict'),C=require('./ui/ladder-core.js');
const plan=(variant='1.50',start=500)=>C.plan({id:'one',name:'Test',...C.preset(start,variant),completed:0});
const a=plan(),r=C.project(a);A.equal(r.length,13);A.deepEqual(r.map(x=>x.stakeCents),[500,750,1125,1687,2030,3045,4067,6100,9150,13000,18000,25000,33400]);A.equal(r.at(-1).nextCents,50100);A.equal(r.at(-1).bankCents,9325);A.deepEqual(r.filter(x=>x.takeCents).map(x=>[x.stage,x.takeCents]),[[4,500],[6,500],[9,725],[10,1500],[11,2000],[12,4100]]);
const b=plan('1.30'),s=C.project(b);A.equal(s.length,20);A.deepEqual(s.filter(x=>x.takeCents).map(x=>x.stage),[7,10,14,16,17,19]);A.equal(s.at(-1).nextCents,55341);A.equal(s.at(-1).bankCents,9325);
for(const variant of ['1.30','1.50'])for(const start of [10,100,500,1250,5000,100000000]){const p=plan(variant,start),before=JSON.stringify(p),rows=C.project(p);let stake=start,bank=0;for(const row of rows){A.equal(row.stakeCents,stake);A.equal(row.nextCents+row.takeCents,row.payoutCents);bank+=row.takeCents;A.equal(row.bankCents,bank);A.ok(Number.isSafeInteger(row.payoutCents));stake=row.nextCents;}A.equal(JSON.stringify(p),before);for(let n=0;n<=rows.length;n++){const q=C.progress({...p,completed:n});A.equal(q.bankCents,n?rows[n-1].bankCents:0);A.equal(q.activeCents,n?rows[n-1].nextCents:start);A.equal(q.finished,n===rows.length);}}
const altered=C.project({...a,odds:'1.33'});A.ok(altered.length>13);A.equal(altered.at(-1).bankCents,9325);
A.equal(C.cents('12,50'),1250);A.equal(C.cents('1.001'),null);A.equal(C.cents('NaN'),null);
A.throws(()=>C.plan({...a,completed:14}),/fortschritt/i);A.throws(()=>C.project({...a,odds:'1.00'}),/Quote/);A.throws(()=>C.project({...a,odds:'Infinity'}),/Quote/);A.throws(()=>C.project({...a,startCents:1,goalCents:1000,odds:'1.01',checkpoints:[]}),/wächst/);A.throws(()=>C.project({...a,odds:'1.01'}),/80/);A.throws(()=>C.project({...a,checkpoints:[{atCents:100,takeCents:1000}]}),/Checkpoint/);
A.throws(()=>C.document({app:'AURUM',version:5,bets:[]}),/Leiter/);A.throws(()=>C.document({app:'AURUM.Leiter',version:2,ladders:[a,a]}),/doppelte/);A.deepEqual(C.document({app:'AURUM.Leiter',version:2,ladders:[a]}).ladders,[a]);
console.log('PASS: exact 1.50 reference, derived 1.30 thresholds, cents conservation, scaled stakes, all progress states, variable odds, bounds and separate backup format.');

const original=JSON.stringify(a),lower=C.updateStage(a,1,'1.40').plan,higher=C.updateStage(a,1,'1.60').plan;
A.equal(JSON.stringify(a),original,'quote edit mutated original');
A.equal(C.project(lower)[0].payoutCents,700);A.equal(C.project(lower)[1].stakeCents,700);A.equal(C.project(lower)[3].payoutCents,2362);A.equal(C.project(lower)[3].takeCents,0);A.equal(C.project(lower)[4].takeCents,500);A.equal(C.project(higher)[3].nextCents,2200);
const historical=C.updateStage({...a,completed:4},1,'1.40').plan;A.equal(historical.completed,4);A.equal(C.progress(historical).activeCents,2362);A.equal(C.progress(historical).bankCents,0);A.equal(C.progress(historical).next.takeCents,500);
const future=C.updateStage({...a,completed:4},5,'1.42').plan;A.equal(C.progress(future).activeCents,2030);A.equal(C.progress(future).next.payoutCents,2882);A.equal(C.progress(future).bankCents,500);
const restored=C.updateStage(future,5,'1.5000').plan;A.deepEqual(restored.stageOdds,[]);A.deepEqual(C.project(restored),C.project({...a,completed:4}));
A.throws(()=>C.updateStage({...a,completed:13},1,'10'),/abgehakte/);
const later=C.updateStage(a,13,'1.60').plan,short=C.updateStage(later,1,'10');A.equal(short.removed,1);A.ok(short.plan.stageOdds.every(x=>x.stage<=C.project(short.plan).length));
for(const value of ['1','1.001','10.01','NaN','-1.3','1.12345','Infinity'])A.throws(()=>C.updateStage(a,1,value),/Quote/);
A.throws(()=>C.updateStage(a,0,'1.4'),/Stufe/);A.throws(()=>C.plan({...a,stageOdds:[{stage:1,odds:'1.4'},{stage:1,odds:'1.6'}]}),/nur eine/);A.throws(()=>C.plan({...a,stageOdds:[{stage:80,odds:'1.6'}]}),/außerhalb/);
const {stageOdds,...legacy}=a;A.deepEqual(C.document({app:'AURUM.Leiter',version:1,ladders:[legacy]}),{app:'AURUM.Leiter',version:2,ladders:[a]});A.throws(()=>C.document({app:'AURUM.Leiter',version:1,ladders:[higher]}),/neue Leiterformat/);A.throws(()=>C.document({app:'AURUM.Leiter',version:3,ladders:[]}),/unterstützte/);
A.deepEqual(C.document(JSON.parse(JSON.stringify({app:'AURUM.Leiter',version:2,ladders:[historical,future].map((p,i)=>({...p,id:'plan_'+i}))}))).ladders[0].stageOdds,[{stage:1,odds:'1.40'}]);
// Deterministic varied quotes on both variants: exact cents, history preservation
// and the same projection acceptance boundaries used by the native validator.
const cases=[a,lower,higher,historical,future,short.plan];let seed=17;
for(const variant of ['1.30','1.50'])for(let k=0;k<12;k++){let p=plan(variant,500+k*125);for(let n=1;n<=6;n++){seed=(seed*48271)%2147483647;const q=(1.15+(seed%61)/100).toFixed(2);p=C.updateStage(p,n,q).plan;}let stake=p.startCents,bank=0;for(const row of C.project(p)){const q=C.decimal(row.odds);A.equal(row.stakeCents,stake);A.equal(row.payoutCents,Number(BigInt(stake)*q.numerator/q.denominator));bank+=row.takeCents;A.equal(row.bankCents,bank);A.equal(row.nextCents,row.payoutCents-row.takeCents);stake=row.nextCents;}cases.push(p);}
if(process.argv.includes('--fixtures'))require('node:fs').writeFileSync(require('node:path').join(__dirname,'testdata/ladder-stages.json'),JSON.stringify(cases.map(p=>({plan:p,stages:C.project(p).length})),null,2));
console.log('PASS: custom stage odds, exact downstream stakes/checkpoints, historical corrections, default reset, shortened-plan cleanup, completed-stage guard, v1/v2 migration and 30 native parity fixtures.');
