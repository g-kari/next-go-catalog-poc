import "./wasm_exec.js";
import wasm from "./catalog.wasm";

const direct = /^\/api\/go\/items\/([0-9]{1,8})$/;
const legacy = /^\/old\/items\/([0-9]{1,8})$/;
let init;
function ready() {
 return init ??= (async () => {
   const go = new globalThis.Go();
   const instance = await WebAssembly.instantiate(wasm, go.importObject);
   void go.run(instance).catch(() => { init = undefined; });
   const call = globalThis.__catalogGoCall;
   delete globalThis.__catalogGoCall;
   if (typeof call !== "function") throw new Error("Go did not register dispatch");
   return call;
 })().catch(err => { init = undefined; throw err; });
}

export default {
 async fetch(request) {
   const url = new URL(request.url);
   if (url.pathname === "/") return new Response("Synthetic catalog: /api/go/items/42 or /old/items/42\n");
   const match = direct.exec(url.pathname) ?? legacy.exec(url.pathname);
   if (!match) return new Response("Not found", {status:404});
   try {
     const call = await ready();
     const dispatch = (kind, target, id) => JSON.parse(call(JSON.stringify({kind, method:request.method, url:target.href, id})));
     let next = url;
     let wentThroughProxy = false;
     if (legacy.test(url.pathname)) {
       const verdict = dispatch("proxy", url, "");
       const headers = new Headers(verdict.headers);
       const rewrite = headers.get("x-middleware-rewrite");
       if (!rewrite || verdict.status !== 200) return new Response("Proxy failed", {status:502});
       next = new URL(rewrite, url);
       if (next.origin !== url.origin || !direct.test(next.pathname)) return new Response("Unsupported rewrite", {status:502});
       wentThroughProxy = headers.get("x-catalog-proxy") === "go";
     }
     const id = direct.exec(next.pathname)[1];
     const out = dispatch("items", next, id);
     const headers = new Headers(out.headers);
     if (wentThroughProxy) headers.set("x-catalog-proxy","go");
     headers.set("cache-control","no-store");
     const noBody = request.method === "HEAD" || [204,205,304].includes(out.status);
     return new Response(noBody ? null : out.body,{status:out.status,headers});
   } catch {
     return new Response("Worker initialization or dispatch failed",{status:500});
   }
 }
};
