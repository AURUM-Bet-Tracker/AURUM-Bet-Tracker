/* Canonical prices remain decimal; American odds are input/display only. */
const AurumOdds=(()=>{
 const round=(n,d)=>(n+d/2n)/d;
 const canonical=value=>{const s=String(value??'').trim().replace(',','.');return /^\d{1,4}(?:\.\d{1,4})?$/.test(s)&&Number(s)>=1&&Number(s)<=1000?String(Number(s)):null;};
 function parse(value,format='decimal'){if(format==='decimal')return canonical(value);const s=String(value??'').trim().replace('−','-');if(!/^[+-]?\d{3,7}$/.test(s))return null;const n=Number(s);if(Math.abs(n)<100)return null;const units=10000n+(n>0?BigInt(n)*100n:round(1000000n,BigInt(-n)));const q=canonical(String(Number(units)/10000));return q&&Number(q)>1?q:null;}
 function format(value,kind='decimal',decimalSeparator='.'){const q=canonical(value)||(typeof value==='number'&&Number.isFinite(value)?canonical(value.toFixed(4)):null);if(!q)return '—';if(kind!=='american')return q.replace('.',decimalSeparator);const [w,p='']=q.split('.'),d=10n**BigInt(p.length),n=BigInt(w+p);if(n===d)return '—';return n>=2n*d?'+'+round((n-d)*100n,d):'−'+round(100n*d,n-d);}
 return {parse,format,canonical};
})();
if(typeof module!=='undefined')module.exports=AurumOdds;
