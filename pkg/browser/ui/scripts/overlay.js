(function(){
'use strict';
try{if(window!==window.top)return;}catch(e){return;}
var _searchURL=GS_SEARCH_URL;

let _dlShelf;
function _dlMountShelf(){
  if(_dlShelf?.isConnected)return;
  _dlShelf=document.createElement('div');
  _dlShelf.id='_gs_dl_shelf';
  _dlShelf.style.cssText=
    'position:fixed;bottom:0;left:0;right:0;z-index:2147483646;'+
    'background:rgba(18,18,44,.97);border-top:1px solid rgba(255,255,255,.1);'+
    'transform:translateY(100%);transition:transform .22s cubic-bezier(0.4,0,0.2,1);'+
    'padding:10px 16px 14px;display:flex;flex-direction:column;gap:6px;'+
    'max-height:220px;overflow-y:auto;font-family:Segoe UI,system-ui,sans-serif;'+
    'font-size:12px;color:#E8E8F4;box-sizing:border-box';
  const header=document.createElement('div');
  header.style.cssText='display:flex;justify-content:space-between;align-items:center;padding-bottom:6px;border-bottom:1px solid #ffffff14;margin-bottom:4px';
  header.textContent='Downloads';
  const close=document.createElement('button');
  close.style.cssText='background:transparent;border:none;color:#ccd8df;cursor:pointer;padding:0 4px';
  close.textContent='×';
  close.setAttribute('aria-label','Close downloads');
  close.addEventListener('click',_dlClose);
  header.appendChild(close);
  _dlShelf.appendChild(header);
  document.documentElement.appendChild(_dlShelf);
}
const motion=matchMedia('(prefers-reduced-motion:no-preference)');
let shelfOpen=false,closeTimer;
function showShelf(open){
  clearTimeout(closeTimer);
  shelfOpen=open;
  _dlShelf.inert=!open;
  _dlShelf.style.transitionDuration=motion.matches?'.18s':'0s';
  _dlShelf.style.transform=open?'translateY(0)':'translateY(100%)';
}
function _dlClose(){if(_dlShelf)showShelf(false);}
window._gsDlClose=_dlClose;
window._gsDlToggle=function(items){
  if(shelfOpen){_dlClose();return;}
  window._dlPush(items,true);
};
window._dlPush=function(items,manual=false){
  _dlMountShelf();
  showShelf(true);
  _dlShelf.replaceChildren(_dlShelf.firstChild);
  if(!items||!items.length){
    const empty=document.createElement('div');
    empty.textContent='No downloads yet.';
    _dlShelf.appendChild(empty);
    return;
  }
  var hasActive=false;
  items.forEach(function(it){
    if(it.State===0)hasActive=true;
    var row=document.createElement('div');
    row.style.cssText='display:flex;flex-direction:column;gap:2px;padding:2px 0;border-bottom:1px solid rgba(255,255,255,.05)';
    var pct=it.TotalBytes>0?Math.round(it.RecvBytes/it.TotalBytes*100):0;
    var fname=it.Filename||(it.URL||'').split('/').pop()||'download';
    var st=it.State===0?(pct+'%'):it.State===1?'Done':it.State===2?'Failed':'Cancelled';
    const info=document.createElement('div');
    info.style.cssText='display:flex;align-items:center;gap:8px';
    const name=document.createElement('span');
    name.style.cssText='overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1';
    name.textContent=fname;
    info.append(name,st);
    row.appendChild(info);
    if(it.State===0){
      const progress=document.createElement('progress');
      progress.style.cssText='height:5px;width:100%;accent-color:#71e5cb';
      progress.max=100;
      if(it.TotalBytes>0)progress.value=pct;
      row.appendChild(progress);
    }
    _dlShelf.appendChild(row);
  });
  if(!manual&&!hasActive)closeTimer=setTimeout(_dlClose,4000);
};

var _fb=null;
function _ensureFb(){
  if(_fb?.isConnected)return;
  _fb=document.createElement('div');_fb.id='_gs_find';
  _fb.style.cssText=
    'position:fixed;bottom:0;right:0;z-index:2147483646;'+
    'background:rgba(20,20,50,.95);border:1px solid rgba(255,255,255,.15);'+
    'border-radius:8px 8px 0 0;padding:8px 10px;gap:6px;align-items:center;'+
    'box-shadow:0 -2px 12px rgba(0,0,0,.5);font-family:Segoe UI,system-ui,sans-serif';
  _fb.style.display='none';
  var btnCss='background:transparent;border:1px solid rgba(255,255,255,.2);color:rgba(255,255,255,.8);font-size:12px;padding:4px 8px;border-radius:4px;cursor:pointer';
  const input=document.createElement('input');
  input.id='_gs_fi';
  input.placeholder='Find…';
  input.autocomplete='off';
  input.style.cssText='border:1px solid #ffffff33;border-radius:6px;background:#ffffff14;color:#fff;font-size:13px;padding:4px 10px;min-width:0;width:min(200px,45vw)';
  _fb.appendChild(input);
  const search=backwards=>{
    if(input.value)window.find(input.value,false,backwards,true,false,false,false);
  };
  input.addEventListener('input',()=>search(false));
  input.addEventListener('keydown',e=>{
    if(e.key==='Enter'&&!e.isComposing){e.preventDefault();search(e.shiftKey);}
  });
  for(const [id,title,icon,action] of [
    ['_gs_fp','Previous','↑',()=>search(true)],
    ['_gs_fn','Next','↓',()=>search(false)],
    ['_gs_fx','Close','×',()=>{_fb.style.display='none';}]
  ]){
    const button=document.createElement('button');
    button.id=id;
    button.title=title;
    button.textContent=icon;
    button.style.cssText=btnCss;
    button.addEventListener('click',action);
    _fb.appendChild(button);
  }
  document.documentElement.appendChild(_fb);
}
window._gsOpenFind=function(){
  _ensureFb();
  _fb.style.display='flex';
  const input=_fb.firstElementChild;
  input.focus({preventScroll:true});
  input.select();
};
document.addEventListener('keydown',function(e){if(e.key==='Escape'){if(_fb)_fb.style.display='none';}},true);

var _cm=null;
function _ensureCm(){
  if(_cm?.isConnected)return;
  _cm=document.createElement('div');_cm.id='_gs_ctx';
  _cm.style.cssText=
    'position:fixed;z-index:2147483646;background:rgba(20,20,50,.97);'+
    'border:1px solid rgba(255,255,255,.12);border-radius:8px;padding:4px;min-width:160px;max-height:100vh;overflow:auto;'+
    'box-shadow:0 4px 20px rgba(0,0,0,.6);font-family:Segoe UI,system-ui,sans-serif';
  _cm.style.display='none';
  try{document.documentElement.appendChild(_cm);}catch(_){_cm=null;}
}
function _ctxItem(label,fn){
  var d=document.createElement('div');
  d.style.cssText='padding:7px 14px;font-size:13px;color:#E8E8F4;cursor:pointer;border-radius:4px';
  d.textContent=label;
  d.addEventListener('mouseenter',function(){d.style.background='rgba(255,255,255,.1)';});
  d.addEventListener('mouseleave',function(){d.style.background='';});
  d.addEventListener('click',function(){if(_cm)_cm.style.display='none';fn();});
  return d;
}
function _ctxSep(){
  var d=document.createElement('div');d.style.cssText='height:1px;background:rgba(255,255,255,.1);margin:3px 6px';return d;
}
function _showCtx(e){
  _ensureCm();if(!_cm)return;_cm.replaceChildren();
  var link=e.target.closest('a[href]');var img=e.target.closest('img');
  var sel=window.getSelection?window.getSelection().toString().trim():'';
  _cm.appendChild(_ctxItem('Back',function(){history.back();}));
  _cm.appendChild(_ctxItem('Forward',function(){history.forward();}));
  _cm.appendChild(_ctxItem('Reload',function(){location.reload();}));
  if(link||img||sel)_cm.appendChild(_ctxSep());
  if(link){
    (function(href){
      _cm.appendChild(_ctxItem('Open in new tab',function(){try{__ghostOpenInNewTab(href);}catch(_){}}));
      _cm.appendChild(_ctxItem('Copy link',function(){try{navigator.clipboard.writeText(href);}catch(_){}}));
    })(link.href);
  }
  if(img){
    (function(src){
      _cm.appendChild(_ctxItem('Open image in new tab',function(){try{__ghostOpenInNewTab(src);}catch(_){}}));
      _cm.appendChild(_ctxItem('Copy image URL',function(){try{navigator.clipboard.writeText(src);}catch(_){}}));
    })(img.src);
  }
  if(sel){
    var short=sel.length>30?sel.slice(0,30)+'…':sel;
    (function(q){_cm.appendChild(_ctxItem('Search "'+short+'"',function(){location.href=_searchURL+encodeURIComponent(q);}));})(sel);
  }
  _cm.appendChild(_ctxSep());
  _cm.appendChild(_ctxItem('Developer Tools',function(){try{__ghostOpenDevTools();}catch(_){}}));
  var x=e.clientX,y=e.clientY;
  _cm.style.left=x+'px';_cm.style.top=y+'px';_cm.style.display='block';
  var rect=_cm.getBoundingClientRect();
  _cm.style.left=Math.max(0,Math.min(x,innerWidth-rect.width))+'px';
  _cm.style.top=Math.max(0,Math.min(y,innerHeight-rect.height))+'px';
  if(motion.matches)_cm.animate([{opacity:.4,transform:'translateY(-3px)'},{opacity:1,transform:'none'}],110);
}
function dismissMenu(){if(_cm)_cm.style.display='none';}
window.addEventListener('blur',dismissMenu);
document.addEventListener('visibilitychange',dismissMenu);
document.addEventListener('keydown',e=>{if(e.key==='Escape')dismissMenu();},true);
document.addEventListener('contextmenu',function(e){e.preventDefault();_showCtx(e);},true);
document.addEventListener('click',function(e){if(_cm&&!_cm.contains(e.target))_cm.style.display='none';},true);

const originalOpen=window.open;
window.open=function(url,target,features){
  const name=String(target||'_blank').toLowerCase();
  if(url && !['_self','_parent','_top'].includes(name)){
    let dest;
    try{dest=new URL(url,document.baseURI);}catch(_){}
    if(dest && /^https?:$/.test(dest.protocol)){
      __ghostOpenInNewTab(dest.href);
      return null;
    }
  }
  return originalOpen.apply(this,arguments);
};
function openLink(e){
  if(e.defaultPrevented || e.altKey || e.button>1)return;
  const a=e.target.closest('a[href]:not([download])');
  if(!a || !/^https?:$/.test(a.protocol))return;
  const modified=e.button===1||e.ctrlKey||e.metaKey;
  if(!modified && !['_blank','_new','blank'].includes(a.target.toLowerCase()))return;
  e.preventDefault();
  e.stopPropagation();
  if(modified&&!e.shiftKey)__ghostOpenBackground(a.href);
  else __ghostOpenInNewTab(a.href);
}
document.addEventListener('click',openLink,true);
document.addEventListener('auxclick',openLink,true);

document.addEventListener('click',function(e){
  var a=e.target.closest('a[download]');
  if(!a||!a.href)return;
  var fname=a.download||a.href.split('/').pop()||'download';
  try{__ghostDownloadStarted(a.href,fname,0);}catch(_){}
},true);

window.addEventListener('load',function(){
  try{
    var u=window.location.href;
    if(u&&!u.startsWith('data:')&&!u.startsWith('about:'))__ghostRecordHistory(u,document.title||'');
  }catch(_){}
});
})();
