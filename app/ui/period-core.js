const AurumPeriods=(()=>{
 const C=typeof Core!=='undefined'?Core:require('./core.js'),DAY=86400000;
 const shift=(date,n)=>new Date(Date.parse(date+'T12:00:00Z')+n*DAY).toISOString().slice(0,10);
 function valid(d){return C.validDate(d)&&d>='1900-01-01'&&d<='2200-12-31';}
 function resolve(mode,{today,date=today,monthValue=today?.slice(0,7),from,to,bets=[]}={}){if(!valid(today))throw Error('Bitte ein gültiges Datum wählen.');let range;
  if(mode==='day'){range={from:date,to:date};}
  else if(mode==='week'){if(!valid(date))throw Error('Bitte ein gültiges Datum wählen.');const start=shift(date,-((new Date(date+'T12:00:00Z').getUTCDay()+6)%7));range={from:start,to:shift(start,6)};}
  else if(mode==='month'){if(!/^\d{4}-\d{2}$/.test(monthValue||'')||!valid(monthValue+'-01'))throw Error('Bitte einen gültigen Monat wählen.');range={from:monthValue+'-01',to:new Date(Date.UTC(+monthValue.slice(0,4),+monthValue.slice(5,7),0,12)).toISOString().slice(0,10)};}
  else if(mode==='7d'||mode==='30d')range={from:shift(today,mode==='7d'?-6:-29),to:today};
  else if(mode==='all'){const dates=bets.map(b=>b.date).filter(valid).sort();range={from:dates[0]||today,to:dates.at(-1)||today};}
  else if(mode==='custom')range={from,to};else throw Error('Ungültiger Zeitraum.');
  if(!valid(range.from)||!valid(range.to))throw Error('Bitte ein gültiges Datum wählen.');if(range.from>range.to)throw Error('Das Startdatum darf nicht nach dem Enddatum liegen.');return {...range,mode};
 }
 function count(r){return Math.round((Date.parse(r.to)-Date.parse(r.from))/DAY)+1;}
 function move(range,n){let next;if(range.mode==='month'){const d=new Date(range.from+'T12:00:00Z');d.setUTCMonth(d.getUTCMonth()+n);next=resolve('month',{today:range.from,monthValue:d.toISOString().slice(0,7)});}else if(['day','week'].includes(range.mode)){next=resolve(range.mode,{today:range.from,date:shift(range.from,n*(range.mode==='week'?7:1))});}else return {...range};return next;}
 function label(range,language='de'){const locale=language==='en'?'en-GB':'de-DE',format=d=>new Intl.DateTimeFormat(locale,{day:'2-digit',month:'2-digit',year:'numeric',timeZone:'UTC'}).format(new Date(d+'T12:00:00Z'));if(range.mode==='month')return new Intl.DateTimeFormat(locale,{month:'long',year:'numeric',timeZone:'UTC'}).format(new Date(range.from+'T12:00:00Z'));const value=range.from===range.to?format(range.from):format(range.from)+' – '+format(range.to);return (range.mode==='all'?(language==='en'?'All time · ':'Gesamt · '):'')+value;}
 return {resolve,count,move,label,shift};
})();
if(typeof module!=='undefined')module.exports=AurumPeriods;
