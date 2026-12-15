/* Shared presentation-only examples. No values, selections or records are set. */
const AurumFormExamples=(()=>{
 const translations={};
 const text=(de,en)=>{translations[de]=en;return de;};
 const example=(de,en=de)=>text('z. B. '+de,'e.g. '+en);
 function subject(sport){
  switch(sport==='NBA'?'Basketball':sport){
   case 'Fußball':return {home:example('Hertha BSC'),away:example('Bayern München','Bayern Munich'),player:example('Spielername','Player name'),homeLabel:'Heimmannschaft',awayLabel:'Auswärtsmannschaft',pick:'Hertha BSC'};
   case 'Basketball':return {home:example('Boston Celtics'),away:example('Los Angeles Lakers'),player:example('Jayson Tatum'),homeLabel:'Heimmannschaft',awayLabel:'Auswärtsmannschaft',pick:'Boston Celtics'};
   case 'Tennis':return {home:example('Carlos Alcaraz'),away:example('Jannik Sinner'),player:example('Carlos Alcaraz'),homeLabel:'Spieler 1',awayLabel:'Spieler 2',pick:'Carlos Alcaraz'};
   case 'Darts':return {home:example('Luke Littler'),away:example('Luke Humphries'),player:example('Luke Littler'),homeLabel:'Spieler 1',awayLabel:'Spieler 2',pick:'Luke Littler'};
   case 'Sonstiges':return {home:example('Teilnehmer A','Participant A'),away:example('Teilnehmer B','Participant B'),player:example('Spielername','Player name'),homeLabel:text('Teilnehmer 1','Participant 1'),awayLabel:text('Teilnehmer 2','Participant 2'),pick:text('Teilnehmer A','Participant A'),pickEn:'Participant A'};
   default:return {home:example('Heimteam','Home team'),away:example('Auswärtsteam','Away team'),player:example('Spielername','Player name'),homeLabel:'Heimmannschaft',awayLabel:'Auswärtsmannschaft',pick:text('Heimteam','Home team'),pickEn:'Home team'};
  }
 }
 function get(sport,kind,market){
  const C=typeof Core!=='undefined'?Core:require('./core.js'),s=sport==='NBA'?'Basketball':sport,r=C.marketRule(market),p=subject(s),m=String(market||'');
  let value='2,5';
  if(r.mode==='handicap')value=s==='Fußball'?(/Asiatisches/.test(m)?'−0,25':/Ecken/.test(m)?'−1,5':'−1'):s==='Basketball'?'−3,5':s==='Tennis'||s==='Handball'?'−2,5':'−1,5';
  else if(s==='Basketball'){
   const stat=m.replace(/ (?:1|2)\. (?:Halbzeit|Viertel)$/,'');
   value=({'Punkte':'20,5','Rebounds':'6,5','Assists':'5,5','PRA':'35,5','PAR':'35,5','Punkte + Rebounds':'27,5','Punkte + Assists':'25,5','Assists + Rebounds':'10,5','Dreier':'2,5','Steals':'1,5','Blocks':'1,5','Steals + Blocks':'2,5','Ballverluste':'2,5','Freiwürfe getroffen':'4,5','Feldwürfe getroffen':'7,5','Gesamtpunkte':'215,5','Punkte Heimmannschaft':'109,5','Punkte Auswärtsmannschaft':'105,5'})[stat]||'20,5';
   if(/Viertel/.test(m))value=kind==='player'?(stat==='Punkte'?'5,5':'1,5'):'53,5';
   else if(/Halbzeit/.test(m))value=kind==='player'?(stat==='Punkte'?'10,5':'2,5'):'107,5';
  }
  else if(s==='Fußball'){
   if(kind==='player')value=({'Tore':'0,5','Assists':'0,5','Schüsse':'2,5','Schüsse aufs Tor':'1,5','Pässe':'39,5','Tackles':'1,5','Fouls begangen':'1,5','Fouls erlitten':'1,5'})[m]||'0,5';
   else if(/Asiatische Torlinie/.test(m))value='2,25';
   else if(/^Tore (Heim|Auswärts)/.test(m))value='0,5';
   else if(/^Gesamttore.*Halbzeit/.test(m))value='1,5';
   else if(/^Ecken/.test(m))value=/Halbzeit/.test(m)?'4,5':/Heimmannschaft/.test(m)?'4,5':/Auswärtsmannschaft/.test(m)?'3,5':'8,5';
   else if(/^Karten/.test(m))value=/Heimmannschaft|Auswärtsmannschaft|Halbzeit/.test(m)?'1,5':'4,5';
   else value=({'Schüsse gesamt':'21,5','Schüsse aufs Tor gesamt':'7,5','Abseits gesamt':'3,5','Fouls gesamt':'23,5','Freistöße gesamt':'24,5','Einwürfe gesamt':'39,5','Abstöße gesamt':'13,5'})[m]||'2,5';
  }else if(s==='Darts')value=({'Legs gesamt':'9,5','Sets gesamt':'5,5','180er gesamt':'5,5','Checkout-Höhe':'99,5','Bullseye-Finishes gesamt':'0,5','180er (Spieler)':'2,5','Legs gewonnen (Spieler)':'4,5','Sets gewonnen (Spieler)':'1,5','Höchstes Checkout (Spieler)':'99,5','100+ Checkouts (Spieler)':'1,5','Bullseye-Finishes (Spieler)':'0,5','3-Dart-Average':'95,5'})[m]||'2,5';
  else if(s==='Handball')value=kind==='player'?'4,5':/Halbzeit|Heimmannschaft|Auswärtsmannschaft/.test(m)?'27,5':/Siebenmeter/.test(m)?'3,5':'55,5';
  else if(s==='Eishockey')value=kind==='player'?({'Tore':'0,5','Assists':'0,5','Scorerpunkte':'0,5','Schüsse aufs Tor':'2,5','Torwartparaden':'25,5','Powerplay-Punkte':'0,5','Geblockte Schüsse':'1,5','Gegentore Torwart':'2,5'})[m]||'0,5':/Drittel/.test(m)?'1,5':/Heimmannschaft|Auswärtsmannschaft/.test(m)?'2,5':'5,5';
  else if(s==='Tennis')value=kind==='player'?(m==='Asse'?'6,5':m==='Spiele gewonnen (Spieler)'?'11,5':'2,5'):/Sätze/.test(m)?'2,5':/\. Satz/.test(m)?'9,5':'22,5';
  else if(s==='E-Sport')value=kind==='player'?(m==='Kills'?'19,5':m.startsWith('Kills (')?'4,5':'9,5'):/Maps/.test(m)?'2,5':/Kills/.test(m)?'25,5':/Türme/.test(m)?'11,5':/Spieldauer/.test(m)?'32,5':'24,5';
  if(m==='Satz-Handicap')value='−1,5';
  let choice;
  if(r.hint)choice=r.hint;
  else if(r.choices.length)choice=r.choices.join(' / ');
  else if(r.mode==='total')choice=text('Über/Unter X','Over/Under X');
  else if(r.mode==='handicap')choice=example(p.pick+' (Linie separat)',(p.pickEn||p.pick)+' (line separately)');
  else if(m==='Genaues Ergebnis')choice=example('2:1');
  else if(m==='Halbzeit / Endstand')choice=example('1 / 1');
  else if(m==='Siegmarge')choice=s==='Handball'?example('Heimteam mit 1–5 Toren','Home team by 1–5 goals'):example('Heimteam mit 1–5 Punkten','Home team by 1–5 points');
  else if(m==='Ergebnis + Beide Teams treffen')choice=example('1 & Ja','1 & Yes');
  else if(m==='Ergebnis + Gesamttore')choice=example('1 & Über 2,5','1 & Over 2.5');
  else if(s==='Darts'){
   const special={
    'Genaues Ergebnis (Legs)':['6:4','6:4'],'Genaues Ergebnis (Sets)':['3:1','3:1'],
    'Führung nach Legs / Sets':['Luke Littler nach 4 Legs','Luke Littler after 4 legs'],
    'Match / Set Double':['Luke Littler: Match und 1. Set','Luke Littler: match and set 1'],
    'Match / Set Treble':['Luke Littler: Match und erste 2 Sets','Luke Littler: match and first 2 sets'],
    'Erster Dart':['20','20'],'Checkout-Farbe':['Rot','Red'],'Checkout-Doppel':['D20','D20'],
    'Doppeltes Ergebnis (Legs / Sets)':['3:1 Sets / 10:6 Legs','3:1 sets / 10:6 legs'],
    'Turnierplatzierung':['Top 4','Top 4']
   };
   choice=special[m]?example(...special[m]):example(p.pick,p.pickEn||p.pick);
  }else if(m==='Sieger'&&s==='Fußball')choice=example('Hertha BSC oder Unentschieden','Hertha BSC or Draw');
  else choice=example(p.pick,p.pickEn||p.pick);
  return {...p,choice,line:r.line?example(value,value.replace(',','.')):'—'};
 }
 return {get,translations};
})();
if(typeof module!=='undefined')module.exports=AurumFormExamples;
