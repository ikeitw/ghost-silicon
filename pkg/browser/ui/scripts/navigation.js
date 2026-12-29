(function(){
if(window!==window.top)return;
function pageURL(){return location.protocol==='data:'?window.__ghostPageURL:location.href;}
let lastURL,lastTitle;
function report(){
 const url=pageURL();
 if(!url||(url===lastURL&&document.title===lastTitle))return;
 lastURL=url;lastTitle=document.title;
 window.__ghostPageChanged(url,document.title);
}
document.addEventListener('DOMContentLoaded',()=>{
 report();
 if(document.head)new MutationObserver(report).observe(document.head,{childList:true,characterData:true,subtree:true});
});
window.addEventListener('pageshow',report);
window.addEventListener('load',()=>{report();window.__ghostOnNavDone(pageURL()||'');});
window.addEventListener('hashchange',report);
window.addEventListener('popstate',report);
if(window.navigation){
 navigation.addEventListener('navigate',e=>window.__ghostOnNavStart(e.destination.url));
 navigation.addEventListener('currententrychange',report);
}
})();
