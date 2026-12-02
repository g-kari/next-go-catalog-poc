using Workerd = import "/workerd/workerd.capnp";
const config :Workerd.Config = (
 services = [(name = "catalog", worker = (
   compatibilityDate = "2026-11-24",
   modules = [(name = "worker.mjs", esModule = embed "worker.mjs"),
              (name = "wasm_exec.js", esModule = embed "wasm_exec.js"),
              (name = "catalog.wasm", wasm = embed "catalog.wasm")]
 ))],
 sockets = [(name = "http", address = "127.0.0.1:9817", http = (), service = "catalog")]
);
