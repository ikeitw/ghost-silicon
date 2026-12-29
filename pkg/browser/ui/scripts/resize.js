(function(){
'use strict';
try{if(window!==window.top)return;}catch(e){return;}
var HT={l:10,r:11,b:15,bl:16,br:17};
var E=8;
var CS={10:'w-resize',11:'e-resize',15:'s-resize',16:'sw-resize',17:'se-resize'};
function getHT(e){
  var x=e.clientX,y=e.clientY,w=window.innerWidth,h=window.innerHeight;
  var L=x<E,R=x>=w-E,B=y>=h-E;
  if(L&&B)return HT.bl;if(R&&B)return HT.br;
  if(B)return HT.b;
  if(L)return HT.l;if(R)return HT.r;
  return 0;
}
document.addEventListener('mousemove',function(e){
  document.documentElement.style.cursor=CS[getHT(e)]||'';
},true);
document.addEventListener('mousedown',function(e){
  if(e.button!==0)return;
  var h=getHT(e);
  if(h){e.preventDefault();e.stopPropagation();try{__ghostStartResize(h);}catch(_){}}
},true);
})();
