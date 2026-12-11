// Palette ordering (§6.11): which upper-region section a part belongs to and
// where it sorts, kept DOM-free so node:test can reach it. app.js renders what
// these functions decide.

import { typeIdentity } from "../model/design.js";

// isGal marks a GAL part (FR-066b): its display name is its part number (FR-005b).
export const isGal = (type) => Boolean(type.partnumber);

// isMem marks a generator-defined memory device (FR-114c): a free-form display
// name like a GAL part (so it sorts after the 74-series parts), tagged by its
// `mem` spec block.
export const isMem = (type) => Boolean(type.mem);

// OTHER is the category of a type that declares none (FR-104a).
export const OTHER = "other";

// categoryOf is the palette section a type is filed under (FR-006c). The server
// always fills `category`, normalized (§6.3); the fallback is only a guard.
export const categoryOf = (type) => type.category || OTHER;

// categoryOrder sorts section names alphabetically, with "other" always last
// (FR-006c).
export function categoryOrder(a, b) {
  if (a === b) return 0;
  if (a === OTHER) return 1;
  if (b === OTHER) return -1;
  return a.localeCompare(b);
}

// partOrder orders the tiles within a section (FR-006): 74-series ascending by
// numeric part number (the "74" family prefix dropped), then the free-form-named
// parts (GAL parts, memory devices), ties and the free-form group by library id.
export function partOrder(a, b) {
  const sortNum = (t) => (isGal(t) || isMem(t) ? Infinity : Number(t.name.slice(2)));
  const an = sortNum(a);
  const bn = sortNum(b);
  if (an !== bn) return an - bn;
  const ai = typeIdentity(a), bi = typeIdentity(b);
  return ai < bi ? -1 : ai > bi ? 1 : 0;
}

// paletteSections groups types into ordered sections (FR-006c): one per category
// present, sorted by categoryOrder, each holding its types in partOrder. A
// category with no types has no section.
export function paletteSections(types) {
  const byCat = new Map();
  for (const t of types) {
    const c = categoryOf(t);
    if (!byCat.has(c)) byCat.set(c, []);
    byCat.get(c).push(t);
  }
  return [...byCat.keys()]
    .sort(categoryOrder)
    .map((category) => ({ category, types: byCat.get(category).sort(partOrder) }));
}
