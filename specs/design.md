# Design: TTL Circuit Design Editor (Visual Editor + Local Server)

> Audience: a developer implementing this system with no access to the
> requirements interviews or to the architect. §2 restates the requirements of
> the **original editor-only phase**; the many features added since (status
> bar, resilience, the simulators, memory devices, test vectors, hierarchy,
> the fast C engine, export — roughly FR-072 onward) are **not** restated
> there — they are specified directly in §6/§7 and indexed in §10.
> `requirements.md` is the complete, current requirement index and remains
> the authoritative source if a conflict is found. (Re-scoped 2026-07-08;
> supersedes the claim that this document restates all requirements.)
>
> This document, together with `requirements.md`, is the single source of truth
> for the system's intended state and is kept current. `CHANGELOG.md` is a
> chronological index of change requests (history and rationale only) — it is
> not needed to determine current behavior.

---

## 1. Overview

We are building a **localhost-only** schematic-style editor for designing
digital circuits from classic TTL (74xx-series) components. It has two parts:

1. A **browser single-page application (SPA)** written in plain JavaScript (ES
   modules, no build step). It renders a grid-backed drawing canvas on which the
   user places rectangular IC components and wires/buses them together.
2. A small **Go HTTP server** bound to `127.0.0.1` that loads a library of
   component-definition files at startup, serves the SPA and its API, and
   reads/writes design files on the local filesystem.

Both simulation engines from the vision statement are **in scope and
implemented**: the slow (debug) simulator runs live in the browser (§6.13), and
the fast engine is a code generator emitting a standalone C simulator (§6.17).
The editor's saved files capture geometry **and** electrical connectivity, which
is what made those engines straightforward to add. (Updated 2026-07-08;
supersedes the original "simulation engine and transpiler out of scope for this
phase", which matched only the first editor-only phase.)

---

## 2. Requirements Summary

The analyst's IDs are preserved exactly (`FR-###`, `NFR-###`, `IR-###`,
`OQ-###`). Grouping follows the analyst's grouping. **Scope note (2026-07-08):**
this summary covers the original editor-phase requirements; FRs added later
(status bar, resilience, simulators, memory devices, test vectors, hierarchy,
fast engine, export — roughly FR-072 onward, plus later suffixed additions)
are not summarized here — see `requirements.md` for the full index and §6/§10
for their design. Entries below are corrected in place when their FRs are
reworked.

### 2.1 Functional Requirements

**Application Shell and Startup**
- **FR-001** — JS SPA served by a Go HTTP server bound exclusively to localhost.
- **FR-002** — On startup the server loads all component-definition (YAML) files
  from a configured component-library directory.
- **FR-003** — The SPA fetches the component library at startup and populates the
  palette *before* allowing canvas interaction.
- **FR-004** — App opens in **select-tool** mode with an empty, unsaved design
  named `unnamed schematic <datetime>` (local date/time).

**Component Palette**
- **FR-005** — One fixed-size palette tile per loaded component type, labeled
  with the type's full external **display name** (the unabbreviated type name;
  a GAL part's `partnumber`, FR-005b), which also leads the tooltip. (Reworked
  2026-06-22; supersedes the abbreviated leading-`74`-stripped tile label.)
- **FR-005a**: the tile tooltip also carries the type's one-line `description`
  (FR-104) when present, as `"<name>: <description>"`; a type with no description
  keeps the plain full-name tooltip.
- **FR-006** — Palette is a fixed-width grid of equal tiles (3/row), packed
  left→right, top→bottom: 74-series ascending by numeric part number, then the
  free-form-named parts (GAL parts, memory devices), ties by library id
  (reworked 2026-07-08; supersedes the flat list and the abbreviated-number
  ordering).
- **FR-006a** — Palette split 50/50 by a midpoint divider: upper region = 74-series
  tiles, lower region = built-in objects (FR-067) with icon+tooltip tiles; each
  region scrolls independently. Each half wraps a fixed (non-scrolling) heading
  bar ("TTL Components" / "Built-In Components", tile-label font) above its
  scrolling tile grid. The upper region's tiles are grouped into category
  sections (FR-006c).
- **FR-006c** — Upper region divided into **category sections**, one per distinct
  category (FR-104a) among the loaded types (shared + project-local merged): a
  full-width **category bar** naming the category, then its tiles in the FR-006
  grid/order. Sections alphabetical, **"other"** last; empty categories have no
  section; bars scroll with the tiles under the fixed heading. NEW GAL / NEW MEM
  belong to no category and follow the last section, always visible. Built-in
  region not categorized. (Added 2026-12-11.)
- **FR-006d** — Each bar has a left-edge **triangle** disclosure hint (▸ closed /
  ▾ open); clicking **anywhere on the bar** toggles the section and flips the
  triangle. Closed ⇒ bar only, next bar directly
  beneath; open ⇒ tiles below the bar, everything below pushed down. Not an edit:
  not undoable, allowed during simulation. All closed at startup; open state is
  session-only, survives palette rebuilds (project switch, Refresh Types), keyed
  by category name. Closing the section holding the armed tile does not disarm
  it. (Added 2026-12-11.)
- **FR-006e** — A part added live (FR-007a: new GAL, new memory device) lands in
  its category's section — created in sorted position if new — and that section
  is opened. An edited GAL part keeps its place. (Added 2026-12-11.)
- **FR-104a** — Optional YAML `category` string selecting the palette section;
  normalized (trim, collapse whitespace, lowercase). Absent/empty ⇒ **"other"**,
  not an error; non-scalar ⇒ malformed (74-series rejected, GAL definition error).
  Presentation-only. Every shared-library and bundled-example file declares one;
  NEW MEM writes `"memories"`, NEW GAL writes `"programmable logic"`, Edit GAL
  preserves the existing value. (Added 2026-12-11.)
- **FR-007** — Library loaded once at startup; no live reload of YAML files.

**Component Placement**
- **FR-008** — Place by dragging a tile from the palette onto the canvas.
- **FR-009** — Place by clicking a tile, then clicking a canvas point.
- **FR-009a** — An armed click-to-place tile shows a pressed-in (inset) look.
- **FR-010** — Placement is **one-shot**: after placing, return to select mode.
- **FR-011** — On placement assign a `refdes` `U1, U2, …` (incremented from the
  highest existing U-designator). The `refdes` is the immutable internal identity
  (the foreign key for wiring/selection/persistence), auto-allocated, never edited.
- **FR-011a** — Built-in objects (FR-067) use a separate `A-1, A-2, …` refdes
  series so they don't consume IC U-numbers.
- **FR-011b** — A separate, free-form `label` (defaulting to the `refdes`) carries
  the *displayed* designator; it is user-editable with no uniqueness/format checks
  and does not affect identity (the `refdes` does, FR-011).
- **FR-012** — Each instance displays its designator label (e.g., `U3`) and type
  display name (e.g., `74138`) as canvas labels, **always rendered upright**
  regardless of rotation.
- **FR-012a** — Label text is fixed-pixel (`PIN_FONT`/`LABEL_FONT` in
  `canvas.js`) while the symbol scales with zoom, so on a small symbol the text
  crowds. `drawComponent` culls labels by apparent on-screen symbol size
  `symPx = min(td.width, td.height) · scaleFor(vp)`: below `LABEL_T1` it skips
  pin name labels, below `LABEL_T2` (< T1) it also skips the type display-name
  line and centers the lone designator. The designator (U-number) is always
  drawn. Subunits gate only on T1 (no type line); built-ins are unaffected (no
  pin labels, designator only). Thresholds are tuning constants.

**Component Appearance**
- **FR-013** — Each component is a rectangular outline with a short connection
  lead at each pin and pin name labels on the rectangle's sides. Each lead is a
  straight line segment from the pin's grid point on the outline edge, outward
  along the pin's side direction (rotation-aware), 0.5 grid units long. That grid
  point stays the connection coordinate. Leads are short enough that adjacent pins
  (1 grid unit apart) never crowd. Applies to every non-subunit component (built-in
  objects included; their body glyphs are unaffected). The wire attachment point
  and hot region are FR-013d.
- **FR-014** — Pin side (left/right/top/bottom) and position come from the YAML
  file; the editor never infers or rearranges pins.
- **FR-015** — Pin name labels always render upright regardless of rotation.

**Built-in Objects**
- **FR-067** — Editor-defined objects (not YAML), placed from the lower palette;
  once placed they are ordinary instances (select/move/rotate/delete/persist/wire),
  designated `A-1, A-2, …`.
- **FR-068** — State indicator: 2×2 footprint, one bottom-center input pin; a round
  bubble showing wire state — gray `?` (undriven/U/Z), white `1`, black `0`. Not
  independently stateful: during a run it displays its net's live simulated value,
  and returns to gray `?` the moment the run stops — Stop drops the display view
  whole (FR-085). Same bubble for palette icon and placed object. (Reworked
  2026-06-11; supersedes "displays `?` until the simulator exists". Reworked
  2026-08-05; supersedes retaining the last values until the next design edit.)
- **FR-069** — Pull-up: 2×2, one bottom-center pin; a two-headed up-arrow (two
  stacked up-chevrons + a vertical shaft from the pin to just below them). Tooltip
  "pull up".
- **FR-070** — Pull-down: 2×2, one top-center pin; an upside-down `T` (long stem
  + short bottom bar). Tooltip "pull down".
- **FR-071** — Clock: a box reading `CLK`, one right-center pin. Tooltip "clock".
- **FR-071b** — Power-on reset: a box reading `RST`, two right-edge pins (R
  active high, /R active low); drives reset for the first `cycles` clock
  cycles of a run (property, default 3). Tooltip "power-on reset".
- **FR-071c** — Input switch: 2×2, one right-center `out` pin; drawn like the
  state indicator (FR-068) — a round bubble showing its value (white bubble /
  black `1`, or black bubble / white `0`) — with a small arrow off the bubble
  toward the output pin marking it a source. Two states only, `1` and `0`. A
  strong driver of its value (FR-087a). The **specified setting** is persisted
  per-instance (`switchState`, default `0`) and is set only via the properties
  panel while editing (FR-020c); clicking the switch while simulating toggles
  its **run-time** state 0↔1 without touching the setting or dirtying the design
  (FR-087a, §6.10 `setLiveInput`). Tooltip "input switch". (Reworked 2026-06-17;
  supersedes the 1/0/? rotary dial with a U state. Setting/run-time split
  2026-08-05.)
- **FR-071f** — Text note: a `NOTE`-labeled palette tile; on the canvas, free-form
  text with a **blue-dotted outline box shown only when selected or editing** (at
  rest just the text). A **pure annotation** — no pins, not
  wired, absent from the netlist/sim, no behavior, no properties, and **no
  visible designator or type label** (exempt from FR-011a/FR-012; it carries an
  internal-only `N-<n>` `refdes` as its identity, FR-011, never drawn, and has no
  editable label, so the editor can still track it). The box **auto-sizes**
  to its text (whole grid units, small minimum). Text entry begins on placement
  and re-opens on double-click; **Enter** commits, **Shift+Enter** inserts a
  newline. Selectable/movable/deletable/**rotatable** like other objects (incl.
  multi-select); rotation turns the box **and its text** together (the text reads
  at the rotated angle — a deliberate exception to the upright-label rule of
  FR-012/FR-015/FR-020). Per-instance `text` (default empty) round-trips with the
  instance. (Added 2026-06-22.)
- **FR-071g** — Transmission gate: 2×2; contact terminals `A` (left-center) and
  `B` (right-center), active-high enable `EN` (top-center); the conventional
  two-opposing-triangles glyph. An ideal bidirectional switch: terminals are
  symmetric (no input/output side); closed (EN=1) joins the two terminal nets,
  open (EN=0) isolates them — semantics per FR-083a (net merging, U-control
  rule, one-unit control delay, no charge storage). Drives nothing, stores
  nothing, no properties, not interactive. Tooltip "transmission gate". (Added
  2026-07-07.)
- **FR-071h** — Relay (SPDT changeover): 4×4; `COIL` (top edge, an idealized
  one-pin logic-level coil — no second terminal, no analog) and right-edge
  contacts `NO` (top) / `COM` (middle) / `NCC` (bottom). Released (COIL=0) joins
  COM–NCC; energized (COIL=1) joins COM–NO; per FR-083a. No pick/drop delay
  (contacts follow the coil by the standard one unit; a delay property is a
  later additive change). SPST = leave a throw unwired. Drawn as a coil (top
  lead) + three contact terminals (COM common pole marked with a dot, plus NO
  and NCC) with **no static contact arm** (it could not track the simulated
  state), the right-edge `NO`/`COM`/`NCC` terminals labeled on the canvas so they
  are identifiable. Tooltip "relay (SPDT)". (Added 2026-07-07; COIL moved from
  the left edge to the top, footprint widened to 4×4, glyph reworked with
  contact labels, and the misleading static contact arm removed 2026-07-07; the
  normally-closed contact renamed **NC → NCC** 2026-08-11, the pin name `NC`
  having been reserved library-wide for *no connect* by FR-062f — a breaking
  change to saved designs that wired the relay's old `NC`.)
- **FR-071i** — **No-connect mark**: a small X, placed from a lower-region palette
  tile onto a component **pin**, declaring the pin deliberately unused. Not an
  object — no refdes, no footprint, no pins, no behavior; it is a **set of pin
  names on the instance**, so it cannot detach and rides along with move, rotate,
  copy/paste, and delete. Mutually exclusive with any connection (a marked pin
  refuses wires and bus-group snap; a connected pin refuses the mark). Marking and
  unmarking are undoable design edits (unlike a waiver, FR-124e). Its only effect
  is FR-124j. A mark naming a pin the type no longer has is dropped silently on
  load. (Added 2026-08-11.)
- **FR-071j** — **Hex display (2-digit)**: 8×9, eight left-edge `in` pins
  `D0`–`D7` in one pin group `D`; two seven-segment digits decoding the byte as
  two hex characters (high nibble `D7`–`D4` left, low nibble `D3`–`D0` right),
  glyph set `0`–`9`, `A`, `b`, `C`, `d`, `E`, `F`. Purely combinational — it
  shows its inputs' present state and holds nothing. A nibble with any undriven
  or undefined bit, and the whole display outside a run, shows a gray `8` (the
  indicator's undriven color, FR-068/FR-085) rather than a character.
  Display-only: drives nothing, no properties. Tooltip "hex display (2-digit)".
  (Added 2026-09-21.)

**Component Selection and Movement**
- **FR-016** — In select mode, click a component to select it.
- **FR-017** — Drag a selected component to a new position; it snaps to grid.
- **FR-018** — When a component moves, wire/bus segments connected to its pins
  **stretch** to follow (may cross other components; user re-routes later).
- **FR-018a** — In select mode, delete a selected component. Wires/buses
  connected to it remain, with formerly-connected endpoints left **dangling**
  (see FR-029, FR-030).

**Component Rotation**
- **FR-019** — Rotate the selection 90° CW or CCW as a **rigid body** about a
  single grid-snapped pivot: each selected component's origin, each interior
  bend/junction vertex (FR-018c), and each non-pin vertex of an explicitly
  selected conductor segment (FR-018d) maps `q → P + R(q − P)`, and each
  component's `rotation` is bumped by the delta — so pins, bends, and junctions
  all turn together and the sub-circuit keeps its shape. Pivot `P`: a single
  component's own origin (unchanged in-place rotation); otherwise the grid-snapped
  center of the selected components' combined bounding box. One reversible
  `rotateSelectionCmd` captures the prior origins/rotations and the moved vertex
  positions (interior + selected-segment, FR-018d) for undo. Supersedes per-component "about its own center", which
  tore multi-component sub-circuits apart.
- **FR-020** — Rotation repositions pin leads; all text labels stay upright.

**Per-Instance Type Overrides**
- **FR-020a** — View a selected instance's type data and override specific values
  (e.g., propagation delay) for that instance only. Overrides do not affect other
  instances or the YAML file; persisted per FR-058.

**Canvas and Grid**
- **FR-021** — Entire canvas backed by a uniform fine grid (~1–2 mm at default
  zoom). All components, pins, wire endpoints, and bend points lie on grid
  intersections.
- **FR-022** — Zoom in/out.
- **FR-023** — Pan.
- **FR-024** — Undo/redo for all design-modifying actions.

**Wire Drawing**
- **FR-025** — A Wire tool; while active the cursor gives clear wire-mode feedback.
- **FR-026** — Activate Wire tool via a toolbar button.
- **FR-027** — Click source pin, then destination pin → a wire following the
  proposed route (FR-027c) current at the destination click.
- **FR-027c** — The proposed route is a Manhattan path avoiding component
  bodies, escaping pins in their facing direction, preferring few corners;
  best-effort, degrading to the straight rat's-nest line when no route is
  found. On commit the route's corners become ordinary, editable bend points.
- **FR-028** — After placing a wire, return to select mode.
- **FR-029** — A wire/bus with exactly one connected endpoint is permitted.
- **FR-030** — A wire/bus with no connected endpoints is auto-removed.
- **FR-030a** — `cleanup` collapses a degenerate **zero-length end segment**: a
  conductor endpoint that is a non-group-snapped `free` vertex coincident with its
  neighbouring path point is dropped (and the now-orphaned vertex removed). So a
  segment-delete (FR-033d) that promotes a cut bend onto an **existing junction**
  leaves the conductor terminating cleanly on that junction, not a spurious
  dangling marker (FR-029) stacked on the junction dot. Fills a gap in FR-033d's
  cleanup.

**Wire Routing (Bend Points)**
- **FR-031** — In select mode, a plain click on a wire/bus segment selects **that
  segment** (a `{kind:"segment", id, segIndex}` ref, highlighted by `drawWires`/
  `drawBuses`, §6.8), not the whole conductor; a press-and-drag beginning on a
  segment instead inserts a bend point at the nearest grid intersection, splitting
  the segment in two, and drags it until release. Whole-conductor selection is via
  the rubber-band (FR-016b); single-leg delete is FR-033d.
- **FR-032** — Drag a bend point to any grid intersection (mouse held down); the
  two adjoining segments rubber-band continuously.
- **FR-032a** — Drag a junction point the same way. A junction is a shared
  `Vertex` (§7.1a) referenced by every conductor that meets there, so the drag
  targets the **vertex**, not a single path point: a `moveVertex` mutation
  rewrites the vertex's authoritative grid position and all referencing
  conductors' segments rubber-band together, keeping the branch connected (the
  net is unchanged — geometry only). The interaction layer hit-tests junction
  nodes alongside bends (§6.9) and commits via `moveVertexCmd`; the bend
  hit-test alone did not see junction nodes, which is why they had been
  immovable.
- **FR-033** — Right-click a bend point → "Delete bend point"; the two adjoining
  segments merge into one straight segment.
- **FR-033a** — In select mode, delete an entire wire or bus.
- **FR-033d** — Delete a single selected **segment** (FR-031): the Delete key on a
  `segment` selection, or the context menu's "Delete segment" (§6.11), dispatches
  `deleteSegmentCmd(id, segIndex)` → `deleteSegment` (§6.6), which cuts the path at
  that edge, promotes any cut bend to a `free`-vertex endpoint, drops a degenerate
  (<2-point) half, and runs `cleanup`. Generic over wire/bus (the two parts inherit
  width/bitNames; each `groupConnection` follows the part keeping its vertex). One
  undoable action.

**Wire Branching and Connectivity**
- **FR-034** — While the Wire tool is active, clicking an existing wire segment
  **starts a new branch** from that point (rather than inserting a bend point).
- **FR-034a** — A pin may have more than one wire (fan-out).
- **FR-034b** — A branch point is an **electrical junction**. All pins/wires
  transitively connected through pins and junctions form one **net**. The set of
  nets must be derivable from the saved design **without pixel geometry**.

**Bus Drawing**
- **FR-035** — A Bus tool, separate from the Wire tool.
- **FR-036** — Buses render as **thick blue** lines; wires as **thin black** lines.
- **FR-037** — Each bus shows a width annotation: a slash mark and a digit (bits).
- **FR-037a** — A width-N bus is **N independent single-bit nets**; bit *i* is a
  distinct net from bit *j*. FR-034b connectivity applies per bit.
- **FR-037b** — A bus may carry an optional per-bit **signal name** (e.g.,
  C/V/N/Z). On first snap-connect to a named pin group, the bus **adopts** the
  group's pin names in bit order; position (not name) determines connectivity.
- **FR-038** — Right-click a bus to set its width.
- **FR-039** — Bus drawing/bending/branching follow the wire interaction model
  (FR-026…FR-034).
- **FR-039a** — Joining two buses aligns bits by position: equal width → bit-for-bit;
  **unequal width** → only via the FR-039b offset alignment, rejected only when no
  alignment fits. (Reworked 2026-07-09; supersedes the blanket prohibition.)
- **FR-039b** — An unequal-width bus join (width *m* onto width *n*, *m* ≠ *n*; end-join
  FR-034c or T-junction FR-039/FR-034b) prompts for the alignment offset *k* — the
  wider bus's bit that maps to the narrower's bit 0 — with narrow bit *i* ↔ wide bit
  *k+i*. Only *k* ∈ 0…(*n*−*m*) are offered. The join is a **junction** carrying *k*
  (`vertex.offset`), not a seamless merge (unequal widths can't be one conductor).
  (Added 2026-07-09.)
- **FR-040** — After placing a bus, return to select mode.

**Bus-to-Component Snap Connection**
- **FR-041** — Dragging a bus endpoint onto a component determines which declared
  pin groups **accept** the bus: a group accepts a width-`w` bus when it has a
  contiguous run of ≥ `w` currently-unconnected pins (reworked 2026-06-20;
  supersedes "match = member pin count == width" — a narrower bus may now take a
  free sub-block of a wider group, FR-041c).
- **FR-041a** — Exactly **one** accepting group → snap-connect automatically.
- **FR-041b** — **More than one** accepting group → prompt the user to choose by
  name (may cancel). Supersedes the old "first declared on tie" guess.
- **FR-041c** — A narrower bus claims the **pack-low** block: the first `w` pins
  of the lowest free contiguous run; two buses may share one group's disjoint
  sub-blocks. (Added 2026-06-20; §6.9 `groupFreeBlock`.)
- **FR-042** — On connect (auto or chosen), connect each bit to the corresponding
  pin of the claimed block (FR-041c) in declared bit order (no per-pin wiring).
- **FR-043** — **No** accepting group → leave the endpoint **unconnected**.
  (Supersedes the earlier nearest-pin-attach rule.)
- **FR-043a** — The user can **break out** a single bit from a bus and route it as
  an ordinary single-bit wire; the wire joins that bus bit's net (FR-037a).

**File Operations — New**
- **FR-044** — Create a new empty design at any time **while a project is
  current**; the new design belongs to the current project. With no current
  project the action is unavailable (project-first startup, FR-121c).
  (Reworked 2026-07-12; supersedes the unconditional "at any time".)
- **FR-045** — A new design is named `unnamed schematic <datetime>`.

**File Operations — Save**
- **FR-046** — Save the current design.
- **FR-047** — On first save, prompt to confirm/change the filename (prefilled
  with the default name). The prompt is rooted at the current project root and
  effectively asks only for a **name**: the location is the project
  (FR-121c/FR-121e; project seeding added 2026-07-12).
- **FR-047a** — A save under a different file name renames the design to the
  file's base name: shown in the toolbar, written inside the file, and
  pre-filled by future prompts.
- **FR-048** — Subsequent saves overwrite without prompting.
- **FR-049** — Save As at any time, to a new name **within the current
  project**: a target outside the project directory is rejected (FR-121e;
  forking a whole project is Duplicate Project, FR-121f). (Confinement added
  2026-07-12.)
- **FR-049a** — Indicate unsaved changes; warn before discarding them (New/Open).
- **FR-049b** — A save prompt (FR-047/FR-049) that targets an existing file
  confirms the overwrite before writing and aborts if declined. Implemented in
  the save-mode file dialog (`openFileDialog`, dialogs.js): on OK it confirms
  when the chosen name matches a file in the current directory listing. The
  FR-048 same-file re-save skips the dialog, so it is unaffected.
- **FR-050** — Server stores designs in `retrosim` inside the user's
  documents directory by default (created if absent). This data directory is
  the default **home for project directories**: the New Project prompt seeds
  there (FR-121b; role added 2026-07-12). (Reworked 2026-06-12;
  supersedes the platform-standard application data directory.)
- **FR-051** — The file dialog lets the user choose a different save location.

**File Operations — Open**
- **FR-052** — Open an existing design via a file-navigation dialog. On load
  the design's containing folder becomes the **current project** (FR-121b;
  added 2026-07-12).
- **FR-053** — Server provides an endpoint to list directory contents so the
  browser can render a navigation dialog (no native file picker). Design
  listings exclude project manifests (`*-manifest.json`, FR-121a; exclusion
  added 2026-07-12).
- **FR-054** — If server-assisted navigation proves impractical, fall back to a
  list of recently opened designs.

**Design Save Format**
- **FR-055** — Designs saved as JSON.
- **FR-056** — JSON contains at minimum three collections: (a) component
  instances, (b) wire routes, (c) bus routes.
- **FR-057** — Each instance record includes: the type id (FR-066e), refdes,
  optional display label (FR-011b), canvas position, rotation, and a **full
  copy** of the type's data captured at **placement** (re-copied only by
  Refresh Types, FR-088; persisted verbatim at save).
- **FR-058** — Per-instance overrides stored alongside the copied type data.
- **FR-059** — Each wire record includes two endpoint references plus an ordered
  list of bend-point grid coordinates. An endpoint is one of: (a) a component pin
  (U-number + pin name), (b) a junction on another wire/bus, or (c) a free grid
  coordinate (dangling).
- **FR-059a** — Saved design represents electrical connectivity (the nets) in a
  form derivable without pixel geometry.
- **FR-060** — Each bus record includes the same endpoint/bend data as a wire,
  plus bus width (bits) and pin-group connection data for snap-connected ends.

**Component Definition (YAML File)**
- **FR-061** — Each TTL type is defined by a YAML file (`.yaml`), parsed by the
  server; the format is specified in §7.6.
- **FR-062** — The YAML file specifies: type name, outline dimensions, and per pin:
  name, side, and position along that side.
- **FR-062a** — The YAML file specifies each pin's electrical direction (at least:
  input, output, bidirectional, tristate-capable).
- **FR-062b** — Outline dimensions may be stated explicitly; if omitted, the
  server derives them from the author-placed pins. A pin may carry an optional
  physical pin number as footprint/BOM metadata only. (No package mechanism: the
  earlier declared-package idea was removed.)
- **FR-062f** — The pin name **`NC`** is reserved library-wide for *no connect*:
  declarable by any component (library YAML, GAL part, generated memory, built-in),
  the **only** pin name exempt from within-file uniqueness (nothing may reference
  it) — though repeated `NC` pins remain **distinct pins**, each drawn, hit-tested
  and exported at its own declared position, so only *saved references* may key a
  pin by name — drawn like any pin but inert — no connections, no pin group, not `clock:`,
  and rejected in the behavior block (it is already a GALasm reserved word). A
  violating definition is rejected and skipped at load. Placing an instance
  auto-supplies a no-connect mark (FR-071i) on each `NC` pin — **at placement
  only**, never retro-applied by Refresh Types (FR-088) — and those marks are
  ordinary and removable afterward. Forced the relay's `NC` → `NCC` (FR-071h).
- **FR-063** — The YAML file may declare named pin groups (ordered pins forming a
  bus) for snap-connection (FR-041…FR-043).
- **FR-064** — The YAML file may specify propagation-delay values.
- **FR-065** — Server exposes the parsed library to the SPA via an API endpoint.
- **FR-066** — The YAML format is designed so behavioral logic (GALasm) can be added
  without changing the editor or breaking the parser. The **editor** ignores
  behavioral content (preserving it on round-trip — see §7); the slow simulator
  evaluates it (§6.13, FR-079).

**Magic UART (§3.26)**

- **FR-122** — A built-in **magic UART** output component: eight data inputs
  D0–D7 (group DATA), an active-low chip select CS/, an active-low clock enable
  CE/, and a clock CLK; no outputs. On CLK's rising edge while CS/=0 and CE/=0 it
  latches D0–D7 and emits the byte as an ASCII character to the simulator's standard
  output (Console panel for the slow sim, real stdout for generated C). Output-only,
  heavily buffered, asynchronous with the sim; no receive path. A client-defined
  built-in (not a library YAML type), A-series refdes, no properties; behavior is a
  built-in (the output-device analogue of memory, FR-114d), not GALasm.
- **FR-122a** — Drawn as an IC-style box labeled "UART"; DATA pins on one edge,
  CS//CE//CLK on the other (trailing-slash active-low labels); lower palette region,
  tooltip "magic UART".
- **FR-122b** — Slow-sim behavior: unit-delay four-state; read previous-step nets
  (Z→U); emit on CLK 0→1 **only** when CS/ and CE/ are exactly 0 (uncertain ⇒ no
  emit — a side effect, unlike memory's pessimistic-U bus); data bits masked non-1→0
  (U→0, FR-114g); at most one byte per edge; register state transient.
- **FR-122c** — Optional **Console panel**: a **tab of the docked panel area** (FR-123)
  opened/selected/closed from View ▸ Console; modeless (no read-only lock); monospace,
  sticky-tail autoscroll; byte rendering (printable + LF/TAB verbatim, CR ignored, else
  `\xNN`); interleaves all UARTs; Clear action, close ✕ on its tab; cleared at Run
  start; bounded retained history; open state + text are session-only (not saved).
  Output accumulates while hidden or closed and raises the tab's **unread dot**. The
  area's bottom third is an **initial** height: its top edge is a draggable divider
  (FR-115n, §6.16a) trading area with the schematic.
- **FR-123** — The docked bottom panels are **tabs in one panel area**: strip shows only
  open tabs (each with a ✕), area absent when none is open, one frontmost tab displayed,
  order-opened strip, MRU selection on closing the frontmost tab, menu items
  open/select/close, unread dot for content arriving in a non-frontmost tab (Console
  only), hidden tabs keep all state, "open" in every other FR means *tab open* (so
  FR-115h's simulator mutual exclusion and live columns survive a tab switch, as does a
  held run), one shared height with one divider (FR-115n),
  session-only, tablist/tab/tabpanel roles, no keyboard shortcuts. §6.16a owns it.
- **FR-122d** — Fast (generated C) sim reproduces FR-122b bit-for-bit (FR-107),
  emitting each byte to real stdout in both batch modes, fully buffered; generator
  bakes a per-UART device table, runtime owns the latch/emit. Shares stdout with the
  free-run dump / vector transcript (dump trails UART output); parity accounts for it.
- **FR-124** — On-demand **design rule check**: a user-invoked pass over the design
  reporting likely human mistakes before any simulation is run. Tools ▸ Design Rule
  Check (no ellipsis — it opens no dialog), foreground and synchronous, no progress
  UI (hundreds of components, a scale `buildNets` already handles per run), disabled
  while simulating or holding a vector run (as Generate C / Export are). Reverses
  design §4.1's exclusion for the **on-demand** case only; editing-time checking
  stays out of scope. **Inputs and scope:** the **live in-memory design, unsaved
  edits included** — no save prompt, no refusal, no write (matching FR-119/FR-116) —
  and the **open sheet only**: sub-designs are not flattened (FR-102), off-sheet
  continuations are not followed, so a port is a sheet boundary and never an
  undriven/load-less finding.
- **FR-124a** — The **rule catalog**, R1–R10, with permanent rule ids (persisted in
  waivers, so frozen like FR ids). R1 output fight (out+out, out+tristate,
  out+bidir; bidir+bidir is **normal**) and R2 same-enable contention (same net,
  same enable net, same polarity) are **errors**; R3 undriven input (no-conductor
  and undrivable-net are one class), R4 can-float net (**1-bit only**), R5 opposing
  pulls, R6 unconnected outputs (**per package**, FR-013a) are **warnings**; R7
  dangling conductor end, R8 stray component, R9 no-loads net, R10 unresolvable port
  target are **info**. R2 alone reads compiled GALasm enable terms (§6.13) and is
  silent where there are none; R10 alone needs a file probe and reports nothing when
  it cannot probe. R4 replaces the originally-requested wire-vs-bus *drawing* rule
  with an *electrical* one.
- **FR-124b** — Three severities (**error/warning/info**) that order and colour the
  report and do nothing else: no pass/fail verdict, no gating.
- **FR-124c** — A **finding** = rule id + severity + message + an ordered set of
  **object references** (`refdes`, `refdes.pin`, or conductor endpoint). One
  reference set serves both click-to-reveal (FR-124f) and waiver matching (FR-124e).
  Stable because `refdes` is immutable and never reused (FR-011/FR-011c). **Nets are
  the exception** — no persistent identity, `pickName` is volatile — so net-scoped
  findings (R4/R5/R9) identify by their **pin set**.
- **FR-124d** — The **report**: flat list ordered error→warning→info, then stably by
  refdes/net, so an unchanged design yields an identical report. Row = severity +
  rule id + message. Not grouped (waivers, not outlining, control noise). Header
  names design, time, and unsaved-changes state. One action, **Copy** (plain text to
  clipboard); no save-to-file. **Zero findings still opens the tab** with a
  "no findings" result.
- **FR-124e** — **Waivers**: per-finding, persisted **in the design** (§7.2) as an
  **additive-optional** field, so **no format bump and no migration**. Matched by
  rule id + object reference set; optional free-text note. Waived findings move to a
  collapsed **"Waived (N)"** section with un-waive controls. Waiving **dirties but is
  not undoable** (report bookkeeping is not circuit structure; formerly the
  FR-087a switch-click precedent, which since 2026-08-05 dirties nothing). A waiver matching nothing is **dropped silently, without
  dirtying** — a pure read must not mark the design modified.
- **FR-124f** — Clicking a finding **selects every object it names** (replacing the
  selection, FR-016a) and **reveals** them: pan **and** zoom so their combined bbox
  fills the canvas, zoom clamped; on every click, on-screen or not.
- **FR-124g** — The report is a **third tab kind** of the docked panel area (FR-123),
  labeled "Design Rules", **modeless with no read-only lock** (as FR-115h left the
  vector tab). Running the check **opens or selects** the tab and never closes it —
  the menu item is a command, not a panel toggle, the one exception to FR-123's
  open/select/close rule. The report is **session-only**; waivers are the only
  durable product of a check.
- **FR-124h** — **Simulate → Tools** menu rename, label only; keeps Test Vectors…
  and Generate C…, gains Design Rule Check.
- **FR-124i** — A report **goes stale and says so**: any design change shows a stale
  indication while **retaining every finding, still clickable**. Never self-clears
  (would destroy the work list after the first fix), never self-re-runs. A stale
  finding points at something or at nothing, never at the wrong thing (FR-124c).
- **FR-124j** — A **no-connect-marked pin, and a pin named `NC`, vanish from the
  check** (FR-071i/FR-062f): each is removed from the check's input, not filtered
  out of the report. The `NC` test is by **name**, independent of any mark, since
  such a pin can carry no connection and so no finding against it could be acted
  on (2026-09-09; previously only the mark hid a pin, which left the `NC` pins of
  any instance placed before its type declared them reporting as undriven). So no R3; not
  one of a package's outputs for R6 (an all-marked package is silent, like an
  all-input part); not a load or driver for R4/R9; an all-marked component is
  skipped by R8 like a text note; and it can never reach R1/R2/R5, which need a
  connection. Not a waiver (FR-124e) and no interaction with one: a waiver
  suppresses a *finding*, a mark removes a *pin*.

### 2.2 Non-Functional Requirements
- **NFR-001** — Server binds exclusively to `127.0.0.1`; no other interface.
- **NFR-002** — SPA functions in a single tab with no external (internet) network
  requests. (Localhost API calls per IR-001 are not "external".)
- **NFR-003** — Server in Go; SPA in JavaScript.
- **NFR-004** — Server API versioned/structured so new endpoints can be added
  without breaking existing clients.
- **NFR-005** — Canvas interactions (drag, rubber-band, pan, zoom) feel
  responsive; no perceptible lag for operations not needing a server round-trip.
- **NFR-006** — Undo/redo stack supports **≥50** discrete actions.

### 2.3 Integration Requirements
- **IR-001** — SPA ↔ server only via HTTP/REST over localhost.
- **IR-002** — No external third-party integrations this phase.

---

## 3. Requirements Issues

The requirements are unusually complete; the analyst pre-flagged most gaps as
`OQ-###`. Below are the issues that affect this design, each with the resolution
this document adopts. **None block implementation** except where noted in §12.

### 3.1 Ambiguities

- **A1 — Junction identity / net derivation (OQ-007, FR-034b, FR-059, FR-059a).**
  FR-059 lists "a junction on another wire or bus" as an endpoint kind but does
  not say *how* a junction is identified, while FR-059a forbids relying on pixel
  geometry to determine connectivity. **Resolution:** connectivity is modeled as a
  **graph of first-class `Vertex` objects** (§7.1a). A junction is a `Vertex` with
  a stable id; two wires connect by **referencing the same vertex id**, never by
  comparing coordinates. Net membership is the set of connected components over
  vertex ids (§6.6). The vertex carries the only copy of the junction's grid
  position, so a junction can never drift off the wires that meet at it. (This
  supersedes the earlier "junction endpoint stores a target wire id + render-only
  coordinate" scheme; see §8 and §12/OQ-007.)

- **A2 — Fan-out vs. two-endpoint wires (FR-034a vs FR-059).** A wire has exactly
  two endpoints, yet a pin may carry several wires and wires may branch.
  **Resolution (interpretation):** a wire is an ordered `path` whose **first and
  last points are its two endpoints**; both are `Vertex` references. Fan-out is
  achieved by **multiple wires referencing the same vertex** (a shared pin vertex
  or a shared junction vertex). A wire's `path` may *pass through* an interior
  junction vertex (a branch point), but that is not a third endpoint — the wire
  still has exactly two endpoints. This is consistent with FR-059.

- **A3 — "Matching pin group" for bus snap (FR-041).** *Previously* this design
  guessed "first group in file order" on a width tie. That guess is **withdrawn**:
  the stakeholder confirmed the behavior and it is now a requirement. Group width
  = **member pin count** (FR-041); **one** match → auto-connect (FR-041a);
  **≥2** matches → **disambiguation dialog** by group name (FR-041b); **0** matches
  → leave unconnected (FR-043). See §6.9/§6.11. (Extended 2026-06-20 by
  FR-041/FR-041c: "accepts" replaced the equal-width "matches" — a narrower bus
  may claim a contiguous free sub-block of a wider group, pack-low; §6.9
  carries the current semantics.)

- **A4 — Net storage vs derivation (FR-059a).** "Derivable" does not say whether
  to *store* nets. **Resolution:** the save file **includes** a `nets` array
  computed at save time as a convenience for downstream tools, but it is
  **regenerated on every save** and treated as derived/non-authoritative; the
  wires/buses/instances remain the source of truth.

- **A5 — Grid spacing & default zoom (OQ-004).** **Resolution:** one grid unit =
  a "~2 mm" cell; `PX_PER_UNIT_DEFAULT` is **8 device pixels per grid unit** at
  zoom 1, and the initial viewport opens at **zoom 1.6** (≈12.8 px/grid-unit) so
  pins are easy to click and labels stay legible; zoom range **0.25×–16.0×**
  (raised 2026-07-19 from 4.0× — 128 px/grid-unit at max, deep enough for
  pin-level inspection per the reworked FR-022). The wheel-zoom step is
  delta-proportional: `factor = exp(−deltaY × WHEEL_ZOOM_SENSITIVITY)` with
  `WHEEL_ZOOM_SENSITIVITY = 0.0008`, clamped per event to
  **[0.8, 1.25]** (supersedes the fixed 1.1× per event, which stacked into
  overshoot across macOS wheel-event bursts). These are constants (`GRID_MM`,
  `PX_PER_UNIT_DEFAULT`, `ZOOM_MIN`, `ZOOM_MAX`, `WHEEL_ZOOM_SENSITIVITY`,
  default viewport zoom) in one place so they are trivially tunable.

- **A6 — Bus-tool one-shot (OQ-005).** Assumed **yes**: the Bus tool returns to
  select mode after placing one bus, mirroring the Wire tool (FR-040 confirms).

- **A7 — Buses as N nets + breakout (FR-037a/b, FR-039a, FR-043a, FR-060a).** A bus
  is *width* independent signals, not one net. **Resolution:** the netlist treats
  each conductor as a **bit-lane** — a wire is 1 lane, a width-*w* bus is lanes
  `(busId, 0…w-1)` — and runs ordinary union-find over lanes (§6.6). A full
  bus↔bus junction unions lanes pairwise: equal-width buses align by index; an
  unequal-width join aligns the narrower bus's lanes to the wider's starting at the
  junction's alignment offset `k` (FR-039b), narrow bit *i* ↔ wide bit *k+i*; a
  **breakout** is a wire whose endpoint is a junction vertex on a bus carrying a
  **bit index**, unioning that one lane (FR-043a). Buses may carry
  per-bit names adopted from the snapped group (FR-037b); the saved `nets` carry
  per-bit **provenance** `{bus,bit,name?}` (FR-060a).

- **A8 — Startup design vs project-first startup (FR-004 vs FR-121c).**
  FR-004 (unchanged) says the app opens with an empty, unsaved design named
  `unnamed schematic <datetime>`; FR-121c says at startup no project is current,
  the canvas is "empty and inert", and a design always belongs to a project.
  **Resolution (stakeholder-confirmed 2026-07-12):** FR-004's default-named
  design remains in the store at startup as an **inert placeholder** — every
  editing and saving path is refused by the no-project lock (§6.10) and the
  chrome's no-project state (§6.11) — and it is replaced by a fresh design when
  a project becomes current (§6.19). FR-004 stays accurate (select mode, that
  name shown); FR-121c's "always belongs to a project" holds for every design
  that can actually be edited or saved.

- **A9 — Open Project with no main design: cancel semantics (FR-121b).**
  When the chosen project names no main design, the open-design dialog is
  presented rooted at the project; the requirement does not say what a cancel
  does. **Resolution (stakeholder-chosen 2026-07-12):** cancel cancels the
  **whole action** — no project change, no canvas change. **Duplicate Project
  differs by necessity** (§6.19): its copy has already happened when the picker
  appears, so a cancel there leaves the duplicate current with a fresh empty
  design.

  **Amended 2026-08-06 (stakeholder-approved):** the 2026-07-12 resolution also
  recorded, as an accepted consequence, that a project containing **no designs**
  could not be made current via Open Project — there was nothing to pick — with
  New Project named as the flow that creates-and-enters an empty project. That
  consequence was a trap: `CreateProject` refuses an existing directory
  (`ErrProjectExists`, §6.5a), so New Project could not re-enter such a project
  either, and a project created but exited before its first save was
  unreachable from inside the app for good. The picker is therefore now
  presented **only when the project actually holds a design**: `openProject`
  lists the project root first (root-level design files only — the flat-layout
  rule, FR-121), and on an empty project skips the picker and finishes exactly
  as `newProject` does (enter the project, fresh canvas named after it). Cancel
  semantics are unchanged where the picker still appears — there a cancel is a
  meaningful choice (the wrong project was picked), which is why the fix is to
  remove the empty dialog rather than to make its cancel commit. A listing
  failure falls back to presenting the picker, i.e. to the pre-amendment
  behavior.

- **A10 — Which navigations switch the current project (FR-121b vs
  FR-100/FR-101).** FR-121b names Open Project and plain File ▸ Open as
  project-switching, but is silent on descend/follow/back, which can reach a
  **legacy** outside-project child (FR-121d). **Resolution (interpretation):**
  the containing-folder rule is applied uniformly by the one shared load path
  (`fileops.loadIntoStore`, §6.19): any successfully loaded design whose folder
  differs from the current project's directory makes that folder current.
  Inside a conforming project every child/peer is in the same folder
  (FR-121d/FR-101), so the rule fires only on plain Open, Open Project, and
  legacy outside-project references — where switching is the only reading that
  keeps "the current design lies inside the current project" invariant.

- **A11 — FR-121b "rooted at the project" vs FR-052a remembered directory.**
  FR-121h keeps the remembered-directory rule for open-mode dialogs, yet
  FR-121b explicitly roots the no-main-design open-design picker at the project.
  **Resolution (interpretation):** the specific FR-121b picker is the more
  specific rule — it ignores the remembered directory for its **starting**
  location (an `ignoreLastDir` option on `openFileDialog`, §6.11) but still
  updates the remembered directory as the user navigates. All other open-mode
  dialogs keep FR-052a unchanged.

### 3.2 Contradictions

- **C1 — None material.** NFR-002 ("no external network requests") vs IR-001
  ("HTTP over localhost") is only apparent: "external" means the public internet;
  localhost API traffic is intended and allowed. Stated for the record.

- **C2 — FR-051 vs FR-121e (save location freedom vs project confinement).**
  FR-051 says the file dialog allows choosing a different save location;
  FR-121e rejects a design-save target outside the project. **Resolution:** not
  material — navigation stays free in every dialog; for a **design** save,
  confirming an outside-project location is rejected with a message and the
  dialog stays open (§6.11). FR-051 remains fully true within the project and
  for the data-file pickers (ROM content, RAM save — FR-121d exempts data
  files) and the New/Duplicate Project location prompts.

### 3.3 Gaps

- **G1 — Concrete YAML file syntax (OQ-001, FR-061) — RESOLVED.** Originally a
  gap deferred to a collaborative session; that session concluded and the syntax
  is now the **binding YAML format in §7.6**, decoded against the in-memory
  `ComponentType` model and parser contract (§7.1). No longer an open item
  (see §12, OQ-001).

- **G2 — Delete of a wire/bus that leaves another wire's junction dangling.**
  FR-033a deletes a wire; FR-034b says wires can branch through a shared junction
  vertex. **Resolution (under the vertex model, §7.1a):** when a wire/bus is
  deleted, each `junction` vertex it referenced has its reference count decremented.
  A junction vertex referenced by **exactly one** remaining wire is **demoted**: if
  it sits at that wire's path endpoint it becomes a **`free` vertex** (dangling, per
  FR-029); if it sits **interior** to the path it becomes an ordinary **bend** in
  place, after which the wire is re-pruned (`prunePath`) so a demoted bend that is
  now collinear with its neighbors is dropped rather than left as a 0° bend
  (FR-033c). One referenced by **zero** remaining wires is **deleted**. A junction
  that drops to **degree 2** — referenced as the **endpoint of exactly two distinct
  conductors** and nothing else (so nothing branches there anymore) — is no longer a
  tie: the two conductors are **merged into one continuous conductor** and the vertex
  removed, reusing the `joinFreeEnd` merge (FR-034c) — a collinear meeting prunes to
  a straight run (FR-033c), an L-corner keeps a bend — so no junction dot lingers
  where there is no branch. This merge is skipped (the junction is kept) for a
  bus↔bus **offset** join (`offset != null`, FR-039b — a legitimate degree-2 tie
  that must survive) and for a **breakout tap** (`bit != null`, FR-043a), and for a
  type/width mismatch (`joinFreeEnd`'s own guards, FR-034c/FR-039a). This preserves
  the invariant the renderer assumes (§6.8 drawVertices): **every `junction` vertex
  has degree ≥ 3, or is a bus-offset join.** `cleanup` also collapses a **zero-length
  end segment** (FR-030a): a non-group-snapped `free` endpoint coincident with its
  neighbouring path point is dropped and its now-orphaned vertex removed, so a cut
  bend promoted onto an existing junction leaves the conductor ending on that
  junction rather than a dangling marker stacked on the junction dot. The FR-030 sweep (a wire/bus all of
  whose endpoints are `free` and not group-snap-connected — see §7.3 Delete — is
  removed) then runs. There is no coordinate copying or target-id retargeting —
  demotion follows naturally from the shared vertex losing degree. Implied by
  FR-018a/FR-029/FR-030; made explicit here.

### 3.4 Untestable / Vague

- **U1 — NFR-005 "responsive / no perceptible lag."** Made testable by a concrete
  budget: interactive frames render in **≤16 ms** (≈60 fps) on the reference
  hardware for designs up to a stated size (see §11). Confirm the threshold/size
  in §12 if a different target is desired.

If, on implementation, any resolution above proves wrong, treat `requirements.md`
as authoritative and raise it — do not silently diverge.

---

## 4. Constraints and Assumptions

### 4.1 Constraints (hard)
- SPA in **plain JavaScript** — **no** TypeScript, JSX, WebAssembly, bundler, or
  any build step. Source is served as-is and loaded as native ES modules.
- Server in **Go**, using only the standard library where practical
  (`net/http`, `encoding/json`, `os`, `path/filepath`). No web framework needed.
- Server binds **only** to `127.0.0.1` (NFR-001). Single local user; **no**
  auth/TLS.
- Out of scope: rule checking as an *editing-time* check — validating as the user
  draws, refusing or annotating an illegal connection at the moment it is made.
  The bus disambiguation dialog (FR-041b) still does **not** filter candidates by
  direction (D2). **On-demand** checking is now *in* scope and implemented: the
  design rule check (FR-124, §6.21) is a user-invoked pass producing a report,
  and it is exactly the "later" this bullet used to point at — pin `direction`
  was captured (FR-062a) so checking could be added without a model change, and
  that prediction held: every rule in FR-124a is computable from the existing
  model, and §6.21 adds no field to `ComponentType`, `Vertex`, or the netlist.
  Run-time contention remains the simulator's (FR-082), a third and distinct
  thing: FR-082 *observes* a fight that happens, FR-124 *predicts* one that must.
  (Updated 2026-07-08; supersedes the earlier bullet that also listed
  copy/paste, the simulation engine, and the transpiler as out of scope — all
  three are now implemented: §6.15, §6.13, §6.17. Updated 2026-08-02 by FR-124:
  the blanket exclusion of electrical-rule checking is narrowed to the
  editing-time case, which is all it ever scoped itself to.)
- Target browsers: modern desktop **Chrome/Firefox**. No mobile support.

### 4.2 Assumptions
- The Go module lives at repo-root `srv/` (its module path retains the
  historical name `github.com/gmofishsauce/retrosim/sim/srv`); the SPA lives at
  repo-root `web/`. (Paths updated 2026-07-08; the design began greenfield.)
- The user authors valid YAML files; the parser reports errors but need not repair
  them.
- Design files fit in memory; no streaming I/O for save/load.
- One server instance per user; no concurrent sessions.
- The user's local filesystem is trusted (single-user localhost tool), so the
  directory-listing endpoint does not sandbox paths beyond basic error handling.

---

## 5. Architecture

### 5.1 Components

```
┌──────────────────────────── Browser (SPA, plain ES modules) ────────────────────────────┐
│                                                                                          │
│  chrome/ (DOM)                         engine/ (Canvas 2D)            model/ + store      │
│  ┌────────────┐ ┌────────────┐         ┌───────────────┐             ┌──────────────┐     │
│  │ Toolbar    │ │ Palette    │         │ CanvasRenderer│  reads       │ Design model │     │
│  │ (tools)    │ │ (tiles)    │         │ (render loop) │◀────────────▶│ (instances,  │     │
│  └─────┬──────┘ └─────┬──────┘         └──────┬────────┘             │  wires,buses)│     │
│  ┌─────┴──────┐ ┌─────┴──────┐         ┌──────┴────────┐  mutate via  └──────┬───────┘     │
│  │ Dialogs    │ │ Properties │         │ Interaction   │  Commands           │             │
│  │(save/open) │ │ panel      │         │ (tool FSM,    │────────────▶┌──────┴───────┐     │
│  └─────┬──────┘ └─────┬──────┘         │  hit-testing) │             │ Store +      │     │
│        │              │                └──────┬────────┘             │ Undo/Redo    │     │
│        └──────────────┴───────── subscribe ───┴──── notify ─────────▶│ (Commands)   │     │
│                                                                       └──────┬───────┘     │
│                                            api.js (fetch) ───────────────────┘             │
└───────────────────────────────────────────────│─────────────────────────────────────────┘
                                                 │ HTTP/REST (localhost only)
┌────────────────────────────────────────────────┴─────────────────── Go server ───────────┐
│  api.go (router /api/v1/*)                                                                 │
│   ├─ GET  /components   ─▶ components.go  ─▶ yamlparse.go  (shared lib ∪ project/,FR-121i) │
│   ├─ POST /components   ─▶ components.go (create authored part → project/, FR-007a/121i)   │
│   ├─ GET  /files        ─▶ storage.go (list directory; ext filter, FR-114e; manifest      │
│   │                                    exclusion, FR-121a)                                 │
│   ├─ GET  /project/info ─▶ project.go (dir → manifest/name/main design, FR-121a)           │
│   ├─ POST /project/create   ─▶ project.go (mkdir + manifest, FR-121b)                      │
│   ├─ POST /project/duplicate ─▶ project.go (recursive copy + manifest rename, FR-121f)     │
│   ├─ GET  /romfile      ─▶ storage.go (read ROM .bin/.hex bytes, FR-114e)                  │
│   ├─ POST /ramfile      ─▶ storage.go (write RAM .bin/.hex bytes, FR-114g)                  │
│   ├─ GET  /design/load  ─▶ storage.go (read JSON)                                          │
│   ├─ POST /design/save  ─▶ storage.go (write JSON)                                         │
│   ├─ POST /file/save    ─▶ storage.go (write verbatim text, FR-116/FR-119)                 │
│   ├─ GET  /ping         ─▶ (heartbeat, FR-089)                                             │
│   └─ GET  /defaults     ─▶ paths.go    (default designs dir, FR-050)                       │
│  static file handler  ─▶ web/ (index.html + js/ + css/)                                    │
└──────────────────────────────────────────────────────────────────────────────────────────┘
```

### 5.2 Control & data flow
1. **Startup:** server parses every YAML file in the component dir into
   `ComponentType` structs (FR-002), then serves. The SPA fetches
   `/api/v1/components` and `/api/v1/defaults`, builds the palette, and only then
   enables canvas interaction (FR-003) — a loading overlay covers the canvas until
   both fetches resolve.
2. **Editing:** all UI events feed the **Interaction** tool FSM, which never
   mutates the model directly — it constructs a **Command** and pushes it to the
   **Store**. The Store applies the command, records it on the undo stack, marks
   the design dirty, and notifies subscribers. The **CanvasRenderer** and chrome
   widgets re-render from the new state. This single mutation path is what makes
   undo/redo (FR-024, NFR-006) total and reliable.
3. **Persistence:** Save serializes the model to JSON and POSTs it to the server,
   which writes the file (FR-046…FR-051). Open lists directories via `/files`
   (FR-052/FR-053) and loads via `/design/load`.
4. **Projects (FR-121, §6.19):** at startup no project is current and the FR-004
   placeholder design is inert (§3.1 A8); the first effective action is New
   Project / Open Project / plain Open, each of which establishes the **current
   project** — a client-side store value naming the project directory. The
   current project then scopes every file flow (save confinement, embed
   boundary, dialog seeding). The server stays stateless: project-aware
   requests carry the directory as a parameter.

5. **Design rule check (FR-124, §6.21):** a pure, one-shot pull. The menu item calls
   `runDesignRuleCheck(design)`, which builds the netlist (§6.6) exactly as the
   simulator and exporters do, runs ten independent rule functions over it, and
   returns a plain array of findings. Nothing is dispatched, nothing is subscribed,
   and no rule reads or writes the store: the check is a **function of the design**,
   which is what makes it re-runnable, testable without a DOM, and safe to run on a
   design the user is still editing. Only two things flow back the other way, and
   both are user gestures on the rendered report rather than parts of the check:
   clicking a finding calls the store's `setSelection` plus the interaction module's
   reveal (FR-124f), and waiving calls `applyLive` (FR-124e) — the
   dirty-but-not-undoable path (once shared with the input switch, which since
   2026-08-05 mutates run-time state only, FR-087a).

### 5.3 New vs modified vs unchanged
The design began **greenfield** (nothing predated it; section retained for the
record). Conventions
adopted: Go uses standard `gofmt`/`snake_case` files, exported `CamelCase`;
JavaScript uses `camelCase`, ES modules, one responsibility per file.

---

## 6. Detailed Design

> Coordinate conventions used throughout:
> - **World/grid coordinates** are integers in *grid units*; they are canonical
>   and are what gets saved. The origin is the design origin.
> - **Screen/pixel coordinates** derive from world coords via the **viewport**:
>   `screen = (world − pan) × scale`, where `scale = PX_PER_UNIT_DEFAULT × zoom`.
> - Snapping a screen point to the grid: `round(screen/scale + pan)`.

### 6.1 Go: `main` (package `main`, `srv/cmd/retrosim/main.go`)
- **Purpose:** entry point; parse flags, build dependencies, bind localhost.
- **Satisfies:** FR-001, NFR-001, NFR-003.
- **Interface (CLI flags):**
  - `--addr` (default `127.0.0.1:8137`) — **must** be a loopback host; reject any
    non-loopback host at startup with a fatal error.
  - `--components-dir` (default: `./components`) — YAML library directory.
  - `--data-dir` (default: the user's documents `retrosim` folder from
    `paths.go`, FR-050) — designs root.
  - `--web-dir` (default: `./web`) — static SPA assets.
- **Behavior:** load library (§6.2) → if zero components, log a warning but
  continue → construct `http.Server` with the router (§6.4) → `ListenAndServe`.
- **Error handling:** invalid/non-loopback `--addr` → exit non-zero with message.
  Missing `--components-dir` → warn, serve an empty palette. Port in use → exit
  non-zero. YAML parse errors → see §6.3 (server still starts).
- **Dependencies:** `components.go`, `api.go`, `paths.go`, std `net/http`, `flag`.

### 6.2 Go: component library loader (`srv/server/components.go`)
- **Purpose:** load and hold the parsed **shared** component library, and scan a
  project's local `components/` types on request; expose both as JSON.
- **Satisfies:** FR-002, FR-005, FR-007, FR-065, FR-121i, FR-121j (the id→file
  map).
- **Types:** see §7.1 (`ComponentType`, `Pin`, `PinGroup`).
- **Interface:**
  - `LoadLibrary(dir string) (*Library, error)` — read every `*.yaml` in `dir`
    (non-recursive), parse each (§6.3), collect into a `Library` keyed by type
    `id` (FR-066e). Used for the **shared** startup library, loaded **once**
    (FR-007), and — the same routine — for a project's `components/` scan
    (FR-121i), which is re-invoked per request since the server holds no project
    state (FR-121).
  - `ScanProjectComponents(projectDir string) ([]ComponentType, []string)` —
    when `<projectDir>/components/` exists, walk it and return the parsed
    types (sorted by `id`) plus any per-file warnings (missing dir → empty, no
    error, FR-121i); the API layer merges these over the shared library and
    posts warnings to the tray (FR-074). Each returned type carries
    `projectLocal: true` (§7.1) — the provenance the client needs to tell an
    **editable** project-local part from a shared one (FR-006b/FR-066f) once the
    two are merged into one library. The flag is set by the **scan**, never read
    from the YAML: provenance is a fact about where the file was found, and a
    file that could assert it would let a copy of a shared part claim to be
    editable.
  - `ProjectComponentFiles(projectDir string) (map[string]string, []string)` —
    the same walk keyed the other way: `id → file name` within
    `<projectDir>/components/`, plus the same warnings. Block import (FR-121j,
    §6.5a) needs the **file** behind a referenced type id, which
    `ComponentType` does not carry. Both functions share one private
    `scanComponentDir` so the walk, the skip rules, and the warning wording
    exist once.
  - `(*Library) List() []ComponentType` — stable, deterministic order (sorted by
    `id`) for the palette.
- **Behavior:** for each file, call `ParseComponent`. Duplicate `id`s →
  last-wins with a logged warning. The shared library is immutable after load; a
  project scan is recomputed each time (project-switch and Refresh Types,
  FR-121i). **Merge rule (FR-121i):** the API composes `shared ∪ project`; a
  project-local `id` that collides with a shared `id` is skipped and reported
  (in-app creates already refuse such a collision, FR-007a), so the shared part
  wins and shadowing cannot happen silently.
- **Error handling:** a single file's parse error does **not** abort startup or a
  project scan; the bad file is skipped and logged/reported (file + line +
  reason). `LoadLibrary` returns an error only on an unreadable directory; a
  **missing** project `components/` dir is not an error (FR-121i).
- **Dependencies:** `yamlparse.go`.

### 6.3 Go: YAML parser (`srv/server/yamlparse.go`)
- **Purpose:** convert one YAML file's bytes (YAML — §7.6) into a `ComponentType`.
- **Satisfies:** FR-061, FR-062, FR-062a, FR-062b, FR-062c, FR-062d, FR-062e, FR-062f, FR-063, FR-064, FR-066, FR-066a, FR-066i, FR-066j, FR-104, FR-104a.
- **Interface (the deferral boundary — now bound to the YAML format in §7.6):**
  - `ParseComponent(path string) (ComponentType, error)`
  - The returned `ComponentType` MUST be fully populated for the fields in §7.1.
  - Any **behavioral / GALasm** content MUST be captured verbatim into
    `ComponentType.Behavior` (a single string) and otherwise ignored (FR-066).
  - Unknown keys MUST be ignored (not error) so future additions don't break the
    parser (FR-066). With `gopkg.in/yaml.v3` this means **not** enabling
    `KnownFields(true)`.
- **Behavior:** decode the file with `gopkg.in/yaml.v3` (YAML 1.2 core schema, so
  single-letter scalars like `N`/`Y` stay strings) into an intermediate struct,
  then build and validate the `ComponentType`. The parser validates `type` present
  (a non-empty string, the display name) and resolves the library key `id`
  (FR-066e): the explicit `id:` if given, else derived as `type-` + (`partnumber`
  ‖ `type`) via `deriveComponentID`, so the format stays additive (FR-066) and a
  file without `id:` still loads. Then: every pin has a valid `side` ∈
  {left,right,top,bottom}, integer `pos ≥ 0`, `dir` ∈ {in,out,bidir,tristate};
  pin names are **unique** within the file (duplicates would make saved endpoint
  references like `U3.A0` ambiguous) — with the single exception of `NC`, which may
  repeat because nothing may ever reference it (FR-062f), and which is additionally
  rejected as a `groups[]` member and as the `clock:` pin; group names are unique; every pin-group
  member names an existing pin; every pin-group is **geometrically coherent**
  (FR-063a) — all members share one `side`, and no non-member pin lies between
  them on that side (members form a contiguous run by `pos`); every pin `pos`
  fits within the resolved outline
  (left/right pins: `pos ≤ height`; top/bottom pins: `pos ≤ width` — only an
  explicit `outline:` can violate this). An optional `clock: <pin name>`
  (FR-062d) must name an existing pin with `dir: in`; whether the behavior block
  actually *requires* a clock (uses `.R`) is checked client-side at Run time
  (§6.13), since the server keeps the behavior opaque (FR-066). An optional
  `internal: [names…]` (FR-079c) is carried onto the `ComponentType` as a
  string list (`Internal []string` in `types.go`, `yaml:"internal"`), the same
  opaque-carry treatment as `clock:`/`gal:`: the server validates only that each
  name is a non-empty legal signal token, that the list has no duplicates, and
  that no name collides with a pin name (buried nodes and pins share one signal
  namespace); whether each declared node actually has a `.R` equation is checked
  client-side at Run (§6.13), since the behavior stays opaque (FR-066). An optional
  `gal: <device>` (FR-066a) must be one of `GAL16V8`/`GAL20V8`/`GAL22V10`/
  `GAL20RA10`; the server validates only the device **name** and carries it onto
  the `ComponentType` — the dialect it selects (strict vs extended) is enforced
  client-side by the simulator at Run (§6.13), since the behavior block is
  otherwise opaque (FR-066). Power and ground
  pins are **not represented** — there is no `pwr`/`power` direction and such
  pins are simply omitted from the file (and thus from the symbol and the
  simulation). An optional top-level `physical:` block (FR-062e) is carried
  verbatim onto the `ComponentType` (the same opaque-carry treatment as `mem:`)
  for netlist exporters only; when present the parser validates **physical
  completeness**: `pincount` is a positive integer; every signal pin carries a
  `number`; every `power[]` entry has a non-empty `name` and a `number`; the
  signal, power, and `nc` numbers are mutually distinct and together account
  for exactly 1..`pincount`; and no `power[].name` equals a `pins[].name`. A
  violation rejects the component (loader logs and skips, like every other
  validation failure). Nothing else reads the block — it never influences
  outline, pins, groups, or behavior.
- **GAL parts load leniently (FR-066i/FR-066j, 2026-09-13).** When the document
  declares `gal:`, every validation above that would return an error — a missing
  `type` or `partnumber`, a bad `gal:` name, a malformed pin `side`/`pos`/`dir`, a
  missing or duplicate pin name, a bad group (unknown or `NC` member, duplicate
  name, FR-063a geometry), a bad `clock:`, a bad `internal:` list, a `physical:`
  completeness violation, a `pos` outside the outline, and a bad `olmc` (below) —
  is instead **appended to `ComponentType.LoadErrors`** and parsing continues;
  `ParseComponent` returns an error for a GAL file only when `yaml.v3` cannot
  decode it. Continuing needs a defined value for each bad field: a pin with no
  name is dropped (nothing can key it); a pin with an unusable `side` or `pos` is
  kept with `Unplaced: true`, which drawing, hit-testing and wiring skip (the GAL
  dialog re-seats pins by `number` regardless); an unknown `dir` loads as `in`;
  duplicate pin names are both kept; a bad group is left out of `pinGroups`; an
  invalid `clock:` is carried as written. The per-pin `olmc` key (FR-066i)
  decodes onto `Pin.OLMC`: on a GAL part it must be `reg` or `comb` on a pin whose
  `dir` is not `in`, else a load error; on any other type it is ignored. Also for
  GAL parts only, top-level keys the parser maps onto no `ComponentType` field are
  captured, decoded, into `ComponentType.Extra` so the Edit GAL part dialog can
  write them back instead of dropping them (FR-066j); FR-066's "unknown keys are
  ignored" still holds for every other type. Non-GAL files keep every rejection
  above unchanged — nothing authors them in-app, and nobody expects a red
  74-series part.
- **Outline resolution (FR-062b) — at parse time, in this order:**
  1. if the file states an explicit `outline: [w, h]`, use it;
  2. else derive a default rectangle sized to fit the author-placed pins
     (`width`/`height` = max pin `pos` per side + margin).
  The result is **always concrete** `width`/`height` in the returned
  `ComponentType` (§7.1). After resolving, validate outline dims > 0. There is no
  package mechanism: physical packages, a package-name grammar, and a parametric
  outline/pin-number generator were considered and **removed** (see §8) — outlines
  come from pins (or `outline:`) and physical pin `number`s, if present at all,
  are author-stated optional metadata used by neither drawing nor simulation.
- **Subunit components (FR-062c):** `rendertype` defaults to `unit`; a `unit`
  component is parsed exactly as above. For `rendertype: subunit` the parser
  instead validates: `renderas` ∈ the symbol set (§6.8a); `numunits > 0`; every
  pin carries a non-empty `unit` (and `pos` is ignored, not required); the set of
  distinct `unit` letters equals `numunits`; and each unit holds exactly one
  output (`out`/`bidir`/`tristate`) plus an input count that satisfies `renderas`
  (`mux2`=2 data + 1 select, `mux4`=4+2, `mux8`=8+3 where selects are the `top`
  pins; `not`=1 input; other gates ≥ 1 input). Outline resolution is **skipped**
  for subunits (`width`/`height` left 0 — the symbol module §6.8a owns geometry on
  the client).
- **Documentation fields (FR-104):** the optional `description`, `datasheet`
  (vendor/title/rev/url), and per-pin `desc` keys are decoded and copied verbatim
  into the `ComponentType` (§7.1). They are presentation-only: the parser never
  lets them influence outline, pins, or any validated structure, and applies no
  validation of its own. Absent documentation is normal (FR-066).
- **Category (FR-104a, added 2026-12-11):** the optional `category` key is decoded
  as a scalar and **normalized here, on the server, once** — `strings.TrimSpace`,
  internal whitespace runs collapsed to one space (`strings.Fields` + join), then
  `strings.ToLower` — and an absent, `null`, or empty-after-normalization value
  becomes `"other"`. The `ComponentType.Category` field is therefore **always
  populated** on every type the server returns, so the client never has to apply
  the default or the normalization itself (one rule, one place). A non-string
  scalar (e.g. `category: 7400`) is taken as its text form. A sequence or mapping
  is a validation failure through the parser's existing path: rejected for a
  non-GAL file, collected into `loadErrors` with `category` left `"other"` for a
  GAL file (FR-066j). Like the documentation keys it never influences any other
  field or validation. Because `category` is now a known key, it is no longer
  captured into a GAL type's `extra` (§7.1).
- **Error handling:** return an `error` with file + human-readable reason (and
  YAML line where `yaml.v3` supplies one) on any decode or validation failure; the
  loader logs and skips (§6.2). Never panic.
- **Dependencies:** `gopkg.in/yaml.v3`; otherwise std lib.

### 6.4 Go: HTTP API (`srv/server/api.go`)
- **Purpose:** route and handle all REST endpoints; serve static SPA.
- **Satisfies:** FR-001, FR-003, FR-046–FR-053, FR-065, FR-089 (server side),
  NFR-004, IR-001.
- **Versioning (NFR-004):** all API routes are under `/api/v1/`. New capabilities
  (e.g., a future transpiler) get new paths or a new version prefix; existing
  routes never change shape.
- **Endpoints:**

  | Method & Path | Request | Success Response | Errors |
  |---|---|---|---|
  | `GET /api/v1/components?project=<d>` | optional `project` (abs project dir) | `{"components":[ComponentType,…],"warnings":[…]}` — shared library, unioned with the project's `components/` types when `project` is given (FR-121i); `warnings` carries per-file scan reports | 500 on internal error |
  | `POST /api/v1/components` | `{"yaml":"<authored YAML>","project":"<abs project dir>","mode":"create"\|"update"}` — `mode` absent means `create` (the pre-2026-08-14 request shape, so existing callers are unaffected) | `{"component":ComponentType}` | 400 bad body / invalid YAML / missing `project` / unknown `mode`, 409 **create** whose `id` or derived filename already exists in project `components/` **or** shared library (FR-066e/FR-007a/FR-121i), 404 **update** whose `id` names no file in the project's `components/`, 403 **update** whose `id` names a **shared-library** type (never written from the app, FR-121i), 500 write failure |
  | `GET /api/v1/defaults` | – | `{"dataDir":"<abs path>"}` | – |
  | `GET /api/v1/files?path=<p>&exts=<e>&manifests=<0\|1>` | query `path` (abs; empty = data dir), optional `exts` (csv, default `json`; the single value `-` lists **directories only**, §6.5), optional `manifests=1` to include `*-manifest.json` files (excluded from listings by default, FR-121a) | `{"path","parent","entries":[{"name","isDir"}]}` | 400 bad path, 404 missing, 403 not a dir |
  | `GET /api/v1/project/info?dir=<d>` | query `dir` (abs project directory) | `{"dir","name","manifestFile","mainDesign","warnings":[…]}` — `manifestFile`/`mainDesign` are `""` when absent; `name` falls back to the folder base name; `warnings` carries the extra-manifest, unparseable-manifest, and dangling-`mainDesign` reports (FR-121a) | 400 bad path, 404 missing, 403 not a dir |
  | `POST /api/v1/project/create` | `{"path":"<abs new project dir>"}` | the created project's info (shape above; fresh manifest, no main design) — FR-121b | 400 bad path / missing parent, 409 path already exists, 500 mkdir/write failure |
  | `POST /api/v1/project/duplicate` | `{"src":"<abs>","dst":"<abs new dir>"}` | the duplicate's info (shape above) — FR-121f | 400 bad paths, 404 `src` missing, 409 `dst` exists, 500 copy failure (partial destination left; the client reports it, FR-121f) |
  | `POST /api/v1/project/import` | `{"srcProject":"<abs>","dst":"<abs project dir>","designs":["<abs>",…],"data":[{"src":"<abs>","rel":"<dst-relative>"},…],"typeIds":["<id>",…]}` — the **copy plan** the client's closure walk produced (FR-121j, §6.19) | `{"designs":[…],"data":[…],"components":[…],"warnings":[…]}` — the destination-relative names actually written, plus tray reports | 400 bad paths / empty plan / a design not directly inside `srcProject` / a `rel` escaping `dst`, 404 a source file missing, 409 **any** collision (existing destination file, or an imported type `id` already in `dst` or the shared library) — reported together, **nothing copied**, 500 copy failure (partial destination left, as with duplicate) |
  | `GET /api/v1/romfile?path=<p>` | query `path` (abs, `.bin`/`.hex`) | raw bytes (`application/octet-stream`), capped at `MaxRomBytes` 64 MiB | 400 bad/!bin·hex, 404 missing, 500 too large |
  | `POST /api/v1/ramfile?path=<p>` | query `path` (abs, `.bin`/`.hex`); raw request body = the file bytes the client formatted (FR-114g), capped at `MaxRomBytes` | `{"path":"<abs>"}` | 400 bad/!bin·hex, 413 too large, 500 write failure |
  | `GET /api/v1/design/load?path=<p>` | query `path` | `{"design":Design}` | 400, 404, 422 malformed JSON |
  | `POST /api/v1/design/save` | `{"path":"<abs>","design":Design}` | `{"path":"<abs>"}` | 400 bad body, 409/500 write failure |
  | `POST /api/v1/file/save` | `{"path":"<abs>","content":"<text>"}` | `{"path":"<abs>"}` | 400 bad body/path, 500 write failure |
  | `GET /api/v1/ping` | – | `{"ok":true}` | – (FR-089 heartbeat; no side effects) |

  Directory entries: subdirectories plus the files whose extension is in `exts`
  (default `.json`; the ROM picker passes `bin,hex`, FR-114e); the response
  includes `parent` so the dialog can offer "up". Files matching the project
  manifest pattern (`IsManifestName`, §6.5a) are filtered out by `handleFiles`
  unless the request carries `manifests=1` (the Open Project picker does,
  FR-121a/FR-121b) — the filter sits in the handler so `ListDir` stays generic.

  The **project endpoints** (FR-121 group) keep the server stateless: no
  open-project state is held; each request carries the project directory and
  delegates to `project.go` (§6.5a). `project/create` makes the directory and
  writes `<base>-manifest.json` (`{"formatVersion":1,"name":"<base>"}`);
  `project/duplicate` copies the source directory recursively, rewriting the
  recognized manifest under the destination's name (§6.5a);
  `project/import` executes a client-supplied copy plan (`ImportBlock`, §6.5a)
  after a whole-plan collision preflight — the one place the server needs the
  shared `Library`, since an imported type's `id` must not shadow a shared one
  (FR-121j/FR-121i), which is why `handleProjectImport` is closed over `lib`.

  `POST /api/v1/file/save` writes **verbatim text** — the same absolute-path
  validation and `atomicWrite` as a design save, but no JSON interpretation or
  re-indenting. Added for the C generator's delivery (FR-116: `<design>.c` +
  `runtime.c`/`runtime.h`), which `/design/save` cannot carry: that endpoint
  requires a valid-JSON body (it `json.Indent`s it), fine for `.json`/`.tv` but
  a discovered flaw in §6.17's original "ride the design-save endpoint" plan
  (corrected 2026-07-02).
- **Behavior:** decode JSON, delegate to `storage.go`/`components.go`, encode
  JSON. All responses `Content-Type: application/json`. `GET /api/v1/components`
  returns the shared library, unioned with `ScanProjectComponents(project)` when a
  `project` query param is present (FR-121i, §6.2); its `warnings` carry per-file
  scan reports for the tray. `POST /api/v1/components`
  (FR-007a) parses the submitted YAML through the same `yamlparse.go` path as a
  startup load, requires an authored marker — a `gal:` device (a GAL part,
  FR-066a/FR-066b) **or** a `mem` block (a memory device, FR-114f) — an immutable
  library-unique `id` (FR-066e), **and** a `project` directory (FR-121i) — a GAL
  submission's semantic problems are not 400s: it goes through the lenient GAL
  parse (§6.3), is written, and comes back with them in `loadErrors` (FR-066j),
  only undecodable YAML being a 400 for it — then
  writes `<id>.yaml` into `<project>/components/` (created if absent; filename
  sanitized from the `id`), and returns the parsed `ComponentType` so the client
  can add or replace the tile live (the server keeps no per-project in-memory
  library — the client library is the merge, refreshed on project switch and
  Refresh Types, FR-121i). The `mode` field selects between the two writes, and
  the handler **enforces the stated intent rather than inferring it from the
  filesystem**, so a create can never silently overwrite and an update can never
  silently create:
  - `create` (the default) rejects an `id` collision **or** an existing file of
    that name in **either** the project `components/` **or** the shared library
    → 409, never overwriting.
  - `update` (FR-007a/FR-066f) resolves the `id` through
    `ProjectComponentFiles(project)` (§6.2), which is exactly the `id → file`
    map this needs: a miss → 404 (nothing to update), a hit in the **shared**
    `Library` instead → 403 (the shared library is read-only to the app). On a
    hit it rewrites that same file through `atomicWrite`, so the definition's
    filename never moves — the `id` is immutable (FR-066e) and an update that
    changed it would be a create under a new name plus an orphan under the old.
    The parse-and-validate path is identical to a create's; only the collision
    rule differs.
  Static handler serves
  `web/` for any non-`/api/` path; unknown SPA routes fall back to `index.html`.
  Static responses carry `Cache-Control: no-store` so a plain browser reload
  always picks up edited SPA assets (localhost-only authoring tool served from the
  source tree — no hard-refresh / DevTools cache toggle needed).
- **Error handling:** consistent error envelope `{"error":"<message>"}` with the
  HTTP status above (`writeStorageError` gains `ErrProjectExists` → 409). No
  stack traces leak to the client; full detail is logged server-side.
- **Dependencies:** `storage.go`, `components.go`, `paths.go`, `project.go`.

### 6.5 Go: storage & paths (`srv/server/storage.go`, `srv/server/paths.go`)
- **Purpose:** filesystem I/O for designs; resolve the default designs dir.
- **Satisfies:** FR-050, FR-051, FR-052, FR-053, FR-055, OQ-006 (resolved).
- **Interface:**
  - `ListDir(path string, exts ...string) (DirListing, error)` — entries +
    parent (FR-053). The single ext value `"-"` is the explicit
    **directories-only** token (no file matches): the New/Duplicate Project
    location prompt uses it (§6.19). Manifest filtering is *not* done here — it
    lives in `handleFiles` (§6.4) so this stays a plain lister.
  - `LoadDesign(path string) (Design, error)` — read+unmarshal (FR-052, FR-055).
  - `SaveDesign(path string, d Design) error` — marshal (indented) + atomic write
    (write temp file in same dir, `fsync`, `rename`) to avoid truncating an
    existing design on failure (FR-046–FR-049).
  - `DesignsDir() (string, error)` — the default designs directory, creating it
    if absent (FR-050): `retrosim` inside the user's documents folder —
    macOS and Linux `~/Documents/retrosim`, Windows
    `%USERPROFILE%\Documents\retrosim` (error if `USERPROFILE` is unset).
    Implemented over `os.UserHomeDir` with per-GOOS handling. (Reworked
    2026-06-12; supersedes `AppDataDir` and its per-OS app-data locations —
    designs are user documents.)
- **Error handling:** wrap OS errors with the attempted path; map to the HTTP
  statuses in §6.4. Refuse to save with an empty/relative `path` (400).
- **Dependencies:** std `os`, `path/filepath`, `encoding/json`, `runtime`.

### 6.5a Go: projects (`srv/server/project.go`)
- **Purpose:** server side of the FR-121 project group: manifest discovery and
  tolerant parsing, project info resolution, project creation, project
  duplication, and block import. Stateless — every function takes the project
  directory.
- **Satisfies:** FR-121, FR-121a, FR-121b (server side), FR-121f (server side),
  FR-121j (server side), FR-053 (manifest exclusion helper).
- **Interface:**
  - `IsManifestName(name string) bool` — true when `name` ends in
    `-manifest.json`, case-insensitively (consistent with `ListDir`'s
    case-insensitive extension matching). Prefix-tolerant by construction
    (FR-121a): any prefix matches, so a folder renamed outside the app never
    orphans its manifest. Shared by `handleFiles`' listing filter (§6.4) and
    the functions below; mirrored by the client's `isManifestName` (§6.19).
  - `FindManifest(dir string) (file string, extras []string, err error)` —
    non-recursive scan of `dir` for matching filenames; matches are sorted by
    filename, the first is the recognized manifest, the rest are returned as
    `extras` for the FR-121a multiple-manifest report. `""` when none.
  - `ProjectInfo(dir string) (Info, error)` — `Info{Dir, Name, ManifestFile,
    MainDesign string; Warnings []string}` (JSON per §6.4). Stats `dir`
    (missing → 404 mapping, file → 403), runs `FindManifest`, and parses the
    recognized manifest **tolerantly**: decode into `map[string]any`, read
    `name`/`mainDesign` when they are strings, ignore everything else. `Name`
    falls back to `filepath.Base(dir)` when there is no manifest or no `name`
    (FR-121a). A manifest that exists but does not parse degrades to the
    fallback with a warning (never an error). A recorded `mainDesign` whose
    file no longer exists in `dir` is **cleared in the response** with a
    warning (FR-121a's dangling-main rule, checked in one place). `extras`
    become warnings too. The client posts every warning to the message tray
    (FR-074).
  - `CreateProject(path string) (Info, error)` — `path` absolute; the
    directory must **not** exist (`ErrProjectExists` → 409; the parent must
    exist, else 400 via `ErrInvalidPath` wrapping). `os.Mkdir`, then
    `atomicWrite` of `<base>-manifest.json` carrying
    `{"formatVersion":1,"name":"<base>"}` (FR-121a/FR-121b). Returns the new
    project's `Info`.
  - `DuplicateProject(src, dst string) (Info, error)` — `src` must be a
    directory (missing → 404), `dst` must not exist (`ErrProjectExists` →
    409). Creates `dst` and copies `src` **recursively**: every regular file
    byte-verbatim (`io.Copy`; symlinks followed as files — trusted local FS,
    §4.2), subdirectories preserved (`components/` etc. ride along, FR-121).
    The **recognized** manifest (`FindManifest` on `src`) is not copied
    verbatim: it is parsed tolerantly, its `name` set to
    `filepath.Base(dst)`, all other fields (including `mainDesign` and unknown
    keys) preserved, and written as `<base(dst)>-manifest.json` (FR-121f). An
    unparseable recognized manifest falls back to a fresh minimal manifest
    plus a warning in the returned `Info`. **Extra** manifests copy verbatim
    (already a reported anomaly, FR-121a). A mid-copy failure returns the
    error and leaves the partial destination — **no rollback**, per FR-121f;
    the client reports it for manual cleanup.
  - `ImportBlock(lib *Library, spec ImportSpec) (ImportResult, error)`
    (FR-121j) — executes the **copy plan** the client's closure walk produced
    (§6.19). `ImportSpec{SrcProject, Dst string; Designs []string; Data
    []ImportData{Src, Rel string}; TypeIDs []string}`;
    `ImportResult{Designs, Data, Components, Warnings []string}` naming what
    was written, destination-relative. The server deliberately parses **no
    design JSON** — it is handed paths, not designs (§8) — but it does own the
    component-library half of the job:
    - *Validate.* `SrcProject` and `Dst` absolute, existing, distinct
      directories; at least one design; every design an existing regular file
      whose `filepath.Dir` **is** `SrcProject` (the flat-source rule
      re-checked server-side); every `Data.Rel` relative, `Clean`-stable, and
      non-escaping; every `Data.Src` an existing regular file.
    - *Resolve types.* `ProjectComponentFiles(SrcProject)` (§6.2) maps
      `id → filename`; a `TypeID` found there becomes a `components/` copy. An
      id in neither that map nor `lib` yields a **warning** (the design's
      embedded `typeData` still carries it, FR-057), never an error; an id
      satisfied by the shared library is silently skipped (nothing to copy).
    - *Collision preflight — the whole plan, before any write.* Every planned
      destination must not exist and must be unique within the plan; every
      imported type's `id` must be absent from `lib` **and** from
      `ScanProjectComponents(Dst)`. All collisions are collected and returned
      as one `ErrImportCollision` (→ 409) listing them; **nothing is copied**
      (FR-121j). Only the destination `components/` filename is checked, not
      the shared directory's — unlike `Library.Create` (§6.2), whose filename
      is *derived* from the id, an imported file's name is arbitrary and lands
      in a different directory, so the id check alone carries the
      no-shadowing guarantee.
    - *Copy.* Designs → `Dst/<base>`; data → `Dst/<rel>`; component YAML →
      `Dst/components/<file>` — each byte-verbatim through the same `copyFile`
      as duplicate (`O_EXCL`, a second guard against the race the preflight
      cannot close), parents `MkdirAll`ed. A mid-copy failure returns the
      error and leaves what was written, the FR-121f precedent.
- **Error handling:** new sentinel `ErrProjectExists` mapped to 409 by
  `writeStorageError` (§6.4), joined by `ErrImportCollision` → 409 (FR-121j);
  everything else wraps the attempted path and maps
  through the existing table. All manifest-content problems are warnings, never
  failures — a project must stay usable with a broken manifest (FR-121a).
- **Dependencies:** std `os`, `io`, `path/filepath`, `encoding/json`, `sort`,
  `strings`; `storage.go` (`atomicWrite`).

### 6.6 JS: model & netlist (`web/js/model/design.js`, `web/js/model/netlist.js`)
- **Purpose:** the in-browser canonical design and the operations on it; net
  derivation.
- **Satisfies:** FR-011, FR-018, FR-030, FR-034a, FR-034b, FR-037a, FR-043a,
  FR-056–FR-060, FR-059a, FR-060a.
- **Data:** the `Design` object (§7.2), including its **`vertices`** collection
  (§7.1a), and pure helper functions. Mutations are performed **only** by Command
  objects (§6.10), but the low-level operations live here so they are
  unit-testable in isolation:
  - `addInstance(design, type, x, y, rotation) → instance` — assigns the
    `refdes` `U<n>` where `n = max(design.refCounters.U, 1 + max(existing numeric
    suffixes))`, then advances the counter past `n` (FR-011/FR-011c); the
    numeric-suffix scan ignores any trailing unit letter so `U5A` counts as 5.
    The same high-water rule governs every series — `A-<n>`/`N-<n>` here by
    renderType, `X<n>` in `addSubDesignInstance` (§6.14), and the paste remap
    (§6.15) — via one shared allocator (`allocRefNum(design, series)`), which
    also self-heals a hand-edited file whose counter lags the components
    (FR-011c load rule). `refCounters` lives on the design and is persisted
    (§7.2, format v3); it is **never wound back** — not by undo/redo, not by
    `snapshotConnectivity` reverts, not by the FR-024a failure restore (§6.10).
    The `refdes` is the instance's immutable internal identity — the foreign key
    used by vertices (`ref`, §7.1a), bus group-snaps, selection, and persistence
    — and is auto-allocated, never user-edited. The displayed designator is a
    separate, free-form `label` (FR-011b) defaulting to the `refdes`; it is not
    set here (left absent so it lazily falls back to `refdes` on draw) and is
    edited only via `setLabelCmd` (§6.10). A placed **RAM** (a `mem` block with
    `kind:"ram"` and a `ramFile`, FR-114g) additionally has its save-file path
    **re-derived from the new refdes** here (FR-114h, helpers below), so a type's
    one path never becomes two instances writing the same file; the instance's
    derived path is what `placeComponent` captures for redo (§6.10).
  - **RAM save-file helpers (FR-114h)**, beside `addInstance` because placement is
    one of the two rules' application points and paste (§6.15) is the other, which
    imports them from here: `ramFileOf(inst)` — the instance's RAM save file or
    `null`, and deliberately *not* a ROM's `romFile`, which is shared read-only
    content (FR-114e); `takenRamFiles(design)` — every save file already spoken
    for in the design; and the pure `derivedRamFile(path, refdes, taken)` — split
    off directory and extension, strip a trailing designator suffix from the stem
    (`/-(?:U\d+[A-Z]*|A-\d+|N-\d+|X\d+)$/`, so copies of copies do not compound),
    append `-<refdes>`, then, while the candidate is in `taken`, insert `-2`,
    `-3`, … before the extension. Pure and unit-tested apart from either caller.
  - `addSubunitPackage(design, type, x, y) → instance[]` (FR-013a/FR-011) —
    allocates **one** U-number and creates `type.numUnits` sibling instances
    `U<n>A`, `U<n>B`, … Each sibling gets a per-unit `typeData` holding only that
    unit's pins (in list order) plus `renderAs`/`unit`, and `width`/`height` from
    the symbol footprint (§6.8a). The units are offset (stacked vertically by
    footprint height + 1) so they do not overlap on drop.
  - `refreshInstance(design, inst, libType, {noDrop}={}) → {ok, dropped[]} | {skip: reason}` (FR-088) —
    replaces `inst.typeData` with a fresh copy of `libType` (for a subunit
    sibling, the per-unit filtered copy, reusing `addSubunitPackage`'s
    per-unit derivation), preserving refdes/position/rotation/wiring and
    `overrides`, and dropping override keys that no longer name a delay or
    declared property. Three fields of the copied type data are **per-instance
    state riding in it** and are restored onto the fresh copy rather than
    adopted from the library: a memory instance's `mem.romFile` (FR-114e) and,
    equally, a RAM's `mem.ramFile`/`mem.ramLoad` — the path FR-114h derived at
    placement or paste, so adopting the metatype's would put every refreshed
    instance back onto one shared file (FR-088); a
    `portN`'s width-driven `pins`/`pinGroups`/footprint, regenerated by
    `portNFields(inst.width)` (FR-071e) — the library holds only the palette
    default width, so a plain copy would shrink a placed 16-bit port to 8 and
    strand its own bus group connection on pins it no longer had; and a note's
    auto-sized footprint, re-derived by `noteSize(inst.text)` (FR-071f), the
    library holding only the empty-note minimum. **Skips** (returning the
    reason) on one condition only: `renderType` differs, the incompatibility
    with no correspondence between old shape and new to preserve. A pin the
    instance still references but the new definition lacks (subunits: lacks in
    the same unit) no longer skips — the refresh proceeds and the stale
    reference is **dropped**, in the two places a `(refdes, pin)` pair lives
    (§7.2): a `pin`/`connector` **vertex** is demoted to a `free` vertex keeping
    its last-known point (`ref`/`pin` deleted), leaving its wire on the sheet to
    be re-attached rather than re-drawn; a bus **group connection** whose
    `bitMap` names any vanished pin is dropped **whole**, never per-bit (that
    would silently change the bus's topology). The wire-endpoint contract
    (§7.1a) still holds either way: a demoted vertex is a legal free vertex, and
    no conductor is left naming a pin that does not exist. `dropped[]` returns
    one entry per removed reference, each carrying what it removed **and enough
    prior state to restore it**, so the command layer (§6.10) can report every
    drop to the tray (FR-074) and revert it exactly. This makes the refresh the
    **same** sweep `resolveSubDesigns` runs after a child interface change
    (FR-099b, §6.14) — one remedy for a vanished pin on every *interactive* path
    (reworked
    2026-08-14, FR-088; supersedes the earlier deliberate split in which a
    refresh *declined* the new definition and left the instance stale, which
    disagreed with both the FR-099b sweep and `repairStructure`'s load-time drop,
    §7.4, and left the instance in exactly the out-of-date condition the action
    exists to end). A fourth argument, `{noDrop: true}`, **restores the old
    behavior for a caller that cannot accept a connectivity change**: instead of
    dropping, `refreshInstance` returns `{skip: reason}` naming the pin, exactly
    as it did before the rework, and the instance is left untouched. The editor
    never passes it; the batch tool always does (below). Keeping the two
    behaviors in one function is deliberate — the compatibility scan that finds
    a vanished reference is the same scan either way, and duplicating it in the
    tool is how the two would drift apart.
  - **Batch tool contract (`web/tools/refresh-types.js`, §9).** The tool edits
    saved design files in place and rewrites **only** `components[].typeData`
    and `overrides`, leaving each file's `wires`/`buses`/`vertices` and its
    derived `nets` array (A4/FR-059a) untouched — a premise the drop rework
    would otherwise break. It therefore calls `refreshInstance` with
    `{noDrop: true}` and **declines** any instance whose refresh would break a
    connection, reporting it through the tool's existing per-instance skip list
    (instance, type, and the pin that vanished) alongside the `renderType` skips.
    The rest of the file still refreshes and is still written: a declined
    instance costs that one instance's update, not the batch. A file left with
    declined instances is a file whose definitions moved past its wiring, and
    the fix is to open it in the editor — where the same refresh *does* drop and
    report, and where a human can see the dangling ends and undo if the answer
    is wrong. That asymmetry is the point: an unattended batch job may not
    silently unwire a design it is not showing anyone, and the interactive
    refresh may not silently leave one stale.
  - `pinWorldPos(instance, pinOrName) → {x,y}` — applies rotation (§6.7). For
    subunit instances the unrotated pin offset comes from the symbol module
    (§6.8a) keyed by `renderAs`, input count, pin role, and slot index (the pin's
    order among same-role pins of its unit); for `unit` instances it comes from
    `side`/`position` as before. A `pin`
    vertex's position is **derived** from this; when the instance moves or rotates
    its pin vertices are recomputed, so wires referencing them **stretch
    automatically** (FR-018) with no per-segment fix-up.
    The second argument is a **pin record or a pin name**, and which one a caller
    passes is not a convenience: `NC` may repeat within a type (FR-062f), so a
    name resolves by `find` to the *first* pin bearing it. Any caller **walking**
    `typeData.pins` — the renderer (§6.8) and the pin hit-test (§6.9) — passes the
    **record**, so each repeated `NC` pin lays out where it was declared. Callers
    resolving a **saved reference** (a `pin` vertex's `v.pin`, a bus group member,
    a DRC ref) pass the name, which is sound by construction: nothing may ever
    save a reference to an `NC` pin (FR-062f), so a name that reaches this path
    names exactly one pin. `pinVisualPos` takes the same two forms and forwards
    them. (Added 2026-09-09: both took a name only, which drew and hit-tested all
    of a part's `NC` pins on top of the first one.)
  - `addVertex`/`removeVertex`, `addWire/addBus` (both reject a degenerate
    conductor whose two endpoints resolve to the **same vertex** — e.g. a wire
    from a pin to itself; the interaction layer additionally ignores a
    same-pin destination click rather than erroring), `insertBend`, `moveBend`,
    `deleteBend`, `branchWire` (creates or reuses a `junction` vertex; if the
    branch point lands on an interior `bend` path-point, that point flips to a
    `node` referencing the new vertex; an unequal-width bus↔bus T-junction records
    the FR-039b alignment `offset` on that vertex), `breakoutBit` (FR-043a: create a
    `junction` vertex on a bus with `bit` set to the chosen lane, and start a
    single-bit wire from it), `danglingEndAt` (FR-034c: find a free, non-snapped
    endpoint vertex within tol of a point that is the end of exactly one conductor,
    returning it with its conductor and width so the tool can target it),
    `joinFreeEnd` (FR-034c: splice the two distinct same-type/equal-width
    conductors meeting at a free vertex into one, the shared point becoming a bend,
    pruning it if collinear per FR-033c; called by `addWire`/`addBus` commands for a
    `vertex` endpoint. An unequal-width bus end-join does **not** splice — it keeps
    both buses and records an FR-039b `offset` junction at the shared vertex), `deleteWire` (decrements junction-vertex ref counts,
    demoting to `free`/deleting per §3.3 G2; prunes all-`free` wires per FR-030),
    `deleteSegment` (FR-033d: cut a conductor at one path edge into two parts,
    promoting a cut `bend` to a `free`-vertex endpoint and keeping a cut `node` as
    is; drop a <2-point part; the two parts inherit width/bitNames and each
    `groupConnection` follows the part keeping its vertex; then `cleanup`),
    `deleteInstance` (converts the instance's `pin` vertices to `free` and drops
    every bus `groupConnection` whose `instance` is the deleted refdes — the bus
    remains, its endpoint dangling (FR-018a) — then runs the FR-030 sweep; for a
    subunit instance it expands to **all** siblings sharing the package U-number
    — FR-018b — as one operation, the confirmation dialog being a chrome-layer
    concern §6.11), `setBusWidth`, `setBusBitNames`, `snapBusGroup`,
    `setOverride`.
- **Netlist (`netlist.js`) — `buildNets(design) → Net[]` (FR-034b/FR-059a/FR-037a):**
  Union-find runs over **bit-lanes**, not raw vertices, so a width-*w* bus
  contributes *w* independent nets (A7). A *lane* is one electrical conductor:
  a wire is 1 lane; a bus `B` is lanes `(B, 0…w-1)`.
  ```
  uf = UnionFind()                              # nodes are lanes
  lane(wire)         = ("wire", wire.id)
  lane(bus, i)       = ("bus",  bus.id, i)

  # 1. plain-wire connectivity: two wires sharing a vertex are one lane
  for each pair of wires sharing a vertex id:  union(lane(w1), lane(w2))
  for each wire pin-vertex pv:                  attach pin pv→ lane(wire)

  # 2. bus group snap (FR-042): bit i ↔ group pin bitMap[i]
  for each bus B, each groupConnection gc on B:
      for i, pinName in enumerate(gc.bitMap):   attach pin gc.instance.pinName → lane(B,i)

  # 3. bus↔bus full junction (no bit index): align lanes by index, or — for an
  #    unequal-width join (FR-039b) — by the junction's alignment offset k.
  for each junction vertex V shared by buses B1,B2 with V.bit == null:
      (wide, narrow) = the wider / narrower of (B1, B2)   # equal → offset 0
      k = V.offset ?? 0                        # wide bit that maps to narrow bit 0
      if k < 0 or k + width(narrow) > width(wide):
          # invalid alignment (only possible in a hand-edited file): warn —
          # never silently minimize — and skip the join.
          warn(invalid bus-join alignment at V); continue
      for i in 0..width(narrow)-1:             union(lane(narrow,i), lane(wide,k+i))

  # 4. breakout (FR-043a): wire taps one bus bit via junction vertex with V.bit set
  for each junction vertex V with V.bit == b shared by bus B and wire W:
      union(lane(W), lane(B, b))

  # 5. shared pins (FR-034b): a pin ties together every lane attached to it
  #    (e.g. a wire ending on U1.A0 plus a bus bit group-snapped to A0)
  for each pin P with attached lanes L1..Ln:
      for i in 2..n:                            union(lane(L1), lane(Li))

  # 6. connector ports (FR-094a/FR-094e, §6.14): within this design, connector
  #    vertices whose port carries the same label are one net (per bit for
  #    width>1). Each connector also attaches its OWN pin to its lane, so the
  #    port pin is a queryable/drivable net member (FR-094e).
  for each connector vertex V (port ref, pin P) with a wire-lane:
      attach pin V.ref.P → lane(V)                        # FR-094e net membership
  for each label L among connector vertices:
      union all lanes attached to connectors labelled L   # per bit when width>1

  groups = connected components of uf
  nets = []
  for each group with ≥1 attached pin:
      pins       = [attached pins in group]
      members    = [wire/bus ids whose lanes are in group]
      lanes      = [the lanes themselves in group]             # FR-087c
      provenance = [{bus, bit, name?} for bus-lanes in group]   # FR-060a
      nets.push({pins, members, lanes, provenance, name: pickName(provenance)})
  ```
  `members` and `lanes` differ where it matters: a **bus id** appears in the
  `members` of every net one of its bits lands on (that is what lets a conflict
  redden the whole conductor, FR-082), whereas each **lane** belongs to exactly
  one net. Only lanes can answer "what is the value of this conductor bit",
  which is why the probe's `valueOfLane` (§6.13, FR-087c) keys on them.
  `pickName` prefers an explicit bus `bitNames[bit]` (FR-037b), else a connected
  pin name, else null. This uses **ids and bit indices only** — never pixel
  coordinates — satisfying FR-059a/FR-060a. (Connector ports are unioned by label
  in step 6, which now **also** attaches each connector's own pin to its net so a
  port is a queryable/drivable member (FR-094e) — a labelled net is still named by
  its label, `labelByRoot` winning over `pickName`; cross-file off-sheet
  continuation, FR-101a, is composed at simulation time, not here — §6.14.)

  **`buildNets` is also the design rule check's input** (FR-124, §6.21), which
  joins the simulator (§6.13), the C generator (§6.17), and the NDL exporter
  (§6.18) as a consumer. The DRC needs no change here and adds no field — the
  prediction §4.1 made when it deferred rule checking — but two properties of the
  contract above are load-bearing for it and are stated here so a future change
  does not quietly break it:
  - **Only groups with ≥1 attached pin become nets** (the `for each group with ≥1
    attached pin` line). A conductor reaching no pin at all is therefore *absent*
    from the result, not present as an empty net. This is why §6.21's R3 finds its
    "pin on no conductor" case by subtracting the netlist's pins from the
    instances' pins rather than by looking for a driverless net, and why R7 reads
    `kind === "free"` vertices (§7.1a) directly instead.
  - **`lanes` carry their conductor kind** (`wire:` vs `bus:`), which is what lets
    R4 ask whether a net is one bit wide. That question is about the **net**, not
    the conductor: a single lane broken out of a bus (step 4, FR-043a) is a 1-bit
    net and is checked as one.

  The DRC does **not** consume `provenance` or `name`: `pickName` is derived and
  volatile (a moved label renames a net), so §6.21 identifies net-scoped findings
  by their pin set and quotes the name only for readability (FR-124c).
- **Error handling:** operations validate references (e.g., moving a bend index
  that exists); invalid ops throw and are caught by the Store, which leaves state
  unchanged and surfaces a non-fatal toast. `buildNets`'s `onWarn` (the invalid
  bus-join alignment above) is passed through to the DRC's report notice line as a
  file-level warning, never promoted to a finding (§6.21) — it describes the file,
  not the circuit.
- **Dependencies:** none (pure JS).

### 6.7 JS: geometry & rotation (`web/js/geometry.js`)
- **Purpose:** grid snapping, viewport transforms, rotation math.
- **Satisfies:** FR-012, FR-015, FR-017, FR-020, FR-021, FR-033c.
- **Collinear-bend pruning (FR-033c):** `isRedundantBend(prev, cur, next)` returns
  true when `cur` lies on segment `prev→next` — cross-product within `EPS` (1e-9)
  **and** within the `prev`/`next` bounding box, so dropping it cannot change the
  drawn shape. `pruneCollinearBends(points)` runs a single left-to-right pass over a
  polyline (endpoints included), comparing each interior point against the last
  *kept* point and the next original point, so a run of collinear points collapses
  fully. `interaction.js` (§6.9) uses these at conductor commit and at bend/segment
  drag-end; the model primitives (`addWire`/`addBus`) are left untouched.
- **Rotation (grid-preserving):** an instance has origin `(x,y)` (its unrotated
  top-left, on the grid) and `rotation ∈ {0,90,180,270}`. A pin's unrotated
  offset `(dx,dy)` (integers, from the pin layout) maps to a rotated offset:
  ```
    0:   ( dx,  dy)      90:  (-dy,  dx)
    180: (-dx, -dy)      270: ( dy, -dx)
  ```
  `pinWorld = (x,y) + rotatedOffset`. Because offsets are integers and 90° turns
  map integers→integers, **pins always land on grid intersections** (FR-021).
  Subunit pins use the same rotation math; their unrotated integer offsets come
  from the symbol module (§6.8a) instead of `side`/`position`, so they too stay
  on the grid (including mux selects, whose bubble is on-grid with a cosmetic stub
  to the sloped edge — FR-013b).
- **Upright labels (FR-012/FR-015/FR-020):** the outline and pin stubs are drawn
  through the rotated transform, but each text label (pin name, refdes, type) is
  drawn **in screen space with identity rotation**, anchored at the label's
  world point transformed to screen. Thus labels never rotate.
- **Dependencies:** none.

### 6.8 JS: Canvas renderer (`web/js/engine/canvas.js`)
- **Purpose:** draw the whole scene; own the render loop and viewport.
- **Satisfies:** FR-012–FR-015, FR-020, FR-021, FR-022, FR-023, FR-036, FR-037,
  FR-068 (simulated indicator states), FR-082 (red conflict nets), FR-087d (view-mode
  conductor colouring), NFR-005.
- **Interface:** `init(canvasEl, store)`, `setViewport({pan, zoom})`,
  `setMarquee(rect | null)` (the live rubber-band rectangle + window/crossing
  mode, FR-016b), `requestRender()`, `onAfterRender(fn) → unsubscribe`. Renders on
  a `requestAnimationFrame` loop
  **only when dirty** (a render is requested), to meet NFR-005 without busy-spinning.
  `onAfterRender` fires its callbacks at the end of each actual `draw()`; the
  probe sheet (§6.11, FR-087c) uses it to refresh its values on exactly the frames
  the canvas repaints, which is what keeps a live probe from polling and lets an
  idle design stay idle (FR-085).
- **Backing-store sizing:** the device-pixel backing store
  (`canvas.width/height = round(clientSize × devicePixelRatio)`) is kept in sync
  with the element's CSS box by a **`ResizeObserver` on the canvas** (plus the
  `window` resize listener for `devicePixelRatio`-only changes), not by the
  window resize event alone — the canvas shrinks whenever sibling chrome grows
  (e.g. the status bar populating its trays after init) with no window resize,
  which would otherwise leave the backing store stale. Each frame clears the
  **whole backing store in device pixels** (identity transform) before applying
  the DPR scale, so neither a stale size nor the `round()` sub-pixel sliver can
  leave an uncleared bottom strip that accumulates drag-image fragments.
- **Draw order:** grid → buses (thick blue, width annotation `/n` at midpoint,
  FR-036/FR-037) → wires (thin black) → components (outline, pin leads, pin
  labels) → **vertex marks** → **group-snap braces** → upright text labels →
  selection highlight → tool preview (rubber-band polyline — the proposed route,
  §6.9a — plus the prospective group-snap brace, and the placement ghost) →
  marquee rectangle (FR-016b: window mode solid, crossing mode dashed, distinct
  stroke colors). Vertex marks and braces are drawn **after** components (moved
  2026-06-18; previously before) so a component body can never hide a
  connection/dangling indicator that sits on or under it.
- **View-mode conductor colouring (FR-087d):** when `store.state.viewMode` is set,
  `drawWires`/`drawBuses` take their stroke from the run's **sampled** values rather
  than from the ordinary black/blue. The colour is chosen by a single helper,
  `viewColor(sim, lanes)`, applied per conductor: `VIEW_ONE` (gold) when every lane
  sampled 1, `VIEW_ZERO` (black) when every lane sampled 0, `VIEW_UNKNOWN` (gray)
  otherwise — which covers a U or Z lane and, on a bus, bits that disagree
  (FR-087d's agreement rule; a wire has one lane, so the same three cases collapse
  to the 1/0/U-or-Z mapping the FR states for wires). The lanes are the conductor's
  existing lane keys (`wire:<id>`, `bus:<id>:<bit>`, §6.6), read through
  `sim.sampledValueOfLane` (§6.13) — the sampled twin of the probe's `valueOfLane`.
  **Precedence is unchanged in shape:** selection blue (which a run never has, the
  selection being locked empty, FR-087) → conflict red → view colour → ordinary
  black/blue, so FR-082's red still wins in view mode. Line widths and everything
  that is not a conductor — the bus `/n` annotation included — are untouched, so the
  mode changes stroke colour and nothing else. The renderer treats a missing
  `sampledValueOfLane` as "no snapshot" and falls back to the ordinary colours: the
  vector panel's held-run view (§6.16) publishes only the three probe fields, and
  view mode is not offered under a hold anyway (FR-087d).
- **Vertex marks (`drawVertices`):** a `junction` vertex draws a filled black dot.
  A `pin`/`connector` vertex with **two or more** conductor path-ends on it
  (fan-out, FR-034a) draws the same dot at each pair of ends' **branch point**
  (FR-034d): the two paths, oriented outward from the pin, are walked together
  (`branchPoint`) while their segment directions coincide, advancing by the
  shorter leg; the divergence point gets the dot. Ends arriving from different
  directions diverge at the pin itself and dot at its visual attachment point
  (`pinVisualPos`, FR-013d — where the wire ends are drawn to meet); ends
  sharing a collinear run dot at the visible T instead. Pairwise for ≥ 3 ends,
  coalescing duplicates. The ends are gathered from every wire's and bus's
  first/last path point. (Added 2026-07-19; branch-point walk added same day —
  the unconditional attachment-point dot landed mid-run when ends overlap.)
  A `free` vertex draws a red hollow "dangling" square (FR-029) **unless** it is a
  bus endpoint named by some bus's `groupConnections` (group-snapped, FR-042), in
  which case it draws nothing — its group-snap brace (below) is its indicator and
  it must not show the dangling mark. The group-snapped set is built the same way
  the §6.6 cleanup sweep builds its `snapped` set.
- **Group-snap braces (`drawBusBraces`, FR-042a):** for each bus `groupConnection`
  the renderer recomputes the brace from the bound instance + the connection's
  **claimed pins** via `busGroupBrace(inst, gc.bitMap)` — a sub-range of the group
  for a partial connection, the whole group for an equal-width one (FR-041c). The
  two tips sit at the claimed block's outermost pins' visual positions and the apex
  is anchored at the **block's middle pin's grid point** (`floor(k/2)`, `k` = block
  size), `BUS_BRACE_DEPTH` (integer) grid units outward — strokes it as two cubic
  Béziers meeting at the apex in a point (`strokeBrace`). Anchoring on a real middle
  pin keeps the apex on a grid intersection for an even pin count (the halves are
  then asymmetric), so the bus endpoint placed there is on-grid too. Because that
  endpoint follows the component (FR-018c), the bus terminates exactly at the brace
  point. The live bus-drag preview reuses the same helper for the pack-low block of
  the accepting group nearest the cursor (§6.9).
- **Component drawing dispatches on `renderType`:** a `unit` instance draws the
  rectangle path as today; a `subunit` instance draws its schematic symbol via the
  symbol module (§6.8a) — the gate/mux outline path plus an upright refdes (e.g.
  `U5A`). The grid-point/stub rule is common to both paths (FR-013/FR-013b). A
  `unit` instance (built-ins included) draws the FR-013 connection lead — a short
  outward segment from each `pinWorldPos` to `pinVisualPos` (0.5 grid out). A
  `subunit` instance draws no resting lead (FR-013c); instead, when that
  subunit is hovered (`state.hover`) or selected, the common path draws a short
  tick as an outward lead along the pin axis from the pin's grid point. In
  both paths an inverting output's bubble is owned by the symbol
  (`pinHasOwnBubble`, §6.8a), so the common path draws neither a lead nor a tick
  there. For subunit symbols the common path anchors each pin's
  upright name label to the body outline (`pinLabelEdge`, §6.8a) rather than the
  pin point, so stubs never bisect labels.
- **Unit pin-label placement (FR-015a):** for a `unit` instance the pin name is
  edge-anchored rather than centered on an inward-nudged point. The renderer picks
  the label's `textAlign`/`textBaseline` from the rotated outward direction (`outR`)
  so the text hugs its border edge — left-align inside a left edge, right-align
  inside a right edge, top/bottom baselines for horizontal edges — and offsets the
  anchor one small fixed pixel margin inward from the pin's screen point. Because
  the text then grows toward the body center, the gap to the border is constant
  regardless of name length and short names are not pushed inward. Alignment is set
  per pin and the labels stay upright/screen-space (FR-015). Subunit labels keep the
  centered inward-nudge off `pinLabelEdge`.
- **Text note (`note` renderType, FR-071f):** `drawComponent` gains a `note`
  branch (`drawNote`) drawing the note's `inst.text` line-broken on its embedded
  newlines. An outline box over the instance's auto-sized footprint —
  `width`/`height` recomputed in whole grid units from the wrapped text (a small
  minimum when empty) — is drawn **only when the note is selected or being edited**
  (dashed **blue** at rest-selected, solid when editing); at rest, unselected, only
  the text is drawn, with no box. Unlike every other instance the note draws **no
  refdes/type label and no pins/bubbles** (FR-011a/FR-012 exemptions). The text
  (and the box when shown) is emitted in the instance's local grid frame and
  projected through `rotateOffset`, so it turns with the instance (FR-071f rotation
  exception); the text is **not** re-uprighted the way pin/refdes labels are.
  While the note is the active text-entry target, the renderer **skips it
  entirely** — a DOM `<textarea>` overlay (§6.9) covers it — so the canvas never
  draws the note that is being edited; on commit the overlay is removed and the
  note draws normally again. The renderer knows the editing note from a transient
  `editing` refdes set via `setEditingNote` (§6.9).
- **Wire attachment drawing (FR-013d):** wire/bus *endpoint* segments and the
  rubber-band preview draw to the pin's visual attachment point —
  `pinVisualPos` (model/design.js): the lead's outer end (grid point + 0.5 grid
  outward along the pin side, rotation-aware) for lead pins, the plain grid point
  for subunit pins. Drawing only: path vertices keep the on-grid pin coordinate
  (FR-021/FR-059), so saves, netlist, and hit-tested wire geometry are
  unchanged.
- **Grid (FR-021):** draw grid dots/lines only when `scale` is large enough that
  spacing ≥ a threshold (e.g., 6 px); otherwise draw a coarser grid to avoid
  moiré and cost.
- **Simulation display (§6.13):** when the transient `state.sim` view is present,
  the indicator render branch draws its glyph from `sim.valueOfPin(refdes, "IN")`
  — `1` → white bubble/black "1", `0` → black bubble/white "0", U or Z → the gray
  "?" (FR-068) — and any wire/bus whose conductor is in `sim.conflictedConductors`
  strokes red instead of black/blue (FR-082). When `state.sim` is null the whole
  scene draws design-time: `?` bubbles, gray bar graphs, no conflict strokes, and
  switches at their specified settings. The engine drops the view at Stop (FR-085),
  so that is exactly the post-run appearance — the renderer needs no notion of
  "a run just ended", which is what keeps the values and the switch positions that
  produced them from ever disagreeing.
- **Error handling:** rendering is read-only over the model; a malformed instance
  (e.g., unknown type) is drawn as a red placeholder box with the type name, never
  throwing out of the loop.
- **Dependencies:** `geometry.js`, `engine/symbols.js` (§6.8a), model (read-only),
  store (subscribe).

### 6.8a JS: schematic symbol geometry (`web/js/engine/symbols.js`)
- **Purpose:** the single source of truth for subunit symbol geometry, in grid
  units, shared by the model (pin positions, §6.6), the renderer (§6.8), and
  hit-test (§6.9) so they cannot drift apart.
- **Satisfies:** FR-013a, FR-013b, FR-014a.
- **Interface (pure functions, no rendering state):**
  - `symbolFootprint(renderAs, nIn) → {width, height}` — grid-unit bounding box.
  - `pinSlotOffset(renderAs, nIn, role, slotIndex) → {x, y}` — unrotated grid
    offset from the instance origin for the `slotIndex`-th pin of role
    `in`\|`out`\|`sel`. Every returned offset is integer (on-grid).
  - `drawSymbol(ctx, renderAs, nIn, instance, vp)` — strokes the gate/mux outline,
    any mux select stubs, the inverting-gate inversion bubble + output stub, and
    OR-family input stubs (connection marks — unit leads or subunit hover/select
    ticks per FR-013/FR-013c — are drawn by the common pin path in §6.8, except for
    the inverting output, whose bubble the symbol owns).
  - `pinHasOwnBubble(typeData, pin) → bool` — true for an inverting gate's output:
    the symbol's inversion bubble is that pin's single connection mark, so §6.8
    must not draw a second one (no extra bubble and no hover/select tick, FR-013c).
  - `pinLabelEdge(typeData, pin) → {x, y}` — grid point on the body outline from
    which the pin's upright name label hangs (§6.8 nudges a few px inward). Anchors
    to the body, not the pin point, so stubs never bisect the label.
- **Geometry (representative; tuned in code):** gates are width 4, height
  `2·nIn`, inputs on rows `1, 3, …`, output centered on the right edge; `not`
  width 3. Inverting gates (`nand`/`nor`/`xnor`/`not`) carry one inversion bubble
  tangent to the tip with a short stub out to the on-grid output pin; that bubble
  is the connection point (no separate pin bubble). OR-family gates
  (`or`/`nor`/`xor`/`xnor`) have a concave back, so each input pin point on the
  left edge gets a short stub to the back curve. Multiplexers draw as a trapezoid
  whose long left side has height `nData+1` (data inputs on rows `1..nData`),
  short right side carries the centered output, top/bottom edges slope toward the
  right, and select bubbles sit on their grid point on the top with a short stub
  to the sloped edge (FR-013b).
- **Dependencies:** `geometry.js`.

### 6.9 JS: interaction / tool FSM (`web/js/engine/interaction.js`, `hittest.js`)
- **Purpose:** translate pointer/keyboard events into Commands; hit-testing.
- **Satisfies:** FR-008–FR-010, FR-016–FR-019, FR-025, FR-026–FR-034, FR-027b,
  FR-027c (with §6.9a), FR-033c, FR-038–FR-043a, FR-039a.
- **Tools / states:** `SELECT` (default, FR-004), `PLACE(type)` (transient, set by
  palette click), `WIRE`, `BUS`. The FSM also has transient sub-states for
  in-progress gestures (e.g., `WIRE_AWAIT_DEST`, `DRAGGING_BEND`,
  `DRAGGING_COMPONENT`, `DRAGGING_BUS_ENDPOINT`, `MARQUEE`).

  | State | Event | Action → Command | Next state |
  |---|---|---|---|
  | SELECT | hover pin | show wire cursor (FR-027b) | SELECT |
  | SELECT | click pin | begin wire at pin, auto-arming WIRE from select (FR-027b) | WIRE_AWAIT_DEST |
  | SELECT | click component | select it, replacing the selection (FR-016) | SELECT |
  | SELECT | shift-click object | toggle it in the selection (component/wire/bus, FR-016a) | SELECT |
  | SELECT | drag selected component | `MoveComponent` for each selected component (snap, stretch connected segs FR-018) + `TranslateWiring` for the interior wiring of the moving set (FR-018c) **and the non-pin vertices of any explicitly selected conductor segments** (FR-018d), as one `composite` | SELECT |
  | SELECT | press Delete on selection | `DeleteComponent`/`DeleteWire`/`DeleteBus`/`DeleteSegment` per selected ref kind (FR-018a/FR-033a/FR-033d/FR-016a), as one `composite`; the conductor deletes are queued with `{ifPresent: true}` — an earlier delete's cascade (FR-029/FR-030) may already have removed a selected conductor by apply time, which must skip, not fail the whole composite (FR-024a) | SELECT |
  | SELECT | press `r` on selection | one `RotateSelection` turning every selected component, the interior bends/junctions (FR-018c), **and the non-pin vertices of any explicitly selected conductor segments** (FR-018d) rigidly about a single grid-snapped pivot (FR-019/FR-016a) | SELECT |
  | SELECT | click wire/bus segment | select that **segment** (`{kind:"segment", id, segIndex}`), replacing the selection (FR-031) | SELECT |
  | SELECT | drag from wire/bus segment | `InsertBend` at nearest grid pt, the new bend dragging until release (FR-031) | DRAGGING_BEND |
  | SELECT | drag bend point | `MoveBend` (rubber-band FR-032) | DRAGGING_BEND |
  | SELECT | right-click bend | context menu → `DeleteBend` (FR-033) | SELECT |
  | SELECT | right-click bus | context menu → `SetBusWidth` (FR-038) | SELECT |
  | SELECT | right-click bare canvas | recenter view on the cursor's world point + arm pending zoom anchor at canvas center (FR-023b) | SELECT |
  | SELECT | press bare canvas | begin rubber-band; snapshot pre-drag selection (FR-016b/FR-023a) | MARQUEE |
  | SELECT | release bare canvas (no drag) | clear selection (Shift preserves) (FR-023a) | SELECT |
  | MARQUEE | drag | window (drag right) or crossing (drag left) hits; live-update selection (replace, or Shift-add to the snapshot) (FR-016b) | MARQUEE |
  | MARQUEE | release | commit the live selection (FR-016b) | SELECT |
  | MARQUEE | Esc | cancel; restore the pre-drag selection (FR-016b) | SELECT |
  | PLACE(t) | click canvas | `PlaceComponent(t,@grid)` (FR-009) | SELECT (one-shot FR-010) |
  | (palette) | drag tile→canvas drop | `PlaceComponent(t,@grid)` (FR-008) | SELECT |
  | WIRE | click pin | begin wire at pin | WIRE_AWAIT_DEST |
  | WIRE | click existing segment | begin **branch**: create/reuse a `junction` vertex at the nearest grid pt, splitting that point of the host path into a `node` (FR-034) | WIRE_AWAIT_DEST |
  | WIRE_AWAIT_DEST | click pin/segment (real target) | `AddWire(a,b,bends)` — `bends` = the concatenated per-leg route corners with the locked waypoints between legs (`legBends`, FR-027/FR-027c/FR-027e, FR-034a/b) | SELECT (FR-028) |
  | WIRE_AWAIT_DEST | click bare canvas | lock a **waypoint** at the nearest grid pt; the router re-inits from it for the live leg (FR-027e) | WIRE_AWAIT_DEST |
  | WIRE_AWAIT_DEST | Backspace | pop the most-recent locked waypoint (FR-027e) | WIRE_AWAIT_DEST |
  | WIRE_AWAIT_DEST | Esc | cancel the in-progress conductor (`setTool("select")`) | SELECT |
  | BUS | (same as WIRE; an empty-canvas click locks a waypoint and no longer ends the bus at a free point — FR-027e) | `AddBus(...)` | SELECT (FR-040, A6) |
  | BUS | drag endpoint onto component | snap-connect (FR-041–043, §below) | SELECT |
  | BUS | drag endpoint onto another bus | join if equal width; else **reject** (FR-039a) | SELECT |
  | WIRE | click a bus segment (no source yet) | **breakout**: prompt bit index, create `junction` vertex with `bit` set, begin 1-bit wire (FR-043a) | WIRE_AWAIT_DEST |
  | WIRE_AWAIT_DEST | click a bus segment | **breakout (terminate)**: prompt bit index, create `junction` with `bit` set, commit a 1-bit wire from the source along the drawn route (FR-043b); cancel keeps drawing | SELECT (FR-028) |

- **Hit-testing (`hittest.js`):** in world space — components are rectangles
  (their rotated bounding outline); pins use the FR-013d hot region: a circle
  of radius 0.7 grid units centered on the pin's visual attachment point
  (`pinVisualPos`), with the **nearest** pin winning when nearby pins' regions
  overlap (pins sit 1 grid unit apart, so any tolerance > 0.5 overlaps);
  wire/bus segments use point-to-segment distance, and bend points are points.
  Their pick tolerance is a constant in **screen pixels** (≈6 px for segments,
  ≈8 px for bends so a bend keeps priority over the segment it sits on),
  converted to world units at the current zoom (`tol = px / scaleFor(viewport)`,
  in `interaction.js`), so the catch band stays a comfortable, zoom-independent
  size; a world-unit tolerance instead shrinks to a sub-pixel target when zoomed
  out. (The pin hot region, FR-013d, is a world-unit 0.7-radius circle — its
  size is tied to the 1-grid-unit pin pitch, not the cursor — except for the
  **select-mode** FR-027b hotspot, which caps it at
  `min(PIN_HIT_TOL, PIN_PICK_PX / scaleFor(viewport))`, `PIN_PICK_PX ≈ 12 px`
  in `interaction.js`, so at high zoom the hotspot shrinks in world terms and a
  1-grid-unit wire stub off a pin stays selectable; wire/bus-drawing pin
  snapping keeps the full 0.7. Added 2026-07-19.) `junction`/`free`
  vertices are points. When targets overlap, pins take priority over
  segments, and segments over component bodies.
  `marqueeHits(design, world0, world1, mode)` returns the selection refs for a
  rubber-band (FR-016b): **window** mode (`mode === "window"`) keeps objects whose
  whole extent is inside the rectangle — a component's bounding box, or all of a
  wire/bus path's world points; **crossing** mode keeps any object the rectangle
  intersects or encloses (bbox overlap; segment-vs-rectangle intersection).
- **Wire-mode cursor (FR-025/FR-027b):** the wire cursor is a short diagonal
  line **centered on the pointer** with a small open dot at its midpoint
  marking the active point; the hotspot is the image center. Supplied as an
  inline SVG data-URI so no asset file or server MIME mapping is needed. A
  symmetric glyph with a center hotspot keeps the visible aim point and the
  true active point coincident — including under cursor scaling, which
  preserves the center — so a rubber band anchors exactly where the glyph says
  it will. (Reworked 2026-06-11; supersedes both the tip-at-origin design and
  the original (5,5)-endpoint hotspot: any glyph whose visible mass sits off
  to one side of its active point reads as a "jump" the moment a rubber band
  exposes the true point.) It is set while `WIRE` is active, and in `SELECT`
  while the pointer is over a wire hotspot (FR-027b). **`BUS` has the matching
  bus cursor (FR-035a):** the same diagonal-plus-centre-dot construction drawn at
  the bus stroke weight in the bus blue `#1565c0` — a miniature of the conductor
  it draws, as the wire cursor is of a wire, distinguished by exactly what
  distinguishes the two on the canvas. The centre dot is filled white so the
  thicker stroke cannot close it up. A width-annotation slash tick was drawn,
  rendered and **rejected**: at a 20px cursor, against a 3px stroke, it reads as
  a blob or a cross rather than a slash, and divorced from its bit count it
  annotates nothing. The toolbar reuses the glyph as the Bus button's label
  beside the Wire button's (FR-025), but in `currentColor`, not bus blue, so it
  themes with every other toolbar icon and survives the active-button highlight;
  stroke weight alone carries the distinction there, which at 18px it does. (The two icon buttons
  also retired the button builder's hard-coded "Wire" `aria-label`/`title`
  fallback, which would have labelled the Bus button "Wire tool" — each tool now
  carries its own `label` whether or not it renders as an icon.) `SELECT` off
  any hotspot uses the default pointer. Every tool's cursor is named in exactly
  one place, `toolCursor(tool)`; anything not `select`/`wire`/`bus`/`probe`
  (place, paste, markPin) keeps the generic crosshair. **Select-mode hotspots
  (FR-027b):** a single helper, `selectHotspotAt(design, world, pinTol, bendTol)`, answers what a `SELECT`
  click would arm — `{ tool, source }` or `null` — and **both** the hover cursor
  and the click go through it, so the cue a hotspot shows cannot drift from what
  clicking it does. A **pin** yields `WIRE` with a `pin` source (pins take hit
  priority over component bodies, so the click does not select/drag the
  component). A **dangling end** (FR-029, the red square; `danglingEndAt` at
  `bendTol`) yields the tool matching its conductor — `WIRE` or `BUS`, the latter
  carrying the end's width — with the same `kind:"vertex"` source those tools'
  own start handlers build, so the new conductor **joins** onto that end (FR-034c)
  instead of branching. Resolved before the junction/bend/segment cases, which is
  what supersedes a dangling-end click selecting the host conductor; an end is
  never an interior junction or bend, so nothing else is shadowed. Both arm their
  tool through `setTool`, reusing its machinery (clears `wireSource`/waypoints,
  sets the cursor, highlights the toolbar) and then the ordinary rubber-band
  preview, destination click and one-shot return to `SELECT` (FR-028/FR-040).
  The cursor a tool shows lives in one place, `toolCursor(tool)`, which `setTool`
  and the hotspot hover share. (Dangling-end hotspot added 2026-09-20.)
- **Route preview (FR-027a/FR-027c):** while a wire/bus awaits its destination,
  each mousemove calls the router (§6.9a) from the preview anchor
  (`previewAnchorWorld`, the FR-013d visual attachment point) to the snapped
  cursor and hands the resulting polyline to `renderer.setPreview`; a `null`
  result falls back to the straight two-point segment, preserving the original
  FR-027a behavior. The destination click passes the *current* proposal's
  interior corners to `AddWire`/`AddBus` as initial bend points — thereafter
  they are indistinguishable from manually inserted bends (FR-031–FR-033).
  **Destination snapping is tool-gated (FR-027a):** `previewRoute` re-targets the
  live leg to a hovered **pin** — escape and visual attachment point and all — only
  in `WIRE` (including the FR-027b select-mode wire), because only a wire can
  commit there. In `BUS` it does not, since `busTargetAt` never yields a pin
  target; the bus preview runs to the cursor, and a pin-group apex reaches it
  through `busGroupHoverPreview` instead. Without the gate the bus preview drew a
  neat escaped approach to any hovered pin while the click committed a
  component-body or free target somewhere else entirely — the same
  preview-promises-what-commit-produces rule the breakout taps already obey
  (below). (Gate added 2026-09-20.)
  `routerEndpoint` is the single place a spec becomes a router endpoint, and the
  single place an `escape`/`owner` is attached (§6.9a): `kind:"pin"` yields the
  pin grid point, `pinEscapeWorld`, and the pin's refdes; `kind:"group"` yields
  the block's brace apex, `busGroupBrace().out`, and the group's refdes
  (FR-042a); everything else stays a bare point.
- **Locked waypoints (FR-027e):** the FSM holds `wireWaypoints` (an array of
  grid points) alongside `wireSource`, cleared by `resetInteraction`. While a
  conductor is in progress, an empty-canvas click (`wireTargetAt` → `null` for
  wires; `busTargetAt` → `kind:"free"` for buses) pushes a waypoint instead of
  completing; Backspace pops the last one; Esc clears all. The preview is the
  **locked legs** (`source→waypoint₁→…→last`, recomputed but visually fixed) plus
  the **live leg** from the last waypoint to the cursor — each leg routed
  independently by `proposeRoute` (a free waypoint carries no escape), assembled
  by `legPolyline`/`lockedLegPoints`/`concatDedup`. On commit, `legBends` returns
  the concatenation of every leg's interior corners with the waypoint coordinates
  inserted between legs, so the waypoints land as ordinary bend points. A
  conductor completes only on a real target; a bus can no longer end at a free
  point on an empty click (it may still *start* free). The commands and save
  format are unchanged — waypoints are just additional interior bends.
- **Join on a dangling end (FR-034c):** before the segment/branch check, both the
  start and completion paths — the wire-tool **start** handler, and the completion
  resolvers `wireTargetAt`/`busTargetAt` (the bus start runs through `busTargetAt`
  too) — call `danglingEndAt(design, pt, tol)` (§6.6) to detect a click on an
  existing **free, unconnected** endpoint of the **same conductor type** (and, for
  the bus tool, the same width); a hit returns a `kind:"vertex"` source/target
  carrying that vertex id (and the bus width), so no `junction` is created. The bus completion handler rejects a width-mismatched
  vertex target with the FR-039a toast, mirroring its bus↔bus branch check. After
  `addWire`/`addBus`, the command calls `joinFreeEnd(design, vertexId)` (§6.6) for
  any `vertex`-kind endpoint: when that vertex is now a free, non-snapped end
  shared by exactly two **distinct same-type** conductors (equal width for buses),
  it splices their paths into one — the shared point becoming an interior bend —
  removes the vertex, and prunes the join bend if collinear (FR-033c). The result
  is one conductor with no junction and no dangling mark. (Scoped to the
  completion commands, not global `cleanup`, so deleting a component that leaves
  two wires on a shared pin does not silently merge them.)
  Breakout taps (FR-043a) are excluded: they keep the straight preview and the
  two-point commit (`breakoutBitCmd` carries no bends), so their preview never
  promises a route the commit won't produce. (Reworked 2026-06-12; supersedes
  the straight-line-only preview and two-point commit.)
- **Collinear-bend pruning (FR-033c):** redundant, non-bending bend points are
  removed at three points, all using `geometry.js`'s `isRedundantBend` /
  `pruneCollinearBends` (§6.7). (a) *Conductor commit:* `prunedLegBends(stops)`
  rebuilds the full polyline (resolved source/target coords plus `legBends`),
  prunes it, and returns the surviving interior bends; it feeds every commit path —
  `AddWire`, `AddBus`, and the terminate-on-bus breakout (`breakoutBitCmd`,
  FR-043b) — so collinear routed corners and straight-line waypoints (FR-027e)
  never commit as bends, folded into the single creation command. (The start-on-bus
  breakout, FR-043a, commits straight with no bends and is unaffected.)
  (b) *Bend drag-end:* if the dragged bend's final position is collinear with its
  path neighbours, the mouseup dispatches `DeleteBend` instead of `MoveBend`
  (undo restores it). (c) *Segment drag-end:* if the released point is collinear
  with the host segment's endpoints, the live preview bend is dropped and **no**
  command is dispatched. Buses share these paths (FR-039). Previously-saved
  conductors are not retroactively swept.
- **Bus snap-connect (FR-041–FR-043a, A3/A7):** an endpoint targets a pin group
  one of two ways (`busTargetAt`, priority: bus segment > nearby group > body):
  Group **acceptance** is design-aware (FR-041/FR-041c): for an instance + group,
  `groupFreeBlock(design, refdes, group, width)` scans the group's pins in declared
  order, excludes pins already claimed by existing `groupConnections` on that
  instance+group (across all buses), and returns the **pack-low** block — the first
  `width` pins of the lowest contiguous free run of length ≥ `width` — or `null` if
  none fits. `groupsAcceptingBus(design, inst, width)` returns `[{group, block}]`
  for the groups that fit. Both the proximity and body paths key off these.
  - **Proximity (FR-042b):** `busGroupAt(world, width)` returns the accepting group
    nearest the cursor within `GROUP_SNAP_RANGE` of its **block's** pins or brace
    apex — no body click required. This yields a `kind:"group"` target naming that
    group **and its claimed block**, so it snaps directly (no dialog) with the
    endpoint at the block's brace apex. The same helper drives the live brace
    feedback, so a click wherever the brace shows starts/ends the bus there.
    `width == null` means **any width** (the block is the group's whole pack-low
    free run): the first-endpoint feedback and click pass `null` (the bus has no
    committed width yet, FR-042c), so a fresh bus shows feedback for — and adopts
    the free-block width of — the nearest group. Once the first endpoint fixes the
    width, the second endpoint passes that width and acceptance is by free block of
    that exact size (FR-041c). When the in-progress bus's source endpoint is a group
    snap (`wireSource.kind === "group"`), `updateWirePreview` also recomputes that
    source group's brace each frame and includes it in the preview so the
    originating connection stays drawn for the whole drag, independent of the
    cursor-near destination brace (FR-042b); `drawPreview` strokes both.
  - **Body click (FR-041):** falling back to the component body, compute the
    accepting groups via `groupsAcceptingBus`: **0** → leave the endpoint
    **unconnected** (FR-043); **1** → snap automatically to its block; **≥2** → open
    the **disambiguation dialog** (§6.11), choose by name (cancel → unconnected,
    FR-041b). Within one group the pack-low block is the single placement, so the
    dialog never disambiguates positions.
    The **1** case is resolved by `bodySnapTarget` inside `busTargetAt`, not at
    commit (FR-041a): the body target is rewritten to the same `kind:"group"`
    target the proximity path yields — apex, group name and block width — so the
    two ways of landing on a group are one code path downstream. Resolving it late was invisible for
    a *destination* click (that click is the commit) but wrong for a **source**:
    the rubber band anchored at the clicked point and routed from it for the whole
    drag, then the commit moved the endpoint to an apex that could be at the far
    end of the part. `planBusEndpoint` still handles the **0** and **≥2** cases at
    commit — with two or more groups the user has not chosen yet, so there is
    nothing truthful to preview. (Early resolution added 2026-09-20.)
  A snap stores a `groupConnection` whose `bitMap` is the claimed block (bit *i* →
  `block[i]`, FR-042) and, if the bus has no `bitNames`, adopts that block's pin
  names (FR-037b). The snapped endpoint is placed at the block's brace apex
  (`busGroupBrace`, §6.8/FR-042a), and **routed to along the brace's outward
  normal** (FR-027c): `commitBus` rewrites a snapped endpoint's *command* spec to
  a plain `kind:"free"` apex point — the command records the binding as group
  metadata, not geometry — but hands `prunedLegBends` a parallel **router** spec
  that keeps `kind:"group"`, so `routerEndpoint` can still recover the apex
  escape. Preview and commit therefore route identically; `busGroupHoverPreview`
  passes the apex with `escape: brace.out` directly. (Apex escape added
  2026-09-20; supersedes routing to a bare apex point, which let the bus arrive
  broadside through the brace glyph.) `snapBusGroup` recomputes the pack-low block from
  current design state, so it matches what the feedback showed and sequential snaps
  in one commit pack correctly.
- **Breakout (FR-043a/FR-043b):** in WIRE mode, clicking a **bus** segment creates a
  `junction` vertex on that bus with `bit` = the chosen lane (the `chooseBitDialog`
  picker, labeled with `bitNames` when present) and a single-bit wire tying it into
  exactly that bit's net via the §6.6 lane union. This works in **both directions**:
  - As the **first** click (no `wireSource`), `startBreakout` arms a `breakout`
    wire source and the next click takes the destination — committed **straight**
    (`breakoutBitCmd` carries no bends), matching the deliberately straight preview
    (§6.9 below).
  - As the **terminating** click of an already-in-progress wire (FR-043b): the wire
    click handler hit-tests a bus segment (priority pin > bus > wire-branch, mirroring
    the start priority) *before* `wireTargetAt`, since `wireTargetAt` does not detect
    buses. On a bus hit it awaits `chooseBitDialog`, then dispatches `breakoutBitCmd`
    with the in-progress `wireSource` as the breakout wire's far endpoint and the
    drawn route's bends (`legBends([wireSource, …waypoints, busPoint])`, **reversed**
    because `breakoutBit` builds the path junction→dest). Honoring the bends keeps the
    commit faithful to the routed preview the user already sees; cancelling the dialog
    leaves the wire in progress. `breakoutBitCmd` resolves a `branch` far endpoint
    through `resolveSpec` (a pin/free/vertex endpoint passes through unchanged).
- **Width-mismatch guard (FR-039a):** a gesture that would join two buses of
  unequal width is rejected at drop time with a non-fatal toast; no command is
  dispatched. *Snap-connect, breakout, and bit-names may be deferred from the MVP
  per requirements; the model and save format support them regardless (A7).*
- **Simulation lock (FR-087):** while `store.state.simulating` the FSM accepts
  only pan, zoom, and hover; gestures that would dispatch a command — drags,
  deletes, wire/bus starts (including pin hotspots), placements — and palette/tool
  arming are ignored, as is the context menu's mutating items. Selection is locked
  too: a left-click that would select a wire, bus, or component instead posts the
  status-bar message "Editor is locked while the simulator is running" via
  `postMessage` (§6.11, `chrome/statusbar.js`) and leaves the selection unchanged;
  a bare-canvas click is ignored silently (no marquee, no message). The sole
  exception is a click on an **interactive built-in** (FR-087b): if the hit
  component's type has an `INTERACTIONS` handler (§6.11), the FSM applies it via
  `store.setLiveInput(inst, INTERACTIONS[type])` — a non-undoable, **non-dirtying**
  change to the instance's run-time copy that wakes the simulator (§6.10) — instead
  of reporting the lock. The switch's handler toggles `switchState` 0↔1 on that copy
  (FR-087a). Two generalizations came with the debug-input port (FR-094g, 2026-08-19):
  the hit must also **qualify** — a port is interactive only when this run's
  `sim.debugPorts` map lists it (§6.14), and one that does not falls through to the
  lock message like any other component — and the FSM passes the handler a **hit
  descriptor** `{bit}` alongside the instance, resolved for a `portN` as the index of
  the nearest pentagon center so each bit of a multi-bit port is its own click target.
  Neither is port-specific: they are the conditional-interactivity and sub-target
  clauses of FR-087b, and the switch handler simply ignores the second argument.
  A port additionally **yields to probe mode** — the qualification is skipped while
  `probeClaimsClick(state)` holds, so the click falls through to the probe branch below
  (FR-087c's port exception). The ordering is thus: switch → probe → port → lock message.
  (Reworked 2026-06-17; supersedes selection remaining available during a
  run. Reworked 2026-08-05; supersedes `store.applyLive(() => INTERACTIONS[type](inst))`,
  which wrote the saved instance and dirtied the design.)
- **Probe mode (FR-087c):** a second exception to the lock, and the only other
  way a click under it does anything. Probe is realized as a **tool value**,
  `store.state.tool === "probe"`, so it rides the existing tool FSM and
  `setTool("probe")` automatically un-highlights Select (FR-087c's "supplants
  Select"); `PROBE_CURSOR` is an inline SVG data-URI beside `WIRE_CURSOR`, its
  hotspot at the **image centre** with the arrow tip drawn there (the FR-025
  scaling rationale, which FR-087c adopts). A probe click is routed by
  `probeClaimsClick(store.state)` — `tool === "probe" && (simulating ||
  vectorHold)` — which `onPointerDown` tests **independently of the lock**, at two
  sites: inside the lock branch, after the interactive-built-in exception so a
  switch click still toggles (FR-087c: switches are never probe targets), and
  again on the unlocked path, which is the one a **held** vector run takes since
  a hold stopped locking the design (FR-115h, 2026-08-02). Both call
  `probeTargetAt(world)` over the ordinary hit-test precedence (`hitPin` →
  `hitJunction` → `hitSegment`/`hitBusSegment` → `hitComponent`) and
  `store.setProbe(target)`; a miss clears it. Nothing is dispatched and the
  selection is never touched. (Corrected 2026-08-04: this paragraph described the
  probe click as living in the **lock branch alone**, which is what the code did
  and is why a probe click under a hold fell through to selection and showed the
  component's property sheet instead of a reading — FR-087c has required the
  probe to work under a hold since it was written.) `setTool("probe")` is reachable
  only while `simulating || vectorHold`; `Esc`, the toolbar toggle, and the end of
  the run or hold all call `setTool("select")`, which restores the default cursor.
  The resolved target is a small descriptor — `{kind:"pin",refdes,pin}`,
  `{kind:"junction",lane,x,y}`, `{kind:"wire",id}`, `{kind:"bus",id,width}`, or
  `{kind:"component",refdes}` — carrying the **lane** (`wire:<id>` /
  `bus:<id>:<bit>`, §6.6) or `(refdes,pin)` needed to read it, so the panel never
  re-hit-tests. Resolving once at click time is safe because the probe exists only
  while a simulation runs or a vector run is held (FR-087c), and the design cannot
  change under the simulation lock (FR-087). A **held** vector run no longer locks
  the design (FR-115h, 2026-08-02), but the first design edit releases the hold, so
  the probe target cannot outlive the design it resolved against.
- **Note text-entry mode (FR-071f):** editing a note overlays a real DOM
  `<textarea>` on the page, positioned over the note, and lets the browser handle
  the caret, text selection, and clipboard natively (DQ-001, §12). A SELECT-mode
  sub-state, `editingNote`, holds the note's refdes and the live textarea element.
  It is entered two ways: automatically when a `note` built-in is placed (the
  one-shot placement ends in this mode rather than plain SELECT), and by a
  **double-click** whose hit-test lands on a placed note. On entry the FSM creates
  the textarea (value = `inst.text`, caret at end), focuses it, and tells the
  renderer to **hide the canvas note** while editing (§6.8) so only the overlay
  shows; the overlay is placed at the note's screen position (`worldToScreen` +
  the canvas's client rect) and sized/styled from the note layout constants
  (`NOTE_PAD/NOTE_LINE/NOTE_FONT × scale`) to approximate the canvas text. The
  overlay is drawn **unrotated regardless of the note's rotation** — rotation of
  the editing overlay is deliberately out of scope (DQ-001, §12); the committed note
  still rotates normally (§6.8). The textarea owns keystrokes: **Shift+Enter**
  inserts a newline (native), **Enter** (no shift) commits, **Escape** commits,
  and a blur (click outside) or any tool switch commits. Commit reads the
  textarea value, removes the overlay, un-hides the canvas note, and dispatches a
  `setNoteText` command (§6.10) only when the text changed (recomputing the
  auto-sized footprint, FR-071f). The global keydown handler ignores events whose
  target is the textarea (as it already does for input fields), so editor
  shortcuts never fire mid-edit. Text-entry mode is unavailable while a simulation
  runs (the editor is locked, above), consistent with other design edits.
- **Reveal (FR-124f, added 2026-08-02):** `revealRefs(refs)` — exported beside
  `fitToScreen` — frames a set of objects named by design-rule findings (§6.21).
  It is the **only** entry point in this module that is not driven by a pointer or
  key event: the DRC report calls it directly, having already set the selection.
  ```
  boxes = []
  for ref in refs:                       # "U12" | "U5C.A" | "w7:v31"
      inst  = instance named by the ref's refdes part
      if ref names a pin        → box = point(pinWorldPos(inst, pin))
      elif ref names a vertex   → box = point(vertex.x, vertex.y)
      elif inst exists          → box = instance footprint (pos + rotated w×h)
      else                      → skip                     # stale finding
      boxes.push(box)
  if boxes empty: return                 # no view change at all
  b = union(boxes) grown to a minimum span so a single point is not degenerate
  zoom = clamp(min(w*0.9/spanX, h*0.9/spanY), MIN_ZOOM, REVEAL_MAX_ZOOM)
  renderer.setViewport(centerViewportOn({pan:{x:0,y:0}, zoom}, center(b), w, h))
  ```
  This is `fitToScreen`'s arithmetic (FR-022a) against a smaller box, with two
  additions that exist for this caller: the **minimum span**, without which
  revealing a single pin divides by zero, and **`REVEAL_MAX_ZOOM`** (2× default),
  without which revealing a single pin magnifies to absurdity — a fit computed
  against a one-point box is otherwise unbounded. Refs that resolve to nothing are
  skipped rather than treated as the origin; a call whose refs *all* fail to
  resolve moves the view **not at all**, which is the right behavior for a stale
  finding (FR-124i) and is why the empty check precedes the union rather than
  falling out of it. `revealRefs` reads the design and the viewport and dispatches
  **no** command: framing is view state, never design state, exactly as
  `fitToScreen` and `zoomBy` are.
- **Error handling:** clicks on empty space in WIRE/BUS state are ignored (no
  partial wire). A gesture that would create a zero-endpoint wire is discarded
  (FR-030). Pressing `Esc` cancels an in-progress gesture, restoring SELECT.
  `revealRefs` is total over any ref array, including refs naming deleted objects,
  malformed strings, and the empty array (all no-ops).
- **Dependencies:** `geometry.js`, `hittest.js`, store, model.

### 6.9a JS: Manhattan route proposal (`web/js/engine/router.js`)
- **Purpose:** propose a Manhattan route for an in-progress wire/bus so the
  rubber-band preview (and the committed path) loops around components instead
  of rat's-nesting under them — notably when wiring a component's output back
  to one of its own inputs.
- **Satisfies:** FR-027c, FR-027d (and the routed forms of FR-027/FR-027a); NFR-005.
- **Interface (pure function, no rendering or store state):**
  - `proposeRoute(design, from, to) → [{x,y}, …] | null` — grid-unit world
    coordinates from `from` to `to` inclusive; interior points are the proposed
    corners. `from`/`to` carry an optional `escape` direction (a unit vector)
    when the endpoint has a facing direction: the route's first/last step must
    leave/enter the endpoint along it. Two kinds of endpoint supply one — a
    **pin**, whose escape is its side's outward normal, away from the body
    (rotation-aware), and a **bus endpoint snapped to a pin group**, whose
    escape is the brace's outward normal `busGroupBrace().out` (§6.8, FR-042a),
    so the bus meets the apex head-on instead of crossing the splines. The
    router is agnostic about which: `escape` always points *away* from the
    endpoint, and the route enters along its negation, so the apex needs no
    sign flip. They also carry an optional **`owner`** — the refdes of the
    instance the endpoint belongs to — used only to widen the search bounds
    (see Algorithm). Returns `null` when no route is found — the caller falls
    back to the straight line (FR-027c). (Escape extended beyond pins
    2026-09-20, FR-027c/FR-042a.)
- **Algorithm:** A* over grid cells restricted to the bounding box of
  `from`/`to` plus a fixed padding (a few grid units, enough to loop around an
  endpoint's own component), **unioned with the outline of each endpoint's own
  component** so a route always has room to loop around the part it starts or
  ends on. That component is identified by the endpoint's `owner` refdes when
  the caller supplies one, and otherwise by `hitComponent` on the endpoint
  point. The `owner` fallback exists because the point test only finds a
  component the endpoint actually *sits on*: a pin's grid point lies on the
  body outline and hits, but a **bus apex sits `BUS_BRACE_DEPTH` units clear of
  it** and hits nothing, so a group-snapped bus got only the bare padding and
  degraded to the straight fallback whenever it needed to loop around its own
  part — the more so now that the apex escape further constrains the search.
  (Owner-keyed widening added 2026-09-20; supersedes deriving the widening
  solely from `hitComponent`.) Obstacle cells are the rotated bounding outlines
  of all component instances (the same rectangles hit-testing uses, §6.9), so
  routes never pass under a body; the route's own endpoints are always
  traversable so a pin on a body edge can escape. In addition (FR-027d), the
  segments of every existing wire and bus are decomposed into unit grid *edges*
  and collected into an occupied-edge set (keyed by the canonical ordered pair
  of the edge's two grid points); the A* neighbour expansion skips any step
  whose edge is in that set. Edge occupancy — not cell occupancy — is what makes
  crossings legal: two transverse conductors share a grid *vertex* but no edge,
  so a crossing is never blocked, while two collinear conductors share edges and
  are. Shared endpoints (fan-out at a pin, a branch junction) likewise share
  only a vertex and stay permitted. The route's own `from`/`to` endpoints (and
  their forced escape edges) are exempt so a wire can still leave a pin that
  already carries another wire. **Occupied corners (FR-027d):** in addition, the
  interior *corners* of every existing wire and bus are collected into an
  occupied-corner set, and the neighbour expansion forbids any step that would
  introduce a *turn* at one of those grid points. Two coincident bends carry no
  connection dot yet read as a junction; a straight pass-through such a point is
  already barred by the edge rule (it reuses one of the corner's arms), so only a
  turn there need be blocked. Like the edge constraint this is hard, so a route
  that would require a coincident corner degrades to the straight fallback. The
  cost function charges 1
  per step plus a turn penalty (≈ 5 steps per corner) so the search prefers
  few-bend routes over shortest-but-jagged ones; ties break toward the
  destination. The search-space bound, not the design size, caps the work: a
  few thousand cells per call, well under a millisecond — recomputing per
  mousemove stays inside the rAF render budget (NFR-005).
- **Post-processing:** collinear interior points are merged so the returned
  polyline's interior points are exactly the corners that become bend points
  on commit.
- **Error handling:** never throws on unreachable targets or degenerate input
  (zero-length, off-grid endpoints snapped by the caller); all failure modes
  return `null`.
- **Dependencies:** `geometry.js`, model (read-only). No store, no canvas —
  fully unit-testable as pure geometry.
- **Deferred (FR-027d scope boundary):** the occupied-edge constraint applies
  only to routes proposed at draw time. It does *not* re-validate after manual
  edits — dragging a bend (FR-031/FR-032) or moving a component (FR-018) can
  still drop a segment onto another. Enforcing the no-overlap invariant during
  those edits (live validation on drag, plus a chosen resolution — reject the
  drop, nudge off the conflicting edge, or warn) is a larger interaction-layer
  change left as a follow-up; it is not part of the router and is out of scope
  for the current change.

### 6.10 JS: store, commands, undo/redo (`web/js/store.js`)
- **Purpose:** single source of truth and the only mutation path; undo/redo;
  dirty tracking; pub/sub.
- **Satisfies:** FR-024, FR-049a, FR-121c (the no-project lock), NFR-006.
- **State:** `{ design, designRev, tool, selection, hover, viewport, dirty, savePath,
  designName, simulating, sim, vectorPanelOpen, consolePanelOpen, drcPanelOpen, dockActive,
  dockOrder, dockMru, dockUnread, vectorHold, probe, project }`. The six `dock*`/panel-open
  members are the docked panel area's tab bookkeeping (§6.16a, FR-123) — session-only view
  state that nonetheless notifies, because the toolbar's menu items branch on it.
  `drcPanelOpen` (FR-124g) is the third and joins through the same `setTabOpen` helper;
  unlike `vectorPanelOpen` it feeds **nothing** but the tab bookkeeping — the report
  imposes no lock and no mutual exclusion, so `isReadonly()` does not test it.
  **`designRev`** is a monotonically increasing counter bumped by every path that
  modifies the design — `dispatch`, `undo`, `redo`, `applyLive`, and `replaceDesign` —
  and by nothing else (added 2026-08-02 with FR-115h's rework). It exists because the
  store notifies for many reasons a subscriber cannot distinguish (a selection, a tool
  change, a tab switch), and one subscriber — the test-vector panel (§6.16) — must react
  to *design edits specifically*, now that they can happen under it: comparing a
  remembered `designRev` is O(1) and cannot miss an edit or fire on a non-edit. It is
  session-only and never persisted; nothing derives meaning from its value beyond
  "different from last time". It gained a **second consumer** on 2026-08-02 — the DRC
  report's stale banner (FR-124i, §6.21), which remembers the value at check time — and
  that is the whole of what staleness cost: a counter that already existed, for a panel
  in the same predicament (a modeless view of a design the user can still edit). Two
  consumers is also the argument for having generalized it here rather than leaving it
  inside §6.16.
  `project` (FR-121, §6.19) is the client-held **current project**: `null` or
  `{ dir, name, manifestFile, mainDesign }`, set via a notifying
  `setProject(p)`. Transient session state, never persisted (the server holds
  no open-project state). While `project` is `null` the design is the inert
  FR-004 placeholder (§3.1 A8): `blocked()` — the same refusal mechanism as
  the simulation lock (FR-087) — additionally refuses `dispatch`/`undo`/`redo`
  with a tray report naming the cause ("no project is open — use File ▸ New
  Project or Open Project"). `isReadonly()` is unchanged (it reports only the
  simulation lock, FR-087 — since 2026-08-02 that is all it reports, the test-vector
  panel having stopped locking the design, FR-115h); chrome reads `state.project`
  directly for item enablement (§6.11).
  `hover` is the refdes of the component currently under the cursor (or `null`),
  used only to show subunit connection ticks (FR-013c). It is transient UI state:
  set directly by the interaction layer with a plain renderer re-render, never
  through the command/undo path, and not persisted.
  `selection` is an array of selection refs (`{kind:"component",refdes}`,
  `{kind:"wire",id}`, or `{kind:"bus",id}`); an empty array means nothing is
  selected. It may hold multiple objects of any mix of kinds (FR-016a). The store
  exposes `setSelection(arr)`, `toggleSelection(ref)`, and `isSelected(ref)`; it is
  transient UI state, set outside the command/undo path and not persisted.
  `simulating` (bool) and `sim` (the simulator's display view, §6.13) are likewise
  transient and non-persisted: set via notifying setters by the sim engine. While
  `simulating`, `dispatch`/`undo`/`redo` refuse with a message-tray report instead
  of mutating (FR-087). `sim` is dropped by the engine at Stop (FR-085) — with it go
  the run-time interactive inputs and the probe target, which is what makes the
  schematic revert to its design-time appearance in one move. `clearSimView()` on
  the first design-modifying `dispatch` remains, and is now reached only by the
  other producer below: a **held** vector run publishes a view but does not lock
  the design (FR-115h), so an edit during a hold is what clears it. The **test-vector panel** is the
  other producer of a `sim` view: a vector run publishes the simulation it held at
  its final or selected row (FR-115l, §6.16), which is why `sim` and `simulating`
  are independent — a held vector run displays values with `simulating` false, and
  every `sim` consumer (the canvas, §6.8) already keys off `sim` alone.
  `vectorHold` (bool, `setVectorHold`) is the companion flag saying that view is a
  **held** vector run (FR-115l) rather than values lingering after an interactive
  Stop — the distinction `sim` alone cannot carry — and drives the "held" state
  tray (FR-073) and the toolbar's release-Stop (§6.16).
  `probe` (the probe target descriptor or `null`, `setProbe`, FR-087c, §6.9) is
  transient in the same way — never persisted, never on the undo stack, never
  dirtying. It is cleared at every moment FR-087c names: by `setSim(null)` — Stop,
  and releasing a vector hold — by `setSelection` (a selection during a live run or
  hold hands the properties panel back to the selection sheet), and by
  `clearSimView` (a design modification during a hold).
  `viewMode` (a boolean, `setViewMode`, FR-087d) is transient on exactly the same
  terms — not persisted, not undoable, not dirtying — and is cleared by
  `setSim(null)`, so Stop drops the colouring with the indicators and the probe in
  one atomic notification. It is **not** part of `state.tool`: view mode is a display
  toggle, not a tool, which is what lets it coexist with probe mode (FR-087d).
- **Atomic command failure (FR-024a):** before `cmd.apply`, `dispatch` captures
  an in-store snapshot of the design's connectivity collections (`components`,
  `wires`, `buses`, `vertices`) and id counters (`nextWireId`/`nextBusId`/
  `nextVertexId`); on a throw it restores them **in place** (design object
  identity preserved — no swap for other layers to notice), reports via
  `onError` (app-wired to the error toast), and pushes nothing onto the undo
  stack — design, history, and `dirty` stay exactly as before the failed
  action. `undo`/`redo` are wrapped identically: a throwing revert/re-apply
  restores the pre-call state and leaves both stacks unmoved. The helpers are
  local to `store.js` (kept dependency-free; tolerant of the toy designs its
  tests use) rather than reusing `commands.js`'s `snapshotConnectivity`.
  The FR-011c `refCounters` are deliberately **outside** both this snapshot and
  `snapshotConnectivity`: they are monotonic, so a failed or undone allocation
  burns its number rather than making it reusable. Previously the failure was
  caught and reported but the partial mutation stood: invisible to undo,
  `dirty` unset.
- **Live inputs during a run (FR-087a/FR-087b, reworked 2026-08-05):** an interactive
  input is **not a design change at all** — it is run-time state, held beside the
  design and keyed by refdes in the transient sim view: `state.sim.inputs[refdes]` is a
  shallow **run-time copy** of the instance carrying whatever the interaction handler
  mutated (for the switch, `switchState`). `setLiveInput(inst, mutate)` is its one
  mutator: it seeds a draft from the existing copy (else the saved instance), runs
  `mutate(draft)`, stores it, `notify()`s, and fires the **live-input channel**
  (`subscribeLive(fn) → unsubscribe`), which the sim engine subscribes to for the
  duration of a run so it can `wake()` and re-evaluate (§6.13). It does **not** set
  `dirty`, does **not** bump `designRev`, and does **not** touch the undo stacks — the
  design is genuinely read-only during a run (FR-087), so Run → click switches → Stop
  leaves it clean and saveable as authored. Copying the whole instance rather than one
  named field keeps the mechanism generic (FR-087b): any handler mutating any field
  works, and nothing here knows what a switch is. It is safe because the design cannot
  be edited during a run and the copies are dropped with the view, so a copy can never
  drift from its instance. **Readers take the copy in preference to the instance:** the
  renderer's switch branch (§6.8) and the switch behavior's `state` (§6.13) — and, since
  2026-08-19, the port branches of both, reading the `portDrive` array a debug-input click
  leaves on the copy (FR-094g, §6.14). That field is **only** ever run-time state: unlike
  `switchState` it has no persisted counterpart on the instance, so an absent copy simply
  reads as undriven, and every run therefore begins with every port undriven. Lifetime is
  exactly the sim view's, and the engine drops that view at Stop (§6.13, FR-085) — which
  is what gives FR-087a its post-Stop behavior for free: indicators return to `?` and
  clicked switches to their specified settings in the same notify, because they are the
  same object going away. `setSim(null)` clears `state.probe` with it for the same
  reason (FR-087c): a reading with no simulation behind it is the one stale value that
  would otherwise survive.
- **`applyLive(mutate)`** remains a distinct path: a real, non-undoable design change
  permitted during a run. Unlike `dispatch` it bypasses the sim lock and the undo/redo
  stacks, but sets `dirty`, bumps `designRev`, `notify()`s (so the backup snapshot,
  FR-092, sees it), fires the live-input channel, and deliberately does **not** clear
  the live `sim` view. Its **sole caller** is waiving/un-waiving a design-rule finding
  (FR-124e, §6.21) — a real change to the design that is emphatically *not* an editing
  action, so Ctrl+Z after waiving undoes the user's last wire rather than their last
  waiver. (Before 2026-08-05 the switch click was the first caller; it now uses
  `setLiveInput` above, and the two concerns — "dirties but is not undoable" and "not a
  design change at all" — are no longer conflated in one path.) The channel firing for a
  waiver is harmless: it can only fire while a simulation runs, and the check is
  disabled then (FR-124).
- **The one sanctioned mutation outside every store path (FR-124e, §6.21):** the DRC
  drops waivers that matched no finding by mutating `store.design.drcWaivers` directly
  — not through `dispatch`, not through `applyLive`, notifying nobody. This is stated
  here, in the section that owns the "all mutation flows through Commands" rule, so it
  is a *documented* exception rather than a discovered violation. It is justified by
  one requirement the store cannot otherwise meet: every mutator here sets `dirty`, and
  a pure read of the design must not mark it modified (the property FR-116/FR-119
  assert for Generate C and Export). It is safe because what it removes is by
  construction unreachable — an unmatched waiver names objects that no longer exist,
  so nothing renders it, nothing indexes it, and no undo entry can reference it — and
  it is bounded: this is the only such mutation, and any second one should be treated
  as evidence that the store needs a real non-dirtying mutator instead.
- **Command interface:** every mutating action is an object
  `{ apply(design), revert(design), label }`. The store:
  ```
  dispatch(cmd):
     cmd.apply(design)
     undoStack.push(cmd); redoStack.clear()
     if undoStack.length > UNDO_CAP: undoStack.shift()   # UNDO_CAP = 100 (≥50, NFR-006)
     dirty = true
     notify()
  undo(): cmd = undoStack.pop(); cmd.revert(design); redoStack.push(cmd); dirty=true; notify()
  redo(): cmd = redoStack.pop(); cmd.apply(design);  undoStack.push(cmd); dirty=true; notify()
  ```
- **Concrete commands:** `PlaceComponent`, `MoveComponent`, `RotateComponent`,
  `DeleteComponent`, `SetOverride`, `AddWire`, `AddBus`, `InsertBend`, `MoveBend`,
  `DeleteBend`, `DeleteWire`, `SetBusWidth`, `BranchWire`, `RefreshTypes`,
  `TranslateWiring` (shifts a set of bend points and junction/free vertices by an
  offset — the interior wiring of a group move, FR-018c). Later features added
  commands on the same pattern: `RotateSelection` (FR-019), `setLabelCmd`
  (FR-011b), `setNoteText` (FR-071f), `setDecodeLabelCmd` (FR-071k/FR-020e — one
  of a decoder's eight display strings, clipped to five characters at this single
  write path), `deleteSegmentCmd` (FR-033d),
  `SetPortProps`/`PlaceSubDesign`/`SetDefaultRender` (§6.14),
  `SetPrimaryClock` (FR-076b, dispatched by the Design Properties dialog,
  §6.11 — `PlaceComponent`/`DeleteComponent` additionally auto-set/reassign
  the same design-level field as part of their apply, capturing the prior
  value so revert restores it exactly), and the
  snapshot-based `pasteFragmentCmd` (§6.15, via `snapshotCommand`). A
  `composite` command bundles several of these into one undoable step — `apply`
  runs them in order, `revert` undoes them in reverse — so a group operation over
  a multi-object selection (FR-016a) applies and reverts as a single Ctrl-Z. Each
  captures enough
  pre-state to `revert` exactly (e.g., `MoveComponent` stores the old position;
  `DeleteComponent` stores the removed instance plus any vertex conversions/
  demotions and pruned wires it caused, so undo restores connectivity exactly).
  `RefreshTypes` (FR-088) runs `refreshInstance` over every instance against
  the client's loaded library as **one** undoable command, capturing each
  refreshed instance's prior `{typeData, overrides}` for exact revert; skipped
  instances (now only a `renderType` change) are reported once per type via the
  message tray (FR-074), and each **dropped** connection — a demoted vertex, a
  removed bus group connection — is reported individually, naming instance and
  pin, since a refresh must never quietly unwire anything. Revert therefore
  restores more than the type data: the command also captures every
  `refreshInstance` `dropped[]` entry (the vertex's prior `ref`/`pin`, the group
  connection's whole record and its index in its bus) and puts them back in
  reverse, so one Ctrl-Z returns the sheet to its pre-refresh connectivity.
  The command takes an optional **type-id filter**: with it, only instances of
  that one type are visited, with identical per-instance semantics — this is
  what the Edit GAL part save dispatches (FR-066f, §6.14), so editing a part
  cannot disturb instances of parts the user did not edit.
  `DeleteWire`/`DeleteBus`/`DeleteSegment` accept an `{ifPresent: true}` option
  making the command a **no-op when its target no longer exists at apply time**
  — used only by the multi-delete composite (§6.9, FR-016a), whose queued
  targets an earlier sub-command's cascade may have already removed; every
  other caller keeps the default throwing lookup, so a stale id elsewhere still
  surfaces as a bug (FR-024a rolls it back).
- **Dirty/unsaved (FR-049a):** `dirty` set on every dispatch, cleared on
  successful save. New/Open guard on `dirty` (confirm dialog); a `beforeunload`
  handler warns on tab close. *(MVP-deferrable per requirements; implement the
  flag now, wire the warnings when convenient.)*
- **Dependencies:** model.

### 6.11 JS: chrome widgets (`web/js/chrome/*.js`)
- **Menu/tool bar (`toolbar.js`)** — Satisfies FR-004a, FR-004b, FR-026, FR-035, FR-022, FR-022a,
  FR-023, FR-024, FR-044, FR-046, FR-049, FR-052, FR-076, FR-087, FR-088,
  FR-121b/FR-121c (chrome side), FR-121j. A
  single horizontal bar with pull-down menus on the left and always-visible
  buttons on the right (FR-004a). **Menus:** **File** — New Project…, Open
  Project…, Duplicate Project… (FR-121b, §6.19), Import Block… (FR-121j,
  §6.19 — disabled by `locked || noProject`, exactly Duplicate's predicate),
  New, Open, Save, Save As,
  Export… (FR-119, §6.18), Refresh Types; **Edit** — Undo, Redo, Copy, Paste
  (FR-111/FR-112, §6.15), Design Properties… (FR-076b, dialog below); **View** — Zoom In, Zoom Out, Fit to Screen (FR-022a,
  `interaction.fitToScreen`), Console (FR-122c, §6.20); **Tools** (named **Simulate** until the FR-124h rename) — Test Vectors… (FR-115b, §6.16),
  Generate C… (FR-116, §6.17), Design Rule Check (FR-124, §6.21 — no ellipsis: it
  opens no dialog). The Test Vectors and Console items are **not** plain
  toggles: each calls `dock.menuInvoke(key)` (§6.16a) — through the
  `onTestVectors`/`onConsole` callbacks `app.js` supplies, so the toolbar depends
  on no panel or dock module — which opens a closed tab,
  selects an open-but-background one, and closes it only when it is already
  frontmost (FR-123); both render checked while their tab is open. **Design Rule
  Check is not a toggle either, but for the opposite reason:** it is a command
  (`onDesignRuleCheck` → `drcPanel.run()`, §6.21) that opens or selects its report
  tab and never closes it (FR-124g), and it renders no checkmark — a checkmark
  would claim the item reflects a panel's state, which it does not. It is disabled
  by the same predicate as Generate C… and Export… (`simulating || vectorHold`,
  FR-124). **Buttons:**
  Select, Wire, Bus (modal tools), then **RUN/STOP** (capitalized to pair with
  STEP, FR-076), then the permanent
  **STEP** text button (FR-076a) — a `button()`, not an `iconButton()`, so it
  reads as RUN's peer rather than as a member of the debugger cluster — then,
  shown only while a run of a sequential design is active, the **Pause/Continue**
  toggle, an inline-SVG debugger glyph with a tooltip/aria-label (the Wire-icon
  pattern); they call the engine's `pause()`/`resume()`/`stepCycle()` (§6.13).
  STEP's handler `await`s `stepCycle()` (it may start a run) and then calls
  `refresh()` itself, exactly as the Pause handler does, because the paused flag
  is engine-local and no store notification follows a pause. Its disabled
  predicate is `noProject || vectorHold || !(hasClockGenerator(store.design) ||
  seqRun)` — `hasClockGenerator` (§6.6, `model/design.js`) being the root
  design's own clock-generator count, and the `seqRun` disjunct being what keeps
  a design clocked only from an embedded child steppable once running (FR-076a);
  the disabled tooltip names which clause refused. And last, shown only
  while the schematic carries live values (`simulating || vectorHold`), the
  **Probe** toggle (FR-087c), whose click calls
  `interaction.setTool(probing ? "select" : "probe")`, whose `active` class
  tracks `state.tool === "probe"`, and which — since `refresh()` is where the
  toolbar learns the run ended — also drops probe mode back to Select when
  neither live-value state holds any longer. Immediately right of it, the
  **States** toggle (FR-087d), shown only while `simulating && seqRun` — a run
  with a clock, the same `seqRun` disjunct STEP uses, since a combinational run
  has no edge to sample. Its click calls `store.setViewMode(!store.state.viewMode)`
  and its `active` class tracks `state.viewMode`; it touches neither
  `interaction.setTool` nor the probe, the two modes being independent. Turning it
  on is also where the engine is told to start sampling and to cap the clocks
  (§6.13); `setSim(null)` clears `state.viewMode`, so the button needs no
  end-of-run cleanup of its own, unlike Probe. (Pan has no control; it is
  space-drag/middle-drag or right-click-to-recenter on bare canvas —
  FR-023a/FR-023b; left-drag on bare canvas is rubber-band select, FR-016b.)
  A menu opens on click, closes on item choice / outside click / Escape, and is
  built so future commands drop in as additional items (as Copy/Paste, Test
  Vectors…, Generate C…, and Export… did).
  The Wire button shows the wire-cursor icon (the lower-right→upper-left
  diagonal line, inline SVG) instead of a text label (FR-025), keeping a
  `Wire tool` tooltip/aria-label. The active tool is highlighted; clicking a
  tool sets `store.tool`. The Run button calls the sim engine's `run()` and
  relabels to "Stop" (FR-076); while `simulating`, the design-modifying commands
  (Wire, Bus buttons; Undo, Redo, Paste, New, Open, Refresh Types, Test Vectors…,
  Generate C…, Export…, Design Properties…, and the three project items, FR-121b) are disabled —
  Save, Save As, the zoom items,
  Select, and RUN/STOP stay enabled (FR-087; the test-vector panel disabled the same
  set through `isReadonly()` until 2026-08-02, when its lock was removed —
  §6.16/FR-115h — leaving `simulating` the only cause). The **Refresh
  Types** item (FR-088, tooltip "Re-copy type data from the loaded library into
  placed components") first **re-fetches the merged library** for the current
  project (`getComponents(store.state.project.dir)`, §6.12), so externally
  added/edited `<project>/components/` types are picked up live (FR-121i; the
  shared startup library still needs a restart, FR-007), then dispatches
  `RefreshTypes` with that refreshed library. (Reworked 2026-06-21; supersedes the former flat toolbar — a row of
  text/icon buttons — whose File ops and Undo/Redo/zoom moved into menus while the
  modal tools and Run stayed as buttons. The filename is retained for now.)
  - *Current-project indicator (FR-121b)*: a `#project-name` label in the bar
    (`index.html`, styled beside `#design-name`) shows the current project's
    display name via a store subscription; before a project is current it reads
    "(no project)".
  - *No-project state (FR-121c)*: while `store.state.project` is `null`,
    `refresh()` additionally disables everything except **New Project…, Open
    Project…, Open, Select, and the View items** — i.e. it also disables Save,
    Save As, New, Export…, Refresh Types, the Tools items, Run, the Wire/Bus
    tool buttons, Undo/Redo/Paste, and Duplicate Project… (nothing to
    duplicate). The FR-004b/FR-004c key bindings honor the same enablement:
    the store's no-project `blocked()` covers every dispatch path, and the
    fileops entry points guard themselves (§6.19), so a bound key cannot
    bypass a disabled item.
  - *Menu accelerators (FR-004b)*: `addItem` takes an optional accelerator
    descriptor and renders it right-aligned in the row (a `.menu-accel` span; the
    label and hint sit in a flex row). An `accelLabel(descriptor)` helper formats
    the platform-appropriate text (⌘/⇧ on macOS via a one-time `isMac` check, else
    `Ctrl+`/`Shift+`). The new File/View key bindings live in the global keydown
    handler (§6.9, `interaction.js`) beside the existing undo/redo/copy/paste keys;
    `initInteraction` now also receives `fileops` so the handler can call it:
    `Ctrl/Cmd+O`→`fileops.open()`, `Ctrl/Cmd+S`→`fileops.save()`,
    `Shift+Ctrl/Cmd+S`→`fileops.save({saveAs})`, `Ctrl/Cmd+=`/`+`→`zoomBy(1.25)`,
    `Ctrl/Cmd+-`→`zoomBy(0.8)`, each `preventDefault`-ing the browser default, plus
    the modifier-less **`f`**→`fitToScreen()` (FR-022a), guarded by `!mod &&
    !e.altKey` so it never fires on `Cmd/Ctrl+F` and needs no `preventDefault`
    (a bare `f` has no browser default). `Ctrl/Cmd+F` was tried first and does not
    work: Chrome keeps it for the find bar and the page never sees it. Its
    descriptor carries `plain: true`, which makes `accelLabel` emit the bare key
    with no ⌘/Ctrl glyph. Save, the zoom keys, and `f` sit *above* the
    simulation-lock early-return (live while simulating, matching the menu,
    FR-087); Open sits *below* it (disabled while simulating). New (`Ctrl/Cmd+N`,
    browser-reserved) and Refresh Types get no key and no hint. The **menu-less canvas keys**
    (FR-004c) live in the same handler below the lock early-return: `w`/`b` arm
    the Wire/Bus tools from select mode, `r`/`Shift+r` rotate the selection
    (`rotateSelectionCmd`), Delete/Backspace delete it (Backspace pops a locked
    waypoint mid-conductor, FR-027e), `+`/`=`/`-` on a single bus/segment
    selection resolve the parent bus and dispatch `setBusWidthCmd` (min width 1,
    FR-038), and `Ctrl/Cmd+Y` is a redo alias.
- **Palette (rendered by `app.js` `renderPalette`; there is no separate
  `palette.js` file)** — Satisfies FR-003, FR-005, FR-006, FR-008, FR-009,
  FR-009a. Renders one fixed-size tile per `ComponentType` in a 3-column CSS
  grid, ordered per FR-006: 74-series ascending by numeric part number
  (`Number(name.slice(2))`), then free-form-named parts (GAL, memory), ties by
  library id (`partOrder`).
  Each tile is labeled with the type's full external **display name** —
  `displayName(type)` = `partnumber` for a GAL part else `name` (FR-005, no longer
  abbreviated) — with that same name leading its `title`/tooltip; `dataset.type`
  carries the type's immutable `id` (FR-066e), and the library is keyed by `id`, so
  placement, behavior lookup, and Refresh Types are unaffected by display-name
  edits. The label is sized by a small CSS font (`.palette-tile` font-size) chosen
  so a five-character name (e.g. "74125") fits the fixed tile (FR-005). A **GAL
  part** (a type carrying `partnumber`, FR-005b/FR-066b) labels its tile with the
  `partnumber` and leads its `title` with `partnumber` then the `description`
  (FR-005a) — the part number is what disambiguates same-family tiles. Two GAL
  parts of one family stay distinct because their `id`s differ, not their display
  names. An authored part created in-app (FR-066c/FR-007a) is appended
  to the upper region live (no reload), keeping the FR-006 sort; an authored part
  **edited** in-app (FR-066f) replaces its library entry and re-renders its tile
  in place, the `id` being immutable so the sort cannot move (only the label can
  change, when the `partnumber` was edited). A tile also carries a **context
  menu** (FR-006b): `renderPalette` binds `contextmenu` on the tile, and the
  handler passes the type's **`id`** — never the type object captured when the
  tile was built — to the `onTileMenu` callback, which resolves it against the
  **live library** and builds items from what it finds: presently just "Edit part
  definition…", and only when that type is a project-local GAL part (`type.gal &&
  type.projectLocal`, §7.1) and no simulation is running (FR-087). Passing
  identity rather than a snapshot is load-bearing, not stylistic: an edit
  (FR-066f) replaces the library entry, so a captured object would keep handing
  the editor the definition as it stood at render time — the dialog would reopen
  showing the pre-edit part and, saved, would write that stale definition back
  over the file, silently reverting the edit. (Found in use immediately after the
  feature shipped, 2026-08-15; `replacePart` had updated the array entry and the
  tile's label but could not reach into the listener's closure.) With no items
  it opens **nothing**; the handler always `preventDefault`s so the browser menu
  never appears, and it does **not** arm the tile (arming stays on `click`,
  FR-009). Tiles are raised (drop shadow); a tile is `draggable` (HTML5 DnD →
  drop on canvas, FR-008) and click-selectable (sets `PLACE(type)`, FR-009). The
  armed tile shows a pressed-in (inset) look (FR-009a) by subscribing to the store
  and matching `state.placeType` while `tool === "place"`. Disabled/overlaid until
  the library load resolves (FR-003).
  **Category sections (FR-006c/FR-006d/FR-006e, added 2026-12-11).** The upper
  region `#palette-parts` is no longer itself the 3-column grid; it is a plain
  block-flow container holding, in order, one `.palette-category` element per
  category and then a `.palette-actions` grid holding the NEW GAL / NEW MEM action
  tiles. A `.palette-category` is a `.palette-catbar` (a full-width
  `<button class="palette-catbar">` containing a `.palette-disclosure` span showing
  `▸`/`▾`, then a span with the category name, styled like `.palette-heading` but with a distinct background
  and a hairline rule so it reads as a divider) followed by a `.palette-grid` —
  the existing 3-column tile grid — that carries `hidden` while the section is
  closed. Because sections are ordinary block flow inside the region's scrolling
  box, opening one pushes everything below it down and closing pulls it back up
  with no layout code (FR-006d); the bars scroll with the tiles beneath the fixed
  `.palette-heading`, and the region's overflow scrolling is unchanged (FR-006a).
  The **whole bar is the click target** (FR-006d): one `click` listener on the
  bar button toggles the section and rewrites the triangle span's text (`▸` ↔
  `▾`); the triangle is a hint, not a separate control. Making the bar itself a
  `<button>` gives it keyboard focus and Enter/Space activation for free; its
  `aria-expanded` mirrors the state, and `cursor: pointer` spans its width.
  - *Ordering* is pure and unit-tested: a small DOM-free helper,
    `paletteSections(types) → [{ category, types }]`, groups by `type.category`
    (falling back to `"other"` only defensively — the server always fills it,
    §6.3), sorts the sections by `categoryOrder` (`localeCompare` on the name,
    `"other"` forced last), and sorts each section's types by the existing
    `partOrder` (FR-006, unchanged). It lives beside `partOrder`, moved out of
    `app.js` into a new `web/js/chrome/palettesort.js` so `node --test` can reach
    both without a DOM.
  - *Open state* is a module-level `Set` of open category names in `app.js`,
    **outside** `renderPalette`, so it outlives a `setParts` rebuild (project
    switch, Refresh Types) for the browser session, and is never written to the
    design, the project, or `localStorage` (FR-006d). It starts empty — every
    section closed at startup. Toggling touches only the DOM and this set: no
    store dispatch, so no undo entry and no simulation-lock check (FR-006d).
  - *Live edits.* `renderPalette`'s `addPart`/`replacePart`/`setParts` keep their
    names and contracts but address tiles **per section** instead of by index into
    one flat list (the old index math assumed one grid ending in the action
    tiles). `addPart(type, { reveal })` finds or creates the type's section — a
    new section is inserted before the first existing section that sorts after it,
    else before `.palette-actions` — inserts the tile in `partOrder` within it,
    and, when `reveal` is set, adds the category to the open set and un-hides the
    grid. The live-create path (FR-007a, New GAL / New MEM) passes `reveal: true`
    (FR-006e); `setParts` passes nothing, so a project switch reopens only the
    sections the user had open. `replacePart` updates the tile in place as before;
    if the category differs (possible only via a hand edit picked up by a
    rescan, never via the dialog — FR-104a) it removes the tile and re-adds it.
    A section left with no tiles by `setParts` is removed (FR-006c: no empty
    sections).
  - *Armed tile.* The armed-state subscription still iterates the shared `tiles`
    map; a tile in a hidden grid keeps its `armed` class, so it shows armed when
    its section is reopened, and placement is unaffected (FR-006d).
  The palette is split 50/50 (FR-006a) into an upper region (#palette-parts) for
  the 74-series tiles and a lower region (#palette-builtins) for built-in objects;
  each scrolls independently beneath a fixed `.palette-heading` bar (its half is a
  flex column: non-scrolling heading + scrolling grid). Lower-region tiles render an SVG icon (the object's
  glyph, e.g. the indicator bubble) with a descriptive `title`, and `dataset.type`
  set to the built-in type name; the armed-state subscription covers both regions.
- **Property-value text (`quantity.js`)** — Satisfies FR-020b's entry and display
  rules. Two pure, DOM-free functions, unit-tested under `node:test` like the
  other pure modules, and the single definition of what a property value may look
  like. `parseQuantity(text) → number | null` accepts a decimal or a fraction
  `a/b` of two decimals (whitespace around the slash allowed) and returns `null`
  for anything else — including a zero denominator, and including a **partial**
  match like `"1abc"`, which is why it validates with a full-string regex instead
  of calling `parseFloat` (the previous field's `parseFloat` read `"1abc"` as 1,
  silently keeping half of what was typed). `formatQuantity(n) → string` renders
  the shortest text that parses back to **exactly** `n`: an integer or a value
  that survives rounding to `DECIMAL_DIGITS` (4) unchanged as that decimal — so a
  2.5 ns delay reads `2.5` and not `5/2`, and someone who typed `0.5` does not
  watch it become `1/2` — else the smallest `p/q` with `q ≤ FRACTION_LIMIT` (64)
  satisfying `p / q === n`, else a rounded decimal. The fraction test is exact
  equality rather than a tolerance **on purpose**: the string's job is to name the
  value the field will parse back to, and only a quotient that round-trips bit for
  bit does that. `1/3` qualifies because the double nearest 1/3 is exactly what
  `1 / 3` evaluates to, which is what makes the visible round trip (type `1/3`,
  re-render, still `1/3`) hold.
- **Built-in objects (`builtins.js`)** — Satisfies FR-067–FR-071e. Exports a
  client-side array of synthetic `ComponentType`s (no server/YAML). Each carries
  `builtin: true`, an `icon` (inline-SVG palette glyph), a `title` (tooltip), plus
  the usual `name`/`width`/`height`/`pins`/`renderType`. Entries: **indicator**
  (`renderType:"indicator"`, 2×2, one bottom-center `in` pin, FR-068); **pull-up**
  (`"pullup"`, 2×2, one bottom-center pin, FR-069); **pull-down** (`"pulldown"`,
  2×2, one top-center pin, FR-070); **clock** (`"clock"`, 3×2, one right-center
  pin, FR-071); **power-on reset** (`"reset"`, 3×3, two right-edge `out` pins
  `R` and `/R`, FR-071b); **input switch** (`"switch"`, 2×2, one right-center
  `out` pin, FR-071c); **8-wide indicator** (`"indicator8"`, 3×9, eight left-edge
  `in` pins `D0`–`D7` in one pin group `D`, FR-071d); **multi-bit port**
  (`"portN"`, `3 × (N+1)`, N left-edge `bidir` pins `P0`–`P(N-1)` in one pin group
  `P`, FR-071e — width N chosen at placement, 2–16, default 8);
  **text note** (`"note"`, a `NOTE`-labeled tile, **no `pins`**, FR-071f);
  **transmission gate** (`"tgate"`, 2×2, left-center `bidir` pin `A`,
  right-center `bidir` pin `B`, top-center `in` pin `EN`, FR-071g — the
  renderType is `tgate`, not `switch`, which the input switch already owns);
  **relay** (`"relay"`, 4×4, top-edge `in` pin `COIL`, right-edge `bidir`
  pins `NO`/`COM`/`NCC` top-to-bottom, FR-071h); **hex display**
  (`"hexdisplay"`, 8×9, eight left-edge `in` pins `D0`–`D7` in one pin group
  `D`, FR-071j); **labeled decoder** (`"decoder"`, 8×11, five left-edge `in` pins
  `E`/`/E`/`A2`/`A1`/`A0` with the three address bits in one pin group `A`, and
  eight right-edge `out` pins `/Y0`–`/Y7`, FR-071k). The two switch elements'
  contact terminals are declared `bidir` — deliberately, since a switch
  terminal is genuinely directionless; a consequence is that a port whose net
  reaches a switch terminal derives direction **bidir** (FR-094c), the
  conservative result, for which the FR-094d override is the existing remedy.
  Like the text note, the switch elements have **no `BEHAVIORS` entry** and no
  `INTERACTIONS` entry: they neither source-drive a value nor accept sim-time
  clicks — the engine realizes them as dedicated `kind:"pass"` entities
  (§6.13, FR-083a), the same pattern as memory's `kind:"memory"` escape from
  the source-only `BEHAVIORS` signature. The
  8-wide indicator, the hex display, the magic UART and the multi-bit port declare
  `pinGroups` so an N-bit bus
  snap-connects to all N bits at once (FR-041/FR-042, `matchingGroups`). Unlike the
  fixed built-ins, `portN`'s pins/group/footprint are generated for its chosen
  width (the `port8` definition with its `type-port8` id is withdrawn; FR-071e); it
  contributes a **pin group** of N one-bit pins to the interface (FR-095) with a
  derived direction (FR-094c) aggregated across its bit nets. Its pins join nets as ordinary members
  through the snapped bus/wire (not via `connector` vertices), so same-label
  joining (FR-094a) and off-sheet links (FR-101) stay deferred for it. On
  placement these flow through the normal
  non-subunit
  `addInstance` path; `addInstance` assigns an `A-<n>` refdes (FR-011a) when
  `type.builtin`. Each entry may declare `properties` (FR-020b): the clock
  declares `period` (ns, default 100) and `speed` (Hz, default 1) per FR-071a;
  the reset declares `cycles` (clock cycles, default 3) per FR-071b;
  the other built-ins declare none. Each built-in type carries an `id` (FR-066e)
  of the form `"type-"+name` (e.g. `"type-indicator"`), the value its instances
  record as `type` and the key for the registry below. The module also exports a `BEHAVIORS`
  registry (FR-067a) mapping type **id** → behavior function with the
  `behave(ctx)` signature defined in §6.13; functions stay
  out of the type objects so `typeData` copies remain pure JSON (§7.1).
  The module also exports **`PIN_MARK_TOOL`** (FR-071i) — the no-connect mark's
  palette entry, deliberately **not** a member of `BUILTINS`, since it places no
  instance and has no pins, footprint, refdes series, or behavior (§6.22).
  `drawComponent` has a render branch per built-in renderType: the
  indicator bubble (gray `?` for U/Z or no run, white `1`/black `0` from the
  live sim view, §6.8), the
  pull-up two-headed arrow, the pull-down upside-down `T`, the clock and
  reset boxes, and the switch (the same value bubble as the indicator — white
  `1`/black `0` from the **effective** switch state, `sim.inputs[refdes]` when the
  run-time copy exists else `inst.switchState` (§6.10, FR-087a) — plus a small arrow
  off the bubble toward the output pin marking it a source, FR-071c). The two 8-wide built-ins
  add branches: `drawIndicator8` draws the LED bar-graph (eight horizontal
  stripes, each filled by its bit's value via `sim.valueOfPin(refdes,"D"+i)` with
  the same white/black/gray mapping as the 1-wide indicator, FR-071d), and
  `drawPortN` draws N narrow off-sheet pentagons, one centered on each bit
  pin's row (FR-071e). `drawHexDisplay` (FR-071j) draws the two-digit
  seven-segment package: a body rectangle and, inside it, two digits, each of
  seven segments built as tapered hexagons in the instance's local grid frame
  (so rotation and zoom come free through `fillLocalPoly`). Each digit reads its
  four bits with `sim.valueOfPin(refdes,"D"+i)` and lights the segments named by
  `HEX_SEGMENTS[nibble]` — the decode table exported by `builtins.js`, shared
  with the palette icon so the two cannot drift — filling lit segments black and
  unlit ones near-white; if any of the four bits is not `V0`/`V1`, or there is no
  run, all seven segments are filled the indicator's undriven gray instead (a
  gray `8`, FR-068/FR-085). Being pure decode of the present net values it keeps
  no state of its own, which is what makes Stop's dropping of the sim view
  (§6.10) blank it for free. Both port branches take the sim view: while a run lists the
  instance in `sim.debugPorts`, each pentagon's body is filled from its bit's
  `portDrive` entry by that same white/black/gray mapping (with the label drawn in the
  contrasting color), and otherwise stays plain white as before (FR-094g, §6.14).
  `drawDecoder` (FR-071k) draws the labeled decoder: the IC-style body, a
  separator line `DECODER_BAND_H` (2) grid units down, and in the band above it
  the readout — `decoderText(inst, decoderSelection(pin => sim.valueOfPin(refdes,
  pin)))` — drawn upright (FR-015) in a fixed-width font. Like the hex display
  it is a pure read of the present nets and keeps no state, so Stop's dropping of
  the sim view (§6.10) returns it to the four dashes for free; a `sim` of `null`
  (no run) is the same case, since the branch asks for no selection at all.
  Two switch-element branches (FR-071g/FR-071h):
  `drawTgate` draws the two overlapping opposite-pointing triangles between
  the `A` and `B` pins with the `EN` lead entering the top, and `drawRelay`
  draws a coil (its single lead entering from the top edge) with, on the
  right, the three contact terminals — `COM` as the common pole (marked with a
  dot) plus `NO` and `NCC`, and **no moving contact arm** (a static one could not
  track the simulated state) — and draws the `NO`/`COM`/`NCC` labels in a column
  between the coil and the contact so the three right-edge terminals are
  identifiable (FR-071h) — these labels are culled at low zoom like other pin
  names (FR-012a) and kept upright regardless of rotation (FR-015). The static
  symbol does not animate with the simulated coil state (indicators are the
  state display, FR-068). The shared pin loop draws the connection leads at
  each pin for both. Pin
  name labels are suppressed for built-ins (the glyph owns the body) — the relay
  is the exception, labeling its `NO`/`COM`/`NCC` contacts (above), and the magic
  UART and the labeled decoder are IC-style boxes that show the whole set
  (FR-122a/FR-071k; the decoder's `E` and `/E` are otherwise indistinguishable);
  the refdes is drawn above the symbol. The **text note** (`note`) is the lone exception that
  draws neither pins nor refdes (FR-071f): `drawNote` (§6.8) draws only `inst.text`
  (plus a dotted blue outline box when selected). While a note is being edited the
  renderer skips it entirely — a DOM `<textarea>` overlay covers it (§6.9). Because it has no `pins`, `addInstance` assigns it
  an internal-only `N-<n>` `refdes` — a separate series, special-cased ahead of the
  `A-<n>` path (FR-011a) — that is its identity (FR-011) but is never drawn and has
  no editable label, keeping it selectable, movable, and persistable on the usual
  refdes-keyed machinery. It is invisible to
  `buildNets` (no `pin` vertices), and it has **no `BEHAVIORS` entry** (FR-067a),
  so `sim.js` must skip a behaviorless note rather than flagging it an unknown
  built-in. It is a normal selection member, so move and rotate (FR-019, including
  the text turning with the box) flow through the existing commands unchanged.
- **Note text state (FR-071f)** — the note carries one per-instance field,
  `inst.text` (string, default `""`), set on the instance directly rather than
  through `overrides`, round-tripping through save/load for free like
  `switchState` (§7.2). It is edited through a DOM `<textarea>` **overlay** managed
  by the interaction FSM (§6.9): entered automatically on placement and re-entered
  by double-clicking the note; **Enter** commits and exits, **Shift+Enter** inserts
  a newline, and a click elsewhere (blur) or Escape also commits. Each commit that changes
  the text is one undoable `setNoteText` command (§6.10); the auto-sized
  `width`/`height` (whole grid units) are recomputed from the wrapped text on
  commit.
- **Switch interactive state (FR-071c)** — the input switch carries one
  per-instance field, `inst.switchState` (`"0"` | `"1"`, default `"0"`),
  set on the instance directly rather than through `overrides`. It round-trips
  through save/load for free (the whole instance is serialized, §7.2). It is the
  **specified setting**, changed only while editing, by the properties panel control
  (§6.12, FR-020c). A sim-time click does not write it: the FSM (§6.9) toggles the
  field on the instance's run-time copy in `state.sim.inputs` instead (§6.10,
  FR-087a). `drawComponent` and the switch behavior (§6.13) therefore read the
  **effective** state — the run-time copy when one exists, else the instance — while
  `cgen` (§6.17) and the vector runner (§6.16) read the instance, since a generated
  program and a vector row both start from the design as authored. (A legacy `"U"`
  from an older saved design reads as `0`.)
- **Labeled decoder (FR-071k)** — the logic lives in `builtins.js` as **data**,
  not as JS conditionals: `DECODER_TERMS[n]` is the AND term selecting output
  `n`, a list of GALasm literals (`{signal, low}`) over the built-in's own pin
  names — `E * //E * <A2> * <A1> * <A0>`, the 74138's equations with one
  active-high and one active-low enable. That single definition feeds both
  engines, which is what keeps FR-107 parity structural rather than a thing to
  remember: the slow engine's behavior evaluates it with galasm.js's own
  `evalTerm` (so FR-077 selective pessimism applies verbatim — a 0 on any
  literal settles its term over a U elsewhere) and inverts the result, since
  `/Yn = term` means the pin is LOW when the term is true; the generator (§6.17)
  lowers the identical literals to `rt_buf`/`rt_not`/`rt_and` in `gen_drive`.
  The pin names are used as GAL **signal** names only within this module's own
  term lists — the decoder never goes through `compileBehavior`, which is what
  lets it have pins named both `E` and `/E` (one GAL signal namespace could not
  hold both). The decoder is the first built-in whose behavior **reads** its
  inputs: `ctx.read(pinName)` (§6.13) answers from the previous step's net
  values, so its outputs follow its inputs by the standard one unit (FR-078).
  Two display helpers ride beside it and are shared with the canvas so the rule
  is stated once: `decoderSelection(read)` → `0..7` or `null` (null whenever the
  decoder is disabled or any input is not a defined 0/1) and
  `decoderText(inst, sel)` → the band string (the instance's label for `sel`
  clipped to `DECODER_LABEL_MAX` = 5, else `sel`'s own digit, else
  `DECODER_DISABLED_TEXT` = `"----"`).
- **Decoder display strings (FR-071k)** — the decoder carries one per-instance
  field, `inst.decodeLabels` (an array of eight strings, all `""` on placement),
  set on the instance directly rather than through `overrides` and round-tripping
  through save/load for free like `switchState` and the note's `text` (§7.2). It
  is edited in the properties panel (§6.11 `properties.js`, FR-020e) by eight
  text fields — one per input value, `maxLength` 5 — each `change` dispatching
  `setDecodeLabelCmd(refdes, value, text)` (§6.10), so every field edit is its own
  undoable command. The command **clips to five characters** and creates the array
  on demand, which makes it the one write path that has to be right: a design
  hand-edited outside the app still cannot overflow the band, because
  `decoderText` clips again at draw time.
- **Interactive-input registry (`INTERACTIONS`, FR-087b)** — a second registry
  exported beside `BEHAVIORS`, mapping built-in type name → an interaction
  handler `(inst) => void` that mutates the instance's interactive state in
  place. It is the input-side analogue of `BEHAVIORS` (output side): a type with
  an entry is *interactive* and accepts a sim-time click. The **switch** entry
  toggles `inst.switchState` 0↔1 (FR-087a). The handler is unchanged by the
  2026-08-05 rework — it still just mutates the object it is handed; what changed is
  *which* object: the FSM (§6.9) routes a simulating-mode click through
  `store.setLiveInput(inst, INTERACTIONS[type])`, which hands it a run-time copy
  rather than the saved instance (§6.10) and wakes the simulator (§6.13) — no
  per-type special case. Adding a new interactive input is therefore still: an
  `INTERACTIONS` handler + a render branch that reads the effective state, nothing in
  the scheduler or the FSM. The **debug-input port** (FR-094g, 2026-08-19) is the second
  entry and the proof of that claim: `port` and `portN` share one handler advancing
  `inst.portDrive[bit]` undriven → `"0"` → `"1"` → undriven-or-`"0"` by the `releasable`
  flag the FSM passes (allocating the array on first touch; 0 first so reaching 1 is a
  `0→1` clock edge, FR-094g), and the only mechanism change it needed was widening the handler
  signature to `(inst, hit)` so the `portN` bit index can reach it (FR-087b, §6.9).
- **Dialogs (`dialogs.js`)** — Satisfies FR-046–FR-049, FR-052–FR-054, plus the
  project-aware dialog machinery of FR-121 (§6.19). Modal DOM
  dialogs:
  - *Save* — on first save (no `savePath`) prompt with name prefilled to the
    design name (FR-047), **rooted at the current project root** (FR-121e/
    FR-121h; formerly the data dir) so the prompt effectively asks only for a
    name; the dialog uses `/api/v1/files` to navigate directories
    and choose a location (FR-051); subsequent saves skip the prompt (FR-048).
    The design adopts the chosen file's base name (FR-047a): fileops overrides
    `name` in the serialized payload (so the file matches) and
    `store.markSaved(path, name)` updates `design.name` and the displayed
    `designName` after the write succeeds.
  - *Design Properties (FR-076b)* — a small modal opened from Edit → Design
    Properties… presenting design-level properties; for now exactly one
    control: a **primary clock** `<select>` listing the design's clock
    generator instances by refdes (label shown when set, FR-011b), current
    value preselected, disabled with an explanatory note when the design has
    no clock generator. OK with a changed value dispatches `SetPrimaryClock`
    (§6.10, undoable); Cancel discards. The menu item is disabled while
    simulating (FR-087); the test-vector lock that also disabled it was removed
    2026-08-02 (FR-115h).
  - *Project-aware `openFileDialog` generalizations (§6.19, FR-121)*:
    (a) `allowDir: true` (open mode) — the OK button works with no file
    selected and resolves to the **currently listed directory**
    (`{path: currentPath, isDir: true}`), for Open Project's folder pick
    (FR-121b); (b) `includeManifests: true` — passes `manifests=1` to
    `listDir` so `*-manifest.json` files appear (they are excluded by default,
    FR-121a); (c) `exts: ["-"]` — the directories-only listing (§6.5) used by
    the New/Duplicate Project location prompt; (d) `saveExt: null` — no
    extension appended to the typed name (a project directory name, extending
    `applySaveExt`); (e) `ignoreLastDir: true` — this dialog starts at the
    caller's `startPath` even in open mode (the FR-121b main-design picker,
    §3.1 A11) while still updating the remembered directory; and
    (f) `validate(path) → string|null` (save mode) — run in `onOk` **before**
    the FR-049b overwrite guard; a non-null return renders on an inline error
    line and keeps the dialog open. fileops' design-save validator (§6.19)
    rejects a name matching the manifest pattern (FR-121a) and a resolved path
    outside the current project (FR-121e), also posting the rejection to the
    message tray (FR-074).
  - *Open* — server-assisted directory navigation via `/api/v1/files` (FR-052/
    FR-053). **Fallback (FR-054):** if navigation is judged impractical, render a
    recent-files list persisted in `localStorage`. Keep the recent-files code
    ready behind the same dialog. **Last-viewed directory (FR-052a):**
    `openFileDialog` writes each successfully listed directory to
    `localStorage` (key `sim.lastDir`; both modes write). An **open**-mode
    dialog starts at the stored directory when present, falling back to the
    caller's `startPath` if listing the stored path fails (dir deleted/moved);
    save mode ignores the stored value on open. One shared key serves all
    pickers (designs, ROM contents, `.tv` files). `localStorage` failures are
    swallowed (the backup.js precedent) — the feature degrades to the old
    startPath behavior.
  - *Bus group disambiguation (FR-041b)* — opened by snap-connect when **≥2** pin
    groups match the bus width. Lists the candidate groups by name (e.g., `A`,
    `B`, `Y` for a 16-bit ALU bus); the user picks one or cancels. Resolves a
    promise the interaction FSM awaits before dispatching `snapBusGroup`. Does
    **not** filter by pin direction (electrical-rule checking is out of scope this
    phase — see §4.1, OQ-008/D2).
- **Properties panel (`properties.js`)** — Satisfies FR-011b, FR-020a, FR-020b, FR-105, FR-114i. A docked
  right-edge panel showing the selected instance's type **display name**
  (`typeData.partnumber || typeData.name`, not the id `inst.type`), size, and pin
  count read-only, an **editable, free-form designator field** (FR-011b — its value
  dispatches an undoable `setLabelCmd(refdes, label)`, §6.10, with no uniqueness or
  format validation; a blank value clears the label back to the `refdes` default;
  the note built-in shows no designator and so no field), plus one value field per `delays` entry
  for per-instance propagation-delay overrides and — when the type declares
  `properties` (FR-020b) — a "Properties" section with one value field per
  declared property, labeled with its unit (e.g. `period (ns)`), prefilled with
  the effective value (override or default). Both sections share the same
  mechanics: editing dispatches `setOverride` (model + command, §6.9/§6.10),
  generalized to take an override group (`delays` | `props`); entering the type
  default or pressing the reset button clears the override.
  The field is an `<input type="text">` parsed by **`quantity.js`** (below), not
  an `<input type="number">` — changed 2026-09-22 with FR-020b's fraction entry.
  A number input cannot express `1/3` at all, and its spinner, whose implicit
  `step` is 1, walks a sub-1 clock speed straight through **0** into negatives,
  where the pacing rate is zero or less and the run silently stops advancing
  (FR-071a). `overrideRow(group, key, label, def, unit, min)` therefore reads its
  field with `parseQuantity` and rejects — by re-rendering, so the previous text
  returns and nothing is stored — both unparseable text and a value below the
  optional inclusive `min`. Delays pass `min` 0 (a delay may be zero but not
  negative); a declared property passes its own `p.min` (absent ⇒ unbounded).
  The bound is a **panel** rule, not an engine one: the simulator still clamps
  what it is given (`Math.max(2, Math.floor(period))`, §6.13), so a value that
  predates the bound or arrives from a hand-edited file is handled as before —
  the field stops a new one being entered, it does not repair old ones. Overrides live in
  `inst.overrides.delays` / `inst.overrides.props` (§7.2) and persist via the
  full-instance save (FR-058). The panel re-renders on every store notification,
  which is why selection now flows through `store.setSelection` (notifying).
  - *Memory section (FR-114i)*: for an instance whose `typeData.mem` exists, a
    **Memory** section after the doc block: read-only info rows for kind and
    geometry (`RAM`, `256 × 8`), then the file bindings — for a ROM a **content
    file** row, for a RAM a **save file** row plus a **load at start-up**
    checkbox. Each binding renders as a label + buttons row (`Choose…`, and for
    the RAM a `Clear`) followed by the path on **its own full-width line** (a
    dimmed placeholder when unset, the full path in its `title`). The path may
    not sit inside the flex row: a filesystem path offers no break opportunity,
    so as a flex item it either forces the panel wider than its column or, told
    to wrap anywhere, collapses to its min-content width of one character per
    line — which is what the first cut did. On its own line it wraps into the
    panel's full width. The buttons call
    `openFileDialog` (§6.11 `dialogs.js`) exactly as `memDeviceDialog` does —
    open-mode `exts:["bin","hex"]` for a ROM, save-mode with
    `saveExt:"bin"`/`saveExts:["bin","hex"]` for a RAM — seeded at
    `store.state.project?.dir` (FR-121h). The result dispatches
    `setMemFileCmd(refdes, patch)` (§6.10), a keys-in-`patch` command on the
    `setPortPropsCmd` pattern but writing `inst.typeData.mem` rather than the
    instance's own fields: it captures the prior values of just those keys once,
    so undo restores them. Clearing a RAM's save file sends
    `{ramFile: null, ramLoad: false}` in **one** command, so one undo restores
    both. The section is disabled under `store.isReadonly()` with the rest of the
    panel's edits (FR-087), and it is the only place a placed instance's derived
    save file (FR-114h) is visible after the creation-time tray line.
  - *Probe sheet (FR-087c)*: `render()` checks `store.state.probe` **before** any
    selection branch and, when set, renders the probe reading instead — a title
    naming the target, then its value(s) read through `store.state.sim`: a single
    value row for a pin/junction/wire, a per-bit table plus a hex line for a bus,
    and a **pin/value table** for a component body; a conductor target also
    carries a live conflict note driven by `sim.conflictedConductors()`
    (FR-082 — a U on a conflicted net means something different from an ordinary
    U). The sheet is wholly read-only:
    it reuses `infoRow`, offering no editable field, so the FR-087 lock
    has nothing to disable. **Live refresh without polling:** rebuilding the DOM
    per simulation step would be wasteful and would fight text selection, so the
    sheet builds its value cells once, keeps them in a small array, and registers
    an `onAfterRender` callback with the canvas renderer (§6.8) that rewrites just
    those cells' `textContent`. That ties the probe's refresh rate to the canvas's
    own — the simulator already calls `renderer.requestRender()` after each step
    and settle (§6.13) — so a settled or idle design triggers no probe work and
    FR-085's "consumes no CPU" survives. The callback is unregistered whenever the
    panel re-renders into a non-probe state. Values format through one shared
    helper (`0`/`1`/`U`/`Z`); an unreadable target (no `sim` view yet) shows `—`.
  - *Wire/bus synthetic sheet (FR-020d)*: when the single selection is a wire or a
    bus (`only.kind === "wire" | "bus"`) the panel renders a sheet describing the
    conductor's two endpoints — its `path`'s first and last `node` entries. For a
    **bus** the sheet additionally leads with one **editable** field, a free-form
    **name** (FR-040a) committed via `setBusNameCmd` (blank clears it back to the
    default), disabled while `store.isReadonly()` (FR-087 — its only cause since
    FR-115h's 2026-08-02 rework); wires have no
    name field, so their sheet is fully read-only. `setBusNameCmd` propagates at
    set time (FR-040a): it walks the edited bus's **same-width group** — bus
    objects reachable through full-width, zero-offset bus↔bus joins (FR-039/FR-039b),
    stopping at any width change or nonzero offset — and writes (or, on blank,
    clears) the name on every bus in the group, capturing each one's prior name so
    revert restores them all as the single undoable action. Because every bus in the
    group then stores the name, `busLabel` stays a per-object lookup with no
    traversal. A shared `busLabel(bus)` gives a
    bus's display name with precedence (FR-040a): `bus.name ??` its first
    `groupConnections` group `?? bus.id`. A shared `describeEndpoint(design,
    vertexId, self)` resolves each endpoint vertex to text, recomputed on every
    render so a renamed designator (FR-011b) or bus name is reflected: a
    `pin`/`connector` vertex → "`<label> <pin>`" (label via the instance's
    `label ?? refdes`); a `junction` carrying a `bit` (a bus-breakout tap,
    FR-043a) → "`<bus>[<bit>]`" via `busLabel` of the owning bus; a `free` vertex
    named by some bus's `groupConnections` (group-snapped, FR-042) →
    "`<label> <group>`"; a plain
    `junction` (no `bit`, FR-034) → "`junction (x, y)`" (a junction ties ≥2
    conductors, so it is connected) — **except**, when the selected conductor is a
    bus and the junction ties it to **another bus** (a bus↔bus join, FR-039b), →
    "`<bus>[<lo>:<hi>]`", found by locating the other bus(es) whose `path` also
    passes through this junction node and computing the range of the *other* bus's
    bits that this bus joins: identify wide/narrow by width as in `netlist.js`
    (`offset = wide.width === narrow.width ? 0 : v.offset ?? 0`; narrow bit i ↔
    wide bit offset+i), so the other bus contributes bits `offset..offset+width-1`
    when it is the wider partner and its full `0..width-1` when it is the narrower
    (or equal-width) partner; the other bus is named by `busLabel`; otherwise (a
    dangling `free` end, FR-029) → "`unconnected (x, y)`" from the vertex position.
    This requires `describeEndpoint` to also receive the selected conductor so it
    can exclude it when finding the "other" bus. The endpoint rows are read-only;
    only the bus name field (above) is editable, so it alone honors the sim lock.
  - *Documentation section (FR-105)*: a read-only block rendered from the
    instance's type data (FR-104), placed after the read-only `Type/Size/Pins`
    rows and before the editable delay/property sections. The one-line
    `description` and the `datasheet` link (an `<a target="_blank"
    rel="noopener">` to `url`, labeled with vendor/title, rev shown muted) sit at
    the top. The per-pin roles (`name` then `desc`) go inside a collapsed
    `<details>` ("Pin roles") so they never crowd the override controls. Each
    piece appears only when its field is present, and a type with no
    documentation renders nothing extra. The section is purely informational, so
    it is never disabled while a simulation runs (FR-087 governs only the
    editable override fields).
- **Status bar (`statusbar.js`)** — Satisfies FR-072, FR-073, FR-074, FR-089
  (tray). A flex row
  docked at the bottom of the window (below the canvas, full width) holding
  trays styled with the palette tiles' raised drop-shadow look: a state tray at
  the lower-left corner showing the program's operating state (text: `editing`,
  `simulating` during a run, or `paused` while a sequential run is paused —
  FR-073/FR-076/FR-076a), a message tray filling the remaining
  width showing the most recent posted message (empty when none; long messages
  truncate with an ellipsis), and a connection tray at the right end showing
  the server connection state — `connected` or `disconnected` (FR-089), driven
  by the connection monitor (§6.12a). The module exports `setAppState(text)`,
  `postMessage(text)` / `clearMessage()`, and `setConnState(connected)` for
  other modules to call; status text
  is transient UI, not design state, so it does not flow through the store or
  the undo stack.
- **Context menu (`contextmenu.js`)** — Satisfies FR-033, FR-033b, FR-033d, FR-038, FR-037b,
  FR-033a, FR-018a, FR-006b. Right-click hit-tests the cursor (bend → wire → bus → component
  priority) and surfaces the matching actions: "Delete bend point" (on a bend);
  "Delete segment" (the segment under the cursor, FR-033d) and "Delete wire" (on a wire);
  "Delete segment", "Set width…", "Edit bit names…", and "Delete bus" (on
  a bus); "Delete component" (on a component; a sub-design instance additionally
  offers "Open sub-design", FR-100/§6.14, a port carrying an off-sheet
  target offers "Follow off-sheet connector", FR-101/FR-101b, and an instance of a
  project-local GAL part offers "Edit part definition…", FR-033b/FR-066f/§6.14 —
  the same item the palette tile carries, reached from the chip on the sheet; and a
  component that owns notes — **any** GAL instance, project-local or shared, plus any
  sub-design instance — offers "View notes", which shows them read-only in the Notes
  tab, FR-033b/FR-125b/§6.23. The two GAL tests are deliberately different widths:
  `editableGalType` requires `projectLocal`, `viewableNotesSubject` does not, because
  reading a definition is harmless where rewriting one in place is not).
  Dismissed by choosing an item,
  Escape, or an outside click. `interaction.js` builds the item list and dispatches
  the commands; `contextmenu.js` only renders and positions the menu. Width and
  bit-name entry use small modal prompts in `dialogs.js`.
  The **palette** reuses the same renderer for its tile menu (FR-006b, above):
  `openContextMenu(x, y, items)` is not canvas-specific — it takes a point and a
  list of `{label, onClick}` — so the tile handler in `app.js` supplies its own one-item
  list and nothing about hit-testing or canvas commands is involved. Keeping one
  menu renderer is the whole point: dismissal, positioning, and appearance stay
  identical wherever a right-click lands.
- **Dependencies:** store, api, geometry.

### 6.12 JS: API client & bootstrap (`web/js/api.js`, `web/js/app.js`)
- **Purpose:** typed-ish wrappers over `fetch`; app startup.
- **Satisfies:** FR-003, FR-004, IR-001, NFR-002.
- **`api.js`:** `getComponents(projectDir?)` — passes `?project=<dir>` so the
  response is `shared ∪ project` types plus scan `warnings` (FR-121i; omitted
  when no project is current), `getDefaults()`, `listDir(path, exts,
  {includeManifests})`,
  `loadDesign(path)`, `saveDesign(path, design)`, `createComponent(yaml,
  projectDir)` — sends the current project dir so the server writes under
  `<project>/components/` (FR-007a/FR-121i), `readRomFile(path)` (FR-114e),
  `saveTextFile(path, content)`
  (FR-116/FR-119), `projectInfo(dir)`, `projectCreate(path)`,
  `projectDuplicate(src, dst)` (FR-121, §6.19), `ping()`. All target
  same-origin
  `/api/v1/*` (localhost only — no external requests, NFR-002). Each rejects with
  the server error envelope on non-2xx.
- **`app.js`:** create the store with an empty design named
  `unnamed schematic <localDateTime>` in SELECT mode (FR-004, FR-045) — with
  `project: null` this is the **inert placeholder** of FR-121c (§3.1 A8): the
  store's no-project lock (§6.10) and the toolbar's no-project state (§6.11)
  keep it uneditable until New Project / Open Project / Open establishes a
  current project (§6.19); fetch
  components + defaults (await both, FR-003) — at startup `project: null`, so
  `getComponents()` returns the **shared** library only, and the merged
  project-local library is (re)fetched when a project becomes current (FR-121i,
  §6.19); offer backup recovery (§6.12a,
  FR-093) before presenting the empty design — an accepted recovery that has a
  `savePath` also establishes its containing folder as the current project via
  `setCurrentProject` (§6.19), else the recovered design sits inert behind the
  FR-049a dirty guard until a project is opened; build palette, toolbar, canvas,
  interaction, and the project ops (`makeProjectOps`, §6.19, wired to the File
  menu); subscribe the `#project-name` label (FR-121b); start the connection
  monitor and backup writer (§6.12a); remove
  the loading overlay.
- **Error handling:** if `getComponents()` fails, show a blocking error banner
  ("server unreachable — is retrosim running?") and keep the canvas disabled.

### 6.12a JS: connection monitor & local backup (`web/js/connection.js`, `web/js/backup.js`)
- **Purpose:** survive server death and browser-side loss: detect/reconnect to
  a restarted server instance, and keep a localStorage snapshot of unsaved
  work.
- **Satisfies:** FR-089–FR-093.
- **Why this is enough:** the server is stateless and the design's single
  source of truth is the browser store; every save transmits the complete
  design (§6.4). So "reconnection" needs no session state or transfer
  protocol — only detection, messaging, and a save. The new instance must bind
  the same address:port (the SPA can only reach the origin that served it,
  NFR-002).
- **`connection.js` (FR-089–FR-091):** `startConnectionMonitor({store, save})`
  polls `api.ping()` every `HEARTBEAT_MS` (~3000). On a connected→disconnected
  transition: `setConnState(false)` and post via the message tray: work is
  retained in this tab, do **not** reload, restart the server at the same
  address/port. On disconnected→connected: `setConnState(true)`, post a
  reconnection message, and if `store.state.dirty` invoke the injected `save`
  action — the same fileops path used by the toolbar Save: writes to
  `savePath` when known, else opens the Save dialog (FR-091). Polling is
  skipped while a heartbeat is still in flight; the monitor never throws.
- **`backup.js` (FR-092/FR-093):** `startBackup(store, {storage, debounceMs,
  post})` subscribes to
  the store and, debounced ~1 s, writes
  `{design: serializeDesign(design), savePath, designName, time}` to
  `storage` (default `window.localStorage`, injectable for tests) under one
  fixed key while `dirty`; removes the key when a save lands (`dirty` false).
  `offerRecovery(store, {storage, confirmFn, post})` runs at startup (before
  FR-045's empty design is
  shown): if the key exists, a confirm dialog offers the snapshot (named, with
  its timestamp); accept → `deserializeDesign` into the store with the saved
  name/path and `dirty = true` (`replaceDesign`'s `dirty` option, §6.10);
  decline — or a corrupt snapshot — removes the key. Designs are small
  JSON, far under localStorage quotas; one fixed key means a second concurrent
  tab last-writer-wins, acceptable for a single-user localhost tool.
- **Error handling:** heartbeat failures are the *signal*, never errors;
  localStorage write failures (quota, privacy mode) post one message and
  disable the backup writer rather than interrupting editing.
- **Dependencies:** `api.js`, store, `chrome/statusbar.js`,
  `chrome/fileops.js` (injected), `model/persist.js`.

### 6.13 JS: slow simulator (`web/js/engine/sim.js`, `web/js/engine/galasm.js`)
- **Purpose:** the interpretive debug engine (requirements §3.19; sim-vision.md):
  execute the design live on the canvas under a unit-delay, four-state model.
- **Satisfies:** FR-075–FR-087, FR-083a, FR-067a, FR-062d (client side), FR-071a, FR-071b, FR-071g/FR-071h (simulation side).

**Four-state values (FR-077).** Every net carries `0`, `1`, `U`, or `Z`, encoded
as small ints in two `Uint8Array`s (`curr`, `next`) indexed by net id. Reading Z
yields U. Combination is **selectively pessimistic**, as real logic permits:
`0 AND x = 0` and `1 OR x = 1` regardless of U operands; every other combination
with a U operand yields U (§8). (Reworked 2026-06-12; supersedes strict
pessimism — any U operand → U — under which registered feedback could never be
initialized: `0 AND U = U` made even a held synchronous clear ineffective, so
no sequential part could ever leave U.)

**`galasm.js` — behavior compiler/evaluator (FR-079):**
- `compileBehavior(typeData) → CompiledBehavior | null` parses the equations-only
  dialect (galasmManual.txt §5). Tokens: `;` comments; names (letters+digits,
  ≤8); `/`/`!` negation; `*`/`&`; `+`/`#`; `=`; LHS suffixes `.T`/`.R`/`.E`;
  `AR`/`SP`; `VCC`/`GND`. Polarity follows the project's **physical-level
  convention** (§7.6; established on the 74138 and stated in every behavior
  header): a signal name is the YAML pin name with any leading `/` stripped,
  every signal is implicitly *declared active-high*, and the YAML `/` prefix
  contributes nothing — so the manual's §3.3 declaration/use XOR degenerates to
  the use-negation alone: literal `/X` is true iff pin X reads LOW, and LHS
  `/Y = term` drives pin Y LOW when the term is true.
- Validates **language rules only** (no 22V10 physical capacity, manual §5):
  unknown signal; LHS not an output-capable pin (`out`/`bidir`/`tristate`); two
  output equations for one signal; `.E` not single-term / before its output /
  on a plain output / with a negated LHS; `AR`/`SP` multi-term, on a
  RHS, or defined twice; `VCC`/`GND` not the entire RHS. A type with no
  `behavior:` block compiles to `null` (FR-080).
- **Buried internal nodes (FR-079c).** `compileBehavior` reads `typeData.internal`
  (a list of node names) and seeds the signal table with each one **alongside**
  the pin-derived signals, giving it a synthetic direction (`"internal"`, treated
  as output-capable so it may head a `.R` equation) and a `pin` of `null` (it owns
  no pin). The same lexical/reserved/collision checks that guard pin signals guard
  these: a name is rejected if it is illegal, reserved, or already a pin signal
  (one shared namespace). After parsing, `compileBehavior` verifies every declared
  internal node is defined by exactly one `.R` equation — a missing definition, or
  a definition that is plain/`.T`/`.E`, is a compile error (FR-079c). An internal
  node otherwise flows through compilation as an ordinary `.R` output record
  (`kind:"R"`, `pin:null`) and through evaluation (`updateRegisters`/`evalOutput`)
  **unchanged** — only its *drive target* differs, which is a `sim.js`/`cgen.js`
  concern (below), not a compiler one. The compiled form gains no new shape.
- Compiled form: `{ outputs: [{signal, pin, kind: plain|T|R|L, lhsLow,
  terms: [[{signal, low}]], enable: term|null}], ar, sp }`, cached **per type
  name** — instances share it. A **transparent-latch** output (`kind:"L"`,
  FR-079d) additionally carries a `gate` (its single-term `.G` product term) and
  an optional `arst` (single-term `.ARST`), the level-sensitive analogue of a
  `.R` output's `clk`/`arst`.
- Compiled literals carry `low` = the use-negation (`{signal, low}`, true iff
  the net reads `low ? 0 : 1`); outputs carry `lhsLow` = the LHS use-negation.
- Evaluation (selective pessimism, FR-077): a literal is true iff its net reads
  `(low ? 0 : 1)`, U if the net is U/Z; a product is **0 if any literal is
  false**, else U if any literal is U, else 1; the sum is **1 if any term is
  true**, else U if any term is U, else 0. A plain/`.T` output drives `sum XOR lhsLow`; a
  `.R` output drives `register XOR lhsLow` (the sum is the D input, latched by
  `sim.js`); a `.L` transparent-latch output (FR-079d) likewise drives `latch XOR
  lhsLow`, its stored value maintained level-sensitively by `sim.js` (below); a
  `.T`/`.R`/`.L` output with `enable` false contributes Z, with enable U
  contributes U (pessimistic). `AR` true forces all the instance's registers to
  the reset state each step (async); `AR` U forces them U; `SP` true at a clock
  edge sets them (manual §3.6).
- **A second, non-evaluating reader of `enable` (FR-124a, §6.21).** The design rule
  check's R2 reads a compiled output's `enable` term **statically** — it never
  evaluates it — to decide whether two tri-state drivers on one net must fight. It
  is the only consumer of the compiled form that does not run the evaluator, and it
  depends on exactly one property of the shape documented above: `enable` is a
  **single product term**, an array of `{signal, low}` literals (the parser enforces
  "exactly one product term" for `.E`). R2 fires only when that array has length 1,
  and compares the literal's *resolved net* — `signal → refdes.pinName → net`, since
  the literal names a pin on the instance's own type — together with `low`. Nothing
  here changes for the DRC; it is recorded so that a future change to the `enable`
  representation knows it has a reader outside `sim.js`.
- **Dialect modes (FR-066a/FR-079a/FR-079b).** `compileBehavior` takes the
  dialect from `typeData.gal`: absent → **extended** (default); a device name →
  **strict** for that device. The two modes share **one** evaluator — strictness
  is a validation gate layered over compile, never a second code path (FR-079b),
  so a block that passes strict validation evaluates bit-identically to the same
  block in extended mode.
  - *Extended* adds two things over flat SOP (FR-079a): (a) an **XOR** operator
    (the multi-char token `:+:`, PALASM's spelling) that joins sum-of-products
    operands — evaluation XORs the operand values with the
    same selective pessimism as the rest (a 0/1 result only when no operand is
    U/Z, else U); the compiled output record carries XOR-joined term groups
    rather than a single sum. (b) **Per-output clock/async control** via the
    GAL20RA10 suffixes `.CLK`/`.ARST`/`.APRST` (one product term each): a `.R`
    output may name its own clock signal in `.CLK`, and its own async reset/preset
    in `.ARST`/`.APRST`, instead of sharing the part's global `clock:`+`AR`/`SP`.
    (c) The level-sensitive **`.L`/`.G`** suffix pair for **transparent latches**
    (FR-079d): `Qn.L = <data>` names the latched sum-of-products and the required
    single-term `Qn.G = <gate>` names the transparency gate (transparent while the
    term is true). `.G` is legal only on a `.L` output; a `.L` output takes no
    `.CLK`, may add a single-term `.E` (3-state) and a single-term `.ARST`
    (async clear to 0), and takes no `.APRST`. The parser's suffix set therefore
    extends to `.T`/`.R`/`.E`/`.CLK`/`.ARST`/`.APRST`/`.L`/`.G`.
  - *Strict* (`gal:` present) runs a device table — pin/OLMC counts, which
    suffixes and which of `AR`/`SP`/`.CLK`/`.ARST`/`.APRST` the device allows, and
    the per-OLMC product-term profile — and pushes a preflight error (§6.13
    `errors`) for any construct or capacity the device lacks (e.g. XOR on any
    device, `.CLK` on a non-20RA10, `AR`/`SP` on a 16V8/20V8, the transparent-latch
    `.L`/`.G` on any device — FR-079d, extended-only). The product-term
    profile is checked **conservatively** (terms as written, no minimization —
    FR-079b); the cheap structural limits are exact. This same `validateStrict`
    pass is one input to `galDefinitionErrors` (§6.14, FR-066j), which the
    New/Edit GAL part dialog runs live and which Run, Generate C… and the
    test-vector runner consult before starting — so the dialog reports exactly what
    Run would refuse, without refusing to save it (2026-09-13; the dialog formerly
    used this gate to block Create/Save).
- **Per-register clocks (sim.js).** Extended per-output `.CLK` means a single
  evaluation entity may hold registers on **different** clock nets, so the
  engine's one-`clockNet`-per-entity assumption generalizes to a clock net **per
  `.R` register** (the global `clock:` pin is the default when an output gives no
  `.CLK`). Each step latches each register on the 0→1 of *its own* clock net and
  applies that register's own `.ARST`/`.APRST` (async) — the existing rising-edge
  and `AR`/`SP` machinery, indexed per register instead of per entity.
- **Registered feedback taps the register (FR-079e, `sim.js`/`cgen.js`).** A literal
  naming one of the instance's own `.R` outputs reads the value that macrocell
  *presents*, not its pin net — so a register carrying an `.E` enable keeps its
  contents while its outputs are tri-stated instead of reloading from whatever else
  drives the bus. The mechanism is one **per-entity feedback snapshot** taken at the
  top of each step, before any register latches: for every `.R` output,
  `fb[signal] = xorLow(registers.get(signal), out.lhsLow)` — exactly the value
  `evalOutput` would drive, minus the enable. The entity's `readNet` answers from
  `fb` when the signal is in it and from `curr` otherwise, so the latch phase (D
  inputs, `.CLK`/`.ARST`/`.APRST`, `AR`/`SP`) and the drive phase (`.E` terms,
  plain/`.T`/`.L` sums) both see it. Snapshotting at the *start* of the step is what
  preserves FR-078 and makes the change surgical: for an enabled, unconflicted
  output `curr[net]` is precisely that register's value at the end of the previous
  step, which is what the snapshot holds — so every such read is bit-identical to
  before, and only the tri-stated/foreign-driven case changes. It is also why a
  shift chain over *pinned* registers (74164 `Q1.R = Q0`) still advances exactly one
  stage per clock: every D input in the phase reads the same pre-edge snapshot,
  never a `registers` map being mutated as the loop runs. Buried nodes (FR-079c) are
  in the snapshot as well and read identically to their virtual net (which has a
  single driver), so nothing about them changes; the virtual net remains their drive
  target. `cgen.js` mirrors this exactly — a per-unit `regprev_<tag>[]` array,
  filled at the top of `gen_latch` from `reg_<tag>[]` with the LHS negation applied,
  and read by `litExpr` in place of `curr[n]` for those signals; `rt_step` runs
  `gen_latch` before `gen_drive`, so both phases read the one snapshot as in the
  slow engine (FR-107).
- **Transparent-latch state (sim.js, FR-079d).** A `.L` output owns a stored
  four-state value held in the same per-instance state map as `.R` registers
  (power-up **U**, FR-079). Unlike a register, it is not edge-clocked: alongside
  the register-latch phase of the step (below), for each `.L` output the engine
  evaluates its `.G` gate term over `curr`; while the gate is **1** (transparent)
  it captures the `.L` sum-of-products (the D input, over `curr`) into the store,
  while the gate is **0** it holds, and a **U** gate stores U (selective
  pessimism, FR-077); a true `.ARST` term forces the store to 0 first (async
  clear). The drive phase then presents the stored value exactly like a register
  (`evalOutput` handles `kind:"L"` identically to `"R"`, gated by any `.E`). Because
  the store is read from `curr` and written for the next step, a transparent latch
  follows its data with the same **one-unit delay** as every other element
  (FR-078) — no special ordering. Latch state persists across settling episodes
  (it is seeded only at build), so hold works under the live combinational
  scheduler with no scheduler change; the stateful classification matters only to
  the vector runner (§6.16, FR-115e).
- **Complementary outputs — convention, no language change.** A part that exposes
  both a true output and its complement on separate pins (74HC151 `Y`//`Y`,
  74HC175 `Qn`//`Qn`, 74HC165 `/Q7`) must **not** name the inverted pin `/Q0`:
  the signal-name rule (§7.6) strips the `/`, so `Q0` and `/Q0` would collide on
  one net. Name the inverted pin without a leading `/` (e.g. `Q0B`/`nQ0`) and
  drive it with a derived inverse equation reading the true net (`Q0B = /Q0`).
  The complement then lags its true output by one unit — invisible at human
  pacing — and no language extension is needed.
- **Single-node nets for unconnected pins (FR-081a, `sim.js`/`cgen.js`).** `buildNets`
  (§6.6) is a *netlist* builder: it emits a net only where a conductor exists, so a
  pin nothing is wired to appears in no net and `netOfPin` has no entry for it.
  Both simulation engines therefore top up the net array immediately after building
  `netOfPin`/`netOfLane`: for every `design.components[*].typeData.pins` entry with
  no `netOfPin` key, append `{ pins:[key], members:[], lanes:[] }` and record its
  index. Everything downstream — `add`/`rt_contrib`, `readNet`, `resolveNet`,
  `curr`/`next`, `changed` — is sized and keyed off `nets.length` and `netOfPin`, so
  the new cells ride along unchanged; an unconnected output's driver lands on its
  own net and an unconnected input's net simply has no contribution and resolves to
  Z, which is what the old no-net path returned anyway. The top-up is deliberately
  **in the engines, not in `buildNets`**: the netlist is also what `persist.js`
  saves (§7.2) and what `ndl.js` exports (§6.18), and a real netlist has no net for
  an unconnected pin. Empty `members`/`lanes` keep these nets out of
  `conflictedConductors` and unreachable by `valueOfLane`, exactly like the buried
  virtual nets below. Two behaviors follow, both intended: the **probe** (FR-087c)
  reads an unconnected output's driven value instead of Z — the bug that motivated
  this, where deleting the indicators wired to a 74163's `QA..QD` made the part
  probe as all-Z — and a behavior equation using an unconnected output as
  **feedback** reads that output's real previous value rather than Z→U. `cgen.js`
  makes the identical insertion after its own `netOfPin` build (§6.17), so
  `gen_net_count` and every `netOf(key)` agree with the slow engine and FR-107
  parity is unaffected. Switch elements (FR-083a) see one visible change: an
  unwired throw terminal now has a net index, so a closed contact merges a
  driver-less single-node net into its group — harmless, since it contributes
  nothing and carries no conductor to display.
- **Buried registered nodes as virtual nets (FR-079c, `sim.js`).** The engine
  realizes a buried node (`compileBehavior` emitted an `.R` output with `pin:null`,
  above) as a **virtual net**: a net cell that carries a four-state value and
  double-buffers exactly like a real net, but is bound to no conductor. In
  `makeGalasmEntity`, after compiling, for each declared `typeData.internal` name
  the build **appends a placeholder net** `{ pins:[], members:[], lanes:[] }` to the `nets`
  array (so `curr`/`next`, `contribs`, the resolve loop, and `changed` detection —
  all sized/indexed off `nets.length` — cover it for free), records its index under
  a synthetic key `"<entityRefdes>.#<node>"` in `netOfPin`, and maps the node
  signal to that key in `pinOwner`. Nothing else changes: `readNet(node)` resolves
  the node → synthetic key → virtual-net index → `curr[i]`, the drive loop already
  does `add(pinOwner.get(out.signal), evalOutput(out,…))` so a buried `.R` output
  contributes its (single) driver onto its virtual net, `resolveNet` reduces that
  lone driver to its value (a buried node has no enable, so never Z; a power-up or
  uncertain node contributes **U**, which flows down the chain — FR-079c/FR-077),
  and `updateRegisters` latches it on the global clock like any `.R` output. Because
  the virtual net double-buffers, a buried node's value is **one unit delayed** and
  constant within a step — identical to a real pin net — so a self-feedback term
  (`Q.R = … + hold * Q`) reads the held value and a shift term (`Qi.R = … Qi-1`)
  reads the previous stage's *pre-edge* value; the chain advances exactly one stage
  per clock with **no special evaluation ordering** (FR-078). The placeholder nets
  never enter `conflictedConductors` (empty `members`) and are unreachable by
  `valueOfPin` (their key carries `#`, matching no `refdes.pin`) and by
  `valueOfLane` (empty `lanes`, so no lane resolves to them — which is also why
  the **probe cannot reach buried state**, FR-087c/FR-079c), so buried state
  stays invisible, as required.
- **The 74HC165 model (the driving case, FR-079c).** Nexperia 74HC165 (Rev. 8,
  9 May 2025) Table 3, verified against the PDF: `PL`/ (pin 1) is an **asynchronous**
  active-low parallel load; `CE`/ (pin 15) is an active-low clock enable (a HIGH on
  `CE`/ inhibits `CP`; the internal clock is effectively `CP OR CE`/); the shift
  runs on `CP`'s LOW→HIGH edge while `CE`/ is LOW; only stage 7 is exposed, as `Q7`
  (pin 9) and `/Q7` (pin 7). It is modeled with `clock: CP`, seven buried stages
  `internal: [SR0..SR6]` for the hidden bits, `Q7` as the eighth (exposed) `.R`
  register, and its complement pin named `Q7N` driven `Q7N = /Q7` (the §6.13
  complementary convention — the pin is *not* named `/Q7`). Clock-inhibit and load
  are **folded into each stage's `.R` D-equation** via buried self-feedback (rather
  than a per-output `.CLK`, which is a single product term and so cannot express the
  `CP OR CE`/ clock): with signals `PL`≡pin `PL`/ and `CE`≡pin `CE`/,
  `SR0.R = /PL*D0 + PL*/CE*DS + PL*CE*SR0`, `SRi.R = /PL*Di + PL*/CE*SR(i-1) + PL*CE*SRi`
  for i=1..6, and `Q7.R = /PL*D7 + PL*/CE*SR6 + PL*CE*Q7`. **Two deliberate fidelity
  approximations, documented in the YAML header and consistent with the standing
  FR-079a/§8 position that the 74HC165's variable behaviors sit outside the dialect:**
  (1) parallel load is modeled **synchronously** — it rides a `CP` edge while `PL`/
  is LOW — whereas the real part loads asynchronously (the engine has no variable
  async-load primitive; `AR`/`SP` force only a fixed 0/1); (2) the clock is `CP`
  alone with `CE`/ folded as a synchronous hold, so the datasheet's secondary
  "shift on `CE`/'s rising edge while `CP` is LOW" path is not reproduced. The
  dominant behaviors — the eight-stage shift, `CE`/ inhibit-as-hold, and parallel
  capture followed by serial-out — are faithful.

**`sim.js` — engine:**
- **Interface:** `createSim({store, renderer, library}) → {run(), stop(),
  isRunning()}`. `run()`/`stop()` own the FR-076 transitions: toolbar relabel,
  `setAppState("simulating"|"editing")` (§6.11 status bar), and the store's
  transient `simulating` flag (§6.10). `run()` first `clearMessage()`s the tray
  (so a stale editing-time message is dropped before compile/start-up reports are
  posted), and on a successful start clears the selection (`store.setSelection([])`,
  locked during a run, FR-087); `stop()` `clearMessage()`s the tray again,
  dropping any leftover run-time message such as the selection-lock notice (FR-074).
- **Compile at Run:** `buildNets(design)` (§6.6) gives the net partition; build a
  `(refdes, pin) → net` map and per-net **driver lists**. Per instance: built-in
  → its `BEHAVIORS` entry (below); 74-series → `compileBehavior` of its
  `typeData` (so per-instance overrides ride along), cached per type name.
  **Subunit packages:** siblings sharing a U-number (§6.6) form one evaluation
  entity — each sibling's `typeData.pins` holds only its own unit's pins while
  the behavior block names pins across all units, so the siblings' pin lists
  are unioned for compilation and each signal's net is reached through the
  sibling that owns its pin. Before `buildSimulation` is called at all, `createSim`'s
  `run()` runs `designDefinitionErrors` on the flattened design (§6.14, FR-066m)
  and, when any GAL instance has definition errors, hands the message to its
  `onRefusal` hook — which `app.js` binds to the modal — instead of starting, so
  for a GAL part the preflight failures below are a backstop. Both engines treat
  a behavior block of nothing but `;` comments as no behavior (`hasEquations`). Preflight failures post to
  the message tray and refuse to start: a behavior parse error, or a behavior
  using `.R` on a type without `clock:` (FR-062d). Behavior-less types are
  reported once and their outputs drive U for the run (FR-080); so, for a GAL
  part, does every output-capable pin (`direction !== "in"`) its compiled
  behavior writes no equation for — those pins join the entity's `uPins`, and
  the once-per-type report names them (FR-080, 2026-09-13; previously undriven).
- **Step (1 unit = 1 simulated ns, FR-078):** (1) per registered instance,
  compare its clock net's `curr` value with the previous step's; on a 0→1
  transition latch each `.R` output's sum-of-products (evaluated over `curr`)
  into its register; in the same phase, for each `.L` transparent-latch output
  (FR-079d) update its store level-sensitively — capture the `.L` sum while its
  `.G` gate reads 1, hold while 0, applying any `.ARST` clear first (all over
  `curr`). (2) Evaluate every driver against `curr`. (3) Resolve every
  net into `next` (below). (4) Swap buffers, `simTime++`. Double-buffering makes
  the step order-independent: outputs respond exactly one unit after inputs.
- **Net resolution (FR-081–FR-083):** a **strength-priority** reduction
  (`resolveNet`). Each contribution is `{v∈{0,1,U}, weak}`; a Z driver contributes
  nothing (it is dropped before resolution). Choose the deciding **tier**: the
  strong (non-weak) contributions if any are present, else the weak ones — i.e.
  the *presence* of a non-Z strong driver, **regardless of its value**, suppresses
  all weak drivers (a strong U, e.g. a tristate output with an uncertain enable
  evaluated pessimistically to U per FR-081, still counts as strong and forces the
  net to U, not to the weak pull value, FR-083). Then resolve **within** that tier:
  both 0 and 1 present → **conflict**: value U, conductor flagged for red rendering
  (§6.8), reported on onset via the message tray naming two conflicting drivers,
  e.g. `bus conflict: U3.Q0 vs U7.B2` (FR-082); any U present → U; all agree → that
  value. Empty pool (no driver, or every driver Z) → Z. Thus a weak pull decides a
  net only when every strong driver is Z, and a pull-up xor pull-down gives 1/0
  while both kinds together (still weak tier) is a conflict (FR-083).
- **Switch elements — dynamic net merging (FR-083a, FR-071g/FR-071h):** the
  transmission gate and relay are realized as a third entity kind,
  **`kind:"pass"`** (`makePassEntity`; "pass" because `"switch"` is the input
  switch's renderType). Like memory they escape the source-only `BEHAVIORS`
  signature, but unlike every other entity they deposit **no contributions**: a
  closed contact makes its two terminal nets *the same net* for resolution. Each
  pass entity carries its control net index (`EN` or `COIL`) and a list of
  **contact records** `{a, b, closedWhen}` over terminal net indices — tgate:
  one contact `{A, B, closedWhen: 1}`; relay: two contacts `{COM, NO,
  closedWhen: 1}` and `{COM, NCC, closedWhen: 0}` (the changeover pair,
  complementary by construction). The step loop (FR-078) changes only in its
  resolve phase: after every entity's contributions are deposited per net and
  **before** resolution, each pass entity reads its control from `curr` (same
  Z→U normalization as `readNet`, FR-077) — preserving the one-unit
  control-to-contact delay — and (a) for a 0/1 control, `union(a, b)` is applied
  in a per-step **union-find over net indices** for each contact whose
  `closedWhen` matches; (b) for a U control, each contact terminal's net index
  is added to a `forceU` list (an unknown contact position joins nothing).
  Resolution then runs **per root instead of per net**: contributions are
  bucketed by `find(net)`, `resolveNet` runs once per root over the pooled
  contributions (strength tiers, conflicts, and weak-pull rules all unchanged —
  FR-081–FR-083 apply across a closed contact for free), and the result is
  written to every member net's `next`; finally every group containing a
  `forceU` terminal is overwritten to U (FR-083a's conservative rule). A
  conflict in a merged group flags **every member net's conductors** for red
  rendering and names two offending drivers as usual (FR-082). When the design
  contains no pass entities the union-find degenerates to the identity and
  resolution proceeds per net exactly as today — no cost for ordinary designs
  (the build skips the pass machinery entirely when the entity list has no
  `pass` kind). Everything downstream needs no change: `valueOfPin` reads any
  member net's resolved value, indicators display it, quiescence detection
  (`next` vs `curr`) is unaffected, and a switch whose control depends on nets
  it merges oscillates into the existing 10,000-unit settle bound (FR-085).
  The rejected alternative — modeling a closed switch as two back-to-back
  conditional drivers — is recorded in §8: once both sides carry a value the
  switch's own reflection sustains it after the external driver releases, an
  unintended charge-storage latch; merging has no such artifact, and FR-083a
  declares isolated-node charge storage a non-goal (an isolated group resolves
  Z through the normal empty-pool rule). Vector runs (§6.16) build the same
  simulation and inherit all of this unchanged; switch elements contribute no
  columns (`deriveColumns` ignores them, FR-115b).
- **Built-in behaviors (FR-067a):** the `BEHAVIORS` registry entries (§6.11)
  take the uniform signature `behave(ctx) → [{pin, value, weak?}]` with `ctx =
  {props, simTime, clockPeriod, state, drive, read}`: **clock** returns its FR-084 waveform —
  low for the first half of each `period`, high for the second, so the first
  rising edge lands half a period in; **pull-up/pull-down** return their constant
  weak 1/0; **indicator**, **8-wide indicator** and **hex display** (FR-071j)
  return nothing (display only — the renderer reads their input nets directly);
  **power-on reset**
  (FR-071b) drives `R` 1 and `/R` 0 while `simTime < cycles × clockPeriod`,
  the inverse afterward; **input switch** (FR-087a) strong-drives `OUT` to the
  logic value of `state` (`"1"`→V1, else V0); **labeled decoder** (FR-071k) returns
  one strong contribution per output, the inversion of
  `evalTerm(DECODER_TERMS[n], read)` — the first behavior that reads as well as
  drives; **port / portN** (FR-094g) return one
  strong contribution per **driven** bit of `drive` — `{pin:"P"}` for the 1-wide port,
  `{pin:"P"+i}` for a portN bit — and nothing at all for an undriven bit, which is the
  whole of their old "a port drives nothing" behavior preserved as the default case.
  `read(pinName) → V0|V1|VU|VZ` is the input-net accessor built per entity beside
  the memory and UART entities' identical one: it answers from `curr`, the
  **previous** step's net values, so an input-reading built-in's outputs follow
  its inputs by one unit (FR-078), and an unwired pin reads `VZ` (→ U through the
  term rules). `props` carries
  effective values: `overrides.props` else the declared default (FR-020b).
  `state` is the **effective** switch state (§6.11): `buildSimulation` takes an
  optional `liveInputs(refdes) → instLike | undefined` accessor and each step reads
  `(liveInputs?.(refdes) ?? e.inst).switchState`, so a click during a run takes effect
  the next step without writing the design (FR-087a). `createSim` passes
  `(refdes) => store.state.sim?.inputs?.[refdes]` (§6.10); the vector runner and the
  parity harness pass nothing and read the instance. `drive` comes from the run-time copy **alone** —
  `liveInputs?.(refdes)?.portDrive`, with no `?? e.inst` fallback, unlike `state` — since
  a port's drive is never part of the design (FR-094g). A runner that passes no accessor
  therefore sees every port undriven whatever its instances carry, which is exactly what
  the vector runner and the parity harness require; the renderer reads it the same way
  (§6.8), so neither can be fooled by a stray field on an instance. The simulator entity still
  retains its source `inst` reference for built-ins — the accessor is a lookup layered
  over it, keyed by refdes, which is unambiguous because flatten prefixes child
  refdes (`X1/U3`, §6.14) and only top-sheet objects are clickable. `clockPeriod` is resolved once at Run:
  the effective `period` of the design's clock instance when exactly one is
  placed, else the 100 ns FR-071a default (no clock, or several — FR-071b).
- **Memory entities (FR-114d):** a generated RAM/ROM (`inst.typeData.mem`, §6.11)
  is neither a `builtin` nor a GALasm part, so the entity loop routes it to a
  third `kind:"memory"` entity (`makeMemoryEntity`) wrapping the pure
  `createMemoryCore` (`engine/memory.js`) — the **first** built-in behavior that
  reads input nets, which the source-only `BEHAVIORS` signature can't do. The
  entity injects a `read(pinName)` returning the **previous** step's net value
  (`curr`, exactly like the galasm `readNet`), so the device follows its inputs by
  one unit (FR-078). `step()` calls each memory's `core.writeStep(read)` in the
  same pre-phase as register latching (a RAM latches the addressed cell on the
  WE/ 0→1 edge, sampling `curr` address+data), then in the contribution phase a
  `kind:"memory"` branch adds the `core.dataDrive(read)` values onto `D0..D(w-1)`
  (or nothing, for high-impedance). The core is the FR-114d truth table over the
  four-state values (`norm` maps a read Z→U); cells default undefined (read U) at
  Run — RAM contents reset each Run, and a ROM is seeded from its content file
  (FR-114e, below). Memory does not use or require the global clock (`hasClocks`
  ignores it); its writes are driven by the design's own `WE/` signal.
- **ROM content loading (FR-114e):** `createSim.run()` is **async**: before
  building, `loadRomContents(design)` collects each distinct `kind:"rom"` instance's
  `romFile`, fetches its bytes from the server (`api.readRomFile` → `GET /romfile`),
  and parses them by extension (`parseRomBytes`: `.bin` verbatim; `.hex` via
  `parseHexBytes` — whitespace-separated hex byte tokens) into a `Map<path,bytes>`
  passed to `buildSimulation` as `romContent`. `makeMemoryEntity` seeds a ROM core
  with `core.loadBytes(bytes)`, which packs the byte stream **little-endian** into
  `ceil(w/8)`-byte words (width 4 = low nibble) masked to `w` bits. A missing /
  wrong-type / malformed file is reported (FR-074) and that ROM reads U; over-capacity
  content is truncated with a report. A `starting` flag guards the async window
  (re-entrant `run()` is a no-op; `stop()` clears it to cancel a pending start).
  Only the **path** is saved with the design — editing the file and re-running
  reloads it.
- **RAM persistence (FR-114g):** a `kind:"ram"` instance may carry a per-instance
  `ramFile` (save-file path) and `ramLoad` (load-on-start) in its `mem` block.
  **Load** rides the same async pre-Run window as ROM: a separate
  `loadRamContents(design)` (sibling of `loadRomContents`, both delegating to a
  shared `fetchMemFile`) fetches the `ramFile` of each RAM whose `ramLoad` is set
  (same `GET /romfile`, `parseRomBytes`) into a `ramContent` map, and
  `makeMemoryEntity` seeds the RAM core with `core.loadBytes(bytes)` before the
  first step instead of leaving it all-U (a missing / wrong-type / malformed file
  is reported per FR-074 and the RAM stays all-U — non-fatal, so a first run with
  no file yet still runs). It is a **distinct** build option from `romContent` and
  the **vector runner never passes it** (§6.16), so a vector run cannot load a RAM
  save even though it shares `buildSimulation`. **Write** hangs
  off the interactive `stop()`: before tearing down, `saveRamContents(sim.persistentRams())`
  walks each `kind:"ram"` instance with a `ramFile` (the sim exposes them via
  `persistentRams()`), takes its full byte image via `core.dumpBytes()` — the
  inverse of `loadBytes`, `ceil(w/8)` bytes per location little-endian, each cell
  masked to `w` bits with **U written as 0** (the byte format has no U) — formats
  it by extension with `ramFileBody` (`.bin` = raw bytes; `.hex` = space-separated
  two-digit hex tokens), and POSTs it to `POST /ramfile` (`api.writeRamFile`,
  fire-and-forget: a write failure is reported via FR-074 but does not block the
  return to editing). Only the
  **path** and `ramLoad` flag are saved with the design (FR-060). This runs **only**
  on an interactive Stop: the vector runner (§6.16) builds its own throwaway sim,
  passes neither load nor the stop-write hook, and resets RAM per row (FR-115c), so
  a vector run never touches a save file. The fast C generator refuses a design
  whose RAM has a `ramFile` (cgen, alongside the switch-element refusal, FR-116).
- **External stimulus (FR-115f):** `buildSimulation(design, { romContent, stimulus })` accepts an optional `stimulus` — a list of `{ refdes, pin, value }` (`value` ∈ `V0`/`V1`). Each `step()`, after the entity contributions are gathered, the build adds every stimulus entry as a **strong driver** on the net containing `(refdes, pin)`, through the same `add(...)` path a switch built-in uses — forcing that net to `value` with no component placed. It is the input-driving half of test-vector **port binding** (§6.16): because a port pin is a net member (FR-094e), forcing `(portRefdes, "P"/"Pi")` drives the interface net. The live editor run passes no `stimulus` (it drives inputs through switch built-ins, FR-087a); the vector runner passes a per-row list (§6.16).
- **Scripted clocks (FR-115e):** `buildSimulation(design, { scriptedClocks: true })` suppresses the **time-based** built-in behaviors — the clock's simTime square wave (FR-084) and the power-on reset's simTime window (FR-071b), i.e. entities with `renderType` `"clock"` or `"reset"` contribute no drive — so the sequential vector runner (§6.16) owns those nets, driving them through the stimulus mechanism as scripted levels. The returned sim also exposes **`setStimulus(entries)`**, which replaces the stimulus list between steps: a long-lived sequential run re-drives its inputs row by row (and phase by phase within a `C` pulse) without rebuilding. The live editor run passes neither option; `scriptedClocks` without stimulus entries for the clock nets leaves them undriven (Z), which no caller does.
- **Scheduler (FR-084–FR-086):** both kinds run until `stop()`; neither
  auto-terminates. No clock instance placed → combinational: a *settling
  episode* runs steps unpaced (batched, with periodic yields to keep the tab
  live) until `next` equals `curr` (quiescent) or the 10,000-unit per-episode
  bound (report once via message tray — likely oscillation), then **idles** —
  no timer scheduled, no CPU — leaving the run active (FR-085). `wake()`
  (below) starts a fresh episode when an interactive input perturbs the design;
  the episode step counter is local so the bound is per-episode, not cumulative.
  Clock(s) present → sequential: target rate = max over clocks of effective
  `period × speed` units per wall second, the `period` there being the same
  `Math.max(2, Math.floor(…))` effective value the clock behavior and `clockInfo`
  use, so pacing is derived from the waveform actually generated (FR-084,
  aligned 2026-09-22; `unitsPerSecond` previously multiplied the *raw* period,
  which disagreed with the wave whenever the property was not already a whole
  number ≥ 2). A `requestAnimationFrame` loop advances the whole steps due per
  frame (capped to keep frames responsive), requests a render when any net
  changed, and runs until `stop()` (FR-086). The rate may be **fractional** and
  smaller than one step per frame — that is what a sub-1 Hz `speed` produces
  (FR-071a: 1/10 Hz on the default period is 10 units per second, about 0.17 of a
  step per 60 Hz frame) — so the loop keeps the **fractional remainder** in a
  `due` accumulator across frames and spends only whole steps out of it. Nothing
  else was needed to make slow clocks work: the accumulator predates them and
  already had the right shape. A backlog beyond the per-frame cap is dropped
  rather than accrued, and `due` is reset while paused so resuming never tries to
  catch up the paused interval. "Clock
  instance placed" here means a clock-generator built-in and **only** that:
  `hasClocks()` counts `renderType === "clock"` entities and must **not** be
  extended to clock-source ports (FR-094f) — a marked port carries no waveform
  and no period, so there is nothing to pace and no scheduled edge for
  `stepCycle()` to advance to. A design clocked only through a marked port is
  therefore combinational *here* while being stateful to the vector runner
  (§6.16); that split is deliberate, not an oversight.
- **STEP & pause (FR-076a/FR-076b):** the engine exposes `pause()`, `resume()`,
  and `stepCycle()`, driven by the toolbar's STEP button and Pause toggle
  (§6.11). `pause()` sets a paused flag read by the rAF loop, which then
  advances 0 steps (simulated time freezes at a unit-step boundary; the loop may
  equally cancel the rAF and re-request on resume) and sets the state tray to
  `paused` (§6.11 `setAppState`).
  **`stepCycle()` is the whole of STEP, and is `async` because it may have to
  start the run first.** It is a three-way entry rather than a paused-only
  action (FR-076a): with no run it `await`s `run({ paused: true })` and returns
  early if that start failed or was stopped mid-flight (the `starting` guard in
  `run()` already swallows a double click, and `sim` is still null afterwards);
  with a free-running sim it calls `pause()` first; with a paused sim it simply
  proceeds. `run({ paused })` is the single new option on the existing start
  path: it sets the paused flag *before* `startPaced()` and reports `paused`
  rather than `simulating` to the tray, so the rAF loop parks on its first frame
  instead of advancing — the wall-clock start must never get a frame in, or the
  first cycle is gone before it is drawn. It is ignored for a combinational
  design (no pacing to park), which STEP's disabled predicate keeps unreachable
  anyway.
  The advance itself is unchanged, and is `advanceOneCycle`: compute the primary
  clock's next rising-edge time `tEdge = min{ period/2 + k·period > simTime }`
  (the refdes from the design-level `primaryClock` field, §7.2; effective period
  per FR-071a), advance unit steps to `simTime = tEdge`, then keep stepping until
  quiescence (`next` equals `curr`), stopping early at one unit before the
  next scheduled edge of **any** clock generator (min over all clocks of the
  next `k·period/2` boundary) and bounded by the FR-085 10,000-unit episode
  bound (tray message once, remain paused). `resume()` clears the flag,
  re-anchors the pacing baseline to the paused simTime (so the wall-clock rate
  math doesn't try to catch up the paused interval), and restores the
  `simulating` tray text. The advance runs synchronously (a settle is at
  most 10,000 units — well inside a frame). `stop()` while paused is the
  ordinary Stop path (FR-076, including the RAM write-back hook, FR-114g).
  (Reworked 2026-09-21; supersedes the paused-only `stepCycle()` and the
  `stepUnit()` single-evaluation-step entry, which is withdrawn with its button.)
- **Interactive inputs (FR-087b):** the engine subscribes to the store's
  live-input channel (§6.10) for the duration of a run. `setLiveInput` (the
  non-dirtying sim-time run-time-state change behind a switch click, FR-087a) fires
  that channel; the engine's listener calls `wake()`. For a combinational run `wake()`
  re-runs a settling episode if idle (no-op if an episode is already in flight);
  for a paced run it is a no-op (the rAF loop already re-reads the effective state
  each step) — including while **paused** (FR-076a): the click's mutation sits
  in `state.sim.inputs` until the next unit step (a Step or Continue) reads
  it, which is exactly the queued semantics FR-087b specifies, with no
  scheduler change. This is the general re-evaluation path — not switch-specific — so a
  new interactive built-in (an `INTERACTIONS` handler, §6.11) needs no scheduler
  change.
- **Display view:** the engine publishes `state.sim = { valueOfPin(refdes,
  pinName), valueOfLane(lane), sampledValueOfLane(lane) (FR-087d),
  conflictedConductors, debugPorts }` (transient, §6.10) consumed
  by the renderer (§6.8) for indicator glyphs and red conflict strokes, and by the
  properties panel's probe sheet (§6.11, FR-087c). The store wraps what the engine
  publishes, carrying alongside it the `inputs` map of run-time interactive state
  (§6.10, FR-087a) — so the view holds both directions, the values the sim computed
  and the inputs the user set. `debugPorts` — this run's eligible-port map, resolved
  once from the **root** design at Run (FR-094g, §6.14) — rides along for the same
  reason the `inputs` map does: it is true only of this run, and both the renderer and
  the click FSM must agree on it. That is why **`stop()` calls `store.setSim(null)`**
  (FR-085): one call blanks the indicators, reverts the clicked switches, returns every
  debug-input port to a plain white flag, drops the
  conflict strokes, and clears the probe, atomically and in step. There is no
  post-run display state to reason about — a run's results exist only while the run
  does. **`valueOfLane(lane)`** (FR-087c) is the conductor
  analogue of `valueOfPin`: `buildSimulation` already receives lane-keyed nets
  from `buildNets` (§6.6 — `wire:<id>`, `bus:<id>:<bit>`), so it builds a
  `netOfLane` map from each net's **`lanes`** exactly as it builds `netOfPin` from
  its `pins`, and returns `curr[net]`, or `VZ` for a lane on no net. It must key
  on `lanes`, not `members`: a bus id in `members` spans one net per bit, so it
  cannot identify a single value (the `lanes` field was added to the Net shape,
  §6.6, for exactly this). It is the
  only simulator change the probe needs: probing a wire or a bus bit was
  previously impossible because only pin-keyed lookup was exposed. The
  **test-vector panel publishes the same three-field view** when it holds a run
  (§6.16, FR-115l), so the probe reads a held run and a live one identically.
- **View mode (FR-087d):** two engine additions, both small, plus one change to
  the paced loop.
  - **Sampling** lives inside `buildSimulation`. `setViewSampling(period | null)`
    records the **primary clock's effective period** (the `max(2, floor(period))`
    clamp `clockInfo` already applies) or disables sampling; `step()` then, *before*
    evaluating, copies `curr` into a `sampled` array whenever
    `simTime % period === floor(period / 2)` — the FR-084 waveform's rising-edge
    evaluation time, so what is saved is the state of every net one unit *before*
    the edge takes effect, which is exactly what a registered input sees (FR-078).
    Putting the test in `step()` rather than in the two callers is what keeps both
    the paced rAF loop and `advanceOneCycle` (STEP) unchanged and guarantees they
    sample identically; it costs one modulo per unit step, and none at all when
    sampling is off. `sampleViewNow()` takes the immediate on-entry snapshot, and
    `sampledValueOfLane(lane)` reads it through the same `netOfLane` map
    `valueOfLane` uses, returning `VZ` when no snapshot has been taken.
    `sampledValueOfLane` joins the published display view (above) so the renderer
    reaches it the same way it reaches the rest.
  - **The 1 Hz cap** is `setSpeedCap(cap | null)`, applied inside
    `unitsPerSecond()`: each clock's `speed` becomes `Math.min(speed, cap)` before
    the `effective period × speed` product. Capping inside `unitsPerSecond` rather
    than mutating the clock entities is what makes FR-087d's "run-time override,
    never touches the instance" true by construction — nothing downstream of the
    property, including the waveform the clock behavior generates from `period`,
    can see it, so the simulated result is bit-identical to the uncapped run.
  - **`startPaced` must re-read the rate each frame.** It currently captures
    `const rate = sim.unitsPerSecond()` once at run start, which was correct while
    nothing could change the rate mid-run; view mode can, so the frame loop calls
    `sim.unitsPerSecond()` per frame instead. The fractional `due` accumulator
    needs no change — it carries partial steps across a rate change as it already
    carries them across frames (FR-071a).
  - **Toggling.** `createSim` exposes `setViewMode(on)`: on, it calls
    `setSpeedCap(1)`, `setViewSampling(primaryClock(sim.clockInfo()).period)`,
    `sampleViewNow()`, posts the message-tray line naming any clock whose declared
    `speed` exceeded 1 (and nothing when none did, FR-087d), and requests a render;
    off, it clears both the cap and the sampling. `stop()` needs no addition: it
    already calls `store.setSim(null)`, which clears `state.viewMode`, and the sim
    object carrying the cap is discarded whole.
- **Error handling:** a behavior evaluation throw (a compiler bug, not author
  error — author errors are caught at preflight) stops the simulation with a
  message rather than killing the rAF loop.
- **Dependencies:** `model/netlist.js`, store, `builtins.js`, `chrome/statusbar.js`.
  No server involvement: the slow simulator is entirely client-side (FR-075).

### 6.14 JS: sub-designs, ports & off-sheet connectors (`web/js/model/subdesign.js` + builtins/dialogs/interaction/canvas/sim)
- **Purpose:** hierarchical embedding (a child design placed as a single component) and flat multi-sheet wiring (peer sheets joined by labelled off-sheet connectors). Implements requirements §3.22.
- **Satisfies:** FR-094–FR-103, FR-060b.
- A new pure module `model/subdesign.js` holds the interface/flatten helpers; rendering lives in `canvas.js` (§6.8), the dialog in `dialogs.js` (§6.11), placement/navigation in `interaction.js` (§6.9), flattening is consumed by `sim.js` (§6.13). New commands (`PlaceSubDesign`, `SetPortProps`, `SetDefaultRender`) follow the §6.10 pattern.

**The port built-in (FR-094/FR-094a).** A port is an ordinary built-in instance (`builtins.js`, §6.11): a synthetic `ComponentType` `name:"port"`, `builtin:true`, one **one-bit** connection pin. It carries per-instance fields beyond the usual ones (the `switchState` precedent, §6.11): `label` and optional `target` (`{file,label}`, FR-101), user-set and round-tripping with the instance (§7.2), plus `portDir` (`in`|`out`|`bidir`) which is now a **derived** value (FR-094c) — computed from the wiring by `portDirection`, and written at save (`fileops.save`) rather than hand-edited — an optional `dirOverride` (`in`|`out`, FR-094d), and an optional `isClock` (boolean, FR-094f). The port's **effective direction** is `effectivePortDir(design, refdes) = (portDirection(...) === "bidir" && inst.dirOverride) ? inst.dirOverride : portDirection(...)` (a small helper beside `portDirection`); this effective value is what is saved and what every consumer reads. The derivation itself is `netContribDir`, which walks a net's **non-port** pins and reports what that net contributes: `bidir` on any `bidir`/`tristate` pin, else `out` on any plain output pin, else `null` (no driver → the `in` default). It **skips the weak-drive built-ins** — `pullup` and `pulldown`, identified by the `WEAK_DRIVERS` render-type set that `builtins.js` exports beside their behaviors so the fact lives with the definitions (FR-094c, 2026-08-19). A pull-up is not a source but the idiom for "input, idles high", and counting it made such a port a definite `out` — wrong on the embedded IC (FR-099) and in vector binding (FR-115f), and unappealable, since FR-094d's override is dormant for a definite direction. A weak pull beside a real driver still yields `out`: the skip removes weak pins from consideration, it does not suppress strong ones. It reads each pin's direction out of the instance's `typeData`, which an **embedded sub-design** instance carries only once resolved; `resolvedByRefdes` — the one indexer every derivation entry point (`designInterface`, `portDirection`, `debugPorts`) builds its `byRefdes` map with — therefore fills in the missing synthetic type from the instance's stored `iface` record (`synthTypeForInterface(inst.iface, inst.render, inst.type)`, FR-099c) for any `kind:"subdesign"` component lacking one, into the map only, never mutating the design. That is the *normal* state of a design being read as a child (below): interface resolution is one level deep, so a grandchild's `X` instances are unresolved, and without the fallback their output pins registered as no driver at all — a child port driven only by a nested sub-design derived `in`, drawing on the wrong side of the embedded IC (FR-099) and binding as an input column (FR-115f), unappealably (FR-094d is dormant for a definite direction) and in contradiction to what the same port showed with its own design open. An instance that carries a real `typeData` — resolved, or a broken-link placeholder (FR-099a) — is left exactly as it is (FR-094c, 2026-08-23). The properties panel shows the direction **read-only** when the derived value is definite (`in`/`out`); only when it is `bidir` does it render an editable in/out/bidir selector that writes `inst.dirOverride` (clearing it when set back to `bidir`), carried by the existing `SetPortProps` command. **Clock source (FR-094f, added 2026-07-31).** For a **1-wide** port whose effective direction is `in`, the properties panel additionally renders a **"Clock source"** checkbox writing `inst.isClock` through the same `SetPortProps` command (so it is undoable and round-trips with the instance, §7.2); the checkbox is not rendered for a `portN` or for a port whose effective direction is `out`/`bidir`, and `isClock` is cleared rather than left dangling when the box is unchecked. `isClockPort(design, refdes)` — a small helper beside `effectivePortDir` — is the single predicate every consumer reads: `inst.isClock === true && typeData.renderType === "port" && effectivePortDir(design, refdes) === "in"`. It guards the marking at **read** time rather than at set time, so a marked port whose wiring later turns it into an output simply stops being a clock column (the `dirOverride` dormancy pattern of FR-094d) instead of going stale; `deriveColumns` surfaces that case as a non-fatal warning (§6.16). Nothing in `sim.js`, `netlist.js`, or the canvas consults `isClock` — a clock-source port draws, wires, and simulates as an ordinary port (FR-094f), and the flag is read **only** by the vector runner (§6.16) and the C generator's column tables (§6.17). A 1-wide port has **no width** field (superseded — a pin is one bit; multi-bit interfaces are portN, FR-071e). The port's connection point is a `connector` **vertex** (§7.1a): like a `pin` vertex its position derives from the instance (so wires to it stretch for free), but its kind marks it for the netlist's label rules. `drawComponent` gains a `port` branch (`drawPort`) — a **pentagon** "flag" (FR-094b): the flat back edge sits on the connection-pin side, and the body tapers to an apex pointing **off-sheet** (opposite the pin). The pentagon is built in the instance's local grid frame and projected through `rotateOffset`, so it rotates with the instance and the apex↔pin relationship holds (FR-020); the label is drawn upright at the body center (FR-015), with a small filled triangle at the apex when it carries a `target`. Ports get `A-<n>` refdes via `addInstance` (FR-011a). **Target editing (FR-101b, added 2026-07-08):** for a 1-wide port the properties panel (§6.11 `properties.js`) shows two text fields, **target file** (relative to the design's save directory) and **target label**, patched via the same `SetPortProps` command as `label`/`dirOverride`; a non-empty file yields `inst.target = {file, label}`, a cleared file yields `target: null`. portN shows no target fields (deferred, FR-071e).

**Interface resolution (FR-095).** `designInterface(childDesign) → InterfaceSignal[]` returns one `{label,dir,width}` per distinct port — both 1-wide `port`s (`width:1`) and multi-bit `portN`s (FR-071e, `width:N` = its `P` pin-group size) — keyed by label and ordered by label; the first port seen for a label wins on a disagreement. Here `width` is the **signal's** bit count, not a pin attribute — a pin is always one bit. Each signal's `dir` is **derived from the child's wiring** by `portDirection(design, portRefdes)` (FR-094c), not read from a stored `portDir`: it builds the child's nets (`buildNets`) and inspects the non-port pins on the relevant net(s) — any `bidir`/`tristate` pin → `bidir`; else any plain `out` driver → `out`; else `in` (also when unconnected). For a 1-wide port the net is found by **label** (the connector pin is now also a net member, FR-094e, but label lookup remains the direction-derivation path); for a `portN` the direction is **aggregated across its bit nets**, found by the port's `P0..P(N-1)` pin keys (which *are* net members, joined through the snapped bus/wire). Nested sub-design instances in the child are **not** resolved by this read (it is one level deep, and `resolveSubDesigns` does not recurse); their pin directions come from the stored `iface` record via `resolvedByRefdes` (above), so a grandchild's outputs drive the derivation like any other part's (FR-094c, 2026-08-23). `designInterface` then applies the port's `dirOverride` (FR-094d) — so a derived-`bidir` signal carrying an override reports `in`/`out`, and the dir returned is the **effective** direction (the override is ignored unless the derived value is `bidir`). `synthTypeForInterface(iface, render) → ComponentType` builds an **in-memory, never-saved** synthetic `ComponentType` whose pins are all **one bit**: a `width:1` signal becomes one pin named by its label; a `width:N` signal **expands into N pins** `<label>0`..`<label>(N-1)` (contiguous, in bit order) **plus a `pinGroups` entry** named `<label>` so a matching-width bus snaps to it through the ordinary group machinery (FR-041/FR-042). Pins are laid out per render style (`ic`: `out` right, `in`/`bidir` left; a signal's expanded pins stay together on one side). This is the key reuse: a sub-design instance carries this synthetic `typeData` in memory, so `pinWorldPos`, vertices, wire endpoints, bus snap, hit-testing, and the rectangle renderer all work **unchanged** (§6.6–§6.9). A child with no ports has an empty interface and cannot be embedded (FR-097a).

**The ADD flow (FR-097/097a/097b).** `builtins.js` exposes a single non-placeable lower-palette entry **ADD**. Arming it and clicking (or dropping it on) the canvas opens the **Add sub-component dialog** (`dialogs.js`) at the grid point instead of creating an object. The dialog: (1) navigates/loads a child via `/api/v1/files`+`/design/load` (§6.4); (2) shows the child's `defaultRender` (§7.2) and resolved interface; (3) offers an `ic`/`connector` choice defaulting to `defaultRender`. OK → dispatch `PlaceSubDesign(childPath, render, @grid)`; Cancel → nothing; both return to SELECT (one-shot, FR-010). `childPath` is held **absolute in memory** (the picked child's absolute path) and relativized to the parent's save dir only at save time (§7.4), so embedding **does not require a saved parent** and shows no save prompt (FR-097b). The dialog rejects an interface-less file, a self/cyclic embed (`wouldCycle`), and — FR-121d — a file **outside the current project directory** (`fileops.addSubDesign` checks containment against `store.state.project.dir` before the cycle check; §6.19), each with a message. Its picker is seeded at the project root (FR-121h) under the usual FR-052a remembered-directory rule.

**The dialog's tabbed structure (FR-066h, 2026-09-04).** `newGalPartDialog` renders four tab bodies — **Part** (part number, description, the two pin-field lists with the pin-1 clock checkbox, the pin-groups row), **Logic** (the term grid, the kept-equations list and the GALasm preview), **Notes** (one textarea over `part.notes`), **Errors** (a read-only scrolling `<textarea>` of the current `galDefinitionErrors` lines, then the load notes under their own heading — FR-066k, added 2026-09-13) — with the title, the status line (which carries the red one-line definition-error summary, FR-066k), the inline submit-error line, and the Cancel/Create-or-Save buttons **outside** the strip and visible from every tab. Mechanically this is a `hidden` toggle over three `<div>`s plus a `selectTab(key)`; no field moved between owners, `gather()`, `validate()`, `tablePins()`, `renderEq()`, `behaviorText()`, and `galPartYaml` are untouched, and the grid still rebuilds on a label or direction edit made on a *different* tab, because those listeners were never coupled to visibility. Two rules are worth stating because they are the ones a tabbed dialog gets wrong: the check judges the **whole part**, never the visible tab — an equation error found while the user is on Notes still puts the red summary in the status line (FR-066k), though since 2026-09-13 it no longer disables Save — and a **refused submit selects the tab carrying the problem** before reporting it (`onOk` picks Part for a missing part number on Create, the one local refusal left, FR-066j), so no message ever names something off screen. A server-side submit error names no tab and moves no selection. The reason for the change is capacity, not taste: the dialog had eight stacked regions in a `92vh` box, three of them scrolling and competing for height, and FR-125a's notes area is what made a single column untenable.

**The New GAL part flow (FR-066b/066c/007a).** `builtins.js` exposes a non-placeable upper-palette action **New GAL part** (a tile that opens a dialog rather than arming placement). The **New GAL part dialog** (`dialogs.js`) renders the device's fixed skeleton — for the GAL22V10, the 24-pin map (pin 1 clock/in, 2–11 + 13 in, 14–23 OLMC I/O, 12 GND, 24 VCC) — and collects only the per-part data: `partnumber`, optional `description`, a label per I/O pin, a per-OLMC direction (in / comb-out / reg-out — saved as `dir` plus a per-pin `olmc`, FR-066i), a pin-1 **clock** checkbox (saved as `clock:`, FR-066i), optional named pin groups (FR-066d, below), and the part's logic, clicked into the **equation term table** (FR-066g, below) from which the `behavior` block is generated — there is no equation text box. As the user types or clicks, the dialog assembles a candidate `typeData` (`type:"22V10"`, `gal:"GAL22V10"`, an immutable `id` generated from the `partnumber` (FR-066e), the chosen `pins`, the `behavior`) and runs `galDefinitionErrors` (below) on it **live** — which wraps `galasm.js` `compileBehavior`+`validateStrict` (§6.13), so the diagnostics are the ones Run would give (FR-079b) and there is still no second behavior validator — reporting them on the Errors tab without blocking OK (FR-066j/FR-066k). OK serializes the `typeData` to YAML client-side and `POST`s it to `/api/v1/components` **with the current project dir** (`store.state.project.dir`), so the server writes the `.yaml` under `<project>/components/` (FR-007a/FR-121i); on success it dispatches the live palette add (above) and returns to SELECT (one-shot, FR-010). A duplicate-`id`/existing-file 409 — collision against the project `components/` **or** the shared library (FR-121i) — is shown in the dialog; Cancel discards. Placement of the resulting tile is then ordinary FR-008/FR-009.

**Category of an authored part (FR-104a, added 2026-12-11).** `galPartYaml` emits a `category:` line from `part.category`. The New GAL part flow seeds `part.category = "programmable logic"`; the Edit flow copies `category` from the type being edited, so a GAL whose YAML was hand-categorized keeps that category across a Save. The dialog offers no field for it. This carry is explicit because `category` is a **known** key now: it no longer rides through the `extra` round-trip (§6.3), and without the copy an Edit-then-Save would silently reset the part to `"other"`. `memDeviceYaml` emits `category: "memories"` unconditionally. The server's response to the create/update (FR-007a) is the parsed type, already normalized, which is what the palette files the tile under (FR-006e).

**The Edit GAL part flow (FR-066f/FR-006b/FR-007a/FR-088).** The same `newGalPartDialog` serves as the editor, opened with the part to edit instead of a blank skeleton — one dialog, one set of fields, one validation gate, differing only in its title, its **Save** (vs. Create) button, and whether the submit posts `mode:"update"` or `mode:"create"` (§6.4). Entry is the palette tile's context menu (FR-006b, §6.11) **or** the canvas context menu on a placed instance of the part (FR-033b, §6.11), whose "Edit part definition…" item exists only for a `type.gal && type.projectLocal` type (§7.1) with no simulation running (FR-087) — resolved from the live library by `id` at click time, so a second edit in one session starts from the first edit's result rather than from a stale snapshot (§6.11). The instance route resolves through the same `findType(typeIdentity(inst.typeData))` the placement code uses: the instance supplies the **identity** and the library supplies the **data**, so an instance still carrying a pre-edit `typeData` copy (FR-057) opens the current definition, and an instance whose type is absent from the library (a design opened outside its project) offers no item. Both routes call one `onEditGalPart(type)` in `app.js`; `interaction.js` owns no part of the edit beyond deciding that the item applies. (Instance route added 2026-09-04: the tile was the only entry, and neighbouring tiles for similarly-named project parts are easy to confuse — the chip on the sheet is the unambiguous referent.) **Load-back** is a pure `galPartFromType(type) → {fields, loadNotes}` (`dialogs.js`, testable without DOM) that **never refuses** (FR-066j, 2026-09-13: it used to return `{refuse: reason}`, which `app.js` posted as an "Edit the YAML directly" tray message — both are gone, and the device test moved into the menu's eligibility, `type.gal === "GAL22V10"`, FR-006b). It maps a loaded `ComponentType` onto the dialog's model as best it can and lists, as load notes, whatever it supplied or kept: skeleton pins are matched by `number` — a file pin at the wrong side/`pos` takes its skeleton slot (noted), a skeleton slot with no file pin takes the skeleton's default label (noted), and a file pin with no number or a number the skeleton lacks goes to `keptPins`, re-emitted verbatim after the skeleton pins (noted); each OLMC's type comes from `Pin.olmc` when present and otherwise from whether the behavior registers it (the pre-FR-066i inference); the clock checkbox is `type.clock === <pin-1 label>` (a `clock:` naming anything else is already a load error, and loads unchecked); `pinGroups` resolve to skeleton DIP numbers, a member naming no pin being dropped from its group (noted); every `ComponentType` field the dialog does not model (`delays`, `internal`, `datasheet`, `physical`, pin `desc`, a non-skeleton `width`/`height`) plus `type.extra` is carried in `kept` and re-emitted by `galPartYaml` as YAML keys with JSON flow-form values (JSON being YAML), so none of it is dropped (noted); and the `behavior` text is parsed into the term table by `galeq.js` (below), whose unrecognized equations come back as kept equations rather than as a refusal. Rewriting the file whole on Save stays safe for the reason the refusal used to guarantee — nothing the dialog read is lost — YAML comments excepted, which no in-app write has ever kept (FR-066f). **Save** serializes through the very same `galPartYaml` the create path uses — which since FR-066i writes `olmc:` on every output-configured OLMC and `clock:` from the checkbox, never from "some OLMC is registered" — and posts it with `mode:"update"`; `api.js` gains `updateComponent(yaml, projectDir)` beside `createComponent`, and a 404/403/400 surfaces inline exactly as a create's 409 does, leaving the dialog open. On success `app.js` **replaces** the type in the client library (by `id`) and re-renders the tile (§6.11), then dispatches `RefreshTypes` **filtered to that `id`** (§6.10) — instances of the edited part adopt the new pins, directions, groups, and behavior; connections to a pin the edit renamed or removed are dropped and reported (FR-088); the whole refresh is one undo step. The YAML write is **not** in that step: undo restores the schematic, never the file, and the tray report says so implicitly by naming what it changed. Instances in other designs on disk are untouched until each is opened and refreshed on its own (FR-088) — the definition, not the `typeData` copy embedded in a save (FR-057), is authoritative.

**The equation term table (FR-066g).** The dialog's logic region is a grid of cycling buttons, not a textarea, and the translation between it and GALasm text lives in a new pure module `web/js/engine/galeq.js` (DOM-free, unit-tested on its own).

*Model.* `{ outputs: Map(olmcNumber → { mode:"eq"|"const0"|"const1", reg, note, rows:[ Map(pinNumber → "1"|"0") ] }), kept: [ text ] }`. `reg` is the output's own comb/reg control (FR-066g), deliberately independent of the OLMC's declared type so the two can disagree and the disagreement survive Save (FR-066i); `kept` holds the equations the table cannot represent, verbatim with their comments, in source order (added 2026-09-13). Everything is keyed by **skeleton DIP number**, never by label — the same rule that keeps a pin group intact across a rename (FR-066d) — so relabeling a pin mid-dialog preserves every term that names it; labels are resolved only when the text is emitted. A row is a sparse map: a signal absent from it is the `X` cell, so an empty row is an empty map, and a term is never larger than the literals actually in it.

*Emit.* `tableToBehavior(model, { labelOf })` walks the OLMC pins in pin order 14→23 and writes each output that has something to say: `const0`/`const1` emit `LHS = GND` / `LHS = VCC`; `eq` drops empty rows and, if any survive, emits one AND term per line joined by leading `+`, with `*` between literals and `!` for a `"0"` cell. The LHS is the pin label verbatim (so a `/ENF` pin heads `/ENF = …`, FR-066g) plus `.R` when the output's own `reg` is set (not when the OLMC's declared type is registered — FR-066i); RHS literals use the label with any leading slash stripped, §7.6's physical-level convention. The output's note, if any, is appended to its first line as `; …`. An output with no surviving rows emits nothing at all. After the last table output each `kept` text is appended verbatim, in order — which also keeps an `.E` after the output it enables.

*Parse.* `behaviorToTable(text, { pins })` is the inverse, and since 2026-09-13 it **refuses nothing**: the text is split into equation chunks — a chunk opens at a line that starts a new left-hand side and runs through its `+` continuation lines, carrying its `;` comments — and each chunk the recognizer accepts becomes table rows (setting its output's `reg` from its `.R`) while each it declines becomes a `kept` entry (FR-066g). It cannot reuse `galasm.js`'s `tokenize`, which discards `;` comments and line structure — both of which the table keeps (FR-066g's per-output notes) — so `galeq.js` carries a small line-aware tokenizer of its own and a deliberately **narrow** recognizer: only `[/|!]NAME[.R] = <sum of products>` and `NAME = VCC|GND` are accepted, which is what makes every unsupported form (`.E`, `.T`, `.L`/`.G`, `.CLK`/`.ARST`/`.APRST`, `:+:`, `AR`, `SP`) a kept equation rather than a silent drop. It further declines an LHS whose negation disagrees with its pin's label (the polarity lives in the label, FR-066g, so loading `!OUTCMB = …` on a pin labeled `OUTCMB` and saving would invert the output), an output whose term reads its own signal back, and a term naming one signal in **both** polarities — except where that contradiction is the output's only term, which is exactly the idiom for a hard 0 (`S2 = F0 * !F0`) and loads as `const0`. It also declines an LHS naming no OLMC pin (a fixed input, `NC`, an unknown name) and a second accepted chunk for an output that already has rows; the duplicate definition that leaves in the emitted text is the compiler's to report, as a definition error. A chunk for an OLMC currently configured as an input is accepted, and its rows are shown and reported (FR-066g). A literal repeated in the same polarity within a term collapses onto its one cell. Comments are attached to the output whose equation encloses or follows them, the trailing ones to the last output. The whole emitted text, kept equations included, is then checked by `galDefinitionErrors`, so `galeq.js` never has to duplicate `compileBehavior`'s judgment — it only has to decline what it cannot represent.

*DOM.* `dialogs.js` builds the grid from the current labels and directions: a sticky header row of column labels (pin order, `NC` pins excluded), then per output a contiguous run of rows carrying the output's label, its equation/always-0/always-1 mode select, its **comb/reg** select (FR-066g), and its note field on the first row, one cycling `X/1/0` button per column, the positional **OR/done** drop-down, and the trailing **✕**. The self-column cell is inert, and while the pin-1 clock checkbox is set the pin-1 column takes no *new* literal, though an existing one stays visible and is reported (FR-066g). The grid is rebuilt (never re-keyed) whenever a label or direction changes, which is why the model is keyed by DIP number: rows for an OLMC switched to `in` stay **visible** while they hold content — they will be saved, so they are shown, and `galDefinitionErrors` reports them — and an output with no content simply leaves the grid; an output's comb/reg select follows the declared type only while the output has no content (FR-066g). Below the grid sits a **read-only** `<pre>` preview of `tableToBehavior`'s output, refreshed on every edit, and beside it a read-only list of the `kept` equations, each with a ✕. The candidate `typeData` takes its `behavior` from `tableToBehavior`, and `galDefinitionErrors` (below) reports on it live without gating Create/Save (FR-066j).

**Pin-groups sub-dialog (FR-066d).** A "Pin groups…" button opens a modal sub-dialog (`dialogs.js`) that edits the part's named pin groups (FR-063). It lists the groups defined so far (each with a remove control) and offers a name field plus a checkbox per pin (labeled with the pin's *current* label) to define one more; "Add group" appends it to the working list, and the sub-dialog returns the updated list to the parent on close. Membership is stored by the **skeleton pin** (its stable DIP `number`), not the label string, so a later rename does not break a group; `galPartYaml` resolves each member to its current label and emits members in **pin-layout order** (the part's pin order, top-to-bottom) so the bus bit order is deterministic (FR-066d). The parent dialog folds the groups into the candidate `typeData` only for the YAML write (a `groups:` block, §7.3) — groups do not enter `compileBehavior`/`validateStrict`. Client checks: non-empty unique name, ≥1 member, and the **geometry rule** (FR-063a) — the checked pins must share one side and form a contiguous run (no non-member pin between them); the sub-dialog rejects an "Add group" that straddles sides or is interrupted, so it can only build groups the brace can render. Membership is by skeleton DIP number, but the side/contiguity test resolves each member to its skeleton pin's side/`pos`.

**GAL definition errors (FR-066j–FR-066m, 2026-09-13).** One pure module, `web/js/engine/galerrors.js`, owns the question "does this GAL definition have errors?", so the dialog, the canvas and the three refusals cannot disagree. `galDefinitionErrors(typeData) → string[]` returns `[]` for a type without `gal:` and otherwise, in order: the server's `typeData.loadErrors` (§6.3); the `compileBehavior` + `validateStrict` messages (§6.13) for a non-empty `behavior`; `.R` without `clock:`; the `clock:` pin's signal used as a literal; and, for each pin carrying `olmc`, a mismatch with the compiled behavior (`olmc: reg` on a pin written without `.R`, `olmc: comb` on one written with `.R`) and `olmc: reg` on a part with no `clock:`; plus any compiled output whose pin is `dir: in`. A pin without `olmc` is judged only by the checks that need no declaration, and a declared output with no equation yields nothing (FR-066j). Results are memoized in a `WeakMap` keyed by the `typeData` object: instances share one type-data object until Refresh Types replaces it (§6.10), so a sheet of many instances costs one check per type. `designDefinitionErrors(flat, root)` reads the design `flatten` produced — which prefixes each child part's refdes with its instance path (`X1/U6`) — and returns `{ parts, subs, sheets }`: a root-sheet GAL instance with errors contributes its designator, a part under a prefix naming a root sub-design instance contributes that instance's designator (at any depth, without saying which part), and a part on a merged peer sheet contributes the sheet's tag. `definitionErrorsMessage(lead, result)` words the refusal, or returns null. Consumers: the dialog's Errors tab and red status line (FR-066k); `canvas.js` `drawComponent`, which uses `CONFLICT_COLOR` for the body stroke and both labels when the instance's type has errors, in place of `#333` and of the selected `#4a90d9`, keeping the selected 2px width (FR-066l); `interaction.js`, which sets `canvas.title = "component definition contains errors"` while `state.hover` names such an instance and clears it otherwise; and `sim.js` `createSim().run()` (through `onRefusal`), `app.js`'s Generate C…, and the test-vector panel's run/capture, each of which checks the flattened design before starting and on a non-empty result opens `definitionErrorsDialog(message)` (`dialogs.js`, a modal with one OK) instead. One cause is one sentence ("The design cannot be run because the definition of U6 contains errors"); several are listed under "The design cannot be run because:" (FR-066m).

**The memory-device generator (FR-114/FR-114a/FR-114b/FR-114f).** A second non-placeable **upper-palette** action tile, **NEW MEM** (built beside the New GAL part tile, labeled **NEW GAL**, in `app.js`, routed through interaction's palette-click handler to an `onNewMemDevice` callback exactly as `newgal` routes to `onNewGalPart`). Its callback opens the **New memory device dialog** (`memDeviceDialog`, `dialogs.js`). The dialog's top control is a **RAM/ROM** radio (default RAM); below it a common **name** field and a **dynamic region** holding the class-specific controls, fully rebuilt whenever the radio changes (FR-114 "completely re-initializes"): for both classes an **address-bits** number field *n* (1–24) with a live "= 2ⁿ locations" readout and a **data-width** select {4,8,16,32} (default 8); for ROM only, a **content-file** row — a "Choose file…" button that opens the server-side file browser (`openFileDialog`, FR-053, reused with a custom title) and a label showing the chosen path; for **RAM** only, an **optional** persistent **save-file** row — a "Choose file…" button (save-mode `openFileDialog` with `saveExts:["bin","hex"]`, so a typed `.bin`/`.hex` is honored and a bare name gets the `.bin` default — no `.hex.bin` doubling), a **Clear** button, and a path label — plus a **"Load save file at start-up"** checkbox (FR-114g). The **name** field (FR-114a) is common (it survives a class switch); it is pre-seeded with a size-based suggestion (`suggestName`, e.g. "RAM 256×8") that keeps tracking the class/size/width until the user types into it (a `nameEdited` flag then freezes it). A class switch re-initializes the file controls (both `romFile` and the RAM `ramFile`/`ramLoad` are discarded). `gather()` returns `{ name, kind:"ram"|"rom", addressBits, locations:2**n, dataWidth, romFile?, ramFile?, ramLoad? }` (the RAM fields only when a save file is chosen); a pure `validateMemSpec(spec)` helper (testable, no DOM) gates **Create** — name non-empty, *n* in range, width in the set, a ROM file chosen for ROM, and a RAM save file (if any) ending `.bin`/`.hex`. The RAM save file is **optional** and never blocks Create. The radio, fields, name, and file selection re-run validation live. OK resolves the gathered+validated spec to `app.js`, whose `onNewMemDevice` builds the type with `memDeviceType(spec)` (below), serializes it to component YAML with `memDeviceYaml(type)` (a `mem:` block plus the explicit pinout, §7.6/FR-114f), and **persists** it through the same `createComponent` POST the GAL flow uses — now carrying the current project dir so the server writes under `<project>/components/` (FR-007a/FR-121i) — returning the parsed type, which `addCreatedPart` joins to the library + sorted upper-palette tile. A duplicate name (hence `id`) or an existing file — in the project `components/` **or** the shared library (FR-121i) — is rejected by the server (409); `createComponent` throws and `memDeviceDialog` surfaces it inline (the dialog stays open). A built-in id collision (built-ins are not in the server library) is still caught client-side before the POST. A placed device **simulates** via the built-in memory behavior (FR-114d, §6.13), and a ROM's content is loaded from its file at Run (FR-114e). The ROM picker calls `openFileDialog` with `exts:["bin","hex"]`, so the server file browser lists those (and dirs) rather than designs. Both memory-file pickers (ROM content, RAM save) are seeded at the **current project root** (FR-121h; `onNewMemDevice` reads `store.state.project.dir` at invocation, superseding the static `defaults.dataDir` seed) but may navigate anywhere on disk — data files are exempt from the project boundary (FR-121d). **Cross-session persistence (FR-114f, was deferred per FR-114b/OQ-013):** the generated metatype is now written to the component library as a `.yaml` artifact carrying its `mem:` block, so it survives reload and Refresh Types (FR-088); on load the built-in behavior binds from that serializable `mem` data (not session-only code), and a *placed* instance still also round-trips via its embedded `typeData` (FR-057).

*Generated pinout (FR-114c, `memDeviceType` in `builtins.js`).* From `{name, kind, addressBits:n, dataWidth:w, locations}` it synthesizes a `ComponentType` rendered as an ordinary IC rectangle (§6.8): **left** edge top-to-bottom = `A0…A(n-1)` (an `ADDR` pin group, FR-063) followed by `CE/`, `OE/`, and — for RAM — `WE/` (the controls trail the address run so they don't break its contiguity, FR-063a); **right** edge = `D0…D(w-1)` (a `DATA` group). Address and control pins are `in`; data pins are `bidir` for RAM and `tristate` for ROM (FR-062a). The outline mirrors the server's `resolveOutline` (§6.3) — width 4 (no top/bottom pins), height = max-edge-position + 2. The type is **not** `builtin` (so it gets a U-series refdes and the default labelled-rectangle render with pin names, §6.8), takes the free-form `name` as its display name with the derived `id` `type-<name>` (FR-066e, the same rule loaded/GAL parts use — so a duplicate name is rejected by the create endpoint), and carries a `mem:{kind,addressBits,dataWidth,locations,romFile?,ramFile?,ramLoad?}` block driving the built-in behavior (FR-114d) and round-tripping through YAML persistence (FR-114f/FR-114g, via `memDeviceYaml` in `dialogs.js`). Pure, no DOM.

*Generated behavior (FR-114d), implemented in `engine/memory.js` + `sim.js` (§6.13).* Memory is the first built-in whose behavior **reads** its input nets and keeps per-instance state, which the source-only `BEHAVIORS` signature (§6.11) can't express — so it lives in a dedicated `createMemoryCore({kind,addressBits,dataWidth})` and a `kind:"memory"` simulator entity rather than the `BEHAVIORS` registry. ROM content loading from the chosen file is implemented (FR-114e), and cross-session metatype persistence is implemented (FR-114f, via a `mem:` YAML block) — both formerly open under OQ-013.

**Sub-design instance (FR-098/098a/099).** An entry in `design.components` with `kind:"subdesign"`, `childPath`, `render`, `iface` (the last-resolved interface record, FR-099c), `x`, `y`, `rotation`, and an `X<n>` refdes — a third series beside U and A, allocated by the shared FR-011c high-water rule (`allocRefNum`, §6.6; FR-098a); a child may be embedded repeatedly as independent X-instances. It stores **no** `typeData` (supersedes FR-057 for it); its in-memory `typeData` is the synthetic interface type, recomputed on load and whenever the child changes (FR-099b). Rendering (`canvas.js`, §6.8 dispatch on `kind`): `ic` — the existing rectangle over the synthetic type (inputs left, outputs right, pins labelled by port label, `X1` + child base name upright); `connector` — a tall narrow rectangle with all interface pins ranked along **one** long edge in label order (OQ-010). Both are purely cosmetic (same interface, same connectivity, FR-099); a multi-bit interface signal appears as a **pin group** of one-bit pins (bus snaps to the group, FR-041/FR-039a). A child that fails to load renders as a **broken-link placeholder** (a red box naming the missing relative path), reported once via the message tray (FR-099a), reusing §6.8's unknown-type placeholder.

**Navigation & back-stack (FR-100/100a).** Descending into a sub-design instance (double-click, or context-menu "Open sub-design") navigates to the instance's **absolute** `childPath` directly (no longer resolved against the parent dir, since the in-memory path is already absolute); following an off-sheet connector — **double-clicking a port whose `target` is set, or its context-menu "Follow off-sheet connector"** (FR-101; a plain click just selects) — calls `fileops.followTarget(target)`, which resolves the target — a **bare sibling filename in the same folder** (FR-101) — to an absolute path against the current design's save dir (`resolveRel(dirOf(savePath), target.file)`, unchanged since a bare name simply resolves within that same directory), first prompting to save a never-saved design exactly as `descend` does (resolving the sibling name needs a directory, and back needs a file), and on success pushes the referring sheet onto the back-stack like a descent (FR-100a). (Gesture and `followTarget` implemented 2026-07-08 — FR-101b; previously specified but never wired.) Both perform a **navigation** = the existing Open flow with the FR-049a unsaved-changes guard (save or discard before the canvas is replaced). Because **back** re-opens the parent from its file, descending while the parent is unsaved first prompts to save it (FR-100a interim); declining cancels the descent. `app.js` keeps a transient `navStack` of absolute paths recording the descended chain; a breadcrumb in the chrome offers **back**, popping and re-opening the parent (itself save-or-lose). The stack is session state — not persisted, not on the undo stack.

**Connectivity (FR-094a/FR-101a).** Within one open design `buildNets` (§6.6, step 6) unions lanes of `connector` vertices whose port shares a `label` (per bit for `width>1`), so same-label ports are one net with no drawn wire. Cross-file continuation is **not** applied in single-design `buildNets` (the editor edits one sheet at a time); it is composed only when the simulator assembles the sheet graph (below), and only across the **explicit** `target` links — never by coincidental label equality between unrelated files.

**Ports as debug inputs (FR-094g) — `debugPorts` in `subdesign.js` + store/canvas/interaction/sim.** A port on the sheet being run may be clicked to drive its own net, so a design meant for embedding can be exercised without gutting its interface. Nothing new is invented: the state rides the FR-087b interactive-input mechanism (§6.10 `setLiveInput`), the drive rides the existing built-in behavior path (§6.13), and the colors are the indicator's (§6.8).
  - **Eligibility — `debugPorts(design) → Map<refdes, {bits, releasable}>`** (beside `portDirection`, one `buildNets` pass for the whole sheet rather than `effectivePortDir`'s per-port pass). A port qualifies when it has no `target` (FR-101) and its effective direction — `applyOverride(classifyPortDir|classifyPortNDir(...), inst)`, the same derivation `effectivePortDir` performs — is `in` or `bidir`, never `out`. `bits` is `1` for a `port`, `typeData.pins.length` for a `portN`. **`releasable` is `dir === "bidir"`** and selects the handler's cycle (FR-094g): three-state for a bus port that must be able to let go, two-state 0↔1 for an input port, whose net has no other driver to let go *to*. Direction thus decides both *whether* a port is clickable and *how* it cycles, from one derivation — and FR-094d's override, already the user's control over an ambiguous bidir, becomes their control over the cycle too. It is called on the **root** design (`store.design`), never on the FlatDesign, which is exactly what makes a child's ports unclickable: `flatten` prefixes them and the canvas never draws them.
  - **Publication.** `createSim.run()` computes it after a successful `buildSimulation` and hands it to `store.setSim({ ..., debugPorts })` (§6.10), so it has the sim view's lifetime: created per run, dropped whole at Stop with `inputs` and the probe target. Both readers — the renderer, every frame, and the FSM, per click — therefore consult one resolved-once map rather than re-deriving from the wiring, which the read-only rule (FR-087) makes safe.
  - **Run-time state.** The drive lives on the run-time copy in `state.sim.inputs[refdes]` as `portDrive`: an array of length `bits` whose entries are `"1"`, `"0"`, or absent/`null` for undriven. An array in both cases (length 1 for a 1-wide port) keeps one shape for the renderer, the behavior, and the handler. Nothing seeds it — an absent copy or an absent `portDrive` reads as all-undriven, which is why every run starts undriven with no reset step, and why `setSim(null)` at Stop is the whole of FR-094g's lifetime rule (§6.10).
  - **Interaction (§6.9).** The simulating-mode click already routes a hit component with an `INTERACTIONS` entry through `store.setLiveInput`. Ports now have one, so the FSM adds a guard and an argument: a port hit is interactive only if `sim.debugPorts.has(refdes)` (else it falls through to the lock message, FR-087), and the FSM resolves **which bit** was clicked before dispatching — for a `portN`, the index of the nearest pentagon center, `rotateOffset(1.85, i + 1, inst.rotation)` offset from the instance origin, matching `drawPortN`'s row layout; `0` for a 1-wide port. Handlers therefore take `(inst, hit)` rather than `(inst)`, with `hit = { bit }`; the switch handler ignores it (FR-087b's generalization). A port also yields to probe mode, which a switch does not (FR-087c): the port branch is skipped while `probeClaimsClick` holds, so the click reaches the probe below.
  - **Handler (`INTERACTIONS`, §6.11).** The `port` and `portN` entries share one function advancing `portDrive[bit]`, allocating the array on first touch: undriven → `"0"` → `"1"` → (undriven if `hit.releasable`, else back to `"0"`). As with the switch, the handler just mutates the object it is handed; it does not know it is a copy, and it does not know a port's direction either — the FSM passes `releasable` through from the map, so the direction is derived once at Run rather than per click. **0 precedes 1 by requirement, not taste** (FR-094g): a rising edge is strictly `0→1` (§6.13, FR-079), so this order is the only one that makes reaching 1 an edge, and thus the only one that can hand-clock a design through a port. Reversing it silently makes a clock port useless — the failure mode that produced the rule.
  - **Drive (§6.13).** The `port`/`portN` behaviors stop being unconditional `[]`. `step()` already resolves the effective instance (`liveInputs?.(e.refdes) ?? e.inst`) for every `kind:"builtin"` entity; its context gains `drive: src.portDrive`, and the behaviors return one contribution per driven bit — `{pin:"P", value}` for a port, `{pin:"P"+i, value}` for a portN — omitting undriven bits entirely, so `add()` never sees them and the net's driver set is unchanged from today's. The contribution is **strong**: a debug drive beats a pull-up (FR-083) and conflicts with an enabled output exactly as two switches on one net do. A 1-wide port's `P` is a `connector` vertex joined by label (FR-094a), which `buildNets` already puts in `netOfPin` (FR-094e), so the contribution lands on the labelled net with no netlist change.
  - **Render (§6.8).** `drawPort`/`drawPortN` take the sim view and pick the body fill per bit from the same table the indicator uses: white/black label for `"1"`, black/white label for `"0"`, medium gray for undriven — but **only** when `sim.debugPorts` lists the refdes; an ineligible port and a port outside a run keep today's `#fff`. `drawPortN` already fills each pentagon separately, so the per-bit case is one lookup inside its loop.
  - **What does not change.** `cgen` (§6.17) reads the design as authored, where a port drives nothing, so the generated C and FR-107 parity are untouched — the same reasoning that keeps the probe out of it (FR-087c). The vector runner (§6.16) drives ports through `stimulus` (FR-115f) and publishes no `debugPorts`, so a held run (FR-115l) offers no port clicks. `designInterface`, `flatten`, `buildNets`, the DRC (§6.21), and the save format (§7.2) all see exactly what they see now.

**Flattening for the simulator (FR-102/102a/103) — `flatten` in `subdesign.js`.** `flatten(rootDesign, loadChild, { rootPath }) → Promise<FlatDesign>` (async: children and peer sheets load through the injected `loadChild(absPath) → Promise<savedObject>`, the same `/api/v1/design/load` reader `resolveSubDesigns` uses) produces a plain simulation-only design — never rendered, never saved — that feeds the existing `buildNets`+evaluation pipeline (§6.13), and later the C generator (§6.17), unchanged. A design with no sub-design instances and no `target` links flattens to itself (identity pass), so the single-sheet path stays fast (NFR-005). (Reworked 2026-07-04; supersedes the earlier sketch of this block — mechanism made concrete: id/label prefixing, attachment-rewrite stitching, synthetic link wires, peer cycles legal.)
  - **Expansion (FR-102).** Depth-first over sub-design instances: each `X<n>` instance is replaced by a deep copy of its deserialized child's components/wires/buses/vertices with every `refdes` **and every wire/bus/vertex id** prefixed by the instance path (`X1/`, `X1/X2/`, …). Refdes prefixing keeps `refdes.pin` identity unique; id prefixing keeps copied conductors/vertices from colliding with the parent's ids (and keeps `conflictedConductors` from ever matching — hence falsely highlighting — a top-sheet conductor). Nested sub-design instances recurse with the accumulated prefix.
  - **Label namespacing (FR-102).** Copied port **labels** are prefixed the same way (`X1/CLK`): `buildNets`' label-union rule (step 6, FR-094a) then still unions same-label ports *within* one instance but never across instances or with the parent (FR-101a within the hierarchy). Hierarchical net names in conflict/indicator messages fall out of this for free.
  - **Interface stitching (attachment rewrite).** For each interface signal, the child's owning port (the first port carrying the label, matching `designInterface`) defines a target connection pin — the 1-wide port's single pin, or the portN's `Pk` for bit `k`. Every parent attachment on the instance — a `pin`/`connector` vertex with `ref === "X1"`, and a bus `groupConnections` entry with `instance === "X1"` — is rewritten in place to the prefixed target (`ref:"X1/A1", pin:<port pin>`; `gc.instance = "X1/A5"` with `bitMap` renamed to `Pk`). `buildNets`' shared-pin union (step 5) and the connector's FR-094e pin attachment (step 6) then merge the parent lane with the child's port net — no new netlist machinery, and no geometry (a FlatDesign is never drawn, so vertex positions are irrelevant).
  - **Off-sheet connectors (FR-101/103).** After embedding, follow every port `target` transitively (each `target.file` is a bare filename in the **same folder** as the referencing sheet, FR-101, so it resolves within that sheet's directory), de-duplicating loaded files by absolute path; each distinct peer sheet is merged under a per-sheet tag prefix (file base name, numeric suffix on a collision; the root sheet unprefixed) applied to refdes/ids/labels exactly as above. Each declared link then becomes a **synthetic two-node wire** between the two ports' connector vertices — the ordinary wire-lane union implements the cross-file net (FR-101a). Mutual peering (A↔B) is legal (FR-102a): de-dup bounds it.
  - **Cycles (FR-102a).** A visited-set of absolute file paths along the current expansion path detects an embed of an already-open ancestor — including via a `target` that leads back into one — and `flatten` throws; the sim run and the vector runner refuse with a message-tray report. The ADD dialog refuses via a `wouldCycle(childAbsPath, parentAbsPath, loadChild)` helper that walks the candidate child's transitive embeds (FR-097a).
  - **Consumers (§6.13/§6.16).** `createSim.run()` awaits `flatten` first and feeds the FlatDesign to `loadRomContents` + `buildSimulation`, so child ROMs preload (their `mem.romFile` paths are stored absolute, §6.14 persistence) and child built-ins (clock, POR, pulls, switches) participate; child switches/indicators have no top-sheet UI presence — their effect is electrical only. The FlatDesign **shares the root's component objects** (cloning only what flatten rewrites: wires/buses/vertices, plus shallow copies of the sub-design entries it replaces) — a cost-free choice now that interactive state no longer rides on the instances: since 2026-08-05 a top-sheet switch click writes `state.sim.inputs[refdes]` (§6.10, FR-087a), which the sim consults by refdes ahead of `e.inst`, so top-sheet clicks stay live whether the FlatDesign shares the root's component objects or copies them. (Before that rework the sharing was load-bearing: the click mutated the retained instance, so a copy would have made a hierarchical design's switches dead.) Vector runs flatten at the caller: the panel's Run/Capture (`dialogs.js`) flatten before `loadRomContents` + `runVectors`/`captureVectors`, keeping the runner itself synchronous and design-agnostic; the runner refuses a **hidden clock** — a clock generator whose refdes is hierarchical (inside a child/peer) — since scripted-clock mode (FR-115e) drives clocks by top-sheet columns only. The FR-107 parity harness flattens its slow leg the same way (cgen milestone), so hierarchical parity pairs depend on this. `SUBUNIT_PKG_RE` (§6.13, and its `cgen.js` twin) becomes hierarchical-prefix-tolerant — the package key is the full prefixed stem (`X1/U3`), so a child's subunits group within their own instance and never across instances.
- **Loading (FR-098/099a):** on opening a design, `fileops` (`loadIntoStore`) converts each sub-design's stored **relative** `childPath` to **absolute** against the opened file's directory — and likewise absolutizes relative **mem data paths** (`typeData.mem.romFile`/`ramFile`) via `absolutizeDataPaths` (FR-121g, §6.19/§7.4) — then `resolveSubDesigns` loads each child (by its now-absolute path) far enough to resolve the interface for rendering; failures yield broken-link placeholders, never aborting the open. A child reference that resolves **outside the project directory** (a legacy design, FR-121d) still loads and renders normally but is reported once per offending path via the message tray (FR-074); after any successful load the containing-folder rule may switch the current project (§3.1 A10, §6.19). After load the model holds absolute paths. Deep child contents load lazily — only `flatten` (at Run) needs them. As its final step `loadIntoStore` invokes an `onLoaded` callback (wired in `app.js` to `interaction.fitToScreen`, FR-022a) so every completed load — Open and hierarchy navigation alike — frames the design in the viewport; the callback runs after `replaceDesign`, once the new geometry exists.
- **Child-sheet path resolution (FR-098/FR-121g):** `loadSheet` — the one place
  `flatten` reads a child design — converts that sheet's stored **relative**
  paths against the **child's own** directory: each nested sub-design's
  `childPath`, and its mem data paths (`typeData.mem.romFile`/`ramFile`) via the
  same `absolutizeDataPaths` (§6.19). Both conversions belong here because
  nothing else performs them for a child: `loadChild` is `api.loadDesign`, which
  returns the file verbatim, and `fileops`' `loadIntoStore` only ever sees the
  **root** design. The data-path half was missing until 2026-09-21, and the
  consequence was total rather than subtle — a child's ROM reached the run-time
  loader still relative, the server refused it ("path must be a non-empty
  absolute path"), `loadRomContents` reported and skipped it (FR-114e's
  non-fatal rule), and the device read U, so an embedded CPU fetched U
  instructions forever. Resolving against the child's directory, not the root's,
  is what FR-121g means by relative-to-its-own-design: a child one directory down
  names its ROM relative to itself.
- **Interface-pin aliases (FR-087c).** `flatten` carries a `pinAliases` map on the
  FlatDesign: `<X-refdes>.<interface pin>` → `<flat refdes>.<pin>`, filled from the
  same `stitchMap` that rewrites the attachments, for every embedded instance at
  every depth. It exists because flatten **removes** the instance — `X1` is not a
  component of the flat design — while the probe (FR-087c, §6.13) hit-tests the
  *schematic*, where `X1` is exactly what the user clicked. Without the map
  `valueOfPin("X1","FTAB")` finds no such pin and returns its no-net default, `Z`;
  every interface pin of every sub-design therefore read Z, including pins visibly
  wired to a pull-up, while the simulation itself was correct — the parent's wire
  had been stitched to the child port and carried the right value all along.
  `buildSimulation` applies the map once at build, after `netOfPin` is populated
  and only for keys it does not already hold, so an alias can add a reading but
  never shadow a real pin's own net. The map is simulation-only, like the
  FlatDesign: never saved (§7.2), never exported (§6.18). (Added 2026-08-15; the
  code had never implemented FR-087c's "an embedded sub-design instance shows the
  values of its **interface pins**", and nothing caught it because the electrical
  result was right and only the readout was wrong.)
- **Stale-attachment rewrite (FR-099b):** a child's ports may have been renamed
  since the parent was saved, so once `resolveSubDesigns` has replaced an
  instance's synthetic `typeData` it sweeps the parent for attachments naming
  interface pins that no longer exist, in the **two** places a `(refdes, pin)`
  reference can live (the same two `repairStructure` checks, §7.4): a
  `pin`/`connector` **vertex** becomes a `free` vertex, keeping its last-known
  point (`ref`/`pin` deleted); a bus **`groupConnections` entry** whose `bitMap`
  names any missing pin is dropped **whole** — never per-bit, which would
  silently change the bus's topology — leaving the bus and its endpoint vertex
  dangling. Each is reported to the tray (FR-074). This sweep must live *here*
  rather than in `repairStructure`, which runs before the interface exists and
  therefore exempts sub-designs (`hasPin` returns true for them); the
  group-connection half was missing until 2026-08-10, and because
  `busGroupBrace` (§6.6) resolves every `bitMap` pin on **every frame**, a
  renamed multi-bit child port threw in the render loop and killed the
  application — the failure mode §7.4's drop-and-report rule exists to prevent.
- **Interface-change re-route (FR-099c):** each instance carries `iface` — the `designInterface` array it was placed/last saved with (`addSubDesignInstance` sets it; §7.2 persists it; the comparison record FR-099c allows, never used for rendering or simulation). `resolveSubDesigns` deep-compares the freshly resolved interface against it: on a difference it updates `iface`, reports the instance, and returns the changed refdes list (`{ changed }`). `loadIntoStore` then calls `rerouteAttachedConductors(design, changed)` (`engine/router.js`): for every **simple** conductor — a two-point path whose ends are both `node` refs and which passes through no junction vertex — attached to a changed instance, propose a fresh route between the endpoints' derived world positions and replace the interior points, keeping the endpoint node refs; a null route keeps the old bends. It returns `{ wires, buses }` so the tray line can name both. **Wires** attach through an endpoint `pin`/`connector` vertex, and their router endpoints come from the pins' rotated sides, as interaction's `routerEndpoint` does. **Buses** attach through a `groupConnection` naming the instance (FR-042); the endpoint vertex is a plain `free` vertex, so the binding — not the vertex — is what identifies the attachment, and the router endpoint is `busGroupBrace(inst, gc.bitMap).apex` plus that brace's `out` normal (the apex escape, §6.9a), recomputed from the **new** interface. Because that apex has moved, the endpoint vertex is **re-seated** on it, and re-seated even when the route comes back null: the brace is redrawn from the claimed pins every frame (FR-042a), so a vertex left behind draws the bus detached from its own connection indicator. Re-seating writes `v.x`/`v.y` only; `groupConnections` is untouched. Bindings whose pins did not survive were already dropped above, so every binding reached here still resolves. (Buses added 2026-09-20; the function was `rerouteAttachedWires`.) Runs before `store.replaceDesign`, so like the FR-099b dangling rewrite it is load-time normalization — no command, no undo, no dirty mark. An instance with no stored `iface` (a pre-FR-099c file) skips the comparison and gains the field at the next save.
- **Persistence:** no Go change is needed — the server already stores designs as an opaque `json.RawMessage` (§6.5), so the new instance fields (`kind`/`childPath`/`render`/`iface`/`label`/`portDir`/`dirOverride`/`width`/`target`), the design-level `defaultRender`, and the `connector` vertex kind round-trip untouched (`iface` is additive-optional like `defaultRender`/`target` were — no `formatVersion` bump). Only the client model (`model/design.js`, `model/persist.js`) is typed; `persist.js`'s structural sanity pass (§7.4) validates a `connector` vertex's `ref`/`pin` exactly as it does a `pin` vertex. The in-memory `childPath` is absolute (FR-098); **`fileops.save` relativizes** each sub-design's `childPath` against the chosen save dir just before writing — and, by the same absolute-in-memory / relative-on-disk rule, each **in-project** mem data path via `relativizeDataPaths` (FR-121g, copy-on-write like the portDir stamping, so the live model keeps its absolute paths) — and **`loadIntoStore` absolutizes** on open — so the on-disk file stays relative/portable while the live model is absolute. `serializeDesign` itself round-trips `childPath` verbatim (a backup snapshot, §7.4, thus stores the absolute path, correct for same-session recovery). Child files are read through the existing `/api/v1/design/load` with client-resolved absolute paths.
- **Dependencies:** `model/design.js`, `model/netlist.js`, `api.js`, store, `chrome/dialogs.js`, `engine/canvas.js`, `engine/sim.js`.

### 6.15 JS: clipboard — copy & paste (`web/js/model/clipboard.js` + interaction/canvas/chrome)

- **Purpose:** duplicate a sub-circuit (components + their interior wiring) within a design. Implements requirements §3.5a (FR-111–FR-113).
- **Satisfies:** FR-111, FR-112, FR-112a, FR-113; extends FR-004a (Edit menu), FR-016a (selection), FR-024 (undo).

**The fragment (FR-111).** A new pure module `model/clipboard.js` defines a self-contained, plain-data **fragment** `{ components, wires, buses, vertices }` — deep clones detached from any live design. `extractFragment(design, refdeses) → fragment` collects:
  - the **components**: the selected components, each expanded to its whole subunit package via `packageSiblings` (§6.6, FR-018b), de-duplicated;
  - the **interior conductors**: every wire/bus network all of whose component connections are to copied components (the FR-018c interior test). This reuses the union-find network walk already written for `rigidWiring` (§6.6); a sibling helper `interiorConductors(design, refdesSet) → { wires, buses }` returns the whole conductors (not just their bends), and a network with any connection to a non-copied component, or no component connection at all, is excluded;
  - the **vertices** those conductors reference (pin/connector vertices keyed by `ref`+`pin`; junction/free vertices with their coordinates).
  Bus `groupConnections` and `bitNames` (§7.2) ride along inside the cloned buses. Copy performs no design mutation, so it is **not** a command and creates no undo entry; it just stores the fragment in the session clipboard (below).

**Pasting the fragment (FR-112).** `pasteFragment(design, fragment, dx, dy) → { components, wires, buses }` instantiates the fragment into `design`:
  - **Refdes remap.** Group fragment components by physical package: a subunit package (shared `U<n>` stem) gets **one** new U-number (via the FR-011c high-water allocator `allocRefNum`, §6.6) with its sibling letters preserved (`U7A…`); a single IC gets a new `U<n>`; a built-in gets a new `A-<n>`; a text note a new `N-<n>`; a sub-design instance a new `X<n>`. Build an `oldRefdes → newRefdes` map and rewrite each component's `refdes` (and its derived per-pin vertex `ref`).
  - **Id remap.** Allocate fresh `v…/w…/b…` ids from the design counters; rewrite every path `node.v`, each bus `groupConnections[].vertex`/`.instance`, and junction/free vertex ids through `old→new` maps.
  - **Translate.** Add `(dx,dy)` (whole grid units) to every component `x/y`, every junction/free vertex `x/y`, and every bend. Pin/connector vertices need no shift — their position is derived from the (already-translated) instance (§7.1a).
  - **Port labels (FR-112).** A pasted port whose `label === oldRefdes` (the default, §6.14) is reset to its `newRefdes`; a custom label is kept verbatim.
  - **RAM save files (FR-112a/FR-114h).** A pasted component whose `typeData.mem` is a RAM with a `ramFile` gets a **fresh** path from `derivedRamFile(path, newRefdes, taken)` — the same helper placement uses, imported from `model/design.js` (§6.6) rather than duplicated here, so the two application points of FR-114h cannot drift apart. `taken` starts as `takenRamFiles(design)` and grows as the paste assigns them, so one paste of several RAMs cannot collide with itself. `ramLoad` is untouched, and `romFile` is never rewritten (FR-114e content is shared by design). The rewrites ride back out on the return value as `ramFiles: [{ refdes, from, to }]`.
  Per-instance `typeData`, `overrides`, and `switchState` otherwise clone verbatim (FR-057/FR-058/FR-071c). The pasted objects are returned so the caller can select them.

  The **command** `pasteFragmentCmd(fragment, dx, dy)` (§6.10) is snapshot-based — it touches `components/wires/buses/vertices` plus the id counters, exactly the `snapshotConnectivity` set — so it reuses the existing `snapshotCommand` machinery. Capture on first apply, restore on revert — but redo does **not** re-run `pasteFragment`: the FR-011c refdes counters are monotonic and are not restored by the snapshot, so a re-run would allocate *different* designators and break any later redone command that names the first-apply refdeses. The first apply therefore captures everything it appended (components, wires, buses, vertices, and the post-paste id counters) and redo replays that verbatim — which also makes the FR-112a save-file derivation stable across undo/redo, since the derived paths are part of what is replayed. It exposes the created components' refdeses (captured on apply) so the FSM can set the post-paste selection, and the FR-114h rewrites (`ramRenames`) so it can report them. `placeComponent` (§6.10) exposes `ramRenames` the same way, from the derivation `addInstance` performed, and `interaction.js` reports both through one helper — the tray line is the user's only notice that the file is not the one named on the type.

**Paste-at-cursor FSM (FR-113).** `interaction.js` (§6.9) gains a `paste` placement mode paralleling `place`: `startPaste()` checks the clipboard is non-empty and not simulating (FR-087), sets `tool === "paste"`, and arms a floating ghost. `mousemove` computes `(dx,dy)` so the fragment's anchor — the grid-snapped top-left of its components' bounding box — tracks the cursor grid point, and calls a new renderer hook `renderer.setGhost(fragment, dx, dy)`. A left-click commits `store.dispatch(pasteFragmentCmd(fragment, dx, dy))`, selects the created components, clears the ghost, and returns to select-tool (one-shot, FR-010); any `cmd.ramRenames` the paste produced are then reported to the message tray (FR-074/FR-112a) — one line naming the instance and its new file, or a count when a single paste freshened several. Escape or any `setTool` clears the ghost and cancels (no mutation). The **ghost** is a new translucent-draw path in `canvas.js` (§6.8): with `ctx.globalAlpha` lowered it draws the fragment's components through the existing `drawComponent` (offset by `dx,dy`) and its conductors as plain polylines — read-only, never hit-tested, drawn above the design and below the marquee.

**Session clipboard & chrome wiring.** The clipboard is a single module-level fragment variable owned by `interaction.js` (session-scoped, not persisted, not on the undo stack, surviving New/Open — FR-111). `initInteraction` returns `copySelection()` and `startPaste()` alongside `setTool`/`zoomBy`. The keydown handler (§6.9) adds Ctrl/Cmd+C → `copySelection()` and Ctrl/Cmd+V → `startPaste()` (both gated by the simulation lock for paste; copy is always allowed). The **Edit menu** (`toolbar.js`, §6.11/FR-004a) gains **Copy** and **Paste** items invoking the same two entry points; `refresh()` disables Paste when the clipboard is empty or simulating and Copy when the selection has no components.
- **Dependencies:** `model/design.js` (`packageSiblings`, `nextRefNum`, union-find network walk), `store.js`, `commands.js` (`snapshotCommand`), `engine/canvas.js`, `engine/interaction.js`, `chrome/toolbar.js`.

---

### 6.16 JS: test vectors (`web/js/engine/vectors.js` + `chrome/dialogs.js`/`toolbar.js`/`app.js`)

- **Purpose:** author and run a table of input patterns + expected outputs against the slow simulator — combinational rows independently (FR-115c), sequential (clocked) rows in order with scripted clocks (FR-115e). Implements requirements §3.19a in full.
- **Satisfies:** FR-115, FR-115a, FR-115b, FR-115c, FR-115d, FR-115e (sequential), FR-115f (port binding), FR-094f (clock-source ports), FR-115i (bidirectional bus columns), FR-115j (duplicate row), FR-115k (grouped hex cells), FR-115l (run through the selected row and hold), FR-115m (the panel edits an associated `.tv` document), FR-115o (cycling cell buttons), FR-115p (inactive-level input defaults), FR-115q (one sticky header row); extends FR-004a (new **Tools** menu, named **Simulate** until FR-124h). The panel's **tab** (FR-123), the area's **height**, and its draggable top edge (FR-115n) are §6.16a, which owns those rules for every docked tab. (FR-115g, the interim clocked-design guard, is superseded and removed.)

**Pure runner & file model (`engine/vectors.js`, DOM-free, unit-tested in `vectors.test.js`).** A new module, deliberately free of any DOM so it tests like `validateMemSpec`/`memDeviceSpec`:
  - `deriveColumns(design) → { inputs, outputs, io, warnings }`. Enumerates `design.components` (the same iteration the simulator uses, §6.13) filtered by `typeData.renderType`: `"switch"` → one **input** column `{ refdes, pin:"OUT", label }`; `"indicator"` → one **output** column `{ refdes, pin:"IN", label }`; `"indicator8"` → eight output columns `{ refdes, pin:"D0".."D7", label }`; `"hexdisplay"` (FR-071j) → the same eight output columns off its own `D0`–`D7` pins; and **ports** (`"port"`/`"portN"`, FR-115f) by their **effective direction** (`effectivePortDir`, §6.14, FR-094c/FR-094d): an effective-`in` port → input column(s), an effective-`out` port → output column(s), an effective-`bidir` port → a **bidirectional column** `{ refdes, pin, label, io:true }` collected into a third **`io`** group (FR-115i, superseding the former skip-with-warning; a 1-wide port yields one io column, a `portN` N per-bit io columns). A 1-wide port contributes one column `{ refdes, pin:"P", label }`; a `portN` of width N expands to **N one-bit columns** `{ refdes, pin:"P"+i, label:label+i }` (uniform per-bit, no whole-bus column). A port column is thus identified by the port's **own** `(refdes, pin)` — the natural, stable identity (FR-115f). `label` is the instance's display label (FR-011b) falling back to `refdes`; columns are sorted by refdes (numeric-aware, then pin) for stable order — port-derived columns **coexist** with any switch/indicator columns. `"clock"` (FR-115e) → one **input** column `{ refdes, pin:"OUT", label, kind:"clock" }` whose cells take `0`/`1`/`C`; `kind` is a live-only marker (the dialog's cell options and `validateVectors`' `C` legality key off it) and is **not** persisted in the `.tv` file — reconciliation stays pure `(refdes,pin)`. A **clock-source port** (FR-094f) takes the *same* marker: in the port branch, an input-bucket 1-wide port satisfying `isClockPort` (§6.14) is pushed as `{ refdes, pin:"P", label, kind:"clock" }` instead of a plain input column. Because `kind` is live-only, **the `.tv` format does not change and no `formatVersion` bump is needed** (§7.7): an existing file's column list and column order are untouched by marking a port, and only the cell alphabet of that one column widens from `0`/`1` to `0`/`1`/`C`. `isClock` set where it cannot be honored — on a `portN`, or on a port whose effective direction is not `in` — is **ignored with a non-fatal warning** into `cols.warnings` (FR-094f), surfacing in the panel's notice line beside the FR-115a reconciliation warnings.
  - `runVectors(design, doc, { romContent, through }) → { rows:[{ cells:[{pass, actual}], pass }], passed, total, sim, through }`. Branches on `isStateful(design)` (below). **`through`** (FR-115l) is the 0-based index of the last row to run, clamped to the table and defaulting to the last row — so a plain Run is just `through` omitted, and the two actions share one code path. Only rows `0..through` are run and scored (`total` counts the rows *run*, not the table's length; the panel reads the table length itself for the "held at row X of Y" summary). **`sim`** is the retained simulation the run ended on — the combinational path's last per-row sim, or the sequential path's single long-lived one — whose net values are exactly the held row's post-sample state; the panel publishes it via `store.setSim` (§6.10) so the canvas draws it. Retaining it is only *not discarding* what the run already built: the throwaway clone is still never written back (FR-115c). **Combinational** (FR-115c), for each row independently: `structuredClone(design)`; for each input column drive it by the row's symbol (`"0"`/`"1"`) — a **switch** column sets that instance's `switchState`, a **port** column appends `{ refdes, pin, value }` (`V0`/`V1`) to a per-row **stimulus** list (FR-115f) — then `buildSimulation(clone, { romContent, stimulus })` (§6.13, the stimulus strong-drives each bound input-port net), drive the **settle loop** — `step()` until `!lastStepChanged()` or `SETTLE_BOUND` (10,000) units, the same bound and quiescence test as `settle()` in `sim.js` (FR-085) — and read each output via `sim.valueOfPin(refdes, pin)` (a port output reads straight off its own net, FR-094e). Compare per FR-115c: `H`↔`V1`, `L`↔`V0`, `X` passes always; `VU`/`VZ` never match. Each **io** column (FR-115i) is handled per row by its cell: `0`/`1` appends `{refdes,pin,value}` to the stimulus list (drive, like a port input); `H`/`L`/`X` contributes no stimulus and, for `H`/`L`, is read via `valueOfPin` and scored (release/observe) — drive iff the cell is `0`/`1`. The clone makes the run side-effect-free (FR-115c): the live `store.design` is never mutated, dirtied, or pushed to undo.
  - **Sequential path (FR-115e).** One `structuredClone(design)` and one `buildSimulation(clone, { romContent, scriptedClocks: true, stimulus: [] })` for the whole run; rows share the instance so register/net state persists. `runSequentialPass` takes a **`limit`** (the `through` row, FR-115l) and stops after that row's `onRow` callback, leaving the sim at that row's post-pulse state; it returns the sim so `runVectors` can hand it back. Because the pass always starts at the preamble, a hold is reproducible and independent of any earlier hold — there is no resume path to keep consistent. The runner owns the clock and reset nets via `sim.setStimulus(...)` (§6.13). **Clocks are addressed by column, not by component (FR-094f).** `runSequentialPass` takes its clock list from `inputs.filter(c => c.kind === "clock")` and drives each entry at its **own `(refdes, col.pin)`** — `"OUT"` for a generator, `"P"` for a clock-source port — rather than scanning the clone for `renderType === "clock"` and hardcoding `"OUT"`. This is the single generalization the whole feature turns on: `setStimulus` is already keyed by `(refdes, pin)` and a port's net is drivable by FR-094e, so one code path serves both kinds and every phase below (preamble, per-row level, pulse) is written once. Correspondingly the per-row pulse set is keyed by **`refdes.pin`**, not by refdes alone — the previous refdes-only set was safe only because every clock's pin was literally `"OUT"`. **Power-on preamble:** stimulus asserts every reset built-in (`R`=`V1`, `/R`=`V0` — two entries per instance) with all clocks at `V0`; settle; then `max(cycles)` scripted pulses (all clocks high, settle; low, settle), each reset instance switching to released (`R`=`V0`, `/R`=`V1`) once its own `cycles` (via `effectiveProps`-equivalent resolution, FR-020b) worth of pulses have elapsed; final settle. **Per row, in order:** set switch columns on the clone's instances (`switchState`, read live each step), rebuild the stimulus — ports per cell, resets released, each clock at its cell's level (`C` counts as low) — `setStimulus`, settle; if any clock cell is `C`, drive those clocks `V1`, settle, back to `V0`, settle (one shared pulse, FR-115e); then read and score outputs exactly as the combinational path. Every settle phase uses the same `SETTLE_BOUND` loop.
  - `captureVectors(design, { inputs, outputs, io }, rowsIn, { romContent }) → { out, io }` cell tables. Whole-table capture used by the dialog's Capture button: combinational designs capture each row independently (as `captureRow`); sequential designs run the same ordered pass as `runVectors` — preamble, then each row's inputs and pulses — recording each row's settled outputs in sequence (FR-115e). For **io** columns (FR-115i), Capture fills each **release** cell (`H`/`L`/`X`) with the settled value (`H`/`L`, `X` for U/Z) and preserves **drive** cells (`0`/`1`).
  - `captureRow(design, rowInputs, { romContent }) → outSymbols[]`. Same drive + settle (switches, port stimulus, and io drive cells alike), mapping each settled output to `H`/`L`, or `X` when `VU`/`VZ` — and, for an io column (FR-115i), filling a release cell while leaving a drive cell (`0`/`1`) as authored.
  - `validateVectors(doc) → { ok, errors }`. Pure gate over **one doc-shaped argument** — `{ inputs, outputs, io, rows }`, destructured, with no second parameter: legal cell symbols (`0`/`1` in input cells, with `C` additionally legal **only** in a `kind:"clock"` column, FR-115e; `H`/`L`/`X` in output cells; `0`/`1`/`H`/`L`/`X` in **io** cells, FR-115i) and row arity vs column count (inputs + outputs + io). Errors only — it raises no warnings. Because the `kind` markers it reads are live-only (never in the file, §7.7), the caller must build its `doc` from the **design-derived** columns rather than the file's: the panel passes `{ inputs: columns.inputs, outputs: columns.outputs, io: columns.io, rows }` (`dialogs.js` `runThrough`). Validating a freshly deserialized file's own columns instead would reject every legal `C` cell, the file having no `kind` to carry. (Corrected 2026-08-01: this bullet previously specified a two-argument `(doc, columns)` form returning `{ ok, warnings, errors }` and folded the FR-115a reconciliation into it. The implementation has always been the single-argument gate above, with reconciliation living in its own function — see the next bullet; the code was right and this text was stale.)
  - **Active-low input columns and the inactive-level default (FR-115p), pure and DOM-free.** A cell the application manufactures for an input column must hold the level that leaves the signal **inactive**, and "active-low" is read off the column's *name*. Three exports, applied in exactly one place each (FR-109):
    - `isActiveLowName(name) → boolean` — the whole rule: a non-empty string that **begins or ends with `/`** (the `/R` and `CS/` conventions of FR-071b/FR-122). A slash anywhere else does not count; `/BOTH/` does. This is the only place the string is inspected.
    - `deriveColumns` **stamps** the answer: every **input** column it emits carries `activeLow: true` when `isActiveLowName` accepts the column's **instance base label** — `base` for a `portN` bit (the instance's own label, so a trailing slash is not hidden by the appended bit index, FR-115p), `label` otherwise. Like `kind`, `base`, and `bit`, the stamp is **live-only**: `serializeVectors` picks `refdes`/`pin`/`label` alone, so it never reaches the `.tv` file and forces no `formatVersion` bump (§7.7). Stamping the *derived* answer, rather than re-testing the string at each use, is what lets a consumer that has no design — `tv2txt`, reading a compiled program's `--columns` dump (§6.17 M2) — obtain the identical answer from a baked flag instead of re-deriving it from a per-bit label it cannot invert.
    - `defaultInputCell(col) → "0"|"1"|"C"` — the single answer to "what does a fresh input cell hold": `"C"` for a `kind:"clock"` column (FR-115e, unchanged and unconditional — a clock's name never overrides it), else `"1"` when `col.activeLow`, else `"0"`. `emptyRow` and `reconcileVectors` both call it; nothing else manufactures an input cell. Output and io defaults are untouched (`"X"`).
  - `reconcileVectors(fileDoc, columns) → { rows, warnings }`. The **FR-115a reconciliation**, deliberately separate from the validity gate above: it aligns a loaded file to the design's current columns by `(refdes,pin)`, returning rows in **`columns` order** — each cell pulled from the file where that column still matches, and defaulted otherwise (`defaultInputCell(col)` for inputs — `"C"` for a clock column, `"1"` for an active-low one, `"0"` otherwise, matching `emptyRow` cell for cell; `"X"` for outputs and io). The **one** observable change FR-115p makes to existing files lands here: a column a file omits now reconciles in at `1` when its column is active-low (it reconciled in at `0` before). Files themselves are unchanged — every cell a file records is still taken verbatim. A column on only one side is a **non-fatal warning**, one per direction of mismatch (in the file but not the design, and vice versa), so a file whose design has since gained or lost a switch still loads, carrying over the rows that align. Splitting it from `validateVectors` is what lets the same alignment serve the panel's Load, the parity harness, and `tv2txt` (§6.17 M2) without dragging the panel's cell-symbol rules along.
  - **Bit groups and hex text (FR-115k), pure and DOM-free.** `deriveColumns` marks every multi-bit column with two **live-only** fields — `base` (the instance's display label) and `bit` (the index) — alongside `kind`; `serializeVectors` picks `refdes`/`pin`/`label` only, so neither reaches the `.tv` file. `bitGroups(cols) → [{ refdes, base, start, width }]` scans one sorted bucket for runs of ≥ 2 columns sharing a refdes with bits `0..w-1` (contiguous because `refdesCompare` is numeric-aware on the pin); `base` is taken from the instance, **never** by stripping digits off a label — `notL4C381`'s port labeled `S0-2` produces bit labels `S0-20…S0-27`, which no suffix rule can undo. `groupToHex(cells, kind, forceRole) → { role, text } | null` renders one group's cells MSB-first (`null` = no hex form: a digit mixing `X` with `H`/`L`, or an io group mixing drive and release cells); `groupRole(cells)` classifies an io group as `drive`/`expect`/`ignore`/`null`, and the optional `forceRole` reads a group in a role the caller already holds where the cells alone are ambiguous — an **all-`X`** group classifies as *ignore*, but a cell sitting in the *expect* role means "expect nothing of any bit" and must show `XX` rather than an empty field (the override applies only when the cells accept the role); `groupFromHex(text, { kind, width, role }) → { cells } | { error }` parses back, zero-extending short text, allowing `X` digits where the kind/role permits, and rejecting a value wider than the group; `groupActualHex(actuals)` formats a failing group's settled values, a digit with any `U`/`Z` bit shown as `?` (FR-115d); `groupDigits(width)` is ⌈w/4⌉. Cells stay one symbol per bit throughout — hex is display and entry only, so `runVectors`, `captureVectors`, `validateVectors`, the `.tv` format (§7.7), and the C generator's baked column tables (§6.17/FR-117) are all untouched.
  - `emptyRow(columns) → row` (a fresh row sized to the columns: each input cell `defaultInputCell(col)` — `C` for a clock column, `1` for an active-low column, `0` otherwise, FR-115p — outputs and io `X`) and `cloneRow(row) → row` — an **independent deep copy** of one row (`in`/`io`/`out` copied element-wise, a missing array becoming empty). `cloneRow` is the pure half of the panel's **+Dup** button (FR-115j) and lives here, beside `emptyRow`, so row construction stays in one DOM-free, unit-tested place.
  - File model: `FORMAT_VERSION` (**3** — v2 marked the `C` input symbol, FR-115e; **v3** adds the `io` column array and per-row `io` cell array, FR-115i; the v1→v2 migration is the identity, and v2→v3 adds empty `io:[]` to the column set and to each row), `serializeVectors(doc)`, `deserializeVectors(obj)` with a `migrate()` chain mirroring `model/persist.js` (§7.4); shape per §7.7. ROM content is loaded once before a run via `loadRomContents(design)` reused from `sim.js` (FR-114e), so ROM-backed combinational logic resolves.
  - `clockSources(design) → [{ refdes, pin }]` (**replaces `hasClockGenerators`**, FR-094f) enumerates the design's **scripted clock sources** in one place: every component whose `typeData.renderType` is `"clock"` as `(refdes, "OUT")`, plus every port satisfying `isClockPort` (§6.14) as `(refdes, "P")`. It is the one answer to "what does a vector run drive as a clock", and the three consumers read it: `deriveColumns`' `kind:"clock"` marking, the panel's `0`/`1`/`C` cell options and sequential-mode notice, and `refuseHiddenClocks`, which throws when any source's refdes contains `/` — a clock inside a flattened child or peer sheet, unreachable from a top-sheet column (FR-115e hierarchy). A marked port inside a child is caught by the same rule, from the same list, with no second scan. `hasClockGenerators` is **removed** rather than kept alongside — a second, narrower predicate is exactly how a clock-source port would get silently dropped from one of the three, and no consumer wants "generators only": the `C`-pulse columns and the preamble apply to a marked port identically (FR-094f), which is the point of the feature.
  - `isStateful(design) → boolean` (generalized for FR-079d, then FR-094f). True when the design carries any persistent state that must survive from one vector row to the next: `clockSources(design)` is non-empty **or** any component's behavior declares a transparent latch (a `.L` output, FR-079d). It selects the **ordered/persistent** run path (FR-115e) in `runVectors`/`captureVectors` — so a latch's hold spans rows even in a clock-less design, and so a design clocked only through a marked port runs its rows in order at all. Both helpers are pure, DOM-free design scans — deliberately not `buildSimulation(...).hasClocks()`, which would compile every behavior to answer a yes/no question, and which in any case answers a *different* question now: `sim.hasClocks()` counts clock **generators** (free-running waveform sources) and correctly ignores a marked port, keeping the interactive simulator combinational per FR-094f. The latch test reads each in-use `typeData.behavior` for a `.L`-suffixed output (cheap string/compiled-shape check). (The original clock scan was introduced for the FR-115g guard, now superseded.)

**Panel (`chrome/dialogs.js` `testVectorsPanel({ store, dataDir })`).** A **modeless tab of the docked panel area** (FR-115b/FR-123, reworked 2026-07-02 from the former `.dialog-overlay` modal so the schematic stays visible while authoring; made a tab 2026-08-02, superseding the standalone panel that stacked with the Console). It mounts into `#vec-panel`, which now sits inside `#dock`'s `.dock-body` (§6.16a) rather than directly in `#canvas-area`; opening reveals the area and shrinks the canvas box, which the `canvas.js` `ResizeObserver` refits automatically at the unchanged viewport — content keeps its scale/aspect, only the visible extent shrinks (§6.13) — and closing the last open tab hides the area so the canvas grows back. The area's **height** is not a fixed third: it is a session fraction of the canvas area owned by the dock layout (§6.16a, FR-115n), which reads the same `store.state.vectorPanelOpen` flag the panel sets and needs nothing from the panel itself; a third is only its initial value. It exposes `open()`/`requestClose()`/`isOpen()`/`isDirty()`/`releaseHold()` (FR-115l) — `requestClose()` is the guarded close, **renamed** from `close()` on 2026-08-02 (the menu no longer toggles, so the dock's tab ✕ and `menuInvoke` are its only callers and one name suffices), and it is what the dock calls for a tab ✕ or the menu's close, so the FR-115m guard stays inside the panel; `isDirty()` feeds the page-unload warning (FR-049a). It binds **no** Escape-to-close (Escape remains a canvas gesture). It sets **no** `hidden` on `#vec-panel`: the **dock** owns host visibility (§6.16a), because an open-but-not-frontmost tab must be hidden while `vectorPanelOpen` stays set, and two owners of one `hidden` attribute would race through the subscriber list. `open()` builds into the host and `requestClose()` still `replaceChildren()`s it — a real close drops the DOM, which is exactly what distinguishes it from being hidden behind another tab. Its header keeps the `.tv` file name and modified `*` (FR-115m) but **no longer carries a ✕**: the close control is the tab's (FR-123). Being **hidden** (another tab frontmost) is not closing — the host keeps its DOM and the panel keeps its rows, results, selection, association, and held run (FR-123); the panel has no hidden/shown hook and needs none. While open it sets `store.state.vectorPanelOpen`, which since 2026-08-02 no longer locks the design (FR-115h) and now serves only the tab bookkeeping (§6.16a) and the surviving mutual exclusion with the interactive simulator (see toolbar/store wiring below); the design being editable underneath is what makes **Live columns**, below, necessary. It renders an HTML `<table>` whose header comes from `deriveColumns(store.design)` — which includes the design's port columns (FR-115f) and bidirectional (io) columns (FR-115i) directly, so the panel and runner operate on `store.design` itself (no wrapper); any `warnings` it returns (FR-115a reconciliation mismatches — the former bidir-port skip warning is gone now that bidir ports bind as io columns, FR-115i) show in the notice line — and whose body is rows of cell controls (**cycling buttons** for input/clock/output cells, FR-115o; `<select>` for io cells; `<input>` for hex group cells) that **write straight through** to the `rows` model on each edit. There is no `gather()` pass and no 2-D ref array: a control's handler assigns `cells[ci]` and calls `touch()`, so the model is never stale and a re-render can rebuild the body from `rows` alone. (Corrected 2026-08-01: this paragraph previously described a `gather()` read-back modeled on the GAL pin rows; the panel has always written through, and FR-115o's mixed control kinds make write-through the only sane shape.) Buttons: **+ Row** (append a blank `emptyRow`) and **+Dup** (append `cloneRow(rows[rows.length-1])` — a copy of the highest-numbered row, falling back to `emptyRow` on an empty table, FR-115j), both clearing stale results like any cell edit; row removal is a per-row **✕** button in the table's trailing column (not a global "− Row"); **Run** → `runVectors` then paint each output cell — and each io **release** cell (FR-115i) — green/red (a failing cell shows its `actual`) and write an "N of M rows passed" summary line (FR-115d); **Run to Row** → the same with `through` set to the selected row, holding its state on the schematic (FR-115l, below); **Stop** → release the hold, enabled only while holding (FR-115l); **Capture** → `captureVectors` filling every row's expected cells (ordered pass for a sequential design, FR-115e); **sequential mode** (FR-115e): when `clockSources(store.design)` is non-empty, a clock column's cell cycles `0`→`1`→`C` (per its `kind:"clock"` marker, whether the column came from a generator or a marked port, FR-094f) and defaults to `C`, and a persistent notice line (`vec-mode`) states that rows run in order, state persists, and `C` pulses the clock — replacing the removed FR-115g guard; an **io** column's cell keeps its `<select>` (FR-115i) offering `0`/`1`/`H`/`L`/`X`, defaults to `X`, and styles by role (driving `0`/`1`, expected `H`/`L`, inert `X`); **Load**/**Save**/**Save As** → the document model below (FR-115m): `Save` writes the associated path outright, `Save As`/`Load` go through `openFileDialog` (§6.11) seeded at the **project root** (`store.state.project.dir`, FR-121h — identical to the former `dirOf(store.state.savePath)` under the flat project layout, and defined even for a not-yet-saved design) with default `<base>.tv`, then the design load/save API wrappers (`api.js`) — the `.tv` payload is JSON and rides the existing `/api/v1/design/{load,save}` endpoints (§6.4), which neither interpret nor extension-check the body. New `vec-*` CSS classes in `style.css` reuse the dialog primitives, the raised tray shadow, accent `#4a90d9`, error `#b00`, success `#1a7f37`. **Colour rule:** pass/fail tints (`.vec-cell.pass` / `.vec-cell.fail`) are applied **only to body cells**, rebuilt by `renderBody` on every run — no `<th>` ever takes a result colour, and the rules are scoped `.vec-cell.*` so one cannot land there by accident. Consequently the **static group tints must stay clear of the result palette**: a header that resembles pass-green or fail-pink reads as a stuck result that no re-run clears. The io group tint was moved from warm beige to a cool lavender (`#ece9f7`) for exactly this reason (2026-07-27), the OUT group being pale blue; any future tint must pick a hue neither green nor pink. Since FR-115q dropped the IN/OUT/IO band those tints survive only on the label cells (`.vec-table th.vec-out` / `th.vec-io`), which is now the *sole* signal of which bucket a column belongs to — a reason to keep them, not to fold them into the sticky header's flat grey.

**Grouped hex cells in the panel (FR-115k).** The table is rendered from a **plan** per bucket rather than one cell per column: `planFor(kind)` walks the sorted columns and emits either a single-column item or a `bitGroups` item, the latter rendered as **one hex cell** (span 1) or as its `width` per-bit cells depending on a live `hexMode` map keyed `kind:refdes` (every group defaults to hex). The plan drives the header row and the body in step — the label row shows `base[w-1:0]` for a collapsed group, and the body renders one control per item — so header and body can never disagree; a radix toggle therefore re-renders `thead` as well as `tbody` (`render()` = `renderHead()` + `renderBody()`), a small change from the build-header-once shape. A hex cell is a text `<input>` (monospace, sized to `groupDigits`) committing on `change`: `groupFromHex` either writes the group's per-bit cells and normalizes the field text (`a5` → `A5`, `5` → `05`), or leaves the cells untouched and reports its `error` in the panel's error line with the field reverted — an invalid edit never half-writes a bus. An **io** group's cell pairs the field with a role `<select>` (Drive/Expect/Ignore, FR-115k); changing the role re-parses the current text under the new role (ignore → all `X`; an empty field defaults to `0` for drive, all-`X` for expect) and disables the field for ignore. `enforceHexModes()` runs after **Capture** and **Load** — the two paths that can produce cells with no hex form — and flips any affected group back to per-bit with a notice naming it; the manual toggle uses the same check and refuses with an error rather than rewriting cells. Run results paint per group: a grouped cell is green only when every bit passes, red otherwise with `got <hex>` from `groupActualHex`; an io group whose cells are drive is stimulus and stays unpainted, exactly as a per-bit drive cell is.

**One sticky header row (FR-115q, added 2026-08-04).** `renderHead` builds a single `<tr>` — the column labels — where it built two. The `IN`/`OUT`/`IO` band is deleted outright, and with it `bucketSpan`/`itemSpan`, whose only caller it was: nothing else ever needed a bucket's total column span, because the body walks `planFor(kind)` item by item and the label row emits one `<th>` per item. The plan therefore now drives exactly two consumers (label row, body) instead of three, and no `colSpan` is set anywhere in the table.

Sticking the survivor is pure CSS — `.vec-table thead th { position: sticky; top: 0; z-index: 2; ... }`, the scroll container being the existing `.vec-tablewrap` (`overflow: auto`) — plus two details a sticky cell in a `border-collapse: collapse` table always needs:
  - **An opaque background.** The rule sets `background: #f3f3f3`, which is what the untinted header cells *already* showed (the panel's own grey, since neither `.vec-collabel` nor the table set a background), so the panel looks identical when not scrolled while the scrolling rows can no longer show through. The `.vec-out`/`.vec-io` label tints outrank it on specificity (two classes to one) and still paint, as does `.vec-corner`'s identical grey.
  - **The bottom rule as an inset shadow** (`box-shadow: inset 0 -1px 0 #e2e2e2`). Under `border-collapse: collapse` the *table*, not the cell, paints cell borders, so a sticky cell's own bottom border scrolls away with the body and the header floats un-separated over the rows. Drawing it inside the cell is the standard fix, and is why the header's separator is a shadow while every other border in the table is a real `border`.

There is deliberately **no** horizontal freeze: the row-number column scrolls with everything else. A wide vector table already scrolls sideways as one unit, and pinning column 1 would need `left`-sticky cells in both `thead` and `tbody` with their own opaque backgrounds — a second, larger mechanism for a problem nobody reported.

**Cell controls are cycling buttons (FR-115o).** `bitCell` renders a **`<button class="vec-cycle">` showing the cell's symbol** in place of the `<select>` it used, for the three cell kinds whose alphabet is short and ordered: input (`0`/`1`), clock (`0`/`1`/`C`), and output (`H`/`L`/`X`). A new panel-scope pure helper `nextSymbol(opts, cur) → symbol` is the whole cycle rule — `opts[(opts.indexOf(cur) + 1) % opts.length]`, so an unrecognized symbol (`indexOf` → `-1`) normalizes to `opts[0]` rather than throwing — and is exported from `dialogs.js` so it is unit-testable without a DOM. The click handler is byte-for-byte the former `change` handler: `cells[ci] = nextSymbol(...)`, retint an io cell, `touch()`. Deliberately kept as `<select>`: the **io** cell (five symbols spanning two different roles — a list shows the whole alphabet at once, and cycling past four wrong values to reach `X` is worse than picking it) and the hex group's **role** selector (Drive/Expect/Ignore, FR-115k — named roles, not symbols). Hex group cells stay text fields; per-bit cells inside an *expanded* group are ordinary `bitCell`s and therefore cycle. Specifics:
  - **Order and wrap.** The `opts` array *is* the column's established order — the same array that fed `mkSelect` — so cycling is forward through `0`→`1`, `0`→`1`→`C`, `H`→`L`→`X` and wraps. No reverse gesture, no modifier chord (FR-115o).
  - **Keyboard.** A native `<button>` is focusable and activated by Space/Enter with no key handler of the panel's own, which is exactly FR-115o's keyboard clause; tab order follows DOM order, i.e. left-to-right along a row and then down. The panel binds no keys, so Escape stays a canvas gesture (FR-115b).
  - **Focus survives a re-render.** An edit that clears stale results rebuilds `tbody` (`clearResults` → `renderBody`), which would otherwise drop focus mid-fill and defeat the keyboard clause. Every cycling button carries `data-cell="<kind>:<ri>:<ci>"`; `renderBody` records the focused button's key when the active element is inside `tbody` and refocuses the matching button after the rebuild (no match ⇒ nothing focused, no error). This is the only new coupling between `renderBody` and focus, and it is why the key is a data attribute rather than an index closure.
  - **Styling and results are unchanged.** `.vec-cycle` is a fixed-width monospace button (sized to the widest symbol so a column never reflows as its value changes) with an accent `:focus-visible` ring; the pass/fail tints (`.vec-cell.pass`/`.vec-cell.fail`) and the io role tints stay on the `<td>`, exactly as they were, so the FR-115d painting and the FR-115i role colours need no change. The cell alphabets, `gather`-free write-through, the `.tv` format, and run semantics are untouched (FR-115o).

**Run to Row and the held display (FR-115l).** The panel keeps two new pieces of transient state: `selRow` (the selected row index, or `null`) and `held` (whether *this panel* is the publisher of the current `store.state.sim`). Clicking a row's number cell (`vec-rownum`, already rendered) sets `selRow` and repaints the row highlight (`vec-rowsel`); `renderBody` clamps or clears `selRow` when rows are removed, and the **Run to Row** button is disabled while `selRow` is `null`. Both run actions funnel through one `runThrough(through)` helper — the existing `onRun` becomes `runThrough(null)` — which validates, flattens, preloads ROM, calls `runVectors(flat, doc, { romContent, through })`, paints results, writes the summary (adding "— held at row X of Y" when `through` is not the last row), and finally `store.setSim({ valueOfPin: res.sim.valueOfPin, conflictedConductors: res.sim.conflictedConductors })` — the identical view shape `createSim.run()` publishes (§6.13), so the canvas needs no change at all: it already draws indicator values and conflict-red from `store.state.sim` alone, without consulting `state.simulating`. Clearing is `store.setSim(null)`, called from `clearResults()` (so every cell edit, row add/dup/delete, and Load drops the held display along with the stale pass/fail painting), from `onCapture`, and from `close()`. A failed run (`showError`) also clears, so a stale display never outlives the run that produced it. `hold`/`clearHeld` live at **panel** scope, not inside `build()`, because `close()` must be able to release; `build()` registers a `holdListener` hook so its **Stop** button's enabled state tracks `held` across rebuilds. `clearHeld` is a no-op unless `held` — a view left behind by a **stopped interactive run** (FR-085) belongs to the simulator, and the panel must not wipe it.

**Held is an application state (FR-115l/FR-073/FR-115h).** Holding sets a store flag **`vectorHold`** (notifying setter `setVectorHold`, transient and non-persisted like `simulating`), which three consumers read. (1) `chrome/statusbar.js` `setAppState("held")` — driven from the panel's `hold`/`clearHeld`, the same way `sim.js` drives "simulating"/"paused"; releasing restores `"editing"`, and the interactive simulator can never contend for the tray here because it cannot run while the panel is open (FR-115h). (2) `chrome/toolbar.js` `refresh()`: `runBtn.disabled = (panelOpen && !vectorHold) || noProject` and the label/`title` key on `simming || vectorHold`, so the button is a live **Stop** during a hold and returns to its disabled **Run** form on release; its click handler routes to a new `onReleaseHold` callback when `vectorHold` is set, ahead of the existing `sim.run()`/`sim.stop()` branch — the toolbar never calls `sim.stop()` for a hold, since no interactive simulation exists to stop. (3) `app.js` supplies `onReleaseHold: () => vectorPanel.releaseHold()`, the panel's newly exported release entry point (`{ open, close, isOpen, releaseHold }`). Deliberately **not** derived from `state.sim`: the flag says *who* published the view and what the toolbar's Stop should do, which a non-null `sim` cannot say on its own. (Its original reason — telling a hold apart from values lingering after an interactive Stop — lapsed on 2026-08-05, when Stop began dropping the view outright, FR-085; the flag stays because the state tray and the release-Stop routing still need the distinction.)

**The `.tv` document (FR-115m).** The panel owns three **panel-scope** (not `build()`-scope) pieces of state — `docPath`, the associated file; `docDirty`; and `ops`, the handle `build()` publishes to its document operations (`loadFrom(path)`, `saveTo(path)`, `save()`) — so `open()` and `close()` can drive a load or a save without reaching into the table's closure, the same reason `hold`/`clearHeld` live out there (FR-115l). `tvPathFor({ project, savePath, designName, dataDir })` is the **pure, exported** name rule (unit-tested in `dialogs.test.js`, DOM-free): the project root — else the design's own directory, else `dataDir` — joined to the design's save-path base name (else its display name, else `vectors`) plus `.tv`. It is the former `defaultDir()`/`defaultName()` pair promoted to one function and, per FR-115m, now *binds* the name rather than merely seeding a dialog. `open()` becomes **async**: it builds the table, sets `docPath`, then probes for the file with `listDir(dir, ["tv"])` and calls `ops.loadFrom(docPath)` only if the name is listed — an existence test rather than letting `/design/load` 404, so a design with no vectors yet opens clean while a genuinely broken file still reports through the panel's error line. Edits funnel through `touch()` = `markDirty()` + `clearResults()`: every `clearResults()` call on an **edit** path (cell `change`, hex commit, io role change, +Row/+Dup/row ✕, Capture) becomes `touch()`, while `onLoad`'s and the auto-load's stay `clearResults()` so loading never dirties, and the radix toggle and row selection call neither (presentational, FR-115m). `close()` becomes **async and returns a boolean**: while `docDirty` it first runs `confirmSaveDialog(name)` — a three-button Save/Discard/Cancel modal beside the other `dialog-overlay` primitives, Escape = Cancel — and abandons the close (returning `false`) on Cancel or on a save that failed, so a write error can never silently discard a table. `Save` writes `docPath` through `saveVectorFile` with no dialog; `Save As` and `Load` re-point `docPath` at the chosen path and clear the flag. A panel-scope `refreshTitle()` rewrites the header (`Test Vectors — <name>` plus ` *` while modified) on every association and flag change. `app.js` awaits the toggle's `close()` and ORs `vecPanel.isDirty()` into its `beforeunload` guard (FR-049a) via a `let` hoisted above the listener, the panel being constructed later in `main()`.

**A design replacement closes the panel (FR-115m/FR-115h, OQ-002 resolved 2026-09-01).** `adopt()` is the *only* place `docPath` is derived and the only place the `.tv` is auto-loaded, and its one caller is `open()` — so for the panel's whole lifetime the association is fixed while `syncToDesign` keeps re-deriving columns from `store.design`. `store.replaceDesign()` (§6.10) calls `bumpDesign()` deliberately ("a wholly different design: the strongest change of all"), so before this change an Open under an open panel took the `syncToDesign` path and treated design B as an *edit of design A*: columns re-derived, design A's rows reconciled onto them (no column matches, so every output cell defaults), `setDirty(true)`, association untouched. `Save` then wrote that table to design A's `.tv` with no dialog and no overwrite confirmation — correct policy for a bound document, lethal for a stale binding.

The fix is a **guard at the replacement sites**, not new state in the panel: the panel already owns exactly the right operation in `requestClose()` (the guarded close, Save/Discard/Cancel, returning `false` when abandoned). `makeFileOps` takes a `beforeReplace = async () => true` callback and awaits it immediately before every `store.replaceDesign`, in `loadIntoStore` (which covers Open, sub-design descend, and Back, FR-100/FR-100a) and in `newDesign`; a `false` return abandons the operation, which `loadIntoStore`'s existing boolean already propagates to `open()`/`navigateTo()`. `makeProjectOps` reaches the same callback through `fileops.guardReplace()` rather than taking a second copy of it, and calls it in `freshCanvas` (the three project navigations). `app.js` supplies `() => vecPanel.requestClose()`, late-bound through the `let vecPanel` the `beforeunload` guard already closes over, since `fileops` is constructed before the panel exists. `backup.js`'s recovery replaces the design during boot, before any panel can be open, and is left alone.

Two properties follow, and are what the tests assert: the guard runs **before** the replacement, so a Cancel leaves both the design and the panel exactly as they were; and after it, `syncToDesign` can never observe a design other than the one the panel adopted, so cross-design reconciliation is unreachable by construction rather than by a check inside the panel.

**Live columns (FR-115h, added 2026-08-02).** With the read-only lock gone, the design can change under an open panel, so the columns `build()` derived once must track it. The panel subscribes to the store for the panel's lifetime (`open()` subscribes, `requestClose()` unsubscribes) and, on each notification, compares two remembered values:

  - **`designRev`** (§6.10) — did the design change at all? Any increment clears stale pass/fail results (`clearResults()`, already the cell-edit path) and releases a held run (`clearHeld()`, FR-115l), because both describe a circuit that no longer exists. This is FR-085's rule for the interactive sim view, applied to the panel's two displays.
  - **`colSig`** — did the *bound I/O* change? A string built from the derived columns: for each input, io, and output column in order, `kind:refdes:pin:label`. It is derived from `deriveColumns(store.design)`, so it changes exactly when the table's shape or headings would change and never when an unrelated edit happens. Cheap enough to compute per notification (it is a walk of the design's built-ins, the same one `build()` does once).

On a `colSig` change the panel **reconciles rather than rebuilds from scratch**, so the user's authored cells survive:

```
newColumns = deriveColumns(store.design)
fileDoc    = serializeVectors({ ...columns, rows }) // the live table, in .tv shape
{ rows: newRows, warnings } = reconcileVectors(fileDoc, newColumns)
columns = newColumns; rows = newRows
selRow  = null                                      // row identity is preserved, but
                                                    // a clamp is cheaper than proving it
touch()                                             // a column change dirties the .tv (FR-115m)
render()                                            // header AND body: both changed
notice(warnings)                                    // "in the design but not the file" etc.
```

`serializeVectors`/`reconcileVectors` (§6.16 `vectors.js`) are reused **verbatim** from the `.tv` Load path (FR-115a): reconciliation by `(refdes,pin)` with per-kind defaults for a new column (FR-115p inactive level, `X` for outputs and io) is exactly what a live column change needs, and its `warnings` already read as "in the design but not the file". This is the single largest reason the lock was cheap to remove — the alignment logic existed, built for a different caller. Note the direction: the *live table* plays the role of the loaded file, and the *design* supplies the columns.

`columns`, `rows`, `groupsOf`, and the hex-group state therefore become `let` bindings reassigned by the refresh rather than `const`s captured once by `build()`; `render()` (`renderHead` + `renderBody`) already redraws both from them, so no new rendering path is needed. `enforceHexModes` re-runs with the new columns, since a group's bit membership can change.

**Deliberately not done:** the panel does **not** try to preserve a row selection across a column change, re-run anything, or reconcile against the file on disk. Selecting a tab, resizing the area, and switching tabs still change nothing (FR-123/FR-115n) — they do not touch `designRev` or `colSig`.

**`openFileDialog` extension (`chrome/dialogs.js`).** Its save mode hardcodes a `.json` suffix; generalize it to take an optional target extension (e.g. `saveExt`) so the picker lists and names `.tv` files. The server `ListDir`/`exts` filter already accepts arbitrary extensions (the `.bin`/`.hex` ROM precedent, §6.4/FR-114e); no server change.

**Chrome wiring (`chrome/toolbar.js`, `chrome/properties.js`, `app.js`, `store.js`).** `toolbar.js` gains a **Tools** menu (`createMenu`; named **Simulate** until FR-124h renamed the label on 2026-08-02) with a **Test Vectors…** item (`addItem`) invoking an `onTestVectors` callback; the item stays enabled while the panel is open so it can select and then close the tab (only `store.state.simulating` disables it, FR-115b). `app.js` supplies `onTestVectors`, which calls `dock.menuInvoke("vec")` (§6.16a) against the singleton `testVectorsPanel({ store, dataDir })` — open if closed, select if backgrounded, close if frontmost (FR-123), superseding the plain open/closed toggle it used before 2026-08-02. **No lock (FR-115h, reworked 2026-08-02):** `state.vectorPanelOpen` no longer feeds `isReadonly()`, which collapses back to `simulating` alone, and `blocked(what)`'s two-cause message loses its panel branch. This **supersedes** the lock this section described until 2026-08-02 — `isReadonly() = simulating || vectorPanelOpen`, with `refresh()` ORing `vectorPanelOpen` into the FR-087 disables (Wire/Bus, Undo/Redo, New/Open/Refresh, Copy/Paste, the project items, Export…, Generate C…, Design Properties…) and `properties.js` swapping its `simulating` checks for `isReadonly()`. Every one of those consumers is now simply back to testing the simulation lock; **none of them needed new logic to unlock**, which is the point — the lock was one predicate with many readers, and removing the second term restores them all at once. What `refresh()` keeps is the narrower **mutual exclusion**: while `vectorHold` is set the **Run** button is the **Stop** that releases the hold (FR-115l, above) rather than a start, and with no hold it is an ordinary Run, live with the tab open. `runBtn.disabled` therefore reduces to `noProject` — the `panelOpen && !holding` term is gone. `properties.js` reverts to `store.state.simulating` for its edit locks.
- **Dependencies:** `engine/sim.js` (`buildSimulation` with `stimulus`/`scriptedClocks`, `setStimulus`, settle bound, `loadRomContents`), `engine/galasm.js` (`V0`/`V1`/`VU`/`VZ`), `model/design.js` (instance shape), `model/subdesign.js` (`effectivePortDir` for port-column direction, FR-115f), `store.js` (`state.design`, `state.savePath`, `state.simulating`, `state.vectorPanelOpen`, `isReadonly()`, `setSim()`/`setVectorHold()` for the held display, FR-115l), `chrome/statusbar.js` (`setAppState("held")`, FR-073), `chrome/dialogs.js` (`openFileDialog`, `confirmSaveDialog`), `chrome/fileops.js` (`dirOf`), `api.js` (`loadVectorFile`/`saveVectorFile`, plus `listDir` for the FR-115m auto-load probe), `chrome/toolbar.js`, `chrome/properties.js`, `app.js`. The panel does **not** depend on `chrome/dock.js` (§6.16a): the dock reads the store flag the panel already sets, so neither module knows the other exists.

---

### 6.16a JS: the docked panel area — tabs, layout, and the divider (`web/js/chrome/dock.js` + `index.html`/`style.css`)

- **Purpose:** own the **docked panel area** at the bottom of `#canvas-area` — its tab strip, which tab's content is displayed, and the single divider that splits the area from the schematic canvas above it. One module owns the whole region so that adding a tab kind (a DRC report, say) is a table entry here, not a new layout.
- **Satisfies:** FR-123, FR-115n; amends FR-115b and FR-122c, whose "bottom third" is the *initial* fraction rather than a fixed height, and whose separate panels are now tab kinds.
- **Supersedes (2026-08-02, FR-123):** the stacking layout this section previously described — `#vec-panel` above `#console-panel`, each with its own grip and its own remembered fraction (`frac = { vec, console }`), the console's divider trading area with the test-vector panel above it. Two panels never stack now, so the two-fraction `layout`/`dragTo` arithmetic and the second grip are gone. What survives unchanged: fractions rather than pixels, the 10% floors, the rAF-coalesced drag, and the deliberate decision to keep the fraction out of `store.state`.

**The tab registry.** One module-level table names the tab kinds in the order this design knows about them, and nothing else in the module special-cases a tab:

```js
const TABS = [
  { key: "vec",     label: "Test Vectors", host: "#vec-panel",     openFlag: "vectorPanelOpen"  },
  { key: "console", label: "Console",      host: "#console-panel", openFlag: "consolePanelOpen" },
  { key: "drc",     label: "Design Rules", host: "#drc-panel",     openFlag: "drcPanelOpen"     },
  { key: "notes",   label: "Notes",        host: "#notes-panel",   openFlag: "notesPanelOpen"   },
];
```

A future tab adds a row plus its host element and its store flag. The `drc` row
(FR-124g, added 2026-08-02) is the first exercise of that claim, and it cost
exactly the row, the host, and the flag: no change to `layout`, `dragTo`,
`render`, the strip builder, the MRU rule, or the drag. The `notes` row (FR-125,
added 2026-09-04) is the second, and cost the same three things — this time
including `menuInvoke`, which View ▸ Notes uses unchanged, the Notes tab being an
ordinary open/select/close panel rather than a command's output surface. The one thing the report
tab does **not** use is `menuInvoke` — running a check must open or select its tab
but never close it (FR-124g), so `drcpanel.js` calls `setDrcPanelOpen`/`setDockActive`
directly (§6.21). That exception lives in the panel, deliberately, so `menuInvoke`
keeps one behavior for every caller rather than growing a per-tab branch. The **strip order is the order opened** (FR-123), not this table's order — the table supplies labels and hosts, `state.dockOrder` supplies position.

**What lives where.** The split follows the frequency-of-change argument that put the fraction in module state in the first place:

| State | Where | Why |
|---|---|---|
| Which tabs are open | `store.state.vectorPanelOpen` / `consolePanelOpen` / `drcPanelOpen` (FR-124g) | Already there; already feeds `isReadonly()` (FR-115h) and the menu checkmarks. Panels keep setting them; nothing about `open()`/`close()` changes. |
| Which tab is frontmost | `store.state.dockActive` (`"vec"` \| `"console"` \| `"drc"` \| `null`) | The toolbar reads it — the menu items' open/select/close rule (FR-123) needs to know whether a tab is *frontmost*, not just open — so it must notify. It changes on a click, not 60×/second. |
| Open order + MRU | `store.state.dockOrder` (array, append on open) and `dockMru` (array, most-recent first) | Derived bookkeeping the same setters maintain; keeping them beside the flags means "close the frontmost tab ⇒ select the most recently used remaining one" is one rule in one place. |
| Unseen-content marks | `store.state.dockUnread` (`{ console: true, … }`) | Read by the dock to paint the dot; set at most once per animation frame (below). |
| The area's dragged height | module state in `dock.js` (`let frac = 1/3`) | Unchanged decision: a drag would otherwise notify every store subscriber up to 60×/second for a change none of them can act on. One fraction now, shared by every tab (FR-115n as reworked). |

**Store setters (`store.js`).** `setVectorPanelOpen(bool)`, `setConsolePanelOpen(bool)`, and `setDrcPanelOpen(bool)` (FR-124g) keep their names and their callers, and each routes through one shared helper, `setTabOpen(key, open)` — a third tab needed a third one-line setter and no change to the helper:
  - **Opening:** set the flag; append `key` to `dockOrder` if absent; make it frontmost (`dockActive = key`, `dockMru` unshifted); clear `dockUnread[key]`.
  - **Closing:** clear the flag; remove `key` from `dockOrder`, `dockMru`, and `dockUnread`; if it was `dockActive`, set `dockActive` to the head of the remaining `dockMru` (**most recently used**, FR-123) or `null` when none remains.
  - `setDockActive(key)` — select an open tab: move it to the head of `dockMru`, set `dockActive`, clear `dockUnread[key]`. A no-op for a tab that is not open or already active (so a stray call cannot desync the strip).
  - `markDockUnread(key)` — set `dockUnread[key]` **only when** `key` is open and not `dockActive`; a no-op otherwise, so the frontmost tab can never be marked (FR-123) and no caller needs the check.
  - `isReadonly()` no longer tests `vectorPanelOpen` at all (FR-115h, reworked 2026-08-02): the flag now drives only the tab bookkeeping here and the interactive **Run** button's mutual exclusion (§6.16). What FR-123's "open, frontmost or not" governs is therefore the mutual exclusion, the live columns, and a held run — not an edit lock.

**The menu rule (FR-123), in one function.** `dock.menuInvoke(key)` implements open/select/close and is what the toolbar's Test Vectors and Console items call:
  1. tab closed → `panels[key].open()` (which sets its flag ⇒ store makes it frontmost);
  2. open, not frontmost → `store.setDockActive(key)`;
  3. open and frontmost → `panels[key].requestClose()`.
  A tab's ✕ calls step 3 directly. **Closing stays the panel's business**, because the test-vector panel's close is guarded (FR-115m) and may be cancelled: `requestClose()` is the panel's existing close path, and the dock never touches the open flag itself. A cancelled close leaves the flag set, and the dock's next render — driven by the store notification it subscribes to — redraws the identical strip. This is why the dock asks the panels to close rather than closing them: the guard belongs to the document, not the layout.

**Pure geometry (exported, DOM-free, unit-tested in `dock.test.js`).** One fraction, so the arithmetic collapses to two clamps:
  - `DOCK_MIN = 0.10` (the FR-115n floor), `DOCK_DEFAULT = 1/3` (FR-115b/FR-122c).
  - `layout(frac, anyOpen) → f` — `anyOpen ? clamp(frac, DOCK_MIN, 1 - DOCK_MIN) : 0`. The invariant is FR-115n's floor for both regions (area ≥ MIN, canvas host `= 1 - f` ≥ MIN) and it holds for any stored fraction, so no caller pre-validates.
  - `dragTo(frac, anyOpen, want) → frac'` — `anyOpen ? clamp(want, DOCK_MIN, 1 - DOCK_MIN) : frac`. Dragging with no tab open is a no-op; there is no grip to grab, and the guard keeps the rule in the geometry rather than only in the DOM.
  - The superseded `layout(frac, open) → { vec, console }` and its four-way `dragTo(frac, open, key, want)` are deleted, along with their tests. Tab **selection** changes no fraction — FR-115n's "one height for the area", satisfied because no code path ties a fraction to a tab.

**DOM and CSS.** `#canvas-area` stays `position: relative`; the two panel hosts move **inside** a new `#dock` element, and there is now one grip:

```
#canvas-area (relative, flex column)
├─ #canvas-host        flex: 1 1 auto              ← takes the remainder
├─ #dock               flex: 0 0 <f>%  (inline)    ← hidden when no tab is open
│   ├─ .dock-tabs      role="tablist" — built by dock.js, one button per open tab
│   │                  (label, unread dot, ✕), in dockOrder
│   └─ .dock-body      flex: 1 1 auto, min-height: 0
│       ├─ #vec-panel      hidden unless dockActive === "vec"
│       └─ #console-panel  hidden unless dockActive === "console"
└─ .dock-grip          absolute, left:0 right:0, height 7px, margin-bottom -3px,
                       bottom: <f>%, cursor: row-resize, hidden with #dock
```

  - **The hosts keep their ids and their contents.** `testVectorsPanel` still mounts into `#vec-panel` and `createConsolePanel` into `#console-panel`; only their **parent** changes. Neither panel module learns about tabs: the dock sets `hidden` on the non-frontmost host, and a hidden host keeps its DOM, so a hidden tab keeps rows, results, held-run state, console text, and scroll position (FR-123) for free — there is no teardown path to get wrong.
  - **The panels' own ✕ is removed** from both headers (`.vec-header`, `.console-header`); the tab's ✕ is now the close control (FR-123). Everything else in those headers stays — the `.tv` file name and `*` (FR-115m) remain inside the tab, so the tab label can stay the kind name.
  - **Sizes are percentages, so a window resize needs no JS.** `flex-basis: <f>%` resolves against the canvas area's content height, so every region rescales proportionally when the window, palette, properties panel, or status bar changes size, and the stored fraction already satisfies the floors. The dock listens to no resize event.
  - **The grip stays outside `#dock`,** absolutely positioned against `#canvas-area` at `bottom: <f>%` — the area's own fraction, since nothing is stacked beneath it any more. Keeping it out of the flex flow keeps the arithmetic exact (a grip in the flow would eat pixels the floors are computed without) and out of reach of `replaceChildren()` rebuilds inside the panels. It is transparent over `#dock`'s 2px `border-top` (still the visible divider line) with a light accent tint on `:hover`/drag; `role="separator"`, `aria-orientation="horizontal"`, `aria-label="Resize panel area"`; **no** keyboard resize gesture (FR-115n).
  - **The strip.** `.dock-tabs` is `role="tablist"`; each tab is a `<button role="tab">` carrying `aria-selected`, `aria-controls` pointing at its host (which takes `role="tabpanel"` and `aria-labelledby`), a `.dock-tab-dot` span shown when `dockUnread[key]`, and a nested ✕ button with its own `aria-label` ("Close Test Vectors") whose click handler `stopPropagation()`s so closing is never also a select. Pointer selection only — FR-123 adds no keyboard shortcut and no arrow-key cycling.

**Rendering.** `render()` runs on every store notification (cheap, and self-healing after any DOM rebuild — the same reasoning as before): compute `anyOpen` from the flags, `f = layout(frac, anyOpen)`, set `#dock`'s `hidden` and `flex-basis`, set the grip's `hidden` and `bottom`, `hidden` each host by `dockActive`, and rebuild the strip from `dockOrder`. The strip is rebuilt only when its **signature** — `dockOrder`, `dockActive`, and `dockUnread` joined into a string — differs from the last render, so a store notification from an unrelated command (every design edit notifies) does not churn the strip's DOM or steal focus from a ✕ the user is tabbing to.

**The drag.** Unchanged except for having one grip and one fraction. `pointerdown`: `preventDefault()`, `setPointerCapture`, record `startY`, the area's `clientHeight`, and the applied fraction; add `dock-dragging` to `<body>` (global `cursor: row-resize`, `user-select: none`). `pointermove`: `want = startFrac + (startY - e.clientY) / areaHeight` — dragging **up** grows the area — stored in a pending variable and applied from a single `requestAnimationFrame`, so at most one layout change per frame. `pointerup`/`pointercancel`: release capture, drop the class, cancel any pending frame. A zero-height canvas area short-circuits rather than dividing by zero.

**Interaction with the canvas `ResizeObserver` (§6.13, FR-115n's re-extend guarantee).** Unchanged, and it now also covers tab switching: changing `#dock`'s `flex-basis`, showing or hiding `#dock`, and hiding one host to show another all change `#canvas-host`'s box (or, for a tab switch, do not change it at all), and `canvas.js`'s observer calls `resize()` + `requestRender()`, which touch **no** view state — no `view.scale`, no pan, no `fitToScreen`. A tab switch keeps the area's height, so the canvas box does not change and the observer does not even fire: selecting a tab is a display change and nothing more (FR-123). A continuous drag costs one backing-store resize plus one redraw per frame, bounded by the rAF coalescing.

**Wiring.** `createDock({ store, area, panels }) → { menuInvoke(key), destroy() }`, constructed once in `app.js` `main()` after the panels exist — `panels` maps tab key to the panel handle (`{ open, requestClose }`), and `area` defaults to `#canvas-area`, so the real call is `createDock({ store, panels: { vec: vectorPanel, console: consolePanel, drc: drcPanel } })`. The pre-FR-123 `panels` argument named the **host elements** (an injection seam no caller used, since the hosts are fixed page furniture); the name now means handles, and `#dock`, `#vec-panel`, `#console-panel`, and `#drc-panel` are always looked up by id. `toolbar.js` calls `dock.menuInvoke("vec")` / `dock.menuInvoke("console")` from the Test Vectors and Console items in place of the former open/close toggles; both items still render checked when their tab is open. The Design Rule Check item calls **neither** — it runs the check, which opens or selects the report tab itself (§6.21, FR-124g) — and renders no checkmark, being a command rather than a panel toggle. The dock consults **no** mode state: not `isReadonly()`, not `simulating`, not `vectorHold`, so the divider drags and tabs switch while a run is held (FR-115l) and while a simulation runs (FR-076/FR-087) — FR-115n's and FR-123's "always available", satisfied by not writing the check. Resizing and tab switching set no dirty flag, release no hold, and clear no results; the dock calls the store only through `subscribe` and `setDockActive`.
  - **Fallback:** the CSS keeps `flex: 0 0 33.333%` on `#dock`, so if the dock were never constructed the area still has a sane height. Inline `flex-basis` from the dock overrides it.
- **Unseen-content marks in practice (FR-123).** Only `console.js` raises one, and it does so from **inside its existing rAF repaint** — the frame that flushes buffered bytes to the DOM calls `store.markDockUnread("console")` when it wrote anything. So the cost is at most one store notification per frame during output (and in practice one per burst, since the setter is a no-op once the flag is set and while the tab is frontmost), never one per byte: the "asynchronous, non-blocking, heavily buffered" property of FR-122 is preserved. The test-vector panel never marks anything — its runs are synchronous and started from its own tab.
- **Error handling:** a missing `#canvas-area`, `#dock`, or a host element (headless/unit context) makes `createDock` return an inert handle whose `menuInvoke` is a no-op rather than throwing, so `app.js` bootstrap order cannot break the page; a pointer capture the browser refuses is ignored; `layout` and `dragTo` are total over any stored fraction, including one outside `[MIN, 1-MIN]`; `menuInvoke` with an unknown key is a no-op; and a `dockActive` naming a closed tab (only reachable by a bug) renders as no visible host rather than throwing.
- **Dependencies:** `store.js` (`subscribe`, the open flags, `dockActive`/`dockOrder`/`dockUnread`, `setDockActive`), the panel handles' `open`/`requestClose`, and the DOM. It does **not** depend on `dialogs.js` or `console.js` as modules (only on the handles passed in), nor on `canvas.js` — the canvas learns about a resize through its own `ResizeObserver`, not through a call.

---

### 6.17 JS: fast (generated C) simulator (`web/js/engine/cgen.js` + `web/cgen/runtime.{h,c}` + chrome wiring)

- **Purpose:** emit, from the current design, a standalone C program that simulates that one design with bit-for-bit slow-simulator semantics — the "fast" engine of `sim-vision.md`, realized as a code generator per §3.23.
- **Satisfies:** FR-106, FR-107, FR-108, FR-109, FR-110, FR-110a, FR-116, FR-116a, FR-117, FR-117d, FR-118; extends FR-004a (new Tools-menu item; the menu was named Simulate until FR-124h).

**Architecture — runtime owns control flow, generated code is data + lowered logic (FR-116a).** The emitted program is two translation units. `runtime.c` contains `main()`, flag parsing, the settle/step loops, net resolution, the vector runner, and all reporting; it calls into a small **`gen_` interface** declared in `runtime.h` and implemented by the generated `<design>.c`. The generated file is therefore mostly tables plus straight-line lowered logic, and every subtle semantic lives in the hand-written, auditable runtime.

**Runtime (`web/cgen/runtime.h` / `web/cgen/runtime.c`).** Checked-in, human-readable C (C99, no dependencies beyond libc), served as static assets by the existing Go static handler and fetched by the client at generate time. `runtime.h` is the documented API (comments written as future user documentation); `runtime.c` carries FR-number references at each semantic re-expression, mirroring `sim.js`'s comment style. Core pieces:
  - **Four-state type:** `typedef enum { RT_0, RT_1, RT_U, RT_Z } rt_val;` — numerically identical to `V0`/`V1`/`VU`/`VZ` (§6.13). One byte per net in a single `rt_val curr[]` array (it was double-buffered `curr[]`/`next[]` until M13; the unit delay of FR-078 is kept by ordering, since every driver reads `curr` before any net is resolved into it); bit-packing is a deliberately deferred optimization.
  - **Combination ops:** `rt_and`, `rt_or`, `rt_not`, `rt_xor` implementing FR-077 selective pessimism (`0 AND x = 0`, `1 OR x = 1`, other U → U; Z reads as U), used by the generated evaluate functions. They (with `rt_buf` and the Z→U read normalization `rt_norm`) are defined **`static inline` in `runtime.h`**, not in `runtime.c`: they are the innermost operations of every generated evaluate function and dominate the profile, and a call across the two translation units cannot be inlined without link-time optimization — measured on `examples/cpu` at about 100 clocks/s at `-O2` out-of-line versus about 1,000 with `-O2 -flto`. Defining them in the header lets any optimizing compile inline them. (Moved from `runtime.c` 2026-09-23.)
  - **Driver slots + resolution:** every driver owns one fixed value slot (M12); the generated per-step code writes it with `rt_drive(slot, val)` (Z = not driving), the runtime's built-in and memory drivers likewise, and each net resolves from its own slots, listed in contribution order by the generated `gen_net_slot_start` CSR table. (Reworked 2026-09-24: supersedes per-step `rt_contrib(net, val, weak, label_index)` contribution lists.) Resolution re-expresses `resolveNet` from `sim.js` — enabled strong drivers win, weak pulls decide only when every strong driver is Z, 0-vs-1 disagreement → U with a conflict report to stderr naming both drivers on onset (FR-081–FR-083, FR-108/FR-118).
  - **Step/settle:** `rt_step()` (latch phase → evaluate dirty units → built-in and memory drivers → resolve dirty nets in place, FR-078/FR-110/FR-110a; M13 below; reworked 2026-09-24, superseding latch → contributions → resolve every net → swap) and `rt_settle()` (step to quiescence under `RT_SETTLE_BOUND` 10000, FR-085's bound).
  - **Built-ins:** behaviors for clock, power-on reset, input switch, pulls, and memory (FR-116a), driven from generated instance tables; indicators, hex displays and ports are observation entries in the column tables (a display lowers to no drive at all — it is a pure function of nets the runtime already has). In vector mode clocks/resets are scripted exactly as `scriptedClocks` mode (§6.13/FR-115e).
  - **Vector runner:** selected by `-v`/`-vectors`/`--vectors` (FR-117; free running is the default mode, M11); reads whitespace-separated rows from stdin (`0`/`1`/`C` inputs `|` `H`/`L`/`X` expected, positional against the baked columns, FR-117), branches combinational/sequential exactly as `runVectors` (§6.16) — independent rows vs. ordered rows with reset preamble and shared `C` pulses — and prints the per-row transcript + summary to stdout (FR-118); exit status 0 iff all rows passed. A **clock-source port** column (FR-094f) is a fourth input-column kind here, `RT_COL_PORT_CLOCK` (M8 below), pulsed by the same runner code that pulses a generator.
  - The runtime compiles standalone (a `RT_NO_GEN` test harness or equivalent), so its ops and resolver are natively unit-testable without a generated design.

**Generator (`web/js/engine/cgen.js`).** Pure, DOM-free ES module (unit-tested under `node:test` like `vectors.js`). `generateC(design, { columnsFrom = design } = {}) → { code, warnings }` produces the `<design>.c` text (the `{ romContent }` option was removed at M5 — ROM contents are no longer baked, FR-117b). `design` is the **FlatDesign** (§6.14) when the source is hierarchical; `columnsFrom` is the **root** design the column tables derive from — the same root-for-columns / flat-for-netlist split the vector panel uses (§6.16), because a top-sheet port's direction derivation needs the root's wiring and a child's ports/switches/indicators must not become columns (FR-116 hierarchy). It **reuses** the existing single-source modules (FR-109): `compileBehavior` (§6.13 `galasm.js`) for behavior lowering, `buildNets` (§6.6 `netlist.js`) for connectivity, `deriveColumns` (§6.16 `vectors.js`) for the baked column tables, and the `effectiveProps` merge (FR-020b) for built-in property values. Emission:
  - **Net table:** nets indexed as in `buildNets` order, then the **single-node nets for unconnected pins** appended in component/pin order exactly as `sim.js` appends them (FR-081a, §6.13), then the buried virtual nets; a string table of `refdes.pin` labels for conflict messages (FR-108). Both engines walk `design.components` in the same order, so the indices agree and `gen_net_count` matches the slow engine's `nets.length`.
  - **GALasm entities:** each compiled output's term/sum tree is lowered to a C expression/function over `curr[]` using the `rt_*` ops — plain, `.T` (enable gating), `.R`, and `.L` outputs; register **and latch** state as static `rt_val` arrays; global-clock and per-output `.CLK` edge detection mirroring `updateRegisters`/`evalOutput` (§6.13, FR-079/FR-079a). A **transparent latch** (`.L`/`.G`, FR-079d) lowers to a `latch_<tag>[]` state array beside the `reg_` arrays: `gen_init` seeds it U; in the `gen_latch` phase (alongside register latching, before contributions) the generated fragment evaluates the `.G` gate over `curr` and, level-sensitively, captures the `.L` sum when the gate is 1 and holds when 0 (applying any `.ARST` clear first) — no edge state, mirroring §6.13's latch bullet; and `gen_drive` contributes `latch_<tag>[k]` gated by the output's `.E` exactly as a register drives, so `curr` carries the one-unit-delayed latched value the runtime's unchanged net resolve produces (the net-resolve, drive, and latch-capture paths use only existing `rt_*` ops, so they need no runtime change). The **one** runtime touch a clock-less latch design forces is the vector runner's **stateful decision**: the generator bakes a `gen_latch_count`, and `rt_run_vectors` runs its rows in order on persistent state when `gen_clock_count > 0 || gen_latch_count > 0` — not clocks alone — the C analogue of `isStateful` (§6.16, FR-115e). A clock-less latch design still has no `C` pulses and no power-on preamble (both keyed on `gen_clock_count`), but its rows share state so a latch's hold spans rows. Subunit packages union their siblings' pins exactly as `makeGalasmEntity`. **Buried registered nodes (FR-079c)** mirror the slow engine's virtual-net trick: `lowerGalasm` appends one placeholder net per `typeData.internal` name (bumping `gen_net_count`), maps the node to a synthetic `"<refdes>.#<node>"` key in `netOfPin`/`pinOwner` and interns a label for it; the buried `.R` output then lowers into ordinary `reg_<tag>[k]` state (`gen_init` U-seed, `gen_latch` rising-edge D-latch reading buried literals as `curr[<vnet>]`) and a `gen_drive` fragment `rt_contrib(<vnet>, reg_<tag>[k], 0, <label>)`, so `curr[<vnet>]` carries the one-unit-delayed buried value the runtime's unchanged net resolve produces — no runtime change, the two engines agree on `Q7`/`Q7N` (FR-107). New sequential parity pair `examples/74165-*` (a placed 74165 with switch-driven `D0..D7`/`DS`/`PL`//`CE`/, a clock on `CP`, indicators on `Q7`/`Q7N`, and a `.tv` exercising load-then-shift and `CE`/ inhibit) covers a buried sequential node through the FR-107 harness (`runtests.sh` step 3). A further parity pair `examples/74573-*` (a placed 74573 with switch-driven `D0..D7`, `LE`, and `/OE`, indicators on `Q0..Q7`, and a `.tv` that exercises transparency while `LE` is high, hold after `LE` falls, and high-Z under `/OE`) covers the transparent-latch lowering (FR-079d) through the same harness — a **clock-less stateful** design, verifying the `isStateful`/ordered-rows path (§6.16) in both engines.
  - **Column tables:** `deriveColumns` (§6.16) supplies them, so a **clock-source port** (FR-094f) arrives as a `kind:"clock"` column whose refdes is a port with no `gen_clocks` entry; it lowers to `RT_COL_PORT_CLOCK` (a net index, like `RT_COL_PORT`) and bumps `gen_clockport_count`, never a synthesized clock generator — see M8 below for why. Each input column additionally bakes its `activeLow` stamp as `rt_incol.active_low` (FR-115p, M9 below), so a tool reading the program's `--columns` dump defaults an omitted cell exactly as the panel does.
  - **Built-ins/memory:** instance tables (type, nets, effective properties, switch's persisted state as its baked drive level — overridable by a vector input column); each ROM's **refdes and content-file path** baked for the runtime's startup load (FR-117b; superseded the M3 baked-bytes rule 2026-07-03); a plain RAM starts all-U, while a **persistent RAM** (FR-114g) additionally bakes its **save-file path and load-on-start flag** for the runtime's startup load and write-back (FR-117c).
  - **Labeled decoder (FR-071k):** lowered inline into `gen_drive` from `DECODER_TERMS` (`builtins.js`, §6.11) — the **same literal terms the slow engine evaluates** — with `rt_buf`/`rt_not` per literal, `rt_and` folding the term, and `rt_not` over the whole to make the active-low output. Sharing the term data rather than restating the logic is what makes FR-107 parity structural here: there is no second copy of the decode to keep in step. Its display strings are an editor concern and appear nowhere in the emitted C. `driverCount` gains eight per instance.
  - **Preflight/refusals:** same compile errors as `buildSimulation` (parse failure, `.R` without `clock:`); behavior-less types — and, for a GAL part, each output pin its behavior writes no equation for — generate U-drivers with a warning (FR-080 analogue; the per-pin GAL case is exercised by the FR-107 parity run). The Generate C… flow runs `designDefinitionErrors` on the flattened design, before `generateC`, and refuses a design with GAL definition errors through the FR-066m modal (§6.14). **Switch elements (FR-071g/FR-071h) are refused** (added 2026-07-07): `generateC` fails with "transmission gates / relays are not supported by the fast simulator" naming the offending refdes(es) — FR-083a's dynamic net merging is slow-engine-only for now (FR-116); the Generate C… flow surfaces the refusal via the message tray like a flatten failure. **Persistent RAM (FR-114g) is supported** (refusal withdrawn 2026-07-09, originally refused 2026-07-08): a RAM instance whose `mem.ramFile` is set bakes its save-file path and load-on-start flag into `gen_mems`, and the runtime loads it at start-up and writes it back on normal termination of either batch mode (FR-117c, M7 below); a plain RAM (no save file) bakes a NULL path and generates unchanged. If **switch-element** fast support is added later it will mirror the slow engine's per-root resolution (a union-find in `runtime.c` plus generated contact tables) with FR-107 parity coverage — no `gen_` interface provision is reserved for it now (YAGNI; the runtime pair ships verbatim per generation, so an interface change costs only a regenerate). The former FR-116 deferred-scope refusals of sub-design instances / off-sheet connectors remain **as internal guards** — the caller flattens first (FR-116 hierarchy, reworked 2026-07-04), so tripping one means an unflattened design reached the generator. `SUBUNIT_PKG_RE` is the hierarchical-prefix-tolerant form (§6.14), so a child's subunit packages group within their instance. A clock generator with a hierarchical refdes is baked normally (free-run mode drives it, FR-117a) and the **runtime's vector mode refuses it at startup** — `rt_init`/the vector runner scans `gen_clocks[].refdes` for `/`, reports the refdes with a pointer at `--cycles`, and exits 2 (the FR-115e hidden-clock rule, enforceable only at run time because one program serves both modes).

**Chrome wiring (`chrome/toolbar.js`, `app.js`).** The Tools menu (§6.16) gains a **Generate C…** item (`onGenerateC`), disabled while `state.simulating` or `state.vectorPanelOpen` (FR-116). `app.js` handles it: fetch `/cgen/runtime.h` + `/cgen/runtime.c` → `flatten(store.design, loadDesign, { rootPath: savePath })` (FR-116 hierarchy; a flatten refusal posts to the tray and aborts) → `generateC(flat, { columnsFrom: store.design })` (no ROM preload — the program reads ROM contents itself at startup, FR-117b; the `loadRomContents` preload this section originally specified was discovered at M5 never to have been wired in — a latent all-U-ROM bug in app-generated programs, mooted by FR-117b) → `openFileDialog` in save mode with a `.c` extension (the `saveExt` generalization of §6.16) seeded at the project root (`store.state.project.dir`, FR-121h — same directory as the former `dirOf(savePath)` under the flat layout) with default `<base>.c` → write all three files through `POST /api/v1/file/save` (§6.4), the verbatim-text endpoint added for this purpose (the design-save endpoint requires a valid-JSON body — `json.Indent` — so C source cannot ride it; corrected 2026-07-02 from the original "reuse `/design/save`" plan). Failures/warnings post via the message tray (FR-074).

**Milestones.** (Sequencing per the 2026-07-02 discussion recorded in `gen-open.md`.)
  1. **M1 — runtime + minimal generator, combinational:** runtime pair, `cgen.js` for GALasm parts + switch/indicator/pulls, Generate-C menu flow; settle-and-stop; conflict reports. No compiler is invoked by any tool — the user compiles by hand (`cc <design>.c runtime.c`).
  2. **M2 — `.tv` stimulus + parity harness:** stdin vector rows (FR-117), transcript (FR-118); a Node-based parity harness (`web/tools/parity.js`) that, for each corpus design+`.tv` pair under `examples/`, loads the design (`deserializeDesign`), reads any ROM contents from disk (`loadRomContentsFs`, the Node/`fs` analogue of `sim.js` `loadRomContents`, passed to both engines), reconciles the `.tv` to the design's `deriveColumns` (§6.16), runs `runVectors` (§6.16) for the JS side, `generateC` + `cc` for the C side, feeds the same reconciled rows to the compiled program's stdin, and **diffs** the program's stdout transcript against the JS result **rendered into the identical FR-118 transcript format** (per-row `pass`/`FAIL <label>=<actual>` lines, `0/1/U/Z` actuals shared by both engines, plus the summary line) — the FR-107 check. Pairs the generator refuses (memory/sub-design/`.R`, M3+ scope) are reported as skipped, not failures. Run explicitly (`node web/tools/parity.js`); exits nonzero on any diff. M2 also delivers the **`tv2txt` converter** (`.tv` JSON → stdin row text), which must **reconcile**, not just dump: a `.tv` may assert only a subset of the design's derived columns (FR-115a reconciliation handles this in the panel), while the program's row format is positional against the **full baked column set** (FR-117) — discovered on first real use (74381, 2026-07-02), where a naive positional dump was rejected for arity. `tv2txt` therefore matches file columns to program columns by `(refdes,pin)` — exactly `reconcileVectors` (§6.16) — emitting `X` for design columns the file does not assert and warning on file columns the program lacks. To let it work from the emitted program alone (no design file needed), the generator shall bake each column's **`(refdes,pin)` identity** into `<design>.c` alongside its display label (the identity is already interned for port columns; this extends it to every column). **Chosen at M2 (2026-07-03):** the identity rides as extra **`refdes`/`pin` string fields on `rt_incol`/`rt_outcol`** (not a parallel table), and tooling reads the baked column set through a runtime **`--columns` dump mode** (the program prints its full column set — one line per column, `DIR KIND REFDES PIN LABEL…`, in row-format order — to stdout and exits), so `tv2txt` works from the compiled program alone with no `.c` text parsing. **`tv2txt` (`web/tools/tv2txt.js`, ESM, outside the `web/js/` `node:test` sweep):** `node tv2txt.js <program> <file.tv>` runs `<program> --columns`, parses the column set, and **reuses `deserializeVectors` + `reconcileVectors` (§6.16)** directly (single-source, FR-109) to align the file's `(refdes,pin)` columns to the program's positional order — inputs default per `defaultInputCell`: `C` for a clock column, `1` for an **active-low** one (FR-115p, M9), `0` otherwise; outputs `X` — then writes the plain-text rows (`in… | out…`) to stdout and reconciliation warnings to stderr, so `node tv2txt.js ./sim d.tv | ./sim` runs the vectors.
  3. **M3 — sequential + memory:** delivered in steps. **Step 1 (landed 2026-07-03):** registered `.R` outputs on the global `clock:` pin, incl. global AR/SP (FR-079), lowered in `cgen.js` as per-instance `reg_<refdes>[]` state with a rising-edge latch in `gen_latch` mirroring `sim.js` `updateRegisters` (D input latched via `combExpr`, LHS-negation/enable applied at drive time as `evalOutput`); the runtime's sequential vector path (reset preamble, ordered rows, scripted `C` pulses) was already in place from M2, so no runtime change was needed. First sequential parity pair: `examples/simple174` (74174 hex-D FF with async `/MR`). **Step 2 (landed 2026-07-03):** per-output `.CLK` with async `.ARST`/`.APRST` (FR-079a) — independent clock domains and async set/reset, lowered alongside the global-clock family in one part (each self-clocked output carries its own `prevClk_<tag>_<k>` edge; global AR/SP restricted to the global-clock register indices). Runtime again unchanged. Second sequential parity pair: `examples/2-bit-SR` (7474 dual D-FF shift register). **Step 3 (landed 2026-07-03):** memory (RAM/ROM, FR-114d). The memory core (`memory.js` `createMemoryCore`) is re-expressed in `runtime.c` — `mem_decode`, `mem_write_all` (RAM WE/ 0→1 edge, in the latch phase alongside register latching), `mem_drive_all` (CE//OE//WE/ gating, in the contribution phase alongside `drive_builtins`), and `mem_reset` (RAM power-up U, ROM seeded from baked bytes via `loadBytes` semantics) — **runtime-owned**, driven from a `gen_mems[]` table (const wiring + `data_label` + baked ROM bytes) exactly like the other built-ins; the per-instance mutable store lives in the runtime, not the generated file. `cgen.js` emits the `gen_mems` entries and bakes ROM contents from the `romContent` map (FR-116a; all-U with a warning when a ROM's file is absent). Only sub-design instances remain refused (FR-116). Memory parity pairs: `examples/rom-demo` (R8X8 ROM + `rom-demo.hex`) and `examples/ram-demo` (1-bit RAM, tri-state data buffer released on read, dummy clock for sequential persistence). **M3 is complete.**
  4. **M4 — free-run + VCD** (scoped 2026-07-03: FR-117a, FR-118). **Free run (`--cycles N`, FR-117a):** a second, runtime-only drive path — instead of scripted clock/reset levels, the built-in drivers compute each clock's FR-084 square wave and each reset's FR-071b window from a simulated-time counter (`t` in unit steps, incremented by `rt_step`), exactly as `sim.js` evaluates those built-ins from `simTime`; the runner advances `N × clockPeriod` steps (`clockPeriod` per FR-071b's single-clock rule) with no settle loop, then prints the `LABEL=v` final observable dump (four-state, column order) to stdout. **No generator change:** the tables already bake `period_ns` (`rt_clock`) and `cycles` (`rt_reset`); `--cycles`/`--vcd` parsing, the time-driven drive path, the dump, and the VCD writer are all `runtime.c`. **VCD (`--vcd <file>`, FR-118):** works in both modes; header declares `$timescale 1ns` and one scalar signal per observable column; after every `rt_step` the runtime samples the columns and emits `#<t>` plus changed values (`0/1/U/Z` → `0/1/x/z`). Delivered in two steps, both landed 2026-07-03 — free run (parity-checked against the slow simulator run free for the same `N × clockPeriod` steps on `examples/counter` and `examples/simple174`), then VCD (initial `#0` power-up dump, change-only records; signal names are column labels with whitespace → `_`, ids bijective base-94). Runtime-only as designed — no generator change. **M4 complete.** **Free-run parity leg (added 2026-07-03):** `parity.js` additionally checks FR-117a for every `examples/*.json` design the generator accepts, `.tv` or not — the slow simulator runs free (`buildSimulation`, time-driven built-ins) for `8 × clockPeriod` unit steps (8 cycles clears the default 3-cycle reset window; `clockPeriod` per FR-071b's single-clock rule), its observable column set is rendered as the FR-117a `LABEL=v` dump, and the compiled program's `--cycles 8` stdout is line-diffed against it.
  5. **M5 — runtime ROM loading** (scoped 2026-07-03: FR-117b). ROM contents move from generate-time baking to a **startup load** in `runtime.c`, so a content file can change without regenerating. **Generated tables:** `rt_mem` gains `refdes` and `rom_file` (the `mem` block's path, FR-114f) and loses `rom`/`rom_len`; `cgen.js` stops consuming `romContent` (signature `generateC(design)`); `app.js` needs no change — it never actually wired the specified `loadRomContents` preload (a latent all-U-ROM bug in app-generated programs, found and mooted at M5). This is a `gen_`/runtime **interface change**: programs generated before M5 must be regenerated once. **Runtime:** `mem_load_all`, called from `rt_init` — per ROM, resolve the source (`--rom REFDES=FILE` override, else `rom_file` as recorded, else its basename in the cwd), parse per FR-114e (extension-selected `.bin`/`.hex`, hex = whitespace-separated byte tokens), pack little-endian `ceil(w/8)`-byte words into a runtime-owned byte buffer (partial trailing word dropped, over-capacity reported to stderr and truncated), any failure → stderr + exit 2 (an unresolvable `rom_file` names the refdes, both paths tried, and describes `--rom`); `mem_reset` seeds each ROM from that loaded buffer (the per-row combinational reset re-seeds from it, not from any file re-read). `main()` parses repeatable `--rom REFDES=FILE` before `rt_init`. **Parity:** `parity.js` keeps `loadRomContentsFs` for the JS engine only and points the program at the same file via `--rom` (its temp-dir cwd resolves neither baked path), exercising the override path on `rom-demo`.
  6. **M6 — hierarchy** (scoped 2026-07-04: FR-116 hierarchy rework). Fast-engine flattening: `onGenerateC` flattens (chrome wiring above); `generateC` gains `{ columnsFrom }` (generator paragraph above); the former X-instance/off-sheet refusals become internal unflattened-input guards; cgen's `SUBUNIT_PKG_RE` goes prefix-tolerant. **Runtime:** `rt_clock` gains no fields — the vector runner refuses at startup when any clock's `gen_labels` entry contains `/` (a clock's label is `<refdes>.OUT`, so a slash means a hierarchical refdes — hidden clock, FR-115e analogue; stderr names the clock and points at `--cycles`, exit 2); free-run mode unchanged. **Parity:** `parity.js` flattens the slow leg (Node `loadChild` reads relative to the design file's directory) and generates from the same FlatDesign with `columnsFrom` = the root; a hierarchical parity pair (a parent embedding a child) joins `examples/`. `engine/galasm.js` (`compileBehavior`, compiled-output shape), `model/netlist.js` (`buildNets`), `engine/vectors.js` (`deriveColumns`), `engine/sim.js` (semantic reference for the runtime), `engine/memory.js` (memory semantics reference; `parseRomBytes` as the FR-114e parsing reference), `chrome/dialogs.js` (`openFileDialog`), `chrome/fileops.js` (`dirOf`), `api.js` (save + static fetch), `chrome/toolbar.js`, `app.js`.
  7. **M7 — persistent RAM** (scoped 2026-07-09: FR-117c). Fast-engine RAM save files, the write-direction complement of M5's runtime ROM load. **Generated tables:** `rt_mem` gains `ram_file` (the `mem` block's `ramFile` path, FR-114f) and `ram_load` (the `ramLoad` flag); `cgen.js` bakes them for RAM instances and **drops the FR-114g refusal** (a plain RAM bakes `ram_file` NULL / `ram_load` 0 and generates unchanged). A `gen_`/runtime **interface change**: pre-M7 programs regenerate once. **Runtime:** `mem_load_all` seeds a load-on-start RAM the same way it seeds a ROM — reusing the `.bin`/`.hex` reader — but **non-fatally** (a read/format failure reports to stderr and leaves the RAM all-U, per FR-114g; the reader gains a fatal/non-fatal mode, and `mem_reset`, which already seeds any device with loaded bytes, seeds the RAM); a new `mem_save_all` dumps each save-file RAM's full store little-endian (U→0, format by extension — the `dumpBytes`/`ramFileBody` analogue) and `main()` calls it after the run in **both** modes (never after the hidden-clock refusal, which exits before running). No `--ram` override — the path is baked (contrast `--rom`). **Parity:** a save-file-RAM design (`examples/ram-persist.json`, a clock-driven write onto a loaded image) joins `examples/`, checked by a dedicated `parity.js` leg (`checkRamPersist`): seed the RAM's baked save file with a prepared image, run **both** engines free for the shared cycle count, and require the file the fast program writes back to equal the slow simulator's final `core.dumpBytes` (via `ramFileBody`) — covering the new `mem_load_all` RAM branch and `mem_save_all` against the slow load/dump reference. Only **free run** is compared: a slow-engine test-vector run never persists (FR-114g), so it has no vector-mode counterpart. Persistent-RAM designs are routed to this leg and **excluded** from the generic free-run leg (whose fileless all-U run would otherwise emit a misleading "cannot load").
  8. **M8 — clock-source ports** (scoped 2026-07-31: FR-094f). The fast engine's leg of the clock-source-port feature, required for FR-107 parity — a design clocked through a marked port must transcribe identically on both engines. **Generated tables:** `deriveColumns` now hands the generator a `kind:"clock"` column whose refdes is a **port**, which has no `gen_clocks` entry; `cgen.js` emits it as a new column kind **`RT_COL_PORT_CLOCK`** whose `ref` is a **net index** (like `RT_COL_PORT`, and interning the same `refdes.pin` label), and bakes a `gen_clockport_count` beside `gen_clock_count`/`gen_latch_count`. **Deliberately not** synthesized as a fake `gen_clocks` entry, which is the shorter change but would make `gen_clock_count > 0` and thereby give the port a free-running FR-084 square wave in `--cycles` mode and a `clock_period()` vote — behavior the slow engine does *not* have (FR-094f keeps a marked port out of the interactive/free-running path), so the two engines would diverge outside vector mode where no parity leg would catch it. **Runtime (`runtime.{h,c}`):** the new enumerator; `apply_inputs` sets `port_stim[i]` for it (`C` reads low until pulsed) and the driver pass contributes it exactly as `RT_COL_PORT`; the row pulse loop dispatches on kind (`gen_clocks[ref].level` vs `port_stim[i]`); `preamble()` walks `gen_incols` for clock-port columns and drives them through its low/high/low phases alongside `gen_clocks`; `sequential` becomes `gen_clock_count > 0 || gen_clockport_count > 0 || gen_latch_count > 0`; `parse_row`'s `C`-legality test, `col_net`, and the `--columns` kind name each admit the new kind. A `gen_`/runtime **interface change**: pre-M8 programs regenerate once (the M5/M7 precedent — the checked-in `examples/2-bit-adder.c` and `examples/74163.c` are pre-M8 and no longer link until regenerated). The hidden-clock startup refusal keeps scanning `gen_clocks` labels for `/`; a hierarchical clock **port** cannot reach the generator, since `columnsFrom` is the root design (only top-sheet ports become columns), so no second scan is needed. Two small shared helpers keep the two kinds indistinguishable to the runner: `is_clock_col(i)` (a column whose cells accept `C` and that the preamble pulses) and `set_clock_col(i, v)` (drive that column's net, dispatching generator vs port) — every phase that moves a clock goes through them. `--columns` reports a clock-source port as KIND **CLOCK**, not PORT: KIND tells a consumer what the column's *cells* accept (`tv2txt` defaults a CLOCK cell to `C`), and on that question a marked port is a clock; how it reaches its net is internal. **Parity:** `examples/port-clock.json`/`.tv` joins the FR-107 harness — a 74174 clocked entirely through a marked port, with a power-on reset built-in so the preamble's port pulses are covered, and rows exercising `C`, a held level, and a cross-row `0`→`1` edge. **M8 complete** (2026-07-31).
  9. **M9 — active-low column fill** (scoped 2026-08-01: FR-115p). The converter's leg of the inactive-level default. FR-115p requires `tv2txt`'s fill for a column a `.tv` file omits to match the panel's, "so both engines are fed identically (FR-107)", and `tv2txt` works from the compiled program alone. **The problem:** the rule reads a `portN`'s **instance base label**, and only the *per-bit* label (`base + i`) is baked — `/CS` survives the trip, `CS/` does not — while adding a BASE field to `--columns` is not free either, since LABEL is already the free-text remainder of the line and two space-bearing fields cannot both be positional. **Chosen:** bake the **answer**, not the input. `cgen.js` reads the **`activeLow` stamp** `deriveColumns` already put on each input column (§6.16, FR-109 — the predicate `isActiveLowName` is still written once, in `vectors.js`, and evaluated once, at column-derivation time, where the design is in hand; the generator imports no predicate and re-derives nothing) and emits it as a new final `rt_incol` field **`active_low`** (`0`/`1`); `runtime.c`'s `--columns` prints it as a fixed-width token **before** the label — `IN <KIND> <ALOW> <REFDES> <PIN> <LABEL…>` — which keeps the line parseable with one free-text field, and `runtime.h` documents it. `OUT` lines are unchanged (FR-115p governs input cells only, and `tv2txt` already branches on DIR first). `tv2txt.js` parses the token onto `col.activeLow`, and `reconcileVectors`' `defaultInputCell` then does the rest with no converter-side rule of its own. **Rejected:** recovering the base by stripping the known bit index off each per-bit label — it inverts `deriveColumns`' label formatting in a second place, exactly what §6.16's `bitGroups` bullet warns against; and leaving the gap, which would make the panel and the converter disagree silently on a trailing-slash multi-bit port. A `gen_`/runtime **interface change**: pre-M9 programs regenerate once (the M5/M7/M8 precedent). **Parity:** unaffected by construction — `parity.js` reconciles once with `reconcileVectors` and feeds the *same* rows to both engines, so the new defaults reach both or neither; it never calls `tv2txt`. Rows whose columns a corpus `.tv` omits change value where the label is active-low, and both engines change together.
  10. **M10 — free-run quiescence skip** (scoped 2026-09-23: FR-117d). On `examples/cpu` only 7.7% of free-run unit steps change any net: a 100 ns clock period settles within a handful of units after each edge, and every later unit re-evaluates the whole design to the same answer. **Fixed-point detection:** `rt_step` computes the net-change flag exactly as before (its return value, which `rt_settle` depends on, is unchanged) and separately records whether the step was a full fixed point — no net changed **and** the latch phase changed no state. The latch phase reports this itself: `gen_latch` now **returns `int`**, nonzero when any generated state (`reg_`, `regprev_`, `prevClk_`, `latch_`) took a different value, via a generated `rt_upd` store that compares before writing; `mem_write_all` and `uart_step` report a change to `prev_we`/`uart_prev_clk` (a store write or UART byte happens only on such an edge, so it implies one). This is a `gen_`/runtime **interface change**: programs generated earlier must be regenerated (the M7/M8 precedent). **The skip:** `rt_run_free` loops `while (sim_time < end)`, and after a fixed-point step evaluated at time t it sets `sim_time` to the earliest t' > t at which a time-driven built-in's output differs from its output at t, capped at `end`. A clock's output is `(t mod p) < p/2` (p clamped to ≥ 2, the `drive_builtins` rule), so its next change is the next multiple of p/2 boundary: `t - r + p/2` when r = t mod p < p/2, else `t - r + p`. A reset's is `cycles × clockPeriod` while t is below it, else never. Switches, pulls and port stimulus are constant in free run. The steps skipped are exact no-ops: they would recompute the same contributions and nets, rewrite the same conflict flags without a new onset report, sample no VCD change, and latch nothing. **Why net quiescence alone is not enough:** `gen_drive` reads a register's feedback through `regprev_`, refreshed at the top of each latch phase. A register that latches behind a disabled (`.E`) output changes no net in that step, but the next step's `regprev_` differs and can change a combinational output. Checking the latch state closes that gap exactly, and costs only the latch phase, which is ~1% of the profile. **Verification:** the FR-107 parity legs, which compare free runs against the slow simulator; plus the `examples/cpu` fib image's final dump and a VCD trace of the whole run compared byte-for-byte against the pre-M10 runtime.
  11. **M11 — free run by default; `-v` selects vectors** (scoped 2026-09-24: FR-117, FR-117a). `main()` picks the mode from its flags: `-v`/`-vectors`/`--vectors` → `rt_run_vectors()` on stdin; otherwise free run, bounded by `--cycles N` or, without it, unbounded. `-v` with `--cycles` is a usage error. `--columns`, `--vcd` and `--rom` are unchanged. **Unbounded run:** `rt_run_free(0)` means no end. A SIGINT handler (installed only for free runs, so a vector run still dies on Ctrl-C) sets a `volatile sig_atomic_t` stop flag. The step loop checks it before each step, so the step in progress completes and the run then ends through the ordinary bounded-run exit path: UART flush, `LABEL=v` dump, `mem_save_all`, VCD close, exit 0. A SIGINT during a bounded run ends it early by the same path. When the quiescence skip (FR-117d, M10) finds no future built-in change (`next_builtin_change` returns `LONG_MAX`) in an unbounded run, the design can never change again, so the loop sleeps (`sleep(1)` until the flag is set) instead of spinning. `sleep` is the one POSIX call in the runtime, beside C's `signal`. **Tooling:** `parity.js` passes `-v` on its vector legs, and `tv2txt`'s usage line becomes `node tv2txt.js ./sim design.tv | ./sim -v`. A program generated earlier keeps its own `runtime.c` and so its old behavior until regenerated.
  12. **M12 — fixed driver slots** (scoped 2026-09-24: FR-116a amended). Profiling `examples/cpu` at `-O2` after M10 put about 14% of run time in the out-of-line `rt_contrib` and about 26% in `rt_step`, mostly resetting `head[]` and walking per-net linked lists of contributions rebuilt every step. **Slots:** the generator records every driver, in the global **contribution order** (the `gen_drive` text in order, then the runtime's `drive_builtins` order — pulls, switches, clocks, resets R then /R, port-stimulus input columns in column order — then memory data bits, memories in table order, bits 0..w−1). It stable-sorts the drivers by net and numbers them, so each net's slots are contiguous and stay in contribution order. A driver on no net (−1) gets no slot. **Generated tables:** `gen_slot_count`; `gen_net_slot_start[gen_net_count+1]` (CSR: net n's slots are `[start[n], start[n+1])`); `gen_slot_label[]` (a `gen_labels` index per slot); `gen_slot_weak[]` (the pull tier, FR-083); `gen_slot_net[]`. `gen_max_contribs` is removed. The built-in tables carry slots in place of labels: `rt_pull.slot`, `rt_switch.slot`, `rt_clock.slot` (`rt_clock.label` is kept for the vector runner's hidden-clock check, since an unwired clock has no slot), `rt_reset.r_slot`/`rn_slot`, `rt_mem.data_slot` (replacing `data_label`), and `rt_incol.slot` for port kinds (−1 otherwise). **Drive:** generated code writes `rt_drive(slot, v)`, a `static inline` store into `rt_slot_val[]` in `runtime.h`. A driver on no net emits nothing. Every runtime driver writes its slot every step, `RT_Z` when not driving: a deselected or disabled memory writes Z to its data slots, and an unarmed port stimulus writes Z. `reset_state` sets every slot to Z. **Resolution:** `resolve_net(n)` scans the net's slots in order, skipping Z, and tallies the strong and weak tiers exactly as before. It keeps the **first** 0-driving and the **first** 1-driving label, which is what the old newest-first list walk reported, so conflict messages are unchanged. A net with exactly one slot takes that slot's value directly (a lone driver cannot conflict, and a lone pull decides alone), and a net with no slots is Z. Double buffering, `rt_step`'s return value, and the FR-117d fixed-point test are unchanged. **Interface change:** `rt_contrib` is gone and the table layouts changed, so a program generated earlier needs its own `runtime.c` until it is regenerated.
  13. **M13 — event-driven evaluation** (scoped 2026-09-24: FR-110a). After M12 the `examples/cpu` profile was about 74% `gen_drive`: every step recomputed all ~700 drivers, although only about 10 of 399 nets change in a typical step. **Units:** each generated driver is one **evaluation unit** (a GALasm output with its `.E` gating and LHS negation, a decoder output, or a constant-U driver of FR-080), numbered in `gen_drive` text order. A driver on no net has no slot and no unit. While lowering a unit, the generator records every net its expression reads (each literal through `litExpr`, or the decoder's literal helper) and whether it reads instance state: `regprev_`/`reg_` (`.R` feedback and output) or `latch_` (`.L` output). **Generated interface:** `gen_drive` is replaced by `void gen_eval(int unit, const rt_val *curr)`, a `switch` with one case per unit, each ending in `rt_drive(slot, v)`, plus `gen_unit_count`. It also emits a net fanout CSR table, `gen_net_fan_start[gen_net_count+1]`/`gen_net_fan[]`: the units reading each net, deduplicated. In `gen_latch`, each register instance and each latch instance keeps a local change flag. When the flag is set, the block calls `rt_mark_units(deps_reg_<tag>, N)` (or `deps_latch_<tag>`), the units reading that state, and sets the returned `ch` as before. **Runtime:** there are two dirty sets, each a flag array plus a list: units, and nets. `rt_drive` becomes an inline compare-and-store: a slot whose value actually changes marks its net dirty. `rt_step` then runs: (1) the latch phase, unchanged, which marks state-dependent units; (2) `gen_eval` for each dirty unit, then clear the unit set; (3) `drive_builtins` and `mem_drive_all`, still every step, because they are few and only real changes mark nets; (4) resolve each dirty net straight into `curr`, which is safe because resolution reads only slots and every reader of this step's `curr` has already run. A net whose value changes sets the return flag and marks its fanout units dirty for the next step. Then clear the net set, `sim_time++`, `vcd_sample()`, and set `step_fixed` as before. `next_buf` and the swap are gone. **Exactness:** a unit's slot is a pure function of `curr` and its instance state, so it can differ from its last evaluation only if one of those changed. A net's resolution (value and conflict flag) is a pure function of its slots. **Reset:** `reset_state` sets nets and slots to Z, clears both dirty sets and `conflicted`, then marks every unit dirty, so the first step after power-up, and after each combinational vector row's reset, evaluates everything. The FR-117d skip, `next_builtin_change`, SIGINT handling, the vector runner and the VCD writer are unchanged: after a fixed-point step both dirty sets are empty. **Interface change:** a program generated before M13 needs its own `runtime.c` until it is regenerated.

### 6.18 JS: NDL netlist exporter (`web/js/engine/ndl.js` + chrome wiring)

- **Purpose:** render a flattened design as an NDL netlist (FR-119a) — the
  pinout/package/circuit language documented in `docs/netlist-language.md` —
  behind the generic **File ▸ Export…** flow (FR-119).
- **Satisfies:** FR-119, FR-119a. First consumer of the FR-062e `physical:`
  metadata (power pins, NC pins, pincount) outside the parser.
- **Interface:** `generateNDL(design, { name }) → { text, warnings }` — pure and
  synchronous, `design` already flattened (§6.14). Deterministic output: types
  ordered by first use, instances by refdes (natural sort), nets by their first
  exported reference; a given design always exports byte-identical text.
- **Behavior (mirrors FR-119a's clause letters):**
  - **Types → `pinout`.** One block per distinct `typeData` id among exported
    instances, named by the display name (whitespace → `_`, deduped). Signal
    pins emit `pin <number> = <name>`; a leading `/` (active-low) becomes a
    trailing `'` (NDL convention: `/MR` → `MR'`). A type's pin list is merged
    across the instances that share the id — which is what gives a subunit
    package the union of its siblings' unit pins — and that merge is keyed by
    **`name` + `number`**, not by name alone, so a part's repeated `NC` pins
    (FR-062f) each keep their own line instead of collapsing into one. For the
    same reason the resolved number rides on the collected pin record rather
    than in a name-keyed map. (Changed 2026-09-09; the merge was name-only and
    silently dropped every `NC` pin after the first.) When `typeData.physical` is
    present its `power[]` pins emit under their rail names and `nc` pins as
    `NC`; a type with any unnumbered signal pin gets lowest-unused invented
    numbers plus a warning comment in the block (FR-062e's degrade-gracefully
    case, e.g. generated memory devices).
  - **Power.** A synthetic `pinout POWER` / `package POWER PWR` with one pin per
    distinct rail name in use (numbered 1..k); the circuit block wires
    `PWR.<rail> -> <inst>.<rail>` for every physical power pin of every part
    carrying `physical:`.
  - **Ports → connector.** When the flattened design has ports, a
    `pinout <design>_IO` / `package <design>_IO J1`: one pin per distinct
    1-wide port label, `<label>0..(N-1)` per portN (FR-095 naming), numbered
    sequentially in label order. Net references to `A-n.P`/`A-n.Pi` rewrite to
    `J1.<label>`/`J1.<label><i>`; same-label ports collapse (FR-094a).
  - **Instances → `package`.** Instances grouped by type id; subunit siblings
    collapse to their package stem via the §6.13/§6.17 rule
    (`/^((?:.*\/)?U\d+)[A-Z]$/` — `U1A..U1D` → `U1`, `X1/U3A` → `X1/U3`), so a
    flattened child's packages stay distinct per instance. Text notes (no pins)
    are skipped entirely.
  - **Nets → `circuit`.** `buildNets(design)` (§6.6); per net, pin refs map
    through the subunit-stem and port rewrites, active-low renames, and
    dedupe; nets with ≥2 exported refs emit a star from the **driver** — the
    first ref whose pin direction is out/tristate/bidir, else the first ref —
    one `driver -> sink` statement per line, preceded by `# net <name>` when
    the net is named. The `->` is documentation of intent (NDL §5.2); star
    orientation is why direction matters here at all.
  - **Virtual built-ins.** clock/switch/indicator/indicator8/pullup/pulldown/
    reset — and, added 2026-07-07, tgate/relay (FR-071g/FR-071h), and, added
    2026-09-21, hexdisplay (FR-071j), and, added 2026-09-22, decoder (FR-071k,
    which unlike the rest drives real logic but still has no package) — instances
    have no physical package: each emits a comment line in the
    circuit block (`# virtual: A-3 (clock) OUT -> U1.CP, …`) naming every net
    pin it drives or observes — for a switch element, its control pin's net and
    its contact terminals' nets (`# virtual: A-4 (tgate) EN=…, A=…, B=…`) — so
    the information survives the export without
    inventing hardware. Ports are **not** virtual (they became `J1`).
- **Chrome wiring (`chrome/dialogs.js`, `chrome/toolbar.js`, `app.js`):** the
  File menu gains **Export…** (`onExport`), disabled like Generate C while
  `state.simulating` or `state.vectorPanelOpen` (FR-119). `app.js` handles it:
  `exportFormatDialog()` (dialogs.js — a modal with a format `<select>`
  listing `NDL netlist (.ndl)` only, OK/Cancel) → `flatten(store.design,
  loadDesign, { rootPath: savePath })` (§6.14; refusal posts to the tray and
  aborts) → `generateNDL(flat, { name: designName })` → `openFileDialog` in
  save mode (`.ndl` extension, seeded at the project root per FR-121h, default
  `<base>.ndl`) → `saveTextFile` (`POST /api/v1/file/save`, §6.4). Warnings
  post to the message tray (FR-074).
- **Tests (`web/js/engine/ndl.test.js`):** a small hand-built flat design (two
  ICs incl. a subunit pair and `physical:` blocks, a port, a clock, wires
  giving multi-pin nets) asserting: pinout lines incl. power/NC and active-low
  rename; invented-number warning for a numberless type; package grouping and
  subunit stem collapse; connector pinout and reference rewrite; power rail
  wiring; driver-first star statements; virtual-builtin comments;
  determinism (two runs byte-identical).

### 6.19 JS: projects (`web/js/chrome/project.js` + store/fileops/dialogs/app wiring)
- **Purpose:** the client side of the FR-121 **Projects** group: the current
  project as store state, the New/Open/Duplicate Project lifecycle, the
  design/data boundary rules, and project-relative data paths. This section
  names the concrete reworks the group makes to §6.10–§6.12, §6.14, and
  §6.16–§6.18.
- **Satisfies:** FR-121, FR-121a–FR-121j; the FR-121-driven reworks of
  FR-004a, FR-044, FR-047, FR-049, FR-050, FR-052, FR-053, FR-097a, FR-114e,
  FR-114g; and the Phase 2 reworks of FR-002, FR-007, FR-007a, FR-088.
- **Background (why this shape):** the FR-120 per-project component-scope
  design was reverted in full (CHANGELOG 2026-07-12) — its complexity all came
  from the project being *implicit*. Naming the project as a first-class,
  directory-backed value dissolves that: the reserved `components/`
  subdirectory (FR-121) is where per-project component types live. **Phase 2
  (FR-121i) is now implemented** on this foundation — see "Project-local
  component types" below — and stays small precisely because the project is
  explicit and always current (FR-121c), so the server just scans
  `<current project>/components/` per request with no scope-follows-file
  plumbing.

**Project-local component types (Phase 2, FR-121i).** The client library is a
**two-tier merge**: the read-only shared library fetched once at bootstrap
(§6.2/§6.12), with the current project's `components/` types layered on top.
- **Fetch.** `api.components(projectDir?)` (§6.12) calls
  `GET /api/v1/components?project=<dir>`; the server returns `shared ∪ project`
  and per-file `warnings` (posted to the tray, FR-074). With no project the call
  omits `project` and returns the shared library alone (startup, FR-121c).
- **Reload triggers.** `setCurrentProject` (and the New/Open Project and
  open-design paths that call it) re-fetches the merged library for the incoming
  project and rebuilds the palette, discarding the outgoing project's local
  parts; **Refresh Types** (FR-088, §6.11) additionally re-fetches so
  externally-added/-edited `components/` files go live. The palette keeps FR-006
  ordering — authored parts are free-form-named and sort within that group; no
  separate region.
- **Create.** The New GAL / New MEM create call (§6.11/§6.12) now passes the
  current project dir; the server writes under `<project>/components/` and refuses
  an `id`/filename that collides with the project **or** the shared library
  (FR-007a/FR-121i). On success the client appends the tile live (FR-007a), no
  re-fetch needed.
- **Non-goals.** No auto-migration of parts already in the shared startup
  directory (the two example RAM types authored under the old behavior are moved
  by hand if wanted, FR-121i); no filesystem watching beyond Refresh Types.

**Current project (store state, FR-121).** `store.state.project` (§6.10):
`null` or `{ dir, name, manifestFile, mainDesign }` — the client-side mirror of
the server's `ProjectInfo` (§6.5a) minus its warnings, which are posted to the
message tray at fetch time. At most one is current; the server holds no
open-project state.

**Module `web/js/chrome/project.js`.** Pure helpers (unit-tested in
`project.test.js`) plus a `makeProjectOps({ store, dataDir, fileops, post })`
factory whose ops `app.js` wires into the File menu:

- `isManifestName(name)` — case-insensitive `-manifest.json` suffix test,
  mirroring the Go `IsManifestName` (§6.5a). Used by the design-save validator
  (below) and `resolveProjectPick`.
- `resolveProjectPick({ path, isDir })` — pure mapping of an Open Project pick
  to `{ dir, designPath|null }`: a folder → itself; a manifest file → its
  containing folder; a design file → its containing folder plus that design
  (FR-121b's three accepted forms).
- `absoluteDataPaths(designObj)` — pure scan of a **saved** design object's
  `components[].typeData.mem` for absolute `romFile`/`ramFile` values,
  returning `[{ refdes, path }]`. By FR-121g an absolute mem path in a saved
  design is by construction outside its project, so this is exactly the
  Duplicate Project shared-data warning scan (FR-121f).
- `setCurrentProject(dir, info?)` — fetches `api.projectInfo(dir)` when `info`
  is not supplied, calls `store.setProject({dir, name, manifestFile,
  mainDesign})`, and posts each `warnings` entry to the tray (FR-074:
  extra manifests, unparseable manifest, dangling main design — FR-121a).
- `newProject()` (FR-121b) — FR-049a dirty guard → location+name prompt:
  `openFileDialog({ mode:"save", title:"New Project", startPath: dataDir
  (FR-050), exts:["-"], saveExt:null })` (§6.11: directories-only listing, no
  extension appended; the typed name is the folder name) →
  `api.projectCreate(path)` (a 409/exists or other failure posts to the tray
  and aborts) → `setCurrentProject` from the response → replace the canvas
  with a fresh empty design named after the project (FR-121b — the folder
  name, superseding the FR-045 default in this flow, so the first save
  prefills `<project>.json`; `savePath` null) and clear the nav stack — the
  new empty project is current with a new design in it (FR-121c).
- `openProject()` (FR-121b) — dirty guard → pick dialog
  `openFileDialog({ mode:"open", title:"Open Project", startPath: dataDir,
  allowDir:true, includeManifests:true })` (remembered directory applies,
  FR-052a) → `resolveProjectPick` → `api.projectInfo(dir)` →
  `designPath := picked design ?? (info.mainDesign ? dir + "/" + mainDesign :
  null)`. If `designPath` is set → `fileops.loadIntoStore(designPath,
  { projectInfo: info })` — success establishes the project (containing-folder
  rule below) with the prefetched info, including the FR-022a auto-fit; a load
  failure aborts the whole action with a tray report. If no `designPath` →
  `api.listDir(dir)` (defaults: `.json`, manifests excluded) decides between
  two endings (§3.1 A9, amended 2026-08-06):
  - **the project holds at least one root-level design file** → the open-design
    dialog rooted at the project
    (`openFileDialog({ mode:"open", startPath: dir, ignoreLastDir: true })`,
    §3.1 A11); **cancel cancels the whole action** — no project change, no
    canvas change;
  - **the project holds none** (the empty project just created, or one whose
    designs were removed outside the app) → no dialog: `setCurrentProject(dir,
    info)` then the same fresh canvas `newProject` ends with (named after the
    project, `savePath` null, nav stack cleared), so the first save prefills
    `<project>.json` and the first-save rule records it as `mainDesign`
    (FR-121a).

  A `listDir` failure is non-fatal and falls back to presenting the picker.
  Subdirectory contents do not count as designs: the layout is flat (FR-121).
- `duplicateProject()` (FR-121f) — requires a current project; FR-049a dirty
  guard **first** (duplication copies files on disk, not the unsaved canvas) →
  destination prompt (the New Project prompt, seeded at the data dir) →
  `api.projectDuplicate(src: project.dir, dst)`. Failure → tray report noting
  the partial destination is left for manual cleanup (no rollback). Success →
  `setCurrentProject` from the response, then open per FR-121b: the (copied)
  manifest's `mainDesign` → `loadIntoStore` it; else the open-design dialog
  rooted at the duplicate — here a cancel leaves the duplicate current with a
  fresh empty design (project-named, as in `newProject`), because the copy has
  already happened (§3.1 A9's noted
  asymmetry). Finally the **shared-data scan**: `listDir(dst)` (designs only —
  manifests are excluded by default) → `loadDesign` each → `absoluteDataPaths`
  → one tray message per hit naming the design file, refdes, and path as
  "still shared with the original project" (a shared RAM save file would be
  overwritten by running the duplicate, FR-114g). Scan failures are non-fatal
  (tray).

**Block import (FR-121j).** Two pieces: a pure-ish closure walk and the op that
drives it. The split of labor with the server is the §8 decision row — the
client owns **design-format** knowledge (what references what), the server owns
**library and filesystem** knowledge (which id lives in which file, what
collides, byte-verbatim copying).

- `blockClosure(rootPath, { loadDesign })` — an `async` walk, injectable
  loader (the `wouldCycle` pattern, §6.14), returning
  `{ designs, data, typeIds, sharedData, warnings, errors }`:
  - `designs` — absolute paths, root first, de-duplicated, in discovery order:
    the root, its transitive sub-design `childPath`s (resolved against **each
    file's own** directory, since they are stored parent-relative, FR-098) and
    its transitive off-sheet `target.file`s (bare same-folder names, FR-101).
    One queue serves both kinds — a peer sheet's embeds and an embedded child's
    peers are reached alike, matching what `flatten` pulls in at Run (FR-102/
    FR-103).
  - `data` — `[{ src, rel }]` for each **relative** `typeData.mem.romFile`/
    `ramFile` (in-project by construction, FR-121g), `rel` preserved verbatim so
    the copied design's reference still resolves; de-duplicated by `rel`.
  - `typeIds` — every non-sub-design instance's `typeData.id`, de-duplicated.
    The client cannot tell a shared type from a source-project-local one (the
    merged palette hides the tier, FR-121i), and does not try: it sends the
    whole set and the server keeps what it can resolve to a source file.
  - `sharedData` — `[{ design, refdes, path }]` for each **absolute** mem path,
    i.e. `absoluteDataPaths` per design, reported post-copy in Duplicate's
    words (FR-121f/FR-121j).
  - `errors` (abort, nothing sent) — the root fails to load or is not a design
    (no `components` array); any closure member is not a root-level file of the
    source project (`dirOf(member) !== dirOf(rootPath)`) — the flat-source rule,
    named with its referrer so the message is actionable.
  - `warnings` (proceed) — a **child** that fails to load (a broken link is
    already the source's condition, FR-099a; the copy is faithful to it), a
    relative data path escaping the source project, and a root with no ports
    (`designInterface(rootObj)` empty — it cannot be embedded, FR-095/FR-097a).
- `importBlock()` — requires a current project; **no dirty guard** (the canvas
  is untouched, FR-121j). Pick via
  `openFileDialog({ mode:"open", title:"Import Block", startPath: dataDir })`
  (remembered directory, FR-052a) → refuse a pick inside the current project →
  `blockClosure` → post warnings, abort on errors → one
  `api.projectImport({ srcProject: dirOf(pick), dst: project.dir, designs,
  data, typeIds })` → post the server's warnings, then a single summary line
  naming the counts and the copied file names → post the `sharedData` lines →
  `reloadLibrary(project.dir)` so imported `components/` types reach the palette
  without a Refresh Types (FR-121i). Every failure — closure error, 409
  collision list, copy failure — is a tray report that leaves the project
  exactly as it was (nothing copied, except the noted mid-copy case).

**fileops rework (`chrome/fileops.js`).**
- `save` — the first-save / Save As prompt is `startPath:
  store.state.project.dir` (FR-047/FR-049/FR-121h) with the `validate` hook
  (§6.11): reject a name matching `isManifestName` (FR-121a) and a resolved
  path outside `project.dir` (FR-121e), inline in the dialog plus a tray post
  (FR-074). Serialization additionally runs `relativizeDataPaths(out, baseDir,
  project.dir)` (below). After `markSaved`, **main-design recording**
  (FR-121a): if `project.manifestFile` is set and `project.mainDesign` is not,
  read the manifest (`api.loadDesign` of the manifest path — it is plain
  JSON, the `.tv` precedent), set `mainDesign` to the saved file's base name,
  write it back (`api.saveDesign`), and `setProject` the updated value;
  any failure here is non-fatal (tray). Consequently no save ever changes the
  current project (FR-121e).
- `loadIntoStore(absPath, { projectInfo } = {})` — after the childPath
  absolutization it runs `absolutizeDataPaths(loaded, baseDir)` (FR-121g);
  reports each **legacy outside-project child reference** once via the tray
  (FR-121d; containment is checked against `dirOf(absPath)`, which under the
  flat layout *is* the project root of the design being loaded); and on
  success applies the **containing-folder rule** (§3.1 A10): if there is no
  current project or `dirOf(absPath)` differs from `project.dir`, it calls
  `setCurrentProject(dirOf(absPath), projectInfo)` — `projectInfo` avoids a
  duplicate fetch when Open Project already has it. Plain `open()`, `descend`,
  `followTarget`, and `back` are otherwise unchanged; project switching falls
  out of the shared load path (FR-121b/FR-121d).
- `addSubDesign` — picker seeded at the project root (FR-121h); refuses a
  chosen file outside `project.dir` with a toast (FR-121d/FR-097a), before the
  existing cycle check (§6.14).
- `save`, `newDesign`, `addSubDesign` early-return with a tray message when no
  project is current (defense in depth — the chrome already disables them and
  the store lock refuses dispatches, §6.10/§6.11).

**Data-path conversion helpers (`model/persist.js`, FR-121g).** Two pure,
unit-tested functions beside `serializeDesign`/`deserializeDesign` (POSIX
forms; the fileops path helpers' existing Windows caveat applies):
- `relativizeDataPaths(serialized, baseDir, projectDir)` — for each component
  whose `typeData.mem` carries an absolute `romFile`/`ramFile` **inside**
  `projectDir`, replace it with `relPath(baseDir, p)`; paths outside the
  project stay absolute (the loose data boundary, FR-121d). **Copy-on-write**
  (`{...c, typeData: {...td, mem: {...}}}`) because `serializeDesign` shares
  the live component objects — the portDir-stamping precedent (§6.14) — so
  the in-memory model keeps its absolute paths.
- `absolutizeDataPaths(design, baseDir)` — any relative `romFile`/`ramFile` →
  `resolveRel(baseDir, p)`, mutating the just-deserialized load copy in place.
  A legacy absolute in-project path loads as-is and comes back **relative**
  after its next save (FR-121g's rewrite-on-save rule, free from
  relativization being unconditional at save).

Consumers are unaffected: the run-time reads/writes (FR-114e/FR-114g), the mem
properties/dialog, and the C generator's baked paths (FR-117b/FR-117c) all see
the resolved absolute in-memory form. `serializeDesign` itself stays verbatim,
so a backup snapshot (§7.4) stores absolute paths — correct for same-session
recovery (the childPath precedent). The component-library YAML's `mem:` block
(§7.6) keeps the absolute path captured at creation — FR-121g governs only the
**design file**; the per-instance `typeData.mem` copy is what designs
round-trip. Node tooling needs no change: `parity.js` already resolves a
relative `romFile` via its basename-in-the-design's-directory candidate
(§6.17 M2), which is exactly where a project-relative path points under the
flat layout.

**API client (`api.js`).** `projectInfo(dir)`, `projectCreate(path)`,
`projectDuplicate(src, dst)`, `projectImport(plan)` (thin wrappers over §6.4's
endpoints); `listDir(path, exts, { includeManifests } = {})` grows the
`manifests=1` query.

**Dialog-seeding summary (FR-121h).** Save-mode dialogs seed at the current
project root: design first-save/Save As (§6.11), `.tv` save (§6.16),
Generate C… (§6.17), Export… (§6.18) — for the last three this is the same
directory their former `dirOf(savePath)` defaults produced under the flat
layout, now stated once as the project rule and defined even for an unsaved
design. The ROM-content and RAM save-file pickers seed at the project root but
may navigate anywhere (FR-121d, §6.14). Open-mode dialogs keep the
remembered-directory rule (FR-052a) unchanged, except the FR-121b main-design
picker (`ignoreLastDir`, §3.1 A11).

- **Error handling:** every project-op failure (create/duplicate/import/info
  fetch, manifest read-modify-write, shared-data scan) posts to the message tray
  and
  leaves the store consistent — a failed Open Project changes nothing (§3.1
  A9); a failed Duplicate leaves the previous project current and names the
  partial destination; a refused Import copies nothing and changes nothing
  (FR-121j). Manifest problems are never fatal (FR-121a).
- **Dependencies:** `store.js`, `api.js`, `chrome/dialogs.js`
  (`openFileDialog`), `chrome/fileops.js`, `chrome/statusbar.js`
  (`postMessage`), `model/persist.js` (path helpers, `inDir`),
  `model/subdesign.js` (`designInterface`, for the no-ports import warning).

### 6.20 JS/C: magic UART + Console panel (`web/js/engine/uart.js`, `chrome/console.js` + builtins/sim/canvas/cgen/runtime/store/toolbar/app wiring)

- **Purpose:** a built-in, output-only character device (requirements §3.26) and the
  slow simulator's console surface for it.
- **Satisfies:** FR-122, FR-122a, FR-122b, FR-122c, FR-122d (and FR-107/FR-078 for it); the Console's **tab** (FR-123) and the area's height (FR-115n) are §6.16a's.

**Component kind — a fixed built-in, not a metatype.** The UART is byte-fixed with
no parameters, so it is a built-in in `builtins.js` `BUILTIN_DEFS` (like the
transmission gate/relay, FR-071g/h), **not** a server-persisted generated metatype
like the memory device (FR-114). Consequences: **no Go server change**, no dialog, no
library YAML; a placed instance round-trips through a save via its embedded
`typeData` (FR-057) like any built-in. The type entry (`builtins.js`, FR-122/FR-122a)
carries `name:"uart"`, `renderType:"uart"`, `title:"magic UART"`, pins
`D0..D7` (`BIT_PINS("D","left","in",8)`) plus `CS/`,`CE/`,`CLK` on the opposite edge,
one `pinGroups` entry `DATA`, and **no** `properties` and **no** `BEHAVIORS` entry —
its behavior reads input nets and keeps state, the same reason `memory.js` is a
separate core rather than a source-only `BEHAVIORS` function.

**Behavior core (`web/js/engine/uart.js`, FR-122b).** Pure, DOM-free, net-free —
the `memory.js` analogue. `createUartCore() → { clockStep(read, emit), peek() }`,
where `read(pinName)→V` is supplied by `sim.js` (previous-step net value, Z→U, unit
delay FR-078) and `emit(byte)` is the side-effect sink (byte 0..255, called at most
once per `clockStep`). It holds `prevClk` (power-up `VU`) and the latched `reg`.
`clockStep`: normalize `CLK`; on `prevClk===V0 && clk===V1`, and **only** if
`norm(read("CS/"))===V0` and `norm(read("CE/"))===V0`, assemble the byte from D0(LSB)
…D7(MSB) with any non-`V1` bit as 0 (U→0, FR-114g), store it, and `emit`; update
`prevClk`. Any uncertain/deasserted control ⇒ no emit (FR-122b — a character is
irreversible, so unlike memory this is conservative, not pessimistic). Unit-tested in
isolation (`uart.test.js`).

**Slow engine (`sim.js`, FR-122b).** `buildSimulation` gains an `onConsole` option
(default no-op). For each instance with `renderType==="uart"` it builds a
`{ kind:"uart", refdes, core:createUartCore(), read }` entity, reusing the same
per-pin previous-step `read` closure the memory entity uses. In `step()`, in the
latch phase beside the memory `writeStep` loop, it calls
`e.core.clockStep(e.read, onConsole)` for each UART entity. The UART deposits **no**
contributions (drives nothing) and adds no driver. Emission order across UARTs within
a step follows entity order (deterministic, for stable parity). `createSim.run()`
passes `onConsole: (b)=>consolePanel.write(b)` and clears the panel at run start
(beside the message-tray clear, FR-076). No change to `stop()`.

**Console panel (`web/js/chrome/console.js`, FR-122c).** A **tab of the docked panel
area** (§6.16a, FR-123), the peer of the test-vector tab (§6.16) and, like it since
FR-115h's 2026-08-02 rework, **modeless — it never contributes to `isReadonly()`** and
coexists with a live run. `createConsolePanel({ store }) → { write(byte), clear(), open(), requestClose(),
isOpen() }` — `open()` and `requestClose()` are the panel handle the dock is given
(§6.16a) and are simply `store.setConsolePanelOpen(true/false)`, the Console having no
document to guard, and `isOpen()` reads `store.state.consolePanelOpen`. The former
`setOpen(bool)`, which set `#console-panel`'s `hidden` from an `app.js` subscription,
is **gone** (2026-08-02, FR-123): the dock owns every host's `hidden`, since an open
Console behind the Test Vectors tab must be hidden with its flag still set, and a
second writer of that attribute would fight the dock through the subscriber list.
`isOpen()` therefore reads the flag rather than the DOM. `write` pushes into an in-memory buffer and schedules a single
`requestAnimationFrame` repaint that flushes the buffer to the DOM, coalescing many
bytes/frame into one update — the "asynchronous, non-blocking, heavily buffered"
requirement (no backpressure ⇒ no overrun). Byte rendering is centralized in
`renderByte(b)`: printable ASCII verbatim, LF→newline, TAB→tab, CR ignored, else
`\xNN`. **Sticky-tail** autoscroll (scroll to bottom after a repaint only if already
at bottom). A **retained-history cap** (`CONSOLE_MAX_CHARS`, e.g. 200 000) head-trims
with a "…output truncated…" marker. `clear()` empties buffer+DOM (Clear button and
Run-start). DOM skeleton (`#console-panel` with `.console-header` holding the title +
Clear — the close ✕ moved to the tab, FR-123 — and a scrolling monospace
`.console-body`) lives in `web/index.html` with CSS, mounted inside `#dock`'s
`.dock-body`; open/close is driven by `store.state.consolePanelOpen`. Accumulated text
and open state are session-only (not saved). Unit-tested where logic allows
(`console.test.js`: `renderByte`, buffering/coalescing, cap trim, sticky-tail, clear).
The unread mark itself is one line inside the rAF repaint over a DOM the unit tests do
not have: its *rule* is tested on the store (`markDockUnread`, §11.1) and its wiring is
a §11.2 manual item. Its **height** is the dock layout's (§6.16a, FR-115n): the bottom
third is only an initial fraction and the area's top edge is a draggable divider that
trades area with the schematic. `console.js` is otherwise unchanged by FR-115n/FR-123
— the **dock** hides its host when another tab is frontmost and owns `flex-basis`, and
the dock learns the panel is open from `store.state.consolePanelOpen`, which the
menu item's `menuInvoke` sets through the panel handle.

**Writing while hidden or closed (FR-122c/FR-123).** `write()` is indifferent to the
tab's state: bytes buffer and repaint into the (possibly hidden) host exactly as when
displayed, so nothing is lost and there is no subscribe-on-open path to get wrong. The
one addition is the **unread mark**: the existing rAF repaint, on any frame that wrote
bytes, calls `store.markDockUnread("console")`, which is a no-op when the Console is
frontmost or closed (§6.16a). Cost is at most one store notification per frame — in
practice one per output burst, since the flag is already set thereafter — never one per
byte, preserving FR-122's non-blocking buffering. Selecting the tab clears the mark via
`setDockActive`; nothing in `console.js` clears or reads it.

**Chrome wiring.** `store.js` gains `consolePanelOpen:false` + `setConsolePanelOpen`
(notifying subscribers) that **does not** feed `isReadonly()`/`blocked()` (modeless);
that setter now routes through the shared tab bookkeeping (`setTabOpen`, §6.16a), so
opening the Console also makes its tab frontmost and closing it hands the selection to
the most recently used remaining tab. `toolbar.js`'s **View ▸ Console** item (rendered
checked when the tab is open) calls `dock.menuInvoke("console")` — open, select, or
close per FR-123 — and stays enabled while simulating (it is meant to be opened during
a run). It reaches the dock through a new `initToolbar({ onConsole })` callback, the
peer of the existing `onTestVectors`, replacing the direct
`store.setConsolePanelOpen(!…)` toggle the item called before 2026-08-02: the toolbar
knows menu items, not tabs. `app.js` instantiates the panel, passes its handle to
`createDock`, and supplies `onConsole: () => dock.menuInvoke("console")`. Nothing
subscribes the panel's visibility to `consolePanelOpen` any more — the dock renders it. `canvas.js` gains a `renderType==="uart"` draw branch (IC-style
box labeled "UART" + pin stubs from the type data), with pin geometry in `symbols.js`
if needed; the same glyph is the palette icon (FR-122a).

**Fast engine (`cgen.js` + `runtime.{h,c}`, FR-122d).** The `gen_mems[]` pattern
verbatim. `cgen.js` emits a `gen_uarts[]` table: for each `renderType==="uart"`
instance, the net indices of `D0..D7`,`CS/`,`CE/`,`CLK` (via `netOf`) plus the
refdes; the UART drives nothing, so `driverCount` is unchanged. `runtime.h` declares
`rt_uart { const int *data; int cs; int ce; int clk; const char *refdes; }`,
`gen_uarts[]`, `gen_uart_count`. `runtime.c` holds per-instance `uart_states[]`
(`prev_clk`, `RT_U` at reset via a `uart_reset` called from `rt_reset`) and
`uart_step()` — called in the **latch phase** beside `mem_write_all`, reusing
`mem_rd(curr,net)` (Z→U, and `-1`→U for an unwired pin): detect CLK 0→1, and if
CS/==RT_0 and CE/==RT_0 assemble the byte (clean-`RT_1` bits only) and `putchar` to
stdout, then `fflush(stdout)` if the byte was `'\n'`, so line-oriented output reaches the
console as it is produced (amended 2026-09-24). `main()` sets `setvbuf(stdout, NULL, _IOFBF, …)` (heavily buffered) and does
an explicit `fflush(stdout)` before the end-of-run observable dump so UART bytes and
the trailing dump/transcript are ordered deterministically across libc. This is a
`gen_`/runtime **interface addition** (pre-existing generated programs regenerate
once, as for the M5/M7 interface bumps). No generator refusal — the UART is supported
in both batch modes.

- **Error handling:** unconnected CLK/CS//CE/ (unknown pin in JS, net `-1` in C) read
  U ⇒ never qualifies, no emit, no crash; `putchar` failure ignored; `renderByte`
  total over 0..255.
- **Dependencies:** `uart.js` ← `galasm.js` V-constants; `sim.js` read-closure
  builder; `console.js` ← `store.js` + DOM; `cgen.js` `netOf`/`cstr`; `runtime.c`
  `mem_rd` + libc `stdio`.

### 6.21 JS: design rule check (`web/js/engine/drc.js` + `chrome/drcpanel.js` + dock/toolbar/app/interaction wiring)

- **Purpose:** run the on-demand design rule check and present its findings — a
  pure rule engine over the netlist, plus a report tab that turns a finding into a
  selection on the canvas and, optionally, into a persisted waiver.
- **Satisfies:** FR-124, FR-124a (rule catalog), FR-124b (severity), FR-124c
  (findings and object refs), FR-124d (report), FR-124e (waivers), FR-124f
  (select + reveal), FR-124g (report tab), FR-124h (menu rename), FR-124i
  (staleness); extends FR-123 (a third tab kind) and reverses §4.1's blanket
  exclusion for the on-demand case.
- **Shape:** the split that matters is **`engine/drc.js` is DOM-free and
  store-free**. It exports one entry point taking a design and returning findings,
  and every rule is a pure function of the netlist. All state, all DOM, and every
  store call live in `chrome/drcpanel.js`. This is what makes the whole rule
  catalog unit-testable against hand-built designs with no browser (§11.1) — the
  same division `vectors.js`/`ndl.js` already use against their chrome.

**The engine (`engine/drc.js`).**

```js
runDesignRuleCheck(design, { fileExists = null } = {}) → {
  findings: [ Finding, … ],        // ordered per FR-124d
  warnings: [ String, … ],         // buildNets onWarn passthrough
}
```

A `Finding` is `{ rule, severity, message, refs }` (FR-124c). `rule` is one of the
frozen ids `"R1"`…`"R10"`; `severity` is `"error" | "warning" | "info"`; `refs` is a
**sorted** array of object references, each a string in one of three forms:

Every `message` **ends with `(rule Rn)`** (FR-124c, added 2026-08-03), appended by
the `finding()` constructor rather than by each of the ten rules — one place, so no
rule can forget it and no rule can format it differently.

| Form | Example | Means |
|---|---|---|
| `refdes` | `"U12"` | a component instance |
| `refdes.pin` | `"U5C.A"` | one pin of an instance |
| `conductorId:vertexId` | `"w7:v31"` | a conductor endpoint (R7) |

`refs` is sorted so that a finding's identity is order-independent: two runs, and a
run before and after an unrelated edit, produce byte-identical ref arrays, which is
what lets a waiver match by set equality (FR-124e) without any canonicalization at
match time.

**Ordering (FR-124d).** Findings sort by `(severityRank, rule, refs.join())` —
severity first, then rule id, then the ref string. Sorting by ref last is what makes
a report **stable**: it depends only on refdes strings, which are immutable
(FR-011c), never on net names (volatile, FR-037b) or array positions (which any edit
perturbs).

**Driver classification — the one thing easy to get wrong.** Pin `direction`
(FR-062a) is *not* sufficient, because the **pull-up and pull-down built-ins declare
`direction: "out"`** (`builtins.js`). A rule that trusted direction alone would
report R1 output-fight on every pulled-up open-collector net in every design — the
single most common idiom in the target circuits — and would never report R5 at all.
The engine therefore classifies each pin on a net into exactly one of four
categories before any rule runs, and the rules consume the categories, never
`direction`:

| Category | Test | Used by |
|---|---|---|
| `weak` | host instance's `typeData.renderType` is `"pullup"` or `"pulldown"` (FR-083) | R4, R5 |
| `port` | host instance's `renderType` is `"port"` (FR-094) **or `"portN"`** (the multi-bit port, FR-071e) | suppresses R1, R3, R4, R9 |
| `strong` | `direction` is `out`, `tristate`, or `bidir`, and not `weak`/`port` | R1, R2, R4, R9 |
| `load` | `direction` is `in` or `bidir` | R3, R9 |

`bidir` is deliberately in **two** categories — it both drives and loads, which is
what makes `bidir + bidir` normal in R1 and what stops a bidirectional bus from
being reported as load-less by R9.

**`portN` classifies as `port` too** (added 2026-08-03, with FR-124's sheet-boundary
clause). Both port built-ins declare `bidir` pins (`builtins.js`, `portNFields`), and
the 1-bit port escapes the `strong` category only by being caught as `port` first; a
`renderType === "port"` test alone would leave the multi-bit port `strong`+`load`, so
an ordinary output feeding a multi-bit port would be reported as an R1 `out + bidir`
fight — a false positive on correct wiring, which is the exact failure mode this whole
classification pre-pass exists to prevent. Hence the `port` row suppresses R1 as well:
a port is a sheet boundary at every width.

**Rule implementations.** Each is a small pure function `(ctx) → Finding[]`, where
`ctx` carries the design, the nets from `buildNets`, and the derived indices below;
`runDesignRuleCheck` calls them in id order and concatenates. Adding a rule is one
function plus one table row — nothing dispatches on rule id anywhere else.

- **R1 (output fight)** — for each net, take its `strong` pins and test every
  unordered pair against the FR-124a table: `out+out`, `out+tristate`, and
  `out+bidir` fight; `tristate+tristate`, `tristate+bidir`, and `bidir+bidir` do
  not. One finding **per net**, not per pair, listing every participating pin in
  `refs` — a net with three plain outputs is one problem, and three findings for it
  would be three copies of the same fix.
- **R2 (same-enable contention)** — only for nets carrying ≥2 `tristate` strong
  pins. For each such pin, fetch its type's compiled GALasm output (§6.13,
  `galasm.js` `compile`) and read that output's `enable` term. The term is a
  **single product term** — an array of `{signal, low}` literals. The rule fires
  only when the term is **exactly one literal** (`length === 1`), and then compares
  the *resolved net* of that literal's signal, not the signal name: the literal's
  signal names a pin **on that instance's own type**, so two instances of the same
  part have textually identical enables while being wired to different nets.
  Resolution is `signal → refdes.pinName → netOfPin`, the same mapping `sim.js`
  builds. Two drivers contend iff their enable literals resolve to the **same net
  index** and carry the **same `low` flag**. Deliberately **not** compared:
  multi-literal enable terms (`/OE * /CS`), even when identical — the FR draws the
  line at a single net with a single polarity, and while identical multi-literal
  terms are just as decidable, every step past that line is one step down the slope
  to theorem-proving. A driver whose type has no compiled behavior, no `.T` output,
  or no `.E` term contributes nothing and silences no one.
- **R3 (undriven input)** — two sources, one finding class (FR-124a). First: every
  `load` pin on a net whose pin categories include no `strong`, no `weak`, and no
  `port`. Second: **pins on no net at all**, which `buildNets` cannot report because
  it returns only nets with ≥1 connected pin — these are found by walking every
  instance's `typeData.pins` and subtracting the set of pins appearing in any net.
  One finding per pin.
- **R4 (can-float)** — a net that is **1 bit wide**, has ≥1 `strong` pin, has
  **every** `strong` pin `tristate`, and has no `weak` and no `port` pin. The
  1-bit test reads the net's `lanes`: a net is **exempt exactly when it carries no
  `wire:` lane at all** — one that lives purely inside buses is a lane of a bus, and
  a floating multi-bit bus is normal practice (FR-124a); a net including a plain
  wire is a lone signal and is checked. Note the rule needs the **net's** width, not
  the conductor's: a single lane broken out of a bus (FR-043a) reaches its pin over a
  wire, so its net is `["wire:w1", "bus:b1:2"]` — 1 bit, and correctly checked, even
  though it touches a 4-bit bus. (The test was stated as "any `bus:` lane exempts the
  net" until 2026-08-03, which contradicted both this sentence and §11.1's breakout
  case; superseded by the no-`wire:`-lane test above.)
- **R5 (opposing pulls)** — a net whose `weak` pins include both a `pullup` and a
  `pulldown` host. `refs` lists both instances.
- **R6 (unconnected outputs)** — group instances by **package**: the refdes with any
  trailing subunit letter stripped (`U5A`…`U5D` → `U5`, FR-013a), which is exactly
  the grouping `REF_SERIES.U`'s scan pattern already recognizes. A package is
  reported iff it has **≥1 output-capable pin** and **none** of them appears on any
  net. The `≥1` guard is essential: without it every magic UART (FR-122, all inputs,
  no outputs) and every indicator would be reported vacuously. `refs` lists the
  package's instances.
- **R7 (dangling conductor end)** — every vertex with `kind === "free"` (§7.1a) that
  is referenced by some conductor's `path`, **less every vertex named by some bus's
  `groupConnections[].vertex`**. That exclusion is not a refinement, it is the rule:
  `planBusEndpoint` (§6.9) returns `spec: { kind: "free" }` for a component target
  and records the connection in `groupConnections`, and `snapBusGroup` never touches
  the vertex kind — so **every group-snapped bus end in every design is a `free`
  vertex**, sitting at the brace apex, fully connected. Without the exclusion R7
  reports each of them: 71 findings on `examples/notL4C381.json`, 69 of them ordinary
  snaps (2026-08-03). The vertex kind answers "who owns this position" (§7.1a), not
  "is this end connected"; group snap is the one connection that does not change it.
  FR-018a permits real dangling ends deliberately, which is exactly why the severity
  is info. `refs` is the `conductorId:vertexId` form so the reveal can target the
  endpoint rather than the whole wire.
- **R8 (stray component)** — an instance none of whose pins appears on any net.
  **Suppressed** when another instance of the same **package** (the R6 grouping) does
  have a connection: an unwired spare gate in a used 7400 is not a stray component,
  and its real defect — floating inputs — is already R3 (FR-124a). Also skipped for
  instances with no pins at all (the text note, FR-071f).
- **R9 (no loads)** — a net with ≥1 `strong` or `weak` pin, no `load` pin, and no
  `port` pin.
- **R10 (unresolvable port target)** — for each port instance carrying
  `inst.target.file`, resolve it against the project root and probe. The probe is the
  injected `fileExists(path) → Promise<bool>|bool` callback; when it is `null` (no
  project, unit test, or offline) R10 **reports nothing at all** rather than guessing
  — an unanswerable probe must never become a finding (FR-124a). This is the only
  rule that is not a pure function of the design, and the only reason
  `runDesignRuleCheck` is `async`.

**Waiver matching (FR-124e), in the engine.** `applyWaivers(findings, waivers) → {
  active, waived, unmatched }` — a pure function, so its behavior is testable
without a design file. A waiver `{ rule, refs, note? }` matches a finding iff
`rule` is equal and `refs` are set-equal (both sorted, so a string compare of the
joined arrays suffices). `active` and `waived` partition the findings; `unmatched`
is the waivers that matched nothing, which the caller drops (FR-124e).

**The report tab (`chrome/drcpanel.js`).** `createDrcPanel({ store, interaction })
→ { open(), requestClose(), isOpen(), run() }` — the handle shape `dock.js` already
expects (§6.16a). It mounts into `#drc-panel` inside `#dock`'s `.dock-body`, sets
**no** `hidden` on its host (the dock owns host visibility, §6.16a), and binds no
Escape. `requestClose()` is **unguarded** — unlike the test-vector tab there is
nothing to lose, since a report regenerates in milliseconds and waivers are already
in the design (FR-124g). It keeps its findings while hidden behind another tab, like
every other tab, and needs no hidden/shown hook.

`run()` is the whole command: read `store.design`, call `runDesignRuleCheck`, record
`store.state.designRev` as `checkedRev`, apply waivers, drop the unmatched ones, open
or select the tab, and render. **Opening or selecting, never closing** — `run()` calls
`store.setDrcPanelOpen(true)` when closed and `store.setDockActive("drc")` when open
but backgrounded, and deliberately does **not** route through `dock.menuInvoke("drc")`,
whose third branch would close a frontmost tab (FR-123/FR-124g). This is the one place
the dock's uniform menu rule is bypassed, and it is bypassed in the panel rather than
patched into the dock, so `menuInvoke` keeps exactly one behavior.

**Rendering.** Header: design name, check time, `unsaved changes` when
`store.state.dirty`, a **Copy** button, and — when `store.state.designRev !==
checkedRev` — the **stale banner** (FR-124i). Body: the flat severity-ordered list,
one row per active finding, each row a button carrying its finding. Footer: the
collapsed `Waived (N)` `<details>`, rendered only when N > 0, holding the waived
rows greyed with their notes and an **Un-waive** control each. A run with no active
findings renders "No findings" in place of the list. **Per FR-124d the clean case
shows no waived section**, which is the one deliberate roughness in this design: a
report can read "No findings" when findings exist but are all waived. Recorded as
such rather than silently softened — see §12.

**Staleness is a subscription, not a poll.** The panel subscribes to the store and
compares `store.state.designRev` (which already exists — `store.js` bumps it on
dispatch/undo/redo/`applyLive`/`replaceDesign`, §6.10, added for FR-115h) against
`checkedRev`. Nothing new is added to the store for staleness. To keep an unrelated
edit from rebuilding the list, the subscriber **only toggles the banner's `hidden`
attribute** — the finding rows are never re-rendered outside `run()`, so the report
cannot lose scroll position or focus while the user edits the design behind it.

**Click → select + reveal (FR-124f).** A finding row's handler maps `refs` to
selection refs — a `refdes.pin` and a `conductorId:vertexId` ref both reduce to their
owning object for selection purposes — calls `store.setSelection(refs)`, then
`interaction.revealRefs(refs)`. Rows are plain buttons and the handler is on the
list container (one delegated listener, not one per finding), so a thousand-finding
report costs one listener.

**Waive / un-waive (FR-124e).** The waive control prompts for the optional note
(a plain `prompt()`-style single-field dialog reusing the `dialogs.js` primitives;
an empty note is stored as absent, not as `""`), then calls
`store.applyLive((d) => { (d.drcWaivers ??= []).push({ rule, refs, note }) })` —
dirtying, not undoable, exactly the FR-087a path (FR-124e). Un-waive splices the
matching entry out the same way. Both then re-partition the **existing** findings
and re-render; **neither re-runs the check**, because waiving changes what is
displayed, not what is true, and re-running would be the one thing guaranteed to
scroll the report out from under the user. Note that `applyLive` bumps `designRev`,
so waiving marks the report stale by the mechanism above — correct and intended:
the design did change, and the honest banner costs nothing since the findings stay.

**Dropping unmatched waivers (FR-124e) does not dirty.** `run()` removes them by
mutating `store.design.drcWaivers` **directly**, bypassing `applyLive` and every
other store path, and notifies nothing. This is the one deliberate direct mutation of
the design outside the command pipeline in the whole client, and it is justified
narrowly: the alternative paths all set `dirty` (§6.10 has no non-dirtying mutator,
by design), and a pure read of the design must not mark it modified — the property
FR-116 and FR-119 assert for Generate C and Export. The mutation is **safe** because
what it removes is by construction unreachable: an unmatched waiver refers to objects
that no longer exist, so nothing renders it, nothing indexes it, and no undo entry can
reference it. It reaches disk at the next save for any other reason.

**Reveal (`engine/interaction.js`).** New export `revealRefs(refs)`: resolve each ref
to a world-space box (an instance's footprint via its position and type dimensions; a
pin or connector vertex via `pinWorldPos`; a free vertex via its own `x,y`), union
them, then `setViewport(centerViewportOn(…))` with a zoom of
`clamp(min(w·0.9/spanX, h·0.9/spanY), MIN_ZOOM, REVEAL_MAX_ZOOM)`. This is
`fitToScreen`'s arithmetic (FR-022a) against a smaller box plus one extra clamp:
`REVEAL_MAX_ZOOM` (2× default) is what stops revealing a single pin from magnifying
to absurdity, and a zero-span box (one pin) is given a small fixed span so the
division is never by zero. Refs that resolve to nothing are skipped; a call whose refs
all fail to resolve moves the view not at all, which is the correct behavior for a
stale finding (FR-124i).

**Dock, toolbar, and app wiring.** `dock.js` gains one `TABS` row —
`{ key: "drc", label: "Design Rules", host: "#drc-panel", openFlag: "drcPanelOpen" }`
— and nothing else in that module changes (§6.16a): the strip, the order-opened
placement, the MRU close rule, the divider, and the single height fraction all apply
to the new tab with no new code. `store.js` gains `setDrcPanelOpen(bool)` routing
through the existing shared `setTabOpen("drc", …)` helper, and `state.drcPanelOpen`
initialized `false`. `isReadonly()` is **not** touched — the report imposes no lock
(FR-124g). `index.html` gains `<section id="drc-panel" hidden>` beside `#vec-panel`
and `#console-panel`. `toolbar.js` renames `createMenu("Simulate")` to
`createMenu("Tools")` (FR-124h — a label change; the menu object, its items, and
their enablement are untouched) and adds a **Design Rule Check** item invoking
`onDesignRuleCheck`, disabled by the same predicate that disables Generate C…
(`isReadonly() || noProject`, i.e. `simulating || noProject`, FR-116/FR-124). This
was written as `simulating || vectorHold` until 2026-08-03, which described neither
Generate C… nor Export… — a held vector run leaves `simulating` false and all three
items enabled. What the FR wanted was one rule for the whole menu, and sharing
FR-116's real predicate is that rule. `app.js` constructs the panel once and
supplies `onDesignRuleCheck: () => drcPanel.run()`, and passes `drc: drcPanel` in
`createDock`'s `panels` map so the tab's ✕ can close it.

- **Error handling:**
  - A rule function that **throws** does not lose the report: `runDesignRuleCheck`
    wraps each rule in try/catch, drops that rule's findings, and appends a
    `warnings` entry naming the rule. Ten independent rules should not be an
    all-or-nothing pass, and a rule bug must not make the checker useless.
  - `buildNets`'s `onWarn` (an unequal-width bus join in a hand-edited file, §6.6) is
    collected into `warnings` and shown in the report's notice line — never
    swallowed, and never promoted to a finding, since it describes the file rather
    than the circuit.
  - A design with **no components** yields zero findings and the clean result, not an
    error.
  - `fileExists` rejecting or throwing (server down, FR-089) makes R10 report nothing
    and adds one `warnings` line; the other nine rules are unaffected, so a check is
    still useful with no server.
  - A **malformed waiver** in a hand-edited design file (missing `rule`, `refs` not an
    array) matches nothing and is therefore dropped by the ordinary unmatched-waiver
    path — no validation pass, no error, no crash.
  - A finding whose `refs` no longer resolve (a stale report, FR-124i) selects
    nothing and reveals nothing rather than throwing; see `revealRefs` above.
  - Missing `#drc-panel` (headless/unit context) makes `createDrcPanel` return an
    inert handle whose `run()` is a no-op, matching `createDock`'s posture (§6.16a),
    so bootstrap order cannot break the page.
- **Dependencies:** `model/netlist.js` (`buildNets`, and the `lanes`/`pins` shape),
  `model/design.js` (instance shape, `REF_SERIES` for the package grouping),
  `engine/galasm.js` (`compile`, for R2's `enable` term only), `builtins.js`
  (`renderType` values `pullup`/`pulldown`/`port`), `store.js` (`design`, `dirty`,
  `designRev`, `setSelection`, `applyLive`, `setDrcPanelOpen`, `setDockActive`),
  `engine/interaction.js` (`revealRefs`), `chrome/dialogs.js` (the note prompt),
  `chrome/dock.js` (tab registry only — the panel and the dock do not import each
  other; `app.js` introduces them), `api.js` (`listDir`, for R10's probe).
  Notably **not** a dependency: `engine/sim.js`. The check shares the netlist with the
  simulator but none of its evaluation machinery, which is what keeps it runnable on a
  design the simulator would refuse.

### 6.22 JS: no-connect marks (`web/js/model/design.js` + builtins/interaction/canvas/store/drc, `srv/server/yamlparse.go`)
- **Purpose:** the small X attached to a pin that declares it deliberately unused,
  and the reserved pin name `NC` that supplies one automatically.
- **Satisfies:** FR-071i, FR-062f, FR-124j; FR-071h (the relay's forced `NC`→`NCC`
  rename).
- **The one design decision, and everything that follows from it.** A mark is
  **`inst.ncPins: string[]`** — an optional array of the instance's own pin names —
  and *not* an instance of its own (§8). Attachment is therefore by **identity, not
  geometry**, and the consequences are all the things this section does not have to
  specify: move, rotate, copy/paste (§6.15), delete, subunit sibling handling, and
  the refdes allocator are untouched, because a mark is a field of the thing it
  marks. An object-shaped mark would have needed a coincidence test at every one of
  those points and could still have drifted off its pin. The price is that the
  palette tile does not place an object, which §6.11 and §6.9 pay below.
- **`model/design.js` — the whole vocabulary, four functions:**
  - `NC_PIN = "NC"` — the reserved name (FR-062f), exported so no consumer spells
    it as a literal.
  - `markedPins(inst) → Set<string>` — `new Set(inst.ncPins ?? [])`. Absent means
    none; every reader goes through this, so `ncPins` never has to exist.
  - `isPinMarked(inst, pinName)` / `pinAcceptsConnection(inst, pinName)` — the
    latter is the mutual-exclusion predicate of FR-071i: false when the pin is
    marked **or** named `NC`. One predicate, so the wire tool, the bus tool, and the
    group snap cannot disagree about what is connectable.
  - `setPinMark(design, inst, pinName, on)` — the mutation, called only by the
    command (§6.10). Adding is refused when the pin already carries any connection
    (a `pin` vertex of this instance/pin exists, or a bus `groupConnection` names
    it); the caller reports the refusal, the model does not throw.
  - `seedNcMarks(inst)` — called from `addInstance`/`addSubunitPackage` (and the
    sub-design/memory placement paths, §6.14) **at placement only**: stamps
    `ncPins` with every `NC` pin of the instance's `typeData`. `refreshInstance`
    (FR-088) deliberately does **not** call it — FR-062f's placement-only rule —
    and it also does not strip marks the refreshed type no longer justifies.
  - **Load-time pruning** (`persist.js`, §7.4): each instance's `ncPins` is
    filtered to names its `typeData` still has, silently, the stale-waiver rule of
    FR-124e. This is a filter on load, not a migration: the field is
    additive-optional, so no `formatVersion` bump (§7.2).
- **`builtins.js` — the tile is not a built-in.** The mark's palette entry is a
  separate export, `PIN_MARK_TOOL = {id: "tool-noconnect", title: "no connect",
  icon: <X glyph>}`, and is **not** a member of `BUILTINS`. Every consumer of
  `BUILTINS` treats its entries as placeable component types (palette placement,
  type resolution for an instance's `type` id, the refdes series, the C generator's
  and exporters' type switches); adding a pins-less, footprint-less pseudo-type to
  that list would mean auditing all of them for a member that can never be an
  instance. A separate export is one extra line in the palette and zero elsewhere.
- **`chrome/toolbar.js` palette (§6.11):** the lower region appends the
  `PIN_MARK_TOOL` tile after the built-in tiles, styled and tooltipped like them.
  Clicking it enters the mark tool rather than the ordinary place-instance mode —
  the FR-006a exception.
- **`engine/interaction.js` (§6.9):** a new tool state `markPin`, entered from the
  palette tile and left on Escape or a tool-button click, exactly as placement mode
  is. Its click handler runs the existing pin hit-test; on a hit it dispatches
  `setPinMarkCmd(refdes, pinName, !isPinMarked(...))` — one gesture that marks or
  unmarks, per FR-071i — and on a miss does nothing at all (no error, no message).
  The mark tool is one-shot in neither direction: it stays active until dismissed,
  since marking several pins of one chip is the normal case.
  **Refusing connections (FR-071i):** the wire and bus tools' pin targeting, and
  `planBusEndpoint`/`snapBusGroup`'s group targeting, consult
  `pinAcceptsConnection`. A marked pin is simply not a wire target (it does not
  highlight and cannot be clicked into a connection), and a pin **group** containing
  one is refused **whole** — the snap does not proceed with the group's other pins,
  because a partial snap silently misroutes bits. The refusal reports through the
  message tray (FR-074) naming the offending pin, since unlike a pin that is merely
  not hit, a refused group snap is a gesture the user clearly meant.
- **`engine/canvas.js` (§6.8):** the pin-drawing pass draws a small X centered on a
  marked pin's connection point, in the pin-detail zoom band that already governs
  pin names (FR-012a). It is drawn from `inst.ncPins`, in the instance's own
  transform, so rotation is free. Because the mark set is keyed by name, all of a
  part's `NC` pins carry the X together, which is the intent — one entry, one
  statement about the part. The loop passes each **pin record** to `pinWorldPos`/
  `pinVisualPos` (§6.6), never `pin.name`; the hit-test in `hittest.js` (§6.9)
  does the same. This is what makes repeated `NC` pins draw and target at their
  own declared positions rather than stacking on the first (FR-062f).
- **`store.js` (§6.10):** `setPinMarkCmd` is an ordinary undoable command
  (`do`/`undo` toggling the pin in `ncPins`, dirtying the design) — the deliberate
  difference from a waiver (FR-124e), which stays out of the history. It carries no
  connectivity snapshot: a marked pin has no connections by construction, so
  nothing electrical can change under it.
- **`engine/drc.js` (§6.21) — FR-124j, in exactly one place.** `buildContext` skips
  marked pins **and pins named `NC`** as it walks each instance's pins: they enter
  neither `pinInfo` nor `unconnectedPins`, so no rule can see them. The `NC` half
  of that test is by **name**, mark or no mark (FR-124j (b)), and it is what makes
  the rule dependable: the mark is auto-supplied at placement only (FR-062f), so
  an instance placed before its type grew `NC` pins carries none, and R3 used to
  report every such pin as an undriven input — a finding the user could not clear,
  since `pinAcceptsConnection` refuses to wire an `NC` pin in the first place.
  Testing the name also collapses what were **duplicate findings**: `pinInfo` is
  keyed `refdes.pinName` and so held one entry for a part's four `NC` pins, but
  `unconnectedPins` is a list and held four — four R3 rows with byte-identical
  `refs`, hence one waiver for four rows. (Changed 2026-09-09.) The two rules that re-read
  `inst.typeData.pins` directly — R6 (package outputs) and R8 (stray component) —
  go through a `ctx.pinsOf(inst)` helper that applies the same filter, which is what
  makes "the pin vanishes" true rather than approximately true. Both then behave
  correctly with no rule-specific code: R6 already skips a package with **no**
  output-capable pins (the guard that keeps the all-input magic UART out of the
  report), so an all-marked package is silent; R8 already skips an instance with
  **no** pins (the guard that keeps the text note out), so an all-marked component
  is silent. R1/R2/R5 need a connection to fire and can never see a marked pin.
- **`engine/galasm.js` (§6.13) — `NC` stays out of the signal namespace.** The
  compiler previously rejected any part declaring a pin named `NC` (a GALasm
  reserved word, manual §2). It now **skips** `NC` pins when building the signal
  table and keeps the reserved-word rejection for `internal:` nodes, so an equation
  mentioning `NC` fails with an explicit "NC is reserved (no connect) and may not
  appear in equations" rather than a bare unknown-signal error. Nothing downstream
  changes: `sim.js` and `cgen.js` drive pins the compiled behavior names, and no
  compiled output can name an `NC` pin.
- **`srv/server/yamlparse.go` (§6.3) — the uniqueness exemption.** Pin-name
  uniqueness is checked against every name **except** `NC`, which may repeat
  (FR-062f). Three new rejections join it: an `NC` pin in a `groups[]` member list,
  `clock: NC`, and — unchanged in spirit, restated because the name is now legal —
  nothing else. The `physical:` block (FR-062e) is unaffected: an `NC` *signal* pin
  still carries a `number` like any other, and `physical.nc` keeps its separate,
  older meaning (package pins with no internal bond), which this feature does not
  touch.
- **Exporters and simulators are untouched.** An `NC` pin reaches NDL/KiCad
  (§6.18) as an ordinary unconnected pin — one pinout line per declared `NC` pin,
  which cost §6.18 a merge key (2026-09-09) — and reaches neither simulator's
  evaluation in any new way — FR-071i's "the mark's sole effect is the DRC" is enforced by
  there being no other reader of `ncPins`.
- **Error handling:** a mark on a pin that does not exist is impossible through the
  UI and is pruned on load; `setPinMark` on a connected pin is refused (reported,
  not thrown); a hand-edited `ncPins` holding a non-array or non-string entries is
  normalized by `markedPins`' `?? []` plus the load-time filter, never crashing a
  load.
- **Dependencies:** `model/design.js` gains no imports; `interaction.js` and
  `canvas.js` import the two predicates; `builtins.js` exports the tile glyph.

### 6.23 JS: design notes (`web/js/chrome/notespanel.js` + store/dock/toolbar/persist/app wiring)

- **Purpose:** the free-form prose a design carries about itself, edited in a docked tab and saved in the design file.
- **Satisfies:** FR-125, FR-125b; FR-125a is the component-type half (§6.2/§6.4/§7.6).
- **The whole feature is one string.** `design.notes` — additive-optional in `serializeDesign` on the `primaryClock`/`drcWaivers` pattern (§7.2), written only when non-empty, so no existing save file gains a key and §7.4 needs no migration step. There is no notes *document*, no association, no path, and no second modified flag; that absence is what makes the design-replacement rule (below) a rebind rather than the test-vector panel's guarded close (§6.16).

**Why a dedicated store method and not `applyLive` or `dispatch`.** A notes edit is a design mutation with an unusual combination of consequences (FR-125), and none of the three existing paths has it:

| | dirty | undo stack | `designRev` | live listeners |
|---|---|---|---|---|
| `dispatch(cmd)` | yes | **yes** | **yes** | no |
| `applyLive(fn)` | yes | no | **yes** | **yes** |
| `setDesignNotes(text)` | **yes** | no | no | no |

`dispatch` is wrong because interleaving prose edits with schematic commands on one undo stack lets a canvas Ctrl+Z rewrite text under the caret (FR-125). `applyLive` is closer — non-undoable, dirtying, lock-bypassing — but it bumps `designRev` and wakes the simulator, and a notes keystroke must do neither: `designRev` drives the DRC report's stale banner (`isStale`, §6.21, FR-124i) and the test-vector panel's column re-derivation (§6.16, FR-115h), and notes can change neither finding nor column. Typing a sentence would otherwise stale a report the user is working through. So `setDesignNotes` sets `state.design.notes`, sets `dirty`, and notifies — three lines, and the table above is the justification for each omission.

**The panel.** `createNotesPanel({ store })` mirrors `console.js` (§6.20): it owns a `<textarea>` inside `#notes-panel`, exposes `{ open, requestClose, isOpen, syncToDesign }`, and does **not** own its host's `hidden` — the dock does (FR-123), so an open Notes tab behind the Console stays open with its flag set. `open`/`requestClose` are just `store.setNotesPanelOpen(true|false)`; there is nothing to guard on close, the notes being already in the design and covered by its own dirty flag.

- **Input handling.** An `input` listener calls `store.setDesignNotes(el.value)` directly — no debounce. A keystroke costs one string assignment and one `notify()`, which is what every mouse-move-driven hover already costs (§6.10); debouncing would buy nothing and would open a window in which the design is modified and the store does not know it.
- **Reading back without fighting the caret.** The panel subscribes to the store, but a subscriber that blindly writes `el.value` would reset the caret to the end on every keystroke — the store notifies *because* of the keystroke. `syncToDesign` therefore writes the textarea **only when its value actually differs** from `design.notes`, which is true exactly when the change came from somewhere other than this textarea (a design load, a replacement, a project switch). The same guard makes the subscriber idempotent under the dock's apply-on-every-notification policy (§6.16a).
- **Read-only while simulating.** `textarea.disabled = store.isReadonly()`, set in the same subscriber. FR-125 keeps the tab open and the text readable during a run; only editing stops, and the running simulation is on screen as its cause (contrast the invisible lock FR-115h removed).

**Design replacement is a rebind, not a close (FR-125).** `store.replaceDesign` already notifies, so the panel's ordinary subscriber sees the new design's notes and writes them into the textarea by the difference rule above — no call site changes, and `fileops.beforeReplace`/`guardReplace` (§6.16, added for OQ-002) is deliberately **not** extended to the Notes tab. That guard exists because the test-vector panel holds a *second document* whose path and modified flag can be left pointing at the design it is no longer showing; notes have no path, no flag, and no existence apart from the design, so replacing the design replaces the notes and there is nothing left over to be wrong about.

**Borrowing another component's notes (FR-125b, 2026-09-06).** The pane holds one extra piece of **session state**, a `subject`, and everything else about the feature follows from what that value is:

| `subject` | title line | textarea text | disabled |
|---|---|---|---|
| `null` (the default) | `Notes for ` + `design.name` | `design.notes` | `store.isReadonly()` — the simulation lock (FR-087) |
| `{ kind: "type", refdes, typeId }` | `Notes for U7 — ADDRDEC` | `findType(typeId)?.notes` | always |
| `{ kind: "child", refdes, file, text }` | `Notes for X2 — alu.dsn` | `text`, the snapshot | always |

- **Resolved, not copied — for a type.** The `type` subject stores the **type id** (FR-066e) and re-resolves it through `findType` inside `syncToDesign`, exactly as `editableGalType` does for "Edit part definition…" (§6.11): the instance's `typeData` is a placement-time copy (FR-057) that may predate an edit made minutes ago in the dialog, and re-resolving is what makes the pane update in place when that dialog saves. A `findType` miss is the type leaving the library, which reverts `subject` to `null` (FR-125b) — the same line that handles a refdes no longer on the sheet.
- **A snapshot — for a child design.** A sub-design instance holds only a path (FR-098), so `app.js`'s handler `await loadDesign(childPath)` before binding, stores the child's `notes` string **in** the subject, and reports a failed read through the tray (FR-074) without touching the current binding. It cannot be resolved per-refresh like a type: `syncToDesign` runs on every store notification and cannot be async, and there is nothing to re-resolve *from* — the child is a file the editor does not have open, and no notification exists for it. Re-choosing the menu item is the refresh, which FR-125b states as the rule rather than hiding it.
- **`needsSync` generalizes to the target text.** The caret guard (above) was `current !== notesOf(design)`; it becomes `current !== <the text the subject names>`, and the same "write only when they differ" rule keeps the caret intact in the one case that is still editable. The disabled cases are written by the same comparison and cost nothing.
- **Falling back is a `null` assignment, not a branch everywhere.** `syncToDesign` clears `subject` when its type is gone from the library or its refdes is gone from the design, then renders; every reader downstream sees the design case. That is also what a design replacement gets for free — `replaceDesign` notifies, the new design has neither that refdes nor (after a project switch) that type — but the panel additionally clears `subject` in `open()`, which is what makes **View ▸ Notes always mean "my notes"** (FR-125b) even when the borrowed component is still on the sheet.
- **The title is not the tab label.** The title line lives in `#notes-panel`'s own header (`.notes-header`, mirroring `.console-header`, §6.20); the dock's strip label stays the static `"Notes"` from the `TABS` registry (§6.16a). The header also carries the `read-only` marker for a borrowed subject, which is the visible cause for a disabled textarea (the rule FR-115h's removal established), and the textarea's `placeholder` becomes `"<subject> has no notes."` so an empty borrowed note reads as an answer rather than as an empty editor.

**Wiring.** `store.js` gains `notesPanelOpen: false`, a `notes: "notesPanelOpen"` row in `DOCK_FLAG`, `setNotesPanelOpen(flag)` routing through `setTabOpen`, and `setDesignNotes(text)`. `dock.js` gains the `TABS` row (§6.16a). `index.html` gains `#notes-panel`. `toolbar.js` gains **View ▸ Notes** above Console, calling `onNotes?.()` → `dock.menuInvoke("notes")`, checked while the tab is open and enabled whenever a project is open. `persist.js` serializes and (by plain object carry-through) loads the key. For FR-125b, `interaction.js` adds a **"View notes"** item to the component branch of the canvas context menu (§6.11) — offered for `inst.kind === "subdesign"` and for any instance whose library type declares `gal:` (`viewableNotesSubject`, the wider sibling of `editableGalType`: no `projectLocal` test, since reading is not rewriting) — calling `onViewNotes(subject)`. `app.js` wires that to the child-file read above (`loadDesign(subject.path)`, a failure reported through the tray and the pane left as it was), then **reveals** the tab the way the DRC report does (§6.21) — `if (!notesPanel.isOpen()) notesPanel.open(); else store.setDockActive("notes")`, never `dock.menuInvoke("notes")`, whose third branch would *close* a frontmost tab — and only then calls `notesPanel.showSubject(subj)`, in that order because `open()` deliberately clears the subject. `createNotesPanel` gains a `findType` argument for the type case, and the panel handle gains `showSubject`; nothing else in the dock, store, or file format changes, and no save file gains a byte — what the pane is showing is session state.

- **Dependencies:** store, dock. The panel imports nothing else; nothing imports the panel but `app.js`.

---

## 7. Data Model

### 7.1 `ComponentType` (server in-memory + `/components` JSON + copied into saves)

| Field | Type | Notes |
|---|---|---|
| `id` | string | immutable, **library-unique** internal identity (FR-066e), e.g. `"type-74138"`, `"type-22V574"`; the sole library key, the value an instance records as its `type` (§7.2), and the YAML filename stem. Divorced from the display name, so editing `name`/`partnumber` never changes it |
| `name` | string | the type's free-form **display name** for a 74-series part, e.g. `"74138"` (FR-005/FR-062); for a GAL part this is the device family, e.g. `"22V10"` (FR-066b), and the `partnumber` is the display name instead. Not a key (see `id`) |
| `partnumber` | string? | GAL parts only (FR-066b): the part's free-form display name, e.g. `"PC-DECODE-A"` (shown as the tile/canvas label, FR-005b). Not a key and need not be unique. Absent on 74-series types |
| `renderType` | enum | `unit` (default) \| `subunit` (FR-062c) |
| `numUnits` | int | subunit packages only: number of functional units (FR-062c); 0/omitted for `unit` |
| `renderAs` | string | subunit packages only: schematic symbol — `nand`\|`and`\|`or`\|`nor`\|`xor`\|`xnor`\|`not`\|`mux2`\|`mux4`\|`mux8` (FR-013b) |
| `width` | int | `unit` only: outline width in grid units (>0); **resolved** value (stated as `outline:`, or derived from pins — §6.3). Unused for `subunit` (symbol geometry owns size — §6.8a) |
| `height` | int | `unit` only: outline height in grid units (>0); resolved value. Unused for `subunit` |
| `pins` | `Pin[]` | FR-062, FR-062a |
| `pinGroups` | `PinGroup[]` | optional (FR-063) |
| `delays` | `map[string]number` | optional propagation delays, ns (FR-064); not used by the slow simulator (FR-078) |
| `behavior` | string | GALasm equations, captured verbatim by the server (FR-066); compiled and evaluated client-side by the slow simulator (§6.13, FR-079) |
| `clock` | string? | optional name of the input pin that clocks `.R` registered behavior outputs (FR-062d); parser-validated to exist with `dir: in`; required (checked at Run time) iff the behavior uses `.R`. On a GAL part it is the author's explicit pin-1 clock designation (FR-066i), independent of the behavior, and a bad value is a load error rather than a rejection (FR-066j) |
| `internal` | `string[]?` | optional buried registered-node names (FR-079c): registered state the behavior block uses that surfaces on no pin (e.g. the 74HC165's seven hidden shift stages). Server-validated as legal, duplicate-free names distinct from pin names; that each has a `.R` equation is checked client-side at Run (§6.13). Absent on parts with no buried state |
| `properties` | `Property[]` | optional named numeric parameters (FR-020b): `{name, unit, default}`, e.g. the clock's `{name:"period", unit:"ns", default:100}` (FR-071a). Declared by built-ins in the client registry today; YAML types may declare them later. Serializable data only — per-instance values live in `overrides.props` (§7.2) |
| `description` | string? | optional one-line function summary (FR-104), e.g. `"3-to-8 line decoder/demultiplexer"`; presentation-only |
| `category` | string | palette category (FR-104a), e.g. `"logic gates"`. **Always present** in `/components` JSON: normalized by the server (trimmed, whitespace collapsed, lowercased) and defaulted to `"other"` when the YAML omits it (§6.3). Selects the palette section (FR-006c); presentation-only. Rides into an instance's copied `typeData` (FR-057), where nothing reads it. Absent on built-ins, which are not categorized |
| `notes` | string? | optional free-form plain-text notes (FR-125a) — prose about the part, distinct from the one-line `description` above and shown by **neither** the palette tooltip (FR-005a) nor the properties panel (FR-105). Authored for a GAL part in the dialog's Notes tab (FR-066h); hand-written in YAML for any other part. Rides into an instance's copied `typeData` where nothing consults it |
| `datasheet` | `Datasheet?` | optional provenance (FR-104): `{vendor, title, rev, url}`, all strings; the panel renders `url` as a link |
| `mem` | `MemSpec?` | generated memory device only (FR-114c/FR-114f): `{kind:"ram"\|"rom", addressBits, dataWidth, locations, romFile?, ramFile?, ramLoad?}`. Serializable data the client's built-in memory behavior binds from at Run (FR-114d); round-trips through the `mem:` YAML block (§7.6) so a persisted device simulates on reload. `ramFile`/`ramLoad` carry RAM persistence (FR-114g). Absent on all other types |
| `projectLocal` | bool? | **provenance**, set by the server's project scan (§6.2, FR-006b/FR-121i): `true` for a type read from the current project's `components/`, absent for one from the read-only shared library. Never authored in YAML — a file that could claim it would let a copied shared part pass as editable. Read by the two context menus that offer "Edit part definition…" for a project-local GAL part alone — the palette tile's (FR-006b) and the canvas instance's (FR-033b) — both of which read it off the **library** type, never off the instance's copied `typeData` (FR-057), where it rides along harmlessly and is not consulted |
| `physical` | `PhysicalSpec?` | optional exporter-only package metadata (FR-062e): `{package?, pincount, power[], nc?}` — see §7.6. Carried verbatim (like `mem`), parser-validated for physical completeness, and copied into saves per FR-057 so exporters can work from the design JSON alone. Read by no editor or simulator code |
| `loadErrors` | `string[]?` | GAL parts only (FR-066j): the problems the parser found and, because the file declares `gal:`, **collected instead of rejecting** it (§6.3). One input to `galDefinitionErrors` (§6.14); absent when empty, and always absent on a non-GAL type. Rides along in the `typeData` copy saved with a design (FR-057) like every other field, so a copy's errors describe that copy until Refresh Types (FR-088) replaces it |
| `extra` | `object?` | GAL parts only (FR-066j): top-level YAML keys the parser maps onto no field, decoded, so the Edit GAL part dialog writes them back rather than dropping them. Read by nothing else |

Built-in types additionally have a **behavior** (FR-067a): a client-JS function
held in a registry in `builtins.js` keyed by type `id` (FR-066e) — deliberately **not** a
`ComponentType` field, because `typeData` is deep-copied into instances and
saved as JSON (FR-057), which would drop or corrupt a function value. The
simulator resolves a behavior from the registry by `inst.type` (the type id) at
run time; its signature is `behave(ctx) → [{pin, value, weak?}]` (§6.13).

Note: for `unit` components `width`/`height` are always **concrete in the parsed
`ComponentType`** — resolution happens at parse time (§6.3) so the canvas, the
save format, and FR-057's full-copy all keep consuming explicit geometry. For
`subunit` components the rectangle is not drawn; each unit's footprint and pin
positions come from the schematic-symbol geometry module (§6.8a), so `outline:`
and per-pin `pos` are ignored. There is no package field **affecting geometry**:
physical packages were removed in favor of an explicit `outline:` or a
pin-derived default (see §8). The optional `physical` block (FR-062e) records
package metadata for exporters but never influences the symbol.

**`Pin`**

| Field | Type | Notes |
|---|---|---|
| `name` | string | e.g. `"A0"`, `"/Y3"` |
| `side` | enum | `left` \| `right` \| `top` \| `bottom` (FR-014) |
| `position` | int | `unit` only: grid units along the side from its origin (top for L/R, left for T/B). Ignored for `subunit` |
| `unit` | string? | `subunit` only: the functional unit this pin belongs to (a letter, `A`, `B`, …); replaces `position` (FR-014a). List order within a unit sets slot order |
| `direction` | enum | `in` \| `out` \| `bidir` \| `tristate` (FR-062a) |
| `number` | int? | optional physical pin number (e.g., DIP pin 7); author-stated (FR-062b); footprint/BOM metadata only, used by neither drawing nor simulation |
| `desc` | string? | optional pin role for documentation (FR-104), e.g. `"active-low chip enable"`; presentation-only |
| `olmc` | `"reg"`\|`"comb"`? | GAL parts only (FR-066i): the declared type of an output-configured OLMC pin, independent of the behavior block; absent ⇒ inferred from whether the behavior writes the pin with `.R`. Ignored on non-GAL types |
| `unplaced` | bool? | GAL parts only (FR-066j): the pin's `side`/`pos` was unusable at load. Carried for the dialog; skipped by drawing, hit-testing and wiring |

Every pin carries exactly one bit; a parallel bus is modeled as a `PinGroup` of
single-bit pins (FR-063), not as a multi-bit pin.

**`Datasheet`** (optional, FR-104)

| Field | Type | Notes |
|---|---|---|
| `vendor` | string | manufacturer, e.g. `"Nexperia"` |
| `title` | string | document title |
| `rev` | string | revision/date, e.g. `"Rev. 10, 26 Feb 2024"` |
| `url` | string | link to the datasheet PDF |

**`PinGroup`**

| Field | Type | Notes |
|---|---|---|
| `name` | string | e.g. `"A"`, `"DATA"` |
| `pins` | string[] | ordered member pin names (bit order) (FR-063) |

Group width = number of member pins (each pin is one bit; A3). Used for bus snap
(FR-041).

### 7.1a `Vertex` — the first-class electrical node (A1, A2, FR-034b, FR-059)

Connectivity is modeled as a graph: wires/buses are edges, and every point where
a net can be joined (a component pin, a branch/junction, or a dangling free end)
is a `Vertex` object with a stable id. Wires reference vertices by id; two wires
connect **iff** they reference the same vertex id.

| Field | Type | Notes |
|---|---|---|
| `id` | string | e.g. `"v17"`; stable; referenced by wire/bus `path` node-points |
| `x`, `y` | int | grid coords of the node |
| `kind` | enum | `pin` \| `junction` \| `free` \| `connector` (FR-094, §6.14) |
| `ref` | string? | `kind=pin`/`connector` only: the host instance's `refdes` (its immutable identity, FR-011/§7.2), e.g. `"U3"` (for `connector`, the port instance, §6.14). The editable display label (§7.2) is never used here |
| `pin` | string? | `kind=pin` only: pin name, e.g. `"Y0"` |
| `bit` | int? | `kind=junction` on a **bus** only: the bit-lane this junction taps (FR-043a breakout). Absent/`null` = full join of all lanes (bus↔bus, FR-039a) |

**Position authority differs by kind (deliberate):**
- `kind=pin` → `x,y` is **derived** from `pinWorldPos(instance, pin)` and
  recomputed when the instance moves/rotates. This is why connected wires stretch
  for free (FR-018) — they reference the pin vertex, which follows the instance.
- `kind=junction` / `kind=free` → `x,y` is **authoritative** (user-placed/dragged).
- `kind=connector` → `x,y` is **derived** from the host port instance (like `pin`), so wires to a port stretch for free; the port's `label`/`portDir`/`dirOverride`/`width`/`target` live on the instance (§7.2), not the vertex (§6.14).

A junction vertex's grid position lives **only** here, so the host wire and every
branch wire that meet at it share one position and cannot drift apart (A1).

### 7.2 `Design` (JSON save file — FR-055/FR-056)

```jsonc
{
  "formatVersion": 3,                  // migration anchor (NFR-004-style); v2 re-keyed instance `type` to the type id (FR-066e); v3 added `refCounters` (FR-011c)
  "name": "unnamed schematic 2026-06-01 14:03",
  "defaultRender": "ic",               // FR-096: render style when THIS design is embedded (ic|connector)
  "primaryClock": "A-7",               // FR-076b: refdes of the primary clock generator (Step-cycle target, FR-076a); additive-optional — absent when the design has never had a clock, no formatVersion bump
  "refCounters": { "U": 29, "A": 19, "N": 4, "X": 5 },  // FR-011c: per-series high-water refdes counters — the next number each series may allocate; monotonic, so a retired designator is never reused
  "drcWaivers": [ DrcWaiver, … ],      // FR-124e: suppressed design-rule findings; additive-optional — absent/empty when nothing is waived, no formatVersion bump
  "notes": "F codes 1..4 update the PC.\n…",  // FR-125: free-form plain-text design notes; additive-optional — absent when empty, no formatVersion bump. Edited in the Notes tab (§6.23); marks the design dirty but is NOT undoable and does NOT advance designRev
  "components": [ ComponentInstance, … ],   // (a) FR-056 (includes built-in ports and sub-design instances)
  "wires":      [ Wire, … ],                // (b) FR-056
  "buses":      [ Bus,  … ],                // (c) FR-056
  "vertices":   [ Vertex, … ],              // electrical nodes referenced by wires/buses (§7.1a)
  "nets":       [ Net,  … ]                 // derived convenience (A4, FR-059a)
}
```

**`ComponentInstance`** (FR-057, FR-058)

| Field | Type | Notes |
|---|---|---|
| `refdes` | string | the instance's reference designator, e.g. `"U3"` — its **immutable internal identity** (FR-011): unique within the design and the foreign key referenced by vertex `ref` (§7.1a), bus group-snaps, selection, and persistence. Auto-allocated (U/A/N/X series), never user-edited |
| `label` | string? | optional free-form, user-editable display designator (FR-011b); when absent the canvas/properties show the `refdes`. Editing it (a `setLabelCmd`) never affects identity or wiring; duplicates allowed. Absent for the text note (no designator shown) |
| `type` | string | the placed type's immutable **library id** (`ComponentType.id`, FR-066e), e.g. `"type-74138"` for a 74-series part, `"type-22V574"` for a GAL part, `"type-indicator"` for a built-in. It keys the simulator's per-type behavior cache and Refresh Types matching. The display name shown as the canvas label comes from `typeData` (`partnumber` or `name`), not this field |
| `x`, `y` | int | grid coordinates of unrotated origin (FR-021) |
| `rotation` | int | `0`\|`90`\|`180`\|`270` |
| `typeData` | `ComponentType` | full copy captured at placement, persisted verbatim at save (FR-057); re-copied only by Refresh Types (FR-088). **Exception (FR-121g):** `typeData.mem.romFile`/`ramFile` are held **absolute in memory** but written **project-relative** when they lie inside the project (relativized by `fileops.save`, absolutized by `loadIntoStore` — the `childPath` boundary-conversion pattern, §6.19); an outside-project data path stays absolute (FR-121d) |
| `overrides` | object | per-instance field overrides, grouped by kind: `{"delays":{"tpd":12},"props":{"period":200}}` — `delays` shadows `typeData.delays` (FR-058), `props` shadows `typeData.properties` defaults (FR-020b) |
| `ncPins` | string[]? | the instance's pins carrying a **no-connect mark** (FR-071i) — the mark is a field of the marked instance, never an object of its own (§6.22/§8), so it moves, rotates, copies, and is deleted with the component for free. Additive-optional: absent means none, so **no `formatVersion` bump**, exactly as `drcWaivers` (FR-124e). Seeded at placement from the type's `NC` pins (FR-062f) and thereafter ordinary user state; filtered on load to names the `typeData` still has (§7.4), the stale-waiver rule |
| `switchState` | string? | input-switch built-in only (FR-071c): current state, `"0"` \| `"1"` (default `"0"`; a legacy `"U"` reads as `0`). Per-instance interactive state, not an `overrides` entry; set via the properties panel (FR-020c) or a click during a run (FR-087a). The port's analogous `portDrive` (FR-094g) is deliberately **not** here: it exists only on the run-time copy in the sim view (§6.10) and is never saved |
| `decodeLabels` | string[]? | labeled-decoder built-in only (FR-071k): the eight display strings, index = input value 0–7, each at most five characters (all `""` on placement). Per-instance state on the same footing as `switchState`, not an `overrides` entry; set via the properties panel (FR-020e). An absent or short array reads as unset for the missing values, which draw their own digit — so a decoder saved before the field existed still loads and draws |
| `kind` | string? | `"subdesign"` for a sub-design instance (FR-098); absent/`"component"` for an ordinary, subunit, or built-in instance (§6.14) |
| `childPath` | string? | sub-design only: child design file path. **On disk relative to the parent's save dir** (FR-098); **absolute in memory** after load (absolutized by `fileops.loadIntoStore`, relativized by `fileops.save`). Resolved on load to derive the interface; no `typeData` is stored (supersedes FR-057 for sub-designs) |
| `render` | string? | sub-design only: chosen embed rendering `"ic"` \| `"connector"` (FR-099) |
| `label` | string? | port / portN built-ins (FR-094/FR-071e): interface signal name; same-label 1-wide ports share a net (FR-094a) |
| `portDir` | string? | port / portN built-ins: `"in"` \| `"out"` \| `"bidir"` — **derived** from wiring (FR-094c); the **effective** direction (override applied, FR-094d) is written at save, not hand-set (portN aggregates across its bits) |
| `dirOverride` | string? | port / portN built-ins: optional `"in"` \| `"out"` direction **override** (FR-094d), meaningful only when the derived direction (FR-094c) is `bidir`; absent otherwise. Set via the properties panel (`SetPortProps`); round-trips with the instance |
| `isClock` | bool? | **1-wide port built-in only** (FR-094f): `true` marks this port as a **clock source** for test-vector runs — its input column becomes a `0`/`1`/`C` clock column and the design becomes stateful (FR-115e). Absent/`false` otherwise. Honored only while the port's effective direction is `in` (read-guarded by `isClockPort`, §6.14 — a marking the wiring no longer supports lies dormant like `dirOverride`, never stale). Purely a vector-run declaration: no electrical, netlist, or interactive-simulator effect. Set via the properties panel (`SetPortProps`); round-trips with the instance |
| `width` | int? | **portN built-in only**: chosen bit width 2–16, fixed at placement (FR-071e). A 1-wide port has no width — it is always one bit (FR-094) |
| `target` | object? | off-sheet connector only (FR-101): `{ "file": <sibling filename, same folder, no path>, "label": <port label in that file> }`; its presence makes the port navigable (FR-100) and cross-file-joined (FR-101a) |

**`PathPoint`** (FR-059, A1, A2) — a wire/bus `path` is an ordered list of these,
length ≥ 2. The **first and last** path-points must be `node` points (the wire's
two endpoints); interior points are usually `bend` (geometry only).

```jsonc
{ "t": "node", "v": "v17" }              // an electrical node — references a Vertex (§7.1a)
{ "t": "bend", "x": 40, "y": 16 }        // geometry only; nothing connects here
```

A `node` path-point whose vertex `kind=pin` ties the end to a component pin
(replacing the old `pin` endpoint); `kind=free` is a dangling end (FR-029);
`kind=junction` in the **interior** of a path is a branch point shared with
another wire (FR-034b).

**`Wire`** (FR-059)

| Field | Type | Notes |
|---|---|---|
| `id` | string | stable, e.g. `"w12"` |
| `path` | `PathPoint[]` | ordered, length ≥ 2; first & last are `node` points (A2) |

**`Bus`** (FR-060) — a `Wire` plus:

| Field | Type | Notes |
|---|---|---|
| `width` | int | bus width in bits (FR-037, FR-038) |
| `groupConnections` | `GroupConnection[]` | snap-connect metadata (FR-042/FR-060) |
| `bitNames` | string[]? | optional per-bit signal names, length = `width` (FR-037b/FR-060a); adopted from a group on first snap; `null`/absent = unnamed |

`GroupConnection` anchors to the endpoint **vertex** rather than `"a"|"b"`:
`{ "vertex": "v31", "instance": "U3", "group": "A", "bitMap": ["A0","A1","A2"] }`.
Bit *i* of the bus ↔ `bitMap[i]` (FR-042). `bitMap` is the connection's **claimed
block** (FR-041c): the whole group for an equal-width snap, or a contiguous
sub-range of the group's pins for a partial (narrower-bus) snap. Because the
mapping is already pin-name-explicit, partial connections need no new field — two
buses may hold disjoint sub-ranges of one group. Breakout taps are **not** group
connections — they are wires whose endpoint vertex is a `junction` on the bus with
`bit` set (§7.1a, FR-043a).

**`Net`** (derived, A4/FR-059a/FR-060a) — one per electrical signal, so a width-*w*
bus yields up to *w* nets:
```jsonc
{
  "pins":       ["U3.Y0", "U5.A1"],          // attached component pins
  "members":    ["w12", "b3"],               // wire/bus ids carrying this signal
  "provenance": [ { "bus": "b3", "bit": 2, "name": "N" } ],  // bus-lane origin(s), FR-060a
  "name":       "N"                          // resolved signal name, or null
}
```
`buildNets` additionally returns a **`lanes`** array per net (§6.6, the per-bit
keys `valueOfLane` needs, FR-087c), which `serializeDesign` **strips**: it is a
simulation-time index, derivable from the design and ignored on load, so it stays
out of the save file rather than enlarging every design on disk.

**`DrcWaiver`** (FR-124e, added 2026-08-02) — one suppressed design-rule finding:
```jsonc
{
  "rule": "R3",                              // frozen rule id (FR-124a)
  "refs": ["U5C.A"],                         // the finding's object refs, SORTED (FR-124c)
  "note": "spare gate, inputs tied on the board"   // optional free text; absent, not "", when unset
}
```

| Field | Type | Notes |
|---|---|---|
| `rule` | string | one of `"R1"`…`"R10"`. Rule ids are **frozen** exactly as FR ids are — never renumbered, never reused, a superseded rule's id retired — *because* they are persisted here. A renumbering would silently re-point every waiver in every design file at a different rule |
| `refs` | string[] | the waived finding's object references (§6.21): `refdes`, `refdes.pin`, or `conductorId:vertexId`. **Stored sorted**, so matching is set equality by joined-string compare with no canonicalization at match time |
| `note` | string? | optional free-text reason (FR-124e); omitted rather than empty when the user supplies none |

This is the **only** persisted state in the save file that describes the *editor's
opinion of* the design rather than the design itself, which is why it earns a
paragraph: it is **additive-optional** (absent means none — the `primaryClock`
pattern), so it costs **no `formatVersion` bump and no migration** (§7.4), and it
is written only when non-empty, so a design that never used the checker is
byte-identical to one saved before the feature existed. Waiver *identity* rests
entirely on `refdes` being immutable and never reused (FR-011/FR-011c) — the same
guarantee the `.tv` file's column binding rests on (§7.7). Nets, having no
persistent identity, are never named here: a net-scoped waiver stores the net's
**pin set** in `refs`.

### 7.3 Data lifecycle (CRUD)
- **Create:** instances by placement (FR-008/009/011) — each pin a wire later
  binds to becomes a `pin` vertex on demand; wires/buses by the Wire/Bus tools
  (FR-027/039), creating their endpoint vertices (`pin`/`free`); bends by
  dragging from segments (FR-031); junction vertices by branching (FR-034).
- **Read:** the renderer reads the live model each frame; Save serializes it.
- **Update:** moves/rotations recompute affected `pin` vertices, so connected
  wires **stretch automatically** (FR-018); overrides/bend-drags/width changes,
  all via Commands. Dragging a junction vertex moves the one shared node, so all
  wires meeting there follow (FR-032, no drift).
- **Delete:** components (FR-018a — their `pin` vertices convert to `free`); wires/
  buses (FR-033a — junction-vertex ref counts decremented, demoting to `free` or
  deleting per §3.3 G2); bends (FR-033). The FR-030 sweep (remove any wire/bus
  whose endpoint vertices are all `free` **and not group-snap-connected** — a
  bus endpoint named by a `groupConnections` entry is connected per
  FR-041a/FR-042 even though its vertex kind is `free`) runs after any deletion.

### 7.4 Persistence & migration (FR-060c, FR-060d)
Files are JSON written atomically (§6.5). `formatVersion` is the migration anchor;
the client writes/reads version `3` (v2, FR-066e, re-keyed instance `type` to the
type id; v3, FR-011c, added the `refCounters` high-water designator counters).
The **vertex/graph model (§7.1a) is the
version-`1` format from the outset** (nothing older shipped). For the record, the
conceptual map from the earlier endpoint-union sketch is: old `pin` endpoint → a
`pin` vertex; old `free` → a `free` vertex; old `junction{target,x,y}` → a
`junction` vertex at `(x,y)` inserted as a `node` path-point in the target wire's
`path`, with the branch wire's endpoint referencing it.

**Migration framework (`persist.js`, FR-060c).** The compatibility scaffolding is
in place from version 1 so future format changes slot in without touching callers:

- `MIGRATIONS` maps a version *n* to a pure function upgrading a parsed save
  object from version *n* to *n+1*; each format change bumps `FORMAT_VERSION` and
  adds the one step keyed by the version it upgrades *from*. The **1→2** step
  (FR-066e) is a pure textual transform needing no library access: for each
  component instance it re-keys `type` to the type id by setting `type := "type-" +
  (typeData.partnumber || typeData.name)` (and stamps `typeData.id` to match) — the
  same deterministic id rule the library and built-ins use, so an old instance
  re-matches its type. `refdes` (the identity) and all `v.ref`/group-snap references
  are unchanged; the editable `label` (§7.2) needs no migration (absent ⇒ defaults
  to `refdes`). Sub-design instances (no `typeData`) keep their path-derived `type`.
  The **2→3** step (FR-011c) is likewise pure and textual: it sets `refCounters`
  to `{U, A, N, X}`, each `1 + the highest number present in components` for that
  series (0 present ⇒ counter 1; a subunit letter suffix is ignored, so `U5A`
  counts as 5) — exactly the value the pre-v3 allocation rule would compute. A
  number freed by a deletion made before the migration, and higher than every
  surviving number in its series, therefore remains reusable one last time; the
  file carries no history to recover it from (FR-011c).
- `migrate(obj, {target = FORMAT_VERSION, migrations = MIGRATIONS})` normalizes a
  parsed object to the target version: it reads `obj.formatVersion ?? 1` (absent =
  oldest understood) and, while below the target, applies each step in turn,
  stamping `formatVersion` after each. A missing step throws a legible error
  (rejecting the load, not misreading it). A file at or beyond the target is
  returned unchanged. `target`/`migrations` are injected only by tests, so the
  chain is exercised before a real version 2 exists.
- `deserializeDesign` calls `migrate` first, so every load path — Open (fileops),
  backup recovery (§6.10), tests — sees one normalized shape.
- **`drcWaivers` (FR-124e) adds no step and no version.** It is written by
  `serializeDesign` only when non-empty and read as `obj.drcWaivers ?? []` — the
  **additive-optional** pattern `primaryClock` and `defaultRender` already use, in
  which "absent" is a valid and meaningful state rather than a missing field. So
  `FORMAT_VERSION` stays at 3, `MIGRATIONS` gains no entry, and every design file
  written before 2026-08-02 loads unchanged and correct. This is worth stating
  because the instinct on adding a persisted field is to bump the version: a bump
  is required only when an **existing** field changes meaning or an absent one
  cannot be defaulted, and neither is true here. A waiver list is also, uniquely
  among persisted state, **safe to lose** — dropping every waiver costs the user a
  noisier report and nothing else — which is why it needs no repair pass either.
- **`ncPins` (FR-071i) likewise adds no step and no version**, on the same
  additive-optional terms: written only when non-empty, read as `inst.ncPins ?? []`.
  It does get one line of load-time cleanup, which waivers do not: `deserializeDesign`
  filters each instance's `ncPins` to pin names its `typeData` still declares, so a
  mark left behind by an edited-and-refreshed type disappears silently (FR-071i, the
  stale-waiver rule). The filter is not a migration and not a repair — it cannot
  fail, cannot warn, and cannot reject a load.
- **`repairStructure` deliberately does not validate waivers** (below). A waiver
  naming objects that no longer exist is not corruption; it is the ordinary,
  expected result of deleting a waived object, and the checker drops it silently on
  the next run (FR-124e, §6.21). Validating it here would turn a normal edit into a
  load-time warning.

Forward-compat (newer than understood) is **not** a migrate concern: `migrate`
passes such a file through untouched and the load flow (`fileops.loadIntoStore`)
warns via toast `(obj.formatVersion ?? 1) > FORMAT_VERSION`, then loads best-effort
(NFR-004 spirit).

**Load-time repair (`repairStructure`, FR-060d).** The server validates only that
the payload is JSON, so a truncated or hand-edited file — and any editor bug that
saves stale references — must be caught at deserialize, not later: an unresolvable
reference that reaches the canvas throws per frame (`pinWorldPos` via
`drawBusBraces`/`vertexWorld`) and wedges the whole SPA. After `migrate`,
`deserializeDesign(obj, {onWarn})` runs `repairStructure(d, onWarn)`, which
**drops** every unresolvable element, reporting each drop through `onWarn` (one
legible message naming the element and reason), in dependency order:
(1) a `pin`/`connector` vertex whose instance or pin does not exist is dropped
(sub-design instances skipped — their interface resolves later, §6.14);
(2) a conductor whose path has < 2 points or references a missing or
just-dropped vertex is dropped whole (never a partial path, which would silently
change topology); (3) a bus group connection whose instance, endpoint vertex, or
any `bitMap` pin does not resolve is dropped from its bus (the bus remains).
Callers thread `onWarn` to their surface — `fileops.loadIntoStore` and backup
recovery post to the message tray (FR-074); it defaults to a no-op. The repair
runs before `replaceDesign`, so it neither dirties the design nor creates an
undo entry (the FR-099c load-time-normalization precedent); a subsequent save
persists the repaired form. This supersedes the former `validateStructure`,
which rejected the whole file with a legible error on the first inconsistency —
adopted when bad saves were assumed rare; in practice editor bugs write them,
rejection leaves such a file unopenable except by hand-editing JSON, and its
coverage gap (group connections were never checked) let a stale `bitMap` pin
reach the render loop and wedge the app. Rejection remains for unparseable JSON
and a missing migration step (FR-060c).

### 7.5 In-memory client structures
The live model mirrors §7.2 but additionally keeps `nextWireId` and
`nextVertexId` counters and a transient `selection`/`viewport` — these are not
persisted (the id counters are rebuilt from the loaded ids' maxima at
deserialize), unlike the FR-011c `refCounters`, which are part of the saved
design precisely because they must not be derivable-down from the surviving
components.
For O(1) ops it also keeps non-persisted indexes: a `vertices` map keyed by id and
a per-vertex **ref-count** (how many wires reference it) used by the G2 demotion
logic (§3.3). `nets` are recomputed by `buildNets` (§6.6) at save time and on
demand (e.g., for future tools).

### 7.6 YAML file format — **BINDING**
This is the concrete component-definition file syntax (OQ-001 resolved with the
stakeholder). Files are **YAML** (decoded with `gopkg.in/yaml.v3`, YAML 1.2 core
schema) and use the `.yaml` extension in the component-library directory (§6.2).
The parser maps each document onto the `ComponentType` of §7.1.

```yaml
# 74138 — 3-to-8 line decoder
id: "type-74138"         # immutable library-unique key (FR-066e); optional — derived from the display name if omitted, but stated in every library file
type: "74138"            # REQUIRED string: free-form display name. Quote it: bare 74138 is a YAML integer.
outline: [6, 12]         # optional [width, height] in grid units; omit to derive from pins

pins:                    # one flow-mapping per line: name, side, pos, dir [, number]
  - { name: A0,  side: left,  pos: 2, dir: in }
  - { name: A1,  side: left,  pos: 3, dir: in }
  - { name: A2,  side: left,  pos: 4, dir: in }
  - { name: /E1, side: left,  pos: 6, dir: in }
  - { name: /E2, side: left,  pos: 7, dir: in }
  - { name: E3,  side: left,  pos: 8, dir: in }
  - { name: /Y0, side: right, pos: 2, dir: out }
  - { name: /Y1, side: right, pos: 3, dir: out }
  # … each pin is one bit (a parallel bus is a `group` of single-bit pins, below);
  #   add `number: 15` to record a physical DIP pin number (optional footprint/BOM
  #   metadata only). Power and ground pins (GND, Vcc) are NOT listed — they do
  #   not exist in the file, the editor, or the simulation.
  #   The pin name `NC` is RESERVED for "no connect" (FR-062f): it may be used any
  #   number of times in one file — the only name exempt from uniqueness, since
  #   nothing may reference it — and such a pin may not join a `group`, may not be
  #   the `clock:` pin, and may not appear in `behavior:`. Placing the part marks
  #   each `NC` pin with a small X (FR-071i). This is unrelated to `physical.nc`
  #   below, which lists package pin numbers with no internal bond.

groups:                  # optional, for bus snap-connect (FR-063)
  - { name: A, pins: [A0, A1, A2] }

delays:                  # optional map, ns (FR-064)
  tpd: 7

behavior: |              # GALasm, captured verbatim (FR-066); evaluated by the slow simulator (FR-079)
  ; GALasm's own ';' starts a comment inside this block. Equations are
  ; sum-of-products only (GALasm has no parentheses); '/' complements the
  ; signal named by the pin name with any active-low '/' prefix dropped
  ; (specs/galasmManual.txt, srv/components/74138.yaml).
  /Y0 = /E1 * /E2 * E3 * /A2 * /A1 * /A0
  /Y1 = /E1 * /E2 * E3 * /A2 * /A1 *  A0
```

A **subunit** package (FR-062c) omits `outline`/`pos` and instead names the symbol
and the unit each pin belongs to; list order within a unit sets slot order:

```yaml
# 7400 — quad 2-input NAND
id: "type-7400"
type: "7400"
rendertype: subunit
numunits: 4
renderas: nand

pins:                    # unit + dir; pos is not used (FR-014a)
  - { name: 1A, side: left,  unit: A, dir: in }
  - { name: 1B, side: left,  unit: A, dir: in }
  - { name: 1Y, side: right, unit: A, dir: out }
  - { name: 2A, side: left,  unit: B, dir: in }
  - { name: 2B, side: left,  unit: B, dir: in }
  - { name: 2Y, side: right, unit: B, dir: out }
  # … units C and D likewise
```

Any part (`unit` or `subunit`) may additionally carry an optional
**exporter-only** `physical:` block (FR-062e), never read by the editor or the
simulators — shown here as it appears in 7400.yaml:

```yaml
physical:                # optional; exporter-only metadata (FR-062e)
  package: DIP-14        # free-form name; exporters interpret it
  pincount: 14           # REQUIRED in this block; drives completeness check
  power:                 # power/ground pins, absent from pins[] per FR-062
    - { name: VCC, number: 14 }
    - { name: GND, number: 7 }
  # nc: [ 13 ]           # optional no-connect pin numbers
```

Presence of the block makes the parser enforce **physical completeness** (§6.3):
all signal pins numbered, and signal + power + nc numbers tiling exactly
1..`pincount` with no duplicates — so a part carrying `physical:` is guaranteed
fully and consistently numbered for KiCad/NDL/BOM export.

**Field reference** (maps 1:1 onto §7.1):

| Key | Required | Maps to | Notes |
|---|---|---|---|
| `id` | no | `ComponentType.id` | immutable, library-unique internal key (FR-066e), e.g. `"type-74138"`, `"type-22V574"`; the library key and `<id>.yaml` filename stem. Divorced from the display name. Optional — derived as `type-`+(`partnumber`‖`type`) when omitted; stated explicitly in every library file |
| `type` | yes | `ComponentType.name` | free-form **display name** (FR-005); quote if all-digits (`"74138"`). For a GAL part this is the device family; the `partnumber` is the display name instead |
| `rendertype` | no | `renderType` | `unit` (default) \| `subunit` (FR-062c) |
| `numunits` | subunit | `numUnits` | unit count; required for `subunit` (FR-062c) |
| `renderas` | subunit | `renderAs` | symbol name (FR-013b); required for `subunit` |
| `outline` | no | `width`,`height` | `unit` only: `[w, h]` grid units; omitted ⇒ derived from pins (§6.3). Ignored for `subunit` |
| `pins[].name` | yes | `Pin.name` | e.g. `A0`, `/Y3`; leading `/` is a safe plain scalar |
| `pins[].side` | yes | `Pin.side` | `left`\|`right`\|`top`\|`bottom` (FR-014) |
| `pins[].pos` | unit | `Pin.position` | int ≥ 0, grid units along the side; required for `unit`, ignored for `subunit` |
| `pins[].unit` | subunit | `Pin.unit` | unit letter (FR-014a); required for `subunit`; list order within a unit = slot order |
| `pins[].dir` | yes | `Pin.direction` | `in`\|`out`\|`bidir`\|`tristate` (FR-062a) |
| `pins[].number` | no | `Pin.number` | physical pin #; footprint/BOM metadata only |
| `groups[].name` | — | `PinGroup.name` | optional section (FR-063) |
| `groups[].pins` | — | `PinGroup.pins` | ordered member names (bit order) |
| `delays` | no | `delays` | `map[string]number`, ns (FR-064) |
| `behavior` | no | `behavior` | literal block scalar; verbatim (FR-066); evaluated by the slow simulator (FR-079). Supports registered `.R` outputs (FR-079), the extended `:+:`/`.CLK`/`.ARST`/`.APRST` (FR-079a), and the transparent-latch `.L`/`.G` suffix pair (FR-079d, e.g. 74573.yaml) |
| `clock` | iff `.R` | `clock` | names the global clock input pin for `.R` registered outputs (FR-062d); must exist with `dir: in`. E.g. `clock: CP` in 74574.yaml. A `.R` output that gives its own `.CLK` (extended, FR-079a) needs no global `clock:`, and a purely-latch part (only `.L` outputs, FR-079d — gated by a level, not a clock edge) omits `clock:` entirely. On a GAL part it is the explicit pin-1 clock designation (FR-066i) and may be present with no `.R` equation at all |
| `internal` | no | `internal` | optional list of buried registered-node names (FR-079c), e.g. `internal: [SR0, SR1, SR2, SR3, SR4, SR5, SR6]` for the 74HC165. Each must be a legal name, unique, and distinct from every pin name; each must be defined by exactly one `.R` equation in `behavior` (checked at Run). A buried node is read/written in the behavior block but drives no pin |
| `gal` | no | `gal` | optional GAL device name selecting **strict** dialect (FR-066a): one of `GAL16V8`/`GAL20V8`/`GAL22V10`/`GAL20RA10`. Omit ⇒ **extended** dialect (default; FR-079a). Server validates the name only |
| `partnumber` | iff `gal` | `partnumber` | GAL parts only (FR-066b): non-empty free-form **display name** (FR-005b), e.g. `"PC-DECODE-A"`; not a key and need not be unique (the library key is `id`). Absent on 74-series types |
| `description` | no | `description` | optional one-line function summary (FR-104); presentation-only. For a GAL part it is authored in the New GAL part dialog (FR-066c) since the part has no datasheet of its own |
| `category` | no | `category` | optional palette category string (FR-104a), e.g. `category: "shift registers"`. Normalized by the server (trim, collapse whitespace, lowercase); absent or empty ⇒ `"other"` (not an error); a list or mapping is malformed. Presentation-only. Stated in every shared-library and example file; see the vocabulary below |
| `notes` | no | `notes` | optional free-form prose (FR-125a), typically a `|` block scalar. Parsed for **any** component (no GAL special case), but authored only by the GAL dialog's Notes tab (FR-066h). Distinct from `description`: see the documentation-keys note below |
| `datasheet` | no | `datasheet` | optional mapping `{vendor, title, rev, url}` (FR-104) |
| `pins[].desc` | no | `Pin.desc` | optional pin role text (FR-104) |
| `pins[].olmc` | no | `Pin.olmc` | GAL parts only (FR-066i): `reg` \| `comb`, the declared type of an output-configured OLMC pin. Written by the GAL dialog on every output OLMC, with or without an equation; absent ⇒ inferred from whether `behavior` writes the pin with `.R`. Must be on a pin whose `dir` is not `in` (a load error otherwise, FR-066j). Ignored on non-GAL types |
| `mem` | no | `mem` | generated memory device only (FR-114f): mapping `{kind: ram\|rom, addressBits, dataWidth, locations, romFile?, ramFile?, ramLoad?}` driving the built-in memory behavior (FR-114d). Carried through verbatim; the client binds the behavior from it on load. `romFile` is the absolute content-file path (ROM only, FR-114e); `ramFile` is the absolute persistent save-file path and `ramLoad` the load-on-start flag (RAM only, FR-114g) |
| `physical` | no | `physical` | exporter-only package metadata (FR-062e); carried verbatim like `mem`; ignored by editor and simulators; presence triggers the completeness validation (§6.3) |
| `physical.pincount` | in block | — | total physical pins; with `pins[].number` + `power` + `nc` must tile exactly 1..pincount, all `pins[]` numbered, no duplicates |
| `physical.package` | no | — | free-form package name (`"DIP-14"`, `"SOIC-16"`); uninterpreted by the server — exporters own the mapping (e.g. to a KiCad footprint id) |
| `physical.power[]` | in block | — | `{name, number}`; `name` is the rail net label (`VCC`, `GND`) for exporters; names may repeat across entries (multi-ground packages) but must not collide with `pins[].name` |
| `physical.nc` | no | — | list of no-connect pin numbers |

**Category vocabulary (FR-104a, added 2026-12-11).** `category` is free-form and
the palette shows whatever names it finds, so this list is a **convention**, not a
validated enum; keeping to it keeps the palette from fragmenting into
near-duplicate sections. Library files use: `"logic gates"`, `"buffers"` (buffers,
line drivers, and transceivers), `"decoders"` (decoders and encoders),
`"multiplexers"`, `"flip-flops"` (flip-flops and latches), `"counters"`,
`"shift registers"`, `"arithmetic"` (adders, ALUs, comparators), `"memories"`
(generated RAM/ROM), and `"programmable logic"` (GAL parts). A part that fits none
may omit the key and land in `"other"`.

Documentation keys (`description`, `datasheet`, `pins[].desc`, `notes`) are all
optional and presentation-only: the server copies them onto the `ComponentType`
for the properties panel (FR-105) and never lets them affect geometry or
simulation. `description` and `notes` are **different fields and stay different**
(FR-125a): `description` is the one-line label the palette tooltip (FR-005a) and
the properties panel show, while `notes` is free-form prose that **neither
surface shows** — it is read in the part's own editor (§6.4). A multi-line
`description` is what the split exists to prevent, since a tooltip and a
properties row were designed around a phrase. A documented part looks like:

```yaml
type: "74138"
description: "3-to-8 line decoder/demultiplexer, inverting"
datasheet:
  vendor: Nexperia
  title: "74HC138; 74HCT138 3-to-8 line decoder/demultiplexer"
  rev: "Rev. 10, 26 Feb 2024"
  url: "https://assets.nexperia.com/documents/data-sheet/74HC_HCT138.pdf"
notes: |                 # FR-125a: free-form prose; block scalar, any length
  E3 must be tied high on the PRAM board — the pull-up is on the
  backplane, not the card.
pins:
  - { name: /E1, side: left, pos: 6, dir: in, number: 4, desc: "active-low enable 1" }
  # … other pins
```

A **generated memory device** (FR-114c/FR-114f) is an ordinary `unit` component
plus a `mem:` block; the client emits its full pinout so the server parses it
generically (no memory-specific pinout logic server-side):

```yaml
id: "type-PROGRAM_RAM"
type: "PROGRAM_RAM"            # the device's free-form name is its display name
description: "256×8 RAM (generated)"
mem: { kind: ram, addressBits: 8, dataWidth: 8, locations: 256 }   # ROM: romFile: "<abs>"; RAM persistence: ramFile: "<abs>", ramLoad: true (FR-114g)
outline: [4, 13]
pins:
  - { name: A0, side: left,  pos: 1,  dir: in }
  # … A1…A7, then CE/, OE/, WE/ on the left edge
  - { name: D0, side: right, pos: 1,  dir: bidir }   # dir: tristate for a ROM
  # … D1…D7 on the right edge
groups:
  - { name: ADDR, pins: [A0, A1, A2, A3, A4, A5, A6, A7] }
  - { name: DATA, pins: [D0, D1, D2, D3, D4, D5, D6, D7] }
```

**Why a YAML literal block for `behavior`.** Under `|` every line is literal text
with newlines preserved and **no escaping**, so GALasm operators (`/ * + = ( )`)
pass through untouched — exactly what FR-066's "capture verbatim" needs, and the
lowest-ceremony way to hand-type equations. Two gotchas the author must know:
(1) `#` inside the block is literal text, not a YAML comment — use GALasm's `;`
for comments there; (2) the block's indentation is stripped, so indent the whole
block consistently.

**Behavior dialect — `gal:` (FR-066a).** Omitting `gal:` (the case for every
74-series part, which is not a GAL) selects the **extended** dialect (FR-079a):
the union of the four GAL device languages with capacity limits lifted, plus an
XOR operator — enough to model parts that flat SOP cannot (the 74HC283 adder via
XOR; the dual-clock 74HC74/192/193/595 via per-output `.CLK`). Naming a device
(`gal: GAL22V10`) selects **strict** validation (FR-079b): the simulator accepts
only that device's language and capacity and refuses to run otherwise — the mode
to use when authoring an actual GAL you intend to burn. The value vocabulary is
GALasm's own four device names, so a strict part's `gal:` matches the device line
of the equivalent `.pld`. Strict never changes simulation *results*, only whether
the block is accepted, so a part can be developed in extended mode and later
locked to a device.

**Authoring gotchas (hand- or AI-written).** Quote any all-digit scalar (`type:
"74138"`); single-letter names such as `N`/`Y` stay strings under the 1.2 core
schema (`yaml.v3`) and need no quoting; unknown top-level keys are ignored, not
errors (FR-066), so future sections (e.g., richer timing) are additive.

**GAL parts load leniently (FR-066j).** A file declaring `gal:` is refused only
when it is not valid YAML. Any other rule in the table above that it breaks
becomes a definition error carried on the loaded type (§6.3; `loadErrors`,
§7.1), the part loads, and its placed instances draw red (FR-066l). A file
without `gal:` is held to the table exactly as before.

### 7.7 `.tv` test-vector file (JSON sibling — FR-115a)

A test-vector set is a JSON document saved beside the design (extension `.tv`),
read/written through the same `/api/v1/design/{load,save}` endpoints as a design
(§6.4) — they neither interpret nor extension-check the body. Shape:

```json
{ "formatVersion": 3,
  "inputs":  [ { "refdes": "A-1", "pin": "OUT", "label": "A" },
               { "refdes": "A-2", "pin": "OUT", "label": "B" } ],
  "outputs": [ { "refdes": "A-5", "pin": "IN",  "label": "Sum" },
               { "refdes": "A-6", "pin": "IN",  "label": "Cout" } ],
  "io":      [ { "refdes": "A-9", "pin": "P",   "label": "DBUS" } ],
  "rows": [ { "in": ["0","0"], "io": ["1"], "out": ["L","L"] },   // harness drives DBUS
            { "in": ["1","0"], "io": ["H"], "out": ["H","L"] },   // harness observes DBUS
            { "in": ["1","1"], "io": ["X"], "out": ["L","H"] } ] }
```

- **The panel's document (FR-115m).** The conventional sibling name
  `<project dir>/<design base>.tv` is what the test-vector panel **associates**
  itself with when it opens: it auto-loads that file if it exists, Saves back to
  it without a dialog, and prompts Save/Discard/Cancel if closed while modified.
  Save As and Load re-point the association at another `.tv` file; nothing in the
  file's own shape records the association, which is live state of the panel.
- **Columns bind by `refdes`+`pin`**, never by label (FR-115a): relabeling a
  switch/indicator (FR-011b) does not break a file. `label` is a display cache,
  refreshed from the live design on open. An 8-wide indicator (FR-071d) and a hex
  display (FR-071j) each appear as eight output columns with pins `D0`…`D7`.
- **Port columns (FR-115f)** are identified by the **port's own** `(refdes, pin)`:
  a 1-wide port as `(refdes, "P")`, a multi-bit portN as N columns `(refdes, "P"i)`.
  This is the natural, stable identity an author writes by hand and that reconciles
  by `(refdes,pin)` like any other column — a port input cell drives its net via
  the simulator's stimulus (FR-115f), a port output reads its net directly
  (FR-094e); no helper components exist in the design.
- **Bidirectional columns (FR-115i)** — a `bidir` port's own `(refdes, "P")` (or a
  portN's N per-bit `(refdes, "P"i)`), carried in the separate `"io"` array. Each
  per-row `io` cell is drive-or-observe: `"0"`/`"1"` **drive** the net (like an
  input, via the stimulus, FR-115f/FR-094e); `"H"`/`"L"` **release and assert**;
  `"X"` (default) releases and asserts nothing. A cell drives iff it is `"0"`/`"1"`.
  Same `(refdes,pin)` reconciliation as any column.
- **Cell symbols:** input cells `"0"`/`"1"` (an input switch only ever drives 0 or
  1, FR-071c); a **clock column** (FR-115e — a **scripted clock source**: a clock
  generator, identified by its own `(refdes, "OUT")`, or a clock-source port
  (FR-094f), identified by its own `(refdes, "P")` exactly as any port column)
  additionally allows `"C"` (apply
  one full positive pulse); output cells `"H"` (expect 1), `"L"` (expect 0), `"X"`
  (don't-test). Which input columns are clock columns is re-derived from the design
  on open (`kind:"clock"` is live-only, never stored) — so **marking a port as a
  clock source changes no `.tv` file**: the column set, its order, and the format
  version are all untouched, and only that column's legal cell alphabet widens.
- **Reconciliation on load:** the file's `inputs`/`outputs`/`io` are matched against
  `deriveColumns(design)` (§6.16) by `(refdes,pin)`; a mismatch (a file column the
  design lacks, or a design column the file lacks) is a **warning**, not a load
  failure (FR-115a) — the editor opens with the design's current columns, carrying
  over the file rows that still align. A cell **manufactured** for a design column
  the file lacks takes `defaultInputCell` (§6.16, FR-115p): `C` for a clock column,
  `1` for an **active-low** input column (its label begins or ends with `/`), `0`
  otherwise, and `X` for an output or io column. This is the **only** observable
  effect FR-115p has on existing files, and it needs no `formatVersion` bump: a
  file records every cell it owns explicitly and is read back verbatim, and the
  `activeLow` stamp is live-only (never serialized), exactly like `kind:"clock"`.
- **Versioning:** `formatVersion` + a `migrate()` chain mirror the design format
  (§7.4/FR-060c). v1 is the initial, combinational-only version; **v2** marks the
  sequential `C` input symbol (FR-115e) — the shape is unchanged, so the v1→v2
  migration is the identity and every v1 file is a valid v2 file; **v3** (current)
  adds the `io` column array and per-row `io` cell array (FR-115i), the v2→v3
  migration adding an empty `io:[]` to the column set and to each row. Run
  **results** (pass/fail, actuals) are presentational and are **not** stored here
  (FR-115d).

### 7.8 Project manifest (`*-manifest.json` — FR-121a)

A JSON file at the project root:

```jsonc
{
  "formatVersion": 1,          // migration anchor, like the design format (FR-060c)
  "name": "WUT-4 CPU",         // project display name (top-bar indicator, FR-121b)
  "mainDesign": "cpu.json"     // optional: bare filename of the main design at the project root
}
```

- **Recognition is by name pattern, tolerant of the prefix:** any file at the
  project root whose name ends `-manifest.json` (case-insensitive, §6.5a). New
  Project writes `<folder name>-manifest.json`, but renaming the folder outside
  the app never orphans the manifest. Several matches → the first in sorted
  filename order is recognized and the condition is reported (FR-074).
- **Optional:** a project with no manifest is fully functional — its display
  name is the folder's base name and it has no main design. A manifest that
  fails to parse degrades the same way, with a warning (never an error).
- **`mainDesign`:** recorded by the client on the **first design save** into a
  manifest-carrying project whose `mainDesign` is unset (§6.19); a recorded
  main design that no longer exists is cleared in the served info with a
  warning (§6.5a). Open Project opens it immediately when present (FR-121b).
- **Read/write:** the server parses it tolerantly for `/project/info` and
  rewrites it — unknown fields preserved — during Duplicate Project (§6.5a);
  the client's `mainDesign` update is a read-modify-write over the design
  load/save endpoints (the `.tv` precedent, §6.4). All other client access
  goes through `/project/info`.
- **Exclusions:** manifest files are excluded from design listings unless
  `manifests=1` (§6.4), and a design may not be **saved** under a matching
  name (the save validator, §6.19) — so a manifest can never be opened or
  clobbered as a design.
- **Migration:** `formatVersion` is the anchor; v1 is current. Future changes
  migrate forward like §7.4; tolerance to unknown fields means older servers
  simply ignore newer additions.

---

## 8. Key Design Decisions

| Decision | Alternatives Considered | Choice | Rationale |
|---|---|---|---|
| No-connect mark: how it attaches (FR-071i) | (a) a built-in object like the pull-up, attached by lying on top of the pin; (b) an object that stores the pin it marks and moves with it; (c) a DRC-report-only flag with no schematic presence (the waiver, FR-124e, already being that) | **A `ncPins` string array on the marked `ComponentInstance`** — a field of the thing it marks, not an object | Attachment becomes **identity, not geometry**: it cannot detach, and move, rotate, copy/paste, delete, subunit siblings, and the refdes allocator all carry it correctly with no new code. (a) can silently drift off its pin — leaving a visible X while the DRC resumes reporting the pin — and would burn an A-series designator per mark, need a label exemption, and require an explicit skip in every rule, the netlist, flatten, the C generator, and both exporters. (b) avoids the drift but pays all the same instance-plumbing costs for it. (c) already exists and is a different thing: a waiver suppresses a *finding* in a session-local report, whereas the mark is a statement on the *drawing* that the reader of the schematic can see |
| Palette categories: where the default and normalization live (FR-104a) | (a) client normalizes when building the palette; (b) both sides | **Server only (§6.3); `category` always populated in JSON** | One rule in one place. The client gets a ready-to-group string and cannot disagree with itself between startup, project switch, and live create — all three receive server-parsed types. The client keeps a one-token `?? "other"` fallback only as a guard, not as a second definition. |
| Palette categories: where the open/closed state lives (FR-006d) | (a) `localStorage`, so it survives reload; (b) the design or project file; (c) the store | **A module-level `Set` in `app.js`, session-only** | It is a view preference, not design state, so (b) and (c) — which bring undo and dirty-tracking with them — are wrong. (a) is a cheap later addition if wanted; session-only was chosen to match the "all closed at startup" rule. |
| Palette categories: built-ins (FR-006c) | Fold the lower region into categories too ("built-in" as one more section) | **Upper region only; the 50/50 split stays** | The request was about YAML component files; built-ins have no YAML and are few enough to need no grouping. Keeping the split leaves FR-006a's layout, and muscle memory for the built-ins, intact. |
| No-connect mark: palette entry (FR-071i) | Add it to `BUILTINS` with a null footprint and no pins | **A separate `PIN_MARK_TOOL` export the palette appends** | Every consumer of `BUILTINS` assumes its entries are placeable types (placement, type resolution, refdes series, the generator's and exporters' type switches); a pins-less pseudo-type in that list means auditing all of them for a member that can never be an instance. The separate export costs one line in the palette and nothing anywhere else |
| Canvas tech for the drawing surface | SVG/DOM (declarative, easy hit-testing); WebGL (fast, heavy) | **HTML5 Canvas 2D (immediate mode)** | Full control over high-frequency drag/rubber-band/pan/zoom; predictable perf on large designs (NFR-005); avoids DOM-node blowup that SVG suffers; WebGL is overkill for 2D lines/rects |
| UI "chrome" stack | React+Vite; Preact/htm; Lit | **Vanilla ES modules, no build step** | Honors the no-build/plain-JS constraint; the chrome is modest; the complexity that grows (canvas engine) lives outside any framework anyway; a framework can be added later because chrome is decoupled (user-confirmed) |
| Mutation path | Direct model edits from event handlers | **Single Command pipeline through the Store** | Makes undo/redo total and uniform (FR-024, NFR-006); one place to set the dirty flag (FR-049a); testable commands |
| Net representation | Compute nets geometrically (intersections) at read time; store nets only; connection-by-name net labels | **Graph of `Vertex` nodes + union-find over vertex ids; `nets` stored as derived convenience** | FR-059a forbids pixel-geometry-dependent connectivity; id-based union-find is exact and pixel-free; storing nets aids downstream tools (A1/A4); net labels rejected by stakeholder |
| Junction identity | (a) reference a point on a wire by coordinate; (b) junction endpoint stores *target wire id* + render-only coord; (c) split host wire into two records on branch | **First-class `Vertex` objects shared by id; a branched wire keeps one record with the junction as an interior `node` path-point** | Symmetric (no host/branch parent-child); deleting a wire just drops a vertex ref-count (eliminates the G2 special case); shared vertex holds the only position copy so junctions can't drift; preserves "the wire I drew" as one record for select/delete (FR-033a) and aligns with FR-031/033 in-place editing; cleanly absorbs the future off-sheet **connector** tool and edge-connector components as new vertex kinds |
| Bus connectivity (N nets) | Treat a bus as one net; expand bits only in a downstream tool; per-bit explicit net objects | **Bit-lane union-find: a bus = `width` lanes `(busId,i)`; group snap binds bit i, bus↔bus joins lanes by index, breakout taps one lane** | A bus is genuinely *width* signals (FR-037a); lanes make wires, group snaps, bus joins, and breakout all the same union; subsumes the old "one net per bus" bug; provenance (`{bus,bit,name}`) serves downstream tools (FR-060a) |
| Bus group-match tie | First group in file order (silent) | **Auto-connect only on a single match; prompt to disambiguate on ≥2 (FR-041b)** | Silent guessing is wrong for chips with multiple equal-width groups (e.g., ALU A/B/Y); stakeholder confirmed → promoted to requirement; withdraws design-only assumption A3 |
| YAML file format | Bespoke line-oriented grammar; Markdown-with-frontmatter; TOML; **YAML** | **YAML (`gopkg.in/yaml.v3`, 1.2 core schema)** | A well-known format an LLM can emit reliably when transcribing datasheets (a stakeholder goal); free comment/escape/unknown-key handling (FR-066); the `\|` block scalar makes hand-typing GALasm equations ceremony-free. Supersedes the earlier "syntax TBD / strawman" and closes OQ-001 |
| Component outline source | Declared physical `package:` resolved by a parser registry/parametric generator to outline + pin numbers (earlier design) | **Explicit `outline: [w, h]` else a pin-derived default box; no package mechanism at all** | Stakeholder removed packages: power/ground (the only reason the physical package mattered for the symbol) do not exist in file/editor/sim, and outlines are better derived from author-placed pins (FR-014). Eliminates `packages.go`, the package-name grammar, and the `pincount`/generator entirely; physical pin `number`s, if used, are author-stated optional metadata. Supersedes the package-registry decision (was FR-062b). (The later exporter-only `physical:` block, FR-062e, reintroduces package *metadata* — `package` free-form and uninterpreted, `pincount` used only to validate numbering completeness — without reviving this mechanism: nothing about the symbol, editor, or simulation reads it) |
| Subunit package model (FR-013a) | One instance owning a `subunits[]` array of positions; teach wires/netlist/hittest/persistence about sub-identities | **N sibling instances sharing a U-number (refdes `U5A`…), one per unit** | Each gate is independently placeable/movable/rotatable like any instance, so wiring, netlist (`U5A.1Y`), hit-test, and persistence work unchanged; the "package" is just a shared U-number + grouped drop/delete (FR-018b). Symbol geometry lives in one module (§6.8a) consumed by model/renderer/hittest so they cannot drift |
| Coordinate system | Store pixels; store mm | **Store integer grid units; derive pixels via viewport** | Everything snaps to grid by construction (FR-021); zoom/pan are pure view transforms; rotation by 90° preserves grid (§6.7) |
| Rotation pivot | Rotate about component center | **Rotate pin offsets about the instance origin** | Guarantees rotated pins stay on integer grid intersections (FR-021) without half-grid artifacts |
| File I/O location | Browser native file picker / downloads | **All FS access server-side via REST** | FR-053 requires server-assisted navigation; keeps a single trusted FS actor; localhost-only (NFR-001) |
| Server framework | gin/echo/chi | **net/http standard library** | Tiny API surface; no dependency; matches the project's minimalist Go style |
| Slow-simulator timing model | Zero-delay settle (fixpoint per edge); event-driven with the YAML ns delays | **Unit delay: 1 unit = 1 simulated ns, double-buffered synchronous update (FR-078)** | Stakeholder-chosen. Deterministic and evaluation-order-independent; settling ripples one component level per step (observable sequence); the clock `period` (ns) sets steps/cycle with no conversion factor; a design not settled by the next edge is a *visible* timing failure. Trade-off accepted: every component takes 1 ns regardless of internal depth |
| Four-state combination rule | Strict pessimism (any U operand → U; the vision statement's original rule, chosen first) | **Selective pessimism: `0 AND x = 0`, `1 OR x = 1`; other U combinations → U; Z reads as U (FR-077)** | Reworked 2026-06-12 (supersedes the strict-pessimism decision): under strict-U, registered feedback could never be initialized — `0 AND U = U` made even a held synchronous clear/load ineffective (discovered on the 74163), so no sequential part could leave U. Selective pessimism is what real logic permits; genuinely uninitialized paths still surface as U, preserving the debug intent |
| Clock pin for `.R` outputs | Name convention (CP/CLK/CK); infer from equations | **Explicit `clock:` YAML key (FR-062d)** | Unambiguous and parser-validated; makes the 74574's named-clock convention machine-readable; additive per FR-066 |
| GAL output type and clock: where the intent lives (FR-066i) | (a) keep inferring registered-ness from `.R`, and emitting `clock:` iff some output is registered; (b) a new `dir` value (`reg`); (c) a per-pin `olmc: reg\|comb` key plus an authored `clock:` | **(c)** | (a) is the reported bug: a part blocked out before its logic loses its output types on save, and its `clock:` then contradicts the inference, so it cannot reopen. (b) would push a GAL-only notion into the `dir` vocabulary that every part, the netlist, the DRC and both engines read. (c) is additive (FR-066) and GAL-scoped and leaves `dir` meaning what it means everywhere; a pin without the key keeps the old inference, so no existing part must migrate |
| Inconsistent GAL definitions (FR-066j) | (a) reject at load, refuse to open, block Save until consistent (the prior rules); (b) accept and silently normalize on save; (c) accept, keep what cannot be represented, and report conflicts as errors computed from the definition | **(c)** | The author's process runs through inconsistent states for long stretches (pinout before logic), so (a) blocks legitimate work and sends the user to a text editor, and (b) destroys intent. Errors computed from the definition — never stored — cannot go stale, and one `galDefinitionErrors` shared by the dialog, the canvas and the run/generate/test-vector refusals keeps every surface in agreement. GAL-only: nothing authors 74-series files in-app |
| What counts as a GAL definition error (FR-066j) | Every gap (a declared output with no equation, no clock yet, content the dialog cannot edit) as well as every conflict | **Conflicts only; gaps simulate at U (FR-080) and kept content is a load note** | Counting gaps would paint every part in progress red and leave the design unrunnable for the length of the design process — the opposite of the workflow this serves. Counting kept content would draw the hand-written shared 22V574 (`.E`, `AR`, `SP`) red for a limitation of the dialog rather than a fault in the part |
| Expressing parts beyond flat SOP / one clock (74HC74, 165, 283, 595, …) | (a) integrate a full **Verilog** parser + 4-state event simulator; (b) a bare `galasm: strict` boolean; (c) hand-coded **native-JS** behaviors for the hard parts (the `BEHAVIORS` escape hatch already used by built-ins); (d) compose hard parts as **sub-designs** of primitive built-ins (§6.14 hierarchy) | **Device-named dialect: `gal: <device>` ⇒ strict that device; omit ⇒ extended (union of the four GAL dialects, capacity lifted, plus XOR) — FR-066a/FR-079a/FR-079b** | Verilog is an order of magnitude more code than the whole engine, imports a worldview that clashes with the unit-delay SOP model, and the stakeholder dislikes it — disproportionate for ~5 parts. A boolean can't say "fits *what*", and breaks the moment a second device matters; naming the device makes strict a real "would this burn?" gate and gives *extended* a principled definition (the GAL20RA10's per-output `.CLK` is real GALasm, so independent clock domains aren't invented syntax). Strict is a pure accept/reject gate, never a second evaluator. The native-JS (c) and sub-design (d) paths remain available for behaviors no GAL can express (74HC165 async variable load) — they sit *outside* the `gal:` flag and are out of scope for this change |
| Buried registered internal nodes (74HC165 & kin, FR-079c) | (a) infer a buried node from any `.R` LHS that matches no pin — no new YAML key; (b) a separate per-entity value buffer with a new `readNet` branch and an explicit swap; (c) native-JS behavior (the `BEHAVIORS` escape hatch); (d) compose from primitive built-ins as a sub-design | **Explicit `internal:` node list + realize each node as a driver-less *virtual net* appended to the net array** | Explicit declaration keeps typo-safety (an unknown signal still errors, vs. (a) where a mistyped pin silently becomes a buried node) and is self-documenting. The virtual-net realization reuses `readNet`, `updateRegisters`, `evalOutput`, and `resolveNet` **unchanged** — a buried node is just a net with one driver and no conductor — so it inherits the one-unit-delay, four-state, U-propagation semantics for free and both engines stay in lock-step (FR-107); (b) reimplements that machinery for no gain. (c)/(d) are the heavier escape hatches reserved for behaviors no GAL can express (async variable load); a buried *shift register* is ordinary registered logic that only lacked a way to name hidden state |
| 74HC165 parallel load: sync vs. async | Model load faithfully **async** (needs a new variable-async-load engine primitive); model it **synchronously** (folds into the `.R` D-equation, no engine change); omit load entirely (support only shift) | **Synchronous load, folded into each stage's `.R` D-equation, documented as an approximation** | The real part loads asynchronously, but the engine has no variable-async-load primitive and adding one is out of scope (the standing FR-079a/§8 position, restated across two prior decisions). A sync-load approximation reuses the buried-`.R` mechanism with zero new machinery and matches the real part whenever load is followed by a clock (the normal usage); the gap is stated in the YAML header and FR-079c. Omitting load would make the part far less useful for no saving |
| API versioning | Unversioned routes | **`/api/v1/` prefix** | New endpoints (future transpiler) added without breaking clients (NFR-004) |
| Fast-engine deliverable & runtime split (FR-116/FR-116a) | Single emitted `.c` with the runtime text prepended; server-side compile and/or run; generated-only program with no fixed runtime | **Two-file delivery: a fixed, hand-written, documented `runtime.h`/`runtime.c` pair copied verbatim beside the thin generated `<design>.c`; user compiles with plain `cc`** | Stakeholder-chosen (2026-07-02). A human-readable runtime with a documentable API keeps every subtle semantic (FR-077/FR-081–083/FR-078/FR-115c/e) in one auditable, natively-testable C file; the generator stays small (tables + lowered expressions); no toolchain dependency enters the product — compilation is the user's step |
| Fast-engine batch I/O (FR-117/FR-118) | Teach the C program to parse `.tv` JSON; bake vector rows into the emitted source; VCD as the primary output | **Columns baked at generate time (they derive from the design), rows as plain whitespace text on stdin; stdout transcript + stderr conflicts; VCD as a later `--vcd` flag** | Avoids a JSON parser in C; rows-on-stdin lets vectors change without regenerating; a line-oriented transcript is directly diffable against `runVectors` output — the cheapest FR-107 parity harness (`gen-open.md` sequencing) |
| Bidirectional switch elements — transmission gate & relay (FR-071g/FR-071h/FR-083a) | (a) two back-to-back conditional tri-state drivers (drive B with `curr[A]` when closed, and A with `curr[B]`); (b) variant of (a) with "resolve the net excluding my own contribution" to cancel the reflection; (c) **dynamic net merging** — a closed contact makes its terminal nets one net: per-step union-find over net indices, one `resolveNet` per merged group; (d) support in both engines at once | **Dynamic net merging (c), slow engine only for now — `kind:"pass"` entities + per-root resolution in `sim.js`; Generate C refuses (FR-116)** | (a) is subtly wrong: once both sides carry a value the switch's own reflection sustains it — release the external driver and the net latches its old value forever, an unintended charge-storage artifact; (b) cures that only by contorting the contribution model. Merging matches what a four-state no-analog simulator can honestly claim: strength survives a closed contact (weak pull stays weak, FR-083), the existing conflict machinery works across it (FR-082), chains merge transitively, and `valueOfPin`/display need no change. Charge storage on an isolated node is declared an explicit non-goal (weak keepers cover retention); a U control conservatively forces the terminal groups U. Slow-only is a clean incremental line (stakeholder-chosen 2026-07-07): vectors run on the slow engine so they work day one, and fast support can be added later without reworking FR-083a because both engines share the net-resolution semantics (FR-107) |
| Sub-design embedding & off-sheet connectors (FR-094–FR-103) | (a) embed a copy of the child like FR-057; (b) two separate primitives (a port object and a distinct connector object); (c) compute multi-sheet/hierarchical nets in the editor at edit time | **One `port` built-in (a new `connector` vertex kind) serving both roles; a sub-design instance is a live relative-path reference whose interface is resolved to a synthetic in-memory `ComponentType`; flatten + cross-file label-union composed only at Run** | The synthetic type lets the whole pin/vertex/wire/netlist/render pipeline serve hierarchy unchanged — only render style, navigation, and flatten are new; a live reference keeps one source of truth (no stale copy, supersedes FR-057 here); the junction-identity decision already reserved a single `connector` vertex kind for this; composing cross-file nets only at Run keeps single-sheet editing fast and local (NFR-005); render style is deliberately cosmetic so simulation semantics never depend on a symbol toggle (stakeholder-confirmed) |
| Project identity (FR-121/FR-121a) | A required project file (KiCad-style — breaks every existing design folder); an app-side project registry/config; keep the implicit "the design's directory" conventions (the reverted FR-120 approach) | **A project *is* a directory; an optional, pattern-recognized `*-manifest.json` adds display name + main design** | Five features had already converged on the design's directory as an anonymous grouping (FR-098, FR-101, FR-115a, FR-116, reverted FR-120); naming it dissolves the reverted complexity (scope-follows-file plumbing, save-first refusals, Save As copy semantics). No required marker → zero migration for existing folders; pattern recognition rather than a fixed filename survives folder renames (KiCad-conventions review, `divergences.md`) |
| Where "current project" lives (FR-121) | Server-side open-project session state; inferring the project from each design path per request | **Client-only store value; every project-aware request carries the directory as a parameter** | Preserves the server's total statelessness, which the resilience story depends on (§6.12a: reconnection needs no session transfer); the client already owns `savePath`/`designName` the same way |
| Duplicate Project mechanism (FR-121f) | Client-orchestrated copy (list + per-file load/save round trips, client-side manifest rewrite); server-side copy with rollback on failure | **One `POST /project/duplicate` doing a recursive server-side copy + manifest rename; no rollback — partial destination left and reported** | One round trip and byte-verbatim fidelity (no client staging or JSON re-encode of design files); the manifest rename needs server-side tolerant JSON handling anyway (§6.5a); rollback machinery is disproportionate for a localhost tool — the report-and-manual-cleanup rule is FR-121f's stated behavior |
| Reuse of a composite across projects (FR-121j) | (a) do nothing — reuse stays a manual file copy; (b) **closure-aware import**: copy the block and its dependency closure into the current project; (c) a flat shared **block library** resolved by id (`lib:<id>` beside the relative child path), with the invariant that a library block may reference only other library blocks; (d) make component YAML itself composable from child type ids | **(b) Import Block — a copy, with its closure** | The regress that made composite components look impossible ("children need a nested `components/`") comes from references being **paths**, not from composition: ids resolve against a flat namespace, so nesting was never required. What is actually missing is *reuse outside the defining project*. (b) buys that with **no new reference kind** — the save format, FR-121d, flatten, and the C generator are all untouched — and forces the closure computation any later option needs. (c) is the principled end state but threads a second reference kind through the save format (+migration), the embed dialog, the boundary rule, cycle detection, flatten, DRC, and cgen; it should wait until copies are *observed* to drift, which is (b)'s one real cost (a copy is a fork, FR-121j). (d) is rejected outright: a second composition mechanism beside sub-designs, whose authoring surface is a hand-written netlist in YAML — strictly worse than the schematic that already exists — and it walks back the FR-094–FR-103 decision to prefer a live reference over an embedded copy. Nesting `components/` is rejected permanently. (Analysed in a scratch note, 2026-08-06, since removed — this row is the surviving record; option B chosen 2026-08-09) |
| Where the import closure is computed (FR-121j) | Entirely server-side (Go walks the design JSON); entirely client-side (load + re-save every file through `/design/save`) | **Client walks, server copies: the client sends a copy plan of paths; the server preflights collisions and copies byte-verbatim** | The alternatives each duplicate knowledge in the wrong place. A Go walk would re-implement the save format — `kind:"subdesign"` `childPath`s, port `target`s, `typeData.id`, `mem` data paths — in a second language, where it would silently rot behind `persist.js`; the server today parses **no** design content and this keeps it that way. A pure client copy would re-encode every design through the JSON save endpoint, losing the byte-verbatim fidelity the Duplicate Project row above was chosen for, and could not perform the id-collision check at all (the merged palette hides which tier a type came from). The plan-and-execute split gives each side exactly what it already knows, and makes the all-or-nothing preflight possible in one place |
| Data-path storage form (FR-121g) | Always absolute (status quo — breaks Duplicate self-containment); always relative (breaks FR-121d's anywhere-on-disk exemption) | **Absolute in memory; relative on disk iff inside the project** | Exactly the proven `childPath` boundary conversion (FR-098) — one pattern, two field families; consumers (sim run-time, cgen bake) never see a relative path; Duplicate's shared-data warning scan falls out for free — any absolute mem path in a saved design is by construction outside its project |
| Project-boundary enforcement point (FR-121d/FR-121e) | Server-side path validation on save/load/embed | **Client-side checks (embed dialog refusal, save-dialog validator); server unchanged** | The server deliberately does not sandbox paths (§4.2: trusted single-user local FS); the boundary is a project-hygiene UX rule, not a security control — and server enforcement would break the legacy outside-project references FR-121d explicitly requires to keep loading |
| Magic UART: built-in vs. metatype (FR-122) | Server-persisted generated metatype with a New-UART dialog (the memory path, FR-114); a fixed built-in in `BUILTIN_DEFS` | **Fixed built-in** | The device is byte-fixed with no configurable parameters, so the FR-114 machinery (dialog, `mem`-block YAML, Go server parsing) buys nothing (YAGNI). A built-in needs no server change, no dialog, no library file — much less surface. A future width-configurable variant would migrate toward the FR-114 generator |
| Magic UART: behavior location (FR-122b) | Inline in `sim.js`; a source-only `BEHAVIORS` function (like clock/reset) | **Dedicated net-free `uart.js` core** | The behavior reads input nets and keeps state — the exact criterion that made `memory.js` a separate, unit-testable core rather than a `BEHAVIORS` entry. Mirrors a proven pattern and gives the fast engine one semantic reference |
| Magic UART: uncertain (U/Z) CS//CE/ at edge (FR-122b) | Emit pessimistically (as memory drives U on the bus, FR-114d); emit a placeholder byte; **do not emit** | **Emit only when CS/ and CE/ are exactly 0** | A character is an irreversible side effect; a phantom byte corrupts the console stream unrecoverably. Requiring certainty keeps output deterministic and both engines trivially in agreement — a deliberate divergence from memory's recoverable-bus pessimism. Undefined data bits mask to 0 (U→0, FR-114g), since ASCII has no U encoding |
| Where the panel area's dragged height lives (FR-115n) | `store.state` with a notifying setter; inside each panel module; recomputed pixel heights kept in JS on a window-resize listener | **One fraction in a small `chrome/dock.js` module, applied as a `flex-basis` percentage** | The store is the design/command pipeline (§6.10): a drag would notify canvas, toolbar, properties, and status bar up to 60×/s for a change none of them read. Panel-local state cannot work either — the height belongs to the area, which outlives any one tab. Percentages make a window resize a pure CSS event (no listener, no JS), which is exactly FR-115n's "a resize preserves the proportion", and module state gives the session-only, never-persisted lifetime for free. (Was *two* fractions while the panels stacked; one since FR-123, §6.16a) |
| Keeping the design editable under the test-vector panel (FR-115h, 2026-08-02) | Keep the read-only lock; narrow it to when the tab is *frontmost*; keep it only while a run is held; remove it and re-derive columns live | **Remove it; the panel reconciles its columns against the design on every design edit** | The lock bought exactly one property — the auto-derived columns (FR-115b) could not go stale — at the price of a global mode. That price rose sharply when the panel became a **tab** (FR-123): a design that refuses edits because a table is open *behind the Console tab* gives the user no visible cause, which is what prompted the change. Narrowing it to the frontmost tab makes the mode flicker as tabs are switched and contradicts FR-123's deliberate choice of open-ness over visibility; keeping it only under a hold leaves the same unexplained mode, just rarer. Re-deriving live costs one string comparison per store notification and reuses `reconcileVectors` **verbatim** from the `.tv` load path (FR-115a) — the alignment-by-`(refdes,pin)` logic already existed, which is what made removal cheap rather than sweeping |
| What a live column change does to the `.tv` document (FR-115h/FR-115m) | Reconcile silently; reconcile and post a tray notice without dirtying; reconcile and mark the document modified | **Mark it modified (and report added/dropped columns in the notice line)** | After a reconciliation the in-memory rows genuinely differ in shape from the file on disk, so a clean flag would be a lie — and worse, it would let the user close the tab with no prompt and silently lose a table that no file matches. Dirtying costs one spurious Save prompt when the user changes their mind about a switch; not dirtying costs authored expected values. The notice line still names what was added and dropped, so the change is never invisible |
| Detecting "the design changed" in the panel (FR-115h) | Diff the design; hash it per notification; watch the `dirty` flag; a store revision counter | **`store.state.designRev`, bumped by every design-mutating store path** | The store notifies for selections, tool changes, and tab switches, none of which are design edits, and the panel must react to edits alone. `dirty` is wrong (a save clears it while the design keeps changing); hashing or diffing a design per notification is work proportional to the design for a question answerable in O(1). One counter, bumped in the five places that mutate (`dispatch`/`undo`/`redo`/`applyLive`/`replaceDesign`), cannot miss an edit or fire without one |
| Stacked panels vs. tabs for the bottom dock (FR-123) | Keep stacking and add a third panel per surface; a single panel that swaps content with no strip; an accordion (all headers visible, one body expanded) | **A tabbed area: one strip, one visible body, one height** | Stacking divides a fixed bottom region N ways — with three surfaces open nothing has usable height, and each addition needs new divider arithmetic (the two-fraction `dragTo` this change deletes). A tab strip costs one row of chrome no matter how many kinds exist, which is the point: a DRC report becomes a `TABS` row and a host element. An accordion keeps every header visible but re-opens the same division-of-height problem the moment two bodies are expanded, and a strip-less swap gives the user no way to see what else is open |
| Where "which tab is frontmost" lives (FR-123) | `dock.js` module state, beside the fraction; a DOM query (`:not([hidden])`) at read time | **`store.state.dockActive`/`dockOrder`/`dockUnread`, maintained by the same setters as the open flags** | Unlike the height, the *toolbar* reads it: FR-123's menu rule branches on open-but-not-frontmost, so the value must notify subscribers. It changes on a click, not per frame, so the cost objection that keeps the fraction out of the store does not apply. Keeping it beside `vectorPanelOpen`/`consolePanelOpen` also makes "close the frontmost tab ⇒ select the MRU remaining one" a single rule in a single place, rather than a handshake between the dock and two panel modules |
| How a divider resize reaches the canvas (FR-115n) | Call `canvas.resize()`/`requestRender()` from the drag handler; resize only on pointer-up (drag a preview line); throttle the canvas with a timer | **Change `flex-basis` and let the existing `ResizeObserver` (§6.13) refit, with the drag coalesced into one `requestAnimationFrame`** | The observer path is the same one that already runs when a panel opens or closes, and `resize()` touches no view state — so "re-extend, not rescale" is inherited rather than re-implemented, and the dock needs no reference to the canvas at all. rAF coalescing bounds the work at one backing-store resize + one redraw per frame (a pan gesture's cost); resize-on-release would show a stale schematic under a moving divider |
| Which cells cycle and which keep a list (FR-115o) | All cells cycle (io included); all cells stay `<select>`; a per-cell text field | **Cycle input/clock/output cells (2–3 symbols); keep `<select>` for io cells (5 symbols) and the hex role selector (named roles)** | One click per state change is a real gain at 2–3 symbols and a real loss at 5, where reaching `X` can cost four wrong values — each of which is a live edit that dirties the document and clears results. A native `<button>` also satisfies FR-115o's keyboard clause with no key handler of ours, and the io cell's list keeps its two-role alphabet visible at a glance |
| Where the FR-115p active-low rule is evaluated | Test the label at each use (panel, `reconcileVectors`, `tv2txt`); bake the base label into the generated program; recover the base in `tv2txt` by stripping the bit index | **Evaluate `isActiveLowName` once in `deriveColumns` and stamp `activeLow` on the column; bake that flag as `rt_incol.active_low` for `--columns` consumers** | The rule reads a `portN`'s *instance* base label, which no consumer downstream of the label can recover — the per-bit label appends the bit index and hides a trailing slash, and inverting that formatting elsewhere is what §6.16 already warns against. Baking the base instead would put two free-text fields on one `--columns` line, which cannot be parsed positionally; baking the derived flag keeps the predicate written once (FR-109), costs one fixed-width token, and lets `tv2txt` reach the panel's answer with no rule of its own |
| Magic UART: debug-sim "stdout" (FR-122c) | Reuse the message tray; a modal log window; **a docked Console panel** | **Docked, modeless Console panel (View ▸ Console)** | The browser has no OS stdout; a persistent scrollable monospace panel matches "console" semantics and reuses the docked-panel idiom (FR-115b), while staying modeless (no design lock) because it is output-only. Buffered append + rAF repaint delivers "asynchronous, heavily buffered, no overrun" without backpressure into the engine |
| Magic UART: fast-C output channel (FR-122d) | A separate file/fd; stderr; **real stdout, fully buffered** | **stdout (`setvbuf _IOFBF`), flushed on each UART newline** | The prompt specifies "standard output"; full stdio buffering is the "heavily buffered" requirement. The newline flush (added 2026-09-24) makes line-oriented output visible in an unbounded free run, at the cost of one write per line. Interleaving with the trailing free-run dump/vector transcript is acceptable (dump trails all UART output) and handled by the parity harness's ordering |
| DRC report surface (FR-124g) | A modal **dialog box** (as originally asked for); a floating non-modal window; the message tray | **A tab of the docked panel area (FR-123)** | The fix loop is read → fix → re-run, and a modal dialog forbids the middle step: every finding would cost a dismiss and every re-run would rebuild the report from nothing. The tab is modeless, so it can also be *clicked into* — FR-124f's select-and-reveal needs a visible canvas to reveal into, which a modal dialog by definition does not have. Cost was a `TABS` row, a host, and a flag; the strip, height, divider, MRU, and unread marking came free, which is precisely the claim FR-123 was written to make |
| Where DRC waivers live (FR-124e) | A `<base>.drc` **sidecar** on the `.tv` precedent; a project-level waiver file; nothing (no waiver mechanism) | **In the design file, additive-optional** | Waivers travel with the design through copy, rename, and Duplicate Project (FR-121f) with no association logic of the kind `.tv` needed (FR-115a/FR-115m). A sidecar means a second file every path must carry; a project-level file needs a design-name qualifier on every key, since `refdes` is unique only *within* a design. The feared cost — a format change — evaporated: additive-optional means no bump and no migration (§7.4). What it does buy is that waiving mutates the design, which forced the next two decisions |
| Waiving and the undo stack (FR-124e) | A real `WaiveFinding`/`UnwaiveFinding` Command through `dispatch`, consistent with "every design mutation is undoable" | **`applyLive`: dirties, does not enter undo** | A waiver is report bookkeeping, not circuit structure. Ctrl+Z immediately after waiving should undo the user's last *wire*; interleaving waivers into one history means undoing back past a waive replays waivers en route. `applyLive` already exists for exactly this shape (the FR-087a switch click) — a real change to the design that is emphatically not an editing action. Un-waive is the inverse control, and it is in the report where the user is looking |
| Dropping waivers that match nothing (FR-124e) | Dirty the design when any is dropped; keep them forever; surface a count with a manual purge control | **Drop silently, direct mutation, no dirty flag** | A pure read of the design must not mark it modified — the property FR-116/FR-119 assert for Generate C and Export — and running a check twice in a row must not leave the design showing unsaved changes. Every store mutator sets `dirty` (§6.10 has no non-dirtying path, by design), so this is the one documented exception, safe because an unmatched waiver names objects that no longer exist and is therefore unreachable by anything. The dead entries leave the file at the next save for any other reason |
| Must the design be **saved** before a check runs (FR-124) | Prompt to save, cancelling the check if declined (the original decision); a soft prompt that runs anyway when declined; silent auto-save | **No save requirement — check the live in-memory design** | Reversed during the interview. Export (FR-119) exports "the live in-memory design (unsaved edits included)" and Generate C (FR-116) is read-only with respect to it; save-first would have made the DRC the only artifact-producing item in the menu demanding a save. It also broke down under its own feature set: a modeless report means every fix dirties the design, so every re-run would prompt — and waivers dirty it too, so the checker would prompt because of itself. `designRev` (FR-124i) anchors the report to an exact revision, which is a stronger claim than "some file existed on disk", since that file can be overwritten a minute later |
| How the DRC classifies drivers (FR-124a) | Trust pin `direction` (FR-062a) directly, as the netlist consumers do | **Classify into weak/port/strong/load first, by `renderType` *and* direction** | Forced by a fact easy to miss: the pull-up and pull-down built-ins declare `direction: "out"` (`builtins.js`). A direction-only R1 reports an output fight on every pulled-up open-collector net — the most common idiom in the target circuits — and R5 could never fire at all. Making the categories an explicit pre-pass, consumed by every rule, means the trap is disarmed once rather than in each of ten rules. `bidir` sits in *two* categories deliberately, which is what makes `bidir + bidir` normal in R1 and keeps a bidirectional bus from being called load-less by R9 |
| Where R2 draws its decidability line (FR-124a) | Flag any two drivers sharing an enable *signal*; flag identical multi-literal enable terms too; full satisfiability over enable expressions | **Only single-literal enables, compared by resolved net + polarity** | Flagging a shared enable signal regardless of net would flag one-hot decoder enables — the normal way to build a bus — and a '245 pair sharing `/OE` on different nets is correct design. Past a single literal the problem grades smoothly into theorem-proving, and a checker that is *sometimes* right about contention is worse than one that is narrowly and always right. Identical multi-literal terms are conceded to be equally decidable and are still excluded: the line has to be somewhere defensible, and "one net, one polarity" is a line a user can hold in their head |

---

## 9. File and Directory Plan

```
srv/                        Go module (module path retains the historical name
                            github.com/gmofishsauce/retrosim/sim/srv)
  cmd/retrosim/main.go      entry point: flags, bind 127.0.0.1, wire deps (§6.1)
  cmd/dumplib/main.go       dump parsed library as JSON for offline tooling (refresh-types)
  server/api.go             /api/v1 router + handlers + static (§6.4)
  server/components.go      library load/hold/List (§6.2)
  server/yamlparse.go       ParseComponent: YAML → ComponentType (§6.3, §7.6)
  server/storage.go         ListDir/LoadDesign/SaveDesign (§6.5)
  server/project.go         manifest discovery/parse, project create/duplicate/import (§6.5a, FR-121)
  server/paths.go           DesignsDir per-OS documents folder (§6.5, FR-050)
  server/types.go           ComponentType/Pin/PinGroup/Design/Vertex/Wire/Bus/PathPoint Go structs (§7)
  components/*.yaml         the component library (74138.yaml, 74165.yaml, …; §7.6)
web/
  index.html                SPA shell + <canvas> + module entry
  css/style.css             layout for toolbar/palette/canvas/dialogs/vector+report panels
  js/app.js                 bootstrap + palette rendering (§6.11/§6.12; there is no palette.js)
  js/chrome/palettesort.js  pure palette ordering: partOrder, categoryOrder, paletteSections (FR-006/FR-006c)
  js/api.js                 REST client (§6.12)
  js/store.js               store + undo/redo + locks (§6.10)
  js/commands.js            Command constructors (§6.10)
  js/builtins.js            client-side built-in object registry (§6.11)
  js/connection.js          server heartbeat + reconnect (§6.12a)
  js/backup.js              localStorage snapshot + recovery (§6.12a)
  js/geometry.js            grid/viewport/rotation math (§6.7)
  js/quantity.js            property-value text ↔ number, decimals and fractions (§6.11, FR-020b)  [CREATE]
  js/model/design.js        design ops (§6.6)
  js/model/clipboard.js     copy/paste fragment extract + instantiate (§6.15)
  js/model/netlist.js       buildNets union-find (§6.6)
  js/model/persist.js       serialize/deserialize + formatVersion migration (§7.4)
  js/model/subdesign.js     interface resolution, synthetic type, flatten/cycle (§6.14)
  js/engine/canvas.js       renderer + render loop (§6.8)
  js/engine/symbols.js      schematic symbol geometry (§6.8a)
  js/engine/interaction.js  tool FSM + event handling (§6.9)
  js/engine/hittest.js      hit-testing (§6.9)
  js/engine/router.js       Manhattan route proposal (§6.9a)
  js/engine/galasm.js       GALasm behavior compiler/evaluator (§6.13)
  js/engine/galeq.js        GAL equation term-table model ↔ GALasm text (§6.11, FR-066g)  [CREATE]
  js/engine/galerrors.js    GAL definition errors — one check for dialog, canvas, Run/Generate C/test vectors (§6.14, FR-066j–m)  [CREATE]
  js/engine/sim.js          slow simulator engine + scheduler (§6.13)
  js/engine/memory.js       RAM/ROM behavior core (§6.13, FR-114d)
  js/engine/uart.js         magic-UART behavior core (§6.20, FR-122b)  [CREATE]
  js/engine/vectors.js      test-vector runner + .tv file model (§6.16)
  js/engine/cgen.js         fast-engine C code generator (§6.17)
  js/engine/ndl.js          NDL netlist exporter (§6.18)
  js/engine/drc.js          design rule check engine — rules R1–R10, pure (§6.21, FR-124)  [CREATE]
  js/chrome/toolbar.js      menu/tool bar (§6.11)
  js/chrome/dialogs.js      dialogs + test-vector panel (§6.11, §6.16)
  js/chrome/fileops.js      save/open/navigation flows (§6.11, §6.14, §6.19)
  js/chrome/project.js      project lifecycle ops + manifest helpers + block-import closure (§6.19, FR-121)
  js/chrome/properties.js   per-instance properties panel (§6.11)
  js/chrome/contextmenu.js  right-click menu (§6.11)
  js/chrome/statusbar.js    bottom status bar trays (§6.11)
  js/chrome/console.js      docked debug-sim Console panel (§6.20, FR-122c)  [CREATE]
  js/chrome/dock.js         docked panel area: tabs, height, divider (§6.16a, FR-123/FR-115n)
  js/chrome/drcpanel.js     design-rule report tab (§6.21, FR-124g)  [CREATE]
  cgen/runtime.h            fast-engine C runtime API, documented (§6.17)
  cgen/runtime.c            fast-engine C runtime implementation (§6.17)
  tools/tv2txt.js           .tv → generated-program stdin rows (§6.17 M2)
  tools/parity.js           fast-vs-slow FR-107 parity harness (§6.17 M2)
  tools/refresh-types.js    batch FR-088 refresh for saved designs (uses cmd/dumplib;
                            `{noDrop}` — declines and reports rather than unwiring, §6.6)
examples/                   parity corpus: design + .tv pairs (§6.17)
specs/                      requirements.md, design.md (this document), CHANGELOG.md
```

Unit tests sit beside their modules (`*.test.js` / `*_test.go`) and run via
`./runtests.sh` (repo root). (Updated 2026-07-08 to the actual tree; supersedes
the original greenfield plan, whose `sim/` root and never-created
`js/chrome/palette.js` no longer described the repository.)

**Modified for the design rule check (FR-124, §6.21; 2026-08-02):**
`js/chrome/dock.js` (one `TABS` row), `js/store.js` (`drcPanelOpen` +
`setDrcPanelOpen`; `isReadonly()` untouched), `js/engine/interaction.js`
(`revealRefs`, §6.9), `js/chrome/toolbar.js` (Simulate→**Tools** rename, FR-124h,
plus the Design Rule Check item), `js/app.js` (panel construction, the
`onDesignRuleCheck` callback, the `drc` entry in `createDock`'s panels map),
`js/model/persist.js` (`drcWaivers`, additive-optional, §7.4), `index.html`
(`#drc-panel` host inside `.dock-body`), `css/style.css` (`drc-*` classes reusing
the existing panel primitives). New tests: `js/engine/drc.test.js` and
`js/chrome/drcpanel.test.js`.

---

## 10. Requirement Traceability

| Requirement | Design Section | Files |
|---|---|---|
| FR-001 | §6.1, §6.4, §5 | `main.go`, `api.go` |
| FR-002 | §6.2 | `components.go`, `yamlparse.go` |
| FR-003 | §6.4, §6.11, §6.12 | `api.go`, `app.js` |
| FR-004 | §6.12 | `app.js`, `store.js` |
| FR-004a, FR-004b | §6.11 | `toolbar.js`, `interaction.js`, `index.html`, `style.css` |
| FR-005, FR-005a, FR-005b, FR-006 | §6.2, §6.11 | `components.go`, `app.js` |
| FR-006a | §6.11 | `app.js`, `style.css`, `builtins.js` |
| FR-006b | §6.11 | `app.js`, `contextmenu.js`, `interaction.js` |
| FR-006c, FR-006d, FR-006e | §6.11 | `app.js`, `chrome/palettesort.js`, `style.css` |
| FR-104a | §6.3, §6.11, §6.14, §7.1, §7.6 | `yamlparse.go`, `types.go`, `dialogs.js` (`galPartYaml`, `memDeviceYaml`), `srv/components/*.yaml`, `examples/*/components/*.yaml` |
| FR-007 | §6.2 | `components.go` |
| FR-008, FR-009, FR-010 | §6.9, §6.11 | `interaction.js`, `app.js`, `store.js` |
| FR-011 | §6.6 | `model/design.js` |
| FR-011a | §6.6 | `model/design.js` |
| FR-067–FR-071 | §6.6, §6.8, §6.11 | `builtins.js`, `model/design.js`, `canvas.js`, `app.js` |
| FR-012, FR-015, FR-020 | §6.7, §6.8 | `geometry.js`, `canvas.js` |
| FR-013, FR-014 | §6.8, §7.1 | `canvas.js`, `types.go` |
| FR-013a, FR-013b, FR-014a | §6.6, §6.8, §6.8a, §7.1 | `symbols.js`, `canvas.js`, `model/design.js` |
| FR-013c | §6.8, §6.8a, §6.10 | `canvas.js`, `symbols.js`, `store.js`, `interaction.js` |
| FR-016, FR-017 | §6.9 | `interaction.js`, `hittest.js` |
| FR-018 | §6.6, §6.9 | `model/design.js`, `interaction.js` |
| FR-018a | §6.6, §6.9, §6.10 | `model/design.js`, `store.js` |
| FR-018b | §6.6, §6.11 | `model/design.js`, `dialogs.js`, `contextmenu.js` |
| FR-019, FR-020 | §6.7, §6.9, §6.10 | `geometry.js`, `interaction.js`, `store.js` |
| FR-020a | §6.11, §7.2 | `properties.js`, `store.js` |
| FR-020b | §6.11, §7.1, §7.2 | `properties.js`, `quantity.js`, `builtins.js`, `model/design.js`, `commands.js` |
| FR-067a, FR-071a, FR-071b | §6.11, §6.13, §7.1 | `builtins.js`, `sim.js`, `canvas.js` |
| FR-071c, FR-087a | §6.8, §6.9, §6.11, §6.13, §7.2 | `builtins.js`, `canvas.js`, `interaction.js`, `sim.js`, `model/design.js` |
| FR-071d, FR-071e | §6.8, §6.11 | `builtins.js`, `canvas.js`, `model/design.js` |
| FR-071j | §6.8, §6.11, §6.16, §6.18 | `builtins.js`, `canvas.js`, `engine/vectors.js`, `engine/ndl.js`, `engine/cgen.js` |
| FR-020c | §6.12, §7.2 | `properties.js`, `model/design.js`, `commands.js` |
| FR-021 | §6.7, §6.8 | `geometry.js`, `canvas.js` |
| FR-022, FR-023 | §6.8, §6.11 | `canvas.js`, `toolbar.js` |
| FR-024 | §6.10 | `store.js` |
| FR-025, FR-026 | §6.9, §6.11 | `interaction.js`, `toolbar.js` |
| FR-027, FR-027a, FR-027b, FR-027c, FR-028 | §6.9, §6.9a, §6.10 | `interaction.js`, `router.js`, `store.js` |
| FR-029, FR-030 | §6.6 | `model/design.js` |
| FR-031, FR-032, FR-033, FR-033a | §6.9, §6.10, §6.11 | `interaction.js`, `store.js`, `contextmenu.js` |
| FR-034, FR-034a, FR-034b | §6.6, §6.9 | `model/netlist.js`, `interaction.js` |
| FR-035, FR-036, FR-037 | §6.8, §6.11 | `canvas.js`, `toolbar.js` |
| FR-037a | §6.6, §7.2, A7 | `model/netlist.js`, `types.go` |
| FR-037b | §6.9, §6.11, §7.2 | `interaction.js`, `contextmenu.js`, `model/design.js` |
| FR-038 | §6.9, §6.11 | `interaction.js`, `contextmenu.js` |
| FR-039, FR-040 | §6.9 | `interaction.js` |
| FR-039a | §6.9 | `interaction.js`, `hittest.js` |
| FR-041, FR-041a, FR-041b, FR-041c | §6.9, §6.11, A3 | `interaction.js`, `dialogs.js`, `model/design.js` |
| FR-035a | §6.9, §6.11 | `interaction.js`, `chrome/toolbar.js` |
| FR-042, FR-042a, FR-042b, FR-042c, FR-043 | §6.8, §6.9, §7.2 | `interaction.js`, `canvas.js`, `model/design.js` |
| FR-043a, FR-043b | §6.6, §6.9, §7.1a | `interaction.js`, `model/design.js`, `commands.js`, `model/netlist.js` |
| FR-044, FR-045 | §6.10, §6.12, §6.19 | `store.js`, `app.js`, `fileops.js`, `toolbar.js` |
| FR-046, FR-047, FR-047a, FR-048, FR-049 | §6.5, §6.10, §6.11, §6.19 | `storage.go`, `dialogs.js`, `fileops.js`, `store.js` |
| FR-049a | §6.10, §6.11 | `store.js`, `dialogs.js` |
| FR-050, FR-051 | §6.5, §6.11, §6.19 | `paths.go`, `storage.go`, `dialogs.js`, `chrome/project.js` |
| FR-052, FR-053, FR-054 | §6.4, §6.5, §6.11, §6.19 | `api.go`, `storage.go`, `project.go`, `dialogs.js`, `fileops.js` |
| FR-055, FR-056 | §7.2 | `types.go`, `model/design.js` |
| FR-057, FR-058 | §7.2 | `types.go`, `model/design.js`, `properties.js` |
| FR-059, FR-059a, FR-060 | §6.6, §7.2 | `model/netlist.js`, `types.go` |
| FR-060a | §6.6, §7.2, A7 | `model/netlist.js`, `types.go` |
| FR-061…FR-064 | §6.3, §7.1, §7.6 | `yamlparse.go`, `types.go` |
| FR-062b | §6.3, §7.1, §7.6 | `yamlparse.go`, `types.go` |
| FR-062c | §6.3, §6.8a, §7.1, §7.6 | `yamlparse.go`, `types.go`, `symbols.js` |
| FR-065 | §6.4 | `api.go` |
| FR-066 | §6.3, §7.1 | `yamlparse.go` |
| FR-114, FR-114a | §6.11 | `dialogs.js`, `app.js`, `interaction.js` |
| FR-114c | §6.11 | `builtins.js` (`memDeviceType`), `app.js` |
| FR-114d | §6.11, §6.13 | `engine/memory.js`, `sim.js` |
| FR-114e | §6.4, §6.13, §6.19 (path form) | `engine/memory.js`, `sim.js`, `api.js`, `storage.go`, `api.go`, `dialogs.js`, `model/persist.js` |
| FR-114f, FR-007a | §6.4, §6.11, §7.6 | `dialogs.js` (`memDeviceYaml`), `app.js`, `api.js`, `components.go`, `yamlparse.go`, `types.go` |
| FR-114g | §6.4, §6.11, §6.13, §6.17, §6.19 (path form) | `engine/memory.js` (`dumpBytes`), `sim.js` (load/stop-write), `dialogs.js`, `app.js`, `api.js`, `storage.go`, `api.go`, `engine/cgen.js` (bake), `web/cgen/runtime.c` (load/write, FR-117c), `model/persist.js` |
| FR-114h | §6.6, §6.15, §6.10, §6.9 | `model/design.js` (`derivedRamFile`/`ramFileOf`/`takenRamFiles`, `addInstance`, `refreshInstance`), `model/clipboard.js`, `commands.js`, `engine/interaction.js` |
| FR-114i | §6.11, §6.10 | `chrome/properties.js`, `commands.js` (`setMemFileCmd`), `chrome/dialogs.js` (`openFileDialog`), `css/style.css` |
| FR-115, FR-115a–m | §6.10, §6.13, §6.16, §7.7, §8 (FR-115h's rework) | `engine/vectors.js`, `engine/vectors.test.js`, `engine/sim.js`, `chrome/dialogs.js`, `chrome/toolbar.js`, `chrome/properties.js`, `store.js`, `store.test.js`, `app.js`, `index.html`, `style.css` |
| FR-106–FR-110, FR-116, FR-116a, FR-117, FR-117a, FR-117b, FR-117c, FR-117d, FR-118 | §6.17 | `engine/cgen.js`, `web/cgen/runtime.h`, `web/cgen/runtime.c`, `chrome/toolbar.js`, `app.js` |
| FR-072, FR-073, FR-074 | §6.11 | `statusbar.js`, `index.html`, `style.css` |
| FR-089, FR-090, FR-091 | §6.4, §6.11, §6.12a | `api.go`, `connection.js`, `statusbar.js`, `api.js` |
| FR-092, FR-093 | §6.12, §6.12a | `backup.js`, `app.js`, `model/persist.js` |
| FR-062d | §6.3, §6.13, §7.1, §7.6 | `yamlparse.go`, `types.go`, `sim.js` |
| FR-062e | §6.3, §7.1, §7.6 | `yamlparse.go`, `types.go`, `srv/components/*.yaml` |
| FR-119, FR-119a | §6.18 | `engine/ndl.js`, `chrome/dialogs.js`, `chrome/toolbar.js`, `app.js`, `docs/netlist-language.md` |
| FR-075, FR-078, FR-079, FR-080 | §6.13 | `sim.js`, `galasm.js` |
| FR-079e | §6.13, §6.17 | `galasm.js` (`snapshotFeedback`), `sim.js`, `cgen.js` |
| FR-079c | §6.3, §6.13, §6.17, §7.1, §7.6 | `types.go`, `yamlparse.go`, `galasm.js`, `sim.js`, `cgen.js`, `srv/components/74165.yaml`, `examples/74165-*` |
| FR-076, FR-087 | §6.9, §6.10, §6.11, §6.13 | `toolbar.js`, `store.js`, `interaction.js`, `sim.js`, `statusbar.js` |
| FR-077, FR-081, FR-082, FR-083 | §6.8, §6.13 | `sim.js`, `galasm.js`, `canvas.js` |
| FR-084, FR-085, FR-086 | §6.13 | `sim.js`, `builtins.js` |
| FR-071, FR-071a | §6.11, §6.13 | `builtins.js`, `properties.js`, `quantity.js`, `sim.js` |
| FR-076a, FR-076b | §6.6, §6.10, §6.11, §6.13, §7.2 | `toolbar.js`, `dialogs.js`, `statusbar.js`, `sim.js`, `model/design.js`, `store.js`, `model/design.js` |
| FR-071g, FR-071h, FR-083a | §6.11, §6.13, §6.17 (refusal), §6.18 (comment lines), §8 | `builtins.js`, `canvas.js`, `sim.js`, `cgen.js`, `ndl.js` |
| FR-071k, FR-020e | §6.8, §6.10, §6.11, §6.13, §6.17, §6.18, §7.2 | `builtins.js`, `canvas.js`, `commands.js`, `properties.js`, `model/design.js`, `sim.js`, `cgen.js`, `ndl.js`, `examples/decoder.*` |
| FR-087b | §6.9, §6.10, §6.11, §6.13 | `interaction.js`, `store.js`, `builtins.js`, `sim.js` |
| FR-087c | §6.8, §6.9, §6.10, §6.11, §6.13 | `interaction.js`, `properties.js`, `toolbar.js`, `canvas.js`, `sim.js`, `store.js`, `dialogs.js`, `style.css` |
| FR-087d | §6.8, §6.10, §6.11, §6.13 | `canvas.js`, `store.js`, `toolbar.js`, `sim.js`, `style.css` |
| FR-088 | §6.6, §6.10, §6.11, §6.14 | `model/design.js`, `commands.js`, `toolbar.js`, `dialogs.js` |
| FR-094, FR-094a, FR-095 | §6.14, §7.1a, §7.2 | `subdesign.js`, `builtins.js`, `model/design.js`, `model/netlist.js` |
| FR-096 | §6.14, §7.2 | `model/design.js`, `dialogs.js` |
| FR-097, FR-097a, FR-097b | §6.9, §6.11, §6.14, §6.19 (boundary) | `interaction.js`, `dialogs.js`, `subdesign.js`, `fileops.js` |
| FR-098, FR-098a, FR-099, FR-099a, FR-099b | §6.6, §6.8, §6.14, §7.2 | `subdesign.js`, `model/design.js`, `canvas.js` |
| FR-100, FR-100a | §6.9, §6.11, §6.12, §6.14 | `interaction.js`, `app.js`, `dialogs.js` |
| FR-101, FR-101a, FR-101b | §6.6, §6.9, §6.11, §6.14 | `subdesign.js`, `model/netlist.js`, `properties.js`, `interaction.js`, `fileops.js`, `contextmenu.js` |
| FR-102, FR-102a, FR-103 | §6.13, §6.14 | `sim.js`, `subdesign.js` |
| FR-060b | §6.14, §7.1a, §7.2 | `types.go`, `model/design.js` |
| FR-060c | §7.2, §7.4 | `model/persist.js`, `chrome/fileops.js` |
| FR-104 | §6.3, §7.1, §7.6 | `yamlparse.go`, `types.go`, `srv/components/*.yaml` |
| FR-105 | §6.11, §7.1 | `properties.js`, `style.css` |
| FR-111, FR-112, FR-112a, FR-113 | §6.15, §6.9, §6.10, §6.11 | `clipboard.js`, `interaction.js`, `commands.js`, `canvas.js`, `toolbar.js` |
| FR-004c | §6.9, §6.11 | `interaction.js` |
| FR-011b | §6.6, §6.10, §6.11, §7.2 | `model/design.js`, `commands.js`, `properties.js` |
| FR-012a | §6.8 | `canvas.js` |
| FR-013d | §6.8, §6.9 | `canvas.js`, `hittest.js`, `model/design.js` |
| FR-015a | §6.8 | `canvas.js` |
| FR-016a, FR-016b | §6.8, §6.9, §6.10 | `interaction.js`, `hittest.js`, `store.js`, `canvas.js` |
| FR-018c | §6.6, §6.9, §6.10 | `model/design.js`, `interaction.js`, `commands.js` |
| FR-020d | §6.11 | `properties.js` |
| FR-022a | §6.9, §6.11, §6.14 | `interaction.js`, `toolbar.js`, `fileops.js` |
| FR-023a, FR-023b | §6.9 | `interaction.js` |
| FR-027d, FR-027e | §6.9, §6.9a | `router.js`, `interaction.js` |
| FR-032a | §6.6, §6.9 | `model/design.js`, `interaction.js` |
| FR-033b, FR-033c, FR-033d | §6.6, §6.7, §6.9, §6.11, §6.23 | `contextmenu.js`, `geometry.js`, `interaction.js`, `model/design.js`, `chrome/notespanel.js` |
| FR-034c | §6.6, §6.9 | `model/design.js`, `interaction.js` |
| FR-049b, FR-052a | §6.11 | `dialogs.js` |
| FR-063a | §6.3, §6.14 | `yamlparse.go`, `dialogs.js` |
| FR-066a, FR-079a, FR-079b | §6.3, §6.13, §7.6 | `yamlparse.go`, `galasm.js`, `sim.js` |
| FR-066b, FR-066c, FR-066d | §6.4, §6.14 | `dialogs.js`, `app.js`, `api.go`, `yamlparse.go` |
| FR-066g | §6.11 | `engine/galeq.js`, `chrome/dialogs.js`, `css/style.css` |
| FR-066h | §6.4, §6.11 | `chrome/dialogs.js`, `chrome/dialogs.test.js`, `css/style.css` |
| FR-066i, FR-066j, FR-066k, FR-066l, FR-066m | §6.3, §6.4, §6.13, §6.14, §6.17, §7.1, §7.6, §8 | `yamlparse.go`, `types.go`, `api.go`, `engine/galerrors.js`, `engine/galeq.js`, `chrome/dialogs.js`, `engine/canvas.js`, `engine/interaction.js`, `engine/sim.js`, `engine/cgen.js`, `app.js`, `css/style.css` |
| FR-125 | §6.23, §6.16a, §6.10, §7.2, §7.4 | `chrome/notespanel.js`, `chrome/notespanel.test.js`, `chrome/dock.js`, `chrome/toolbar.js`, `store.js`, `store.test.js`, `model/persist.js`, `app.js`, `index.html`, `css/style.css` |
| FR-125a | §6.2, §6.4, §7.1, §7.6 | `yamlparse.go`, `types.go`, `chrome/dialogs.js` |
| FR-125b | §6.23, §6.11 | `chrome/notespanel.js`, `chrome/notespanel.test.js`, `engine/interaction.js`, `engine/interaction.test.js`, `app.js`, `index.html`, `css/style.css` |
| FR-066f | §6.2, §6.4, §6.6, §6.10, §6.11, §6.14, §7.1 | `dialogs.js`, `app.js`, `api.js`, `contextmenu.js`, `interaction.js`, `commands.js`, `api.go`, `components.go` |
| FR-066e | §6.2, §6.3, §7.1, §7.4 | `yamlparse.go`, `components.go`, `model/persist.js`, `builtins.js` |
| FR-071f | §6.8, §6.9, §6.11, §7.2 | `builtins.js`, `canvas.js`, `interaction.js`, `model/design.js` |
| FR-094b, FR-094c, FR-094d, FR-094e | §6.6, §6.11, §6.14 | `subdesign.js`, `model/netlist.js`, `canvas.js`, `properties.js` |
| FR-094f | §6.14, §6.16, §6.17, §7.2, §7.7 | `subdesign.js`, `properties.js`, `commands.js`, `engine/vectors.js`, `chrome/dialogs.js`, `engine/cgen.js`, `cgen/runtime.h`, `cgen/runtime.c` |
| FR-094g | §6.8, §6.9, §6.10, §6.11, §6.13, §6.14 | `subdesign.js`, `builtins.js`, `sim.js`, `store.js`, `interaction.js`, `canvas.js` |
| FR-099c | §6.9a, §6.14 | `subdesign.js`, `router.js`, `fileops.js`, `model/design.js` |
| FR-121, FR-121a, FR-121b, FR-121c, FR-121d, FR-121e, FR-121f, FR-121g, FR-121h | §6.19, §6.4, §6.5a, §6.10, §6.11, §6.12, §6.14, §7.8, §8, §3.1 A8–A11 | `project.go`, `api.go`, `storage.go`, `chrome/project.js`, `chrome/fileops.js`, `chrome/dialogs.js`, `chrome/toolbar.js`, `store.js`, `app.js`, `api.js`, `model/persist.js`, `index.html`, `style.css` |
| FR-121i | §6.19, §6.4, §6.5a, §6.2, §6.12 | `components.go`, `components_test.go`, `api.go`, `chrome/project.js`, `chrome/toolbar.js`, `api.js`, `app.js` |
| FR-121j | §6.19, §6.4, §6.5a, §6.2, §6.11, §8 | `project.go`, `project_test.go`, `components.go`, `api.go`, `api_project_test.go`, `chrome/project.js`, `chrome/project.test.js`, `chrome/toolbar.js`, `api.js`, `model/persist.js` |
| FR-115n | §6.16a, §6.16, §6.20, §8 | `chrome/dock.js`, `chrome/dock.test.js`, `app.js`, `css/style.css` |
| FR-123 | §6.16a, §6.16, §6.20, §6.23, §6.11, §8 | `chrome/dock.js`, `chrome/dock.test.js`, `chrome/dialogs.js`, `chrome/console.js`, `chrome/notespanel.js`, `chrome/toolbar.js`, `store.js`, `store.test.js`, `app.js`, `index.html`, `css/style.css` |
| FR-115o | §6.16, §8 | `chrome/dialogs.js`, `chrome/dialogs.test.js`, `css/style.css` |
| FR-115p | §6.16, §6.17 (M9), §8 | `engine/vectors.js`, `engine/vectors.test.js`, `engine/cgen.js`, `cgen/runtime.h`, `cgen/runtime.c`, `tools/tv2txt.js` |
| FR-122, FR-122a, FR-122b | §6.20 | `builtins.js`, `engine/uart.js`, `engine/sim.js`, `engine/canvas.js`, `engine/symbols.js` |
| FR-122c | §6.20 | `chrome/console.js`, `chrome/toolbar.js`, `store.js`, `app.js`, `index.html`, `style.css` |
| FR-122d | §6.20 | `engine/cgen.js`, `cgen/runtime.h`, `cgen/runtime.c`, `tools/parity.js` |
| FR-124 | §6.21, §4.1, §5.2, §6.6, §6.11, §8 | `engine/drc.js`, `engine/drc.test.js`, `chrome/drcpanel.js`, `chrome/toolbar.js`, `app.js` |
| FR-124a | §6.21, §6.6, §6.13, §8 | `engine/drc.js`, `engine/drc.test.js` |
| FR-124b | §6.21 | `engine/drc.js`, `engine/drc.test.js`, `chrome/drcpanel.js`, `css/style.css` |
| FR-124c | §6.21, §7.2 | `engine/drc.js`, `engine/drc.test.js` |
| FR-124d | §6.21 | `engine/drc.js`, `chrome/drcpanel.js`, `chrome/drcpanel.test.js`, `css/style.css` |
| FR-124e | §6.21, §6.10, §7.2, §7.4, §8 | `engine/drc.js`, `engine/drc.test.js`, `chrome/drcpanel.js`, `chrome/drcpanel.test.js`, `model/persist.js`, `model/persist.test.js`, `store.js` |
| FR-124f | §6.21, §6.9 | `engine/interaction.js`, `chrome/drcpanel.js`, `store.js` |
| FR-124g | §6.21, §6.16a, §6.10, §8 | `chrome/drcpanel.js`, `chrome/dock.js`, `chrome/dock.test.js`, `store.js`, `store.test.js`, `app.js`, `index.html`, `css/style.css` |
| FR-124h | §6.11, §6.16, §6.17 | `chrome/toolbar.js` |
| FR-124i | §6.21, §6.10 | `chrome/drcpanel.js`, `chrome/drcpanel.test.js`, `store.js` |
| FR-062f | §6.3, §6.22, §7.6 | `yamlparse.go`, `galasm.js`, `model/design.js` |
| FR-071i | §6.22, §6.8, §6.9, §6.10, §6.11, §7.2, §7.4 | `model/design.js`, `builtins.js`, `engine/interaction.js`, `engine/canvas.js`, `store.js`, `chrome/toolbar.js`, `model/persist.js` |
| FR-124j | §6.22, §6.21 | `engine/drc.js`, `engine/drc.test.js` |
| NFR-001 | §6.1 | `main.go` |
| NFR-002 | §6.12 | `api.js` |
| NFR-003 | all | server `*.go`, `web/js/*` |
| NFR-004 | §6.4, §7.4 | `api.go`, `types.go` |
| NFR-005 | §6.8, §6.9 | `canvas.js`, `interaction.js` |
| NFR-006 | §6.10 | `store.js` |
| IR-001 | §6.4, §6.12 | `api.go`, `api.js` |
| IR-002 | — | (none; no external integrations) |

All current requirements are covered (table backfilled 2026-07-08; superseded
FRs — e.g. FR-115g — carry no row, and the file column names modules, with unit
tests beside them per §9).

---

## 11. Testing Strategy

### 11.1 Unit tests
- **Go `yamlparse` (YAML, §7.6):** valid file → correct `ComponentType`; missing
  `type` / bad `side` / bad `dir` / non-integer `pos` / group
  referencing unknown pin → error with file (+YAML line); behavioral block
  captured verbatim into `Behavior`; unknown top-level keys ignored (FR-061–
  FR-066). YAML-specific: `type: "74138"` round-trips as the string `"74138"`; a
  pin or bit name `N`/`Y` stays a string (1.2 core schema), not a boolean; a `#`
  inside the `behavior:` block is preserved as literal text.
- **Go `yamlparse` outline (FR-062b):** explicit `outline: [6, 12]` → `width`/
  `height` = 6/12; omitted `outline` → outline derived from pin positions (> 0);
  optional `number:` is preserved but never affects geometry. (No package
  mechanism exists; there is nothing to resolve or disambiguate.)
- **Go `yamlparse` documentation (FR-104):** `description`, `datasheet`
  (vendor/title/rev/url), and `pins[].desc` round-trip onto the `ComponentType`;
  a file with none of them parses fine with the documentation fields left
  zero/nil.
- **Go `yamlparse` category (FR-104a):** `category: "Logic  Gates "` parses to
  `"logic gates"`; a missing key, `category:` (null), and `category: "  "` all
  parse to `"other"`; `category: 7400` parses to `"7400"`; `category: [a, b]`
  rejects a 74-series file and, on a GAL file, loads with a `loadErrors` entry
  and `"other"`; a GAL file's `category` does not appear in `extra`. A
  library-wide test asserts every file under `srv/components/` states `category`.
- **JS `palettesort` (FR-006/FR-006c):** `paletteSections` groups by category,
  orders sections alphabetically with `"other"` last even when another name sorts
  after it (e.g. `"shift registers"`), orders tiles within a section by
  `partOrder`, and produces no section for an absent category; a type lacking
  `category` falls into `"other"`.
- **JS authored-part YAML (FR-104a):** `memDeviceYaml` emits
  `category: "memories"`; `galPartYaml` emits the part's `category`, a new part
  defaulting to `"programmable logic"`.
- **Go `storage`:** atomic save does not corrupt an existing file when the write
  fails midway; `ListDir` returns dirs plus files filtered by the `exts`
  parameter (default `.json`; e.g. `bin,hex` for the ROM picker, FR-114e;
  `-` lists directories only, §6.5) with
  a correct `parent`;
  load of malformed JSON → 422 (FR-046–FR-053, FR-055).
- **Go `project` (§6.5a, FR-121a/FR-121b/FR-121f):** `IsManifestName` —
  suffix match, case-insensitive, any prefix, non-matches (`manifest.json`
  alone, `.json` designs); `FindManifest` — none/one/several (sorted-first
  recognized, rest as extras); `ProjectInfo` — manifest `name`/`mainDesign`
  extracted, folder-base fallback (no/unparseable manifest, with a warning),
  dangling `mainDesign` cleared with a warning; `CreateProject` — directory +
  `<base>-manifest.json` written, existing path → `ErrProjectExists` (409),
  missing parent → error; `DuplicateProject` — files (incl. subdirectories)
  copied byte-verbatim, recognized manifest renamed with `name` rewritten and
  unknown fields preserved, extra manifests copied verbatim, missing `src` →
  404, existing `dst` → 409, mid-copy failure leaves the partial destination.
  `handleFiles` (§6.4): `*-manifest.json` excluded from `.json` listings by
  default, included under `manifests=1`.
- **Go `ImportBlock` (§6.5a, FR-121j):** a plan of two designs, one data file,
  and one project-local type copies all four byte-verbatim (designs at the
  destination root, data at its `rel`, YAML under `components/`, created if
  absent) and reports them destination-relative; a type id satisfied by the
  **shared** library copies nothing and warns nothing, one in neither tier
  warns; **collisions refuse the whole plan with nothing written** — an
  existing destination design, an existing `components/` file, an id already in
  the destination project, an id in the shared library, and a plan naming one
  destination twice, each surfacing in a single `ErrImportCollision` (409)
  listing every hit; a design not directly inside `srcProject`, a `rel`
  escaping `dst` (`../x`), a missing source file, and `src == dst` are all
  rejected. `ProjectComponentFiles` (§6.2) maps id → file name and carries the
  same skip warnings as `ScanProjectComponents`.
- **Go `paths`:** `DesignsDir` returns the documents-folder path per `GOOS`
  (FR-050): darwin/linux `~/Documents/retrosim`, windows
  `%USERPROFILE%\Documents\retrosim`, unset `USERPROFILE` → error.
- **JS `geometry`:** rotation table maps integer offsets to integer offsets for
  all four angles; round-trip world↔screen; snap-to-grid (FR-021, FR-020).
- **JS `netlist.buildNets`:** see edge cases below (FR-034b/FR-059a/FR-037a). A
  width-8 bus snapped to an 8-pin group yields **8** nets, one per bit, with
  correct `provenance` (FR-037a/FR-060a); a breakout wire joins exactly its bit's
  net (FR-043a); two equal-width buses joined at a no-`bit` junction align lanes by
  index (FR-039a).
- **JS `store`:** every command's `apply`∘`revert` restores prior state; undo
  stack honors `UNDO_CAP ≥ 50` (NFR-006); redo cleared on new dispatch;
  `markSaved(path, name)` records the path, adopts the saved file's base name
  into `design.name`/`designName` (FR-047a), and clears `dirty`;
  `dispatch`/`undo`/`redo` refused with a report while `project` is `null`
  (the no-project lock, FR-121c) and permitted again after `setProject`.
- **JS `project` (§6.19):** `isManifestName` mirrors the Go rule (same case
  table); `resolveProjectPick` maps folder / manifest / design picks to
  `{dir, designPath}`; `absoluteDataPaths` finds absolute `mem.romFile`/
  `ramFile` values, ignores relative ones and non-mem components. Lifecycle
  ops with stubbed api/fileops (the `connection.js` injection pattern):
  `openProject` cancel → no state change (§3.1 A9); a manifest naming a main
  design loads it directly; a project with designs but no main design presents
  the rooted picker, while an **empty** project (no root-level design files)
  skips the picker and is entered with a fresh canvas named after it (§3.1 A9
  as amended), and a `listDir` failure there still presents the picker; `duplicateProject` posts one warning per shared
  absolute data path and reports a copy failure as partial-left.
- **JS `blockClosure`/`importBlock` (§6.19, FR-121j):** with a stubbed loader,
  the closure of a root that embeds two children (one embedding a
  grandchild) and reaches a peer sheet by off-sheet target collects all five
  designs once each, root first, through both reference kinds and across a
  diamond; a relative `romFile` becomes a `data` entry with its `rel`
  preserved while an absolute `ramFile` becomes a `sharedData` report;
  `typeIds` de-duplicates across designs and skips sub-design instances; a
  child that fails to load **warns** and the walk continues, a root that fails
  (or carries no `components` array) **errors**; a child outside the source
  project's directory — or in a subdirectory of it — errors naming its
  referrer; a port-less root warns. `importBlock` with stubbed api/dialog:
  cancel does nothing; a pick inside the current project is refused without a
  server call; a closure error aborts before the call; a 409 posts the
  server's collision list and reloads no library; success posts the summary
  plus every shared-data line and reloads the library for the current project.
- **JS `persist` data paths (FR-121g):** `relativizeDataPaths` — an in-project
  absolute `romFile`/`ramFile` becomes design-dir-relative, an outside-project
  path stays absolute, and the **live objects are untouched** (copy-on-write);
  `absolutizeDataPaths` — relative → absolute against the design dir;
  round-trip identity both ways; a legacy absolute in-project path comes back
  relative after one save cycle.
- **JS `resolveSubDesigns` stale attachments (FR-099b):** after a child's ports
  are renamed, a wire's `pin` vertex on the instance becomes a `free` one with
  a report, **and** a bus `groupConnections` entry whose `bitMap` names any
  vanished pin is dropped whole with a report — the bus, its endpoint vertex,
  and group connections to other instances all survive, and a group whose pins
  still exist is untouched (no report). The dropped case is the 2026-08-10
  regression: every surviving group connection must resolve through
  `busGroupBrace`, which the canvas calls per frame.
- **JS `refreshInstance`/`RefreshTypes` (FR-088):** refresh replaces `typeData`
  (new behavior/delays/properties reach the instance) while preserving refdes,
  position, rotation, and overrides; an override key absent from the new
  definition is dropped; renderType change skips with a reason; subunit siblings
  get per-unit filtered copies; undo restores every prior
  `{typeData, overrides}` exactly; unknown type names are left untouched. The
  2026-08-14 drop rework adds: a connected pin missing from the new definition
  (or moved to a different unit) **refreshes** the instance and demotes its
  vertex to `free` at the same point, with the wire still present and the drop
  reported; a bus group connection naming a vanished pin is removed whole, its
  bus and endpoint vertex surviving; a group whose pins all survive is untouched
  and unreported; and **undo restores both kinds of dropped connection**, not
  just the type data (the regression this rework could most easily introduce —
  the pre-rework command captured only `{typeData, overrides}` because nothing
  else could change). `{noDrop: true}` reproduces the pre-rework result exactly
  on those same fixtures — `{skip}` naming the vanished pin, instance and design
  untouched, no `dropped[]` — the assertion that protects the batch tool's
  guarantee (§6.6/§9) that it never rewrites connectivity in a file it edits
  unattended.
- **JS Edit GAL part (FR-066f):** `galPartFromType` round-trips a created part's
  own YAML-parsed type back into dialog fields (labels, OLMC directions, `NC`
  pins, groups by skeleton number, behavior verbatim) — the strongest test being
  create → parse → load back → re-serialize → **byte-identical YAML**; since FR-066j it
  **never refuses**: an off-skeleton pin set, an unmodelled key, an unparseable
  equation and a `clock:` with no registered output each load with a load note
  and survive Save in their kept form. The palette menu offers the
  item for a `projectLocal` GAL22V10 only (not shared, not memory, not 74-series, not
  while simulating). Save posts `mode:"update"`, and a filtered `RefreshTypes`
  touches only instances of the edited `id` — an instance of a *different* type
  whose pins would also have failed the check is provably untouched.
- **JS/Go GAL definition errors (FR-066i–FR-066m; `galerrors.test.js`,
  `dialogs.test.js`, `yamlparse_test.go`):** the reported bug is the first case — a
  part with ten `olmc: reg` outputs, `clock:` set and **no** `behavior` goes create →
  parse → load back → re-serialize **byte-identical**, reopens with every OLMC
  still "reg out" and the box checked, and has **no** definition errors. Each
  conflict yields exactly one error (`olmc: reg` without `.R`, `olmc: comb` with
  `.R`, `olmc: reg` or `.R` with no `clock:`, an equation on an input OLMC, the
  clock signal as a literal); a file with no `olmc` keys yields none of the
  mismatch errors; the shared-library `22V574.yaml` yields `[]`. In Go, each former
  GAL rejection (bad clock pin, unknown or `NC` group member, missing
  `partnumber`, bad `gal:`, bad `olmc`, physical incompleteness) now loads with one
  `loadErrors` entry, undecodable YAML still errors, and the same faults in a
  non-GAL file still reject. `designDefinitionErrors` names a top-level GAL by
  refdes and a sub-design instance by its own refdes when a GAL two levels down is
  bad. The FR-080 per-pin case — a GAL whose behavior writes some outputs and not
  others — drives U on the unwritten ones identically in `sim.js` and generated C
  (`sim.test.js`, `cgen.test.js`).
- **JS design-replacement guard (FR-115m/FR-115h, OQ-002; `fileops.test.js`,
  `project.test.js`):** the contract is an ordering, so the tests assert one: a
  log records `guard` before `replaceDesign` on the load path, and a guard that
  returns false leaves the log at `["guard"]` with both the design *and* its save
  path unchanged — the pair that keeps a panel bound to a design still on the
  canvas. `loadIntoStore` returns false on a refusal, which is what `open()` and
  `navigateTo()` already propagate; `newDesign()` is covered both ways; a
  `makeFileOps` built with no `beforeReplace` still replaces, so the guard is
  opt-in. On the project side a refused guard abandons **New Project** before
  `projectCreate` is called at all (nothing created, no project entered, canvas
  unmoved, nav stack untouched) and likewise **Open Project** — the assertion
  that the guard runs at the top of a navigation rather than beside the canvas
  swap at its end.
- **JS GAL equation term table (FR-066g, `galeq.test.js`):** the round trip is
  the spine — `behaviorToTable` → `tableToBehavior` reproduces each library and
  `examples/` GAL block that the table claims to represent, and the fixtures that
  it does **not** claim each come back as `kept` equations, emitted verbatim after
  the table's: `.E`/`AR`/`:+:`, an LHS
  negation disagreeing with its pin label, self-feedback, and a both-polarities
  term that is *not* the output's only term (the one that *is* loads as
  `const0`). Emission rules get their own cases: an all-X row is skipped rather
  than written `VCC`, an output whose rows are all empty emits nothing, `const0`
  /`const1` write `GND`/`VCC`, outputs come out in pin order 14→23, a `/ENF` pin
  heads `/ENF =` while its literals read `ENF`, `.R` follows the output's own `reg` flag rather than the OLMC's declared type,
  and a per-output note survives text → table → text. Keying is tested by
  relabeling a pin between parse and emit: every term that named it follows the
  new label, since the model holds DIP numbers.
- **Go create/update endpoint (FR-007a):** `mode:"update"` rewrites the existing
  project file in place (same filename, new content) and returns the reparsed
  type; an update naming no project-local file → 404; an update naming a
  **shared-library** id → 403 and the shared file is byte-unchanged on disk;
  a create over an existing id → 409 as before; an absent `mode` still creates.
- **JS `backup` (FR-092/FR-093):** with an injected fake storage — dirty
  dispatch → debounced snapshot written with design/savePath/name/time; save
  (dirty cleared) → key removed; `offerRecovery` round-trips
  serialize/deserialize (components, wires, vertices, overrides intact);
  decline discards the key; storage that throws disables the writer without
  breaking dispatch.
- **JS `connection` (FR-089–FR-091):** with a stubbed `ping` — flips
  disconnected after a failed beat and posts the do-not-reload instructions
  once; flips connected on recovery; invokes the injected `save` only when
  dirty; overlapping heartbeats are not issued.
- **JS `router.proposeRoute` (FR-027c):** open field → straight or single-L
  route with ≤ 1 corner; obstacle between endpoints → route detours around it,
  never crossing a component outline; output-to-input of the same component →
  route loops around the body; pin escape — first/last step follows the
  endpoint's `escape` direction for all four rotations; collinear interior
  points merged (returned interior points are corners only); boxed-in endpoint
  → `null` (fallback); turn penalty prefers a longer 2-corner route over a
  shorter many-corner one.
- **JS `galasm` (FR-079):** physical-level polarity — for YAML pin `/E1` the
  literal `/E1` is true when the pin reads LOW and `E1` when it reads HIGH;
  `/Y0 = term` drives Y0 LOW when the term is true (the 74138 equations
  reproduce the datasheet function table). Selective pessimism (FR-077):
  `U AND 0 = 0`, `U OR 1 = 1`, `U AND 1 = U`, `U OR 0 = U` — and a registered
  part with U feedback is rescued by a held clear/load (the 74163 clears to
  0000 with /CLR low even from all-U registers). `.T` with `.E` false → Z,
  `.E` of U → U. `.R` presents the register,
  not the sum; `lhsLow` flips the presented value. **FR-079e:** a registered bit
  whose hold term reads its own tri-stated output (`Q.R = LD*D + /LD*Q`,
  `Q.E = OE`) keeps its value across clock edges taken while a foreign driver
  holds its net at the opposite level, and reads back unchanged once the output
  is re-enabled — the feedback is the flip-flop, not the pin. `AR`/`SP` reset/set; `VCC`/
  `GND` constants. Validation errors: two output equations for one signal; `.E`
  before its output / multi-term / on a plain output; unknown signal; `.R`
  without `clock:` is a `sim.js` preflight error.
- **JS `sim` (FR-078, FR-081–FR-086):** net-resolution truth table — agreeing
  strong drivers, 0-vs-1 conflict → U + flagged conductor, any-U → U, all-Z →
  Z, weak pull-up/pull-down resolve Z and lose to strong, pull-up + pull-down
  alone → conflict. Unit-delay ripple: an N-inverter chain settles in exactly N
  steps (one level per step, FR-078). Registers latch only on 0→1 of the
  declared clock net and the output changes one unit later. Combinational
  design: settles then idles (no auto-terminate) and re-settles on an
  interactive input (`applyLive` → `wake()`, FR-085/FR-087b); a ring oscillator
  hits the 10,000-unit per-episode bound, reports once, and idles (FR-085). Clock waveform: low first half-period, rising
  edge at period/2 (FR-084). Power-on reset (FR-071b): R=1//R=0 for
  `cycles × clockPeriod` units then the inverse; `clockPeriod` = the single
  clock instance's effective period, else 100 (no clock, or several); the
  default 3 cycles spans the first three rising edges. Dispatch refused while
  `simulating` (FR-087);
  `state.sim` retained at stop, cleared on next dispatch (FR-085).
- **JS debug-input ports (FR-094g):** `debugPorts` eligibility — an unwired port and
  one whose net only feeds inputs qualify (`in`); a port on a net driven by an output
  pin does not (`out`); one on a net touching a bidir/tristate pin does (`bidir`),
  including when a `dirOverride` narrows it; a port carrying a `target` never does; a
  `portN` maps to its bit count. Drive semantics in `sim.js`: an undriven port
  contributes nothing and the net resolves exactly as it does today (the regression that
  guards "no click, no change"); driven to 1/0 it is a **strong** driver that beats a
  pull-up and conflicts with an opposing switch; a 1-wide port's contribution lands on
  its **label-joined** net (FR-094a/FR-094e), and each `portN` bit only on its own. The
  handler cycles undriven → 1 → 0 → undriven per bit and leaves its neighbors alone; a
  built simulation with no `liveInputs` accessor (the vector runner, the parity harness)
  sees every port undriven.
- **JS `sim` switch elements (FR-071g/FR-071h/FR-083a):** transmission gate —
  closed (EN=1): a strong driver on A is read at B (and vice versa; terminals
  symmetric); open (EN=0): the undriven side resolves Z, and releasing the
  driver on a previously-closed gate leaves **both** sides Z next step (no
  charge-storage latch — the regression the back-to-back-driver model fails).
  Chain of two closed gates joins three nets transitively; opening the middle
  one splits them. A weak pull-up seen through a closed contact still loses to
  a strong 0 on the far side and still decides the group when all strong
  drivers are Z (strength preserved across merge, FR-083). Strong 0 vs strong 1
  across a closed switch → conflict: group value U, **every** member conductor
  flagged red, two drivers named (FR-082). EN=U forces the terminal groups U
  (both sides, regardless of drivers); EN read is one unit delayed (a control
  change joins/splits on the *next* step, FR-078). Relay: COIL=0 joins COM–NC
  (NO isolated), COIL=1 joins COM–NO (NC isolated), COIL=U forces all three
  terminals' groups U; SPST usage (a throw unwired) works. A switch whose
  control depends on a net it merges (merge-feedback oscillator) hits the
  10,000-unit bound and reports once (FR-085). A design with no switch
  elements resolves per net exactly as before (identity union-find /
  skipped pass machinery). Vector run over a switch circuit passes/fails
  per FR-115c unchanged; `deriveColumns` yields no columns for switch
  elements (FR-115b).
- **JS `vectors` cell defaults (§6.16, FR-115p):** `isActiveLowName` truth table —
  `/R` true, `CS/` true, `/BOTH/` true, `A/B` false, `AB` false, `""` false, `"/"`
  true. `deriveColumns` stamps `activeLow` on a switch labeled `/RESET` and on
  **every bit** of a `portN` labeled `CS/` (the per-bit labels `CS/0…CS/7` would
  each test false, which is the point), and not on a plain column; it stamps
  input columns only. `emptyRow` gives `1` for an active-low column, `0` for a
  plain one, `C` for a clock column **even when the clock's label is active-low**,
  and `X` for outputs and io. `reconcileVectors` fills a design column the file
  omits with the same three answers cell-for-cell, and leaves every cell the file
  *does* record untouched (including a `0` authored into an active-low column).
  `serializeVectors` drops `activeLow` (as it drops `kind`/`base`/`bit`), so a
  round trip through the `.tv` shape is unchanged and no `formatVersion` moves.
- **JS `dock` (§6.16a, FR-115n/FR-123):** the pure geometry, DOM-free. `layout`
  with the default gives a third to the area and the rest to the canvas host; with
  a tab open it clamps to `[0.1, 0.9]` **for any** stored fraction, including a
  remembered 0.99, so both regions keep their tenth; with no tab open it is 0.
  `dragTo` pins at either floor rather than overshooting or inverting, and is the
  identity when no tab is open. Fractions are pixel-free, so the same inputs give
  the same outputs at any area height (the window-resize property). Selecting a
  tab is not an input to either function — nothing can tie a height to a tab.
- **JS store tab bookkeeping (§6.16a, FR-123):** `setTabOpen` and `setDockActive`
  as pure state transitions. Opening appends to `dockOrder` and makes the tab
  frontmost; opening a second tab leaves the first in the strip and takes the
  front; closing the frontmost selects the **most recently used** remaining tab
  (vec → console → vec, then close vec ⇒ console) and closing a background tab
  leaves the selection alone; closing the last tab leaves `dockActive === null`
  and an empty `dockOrder`. Reopening a closed tab puts it at the **right end** of
  `dockOrder`. `markDockUnread` sets the flag only for an open, non-frontmost tab
  and is a no-op for a frontmost or closed one; `setDockActive` clears it. Every
  setter is total: unknown keys, double opens, and closes of an already-closed tab
  leave the state untouched.
- **JS store `designRev` and the unlocked panel (§6.10, FR-115h):** `isReadonly()`
  reports `simulating` alone — an open test-vector panel does **not** make it true,
  and `dispatch`/`undo`/`redo` are **not** refused while `vectorPanelOpen` is set,
  which is the regression test for the removed lock. `designRev` increases on every
  `dispatch`, `undo`, `redo`, `applyLive`, and `replaceDesign`, and does **not**
  move for `setSelection`, `setTool`, `setDockActive`, `setTabOpen`, or `markSaved`
  — the property the panel's live refresh depends on. A refused dispatch (no
  project, FR-121c) does not bump it either, having changed nothing.
- **JS live column reconciliation (§6.16, FR-115h):** the reuse of the load path,
  tested through `serializeVectors` → `reconcileVectors` on the *live table* rather
  than a file. Round-tripping a table through an **unchanged** column set returns
  the identical rows (the no-op case that must not disturb a user's cells). Adding
  a design column appends cells at that column's position carrying its default (the
  FR-115p inactive level for an input, `X` for an output or io cell) and preserves
  every other cell; dropping a design column removes exactly its cells and leaves
  the rest aligned; renaming a column's **label** while its `(refdes,pin)` is
  unchanged preserves its cells (identity is the pair, not the label). Warnings name
  the columns added and dropped. The DOM rebuild and the modified flag it sets are
  §11.2 manual items.
- **JS `dialogs` cycle helper (§6.16, FR-115o):** `nextSymbol` advances and wraps
  for each alphabet (`0`→`1`→`0`, `0`→`1`→`C`→`0`, `H`→`L`→`X`→`H`) and maps an
  unrecognized symbol to the first option rather than throwing. The button
  rendering itself is covered by the §11.2 manual pass (no DOM in the unit sweep).
- **JS `cgen` (§6.17, FR-116a/FR-117):** `generateC` structure tests under
  `node:test` — emitted text contains the expected net table, column tables,
  labels, and lowered expressions for small designs; refusal cases (sub-design
  instance, off-sheet connector, behavior parse error, `.R` without `clock:`,
  and — FR-116/FR-083a — a design containing a transmission gate or relay,
  whose refusal message names the offending refdes and says "not supported by
  the fast simulator"). **FR-115p (M9):** each `gen_incols` entry carries
  `active_low` — 1 for a switch labeled `/RESET` and for every bit of a `CS/`
  `portN`, 0 for a plain column — and the flag is the last field, so a stale
  program fails to compile rather than mis-parsing. **FR-079e:** a tri-stated
  registered output emits a `regprev_<tag>[]` snapshot array, filled from
  `reg_<tag>[]` at the top of `gen_latch` ahead of the edge test, and the D
  equation's own-signal literal lowers to that snapshot rather than to a
  `curr[]` net read.
  The C **runtime** is natively testable standalone (ops/resolver truth tables
  mirroring the JS `sim` cases above). The **parity harness** (M2) generates,
  compiles (`cc`), and runs corpus design+`.tv` pairs, diffing the stdout
  transcript against `runVectors` (§6.16) — the FR-107 check; it is run
  explicitly, not as part of the compiler-free unit-test sweep (location TBD,
  §12).
- **JS `uart` core (§6.20, FR-122b):** `uart.test.js` under `node:test` —
  rising-edge latch with CS/=0/CE/=0 emits the byte once; **no** emit on held
  clock, falling edge, CS/=1, CE/=1, or CS//CE/=U/Z; bit order D0=LSB…D7=MSB on a
  mixed pattern; data-bit U/Z→0 masking; power-up `prevClk=U` so a first step
  reading CLK=1 is not an edge; one emit per qualified edge. **`console.js`
  (FR-122c):** `renderByte` truth cases (printable verbatim, LF/TAB, CR ignored,
  control/high bytes → `\xNN`); buffered writes coalesce into one repaint; history
  cap head-trims with the truncation marker; sticky-tail (at-bottom scrolls,
  scrolled-up does not); `clear` empties. **`sim.js` integration:** a design with
  a UART fed by switches/registers under a clock delivers the expected byte
  sequence to the `onConsole` sink in order (incl. CS//CE/ gating and a
  deterministic two-UART interleave by entity order).
- **UART parity leg (§6.20, FR-122d/FR-107):** modeled on the RAM-persist leg —
  for `examples/uart-demo.json` run both engines free for the shared cycle count
  and compare emitted output. The slow side captures bytes via an `onConsole`
  collector; the fast side runs `--cycles N` and reads stdout. Because the
  free-run observable dump trails all UART bytes on the fast side, the harness
  compares against a slow-side expected stdout built as the UART byte stream
  followed by the same `LABEL=v` dump the generic free-run leg synthesizes. UART
  designs route to this leg and are excluded from the generic free-run leg (as
  ram-persist designs are), so the two never double-count.
- **DRC engine (`engine/drc.test.js`, §6.21, FR-124a):** the whole catalog, against
  designs built in memory — no DOM, no store, no server. The engine is pure, so
  every rule is directly testable, and the **negative** cases matter more than the
  positive ones: for a checker, a false positive is the failure that makes the
  feature worthless. Per rule:
  - **R1** — each row of the combination table, including `bidir + bidir`
    producing **no** finding; three plain outputs on one net produce **one**
    finding naming all three, not three findings.
  - **R1 vs pulls (the trap, §6.21)** — one `out` driver plus a pull-up on a net
    yields **nothing**. This test exists to fail loudly if a future change makes a
    rule trust pin `direction` again, since the pull built-ins declare
    `direction: "out"`.
  - **R2** — fires for two `.T` outputs on one net with the same enable net and
    polarity; does **not** fire when the enable *signal names* match but resolve to
    different nets (two instances of one part), when polarity differs, when either
    enable is multi-literal, or when a driver has no compiled behavior — and a
    behavior-less driver silences nothing for the others.
  - **R3** — both sources in one class: a pin on an undrivable net, and a pin on no
    conductor at all (which cannot come from `buildNets`, §6.6). A net driven only
    by a pull-up is **driven**; a net reaching a port is **driven**.
  - **R4** — a 1-bit tri-state-only net with no pull fires; with a pull-up does
    not; a multi-bit bus net does not; **a single lane broken out of a bus (FR-043a)
    does** — it is a 1-bit net, which is the distinction between net width and
    conductor width.
  - **R5** — pull-up and pull-down on one net.
  - **R6** — a 7400 with one gate wired is silent for the three spares; with no
    gate wired it fires **once for the package**; a partially used counter is
    silent; **a magic UART (all inputs, no outputs) is silent** — the vacuous-fire
    guard, without which every UART and indicator is reported.
  - **R7** — a `kind === "free"` vertex referenced by a wire.
  - **R8** — an unconnected instance fires; an unconnected spare unit in a *used*
    package does not (R3 covers it); a text note (no pins) does not.
  - **R9** — a driven net with no input pins fires; the same net also reaching a
    port does not; a `bidir`-only net does not.
  - **R10** — `fileExists` false fires; `fileExists === null` reports **nothing**;
    `fileExists` throwing reports nothing, adds one warning, and leaves the other
    nine rules unaffected.
  - **Ordering (FR-124d)** — two runs over one design produce byte-identical
    output; the sort is severity, then rule, then refs.
  - **Waivers (FR-124e)** — `applyWaivers` matches by rule + ref set regardless of
    the order refs were constructed in; unmatched waivers land in `unmatched`; a
    malformed waiver (missing `rule`, non-array `refs`) matches nothing and does
    not throw.
  - **Robustness** — a rule that throws costs only its own findings and adds a
    warning naming it; an empty design yields zero findings rather than an error.
  - **No-connect marks (FR-124j, §6.22)** — a marked input pin produces no R3 from
    either source; a package whose every output pin is marked is silent for R6
    (the same vacuous-fire guard as the UART); a component whose every pin is
    marked is silent for R8 (the same no-pins guard as the text note); a net's
    marked pin counts as neither load nor driver for R4/R9. The marks are set
    directly on the in-memory instances, so these run with no store and no tool.
- **View mode (`sim.test.js`, `store.test.js`, §6.13, FR-087d):** the claim worth
  testing is the *timing* of the snapshot, so the spine is a DFF clocked at
  period 10 with a pulled-up D. After the first `advanceOneCycle` the sampled
  values are the state at the end of t = 4 — clock 0, D 1, **Q still U**, because
  t = 5 is the edge that latches it — while `valueOfLane` already reads Q = 1:
  the snapshot demonstrably does not move between edges, which is the whole
  reason the mode is readable. The next cycle's sample has Q = 1 and the clock
  low again. Before any sample every lane reads Z (drawn gray), `sampleViewNow`
  fills it immediately (the on-entry snapshot), and `setViewSampling(null)`
  empties it. The cap is `min(speed, cap)` and pacing-only: 100 ns × 10 Hz
  paces at 1000 and caps to 100 with `clockInfo`'s period unchanged, a 0.1 Hz
  clock is left alone, and with two clocks the cap applies to both while
  `clockInfo` still reports the *declared* speeds — which is what lets the
  toolbar name only the clocks it actually slowed. In the store, `viewMode`
  notifies, survives a selection change (unlike the probe, which the selection
  hands the panel back from), coexists with a probe target — the assertion that
  it is a display mode and not a tool — and is cleared by both `setSim(null)`
  (Stop) and `clearSimView` (an edit under a held view).
- **No-connect marks (`model/design.test.js`, `store.test.js`, `engine/interaction.test.js`, §6.22, FR-071i):**
  `pinAcceptsConnection` is false for a marked pin and for a pin named `NC`, true
  otherwise; `setPinMark` refuses a pin carrying a `pin` vertex or a bus
  `groupConnection` and succeeds on a bare one; `seedNcMarks` stamps an `NC`-pinned
  type's marks at placement while `refreshInstance` (FR-088) adds none; `ncPins`
  survives a serialize/deserialize round trip and is filtered on load to pins the
  `typeData` still declares; `setPinMarkCmd` undoes and redoes; the wire tool
  declines a marked pin as a target and a group snap containing one is refused
  **whole** rather than partially connected.
- **GALasm `NC` (`engine/galasm.test.js`, FR-062f):** a part declaring one or more
  `NC` pins compiles (it no longer trips the reserved-word rejection), the `NC`
  pins are absent from the signal table, and an equation mentioning `NC` — as a
  literal, an LHS, or an `internal:` node — is rejected with the reserved-name
  message.
- **YAML parser `NC` (`srv/server/yamlparse_test.go`, FR-062f):** repeated `NC`
  pins parse; a repeated non-`NC` name is still rejected; an `NC` pin in a
  `groups[]` member list and `clock: NC` are both rejected; `physical.nc` is
  unaffected.
- **DRC panel (`chrome/drcpanel.test.js`, §6.21):** the DOM-free parts — the
  staleness predicate against a moving `designRev` (FR-124i), the active/waived
  partition and its re-render trigger, and that waiving calls `applyLive` while the
  unmatched-waiver drop does **not** (assert `dirty` is untouched by a check that
  drops one — the property FR-124e turns on).
- **Persistence (`model/persist.test.js`, FR-124e/§7.4):** a design with waivers
  round-trips; a design with **no** waivers serializes **without** the key at all;
  a pre-2026-08-02 file loads with `drcWaivers` defaulting to `[]` and
  `FORMAT_VERSION` unchanged at 3.
- **Dock (`chrome/dock.test.js`, FR-124g):** the third tab participates in the
  order-opened strip, the MRU close rule, and the single height fraction with no
  new geometry — i.e. the existing tests extended to three tabs, not new ones.

### 11.2 Integration / end-to-end (Chrome + Firefox, manual or Playwright)
- Startup blocks canvas until palette loads (FR-003); empty design named
  `unnamed schematic <datetime>` in select mode (FR-004).
- Hover a palette tile for a documented part (74138): tooltip reads
  `"74138: 3-to-8 line decoder/demultiplexer, inverting"` (FR-005a); a part with
  no description falls back to the plain full-name tooltip (FR-005).
- Palette categories (FR-006c–FR-006e): at startup the upper region shows only
  category bars, alphabetical with "other" last, every triangle ▸; NEW GAL / NEW
  MEM follow the last bar. Clicking a triangle opens that section (▾), its tiles
  appear below the bar and later bars move down; clicking again closes it (▸).
  Clicking the category name, and the empty right end of a bar, toggles it
  the same way. Open
  two sections, switch project or Refresh Types: the same two are open after the
  rebuild. Arm a tile, close its section, click the canvas: the part is placed.
  Create a New MEM device: the "memories" section opens showing the new tile.
  Edit a project-local GAL that declares a custom category and Save: it stays in
  that section. Toggling works while a simulation runs and adds no undo entry.
- Place via drag and via click-then-click; both return to select (FR-008–FR-010);
  refdes increments past gaps after deletions (FR-011).
- Rotate; verify all labels stay upright and pins stay on grid (FR-012/020).
- Draw wire, add/drag/delete bend, branch in wire mode (FR-027–FR-034).
- Move a component; connected segments stretch (FR-018).
- Bus: thick blue, `/n` annotation, right-click width, snap to a matching pin
  group, leave unconnected when no group matches (FR-035–FR-043).
- Bus disambiguation: snap a 16-bit bus to an ALU with three 16-bit groups (A/B/Y)
  → dialog lists all three by name; pick `B` → connects to B; cancel → unconnected
  (FR-041b). Snap a 4-bit bus to the same ALU → flags group auto-connects, no
  dialog (FR-041a), and the bus adopts names C/V/N/Z (FR-037b).
- Breakout: rip one bit off a bus into a single wire to a pin; verify only that
  bit's net includes the pin (FR-043a). Attempt to join a 16-bit bus to a 4-bit
  bus → rejected at drop with a toast (FR-039a).
- Save (first-time prompt, prefilled name) → overwrite silently → Save As → Open
  via navigation; round-trip equality of the model, including `bitNames`,
  breakout taps, and `nets` provenance (FR-044–FR-060a).
- Project-first startup (FR-121c): before any project the canvas is inert
  (place/wire/undo refused with a tray message), Save/New/Run and the Tools
  items disabled, only New Project / Open Project / Open live; New Project
  creates the folder + `<name>-manifest.json` and enables editing; the top bar
  shows the project's display name (FR-121b), falling back to the folder name
  for a manifest-less folder (FR-121a).
- Open Project by folder, by manifest file, and by design file all land in the
  same project (FR-121b); a manifest carrying `mainDesign` opens that design
  immediately (with the FR-022a auto-fit); cancelling the no-main-design picker
  changes nothing (§3.1 A9); plain File ▸ Open switches the current project to
  the opened design's folder. Round-trip an **empty** project: New Project,
  quit without saving, relaunch, Open Project on the same folder (by folder and
  by manifest) → it becomes current with an editable fresh canvas named after
  it and no picker appears (FR-121b, §3.1 A9 as amended).
- Save confinement (FR-121a/FR-121e): Save As navigated outside the project is
  rejected with the dialog open; a design named `x-manifest.json` is refused;
  the first save into a manifest-carrying project records `mainDesign`, and a
  second save does not overwrite it.
- Embed boundary (FR-121d): the ADD dialog refuses a child outside the project;
  a legacy design with an outside-project child still loads, renders, and
  simulates, with one tray report.
- Duplicate Project (FR-121f/FR-121g): full copy with the manifest renamed and
  its `name` rewritten; the duplicate becomes current; an outside-project RAM
  save file is warned as shared with the original; an in-project ROM content
  path saves project-relative, and the duplicate's copy loads its **own** ROM
  file at Run (self-containment).
- Import Block (FR-121j): in project B, File ▸ Import Block… on a block in
  project A that embeds a child, references a project-local GAL part, and reads
  an in-project ROM → the block, its child, the `components/*.yaml`, and the
  `.bin` all appear in B; the imported part is on the palette immediately (no
  Refresh Types); opening the block in B and Running it works with **B's** copy
  of the ROM. Repeat the same import → refused, listing the collisions, with B
  unchanged. Import a block whose part id already exists in B under a different
  file name → refused. Picking a design already in B is refused; picking one
  whose child sits outside A's folder is refused, naming the child. Edit the
  original in A afterwards → B's copy is unaffected (a copy is a fork).
- Select a documented part (74138): properties panel shows the description, a
  datasheet link that opens the PDF in a new tab, and a "Pin roles" disclosure
  listing each pin's role; select a built-in with no docs → no documentation
  block appears (FR-104, FR-105). Docs survive save/open and a "Refresh Types"
  (FR-057, FR-088).
- **Panel-area divider (FR-115n).** Open Test Vectors: the area is the bottom
  third and its top edge (above the tab strip) shows a `row-resize` cursor. Drag
  it up and down — the schematic re-extends without rescaling (note a component's
  on-screen size and the pan position before and after; zoom and Fit are
  unaffected), and both the schematic and the area stop at a tenth of the canvas
  area rather than collapsing. Close and reopen the tab: the area returns at the
  height it was dragged to, not the default third; reload the page: back to the
  third. Open the Console too and switch between the tabs: the height does not
  change, and neither does the schematic. Resize the browser window (and toggle
  the properties panel): the proportions are preserved. Divider drags and tab
  switches keep working while a run is **held** (FR-115l) and while a simulation runs
  (FR-076) — and none of them dirties the document, releases the hold, or clears
  results (the `*` marker, the held values on the schematic, and the pass/fail
  painting all survive a drag and a round trip through the Console tab).
- **The unlocked test-vector panel (FR-115h).** Open Test Vectors and edit the design
  underneath: place and delete components, draw a wire, drag, rotate, undo, redo, edit
  a property, open Design Properties…, Export…, Generate C… — all work, and no
  read-only notice appears. Then exercise the column tracking: with rows authored,
  **add an input switch** — a column appears at its sorted position carrying the
  inactive-level default (FR-115p), every other cell is untouched, the notice line
  names it, and the header `*` appears (the reconciliation dirties the `.tv`).
  **Delete an indicator** — its column and only its column disappears. **Relabel** a
  switch (FR-011b) — the heading changes and the cells stay, identity being
  `(refdes,pin)`. **Undo** the deletion — the column comes back, empty (its authored
  values were discarded with it, which is expected). Confirm a **cosmetic** edit
  (moving a component) changes no column and reconciles nothing. Confirm any design
  edit **clears pass/fail painting** and **releases a held run** (the state tray
  leaves "held" and the schematic values disappear). Confirm the toolbar **Run** is
  live with the tab open, disabled only while a run is held — where it reads Stop and
  releases — and that the panel's Run/Run to Row/Capture are disabled while a live
  simulation runs. Finally, do all of this with the **Console tab in front**: the
  columns still track, and nothing about the design's editability changes.
- **Tabbed panel area (FR-123).** With nothing open the schematic fills the canvas
  area and there is no strip. Tools ▸ Test Vectors: the area appears with a
  single "Test Vectors" tab, frontmost. View ▸ Console: a second tab appears at
  the right and takes the front; the test-vector table is hidden but the design is
  **still read-only** (try to drag a component — the read-only notice appears) and
  a held run's values are still on the schematic. Invoke Tools ▸ Test Vectors
  once: the tab comes forward with its rows, results, row selection, and scroll
  position exactly as left. Invoke it again: it closes (with the Save/Discard/
  Cancel prompt if the `.tv` file is modified — Cancel leaves the tab open and
  frontmost), the Console takes the front, and editing is enabled again. Close the
  Console: the area disappears entirely. Run a design with a magic UART while the
  Test Vectors tab is in front: a dot appears on the Console tab, focus does not
  move, and selecting the Console shows the whole output and clears the dot; open
  the Console for the first time *after* a run and the accumulated output is there.
  Close the tabs in various orders and confirm the front tab is always the one
  used most recently, and that reopening a tab puts it at the right end.
- **Cycling cell buttons (FR-115o).** Each input, clock, and output cell is a
  button showing its symbol; clicking advances `0`→`1`→`0`, `0`→`1`→`C`→`0`,
  `H`→`L`→`X`→`H`. Tab to a cell and press Space and Enter — both advance it —
  and fill a whole row from the keyboard, including immediately after a Run
  (the first edit clears the results and rebuilds the table; focus stays on the
  cell just edited). io cells and the hex role selector are still drop-downs; a
  hex group cell is still a text field, and expanding it to bits gives cycling
  buttons. Pass/fail tints and io role tints look exactly as before.
- **Inactive-level defaults (FR-115p).** On a design with a switch labeled `/RESET`
  and a plain one: + Row gives `1` under `/RESET` and `0` under the plain column;
  the panel's first blank row does the same; a clock column still defaults to `C`;
  output and io cells still default to `X`; +Dup still copies the row above
  verbatim. An 8-bit input port labeled `CS/` shown in hex reads `FF` on a new
  row. Load a `.tv` that predates a newly added `/RESET` switch: the manufactured
  column comes in at `1`, and every column the file does record is unchanged.
  Nothing marks an active-low column in the header. Then run
  `node web/tools/tv2txt.js ./prog design.tv` for the same design and confirm the
  emitted rows carry the same defaults the panel shows.
- **Design rule check (§6.21, FR-124).** On a real design: Tools ▸ Design Rule
  Check opens the **Design Rules** tab beside any tab already open, at the area's
  existing height, and lists findings errors-first. Click a finding: the named
  objects become the selection and the view pans **and zooms** to frame them, from
  anywhere in the schematic. Edit the design with the report open — the design is
  **editable** (no lock) and the **stale banner** appears while every finding stays
  listed and clickable; re-run and the banner clears. Waive a finding: it moves to
  **Waived (N)**, the note is shown, the design is marked modified, and **Ctrl+Z
  undoes the previous wire edit, not the waiver**. Save, reload the page, re-open
  and re-run: the waiver is still in effect. Delete a waived object, re-run, and
  confirm the waiver is gone **and the design is not marked modified by the check
  itself**. Start a simulation and confirm the menu item is disabled. Check a clean
  design and confirm the tab opens with "No findings". Close the tab with its ✕ and
  confirm no save prompt (unlike the vector tab) and no lost waivers.

### 11.3 Edge / boundary cases
- Delete a component → connected wires keep one dangling end (FR-029); wires with
  both ends now free are removed (FR-030); junctions on a deleted wire become free
  (G2).
- Fan-out: one pin with three wires forms one net (FR-034a/b).
- Junction chain A→B→C: all three wires + their pins are one net, computed from
  ids only — moving any vertex does not change the net (FR-059a).
- Bus accepted by a pin group holding a free contiguous block ≥ the bus width,
  claimed pack-low (FR-041/FR-041c); ≥2 accepting groups → disambiguation
  dialog, not a silent pick (FR-041b).
- Bus-to-bus chain bit alignment: bit 3 at one end equals bit 3 at the other; a
  breakout off bit 3 anywhere along the chain lands in that same net (FR-037a/043a).
- Undo across a delete-that-pruned-wires restores every pruned wire and junction.
- Zoom at min/max bounds (0.25×/4.0×); pan far from origin keeps grid crisp.

### 11.4 Verifying NFR-005 (U1)
Generate a stress design (e.g., 200 components, 600 wire segments) and confirm
interactive frames render in **≤16 ms** during drag/pan/zoom on the reference
machine. (Confirm the target numbers in §12 if different.)

---

## 12. Open Questions

Every item below is **resolved** except **OQ-014**, which does not
gate the work already done; the rest are retained as decision records. (Intro
re-scoped 2026-07-08; it formerly gated implementation slices that have long since
shipped. OQ-014 added 2026-08-02 with FR-124; OQ-002 resolved 2026-09-01.)

- **OQ-014 — Should a clean DRC report disclose that findings were waived? —
  OPEN (raised 2026-08-02).** FR-124d specifies that a run with no *active*
  findings shows "No findings", and the stakeholder explicitly declined the variant
  that would also render the collapsed `Waived (N)` section on a clean run. Taken
  literally — which is how §6.21 implements it — a report can read "No findings"
  while waived findings exist, with nothing on screen saying so. That is a mild
  trap of exactly the kind waivers are supposed to avoid creating: the user who
  waived ten findings a month ago sees a clean bill of health today. The
  alternatives are to render the waived section unconditionally whenever N > 0, or
  to append a count to the clean message ("No findings (3 waived)"), which is the
  same disclosure at a fraction of the visual weight and was not among the options
  put to the stakeholder. Deciding this needs them, since the current behavior is
  what they chose and the objection only became visible once it was written down.

- **OQ-002 — What should an open test-vector panel do when the whole DESIGN is
  replaced? — RESOLVED (2026-09-01).** Settled with the stakeholder: a design
  replacement **closes the tab**, through the ordinary guarded close, with Cancel
  abandoning the replacement itself (FR-115m/FR-115h, §6.16). The prediction in
  this entry — "a footgun one Save wide" — was realized before the decision was
  taken: with the panel open on an ALU design, opening a second design reconciled
  the ALU's 66 rows onto the new design's columns (every output cell defaulting to
  `X`, the columns binding refdes the ALU does not contain), left the association
  pointing at the ALU's `.tv`, and marked the document modified; one Save then
  wrote the second design's bench over the ALU's vector suite. The "safe rather
  than silent" reasoning held in the letter — it did take a deliberate Save — but
  the header naming the old file is not a signal a user reads while the table in
  front of them describes the design on screen. Of the three alternatives, closing
  was chosen over re-adopting because a panel is an editor of one document opened
  on one design: re-adopting silently swaps both the document and the table under
  a tab the user last touched for a different purpose, whereas a close is a visible
  event that asks about unsaved work and leaves the reopening to the user.

- **OQ-001 / G1 — YAML file syntax — RESOLVED.** Settled with the stakeholder: the
  YAML file is **YAML** (§7.6, binding; §6.3 parser). The package mechanism is
  **removed entirely** — no `package`/`pincount`, no package-name grammar, no
  parametric generator (`packages.go` deleted). Outlines come from an explicit
  `outline: [w, h]` or a pin-derived default; physical pin `number`s are
  author-stated optional metadata. `yamlparse.go` may now be implemented against
  §7.6. (FR-062e later added an exporter-only `physical:` block that carries
  `package`/`pincount` as uninterpreted metadata — it does not revive the
  removed mechanism; nothing geometric or behavioral reads it.)
- **A3 — Pin-group "width" semantics & tie-break — RESOLVED.** Group width =
  number of member pins (each pin is one bit); on a tie the user is **prompted**
  (no silent pick). This was
  confirmed with the stakeholder and **promoted to requirements** (FR-041/041a/
  041b); it is no longer an open question. (Extended 2026-06-20 by FR-041c:
  "accepts" replaced the equal-width "matches" — pack-low free-block claiming.)
  Bus snap, breakout, and bus bit-names (FR-037b/043a) are all implemented (A7)
  and the save format accommodates them (FR-060a).
- **OQ-007 / A1 — Junction representation.** Resolved to a **graph of first-class
  `Vertex` objects shared by id** (§7.1a), chosen with the stakeholder in light of
  the planned off-sheet **connector tool** (and possible edge-connector
  components), which are future `Vertex` kinds the model absorbs uniformly. A
  branched wire keeps one record (`path[]` with an interior junction node).
  Confirm this satisfies the downstream-tool netlist needs before a later phase
  consumes it. *(Note: the connector tool implies a future multi-**sheet**
  container, which this single-canvas phase does not provide; that is orthogonal
  to the topology model and tracked as future scope.)*
- **OQ-004 / A5 — Grid spacing & default zoom — RESOLVED (2026-07-08,
  confirmed by use).** Defaults chosen (8 px/unit at zoom 1, range 0.25×–4.0×)
  have served through weeks of real editing; they stand, remaining tunable
  constants in one place (A5).
- **U1 — NFR-005 threshold & target design size — RESOLVED (2026-07-08,
  confirmed by use).** The ≤16 ms / 200-component / 600-segment budget stands
  as stated in §11.4; real designs to date show no responsiveness issues.
- **OQ-003 — File navigation vs recent-files — RESOLVED (2026-07-08).**
  Server-assisted navigation shipped and now underpins every picker (designs,
  ROM contents, `.tv` files — FR-052/FR-052a/FR-053); the recent-files fallback
  (FR-054) was never needed and remains only a designed contingency.
- **OQ-008 — Pin-direction set — RESOLVED.** Final set is `{in,out,bidir,
  tristate}`. Power and ground are not represented anywhere (file, editor, or
  simulation), so no `pwr`/`power` direction is needed; the four directions map
  cleanly to the future four-level model.
- **DQ-001 — Text selection inside a note while editing (FR-071f) — RESOLVED.**
  *(Renamed 2026-07-08 from "OQ-011": that ID collided with requirements.md's
  unrelated OQ-011 — the fast-engine output-mechanism question, resolved per
  FR-118. `DQ-` numbers are design-local questions that never appeared in
  requirements.md.)* Adopted the **DOM `<textarea>` overlay**: editing a note hides the canvas note
  and overlays a real textarea over it (§6.9), so caret placement, text selection,
  and clipboard are the browser's native behavior. This supersedes the original
  keystroke-capture / cosmetic-caret approach (no caret index, no selection). The
  remaining simplification is **rotation**: the overlay is drawn **unrotated**
  regardless of the note's rotation (no CSS transform to align it with a rotated
  note), and the overlay font only **approximates** the canvas metrics. Aligning
  the overlay with a rotated note is intentionally deferred and not currently
  planned. (Raised 2026-06-22; resolved 2026-06-22.)

- **Fast-engine parity-harness location (§6.17 M2) — RESOLVED (2026-07-03).**
  The FR-107 parity harness shells out to a C compiler, so it must not sit where
  the ordinary compiler-free `node:test` sweep would pick it up. It lives at
  **`web/tools/parity.js`** alongside `tv2txt`, run explicitly (`node
  web/tools/parity.js`), never in the `web/js/` sweep.

(The former closing note — gating the YAML parser body and the bus-snap slice
on their confirmations — is superseded 2026-07-08: everything above shipped.)
