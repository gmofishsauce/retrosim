import { test } from "node:test";
import assert from "node:assert/strict";

import { categoryOf, categoryOrder, partOrder, paletteSections } from "./palettesort.js";

const ttl = (n, category) => ({ id: `type-${n}`, name: n, category });
const gal = (pn, category) => ({ id: `type-${pn}`, name: "22V10", partnumber: pn, category });

test("categoryOf falls back to 'other' when a type has none (FR-104a)", () => {
  assert.equal(categoryOf({ name: "74138" }), "other");
  assert.equal(categoryOf({ name: "74138", category: "" }), "other");
  assert.equal(categoryOf(ttl("74138", "decoders")), "decoders");
});

test("categoryOrder is alphabetical with 'other' last (FR-006c)", () => {
  const names = ["shift registers", "other", "counters", "zzz", "logic gates"];
  assert.deepEqual(names.sort(categoryOrder), ["counters", "logic gates", "shift registers", "zzz", "other"]);
});

test("partOrder keeps FR-006's within-section order", () => {
  const types = [gal("PC-B"), ttl("74138"), gal("PC-A"), ttl("7400")];
  assert.deepEqual(
    types.sort(partOrder).map((t) => t.id),
    ["type-7400", "type-74138", "type-PC-A", "type-PC-B"],
  );
});

test("paletteSections groups, orders sections and tiles, skips empty categories (FR-006c)", () => {
  const sections = paletteSections([
    ttl("74164", "shift registers"),
    ttl("74138", "decoders"),
    ttl("7432", "logic gates"),
    ttl("7400", "logic gates"),
    { id: "type-X", name: "7499" }, // no category ⇒ other
    gal("PC-A", "programmable logic"),
  ]);
  assert.deepEqual(
    sections.map((s) => [s.category, s.types.map((t) => t.id)]),
    [
      ["decoders", ["type-74138"]],
      ["logic gates", ["type-7400", "type-7432"]],
      ["programmable logic", ["type-PC-A"]],
      ["shift registers", ["type-74164"]],
      ["other", ["type-X"]],
    ],
  );
  assert.deepEqual(paletteSections([]), []);
});
