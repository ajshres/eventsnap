// Fails the build when the gzipped JavaScript shipped to guests exceeds the budget (NFR-1).
// Usage: node scripts/check-bundle.mjs   (override the budget with GUEST_JS_BUDGET_KB)
import { readdirSync, readFileSync } from "node:fs";
import { gzipSync } from "node:zlib";
import { join, dirname } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const assetsDir = join(root, "dist", "assets");
const budgetKb = Number(process.env.GUEST_JS_BUDGET_KB ?? 150);

const files = readdirSync(assetsDir).filter((name) => name.endsWith(".js"));
let totalBytes = 0;
for (const name of files) {
  const gzipped = gzipSync(readFileSync(join(assetsDir, name))).length;
  totalBytes += gzipped;
  console.log(`${name}  ${(gzipped / 1024).toFixed(1)} KB gzipped`);
}

const totalKb = totalBytes / 1024;
console.log(`total  ${totalKb.toFixed(1)} KB gzipped (budget ${budgetKb} KB)`);

if (totalKb > budgetKb) {
  console.error(`Guest JS bundle is over budget by ${(totalKb - budgetKb).toFixed(1)} KB.`);
  process.exit(1);
}
