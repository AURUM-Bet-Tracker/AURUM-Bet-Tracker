(()=>{
  const token=/*__SESSION_TOKEN__*/"";
  let entryRevision='',liveRevision='',ladderRevision='',revision='',catalogRevision='',requestSequence=0;
  const requests=new Map();
  const call=async(operation,payload='',recover=false)=>{
    const result=await window.aurumRPC(token,operation,payload,revision,recover);
    if(operation==='load'||operation==='save')revision=result.revision;
    return result;
  };
  let updateSequence=0;
  function updatesCheck(manual=false){
    const requestId='updates_'+(++updateSequence);
    return new Promise((resolve,reject)=>{
      const finish=()=>{clearTimeout(timer);window.removeEventListener('aurum-updates-result',listener);};
      const listener=event=>{if(event.detail?.requestId!==requestId)return;finish();resolve(event.detail.result);};
      const timer=setTimeout(()=>{finish();reject(new Error('Updateprüfung hat zu lange gedauert.'));},20000);
      window.addEventListener('aurum-updates-result',listener);
      call('updates-check',JSON.stringify({requestId,manual:!!manual})).catch(error=>{finish();reject(error);});
    });
  }
  function updateTransfer(operation,channel,onProgress,timeout){const requestId='transfer_'+(++updateSequence);return new Promise((resolve,reject)=>{const finish=()=>{clearTimeout(timer);window.removeEventListener(channel,listener);};const listener=e=>{const d=e.detail||{};if(d.requestId!==requestId)return;if(d.state==='downloading'){onProgress?.(d);return;}finish();if(d.error&&d.state!=='cancelled')reject(new Error(d.error));else resolve(d);};const timer=setTimeout(()=>{finish();if(operation==='updates-download')call('updates-cancel').catch(()=>{});reject(new Error('Update-Vorgang hat zu lange gedauert. Bitte erneut versuchen.'));},timeout);window.addEventListener(channel,listener);call(operation,JSON.stringify({requestId})).catch(e=>{finish();reject(e);});});}
  const analysisResult=event=>{
    const detail=event.detail||{},pending=requests.get(detail.requestId);if(!pending)return;
    const channel=pending.operation==='analysis-close'?'close':pending.operation==='analysis-catalog-save'?'catalog':'open';
    if(event.type!=='aurum-analysis-'+channel+'-result')return;
    clearTimeout(pending.timer);requests.delete(detail.requestId);
    if(detail.error)pending.reject(new Error(detail.error));else{if(pending.operation==='analysis-catalog-save')catalogRevision=detail.result.revision;pending.resolve(detail.result);}
  };
  window.addEventListener('aurum-analysis-open-result',analysisResult);
  window.addEventListener('aurum-analysis-close-result',analysisResult);
  window.addEventListener('aurum-analysis-catalog-result',analysisResult);
  function analysisRequest(operation,payload){
    const requestId='analysis_'+(++requestSequence);
    return new Promise((resolve,reject)=>{
      const timer=setTimeout(()=>{requests.delete(requestId);reject(new Error(operation==='analysis-close'?'Tab konnte nicht geschlossen werden. Bitte erneut versuchen.':operation==='analysis-catalog-save'?'Die Analyseliste konnte nicht gespeichert werden. Bitte erneut versuchen.':'Webseitenansicht braucht zu lange. Bitte erneut versuchen oder im Browser öffnen.'));},45000);
      requests.set(requestId,{resolve,reject,timer,operation});
      call(operation,JSON.stringify({...payload,requestId})).catch(error=>{const pending=requests.get(requestId);if(pending){clearTimeout(timer);requests.delete(requestId);reject(error);}});
    });
  }
  const analysisOpen=(site,rect,fresh=false)=>analysisRequest('analysis-open',{site,rect,fresh:!!fresh});
  function backupRestore(data,expected){const requestId='backup_'+(++requestSequence);return new Promise((resolve,reject)=>{
    const finish=()=>{clearTimeout(timer);window.removeEventListener('aurum-backup-result',listener);};
    const listener=event=>{if(event.detail?.requestId!==requestId)return;finish();event.detail.error?reject(new Error(event.detail.error)):resolve(event.detail.result);};
    const timer=setTimeout(()=>{finish();reject(new Error('Wiederherstellung noch nicht bestätigt. Bitte AURUM neu starten, bevor du weiterarbeitest.'));},120000);
    window.addEventListener('aurum-backup-result',listener);call('backup-restore',JSON.stringify({requestId,data,expected})).catch(error=>{finish();reject(error)});
  });}
  window.aurumDesktop=Object.freeze({
    appReady:()=>call('app-ready'),appCloseResult:saved=>call('app-close-result',saved?'saved':'stay'),
    entryLoad:async()=>{const r=await call('entry-load');entryRevision=r.revision;return r;},
    entrySave:async data=>{const r=await call('entry-save',JSON.stringify({data,expected:entryRevision}));entryRevision=r.revision;return r;},
    backupCreate:()=>call('backup-create'),backupInspect:data=>call('backup-inspect',data),backupRestore,backupPrevious:()=>call('backup-previous'),backupReload:()=>call('backup-reload'),
    updatesCheck,updatesStatus:()=>call('updates-status'),updatesPreferences:value=>call('updates-preferences',JSON.stringify(value)),updatesDownload:onProgress=>updateTransfer('updates-download','aurum-update-transfer',onProgress,660000),updatesCancel:()=>call('updates-cancel'),updatesInstall:()=>updateTransfer('updates-install','aurum-update-install',null,30000),
    liveLoad:async()=>{const result=await call('live-load');liveRevision=result.revision;return result;},
    liveSave:async(data,recover=false)=>{const result=await call('live-save',JSON.stringify({data,expected:liveRevision,recover}));liveRevision=result.revision;return result;},
    ladderLoad:async()=>{const result=await call('ladder-load');ladderRevision=result.revision;return result;},
    ladderSave:async(data,recover=false)=>{const result=await call('ladder-save',JSON.stringify({data,expected:ladderRevision,recover}));ladderRevision=result.revision;return result;},
    clipboardRead:()=>call('clipboard-read'),clipboardWrite:text=>call('clipboard-write',text),
    load:()=>call('load'),save:(data,recover)=>call('save',data,recover),noteBackup:()=>call('noteBackup'),openFolder:()=>call('folder'),
    setLanguage:language=>call('language',language),setAppearance:design=>call('appearance',design),
    analysisOpen,analysisLayout:rect=>call('analysis-layout',JSON.stringify(rect)),analysisHide:()=>call('analysis-hide'),
    analysisClose:site=>analysisRequest('analysis-close',{site}),
    analysisCatalogLoad:async()=>{const snapshot=await call('analysis-catalog-load');catalogRevision=snapshot.revision;return snapshot;},
    analysisCatalogSave:sites=>analysisRequest('analysis-catalog-save',{sites,expected:catalogRevision}),
    analysisCommand:command=>call('analysis-command',JSON.stringify(command)),analysisExternal:id=>call('analysis-site-external',JSON.stringify(id)),
    exportFile:(name,base64)=>call('export',JSON.stringify({name,base64}))
  });
})();
