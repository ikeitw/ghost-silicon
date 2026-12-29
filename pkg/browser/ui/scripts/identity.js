(function(){
'use strict';
const _ghost=Object.freeze(GS_PROFILE_JSON);
Object.defineProperty(window,'__ghost',{value:_ghost,writable:false});
function def(obj,prop,val){try{Object.defineProperty(obj,prop,{get:function(){return val;},configurable:false,enumerable:true});}catch(e){}}
var nav=window.navigator;
def(nav,'userAgent',_ghost.userAgent);def(nav,'appVersion',_ghost.appVersion);
def(nav,'vendor',_ghost.vendor);def(nav,'vendorSub',_ghost.vendorSub);
def(nav,'product',_ghost.product);def(nav,'productSub',_ghost.productSub);
def(nav,'languages',Object.freeze(_ghost.languages.slice()));
def(nav,'language',_ghost.language);def(nav,'doNotTrack',_ghost.doNotTrack||null);
def(nav,'cookieEnabled',_ghost.cookieEnabled);
def(nav,'hardwareConcurrency',_ghost.hardwareConcurrency);
def(nav,'deviceMemory',_ghost.deviceMemory);
def(nav,'maxTouchPoints',_ghost.maxTouchPoints);
def(nav,'platform',_ghost.platform);
var scr=window.screen;
def(scr,'width',_ghost.screenWidth);def(scr,'height',_ghost.screenHeight);
def(scr,'availWidth',_ghost.screenAvailWidth);def(scr,'availHeight',_ghost.screenAvailHeight);
def(scr,'colorDepth',_ghost.colorDepth);def(scr,'pixelDepth',_ghost.pixelDepth);
def(window,'devicePixelRatio',_ghost.devicePixelRatio);
if(_ghost.canvasSeed!==0){var oTDU=HTMLCanvasElement.prototype.toDataURL;var oGID=CanvasRenderingContext2D.prototype.getImageData;var _s=_ghost.canvasSeed;function lcg(s){return((s*1664525+1013904223)&0xFFFFFFFF)>>>0;}HTMLCanvasElement.prototype.toDataURL=function(type,quality){var ctx=this.getContext('2d');if(ctx){var id=oGID.call(ctx,0,0,this.width,this.height);var s=_s;for(var i=0;i<id.data.length;i+=4){s=lcg(s);id.data[i]^=(s&0x01);id.data[i+1]^=((s>>1)&0x01);id.data[i+2]^=((s>>2)&0x01);}ctx.putImageData(id,0,0);}return oTDU.call(this,type,quality);};}
var oGP=WebGLRenderingContext.prototype.getParameter;WebGLRenderingContext.prototype.getParameter=function(p){var e=this.getExtension('WEBGL_debug_renderer_info');if(e){if(p===e.UNMASKED_VENDOR_WEBGL)return _ghost.gpuVendor;if(p===e.UNMASKED_RENDERER_WEBGL)return _ghost.gpuRenderer;}return oGP.call(this,p);};
if(_ghost.timezone){var oRO=Intl.DateTimeFormat.prototype.resolvedOptions;Intl.DateTimeFormat.prototype.resolvedOptions=function(){var o=oRO.call(this);o.timeZone=_ghost.timezone;return o;};var _tzOff=(function(){try{var now=Date.now();var parts=new Intl.DateTimeFormat('en-US',{timeZone:_ghost.timezone,year:'numeric',month:'numeric',day:'numeric',hour:'numeric',minute:'numeric',second:'numeric',hour12:false}).formatToParts(new Date(now));var v={};parts.forEach(function(p){if(p.type!=='literal')v[p.type]=parseInt(p.value,10);});var tzMs=Date.UTC(v.year,v.month-1,v.day,v.hour%24,v.minute,v.second);return Math.round((now-tzMs)/60000);}catch(e){return 0;}})();Date.prototype.getTimezoneOffset=function(){return _tzOff;};}
if(typeof navigator.getBattery==='function'){try{Object.defineProperty(navigator,'getBattery',{value:function(){return Promise.resolve({charging:true,chargingTime:0,dischargingTime:Infinity,level:1.0,addEventListener:function(){},removeEventListener:function(){},dispatchEvent:function(){return true;}});},configurable:false,writable:false,enumerable:true});}catch(e){}}
try{var _ep=Object.setPrototypeOf([],PluginArray.prototype);var _em=Object.setPrototypeOf([],MimeTypeArray.prototype);Object.defineProperty(navigator,'plugins',{get:function(){return _ep;},configurable:false,enumerable:true});Object.defineProperty(navigator,'mimeTypes',{get:function(){return _em;},configurable:false,enumerable:true});try{Object.defineProperty(navigator,'pdfViewerEnabled',{get:function(){return false;},configurable:false,enumerable:true});}catch(e){}}catch(e){}
(function(){var _mm=window.matchMedia;window.matchMedia=function(q){if(typeof q==='string'&&/prefers-color-scheme/.test(q)){var mql={matches:false,media:q,onchange:null};mql.addListener=mql.removeListener=mql.addEventListener=mql.removeEventListener=function(){};mql.dispatchEvent=function(){return false;};return mql;}return _mm.call(window,q);};})();
if(_ghost.fontSeed!==0){var _origMT=CanvasRenderingContext2D.prototype.measureText;var _fSeed=_ghost.fontSeed>>>0;CanvasRenderingContext2D.prototype.measureText=function(text){var r=_origMT.call(this,text);var h=_fSeed;for(var i=0;i<text.length;i++){h=(Math.imul(h^text.charCodeAt(i),0x9e3779b9))>>>0;}var noise=(h/0xFFFFFFFF)*0.02;var out={width:r.width+noise};['actualBoundingBoxLeft','actualBoundingBoxRight','fontBoundingBoxAscent','fontBoundingBoxDescent','actualBoundingBoxAscent','actualBoundingBoxDescent'].forEach(function(k){if(k in r)out[k]=r[k];});return out;};}
if(_ghost.canvasSeed!==0){var _oTB=HTMLCanvasElement.prototype.toBlob;HTMLCanvasElement.prototype.toBlob=function(cb,type,quality){var ctx=this.getContext('2d');if(ctx){var id=oGID.call(ctx,0,0,this.width,this.height);var s2=_s;for(var i=0;i<id.data.length;i+=4){s2=lcg(s2);id.data[i]^=(s2&0x01);id.data[i+1]^=((s2>>1)&0x01);id.data[i+2]^=((s2>>2)&0x01);}ctx.putImageData(id,0,0);}_oTB.call(this,cb,type,quality);};}
if(typeof WebGL2RenderingContext!=='undefined'){var _oGP2=WebGL2RenderingContext.prototype.getParameter;WebGL2RenderingContext.prototype.getParameter=function(p){var e=this.getExtension('WEBGL_debug_renderer_info');if(e){if(p===e.UNMASKED_VENDOR_WEBGL)return _ghost.gpuVendor;if(p===e.UNMASKED_RENDERER_WEBGL)return _ghost.gpuRenderer;}return _oGP2.call(this,p);};}
if(_ghost.audioSeed!==0&&typeof AudioBuffer!=='undefined'){var _aGCD=AudioBuffer.prototype.getChannelData;var _aSeed=_ghost.audioSeed;AudioBuffer.prototype.getChannelData=function(ch){var arr=_aGCD.call(this,ch);var s=(_aSeed^(ch*0x9e3779b9))>>>0;for(var i=0;i<arr.length;i+=100){s=(Math.imul(s,1664525)+1013904223)>>>0;arr[i]+=(s/0xFFFFFFFF-0.5)*1e-7;}return arr;};}
if(window.performance&&performance.now){var _oPNow=performance.now.bind(performance);performance.now=function(){return Math.floor(_oPNow()*10)/10;};}
try{if('connection' in navigator){Object.defineProperty(navigator,'connection',{get:function(){return undefined;},configurable:false,enumerable:true});}}catch(e){}
})();
