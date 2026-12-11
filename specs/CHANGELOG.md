# Changelog: TTL Circuit Design Editor

Chronological index of change requests. **History and rationale only** — this
file is *not* needed to determine current behavior. `requirements.md` and
`design.md` are the single source of truth for the system's intended state and
are always kept current.

Each entry records what was requested, when, why, and which requirement IDs and
design sections it touched. Newest entries at the top.

## Format

```
## YYYY-MM-DD — Short title
What: one-line description of the change requested.
Why: rationale (optional if obvious).
Touches: FR-0xx, FR-0yy; design §6.x, §8
```

---

## 2026-12-11 — Fix: placing a part with no project open threw an exception
What: `placeAt` (interaction.js) selected the last component after dispatching the place command without checking that the command landed. A refused placement (no project, FR-121c; running simulation, FR-087) left nothing to select and threw a TypeError; a failed one (FR-024a) would have selected an older component. It now returns when the component list did not grow. Code-only bug fix: no requirement or design text changes.
Why: found while verifying palette categories in the browser.
Touches: FR-121c, FR-087, FR-024a (conformance only; no spec edits)

## 2026-12-11 — Palette categories (FR-006c–FR-006e, FR-104a)
What: component YAML gains an optional `category` key (normalized; absent ⇒ "other", not an error), and the upper palette region is divided into collapsible category sections — a bar per category with a left-edge triangle, alphabetical with "other" last, the whole bar toggles its section with the triangle as the state hint, all closed at startup, open state session-only; live-created parts open their section. Every library and example YAML is to declare a category; NEW MEM writes "memories", NEW GAL "programmable logic", Edit GAL preserves the value. Specs only so far; code pending discussion.
Why: requested by the user, to group the growing palette by function.
Touches: FR-006, FR-006a (scoped to sections), FR-006c, FR-006d, FR-006e, FR-104a (new), glossary; design §2.1, §6.3, §6.11, §6.14, §7.1, §7.6, §8, §9, §10, §11.1, §11.2

## 2026-09-24 — Fast engine: event-driven evaluation (FR-110a)
What: each unit step of the generated C simulator re-evaluates only the drivers whose input nets changed in the previous step, or whose register or latch state changed in this step's latch phase, and resolves only the nets whose driver slots changed. Results are bit-identical in both batch modes. `gen_drive` becomes `gen_eval(unit, curr)`, and the generator emits `gen_unit_count`, a net-to-unit fanout table, and per-instance state-dependency lists that `gen_latch` marks through `rt_mark_units`. The net array is no longer double-buffered. This is a `gen_` interface change: regenerate older programs.
Why: requested by the user after profiling `examples/cpu`. With fixed driver slots (entry below), about 74% of run time was spent recomputing all ~700 drivers every step, although only about 10 of 399 nets change in a typical step.
Touches: FR-110a (new); design §6.17 (Satisfies line, four-state type bullet, "Step/settle" bullet, M13); `docs/user.md` ("Generating a standalone C simulator": `-O2` speed figure, about 60,000 clocks/s, measured 0.16 s for 10,600 clocks) and the timing note in `examples/cpu/fib.asm`, updated at the user's direction on 2026-09-24 without their manual verification

## 2026-09-24 — Fast engine: fixed driver slots replace per-step contribution lists (FR-116a)
What: in the generated C simulator every driver (generated output, built-in, memory data pin, port stimulus) owns a fixed value slot, rewritten every step (Z when not driving). Each net resolves from its own slots through a baked per-net table in contribution order, keeping the first 0 and first 1 driver labels, so bus-conflict reports are unchanged. `rt_contrib` and `gen_max_contribs` are removed and the built-in tables carry slots, a `gen_` interface change (regenerate older programs). Results are bit-identical.
Why: requested by the user after profiling `examples/cpu` at `-O2`. About 40% of run time went to building and walking per-net contribution lists every step. Slots are also the prerequisite for event-driven evaluation, the planned next step. Also adds `examples/bus-conflict.json` (a counter enabling two 3-state buffers onto a pulled-up net), since no example exercised bus conflicts or pulls against 3-state drivers in the fast engine.
Touches: FR-116a (amended); design §6.17 (runtime bullet "Driver slots + resolution", M12); `examples/bus-conflict.json` (new, content)

## 2026-09-24 — Fast engine: the UART flushes stdout on each newline (FR-122d)
What: after the magic UART emits a newline byte (0x0A), the runtime flushes standard output. Otherwise stdout stays fully buffered, and it is still flushed at the end of a run.
Why: requested by the user. With free running now the default and unbounded until Ctrl-C (FR-117a), a fully buffered 64 KB stdout meant a UART program's output only appeared in 64 KB chunks, or at exit. Flushing only on the UART's own newlines, rather than switching stdout to line buffering, keeps a newline-free byte stream fully buffered, and leaves the end-of-run dump and vector transcript buffered as before.
Touches: FR-122d (amended); design §6.20 (fast engine), design decision table; `docs/user.md` ("Generating a standalone C simulator", UART paragraph), after the user verified the feature on 2026-09-24

## 2026-09-24 — Fast engine: free run is the default mode; `-v` selects vectors (FR-117, FR-117a)
What: the generated program free-runs when started with no mode flag, until SIGINT (Ctrl-C), then ends the run normally: UART flush, the `LABEL=v` dump, persistent-RAM write-back, VCD close, exit 0. `--cycles N` still bounds a run. Test-vector mode, formerly the default (rows on stdin whenever `--cycles` was absent), is now selected by `-v` (also `-vectors`/`--vectors`) and still reads the tv2txt row format on stdin. `-v` with `--cycles` is a usage error. A quiescent unbounded run with nothing left to change sleeps until interrupted rather than spinning.
Why: requested by the user, so a generated simulator started bare behaves like the editor's RUN. Two choices were the user's, from offered alternatives. (a) Ctrl-C ends an unbounded run *with* the final dump, which makes the unbounded run an ordinary free run that simply ends when interrupted, not a separate mode. (b) `-v` keeps reading rows from stdin rather than baking the `.tv` rows in at generate time or parsing the `.tv` JSON at run time, so FR-117's "the program never parses `.tv`" stands and tv2txt is unchanged apart from its usage line. The SIGINT handler is installed only for free runs, so Ctrl-C during a vector run still simply kills it.
Touches: FR-117 (reworked — `-v` selects vector mode), FR-117a (reworked — default mode, unbounded until SIGINT); design §6.17 (vector-runner bullet, M11); `docs/user.md` ("Generating a standalone C simulator": command line, modes, Ctrl-C, and the `-O2` speed figure refreshed for FR-117d), after the user verified the feature on 2026-09-24

## 2026-09-23 — Fast engine: free runs skip quiescent unit steps (FR-117d)
What: a free run (`--cycles N`) no longer evaluates unit steps that provably change nothing. After a step that is a full fixed point — no net changed and the latch phase changed no state — the runtime jumps simulated time to the next clock transition or reset release, or to the end of the run if that comes first. Results are bit-identical. `gen_latch` now returns whether it changed any state (a `gen_`/runtime interface change: regenerate older programs). `mem_write_all` and `uart_step` report their edge-state changes the same way.
Why: requested by the user after profiling the `-O2` build of `examples/cpu`. Only 7.7% of its unit steps change any net, because each 100 ns clock period settles within a few units of the edge, yet every step re-evaluated all ~700 driver contributions and 399 nets. Net quiescence alone would not be exact: a register latching behind a disabled output changes no net that step but can change a combinational output one step later through its feedback snapshot. So the fixed-point test also requires the latch phase to be unchanged. Vector mode is untouched, since its settle loop already stops at quiescence.
Touches: FR-117d (new); design §6.17 (M10, Satisfies line), traceability

## 2026-09-23 — Fast engine: the four-state operators become `static inline` in runtime.h (FR-116a)
What: `rt_and`, `rt_or`, `rt_not`, `rt_xor`, `rt_buf` and the Z→U read normalization (now `rt_norm`) move from `runtime.c` into `runtime.h` as `static inline` definitions; `runtime.c` keeps using `rt_norm` for its own reads. Semantics unchanged.
Why: requested by the user after timing the generated C for `examples/cpu` (entry below). These operators dominate the profile, and as out-of-line functions in the other translation unit they cannot be inlined without `-flto`: about 100 clocks/s at `-O2` versus about 1,000 with `-O2 -flto`. In the header, a plain optimizing compile inlines them. The build command of FR-116 is unchanged.
Touches: FR-116a (amended); design §6.17 (runtime, combination ops); `docs/user.md` ("Generating a standalone C simulator" — compile with `-O2`), applied with the user's approval on 2026-09-23

## 2026-09-23 — examples/cpu: fib.asm runs 10 passes, as a fast-simulator benchmark
What: `examples/cpu/fib.asm` wraps its Fibonacci computation in an outer loop that runs it 10 times (remaining-pass count in Mem[1], since every register is used inside a pass), then spins as before; `examples/cpu/cpurom.bin` reassembled from it. Content only: no FR, no design section, nothing outside `examples/`.
Why: requested by the user, to time the C code generator's output on a real design. Measured on an i7-9750H: one pass is about 1,050 clocks; the generated C for the flattened core.json runs about 1,000 clocks/s built with `cc -O2 -flto` (about 100k unit steps/s), so 10 passes take about 10 s. Built as FR-116 documents it (plain `cc`) it runs about 57 clocks/s, and at `-O2` without LTO about 100, because the four-state operators in `runtime.c` (`rt_and`, `rt_not`, `rt_buf`, …) dominate the profile and cannot be inlined across translation units without LTO. The slow simulator manages about 10–16 clocks/s on this design.
Touches: nothing — `examples/cpu/fib.asm`, `examples/cpu/cpurom.bin`

## 2026-09-22 — View mode: colour every wire by its state at the clock edge (FR-087d)
What: a new **States** button in the top bar, beside Probe, shown only while a slow-simulator run with a clock generator is active. It toggles **view mode**, in which every conductor on the sheet is stroked by the value it carried at the unit step just **before** the primary clock's (FR-076b) rising edge — gold for 1, black for 0, gray for U and Z; a bus takes the agreement of its bits and is gray when they disagree; a conflicted net (FR-082) still strokes red in preference. The snapshot holds for a whole clock cycle and is retaken at each edge (and once, immediately, on entering the mode, so the sheet is never blank). While the mode is on, every clock generator's `speed` is capped at 1 Hz as a **run-time override** that never touches the instance, with a one-time message-tray line when something was actually capped. Engine work: `setViewSampling`/`sampleViewNow`/`sampledValueOfLane` inside `buildSimulation` (the sample test lives in `step()` so the paced loop and STEP sample identically), `setSpeedCap` applied inside `unitsPerSecond`, and `startPaced` re-reading the rate each frame instead of capturing it once at run start.
Why: requested by the user. The probe (FR-087c) reads one point in full detail; nothing read the whole sheet at once, so following a design's state meant instrumenting it with indicators in advance or probing one net at a time. Four decisions, each the user's pick from offered alternatives. (a) The colours are a **frozen snapshot**, not a live trace: at unit-delay resolution (FR-078) a live stroke would flicker through every intermediate gate delay, and it is the pre-edge value — what a register actually latches — that a reader wants. (b) The sample point is the **primary clock** only, and a combinational design (FR-085) offers no view mode at all, exactly as it offers no STEP. (c) The 1 Hz cap is a run-time override, on the FR-087a switch-click precedent, so it cannot dirty a design that is read-only during a run anyway (FR-087); capping inside `unitsPerSecond` rather than mutating the clock makes the simulated result bit-identical to the uncapped run, since `period` — the thing the waveform is generated from — is untouched. (d) View mode is a **display mode, not a tool**, so it is independent of probe mode and both may be on at once; that is the one place it deliberately differs from Probe, which supplants Select because it must own the click. The button reads **States** rather than the "View" the user first proposed because the bar's left portion already carries an unrelated **View** menu; the mode keeps the name view mode. No C-generator or parity impact: like the probe, it reads nothing the generated program must reproduce, so FR-107 and §3.23 are untouched.
Touches: FR-087d (new); FR-004a (amended — States button in the bar inventory), FR-076b (amended — view mode as a second consumer of the primary clock), FR-082 (amended — red wins over the view colour), FR-084 (amended — the 1 Hz pacing cap), FR-085 (amended — Stop drops view mode and its cap); design §6.8, §6.10, §6.11, §6.13, §11.1, traceability; `docs/user.md` §2 (top bar), §11 ("Slowing a clock down"), §13 ("Coloring every wire at once") and §16, after the user verified the feature on 2026-09-22

## 2026-09-22 — Slow clocks: a fractional `speed`, entered as a fraction (FR-071a, FR-020b, FR-084)
What: the clock generator's `speed` property may be set below 1 hertz — 1/2, 1/3, … 1/10 — to run a simulated clock at one cycle every n real seconds. Three parts. (a) The properties panel's value fields (declared properties **and** propagation delays) become text fields parsed by a new pure module `quantity.js`, accepting a decimal **or a fraction** `a/b` and redisplaying a stored value as the shortest text that parses back to exactly it, so `1/3` typed is `1/3` shown. (b) Properties may declare an inclusive `min`, which the panel rejects below: clock `period` 2, clock `speed` a small positive value, reset `cycles` 0. (c) `unitsPerSecond` now multiplies the **effective** period — the `max(2, floor(…))` the waveform is generated from — rather than the raw property.
Why: requested by the user, who asked to be able to set 1/2 Hz down to 1/10 Hz. The arithmetic was already there — FR-071a always defined `speed` as cycles per real second, and the rAF loop already carried a fractional `due` accumulator across frames, so a rate of 0.17 steps per frame was never a problem. What was missing was any way to *enter* such a value and any statement that you could: the field was `<input type="number">`, which cannot express `1/3` at all, and whose implicit `step` of 1 stepped a sub-1 speed straight through **0** into negatives — where the pacing rate is zero or less and the run silently advances no time, with nothing on screen to explain it. Hence the `min` bound, which is about keeping the property off zero and not a judgement about how slow is too slow. Fraction entry over decimals was the user's choice from three offered (decimals only; fractions; a separate integer divider): 1/3 Hz is exact as a fraction and 0.333 is not, and a second divider property would have meant two knobs for one rate with the `speed` field no longer reading as the actual hertz. The `parseFloat` → strict-parse change is a small correctness fix carried along: the old field read `"1abc"` as 1.
Touches: FR-071a (reworked — fractional speed, minimums), FR-020b (reworked — fraction entry, optional `min`, display rule), FR-084 (clarified — effective period in the pacing product); design §6.11 (properties panel + new `quantity.js` module), §6.13 (pacing), file layout, traceability; `docs/user.md` §8 (typing a value) and §11 ("Slowing a clock down"), applied after the user verified the feature on 2026-09-22.

## 2026-09-22 — examples/cpu: a labeled decoder displays the current opcode
What: a decoder built-in (FR-071k) placed in `examples/cpu/core.json` as `A-18`, its five inputs wired and its eight strings set to the RISC-16 opcode mnemonics (ADD, ADDI, NAND, LUI, SW, LW, BEQ, JALR). Its outputs are left unwired — it is there purely as a readout, so the running CPU names the instruction it is executing instead of leaving it to be read off the instruction register's bits. Content only: no FR, no design section, nothing outside `examples/`.
Why: placed by the design's author while trying the new built-in, and committed separately from the feature so the feature commit stays a clean system change.
Touches: nothing — `examples/cpu/core.json`

## 2026-09-22 — A built-in labeled 3-to-8 decoder (FR-071k, FR-020e)
What: a new built-in object that decodes like a 74138 — active-high enable `E`, active-low enable `/E`, address `A2`/`A1`/`A0` (grouped for a bus snap), eight active-low outputs `/Y0`–`/Y7` — and additionally carries **eight short strings**, one per input value, displaying the selected one in a fixed-width band across the top of its body. Five characters maximum, four dashes (`----`) when there is nothing decoded to name, and the value's own digit when its string is unset. The strings are per-instance state (`inst.decodeLabels`) edited as eight text fields in the properties panel, on the `switchState`/note-`text` pattern. Also: built-in behaviors may now **read** their own input nets (`ctx.read`, FR-067a) — the decoder is the first that needs to. New example `examples/decoder.json` + `.tv` puts it under the FR-107 parity harness.
Why: requested by the user. A decoder is already available as the `74138` part, so the point here is the **readout**: a state machine's one-hot decode is the thing you most want to watch on screen, and reading it off eight indicator bubbles means counting bit positions. Naming the eight states once, in the properties panel, turns the decoder into a live state display — the same role the hex display (FR-071j) plays for a byte. Two decisions worth recording. (a) The logic is stored as **data** — `DECODER_TERMS`, GALasm literal lists over the pin names — so the slow engine evaluates it with `evalTerm` and the generator lowers the identical literals to `rt_and`/`rt_not`; FR-107 parity is then structural rather than a second implementation to keep in step, and the fast engine needed no `runtime.c` change at all. (b) The decoder does **not** go through `compileBehavior`, which is what lets it have pins named both `E` and `/E`: GALasm's signal namespace strips the `/`, so the two would collide — the 74138 avoids this only by numbering its enables. Display rule beyond what was asked: an enable or address bit that is not a defined 0/1 is not a decoded selection either, so it shows the dashes with the disabled case; and an unlabeled value shows its digit rather than blank, so a fresh decoder is not a dead box.
Touches: FR-071k (new), FR-020e (new), FR-067a (amended — input-reading behaviors), FR-119a (amended — decoder joins the virtual built-ins); design §6.8, §6.10, §6.11, §6.13, §6.17, §6.18, §7.2, traceability; `docs/user.md` §11 (table row + "Labeled decoders") and §13, after the user verified the feature on 2026-09-22

## 2026-09-21 — Fix: a sub-design's ROM never loaded, so an embedded CPU fetched U (FR-121g)
What: `flatten`'s `loadSheet` absolutized a child sheet's nested `childPath`s but not its mem data paths, so a ROM or load-on-start RAM belonging to an embedded sub-design reached the run-time loader with the **relative** path it was saved with. The server refuses a relative path, `loadRomContents` reported and skipped the file (FR-114e's non-fatal rule), and the device read U. One line: `absolutizeDataPaths(sheet, dir)` beside the existing childPath loop, resolving against the **child's own** directory.
Why: reported by the user — opening examples/cpu/core.json and pressing RUN left the instruction register at U shortly after reset, forever. The ROM lives in the embedded prog.json, so nothing ever resolved its path: `api.loadDesign` returns a child file verbatim and fileops' `absolutizeDataPaths` only ever sees the root design, leaving `flatten` as the one place it could happen. **No FR changed** — FR-121g already says such a path is "resolved back to an absolute path on load" and that the run-time reads "receive the resolved absolute path", so the specs were right and the code was wrong. Affects any hierarchical design with memory in a child, not just this one. Regression test in `subdesign.test.js`; the failure mode was total rather than subtle, which is why it went unnoticed until a child ROM was actually executed.
Touches: FR-121g (unchanged — code brought into line); design §6.14

## 2026-09-21 — examples/cpu: check-cpu.mjs asserts r0 reads zero (a known-failing check)
What: two new checks at the end of `examples/cpu/check-cpu.mjs` assert that register 0 reads zero at power-on, probing with `add r1,r0,r0` (expect F=0000) and `nand r2,r0,r0` (expect F=ffff). **Both fail today** — r0 reads undefined — so check-cpu.mjs now exits nonzero; the other 40 checks pass. Content only: no FR, no design section, nothing outside `examples/`.
Why: the design's author confirmed on 2026-09-21 that the undefined r0 is a known design error, not yet fixed — the register file is a pair of plain 8×16 RAMs (U3/U4) with nothing hardwiring register 0. It is why risc16test.asm uses only r1–r7, and it is what made the first draft of fib.asm hang. The check is written now, failing, so that the eventual hardware fix announces itself instead of being something to remember to re-test. The nand half is what makes an eventual pass mean anything: a zero F could just be an F register that powers up clear, but only a real zero in r0 becomes 0xffff.
Touches: nothing — `examples/cpu/check-cpu.mjs`

## 2026-09-21 — examples/cpu: a Fibonacci program, and cpurom.bin becomes it
What: new `examples/cpu/fib.asm` — Fibonacci numbers below 2^15-1, written to data memory from 0x0100 with the count in Mem[0] — assembled into `examples/cpu/cpurom.bin`, which until now held a 64k word ramp (word[i] = i) rather than a program. Content only: no FR, no design section, no code outside `examples/`.
Why: requested by the user, who wanted something worth watching when they press RUN on core.json now that it carries four hex displays. The limit test is the interesting part: the machine has no compare and no shift, but every Fibonacci number below 32767 has bit 15 clear and the first one that is not, 46368, has bit 15 set — so the test is two nands against 0x8000. The program also has to **create** its own zero: this machine's register file is a pair of plain 8×16 RAMs with nothing hardwiring r0, so r0 powers up undefined like the other seven and the first instruction is `lui r0, 0`. (That is why risc16test.asm uses only r1–r7. The first draft here assumed an architectural zero, and hung after 14 fetches with the PC undefined — a beq comparing U against U.) Verified on the flattened core.json through the slow simulator: 450 fetches, no undefined PC, Mem[0]=23 and Mem[0x0100..0x0116] holding 1..28657.
Touches: nothing — `examples/cpu/fib.asm` (new), `examples/cpu/cpurom.bin` (regenerated)

## 2026-09-21 — The run button is capitalized: RUN / STOP (FR-076)
What: the top bar's Run/Stop button is labeled **RUN** and **STOP** rather than "Run"/"Stop". The test-vector panel's own Run and Stop buttons are unchanged.
Why: requested by the user, immediately after STEP arrived beside it (FR-076a). The two are the bar's only run-control words and sit adjacent, so a capitalized STEP next to a mixed-case Run read as an accident rather than a pair. Scoped to the top bar deliberately: the vector panel's buttons are a different control in a different place, and capitalizing them would spread a toolbar convention into a dialog that shares nothing else with it.
Touches: FR-076 (label); design §6.11

## 2026-09-21 — STEP becomes a permanent button that starts a paused run (FR-076a)
What: the run-only three-icon debugger cluster becomes a permanent text **STEP** button immediately right of Run, plus a run-only Pause/Continue toggle. STEP means one thing in every state — "paused, one clock cycle later": from editing it starts the run *paused* and advances a cycle, from a free-running sim it pauses and advances a cycle, from a paused sim it advances a cycle. It subsumes the old Step-cycle button; the old Step-unit button (one FR-078 evaluation step per click) is withdrawn. STEP is disabled with an explanatory tooltip when no design is open, during a vector hold, or when the design has no clock generator of its own and no sequential run is active.
Why: requested by the user, who wanted to walk a design's power-on reset a cycle at a time and found the control both hidden (it appeared only once a run was already paused, by which time the reset had long since flown past) and, as clicked, stepping 1 ns rather than a cycle. The cycle semantics already existed in Step-cycle; the two icon glyphs — an arrow arcing over a dot vs. an arrow dropping onto a dot — simply do not distinguish "cycle" from "evaluation step" at 20px, which is the whole argument for a word instead. Dropping Step-unit rather than keeping it as a second control was the user's call: sub-cycle stepping had no demonstrated use, and two adjacent step buttons is exactly the confusion being fixed. The pause-then-step rule for a free-running sim means the button never needs Pause pressed first.
Touches: FR-076a (reworked; supersedes the three-icon cluster and withdraws Step unit), FR-076 (STEP as a second start path); design §6.6, §6.11, §6.13, traceability table

## 2026-09-21 — A two-digit seven-segment hex display built-in (FR-071j)
What: a new built-in object (FR-067) — an 8×9 display package holding two seven-segment digits, with eight left-edge inputs `D0`–`D7` in one pin group `D` so an 8-bit bus snaps to all of them at once. Purely combinational: it decodes the byte to two hex characters (high nibble left, low nibble right) at every instant, with the standard `0`–`9`/`A`/`b`/`C`/`d`/`E`/`F` glyphs. A nibble with any undriven or undefined bit — and the whole display outside a run — shows a gray `8` instead of a character, the indicator's undriven color. Display-only, no properties, no state. Its eight bits become vector output columns like an 8-wide indicator's, and it exports as a virtual (packageless) instance in NDL.
Why: requested by the user. The 8-wide indicator (FR-071d) shows a byte a bit at a time, which is the wrong granularity for anything that is really a number — an address, a register, a bus value — and reading eight stripes as hex by eye is exactly the decode a part should be doing. Fixed at two digits and eight bits deliberately: that is one byte, the width everything else in the library groups by, and it keeps the object a drop-in for the same bus the 8-wide indicator already takes. The decode table lives in `builtins.js` and is shared by the canvas renderer and the palette icon so the glyph the tile shows is the glyph the part draws.
Touches: FR-071j (new); design §6.8, §6.11, §6.13, §6.16, §6.17, §6.18, §7.7, traceability table

## 2026-09-20 — The Bus tool gets its own cursor and toolbar icon (FR-035a)
What: the Bus tool no longer shows the generic crosshair. It gets the wire cursor's counterpart — the same centered diagonal interrupted by the same open dot at the hotspot, but at the bus stroke weight in bus blue (#1565c0) — and the Bus toolbar button shows that glyph in place of its "Bus" text label, in currentColor so it themes like every other toolbar icon. Also retired the button builder's hard-coded "Wire" aria-label/title fallback, which would have called the Bus button "Wire tool" now that two tools render as icons.
Why: requested by the user, after the previous change made a dangling bus end a select-mode hotspot (FR-027b) that advertises itself with its tool's cursor — and found that cursor was a crosshair, which says only "some tool is armed" and is shared with placement and paste. The wire cursor works because it is a miniature of a wire; the bus cursor is built the same way from how a bus is actually drawn (FR-036), so the two read as the same idea at two weights rather than as two unrelated glyphs. A width-annotation slash tick was tried first and rejected after rendering it: at cursor size, against a 3px stroke, it reads as a cross, and without its bit count it annotates nothing — weight and colour already carry the meaning.
Touches: FR-035a (new); design §6.9, traceability table

## 2026-09-20 — A dangling end is a select-mode wire/bus hotspot (FR-027b)
What: hovering a dangling endpoint (FR-029, the small red square) in Select mode now shows the cursor of the tool that would continue that conductor — the wire cursor for a wire's end, the Bus tool's cursor for a bus's — and clicking there arms that tool from that end, joining onto it (FR-034c) rather than branching. A bus started this way takes the dangling bus's width. Such a click no longer selects the host conductor; its segments still do. One helper, `selectHotspot(world)`, backs both the hover cursor and the click, and `toolCursor(tool)` becomes the single place a tool's cursor is named.
Why: requested by the user. A dangling end is exactly where you want to resume wiring — after deleting a part, or after a sub-design's interface changed and left an end behind — and the pin hotspot of FR-027b already established that the obvious place to click should just work. Reaching for the toolbar and then clicking the very same red square was ceremony: both tools already accept a dangling end as a start point, so this only routes the existing machinery to the click the user was going to make anyway. The cursor is the whole discoverability story, hence deriving it from the armed tool rather than hard-coding a second copy.
Touches: FR-027b (dangling-end hotspot; supersedes the "only pins" rule and the select-the-conductor reading); design §6.9

## 2026-09-20 — A body-click bus snap resolves at the click; FR-099c re-routes buses too
What: two follow-ups from the same wiring review as the apex-escape change below. (1) A bus endpoint placed by clicking a component body now resolves its single accepting group inside `busTargetAt` rather than at commit, rewriting the target to the same `kind:"group"` shape the proximity path yields — so a *source* click immediately anchors the preview at the brace apex, shows the source brace, routes with the apex escape, and adopts the block's width (FR-042c). The 0-group (free endpoint) and ≥2-group (disambiguation dialog) cases still resolve at commit. (2) `rerouteAttachedWires` became `rerouteAttachedConductors` and now covers buses: a simple bus group-snapped to a changed sub-design instance is re-routed like a wire, and its endpoint vertex is additionally **re-seated** on the new interface's brace apex — re-seated even when no route is found. Returns `{ wires, buses }`; the tray line names both.
Why: both are the same defect the apex escape was: machinery keyed on "is this a wire / a pin" where it should key on "does this endpoint have a facing direction / an owning part". For (1) the late resolution was invisible on a destination click — that click *is* the commit — but on a source click the whole rubber-band drag was a lie, anchored where the user clicked while the commit sprang to an apex that could be at the far end of the part. For (2) a stale bus was worse off than a stale wire: the brace is recomputed from the claimed pins every frame (FR-042a), so the bus ended at the *old* apex while its brace was drawn at the new one — visibly detached from its own connection indicator, reading as a broken connection although the group binding was intact. Hence re-seating unconditionally, which FR-099c's "keeps its old bends" fallback does not by itself cover.
Touches: FR-041a (snap resolved at the placing click), FR-042c (body click adopts the block width), FR-099c (buses, endpoint re-seating); design §6.9, §6.14, traceability table

## 2026-09-20 — Buses approach a group-snap brace apex head-on (FR-027c)
What: the router's facing-direction constraint, until now supplied only by pins, is extended to a bus endpoint snapped to a pin group: its `escape` is the brace's outward normal (`busGroupBrace().out`), so the bus meets the apex along the direction the brace points instead of arriving broadside across the two splines. Two supporting changes came with it. (1) The A* search bounds are widened by each endpoint's **own** component, identified by a new `owner` refdes on the endpoint rather than by `hitComponent` on the endpoint point — a pin's grid point lies on the body outline and hits, but an apex sits `BUS_BRACE_DEPTH` clear of it and hit nothing, so a group-snapped bus never got loop-around room. (2) The live preview's snap-to-hovered-pin is gated to the Wire tool; `busTargetAt` never yields a pin target, so in Bus mode the preview had been drawing an escaped approach to a pin the click could not commit on.
Why: user reported that buses run into the curly brace at 90° while wires meet pins at 0°, and asked whether the pin-only special case should cover buses too. It should: the apex is a terminal with a facing direction exactly as a pin is, and `busGroupBrace` had been returning that normal as `out` all along — nothing needed computing, only plumbing through `routerEndpoint`. The two supporting changes are the same defect seen from other angles: every place the router's niceties keyed off "is this endpoint a pin" rather than "does this endpoint have a facing direction / an owning part". The search-bounds one had to land together with the escape, which further constrains the search and would otherwise have pushed more buses onto the straight fallback. Deliberately **not** in scope, both raised in the same review: `rerouteAttachedWires` (FR-099c) still ignores buses, and a bus started by clicking a component body still previews from the click point rather than the apex the commit will snap to.
Touches: FR-027a (preview/commit fidelity), FR-027c (facing direction beyond pins), FR-042a (apex approach); design §6.9, §6.9a

## 2026-09-20 — Memory file bindings are visible and editable in the properties panel (FR-114i)
What: the properties panel gains a **Memory** section for any instance with a `mem` block — kind and geometry, a ROM's content file, a RAM's save file and load-on-start checkbox, with Choose…/Clear buttons driving the same `openFileDialog` the New memory device dialog uses. Edits go through a new `setMemFileCmd`, writing the selected instance's `typeData.mem` only, one undoable action, disabled while simulating.
Why: user noticed a RAM's save file was nowhere in the UI. FR-114g had said the save file and load-on-start flag were "editable per placed instance" since 2026-07-08, but no editor was ever built — the specs were ahead of the code, and this closes the gap. The ROM's content file was silent on editing; the user asked for it to be editable too, so FR-114e now grants it. The section also makes FR-114h's derived paths inspectable: the creation-time tray line is momentary, the panel is permanent.
Touches: FR-114i (new), FR-114e (per-instance editability), FR-114g (names the panel); design §6.11, traceability table

## 2026-09-20 — examples/cpu: split the register RAMs onto their own save files
What: `core.json`'s U3 and U4 both named `regram.bin`; they now name `regram-U3.bin` and `regram-U4.bin`, the paths FR-114h would derive today. Patched as raw strings rather than by a JSON round-trip, which would reformat the whole file; the parsed structure was checked to differ only in those two values. The `.gitignore` rule widened from `/examples/cpu/regram.bin` to `/examples/cpu/regram*.bin` to cover the pair.
Why: FR-114h derives per-instance paths only when an instance is created, never at load, so this design kept the shared path that prompted the bug report. Harmless in practice here — neither instance sets `ramLoad`, so nothing ever read the shared file; the two only wrote it, with identical data.
Touches: nothing in `requirements.md` or `design.md`. Files: `examples/cpu/core.json`, `.gitignore`.

## 2026-09-20 — Every RAM instance gets its own save file, derived from its refdes (FR-114h)
What: generalized the morning's paste-only rule (FR-112a) into FR-114h — a RAM save-file path is now derived from the instance's reference designator wherever an instance is created: **placement** (a palette drop of a save-file RAM type) as well as paste. The type's `regram.bin` placed as `U12` becomes `regram-U12.bin`. `derivedRamFile`/`ramFileOf`/`takenRamFiles` moved to `model/design.js` beside `addInstance`, and `clipboard.js` now imports them instead of owning them. Refresh Types (FR-088) preserves an instance's `ramFile`/`ramLoad`, as it already did `romFile` — otherwise a refresh would put every instance back onto the metatype's one path. Loading a design never re-derives: stored paths are honored as saved, since the data lives in the file the design names.
Why: user request after the paste fix — "always derive the file name from the refdes". Placement had the identical bug: `addInstance` does `typeData: structuredClone(type)`, so two drops of one save-file RAM type produced two instances writing the same file.
Touches: FR-114h (new), FR-112a (reduced to a pointer), FR-114g, FR-088; design §6.6, §6.15, traceability table

## 2026-09-20 — Paste gives a copied RAM its own save file (FR-112a)
What: pasting a RAM whose `mem` block has a save-file path (FR-114g) now derives a fresh path from the new refdes — `regram.bin` pasted as `U57` → `regram-U57.bin`, same directory and extension, an existing `-U<n>` stem suffix replaced rather than appended to, a numeric `-2`/`-3` added if the derived name is already taken by another RAM. `ramLoad` carries over unchanged and a ROM's `romFile` is never touched. Each rewrite is reported to the message tray.
Why: user-reported bug. `pasteFragment` deep-cloned `typeData` verbatim, so a pasted RAM kept pointing at its source's save file and the two instances overwrote each other's contents at Stop. It happened to be harmless in the one design that exercised it — the CPU's parallel register RAMs, always written with identical data — and is not harmless in general.
Notes: also corrected a stale sentence in design §6.15 that described `pasteFragmentCmd`'s redo as re-running `pasteFragment`; it has replayed the first apply verbatim since the FR-011c high-water allocator landed (the code comment in `commands.js` had it right).
Touches: FR-112 (pointer), FR-112a (new), FR-114g (cross-reference); design §6.15, traceability table

## 2026-09-20 — Fit to Screen keyboard accelerator (bare `f`)
What: View ▸ Fit to Screen now has an accelerator, shown in its menu row and bound in the global keydown handler above the simulation lock (live while simulating, like the zoom keys). Supersedes FR-004b/FR-022a's former "Fit to Screen has no accelerator".
Why: requested as `Cmd+F`, which was implemented and **does not work** — Chrome holds `Cmd/Ctrl+F` for its find bar and never delivers it to the page, so `preventDefault` gets no chance to run. Rebound the same day to the unmodified `f`, chosen by the user: it matches the editor's existing menu-less canvas keys (`w`/`b`/`r`, FR-004c), involves the browser not at all, and leaves `Cmd/Ctrl+F` meaning find. This is the first accelerator with no modifier, so `accelLabel` grew a `plain` descriptor flag that renders the bare key.
Touches: FR-004b, FR-022a; design §6.11

## 2026-09-19 — examples/cpu: correct the stale jalr cycle count in the decoder comments
What: the TIMING FRAME header in all three decoder sources said `jalr ends at cycle 2 (3 clocks)`, which has been wrong since `jalr` grew its link write-back and became 5 clocks. Now `add/addi/lui/sw end at cycle 3 (4 clocks); nand/lw/beq/jalr at cycle 4 (5 clocks)`, with a note that jalr used to be 3. The same text is embedded three more times in `core.json` as FR-057 `typeData` snapshots, so those were corrected too — otherwise the editor would still display the old text.
Why: found while tracing `jalr`'s per-cycle control word out of the running simulator for the user. **Comments only — no equation, no behavior change.** Verified by reading the signals off the simulator rather than deriving them from the GAL algebra: `jalr` is fetch, setup, link (F := PC+1 via `/PCOE`), write-back (r[rA] via `/REGWE`), jump (PC := B register via `/RWE`) — five cycles, matching `check-cpu.mjs`'s EXPECT.
Notes: `core.json` was patched as raw strings rather than by a JSON round-trip, which would have reformatted the whole file; the edit was checked inert by confirming the parsed structure differs only in those strings. A `File > Refresh Types` and save will now regenerate identical text from the YAML. Also observed: `U31.IO23` reads U, but it is a spare pin in no net, so unlike the earlier `/MBUF` fault it drives nothing.
Touches: nothing in `requirements.md` or `design.md`. Files: `examples/cpu/components/type-INS-DCD.yaml`, `type-22VDCD2.yaml`, `type-22V003.yaml`, `examples/cpu/core.json`.

## 2026-09-18 — risc16test.asm: the check-cpu program as assembly source
What: `risc16test.asm` (repo root) is the assembly source for the ROM image `examples/cpu/check-cpu.mjs` has carried as its hand-built `PROG` hex table. Assembling it with `asm/a` reproduces that table word for word, verified across all 66 words 0000..0041. `check-cpu.mjs` gains one optional argument: with none it uses the built-in table exactly as before, and given a hex file (one 16-bit word per line, the format `asm/a` writes) it reads the image from there instead. `/risc16test.hex` is gitignored as generated output.
Why: requested by the user, and it exercises the newly-compiling assembler against a real target. **Content only — no system behavior changes, so no FR or design section is affected.** The hex table was unreadable as a program and had no source; now the two can be checked against each other instead of drifting silently.
Notes: the program needs `.space 0x38` to pad addresses 0009..0040, because the checker's expectations are keyed to `jalr` landing at 0x41 and the assembler emits a contiguous image where the JS built a sparse one. `lui r1, 0x40` rather than `lui r1, 1` is what produces the `imm10 == 1` the table holds — this assembler's `lui` takes a full 16-bit value and emits bits 15:6 (see the previous entry). Both runs pass every check, with identical instruction traces.
Touches: nothing in `requirements.md` or `design.md`. Files: `risc16test.asm` (new), `examples/cpu/check-cpu.mjs`, `.gitignore`.

## 2026-09-18 — asm/: RiSC-16 assembler imported and made to compile
What: `asm/a.c`, a two-pass RiSC-16 assembler, is added to the repo and brought up to modern C. It came from the RiSC-16 project by Bruce Jacob (University of Maryland), whose teaching ISA `examples/cpu` implements; it was pre-C99 source that no longer compiles. The build fixes are mechanical — add `<stdlib.h>`/`<ctype.h>` for the implicitly-declared `atoi`/`exit`/`strtol`/`isdigit`, convert four K&R definitions to prototypes, and give `main` its `int`. Four real defects were fixed at the same time: a **missing comma** in the `formats` table concatenated `"jalr" "lui"` into `"jalrlui"`, so neither opcode was in the operand-count table and `jalr r1` assembled silently as `jalr r1, r0`; undefined labels were assembled as the `-1` sentinel `get_label_address()` returns rather than diagnosed, so a typo'd symbol produced a wrong instruction with no message (new `label_address()` errors out, while `get_label_address()` keeps the sentinel for the duplicate-label probe that needs it); two `exit(0)` calls in `reg()` reported *success* on a register-validation failure; and a label alone on a line left `opcode == NULL`, which both passes dereferenced. Smaller: unchecked `fclose` on the output, `%d` for a `short`, `isdigit` on a plain `char`, and `readAndParse`'s recurse-per-comment-line turned into a loop.
Why: requested by the user. **Content only — no system behavior changes, so no FR or design section is affected.** The editor does not invoke this program; it is a standalone tool for producing ROM images by hand, the workflow `proposed-enhancements.md` §6 calls "the assembler gap".
Notes: no instruction encoding was altered. Two things about the file are worth having written down. `lui`/`movi` take a full 16-bit value and emit bits 15:6 rather than taking the 10-bit field directly as stock RiSC-16 does; this is deliberate and consistent with `lli`, which masks to 6 bits so that `addi`'s sign extension cannot reach the value. And the `sys`/`exc`/`halt` opcodes encode an extended-instruction space overlaid on `jalr` with a nonzero immediate (`EXT == JALR == 7`), which the `examples/cpu` hardware does not implement — it decodes plain RiSC-16 `jalr`, so those three assemble to instructions that *jump* rather than trap. They are aspirational against the current machine.
Touches: nothing in `requirements.md` or `design.md`. Files: `asm/a.c` (new).

## 2026-09-16 — examples/cpu: jalr's link half, completing the RiSC-16 ISA
What: `jalr` now writes PC+1 to regA as well as jumping, so all eight instructions are fully implemented. The user added two 74541 buffers (U32/U33) from `X3.PC-LO`/`PC-HI` onto the A-bus; U31's spare `IO22` becomes `/PCOE` to enable them. `jalr` grows from 3 to 5 clocks: cycle 2 asserts `/PCOE` with B:=0 so `F := PC` (already incremented at cycle 1, so it is the PC+1 the ISA wants), cycle 3 is the ordinary write-back to regA, cycle 4 jumps from the pre-loaded B register as before. Still inside the 5-clock envelope `nand`/`lw`/`beq` already use, so the machine's worst case does not grow.
Why: requested by the user, closing the one gap left by the previous entry — `X3.PC-HI`/`PC-LO` reached nothing, so there was no path from the PC into the datapath.
Notes: two wiring faults were caught by the regression check before they could mislead. The buffers' output enables were left on a net with no driver, and a GAL output reading U makes the simulator treat its buffer as possibly driving, so the floating enable poisoned the A-bus and every ALU result read U — the same failure mode as the `/MBUF` pin earlier. And the buffers were byte-swapped (PC bits 8–15 onto ALU bits 0–7), the fourth occurrence of that error in this design. `check-cpu.mjs` gained a case that proves the link value actually reaches a register rather than just watching the PC: `jalr r6, r2` links 0x0009 and jumps to 0x41, where `add r7, r6, r6` must produce 0x0012.
Touches: nothing in `requirements.md` or `design.md`. Files: `examples/cpu/components/type-22V003.yaml`, `examples/cpu/core.json`, `examples/cpu/check-cpu.mjs`.

## 2026-09-16 — examples/cpu: per-cycle instruction decode for U6, U15 and U31
What: the three decoder GAL22V10s in `examples/cpu` get `behavior:` blocks implementing the full RiSC-16 per-cycle decode, generated from one shared microcode table. Pin renames to make the outputs nameable and to carry the new controls: `IMM10/`→`/IMM10`, `IMM7/`→`/IMM7` (U15); `ENA/`→`/ENA`, `ENB/`→`/ENB`, `IO16`→`/BOE`, `IO17`→`/REGWE`, `IO18`→`/MBUF`, `IO19`→`OSA`, `IO20`→`OSB`, `IO21`→`/CYCLR` (U31); one `NC` input per part becomes `RESET`, and U6 gains a `Z` input.
Why: requested by the user. **Content only — no system behavior changes, so no FR or design section is affected.** Recorded here because the three files are part of the shipped example and because the decode rests on two properties of the system worth having written down somewhere: (1) only a *leading* `/` is stripped from a pin name when deriving its GALasm signal (`galasm.js` `NAME_RE`/`parseName`), so the four trailing-slash pins above could never appear on a left-hand side and had to be renamed before any equation could drive them; (2) GAL `.R` outputs and the 74163 both power up U, so a design with no reset built-in has no path to a defined state — `examples/cpu` had none.
Notes: the decoders are registered, so the control word in force while the counter reads n was latched from counter value n−1; a term written against CY=k produces the word active during cycle k+1. Instructions are variable length (jalr 3 clocks, add/addi/lui/sw 4, nand/lw/beq 5). Eight wiring problems in `core.json` were found and reported, and the user fixed all of them by hand in the editor: the unconnected Z flag; no reset; the ALU result reaching the B-bus byte-swapped; `/RWE` conflating the register-file write with two bus enables; `/MRD` conflating the RAM output enable with the read buffers; `X1.OSA`/`OSB` tied to a pull-up; `U7./CLR` sharing a net with `X3.LD/`; and, found only by running the machine, both immediate generators byte-swapped (the same error as the B-bus one) and `X1.CLK` wired to the F0 control line instead of the system clock, which meant the ALU F register never clocked. All eight instructions then verified in the slow simulator.
Touches: nothing in `requirements.md` or `design.md`. Files: `examples/cpu/components/type-INS-DCD.yaml`, `type-22VDCD2.yaml`, `type-22V003.yaml`, `examples/cpu/core.json` (the wiring fixes), and a new `examples/cpu/check-cpu.mjs` — an end-to-end regression check that runs the saved design in the slow simulator and asserts every instruction's fetch address, opcode, clock count and result, both branch directions, the sw/lw round trip, and that address 0 executes exactly once. Deliberately outside `runtests.sh`, which covers the system rather than the examples; run it by hand after editing the decode or the wiring.

## 2026-09-13 — GAL parts save their declared intent explicitly, load leniently, and report definition errors instead of refusing
What: New **FR-066i** — a GAL part saves each output OLMC's declared type as a per-pin `olmc: reg|comb` key, and pin 1's clock as an explicit checkbox writing `clock:`, both independent of the equations. New **FR-066j** — a GAL definition is rejected only for invalid YAML; every other problem is a *definition error*, collected at load or computed from the definition; the Edit dialog always opens, keeps what it cannot represent, and can always Save. New **FR-066k** (Errors tab and red status line), **FR-066l** (red placed instance and hover tooltip), **FR-066m** (Run, Generate C… and test-vector run/capture refuse a design with GAL definition errors through a modal naming the parts). **FR-066c/f/g/h** reworked (no Save gate, no refusal to open, a per-output comb/reg control in the term table, kept equations, the pin-1 rule keyed to the checkbox, a fourth tab). **FR-006b/FR-033b** (Edit item offered for project-local GAL22V10 only; no refusal), **FR-007a**, **FR-062d**, **FR-062e**, **FR-063a**, **FR-079b** amended for GAL leniency; **FR-080** extended to GAL output pins with no equation.
Why: reported by the user. "reg out" was never saved — both output kinds were `dir: out`, registered-ness inferred from `.R` — so a part blocked out ahead of its logic lost its output types on save, and its `clock:` line (emitted whenever any OLMC was reg) then contradicted the inference and the Edit dialog refused to open it, sending the user to hand-edit the YAML. The user's design process routinely leaves parts pinned out with no logic for long stretches, and wires a clock to them meanwhile.
Deciding: eleven questions were put to the user before the specs were touched.
  - **Format:** a per-pin `olmc` key rather than a new `dir` value, which every part, the DRC and both engines read. A pin without it keeps the old inference, so no file must migrate.
  - **Clock:** an explicit pin-1 checkbox, not derived from the output types.
  - **Gaps are not errors; conflicts are.** A declared output with no equation simulates at U (FR-080 extended). Counting gaps would make every part in progress red and the design unrunnable.
  - **Each output's equations carry their own comb/reg flag**, so a disagreement with the declared type survives Save and is reported, not silently normalized.
  - **Unrepresentable content is kept as written** and written back: equations the table cannot hold, unmodelled keys, off-skeleton pins.
  - **Leniency is GAL-only**; non-GAL files validate and reject as before.
  - **Red marks placed instances only**, not tiles; a bad part inside a sub-design is reported as that sub-design; Generate C and test vectors refuse too; Create still requires a part number.
  Calls made while writing the specs, not put to the user: content kept as written is a **load note**, not a definition error — otherwise the hand-written shared 22V574 (`.E`/`AR`/`SP`) would draw red for a limitation of the dialog; red replaces the **selected** color too, selection staying visible by line weight; and the Edit item's device test (formerly a refusal at open) moved into its eligibility.
Migration: `examples/cpu/components/type-22V003.yaml`, `type-22VDCD2.yaml` and `type-INS-DCD.yaml` get `olmc: reg` on every output pin, per the user; nothing else in them is changed.
Touches: FR-066i, FR-066j, FR-066k, FR-066l, FR-066m (new); FR-066c, FR-066f, FR-066g, FR-066h (rework); FR-006b, FR-033b, FR-007a, FR-062d, FR-062e, FR-063a, FR-079b, FR-080, data-model table, glossary (edit); design §6.3, §6.4, §6.13, §6.14, §6.17, §7.1, §7.6, §8, §9, §10, §11.

## 2026-09-09 — An `NC` pin is invisible to the design rule check by name, and repeated `NC` pins are distinct pins
What: **FR-124j** amended — the check now removes a pin named `NC` from its input **by name, independent of any no-connect mark**, alongside the marked pins it already removed. **FR-062f** amended to match (the auto-supplied mark now governs only the drawing) and gains a new bullet: repeated `NC` pins are **distinct pins**, each laid out, drawn, hit-tested and exported at its own declared position — only *saved references* may key a pin by name. `pinWorldPos`/`pinVisualPos` accept a pin record as well as a name, and `web/js/engine/ndl.js` merges a type's pins by `name`+`number` instead of by name.
Why: reported by the user against `examples/cpu/core.json`, whose U6 (a GAL22V10 with four `NC` inputs) drew **one** pin where four were declared and produced four identical R3 "undriven input" warnings. Two independent defects behind one symptom.
  - **The check.** FR-062f's auto-supply is placement-only, so U6 — placed before its type declared its `NC` pins — carried no mark and every `NC` pin reported as undriven. FR-062f had *accepted* that consequence, reasoning that a user who removes a mark has made a choice; but the placement-only rule hands the same finding to a user who chose nothing, and the finding is unactionable either way, since `pinAcceptsConnection` refuses to wire an `NC` pin, so it can never be cleared by connecting it. The mark is now the on-drawing annotation only. Removing it no longer brings the pin back into the report.
  - **The geometry.** FR-062f exempted `NC` from pin-name uniqueness on the grounds that "nothing may ever reference an `NC` pin" — true of *saved* references, but the renderer and the pin hit-test also resolved pins by name, through `pinWorldPos(inst, pin.name)`'s `find`. All four of U6's `NC` pins therefore resolved to the first one's `side`/`pos` and drew on top of each other, and `ndl.js`'s name-keyed type merge dropped three of the four pinout lines. The uniqueness exemption was reasoned about one layer too high; the fix is to pass the pin **record** wherever the caller is walking `typeData.pins`, and keep the name form for the saved-reference callers where it is sound by construction.
Also fixed, as a consequence rather than a decision: the duplicate findings. `pinInfo` is keyed `refdes.pinName` and so held one entry for four `NC` pins, but `unconnectedPins` is a list and held four — four R3 rows carrying byte-identical `refs`, which a single waiver would have covered.
Touches: FR-124j (edit), FR-062f (edit + new bullet); design §6.6 (`pinWorldPos`/`pinVisualPos` take a record or a name), §6.18 (pin merge key), §6.21/§6.22 (the `NC`-by-name filter, the canvas/hit-test record passing), §5 FR summaries for FR-062f and FR-124j; code `engine/drc.js`, `model/design.js`, `engine/canvas.js`, `engine/hittest.js`, `engine/ndl.js`.

## 2026-09-06 — Read a placed GAL's or sub-design's notes in the Notes pane
What: New **FR-125b** — **"View notes"** on the canvas context menu of a placed GAL instance or sub-design instance shows that component's notes **read-only** in the Notes tab; **FR-033b** gains the item, **FR-125** gains a mandatory pane title (`Notes for <subject>`, stated even for the open design's own notes) and extends its replacement-rebind rule to drop a borrowed subject, and **FR-125a** stops claiming that no surface shows a type's notes.
Why: requested by the user, as the half of FR-125 that was forgotten. Notes were readable only by opening the thing that owns them — a part's own dialog, a child's own sheet — which is a detour when the question is just "what does this chip do?", and it made the notes on an embedded part nearly write-only.
Deciding: four questions were put to the user before the specs were touched.
  - **Scope: GAL instances and sub-design instances**, not every type carrying a `notes` key. Those two are the components that *are* designs in their own right; a 74-series part's prose belongs to the shared library, not to this sheet. Eligibility is deliberately wider than "Edit part definition…" (FR-006b/FR-033b): a **shared-library** GAL offers View notes though it offers no edit, because reading is harmless where rewriting in place is not.
  - **Read-only.** Editing a borrowed subject would mean writing a YAML file or a design file the editor does not have open — a second write path, a second modified flag, and a second set of save rules. Authoring stays in the GAL dialog's Notes tab and in the child sheet's own Notes tab, which keeps the invariant that what this tab lets you *edit* is always the design you are looking at.
  - **A title in every case**, not only when the subject is borrowed. A label that appears only sometimes teaches a reader nothing about the case where it is absent, and the pane must never show prose whose owner is a guess. The tab strip's label stays the fixed "Notes" (FR-123).
  - **View ▸ Notes is the way back**, so the pane needs no return control of its own.
Two currency rules differ by kind, and the difference is the storage, not a preference: a **type**'s notes resolve from the loaded library by type id on every refresh (so an edit through the dialog updates the pane in place), while a **child design**'s notes are a **snapshot** of one file read (nothing notifies the editor when a file it does not have open changes; re-choosing the item is the refresh).
Touches: FR-125b (new); FR-033b (the menu item), FR-125 (pane title, borrowed subject dropped on replacement), FR-125a (notes are now shown somewhere); design §6.23, §6.11, §11 traceability; `chrome/notespanel.js`, `engine/interaction.js`, `app.js`, `index.html`, `css/style.css`.

## 2026-09-04 — Design notes: every design and every GAL part documents itself
What: New **FR-125** (design notes), **FR-125a** (component-type notes), **FR-066h** (the GAL dialog becomes tabbed); **FR-004a**, **FR-123**, **FR-066c**, **FR-066f** amended in place. A design carries a free-form plain-text `notes` string, additive-optional in the save file, edited in a new **Notes** tab of the docked panel area opened from **View ▸ Notes**. A component type carries the same field under the same key in its YAML; for a GAL part it is authored in the dialog, which is split into **Part / Logic / Notes** tabs to make room for it.
Why: requested by the user. A schematic records what a circuit *is* and no part of it records *why* — which choices are provisional, what the next change should be, why a signal is inverted here and not there. That prose was living in commit messages and in `todo-list`, neither of which travels with the design file or the part definition.
Deciding: four questions were put to the user before any spec was touched, and three of the four answers are load-bearing.
  - **A new `notes` key, not a widened `description`.** The request named `description`, but that key is already defined as a **one-line** summary (FR-104/FR-066b) and is consumed by the palette tile tooltip (FR-005a) and the properties panel's Documentation section (FR-105); multi-line prose would have flowed into a tooltip and a table row designed around a phrase. `description` keeps its meaning and its single-line input; `notes` is the new field, with the same name in both file formats.
  - **Dirty but not undoable.** A notes edit marks the design modified (FR-049a) so it cannot be lost, but does not join the undo stack: interleaving prose edits with schematic commands lets a canvas Ctrl+Z rewrite text under the caret. It also deliberately does **not** advance `designRev` — which would stale the DRC report (FR-124i) and re-derive the test-vector columns (FR-115h) on every keystroke — so `applyLive` (the waiver path, which does both) was the wrong tool and `setDesignNotes` is a third, narrower store method. §6.23 carries the three-way table that justifies it.
  - **Tabs now rather than later.** The dialog already had eight stacked regions inside a `92vh` box, three of them scrolling and competing for height; the notes area was what made a single column untenable. FR-066h is a presentation change only — no field added or removed, no validation, YAML, or save behavior touched.
  - Plain text, not Markdown: what the user types is what the file holds and what the next reader sees.
One asymmetry with the test-vector panel is worth recording. Replacing the design **closes** that panel through a guarded close (FR-115m, the OQ-002 fix of 2026-09-01) but merely **rebinds** the Notes tab. The difference is that the `.tv` is a second document with its own path and modified flag, which a replacement can leave pointing at the design it is no longer showing; notes have no path, no flag, and no existence apart from the design, so there is nothing left over to be wrong about.
Touches: FR-125, FR-125a, FR-066h (new); FR-004a (View ▸ Notes), FR-123 (tab kinds, labels, never-marked rule), FR-066c/FR-066f (notes field, tabs); design §6.23 (new), §6.16a (tab registry), §6.4 (tabbed dialog), §7.1, §7.2, §7.6, §11 traceability; `chrome/notespanel.js` (new), `store.js`, `chrome/dock.js`, `chrome/toolbar.js`, `chrome/dialogs.js`, `model/persist.js`, `app.js`, `index.html`, `css/style.css`, `srv/server/yamlparse.go`, `srv/server/types.go`.

## 2026-09-04 — "Edit part definition…" reaches a GAL part from its chip on the sheet
What: **FR-033b** and **FR-066f** extended in place (**FR-006b** cross-referenced). The canvas context menu on a component instance now offers **"Edit part definition…"** whenever that instance's type is a project-local GAL part — the same item, eligibility test, and dialog the palette tile has carried since 2026-08-14 (FR-006b), now reachable from the chip the user is looking at. The type is resolved from the **loaded library** by type id, never from the instance's placement-time `typeData` copy (FR-057), so an already-placed instance opens the current definition; an instance whose type is absent from the library offers no item. `interaction.js` decides the item applies and calls the same `onEditGalPart(type)` in `app.js` that the tile does.
Why: requested by the user after a diagnosis that turned out to be a misidentified file. The report was that the GAL editor "shows no equations" for `examples/cpu/components/type-22V-DCD.yaml`, presumed to be one of FR-066f's documented refusals. It was not: that file round-trips completely (nine outputs, two of them the `X * !X` hard-zero idiom that loads as "always 0"). The part actually opened was `type-22VDCD2.yaml` — same directory, same device, adjacent palette tile, similar name, and genuinely no `behavior:` block. The palette tile being the only entry point is what made that confusion possible: a tile is identified by its part number alone, whereas the instance on the schematic is the referent the user already has in mind.
Touches: FR-033b (component clause), FR-066f (entry points, dated note), FR-006b (canvas counterpart noted); design §6.11 (context-menu bullet), §6.14 (Edit GAL part flow entry), §7.1 (`projectLocal` row), §11 traceability (FR-006b, FR-066f gain `interaction.js`); `engine/interaction.js`, `app.js`.

## 2026-09-01 — A design replacement closes the test-vector panel (OQ-002 resolved)
What: **FR-115m**'s "Scope of the association" bullet and **FR-115h**'s column-tracking bullet reworked in place; **OQ-002** resolved. Renaming a design under an open panel still leaves the association alone (unchanged); *replacing* the design — File ▸ Open, a sub-design descend or Back (FR-100), File ▸ New, a project navigation (FR-121b), backup recovery (FR-093) — now **closes the panel** through the ordinary guarded close (Save / Discard / Cancel), and **Cancel abandons the replacement**, so the Open or New does not happen. One design's rows are never reconciled onto another design's columns. Implementation is a guard at the replacement sites rather than new state in the panel: `makeFileOps` gains a `beforeReplace` callback awaited immediately before every `store.replaceDesign`, `makeProjectOps` reaches it through `fileops.guardReplace()`, and `app.js` supplies `vecPanel.requestClose()`.
Why: the hazard OQ-002 named on 2026-08-02 — "a table derived from design B, bound to A.tv, is a footgun one Save wide" — fired. The user opened `examples/cpu/components/L4C381.json` (the ALU, whose `.tv` holds 45 inputs / 19 outputs / 66 rows of real expectations), opened the vector panel, then used File ▸ Open to switch to `test22V738.json` with the panel still open. `replaceDesign` bumps `designRev`, so `syncToDesign` treated a wholly different design as an edit of the first: it re-derived the columns (now bound to `A-1`…`A-14`, the second design's switches and indicators), reconciled the ALU's 66 rows onto them so every output cell defaulted to `X`, and set the modified flag — while `docPath`, derived once in `adopt()` and never again, still named `L4C381.tv`. One Save wrote the 22V738 bench over the ALU suite. The user's own report of the symptom was that switching designs "did not have any effect on the test vector editor", which is how it looks: the header still names the old file and the rows do not move, and only the column labels change.
Deciding: closing was chosen over re-adopting the new design's `.tv` because a panel is an editor of one document opened on one design — re-adopting silently swaps both the document and the table under a tab the user last touched for another purpose, while a close is a visible event that asks about unsaved work and leaves reopening to the user. The recovery for the incident itself was `git checkout` of the `.tv`; the file had never been committed in its damaged state.
Touches: FR-115m (Scope of the association), FR-115h (live columns govern edits, not replacement); design §6.16 (the guard and why it lives at the call sites), §12 (OQ-002 resolved, intro re-scoped); `chrome/fileops.js` (`beforeReplace`, `guardReplace`), `chrome/project.js` (`freshCanvas`), `app.js` (wiring), plus tests in `fileops`/`project`.

## 2026-08-31 — GAL logic is clicked into a term table, not typed as GALasm
What: New **FR-066g**; **FR-066c** and **FR-066f** amended in place. The New/Edit GAL part dialog's free-text `behavior` field is gone. In its place is a sum-of-products **term table**: one column per signal-bearing pin (pins 1–13 and the OLMC pins 14–23, `NC` excluded), one row per AND term, and a three-state `X/1/0` cycling button in every cell — the test-vector panel's idiom (FR-115o). An output's contiguous rows are OR'd; a positional **OR/done** drop-down (blank = done) appends the next term and a trailing **✕** deletes a row. Constants get their own per-output **equation / always 0 / always 1** mode (`= GND` / `= VCC`), each output gets a free-text note that round-trips as its `;` comment, and a read-only preview pane shows the exact GALasm the table will write, still gated by the one live `compileBehavior`+`validateStrict` check (FR-079b). Output polarity comes from the pin label alone (`/ENF` heads `/ENF = …`). A new pure module `web/js/engine/galeq.js` owns both directions of the translation and is keyed by **skeleton DIP number**, so relabeling a pin mid-dialog moves every term that names it.
Why: requested by the user, who edits these parts constantly and was hand-typing equations into a textarea — the slowest and most error-prone corner of the app, and the one place where a typo becomes a silent logic bug rather than a syntax error. Three of the answers that shaped it are worth recording because they are not obvious:
 - An all-X row is **empty**, not the always-true empty product. Every added row is born all-X, so the textbook reading would make an unfilled row drive its output true at Save. Constants therefore needed a control of their own, which is what the `always 0` / `always 1` mode is; it also gives `X = GND` a home, which the table otherwise could not express at all.
 - A term cannot name one signal in both polarities, which is exactly how `examples/cpu/components/type-22V-DCD.yaml` writes its two deliberately-dead outputs (`S2 = F0 * !F0`, `OSB = !F0*F0`). That single-term contradiction loads as `always 0` and saves as `= GND`; the same contradiction *alongside* other terms refuses to open, since it is not expressible.
 - Polarity lives in the pin label, per the user's preference for labeling active-low outputs `/OUT`. That makes `examples/cpu/components/type-22V738.yaml` — pins labeled `OUTCMB`, `INREGA`, … with equations `!OUTCMB = …` — un-openable by design rather than by accident: loading it under the label rule and saving would invert all nine outputs. It refuses with that reason, and the file is to be relabeled by hand (a migration that also touches the two designs embedding it, `L4C381.json` and `test22V738.json`).
Touches: FR-066g (new); FR-066c (logic clause + supersession note), FR-066f (behavior-parse refusals) amended in place; design §6.11 (the term table's model/emit/parse/DOM), §9 (new `galeq.js`), §10, §11.1; `engine/galeq.js` + `galeq.test.js` (new), `chrome/dialogs.js`, `css/style.css`.

## 2026-08-23 — Fix: a port driven only by a nested sub-design drew on the input side
What: **FR-094c** amended in place. An embedded sub-design instance now counts as a driver through its interface: a net touching an interface pin whose signal is `out` derives output, `bidir` derives bidir. The directions come from the instance's stored `iface` record (FR-099c) whenever it carries no resolved `typeData`, which is the normal state of a design being read as a *child* — `designInterface`'s read is one level deep and `resolveSubDesigns` does not recurse, so a **grandchild** is never resolved. One new helper, `resolvedByRefdes`, is the single indexer all three derivation entry points (`designInterface`, `portDirection`, `debugPorts`) build their `byRefdes` map with; the fill lands in that map only and never mutates the design, and an instance carrying real `typeData` — resolved, or a broken-link placeholder (FR-099a) — passes through untouched.
Why: reported by the user against `examples/cpu/core.json`, where the embedded `prog.json` (X3) drew its 8-bit `PC-LO`/`PC-HI` outputs down the **left** edge of the IC, mixed in with the clock and function inputs. Both are driven inside `prog.json` by the embedded ALU `X1` (`components/L4C381.json`), and in the raw child JSON that instance has `kind`/`childPath`/`iface` but no `typeData` at all — so `netContribDir`, which reads pin directions out of `typeData`, saw *no driver whatsoever* on those nets and fell through to the `in` default. Same failure shape as the 2026-08-19 pull-up bug and just as unappealable (FR-094d's override is dormant for a definite direction), with an extra tell: open `prog.json` itself and the nesting *is* resolved, so its own properties panel called the very same ports outputs — two views of one design disagreeing. `OUT` escaped only because its drivers (`U5`/`U6`) are ordinary parts, deriving `bidir` and taking the hand-set override.
Survey (all 23 designs under `examples/`, every interface signal classified before and after): exactly **five** signals change, all `in → out`, all of them genuine outputs driven by a nested sub-design — `cpu/prog.json` `PC-HI` and `PC-LO`, and `2-bit-adder.json` `bit0out`, `bit1out`, `carryout` (the same bug, previously unnoticed). Nothing else in the tree moves: no `.tv` binds any of the five, and `2-bit-adder.json` is embedded by nothing. `core.json` will report X3's interface as changed at its next open (FR-099c) and reroute the simple wires to the moved pins, which is the designed response to an interface change; the corrected `iface` is written at the next save.
Touches: FR-094c (sub-design clause); design §6.14 (`netContribDir`/`resolvedByRefdes`, interface resolution); `model/subdesign.js`, `subdesign.test.js` (nested out, nested bidir/in, no-`iface` fallback).

## 2026-08-19 — Fix: a pull-up made a port a definite output, unappealably
What: **FR-094c** amended in place. `netContribDir` now **skips weak drivers** — the pull-up and pull-down built-ins (FR-069/FR-070) — when deriving a port's direction, so a net whose only driver is a weak pull derives `in` rather than `out`. `builtins.js` exports `WEAK_DRIVERS` (a render-type set) beside the behaviors that return `weak: true`, and `subdesign.js` reads it, so the derivation and the simulator cannot disagree about what a pull-up is. A weak pull alongside a real driver is unaffected — the strong pin still decides, exactly as it does electrically (FR-083) — and a `bidir`/`tristate` pin still wins over both.
Why: found while surveying debug-input eligibility (FR-094g) and reported to the user. A pull-up is not a signal source; it is the idiom for *"input, idles high"* — an active-low reset or enable, a floating-input default. Reading it as an output was wrong in three places at once: the port sat on the output side of the embedded IC (FR-099), bound as an output column in test vectors (FR-115f), and could not be driven by hand. Worst of the three, it was **unappealable**: FR-094d's override applies only to a `bidir` derivation, so a port wrongly derived as a definite `out` gave the user no way to state their intent — verified, an override was inert. FR-094c's premise that a definite derivation is always trustworthy held for a real output pin but not for a pull-up, so the fix belongs in the derivation rather than in widening the override, which would have re-admitted the very disagreement between wiring and direction that FR-094c was written to end.
Survey (whole `examples/` tree, 21 designs, every port classified before and after): exactly **one** port changes — `cpu/PC.json` `A-4` "LD/", `out → in`, whose only driver is the pull-up `A-9`. `PC.json` is embedded by nothing and no `.tv` file binds that column, so nothing downstream moves; the port simply becomes a left-edge input and a clickable debug input, and its stale saved `portDir` is rewritten at the next save. Three unrelated pre-existing staleness cases were noticed and deliberately left alone (`hier-nand.json` A-3, `port-clock.json` A-3/A-5, each saved `in` while already deriving `out` before this change) — the derivation wins at every use, so they are harmless and self-correcting on save.
Touches: FR-094c (weak-driver clause); design §6.14 (`netContribDir`); `builtins.js` (`WEAK_DRIVERS`), `model/subdesign.js`, `subdesign.test.js` (weak-alone, weak-plus-driver, weak-plus-bidir).

## 2026-08-19 — A port's click cycle follows its direction: two states for an input, three for a bus
What: **FR-094g** reworked. The drive cycle is no longer one three-state loop for every port. A **bidir** port keeps `undriven → 0 → 1 → undriven`; an **in** port **toggles 0 ↔ 1**, its first click driving 0, and never returns to undriven. `debugPorts` now returns `{bits, releasable}` per port (`releasable === (dir === "bidir")`) and the FSM passes `releasable` through to the handler, so direction — derived once at Run — decides both whether a port is clickable and how it cycles. Undriven remains every port's power-on state either way; an `in` port simply cannot be clicked back to it.
Why: proposed by the user after living with the three-state cycle — the undriven step is a wasted click on input ports, which are the common case, and hand-clocking cost three clicks per edge. The justification is more than ergonomic: releasing exists so a port can let go of a shared bus, and only a bidir port is on one. An `in` port's net has no other driver — that is exactly what makes it `in` (FR-094c) — so its undriven state means only "floating", the condition the run started in, and is not a position worth cycling back into. The escape hatch needs no new setting: a derived-bidir port the user considers an input gets the toggle from the existing FR-094d override, which every other consumer of direction already reads. Confirmed on `examples/cpu/prog.json`: CLK, F0–F2, RD/ and LD/ all derive `in` and now clock one edge per two clicks, while the 16-bit OUT bus derives `bidir` and keeps its release step.
Touches: FR-094g (State/Interaction/Display bullets); design §6.11, §6.14; `subdesign.js` (map shape), `builtins.js` (handler), `interaction.js` (passes `releasable`), plus tests in all three.

## 2026-08-19 — Fix: a hand-cycled clock port never produced a rising edge
What: **FR-094g**'s drive cycle was reordered from `undriven → 1 → 0 → undriven` to `undriven → 0 → 1 → undriven`, and the order is now stated as normative in the FR, the design (§6.11/§6.14), and the handler's own comment. Two regression tests lock it: one on the handler's sequence, one driving a register's clock through the real handler and asserting an edge lands in each lap (it fails if the order is reversed).
Why: reported by the user against `examples/cpu/prog.json` — setting F2..F0 = 001 and cycling the CLK port left the A-8/A-9 indicators at their power-on U forever. Their guess was right: a rising edge is strictly `0→1` (FR-079), `Z→1` is not one, and the original order contained a `1→0` falling edge but *no* `0→1` — so clocking a design through a port was impossible by construction, not merely awkward. Reproduced headlessly on the user's own design (register stayed U through two full laps), fixed, and confirmed: the second click of each lap now commits, the ALU's zeros reach the F register, and both bar graphs read `00000000`. The edge detector was deliberately **not** touched — treating `Z→1` or `U→1` as an edge would change power-up behavior across the whole simulator and break parity with the generated C (FR-107); the bug was entirely in the order the new feature cycled through, which is why the fix is one line and one requirement sentence.
Touches: FR-094g (Interaction bullet, order now normative); design §6.11, §6.14; `builtins.js`, `builtins.test.js`, `sim.test.js`.

## 2026-08-19 — Ports become clickable debug inputs while a run is live
What: New **FR-094g**. During an interactive Run, a port on the sheet being run that nothing inside the design drives becomes a manual input: clicking its flag cycles it undriven → 1 → 0 → undriven, and the flag body carries that state in the indicator's colors (white 1 / black 0 / gray undriven). Eligibility is derived from the wiring like the direction is (FR-094c/FR-094d) — effective direction `in` or `bidir`, no off-sheet target (FR-101), root sheet only — and resolved once at Run into a `debugPorts` map published on the sim view. A multi-bit port (FR-071e) is driven per bit, each pentagon its own click target. The state is **run-time only** (FR-087b): it lives on the sim view's run-time instance copy as `portDrive`, is never persisted, never dirties the design, and is dropped whole at Stop with the indicator values. FR-087b was generalized in place to admit **conditional** interactivity and **sub-targets** within one object; FR-094e's "a port drives nothing of its own" gained its one exception; FR-094b notes the run-time body fill.
Why: requested by the user, working on a design intended for embedding. Its boundary is ports, which are passive, so exercising it by hand meant deleting the ports, wiring input switches to the stubs, testing, then putting the ports back — an edit to the design under test, and one easy to get wrong or forget to undo. The wiring already knows which ports nothing drives (that is exactly FR-094c's `in` derivation), and FR-087b already promised a general interactive-input mechanism that a new object joins with a handler and a render branch, so the feature is mostly the discovery that both halves were already there. Kept **out** of the design deliberately: the drive is not a property, has no properties-panel control, and is not saved — which is what guarantees a sheet embedded as a child can never smuggle a debug drive into its parent, keeps the C generator and FR-107 parity untouched (a generated program compiles the design as authored, where ports drive nothing), and leaves vector runs to their own stimulus (FR-115f), the scripted form of the same idea. `bidir` ports are admitted at the user's request; they are safe by default because *undriven* means "contributes no driver", not "drives U", so a port on a three-state bus contends with nothing until deliberately driven.
One deliberate exception fell out of it: **FR-087c**'s "input switches are not probe targets" rule does *not* extend to ports. Its rationale — a switch draws its own state, so probing shows nothing new — fails for a port, whose drawn state is its *drive*, not its net's *value*; an undriven port on a bus someone else drives is gray while the net carries a real level, and is exactly what a user enters probe mode to read. So a port click probes while probe mode is active and cycles the drive otherwise.
Touches: FR-094g (new); FR-087b, FR-094b, FR-094e, FR-087c (amended in place); design §6.8 (port render branches), §6.9 (qualified interactive hit + `{bit}` hit descriptor), §6.10 (`portDrive` on the run-time copy; `debugPorts` on the sim view), §6.11 (`INTERACTIONS` port entry, handler signature), §6.13 (behavior `ctx.drive`, view publication), §6.14 (`debugPorts` helper — the new block), §7.2 (why `portDrive` is not in the save format), §10, §11.1.

## 2026-08-15 — Fix: probing a sub-design read Z on every interface pin
What: `flatten` now carries a `pinAliases` map (`<X-refdes>.<pin>` → the flat pin it stitched to) and `buildSimulation` aliases those onto their nets, so `valueOfPin` answers for an embedded instance's interface pins. No requirement changed: FR-087c already said "an embedded sub-design instance shows the values of its **interface pins**" — the code had never implemented it, so the specs were right and the code was wrong. Design §6.14 gains the map.
Why: reported by the user against examples/cpu, where probing the L4C381 sub-design showed Z on every input and output, including FTAB and FTF wired to a plain pull-up. flatten replaces the instance with its contents, so `X1.FTAB` names no component in the flat design and `valueOfPin`'s no-net default — which is Z — was what came back. Nothing was electrically wrong: the parent's wire had been stitched to the child port and carried the right value the whole time; only the readout was blind, which is why nothing else (parity, vectors, the DRC) ever noticed. Confirmed on the user's design: 29 interface pins, 0 still reading Z after the fix.
Touches: no FR change; design §6.14 (interface-pin aliases). Regression tests in `subdesign.test.js` (the map is recorded, including every bit of a multi-bit signal) and `sim.test.js` (the pin resolves; an alias never shadows a real pin).

## 2026-08-15 — Fix: a second edit of a GAL part started from a stale snapshot
What: the palette tile's context-menu handler (FR-006b) passed the `ComponentType` object captured when the tile was built; it now passes the type's `id`, which the callback resolves against the live library at click time. No requirement changed — design §6.11 and §6.14 restate the rule as identity-not-snapshot.
Why: reported by the user against the just-shipped FR-066f editor. Editing a part and saving replaced the library entry and re-rendered the tile's label, but the listener's closure still held the pre-edit object, so reopening the editor showed the part as it stood before the edit. Worse than a stale display: pressing Save on that dialog would have written the old definition back over the file and refreshed instances to the old pins, silently reverting the user's work. The class of bug is gone rather than patched — nothing holds a type across time now. Not unit-testable in this suite (no DOM, §11.2); verified in the running app by editing, saving, reopening, editing again, and confirming both edits compounded on disk.
Touches: no FR change; design §6.11 (palette tile menu), §6.14 (Edit GAL part flow).

## 2026-08-14 — Editing an existing GAL part in the app (round-trip New GAL dialog)
What: The New GAL part dialog (FR-066c) becomes an **editor** as well as an author. New **FR-066f**: right-clicking a project-local GAL tile offers "Edit part definition…", which reopens the same dialog populated from the part's loaded definition, saves the edit back over its YAML, and immediately runs a type-restricted Refresh Types (FR-088) over the open design as one undo step. New **FR-006b**: palette tiles gain a context menu (the canvas's `openContextMenu`, reused), presently carrying that single item and shown only when there is an item to show. **FR-007a** reworked from create-only to **create-or-update**: the request states its intent (`mode`), an update may rewrite only a file under the current project's `components/` addressed by an existing `id`, and the shared library stays unwritable from the app (404 for an unknown id, 403 for a shared one). ComponentType gains scan-set `projectLocal` provenance (§7.1) so the merged client library can tell an editable part from a shared one. Out of scope by decision: shared-library parts, GAL families other than the 22V10, NEW MEM round-trip, and deleting a part.
Why: requested by the user after developing GALs by editing the YAML in vi and refreshing — a workflow that exposed two editor bugs (both since fixed) precisely because nobody had specified what should happen when a definition changes under placed instances. Pulling the edit into the app makes the app the thing that knows an edit occurred, so it can validate the result against the same strict GALasm gate a create passes and push the consequences to the sheet in one step, instead of discovering them later at a Refresh. The dialog **refuses to open** any definition it cannot faithfully reproduce (wrong device, off-skeleton pinout, unmodelled keys) rather than silently reducing the file to what it understands — the price of Save rewriting the file whole, and the reason a comment-carrying part stays an editor-owned file.
Touches: FR-066f (new), FR-006b (new), FR-007a (reworked: create-or-update), FR-066c (cross-ref to the editor), FR-121i (new "Editing scope" bullet), §7 ComponentType provenance; design §6.2 (`ScanProjectComponents` provenance), §6.4 (endpoint `mode`, update handling), §6.10 (type-filtered RefreshTypes), §6.11 (palette tile menu, shared menu renderer), §6.14 (the Edit GAL part flow), §7.1 (`projectLocal`), §10, §11.

## 2026-08-14 — Refresh Types drops stale connections instead of skipping the instance
What: **FR-088** reworked. A pin referenced by a wire or bus connection that no longer exists in the new definition no longer skips the instance whole: the refresh proceeds and the stale reference is **dropped and reported** — a `pin`/`connector` vertex demoted to a free vertex at its last-known point (its wire left on the sheet, dangling and re-attachable), a bus group connection dropped whole, never per-bit. A `renderType` change remains the one skip. `refreshInstance` returns `{ok, dropped[]}` so the command can report each drop and **undo can restore connectivity**, not just `{typeData, overrides}` as before. The action also accepts a type-id filter, which is what an FR-066f save dispatches.
Why: requested by the user as part of the GAL-editing work. Skipping was the conservative answer while an external editor was the only way to change a definition, but it made one situation have three different answers — a vanished pin dropped its connection at load (FR-060d) and on a child interface change (FR-099b), yet here declined the new definition — and it left the instance in exactly the condition Refresh Types exists to end: silently out of date with the library, its staleness visible only in a tray message. The FR-099b remedy (dangle, don't delete) was chosen over FR-060d's harsher one (drop the conductors too) because a user who just renamed a pin wants their routing back, not re-drawn; FR-060d's severity is justified by a structurally untrustworthy file, not by an intentional edit. Consequence, settled by the user the same day: the **batch** tool `web/tools/refresh-types.js` was written on the premise that a refresh cannot alter connectivity (it rewrites only `typeData`/`overrides` and leaves each file's derived `nets` alone), so `refreshInstance` gains a `{noDrop: true}` option reproducing the old skip, and the tool **declines and reports** any instance whose refresh would break a connection while still refreshing the rest of the file. The asymmetry is intentional: an unattended batch job may not silently unwire a design it is showing no one, and the interactive refresh may not silently leave one stale — a declined instance is fixed by opening the file in the editor, where the drop happens in front of a human with undo available.
Touches: FR-088 (reworked in place); design §6.6 `refreshInstance` (+ the batch tool contract), §6.10 `RefreshTypes`, §9, §11.

## 2026-08-13 — Refresh Types keeps a multi-bit port's width, and checks bus groups
What: `refreshInstance` (FR-088) now regenerates a `portN`'s width-driven pins/pin group/footprint from the instance's own `width` instead of copying the library prototype's palette default, joining `mem.romFile` as per-instance state that rides in the copied type data; and its structural-compatibility check now covers bus **group connections** (`bitMap`), not just `pin`/`connector` vertices — a group connection naming a vanished pin skips the instance whole.
Why: Refresh Types on examples/cpu shrank the 16-bit port A-38 to the prototype's 8 pins, after which its own group connection still named P8..P15 and `busGroupBrace` threw "unknown pin P8 on A-38" on every canvas frame. Same shape as FR-099b (2026-08-10), which closed the identical vertex-only gap on the sub-design side; FR-088 already *said* "wire or bus connection", so the missing group-connection check was code lagging the spec. The width fix is the root cause and also self-repairs an instance a previous refresh already shrank (A-33 in examples/cpu), since `width` survived the clobber; the group-connection check is the general guard for any type whose pins vanish.
Touches: FR-088 (edited in place); design §6.6 `refreshInstance`.

## 2026-08-13 — Refresh Types keeps a note's auto-sized footprint
What: `refreshInstance` (FR-088) re-derives a text note's width/height from the instance's own text (`noteSize`, FR-071f) instead of copying the library prototype's empty-note 4×2 minimum — the third field of the copied type data that is really per-instance state, after `mem.romFile` and the portN width.
Why: found while fixing the portN width above; the same wholesale-copy defect, differing only in that a note has no pins, so it collapsed silently on the sheet rather than throwing. A collapsed note recovered its size only when next edited.
Touches: FR-088 (edited in place); design §6.6 `refreshInstance`.

---

## 2026-08-11 — No-connect marks, and `NC` as a reserved pin name
What: A new lower-region palette tile — a small **X** — that attaches to a component pin and declares it deliberately unused; a pin so marked vanishes from the design rule check. The mark is **not an object**: it is a list of pin names on the marked instance (`ncPins`, additive-optional, no format bump), so it cannot detach and rides along with move, rotate, copy/paste, and delete. A mark and a connection are mutually exclusive in both directions. Separately, the pin name `NC` becomes reserved library-wide for "no connect": any component may declare it, it is the one name exempt from within-file uniqueness (nothing may reference it), it is inert (no connections, no pin group, not `clock:`, rejected in `behavior:`), and placing an instance auto-supplies a mark on each `NC` pin — at placement only, never retro-applied by Refresh Types. GAL parts declare one by typing `NC` as the pin's label (FR-066c). Forced the relay's normally-closed contact to be renamed **NC → NCC**, a breaking change for saved designs that wired it.
Why: requested by the user. A 22V10 authored through the New GAL part dialog always carries all 22 signal pins, so every unused input reports as an undriven input (R3) on every check — the noise the DRC's waivers (FR-124e) exist to control, but paid over and over for a fact the *part* already knows. Declaring the pin unused in the part definition states it once, and the X states it on the drawing, where the reader of a schematic looks. Kept deliberately distinct from a waiver: a waiver suppresses a finding in a session-local report, a mark removes a pin from the check's input and is visible on the sheet. The attach-by-field decision (over a pull-up-style built-in object) is what keeps the feature small — attachment is identity rather than geometry, so nothing about instances, refdes allocation, flattening, the C generator, or the exporters changes; an object-shaped mark could drift off its pin while still being drawn.
Touches: FR-071i (new), FR-062f (new), FR-124j (new), FR-071h (relay pin rename, superseded in place), FR-006a (pin-target drop exception), FR-066c (`NC` label in the GAL dialog), §5 data table, glossary; design §6.22 (new), §2.1, §6.3, §6.8, §6.11, §6.13, §7.2, §7.4, §7.6, §8 (two decision rows), §10, §11.

---

## 2026-08-10 — FR-099b covers bus group connections, not just wires
What: `resolveSubDesigns` now also sweeps the parent's bus **group connections** after resolving a sub-design's interface: one whose `bitMap` names an interface pin the child no longer exposes is dropped whole (never per-bit — that would silently change the bus's topology), leaving the bus and its endpoint vertex dangling, with a tray report. It already did this for `pin`/`connector` vertices; group connections are the only other place a `(refdes, pin)` reference lives (§7.2), so the sweep is now complete.
Why: reported by the user — opening `examples/cpu` threw `unknown pin Out0-70 on X1` at `design.js:309` on every canvas frame, leaving the application unusable. The child `L4C381.json`'s multi-bit ports had been renamed (`Out0-7`/`Out8-15` → `OUT-LO`/`OUT-HI`), so the parent's two bus group connections named pins that no longer existed, and `busGroupBrace` resolves every `bitMap` pin per frame. The load-time repair that would have dropped them (FR-060d, `repairStructure`) deliberately exempts sub-designs, because their interface is not resolved until after that repair runs — and the resolve step then rewrote only vertices, so nothing ever caught the group case. Exactly the deep-in-the-render-loop throw FR-060d's drop-and-report rule exists to prevent. Not caused by the FR-121j import work.
Touches: FR-099b (in-place: states that both connection kinds are covered, and the drop-whole rule); design §6.14 (new "Stale-attachment rewrite" bullet, replacing the passing mention under FR-099c), §11 (two unit tests).

---

## 2026-08-09 — File ▸ Import Block: closure-aware cross-project reuse
What: New File menu item copying a design from another project into the current one along with its **dependency closure** — the sub-designs it embeds and the peer sheets it reaches (both transitively), the source project's `components/*.yaml` for every type id it references, and every relatively-referenced ROM/RAM data file. All-or-nothing and never overwriting: any destination-file collision, or an imported type id already present in the destination project or the shared library, refuses the whole import with nothing copied. The closure walk lives in the client (it owns the save format); one new `POST /api/v1/project/import` endpoint preflights collisions and copies byte-verbatim (it owns the library and the filesystem).
Why: option B of four laid out in a scratch note (`subcomp.md`, 2026-08-06, removed with this change now that the direction is settled — design §8 carries the surviving comparison), chosen by the user. A composite already exists — a sub-design — but it is referenced by *path*, so it is reusable only inside the project that defines it; today reuse is a hand file copy that silently omits dependencies. The note's central finding is that the feared infinite regress ("a component's children need a nested `components/`") comes from references being paths, not from composition, so nesting is never the answer. Import introduces **no new reference kind** — copies land as ordinary project files — leaving the save format, the project boundary, flatten, DRC, and cgen untouched, and it produces the closure computation a shared id-referenced block library (option C) would need. Its accepted cost is drift: a copy is a fork with no link to its source. Options C and D are recorded as not-now / rejected in §8.
Touches: FR-121j (new), FR-004a (File menu list); design §6.19 (`blockClosure`, `importBlock`, api client), §6.5a (`ImportBlock`, `ErrImportCollision`), §6.4 (`/project/import` row + prose), §6.2 (`ProjectComponentFiles`, shared `scanComponentDir`), §6.11 (menu item + disable rule), §8 (two new decision rows: the option A–D trade, and client-walks/server-copies), §9, §10 (FR-121j row; FR-121i row backfilled), §11.

---

## 2026-08-09 — Registered feedback reads the register, not the pin
What: In a GALasm behavior block, a literal naming one of the instance's own `.R` outputs now reads that macrocell's presented value (register XOR the LHS negation, ignoring `.E`) instead of the value resolved on the pin's net. Implemented in both engines as a per-entity feedback snapshot taken at the top of each step, so the fed-back value keeps the one-unit delay it had through the net and every enabled, unconflicted read stays bit-identical.
Why: A registered output carrying an `.E` enable could not hold its contents. With the outputs tri-stated the hold term `Qn.R = CLR * EN * Qn` read whatever else drove the net, so every clock edge reloaded the register from a foreign driver. Found while writing test vectors for the `L4C381` example: its A and B input registers (22V574) are deselected by the 22V738 bus decode whenever the operand bus is sourced elsewhere, and the free-running clock then overwrote them with the bus contents. No real registered GAL macrocell does this — its array feedback is tapped from the flip-flop, ahead of the output buffer.
Touches: FR-079e (new; supersedes the pin-net feedback rule, FR-081a wording unaffected); design §6.13 (new `sim.js`/`cgen.js` feedback-snapshot bullet), §6.17 (`regprev_<tag>[]` in `gen_latch`/`litExpr`), §11.

---

## 2026-08-06 — Open Project can reopen an empty project
What: `openProject`'s no-main-design path now lists the project root before deciding what to show. If the project holds at least one root-level design file, the rooted open-design picker appears as before (cancel still cancels the whole action). If it holds none, no dialog appears at all: the project becomes current and the canvas is replaced with a fresh design named after it — the same ending `newProject` has. A `listDir` failure falls back to presenting the picker.
Why: reported by the user, who created a project, exited before saving any design, and then could not reopen it. §3.1 A9 had recorded "a project with no designs cannot be made current via Open Project" as an accepted consequence of the cancel semantics, naming New Project as the flow for empty projects — but `CreateProject` refuses an existing directory, so New Project could not re-enter one either, making the state permanent and escapable only by deleting the folder or hand-dropping a design into it. Fixing the dialog away rather than making its cancel commit keeps cancel meaningful where it still appears (the user picked the wrong project); the empty picker had no meaningful cancel to preserve.
Touches: FR-121b (in-place rework of the Open Project sentence); design §3.1 A9 (2026-08-06 amendment to the 2026-07-12 resolution), §6.19 (`openProject`), §11 (unit and manual test plans).

---

## 2026-08-05 — Example designs brought up to formatVersion 3
What: `node web/tools/refresh-types.js examples/` run across the whole directory, taking the eleven designs still on `formatVersion` 2 up to 3 — the `migrate()` bump plus the appended `refCounters` block — and rewriting `hier-nand.json`, `hier-nand-demo.json`, and `uart-demo.json` from 1-space to 2-space indent (the server's design-write format, §6.5), which is why those three churn whole-file. All eighteen examples are now v3.
Why: requested by the user as its own commit, having surfaced as incidental churn while refreshing the two 74V581 designs above — the tool rewrites every design under `examples/`, so the pending migrations came along uninvited and were reverted there. Purely mechanical: the designs are semantically identical, with `components`, `wires`, `buses`, `vertices`, and `nets` deep-equal before and after and only `formatVersion` and `refCounters` differing. Connectivity is untouched by construction (FR-088 refreshes `typeData` and `overrides` only). Full suite green, 27/27 parity.
Touches: no FR or design section (example data only). Eleven files under `examples/`.

---

## 2026-08-05 — 74V581: `Ovfl` restated as the sign rule, 138 product terms down to 6
What: the `Ovfl` equation is rewritten from the 138-term `C4 :+: C3` splice (3732 characters — the whole `Cout` sum XORed with the whole `F3` carry group) to six products that state the textbook rule directly: *the effective operand sign bits agree and the result sign disagrees with them*. The effective MSB pair is (`A3`, `B3`) for `A plus B`, (`A3`, `/B3`) for `A minus B`, and (`B3`, `/A3`) for `B minus A`, so each mode contributes two terms and the mode gating is visible in the equation instead of buried in the splice. The new form reads `F3` — the part's own combinational output — back as an input, which is what removes the need to restate the carry chain; the part's other equations are untouched.
Why: requested by the user, who suspected the flag was wrong under `A plus B`. It was not: the outgoing equation verified 4096/4096 both against `C4 XOR C3` and against an independent signed-range reference, at the equation level and end-to-end through the simulator on `examples/test381.json`. The real defect was intelligibility — the 2026-07-29 entry below notes the equation was *spliced, not derived*, and the result was a line no reader could check by eye or maintain. The new form is verified 4096/4096 identical to the old one through the simulator, including with `F3` left unconnected (the feedback then reads the pin's own single-node net, per the 2026-07-28 fix below), and the full suite is green with 27/27 C-generator parity — `notL4C381.tv` exercises cascaded slices with real vectors. Known tradeoff, noted in the file: the feedback costs `Ovfl` one extra unit step to settle (FR-078), which is invisible because both engines step to quiescence before sampling, and it makes `Ovfl` follow `F3`'s *net* should that net ever be externally driven. Pin feedback is established practice in the library (74163 `RCO`, 7474 `1QB`, 74245); this is the first combinational instance.
Touches: no FR or design section (component data only, as with the 2026-07-29 entry below). `srv/components/74V581.yaml` and the embedded copies in `examples/test381.json`, `examples/notL4C381.json`.

---

## 2026-08-05 — Stop drops the simulation display view whole
What: Stop (FR-076) now discards `state.sim` instead of retaining it. Clicked switches revert to their specified settings, indicators and 8-wide bar graphs return to `?`/gray, conflict strokes clear, and the probe reading and target clear — all in one `store.setSim(null)`. `setSim(null)` clears `state.probe` too, so no path can leave a reading with no simulation behind it. `clearSimView()` on the first design-modifying dispatch stays, now reached only by an edit during a held vector run (FR-115h), which is the sole remaining producer of a view over an unlocked design.
Why: requested by the user, the same day as and directly downstream of the run-time-switch-state change below. Once a clicked switch reverts, retaining the run's values would put indicators on screen showing a state that is not a function of the switch positions drawn beside them — the inconsistency is worse than the loss. Chosen over reverting switches and indicators alone: a frozen probe reading and red conflict strokes are equally values from a run whose inputs are gone. Post-run inspection moves to the live states that were always better at it — paused/single-stepping (FR-076a), a settled combinational design (FR-085), and a held vector row (FR-115l).
Touches: FR-085, FR-068, FR-071d, FR-087a (lifetime clause), FR-087c (Stop clause); design §3 (FR-068 catalogue), §6.8 (sim view / design-time draw), §6.10 (transient sim state, probe, live inputs), §6.13 (`stop()`, display view), §6.16 (`vectorHold` rationale)

---

## 2026-08-05 — A switch click during a run sets run-time state, not the design
What: a sim-time click on an input switch (FR-087a) no longer writes `inst.switchState` or dirties the design. The persisted field becomes the switch's **specified setting** — the design's initial condition, editable only in the properties panel — while the click mutates a run-time copy of the instance held in the transient sim view (`state.sim.inputs[refdes]`), via a new store mutator `setLiveInput(inst, mutate)`. The sim reads the copy ahead of the instance through a new `buildSimulation({ liveInputs })` accessor, and the renderer's switch branch draws the effective state. Lifetime is the sim view's: every Run starts from the saved settings, and after Stop the switch keeps the position the run ended on until the next design modification drops the view (so the retained indicator values and the inputs that produced them revert together). `applyLive` stays, now with waivers (FR-124e) as its sole caller.
Why: requested by the user. Open a design, Run, flip switches to exercise it, Stop — and the design was dirty, with the toggles baked into `switchState` and not undoable (they bypass the undo stack by design), so every run ended in a save-or-discard decision and a save silently rewrote the switch settings the design was authored with. The user's intent is the opposite: specify the switch settings in the design and have a run start from them every time. This was a design-process oversight, not code drift — FR-087a said "updates the switch's persisted state ... and marks the design modified"; the code did exactly that.
Touches: FR-087a, FR-087b, FR-071c, FR-020c, FR-124 (stale FR-087a cite), FR-124e (precedent note); design §3 (FR-071c catalogue), §5.2 (DRC boundary), §5.3-adjacent FR-124e summary, §6.8 (switch branch), §6.9 (lock exception), §6.10 (live inputs / `applyLive`), §6.11 (`INTERACTIONS`, switch state), §6.13 (behavior ctx, interactive inputs, display view), §6.14 (flatten sharing rationale)

---

## 2026-08-04 — Test-vector panel: drop the IN/OUT/IO band, stick the label row
What: the table's second header row (the `IN`/`OUT`/`IO` spanning band) is removed, and the surviving column-label row is `position: sticky` at the top of the scrolling table so it stays readable as the vector rows scroll under it. `bucketSpan`/`itemSpan` go with the band — it was their only caller — and the table now sets no `colSpan` at all.
Why: requested by the user. The panel is a tab in the docked area whose height trades against the schematic (FR-115n), so a header row that only repeats what the column tints already say is the wrong use of two of the ~dozen visible rows; and past the first screenful of vectors the column names had scrolled away entirely, leaving a grid of bare `0`/`1`/`H`/`L` cells. The bucket boundary survives on the label cells' own tints, which are now its sole signal.
Touches: FR-115q (new); design §6.16 (Satisfies, the colour rule, grouped-hex plan, new "One sticky header row")

---

## 2026-08-04 — Probe: a click under a held vector run reads, it does not select
What: the probe click is routed by a new pure `probeClaimsClick(state)` (`tool === "probe" && (simulating || vectorHold)`), tested independently of the read-only lock and called from both the locked and the unlocked click paths.
Why: reported from use. Under a held vector run the Probe button appeared and the probe cursor came up, but a click showed the component's property sheet instead of a reading. `onPointerDown` handled the probe only inside its `isReadonly()` branch, and FR-115h (2026-08-02) collapsed `isReadonly()` to `simulating` alone — so a hold, which is not a locked state, never reached it and fell through to ordinary selection. FR-087c has required the probe under a hold since it was written; only design §6.9's description (and the code) said "the lock branch".
Touches: FR-087c (no change — code drifted from it); design §6.9 (probe mode)

---

## 2026-08-03 — DRC R7: a group-snapped bus end is not a dangling end
What: R7 excludes every vertex named by a bus's `groupConnections[].vertex`. It reported "every `kind: "free"` vertex a conductor references"; a snapped bus end is one of those.
Why: reported from a real design. `examples/notL4C381.json` produced **71 R7 findings, 69 of them ordinary bus-to-component connections** — and since the coordinates in the message point at a brace apex that looks perfectly normal on screen, the report was unreadable. `planBusEndpoint` (§6.9) returns `spec: { kind: "free" }` for a component target and records the connection in `groupConnections`; `snapBusGroup` never touches the vertex kind. So *every* group-snapped bus end in *every* design is a `free` vertex, and R7 as implemented fired on all of them. The vertex kind answers "who owns this position" (§7.1a), never "is this end connected" — FR-124a always said **free in space**, which a snapped end is not. Group snap is the only connection that leaves the vertex kind alone, so it is the only exclusion needed. After the fix the design reports the 2 genuinely loose ends it has.
Touches: FR-124a (R7 note); design §6.21 (R7)

---

## 2026-08-03 — DRC: every finding message names its own rule
What: a finding's `message` now ends with `(rule Rn)` — `Undriven input U5C.A: it is connected to nothing (rule R3)`. Appended once in the engine's `finding()` constructor, so it reaches the report rows, the Copy text, and anywhere else a message is read.
Why: requested by the user for debugging. The report already shows the rule id as its own column (FR-124d), but a message quoted or copied out of that context lost it, leaving no way to tell which of ten rules produced a line. The duplication inside the report is accepted deliberately: the column is for scanning a list, the suffix is for a message that has left the list.
Touches: FR-124c (message shape); design §6.21 (`Finding`)

---

## 2026-08-03 — DRC menu item: the Tools-menu disable rule, as it actually is
What: FR-124's enablement clause is corrected. The Design Rule Check item is disabled by **`isReadonly() || noProject`** — the predicate Generate C… (FR-116) and Export… (FR-119) really use — not by `simulating || vectorHold`.
Why: found while wiring the toolbar. FR-124 asserted that Generate C… and Export… are disabled while a test-vector run is **held**, and specified the new item to match "exactly". They are not: a held run leaves `simulating` false, `vectorHold` is read only by the Run/Stop button, and all three items stay live. Rather than invent a hold-disable for the new item alone (which would have broken the very "one rule for the whole menu" the FR asked for) or change FR-116/FR-119's behavior as a side effect of an unrelated feature, the item shares the real predicate and the FR now describes it. Waiving during a held run is harmless regardless: `applyLive` bypasses the read-only lock by design (FR-087a).
Touches: FR-124 (enablement clause); design §6.21 (toolbar wiring)

---

## 2026-08-03 — DRC R4: which nets count as 1 bit
What: R4's exemption test is stated as **"exempt exactly when the net carries no `wire:` lane"** (a net living purely inside buses is a bus lane). It was stated as "any `bus:` lane exempts the net", which is superseded.
Why: the two forms disagree on the case §6.21 and §11.1 both call out explicitly. A lane broken out of a bus (FR-043a) reaches its pin over a wire, so its net is `["wire:w1", "bus:b1:2"]` — under the old test the `bus:` lane exempted it, while the same section's closing note and the §11.1 test list both require it to fire. Verified against `buildNets` before choosing. The chosen form keeps D4a's intent (a group-snapped bus lane never fires, so no design is flooded by its data bus) and still checks a lone control line however it was tapped.
Touches: FR-124a (R4 narrowing paragraph); design §6.21 (R4)

---

## 2026-08-03 — DRC: the multi-bit port is a port too
What: the DRC's driver classification (§6.21) puts `renderType: "portN"` (the multi-bit port, FR-071e) in the `port` category beside `renderType: "port"` (FR-094), and the `port` category now suppresses R1 as well as R3/R4/R9.
Why: found while implementing the classification pre-pass. Both port built-ins declare `bidir` pins, and the 1-bit port avoids the `strong` category only because `port` is tested first; the literal `renderType === "port"` test would have left a multi-bit port `strong`+`load`, so a plain output feeding one would have been reported as an R1 `out + bidir` output fight — a false positive on correct wiring, and precisely the class of error the pre-pass was introduced to disarm. FR-124's "a port is a sheet boundary, not a defect" was always width-agnostic in intent.
Touches: FR-124 (scope clause); design §6.21 (classification table + rationale)

---

## 2026-08-02 — Design rule check (DRC): an on-demand checker, its report tab, and persisted waivers
What: a new feature, FR-124…FR-124i. **Tools ▸ Design Rule Check** (the **Simulate** menu is renamed **Tools**, FR-124h) runs ten rules over the current design's netlist and reports likely human mistakes before any simulation: output fights (R1), same-enable bus contention (R2), undriven inputs (R3), can-float 1-bit nets (R4), opposing pulls (R5), wholly unconnected packages (R6), dangling conductor ends (R7), stray components (R8), no-load nets (R9), and unresolvable off-sheet port targets (R10), at three severities with no pass/fail verdict. The report is a **third tab** of the docked panel area (FR-123's predicted case, costing a `TABS` row, a host, and a store flag), modeless and imposing **no** editing lock; clicking a finding **selects and reveals** the objects it names (new `interaction.revealRefs`), and the report **marks itself stale** — retaining every finding — when the design changes, via the `designRev` counter FR-115h had already added. A finding can be **waived**, with an optional note; waivers persist **in the design file** as an additive-optional `drcWaivers` array (no format bump, no migration), match on rule id + the finding's immutable object refs, dirty the design **without** entering undo (the FR-087a `applyLive` precedent), and are dropped silently — and without dirtying — when they match nothing. The check reads the **live in-memory design**, unsaved edits included, and the **open sheet only**.
Why: the stakeholder asked for a checker for "the mistakes humans make". Two decisions taken during the interview were **reversed** by later ones and are recorded here because the reasoning is not recoverable from the current text: the report was to be a **dialog box**, and the check was to **require a saved design**. FR-123 landing made a tab strictly better — a modal dialog cannot be clicked into, which is what click-to-reveal needs, and would have to be dismissed for every fix. The save requirement then collapsed under its own feature set: a modeless report means every fix dirties the design, so every re-run would prompt, and waivers dirty it too — the checker would have prompted because of itself. Export (FR-119) and Generate C (FR-116) already read the live in-memory design, so save-first would have made the DRC the only artifact-producing item in that menu demanding a save; `designRev` anchors the report to an exact revision, which is a stronger claim than a filename. Also reversed: design §4.1's blanket exclusion of electrical-rule checking, narrowed to the *editing-time* case it always scoped itself to — and its own prediction held, that capturing pin `direction` (FR-062a) would let checking be added with no model change.
Touches: FR-124, FR-124a–FR-124i (new); FR-004a, FR-115b, FR-116, FR-123 (edited); requirements §3.28 (new), §5 (Design row, new DrcWaiver row), §10 (three glossary terms); design §2.1 (ten digests), §4.1 (constraint rewritten), §5.2 (flow item 5), §6.6 (netlist as DRC input; the ≥1-pin contract), §6.9 (`revealRefs`), §6.10 (`drcPanelOpen`, `designRev`'s second consumer, `applyLive`'s second caller, the one sanctioned direct mutation), §6.11 (Tools rename, the non-toggle menu item), §6.13 (`enable` term's static reader), §6.16/§6.16a/§6.17 (rename; `TABS` row; third store setter; dock wiring), §6.21 (**new**), §7.2 (`drcWaivers` + `DrcWaiver`), §7.4 (why no version bump), §8 (seven new decision rows), §9, §10, §11.1/§11.2, §12 (**OQ-014**, open: a clean report currently does not disclose that findings were waived).

---

## 2026-08-02 — The test-vector panel stops locking the design; its columns track it
What: FR-115h is **reworked**. The design is now fully editable while the test-vector panel is open — the panel joins the Console in being modeless, and `isReadonly()` collapses back to `simulating` alone. In place of the lock, the panel's auto-derived columns become **live**: whenever the design's bound I/O changes it re-derives its columns and reconciles its existing rows to them by `(refdes,pin)`, reusing `serializeVectors`/`reconcileVectors` verbatim from the `.tv` load path (FR-115a), with per-kind defaults for a gained column and a notice naming what was added and dropped. A reconciliation **marks the `.tv` modified** (FR-115m). Any design modification clears stale pass/fail painting and releases a held run (FR-115l), the rule FR-085 already applies to the interactive sim view. What survives from FR-115h: mutual exclusion with the interactive simulator — the panel's Run/Run to Row/Capture stay disabled while simulating, and the toolbar Run is disabled while a vector run is held, where it is the Stop that releases it; otherwise Run is live with the tab open. The store gains `designRev`, a counter bumped by every design-mutating path, so the panel can tell a design edit from the many other reasons the store notifies.
Why: the lock bought exactly one property — the derived columns could not go stale — at the price of a global mode, and FR-123 had just made the panel a **tab**. A design that refuses edits because a table is open *behind the Console tab* gives the user no visible cause; the user called it confusing, which it is. Removing it was cheap because the alignment-by-`(refdes,pin)` logic already existed for loading a `.tv` file against a design's columns.
Touches: FR-115h (reworked), FR-004a, FR-004c, FR-040a, FR-076b, FR-087c, FR-101b, FR-115b, FR-115l, FR-115m, FR-115n, FR-116, FR-121b, FR-122c, FR-123; design §2 (FR-123 digest), §6.9 (probe resolution), §6.10 (`designRev`, `isReadonly`), §6.11 (toolbar/properties disables), §6.16 (new "Live columns"; "No lock" supersedes "Read-only lock"), §6.16a (store setters, dock wiring), §6.20, §8 (three new decision rows), §10, §11 (two new unit-test groups, new manual checklist item).

---

## 2026-08-02 — Spec fix: FR-123's panel APIs, checked against the code before implementing
What: validating the new §6.16a against `web/` before writing it found three places where the design described an API that does not exist or that fights the dock. (1) Both panel modules set their own host's `hidden` — `testVectorsPanel.open()/close()` and `createConsolePanel.setOpen()`, the latter driven by an `app.js` subscription. Under FR-123 the **dock** must own `hidden` (an open tab behind another is hidden with its open flag still set), so a second writer would race it through the subscriber list: `setOpen` is deleted, the test-vector panel stops touching `hidden`, and `console.isOpen()` reads `store.state.consolePanelOpen` instead of the DOM. (2) §6.16 listed the test-vector panel as exposing both `close()` and `requestClose()`; there is one guarded close, now named `requestClose()`, and the panel also exposes `isDirty()` (the FR-049a unload guard), which §6.16 had omitted. (3) The View ▸ Console item called `store.setConsolePanelOpen` directly; it now takes an `onConsole` callback, the peer of `onTestVectors`, so the toolbar still depends on no panel or dock module. Also noted: `createDock`'s existing `panels` argument named host *elements*; under FR-123 it names panel *handles*, and the hosts are looked up by id.
Why: found by cross-checking the design against the modules before implementing it — the specs, not the code, are corrected first.
Touches: design §6.11 (toolbar menus), §6.16 (panel API), §6.16a (wiring), §6.20 (Console panel API and chrome wiring). No requirement changed.

---

## 2026-08-02 — The docked bottom panels become tabs in one panel area
What: the test-vector panel and the Console panel stop being separate panels that stack and become **tabs of a single docked panel area** (new FR-123): a strip showing only the open tabs (each with its own ✕), the area present only while a tab is open, one frontmost tab displayed at a time, order-opened strip, most-recently-used selection when the frontmost tab is closed, menu items that open/select/close rather than plain-toggle, an unread dot for content arriving in a non-frontmost tab (the Console's UART output, which accumulates while hidden or closed), hidden tabs keeping all their state, and one shared height with one divider. "Open" in every existing FR now means *its tab is open*, so FR-115h's read-only lock and a held vector run (FR-115l) survive switching to the Console tab. FR-115n's two-fraction stacking arithmetic and second grip are superseded by a single fraction; the panels' own ✕ controls move onto the tabs.
Why: the two panels dividing a fixed bottom region left neither with usable height, and each new bottom surface would have needed new divider arithmetic. A tab strip costs one row of chrome regardless of how many kinds exist, so a further bottom surface — a design-rule-check report was the one in prospect when this was decided — becomes a `TABS` row and a host element rather than a third stacked panel.
Touches: FR-123 (new), FR-004a, FR-115b, FR-115h, FR-115m, FR-115n, FR-122c; design §2 (requirements summary), §6.11 (store state, toolbar menus), §6.16, §6.16a (rewritten), §6.20, §8 (two new decision rows), §9 module list, §10 traceability, §11 unit-test and manual-verification lists.

---

## 2026-08-01 — Spec fix: §6.16a placed the grips on each panel's bottom edge
What: §6.16a's grip bullet said each grip's `bottom` is "`fc%` for the vec divider, `0` for the console divider". Those are the panels' *bottom* edges. Since `bottom` is measured from the bottom of `#canvas-area`, a panel's **top** edge is the total fraction of everything below the divider: `(fv + fc)%` for the vec divider and `fc%` for the console divider. Corrected in place.
Why: found by using it — implemented literally, both handles sat along the bottom of their panel instead of at the boundary with the region above, so the vec panel's grip landed on the console's title bar and the console's on the status bar. The section already contradicted itself: the DOM diagram three lines above correctly says "fraction of everything below the divider", and FR-115n's opening clause is "the top edge … shall be a draggable divider".
Touches: FR-115n; design §6.16a.

---

## 2026-08-01 — Spec fix: §6.16a's `createDock` signature carried an unused `canvasHost`
What: §6.16a's wiring paragraph gave `createDock({ store, area, canvasHost, panels })`. The dock has no use for the canvas host — it is the flex remainder, and the same section's `ResizeObserver` decision is precisely that the dock never touches the canvas or calls into it. Dropped the argument and noted that `area`/`panels` are test seams, so the real call is `createDock({ store })`.
Why: found while implementing FR-115n. Keeping it would have meant a parameter that is passed and never read, which reads as a missing dependency rather than a deliberate absence — the opposite of what the section argues.
Touches: FR-115n; design §6.16a.

---

## 2026-08-01 — Spec fix: §6.17 M9 named a `columnIsActiveLow` function that does not exist
What: §6.17's M9 said `cgen.js` "imports the same `columnIsActiveLow` stamp `deriveColumns` applies". There is no such export: §6.16 names the predicate `isActiveLowName` and specifies that consumers read the *stamped* `activeLow` field rather than call a predicate. Corrected the M9 sentence to say the generator reads the stamp `deriveColumns` already applied and imports no predicate at all.
Why: found while implementing FR-115p step 1. The two sections disagreed on both the function's name and whether the generator calls one, and M9's wording would have led an implementer to add a second entry point to `vectors.js` — the opposite of the single-evaluation rule (FR-109) the same sentence invokes.
Touches: FR-115p; design §6.17 (M9).

---

## 2026-08-01 — Test-vector panel usability: resizable docked panels, cycling cells, inactive-level defaults
What: three changes to the docked panels. (1) The top edge of **every** docked bottom panel — test-vector and Console — is a draggable divider; the bottom third becomes an initial height, each panel's height is a session fraction of the canvas area, floors at 10% for every region, and with both panels open the Console's divider trades area with the test-vector panel above it while the test-vector panel's trades with the schematic. (2) Input, clock, and output cells become forward-cycling buttons showing the current symbol, keyboard-activatable; io cells (five symbols) and the hex role selector keep their drop-downs. (3) A manufactured input cell defaults to the **inactive** level — `1` when the column's display label begins or ends with `/`, `0` otherwise — in `+ Row`, the opening blank row, load reconciliation, and the `.tv`→rows converter; clock cells still default to `C`, output/io cells to `X`, `+Dup` still copies.
Why: the fixed third fought the user on any table wider or taller than it; a drop-down costs two clicks and a popup to change one bit; and a fresh row asserting every active-low signal is the wrong starting point — the interesting stimulus is one signal moving, not all of them. The active-low rule is derived from the label rather than declared anywhere, so nothing about the design format changes.
Design: the divider rule is written once in a new §6.16a (`chrome/dock.js`) that owns both panels' heights — fractions in module state (not the store: a drag must not notify the command pipeline at 60 Hz), applied as `flex-basis` percentages so a window resize needs no JS, with the canvas learning about it through the `ResizeObserver` it already has (so "re-extend, not rescale" is inherited, not re-implemented). FR-115p's predicate is evaluated **once**, in `deriveColumns`, which stamps a live-only `activeLow` on each input column; `emptyRow` and `reconcileVectors` read the stamp. Fast engine, new §6.17 milestone **M9**: the base label a `portN` needs is not recoverable from the baked per-bit label, and a BASE field cannot be parsed beside the free-text LABEL, so `cgen` bakes the stamp itself as `rt_incol.active_low` and `--columns` prints it as a fixed-width token — a `gen_`/runtime interface change, so pre-M9 programs regenerate once. No `.tv` format change and no `formatVersion` bump; the one observable change to existing files is that an omitted active-low column now reconciles in at `1`. Parity (FR-107) is unaffected by construction: `parity.js` reconciles once and feeds both engines the same rows.
Touches: FR-115n, FR-115o, FR-115p (new); FR-115b, FR-122c (edited in place — the bottom third is now an initial height); design §2.1, §6.16, §6.16a (new), §6.17 (M2 + new milestone M9), §6.20, §7.7, §8, §9, §10, §11.

---

## 2026-08-01 — Spec fix: §6.16's `validateVectors` signature matched no code
What: design §6.16 specified `validateVectors(doc, columns) → { ok, warnings, errors }` and credited it with the FR-115a `(refdes,pin)` reconciliation. The implementation has always been a single-argument gate — `validateVectors(doc) → { ok, errors }`, cell symbols and row arity only — with reconciliation in its own `reconcileVectors(fileDoc, columns) → { rows, warnings }`. Corrected the bullet in place (noting what it superseded) and added the missing `reconcileVectors` bullet beside it.
Why: found by writing a check against the documented signature, which silently ignored the second argument and then rejected every legal `C` cell — the file's own columns carry no live-only `kind` marker, so nothing looked like a clock column. Behavior was never wrong: the panel builds its doc from the design-derived columns and always has. §6.16 was also the only place `reconcileVectors` was undocumented, while §6.17's M2 already pointed at "§6.16" for it, so the cross-reference dangled. No code change; the specs-win rule (CLAUDE.md) was resolved in the code's favor by the user after the discrepancy was flagged.
Touches: no FR (FR-115a's reconciliation requirement was always satisfied); design §6.16.

---

## 2026-07-31 — A port can be marked as the clock source for test-vector runs
What: a 1-wide input port may be flagged as a **clock source** (new per-instance `isClock`, a checkbox in the properties panel). Its test-vector column becomes an ordinary clock column — cells `0`/`1`/`C` — and its presence makes the design stateful, so rows run in order on one persistent simulation with the power-on preamble, exactly as a placed clock-generator built-in does. The runner is generalized from "the component is a clock generator" to "the column has `kind:"clock"`", driving each clock at its own `(refdes, pin)` — `OUT` for a generator, `P` for a port — which collapses both kinds onto one code path; `hasClockGenerators` is replaced by `clockSources(design)`. The marking is vector-run-only: it has no electrical, netlist, or interactive-simulator effect, and a design whose only clock is a marked port stays combinational for an interactive Run (there is no waveform to pace). The `.tv` format is unchanged — `kind` is live-only and re-derived, so no `formatVersion` bump and no existing file is disturbed.
Why: a sequential design that takes its clock from **outside** — a board whose clock arrives on an interface pin — could not be tested at all. Every mechanism that identifies a clock was structural and neither one covered this case: a component type's `clock:` pin (FR-062d) says which pin clocks *that part*, not which net the harness should drive, and the vector runner's sequential/combinational split keyed solely on a placed clock-generator built-in. So `notL4C381.json`, a 16-bit ALU slice clocked entirely through its `CLK` port, was classed stateless: each row ran on a fresh simulation, no state crossed rows, and inside a row a register's `prevClock` went `U`→`1` — never the `0`→`1` its edge test requires. Its pipeline registers could not be clocked by any cell values whatsoever. The alternative — swap the port for a clock generator — was rejected: it changes the design's interface to fit the test harness, and the port is what the real board has.
Both engines: the fast (generated-C) leg is design §6.17 milestone M8, adding an `RT_COL_PORT_CLOCK` column kind — a `gen_`/runtime interface change, so the two checked-in pre-M8 programs (`examples/2-bit-adder.c`, `examples/74163.c`) need a one-time regenerate. New parity pair `examples/port-clock.{json,tv}`.
Touches: FR-094f (new); FR-115, FR-115b, FR-115c, FR-115e, FR-115f, FR-117 (edited in place — "clock generator" generalized to "scripted clock source"); design §6.13, §6.14, §6.16, §6.17 (new milestone M8), §7.2, §7.7, §10.

---

## 2026-07-29 — 74F381 variant: pin 13 becomes a signed-overflow output
What: the modeling variant's spare pin 13 (the datasheet's `/G`, until now a no-connect) becomes an active-high `Ovfl` output — the signed-overflow flag of the selected arithmetic operation, valid for `A plus B`, `A minus B`, and `B minus A`, and 0 in the clear/logic/preset modes. `Cout` stays on pin 14, so this is a pin *added*, never moved.
Why: the variant already departs from the datasheet by trading `/P` and `/G` for a ripple `Cout` (so slices cascade without a 74F182); the second lookahead pin was still spare, and a signed-overflow flag is what a CPU design actually needs from the top slice of a cascade. The equation needed no derivation: overflow is `C4 XOR C3`, and both halves already existed verbatim in the file — the `Cout` sum *is* C4 and the `:+:` group of `F3` *is* C3, each already gated to the three arithmetic modes, which is why the flag reads 0 in the non-arithmetic modes for free. Verified 4096/4096 against a signed-arithmetic reference, with 128 genuine overflow cases exercised in each of the three arithmetic modes. Only the most-significant slice's `Ovfl` is meaningful in a ripple cascade; lower slices assert their own and the design must ignore them.
Touches: no FR or design section (component data only, as with the 2026-07-27 pin-number fix). `srv/components/74F381.yaml`.

---

## 2026-07-28 — Fix: an unconnected pin now has a net of its own, so the probe reads it
What: both simulation engines now allocate a single-node net for every component pin no conductor reaches, instead of leaving such a pin off the net array entirely.
Why: reported against `examples/74163.json` — probing the counter showed its real `QA..QD` while indicators were wired to them, but all `Z` once the indicators and their wires were deleted. `buildNets` is a netlist builder and emits nets only where conductors exist, so an unwired pin had no net and `valueOfPin` returned Z for it; that made a part's observable state depend on what happened to be attached to it. The top-up lives in the engines, not in `buildNets`, because the saved `nets` array and the NDL export are netlists, where a net for an unconnected pin would be wrong. Side benefit: a behavior using an unconnected output as feedback now reads its real value rather than Z→U.
Touches: FR-081a (new); FR-087c edited in place. Design §6.13 (new single-node-nets bullet), §6.17 (net table). Code in `web/js/engine/sim.js`, `web/js/engine/cgen.js`.

---

## 2026-07-28 — Test-vector panel: it edits an associated `.tv` document
What: the panel now associates itself with `<project dir>/<design base>.tv` when it opens, auto-loads that file if it exists, Saves straight to it (no dialog, no overwrite prompt), gains a Save As that re-points the association, shows the file name and a `*` in its header while modified, and prompts Save/Discard/Cancel when closed (or loaded over) while modified; the page-unload warning covers unsaved vectors too.
Why: reported as "saving vectors a second time asks whether to overwrite". The cause was that there was no test-vector *document*: every Save went through the file dialog, so the second save hit the FR-049b overwrite guard on the name the first one had just written. The panel is a small app within the app and now behaves like one.
Touches: FR-115m (new); FR-115a, FR-115b, FR-115h edited in place. Design §6.16 (new document-model paragraph, Load/Save/Save As, dependencies), §7.7, §10. Code in `web/js/chrome/dialogs.js`, `web/js/app.js`.

---

## 2026-07-27 — Fix: 74F381 had its A3 and B2 pin numbers swapped
What: `srv/components/74F381.yaml` gave A3 pin 18 and B2 pin 17; the datasheet connection diagram has A3 on 17 and B2 on 18. Corrected, and all 20 pins re-verified against the diagram (variant pins 13/14 as documented — Cout replaces /P, /G's pin is a no-connect).
Why: found while investigating a reported B-input reversal, which turned out to be unrelated (a stale gate-level `74381` sub-design, since removed; the library part's equations verify 4096/4096 against an ALU reference and its function table matches the datasheet). Pin numbers are exporter-only (FR-062e), so simulation was never affected — but a netlist or PCB export would have been wrong. Note that FR-062e's completeness check cannot catch this class of error: a swap of two numbers still tiles 1..pincount exactly, so only a diagram comparison finds it. Same failure mode as the 74688 pin numbers fixed when FR-062e landed.
Touches: no FR or design section (component data only). `srv/components/74F381.yaml`.

---

## 2026-07-27 — Test-vector panel: retint the io group header away from the fail colour
What: the bidirectional (io) column group's header tint moves from warm beige (`#f5efe6`) to a cool lavender (`#ece9f7`).
Why: reported as "the column header turns pink on a failure and stays pink after the value is corrected". Investigated: headers never take result colours — `pass`/`fail` are applied only to body `<td>`s, which `renderBody` rebuilds on every run, and the CSS rules are scoped `.vec-cell.*` so a `<th>` cannot take one. The header was the **static** io group tint all along; it simply sat close enough to the fail pink (`#fde7e9`) to read as a stuck failure next to a passing green cell. Retinting removes the resemblance and so the confusion.
Touches: no FR (cosmetic; FR-115i does not fix colours). Design §6.16 gains the durable rule — result tints are body-cell-only, so static group tints must avoid the pass/fail palette. Code in `web/css/style.css`.

---

## 2026-07-27 — Probe: read the logic state of any point while values are live
What: a **Probe** button appears in the top bar whenever the schematic carries live values — a running simulation (FR-076) or a held vector run (FR-115l). It activates a mode that supplants Select, with an arrow-and-question-mark cursor, in which a click displays the clicked point's logical state in the properties panel: a pin's value and role, a wire's or junction's net value, a bus's per-bit table plus hex, or, for a component body, a table of every pin and its value. One target at a time; the reading is live, refreshing on the same frames the canvas repaints; `Esc` or the toolbar toggle leaves the mode. Input switches are deliberately **not** probe targets — a click still toggles them.
Why: indicators only report the points the user thought to instrument in advance, and adding one means editing the design. The probe reads any visible point without touching it. Requested 2026-07-26, parked behind its prerequisite (the held vector run), decided 2026-07-27 — the full discussion, including the rejected alternatives, is in `probe-discussion.md`.
Touches: FR-087c (new); FR-004a (Probe button), FR-004c (Esc leaves probe mode), FR-020a (the properties panel is no longer purely selection-driven), FR-087 (probe clicks are a second exception to the selection lock), FR-115l (probe available while held). FR-025's centre-hotspot rationale is adopted, superseding the request's upper-left arrow-tip hotspot; FR-079c is deliberately **not** changed (buried nodes stay unprobeable). Design §6.8 (`onAfterRender`), §6.9 (probe mode, cursor, target resolution), §6.10 (`state.probe`), §6.11 (toolbar button, probe sheet), §6.13 (`valueOfLane`), traceability row. Code in `web/js/engine/interaction.js` + `sim.js` + `canvas.js` + `web/js/chrome/properties.js` + `toolbar.js` + `dialogs.js` + `store.js` + `app.js` + `web/css/style.css`, tests in `sim.test.js`, `store.test.js`, `interaction.test.js`.

---

## 2026-07-26 — A held vector run is a first-class state, with two ways to stop it
What: holding (added earlier today) could previously only be ended as a side effect — editing the table, capturing, re-running, or closing the panel. It now ends deliberately, through either of two controls: a **Stop** button in the test-vector panel beside Run / Run to Row, and the main toolbar's **Run/Stop** button, which is live as **Stop** during a hold (the one state in which it is enabled while the panel is open) and returns to its disabled **Run** form on release. The state tray gains a third state, **"held"**, beside editing/simulating/paused.
Why: the user reported the missing stop and framed it as "the simulator has run all the test vectors and is waiting" — i.e. a real application state, not a panel detail. Modeling it as one keeps the tray honest (the schematic shows simulated values, not an editable design) and gives the planned probe feature a single enablement rule, "simulating or held". Two controls because the hold is visible in two places: the panel for whoever ran the vectors, the toolbar for whoever is reading values off the schematic.
Touches: FR-115l (release/clear split, "held" is an application state — supersedes its own first form, in which the tray stayed "editing" and no explicit release existed); FR-073 (held state), FR-115h (the one live-Run/Stop exception to panel/simulator mutual exclusion), FR-115b (Stop in the actions list), FR-004a (lock-list parenthetical). Design §6.10 (`vectorHold` store flag), §6.16 (panel-scope `hold`/`clearHeld`/`releaseHold`, toolbar `onReleaseHold`, statusbar wiring). Code in `web/js/store.js` + `web/js/chrome/dialogs.js` + `web/js/chrome/toolbar.js` + `web/js/app.js`, tests in `store.test.js`.

---

## 2026-07-26 — Test-vector panel: run through the selected row, and hold its state
What: a row can be selected by clicking its row number, and a new **Run to Row** action runs the vector set from the start (preamble included) *through* that row and then holds — the run's simulation instance is retained and published to the schematic display, so indicators show the row's values and conflicted nets render red, exactly as during an interactive run. Plain **Run** is the same operation through the last row and now holds too. Rows past the hold point are not run and carry no result; the summary names the hold point. The held display is cleared by any table edit, by Capture, by closing the panel, and by the next design modification. No "run one row alone" action exists — a run always starts at row 1. Holding is display-only: the panel's read-only lock, the disabled interactive Run button, and the "editing" state tray are unchanged.
Why: the pass/fail table reports only what the output columns assert, so debugging a failing row meant guessing at the internal state that produced it. Also the prerequisite for the proposed oscilloscope-probe feature (see `probe discussion.md`), which needs a live simulation to read while the schematic is inspectable — a vector run previously left none, discarding its throwaway sim immediately.
Touches: FR-115l (new); FR-115b (actions list), FR-115c (retained simulation instance), FR-115d (results beyond the hold point). Design §6.10 (`sim` view producers), §6.16 (`runVectors` `through`/`sim`, `runSequentialPass` `limit`, panel `selRow`/`runThrough`/`store.setSim`), traceability row. Code in `web/js/engine/vectors.js` + `web/js/chrome/dialogs.js` + `web/css/style.css`, tests in `vectors.test.js`.

---

## 2026-07-25 — Test-vector panel: hexadecimal entry for multi-bit column groups
What: the panel now collapses each multi-bit column run — one `portN` instance's bits (input or bidirectional) or an 8-wide indicator's `D0…D7` — into a single MSB-first hex cell per row, toggleable per group back to per-bit cells. Output digits may be `X`; a bidirectional group's cell adds a Drive/Expect/Ignore role. Cells whose pattern has no hex form (a digit mixing X with H/L, or a row mixing drive and release in one group) fall back to per-bit display with a notice instead of being rewritten. Hex is display and entry only — the `.tv` file, the runner, and the C generator stay per-bit.
Why: authoring bus-width stimulus bit by bit is unusable at real widths — notL4C381 derives 66 columns, of which seven 8-bit portN groups collapse to seven fields, taking the table to 17. Phase 1 of the discussed plan: it uses the grouping that already exists in the column data (shared refdes + bit index), with no schematic inference and no user-authored groups.
Touches: FR-115k (new); FR-115b (columns/actions). Design §6.16 (`bitGroups`/`groupToHex`/`groupFromHex`/`groupActualHex`/`groupDigits` in `engine/vectors.js`; panel render-plan), §6.16 traceability row. Code in `web/js/engine/vectors.js` + `web/js/chrome/dialogs.js` + `web/css/style.css`, tests in `vectors.test.js`.

---

## 2026-07-25 — Test-vector panel: +Dup button (duplicate the last row)
What: the test-vector panel gains a **+Dup** button beside **+ Row**; it appends a new row that copies the highest-numbered (last) existing row cell for cell (in/out/io), as an independent copy, clearing stale run results like any edit. On an empty table it appends a blank row.
Why: vectors are built incrementally — get one row working, duplicate it, and edit the copy, instead of re-entering every cell of a long row.
Touches: FR-115j (new); FR-115b (add/duplicate/remove rows). Design §6.16 (`cloneRow` in `engine/vectors.js`, panel button list — which also corrected a stale "− Row" description; row removal has been a per-row ✕ button). Code in `web/js/engine/vectors.js` + `web/js/chrome/dialogs.js`, tests in `vectors.test.js`.

---

## 2026-07-22 — Fix: segment-delete left a dangling red marker stacked on a junction
What: deleting a bus/wire segment whose cut promoted a bend onto an existing junction (e.g. notL4C381 b308: a `free` endpoint coincident with junction v892) left a spurious dangling-end red square (FR-029) even though continuity was preserved. `cleanup` now collapses a zero-length end segment — a non-group-snapped `free` endpoint coincident with its neighbouring path point is dropped and the orphaned vertex removed.
Why: the promoted free endpoint landed exactly on a junction, so the conductor ended cleanly on the tie point but the stacked free vertex still rendered a red marker.
Touches: FR-030a (new); FR-033d, §3.3 G2 (cleanup invariants) clarified. Code in `cleanup` (design.js) + tests.

---

## 2026-07-21 — Selected conductor segments travel with a group transform (drag + rotate)
What: when a group drag (FR-017) or rotation (FR-019) acts on a selection containing at least one component, the non-pin vertices (junction/free/bend) of any explicitly selected wire/bus segments now translate/rotate with the group, on top of the always-moving interior wiring (FR-018c). A moved shared vertex drags the selected side rigidly while an attached but unselected conductor stretches to follow (FR-018). Fixes the "connection-point dot does not move" report: selecting the fan-out junction and input stubs feeding a moved gate now carries them along instead of leaving the dot behind and skewing the stubs. Applies to both drag and rotate (user's choice).
Why: users select a gate plus the fragments wiring its inputs and expect the whole thing to move; previously selected conductors were inert during a group transform (old FR-016a: "not moved as standalone objects").
Touches: FR-018d (new); FR-016a, FR-018, FR-019 (reworked in place). Design §FR-019, §6.13 state table (drag/rotate rows). Code + tests to follow.

---

## 2026-07-21 — Fix: degree-2 junction left with a lingering dot after a delete
What: cleanup now demotes a junction that drops to degree 2 (referenced as the endpoint of exactly two distinct conductors, nothing branching) by merging the two conductors into one continuous conductor (reusing joinFreeEnd, FR-034c) and removing the vertex — so no junction dot lingers where there is no branch. Previously cleanup only demoted junctions at reference-count 1, leaving a degree-2 junction as a "junction" vertex, which drawVertices (§6.8) unconditionally dots. Bus↔bus offset joins (FR-039b) and breakout taps (FR-043a) are preserved. Restores the invariant that a junction always has degree ≥ 3 (or is a bus-offset join).
Why: user deleted the stub from a T to a dangling end; the two remaining collinear wire-ends kept a junction dot even though nothing branched there.
Touches: no FR change (FR-034b/FR-034c/FR-020d already describe junctions/merges); design §3.3 G2 (degree-2 merge added). Fix in model/design.js (cleanup), regression test in model/delete.test.js.

---

## 2026-07-21 — Fix: junction demoted to a collinear bend left as a 0° bend
What: deleting a wire/bus segment (or wire) that demotes a shared junction to an interior bend (§3.3 G2) now re-prunes the affected conductor, so a bend that is collinear after demotion is dropped instead of persisting as a redundant 0° bend. Bug fix bringing `cleanup` into compliance with FR-033c (no requirement change). Repro saved as examples/connection-point-bug.json.
Why: user deleted a stub near a tied-input gate and the vertical tie wire kept a 0° bend where the branch junction had been — a visible FR-033c violation.
Touches: no FR change (FR-033c already mandates the prune); design §3.3 G2 (documents the interior-bend demotion + prune). Fix in `model/design.js` (`cleanup`), regression test in `model/delete.test.js`.

---

## 2026-07-21 — Bus name propagates across the same-width join group (set-time)
What: committing a bus name now writes it, as one undoable action, onto every bus object in the edited bus's same-width group — the buses reachable through full-width, zero-offset bus↔bus joins (FR-039/FR-039b), stopping at any width change or nonzero offset; committing blank clears the whole group. Previously the name lived only on the one bus object that carried it, so selecting an abutting equal-width segment showed its pin-group name instead. Set-time (not display-time) propagation was chosen so the saved file stays self-describing — no downstream tool needs the traversal rule; display precedence stays per-object.
Why: a user-perceived bus is often several joined bus objects; renaming one segment should name the whole uniform-width network, which is what the user expects.
Touches: FR-040a (reworked). Design §FR-020d panel note (`setBusNameCmd` propagation). FR-020d and `busLabel` unchanged (each bus now stores the name).

---

## 2026-07-19 — Pause/step debugger controls and the primary-clock design property
What: sequential runs gain a Pause/Continue toggle plus Step-cycle and Step-unit icon buttons beside Run/Stop (FR-076a) — Step-cycle advances just past the next rising edge of the design's new primary clock and settles; a design-level primary-clock reference, auto-set on first clock add and user-editable via a new Edit → Design Properties… dialog, is persisted in the save file (FR-076b). State tray gains "paused"; interactive-input clicks while paused are queued. "Run N cycles then pause" and combinational pause/step deferred.
Why: proposed-enhancements.md item 1 — debugging a CPU means asking "what happens on this clock edge?"; Run/Stop with wall-clock pacing cannot answer it.
Touches: FR-076a, FR-076b (new); FR-004a, FR-060b, FR-073, FR-087b, entity table (in-place); design §6.10, §6.11 (toolbar, statusbar, dialogs), §6.13, §7.2, §10. Implemented same day (`sim.js`, `toolbar.js`, `dialogs.js`, `commands.js`, `design.js`, `persist.js`, `app.js`) and documented in `docs/user.md` after user verification.

## 2026-07-19 — Fan-out dot moves to the visual branch point
What: the FR-034d pin fan-out dot is placed by walking each pair of ends outward from the pin while their geometry coincides and dotting the divergence point — the attachment point for ends arriving from different directions (as before), the visible T for ends overlapping along a collinear run.
Why: the unconditional attachment-point dot landed mid-run — away from the T the eye sees — when a wire was completed on an already-wired pin through the existing wire (overlapping final legs, e.g. notL4C381's U33 2A2).
Touches: FR-034d (in-place rework); design §6.8 (`drawVertices`/`branchPoint`). Implemented in `web/js/engine/canvas.js`.

## 2026-07-19 — Connection dot at multi-wire pins
What: a pin (or port connector) with two or more conductor ends attached draws the standard junction dot at its visual attachment point. Rendering only — fan-out through a shared pin vertex was already electrically connected.
Why: a second wire terminating on an already-wired pin drew no dot, so the fan-out read as an unconnected T-crossing (mandatory-dot convention violated).
Touches: FR-034d (new); design §6.8 (`drawVertices`). Implemented in `web/js/engine/canvas.js`.

## 2026-07-19 — Select-mode pin hotspot shrinks with zoom
What: in select mode, the pin wire-hotspot radius is capped in screen pixels — `min(PIN_HIT_TOL, PIN_PICK_PX/scale)`, PIN_PICK_PX = 12 — so it shrinks in world terms at high zoom; wire/bus-drawing pin snap keeps the fixed 0.7-grid-unit region.
Why: the world-unit hotspot covered most of a 1-grid-unit wire stub at every zoom, making short stubs off IC pins nearly unselectable (KiCad comparison: its pixel-based region shrinks as you zoom in).
Touches: FR-013d (in-place, select-mode cap), FR-027b (in-place pointer); design §6.9 (hit-testing). Implemented in `web/js/engine/interaction.js`.

## 2026-07-19 — Deeper, gentler zoom
What: ZOOM_MAX raised 4.0→16.0; wheel zoom step now delta-proportional (`exp(−deltaY×0.0008)`, clamped per event to [0.8, 1.25]) instead of a fixed 1.1× per event. Menu/keyboard zoom steps unchanged.
Why: max zoom was too shallow to inspect a pin (KiCad comparison), and the fixed per-event factor stacked across macOS wheel-event bursts, jumping past the intended zoom target.
Touches: FR-022 (in-place rework); design §8 A5. Implemented in `web/js/geometry.js`, `web/js/engine/interaction.js`.

## 2026-07-18 — Never-reuse reference designators: high-water counters, save format v3
What: each designator series (U/A-/N-/X) gains a persistent per-design high-water counter; every allocation (placement, sub-design embed, paste) takes `max(counter, 1 + current max)` and advances it, so a deleted designator is never reused. Counters are saved with the design (`refCounters`, format v3; pure-textual 2→3 migration initializes them from the file's current maxima) and are monotonic — never wound back by undo/redo, delete, or the FR-024a rollback (an undone placement burns its number). Load clamps a hand-edited lagging counter up to `1 + current max`.
Why: refdes is the immutable identity referenced outside the design — test-vector columns bind by refdes+pin (first-class objects in this app), exported netlists carry refdes — and `nextRefNum`'s max+1 rule reused the number of a deleted highest-numbered component, which re-bound stale references to an unrelated new part (the notL4C381/U28 corruption's second ingredient, alongside the FR-018a gc leak).
Touches: FR-011c (new); FR-011, FR-011a, FR-112, FR-024a (in-place pointers/exemption). Design §7.2 (`refCounters` field, formatVersion 3), §7.4 (2→3 migration step), §6.6 (`allocRefNum`), §6.10 (counters exempt from snapshots), §6.14, §6.15, §7.5. Implementation to follow: `web/js/model/design.js`, `model/subdesign.js`, `model/clipboard.js`, `model/persist.js` (FORMAT_VERSION 3 + MIGRATIONS[2] + serialize/deserialize), + tests.

## 2026-07-18 — Multi-delete tolerates its own cascades
What: the Delete-selection composite queues its wire/bus/segment deletes with a new `{ifPresent: true}` option on `DeleteWire`/`DeleteBus`/`DeleteSegment`: a target already removed by an earlier sub-command's cascade (FR-029 demotion / FR-030 prune) is skipped instead of throwing. Other callers keep the throwing lookup.
Why: selecting several conductors where deleting one prunes another produced "no such wire wNNN" — the red errors from the notL4C381 session; with FR-024a alone the whole delete would roll back and the user could never delete that selection.
Touches: FR-016a (in-place, cascade-collision sentence). Design §6.9 (FSM delete row), §6.10 (command inventory). Implemented in `web/js/commands.js`, `web/js/engine/interaction.js` + tests.

## 2026-07-18 — Atomic editing commands: a failed command restores pre-apply state
What: `dispatch` snapshots the design's connectivity collections and id counters before applying a command and restores them in place if the command throws; the failure is still reported (error toast), and nothing enters the undo history. Undo/redo get the same protection. A composite (e.g. Delete selection) now succeeds or fails atomically.
Why: a throw mid-composite — e.g. a queued conductor delete colliding with an earlier delete's FR-030 cascade prune ("no such wire wNNN", the red errors seen during the notL4C381 editing session) — left the design half-mutated, invisible to undo, with the dirty flag unset: the state-tracking wreckage that accumulates into corrupt saves.
Touches: FR-024a (new). Design §6.10 (atomic-command-failure bullet). Implemented in `web/js/store.js` + tests.

## 2026-07-18 — Deleting a component removes its bus group connections
What: `deleteInstance` now drops every bus `groupConnection` whose `instance` is the deleted refdes (the bus remains, its endpoint left dangling as a free vertex, like a wire's). Previously such records lingered silently in memory and in saves.
Why: root cause of the notL4C381 corruption — a stale group connection survived its component's deletion, then re-bound to an unrelated new component when the refdes number was reused (`nextRefNum` is max+1 over current components, so deleting the highest-numbered component frees its number), producing a save whose `bitMap` pins don't exist on the instance.
Touches: FR-018a (in-place rework, group-connection removal). Design §6.6 (`deleteInstance`). Implemented in `web/js/model/design.js` + tests. (Refdes reuse itself is a separate open question, not changed here.)

## 2026-07-18 — Best-effort load: drop-and-warn on broken references
What: on load, after migration, the deserializer verifies referential integrity — conductor paths, `pin`/`connector` vertices, and (new coverage) bus group connections (instance, endpoint vertex, every `bitMap` pin) — and **drops** each unresolvable element with a legible per-drop tray message, loading the rest, instead of rejecting the whole file. Applies to Open and backup recovery; repair precedes the store, so no dirty mark and no undo entry; a later save persists the repaired form. Rejection remains only for unparseable JSON and a missing migration step (FR-060c).
Why: a save with a stale group-connection pin (`unknown pin B4 on U28`, written by an editor bug during a 74245→74244 swap) passed the old `validateStructure` — which never checked group connections — then threw every frame in the render loop, wedging the app with no message; and the old reject policy would have made the file unopenable except by hand-editing JSON. Bad saves are inevitable while the product evolves.
Touches: FR-060d (new; supersedes the reject-on-inconsistency behavior formerly specified in design §7.4). Design §7.4 (`validateStructure` → `repairStructure(d, onWarn)`, drop semantics and dependency order). Implemented in `web/js/model/persist.js`, `web/js/chrome/fileops.js`, `web/js/backup.js`, + tests.

## 2026-07-14 — Editable bus names
What: buses gain an optional user-editable **name** — a free-form, duplicate-allowed, cosmetic label edited in the properties panel when a single bus (or a bus segment) is selected. Blank clears it. It establishes the display-name precedence used wherever a bus is named to the user (endpoint descriptions FR-020d, breakout taps, bus↔bus join labels): explicit name → snapped pin-group name → internal bus id. So a wide bus named "data" joined to a narrower "input" bus shows "input"'s endpoint as "data[2:5]" and vice-versa, instead of the ugly "bus-7" id fallback. The name has no electrical meaning (does not join same-named buses), is undoable, disabled while simulating, and persists with the design (whole-object bus serialization, no save-format change).
Why: user request — bus endpoints and the properties panel had no human-readable bus name; the only names available were an incidental component pin-group snap or the internal id.
Touches: FR-040a (new); FR-020d, FR-042 (in-place, naming precedence). Design §6.11 (`busLabel` precedence helper + editable name field in the bus sheet). Implemented in `web/js/model/design.js` (`bus.name`, `setBusName`), `web/js/commands.js` (`setBusNameCmd`), `web/js/chrome/properties.js` (name field + `busLabel`), + tests. docs/user.md after manual verification.

## 2026-07-14 — Bus↔bus join endpoint names the other bus + bit range
What: in the selected-bus properties sheet (FR-020d), an endpoint that joins another bus (an unequal-width or T-branch bus↔bus junction, FR-039b) previously read raw grid coordinates ("junction (x, y)"), hiding which wires of the other bus were connected. It now reads "`<bus>[<lo>:<hi>]`" — the other bus's name (its snapped group name, else internal bus id) and the contiguous range of that other bus's bits joined to this bus under the alignment offset. E.g. a 4-bit bus joined to bits 2–5 of an 8-bit bus DATA reads "DATA[2:5]".
Why: user request (`prompt.md`) — selecting a bus showed one end as coordinates, so there was no way to see which wires of the connected bus it tied to.
Touches: FR-020d (in-place rework). Design §6.11 (`describeEndpoint` bus↔bus junction subcase; now also receives the selected conductor). Scope limited to bus↔bus junctions; a plain junction tying only single-bit wires still reads coordinates. Implemented in `web/js/chrome/properties.js` (+ `commands_bus.test.js` coverage).

## 2026-07-13 — Magic UART output component + debug Console panel
What: add a built-in, output-only "magic UART": a byte-wide clocked D register with an active-low chip select CS/, an active-low clock enable CE/, and a clock CLK (data inputs D0–D7, group DATA). On CLK's rising edge while CS/=0 and CE/=0 it latches the byte and emits it as an ASCII character to the simulator's standard output — the process's real stdout in the generated C simulator, and a new optional docked **Console panel** (View ▸ Console, modeless, no read-only lock) in the slow/debug simulator, which has no OS stdout. Output-only (drives no nets), heavily buffered, asynchronous with the sim (emit never stalls a step); no receive path. Modeled as a **fixed built-in** (not the memory-generator metatype), so no Go server change: a net-free `uart.js` core dispatched by `renderType` in sim.js, re-expressed in runtime.c from a baked `gen_uarts[]` table (the gen_mems pattern), with FR-107 parity via a dedicated leg. Uncertain (U/Z) CS//CE/ ⇒ no emit (a char is an irreversible side effect, unlike memory's pessimistic-U bus); undefined data bits mask U→0 (FR-114g).
Why: user request (`prompt.md`) — character output from a running design, especially valuable in generated C (e.g. a CPU printing to a console).
Touches: FR-122, FR-122a, FR-122b, FR-122c, FR-122d (all new; new requirements §3.26). Design: new §6.20 (core + console panel + sim/canvas/cgen/runtime/store/toolbar/app wiring), §2.1 summary, §8 (five decision rows), §9 (uart.js/console.js CREATE), §10 traceability, §11.1 tests + UART parity leg. No server (srv/) change. Implementation to follow: builtins.js, engine/uart.js (+test), engine/sim.js, engine/canvas.js/symbols.js, chrome/console.js (+test), chrome/toolbar.js, store.js, app.js, index.html/css, engine/cgen.js, cgen/runtime.{h,c}, tools/parity.js, and an `examples/uart-demo` parity pair; docs/user.md after manual verification.

## 2026-07-13 — Transparent (level-sensitive) latches — `.L`/`.G` (for the 74573)
What: add a transparent D-latch primitive to the behavior language and both simulators, so the 74HC573 octal transparent latch (and kin) can be modeled — a storage element GALasm/GAL devices cannot express (registered outputs are edge-triggered). New extended-dialect suffix pair, the level-sensitive analogue of `.R`/`.CLK`: `Qn.L = <data>` (latched sum-of-products) + required single-term `Qn.G = <gate>` (transparent while the gate term is true), with optional single-term `.E` (3-state) and `.ARST` (async clear to 0); no `.APRST` preset (future). Stored value powers up U; U gate/data propagate U (FR-077). A purely-latch part needs no `clock:` and no clock generator, yet is **stateful**: its test vectors run row-ordered on persistent state (FR-115e) so hold spans rows, the latch-enable being a plain level column. Realized identically in the slow engine and the generated C (FR-107), with a new clock-less-stateful parity pair `examples/74573-*`.
Why: user wants a 74573 in the library; it is the first level-sensitive part and the first stateful design with no clock, exercising a new spec path (test-vector classification broadened from clock-generator-only to a general `isStateful` predicate).
Touches: FR-079d (new); FR-079a, FR-116a, FR-115c, FR-115e (in-place reworks). Design §6.13 (galasm.js compiler + new transparent-latch-state bullet + sim.js Step), §6.16 (`hasClockGenerators`→`isStateful`), §6.17 (GALasm-entity lowering + parity pair), §7.6 (behavior/clock rows). Implemented in galasm.js (`.L`/`.G` parse + compiled record + `updateLatches` + evalOutput), sim.js (latch phase), cgen.js (`latch_` lowering + baked `gen_latch_count`), the `isStateful` classifier (vectors.js + dialogs.js notice), `srv/components/74573.yaml`, and the `examples/74573-latch` parity pair, plus tests. Correction to the original plan: §6.17 said "no runtime change"; the net-resolve/drive/latch paths indeed need none, but the vector runner's stateful decision did — `cgen/runtime.{h,c}` now run rows ordered when `gen_clock_count > 0 || gen_latch_count > 0` (the C analogue of `isStateful`), without which the fast engine re-seeds a clock-less latch to U each row and fails FR-107 parity (§6.17 updated).

## 2026-07-13 — Auto-router avoids coincident corners
What: the draw-time Manhattan router (FR-027c/FR-027d) already refused to run a new route on top of an existing conductor (edge occupancy), but nothing stopped it from turning a bend where an existing wire/bus already turns; two coincident corners draw no connection dot yet read as a T/+ junction, so they looked like connections. The router now collects existing conductors' interior corners and hard-forbids introducing a turn at one of those grid points (a straight pass-through such a point was already barred by the edge rule, since it reuses one of the corner's arms). A route needing a coincident corner degrades to the straight rat's-nest fallback, which is preferable to a misleading corner.
Why: bug report — corner conflicts are very confusing to read.
Touches: FR-027d (in-place rework); design §6.9a (Algorithm). Code: router.js (`occupiedCorners` + hard forbid) plus a router test.

## 2026-07-13 — Project-local component types (FR-121 Phase 2)
What: authored component metadata — New GAL part (FR-066c) and New MEM / memory device (FR-114) — is now written into the current project's reserved `components/` subdirectory instead of the global startup library directory. The client library becomes a two-tier merge: the read-only shared startup library (FR-002) with the current project's `components/` types layered on top. Project-local types load when the project becomes current (New/Open Project, open design) and rescan on Refresh Types (FR-088); the create endpoint (FR-007a) carries the project dir and refuses an `id`/filename colliding with either the project `components/` or the shared library; `GET/POST /api/v1/components` become project-aware while the server stays stateless (project dir per request). Malformed/duplicate project-local files are skipped and reported (FR-074). No auto-migration of parts already in the shared directory (the two example RAM types are moved by hand if wanted).
Why: this is the smaller Phase 2 foreshadowed by FR-121 and the retired FR-120 group — kept small because the explicit, always-current project (FR-121c) lets the server just scan `<project>/components/` with no scope-follows-file plumbing.
Touches: FR-121i (new); FR-002, FR-007, FR-007a, FR-088 (in-place reworks); data-model + glossary. Design §6.2, §6.4, §6.11, §6.12, §6.14, §6.19 (Satisfies + new Phase 2 subsection), request-routing diagram. Implementation to follow: components.go, api.go, api.js, app.js, chrome/project.js, chrome/toolbar/palette, dialogs.js, plus tests.

## 2026-07-12 — New Project's initial design is named after the project
What: entering a new project (New Project, and Duplicate Project's cancelled-pick fallback) creates the fresh design named after the project folder (e.g. `example1`) instead of the FR-045 `unnamed schematic <datetime>` default, so the first save prefills `<project>.json` and becomes the main design.
Why: stakeholder preference — the project's first design almost always shares its name.
Touches: FR-121b (in-place rework); design §6.19.

## 2026-07-12 — Projects (FR-121 group); FR-120 group withdrawn
What: the unpushed FR-120 per-project component-scope group (one spec commit + two implementation commits, 2026-07-11) was **reverted in full** — buggy, and judged the wrong approach: it spent its complexity compensating for the project being implicit (scope-follows-file plumbing, the Save As referenced-type copy, save-first refusals). The **FR-120 number is retired and stays unassigned.** In its place, new **§3.25 Projects** (FR-121–FR-121h): a project is a directory with an optional tolerant `<name>-manifest.json` (display name, main design); project-first lifecycle — File ▸ New/Open/Duplicate Project, current-project indicator, startup empty until a project is chosen, so a design always has a project; boundary strict for designs (children/peers inside; legacy outside refs load+warn, new ones refused) and loose for data (ROM/RAM paths may be absolute anywhere); Save As confined to the project; Duplicate Project is the fork primitive (manifest renamed, shared absolute data paths warned); in-project ROM/RAM paths stored project-relative; save-mode dialogs seed at the project root. Per-project component types return later as a smaller Phase 2 on this foundation (`components/` reserved by FR-121).
Why: the app had converged on "the design's directory" as an anonymous grouping five separate times (FR-098, FR-101, FR-115a, FR-116, and the reverted FR-120); naming it dissolves most of the reverted complexity. A KiCad-conventions review (`divergences.md`) shaped two details: Open Project accepts folder/manifest/design file, and Duplicate Project handles data paths.
Touches: FR-121–FR-121h (new §3.25); FR-004a, FR-044, FR-047, FR-049, FR-050, FR-052, FR-053, FR-097a, FR-114e, FR-114g (in-place reworks); §5 data table, §10 glossary. Design.md pass done: §2.1 (in-place), §3.1 A8–A11 + §3.2 C2 (new — two stakeholder-resolved ambiguities: FR-004's startup design becomes an inert placeholder; Open Project cancel cancels the whole action), §5, §6.4, §6.5, §6.5a (new — server project.go), §6.10–§6.12, §6.14, §6.16–§6.18 (project-root seeding), §6.19 (new — client projects), §7.2, §7.8 (new — manifest format), §8 (five new decision rows), §9, §10, §11. Code follows.

## 2026-07-11 — Bugfix: subunit packages recorded display name, not library id (conformance)
What: `addSubunitPackage` stamped the display name (`"7400"`) into `inst.type` instead of the library id (`"type-7400"`), so Refresh Types (FR-088) silently skipped every placed basic-gate package and save files diverged from §7.2. Fixed to `typeIdentity(type)`; regression tests give the subunit fixtures an `id` distinct from `name`. No spec change — code brought into conformance with the existing spec (found by the 2026-07-08 code review, `Jul8-review.md`).
Touches: FR-088, FR-066e; design §7.2 (no edits — conformance fix).

## 2026-07-10 — Bidirectional (three-state bus) test-vector columns (FR-115i)
What: an effective-`bidir` port (FR-094c/FR-094d) now binds as a **bidirectional test-vector column** (a third `io` group) instead of being omitted with a warning. Each per-row io cell is drive-or-observe over the alphabet `0`/`1`/`H`/`L`/`X` — `0`/`1` drive the net via the simulator's external stimulus (FR-115f/FR-094e), `H`/`L` release and assert, `X` (default) releases without asserting — so one bus column can be driven on some rows/cycles and checked on others (the per-cycle force/measure discipline of §3.19a), reusing the existing per-row combinational (FR-115c) and sequential (FR-115e) runs unchanged. Contended drive (harness + design's own internal driver both enabled) resolves `U` with a normal bus-conflict report (FR-082); the author releases the internal driver via the design's real control inputs. A bidir `portN` expands to N per-bit io columns. Capture fills release cells and preserves drive cells. `.tv` format → **v3** (new `io` arrays; v2→v3 migration adds empty `io`).
Why: user wants to test three-state boundaries (e.g. a 74381's 74244-buffered F outputs feeding a multiplexed bus) directly, rather than being forced to pin each bidir port to a single input/output role via the FR-094d override.
Touches: FR-115i (new), FR-115f (bidir-omit clause superseded), FR-115b/FR-115c/FR-115e (io cell handling), FR-115a (io reconciliation); design §6.16 (`deriveColumns`/`runVectors`/`captureVectors`/`captureRow`/`validateVectors`/format/panel), §7.7 (`.tv` v3, io arrays). **Deferred:** fast-C engine (FR-117/FR-118) does not yet emit io columns; FR-107 parity skips them. Code follows.

## 2026-07-09 — Unequal-width bus joins with a bit-alignment offset (FR-039b)
What: unequal-width bus joins are no longer prohibited (was fable-review W8 / FR-039a). Joining a width-*m* bus to a width-*n* bus (*m* ≠ *n*), whether an end-join (FR-034c) or a T-junction (FR-039/FR-034b), prompts for an alignment offset *k* (the wider bus's bit that maps to the narrower's bit 0); narrow bit *i* ↔ wide bit *k+i*, *k* ∈ 0…(*n*−*m*). New **FR-039b**. The join is a **junction** carrying *k* on `vertex.offset` (not a seamless merge — unequal widths can't be one conductor); the netlist aligns lanes by *k* and warns only on an invalid (hand-edited) offset, superseding the earlier blanket unequal-width warning.
Why: user confirmed unequal-width joins are a real need (e.g. tapping a sub-range of a wider bus); the prior blanket prohibition was wrong.
Touches: FR-039a (reworked), FR-039b (new), FR-034c (width-mismatch clause), FR-060a (save format); design §3.1 (FR-039a/b bullets), §3.2 A7, §6.6 netlist step 3, §6.9 ops (`branchWire`/`joinFreeEnd`). Code follows.

## 2026-07-09 — Persistent RAM in the fast C generator (FR-117c)
What: the fast C code generator now supports RAM save files (FR-114g), withdrawing the 2026-07-08 refusal. New **FR-117c** (the write-direction complement of FR-117b's runtime-read ROM): the generator **bakes** each RAM's save-file path and load-on-start flag into `gen_mems` (a `gen_`/runtime interface change — pre-M7 programs regenerate once); the runtime **loads** a load-on-start RAM at start-up like a ROM but **non-fatally** (missing/malformed → all-U + stderr, per FR-114g) and **writes** each save-file RAM's full contents back (little-endian, U→0, format by extension) on normal termination of **both** batch modes (vector FR-117 and free-run FR-117a), never after the hidden-clock startup refusal. The path is **baked**, not a `--ram` command-line override (contrast FR-117b's `--rom`). Edits: FR-114g / FR-116 (refusal withdrawn), FR-117b (RAM-with-save-file note). New milestone **M7**. Specs only in this step; code follows.
Why: user wants the fast engine to retain and seed RAM across runs like the slow engine already does.
Touches: FR-117c (new), FR-114g/FR-116/FR-117b (edits); design §6.17 (Built-ins/memory bullet, refusals paragraph, M7 milestone), traceability (FR-114g, FR-117c rows). No code changes yet.

## 2026-07-08 — Persistent RAM: per-instance save file, load-on-start (FR-114g)
What: a RAM device may optionally back its contents with a per-instance save file. New **FR-114g**: a `mem`-block save-file path + load-on-start flag; **format/layout identical to a ROM content file** (FR-114e — `.bin`/`.hex`, little-endian `ceil(w/8)` bytes/location); **written on Stop** of an interactive run (normal termination; abnormal exit discards changes), with an undefined (U) cell written as **0** since the byte format can't encode U; **loaded before the first step** when load-on-start is set (overriding the all-U power-up), non-fatally (missing/malformed → all-U + tray report), so a prepared file guarantees fixed initial contents. Applies only to interactive Run/Stop — a test-vector run (throwaway copy, FR-115c) never touches a save file. **Slow-simulator only**: the fast C generator refuses a design whose RAM has a save file (FR-116, alongside the switch-element refusal); a `--ram REFDES=FILE` fast-engine mode is a possible later additive change. Edits: FR-114/FR-114a (RAM gains optional file controls), FR-114f (`mem` block records `ramFile`/`ramLoad`), FR-116 (refusal), FR-053 (picker lists bin/hex). New server endpoint **`POST /ramfile`** (write RAM bytes). Specs only in this step; code follows.
Why: user wants an unrealistic-but-useful way to retain RAM across runs and to seed fixed initial contents, reusing the ROM file format/layout.
Touches: FR-114g (new), FR-114/FR-114a/FR-114f/FR-116/FR-053 (edits); design §6.4 (endpoints), §6.11, §6.13 (load + stop-write), §7 mem-block table, traceability. No code changes yet.

## 2026-07-08 — Off-sheet connectors constrained to one folder (bare filename, no path)
What: off-sheet connector targets (FR-101) may no longer carry a directory path — a target's `file` is now a **bare filename in the same folder** as the referring design, so all peer sheets of one circuit live in a single folder. FR-101 reworked in place (supersedes "relative path, per FR-098"); FR-101b's target-file field now takes a bare name and **rejects** any value containing a path separator (field reverts, no target written), and its save-first rationale reworded (resolving the sibling name / returning via back both need the design to have a folder — the FR-100a interim rule is unchanged). This narrows only off-sheet connectors; sub-design embedding (FR-098) keeps its relative-path model. Specs only in this step — the FR-101b UI code remains reverted in SAVED-FABLE-CHANGES; re-landing it (with separator rejection) is a separate step.
Why: user found a directory path in the target field confusing — it made the flat peer relationship read like hierarchy. A same-folder rule keeps peer sheets visibly flat and removes relative-path entry from the UI.
Touches: FR-101 (rework), FR-101b (edit); design §6.14, §6.17, §7 data table. No code changes yet.

## 2026-07-08 — Off-sheet connector UI: target fields + follow navigation (FR-101b)
What: closes the gap flagged in today's user-manual review — FR-101 specified port off-sheet targets and the simulator honored them (FR-103 flatten), but no UI could set or follow one. FR-101 reworked in place: navigation is **double-click** or context-menu **"Follow off-sheet connector"** (the FR-100 sub-design idiom; a plain click still selects), the apex mark noted. New **FR-101b**: the properties panel shows editable **target file** (relative to the design's save dir) and **target label** fields for a 1-wide port (clearing the file clears the target; portN still deferred); following from a never-saved design prompts to save (FR-100a interim rule) and the navigation joins the back-stack. FR-033b's menu list gains the item. Code: `properties.js` target rows (via `setPortPropsCmd`), `fileops.followTarget` (resolveRel + save-first prompt + navStack push), `interaction.js` dblclick + context-menu wiring, `app.js` callback.
Why: user chose option (a) — implement the missing UI rather than annotate FR-101 as deferred.
Touches: FR-101 (rework), FR-101b (new), FR-033b (edit); design §6.11, §6.14, §10; code properties.js, fileops.js, interaction.js, app.js, commands.test.js. docs/user.md deliberately not updated until the feature is manually verified.

## 2026-07-08 — User-manual sync + FR-004c (menu-less canvas keys specified)
What: third step of the spec review — `docs/user.md` reviewed against the current specs. Manual fixes: §12's "parent must be saved before embedding" removed (contradicted FR-097b — embedding never prompts; only descent does, FR-100a); §12's port direction now documents the FR-094d bidir override (§13 already relied on it); §2's menu list gains the Simulate menu and File ▸ Export…; the sim and vector-panel lock lists say Save **and Save As** (today's FR-087 clarification) and add paste; "＋ GAL"/"MEM" corrected to the actual **NEW GAL**/**NEW MEM** tile labels (FR-114). Newly documented (stakeholder-approved as verified): **File ▸ Export… / NDL** (FR-119/FR-119a), the **transmission gate and relay** built-ins with the switch-element simulation notes and Generate C refusal (FR-071g/FR-071h/FR-083a/FR-116), and the FR-004b menu accelerators in §10/§15. Reverse gap closed with **FR-004c** (new): the long-implemented menu-less canvas keys — `w`/`b` tools, `r`/`Shift+r` rotate, Delete/Backspace, `+`/`-` bus width on a single bus/segment selection, `Ctrl/Cmd+Y` redo alias — existed in code and manual but no spec; now specified (design §6.11 accelerator note + §10 row). Nits: §1 Refresh-Types wording, §14 notes the FR-091 auto-save on reconnect, §11 table gains a 1-wide port pointer row. Flagged, not changed: FR-100/FR-101's off-sheet-connector *UI* (setting a port target; click-to-navigate) is not implemented — flatten/simulation handles targets, but no UI sets one — so off-sheet connectors stay undocumented in the manual pending that work.
Why: manual drifted behind a month of feature work, and it revealed spec-silent keyboard behavior.
Touches: FR-004c (new); design §6.11, §10; docs/user.md §1, §2, §3, §4, §10, §11, §12, §13, §14, §15. No code changes.

## 2026-07-08 — Design-doc consistency sweep (front matter, maps, stale summaries)
What: specs only, no behavior change — the design.md leg of today's review. §1 no longer declares the simulators/transpiler out of scope (both engines shipped, §6.13/§6.17); §4.1's out-of-scope list now names only editing-time ERC (copy/paste/sim/transpiler removed); the header's "restates the requirements / not required reading" claim re-scoped — §2 covers the original editor phase only, requirements.md is the complete index (stakeholder-chosen over full §2 backfill). Stale §2.1/§3.1 summaries corrected in place: FR-005 (full display name), FR-006 (new ordering), FR-041 family + A3 + §11.3 (pack-low acceptance, FR-041c added), FR-057 + §7.2 typeData row (placement-time copy), FR-066 (editor-only ignore), FR-068 ("until the simulator exists"). §6.11 toolbar brought current (Simulate menu, Export…/Generate C…, Paste in the lock list, Save As enabled) with statusbar/BEHAVIORS/indicator "until the simulator" phrasing retired (§6.11/§7.1). Real repo layout adopted: `srv/`+`web/` roots replace the `sim/` tree in §4.2/§6.1–§6.5/§9; §9 rebuilt as the actual file map (no `palette.js` — palette renders in `app.js`; `commands.js`, `model/persist.js`, `engine/memory.js`, `engine/vectors.js`, `chrome/fileops.js` added); §5.1 diagram gains POST /components, POST /file/save, GET /ping and the FR-050 defaults note; §6.1 `--data-dir` default and §9 paths.go note follow FR-050. §10 traceability backfilled (~30 missing FR rows; palette.js refs fixed; closing claim corrected). §12: intro/outro re-scoped as decision records; OQ-003, OQ-004/A5, U1 marked RESOLVED (confirmed by use); the note-editing question renamed **DQ-001** (its old "OQ-011" collided with requirements.md's unrelated OQ-011), §6.9 citations updated; stray trailing code fence removed. Minor: §6.4 409 reason (duplicate id), §6.12 api.js list completed, §6.10 command list extended, §6.9 garbled hit-priority sentence, §6.11 context menu gains "Open sub-design", §11.1 ListDir exts.
Why: second step of the multi-step spec review — design.md's front matter and maps predated the simulator era and no longer described the system or the repository.
Touches: design §1, §2 (header + §2.1), §3.1 A3, §4.1, §4.2, §5.1, §5.3, §6.1–§6.5, §6.9, §6.10, §6.11, §6.12, §7.1, §7.2, §9, §10, §11.1, §11.3, §12 (DQ-001 rename, OQ-003/OQ-004/A5/U1 resolutions). No requirements.md or code changes.

## 2026-07-08 — Requirements consistency sweep (stale cross-references)
What: specs only, no behavior change — a review pass over `requirements.md` fixed stale text left behind by earlier reworks. §7 constraint "copy/paste out of scope" superseded (in scope per §3.5a); FR-004a menu inventory brought current (Export…, FR-119; Generate C…, FR-116) and its simulation-lock lists corrected (Paste disabled per FR-112; Save **and Save As** confirmed enabled — stakeholder ruling: no reason to forbid saving during a run; FR-087/FR-115h aligned, matching the existing implementation); FR-076's "automatic termination per FR-085" removed (a leftover of the auto-terminating combinational model FR-085 superseded); FR-110's "runtime-read memory contents remain open" removed (resolved by FR-117b); FR-101a's "applied per bit for width>1" removed (per-port width died with the FR-094 rework) and FR-060b's port `width` reattributed to portN; FR-057's "copied at the time of save" corrected to placement-time (the premise of FR-088); FR-006's ordering rewritten to match the full-display-name palette (74-series numeric, then free-form-named parts, ties by library id); FR-060c made format-version-neutral (the number lives in design.md §7.4 — it is no longer 1); FR-073's "until the simulator exists" and the glossary's "future fast engine" updated; FR-033d's "§3.3 G2" citation qualified as design.md's; FR-115d "dialog"→"panel"; §5 data table refreshed (type id, refdes series, label, formatVersion, port direction override); OQ-003/OQ-005/OQ-009 marked RESOLVED in place.
Why: first step of a multi-step spec review; the in-place-edit discipline had left dangling references after supersessions.
Touches: FR-004a, FR-006, FR-006a, FR-033d, FR-057, FR-060b, FR-060c, FR-073, FR-076, FR-087, FR-101a, FR-110, FR-115d, FR-115h; §5 data table, §7 constraints, §9 OQ-003/OQ-005/OQ-009, §10 glossary. No design.md or code changes.

## 2026-07-07 — Relay reworked: COIL to the top, footprint 4×4, contact labels
What: the relay built-in's single idealized `COIL` logic pin moved from the left edge to the **top** edge; the footprint widened 3×4 → **4×4**; and the glyph redrawn — a coil (top lead) plus three contact terminals (COM common pole marked with a dot, NO, NC) with **no static contact arm** (a fixed arm could not track the simulated contact state, so it misled more than it helped) — with the three right-edge terminals now labeled **NO**/**COM**/**NC** on the canvas (in a column between the coil and the contact, culled at low zoom like other pin names) so they can be told apart. The relay is the sole built-in that labels its pins (an exception to the built-in label-suppression rule). Visual/pin-layout change only: the coil stays a single logic-level pin (no second terminal, no analog), and because `sim.js`/`cgen.js`/`ndl.js` all key on the pin **name** `COIL`, none of their logic changes.
Why: user request — the coil reads better entering from the top, and the three right-side contacts were indistinguishable without labels.
Touches: FR-071h (edit: COIL pin position, 4×4 footprint, contact labels); FR-012a (relay pin labels culled like others); design §2.1, §6.11 (relay entry, drawRelay, built-in label note); code builtins.js (COIL pin side/position, 4×4, RELAY_ICON), canvas.js (drawRelay + NO/COM/NC labels).

## 2026-07-07 — Transmission gates & relays (bidirectional switch elements, slow simulator)
What: specs only (implementation follows). Two new built-ins — a transmission gate (FR-071g: 2×2, terminals A/B, active-high EN) and an SPDT changeover relay (FR-071h: 3×4, one-pin logic-level COIL, contacts NO/COM/NC, no pick/drop delay — a later additive property) — plus their simulation semantics (FR-083a): **dynamic net merging**. A closed contact drives nothing; it makes its terminal nets the same net for that step's resolution — per-step union-find over closed contacts, one `resolveNet` per merged group (`kind:"pass"` entities in `sim.js`), preserving drive strength, conflict detection (FR-082), and the one-unit control-to-contact delay (control read from `curr`). U control forces the terminal groups U (conservative); charge storage on isolated nodes is an explicit non-goal (isolated → Z; use a weak keeper for retention). Rejected alternative (back-to-back conditional drivers) recorded in design §8 — its reflection latches a released net forever. Stakeholder decisions 2026-07-07: slow engine only for now (Generate C refuses a switch-bearing design with a clear message, FR-116; vectors work day one since they run the slow engine), TG + SPDT relay, no relay delay. NDL export records the new built-ins as virtual-comment lines (FR-119a). Per the feasibility notes in `notes/tg-discussion.md`.
Why: user request — support bidirectional switches (transmission gates, mechanical relay contacts) with no fixed input/output side.
Touches: FR-071g (new), FR-071h (new), FR-083a (new), FR-116 (edit: switch refusal), FR-119a (edit: comment-line list); design §2.1, §6.11, §6.13, §6.17, §6.18, §8, §10, §11.1

## 2026-07-06 — Auto fit-to-screen on design load
What: the last act of loading any design (File ▸ Open and sub-design descend/back navigation) is now an automatic Fit to Screen (FR-022a), so a freshly loaded design arrives framed in the viewport. Implemented as an `onLoaded` callback on `makeFileOps` invoked at the end of `loadIntoStore`, wired in `app.js` to `interaction.fitToScreen`.
Why: user request — avoid landing on a loaded design that's off-screen or at the wrong zoom.
Touches: FR-022a (rework), FR-052; design §6.14 (sub-design Loading note); code fileops.js, app.js.

## 2026-07-06 — Pin connection bubble → connection lead (rectangles/built-ins)
What: replace the FR-013 tangent connection bubble (a white circle, radius 0.25, centered 0.25 grid outside each pin's grid point) with a short straight connection lead — a line segment from the pin's grid point outward along the pin side, 0.5 grid units long — on every non-subunit (rectangle) component, built-in objects included. The visual wire attachment point (`pinVisualPos`, FR-013d) moves from the bubble center (0.25 out) to the lead's outer end (0.5 out); the grid point stays the electrical/persisted coordinate. Subunit symbols (FR-013a/c) and built-ins' own body glyphs are unchanged.
Why: user request — leads read more like a schematic than resting bubbles.
Touches: FR-013, FR-013d, FR-020 (rework); design §3.2 (FR-013/FR-013d/FR-020), §6.8 (component drawing / wire attachment), §6.8a, draw-order note; (code pending) model/design.js, engine/canvas.js, tests.

## 2026-07-06 — Batch Refresh Types tool + FR-088 romFile-preservation fix
What: new offline tool `node web/tools/refresh-types.js [files|dirs]` (default: examples/) applying FR-088 semantics to saved design files: migrates each file to the current format (§7.4, the 1→2 type-id re-key), re-copies library type data through the editor's own refreshInstance (identical subunit split/skip/override-pruning semantics), heals instances whose `type` field carries a stale display name despite a v2 stamp (74381.json's 32 subunit gates — which also silently defeated the editor's Refresh Types), and rewrites minimally in the server's own formatting (wires/vertices/ids/nets untouched). The library comes from the real Go parser via new `srv/cmd/dumplib` (prints List() as JSON), so no running server is needed. Running it on examples/ broke rom-demo parity and exposed a real FR-088 bug: refreshInstance adopted the library metatype's creation-time `mem.romFile`, clobbering the instance's own ROM content binding — fixed in refreshInstance (shared by editor and tool) with a regression test, and FR-088 reworked in place to state the preservation rule. All examples/ refreshed (typeData now carries FR-062e `physical:`); full suite green, 18/18 parity.
Why: user request — batch-refresh every examples/*.json so exports and simulations use current library data (the physical: blocks in particular).
Touches: FR-088 (rework); design §9; srv/cmd/dumplib (new), web/tools/refresh-types.js (new), model/design.js, model/design.test.js, examples/*.json

## 2026-07-06 — FR-119/FR-119a: File ▸ Export… with NDL netlist backend
What: new File-menu **Export…** item (FR-119): a format-choice dialog (NDL only for now; the dialog makes later formats — KiCad — additive), then the standard save-mode file dialog (`.ndl`) and a verbatim write through `POST /api/v1/file/save`. Export is read-only, exports the live design (unsaved edits included), flattens hierarchy exactly like Generate C, and is disabled under the same locks. The NDL backend (FR-119a, `web/js/engine/ndl.js`, §6.18) renders pinouts (physical numbers, `/X` → `X'`, FR-062e power/NC pins; invented numbers + warning for numberless types), a synthetic POWER package wired to every part's power pins (first consumer of FR-062e beyond the parser), a connector package (`J1`) for the design's ports, packages grouped by type with subunit siblings collapsed to their U-stem, and a circuit block of driver-first star connections per net, with virtual built-ins (clock/switch/indicator/pulls/reset) preserved as comments. Deterministic output. The NDL language itself is documented in `docs/netlist-language.md` (committed with this change).
Why: user request — an NDL exporter exercising the FR-062e physical metadata end-to-end, and a File ▸ Export… surface for netlist backends generally.
Touches: FR-119 (new), FR-119a (new); design §6.18 (new), §9, §10 traceability

## 2026-07-06 — FR-062e: exporter-only `physical:` package metadata block
What: specs only (implementation follows). New FR-062e: an optional top-level `physical:` YAML block — `{package?, pincount, power[{name,number}], nc?}` — recording the physical package for netlist exporters (KiCad, NDL, BOM) only. Carried verbatim onto the ComponentType (like `mem:`) and copied into saves per FR-057, so exporters work from the design JSON alone; ignored by the editor and both simulators (FR-062 unchanged — power/ground still absent from pins[], the symbol, and simulation). Presence triggers a physical-completeness validation: all signal pins numbered; signal + power + nc numbers mutually distinct and tiling exactly 1..pincount; power names distinct from pin names; violation rejects the part (log-and-skip). `package` is a free-form string, deliberately without the naming grammar removed by FR-062b. Implemented same day: types.go (PhysicalSpec/PowerPin), yamlparse.go (validatePhysical) + 13 test cases, new library_test.go (parses every real srv/components file strictly — LoadLibrary only log-skips, so library rot was previously invisible to CI), `physical:` blocks in all 31 numbered YAMLs (gap analysis cross-checked each file's unclaimed numbers against the corner-power convention; 7420 nc:[3,11] and 7430 nc:[9,10,13] per datasheet), make-yaml-from-datasheet skill updated. The generated memory devices (type-R8X8, type-RAM256-8) have no physical package and omit the block (supersedes this entry's original "type-R8X8 numbering" intent). The completeness check immediately caught real errors in 74688.yaml — its pin numbers were copy-pasted from 74245.yaml (A4–A7 wrong, whole B port a colliding descending run, header still citing the 74HC245 datasheet); fixed against the 74HC688 pinout (P on even 2–18, Q on odd 3–17, /E=1, /Y=19), along with a behavior typo (`/A6 * B7` → `/A6 * B6`).
Why: enable a future KiCad exporter (and improve the NDL exporter) — power/ground pins and full pin numbering exist nowhere today, and an exporter-side lookup table would rot; the completeness check also audits the existing hand-typed `number:` fields for the first time.
Touches: FR-062e (new); design §6.3, §7.1, §7.6, §10 traceability

## 2026-07-05 — FR-079c: buried registered internal nodes (74HC165 & kin)
What: specs only (implementation follows). New FR-079c: a 74-series behavior block may declare buried registered state (an `internal:` node list, §7.6) that surfaces on no pin, so hidden shift/counter stages model faithfully — driver: the 74HC165 8-bit PISO, which exposes only its last stage (Q7//Q7) of eight. Each buried node is defined by one `.R` equation, powers up U, and rides the one-unit-delay four-state model exactly like a pin net, so a buried shift chain advances one stage per clock. Realized in both engines as a driver-less *virtual net* appended to the net array, reusing readNet/updateRegisters/evalOutput/resolveNet unchanged. FR-079a's async-load caveat cross-references FR-079c. Datasheet verified against the Nexperia 74HC165 PDF (Rev. 8, Table 3): parallel load is asynchronous, CE/ is active-low clock enable (internal clock = CP OR CE/). The library part therefore models load *synchronously* and clock as CP alone — two documented fidelity approximations, consistent with the standing FR-079a/§8 position that the 165's variable async load is outside the dialect. The full 74165 equation set is recorded in design §6.13.
Why: user handoff brief — model shift registers/counters with hidden internal bits; the current engine (readNet resolves only pin signals, register D reads nets not registers) returns Z for a buried .R read, collapsing the chain.
Touches: FR-079c (new), FR-079a (cross-ref); design §6.3, §6.13, §6.17, §7.1, §7.6, §8, traceability, §9. Implementation to follow: types.go, yamlparse.go, galasm.js, sim.js, cgen.js, srv/components/74165.yaml, examples/74165-*, tests (galasm/sim/cgen .test.js, parity.js).

## 2026-07-05 — FR-015a: edge-anchor unit pin name labels for border margin
What: unit-component pin names are edge-anchored (hug their border edge with a small fixed pixel margin, growing inward) instead of centered on a fixed inward-nudged point, so the gap to the component border is constant and legible regardless of name length. Subunit gate labels unchanged.
Why: user feedback — with symmetric centering, longer pin names crowded or crossed the border line and were hard to read; edge-anchoring also avoids eating the center space between opposing labels.
Touches: FR-015a (new); design §6.8 (Component drawing / unit pin-label placement)

## 2026-07-04 — FR-052a: file dialogs remember last-viewed directory
What: open-mode file dialogs (Open, ROM picker, .tv Load) default to the most recently viewed directory, one shared value across all pickers, persisted in localStorage (key `sim.lastDir`) so it survives sessions; both modes record navigation, save-mode defaults unchanged; fallback to caller startPath if the stored dir no longer lists.
Why: dialogs always reopened at the server dataDir, forcing re-navigation every time.
Touches: FR-052a (new); design §6.11 (Dialogs)

## 2026-07-04 — M6 landed: fast-engine hierarchy
What: implementation of the same-day scoping entry (below). cgen.js: generateC(design, {columnsFrom = design}) — columns derive from the root while nets/logic come from the FlatDesign; X-instance/off-sheet refusals reworded to internal unflattened-input guards; SUBUNIT_PKG_RE prefix-tolerant. app.js onGenerateC flattens (loadDesign, rootPath) before generating. runtime.c rt_run_vectors: hidden-clock startup guard — any clock whose gen_labels entry contains '/' → stderr names it, points at --cycles, exit 2 (runtime.h rt_clock doc updated; no interface change, no regeneration needed). parity.js: both legs flatten (loadChildFs), generate with columnsFrom = root, ROM helpers run on the flat design, free-run clock period from the flat clocks; checkPair/checkFree async. New hierarchical parity pair: examples/hier-nand.json (ports A,B → NAND → port Y, embedded typeData) + hier-nand-demo.json (two instances of the same child: NAND then NAND-as-inverter = AND) + hier-nand-demo.tv (4-row truth table). Verified: 16/16 parity checks green incl. the new pair on both legs; hidden-clock guard exercised end-to-end (vector mode exit 2 naming X1/A-1.OUT, --cycles runs and dumps the child clock's net). docs/user.md deliberately untouched pending stakeholder verification (its "sub-designs are refused" sentence in the Generate C section is now stale and will be corrected then).
Why: see scoping entry.
Touches: web/js/engine/cgen.js, web/js/app.js, web/cgen/runtime.{c,h}, web/tools/parity.js, web/js/engine/cgen.test.js, examples/hier-nand{,-demo}.json, examples/hier-nand-demo.tv

## 2026-07-04 — M6 scoped: fast-engine hierarchy (FR-116 rework)
What: specs only (implementation follows). FR-116 reworked in place: generation flattens first (same flatten as the slow sim, FR-102/102a/103) — supersedes the deferred-scope refusal of sub-design instances/off-sheet connectors; columns derive from the top sheet only (FR-115e hierarchy rule); the emitted program's vector mode refuses a hidden clock at startup (exit 2, names the refdes, points at --cycles) while --cycles drives it time-based — the FR-115e rule enforced at run time because one program serves both modes; never-compiles clause unchanged. design §6.17: generateC(design, {columnsFrom}) (root-for-columns / flat-for-netlist split), onGenerateC flattens, refusals demoted to internal guards, SUBUNIT_PKG_RE twin fix, new M6 milestone (runtime hidden-clock guard; parity slow-leg flatten; hierarchical example pair).
Why: last remaining generator work — hierarchy reaches the fast engine now that the slow sim provides the FR-107 parity reference. Stakeholder approved the columnsFrom split and the runtime-enforced hidden-clock refusal.
Touches: FR-116; design §6.17 (generator, preflight, chrome wiring, M6)

## 2026-07-04 — user manual: hierarchical simulation, cycle refusals, auto-reroute
What: docs only, after stakeholder manual verification (2-bit-adder/jeff-adder). §12: ADD-dialog embedding-cycle refusal; interface-change auto-reroute behavior (simple wires only, tray report, no dirty mark); new "Simulating a hierarchical design" subsection (flattening at Run, hierarchical names in messages, child built-ins electrical-only, keep-children-stimulus-free gotcha, unconnected-input U, load/cycle refusals). Test-vectors section: hierarchical designs run flattened, top-sheet columns only, child-clock refusal.
Why: FR-102/FR-097a/FR-099c/FR-115e-hierarchy are user-visible and now verified.
Touches: docs/user.md only

## 2026-07-04 — FR-099c landed: interface-change auto-reroute
What: implementation of the same-day scoping entry (below). subdesign.js: addSubDesignInstance stores `iface`; resolveSubDesigns canonical-sig-compares fresh vs stored (broken child leaves the record untouched), updates it, returns {changed}. persist.js stripSubDesign persists `iface`. router.js: rerouteAttachedWires(design, refdesList) — simple-wire filter (node–bends–node, no interior node), endpoints via pinWorldPos + rotated sideOutward escape (mirrors interaction routerEndpoint), interior bends replaced by proposeRoute output, null route keeps old bends, returns count. fileops.loadIntoStore: per changed instance, reroute + toast, before replaceDesign (no dirty/undo). Tests: 5 new (change detection incl. pre-FR-099c silent adoption, iface round-trip, stale-bend replacement, skip unrelated/tapped + dangling-end routing). Full suite green.
Why: see scoping entry.
Touches: web/js/model/{subdesign,persist}.js, web/js/engine/router.js, web/js/chrome/fileops.js, tests (no further spec changes)

## 2026-07-04 — FR-099c scoped: auto-reroute wires when an embedded child's interface changes
What: specs only (implementation follows). Change request: editing a child design (jeff-adder) re-laid-out its embedded interface on the parent's next open, leaving every attached wire's absolute bend points stale (endpoints follow the derived pin positions; bends don't) — the parent looked scrambled. New FR-099c: load-time auto-reroute of the changed instance's simple attached wires (two endpoints, no junction/tap) via the standard auto-router, reported per instance; complex wires/dangling ends left alone; geometry-only, no command/undo/dirty. Detection: each sub-design entry persists `iface` — the last-resolved designInterface record (the sole, comparison-only exception to FR-098's store-nothing rule; additive-optional field, no formatVersion bump per the defaultRender/target precedent); resolveSubDesigns compares fresh vs stored and returns the changed list; a pre-FR-099c file lacks the record → first load skips, next save writes it. design §6.14: new Interface-change re-route bullet (resolveSubDesigns returns {changed}; rerouteAttachedWires in engine/router.js), instance/persistence field lists gain `iface`.
Why: user hit it embedding jeff-adder into 2-bit-adder after removing the child's test switches; stakeholder chose load-time auto-reroute over a manual command or status quo.
Touches: FR-099c (new); design §6.14 (sub-design instance, loading/re-route, persistence)

## 2026-07-04 — Slow-sim flattening landed (FR-102/102a/103, FR-097a, FR-115e hierarchy)
What: implementation of the same-day scoping entry (below), slow-sim side complete. model/subdesign.js: async `flatten(rootDesign, loadChild, {rootPath})` (expansion + label namespacing + attachment-rewrite stitching + FR-103 peers via synthetic link wires + cycle throw) and `wouldCycle`; the FlatDesign shares the root's component objects (cloning only wires/buses/vertices + shallow sub-design copies) so top-sheet switch clicks stay live during a run (FR-087b) — design §6.14 consumers bullet extended to record this. engine/sim.js: `createSim.run()` flattens before `loadRomContents`+`buildSimulation` (refusals → "cannot simulate:" tray message); SUBUNIT_PKG_RE made hierarchical-prefix-tolerant (key = full prefixed stem). Vector path: FR-115e gains a Hierarchy sub-bullet (runs flatten; deferred scope: a clock generator inside a child/peer is refused — chosen over inventing scripting semantics); vectors.js `refuseHiddenClocks` in runVectors/captureVectors; dialogs.js panel Run/Capture flatten first (design §6.14 bullet corrected: flatten at the caller, runner stays sync). chrome/fileops.js addSubDesign: transitive `wouldCycle` check beside the direct self-embed check (FR-097a). Tests: 12 new (flatten stitch/isolation/portN/nesting/cycle/peers/identity/sharing, prefixed subunit package, hierarchical vector run, hidden-clock refusal, wouldCycle). Full suite incl. parity green. Deliberately not started: cgen consumption (FR-116 deferred scope unchanged); parity slow-leg flatten; docs/user.md awaits manual verification.
Why: slow-sim flattening must exist first as the FR-107 parity reference for the fast-engine milestone.
Touches: FR-115e (new hierarchy sub-bullet); design §6.14 (consumers bullet ×2); web/js/model/subdesign.js, web/js/engine/{sim,vectors}.js, web/js/chrome/{dialogs,fileops}.js, tests

## 2026-07-04 — Flattening scoped: slow-sim hierarchy/multi-sheet (FR-102/102a/103) made concrete
What: specs only (implementation follows; slow sim first, then cgen). Discrepancy flagged and being closed: FR-102/FR-102a/FR-103 and design §6.14's flatten block described behavior never implemented (an X-instance simulates as a behavior-less U-driver via FR-080; targets are ignored; only a direct self-embed check exists). FR-102: port-label namespacing (`X1/CLK`) made explicit. FR-102a reworked: cycle refusal applies to the embedding graph (incl. a target leading back into an ancestor embed); mutual peer targets are legal (de-dup by absolute path) — supersedes refusing connector-graph cycles as such. FR-103: per-sheet tag = file base name (numeric suffix on collision), root unprefixed. design §6.14 flatten block reworked in place: async `flatten(rootDesign, loadChild, {rootPath})` in subdesign.js; refdes+wire/bus/vertex-id+label prefixing; interface stitching by attachment rewrite (pin/connector vertices and bus groupConnections on the instance → the child port's connection pin; buildNets shared-pin union does the join); off-sheet links as synthetic two-node wires between connector vertices; wouldCycle for the ADD dialog; consumers = createSim.run and the vector runner; SUBUNIT_PKG_RE goes hierarchical-prefix-tolerant.
Why: next milestone — hierarchy in the fast simulator; the slow sim's flatten must exist first as the FR-107 parity reference. Stakeholder decisions: peer cycles legal; base-name sheet tags; FR-103 in scope this round.
Touches: FR-102, FR-102a, FR-103; design §6.14 (flatten block)

## 2026-07-04 — cgen: missing FR-116 off-sheet-connector refusal added
What: code-to-spec fix, no spec change. FR-116 requires the generator to refuse designs containing off-sheet connectors (FR-101) as well as sub-design instances, but cgen.js only checked childPath — a port carrying an off-sheet target would have generated with the cross-file link silently ignored. Added the refusal (inst.target → error, same shape as the sub-design refusal) plus a test. Currently defensive: the target field is not yet settable in the model (FR-101 phase 4 unimplemented), so no existing design trips it.
Why: discrepancy found while assessing sub-design support; specs win (CLAUDE.md).
Touches: FR-116 (conformance only); web/js/engine/cgen.js, web/js/engine/cgen.test.js

## 2026-07-04 — user manual: generated-simulator command-line reference
What: docs only. Added a "command line at a glance" synopsis (all four flags — default vector mode, --cycles, --columns; --vcd and --rom as either-mode options — plus the usage/exit-status behavior) to the "Generating a standalone C simulator" section; the flags were previously mentioned only mid-paragraph. Also made the viewer mention tool-neutral: no recommendation, just examples (Surfer, GTKWave).
Why: user request — a command-line program's manual should lead with its flags; verified by the user (VCD flow driven end-to-end with Surfer).
Touches: docs/user.md only (no FR or design-section changes)

## 2026-07-03 — M5 landed: runtime ROM loading (--rom)
What: runtime.c/h — rt_mem gains refdes/rom_file, loses rom/rom_len (interface change: pre-M5 programs regenerate once); mem_load_all in rt_init resolves each ROM (--rom REFDES=FILE override, else recorded path, else basename in cwd; every failure exits 2 with the FR-117b messages), rom_read_file parses per FR-114e (.bin raw, .hex whitespace-separated byte tokens), mem_reset seeds from the loaded bytes. cgen.js: generateC(design) — refdes + content-file path baked, no bytes, no generate-time warning; cgen tests updated. parity.js: romArgsFs passes --rom overrides on both legs (JS engine keeps loadRomContentsFs). app.js needed no change — the §6.17 loadRomContents preload was discovered never wired in (latent all-U-ROM bug in app-generated programs, mooted by FR-117b); design §6.17 corrected. Verified: one binary served the original and a swapped rom-demo.hex via --rom; error paths and basename fallback exercised; full suite green.
Why: implement FR-117b per the M5 scope; the discrepancy fix keeps design §6.17 truthful to the code.
Touches: FR-117b; design §6.17 (M5 milestone, chrome wiring); web/cgen/runtime.{c,h}, web/js/engine/cgen.js, web/js/engine/cgen.test.js, web/tools/parity.js; docs/user.md (verification waived by user)

## 2026-07-03 — M5 scoped: runtime ROM loading (--rom) specified
What: Specs only (implementation follows). New FR-117b: the generated program reads each ROM's contents at startup — generator bakes refdes + content-file path instead of bytes (supersedes FR-116a's bake-the-bytes clause); source priority --rom REFDES=FILE (repeatable) else baked path as recorded else basename in cwd; every load failure exits 2 (unresolvable baked path names the refdes and describes --rom); format/packing per FR-114e. FR-116a edited in place (self-contained to compile; content file needed at run time). OQ-012 marked RESOLVED (nothing remains open). design §6.17: generateC(design) signature, built-ins/memory bullet, chrome wiring (loadRomContents preload dropped), dependencies, new M5 milestone (rt_mem gains refdes/rom_file, loses rom/rom_len — interface change, pre-M5 programs regenerate once; mem_load_all in rt_init; parity uses --rom).
Why: change request — swap a ROM backing file without rebuilding generated simulators; resolves OQ-012's last sub-question.
Touches: FR-117b (new), FR-116a, OQ-012; design §6.17 (generator, chrome wiring, dependencies, M5 milestone)

## 2026-07-03 — parity.js free-run leg
What: parity.js additionally checks FR-117a for every examples/*.json design the generator accepts (with or without a .tv): slow simulator run free for 8 × clockPeriod unit steps (FR-071b single-clock rule), observable columns rendered as the FR-117a LABEL=v dump, line-diffed against the compiled program's --cycles 8 stdout.
Why: the M4 free-run verification was a throwaway script; this makes it a regression check.
Touches: design §6.17 (M4 milestone); web/tools/parity.js

## 2026-07-03 — M4 landed: free-run --cycles and --vcd, completing M4
What: runtime.c only, per the M4 design (no generator change). Free run (FR-117a): a sim_time counter (incremented in rt_step, mirroring sim.js simTime), a freerun branch in drive_builtins computing the clock's FR-084 square wave from period_ns and the reset's FR-071b window from cycles × clockPeriod, rt_run_free (N × clockPeriod bare steps, then the LABEL=v observable dump), and --cycles N flag parsing (positive-int validated, stdin untouched). VCD (FR-118): --vcd FILE in both modes — $timescale 1ns header, one scalar per observable column, #0 power-up $dumpvars, change-only records sampled by rt_step every unit step, 0/1/U/Z → 0/1/x/z. Free run parity-checked against the slow simulator run free on examples/counter and examples/simple174; full suite green. docs/user.md §"Generating a standalone C simulator" updated (verification waived by user) — including stale M2/M3 limits text (tv2txt/--columns; only sub-designs refused now).
Why: M4 implementation per design §6.17 milestones; completes the generator milestone plan M1–M4.
Touches: FR-117a, FR-118; design §6.17 (M4 milestone); docs/user.md

## 2026-07-03 — M4 scoped: free-run --cycles and --vcd specified
What: Specs only (implementation follows). New FR-117a: free-running batch mode — `--cycles N`, time-driven clock/reset built-ins mirroring the slow simulator's simTime evaluation (FR-084/FR-071b), run N × clockPeriod unit steps, final LABEL=v observable dump on stdout. FR-118 edited in place: `--vcd <file>` specified — both batch modes, $timescale 1ns, one signal per observable column, per-step value changes, 0/1/U/Z → 0/1/x/z. FR-110/FR-117/OQ-012 cross-references updated; design §6.17 M4 milestone expanded (runtime-only change; gen tables already bake period_ns/cycles).
Why: M4 scoping per design §6.17 milestones; resolves OQ-012's open run-length/termination flags (runtime-read memory contents stay open).
Touches: FR-117a (new), FR-118, FR-110, FR-117, OQ-012; design §6.17 (M4 milestone)

## 2026-07-03 — M3 step 3: memory (RAM/ROM), completing M3
What: The memory core (memory.js) is re-expressed in runtime.c (mem_decode/mem_write_all/mem_drive_all/mem_reset), runtime-owned and driven from a generated gen_mems[] table (const wiring + baked ROM bytes; per-instance store lives in the runtime). RAM WE/-edge writes latch in the step's latch phase, data drive in the contribution phase; RAM powers up U, ROM seeds from baked contents (FR-116a). cgen.js emits gen_mems and bakes ROM from the romContent map; only sub-design instances remain refused. parity.js gained fs-based ROM loading (loadRomContentsFs) for both engines. New parity pairs examples/rom-demo (ROM + rom-demo.hex) and examples/ram-demo (1-bit RAM + tri-state data buffer + dummy clock); parity clean fast-vs-slow. M3 complete.
Why: M3 final step per design §6.17 milestones — the fast engine now covers memory.
Touches: FR-114d, FR-116a; design §6.17 (M3 milestone, M2 parity harness)

## 2026-07-03 — M3 step 2: per-output .CLK with async .ARST/.APRST
What: cgen.js now lowers per-output-clocked .R outputs (FR-079a) alongside the global-clock family in one part — each self-clocked output edge-detects its own .CLK against a per-output prevClk and applies async .APRST (preset) then .ARST (reset, wins); global AR/SP restricted to the global-clock register indices. Refusal narrowed to memory only (step 3). Runtime unchanged. New sequential parity pair examples/2-bit-SR (7474 dual D-FF); parity clean fast-vs-slow.
Why: M3 second step per design §6.17 milestones — independent clock domains and async set/reset.
Touches: FR-079a; design §6.17 (M3 milestone)

## 2026-07-03 — M3 step 1: registered (.R) outputs on the global clock
What: cgen.js now lowers global-clock .R registered outputs (incl. global AR/SP) instead of refusing them — per-instance reg_<refdes>[] state, rising-edge latch in gen_latch mirroring sim.js updateRegisters, drive reads back the register. Runtime unchanged (sequential vector path already existed). Refusal narrowed to per-output .CLK/.ARST/.APRST (step 2) and memory (step 3). New sequential parity pair examples/simple174 (74174); parity clean fast-vs-slow.
Why: M3 first step per design §6.17 milestones — sequential support, smallest slice first.
Touches: FR-079; design §6.17 (M3 milestone)

## 2026-07-03 — M2: fast-vs-slow parity harness (FR-107 check)
What: Added web/tools/parity.js — for each examples/ design+.tv pair it loads the design (deserializeDesign), reconciles the .tv to deriveColumns, runs runVectors (JS) and generateC+cc (C) on the same reconciled rows, and diffs the compiled program's stdout transcript against the JS result rendered into the identical FR-118 format. Generator refusals (memory/sub-design/.R, M3+) report as skips; exits nonzero on any diff. Resolves the §12 harness-location open item (web/tools/parity.js).
Touches: design §6.17 (M2), §9 file manifest, §12 (open item resolved)

## 2026-07-03 — M2: tv2txt (.tv → generated-program stdin rows)
What: Added web/tools/tv2txt.js — `node tv2txt.js <program> <file.tv>` reads the program's baked column set via `--columns`, reuses deserializeVectors + reconcileVectors (§6.16) to align the file's (refdes,pin) columns to the program's positional row order (inputs default 0/clock C, outputs X; warnings for one-sided columns), and writes plain-text rows to stdout so `tv2txt … | ./sim` runs the vectors. Establishes web/tools/ as the fast-engine dev-tooling home.
Touches: design §6.17 (M2), §9 file manifest, §12 (harness-location open item)

## 2026-07-03 — M2: settle column-identity encoding and readout mechanism
What: Resolved the two M2 sub-decisions the design left open: each column's (refdes,pin) identity rides as extra refdes/pin string fields on rt_incol/rt_outcol (not a parallel table), and tooling reads the baked column set via a runtime --columns dump mode (no .c parsing). Unblocks tv2txt.
Touches: design §6.17 (M2 milestone)

## 2026-07-02 — Fix paste refdes remap for sub-design and note series
What: Copy/paste of a sub-design IC threw "cannot remap reference designator X1" — the clipboard's X series regex expected a hyphenated `X-<n>` while sub-design instances are `X<n>` (FR-098a); also added the missing `N-<n>` note series so pasting a selection containing a text note no longer throws. Corrected design.md's stray `X-<n>` prose to match FR-098a and the code.
Touches: FR-098a; design §6.14, §6.15

## 2026-07-02 — M2 note: tv2txt must reconcile; generator to bake column identities
What: Captured the 74381-run lesson — a naive positional .tv dump fails when the file asserts a column subset; the M2 tv2txt converter must reconcile by (refdes,pin) like the panel, and the generator will bake each column's (refdes,pin) identity into the emitted .c with a tooling-readable dump.
Touches: design §6.17 (M2 milestone); gen-open.md (Still open)

## 2026-07-02 — Verbatim-text save endpoint for C-generator delivery
What: Added `POST /api/v1/file/save` ({path, content} → atomicWrite, no JSON interpretation) and corrected design §6.17 to use it for the three generated files.
Why: Implementation revealed §6.17's plan to reuse `/design/save` was wrong — that endpoint requires a valid-JSON body (json.Indent), so C source cannot ride it.
Touches: design §6.4, §6.17 (corrected)

## 2026-07-02 — Fast (generated C) simulator: design settled
What: Specified the code generator's deliverable and I/O, resolving OQ-011 and the `gen-open.md` open items: Simulate ▸ Generate C… writes `<design>.c` plus a fixed, human-readable, documented `runtime.h`/`runtime.c` pair (two-file delivery, plain `cc` compile, no tool-invoked compilation); `.tv`-mirroring vector rows on stdin as the first batch mode; stdout transcript + stderr conflict reports (VCD as a later `--vcd` flag); byte-per-net four-state encoding; hierarchy refused in v1; ROM contents baked at generate time.
Why: `.tv`-driven execution is the cheapest FR-107 parity harness (generator first, stimulus immediately after — see gen-open.md sequencing); a hand-written runtime keeps the re-expressed slow-sim semantics in one auditable, documentable place.
Touches: FR-110, FR-116, FR-116a, FR-117, FR-118 (new); OQ-011 (resolved), OQ-012 (updated); design §6.17 (new), §8, §9, §10, §11.1, §12

## 2026-07-02 — Fast-engine sequencing: `.tv` as the first batch stimulus mode (advice)
What: Recorded the recommended ordering for the not-yet-written fast (generated-C) simulator. Fast-C stimulus cannot precede the generator (it is the generated program's force/read ABI, gated on OQ-011 and batch run-control), but `.tv`-driven verification should be the generator's first batch milestone — ahead of the memory-as-stimulus/CPU direction — because diffing one `.tv` through both engines is the cheapest FR-107 parity harness and reuses existing infra (FR-115/FR-115f/FR-094e). Advisory only; no behavior or code change.
Touches: OQ-012 (inline update); gen-open.md (new "Sequencing" section). No FR/design changes.

## 2026-07-02 — Test-vector editor: modal dialog → docked bottom panel
What: The Test Vectors editor moves from a `.dialog-overlay` modal to a modeless panel docked in the bottom third of the canvas area, so the schematic stays visible and navigable (pan/zoom) while authoring vectors. The Simulate ▸ Test Vectors item toggles it open/closed. While the panel is open the design is read-only, generalizing the FR-087 simulation lock to `simulating || vectorPanelOpen` (new `store.isReadonly()`): canvas mutations and design-modifying commands are disabled and the interactive Run button is disabled (panel ↔ live-sim mutual exclusion), but Select, pan, zoom, and Fit remain. The canvas keeps its viewport and aspect ratio — only its visible extent shrinks (ResizeObserver refit, no rescale). Runner/format/`.tv` unchanged; columns are a stable snapshot since the design can't change while open.
Why: The modal covered the schematic the user needs to see (to correlate columns with switches/indicators/ports and sanity-check Capture).
Touches: FR-115b (reworked modal→panel), FR-115h (added — read-only lock, mutual exclusion), FR-004a (Simulate item toggles panel); design §6.16 (panel, chrome wiring, read-only lock, dependencies).

## 2026-07-01 — Sequential test vectors (FR-115e implemented)
What: Test vectors now cover clocked designs. A sequential vector set's rows run in order on a single simulation instance (state persists row to row) and the run owns the clock deterministically: clock/reset time-based behaviors are suppressed (buildSimulation scriptedClocks) and the runner drives their nets as scripted stimulus (setStimulus). Each clock generator contributes a 0/1/C input column in the classic PLD/JEDEC style (C = one positive pulse, the new-row default); each row settles to quiescence per phase (FR-085 bound). Before row 1 an implicit power-on preamble asserts every reset built-in for its own `cycles` worth of scripted pulses (stakeholder-chosen over scripted reset columns). Capture runs the same ordered pass. Combinational designs keep FR-115c unchanged; `.tv` bumps to formatVersion 2 (identity migration — shape unchanged, marks the C symbol). The FR-115g guard is removed (superseded).
Why: FR-115e was the recorded deferred direction; refined here to settle-phases instead of a fixed step count per row (fixed counts are fragile against logic depth) and to a power-on preamble for reset (matches the interactive simulator's power-on feel, keeps tables small).
Touches: FR-115e (reworked from deferred stub), FR-115/FR-115a/FR-115b/FR-115c (scope/columns cross-refs), FR-115g (superseded); design §6.13 (scriptedClocks, setStimulus), §6.16 (sequential runner, captureVectors, dialog), §7.7 (v2, C symbol), traceability table.

## 2026-07-01 — Clocked-design guard in the Test Vectors dialog (FR-115g)
What: The test-vector table editor now detects a design containing a clock generator and disables Run and Capture with a persistent notice; row editing, Load, and Save stay available.
Why: Test vectors are combinational-only (FR-115) — a clocked design never quiesces, so each row burned the full 10,000-unit settle bound and produced meaningless results with no warning. Cheap footgun guard until sequential vectors (FR-115e) land, at which point it is superseded.
Touches: FR-115g (new); design §6.16 (hasClockGenerators, dialog guard), traceability table.

## 2026-06-30 — Test vectors bind to ports by the port's own identity (FR-115f)
What: Test vectors can now drive/observe a design's ports (FR-094/portN FR-071e), not just switches/indicators — the unit under test is always the design shown in the editor. A port column is identified by the port's OWN (refdes,pin) — (refdes,"P") for a 1-wide port, (refdes,"P"i) for a portN bit — the natural, stable identity an author writes by hand, so a .tv reconciles by (refdes,pin) and no helper components are synthesized. Ports bind by effective direction (FR-094c/FR-094d): in→input column, out→output column, bidir→skipped with a warning. portN expands uniformly into N one-bit columns. The runner drives input ports via the new simulator stimulus (FR-094e/§6.13) and reads output ports directly off their nets; port columns union with any switch/indicator columns.
Why: An earlier wrapper scheme keyed columns by synthesized helper instances, which didn't match a hand-authored .tv (it keys by the port) and produced a flood of reconcile warnings. Binding by the port's own identity is what users expect and what existing .tv files use.
Touches: FR-115f (new), FR-115/FR-115b/FR-115c (cross-ref); design §6.16 (deriveColumns ports, simulateRow stimulus/direct read — no wrapper), §7.7 (port columns).

## 2026-06-30 — Port pins are net members; slow simulator gains external stimulus (FR-094e)
What: A port's connection point now participates in the netlist as a member of the net it taps, so the net is observable and drivable by the port's (refdes,pin) — (refdes,"P") for 1-wide, (refdes,"P"i) for portN bits (portN bits were already members via their bus snap; 1-wide ports were not). buildNets step 6 attaches each connector's own pin to its lane (the label still names the net). buildSimulation(design,{stimulus}) accepts a {refdes,pin,value} list applied as strong drivers each step, forcing those nets with no placed component. Together these make a port a first-class probe/stimulus point.
Why: The enabling mechanism for FR-115f port binding — read an output port directly, force an input port — reusing the existing driver path instead of synthesizing components or inventing a force-net-by-id API.
Touches: FR-094e (new); design §6.6 (netlist step 6), §6.13 (buildSimulation stimulus); OQ-012 (slow-engine stimulus note).

## 2026-06-30 — Manual direction override for bidir ports (FR-094d)
What: A port whose derived direction (FR-094c) is bidir may carry an optional in/out override; effective direction = override when set and derived is bidir, else the derived value. Definite in/out stay fully derived/read-only (FR-094c's anti-staleness guarantee preserved); the override self-heals if the net later leaves bidir. Applies to portN (aggregated) too. The effective direction feeds the embedded-IC layout (FR-099), test-vector binding (FR-115f), and the save format (which also persists the override itself). Properties panel shows an editable selector only for a derived-bidir port.
Why: The derivation conservatively reports bidir for a three-state output acting as a switchable driver (e.g. a 74381 F bus feeding a mux); the wiring genuinely can't distinguish that from a true bidirectional bus, so a designer hint is warranted exactly there.
Touches: FR-094d (new), FR-094c/FR-060b/FR-071e/FR-095/FR-099 (cross-ref); design §6.14 (effectivePortDir, properties panel, designInterface), §7.2 (dirOverride field).

## 2026-06-28 — Segment-granular wire/bus selection and single-leg delete (FR-033d)
What: A plain click on a wire/bus segment now selects just that segment (KiCad-style), highlighted on canvas, instead of the whole conductor (FR-031 reworked). A new deleteSegment op (FR-033d) deletes the selected leg via Delete or a "Delete segment" context-menu item: it cuts the path at that edge, promotes a cut bend to a dangling free endpoint, drops a degenerate half, and runs cleanup — interior cut → two dangling wires, end cut → one shorter wire plus an unconnected endpoint. Generic over wires and buses (parts inherit width/bitNames; groupConnections follow their endpoint). Whole-conductor delete stays available via "Delete wire/bus" and rubber-band select. Drag-to-insert-bend (FR-031) and rotate/move (components-only) are unchanged.
Why: Familiar KiCad selection feel and the ability to delete a single leg without redrawing the whole wire.
Touches: FR-031 (reworked), FR-033d (new); FR-033b (context menu), FR-020d (properties), FR-016b (marquee scope); design §6.6 (deleteSegment), §6.9 (segment select/delete FSM), §6.11 (context menu).

## 2026-06-28 — Beginning/completing a wire/bus on a dangling end joins them into one (FR-034c)
What: Beginning or terminating a new wire (or bus) on an existing dangling endpoint used to create a junction (black connection dot) because the start/completion paths only saw the host segment and treated the click as a branch. Now danglingEndAt detects a free, non-snapped end of the same conductor type (same width for buses) on both the start and completion paths and returns a vertex source/target, and joinFreeEnd splices the two conductors into one continuous conductor — the shared point becomes a bend (pruned if collinear, FR-033c), no junction, no dangling mark. Width-mismatched bus joins are rejected (FR-039a); a wire on a dangling bus end still taps a bit (FR-043b). Scoped to the add commands, not global cleanup.
Why: A dangling-end termination should merge wires, not stamp a connection dot.
Touches: FR-034c (new); FR-027e (completion targets); design §6.6 (danglingEndAt/joinFreeEnd), §6.9 (join-on-dangling-end).

## 2026-06-28 — Fit to Screen command in the View menu (FR-022a)
What: Added a View-menu "Fit to Screen" command that sets zoom and pan together so the whole design (components, wires, buses) fits the canvas with a small margin, centered; clamped to the zoom range and a no-op on an empty design. No keyboard accelerator (per user). Available while simulating, like the other zoom items.
Touches: FR-022a (new); FR-004a, FR-004b (View menu listing / accelerators); design §6.11.

## 2026-06-27 — A multi-bit interface is a pin group, not a "wide" pin (FR-095/FR-099, OQ-010b)
What: An embedded sub-design exposed a portN as a single pin carrying a width=8 attribute, which the bus tool (group-based snap) could not connect to. Resolved on the principle that a pin is always one bit — bit-width belongs to buses and pin groups, never a pin. synthTypeForInterface now expands a width-N interface signal into N one-bit pins (<label>0..<label>(N-1)) plus a pinGroups entry named <label>, so a matching bus snaps via the ordinary group machinery (FR-041/FR-042). Pins no longer carry a width attribute. The 1-wide port is now strictly one bit: its per-port width field and the properties-panel width control are removed (the long-standing "fat pin" confusion). OQ-010(b) resolved (was "single wide pin"); the 1-wide-port width field is superseded.
Why: The wide port rendered as an unconnectable single pin in IC form; the root cause was treating a pin as having width.
Touches: FR-094, FR-094a, FR-095, FR-099, FR-071e; OQ-010; design §6.14 (port built-in, interface resolution, sub-design instance), §7.2 fields table

## 2026-06-27 — Multi-bit port (portN) replaces fixed 8-wide port8 (FR-071e)
What: The fixed 8-wide port (port8) is generalized to a variable-width multi-bit port (portN): dropping its palette tile opens a modal to choose a bit width 2–16 (default 8), fixed for the life of the instance (not editable afterward, no properties width control). Its pins/group/footprint (P0..P(N-1) in group P, 3×(N+1)) are generated for the chosen width. Crucially it is promoted to a real interface element: it now contributes one width-N pin to the design's external interface (FR-095) with a direction derived from its wiring (FR-094c), aggregated across its bit nets — fixing the bug where an 8-wide port rendered nothing when its design was embedded. Clean break: the old type-port8 id is no longer recognized. Same-label per-bit joining (FR-094a) and off-sheet links (FR-101) stay deferred for portN (its pins join nets through drawn buses/wires, not connector vertices).
Why: An 8-wide port placed in a child design vanished when the child was embedded, because designInterface only admitted renderType "port"; promoting it (and making width user-chosen) makes wide buses usable across the hierarchy.
Touches: FR-071e; FR-095, FR-094c (clarified for multi-bit); design §3.18 built-ins list, §6.8 render branch, §6.14 (port built-in, interface resolution)

## 2026-06-27 — Port direction derived from wiring (FR-094c)
What: A port's direction is no longer a hand-set in/out/bidir field; it is derived live from the port's net — bidir if the net touches any bidir/tristate pin (RAM/ROM data), else output if driven by a plain output pin, else input (also when unconnected). The properties panel shows it read-only. designInterface derives it via a new portDirection() helper, so an embedded sub-design's IC lays inputs on the left and outputs on the right correctly without the user having to mark each output port. The save format stores the derived value (written at save). Netlist/sim are unaffected (ports join nets by label; direction only drove IC layout + display).
Why: User embedded a sub-design whose output ports were left at the default "in" and so rendered on the wrong (left) side; direction should track the wiring.
Touches: FR-094, FR-094c (new), FR-095, FR-099, FR-060b; design §6.14, §7.2.

## 2026-06-27 — Sub-design child path: absolute in memory, relative on disk (FR-097b/FR-098/FR-100a)
What: Adding a sub-component no longer requires saving the parent first. A sub-design instance now holds its child reference as an absolute path in memory; fileops relativizes it to the parent's save dir on save and absolutizes it on load. Embedding places the instance immediately like any other component, with no save prompt. As an interim (phase 1), descending into a sub-design of an unsaved parent still prompts to save the parent (so Back can return to it via its file); a later change may retain an unsaved parent in memory so even descent needs no save. Also fixes a latent bug where Save As into a different folder left the stored relative path pointing at the old location.
Why: The save dialog appearing on embed (to compute the relative path) was confusing; the relative path is only needed on disk, not to place the instance.
Touches: FR-097b, FR-098, FR-100a (FR-047/FR-057/FR-060b context); design §6.14, §7.4.

## 2026-06-27 — Confirm before overwriting an existing design file (FR-049b)
What: A save prompt (first save or Save As) that targets a path already naming an existing file now asks the user to confirm the overwrite, and aborts the save if declined. Implemented in the save-mode file dialog. Subsequent saves of the same design to its own file (FR-048) are unaffected — they skip the dialog and still overwrite silently.
Why: User twice clobbered an existing design file by saving a new design over it with no warning.
Touches: FR-049b (new; FR-047/FR-048/FR-049); design §rendering FR-049b.

## 2026-06-27 — Wire/bus endpoint sheet: a junction reads as connected (FR-020d)
What: In the read-only wire/bus property sheet, a plain junction endpoint (FR-034) now reads "junction (x, y)" instead of "unconnected (x, y)". A junction always ties two or more conductors, so labeling it unconnected was wrong and misleading; only a genuinely dangling free end (FR-029) still reads "unconnected (x, y)".
Why: User reported a connected junction (a dot where two wires meet) being shown as not connected.
Touches: FR-020d; design §properties (describeEndpoint).

## 2026-06-27 — Palette half heading bars (FR-006a)
What: Each half of the tool palette gets a small fixed (non-scrolling) heading bar above its tiles, in the tile-label font: "TTL Components" (upper) and "Built-In Components" (lower). Each half is restructured into a flex column of heading + scrolling tile grid.
Why: Label the two regions so their distinction is obvious.
Touches: FR-006a; design §rendering FR-006a, §palette component.

## 2026-06-27 — Zoom-based label culling (FR-012a)
What: As a component symbol shrinks on screen, its labels are progressively dropped so fixed-size text doesn't bury a small symbol: below a first threshold pin name labels disappear, below a second the type display-name line disappears too, leaving only the U-number (re-centered). Gated on apparent on-screen symbol size — min footprint dimension × pixels-per-grid-unit — not raw zoom, so a physically larger part keeps its labels to a lower zoom than a small one. Subunits gate only the pin-label step; built-ins are unaffected. Chosen with the user over text-measurement and raw-zoom-factor alternatives.
Why: At small on-screen sizes the fixed-pixel pin/type text overwhelmed the scaled symbol into a mess of squiggles.
Touches: FR-012a (new; FR-012/FR-015); design §rendering FR-012a.

## 2026-06-27 — Right-click recenter arms a pending zoom anchor (FR-023b)
What: After a right-click recenter, a zoom (FR-022) begun before moving the mouse now anchors at the canvas center instead of the stale cursor position, so the recentered point stays fixed under the zoom. A browser cannot warp the OS cursor the way KiCad does, so a pending zoom anchor at canvas center is armed on recenter and cleared on the next pointer movement.
Why: Previously the recentered point drifted on the first zoom because wheel zoom anchored on the off-center cursor.
Touches: FR-023b (FR-022); design §interaction state table.

## 2026-06-26 — Test vectors, combinational v1 (FR-115)
What: A new **test-vector** feature — an authored table of input patterns + expected outputs, run against the slow simulator with pass/fail scoring. v1 is combinational-only: inputs drive the design's input-switch built-ins (FR-071c), outputs check its indicators (FR-068/FR-071d). Reached from a new **Simulate ▸ Test Vectors…** menu (FR-004a); a large modal table editor (columns auto-derived from the design) with **+Row**, **Run**, **Capture** (fill expected from a sim run), and **Load/Save** of a `.tv` JSON sibling file via the existing server file browser (FR-053). The run executes on a throwaway clone of the design — never mutating, dirtying, or undoing it — settling each row independently like the live combinational simulator (FR-085). Decided with the user: bind to switches/indicators (not ports) for v1; capture-expected included; sibling-file storage; large modal surface. Sequential vectors with a vector-owned deterministic clock are recorded as the forward direction (FR-115e) but not built. This revives the separate-test-vector-format idea OQ-012 had set aside; OQ-012 updated to note vectors (block I/O verification) and memory-as-stimulus (program driving) now coexist.
Why: Automate verification of combinational logic instead of manually toggling switches and eyeballing indicators.
Touches: FR-115/115a–e (new), FR-004a (Simulate menu), OQ-012 (revised); design §6.16, §7.7, traceability.

## 2026-06-26 — Rename the New-GAL / New-MEM palette buttons (FR-066c/FR-114)
What: The upper-palette action tiles now read **NEW GAL** and **NEW MEM** (were "+ GAL" and "MEM"), at the same small font the part tiles ("74163") use. A new `.galdlg-newtile` CSS rule lets the two-word label wrap to two lines so it fits the fixed 48px tile without enlarging the font.
Why: Clearer that the buttons author a new part/device, not place an existing one.
Touches: FR-066c, FR-114 (button labels); design §6.11.

## 2026-06-25 — Persist generated memory devices to the component library (FR-114f)
What: Memory devices created via the MEM button are now written to srv/components as .yaml artifacts and registered live, exactly like authored GAL parts (FR-007a) — resolving the last deferred memory-device aspect (FR-114b/OQ-013). The device YAML carries its explicit pinout (pins + ADDR/DATA groups) plus a `mem:` block {kind, addressBits, dataWidth, locations, romFile?}; the server parses it generically and serves it from /components, so on reload the device reappears in the palette, places, and simulates (the built-in behavior binds from the serializable `mem` data, not session-only code). Creation only — the server unconditionally refuses to overwrite an existing id or file (409, surfaced inline); a full in-app editing interface is deferred. Scope decided with the user: MEM only (GAL already persisted); full serialized-type YAML (explicit pins) rather than a minimal mem block.
Server: ComponentType gains a Mem field; yamlparse parses the `mem` block; Create accepts a part carrying either a partnumber (GAL) or a mem block. Client: new memDeviceYaml serializer; onNewMemDevice now POSTs via createComponent instead of the in-session registry.
Touches: FR-007a (mem devices + never-overwrite), FR-114b (persistence implemented), FR-114c (server-side dup reject), FR-114f (new), OQ-013 (resolved); design §6.4, §6.11, §7.1, §7.6, traceability.

## 2026-06-25 — Remove bend points that don't bend (FR-033c)
What: Non-bending (collinear) bend points are no longer created or kept by editing actions. On completing a new wire or bus, the committed path is pruned of any interior bend collinear-and-between its neighbours (covers straight-line waypoints and collinear routed corners) — part of the single creation command. On ending a drag of an existing bend, a now-collinear bend is deleted rather than moved. On ending a drag begun on a straight segment, a released-collinear point creates no bend. Applies to wires and buses alike; only these new actions, no retroactive sweep. Implemented via new pure helpers geometry.js isRedundantBend/pruneCollinearBends (cross-product within 1e-9 + bounding-box containment); model addWire/addBus untouched. Decisions (with the user): apply to both wires and buses; suppress the straight segment-drag bend; new actions only.
Touches: FR-033c (new); design §6.7, §6.9.

## 2026-06-25 — Menu keyboard accelerators + visible hints (FR-004b)
What: Standard accelerators added to the menus where they make sense, shown right-aligned in each menu row. New bindings: File Open Ctrl/Cmd+O, Save Ctrl/Cmd+S, Save As Shift+Ctrl/Cmd+S; View Zoom In Ctrl/Cmd+=/+, Zoom Out Ctrl/Cmd+-. Existing Edit shortcuts (Undo/Redo/Copy/Paste) now also display their hints. New gets none (Ctrl/Cmd+N is browser-reserved and uninterceptable) and Refresh Types none. The new File/View keys live in interaction.js's global keydown handler (initInteraction now receives fileops); Save and zoom stay live while simulating, Open is gated by the lock. Hints are platform-appropriate (⌘/⇧ on macOS, Ctrl+/Shift+ elsewhere). Decision (with the user): leave New unbound rather than advertise a key the browser won't deliver.
Touches: FR-004b (new); design §6.11.

## 2026-06-25 — Properties panel: synthetic endpoint sheet for a selected wire/bus (FR-020d)
What: Selecting a single wire or bus now shows a read-only property sheet naming the conductor's two endpoints, generated dynamically each selection (designator labels can change, FR-011b). A component-pin endpoint reads "<designator> <pin>"; a bus-breakout tap reads "<group>[<bit>]" (snapped pin-group name + tapped bit, else the bus id); a group-snapped bus endpoint reads "<designator> <group>"; anything else (dangling free end, plain junction) reads "unconnected (x, y)". Decisions (with the user): bus identity = snapped group name + index; other endpoints shown by coordinates; bus→group endpoints as designator + group name.
Touches: FR-020d (new); design §6.11.

## 2026-06-23 — Memory device generator: ROM content loading (.bin/.hex, FR-114e)
What: ROMs now load their content at Run. Format is chosen by required extension — .bin (raw bytes) or .hex (whitespace-separated hex byte tokens) — bytes pack little-endian into dataWidth-bit locations (width 4 = low nibble), file byte 0 = location 0. Content is read from the server each Run (only the path is saved), so editing the file and re-running reloads it; a missing/wrong-type/malformed file is reported and that ROM reads U. Server: ListDir gained an extension filter and a new GET /romfile endpoint (ReadFileBytes, 64 MiB cap); the ROM picker filters to .bin/.hex. Client: memory.js parseHexBytes/parseRomBytes + core.loadBytes; createSim.run() is now async (loadRomContents) with a starting-flag guard; buildSimulation takes a romContent map; validateMemSpec rejects a non-.bin/.hex ROM file. Decisions (with the user): require the extension (no content sniffing), little-endian packing, load at Run from the server.
Touches: FR-114b (narrowed to persistence), FR-114d (ROM reads content), FR-114e (new), FR-053 (ext filter), OQ-013 (narrowed); design §6.4, §6.11, §6.13, traceability.

## 2026-06-23 — Memory device generator: RAM/ROM simulation behavior (FR-114d)
What: Implemented the built-in RAM/ROM behavior so placed memory devices simulate. New engine/memory.js createMemoryCore holds the per-device store + read/write/output-enable logic over four-state values; sim.js routes a memory type (typeData.mem) to a new kind:"memory" entity that reads input nets (the first built-in to do so) — writes latch on the WE/ rising edge in the register pre-phase, the contribution phase drives D0..D(w-1) per the enable logic. Settled semantics: RAM powers up all-U (unwritten reads U); reads/enables follow inputs by one unit (FR-078); Z reads as U; uncertain controls drive pessimistic U; undecodable address reads U and drops a write; while WE/ low the outputs are disabled (Z). ROM never writes and (no content loaded yet) reads U everywhere. ROM content-file loading and cross-session persistence remain deferred (FR-114b/OQ-013).
Touches: FR-114b (behavior no longer deferred), FR-114d (implemented), OQ-013 (narrowed); design §6.11, §6.13, traceability.

## 2026-06-23 — Memory device generator: name field + duplicate-name rejection
What: Added a required free-form Name field to the New memory device dialog; it sets the type's display name and derives its library id (type-<name>), so two devices with different names are distinct types. The field is pre-seeded with a size-based suggestion (e.g. "RAM 256×8") that auto-tracks class/size/width until the user edits it. memDeviceType now takes the name (id/name no longer derived from kind/size). On Create, a name whose derived id collides with any existing type (loaded part, GAL part, built-in, or earlier memory device) is rejected inline (the in-session analogue of the server's FR-007a duplicate-id 409), replacing the previous "identical pinout reuses the id" behavior.
Touches: FR-114, FR-114a, FR-114c; design §6.11.

## 2026-06-23 — Memory device generator: generate the placeable type (pinout)
What: Made the New memory device dialog's Create real — `memDeviceType(spec)` (builtins.js) synthesizes the IC-style ComponentType per FR-114c (A0..A(n-1)+CE//OE/[/WE/] left, D0..D(w-1) right, ADDR/DATA snap groups, bidir data for RAM / tristate for ROM, U-series refdes), and app.js registers it live in the upper palette via addCreatedPart (dedupe by derived id). In-session only: no behavior yet (placed device is behavior-less, drives U), no ROM-content read, no cross-session metatype persistence (placed instances still round-trip via embedded typeData). Fixed partOrder so memory devices (free-form names) sort into the trailing upper-region group instead of NaN.
Touches: FR-114b (narrowed to in-session/no-behavior), FR-114c (implemented); design §6.11, traceability.

## 2026-06-23 — Memory device generator: pinout and core RAM/ROM behavior
What: Nailed down the generated-device pinout and the core read/write behavior (spec only; the generator still stubs Create). Common pins: n address inputs A0..A(n-1) as a snap group ADDR, w data pins D0..D(w-1) as group DATA, active-low CE/ and OE/. RAM adds active-low WE/ and has bidirectional data; ROM data is tristate output. Layout (user choice): all inputs on the left (address then CE/,OE/,WE/), data on the right. Behavior: CE/=1 → data Z; read when CE/=0 & OE/=0 (RAM also WE/=1); RAM write latches on WE/ rising edge with address held stable while WE/ low and data forced Z while WE/ low; unwritten RAM reads U. ROM file format, RAM power-up init + exact unit-delay edge semantics, and persistence remain deferred.
Touches: FR-114b (narrowed), FR-114c, FR-114d (new), OQ-013 (narrowed); design §6.11, traceability.

## 2026-06-23 — Memory device generator: New memory device dialog (RAM/ROM)
What: First chunk of a memory-device generator, modeled on the GAL generator. A new upper-palette "MEM" action tile opens a New memory device dialog with a RAM/ROM radio (default RAM, re-initializes the dialog on change), a size control entered as address bits n (→ 2ⁿ locations, 1≤n≤24), a data-width select {4,8,16,32} (default 8), and — ROM only — a content-file picker reusing the server-side file browser (FR-053). Pinouts, built-in behaviors, ROM file format, and persistence are deferred (FR-114b/OQ-013); for now Create validates+gathers the spec and is wired to a submit stub (toast only — no component created yet). The address-bits-vs-capacity input, the server-side file picker, and the stub-Create scope were chosen with the user.
Touches: FR-114, FR-114a, FR-114b (new), OQ-013 (new); design §6.11, traceability.

## 2026-06-23 — Clarify FR-083: a strong U suppresses weak drivers (net resolution)
What: Tightened FR-083 (and the §6.13 net-resolution description) to state explicitly that "enabled strong driver" means any strong driver contributing a non-Z value (0, 1, or U) — so a strong U (e.g. an uncertain tristate enable) suppresses pull-ups/pull-downs and forces the net to U, and weak drivers decide only when every strong driver is Z. Documentation of the existing resolveNet behavior; no code change. Prompted by fast/C-generator planning (FR-107/FR-108) needing the strength-tier semantics pinned down. Net values remain four (FR-077); strength is a driver attribute, not a fifth value.
Touches: FR-083; design §6.13.

## 2026-06-23 — Tap a bus bit by terminating a wire on it (reverse breakout)
What: Drawing a wire from a pin and clicking onto a bus now pops the same bit-choice dialog as starting a breakout from the bus, and creates the single-bit breakout connection — previously the terminating click landed on no target and was swallowed as a waypoint. The committed wire follows the route already drawn (a breakout *started* on a bus still commits straight). breakoutBit/breakoutBitCmd gained an optional bends arg; breakoutBitCmd resolves a branch far-endpoint via resolveSpec.
Touches: FR-043b (new); design §6.9 (breakout, WIRE state table), traceability.

## 2026-06-23 — Keep the source group's bus brace shown while dragging
What: Fixed a bug where a bus started on a pin-group snap lost its source brace as soon as the cursor dragged out of that group's snap range (the brace only reappeared once the bus was committed). The in-progress source group's brace now stays drawn for the whole drag, alongside any prospective destination brace.
Touches: FR-042b; design §6.9.

## 2026-06-22 — Divorce internal identity from display names (type id + editable designator label)
What: Introduced an immutable, library-unique type `id` (e.g. `type-74138`, `type-22V574`) as the sole library key — for the palette, placed instances' `type`, the behavior cache, and Refresh Types — divorced from the now free-form, editable display name (`type` for 74-series, `partnumber` for GAL). The palette tile shows the full display name as button text (no more "74" stripping or GAL family label), at a font small enough for five characters; the tooltip is retained. For instances, the existing `refdes` (U/A/N/X) stays the immutable internal identity (foreign key for vertices/group-snaps/selection/persistence); a new optional, free-form `label` carries the *displayed* designator, defaulting to the `refdes` and user-editable in the properties panel with no uniqueness/format checks. Save format bumped 1→2 with a pure textual migration re-keying each instance's `type` to the type id (`type := "type-"+(partnumber||name)`); the `label` is lazy (needs no migration). YAML gains an `id` key (optional, derived when absent); all 25 library files set it explicitly.
Why: Requested — allow flexible labeling of parts and instances without the labels being load-bearing identifiers.
Touches: FR-005, FR-005b, FR-011, FR-011a, FR-011b (new), FR-012, FR-020a, FR-057, FR-066b, FR-066e (new), FR-007a, FR-088, FR-112; design §6.2, §6.3, §6.4, §6.6, §6.11, §6.14, §7.1, §7.1a, §7.2, §7.4, §7.6.

## 2026-06-22 — Note editing via DOM textarea overlay
What: Replaced the note's canvas keystroke-capture text entry with a real DOM <textarea> overlaid over the note while editing, giving native caret/selection/clipboard. The canvas hides the note while editing; on commit (Enter/Escape/blur/tool-switch) the textarea value writes back via setNoteText. Overlay is drawn unrotated regardless of note rotation (deferred). Resolves OQ-011.
Touches: design §6.8 (drawNote skips edited note), §6.9 (textarea overlay), §6.11, OQ-011 (resolved).

## 2026-06-22 — Note outline only when selected
What: A text note (FR-071f) now draws its blue dotted outline box only while selected or editing; at rest only the text shows.
Touches: FR-071f, FR-012 (§3.4a); design §2.1 built-ins list, §6.8 (`drawNote`), §6.11.

## 2026-06-22 — Text note built-in
What: Added a built-in text note object: a `NOTE` palette tile placing a blue-dotted box that holds free-form, multi-line text. It is a pure annotation — no pins, no netlist/sim participation, no designator or type label. Text entry begins on placement and re-opens on double-click; Enter commits, Shift+Enter inserts a newline. The box auto-sizes (whole grid units) to its text. Selectable/movable/deletable/rotatable like other objects; rotation turns the box and its text together (text reads at the rotated angle). Per-instance `text` round-trips with the design.
Why: Requested feature — annotate schematics with explanatory text.
Touches: FR-071f (new, §3.4a); FR-011a/FR-012/FR-020/FR-067a (note carve-outs); design §2.1 built-ins list, §6.8 (`drawNote`), §6.9 (note text-entry mode), §6.11 (`note` entry + `inst.text`).

## 2026-06-21 — Copy and paste
What: Added Copy (Edit menu / Ctrl-Cmd+C) and Paste (Edit menu / Ctrl-Cmd+V). Copy captures the selected components plus the wiring interior to the selection (the FR-018c rule) into a session clipboard; whole subunit packages copy together. Paste instantiates the fragment with fresh U-/A-/X- refdes and fresh vertex/wire/bus ids, preserving interior connectivity, overrides, and switch state, and places it at the cursor via a floating ghost dropped on click (Esc cancels). One undoable action; pasted objects become the selection.
Why: Requested feature; the new Edit menu (FR-004a) was built to host it.
Touches: FR-111/FR-112/FR-113 (new, §3.5a), FR-004a (Edit menu gains Copy/Paste); design §6.15 (new), §6.11/§6.9/§6.10 references, file plan, traceability.

## 2026-06-21 — Flat toolbar replaced by a combined menu/tool bar
What: Replaced the row-of-buttons toolbar with a single bar carrying File/Edit/View pull-down menus on the left (File: New, Open, Save, Save As, Refresh Types; Edit: Undo, Redo; View: Zoom In, Zoom Out) and the modal tool buttons Select/Wire/Bus plus Run/Stop on the right. Modal tools and Run stay buttons (they need an always-visible active/running state); everything else moved into menus.
Why: The growing command set no longer fit as a row of buttons; menus make room for upcoming commands (e.g. Edit Copy/Paste). Spec-only slice; code change follows.
Touches: FR-004a (new), FR-026 (reworked), FR-076/FR-088 (toolbar→bar wording); design §6.11

## 2026-06-20 — Fast (generated C) simulator brought into scope
What: Specified the fast engine as a JavaScript, in-browser code generator that emits a standalone C simulator, reusing the slow simulator's GALasm compiler and netlist builder (DRY). Recorded four-state and tristate-conflict parity with the slow sim, and the deliberate deviation from sim-vision.md's standalone-Go server-side transpiler. Output format and batch stimulus (the latter via planned file-backed memory components) left as open questions.
Why: Design discussion settled the implementation language/location and the DRY reuse decision; capturing it as requirements before any code.
Touches: §1, §3.23 (new: FR-106–FR-110), §7 Constraints, OQ-011, OQ-012; design §6.13 (slow-sim modules reused) — design.md fast-sim section deferred.

## 2026-06-20 — Narrow bus may connect to a free sub-block of a wider pin group
What: A bus narrower than a pin group connects when the group has a contiguous run of unconnected pins ≥ the bus width, claiming the lowest such block (pack-low). E.g. two 4-bit buses share one 8-pin group; an 8-bit bus is refused once any pin is taken. Brace now spans the claimed block, not the whole group.
Why: Allow multiple narrower buses to share a wide pin group (e.g. an 8-pin group) without forcing exact-width matching.
Touches: FR-041 (reworked), FR-041a/b (reworked), FR-041c (new), FR-042/FR-042a/FR-042b/FR-042c (amended), FR-043 (amended); design §6.8, §6.9, §7 (Bus/GroupConnection)

## 2026-06-19 — First-click bus width adapts to nearby pin group
What: Before a bus's first endpoint is placed (no committed width), group-proximity feedback/snap now matches a group of any width and the bus adopts that group's width; strict width-matching resumes for the second endpoint.
Why: A bus started near a non-default-width group (e.g. a 4-wide 74157 group) showed no snap feedback because the first endpoint probed only at the default width (8).
Touches: FR-042c (new); design §6.9

## 2026-06-19 — Require pin groups to be same-side and contiguous
What: Made the long-standing implicit pin-group geometry assumption a hard rule:
every group's member pins must share one side and be contiguous on it (no
non-member pin between them) — the bus-snap curly brace (FR-042a) assumes the
members are colinear on one edge. The server now rejects a violating component at
load, and the New GAL part pin-groups sub-dialog refuses such a selection. Two
shipped parts whose symbols interleaved two same-side buses — 74157 (I0/I1) and
74283 (A/B) — were re-laid-out so each bus is contiguous on the symbol (`pos`),
keeping `number` at the true (interleaved) DIP pinout. Audit confirmed all other
groups already comply; no group was ever multi-side.
Why: an interleaved group draws a brace that spans the other bus's pins and makes
proximity targeting ambiguous; codifying the rule keeps every group's snap UI
correct and catches bad hand-authored or dialog-authored groups.
Touches: FR-063a (new); FR-066d (amended); design §6.3 (parser group validation),
§6.11 (pin-groups sub-dialog); components 74157.yaml, 74283.yaml (pin pos relayout)

## 2026-06-19 — Define pin groups in the New GAL part dialog
What: Added pin-group authoring to the New GAL part dialog (FR-066c). A "Pin
groups…" button opens a modal sub-dialog that lists the part's existing groups
(each removable) and defines one more from a name plus a checkbox subset of the
part's pins; a part may have several groups. Member order follows the pins'
physical layout order (the bus bit order). Membership is tracked by skeleton pin
(stable DIP number), not the label, so renaming a pin afterward doesn't break a
group; galPartYaml resolves members to current labels and emits a `groups:` block.
Groups don't affect the strict behavior validation.
Why: A multi-bit bus can only snap-connect to a declared pin group (FR-041/FR-063);
without this, an authored GAL part had no bus interface short of hand-editing YAML.
Touches: FR-066d (new); FR-066c (amended); design §6.11 (pin-groups sub-dialog)

## 2026-06-19 — Locked waypoints while drawing wires & buses (KiCad-style)
What: While a wire or bus is in progress, a single click on bare canvas now locks
an intermediate waypoint instead of being ignored (wires) or ending the conductor
(buses). The auto-router re-initializes from each waypoint, so the committed
conductor is the concatenation of independently-routed legs; the waypoints become
ordinary, draggable bend points on commit. Backspace removes the last waypoint;
Esc cancels the whole conductor. A conductor now completes only on a real target
(pin, wire/bus segment, or — for buses — a pin group / component body); a bus can
no longer be terminated at a free point in empty space by clicking (it may still
start free). UI-only: commands, model, and save format are unchanged.
Why: Let the user steer the router with locked corners without giving up
auto-routing, matching KiCad's interactive wiring.
Touches: FR-027e (new), FR-027a (amended); design §6.9 (FSM rows, route preview,
`wireWaypoints`/`legBends`)

## 2026-06-19 — Draw the 8-wide port as eight pin-aligned pentagons
What: Change the placed (canvas) rendering of the built-in 8-wide port / off-sheet
connector from four stacked pentagons to eight narrow pentagons, one roughly
aligned with each of the eight left-edge bit pins. The palette icon (PORT8_ICON)
is left unchanged, so the placed object and the icon no longer match exactly.
Why: Eight pentagons read as one-per-bit, matching the eight connection points.
Touches: FR-071e (amended); design §6.11 (drawPort8)

## 2026-06-19 — Draw the 1-wide port / off-sheet connector as a pentagon
What: Render the built-in single port / off-sheet connector on the canvas as a
pentagon "flag" (apex pointing off-sheet at the front, connection pin on the flat
back edge facing into the sheet) instead of a box. The apex↔pin relationship is
preserved under rotation; the label stays upright. The palette icon (PORT_ICON) is
flipped to match (apex away from the connection point).
Why: A pentagon reads as an interface/off-sheet flag and matches the 8-wide port
(FR-071e); the box did not convey signal-leaves-the-sheet directionality.
Touches: FR-094b (new); design §6.14 (drawPort pentagon)

## 2026-06-19 — In-app "New GAL part" authoring (22V10) with per-part number
What: Add a GAL-part authoring path so a 22V10 can be specified in-app instead of
hand-editing YAML, strictly enough to later burn with real GALasm. A "New GAL part"
dialog presents the fixed 24-pin GAL22V10 skeleton and collects only the per-part
data (part number, description, pin labels, per-OLMC direction, behavior), runs the
existing strict validator (`galasm.js validateStrict`) live, and on OK POSTs the
authored YAML to a new create endpoint that writes it into the library and serves it
live. GAL parts are keyed by a new unique `partnumber` (distinct from the device
family `type`); tiles read the family ("22V10") and the tooltip leads with the part
number so many same-family parts stay distinguishable on hover. A placed GAL
instance records its part number as its instance type identity (saved value, sim
behavior-cache key, Refresh Types match, on-canvas chip label), so same-family
instances stay distinct everywhere.
Why: A 22V10 is programmable — its logic is user-authored, not transcribed from a
datasheet — so it needs an authoring UI and a unique identity per programmed part.
Touches: FR-005b, FR-007a, FR-066b, FR-066c (new); FR-007, FR-088 (amended);
design §6.2/§6.4 (create endpoint), §6.11 (palette + New GAL part dialog), §6.13
(validator reuse), §7.1 (`partnumber`), §7.2 (instance `type` = library identity),
§7.3 (YAML writer table)

## 2026-06-18 — Group-snap bus connection rendered as a curly brace
What: Replaced the interim blue-diamond connected mark with a large curly brace
enclosing the connected pin group: tips touch the group's outermost pins and the
two halves (upper/lower cubic splines) meet just outside the group in a point (the
apex), where the bus terminates. The apex is grid-aligned — anchored on the
group's middle pin (floor(n/2)) with an integer outward depth, so it lands on a
grid intersection even for an even pin count (the halves are then slightly
asymmetric). On connect, the bus endpoint is placed at the apex (geometry only —
connectivity unchanged). Group targeting is now by proximity (FR-042b): the brace
previews live whenever the bus tool's cursor nears a width-matching group's pins —
no click on the part body required — choosing the nearest group when several
match, and a click anywhere the brace shows starts/ends the bus there. Every
connected bus is always drawn with its brace; dangling free ends keep the red
square.
Why: a clear, schematic-style indication that a bus is connected to a group, far
more legible than a small mark hidden under the body, and easier to target.
Touches: FR-042, FR-042a, FR-042b (new); design §6.8, §6.9

## 2026-06-18 — Fix group-snapped bus: connected indicator + follow on move
What: A bus snap-connected to a component's pin group (FR-042) is a `free` vertex
that the model treats as connected, but two paths misrepresented it: (A) the
renderer drew the red "dangling" square on it (hidden under the component body, so
it looked connected until the component was moved), and (B) moving/rotating the
component left the snapped endpoint behind, detaching the bus visually. Fixes:
drawVertices now draws a positive connected marker (not the dangling square) for a
group-snapped free vertex, and vertex marks are drawn after components so a body
can't hide them; rigidWiring now counts a group-snapped bus endpoint as a
connection to its component, so the endpoint follows the move/rotate (rigidly when
interior, stretching when a boundary bus). Both bugs were pre-existing for any
group-snapped bus; the large 8-wide port just made them obvious.
Why: a connected bus was indistinguishable from a disconnected one and broke on
move.
Touches: FR-018, FR-018c, FR-042; design §6.8

## 2026-06-18 — Add 8-wide indicator and 8-wide port built-ins
What: Added two built-in objects, each 3×9 with eight left-edge pins forming one
pin group so an 8-bit bus snap-connects to all bits at once. (1) `indicator8` —
an 8-wide state indicator drawn as an LED bar-graph (eight stripes, each lit from
its bit's live value with the 1-wide indicator's white/black/gray mapping);
display-only, pins D0–D7, group "D", tooltip "state indicator (8-wide)".
(2) `port8` — an 8-wide port / off-sheet connector drawn as a short stacked column
of pentagons; pins P0–P7, group "P", tooltip "port / off-sheet connector (8 wide)".
For now port8 is a grouped bus terminal only — it drives nothing and does not yet
do same-label net joining (FR-094a) or off-sheet cross-file links (FR-101); those
off-sheet semantics are deferred.
Why: let an 8-bit bus terminate at a labeled off-sheet point and be monitored as a
bar-graph, both via a single bus snap.
Touches: FR-071d, FR-071e (new); design §6.8, §6.11

## 2026-06-18 — Save-format versioning & migration scaffolding
What: Formalized save-file versioning. The `formatVersion` field (already written
as `1`) now anchors a migration framework in `persist.js`: a `MIGRATIONS` chain
plus a `migrate()` step, called from `deserializeDesign`, that upgrades an older
file forward to the current version on load (absent version = oldest), rejects a
load when a required upgrade step is missing, and passes a newer file through for
the existing forward-compat warning. The chain is empty while only version 1
exists; `FORMAT_VERSION` stays 1. Added unit tests exercising the chain via
injected migrations.
Why: prepare the compatibility path now so future save-format changes — adding
information as the product evolves — can load older designs without breaking them.
Touches: FR-060c (new); design §7.4, §7.2

## 2026-06-17 — Clear selection and message tray on Run/Stop
What: Starting a simulation now clears the current selection (it is locked during
a run anyway) and clears the status-bar message tray before the run's own
start-up reports are posted; stopping a simulation clears the message tray again
(dropping any leftover run-time message, e.g. the selection-lock notice).
Why: a stale editing-time message or a stuck selection highlight carrying into or
out of a run is confusing.
Touches: FR-076, FR-087; design §6.13

## 2026-06-17 — Lock editor selection while the simulator runs
What: While a simulation runs, the editor's selection is now locked along with
the rest of editing. A click that would select a wire, bus, or non-interactive
component instead posts "Editor is locked while the simulator is running" to the
status bar and changes nothing; bare-canvas clicks (and their marquee) are
ignored silently. Clicks on interactive built-ins (the input switch, FR-087a/b)
still apply their input action. Previously selection stayed available during a
run.
Why: selecting/retargeting/clearing objects during a run served no purpose once
all editing was locked, and was confusing.
Touches: FR-087, FR-087b; design §6.9

## 2026-06-17 — Input switch: two states, indicator-style bubble
What: Redesigned the input-switch built-in. It now has only two states, 1 and 0
(the undefined ? / U state is removed; default is now 0). It is drawn like the
state indicator — a round value bubble (white 1 / black 0) — with a small arrow
off the bubble toward the output pin, instead of the hard-to-read rotary dial
with tiny 1/0/? marks. Clicking it during a run toggles 0↔1; the properties
panel offers a 1/0 selector. A legacy "U" in an old saved design reads as 0.
Why: the dial marks were too small to read and the U state added little value.
Touches: FR-071c, FR-087a, FR-020c; design §2.1, §6.9, §6.11, §6.13, §7.2

## 2026-06-17 — Fix never-clearing canvas bottom strip
What: The renderer sized its device-pixel backing store only on `window` resize
(and once at init, before the status bar populated its trays), so a layout
change that shrank the canvas without a window resize left the backing store
stale; the per-frame `clearRect` then cleared only the live (smaller)
`clientHeight`, leaving an uncleared bottom strip that accumulated drag-image
fragments. Fix: keep the backing store in sync via a `ResizeObserver` on the
canvas, and clear the whole backing store in device pixels each frame.
Why: visible garbage strip above the status bar.
Touches: design §6.8

## 2026-06-17 — GALasm dialect: device-named strict vs. extended
What: Added an optional `gal: <device>` YAML key (one of GALasm's four device
names: GAL16V8/GAL20V8/GAL22V10/GAL20RA10). Naming a device selects *strict*
simulation — the slow simulator accepts only that device's GALasm language
subset and physical capacity and refuses to run otherwise (a pure accept/reject
preflight gate that never changes simulation results). Omitting it (the default
for the non-GAL 74-series library) selects the *extended* dialect: the union of
the four GAL device dialects with capacity limits lifted, plus an XOR operator
and the GAL20RA10 per-output `.CLK`/`.ARST`/`.APRST` clock/reset/preset suffixes.
Extended reaches parts flat SOP could not — the 74HC283 adder (XOR) and the
dual-clock 74HC74/192/193/595 (per-output clocks). Documented that complementary
outputs (74HC151/175/165) need no language change (name the inverted pin without
a leading `/` and derive it), and that async load of *variable* data (74HC165)
remains outside even the extended dialect.
Why: Several `moar-parts` components could not be modeled (notes/missed-components.md).
Discussion rejected a full Verilog parser (disproportionate; stakeholder dislikes
it) and a bare strict/extended boolean (can't name which device); a device-named
knob makes strict a real fit-checker and gives extended a principled definition
grounded in real GALasm. Specs-only; implementation to follow.
Touches: FR-062d, FR-066a (new), FR-079a (new), FR-079b (new), glossary; design
§6.3, §6.13, §7.6, §8.

## 2026-06-16 — Rotate the selection as a rigid group
What: Rotate (R) now turns the whole selection as one rigid body about a single
grid-snapped pivot — every selected component plus the bends/junctions interior
to the selection (FR-018c) rotate together, preserving the sub-circuit's shape.
Pivot: a single component's own origin (unchanged in-place rotation); otherwise
the grid-snapped center of the selected components' bounding box. Replaces the
old "each component about its own center", which left interior junctions/bends
behind and tore multi-component sub-circuits apart on rotation.
Why: Reported bug — junctions did not rotate with the parts. User chose the
rigid-group model.
Touches: FR-019 (reworked), FR-016a; design §6.9 (FSM), §6.10 (rotateSelectionCmd).

## 2026-06-16 — Junction points are draggable
What: A wire/bus junction (branch dot) can now be dragged to a new grid
intersection like a bend point, moving the shared vertex so every conductor at
the junction follows. Previously junctions were immovable: the bend hit-test
only matched `bend` path points and ignored `junction` nodes, so a click never
picked one up.
Why: Reported bug — junctions could not be repositioned, with no spec covering
the case.
Touches: FR-032a (new); design §6.9, §7.1a (moveVertex/moveVertexCmd).

## 2026-06-16 — Routed wires must not overlap existing wires
What: The Manhattan route proposal must avoid lying collinearly on top of
existing wires/buses; crossings (sharing a single grid point) stay legal. The
router gains an occupied-edge set from existing conductors and refuses to
traverse an already-occupied unit edge. More routes will fall back to the
straight rat's-nest line as a result.
Why: A wire resting directly on another wire is visually and electrically
ambiguous — too obvious to have been written down originally. Reported as the
top complaint about the editor.
Scope: auto-routing at draw time only. Enforcing the invariant on manual bend
drags (FR-031/FR-032) and component moves (FR-018) is a deferred follow-up.
Touches: FR-027c, FR-027d (new); design §6.9a.

## 2026-06-15 — Hierarchical sub-designs, ports, and off-sheet connectors
What: Added the ability to embed a separately-saved design into a higher-level
design. A single built-in **port** primitive declares a design's external
interface (label/direction/width) and, with an off-sheet target, acts as an
off-sheet connector. A single **ADD** palette entry embeds a child design as a
sub-design instance (X-series refdes, multiple instances, live relative-path
reference — no copied type data), rendered cosmetically as an IC rectangle or a
connector strip. Navigation descends into a child / follows a connector via the
Open flow (save-or-lose) with a back-stack. The slow simulator flattens
sub-designs (hierarchical refdes) and unions off-sheet nets by label across peer
sheets, with cycle detection. Spec only; implementation pending.
Why: Stakeholder feature request to reuse designs hierarchically and split
circuits across sheets; the vertex model had reserved a `connector` kind for it.
Touches: FR-094–FR-103 (new §3.22), FR-060b (new), FR-057 (supersession note),
§5 data table, OQ-010 (new), glossary; design §6.14 (new), §7.1a, §7.2, §6.6,
§8, §9, §10.

## 2026-06-14 — Palette tile tooltip shows the description
What: A palette tile's tooltip now includes the component's one-line description
(FR-104) alongside the full type name, as "<name>: <description>", so hovering a
tile previews what the part does before placing it. Parts with no description
keep the plain full-name tooltip.
Touches: FR-005a (new); design §2.1, §10, §11.2.

## 2026-06-13 — Component documentation fields and panel section
What: Component YAML may carry optional documentation (one-line description,
datasheet vendor/title/rev/url, and per-pin role text). The server parses and
copies these onto the type; the properties panel shows them in a read-only
Documentation section when a component is selected (description and datasheet
link, plus a collapsible pin-role list). Documentation is presentation-only and
never affects geometry or simulation.
Why: A part's human-readable identity (what it does, its datasheet, what each
pin means) lived only in YAML header comments that nothing parsed or displayed.
Touches: FR-104 (new), FR-105 (new); design §6.3, §6.11, §7.1, §7.6, §10, §11.1,
§11.2. Also updates the make-yaml-from-datasheet skill and backfills the nine
existing component YAMLs.

## 2026-06-14 — Zoom-independent pick tolerance for wires/buses/bends
What: Wire/bus segment and bend pick tolerances are now constants in screen
pixels (≈6 px segments, ≈8 px bends), converted to world units at the current
zoom in `interaction.js`, replacing the fixed ~0.4/0.5 grid-unit tolerances.
Why: A world-unit tolerance made the catch band a ~3 px target at default zoom
and a sub-pixel target when zoomed out, so selecting wires and starting a
bend-drag were finicky and inconsistent depending on zoom. A pixel-constant band
stays a comfortable, predictable size at every zoom. The pin hot region
(FR-013d) is unchanged — its size is tied to the grid pin pitch, not the cursor.
Touches: design §6.9 (hit-testing tolerance).

## 2026-06-13 — Combinational sims run continuously; general interactive-input mechanism
What: Combinational designs (no clock) no longer auto-terminate after settling.
They run live until Stop (FR-076): step to quiescence, then idle (no CPU) until
an interactive input perturbs them, then re-settle. The 10,000-unit bound is now
a per-settling-episode oscillation guard (report once + idle, not terminate).
Introduced a general interactive-input mechanism (FR-087b): a built-in may
register an `INTERACTIONS` handler; a sim-time click on it applies the handler
live (`store.applyLive`, non-undoable) and wakes the simulator via the store's
live-input channel (`subscribeLive`). The switch's click-to-cycle (FR-087a) is
now the first instance of this mechanism rather than a special case.
Why: The old single-cycle/auto-terminate model gave interactive inputs no window
to act in a combinational circuit, making the switch useless there. The
mechanism is generalized so future manual-input components need no scheduler or
FSM changes.
Touches: FR-085 (rework), FR-087a (rework), FR-087b (new); design §6.9, §6.10,
§6.11, §6.13, traceability.

## 2026-06-13 — Input switch built-in (interactive logic source)
What: New built-in object — a rotary input switch with a right-edge output and
three positions 1 / 0 / ? (U), drawn as a dial. It strong-drives its output to
its position's value. Position is persisted per-instance state (`switchState`,
default U), set in the properties panel while editing and by clicking the dial
while a simulation runs (cyclic ? → 1 → 0 → ?).
Why: Provide a user-controllable logic input source. Editing-time setting (via
the property sheet) keeps it usable for combinational designs, which auto-settle
and so offer no live-click window; the dial click serves live sequential runs.
Touches: FR-071c (new), FR-087a (new), FR-020c (new), FR-067a, FR-057/§5 table;
design §6.8, §6.9, §6.11, §6.12, §6.13, §7.2, traceability.

## 2026-06-13 — KiCad-style canvas interaction: rubber-band select + right-click recenter
What: Left-drag on bare canvas no longer pans; it draws a rubber-band selection
rectangle (FR-016b). Horizontal drag direction sets the mode: drag right = window
(only fully-enclosed objects); drag left = crossing (anything the rectangle
touches). Plain rubber-band replaces the selection; Shift adds. Selection updates
live during the drag; Esc cancels and restores the prior selection. Right-clicking
bare canvas recenters the view on the cursor (FR-023b); right-click on an object
still opens its context menu (FR-033b). Middle-drag and Space+left-drag panning
remain.
Why: Match KiCad's selection/positioning model.
Touches: FR-016b (new), FR-023b (new); FR-016a, FR-023a (reworked), FR-033b
(updated); design §8 states + transition table, §6.8 renderer (`setMarquee`),
§6.x hit-testing (`marqueeHits`), toolbar note.

## 2026-06-13 — Group move carries interior wiring (FR-018c)
What: When components are dragged together, wiring whose every pin endpoint is on
a component in the moving set translates rigidly with them — bend points and
junction/free vertices shift by the same offset — instead of stretching. Wires to
unselected components still stretch (FR-018). Implemented with a new
`TranslateWiring` command folded into the group-move composite (one undo).
Why: Moving a wired sub-circuit left bends and black-dot junctions behind,
distorting the wiring.
Touches: FR-018c (new); FR-016a, FR-018; design §8 transition table, §6.10
commands (`TranslateWiring`).

## 2026-06-13 — Multiple selection via shift-click
What: The selection becomes a set of objects. Shift-clicking a component, wire,
or bus toggles its membership; a plain click still replaces the selection and a
click on empty canvas clears it. Delete, drag-move, and rotate act on the whole
selection (mixed kinds allowed; a group move moves only components — selected
wires/buses are not moved, though endpoints on moved components follow their pins). Properties panel is blank unless exactly
one component is selected. Reverses the prior "multi-select out of scope".
Group operations apply/revert as a single Ctrl-Z via a new `composite` command.
Why: Standard editor interaction; lets the user act on several objects at once.
Touches: FR-016a (new); FR-016/017/018a/019/020a; requirements §3.x out-of-scope;
design §6.10 state shape + composite command, §8 transition table, out-of-scope list.

## 2026-06-13 — Project renamed wut4-editor → retrosim
What: Repo extracted from the wut4 monorepo and renamed "retrosim". Replaced
"wut4-editor"/"wut4" everywhere: Go module path → github.com/gmofishsauce/retrosim/sim/srv,
cmd/wut4-editor → cmd/retrosim, default designs folder → ~/Documents/retrosim,
localStorage backup key → retrosim.backup, temp prefix → .retrosim-*.tmp, plus
window title, log prefixes, and the server-unreachable message.
Why: Project rename after monorepo extraction.
Touches: FR-050; design §4.2, §6.1, §6.x (paths/storage), §9, §10 (test plan)

## 2026-06-12 — Saving under a new file name renames the design
What: A save whose chosen file name differs from the design's name renames the
design to the file's base name (sans .json): toolbar label, the name written
inside the file, and future save prompts all follow; subsequent saves still go
to the recorded path without prompting.
Why: Changing the proposed name in the first-save dialog left the toolbar
showing the stale default name and wrote that stale name inside the file.
Touches: FR-047a (new); design §2.1, §6.10, §6.11, §10, §11.1

## 2026-06-12 — Default save location moves to the user's Documents folder
What: Designs default to `wut4-editor` inside the user's documents directory
(macOS/Linux ~/Documents/wut4-editor, Windows %USERPROFILE%\Documents\
wut4-editor), created if absent; `AppDataDir` becomes `DesignsDir`.
Why: Storing designs in hidden platform app-data folders was a stakeholder
misunderstanding — designs are user documents. Resolves OQ-006.
Touches: FR-050 (reworked), OQ-006 (resolved); design §2.1, §6.5, §11.1

## 2026-06-12 — Server connection resilience: heartbeat reconnect + local backup
What: Client polls GET /api/v1/ping (~3 s); a status-bar connection tray shows
connected/disconnected. On server loss, editing continues and the message tray
warns: work is safe in the tab, do not reload, restart the server at the same
address/port. On reconnect (the server is stateless; saves carry the whole
design) a dirty design auto-saves to its known path, else the Save dialog
opens. A debounced localStorage snapshot of unsaved work (cleared on save) is
offered for recovery at next startup, covering reload/tab-close/browser-crash.
Why: If the server dies mid-session the browser cannot write the local file
system; without recovery the user's work is lost.
Touches: FR-089–FR-093 (new, §3.21); design §6.4, §6.11, §6.12, §6.12a (new),
§9, §10, §11.1

## 2026-06-12 — Power-on reset built-in; selective pessimism replaces strict-U
What: New "power-on reset" built-in (FR-071b): R/active-low /R outputs
asserted for the first `cycles` clock cycles of a run (property, default 3;
cycle = the single clock instance's effective period, else 100 ns). FR-077
reworked from strict pessimism to selective pessimism (0 AND x = 0,
1 OR x = 1; other U combinations still U; Z still reads as U).
Why: A placed 74163 never counted: registers power up U (FR-079) and strict-U
made registered feedback un-initializable — 0 AND U = U, so even a held
synchronous clear/load reloaded U forever. Selective pessimism lets a proper
reset initialize sequential logic (uninitialized paths still show U); the
reset built-in supplies that pulse without hand-wiring one.
Touches: FR-071b (new), FR-077 (reworked), FR-067a; design §2.1, §6.11,
§6.13, §8, §10, §11.1

## 2026-06-12 — Manhattan route proposal for wire/bus drawing
What: While drawing a wire/bus, the rubber-band preview shows a proposed
Manhattan route (A* around component outlines, pin-escape in the pin's facing
direction, few-corner preference) instead of a straight line; the committed
path follows the proposal, its corners becoming ordinary editable bend points.
Best-effort: straight-line preview and two-point commit remain as the fallback
when no route is found. Breakout taps (FR-043a) are excluded and keep the
straight preview and commit.
Why: A straight rat's-nest wire from a component's output back to its own
input runs under the body, where it cannot be grabbed for manual rerouting.
Touches: FR-027, FR-027a (reworked), FR-027c (new); design §2.1, §6.8, §6.9,
§6.9a (new), §9, §10, §11.1

## 2026-06-11 — "Refresh Types" action: re-copy library type data into instances
What: A toolbar Refresh action re-copies type data from the loaded component
library into placed instances (one undoable command), preserving refdes,
position, rotation, wiring, and overrides (dropping override keys the new
definition no longer declares). Structurally incompatible instances (changed
rendertype, or a wired pin no longer present — for subunits, in the same unit)
are skipped and reported via the message tray. Server restart + page reload
are still needed first (FR-007).
Why: Instances carry placement-time copies of type data (FR-057); while
iterating YAML behavior blocks during simulator bring-up, stale copies made
edited behaviors unreachable without delete-and-re-place ("no behavior" on a
7404 whose YAML clearly had one).
Touches: FR-088 (new, §3.20); design §6.6, §6.10, §6.11, §10, §11
- web/js/model/design.js, commands.js, chrome/toolbar.js

## 2026-06-11 — Wire cursor recentered: diagonal line + center dot
What: The wire cursor is now a diagonal line centered on the pointer,
interrupted by a small open dot at the midpoint; the hotspot is the image
center. The toolbar Wire button shows the same icon (FR-025).
Why: Stakeholder testing showed the tip-at-origin design (previous entry)
reads as a 2-grid-square "jump" the moment a rubber band anchors: the whole
glyph hangs below-right of the true active point. A symmetric glyph with a
center hotspot keeps the visible aim point and the active point coincident,
including under cursor scaling. Supersedes the previous entry's design.
Touches: FR-025 (rework); design §6.9
- web/js/engine/interaction.js (WIRE_CURSOR), chrome/toolbar.js (WIRE_ICON)

## 2026-06-11 — Wire-cursor hotspot anchored at the image origin
What: The wire cursor's line tip is now drawn at the SVG's (0,0) corner with
hotspot `0 0` (was: tip at (5,5), hotspot `5 5`). The origin is invariant
under cursor scaling (HiDPI / macOS pointer size) and is also the universal
hotspot fallback, so the visible tip is now the click point in every case;
previously the declared hotspot could drift from the drawn tip.
Why: Stakeholder report — wiring "feel" was off; the hotspot did not sit where
the cursor image appears to point.
Touches: design §6.9 (wire-mode cursor)
- web/js/engine/interaction.js (WIRE_CURSOR)

## 2026-06-11 — Wires draw to the bubble center; larger pin hot region
What: Wires/buses (and the rubber-band preview) are now *drawn* attaching at
the pin's visual attachment point — the bubble center for bubbled pins, the
on-grid connection point for subunit pins — instead of the bubble's body-edge
tangent point. Rendering only: the grid point stays the electrical and
persisted coordinate. The wire hot region (cursor change + click start/end)
grows from a 0.5-grid-unit circle on the grid point to a 0.7-grid-unit circle
on the visual attachment point, with nearest-pin-wins hit testing (required:
adjacent pins are 1 unit apart, and hitPin was first-match).
Why: Stakeholder UX request — the tangent-point attachment is unintuitive
under the mouse; a larger target eases wiring.
Touches: FR-013 (rework), FR-013d (new), FR-027b; design §6.8, §6.9
- web/js/model/design.js (pinVisualPos), engine/hittest.js, canvas.js,
  interaction.js

## 2026-06-11 — Slow (debug) simulator specified
What: Specified the in-browser interpretive simulator (sim-vision.md): unit-delay
timing (1 unit = 1 simulated ns, double-buffered), four-state values (0/1/U/Z,
strict-U pessimism), client-side GALasm compilation/evaluation of YAML behavior
blocks (.T/.R/.E, AR/SP, polarity XOR), all-drivers net resolution with weak
pull-up/pull-down, bus conflicts shown as red nets + message-tray reports,
Run/Stop toolbar button driving the "simulating" state tray, design read-only
while running, combinational designs auto-terminate on settling (10,000-unit
bound), sequential designs pace at period × speed simulated ns per real second.
New YAML key `clock:` names the pin that clocks .R outputs (FR-062d). The fast
C-generating engine remains out of scope.
Why: First step of the simulation phase; design settled with the stakeholder
(unit delay was the stakeholder's call over zero-delay/event-driven).
Touches: FR-062d, FR-075–FR-087 (new, §3.19); FR-067a, FR-068 (rework);
overview §1, constraints §7, glossary; design §6.3, §6.8, §6.9, §6.10, §6.11,
§6.13 (new), §7.1, §7.6, §8, §9, §10, §11
- new files (planned): web/js/engine/galasm.js, web/js/engine/sim.js

## 2026-06-11 — Built-in behaviors and settable properties (pre-simulator)
What: Groundwork for the planned client-side interpretive simulator. Component
types may declare named numeric properties (name/unit/default); per-instance
values are edited in the existing properties panel and persisted as overrides
under `overrides.props`. Each built-in registers a behavior — a client-JS
function in a `BEHAVIORS` registry keyed by type name (never serialized; call
interface deferred to the simulator design). The clock declares `period`
(simulated ns, default 100) and `speed` (perceived Hz, default 1): the simulator
will advance period × speed simulated ns per real second.
Why: The simulator needs parameterizable built-ins (e.g. clock rate) before it
can be designed and built.
Touches: FR-020b/FR-067a/FR-071a (new); design §6.11, §7.1, §7.2, §10
- changes web/js/builtins.js, properties.js, model/design.js, commands.js

## 2026-06-11 — Status bar with state and message trays
What: A full-width status bar docked at the bottom of the window, built from
drop-shadowed trays: a state tray at the lower-left corner showing the program
state ("editing" until the simulator exists) and a message tray filling the
rest, showing the most recent posted message.
Touches: FR-072/FR-073/FR-074 (new, §3.18); design §6.11, §9, §10
- new file web/js/chrome/statusbar.js

## 2026-06-10 — galasmManual.txt §5: language vs. physical-capacity rule
What: Behavior blocks adopt the GALasm language but not the GAL22V10's
physical capacity (pin count, OLMC count, per-pin product-term limits) —
stated explicitly in §5, established with the 74245's sixteen tristate
outputs. The bidirectional .T/.E idiom is recorded in the
make-yaml-from-datasheet skill.
Touches: specs/galasmManual.txt §5

## 2026-06-10 — §7.6 behavior example fixed: invalid GALasm parentheses
What: The example behavior block used `/Y0 = /(/E1 * ...)` — parenthesized
negation, which is not in the GALasm grammar (sum-of-products only, per the
parser-verified galasmManual.txt). Replaced with the valid physical-level
form used by srv/components/74138.yaml, with a comment naming the convention.
Touches: design §7.6

## 2026-06-10 — galasmManual.txt rewritten as an authoritative GALasm reference
What: Replaced the partial GALasm notes with a complete, 22V10-centric
reference derived by reading the actual GALasm 2.1 parser (daveho/GALasm,
src/galasm.c), cross-checked against the original GALer HTML docs and the
shipped example .pld files. Covers file structure, lexical rules, the
declaration/use polarity XOR rule, output kinds (.T/.R/.E), per-pin
product-term capacity, AR/SP, VCC/GND constants, and an error-condition
appendix. Project convention recorded: GAL type is always GAL22V10.
Why: the behavior blocks in component YAMLs must be valid GALasm for the
eventual simulator; the old notes were partial and non-authoritative.
Touches: specs/galasmManual.txt (referenced by design §7.6 authoring and the
make-yaml-from-datasheet skill)

## 2026-06-10 — FR-031 reworked: click selects, drag inserts a bend
What: A plain click on a wire/bus segment now (per spec) selects it; a
press-and-drag beginning on a segment inserts a bend at the nearest grid point
and drags it until release. Supersedes the original "click inserts a bend".
Why: matches the long-standing implementation (fable-review.md W2/Q1);
selection-on-click is needed for delete/properties. Spec-only change.
Touches: FR-031; design §2.1, §6.9 (FSM table), §7.3

## 2026-06-10 — Code-review fixes (fable-review.md C1–C4, W1, W3–W8)
What: Fixed four confirmed bugs — cleanup() no longer prunes group-snap-connected
buses (C1); bend-drag undo restores the pre-drag position (C2); placeComponent
reverts by refdes, never by object reference (C3); buildNets unions all lanes
sharing a pin (C4). Warnings: bus bend editing enabled via id-based conductor
lookup (W1/FR-039); Open guards unsaved changes + beforeunload handler added
(W3/FR-049a); store.dispatch contains command failures (W4); degenerate
same-vertex wires rejected (W5); load warns on newer formatVersion and
structurally validates the file (W6); YAML parser rejects duplicate pin/group
names and pins outside an explicit outline (W7); netlist warns on unequal-width
bus joins instead of silently minimizing (W8).
Why: full-repo code review (fable-review.md); regression tests were checked in
ahead of the fixes and their `todo` markers are now removed.
Touches: FR-024, FR-030, FR-032, FR-034b, FR-039, FR-039a, FR-041a, FR-049a;
design §3.3 G2, §6.3, §6.6, §6.9, §6.10, §7.3, §7.4

## 2026-06-09 — Three more built-ins: pull-up, pull-down, clock
What: Added three built-in objects below the palette divider. Pull-up (2×2, bottom
pin) drawn as a two-headed up-arrow; pull-down (2×2, top pin) as an upside-down T;
clock (3×2, right pin) as a "CLK" box. Tooltips: "pull up", "pull down", "clock".
Touches: FR-069/FR-070/FR-071 (new); design §6.6, §6.8, §6.11
- registry entries in js/builtins.js; render branches in canvas.js

## 2026-06-09 — Palette built-in objects region; state indicator
What: Split the palette 50/50 with a midpoint divider — upper region keeps the
74-series tiles, lower region holds client-defined built-in objects (icon+tooltip
tiles), each region scrolling independently. Built-ins are placed like components
but get an A-1, A-2, … designator series. First built-in: a state indicator (2×2,
one bottom-center input pin) drawn as a bubble showing wire state (gray ? / white
1 / black 0); only the ? state exists until the simulator does.
Touches: FR-006a (new), FR-011a (new), FR-067/FR-068 (new); design §6.6, §6.8,
§6.11; requirements §3.2/§3.3/§3.4a
- new file js/builtins.js

## 2026-06-09 — Palette as a 3D tile grid, abbreviated part-number labels
What: Replaced the labeled horizontal-bar palette buttons with fixed-size raised
(drop-shadow) tiles in a 3-column grid, sorted ascending by part number. Tile
labels drop the leading "74" (e.g. "138", "00") with the full name in a tooltip;
the panel shrinks to tightly fit the grid. An armed click-to-place tile shows a
pressed-in look.
Touches: FR-005, FR-006 (rework), FR-009a (new); design §6.11
- requirements §3.2/§3.3

## 2026-06-09 — Wire-cursor hotspot at line's upper-left endpoint
What: Moved the wire cursor's hotspot from the icon center to the upper-left
endpoint of the diagonal line (its bounding-box upper-left corner).
Touches: FR-025; design §6.11

## 2026-06-08 — Start wires from pins in select mode; wire-cursor icon
What: A component pin is now a wire hotspot in select-tool mode: hovering a pin
shows the wire cursor and clicking a pin starts a wire from it (auto-arming the
Wire tool, one-shot back to select), so wiring no longer requires selecting the
Wire tool first. The wire cursor is a short diagonal line (lower-right→upper-left)
inline SVG; the Wire toolbar button now shows that icon instead of the word
"Wire".
Why: Manually switching to the Wire tool for every wire is tedious; pins are the
natural place to begin a wire.
Touches: FR-025, FR-027b (new); design §6.9, §6.11

## 2026-06-08 — Subunit pins: ticks on hover/select instead of resting bubbles
What: Subunit (gate/mux) pins no longer draw a resting connection bubble; the
circle is now reserved exclusively for logic negation. A pin's connection point
is instead marked with a short perpendicular tick, shown only when the subunit is
hovered or selected. Inverting outputs are exempt (their negation bubble is the
mark). Rectangle `unit` components keep their FR-013 bubble. Adds transient
`hover` state to the store.
Why: Pin bubbles were visually identical to negation bubbles, so positive-true
gate inputs/outputs read as inverted (e.g. NAND looked like its inputs were
negated; an OR looked like a NOR).
Touches: FR-013, FR-013b, FR-013c (new); design §6.8, §6.8a, §6.10

## 2026-06-05 — Subunit rendering fixes (bubbles, OR inputs, label placement)
What: Three rendering bugs in subunit symbols: (1) pin name labels were anchored
to the pin point/bubble, so for stubbed pins they landed on the stub — now they
hang from the body outline (`pinLabelEdge`); (2) inverting gates (7404, 7400)
drew both an inversion bubble and a common connection bubble — now the inversion
bubble is the sole bubble (`pinHasOwnBubble`); (3) OR-family gates (7432) left
their inputs floating off the concave back — now each input has a short stub to
the back curve.
Why: Bug fixes to the subunit feature; symbols looked wrong.
Touches: FR-013a, FR-013b, FR-015; design §6.8, §6.8a.

## 2026-06-05 — 74153 reverts to unit rendering (shared selects can't be subunits)
What: Changed `srv/components/74153.yaml` from `rendertype: subunit` (dual mux4)
to a single `unit` rectangle. The dual 4-to-1 mux shares its A/B select lines
across both halves, so it cannot be split into independently-wired mux subunits.
Why: Bug — subunit rendering duplicated the shared selects; KiCAD renders the
'153 as one symbol for the same reason. Data-only; FR-062c already allows both.
Touches: none (component library data only).

## 2026-06-05 — Subunit rendering (multi-unit packages drawn as schematic symbols)
What: Packages that contain independent functional units (e.g. 7400 = quad NAND)
declare `rendertype: subunit` + `numunits` + `renderas` and per-pin `unit` (in
place of `pos`); they drop as N sibling instances sharing one U-number (refdes
`U5A`…), each drawn as a traditional schematic symbol (gates, mux trapezoid) and
independently movable/rotatable. Deleting any subunit deletes the whole package
after a confirmation dialog. A new `web/js/engine/symbols.js` owns symbol geometry.
Why: Match conventional digital-schematic rendering, omitted from the original spec.
Touches: FR-011, FR-013a, FR-013b, FR-014a, FR-018b, FR-062c;
design §6.3, §6.6, §6.7, §6.8, §6.8a, §7.1, §7.6, §8

## 2026-06-04 — Static assets served with Cache-Control: no-store
What: The static SPA handler now sets `Cache-Control: no-store`, so a normal
browser reload always loads edited assets (no hard-refresh / DevTools toggle).
Why: Stale-cache confusion during development of a localhost-only tool.
Touches: design §6.4

## 2026-06-04 — Properties panel for per-instance delay overrides
What: Add a docked right-edge properties panel (FR-020a): shows the selected
instance's type data read-only and lets the user override propagation delays for
that instance only. Adds the model `setOverride` + `setOverrideCmd` (previously
referenced in the design but unimplemented) and a notifying `store.setSelection`.
Why: Implements the long-deferred FR-020a.
Touches: FR-020a; design §6.9, §6.10, §6.11

## 2026-06-04 — Right-click context menu (incl. delete actions)
What: Add a right-click context menu: delete bend point (FR-033), set bus width
(FR-038), edit bus bit names (FR-037b), and delete the wire/bus/component under
the cursor (FR-033a/FR-018a, new FR-033b).
Why: Implements the long-specified context menu; delete was keyboard-only.
Touches: FR-033b (new); FR-033/037b/038/033a/018a; design §6.11

## 2026-06-04 — Unmatched bus drop is left unconnected (was nearest-pin)
What: When a bus endpoint is dropped on a component and no pin group matches its
width, the endpoint is left unconnected instead of attaching to the nearest pin.
Why: Stakeholder reversed the earlier nearest-pin rule — guessing a single pin is
worse than connecting nothing. (Code already behaved this way.)
Touches: FR-043; design §6.9, §A3

## 2026-06-04 — Draw pins as connection bubbles instead of stubs
What: Each pin is drawn as a small circle (bubble) just outside the body, tangent
to the outline edge and anchored on the pin's grid point, rather than a stub bar;
the bubble is the wire-connection target. Sized to not overlap adjacent pins and
to lie fully within the pin hit tolerance.
Why: Easier, clearer connection targets; cleaner symbols.
Touches: FR-013, FR-020; design §6.8

## 2026-06-04 — Raise default zoom to 1.6×
What: Initial viewport opens at zoom 1.6 (was 1.0) for easier clicking and less
label/pin-name crowding.
Why: UX — pins were small and labels collided at the old default.
Touches: design §A5

## 2026-06-04 — Pan by left-drag on empty canvas
What: Allow panning by left-dragging on bare canvas (press begins off any
object); middle-drag and Space+left-drag remain available.
Why: Space+left-drag is awkward for some users.
Touches: FR-023a; design §6.11

## 2026-06-04 — Rubber-band preview while drawing a wire/bus
What: After the source click and before the destination click, draw a straight
rubber-band line from the source to the cursor (wire and bus tools).
Why: Drawing currently gives no visible feedback between the two clicks.
Touches: FR-027a; design §6.8, §6.9

## 2026-06-03 — Remove multi-bit pins; every pin is one bit
What: Removed the `Pin.width`/`bit-width` attribute. Every pin carries exactly
one bit; a parallel bus is modeled as a `PinGroup` of single-bit pins. Restated
pin-group bus matching as "member pin count == bus width" (was "Σ member pin
bit-widths == width") in FR-041 and design §2.1/§3.1/§6.3/§6.9/§7.1/§7.6/§8/§11.
Why: Physically every TTL pin is a single bit; multi-bit pins were a vestigial,
unused concept that contradicted the symbol model and the pin-group mechanism.
Touches: FR-041; requirements Pin entity; design §2.1, §3.1, §6.3, §6.9, §7.1
(Pin/PinGroup), §7.6, §8 (A3), §11, §12 (A3).

## 2026-06-03 — Rename parser source file `mdparse.go` → `yamlparse.go`
What: Renamed the planned Go parser source file from `mdparse.go` to
`yamlparse.go` everywhere it appears in the design (§5.2 diagram, §6.1/§6.2
dependencies, §6.3 heading, §9 file plan, §10 traceability, §11 test bullets).
Why: Match the YAML decision; the `md` name was a Markdown holdover. No code
exists yet, so this is a spec-only rename.
Touches: design §5.2, §6.1, §6.2, §6.3, §9, §10, §11.

## 2026-06-03 — Component files use `.yaml`; retire the "MD file" term
What: Component-definition files now use the `.yaml` extension (loader glob
`*.yaml`, sample files `74138.yaml` etc.). Renamed the entrenched "MD file"
terminology to "YAML file" throughout both specs (it originally meant Markdown,
which is no longer accurate); the glossary key is now "YAML file". Marked the
remaining MD-syntax gap (design §3.3 G1) RESOLVED.
Why: Follow-up to the YAML decision — the `.md` extension and "MD" name were
misleading now that content is YAML; `.yaml` gives correct editor/LLM handling.
Touches: FR-002, FR-007, FR-014, FR-020a, FR-057, FR-061–FR-066; requirements §3.17
heading, §5 data table, §8 MVP, glossary; design §2.1, §3.3 (G1), §5.2, §6.1,
§6.2, §6.3, §7.6, §9 (sample filenames), §11.

## 2026-06-03 — MD format finalized as YAML; package mechanism removed
What: Resolved the MD-file open question. The format is now YAML (binding spec in
design.md §7.6, replacing the non-binding strawman). Removed the package
mechanism entirely — the `package`/`pincount` keyword, the `DIP-16`/`DIP-24/0.6`
naming grammar, and the parametric outline/pin-number generator (`packages.go`).
Outlines are now stated as `outline: [w, h]` or derived from the author-placed
pins; physical pin `number` is author-stated optional footprint/BOM metadata.
Confirmed power and ground are not represented in the file, editor, or
simulation, so the pin-direction set is exactly {in, out, bidir, tristate}.
Why: Stakeholder decisions — YAML is reliably authorable by hand and by an LLM
transcribing datasheets (the `|` block scalar makes GALasm equations
ceremony-free); the package keyword caused confusion; power/ground have no role.
Closes OQ-001 and OQ-008.
Touches: FR-061, FR-062, FR-062a, FR-062b; design §6.3, §7.1, §7.6, §8, §9, §10,
§11, §12 (OQ-001, OQ-008); removed `packages.go` from the file plan; requirements
§5 data table, §7 assumptions, glossary.

## 2026-06-03 — Establish changelog process
What: Added this CHANGELOG and a header note to `requirements.md` and
`design.md` declaring them the single source of truth and this file a
history-only index. Added `sim/CLAUDE.md` documenting the change-tracking
workflow for future sessions.
Why: Set up a change-tracking process before a series of upcoming changes.
Touches: requirements.md (header), design.md (header), CLAUDE.md (new)
