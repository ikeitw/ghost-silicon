(function(){
'use strict';
try{if(window!==window.top)return;}catch(e){return;}
window.addEventListener('keydown',function(e){
  if(!e.ctrlKey)return;
  switch(e.key){
    case 'f':case 'F':
      e.preventDefault();if(typeof window._gsOpenFind==='function')window._gsOpenFind();break;
  }
});
})();
