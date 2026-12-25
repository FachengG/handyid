// Optional smoke test for the wasip1/wasm CLI artifact using Node's WASI
// implementation. Usage: node bindings/js/test_wasi.mjs
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { WASI } from "node:wasi";

const wasmPath = new URL("../../dist/wasm/handyid-wasi.wasm", import.meta.url);
const bytes = await readFile(wasmPath);

async function runWasi(args) {
  const wasi = new WASI({
    version: "preview1",
    args: ["handyid", ...args],
    env: {},
    returnOnExit: true,
  });
  const { instance } = await WebAssembly.instantiate(bytes, wasi.getImportObject());
  const exitCode = wasi.start(instance);
  return exitCode;
}

assert.equal(await runWasi(["encode", "-seed", "42", "-slot", "1"]), 0);
assert.equal(await runWasi(["decode", "-seed", "42", "-code", "y4PR"]), 0);
assert.equal(await runWasi(["decode", "-seed", "42", "-code", "bad"]), 1);
console.log("wasi wasm cli: ok");
