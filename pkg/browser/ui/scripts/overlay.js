(function(){
'use strict';
try{if(window!==window.top)return;}catch(e){return;}
var _searchURL=GS_SEARCH_URL;

var _dlShelf=document.createElement('div');_dlShelf.id='_gs_dl_shelf';
_dlShelf.style.cssText=
  'position:fixed;bottom:0;left:0;right:0;z-index:2147483646;'+
  'background:rgba(18,18,44,.97);border-top:1px solid rgba(255,255,255,.1);'+
  'transform:translateY(100%);transition:transform .22s cubic-bezier(0.4,0,0.2,1);'+
  'padding:10px 16px 14px;display:flex;flex-direction:column;gap:6px;'+
  'max-height:220px;overflow-y:auto;font-family:Segoe UI,system-ui,sans-serif;'+
  'font-size:12px;color:#E8E8F4;box-sizing:border-box';
_dlShelf.innerHTML=
  '<div id="_gs_dl_hdr_row" style="display:flex;justify-content:space-between;align-items:center;padding-bottom:6px;border-bottom:1px solid rgba(255,255,255,.08);margin-bottom:4px">'+
  '<span style="font-size:12px;font-weight:600;color:rgba(255,255,255,.7)">Downloads</span>'+
  '<button id="_gs_dl_x" style="background:transparent;border:none;color:rgba(255,255,255,.4);font-size:13px;cursor:pointer;padding:0 4px;border-radius:3px">&#10005;</button></div>';
function _dlMountShelf(){
  if(!document.getElementById('_gs_dl_shelf')){
    try{document.documentElement.appendChild(_dlShelf);}catch(_){return;}
    var x=document.getElementById('_gs_dl_x');
    if(x)x.addEventListener('click',function(){_dlClose();});
  }
}
const motion=matchMedia('(prefers-reduced-motion:no-preference)');
let shelfOpen=false,closeTimer,request=0;
function showShelf(open){
  clearTimeout(closeTimer);
  shelfOpen=open;
  _dlShelf.inert=!open;
  _dlShelf.style.transitionDuration=motion.matches?'.18s':'0s';
  _dlShelf.style.transform=open?'translateY(0)':'translateY(100%)';
}
function _dlClose(){++request;showShelf(false);}
window._gsDlClose=_dlClose;
window._gsDlToggle=async function(){
  if(shelfOpen){_dlClose();return;}
  _dlMountShelf();
  showShelf(true);
  const id=++request;
  try{
    const data=await __ghostGetDownloads();
    if(id===request)window._dlPush(JSON.parse(data),true);
  }catch(_){if(id===request)_dlClose();}
};
window._dlPush=function(items,manual=false){
  ++request;
  _dlMountShelf();
  showShelf(true);
  var hdr=document.getElementById('_gs_dl_hdr_row');
  while(_dlShelf.lastChild&&_dlShelf.lastChild!==hdr)_dlShelf.removeChild(_dlShelf.lastChild);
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
    row.innerHTML=
      '<div style="display:flex;align-items:center;gap:6px">'+
      '<span style="overflow:hidden;text-overflow:ellipsis;white-space:nowrap;flex:1"></span>'+
      '<span style="font-size:11px;color:rgba(255,255,255,.45);flex-shrink:0">'+st+'</span></div>'+
      (it.State===0?
        '<div style="height:3px;background:rgba(255,255,255,.1);border-radius:2px;overflow:hidden;margin-top:3px">'+
        '<div style="height:100%;background:linear-gradient(90deg,#7B61FF,#B89CFF);width:'+pct+'%"></div></div>':
        '');
    row.querySelector('span').textContent=fname;
    _dlShelf.appendChild(row);
  });
  if(!manual&&!hasActive)closeTimer=setTimeout(_dlClose,4000);
};

var _fb=null;
function _ensureFb(){
  if(_fb&&document.getElementById('_gs_find'))return;
  _fb=document.createElement('div');_fb.id='_gs_find';
  _fb.style.cssText=
    'position:fixed;bottom:0;right:0;z-index:2147483646;'+
    'background:rgba(20,20,50,.95);border:1px solid rgba(255,255,255,.15);'+
    'border-radius:8px 8px 0 0;padding:8px 10px;gap:6px;align-items:center;'+
    'box-shadow:0 -2px 12px rgba(0,0,0,.5);font-family:Segoe UI,system-ui,sans-serif';
  _fb.style.display='none';
  var btnCss='background:transparent;border:1px solid rgba(255,255,255,.2);color:rgba(255,255,255,.8);font-size:12px;padding:4px 8px;border-radius:4px;cursor:pointer';
  _fb.innerHTML=
    '<input id="_gs_fi" autocomplete="off" placeholder="Find…" '+
    'style="border:1px solid rgba(255,255,255,.2);border-radius:6px;background:rgba(255,255,255,.08);color:#fff;font-size:13px;padding:4px 10px;outline:none;width:200px">'+
    '<button id="_gs_fp" title="Previous" style="'+btnCss+'">&#8593;</button>'+
    '<button id="_gs_fn" title="Next" style="'+btnCss+'">&#8595;</button>'+
    '<button id="_gs_fx" title="Close" style="'+btnCss+'">&#10005;</button>';
  try{document.documentElement.appendChild(_fb);}catch(_){_fb=null;return;}
  var _fi=document.getElementById('_gs_fi');
  _fi.addEventListener('input',function(){if(_fi.value)window.find(_fi.value,false,false,true,false,false,false);});
  _fi.addEventListener('keydown',function(e){
    if(e.key==='Enter'){e.preventDefault();window.find(_fi.value,false,e.shiftKey,true,false,false,false);}
    if(e.key==='Escape'){_fb.style.display='none';}
  });
  document.getElementById('_gs_fp').addEventListener('click',function(){var fi=document.getElementById('_gs_fi');if(fi)window.find(fi.value,false,true,true,false,false,false);});
  document.getElementById('_gs_fn').addEventListener('click',function(){var fi=document.getElementById('_gs_fi');if(fi)window.find(fi.value,false,false,true,false,false,false);});
  document.getElementById('_gs_fx').addEventListener('click',function(){_fb.style.display='none';});
}
window._gsOpenFind=function(){_ensureFb();if(!_fb)return;_fb.style.display='flex';setTimeout(function(){var fi=document.getElementById('_gs_fi');if(fi){fi.focus();fi.select();}},50);};
document.addEventListener('keydown',function(e){if(e.key==='Escape'){if(_fb)_fb.style.display='none';}},true);

var _cm=null;
function _ensureCm(){
  if(_cm&&document.getElementById('_gs_ctx'))return;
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
  _ensureCm();if(!_cm)return;_cm.innerHTML='';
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
