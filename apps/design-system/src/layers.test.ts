// Atomic design rule: a layer may import only from layers below it (and from internal/).
// atoms < molecules < organisms < templates. Pages live in the apps, never here.
import { readdirSync, readFileSync, statSync } from "node:fs";
import { join, relative, sep } from "node:path";

const root = __dirname;
const order = ["atoms", "molecules", "organisms", "templates"];

function files(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name);
    if (statSync(p).isDirectory()) return files(p);
    return /\.tsx?$/.test(name) && !/\.test\.tsx?$/.test(name) ? [p] : [];
  });
}

it("layers only import from lower layers", () => {
  const violations: string[] = [];
  for (const layer of order) {
    for (const file of files(join(root, layer))) {
      const src = readFileSync(file, "utf8");
      for (const [, spec] of src.matchAll(/from\s+["'](\.[^"']+)["']/g)) {
        const target = relative(root, join(file, "..", spec)).split(sep)[0];
        if (order.indexOf(target) > order.indexOf(layer)) {
          violations.push(`${relative(root, file)} imports ${spec} (${layer} → ${target})`);
        }
      }
    }
  }
  expect(violations).toEqual([]);
});
