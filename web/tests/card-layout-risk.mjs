import { readFile } from "node:fs/promises";
import { test } from "node:test";
import assert from "node:assert/strict";
import ts from "typescript";

const parse = path => readFile(new URL(path, import.meta.url), "utf8");
const toModule = source => "data:text/javascript;base64," + Buffer.from(source).toString("base64");
const compile = source => ts.transpileModule(source, {
  compilerOptions: { target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.ESNext },
}).outputText;
const design = toModule(compile(await parse("../src/cardDesign.ts"))
  .replace('"./random"', JSON.stringify(toModule(compile(await parse("../src/random.ts"))))));
const viewports = toModule("export default " + await parse("../../server/card_viewports.json"));
const { previewLayoutRisks } = await import(toModule(compile(await parse("../src/cardLayoutRisk.ts"))
  .replace('"../../server/card_viewports.json"', JSON.stringify(viewports))
  .replace('"./cardDesign"', JSON.stringify(design))));
const fixture = async name => JSON.parse(await parse("../../ios/VaoPush/VaoPushTests/Fixtures/" + name + ".json"));

test("native fixed-width risk appears for the archived v10 row and clears with v11", async () => {
  const state = await fixture("market-state");
  const legacy = await fixture("market-v10");
  const corrected = await fixture("market-v11");
  const textWidth = (text, size) => [...text].reduce((width, char) => width + (/\p{Script=Han}/u.test(char) ? size : size / 2), 0);
  assert.deepEqual(previewLayoutRisks(legacy.layout, state, "large", "zh", 12, textWidth),
    [{ id: "row_value", reason: "fixed-text" }]);
  assert.deepEqual(previewLayoutRisks(corrected.layout, state, "large", "zh", 12, textWidth), []);
  assert.deepEqual(previewLayoutRisks(legacy.fallback.layout, state, "large", "zh", 12, textWidth, true), []);
});
