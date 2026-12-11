# retrosim — User Manual

retrosim is a localhost-only schematic editor and slow ("debug") simulator for
TTL/74-series digital logic. You place 74-series parts and a handful of built-in
objects on a grid canvas, wire them together (single-bit wires and multi-bit
buses), and run a four-valued logic simulation directly on the schematic.

This manual assumes you are comfortable with digital simulation and have used a
schematic editor such as KiCad. The canvas interaction model is deliberately
KiCad-like.

---

## Contents

1. [Building and running](#1-building-and-running)
2. [The workspace](#2-the-workspace)
3. [Placing components](#3-placing-components) — including [Palette categories](#palette-categories), [Creating](#creating-a-custom-gal-part-22v10) and [editing](#editing-a-custom-gal-part) a custom GAL part — with [The logic table](#the-logic-table) and [Parts with errors](#parts-with-errors) — and [Creating a memory device](#creating-a-memory-device-ramrom)
4. [Navigating the canvas](#4-navigating-the-canvas)
5. [The selection model](#5-the-selection-model)
6. [Wiring](#6-wiring)
7. [Buses](#7-buses)
8. [Per-instance overrides](#8-per-instance-overrides)
9. [Refreshing type data](#9-refreshing-type-data)
10. [Projects and files](#10-projects-and-files) — including [Importing a block from another project](#importing-a-block-from-another-project), [Design notes](#design-notes) and [Reading a component's notes](#reading-a-components-notes)
11. [Built-in components](#11-built-in-components) — including [Slowing a clock down](#slowing-a-clock-down), [Labeled decoders](#labeled-decoders) and [Text notes](#text-notes)
12. [Sub-designs and ports](#12-sub-designs-and-ports)
13. [Simulation](#13-simulation) — including [Driving a port by hand](#driving-a-port-by-hand), [Stepping and pausing](#stepping-and-pausing), [Probing a point](#probing-a-point), [Coloring every wire at once](#coloring-every-wire-at-once), [The bottom panel area](#the-bottom-panel-area), [Console output](#console-output), [Test vectors](#test-vectors) — including [The panel's test-vector file](#the-panels-test-vector-file) and [Holding a run to inspect it](#holding-a-run-to-inspect-it) — and [Generating a standalone C simulator](#generating-a-standalone-c-simulator)
14. [Checking a design](#14-checking-a-design) — including [Reading the report](#reading-the-report), [Fixing what it finds](#fixing-what-it-finds), [Pins the check ignores](#pins-the-check-ignores), [Waiving a finding](#waiving-a-finding), and [What each rule means](#what-each-rule-means)
15. [If the server disconnects](#15-if-the-server-disconnects)
16. [Keyboard and mouse reference](#16-keyboard-and-mouse-reference)

---

## 1. Building and running

There is no binary distribution; you build and run the server yourself. The
server is a small Go program that serves the single-page web app and reads/writes
design files on your machine. Everything stays on `localhost` — it is a
single-user, single-machine tool.

**Requirements**

- Go 1.24 or later.
- A modern desktop browser: Chrome or Firefox.

**Build**

From the repository root:

```sh
(cd srv && go build -o ../retrosim ./cmd/retrosim)
```

This produces a `retrosim` executable in the repository root.

**Run**

```sh
./retrosim --web-dir=./web --components-dir=./srv/components
```

The server binds `127.0.0.1:8137` only. Open <http://127.0.0.1:8137> in your
browser. Designs are saved by default under `~/Documents/retrosim`
(`%USERPROFILE%\Documents\retrosim` on Windows), created on first use.

**Build and run in one step**

The `build-run` script does a clean rebuild and then launches the server,
forwarding any extra flags:

```sh
./build-run
```

**Flags**

- `--addr` — loopback host:port to bind (default `127.0.0.1:8137`; non-loopback
  addresses are refused).
- `--components-dir` — directory of 74-series component YAML files
  (default `./srv/components`).
- `--web-dir` — directory of the web app assets (default `./web`).
- `--data-dir` — designs root (default: the documents folder above).

The component library has **two tiers**. The **shared library** (`--components-dir`,
the 74-series parts) is read once at startup; it is read-only and available in every
project. On top of it, each project layers its **own component types** — the GAL
parts and memory devices you author in-app — kept in a `components/` subfolder of the
project. A project's parts appear in the palette only while that project is current,
and layer over (never replace) the shared parts. If you edit a **shared** YAML file,
restart the server and reload the page to pick it up; a project's own `components/`
are re-read whenever you make that project current and by **File ▸ Refresh Types**.
After either kind of edit, use Refresh Types to push the new definitions into an
existing design (see [Refreshing type data](#9-refreshing-type-data)). Parts you
create in-app (see [Creating a custom GAL part](#creating-a-custom-gal-part-22v10))
appear in the running palette without a restart, and a project's own GAL parts can be
[edited in place](#editing-a-custom-gal-part) without touching the YAML by hand.

---

## 2. The workspace

The window has four regions plus a status bar:

- **Menu bar** (top): the **File** menu (`New Project…`, `Open Project…`,
  `Duplicate Project…`, `Import Block…`, `New`, `Open`, `Save`, `Save As`,
  `Export…`, `Refresh Types`), the **Edit** menu (`Undo`, `Redo`, `Copy`, `Paste`),
  the **View** menu (`Zoom In`, `Zoom Out`, `Fit to Screen`, `Notes`, `Console`), and the **Tools**
  menu (`Test Vectors…`, `Generate C…`, `Design Rule Check`), followed by the tool buttons `Select`,
  **Wire** and **Bus** — the last two labelled with their tool's own cursor glyph
  rather than text, so the button, the cursor and the conductor it draws all look
  alike — then the `RUN` button and, beside it, `STEP`
  ([Stepping and pausing](#stepping-and-pausing)). Three more buttons appear when
  they apply: `Pause` while a clocked run is active, `Probe`
  whenever the schematic is showing live values ([Probing a point](#probing-a-point)),
  and `States` while a clocked run is active
  ([Coloring every wire at once](#coloring-every-wire-at-once)). Menu items with a standard keyboard shortcut
  show it in the menu (see [§16](#16-keyboard-and-mouse-reference)). Click a menu to open it; click an item to run it, or
  press `Esc` / click elsewhere to dismiss it. The current **project** name, the
  current design name, and the tool mode are shown next to the buttons; an
  asterisk marks unsaved changes.
- **Palette** (left): split into two scrolling regions. The **upper** region
  holds the loaded parts — 74-series parts plus any custom GAL parts you author
  (see [Creating a custom GAL part](#creating-a-custom-gal-part-22v10)) — grouped
  by **category** (see [Palette categories](#palette-categories)), followed by
  the **NEW GAL** and **NEW MEM** action tiles that open the authoring dialogs;
  the **lower** region holds the
  built-in objects (see [Built-in components](#11-built-in-components)).
- **Canvas** (center): the grid drawing surface. Everything snaps to grid
  intersections. A **panel area** docks along its bottom when you open the
  Console, the Test Vectors panel, the Design Rules report, or the design Notes,
  which share it as tabs (see
  [The bottom panel area](#the-bottom-panel-area)); with none open the canvas
  fills the region.
- **Properties panel** (right): shows the type data and per-instance overrides of
  a single selected component (see [Per-instance overrides](#8-per-instance-overrides)),
  or, while a point is probed, that point's live logic state
  ([Probing a point](#probing-a-point)).
- **Status bar** (bottom): a **state tray** ("editing" / "simulating" / "paused" /
  "held") on the left, a **message tray** for occasional messages, and a
  **connection tray** showing "connected" / "disconnected".

The app opens with **no project** — the bar reads `(no project)` and the canvas
is empty and inert: everything except **New Project…**, **Open Project…**, and
**Open** is disabled until you create or open a project (see
[Projects and files](#10-projects-and-files)). Every design you edit belongs to
a project.

---

## 3. Placing components

Palette tiles are labeled with the part's full name — `74138`, `7400`, etc. — in a
small font so a five-character name still fits; the tooltip repeats the name and
adds the one-line description when the part has one. Built-in tiles show an icon
instead. A **custom GAL part** tile shows its **part number** (e.g. `PC-DECODE-A`),
with the part number and description in the tooltip, so several GAL parts of the
same device family stay distinguishable. The displayed name is just a label —
internally each type has a fixed identifier — so you can rename a part freely (by
editing its YAML) without breaking designs that already use it.

To place a part, either:

- **Click** a palette tile to arm it, then **click** a spot on the canvas, or
- **Drag** a tile onto the canvas and drop it.

After a single placement the tool returns to Select. 74-series parts are numbered
`U1`, `U2`, …; built-in objects are numbered `A-1`, `A-2`, …. This number is the
component's **designator**; you can change the displayed designator to anything you
like in the properties panel (see [§8](#8-per-instance-overrides)) — including a
duplicate — without affecting wiring, since the editor tracks each component by a
stable internal identity, not by the text you see.

Some 74-series parts (e.g. `7400`, `7402`, `7404`, `7432`, `7486`) are **multi-unit
packages**: they are drawn as separate gate symbols, one per unit, and all units
are dropped at once, slightly offset. Each unit is independently selectable,
movable, and rotatable, but deleting any one unit deletes the whole package (after
a confirmation).

The `74165` 8-bit parallel-in/serial-out **shift register** is included as well. It
holds eight internal bits but exposes only the last stage — `Q7` and its complement
`Q7N` — shifting one bit toward that output per clock. One fidelity note: its
parallel load (`/PL` low) is modeled as **synchronous** (data is captured on a clock
edge), whereas the real chip loads asynchronously; in the usual pattern of loading
and then clocking the bits out, the two behave identically.

The `74595` 8-bit serial-in, serial/parallel-out **shift register with output
latches** is the complementary part. Serial data (`DS`) is clocked into the shift
register on the **shift clock** `SHCP`; a separate **storage clock** `STCP` transfers
the shift register's contents into an 8-bit latch driving the parallel outputs
`Q0`–`Q7`. Because it has two independent clocks, they are drawn as separate pins.
The parallel outputs are **3-state**, enabled by `/OE` (low); the master reset `/MR`
(low) asynchronously clears the shift register only, leaving the output latch
untouched. `Q7S` is the serial output of the last stage, for daisy-chaining chips.

The `74573` octal **transparent latch** is included too. Unlike a register it is
**level-sensitive, not edge-clocked**: while its latch-enable `LE` is **high** the
eight outputs `Q0`–`Q7` follow the data inputs `D0`–`D7` transparently, and the
`LE` high→low transition **latches** the current data, which the outputs then hold
while `LE` stays low. The outputs are **3-state**, enabled by `/OE` (low). The
simulator models this transparent behavior directly (with the usual one-unit
delay), so it needs no clock — a handy way to hold a bus value without a clock
edge. `D0`–`D7` and `Q0`–`Q7` are each a pin group, so buses snap to them.

The `74F381` 4-bit **ALU** rounds out the set. Three select inputs `S0`–`S2` choose
one of eight operations on the operands `A0`–`A3` and `B0`–`B3`, producing `F0`–`F3`:
clear, `B minus A`, `A minus B`, `A plus B`, `A XOR B`, `A OR B`, `A AND B`, and
preset (all ones). The two subtract modes want the carry input `Cn` **high** — that
forced carry is what completes the two's-complement difference; leave `Cn` low and
you get a result one less than you expect. `A`, `B`, `S`, and `F` are each a pin
group, so buses snap to them.

Two fidelity notes on the `74F381`, both deliberate departures from the datasheet.
The real chip has no carry-out at all: it exposes carry-lookahead outputs `/P` and
`/G` intended to drive a 74F182 lookahead generator. This model drops both and uses
their pins for outputs that are more useful when you are wiring slices by hand:
**`Cout`** (pin 14, the datasheet's `/P`) is a conventional active-high ripple
carry-out, so slices cascade by simply wiring each `Cout` to the next slice's `Cn`;
and **`Ovfl`** (pin 13, the datasheet's `/G`) is an active-high **signed-overflow**
flag, high when the operands' sign bits agree but the result's disagrees. `Ovfl` is
valid for all three arithmetic modes, including both subtracts, and reads low in the
clear, logic, and preset modes. In a cascade, only the **most significant** slice's
`Ovfl` means anything — the lower slices each compute overflow for their own 4-bit
field and assert it freely, so wire the top slice's `Ovfl` to your flag register and
leave the others unconnected.

### Palette categories

The upper palette region is divided into **categories** — *arithmetic*,
*buffers*, *counters*, *decoders*, *flip-flops*, *logic gates*, *memories*,
*multiplexers*, *programmable logic*, *shift registers* — each headed by a
shaded bar with its name. Categories are listed alphabetically, except that
**other** (parts that name no category) always comes last. Every category starts
**closed**, showing just its bar with a ▸ triangle at the left.

**Click anywhere on a bar** to open that category: the triangle turns to ▾, the
category's tiles appear below the bar, and everything beneath moves down to make
room. Click the bar again to close it. Opening and closing categories is not an
edit — it is not undone by Undo, and it works while a simulation is running. The
editor remembers which categories you opened until you reload the page, including
across a project switch or Refresh Types. If you close the category of a tile you
have armed, the tile stays armed and the next canvas click places it as usual.

A part's category comes from the `category:` line in its YAML file (e.g.
`category: "counters"`). Capitalization and extra spaces don't matter —
`"Logic Gates"` and `"logic gates"` are the same category. A file with no
`category:` line is fine; the part goes under **other**. Parts you create in-app
are categorized for you: memory devices go under *memories* and GAL parts under
*programmable logic*, and their category opens so you can see the new tile.
Editing a GAL part in the dialog keeps whatever category its YAML file names; to
move a part to another category, edit its `category:` line by hand.

### Creating a custom GAL part (22V10)

Unlike the fixed-function 74-series parts, a GAL22V10 is **programmable** — its
logic is yours to define. Instead of hand-editing a YAML file you can author one
in-app: click the **NEW GAL** tile in the upper palette region to open the **New GAL
part** dialog. It presents the chip's fixed 24-pin skeleton (pin 1 is the
clock/input, pins 2–11 and 13 are inputs, pins 14–23 are the ten I/O "OLMC" pins,
pins 12/24 are ground/power) and collects only what varies between parts.

The dialog has four tabs — **Part**, **Logic**, **Notes**, and **Errors** — and
opens on **Part**. The status line and the **Cancel**/**Create** buttons sit below
the tabs and are visible from all four, because the check judges the whole part
rather than the tab you happen to be looking at. What each tab collects:

- **Part number** — a required name for this specific programmed part
  (e.g. `PC-DECODE-A`). It is the part's display name: the palette tile's label,
  the tooltip, and the chip's on-canvas label, and is how you tell several parts of
  the same device family apart.
- **Description** — an optional one-line summary (shown in the tile's tooltip).
- **Pin labels** — a name for each input and I/O pin. Label a pin **`NC`** to
  declare that the part does not use it: its direction control greys out, it gets
  no column in the logic table, it can never be wired, and the design rule check
  never mentions it. `NC` is the one label you may repeat — use it on as many
  pins as the part leaves unused.
- **Per-I/O direction** — for each OLMC pin: **comb out** (combinational output),
  **reg out** (registered output, clocked by pin 1), or **input**. This is what you
  *intend* the pin to be, and it is saved as you set it whether or not the part has
  any equations yet — so you can block out a part's pins and output types now and
  write its logic later.
- **Clock** — a checkbox beside pin 1. Check it to make pin 1 the clock of the
  part's registered outputs. You set it yourself: choosing **reg out** does not
  check it for you, and you may check it on a part that has no registered outputs,
  or no logic at all, so a clock can be wired to a part whose logic is still to
  come.
- **Logic** (its own tab) — the part's equations, built by clicking a table
  rather than typed. It is described in [The logic table](#the-logic-table) below.
- **Notes** (its own tab) — free-form prose about the part: why the equations are
  what they are, what is provisional, what to do next. It is saved in the part's
  YAML file and is **not** the same field as **Description** above: the
  description is the one-line label the tooltip shows, and notes are text you read
  in this dialog. Optional, and any length.
- **Pin groups** — optionally bundle pins into named groups so a bus can
  snap-connect to all of them at once (see [Buses](#7-buses)). Click
  **Pin groups…**, type a name, and check the member pins. A group's pins must
  all be on the **same side** of the part and **contiguous** (no non-member pin
  between them); the dialog refuses a group that breaks either rule and tells you
  why.
- **Errors** (its own tab) — the part's problems, described next.

On the Logic tab, below the table, a read-only pane shows **the GALasm this part writes** —
exactly the text that lands in the part's file — and it updates as you click.

The dialog checks the whole part as you work and lists every problem, one per line,
on the **Errors** tab. While there is any, a **red line** above the buttons says how
many — for example *This part definition contains 2 errors — see the Errors tab* —
whichever tab you are on. A problem is a *conflict* in the definition:

- logic the real GAL22V10 would reject — the same strict check the simulator applies
  at Run, so a part free of errors is one you could produce on an actual device with
  GALasm;
- an output declared **reg out** whose equation is not registered, or declared
  **comb out** whose equation is (see **Kind** in [The logic table](#the-logic-table));
- a registered output or equation on a part whose **clock** box is clear;
- pin 1 used in an equation while it is the clock;
- an equation for a pin set to **input**;
- a pin with no label, or two pins with the same label.

Something merely *missing* is not a problem. An output with no equation yet, or a
part with no logic at all, is a normal part in progress; such an output just reads
**U** when you run the design.

Errors never stop you saving: **Create** and **Save** always work, so you can put a
part down half-finished and come back to it. The one thing **Create** insists on is
a **part number**, since the part's file is named after it — press Create without
one and the dialog switches to the Part tab to say so. A part saved with errors,
though, is drawn in **red** on the schematic, and a design containing one will not
run — see [Parts with errors](#parts-with-errors).

**Create** saves the part into the **current project's** `components/` folder (as a
YAML file named after the part number) and adds its tile to the upper palette
**immediately** — no restart — under the *programmable logic* category, which
opens to show it. From there it places, wires, and simulates like any
other part. The part belongs to this project: it shows in the palette while this
project is current, and is not visible in other projects. (Cancel discards it.) To
change it later, see [Editing a custom GAL part](#editing-a-custom-gal-part).

### The logic table

The dialog's largest region is the **logic table**, where you build the part's
equations by clicking instead of typing GALasm. Each output is a **sum of
products**: one or more AND terms OR'd together.

The table has one **column per usable pin** — the inputs and every I/O pin, in pin
order — and one **row per AND term**. An output's rows sit together, and their sum
is that output's equation. Pins you have labeled `NC` get no column, since a
no-connect carries no signal.

Every cell is a button that cycles **X → 1 → 0 → X**:

| Cell | Meaning in that term |
|---|---|
| `1` | the signal, plain |
| `0` | the signal, inverted |
| `X` | the signal is not part of this term |

So a row reading `F0=0`, `F1=1`, `F2=0` is the term `!F0 * F1 * !F2`. Two kinds of
cell are blocked. An output's own column in its own rows is inert — a part cannot
read its own output back. And the pin-1 column greys out while pin 1's **clock**
box is checked, because pin 1 is then the part's clock and may not appear in an
equation; a literal already sitting there stays clickable so you can cycle it back
to `X`, and until you do it shows red and the Errors tab says which output uses it.

**Adding and removing terms.** The drop-down at the end of each row starts blank and
offers **OR** and **done**. Choosing **OR** adds another row below for a further AND
term and puts the cursor in it; choosing **done** finishes that output and moves to
the next one. Leaving it blank means *done* — you never have to touch it. The
drop-down reads `OR` on any row that already has one below it, so to reopen a
finished output just set its last row's drop-down to **OR** again. The **✕** at the
end of a row deletes that term.

**A row with every cell `X` is empty** and is simply left out of the equation — it
is not "always true". That is what makes adding a row safe: a row you add and do not
fill costs nothing. An output whose rows are all empty gets no equation at all, and
reads **U** when you run the design.

**Constant outputs.** Beside each output name is a drop-down reading **equation**,
**always 0**, or **always 1**. The two constants drive the pin to a fixed level
(writing `= GND` or `= VCC`), which is the way to hold an output low or high — an
empty table cannot say it. Switching to a constant hides that output's rows but
keeps them, so switching back to **equation** brings your terms back.

**Kind: comb or reg.** Next to that is a **Kind** drop-down, **comb** or **reg**,
saying whether *this output's equation* is registered (written with `.R` and clocked
by pin 1). While an output has nothing in it, Kind simply follows the pin's
direction on the Part tab, so declaring your pins first and filling in the logic
later never trips anything. Once the output has terms, Kind is its own setting:
changing the pin's direction afterwards leaves it alone, and if the two disagree the
drop-down turns red and the Errors tab says so. Change whichever one is wrong.

**An I/O pin set to input keeps its terms.** If you switch a pin to **input** while
its output still has terms, those rows stay in the table with the output's name in
red — they are still part of what gets saved — until you delete them or set the pin
back to an output.

**Active-low outputs.** An output's polarity comes from its **pin label**: label the
pin `/ENF` and the equation is written `/ENF = …`, so the pin goes low when the
terms are true. There is no separate polarity control — the slash on the label is
the whole story. On the right-hand side of an equation the slash is dropped, so
`/ENF` appears in other outputs' terms as `ENF`.

**Notes.** Each output has a free-text **Note** field, written into the file as a
comment on that output's first line and read back the next time you open the part.

**Equations the table cannot edit.** A part whose file was written by hand can
contain equations the table does not build. They are **kept exactly as written**:
listed read-only below the table, each with a **✕** to delete it, shown in the GALasm
pane, and written back after the table's own equations when you save. They are:

- an equation form the table does not build — output enables (`.E`), transparent
  latches (`.L`/`.G`), XOR (`:+:`), the per-output `.CLK`/`.ARST`/`.APRST` of other
  devices, or the global `AR`/`SP`;
- an equation whose polarity disagrees with its pin's label, such as `!OUT = …` on a
  pin labeled `OUT`. The table writes the left-hand side *from the label*, so taking
  it into the table would invert the output; relabel the pin `/OUT` and it becomes
  editable the next time you open the part;
- an output that reads itself back, which has no cell in the table;
- a term naming one signal both ways (`F0 * !F0`) alongside other terms. As the only
  term of an output it is simply a hard 0, and loads as **always 0**;
- an equation headed by something other than an I/O pin, or a second equation for
  an output the table already holds.

Keeping an equation is not an error in itself; the Errors tab still checks what it
says.

When the part is saved, the equations are written in pin order with one AND term per
line. A part you had hand-written earlier is therefore **reformatted** the first
time you save it from the dialog — the operator spellings and equation order become
the table's — though the logic is unchanged.

### Editing a custom GAL part

A part you authored is not frozen. There are two ways to reach its definition, and
both open the same dialog:

- **Right-click the chip on the schematic** and choose **Edit part definition…**.
- **Right-click its palette tile** and choose the same item — the way in when the
  part is not placed on the sheet.

Reach for the chip when you have one. A palette tile shows only a part number, so
two parts with similar numbers sit side by side looking much alike; the chip on the
sheet is the one you are actually looking at, and there is nothing to pick wrong.

Either way the dialog reopens with everything filled in — part number, description,
pin labels, directions, the clock box, pin groups, notes, and the logic table, its
cells set from the part's existing equations — and its button now reads **Save**.
Every field works as it does when creating a part, including the error check, and
**Save** works whatever the Errors tab says.

Two details worth knowing:

- **Renaming the part number is safe.** The tile's label and the chip's on-canvas
  label follow the new name, and nothing else changes: parts are tracked internally
  by an identifier that never changes, so placed instances stay attached and the
  definition file keeps its original name.
- **Only your own project's parts are editable.** The menu item appears on a
  GAL22V10 part stored in the current project's `components/` folder. Parts from the shared
  library have no such item — they are shared with every project, so the app never
  writes them; edit those files directly and restart the server. Memory devices
  (**NEW MEM**) have no editor yet, and the dialog only knows the GAL22V10, so a
  part of another GAL device offers no item. A chip
  on the sheet whose part is not in the current library — a design opened outside
  the project that defines its parts — offers no item either, since there is no
  definition loaded to edit.

**Save** rewrites the part's YAML file and then immediately pushes the new
definition into every instance of that part in the open design — a
[type refresh](#9-refreshing-type-data) narrowed to this one part, so instances of
everything else are untouched. The message tray reports what happened, and the whole
update is **one undo step**: `Ctrl/Cmd+Z` puts the schematic back, including any
connection the edit dropped.

> **Undo does not un-write the file.** The YAML on disk stays edited — only the
> schematic is restored. If you undo, re-open the dialog and change the part back,
> or use **File ▸ Refresh Types** to re-apply what the file now says.

Instances of the part in **other** designs are not touched until you open each one
and run **File ▸ Refresh Types**. The part definition, not the copy stored inside a
saved design, is the source of truth.

**The dialog always opens.** Whatever is in the part's file — even a file with
mistakes in it — the dialog fills itself in as best it can and never sends you off
to a text editor. **Save** rewrites the whole file, so anything the dialog cannot
show you is kept and written back unchanged: equations the table cannot edit (see
[The logic table](#the-logic-table)), settings it does not model such as propagation
delays, buried nodes, datasheet or package information, a custom outline, or
per-pin documentation, and pins that have no place on the 24-pin skeleton.

The **Errors** tab lists all of this under **Load notes**, together with anything the
dialog had to fill in or move when it opened the part: a pin missing from the file,
a pin at the wrong position, a clock naming a pin other than pin 1, a group member
that is not a pin. Load notes are for your information — they are not errors and do
not make the part red.

Kept settings are written back in JSON style — `delays: {"tpd":10}` — which is valid
YAML but looks different from a hand-written file. One kind of commentary survives:
the `;` comments inside the equations become the per-output **Note** fields, or
travel with an equation that is kept as written. Every other YAML comment is lost on
an in-app save, so a part whose file carries commentary you want to keep is best
edited by hand.

### Parts with errors

A GAL part whose definition has errors — saved that way from the dialog, or a
hand-edited file with a mistake in it — still loads, appears in the palette, and can
be placed and wired. On the schematic its outline and labels are drawn in **red**
(even while selected; the heavier outline still shows the selection), and hovering
over it shows **component definition contains errors**. Open it with
**Edit part definition…** to read the list on the Errors tab. The red goes away when
a save fixes the part, because saving updates every instance of it in the open
design; instances in other designs catch up when you open each one and run
**File ▸ Refresh Types**.

A design containing such a part **cannot be run**. **RUN** opens a dialog naming the
part at fault — for example *The design cannot be run because the definition of U6
contains errors* — and the simulation does not start. A part inside a sub-design is
reported by the sub-design it sits in (*…because sub-design X1 contains errors*),
and several causes are listed one per line. **Tools ▸ Generate C…** and the
test-vector panel's **Run**, **Run to Row**, and **Capture** refuse the same way.

Only GAL parts behave like this. A 74-series or other library part whose YAML file
has a mistake is still left out when the library loads, with a message in the
message tray saying why.

### Creating a memory device (RAM/ROM)

Beside **NEW GAL** is the **NEW MEM** tile, which opens the **New memory device** dialog
to generate a RAM or ROM without writing YAML:

- **Type** — **RAM** or **ROM** (the radio at the top). Switching it resets the
  class-specific fields.
- **Name** — the device's display name, which also names its library file. It is
  pre-filled with a size-based suggestion (e.g. `RAM 256×8`) that keeps tracking
  the size until you edit it.
- **Address bits** *n* — the device has 2ⁿ locations (the count is shown beside
  the field).
- **Data width** — 4, 8, 16, or 32 bits.
- **ROM file** (ROM only) — the content file (`.bin` or `.hex`) whose bytes the
  ROM serves, chosen through the same file browser as Open. Its contents are read
  at each Run, so editing the file and re-running reloads it.
- **Save file** (RAM only, optional) — a persistent file (`.bin` or `.hex`) for the
  RAM's contents. Leave it empty for an ordinary RAM that starts blank every run.
  Use **Choose file…** to pick or name one, **Clear** to remove it. When set, the
  RAM is **written to this file when you press Stop** (see *Persistent RAM* below).
- **Load save file at start-up** (RAM only) — when checked (and a save file is set),
  the RAM is **loaded** from that file before the run begins, instead of starting
  blank.

The generated chip carries its address pins (group **ADDR**) and the control pins
`CE/`, `OE/`, and — on a RAM — `WE/` on the left edge, and its data pins (group
**DATA**) on the right, so a bus can snap-connect to the address or data lines all
at once.

**Create** saves the device into the **current project's** `components/` folder as a
YAML file named after its name and adds its tile **immediately** — no restart —
under the *memories* category, which opens to show it. Like a
custom GAL part it belongs to that project and **persists**: reopen the project and
the device is still in its palette, ready to place and simulate. Creation is one-way
for now — the app never overwrites an existing part, so a name that already exists
**in this project or in the shared library** is refused with an inline message; to
change a device, create one under a new name (or edit its YAML file directly and
restart).

#### Persistent RAM

Normally a RAM starts every run blank (every cell undefined). Giving a RAM a **save
file** makes its contents survive across runs — an unrealistic but handy convenience,
for example to keep a scratchpad or to preload a fixed pattern.

- **On Stop** — when you press Stop (a *normal* end of the run), the RAM's full
  contents are written to its save file. If the file doesn't exist yet it is created.
- **Abnormal end** — if the run ends abnormally (you close or reload the browser tab,
  or it crashes), nothing is written and any changes since the last Stop are lost.
- **On start-up** — if **Load save file at start-up** is checked, the RAM is filled
  from the save file before the run begins; otherwise it starts blank even if a save
  file is set (so you can save without auto-loading).
- **File format** — same as a ROM content file: `.bin` is raw bytes, `.hex` is
  whitespace-separated hex byte tokens, packed low-byte-first, one location after
  another. So you can prepare a file by hand and check **Load at start-up** to
  guarantee the RAM's initial contents.

**Each RAM gets its own save file.** The path you choose when creating the device is
a *starting point*, not a shared destination: every placed instance derives its own
file name from its designator, so dropping `RAM 256×8` twice gives you
`regram-U12.bin` and `regram-U13.bin`, and pasting a RAM gives the copy
`regram-U57.bin` rather than pointing it at the original's file. Two RAMs writing
one file would silently overwrite each other's contents at Stop, which is why this
happens automatically. A message in the status bar names the file each new instance
got, and the properties panel shows it from then on (see
[Memory files in the properties panel](#memory-files-in-the-properties-panel)).

A copy's derived file does not exist until that instance's first Stop writes it, so
if **Load at start-up** is on, the first run after a paste starts blank and says so
— normal, and it fixes itself once the file has been written. Opening an existing
design never re-derives anything: the paths saved in the file are used exactly as
they are, so a design that already shares a file keeps sharing it until you change
it in the properties panel.

#### Memory files in the properties panel

Select a placed RAM or ROM and the properties panel shows a **Memory** section: the
device's kind and size, and its file binding — **save file** plus **load at start**
for a RAM, **content file** for a ROM. Each has a **Choose…** button opening the
same file browser the creation dialog uses, and a RAM's also has **Clear**, which
ends persistence for that instance (and unchecks load-at-start with it). The full
path is shown under the buttons.

These edits apply to **that instance only** — not to other instances of the same
device, and not to the part's YAML on disk — and each is a single undo step. This
is also where you check which file a RAM actually writes, since the status-bar
message naming a derived file scrolls away. Like the panel's other edits, the
section is disabled while a simulation is running.

A few details worth knowing:

- A cell that was never written (or holds an undefined value) is saved as **0** — the
  file format has no way to record "undefined", so a blank cell reads back as 0.
- A ROM content or RAM save file may live anywhere on disk, but keeping it
  **inside the project folder** has an advantage: the design stores it as a
  relative path, so **Duplicate Project** gives the copy its own file. An
  outside-project file stays a shared absolute path — the duplicate warns
  about it (see [Projects and files](#10-projects-and-files)).
- If **Load at start-up** is on but the file is missing or malformed, the run still
  starts (blank) and a message appears in the status bar — it is never an error. The
  file will then be created on the next Stop.
- The save file is written only for an **interactive** RUN/STOP. Running **test
  vectors** never reads or writes it.
- The **standalone C simulator** (Generate C…) supports persistent RAM too. The
  save-file path and *Load at start-up* setting are baked into the generated
  program, which loads the file when it starts and writes the RAM back when the
  run finishes (in **both** its batch modes — test vectors and free-running). A
  missing or malformed file is non-fatal there too (the RAM starts blank and a
  note is printed). The path is baked in, so the file is found relative to where
  you run the program; there is no command-line option to override it.

---

## 4. Navigating the canvas

- **Zoom:** mouse wheel (zooms toward the cursor), or the **View** menu's
  `Zoom In` / `Zoom Out` items — `Ctrl/Cmd+=` / `Ctrl/Cmd+-` — which zoom about
  the canvas center.
- **Fit to Screen:** the **View** menu's `Fit to Screen` item — or the `f` key —
  sizes and centers the view so the whole design fits the canvas. Note that the
  key is a bare `f`, with no Ctrl or Cmd: `Ctrl/Cmd+F` belongs to the browser's
  find bar, which never lets the editor see it. This also happens automatically
  whenever you load a design (Open, or stepping into or back out of a
  sub-design), so a freshly loaded design always arrives framed in the view.
- **Pan:** drag with the **middle** mouse button, or hold **Space** and drag with
  the left button.
- **Recenter:** **right-click on empty canvas** — the clicked point becomes the
  new center of the view (zoom unchanged). If you then zoom **before moving the
  mouse**, the zoom is anchored on that new center, so the recentered point
  stays put — handy for "right-click a spot, then wheel in on it." Moving the
  mouse returns zoom to its usual zoom-toward-the-cursor behavior.
- **Context menu:** **right-click on an object** (component, wire, bus, or bend
  point) opens a menu of actions for that object.

> Note: left-dragging empty canvas does **not** pan; it draws a selection
> rectangle (next section).

**Labels thin out when zoomed out.** Component text is drawn at a fixed size, so
on a small symbol it would otherwise pile up into a knot of squiggles. As you
zoom out, a component drops its **pin name labels** first, then its **type/part
name**, leaving just the **U-number** (reference designator), which is always
shown. Zoom back in to bring them back. Larger parts keep their labels to a
lower zoom than small ones.

---

## 5. The selection model

This is the heart of the editor and follows KiCad's conventions.

**Clicking**

- **Left-click an object** selects it, replacing any current selection. Clicking a
  **wire or bus** selects just the **single segment** under the cursor (the stretch
  between two bends/endpoints), KiCad-style — not the whole conductor — and that
  segment is highlighted. (To select a whole wire/bus, rubber-band over it.)
- **Shift + left-click** toggles an object in or out of the selection, so you can
  build up a set of components, wires, buses, and segments of any mix.
- **Left-click empty canvas** clears the selection (Shift+click preserves it).

**Rubber-band (box) selection** — left-drag on empty canvas:

- **Drag to the right** → **window** selection (solid blue box): only objects that
  lie **entirely inside** the box are selected.
- **Drag to the left** → **crossing** selection (dashed green box): **any object
  the box touches** is selected.
- Only the horizontal direction matters; up vs. down is irrelevant.
- The selection updates **live** as you drag. Hold **Shift** to add the box's hits
  to the existing selection. Press **Esc** to cancel and restore the previous
  selection.

**Acting on the selection**

- **Move:** drag any selected component; the whole selection moves together,
  snapping to grid. Wiring that is *interior* to the selection — bend points and
  junctions of wires/buses whose every endpoint is on a moving component — travels
  rigidly with it. Wires running to a component you did **not** select stay
  anchored at that end and stretch (re-route them yourself). You can also
  **Shift-click wire/bus segments into the selection** to carry them along: their
  junctions, free ends, and bends then move with the group too — handy for dragging
  a gate together with the fan-out dot and short stubs feeding its inputs. Any
  *unselected* wire still attached to a junction you moved this way stretches to
  follow, staying connected.
- **Rotate:** press **`r`** to rotate the selection 90° clockwise, **`Shift+r`**
  for counter-clockwise. The whole selection turns together as one rigid group
  about a single pivot — components, the bend points and junctions interior to the
  selection, **and any wire/bus segments you explicitly selected** — so the
  sub-circuit keeps its shape. A lone component rotates in place about its own
  origin; a multi-component selection turns about the centre of its bounding box.
- **Delete:** press **Delete** or **Backspace** to remove every selected object. If
  the selection is a single wire/bus **segment**, only that leg is deleted: cutting
  an interior leg leaves two wires each with a dangling end, and cutting an end leg
  leaves a shorter wire plus a now-unconnected pin. (Select several legs of one
  conductor and delete to remove the whole conductor.) A dangling end shows as a
  small red square; you can later re-join two ends by drawing a wire onto one.
- **Copy / Paste:** **Copy** (Edit ▸ Copy or **Ctrl/Cmd+C**) puts the selected
  components — and the wiring *interior* to them (the same rule as Move) — onto a
  clipboard. **Paste** (Edit ▸ Paste or **Ctrl/Cmd+V**) drops a copy: a translucent
  ghost follows the cursor, and the next click places it, snapped to grid. The
  pasted parts get fresh reference designators (new `U`/`A` numbers; a multi-unit
  package takes one new `U` number), keep their interior wiring, overrides, and
  switch states, and become the new selection. A pasted **RAM with a save file** is
  the one thing not copied verbatim: it gets its own file, named after its new
  designator, so the copy cannot overwrite the original's contents (see
  [Persistent RAM](#persistent-ram)). Press **Esc** (or pick another tool)
  to cancel a pending paste. Copy selecting a single subunit copies its whole
  package. The clipboard lasts for the session (it survives New/Open) and is not
  the operating-system clipboard.

Move, rotate, delete, and paste each apply as a single undo step.

The **properties panel** appears when exactly one object is selected. For a
component it shows the editable type/override sheet; for a single wire or bus (or
one of its segments) it shows a sheet describing the conductor's endpoints, plus —
for a bus — the editable **name** field (see *Buses* below).

---

## 6. Wiring

Wires are single-bit nets, drawn as thin black lines.

- Activate the **Wire** tool (its toolbar button, or press **`w`**). The cursor
  becomes the **wire cursor** — a thin black diagonal, like a wire, interrupted at
  its middle by a small open dot marking the exact point you are drawing to.
  Click a **source pin**,
  then a **destination pin**. As you move the cursor a rubber-band preview shows
  the proposed **Manhattan route**, which avoids passing under component bodies,
  avoids lying on top of existing wires and buses, prefers few corners, and meets
  each pin **head-on** — running straight out of the pin along the direction it
  faces, rather than arriving sideways across the part's edge; the route's corners
  become editable bend points. Wires may **cross** (meet at a single point) but
  never run on top of one another, so a busy area pushes more routes onto a
  straight (direct) line. If no clean route is found, the preview
  falls back to that straight line. After a wire is placed the tool returns to
  Select.
- **Steering the route (locked waypoints):** while drawing, **click on empty
  canvas** to lock a corner at that grid point. The auto-router restarts from
  there and proposes the rest of the route as you keep moving, so you can shape a
  wire instead of taking one suggestion whole. Place as many as you like.
  **Backspace** removes the most recent one; **Esc** cancels the whole wire. Once
  the wire is finished the locked corners are just **ordinary bend points** — drag
  or delete them like any other. A wire is completed only by clicking a **real
  target** (a pin or an existing wire/bus segment); an empty-canvas click always
  adds a waypoint.
- **Hotspots:** some places start a conductor for you without switching tools
  first. In Select mode, hovering one shows the cursor of the tool it would arm,
  and clicking it begins that conductor there; it does **not** select what is
  underneath. There are two:
  - a **pin** — hovering shows the wire cursor, clicking starts a wire from it;
  - a **dangling end** (the small red square on an unconnected end, left by
    deleting a part or by a [sub-design's interface
    changing](#12-sub-designs-and-ports)) — hovering shows the wire cursor for a
    wire's end and the bus cursor for a bus's, and clicking **continues that
    conductor**: the old and new conductors become one continuous conductor, with
    no junction dot, and **the red square disappears** — the end is no longer
    dangling, so it is no longer marked (see *Joining a dangling end* below). A
    bus continued this way keeps its width, so its ends always match.

  To select the wire or bus instead, click any of its segments away from the end.
- **Bends:** in Select mode, **drag a wire segment** to insert a bend point at the
  nearest grid intersection and drag it; **drag an existing bend** to move it;
  **right-click a bend** → "Delete bend point" to remove it and merge the segments.
  Bend points that don't actually bend are tidied up automatically: a bend dragged
  back onto the straight line through its neighbours is removed, dragging a segment
  and releasing it still-straight adds no bend, and any straight-line corners
  (including locked waypoints) are dropped when the wire is completed. Buses behave
  the same way.
- **Branching:** with the Wire tool active, clicking an existing wire segment
  starts a new branch from that point (an electrical junction, shown as a black
  dot). A single pin may also drive several wires (fan-out).
- **Joining a dangling end:** starting or ending a wire **on an existing dangling
  end** (the small red square left when, say, a component was deleted) joins the
  two wires into one continuous wire — no junction dot appears and the red square
  goes away. Buses of the **same width** join the same way. Buses of **different
  widths** can join too, but through a junction that carries a chosen bit
  alignment (see *Joining buses of different widths* under [Buses](#7-buses)).
  (Ending a wire on a dangling **bus** end still taps a single bit instead.)
- **Right-click a wire** for **Delete segment** (just the leg under the cursor) and
  **Delete wire** (the whole conductor).
- **Moving a junction:** in Select mode, **drag a junction dot** to a new grid
  intersection. Because a junction is one shared connection point, every wire and
  bus that meets there follows it and the branch stays connected — the move
  changes only the layout, never the wiring.
- A wire with one dangling end is allowed (e.g. after deleting a component); a wire
  with no connected ends is removed automatically.

Connectivity is by pins and junctions, not pixels — the saved design records the
set of electrical nets independently of geometry.

---

## 7. Buses

Buses carry N independent single-bit signals and are drawn as thick blue lines
with a `/N` width annotation.

- Use the **Bus** tool (its toolbar button, or press **`b`**). The cursor becomes
  the **bus cursor**: the wire cursor's counterpart, drawn thick and blue the way
  a bus itself is, with the same open dot marking the point you are drawing to. So
  the two cursors tell you which kind of conductor you are about to draw without
  looking away from the canvas. Drawing, bends, branching, and **locked waypoints**
  (click empty canvas to lock a corner) work just like wires.
  A bus is completed by clicking a pin group, an existing bus/wire, or a component
  body — **not** by clicking empty space, which adds a waypoint. (A bus may still
  *start* in empty space.)
- **Right-click a bus** for: **Delete segment** (just the leg under the cursor),
  **Set width…**, **Edit bit names…**, and **Delete bus**. (With one bus segment
  selected you can also press `+` / `-` to change the bus's width.)
- **Snap-connect to a pin group:** the editor connects a bus to a **pin group** —
  a set of related pins (e.g. the 8 `D` inputs of a `74574`, or the 8 bits of an
  8-wide port, indicator, or hex display) — wiring each bus bit to the corresponding pin in declared
  bit order, so you don't wire bits one at a time. A bus connects when the group has
  a run of unconnected pins at least as long as the bus is wide (so a bus may be
  *narrower* than the group — see *Filling part of a group* below).
  - With the **Bus** tool active, move the cursor **near a group's pins** — you do
    **not** need to click on the part body. A large **curly brace** appears,
    enclosing the group and opening toward its pins, with the bus running to the
    brace's **point** (the connection point). Click while the brace is showing to
    start or finish the bus there. The same works at both ends. Just as a wire
    meets a pin head-on, the bus runs **straight into the brace's point along the
    direction the brace faces**, so it never arrives sideways across the brace's
    two curves.
  - **A fresh bus takes its width from the group you start on.** Before you place
    the first end a new bus has no fixed width, so the brace appears for a group
    of **any** width — start on a 4-bit group (e.g. a `74157` input) and the bus
    becomes 4 bits wide. Once the first end is placed the width is fixed; the
    **other** end then snaps to any group with a free block of that width. Starting
    the bus by clicking the **part body** takes the width the same way, whenever
    that click connects to a group without asking (see below).
  - **Filling part of a group (narrower buses):** a bus narrower than a group can
    connect to a contiguous block of the group's still-unconnected pins, provided
    that many pins are free in a row. The bus packs into the **lowest** free pins,
    so two 4-bit buses fill one 8-pin group: the first takes the top four pins, the
    second the bottom four. The brace previews exactly which pins the bus will
    claim. Once some pins are taken, a bus that no longer fits is refused — e.g. an
    8-bit bus won't connect to an 8-pin group after a 4-bit bus has claimed half.
  - If several groups are in range (e.g. the 574's `D` inputs and `Q` outputs) the
    brace snaps to the group **nearest the cursor**.
  - **Clicking the part body** still works too, and you need not be near the group's
    pins. If exactly one group can accept the bus, the connection is settled **as
    you click**: the brace appears at once and the bus is anchored at its point, so
    what you drag out is what you get. If **several** groups could accept it, you
    are asked which one when the bus is finished — until you choose, the bus simply
    follows the cursor. If **none** can, the end is left unconnected where you
    clicked.
  - **Joining buses of different widths:** you can connect a narrower bus to a
    wider one — either by ending it on the wider bus's dangling end or by branching
    it onto the wider bus (a T-junction). Because the widths differ the two buses
    stay separate conductors joined at a junction dot (they don't merge into one).
    A small dialog asks **which bit of the wider bus lines up with bit 0 of the
    narrower bus**; from there the narrower bus's bits map to a contiguous run of
    the wider bus's bits (bit 0 → the chosen bit, bit 1 → the next, and so on). Only
    alignments that fit are offered, and the wider bus's remaining bits are left
    untouched at that point. Equal-width joins need no dialog and line up bit-for-bit.
  - A **connected** bus end is always drawn with its curly brace; a **red square**
    marks an end that is still **dangling** (unconnected). The brace tracks the part
    if you move or rotate it.
- **Name:** select a single bus — or one of its segments — and type into the
  **name** field in the properties panel. The name is a cosmetic label (it does not
  affect connectivity, width, bit alignment, or simulation) shown wherever the bus
  is named to you. Naming applies to the **whole bus**: when what looks like one bus
  is really several equal-width segments joined end-to-end at junction dots, naming
  any one segment names them all at once, and clearing the name (blank field) clears
  the whole group. Propagation stops where the width changes — a narrower bus joined
  to a wider one is a different signal and keeps its own name.
- **Bit names:** a bus may carry a name per bit; snap-connecting to a named pin
  group adopts those names (bit position, not name, determines connectivity).
- **Breakout:** you can tap a single bit out of a bus and route it as an ordinary
  wire; the tapped wire is electrically part of that bus bit's net. This works in
  either direction — click a bus first to start the wire there, or draw a wire from
  a pin and click onto a bus to finish it there. Either way a small dialog lets you
  choose which bit to tap. (A wire you draw *to* a bus keeps the route you drew; one
  *started* from a bus runs straight to its destination.)

---

## 8. Per-instance overrides

Select a single component to view its type data in the properties panel. The
read-only fields show the part's type (its display name), size, and pin count;
editable fields let you override numeric values — such as propagation delays, or a
built-in's declared properties (e.g. a clock's `period`) — **for that instance
only**. Overrides do not affect other instances or the underlying YAML, and are
saved with the design.

**Typing a value.** A value may be written as an ordinary decimal (`100`, `2.5`,
`0.5`) or as a **fraction** (`1/3`, `2/7`, and spaces around the slash are fine).
The fraction is just a way of writing the number — what gets stored is the
quotient — but it lets you enter an exact ratio that has no tidy decimal, which
is mostly what you want for a [slow clock speed](#11-built-in-components). The
field shows a stored value back in whichever form is shorter, so something you
typed as `1/3` still reads `1/3`, while `0.5` stays `0.5`.

Some values have a **minimum** (the field's tooltip names it when they do), and a
few have obvious ones anyway — a propagation delay may be zero but not negative.
If you type something the field cannot read, or a value below its minimum, the
edit is **rejected**: the field puts back what it was showing and nothing is
stored. Nothing is silently rounded or half-accepted.

Press the **↺** button beside a field to clear the override and go back to the
type's default; typing the default value clears it too.

A placed **memory device** additionally shows a **Memory** section for its file
binding — a ROM's content file, a RAM's save file and load-at-start setting — also
per instance; see
[Memory files in the properties panel](#memory-files-in-the-properties-panel).

The panel also has an editable **designator** field — the `U`/`A` number drawn on
the canvas. You may set it to any text, with no restrictions: it need not follow
the `U`/`A` numbering and may even duplicate another component's designator. The
designator is only a label; the editor identifies each component internally by a
fixed, hidden identity, so renaming or duplicating it never changes wiring,
connectivity, or the netlist. Clear the field to restore the default (the original
auto-assigned number). Edits are undoable. (Text notes have no designator, so the
field is absent for them.)

---

## 9. Refreshing type data

When you place a part, the editor copies the type's data (pins, delays, behavior)
into the instance and keeps that copy with the design forever (so opening an old
design always reproduces the parts it was built with). If you later edit a
component definition, existing instances keep their old copy.

The **File ▸ Refresh Types** menu item re-copies type data from the **currently
loaded** component library into every placed instance whose type still exists —
74-series parts from the library, built-ins from the app's registry. For each
refreshed instance it preserves position, rotation, reference designator, wiring
(with the one exception below), your per-instance overrides, and a memory device's
file binding — its ROM content file, or its RAM save file and load-at-start setting,
which are per instance (see [Persistent RAM](#persistent-ram)); an override that no
longer matches any delay or property in the new definition is dropped.

If the new definition **no longer has a pin** that a wire or bus was using — you
renamed or removed it — that connection is **dropped**, and each drop is reported in
the message tray naming the component and the pin. The refresh still happens: a wire
whose pin vanished stays on the sheet with its end left **dangling** at the point it
last attached to (shown with the usual dangling-end marker, see
[Wiring](#6-wiring)), so you can drag it onto the renamed pin instead of drawing it
again. A bus group connection goes **whole** rather than bit-by-bit (dropping only
some bits would silently change what the bus carries), leaving the bus itself in
place. Nothing is unwired silently — if the tray says nothing was dropped, nothing
was.

An instance is **skipped** (left unchanged, reported once per type) only when its
**render type** changed, which leaves nothing to carry over.

Refresh is one undo step — undo restores dropped connections along with the old type
data — and is disabled while simulating.

Refresh also **rescans the current project's `components/` folder** first, so a
project-local part you added or edited on disk goes live without a restart. To pick
up edits to a **shared** library YAML file, though, you must first **restart the
server and reload the page**; then use Refresh to push the new definitions into an
existing design.

---

## 10. Projects and files

### Projects

A **project is a folder** — the folder that collects one circuit's designs:
top-level designs, peer sheets, embeddable children, `.tv` test-vector files,
and generated outputs, all directly at the folder's root, plus a reserved
`components/` subfolder holding the component types (GAL parts and memory
devices) you author in that project. Any folder works as a project; no special
file is required, so your existing design folders are already projects. Exactly
one project is **current** at a time, shown in the top bar, and every design
belongs to the project whose folder it lives in.

A project may carry an optional **manifest** — a `<name>-manifest.json` file at
its root recording a display name and the project's **main design** (the file
Open Project opens directly). New Project writes one for you; recognition is by
the `*-manifest.json` name pattern, so renaming the folder outside the app never
orphans it. A project without a manifest is fully functional — its display name
is just the folder name. Manifests never appear in design listings, and a design
cannot be saved under a name matching the pattern.

- **New Project…** — prompts for a location (starting at the designs root,
  `~/Documents/retrosim`) and a project name, creates the folder and its
  manifest, and enters it with a fresh empty design named after the project —
  so the first Save prefills `<project>.json`. The **first design saved** into a
  project is recorded in the manifest as its main design.
- **Open Project…** — pick **a folder, a manifest file, or a design file**; each
  resolves to its containing folder as the project (KiCad users: opening "the
  project file" works). If the manifest names a main design it opens
  immediately; if the project holds designs but names no main one, you're shown
  the open-design dialog rooted at the project — cancelling it cancels the whole
  action, changing nothing. Opening an **empty** project — one you created but
  quit before saving any design into — shows no dialog at all: it simply becomes
  current with a fresh empty design named after it, just as New Project leaves
  it.
- **Duplicate Project…** — copies the **entire current project folder** to a new
  location chosen through the New Project prompt (the manifest is renamed and
  its display name updated), then makes the copy current. This is how you fork a
  project. If any design in the copy references a data file by **absolute path**
  (a ROM content or RAM save file outside the project), a message warns that the
  file is still **shared with the original** — a shared RAM save file would be
  overwritten by running the duplicate. A failure mid-copy leaves the partial
  destination for manual cleanup.
- **Import Block…** — copies a design from **another** project into the current
  one, together with everything it depends on. See below.

**Boundary rules — strict for designs, loose for data.** Design-file references
stay inside the project: an embedded sub-design must be a file in the current
project (the ADD dialog refuses one outside it), off-sheet targets are bare
same-folder filenames as before, and Save/Save As are confined to the project.
**Data files are exempt**: ROM content and RAM save files may live anywhere on
disk. A ROM/RAM path *inside* the project is stored in the saved design as a
relative path (so a duplicated project uses its own copy); a path outside stays
absolute (and triggers the Duplicate warning above). An old design whose
sub-design reference points outside the project still loads, renders, and
simulates — the condition is reported once in the message tray — but *new*
outside-project references are refused.

To move a design into a different project, move the file with your file manager
(and any children/`.tv` siblings it needs); the app deliberately has no
cross-project save.

### Importing a block from another project

A sub-design is referenced by its path inside the project that defines it, so a
block you built in one project cannot be embedded in another. **File ▸ Import
Block…** is how you reuse one: pick a design in another project's folder, and
the app copies it here along with its **dependency closure** —

- every design it embeds as a sub-design, following the chain all the way down;
- every peer sheet it reaches through an off-sheet connector, likewise;
- the source project's `components/` types (GAL parts, memory devices) used by
  any of those designs — shared-library parts like the 74-series are not
  copied, since they are available in every project already;
- every ROM content or RAM save file referenced by a **relative** path, copied
  to the same relative location so the reference still resolves.

The import **never overwrites**. If any file it would write already exists, or
an imported component type's id is already in this project or the shared
library, the whole import is refused and every collision is listed in the
message tray — nothing is copied. Rename or remove what collides and try again.
It is also refused if the block or one of its children is not directly in the
source project's folder (a design in a subfolder, or an old outside-project
reference): those references cannot be copied without rewriting them.

**Import copies files — it does not place anything on the canvas.** Nothing
appears to happen beyond a line in the message tray naming what was copied;
your design, and the current project, are untouched. To *use* the block, drop
the **ADD** tile on the canvas and pick the design you just imported (see
[Sub-designs and ports](#12-sub-designs-and-ports)) — the import is what makes
it eligible, since ADD only accepts designs inside the current project.
Imported **component types** need no such step: they appear as palette tiles as
soon as the import finishes.

Two things worth knowing. An **absolute** data path is reported, not copied —
that file stays shared with the source project, exactly as Duplicate Project
warns. And an import is a **copy, not a link**: fixing a bug in the original
later does not reach the copy you imported.

### File operations

- **New** — start a fresh empty design in the current project. You're warned
  first if the current design has unsaved changes. (No keyboard shortcut —
  browsers reserve `Ctrl/Cmd+N`.)
- **Open** (`Ctrl/Cmd+O`) — browse the server's filesystem (a dialog backed by the server, not the
  browser's native picker) and open a design. You're warned about unsaved changes.
  The opened design's containing folder becomes the current project.
  The dialog opens in the folder you last viewed in any file dialog — remembered
  across sessions — so you don't re-navigate every time. (If that folder no longer
  exists, it falls back to the designs root.) The ROM-content and test-vector
  pickers share the same memory.
- **Save** (`Ctrl/Cmd+S`) — the first save prompts for a filename (pre-filled with the design
  name) with the dialog rooted at the project folder, so it effectively asks
  only for a **name**; later saves overwrite the same file silently. Saving
  under a different file name renames the design to that file's base name. A
  location outside the project, or a name matching `*-manifest.json`, is
  rejected with a message and the dialog stays open.
- **Save As** (`Shift+Ctrl/Cmd+S`) — save under a new name at any time, within
  the current project (same rejections as Save; to fork a whole project use
  **Duplicate Project…**).
- **Export…** — write the design to a foreign netlist format. A small dialog
  picks the format — **NDL** (`.ndl`), a plain-text pinout/package/circuit
  netlist language, is currently the only one — then the usual save dialog picks
  the file. Export reads the **live** design (unsaved edits included) and never
  modifies it; hierarchical designs are flattened first, exactly as Run does.
  Each part's `physical:` YAML metadata (when present) supplies physical pin
  numbers, power pins, and no-connects — a synthetic **POWER** package carries
  the rails — and the design's ports become a connector package (`J1`). Built-ins
  with no physical package (clocks, switches, indicators, hex displays, pulls,
  resets, transmission gates, relays) are recorded as comment lines so no connectivity
  is silently dropped. Output is deterministic: exporting the same design twice
  gives byte-identical text, so exports diff cleanly. Unavailable while a
  simulation runs.

Designs are JSON files. The designs root `~/Documents/retrosim`
(`%USERPROFILE%\Documents\retrosim` on Windows) is the default home for project
folders — the New Project prompt starts there — but a project can live anywhere
you can navigate to. The unsaved-changes indicator (an asterisk by the design
name) tells you when there is work to save. Saving is allowed even while
simulating.

### Design notes

A schematic records what a circuit **is**; nothing in it records **why**. Every
design can therefore carry free-form **notes** — plain text, saved inside the
design file itself, for the reasoning a drawing cannot hold: which choices are
provisional, why a signal is inverted here and not there, what the next change
should be.

**View ▸ Notes** opens a **Notes** tab in the bottom panel area
([§13](#the-bottom-panel-area)), which behaves like every other tab there — the
same open/reveal/close menu rule, the same shared height and divider, and it
keeps its contents while hidden behind another tab. Type straight into it; there
is no separate edit or preview mode and no formatting. What you type is exactly
what the file holds and exactly what the next reader sees.

The pane's header always says **whose** notes you are reading — `Notes for
cpu-decode` for the design you have open, and the component's designator for
anything else (see [Reading a component's notes](#reading-a-components-notes)
below). It is stated in every case on purpose: a label that showed up only
sometimes would leave you guessing the rest of the time.

Three things are worth knowing:

- **Notes count as unsaved work.** Typing sets the design's modified marker (the
  `*` by the design name), so notes are covered by the ordinary Save prompt and
  by the warning when you leave the page. They are written into the design file
  on the next **Save** — there is no separate notes file to manage.
- **Notes are not on the undo stack.** `Ctrl/Cmd+Z` with the caret in the notes
  area is ordinary text undo; on the canvas it still undoes your last schematic
  edit. The two never interfere, so an undo aimed at a typo can't remove a wire,
  and an undo aimed at a wire can't rewrite your prose.
- **Notes belong to the sheet.** Each design file has its own — a sub-design
  carries its own notes, and a parent sheet's notes do not gather its children's.
  (You can read a child's notes from the parent without descending; see below.)
  Opening another design (including stepping into or back out of a sub-design)
  leaves the Notes tab open and simply shows the new design's notes.

While a simulation is running the notes area is greyed and read-only, like
everything else about the design; the tab stays open and the text stays readable.

Design notes are distinct from the **text note** built-in
([§11](#text-notes)), which is an annotation you place *on* the schematic at a
particular spot. Use a text note to label a corner of the drawing; use design
notes for prose about the design as a whole.

**Custom GAL parts carry their own notes** in the same way — on the **Notes** tab
of the part dialog, saved in the part's YAML file. See
[Creating a custom GAL part](#creating-a-custom-gal-part-22v10).

### Reading a component's notes

The chips that carry notes of their own are the two kinds that are designs in
their own right: a **GAL part**, whose notes live in its definition file, and a
**sub-design instance**, whose notes live in the child design. You can read
either without leaving the sheet you are on:

**Right-click the chip and choose "View notes".** Its notes appear in the Notes
tab — opening it if it was closed, bringing it forward if it was behind another
tab — with the header now naming the chip: `Notes for U7 — ADDRDEC`, or
`Notes for X2 — alu.dsn` for a sub-design.

- **What you see there is read-only** — the pane says so beside the title, and
  the text is greyed. You are reading someone else's file, and the Notes tab
  only ever *edits* the design you have open. To change what it shows, edit a
  GAL part's notes on the **Notes** tab of its [part
  dialog](#editing-a-custom-gal-part), or a sub-design's by opening that sheet
  and typing in its own Notes tab.
- **Any GAL part offers the item**, whether you authored it in this project or
  it came from the shared library — reading a definition is harmless, which is
  why this reaches further than **Edit part definition…** does.
- **A part with no notes still offers the item**, and the pane tells you so
  (`U7 — ADDRDEC has no notes.`) rather than leaving you to wonder whether the
  menu was hiding something.
- **A GAL part's notes stay current.** Edit the part in its dialog while its
  notes are on screen and the pane follows the change. A **sub-design's** notes
  are a snapshot taken when you chose the item — that file is not open in the
  editor, so if you change it elsewhere, choose **View notes** again to re-read
  it.
- **To get back to your own notes**, choose **View ▸ Notes**. That item always
  means "this design's notes", whatever the pane was showing. Opening another
  design does the same thing: the borrowed notes are dropped along with the
  sheet whose chip named them, and deleting the chip you were reading about
  returns the pane to your design's notes as well.

---

## 11. Built-in components

Built-in objects live in the lower palette region. Once placed they behave like
ordinary component instances (selectable, movable, rotatable, deletable, wireable)
and are designated `A-1`, `A-2`, …. Their behavior is defined by the app, not by
YAML. (The **text note** is the exception: it is a pure annotation with no pins,
no behavior, and no designator — see below.)

| Object | Pins | Behavior |
|---|---|---|
| **State indicator** | one input (`IN`, bottom) | Display only — drives nothing. Shows the value of the connected net (0 / 1 / U / Z); a gray "?" bubble when undriven or at rest. Use it to watch a signal during a run; when the run stops it goes back to "?" — a run's values are not kept on screen afterwards. |
| **Pull-up** | one output (`OUT`, bottom) | A **weak** driver of logic **1**: sets the net to 1 only when no enabled strong driver is present; any strong driver overrides it silently. |
| **Pull-down** | one output (`OUT`, top) | A **weak** driver of logic **0**, symmetric to the pull-up. A pull-up and pull-down on the same net with no strong driver is a conflict. |
| **Clock** | one output (`OUT`, right) | A square wave, 50% duty cycle: low from t = 0 with the first rising edge half a period in. Properties: `period` (ns, default 100, minimum 2) and `speed` (Hz, default 1). A design with a clock is *sequential* and runs continuously; see [Simulation](#13-simulation). To watch it tick over by eye, set `speed` below 1 — see **[Slowing a clock down](#slowing-a-clock-down)** below. |
| **Power-on reset** | two outputs (`R` active-high, `/R` active-low, right) | Asserts reset (`R`=1, `/R`=0) for the first `cycles` clock periods of a run, then releases (inverse afterward). Property: `cycles` (default 3). |
| **Input switch** | one output (`OUT`, right) | A user-set logic source with two states, **1** and **0**, drawn like the state indicator — a round value bubble (white **1** / black **0**) — with a small arrow toward its output pin. A **strong** driver: it overrides pull-ups/pull-downs on its net. The state saved with the design is its **setting** — the position every run starts from (a new switch starts at **0**), changed in the properties panel while editing. **Clicking it during a simulation** toggles **0 ↔ 1** for that run only: it does not change the setting, does not modify the design, and is undone when the run stops. |
| **State indicator (8-wide)** | eight inputs (`D0`–`D7`, left) | An 8-bit display, drawn as an LED **bar-graph** (eight stripes). Display only — drives nothing. The eight pins form one pin group, so an 8-wide bus snap-connects to all bits at once (see [Buses](#7-buses)); each stripe shows its bit's value (white **1** / black **0** / gray **?**) during a run, and all eight go gray when it stops. |
| **Hex display (2-digit)** | eight inputs (`D0`–`D7`, left) | An 8-bit display, drawn as two **seven-segment digits**. Display only — drives nothing, and holds nothing: it decodes whatever its inputs read *right now*. The high nibble (`D7`–`D4`) is the left digit, the low nibble (`D3`–`D0`) the right, so the byte reads the way you would write it; `D0` is the least significant bit. Digits show `0`–`9` and `A`, `b`, `C`, `d`, `E`, `F` (the letters use the lower-case forms where the upper-case one would look like a digit). The eight pins form one pin group, so an 8-wide bus snap-connects to all bits at once (see [Buses](#7-buses)). A digit whose four bits are not all a clean 0 or 1 shows a **gray `8`** instead of a character — the same "value unknown" gray the state indicator uses — and so does the whole display when no simulation is running. |
| **Port / off-sheet connector (multi-bit)** | N pins (`P0`–`P(N-1)`, left) | A multi-bit interface port. When you drop it, a dialog asks for its **bit width** (2–16); that width is fixed for the life of the instance (to change it, delete and re-place). It is drawn as N narrow pentagons — one roughly aligned with each pin, each pointing off-sheet away from the pins. The N pins form one pin group so a matching-width bus snap-connects to all bits at once (see [Buses](#7-buses)). Like the 1-wide [port](#12-sub-designs-and-ports) it is part of the design's interface (it contributes a pin **group** when the design is embedded), with a direction derived from its wiring; it does not yet join to same-label or cross-file ports. During a run each pentagon is its own click target, so you can [drive the bits by hand](#driving-a-port-by-hand) one at a time. |
| **Port / off-sheet connector** (1-bit) | one pin (flat back edge) | The pentagon "flag" that marks its net as part of the design's external interface for embedding. See [Sub-designs and ports](#12-sub-designs-and-ports). Drives nothing of its own — but while a simulation runs you can **click it to drive its net by hand**, which is how you exercise a design through its own edges; see [Driving a port by hand](#driving-a-port-by-hand). |
| **Transmission gate** | `A` (left), `B` (right), `EN` (top) | An ideal **bidirectional switch**: `A` and `B` are interchangeable contact terminals — neither is an input or an output, and drivers on either side may come and go. While `EN` reads **1** the two sides are electrically **joined** (they resolve as one net); while it reads **0** they are isolated. An `EN` of U (or Z) means the switch position is unknown: both sides are forced to **U**. Drives nothing, stores nothing, no properties; see the switch-element notes in [Simulation](#13-simulation). |
| **Relay (SPDT)** | `COIL` (top); contacts `NO` / `COM` / `NCC` (right, labeled on the canvas) | A changeover relay with an idealized logic-level coil (one pin — no second coil terminal, no coil current). Released (`COIL` = 0): `COM`–`NCC` joined, `NO` isolated. Energized (`COIL` = 1): `COM`–`NO` joined, `NCC` isolated. (The normally-closed terminal is `NCC`, not `NC`: the pin name `NC` is reserved for *no connect*, see [Pins the check ignores](#pins-the-check-ignores).) A U coil forces all three contact nets to **U**. Contacts follow the coil after the standard one-unit delay (no pick/drop time is modeled). For an SPST contact, leave the unused throw (`NO` or `NCC`) unwired. No moving contact arm is drawn — read the live state from wired indicators. |
| **Magic UART** | eight inputs (`D0`–`D7`, left, one pin group `DATA`); `CS/`, `CE/`, `CLK` (right) | A convenience character-output device — physically unrealistic, but handy for getting text out of a running design. Drawn as an IC-style box labeled **UART**. On each **rising edge of `CLK`**, and only while both `CS/` and `CE/` read **0**, it latches `D0`(LSB)…`D7`(MSB) and emits that byte as an **ASCII character** to the simulator's standard output — the **[Console panel](#console-output)** in the slow simulator, and real `stdout` in [generated C](#generating-a-standalone-c-simulator). It drives no nets and has no readback path. Emission is deliberately careful: if `CS/` or `CE/` is **1** (deselected) or uncertain (U/Z), nothing is emitted; any data bit that is not a clean **1** counts as **0**. The eight `DATA` pins form one pin group, so an 8-wide bus snap-connects to all of them at once (see [Buses](#7-buses)). No properties. |
| **Decoder (3-to-8, labeled)** | `E`, `/E`, `A2`, `A1`, `A0` (left, `A2`–`A0` one pin group `A`); `/Y0`–`/Y7` (right) | A 3-to-8 decoder that decodes like a **74138** and, unlike one, **names the state it has decoded** across the top of its body. It is enabled when `E` reads **1** *and* `/E` reads **0**; enabled, it drives the one output addressed by `A2`–`A0` (`A0` the least significant bit) **low** and the other seven high. Not enabled, all eight outputs are high. The three address pins form one pin group, so a 3-wide bus snap-connects to all of them at once (see [Buses](#7-buses)). No properties. See **[Labeled decoders](#labeled-decoders)** below for the readout. |
| **Text note** (`NOTE` tile) | none | A free-form text annotation — pure documentation, with no pins, no wiring, and no part in simulation. See **[Text notes](#text-notes)** below for how to type and edit one. |

You can override a built-in's properties per instance via the properties panel
(e.g. give one clock a different `period`). The input switch is set the same way:
select it and choose its state (`1` / `0`) in the properties panel.

**Interactive inputs.** The input switch is an *interactive input* — a built-in
you can change by hand **while a simulation is running**: click its body and the
simulation immediately re-evaluates from the new value (see
[Simulation](#13-simulation)). The click is not an edit. It sets the switch for
the duration of the run and leaves the design alone: the design stays unmodified
(nothing to save), and when you press Stop the switch snaps back to the setting
you gave it in the properties panel. So the settings you save *are* the starting
conditions — running a design and flipping switches to exercise it can never
rewrite them.

**Ports** are the other interactive input: a port that nothing inside the design
drives can be clicked during a run to drive its net, on the same terms — run-time
only, never saved, dropped at Stop. See
[Driving a port by hand](#driving-a-port-by-hand).

### Slowing a clock down

A clock has two properties, and they do different jobs:

- **`period`** is how long one cycle lasts in the *simulated* world, in
  nanoseconds. It is part of the circuit — it decides how much settling time the
  logic gets between edges, so changing it can change what the design does.
- **`speed`** is how fast that simulated world runs against *your* clock, in
  cycles per real second. It is purely how fast you watch; it changes nothing
  about the circuit's behavior.

So to slow a run down to something you can follow, change **`speed`**, not
`period`. A speed of **1/n** runs the clock at one cycle every **n real
seconds** — `1/2` for one every two seconds, `1/10` for one every ten. Type the
fraction straight into the field (see [Per-instance
overrides](#8-per-instance-overrides)); `1/3` is exact where `0.333` is only
close.

A slow clock pairs well with the **STEP** button and the pause toggle, which walk
a run one clock cycle at a time regardless of speed — see [Stepping and
pausing](#stepping-and-pausing). Use `speed` when you want to *watch* the design
run, and STEP when you want to *inspect* each cycle.

Speed is a wall-clock setting only: it has no effect in a test-vector run, and
none in a [generated C program](#generating-a-standalone-c-simulator), both of
which run as fast as they can. It is also what
[view mode](#coloring-every-wire-at-once) temporarily caps at 1 Hz while it is
on, for the same reason you would slow a clock down by hand.

The field will not accept a speed of **0** or less. There is nothing subtle
behind that — at zero the simulation advances no time at all, so the run would
sit there looking broken with nothing to say why.

### Labeled decoders

A **decoder** is the one built-in that both does real logic and reads its state
back to you in words. Its outputs behave exactly as a 74138's do, so you can wire
it as an ordinary decoder — one-hot chip selects, a state one-hot, an address
decode. What it adds is the band across the top of its body, which shows a short
name for whichever of the eight input values is currently selected.

Select the decoder and the properties panel shows a **Decode labels** section:
eight text fields, one per input value **0**–**7**. Type a name into each one you
care about. Each field holds at most **five characters** — the band is drawn in a
fixed-width font so five is what fits — and each edit is a separate undoable
change, saved with the design.

What the band shows:

- **The value's label**, while the decoder is enabled and `A2`–`A0` all read a
  clean 0 or 1. Labeling a state machine's decoder `RESET`, `FETCH`, `DECOD`, …
  turns it into a live state display.
- **The value's own digit** (`0`–`7`), when that value has no label set — so a
  decoder you have not labeled still tells you where it is.
- **Four dashes** (`----`), whenever there is nothing decoded to name: the
  decoder not enabled, any enable or address pin reading U or Z, and whenever no
  simulation is running. Like the indicators, it returns to the dashes the moment
  you press Stop.

The band is a pure readout of what the inputs say *right now* — it stores
nothing, so it can never show you a stale state.

Unlike most built-ins the decoder **draws its pin names**, since `E` and `/E`
would otherwise be impossible to tell apart. The names disappear when you zoom
far out, like any other pin name.

`examples/decoder.json` is a worked example: five switches into a decoder, eight
indicators off its outputs, and the eight states named.

### Text notes

A **text note** lets you annotate a schematic with free-form text. Place the
`NOTE` tile like any other built-in. It is purely decorative — it has no pins,
carries no signal, and is ignored by the netlist and the simulator — so it never
affects how a design behaves. At rest it shows just its text; a dotted blue box
appears around it only while it is selected or being edited.

A text note sits **at a place on the drawing**, which is what distinguishes it
from [design notes](#design-notes): use a text note to label a corner of the
schematic, and design notes for prose about the design as a whole.

- **Typing:** a note opens for editing the moment you place it, and you can
  re-open it any time by **double-clicking** it. While editing, a text box
  appears over the note where you can type, select text, and cut/copy/paste with
  the usual shortcuts.
- **Finishing:** press **Enter** (or click elsewhere) to commit the text;
  press **Esc** to commit and leave editing.
- **Line breaks:** press **Shift+Enter** to start a new line within the note.
- The box **grows to fit** what you type. Notes **rotate** with the rest of a
  selection (the text turns with the box), can be moved and deleted like anything
  else, and their text is saved with the design.

Notes carry no `A-` number and show no type label — only your text on the canvas.

---

## 12. Sub-designs and ports

A saved design can be **embedded** in a larger design as a single component (a
*sub-design*), letting you build a circuit hierarchically. The interface between
the two is defined by **ports**.

**Ports.** A port is a built-in object (lower palette region, the flag glyph)
that marks a net as part of the design's external interface. It is drawn as a
**pentagon**: the body carries the label, the flat back edge holds the
connection pin (facing into the sheet), and the apex points off-sheet. The apex
keeps its relationship to the pin as you rotate the part, while the label stays
upright. Place it like any built-in and wire its single connection point into
your circuit. A port is always **one bit**. Select a port to see its fields in the
properties panel:

- **label** — the signal name (editable). Within one design, **all ports with the
  same label are the same net**, so an interface signal can appear at several
  points on the sheet without a drawn wire between them. (A fresh port's label
  defaults to its `A-` designator, i.e. its own net until you name it.)
- **direction** — `in`, `out`, or `bidir`, **derived from the port's wiring**:
  `bidir` if its net touches a bidirectional/three-state pin (e.g. a RAM/ROM data
  line), else `out` if a plain output drives it, else `in`. A **pull-up or
  pull-down does not count as a driver** here — a pulled-up net with nothing else
  on it is an *input that idles high* (an active-low reset or enable), so such a
  port derives `in`, not `out`. A pull alongside a real driver changes nothing:
  the real driver decides, exactly as it does electrically. A definite `in`/`out`
  is shown **read-only** — it always agrees with the wiring. A derived **`bidir`**
  is genuinely ambiguous (the wiring can't distinguish a true bidirectional bus
  from a 3-state output used as a switchable driver), so in that case the panel
  offers an editable selector to **override** the direction to `in` or `out`
  (choose `bidir` again to clear the override). The override applies only while
  the derived value is bidir — if the wiring later becomes definite, the wiring
  wins. The effective direction drives the embedded block's pin layout, the
  [test-vector](#test-vectors) column binding, and whether — and how — you can
  [drive the port by hand](#driving-a-port-by-hand) during a simulation.
- **clock source** (optional) — a checkbox, shown only on a **1-wide port whose
  effective direction is `in`**, that marks this port as the net a
  [test-vector](#test-vectors) run should drive as a **clock**. Use it when the
  circuit under test is clocked from *outside* — a board whose clock arrives on
  an interface pin, rather than one carrying a clock-generator built-in. Ticking
  it makes the port's vector column a clock column (cells `0`/`1`/`C`) and makes
  the design **sequential** for vector runs, so rows run in order on persistent
  state. It changes nothing else: the port still drives nothing of its own, the
  netlist is untouched, and it has **no effect on the interactive simulator** —
  a marked port carries no waveform and no period, so pressing **RUN** on a
  design whose only clock is a marked port still gives you a combinational run,
  with nothing to pace and no cycle to step. (For a *paced* interactive run you
  still need a real clock generator — but you can always
  [clock the port by hand](#driving-a-port-by-hand) during a run, ticked or not,
  which is often what you want for stepping a design through its edges.) You may
  mark more than one port, and marked ports work alongside clock generators.
- **off-sheet target** (optional) — two fields, **target file** and **target
  label**, that turn the port into an *off-sheet connector*: its net continues
  to the port carrying that label in another sheet of the same circuit. The
  target file must be a design file **in the same folder** as this one — enter a
  bare filename, not a path (a value containing a folder separator is rejected).
  Leave the file blank for no target; clearing it removes an existing one. A port
  that has a target shows a small filled triangle at its apex. Off-sheet
  connectors join sibling sheets of one circuit *flatly* — unlike embedding a
  sub-design, neither sheet contains the other. (Multi-bit ports don't yet offer
  off-sheet targets.)

For a **multi-bit (bus) interface**, use the *Port / off-sheet connector
(multi-bit)* built-in instead — you choose its width (2–16) when you drop it, and
it presents its bits as a pin group (see the built-ins table in
[Built-in components](#11-built-in-components)).

A design's **interface** is the set of its ports: each distinct 1-wide-port label
contributes one one-bit interface pin, and each multi-bit port contributes a pin
**group** — each carrying its derived direction. A design with no ports has no
interface and cannot be embedded.

**Embedding a sub-design (ADD).** The **ADD** tile (the dashed `+` box at the end
of the lower palette) embeds a saved design. You do **not** need to have saved
the parent first — embedding never prompts to save. (In the saved file the child
is recorded by a path relative to the parent, but that path is computed when you
save; only *descending into* a child prompts for a save — see below — so there is
a file to come back to.)
Drop ADD on the canvas to open the *Add sub-component* dialog: choose a design
file (it must have ports), preview its interface, and pick how it should be drawn
— an **IC** rectangle (inputs left, outputs right) or a **connector** strip (all
pins along one edge). Confirm to place it. Sub-design instances are designated
`X1`, `X2`, … and are wired through their interface pins like any component.
The child must be a design **in the current project** — a file outside the
project folder is refused (see the boundary rules in
[Projects and files](#10-projects-and-files)). A design cannot embed itself,
and the dialog also refuses any choice that would
create an **embedding cycle** — a child that (directly or through its own
sub-designs) embeds the design you're editing.

The reference is **live**: the instance stores no copy of the child, so changes to
the child design appear in the parent the next time the parent is opened. If a
child file can't be found when the parent opens, its instance is drawn as a
red **broken-link** box naming the missing path, and the condition is reported in
the message tray — opening still succeeds.

When a child's **interface has changed** since the parent was last saved (ports
added, removed, or relabeled), the embedded block re-lays-out its pins on the
next open — and the parent's wires **and buses** to it are **automatically
re-routed** so they don't keep the routes they had to the old pin positions. Only
plain point-to-point conductors are re-routed; those carrying taps or junctions,
and wires to pins that no longer exist (left **dangling**, per the message tray),
are left for you to tidy. The message tray names each instance and counts what it
re-routed. Hand-tweaked routes elsewhere are never touched, and nothing about
this marks the design modified.

A **bus** snapped to a multi-bit port of the child is treated the same way, with
one extra step: because the curly brace is redrawn from the pins it connects to,
a changed interface moves the brace's point, so the bus's end is **moved back onto
it** — otherwise the bus would be left visibly detached from its own brace and
look disconnected when it is not. That happens whether or not a new route is
found; if none is, the bus keeps its old corners but still ends on the brace.

If instead that port has been renamed or removed, the bus's connection to the
block is dropped whole — never bit-by-bit, which would quietly change what the bus
is wired to — and the bus is left dangling at that end, with a line in the message
tray naming the group. Re-snap it to the renamed port to reconnect. (Renaming a
child's port is therefore a two-step change: rename it, then re-attach the
parent's wires and buses.)

**Moving between sheets.** **Double-click** a sub-design instance (or right-click
it and choose **Open sub-design**) to descend into the child design — it replaces
the editing canvas. A **← back** button appears in the top bar; click it to return
to the parent. Descending and going back are each treated as closing the current
design, so the usual unsaved-changes prompt applies — save or discard before the
canvas changes. A plain New or Open leaves the hierarchy and clears the back path.
To read a child's [design notes](#reading-a-components-notes) without descending
at all, right-click the instance and choose **View notes**.

To **follow an off-sheet connector**, double-click a port that has a target (or
right-click it and choose **Follow off-sheet connector**) — a plain click still
just selects it. This opens the target sheet the same way as descending, joining
the same **← back** path. Because the target names a file in this design's own
folder, following from a never-saved design first prompts you to save it (so the
name can be resolved and **back** has a sheet to return to).

**Simulating a hierarchical design.** Pressing **RUN** (or running
[test vectors](#test-vectors)) **flattens** the design first: each sub-design
instance is replaced, internally, by its child's contents — recursively, so
children may embed children. You don't see the flattening; the schematic stays
as drawn. Things to know:

- Reference designators in messages are **hierarchical**: a bus conflict inside
  the first instance of a child reports names like `X1/U3.1Y`, so you can tell
  *which* instance is involved. (Following the name: descend into the child and
  look at `U3`.)
- A child's built-ins come along **electrically**: its pull-ups, clocks, and
  power-on resets all participate. But a child's **input switches and
  indicators have no presence on the parent sheet** — you can't click a child's
  switch or read a child's indicator during a run. A switch buried in a child
  still *drives* its net at its saved position, which leads to:
- **Keep embeddable children free of test stimulus.** A child that carries its
  own switches wired to its input ports will fight the parent's drivers — both
  drive the net, and wherever they disagree you get a red bus conflict; where
  they agree, the child's switch silently pins the input. Before embedding a
  design, remove its test switches (its ports are how the parent drives it).
- An interface input the parent leaves **unconnected** floats — the child sees
  U, and anything that genuinely depends on it (an XOR, an undriven data input)
  shows **?** on indicators downstream. Tie unused inputs with a switch,
  pull-up, or pull-down.
- If a file in the hierarchy can't be loaded, or the embedding graph has a
  cycle, the run refuses with a message instead of starting.

---

## 13. Simulation

retrosim ships with a **slow ("debug") simulator** that runs in the browser
directly on the editing canvas.

- **RUN / STOP:** click **RUN** to start; the button becomes **STOP** and the state
  tray reads "simulating". A run continues until you click **STOP**. You can also
  start a run with **STEP**, which starts it *paused* at the very beginning — see
  [Stepping and pausing](#stepping-and-pausing).
- **Stop clears the run from the screen.** Everything a run put on the canvas goes
  away together the moment you stop: indicators return to **?**, switches you
  clicked revert to their saved settings, red conflict strokes clear, and a probe
  reading is dropped. The schematic looks exactly as it did before you pressed
  RUN. Nothing from a finished run lingers — so what you see can never be values
  from one set of inputs shown beside a different set of switch positions. **Read
  results while the run is still live:** step or pause it
  ([below](#stepping-and-pausing)), let a combinational design settle and
  read it at leisure (the run stays active and idle), or hold a test-vector run at
  a row (see [Holding a run to inspect it](#holding-a-run-to-inspect-it)).
- **Values:** every net carries one of four values — **0**, **1**, **U**
  (undefined), **Z** (high-impedance / no enabled driver). A component reading Z
  treats it as U. Logic is selectively pessimistic (e.g. `0 AND U = 0`,
  `1 OR U = 1`); all registers power up as U.
- **Timing:** a unit-delay model where 1 unit = 1 simulated nanosecond. Every
  component computes its outputs from the previous step's net values, and all nets
  update together — outputs respond exactly one unit after their inputs. (The slow
  simulator does not use the YAML propagation delays.)
- **Combinational designs** (no clock) run unpaced until the nets stop changing,
  display the result, and then **idle** — the run stays active but uses no CPU
  until you change an interactive input (e.g. click an [input switch](#11-built-in-components)),
  which makes the circuit re-settle. They no longer stop on their own. If a
  settling pass doesn't reach a stable state within 10,000 units (a likely
  oscillation) that is reported in the message tray and evaluation pauses; press
  STOP to end. Because an idle run is still a *live* run, a settled combinational
  design is the natural place to read results: take as long as you like, then STOP
  when you're done looking (STOP clears the display, as above).
- **Sequential designs** (at least one clock) run continuously, paced at
  `period × speed` simulated nanoseconds per real second, until you press STOP.
  They can also be walked one clock cycle at a time, from the very first cycle —
  see [Stepping and pausing](#stepping-and-pausing).
- **Conflicts:** when enabled drivers of a net disagree 0-vs-1, the net goes to U,
  every segment of that net turns **red** while the conflict lasts, and the message
  tray names the conflicting drivers. The simulation keeps running.
- **Switch elements** (the [transmission gate and relay](#11-built-in-components)):
  a **closed** contact makes the nets on its two sides **one net** for resolution —
  driver strength survives the contact (a weak pull-up seen through a closed relay
  contact still loses to a strong driver on the far side), chains of closed
  switches join transitively, and disagreeing drivers across a closed contact are
  an ordinary red-flagged bus conflict. A control (`EN`/`COIL`) reading **U**
  means the contact position is unknown: the nets on both sides are forced to U.
  Contact changes follow the control by the standard one unit. An **open** switch
  isolates its sides completely: an isolated net with no driver reads **Z** — the
  simulator never retains a value on an isolated node (**no charge storage**), so
  dynamic-latch and precharged-bus tricks won't work; add a pull-up or pull-down
  as a keeper where you need retention.
- A 74-series part whose YAML has no behavior block holds its outputs at U and is
  reported once when the run starts. The same goes for a GAL part with no logic
  yet, and for each output of a GAL part that has no equation: it reads U, and a
  message when the run starts names those outputs. (A behavior block holding only
  `;` comments counts as no behavior.)
- A design containing a GAL part with definition errors does not start at all —
  see [Parts with errors](#parts-with-errors).

While simulating, the design is **read-only** and the **selection is locked**:
placing, wiring, moving, rotating, deleting, overrides, paste, undo/redo, New,
Open, and changing the selection are all disabled. Pan, zoom, right-click
recenter, Save, and Save As remain available. Starting a run clears the current selection and the message
tray; stopping a run clears the message tray again. A click that would normally
select an item instead shows "Editor is locked while the simulator is running" in
the status bar and changes nothing (a click on empty canvas does nothing). There are
two exceptions: clicking an **interactive input** — an input switch, or a port
you can drive ([below](#driving-a-port-by-hand)) — which changes its value live
and re-evaluates the simulation; and clicking while
[probe mode](#probing-a-point) is active, which reads the clicked point's state
instead of reporting the lock. Neither changes the selection.

### Driving a port by hand

A design meant to be embedded has [ports](#12-sub-designs-and-ports) at its
edges, and nothing drives them until a parent design does. To exercise such a
design on its own you used to have to delete its ports, wire input switches to
the stubs, test, and then put the ports back — an edit to the very thing you
were testing.

Instead, **while a simulation is running, click a port to drive it.** No edit, no
switches, nothing to undo afterwards.

**Which ports you can drive.** Any port whose direction (which retrosim derives
from your wiring — see [§12](#12-sub-designs-and-ports)) is `in` or `bidir`, and
that has no off-sheet target. An **`out`** port is never drivable: its net is
already driven by something inside the design, so driving it too would just be a
conflict. A port carrying an off-sheet target isn't either — the sheet at the
other end may be driving it. Ports inside an embedded sub-design aren't
clickable; you drive the sheet you're looking at.

You can tell at a glance the moment a run starts: **every port you can drive
turns gray**, and every port you can't stays white.

**Clicking.** Each click advances the port's drive, and the flag body shows it in
the same colors an indicator uses:

| appearance | meaning |
|---|---|
| **gray** body | *undriven* — the port drives nothing (what it did before you clicked) |
| **black** body, white label | driving **0** |
| **white** body, black label | driving **1** |

How many states a click cycles through depends on the port's direction, because
"undriven" only means something useful on a bus:

- An **`in`** port **toggles 0 ↔ 1** — the first click drives it low, and after
  that every click flips it. Its net has no other driver (that's what makes it
  `in`), so there's nothing to hand the net back to.
- A **`bidir`** port cycles **undriven → 0 → 1 → undriven**. The extra step
  matters here: releasing the bus is a real thing to want, and it's how you let
  the circuit's own three-state drivers have it back while you watch.

If a port derives `bidir` but you think of it as an input, set its **direction
override** to `in` in the properties panel ([§12](#12-sub-designs-and-ports)) and
it takes the two-state toggle.

**Clocking by hand.** Reaching `1` always comes *from* `0`, never from undriven,
so every time a port goes to 1 it is a genuine rising edge. That means you can
**clock a design through a port**: click it repeatedly and each rising edge
advances the registers, one edge per two clicks on an `in` port. This is how you
single-step a board whose clock arrives from outside, without a clock generator
anywhere on the sheet.

**A driven port is a strong driver**, so it overrides a pull-up or pull-down on
the same net (that's the point — a port pulled high is an input idling high, and
you drive it low to assert it). Driving one *against* an enabled output is an
ordinary [bus conflict](#13-simulation): the net goes U and turns red. On a
multi-bit port, each pentagon is its own click target with its own bit's state.

**None of it touches your design.** A port's drive is run-time state only, like a
switch click during a run: it is never saved, never marks the design modified,
and is not undoable. **Every run starts with all ports undriven**, and Stop drops
the drives along with the indicator values, so you never see a port drive that
isn't backing the values shown beside it. Nothing rides along into a parent
design that embeds this sheet, and it has no effect on
[test vectors](#test-vectors) (which drive ports from their own stimulus — the
scripted version of the same idea) or on the
[generated C simulator](#generating-a-standalone-c-simulator), both of which use
the design exactly as you authored it.

One difference from a switch: while [probe mode](#probing-a-point) is active,
clicking a port **probes** it rather than driving it. A port draws its own
*drive*, which is not the same as its net's *value* — an undriven port on a bus
something else is driving shows gray while the net carries a real level — so a
port is exactly the sort of place you turn the probe on to read. Leave probe mode
and clicks go back to driving.

### Stepping and pausing

**STEP** sits permanently beside RUN, and means one thing wherever you press it:
**"paused, one clock cycle later."**

- **Not running?** STEP starts the simulation *paused at the very beginning* and
  advances it one cycle. This is the way to watch a design's
  [power-on reset](#11-built-in-components) happen: with the default 3-cycle
  reset, your first three clicks land inside the reset window and the fourth is
  the first cycle of real work. Pressing RUN instead would have flung all of that
  past in a fraction of a second.
- **Free-running?** STEP pauses it first, then advances one cycle. You never have
  to find Pause before stepping.
- **Already paused?** STEP advances one cycle.

Either way you end up paused, the state tray reads **"paused"**, and RUN reads
**STOP** — a stepped run is an ordinary live run in every other respect, so the
design is read-only and STOP ends it normally, including writing back any
[persistent RAM](#persistent-ram).

**What "one cycle" means.** STEP advances just past the **next rising edge of the
primary clock** (see below) and then keeps stepping until the circuit settles, so
each click shows you the stable state produced by one more clock rather than some
half-propagated moment in between. Settling stops early one unit before the next
scheduled edge of any clock — a step never swallows an edge — and a circuit that
won't settle gets the usual 10,000-unit oscillation report and stays paused.

**STEP is greyed out** when there is nothing to step: no design open, a
test-vector run being [held](#holding-a-run-to-inspect-it) (release it first), or
a design with no clock generator of its own. Hover it to see which. A design
whose only clock comes from an embedded [sub-design](#12-sub-designs-and-ports)
can't *start* with STEP, but becomes steppable once its run is going.

**Pause / Continue** (two bars / a triangle) appears beside STEP while a
sequential run is active. Pause freezes simulated time at a unit-step boundary,
exactly as STEP does but without advancing; **Continue** resumes wall-clock
pacing from exactly where you paused (the paused interval is never "caught up").

Clicking an **input switch** while paused still flips it immediately (the
switch redraws), but the new value reaches the circuit on the *next* step —
nothing advances until you STEP or Continue.

Combinational designs (no clock) have no cycle to step and no pacing to pause:
STEP is greyed out and no Pause button appears. They already settle and idle on
their own.

**The primary clock.** STEP needs to know which clock defines "a cycle".
The first clock generator placed in a design becomes its **primary clock**,
which is saved with the design. If you delete the primary, the role passes to
the lowest-numbered remaining clock (reported in the message tray). To pick a
different one, open **Edit ▸ Design Properties…** — a small dialog with a
selector over the design's clock generators; changing it is undoable. A design
saved before this feature exists simply uses its lowest-numbered clock until
you set one. With a single clock — the usual case — you never need to think
about any of this.

### Probing a point

Indicators only report the points you thought to instrument in advance, and
adding one means editing the design. The **probe** reads any visible point
without touching anything.

Whenever the schematic is showing live values — a simulation running or paused,
or a [held test-vector run](#holding-a-run-to-inspect-it) — a **Probe** button
appears in the top bar. Click it and the cursor becomes an arrow with a question
mark; click any point on the schematic and its logical state appears in the
properties panel on the right:

- a **pin** — its value, with its name and role from the part's type data;
- a **wire** or a **junction** — the value of the net it belongs to;
- a **bus** — every bit's value, listed most-significant first, plus the whole
  word in hexadecimal;
- a **component body** — a table of every pin of that instance and its value.

Values read `0`, `1`, `U` (undefined) or `Z` (high-impedance), the same four
states the simulator uses everywhere. A wire or bus whose net has a
[bus conflict](#13-simulation) also says so, which matters because a `U` on a
conflicted net means something quite different from an ordinary `U`.

The reading is **live**: it tracks the circuit as the simulation advances. During
a fast paced run the value will change faster than you can read it — that is
expected. The probe earns its keep while **paused** or stepping, on a
**settled** combinational design, and on a **held** vector run, which is where
you can study a state at leisure.

Notes:

- **One point at a time.** Clicking somewhere else moves the probe there;
  clicking empty canvas clears it.
- **Input switches are not probe targets.** Clicking a switch still toggles it,
  exactly as it does outside probe mode — a switch already draws its own state,
  and being able to change an input mid-inspection is more useful than reading
  back what you can already see. **Ports are the exception:** while probe mode is
  on, clicking a [drivable port](#driving-a-port-by-hand) reads it instead of
  driving it, because what a port draws is its own drive, not its net's value —
  an undriven port on a bus someone else is driving looks gray while the net
  carries a real level.
- **Leaving probe mode:** click **Probe** again, press **Esc**, or just stop the
  run (or release the hold). The tool returns to Select. Stopping the run also
  clears the reading — there is no simulation behind it any more — and the panel
  goes back to showing whatever is selected. Read the value before you stop.
- The probe changes nothing: it never edits, never marks the design modified, and
  is not saved. Probing an embedded sub-design shows its interface pins only —
  its internals are not on this sheet. Registers a part keeps internally but
  exposes on no pin (like the 74HC165's hidden shift stages) cannot be probed,
  because the probe reads nets.

### Coloring every wire at once

The probe reads **one** point in detail. **View mode** does the opposite: it
colors **every** wire and bus on the sheet at once, so you can read the state of
the whole design at a glance instead of a net at a time.

While a simulation with a clock is running, a **States** button appears in the
top bar beside `Probe`. Click it and every conductor takes its color from the
value it carries:

| Color | Meaning |
|---|---|
| **Gold** | logic `1` |
| **Black** | logic `0` |
| **Gray** | `U` (undefined) or `Z` (nothing driving it) |
| **Red** | a [bus conflict](#13-simulation) — as always, and it still wins over the color above |

A **bus** is colored by the agreement of its bits: gold when every bit is `1`,
black when every bit is `0`, and gray otherwise — which covers both "some bit is
undefined" and "the bits disagree". Everything that is not a conductor keeps its
usual appearance.

**The colors are a snapshot taken just before each rising clock edge** — the
values your registers actually see at the edge — and they **hold for the whole
cycle**. That is the point of the mode. The simulator settles in one-nanosecond
steps, so a live coloring would flicker through every intermediate gate delay and
show you nothing; freezing the pre-edge state gives you a full cycle to read it.
The picture updates once per cycle, and once per press of **STEP**.

The sample is taken on the design's **primary clock** — the same clock `STEP`
advances by, chosen under `Edit ▸ Design Properties…`. A design with no clock
generator has no edge to sample and offers no `States` button, just as it offers
no `STEP`.

**Turning it on slows the clock to 1 Hz.** The mode is meant to be read by eye,
which a clock ticking faster than about once a second defeats, so while view mode
is on every clock's `speed` is capped at one cycle per real second. If that
actually changed anything, the message tray says so, naming the clocks and the
speed they were running at. A clock already slower than 1 Hz is left where it is.
The cap is temporary and harmless in every sense that matters:

- it does **not** edit your design, mark it modified, or get saved;
- it lifts the moment you turn view mode off, or stop the run;
- it changes only how fast you *watch*, never `period` — so the circuit computes
  exactly what it would have computed at full speed. See [Slowing a clock
  down](#slowing-a-clock-down) for the difference between the two properties.

Notes:

- **View mode and probe mode are independent.** View mode only changes how
  conductors are drawn; it never changes what a click does. You can have both on
  at once — the whole sheet colored, and one point read out in detail. Turning
  either on leaves the other alone.
- **Leaving view mode:** click `States` again, or stop the run. `Esc` does not
  leave it (`Esc` still belongs to the probe and to gestures in progress).
  Stopping the run clears the colors along with everything else the run put on
  screen, so read them before you stop.
- A `0` wire is black, which is what a wire looks like normally — in a design
  sitting at all zeros the highlighted `States` button is your reminder the mode
  is on.
- View mode changes nothing about the design, is never saved, and has no effect
  on test-vector runs or a [generated C program](#generating-a-standalone-c-simulator).

### The bottom panel area

Four surfaces dock along the bottom of the canvas area — the **Console**, the
**Test Vectors** panel, the **Design Rules** report ([§14](#14-checking-a-design)),
and the **Notes** editor ([§10](#design-notes)) — and they share one region as
**tabs**. The schematic stays visible and fully usable above it.

- The area appears when you open the first tab and **disappears entirely** when
  you close the last one. There is never an empty tab strip.
- Only the **frontmost** tab's contents are shown. Click a tab to bring it
  forward; its **✕** closes it.
- **Tools ▸ Test Vectors…**, **View ▸ Console**, and **View ▸ Notes** do three
  things depending on where their tab is: **open** it if closed, **bring it
  forward** if it is open behind another one, and **close** it only if it is
  already frontmost. So a background tab is never closed by the menu item that
  would reveal it — the first invocation shows it, a second closes it. All three
  items show a check mark while their tab is open. **Tools ▸ Design Rule Check** is the exception: it is
  a command rather than a panel switch, so it always opens or reveals its report
  tab and never closes it — a check that hid its own results would be no use.
  It shows no check mark. Its **✕** closes it like any other tab.
- A tab you switch away from is **hidden, not discarded**. Your vector rows, run
  results, row selection, held run, console text, findings, and scroll position
  are all exactly as you left them when you come back.
- Drag the area's **top edge** (above the tab strip) to resize it. It starts at
  the bottom third; after that it stays where you put it, and switching tabs never
  resizes it. Neither the schematic nor the panel area can be dragged below a tenth
  of the canvas. The height lasts the session — reloading the page starts over
  with no tab open.
- If output arrives in a tab you are **not** looking at, a **dot** appears beside
  its label. Selecting the tab clears it. Nothing ever steals focus or switches
  tabs on you. In practice only the Console is ever marked — it is the one tab
  whose contents arrive on their own, while the other three fill only when you
  act on them.

Closing the tab is what "closing the panel" means: closing the Test Vectors tab
releases its held run and, if you have unsaved vectors, asks first. The Console,
Design Rules, and Notes tabs close without asking — none holds anything you can
lose. (Closing Notes discards nothing: the text is already in the design, and the
design's own unsaved-changes prompt covers it; if the tab was showing [another
component's notes](#reading-a-components-notes), reopening it returns to your
own.)

### Console output

The **[magic UART](#11-built-in-components)** built-in emits characters to the
**Console** — the slow simulator's standard-output surface, one tab of the
[bottom panel area](#the-bottom-panel-area). Open it from **View ▸ Console**. It
shows the interleaved characters emitted by every placed magic UART during a run.

The Console is meant to be opened *during* a run — you can leave it open, press
Run, and watch text appear. Output **accumulates whether or not you are looking
at it**: bytes arriving while the tab is hidden behind Test Vectors, or while it
is closed altogether, are all there when you open it, and a hidden tab that
receives output shows the unread dot. It scrolls and sticks to the newest output
unless you scroll up to read earlier lines. Characters are rendered as you'd
expect — printable ASCII verbatim, newline and tab literally, carriage return
ignored, and any other byte as a visible `\xNN` escape. **Clear** empties it, and
it is cleared automatically at the start of each Run. Its contents and open/closed
state are session-only — they are **not** saved with the design.

To try it: place a **UART**, wire an 8-bit value to `D0`–`D7` (a bus snaps to the
whole `DATA` group at once), hold `CS/` and `CE/` low, drive `CLK` from a clock
generator, press **RUN**, and open **View ▸ Console** — before or after starting
the run, it makes no difference to what you see. In the [generated C
simulator](#generating-a-standalone-c-simulator) the same bytes go to the
program's real standard output instead.

### Test vectors

Instead of toggling switches and reading indicators by hand, you can write a
**table of test vectors** — input patterns paired with the outputs you expect —
and have the simulator run and score them. Open it from **Tools ▸ Test
Vectors…**; it is one tab of the [bottom panel area](#the-bottom-panel-area). The
schematic stays visible above it, so you can pan and zoom to see which switches,
indicators, and ports the columns correspond to. The **✕** on its tab closes it.
Both combinational and clocked (sequential) designs are supported.

The panel is a small editor in its own right, and what it edits is a **test-vector
file** named after your design (`<design>.tv`, beside it in the project). Opening
the panel loads that file if it exists, so your vectors are where you left them;
**Save** writes straight back to it; and closing with unsaved changes asks first.
The panel's header shows the file name, with a `*` while there are unsaved
changes. See *[The panel's test-vector file](#the-panels-test-vector-file)* below.

**You can keep editing the design with the panel open.** Place, wire, move,
delete, undo, redo, edit properties, run the interactive simulator — none of it is
blocked. (Earlier versions locked the design while the panel was open; they no
longer do.) Two things follow from that, both automatic:

- **The columns follow the design.** Add an input switch and a column for it
  appears; delete an indicator and its column goes. Your other cells are kept —
  columns are matched by the component's internal designator, so **renaming a
  label never disturbs a cell**. A new column arrives at its default (`0`, or `1`
  for an active-low signal, and `X` for outputs). A note under the table says what
  was added or dropped, and the header's `*` appears, because the table now
  differs from the file on disk.
- **Editing the design clears displayed results.** Any change to the circuit drops
  the green/red pass/fail painting and releases a held run
  (*[Holding a run to inspect it](#holding-a-run-to-inspect-it)* below) — those
  results describe a circuit that no longer exists. Re-run to get fresh ones.

The one restriction that remains is that a **vector run and a live simulation
cannot overlap**: the panel's Run, Run to Row, and Capture are disabled while the
interactive simulator is running, and while a vector run is *held* the toolbar's
**RUN/STOP** button is the **STOP** that releases the hold rather than a way to
start a run.

The table's columns come from your design automatically:

- one **input** column per [input switch](#11-built-in-components), holding `0` or `1`;
- one **input** column per **clock source**, holding `0`, `1`, or `C`
  (sequential designs — see below). A clock source is either a **clock
  generator** built-in or an input **port marked "clock source"** in the
  properties panel (see [Sub-designs and ports](#12-sub-designs-and-ports)) —
  the table treats the two identically;
- your design's [ports](#12-sub-designs-and-ports) become columns according to
  their direction — an **input** port's cell drives its net (`0`/`1`), an
  **output** port's cell is checked like an indicator (`H`/`L`/`X`); a multi-bit
  port contributes one column per bit. A **bidirectional** port — a three-state
  bus, e.g. a net driven through `74244`-style buffers — becomes an **IO** column
  instead (see *Bidirectional bus columns* below). To bind it as a plain input or
  output column, set its direction override in the properties panel.
- one **output** column per [indicator or display](#11-built-in-components) — a
  single indicator is one column; an 8-wide indicator and a hex display each
  become eight columns `D0`…`D7` —
  holding the value you expect: **H** (logic 1), **L** (logic 0), or **X**
  (don't-test, i.e. ignore this output on this row).

The table has a single **header row** naming the columns, and it **stays put at
the top of the panel** while the vector rows scroll beneath it — so the hundredth
row of a long table still reads against its column names. Which kind a column is
shows in the tint of its name: output columns are pale blue, IO columns lavender,
input columns plain. (Pass/fail green and red are only ever painted on the cells
below, never on a column name, so a colour in the header is never a result.)

A design containing [sub-designs](#12-sub-designs-and-ports) runs **flattened**,
exactly as the interactive simulator does; the columns still come only from the
top sheet's own switches, clocks, indicators, and ports. One restriction: a
**clock source inside an embedded child** — a clock generator, or a port marked
as a clock source — can't be scripted by the table, so Run and Capture refuse
such a design with a message. Keep clocks on the sheet under test. A design
containing a GAL part with definition errors is refused too, with the same dialog
Run shows (see [Parts with errors](#parts-with-errors)).

**Combinational designs** (no clock source): each row is one **independent**
case — its inputs are applied, the circuit settles, and the outputs are compared.

**Sequential designs** (at least one clock source): the panel shows a notice
that rows run **in order** on one continuous simulation — registers keep their
state from each row to the next, so the table reads as a script. Each clock
source gets its own column:

- **`C`** (the default in a new row) applies **one full clock pulse**: the row's
  other inputs are applied and settled first, then the clock goes high and back
  low, and the outputs are checked after the pulse — so one row is one clock
  cycle.
- **`0` / `1`** hold the clock at that level for the whole row (useful for
  testing level-sensitive behavior). Raising a clock from `0` in one row to `1`
  in the next is itself a rising edge, so half-cycles can be scripted with
  level cells.

If the design contains a [power-on reset](#11-built-in-components), a **power-on
preamble** runs automatically before the first row: reset is held asserted while
the clock is pulsed for the reset's `cycles` property, then released — the same
power-up sequence the design sees in the interactive simulator. Registers still
power up as U, so circuits without a reset start undefined until something is
clocked in.

Build the table and use the buttons:

- **+ Row** adds a blank row; the **✕** at the end of a row deletes it.
- **Run** drives each row's inputs (in table order for a clocked design), lets
  the circuit settle, and compares the outputs to your expected values. Passing
  output cells turn **green**; a mismatch turns **red** and shows what the
  circuit actually produced (e.g. `got 1`). A summary line reads "N of M rows
  passed". A `U` or `Z` output never matches `H` or `L`. When the run finishes,
  the last row's state stays displayed on the schematic — see *Holding a run to
  inspect it* below.
- **Run to Row** runs the table **through the row you have selected** and stops
  there, leaving that row's state on the schematic.
- **Stop** releases a held run and clears the display. It is enabled only while
  a run is held.
- **Capture** fills in the expected-output cells of every row by running the
  table through the simulator (in order, for a clocked design) — a quick way to
  author a "golden" table from a circuit you believe is correct, which you can
  then edit. (It records whatever the circuit currently does, so eyeball the
  captured values; capturing a buggy circuit bakes in the bug.)
- **Save** writes the table back to the panel's own `.tv` file — no file browser,
  no "overwrite?" question, because the file has a name already. **Save As** picks
  a different name through the file browser and continues with *that* file.
  **Load** opens another `.tv` file and likewise continues with it. See below.

#### The panel's test-vector file

Your vectors live in a `.tv` file beside your design, and the panel edits one such
file at a time — the same way the main window edits one design.

- **Opening** the panel binds it to `<design>.tv` in your project. If that file is
  already there, it is loaded straight away, so closing and reopening the panel
  brings your vectors back. If it isn't, you start with one blank row and the name
  is still reserved: the first **Save** creates the file.
- **Saving** writes that file directly. **Save As** writes a different name (and
  the panel then edits *that* file), and **Load** switches to a file you pick.
  Loading matches the file's columns back to your switches, clocks, ports, and
  indicators by their internal designators, so renaming a label never breaks a
  saved file; if the design's columns have changed since the file was written, the
  mismatch is reported as a warning when you load — the rows that still line up
  are kept.
- The header reads e.g. `Test Vectors — cpu.tv`, with a trailing **`*`** once you
  have edited a cell, added, duplicated, or deleted a row, used **Capture**, or
  made a design change that added or dropped a column (the rows really did change
  shape, so the file no longer matches them). Switching a column between hex and
  bits, selecting a row, and running the table are not edits and leave the `*`
  alone.
- **Closing** the tab with a `*` showing asks **Save**, **Discard**, or
  **Cancel** — Cancel leaves the tab open exactly as it was. Loading over unsaved
  vectors asks the same question. Closing the browser tab with unsaved vectors gets
  the usual browser warning, even if the design itself is saved.

The panel binds to its file **once, when you open it** — switching tabs does not
rebind it, but a real close does. So if you save your design under a new name while
the panel is open, close and reopen the panel to pick up the new name.

**Opening a different design closes the panel.** The panel edits one design's
vectors, so anything that replaces the design under it — **File ▸ Open**, stepping
into or back out of a sub-design, **File ▸ New**, or switching projects — closes the
tab first, asking **Save** / **Discard** / **Cancel** if you have unsaved vectors
just as the tab's ✕ does. **Cancel** there abandons the whole thing: the design does
not change and the panel stays exactly as it was. Reopen the panel afterwards and it
binds to the new design's `.tv` and loads it. Your rows never follow you from one
design to another.

#### Holding a run to inspect it

The pass/fail table tells you *that* a row failed, but only about the outputs you
asserted. To see what the circuit was actually doing, stop the run at the row of
interest and look at the schematic.

Click a row's **number** (the leftmost cell) to select it — the row gets a blue
accent bar — then click **Run to Row**. The table runs from the beginning
**through** that row and stops, and the state it reached stays on the schematic:
indicators light up with their values and any net with a bus conflict is drawn
red, exactly as during a live simulation. The state tray at the bottom left reads
**"held"**. The summary line names where it stopped, e.g. "3 of 3 rows passed —
held at row 3 of 10". Rows past the hold point are not run and stay unmarked.

Two details worth knowing:

- A run always starts at **row 1** (including the power-on preamble, for a clocked
  design) and replays forward to the row you selected. There is no "run just this
  one row" — for a sequential design a single row in isolation wouldn't mean
  anything, since the state that row acts on comes from the rows before it.
- Plain **Run** is the same thing through the *last* row, so it holds too. Every
  run ends with its final state visible.

To release the hold, click **Stop** — either the one in the panel, or the main
toolbar's **RUN/STOP** button, which reads **STOP** while a run is held and goes
back to **RUN** once you release. The pass/fail results stay; only the schematic
display is cleared. A hold is also released automatically when you **edit any
cell**, add or delete a row, **Capture**, **Load** a file, **edit the design**, or
close the tab — once the table or the circuit changes, the state on screen no
longer matches it. Switching to the Console tab and back does *not* release it.

Holding is display-only: nothing is written back to the design, and a held run is
not a live simulation — you cannot step it or toggle switches. It runs on a
throwaway copy, exactly like any other vector run. You are free to edit the design
while a run is held, but the first change releases the hold, for the reason above.

A held run is where the **[probe](#probing-a-point)** is most useful: the state
sits still, so you can click around the schematic and read any point that the
output columns don't assert.

#### Bidirectional bus columns

A **bidirectional** (three-state) port — a bus that can be driven from more than
one side, such as a net fed through tristate buffers — becomes an **IO** column,
marked by the lavender tint on its column name. Each IO cell chooses, per row,
whether the vector runner **drives** the bus or **observes** it:

- **`0` / `1`** — *drive* the bus to that value on this row (like an input);
- **`H` / `L`** — *release* the bus and *check* that it reads 1 / 0 (like an output);
- **`X`** (the default) — release the bus and don't check it.

So one bus column can be **driven on some rows and checked on others** — for
example, drive a value onto a data bus on one row, then read the design's response
on a later row (in a clocked design, state carries between rows). On **Run**, only
the release cells (`H`/`L`) are scored green/red; drive cells are stimulus and are
never marked. **Capture** fills the release cells from the settled bus and leaves
your drive cells as you wrote them.

If you drive a bus on a row where the design's *own* logic is also driving it, the
two collide and the net reads **U** (a bus conflict) — use the design's real
control/enable inputs (other columns) to switch the internal driver off on the
rows you drive, just as real hardware relies on an output-enable.

Bidirectional columns run in the interactive **Test Vectors** panel only; the
[generated C simulator](#generating-a-standalone-c-simulator) does not yet emit
them (it warns and omits any IO columns).

Running test vectors **does not change your design** — it neither marks it modified
nor disturbs an in-progress edit — and is separate from the **RUN/STOP** button.
The **Test Vectors…** command is unavailable while a normal simulation is running;
press Stop first.

### Generating a standalone C simulator

**Tools ▸ Generate C…** turns the current design into a self-contained C
program — the "fast" engine. A file dialog asks where to put it (defaulting to
the project folder); three files are written there:

- `<design>.c` — generated from your design; regenerate rather than edit it.
- `runtime.c` / `runtime.h` — a fixed, documented support library, copied
  alongside every generated file.

Compile them with any C compiler. No flags are required, but turn on
optimization — it makes the program run many times faster:

```
cc -O2 -o mydesign mydesign.c runtime.c
```

As a rough guide, the example RiSC-16 CPU (`examples/cpu`) runs about 60,000
clock cycles per second built with `-O2`, against about 10–15 in the editor's
debug simulator. Leaving `-O2` off makes the program much slower.

**Command line at a glance:**

```
./mydesign                      free-run until Ctrl-C, then print final values
./mydesign --cycles N           free-run N clock cycles, then print final values
./mydesign -v                   run test vectors from standard input
./mydesign --columns            print the vector column set, one per line, and exit

-v may also be spelled -vectors or --vectors; it cannot be combined with --cycles.

Options for either run mode:
--vcd FILE                      also write a VCD waveform trace to FILE
--rom REFDES=FILE               read ROM REFDES's contents from FILE instead of
                                its recorded path
```

Any unrecognized flag prints this usage and exits with status 2. The exit
status is 0 for a vector run in which every row passed, or for a free run
(including one ended with Ctrl-C); each flag is described in detail below.

The program has exactly the debug simulator's semantics — the same four
values, unit-delay timing, settling behavior, and bus-conflict detection — so
the two engines produce the same results for the same design. It runs in one
of two modes: a **free-running simulation** (the default, below) or a
**test-vector runner** (`-v`).

As a vector runner (`-v`) it reads rows from standard input as plain text, one row per line:
the input symbols (`0`/`1`, or `C` to pulse a clock column), a `|`, then the
expected outputs (`H`/`L`/`X`), separated by spaces. Blank lines and lines
starting with `#` are skipped. For example, two rows for a two-switch,
one-indicator design:

```
0 1 | H
1 1 | L
```

Each row prints `row N: pass` or `row N: FAIL` naming the failing columns and
the values actually observed, followed by a `passed R of T rows` summary; the
program exits 0 only if every row passed. Bus conflicts and
failure-to-settle reports go to standard error, like the message tray during a
debug run.

**Column order matters.** The rows are positional against the design's full
derived column set — the same columns the test-vector panel shows, in the same
order — which is baked into the generated program (run it with `--columns` to
print the set, one column per line). A `.tv` file saved from the test-vector
panel need not assert every column; the `tv2txt` converter reconciles it
against the program's columns and emits ready-to-pipe rows:

```
node web/tools/tv2txt.js ./mydesign mydesign.tv | ./mydesign -v
```

**Free-running mode.** Run with no mode option, the program runs the design
free — like pressing **RUN** in the editor, only much faster — until you press
**Ctrl-C**. `--cycles N` instead runs exactly `N` clock periods and stops. The
clock generator produces its real square wave (per its `period` property), the
power-on reset asserts and releases exactly as in a debug run, and switches
hold the positions they were in when you generated. When the run ends, whether
after `N` cycles or at Ctrl-C, the program prints each observable point (the
same column set) as a `LABEL=value` line — values `0`, `1`, `U`, or `Z` —
writes back any persistent RAM, and exits normally. This is the mode for
letting a design — a ROM-driven circuit, a counter, a CPU — simply run. A
design that has settled and has no clock to change it again just waits for
Ctrl-C without using the CPU. Note that a port marked **clock source** is *not* driven in
this mode — like the interactive **RUN**, free-running needs a real clock
generator, since a marked port has no waveform to produce. A design clocked
only through a marked port free-runs with that net undriven; test-vector mode
is where such a design is exercised.

Any **[magic UART](#11-built-in-components)** in the design writes its emitted
characters to the program's real standard output in both modes, so you can pipe
or redirect them like any command output. Output is buffered for speed, but
each line is written out as soon as the UART sends its newline, so a program
that prints lines shows them as it runs. The `LABEL=value` free-run dump (and
the test-vector transcript) share that stream and trail all the UART bytes.

**Waveform traces.** In either mode, `--vcd trace.vcd` also writes a VCD
waveform trace of the observable columns over simulated time (1 ns per unit
step). VCD is a standard format; any VCD viewer works (examples include
Surfer and GTKWave). Undefined shows as `x`, undriven as `z`.

**ROM contents.** A ROM's contents are **not** baked into the program: it
reads each ROM's content file when it starts, just as the editor reads it at
Run — so you can edit a `.hex` or `.bin` file and re-run without regenerating
or recompiling. By default the program uses the file path recorded in the ROM
device, trying it as recorded and then by filename in the directory you run
from (handy when the program was generated on another machine — put the file
next to where you run it). To point a ROM somewhere else, pass
`--rom REFDES=FILE` (once per ROM), for example:

```
./mydesign --rom U1=program2.hex --cycles 1000
```

A content file that is missing, unreadable, or malformed stops the program
with a message rather than running with empty memory; the message names the
ROM and shows the `--rom` option to use.

A **RAM with a save file** (persistent RAM) is generated too: the program loads
the save file when it starts and writes the RAM back when the run ends, in both
batch modes. Unlike a ROM, a missing or malformed RAM save file is not fatal —
the RAM just starts blank and a note is printed. The path is baked in (there is
no override option), so put the file where you run the program. See
[Persistent RAM](#persistent-ram) for the file format and details.

Generation never modifies the design, and works whether or not it has been
saved. Registered (`.R`) parts, independent per-output clocks, RAM/ROM
devices — including persistent RAM — and the labeled decoder are all supported
(the decoder's logic generates; its on-screen label band is an editor feature and
has no counterpart in a compiled program). One thing is refused,
with a message naming the instance, because it runs only on the debug simulator
for now: a design containing a **transmission gate or relay** (the bidirectional
switch elements, see [Built-in components](#11-built-in-components)). A design
containing a GAL part with definition errors is refused as well, with the same
dialog Run shows (see [Parts with errors](#parts-with-errors)).

**Hierarchical designs** generate too: like Run and the test-vector panel,
generation **flattens** the design first (see
[Simulating a hierarchical design](#12-sub-designs-and-ports)), so anything
that would stop a flattened Run — an embedding cycle, or a sub-design file
that can't be loaded — stops generation with the same message. The program's
vector columns come from the **top sheet only**, exactly as in the test-vector
panel. A clock generator inside a sub-design follows the panel's rule,
enforced when the program runs: vector mode refuses at startup (naming the
clock and pointing at `--cycles`, exit status 2), while a free run drives such
clocks normally.

The menu item is unavailable while a
simulation is running.

---

## 14. Checking a design

**Tools ▸ Design Rule Check** looks over the current design and reports the
mistakes that are easy to make while drawing a circuit — undriven inputs, two
drivers fighting over one net, a bus that nothing holds at a defined level, a
wire left hanging. It is meant to be run **before** you simulate, when a missing
connection is far cheaper to find than to debug.

The item has no `…` because it asks you nothing: choosing it runs the check
immediately and opens the **Design Rules** tab of the [bottom panel
area](#the-bottom-panel-area). It is fast enough that there is nothing to wait
for. It reads the design **as it stands in front of you**, unsaved edits
included, and never saves, never prompts to save, and never changes your design
(waiving a finding, below, is the one exception, and only when you ask for it).

The check looks at the **open sheet only**. Sub-designs are not opened and
off-sheet connections are not followed, so a port counts as a connection to the
outside world rather than a defect — nothing wired to a port is reported as
undriven or as driving nothing. To check a sub-design, open it and check it.

The menu item is unavailable while a simulation is running, exactly like
`Generate C…` and `Export…`.

### Reading the report

The report is a flat list, worst first: **errors**, then **warnings**, then
**info**. It is deliberately not grouped or nested — it reads top to bottom as a
work list. Each row shows the severity, the rule id, and a message naming the
objects involved:

```
ERROR   R1   Output fight on net DATA0: U3.Q0 (out) vs U7.Y2 (out) (rule R1)
WARN    R3   Undriven input U12.B: it is connected to nothing (rule R3)
INFO    R7   Dangling end of w41 at (118, 73) (rule R7)
```

There is **no pass/fail verdict**. Severity orders and colours the list and does
nothing else — it does not gate Run, Save, or anything else you might want to do.
A design with real errors still simulates, and it is entirely normal to leave
info-level findings alone forever.

The header names the design and the time of the check, and says `unsaved changes`
when the design has them — a reminder that the report describes what is on your
screen, not what is on disk. **Copy** puts the whole report on the clipboard as
plain text, one finding per line, including the waived ones. The report itself is
never saved to a file: it takes milliseconds to regenerate.

A run that finds nothing still opens the tab and says **No findings**, so you can
always tell a clean design from a menu item that did not work.

### Fixing what it finds

**Click any finding** and the objects it names become the selection, and the view
pans and zooms to frame them. This happens on every click, whether or not they
were already on screen, so the gesture always does the same thing. It is the
reason the report is a panel rather than a dialog: fix the problem right there,
with the report still open beside the schematic.

Because the design stays fully editable, a report can describe a design you have
since changed. When that happens a **stale** banner appears across the top of the
report — *the design has changed since this check ran*. Every finding stays
listed and stays clickable; nothing is cleared and nothing re-runs behind your
back. Run the check again when you want a fresh list, and the banner goes away.

Closing the tab with its **✕** discards the report and asks nothing — unlike the
Test Vectors tab, there is nothing to lose. Reloading the page discards it too.
Waivers are the only thing a check leaves behind.

### Pins the check ignores

A pin that is unused **on purpose** should not turn up in the report every time
you run the check. Two things take a pin out of it entirely — the check runs as
though the pin were not there, so it can never be an undriven input, an
unconnected output, or a load:

- **A pin named `NC`.** A part whose definition labels a pin `NC` is saying the
  part does not use it. Such a pin cannot be wired at all — the wire and bus tools
  will not target it — so the check stays silent about it. This holds whether or
  not it shows the X described below. A part may have any number of `NC` pins, and
  each is drawn in its own place on the symbol, so the drawing still matches the
  package.
- **A no-connect mark** — the small **X** you attach to a pin yourself. This is
  how you say *this particular chip's unused pin is unused on purpose* — a spare
  gate's inputs, an unused output — for a part whose definition does not say so.
  Click the **X** tile at the bottom of the palette (its tooltip reads *no
  connect*), then click any pin to mark it; click a marked pin again to unmark it.
  The tool stays active until you leave it with **Esc** or another tool, since
  marking several pins of one chip is the usual case. Marking is undoable
  (`Ctrl+Z`) and travels with the component when you move, rotate, copy, or delete
  it.

A pin cannot be both marked and connected: the tool refuses to mark a pin that is
already wired (disconnect it first), and a marked pin is not a wiring target until
you unmark it.

Marks on a part's `NC` pins are added **for you** when you place it, so a chip
with unused pins arrives already drawn correctly. They are ordinary marks from
then on — you may remove them, and that only changes the drawing, since the check
ignores an `NC` pin by its name either way. Two consequences worth knowing:

- Placing is the only moment marks are supplied. If you **edit a part** to add
  `NC` pins, chips already on the sheet do not sprout X's — [Refresh type
  data](#9-refreshing-type-data) brings in the pins but not the marks. Add them by
  hand if you want them shown. The check is quiet either way.
- Because marks go by pin **name**, and `NC` is one name however many pins carry
  it, marking or unmarking one `NC` pin of a part does all of them together.

A mark is **not** a waiver. A mark lives on the schematic, where anyone reading
the drawing can see the pin is unused by intent, and it removes a pin from the
check. A waiver lives in the report and suppresses a finding after the fact. Both
exist, and neither replaces the other.

### Waiving a finding

Real designs legitimately contain spare gates, unused outputs, and conductors
left dangling on purpose. A report that lists forty of them every time is a
report nobody reads, so any finding can be **waived**:

- Press **Waive** on its row. You are offered an optional note — *"tied high on
  the board"*, *"spare gate, intentional"* — which is stored with the waiver and
  shown beside it. Cancelling the note cancels the waiver.
- The finding leaves the main list and joins a collapsed **Waived (N)** section
  at the end of the report. Expand it to see them, greyed, each with its note and
  an **Un-waive** button. Nothing you waive becomes unreachable.
- Waivers are stored **in the design file**, so they survive re-runs, closing the
  tab, reloading, and reopening the design tomorrow. They travel with the design
  through copy, rename, and `Duplicate Project…`, and they cost nothing in older
  files — a design saved before this feature existed simply has none.
- Waiving marks the design **modified**, because it really did change it. It does
  **not** go on the undo stack: `Ctrl+Z` right after waiving undoes your last
  *wiring* change, not the waiver. **Un-waive** is how you reverse a waiver.
- A waiver is matched to a finding by its rule and the exact objects it names, so
  it keeps working while you edit elsewhere and can never drift onto some
  unrelated component. If you **delete** a waived object, its waiver matches
  nothing and is quietly dropped at the next check — the check does not mark the
  design modified for that.

Waiving does not re-run the check; it only re-sorts the findings already on
screen, so the report does not move under you.

### What each rule means

| Id | Fires when | Severity |
|---|---|---|
| R1 | **Output fight** — two ordinary (totem-pole) outputs on one net, which is always wrong. Several **3-state** drivers on one bus is how a bus is built and is *not* reported; neither is a bidirectional pair | error |
| R2 | **Same-enable contention** — two 3-state drivers on one net whose enables come from the *same net with the same polarity*, so they are guaranteed to fight the moment it asserts. Drivers sharing an enable while driving *different* nets are correct design and are not reported | error |
| R3 | **Undriven input** — an input with no driver on its net, including one connected to nothing at all. A net held by a pull-up or pull-down counts as driven. Pins the check ignores (a pin named `NC`, or one you marked with an X) never appear here — see [Pins the check ignores](#pins-the-check-ignores) | warning |
| R4 | **Can-float net** — a **1-bit** net whose only drivers are 3-state, with no pull-up or pull-down, so nothing defines its level when every driver is off. Multi-bit buses are exempt: a floating bus is normal | warning |
| R5 | **Opposing pulls** — a pull-up and a pull-down on the same net | warning |
| R6 | **Unconnected outputs** — a whole package none of whose outputs goes anywhere. Judged per package, so wiring any one gate of a 7400 silences it for all four, and a counter with only `Q0`–`Q3` used is silent | warning |
| R7 | **Dangling conductor end** — a wire or bus end left free in space. A bus end snapped to a pin group is connected, and is not reported | info |
| R8 | **Stray component** — a placed part with no connection on any pin. A spare gate in a package you *are* using is not stray; its floating inputs show up as R3 instead | info |
| R9 | **No loads** — a net something drives but nothing listens to: a wire to nowhere, or a bus lane whose destination was deleted | info |
| R10 | **Unresolvable port target** — a port whose off-sheet target names a file that is not there. Silent if the file cannot be checked at all, rather than guessing | info |

Rule ids are permanent: they are never renumbered or reused, because your waivers
are stored against them.

---

## 15. If the server disconnects

Your design's source of truth is the browser tab, so editing keeps working even if
the server goes away (the connection tray shows "disconnected"). **Do not reload
the page** — restart the server at the same address and port and the app will
reconnect. On reconnecting it reports success and, if you have unsaved changes,
saves them immediately (or opens the Save dialog if the design has never been
saved). Server-dependent actions (Save, Open, directory listing) fail with a
clear message until then, without losing your work.

---

## 16. Keyboard and mouse reference

**Mouse (Select tool)**

| Action | Result |
|---|---|
| Left-click object | Select it (replaces selection); on a wire/bus selects one segment |
| Shift + left-click object | Toggle it in the selection |
| Left-click empty | Clear selection (Shift preserves) |
| Left-drag empty → right | Window select (enclosed only) |
| Left-drag empty → left | Crossing select (anything touched) |
| Drag a selected component | Move the whole selection |
| Drag a wire/bus segment | Insert and drag a bend point |
| Drag a bend point / junction dot | Move it (the junction carries every wire that meets there) |
| Left-click a pin | Start a wire from it (no need to pick the Wire tool first) |
| Left-click a dangling end (red square) | Continue that conductor — a wire from a wire's end, a bus from a bus's — joining onto it |
| Middle-drag / Space+left-drag | Pan |
| Mouse wheel | Zoom to cursor |
| Right-click empty | Recenter view on the cursor |
| Right-click object | Context menu — on a chip this includes **Edit part definition…** for a [GAL part of this project](#editing-a-custom-gal-part), and **View notes** for any GAL part or sub-design ([reading a component's notes](#reading-a-components-notes)) |
| Right-click a palette tile | Context menu for that part — currently **Edit part definition…** on a [GAL part of this project](#editing-a-custom-gal-part); tiles with nothing to offer show no menu |
| Double-click a sub-design | Open it (descend); **← back** returns to the parent |
| Double-click a text note | Edit its text |
| Left-click input switch (while simulating) | Toggle its state `0 ↔ 1` |
| Left-click any other item (while simulating) | Selection is locked — status bar shows "Editor is locked while the simulator is running" |
| Left-click any point (in [probe mode](#probing-a-point)) | Show that point's logic state in the properties panel; empty canvas clears it |
| Left-click `States` (while a clocked run is active) | Toggle [view mode](#coloring-every-wire-at-once) — color every conductor by its state at the clock edge |
| Left-click a row number (test-vector panel) | Select that row for **Run to Row**; click again to deselect |
| Left-click a tab in the [bottom panel area](#the-bottom-panel-area) | Bring that tab forward; its **✕** closes it |
| Drag the top edge of the bottom panel area | Resize the area against the schematic |

**Keyboard**

| Key | Action |
|---|---|
| `w` | Wire tool |
| `b` | Bus tool |
| `r` / `Shift+r` | Rotate selection CW / CCW |
| `Delete` / `Backspace` | Delete selection (while drawing a wire/bus, `Backspace` removes the last locked waypoint instead) |
| `+` / `-` | Change width of the one selected bus |
| `Ctrl/Cmd+Z` | Undo |
| `Ctrl/Cmd+Shift+Z` or `Ctrl/Cmd+Y` | Redo |
| `Ctrl/Cmd+C` | Copy selection to the clipboard |
| `Ctrl/Cmd+V` | Paste (ghost follows the cursor; click to drop) |
| `Ctrl/Cmd+O` | Open |
| `Ctrl/Cmd+S` | Save |
| `Shift+Ctrl/Cmd+S` | Save As |
| `Ctrl/Cmd+=` / `Ctrl/Cmd+-` | Zoom in / out (about the canvas center) |
| `f` | Fit to Screen — zoom and pan so the whole design fits the canvas (no Ctrl/Cmd: the browser keeps `Ctrl/Cmd+F` for find) |
| `Space` (hold) | Pan with left-drag |
| `Enter` / `Shift+Enter` (editing a text note) | Commit the note / insert a line break |
| `Esc` | Cancel the current gesture / tool / selection / pending paste (or commit a text note being edited); leaves [probe mode](#probing-a-point) |
