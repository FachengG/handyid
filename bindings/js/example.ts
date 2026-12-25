// TypeScript type-checked example for the handyid WebAssembly binding.
//
//   npx -y -p typescript@latest tsc -p bindings/js/tsconfig.json
//   node bindings/js/example.ts   # Node 22+ native TypeScript type stripping
import { HandyIDError, loadHandyID } from "handyid";

const handyid = await loadHandyID();

const code: string = handyid.encode("42", 1); // bigint | number | string
const slot: bigint = handyid.decode("42", code);
const checked = handyid.validate("42", `  ${code}\n`, { trim: true });
const alphabet: string = handyid.alphabet("42");
const ok: boolean = handyid.valid("42", "Hae3");
const normalized: string = handyid.normalize("  y4PR\n");

if (code !== "y4PR" || slot !== 1n || checked.slot !== 1n || checked.code !== "y4PR") {
  throw new Error("unexpected handyid TypeScript binding result");
}
if (alphabet !== "n7RehD3arPTFt54fyHjJ" || !ok || normalized !== "y4PR") {
  throw new Error("unexpected handyid TypeScript helper result");
}

// BigInt slots above Number.MAX_SAFE_INTEGER stay exact.
const lastSlot: bigint = handyid.constants.totalSlots;
const lastCode: string = handyid.encode("42", lastSlot);
if (lastCode !== "TtaTfDy5eejP") {
  throw new Error("unexpected last-slot code");
}

try {
  handyid.decode("42", "57dF");
  throw new Error("expected InvalidCode error");
} catch (error) {
  if (!(error instanceof HandyIDError)) {
    throw error;
  }
  if (error.code !== "invalid_code") {
    throw error;
  }
}

console.log("typescript bindings: ok");
