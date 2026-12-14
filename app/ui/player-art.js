/* Original vector jerseys inspired by team palettes. No logos, photos or official wordmarks. */
const AurumPlayerArt=(()=>{
 const escape=s=>String(s||'').replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
 const parse=event=>{const s=String(event||'').trim(),m=s.match(/\s+#(\d{1,2})$/);return {name:m?s.slice(0,m.index).trim():s,number:m?m[1]:''};};
 const initials=name=>String(name||'').trim().split(/\s+/).filter(Boolean).slice(0,2).map(x=>Array.from(x)[0]).join('').toLocaleUpperCase();
 // Representative colourways, not a claim about a particular game's uniform edition.
 const specs={
 ATL:['#c8102e','#ffffff','#ffcd00','sides'],BOS:['#007a33','#ffffff','#ffffff','classic'],BKN:['#151515','#ffffff','#ffffff','classic'],CHA:['#00788c','#ffffff','#7c5aa7','pinstripe'],CHI:['#ce1141','#ffffff','#171717','sides'],CLE:['#860038','#fdbb30','#fdbb30','classic'],DAL:['#00538c','#ffffff','#b8c4ca','sides'],DEN:['#0e2240','#fec524','#e5b34a','sides'],DET:['#1d428a','#ffffff','#c8102e','sides'],GSW:['#1d428a','#ffc72c','#ffc72c','classic'],HOU:['#ce1141','#ffcf33','#ffcf33','sides'],IND:['#002d62','#fdbb30','#fdbb30','sides'],LAC:['#17448d','#ffffff','#c8102e','sides'],LAL:['#fdb927','#552583','#552583','sides'],MEM:['#5d76a9','#ffffff','#b3dcf2','sides'],MIA:['#98002e','#ffffff','#f9a01b','sides'],MIL:['#00471b','#eee1c6','#eee1c6','classic'],MIN:['#1d428a','#ffffff','#69be28','triple'],NOP:['#0c2340','#ffffff','#b4975a','sides'],NYK:['#006bb6','#ffffff','#f58426','sides'],OKC:['#007ac1','#ffffff','#ef3b24','sides'],ORL:['#0077c0','#ffffff','#151515','pinstripe'],PHI:['#006bb6','#ffffff','#ed174c','sides'],PHX:['#3b1b62','#ffffff','#e56020','sides'],POR:['#171717','#ffffff','#e03a3e','diagonal'],SAC:['#5a2d81','#ffffff','#bec0c2','sides'],SAS:['#171717','#ffffff','#c4ced4','classic'],TOR:['#ce1141','#ffffff','#171717','chevron'],UTA:['#4b2683','#ffffff','#9edff0','mountain'],WAS:['#e31837','#ffffff','#002b5c','chest']
 };
 const kits=Object.freeze(Object.fromEntries(Object.entries(specs).map(([id,[body,ink,trim,pattern]])=>[id,Object.freeze({id,body,ink,trim,pattern})])));
 let roster=null;
 function team(b){if(kits[b?.team])return b.team;try{const R=typeof AurumRosterCore!=='undefined'?AurumRosterCore:require('./roster-core.js');roster=roster||R.create();const name=R.normalize(parse(b?.name).name),matches=roster.players.filter(p=>R.normalize(p.name)===name);if(matches.length===1)return matches[0].team;if(name&&!name.includes(' ')){const last=roster.players.filter(p=>R.normalize(p.name).split(' ').at(-1)===name);if(last.length===1)return last[0].team;}}catch{}return '';}
 function kit(b,accent='#e5c27c'){return kits[team(b)]||{id:'',body:'#1c2431',ink:accent,trim:accent,pattern:'classic'};}
 const outline=[[24,10],[36,9],[39,18],[46,24],[54,24],[61,18],[64,9],[76,10],[69,37],[77,48],[77,110],[23,110],[23,48],[31,37]];
 const pathD=p=>p.map(([x,y],i)=>(i?'L':'M')+x+' '+y).join(' ')+'Z';
 function scene(b,accent){const k=kit(b,accent),shapes=[];const poly=(points,fill,opacity=1)=>shapes.push({points,fill,opacity});
  if(['sides','triple'].includes(k.pattern)){poly([[23,38],[31,43],[33,110],[23,110]],k.trim);poly([[77,38],[69,43],[67,110],[77,110]],k.trim);if(k.pattern==='triple'){poly([[28,48],[30,48],[32,110],[30,110]],k.ink);poly([[72,48],[70,48],[68,110],[70,110]],k.ink);}}
  if(k.pattern==='pinstripe'){for(let x=28;x<77;x+=8)poly([[x,27],[x+.7,27],[x+.7,110],[x,110]],k.ink,.38);poly([[23,38],[28,41],[28,110],[23,110]],k.trim);poly([[77,38],[72,41],[72,110],[77,110]],k.trim);}
  if(k.pattern==='diagonal'){poly([[20,80],[80,40],[80,54],[20,94]],k.ink);poly([[20,84],[80,44],[80,51],[20,91]],k.trim);}
  if(k.pattern==='chest'){poly([[20,40],[80,40],[80,51],[20,51]],k.ink);poly([[20,51],[80,51],[80,110],[20,110]],k.trim);poly([[20,100],[80,100],[80,105],[20,105]],k.ink);}
  if(k.pattern==='chevron')poly([[23,88],[50,99],[77,88],[77,96],[50,107],[23,96]],k.trim);
  if(k.pattern==='mountain')poly([[23,105],[34,89],[42,99],[55,84],[77,106],[77,110],[23,110]],k.trim);
  return {kit:k,shapes};
 }
 const seamPaths=[[[36,9],[37,22],[50,31],[63,22],[64,9]],[[24,10],[34,37],[25,50]],[[76,10],[66,37],[75,50]]];
 const value=b=>/^\d{1,2}$/.test(b?.number||'')?b.number:initials(b?.name)||'—';
 let seq=0;
 function svg(b){const s=scene(b,'var(--accent)'),k=s.kit,id='player-kit-'+(++seq),n=value(b);return `<svg class="live-jersey" viewBox="0 0 100 120" aria-hidden="true" data-team="${k.id}"><defs><clipPath id="${id}"><path d="${pathD(outline)}"/></clipPath></defs><path d="${pathD(outline)}" fill="${k.body}" stroke="${k.trim}" stroke-width="1.3" stroke-linejoin="round"/><g clip-path="url(#${id})">${s.shapes.map(p=>`<path d="${pathD(p.points)}" fill="${p.fill}" opacity="${p.opacity}"/>`).join('')}</g><path d="${seamPaths.map(p=>p.map(([x,y],i)=>(i?'L':'M')+x+' '+y).join(' ')).join('')}" fill="none" stroke="${k.trim}" stroke-width="3"/><path d="M30 105h40" stroke="${k.ink}" opacity=".55" stroke-width="1.2"/>${k.id?`<text x="50" y="46" fill="${k.ink}" font-family="AURUM Card,Segoe UI,sans-serif" font-size="8" font-weight="800" text-anchor="middle" letter-spacing="1">${k.id}</text>`:''}<text x="50" y="80" fill="${k.ink}" stroke="${k.body}" stroke-width="1.6" paint-order="stroke" font-family="AURUM Card,Segoe UI,sans-serif" font-size="${n.length>2?25:35}" font-weight="800" text-anchor="middle">${escape(n)}</text></svg>`;}
 function line(c,p,close=false){c.beginPath();p.forEach(([x,y],i)=>i?c.lineTo(x,y):c.moveTo(x,y));if(close)c.closePath();}
 function paint(c,b,x,y,w,h,accent){const s=scene(b,accent),k=s.kit,n=value(b);c.save();c.translate(x,y);c.scale(w/100,h/120);line(c,outline,true);c.fillStyle=k.body;c.fill();c.strokeStyle=k.trim;c.lineWidth=1.3;c.lineJoin='round';c.stroke();c.save();c.clip();for(const p of s.shapes){line(c,p.points,true);c.fillStyle=p.fill;c.globalAlpha=p.opacity;c.fill();}c.restore();c.strokeStyle=k.trim;c.lineWidth=3;for(const p of seamPaths){line(c,p);c.stroke();}line(c,[[30,105],[70,105]]);c.strokeStyle=k.ink;c.globalAlpha=.55;c.lineWidth=1.2;c.stroke();c.globalAlpha=1;c.textAlign='center';c.textBaseline='alphabetic';c.fillStyle=k.ink;if(k.id){c.font='800 8px "AURUM Card",sans-serif';c.fillText(k.id,50,46);}c.font=`800 ${n.length>2?25:35}px "AURUM Card",sans-serif`;c.strokeStyle=k.body;c.lineWidth=1.6;c.strokeText(n,50,80);c.fillText(n,50,80);c.restore();}
 return {parse,initials,svg,paint,team,kit,kits,scene};
})();
if(typeof module!=='undefined')module.exports=AurumPlayerArt;
