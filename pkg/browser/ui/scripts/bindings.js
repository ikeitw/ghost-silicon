(function(){
 if (window !== window.top) return;
 const pending = new Map();
 const doc = Math.random().toString(36);
 let seq = 0;
 window.__gsReply = (key,id,value) => {
   if (key !== doc || !pending.has(id)) return;
   pending.get(id)(value);
   pending.delete(id);
 };
 window.__gsBind = (name,returns,method=name) => {
   window[name] = (...args) => {
     const id = returns ? ++seq : 0;
     const result = returns ? new Promise(resolve => pending.set(id,resolve)) : Promise.resolve();
     window.chrome.webview.postMessage(JSON.stringify({name:method,args,id,doc}));
     return result;
   };
 };
})();
