const A=require('node:assert/strict'),C=require('./ui/core.js'),E=require('./ui/form-examples.js');
let count=0;
for(const sport of [...C.sportOptions,'NBA'])for(const kind of ['match','player'])for(const market of C.marketsFor(sport,kind)){
 const hint=E.get(sport,kind,market),rule=C.marketRule(market);count++;
 for(const field of ['home','away','player','homeLabel','awayLabel','choice','line'])A.ok(typeof hint[field]==='string'&&hint[field].length,`${sport}/${market}/${field}`);
 if(rule.line){const value=hint.line.replace(/^z\. B\. /,'');A.notEqual(rule.mode==='handicap'?C.signedDecimal(value,3):C.decimal(value,3),null,`${sport}/${market}: invalid numeric example`)}else A.equal(hint.line,'—');
 if(!['Fußball','NBA','Basketball'].includes(sport))A.doesNotMatch(hint.home+hint.away+hint.player,/Hertha|Bayern|Tatum/);
}
A.match(E.get('Basketball','player','PRA').line,/35,5/);A.match(E.get('Basketball','player','Assists').line,/5,5/);A.match(E.get('Basketball','match','Gesamtpunkte').line,/215,5/);
A.match(E.get('Fußball','match','Tore Heimmannschaft').line,/0,5/);A.match(E.get('Fußball','match','Asiatisches Handicap').line,/−0,25/);A.match(E.get('Darts','match','Checkout-Doppel').choice,/D20/);A.match(E.get('Darts','match','Genaues Ergebnis \(Legs\)').choice,/6:4/);
A.equal(E.get('Tennis','match','Sieger').homeLabel,'Spieler 1');A.doesNotMatch(E.get('Tennis','match','Sieger').choice,/Unentschieden/);
const en=require('./ui/en.json');for(const [de,english]of Object.entries(E.translations))A.equal(en[de],english,`missing translation: ${de}`);
console.log('PASS',count,'sport/role/market combinations: compatible subjects, valid line examples, specialised choices and exact EN translations.');
