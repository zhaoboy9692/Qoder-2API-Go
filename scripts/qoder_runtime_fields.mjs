
import fs from 'node:fs';
import module from 'node:module';
let zt, zoe;
let Rxe = null, hTA = null;
const BTA = new TextEncoder();
let KMt = new TextDecoder('utf-8',{ignoreBOM:true,fatal:true});
let Srr = 0; const Gbu = 2146435072; let If = 0;
let jbu;
const zoeArr = new Array(1024).fill(undefined); zoeArr.push(undefined,null,true,false); zoe = zoeArr; let ITA = zoe.length;
function Mbu(A,e){let t,i;try{let l=zt.__wbindgen_add_to_stack_pointer(-16),B=wE(A,zt.__wbindgen_export2,zt.__wbindgen_export3),c=If,Q=wE(e,zt.__wbindgen_export2,zt.__wbindgen_export3),I=If;zt.credential_storage_decrypt(l,B,c,Q,I);var n=$o().getInt32(l+0,!0),r=$o().getInt32(l+4,!0),o=$o().getInt32(l+8,!0),s=$o().getInt32(l+12,!0),a=n,g=r;if(s)throw a=0,g=0,Lv(o);return t=a,i=g,Hv(a,g)}finally{zt.__wbindgen_add_to_stack_pointer(16),zt.__wbindgen_export4(t,i,1)}}function vbu(A,e){let t,i;try{let l=zt.__wbindgen_add_to_stack_pointer(-16),B=wE(A,zt.__wbindgen_export2,zt.__wbindgen_export3),c=If,Q=wE(e,zt.__wbindgen_export2,zt.__wbindgen_export3),I=If;zt.credential_storage_encrypt(l,B,c,Q,I);var n=$o().getInt32(l+0,!0),r=$o().getInt32(l+4,!0),o=$o().getInt32(l+8,!0),s=$o().getInt32(l+12,!0),a=n,g=r;if(s)throw a=0,g=0,Lv(o);return t=a,i=g,Hv(a,g)}finally{zt.__wbindgen_add_to_stack_pointer(16),zt.__wbindgen_export4(t,i,1)}}
function bms(){return{__proto__:null,"./qoder_auth_wasm_bg.js":{__proto__:null,__wbg_Error_2e59b1b37a9a34c3:function(A,e){return TS(Error(Hv(A,e)))},__wbg___wbindgen_is_function_49868bde5eb1e745:function(A){return"function"==typeof PB(A)},__wbg___wbindgen_is_object_40c5a80572e8f9d3:function(A){let e=PB(A);return"object"==typeof e&&null!==e},__wbg___wbindgen_is_string_b29b5c5a8065ba1a:function(A){return"string"==typeof PB(A)},__wbg___wbindgen_is_undefined_c0cca72b82b86f4d:function(A){return void 0===PB(A)},__wbg___wbindgen_throw_81fc77679af83bc6:function(A,e){throw new Error(Hv(A,e))},__wbg_call_d578befcc3145dee:function(){return ETA(function(A,e,t){return TS(PB(A).call(PB(e),PB(t)))},arguments)},__wbg_crypto_38df2bab126b63dc:function(A){return TS(PB(A).crypto)},__wbg_getRandomValues_c44a50d8cfdaebeb:function(){return ETA(function(A,e){PB(A).getRandomValues(PB(e))},arguments)},__wbg_getRandomValues_d49329ff89a07af1:function(){return ETA(function(A,e){globalThis.crypto.getRandomValues(e_e(A,e))},arguments)},__wbg_length_0c32cb8543c8e4c8:function(A){return PB(A).length},__wbg_msCrypto_bd5a034af96bcba6:function(A){return TS(PB(A).msCrypto)},__wbg_new_99cabae501c0a8a0:function(){return TS(new Map)},__wbg_new_with_length_9cedd08484b73942:function(A){return TS(new Uint8Array(A>>>0))},__wbg_node_84ea875411254db1:function(A){return TS(PB(A).node)},__wbg_now_88621c9c9a4f3ffc:function(){return Date.now()},__wbg_process_44c7a14e11e9f69e:function(A){return TS(PB(A).process)},__wbg_prototypesetcall_3e05eb9545565046:function(A,e,t){Uint8Array.prototype.set.call(e_e(A,e),PB(t))},__wbg_randomFillSync_6c25eac9869eb53c:function(){return ETA(function(A,e){PB(A).randomFillSync(Lv(e))},arguments)},__wbg_require_b4edbdcf3e2a1ef0:function(){return ETA(function(){return TS(module.require)},arguments)},__wbg_set_08463b1df38a7e29:function(A,e,t){return TS(PB(A).set(PB(e),PB(t)))},__wbg_static_accessor_GLOBAL_THIS_a1248013d790bf5f:function(){let A=typeof globalThis>"u"?null:globalThis;return _oe(A)?0:TS(A)},__wbg_static_accessor_GLOBAL_f2e0f995a21329ff:function(){let A=typeof global>"u"?null:global;return _oe(A)?0:TS(A)},__wbg_static_accessor_SELF_24f78b6d23f286ea:function(){let A=typeof self>"u"?null:self;return _oe(A)?0:TS(A)},__wbg_static_accessor_WINDOW_59fd959c540fe405:function(){let A=typeof window>"u"?null:window;return _oe(A)?0:TS(A)},__wbg_subarray_0f98d3fb634508ad:function(A,e,t){return TS(PB(A).subarray(e>>>0,t>>>0))},__wbg_versions_276b2795b1c6a219:function(A){return TS(PB(A).versions)},__wbindgen_cast_0000000000000001:function(A,e){return TS(e_e(A,e))},__wbindgen_cast_0000000000000002:function(A,e){return TS(Hv(A,e))},__wbindgen_object_clone_ref:function(A){return TS(PB(A))},__wbindgen_object_drop_ref:function(A){Lv(A)}}}}function TS(A){ITA===zoe.length&&zoe.push(zoe.length+1);let e=ITA;return ITA=zoe[e],zoe[e]=A,e}function Jbu(A){A<1028||(zoe[A]=ITA,ITA=A)}function e_e(A,e){return A>>>=0,A_e().subarray(A/1,A/1+e)}function $o(){return(null===Rxe||!0===Rxe.buffer.detached||void 0===Rxe.buffer.detached&&Rxe.buffer!==zt.memory.buffer)&&(Rxe=new DataView(zt.memory.buffer)),Rxe}function Hv(A,e){return Ybu(A>>>=0,e)}function A_e(){return(null===hTA||0===hTA.byteLength)&&(hTA=new Uint8Array(zt.memory.buffer)),hTA}function PB(A){return zoe[A]}function ETA(A,e){try{return A.apply(this,e)}catch(A){zt.__wbindgen_export(TS(A))}}function _oe(A){return null==A}function Drr(A,e){let t=e(1*A.length,1)>>>0;return A_e().set(A,t/1),If=A.length,t}function wE(A,e,t){if(void 0===t){let t=BTA.encode(A),i=e(t.length,1)>>>0;return A_e().subarray(i,i+t.length).set(t),If=t.length,i}let i=A.length,n=e(i,1)>>>0,r=A_e(),o=0;for(;o<i;o++){let e=A.charCodeAt(o);if(e>127)break;r[n+o]=e}if(o!==i){0!==o&&(A=A.slice(o)),n=t(n,i,i=o+3*A.length,1)>>>0;let e=A_e().subarray(n+o,n+i);o+=BTA.encodeInto(A,e).written,n=t(n,i,o,1)>>>0}return If=o,n}function Lv(A){let e=PB(A);return Jbu(A),e}function Ybu(A,e){return(Srr+=e)>=Gbu&&((KMt=new TextDecoder("utf-8",{ignoreBOM:!0,fatal:!0})).decode(),Srr=e),KMt.decode(A_e().subarray(A,A+e))}function xms(A,e){return zt=A.exports,jbu=e,Rxe=null,hTA=null,zt}
// Called by the Go bridge; reads one JSON object from stdin and prints the
// runtime fields. The WASM is Qoder's own auth module (loaded from the
// installed app unless QODER_AUTH_WASM is set), so this stays in sync with
// the app's password/identity format.
function genRuntime(A) {
  let e, t;
  try {
    let g = zt.__wbindgen_add_to_stack_pointer(-16), l = wE(A, zt.__wbindgen_export2, zt.__wbindgen_export3), B = If;
    zt.generate_runtime_auth_fields(g, l, B);
    var i = $o().getInt32(g + 0, !0), n = $o().getInt32(g + 4, !0), r = $o().getInt32(g + 8, !0), o = $o().getInt32(g + 12, !0), s = i, a = n;
    if (o) throw new Error("generate_runtime_auth_fields failed");
    return e = s, t = a, Hv(s, a);
  } finally { zt.__wbindgen_add_to_stack_pointer(16); zt.__wbindgen_export4(e, t, 1); }
}
function findWasm() {
  if (process.env.QODER_AUTH_WASM) return fs.readFileSync(process.env.QODER_AUTH_WASM);
  const paths = [
    process.env.QODER_APP_WORKER,
    '/Applications/Qoder.app/Contents/Resources/app.asar.unpacked/node_modules/@qoder-ai/qoder-agent-sdk/dist/_worker/qoder-worker-runtime.obf.mjs',
  ].filter(Boolean);
  for (const p of paths) {
    if (!fs.existsSync(p)) continue;
    const src = fs.readFileSync(p, 'utf8');
    for (const m of src.matchAll(/AGFzbQ[A-Za-z0-9+/=]{50000,}/g)) {
      let data;
      try { data = Buffer.from(m[0], 'base64'); } catch { continue; }
      try {
        const mod = new WebAssembly.Module(data);
        if (WebAssembly.Module.exports(mod).some(x => x.name === 'generate_runtime_auth_fields')) return data;
      } catch { /* not the auth module */ }
    }
  }
  throw new Error('Qoder auth WASM not found (install Qoder.app or set QODER_AUTH_WASM)');
}
const input = JSON.parse(fs.readFileSync(0, 'utf8'));
const wasmBytes = findWasm();
const inst = new WebAssembly.Instance(new WebAssembly.Module(wasmBytes), bms());
zt = inst.exports;
const out = JSON.parse(genRuntime(JSON.stringify({
  uid: input.uid || '',
  security_oauth_token: input.security_oauth_token || '',
  organization_id: input.organization_id || '',
  organization_tags: input.organization_tags || [],
  data_policy_agreed: input.data_policy_agreed !== false,
})));
process.stdout.write(JSON.stringify({encrypt_user_info: out.encrypt_user_info, key: out.key}));
