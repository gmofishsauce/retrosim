package server

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// writeYAML writes content to a temp .yaml file and returns its path.
func writeYAML(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}
	return path
}

// A complete, valid file maps 1:1 onto ComponentType (§7.6), including an explicit
// outline, a pin number, a group, delays, and a verbatim behavior block.
func TestParseComponentValid(t *testing.T) {
	path := writeYAML(t, `
type: "74138"
outline: [6, 12]
pins:
  - { name: A0,  side: left,  pos: 2, dir: in }
  - { name: A1,  side: left,  pos: 3, dir: in, number: 2 }
  - { name: /Y0, side: right, pos: 2, dir: out }
groups:
  - { name: A, pins: [A0, A1] }
delays:
  tpd: 7
behavior: |
  /Y0 = /(/A1 * /A0)
  ; a comment
`)

	got, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}

	two := 2
	want := ComponentType{
		ID:         "type-74138",
		Category:   "other", // FR-104a default: the fixture declares none
		Name:       "74138",
		RenderType: "unit",
		Width:      6,
		Height:     12,
		Pins: []Pin{
			{Name: "A0", Side: "left", Position: 2, Direction: "in"},
			{Name: "A1", Side: "left", Position: 3, Direction: "in", Number: &two},
			{Name: "/Y0", Side: "right", Position: 2, Direction: "out"},
		},
		PinGroups: []PinGroup{{Name: "A", Pins: []string{"A0", "A1"}}},
		Delays:    map[string]float64{"tpd": 7},
		Behavior:  "/Y0 = /(/A1 * /A0)\n; a comment\n",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseComponent = %+v\nwant %+v", got, want)
	}
}

// A subunit package maps onto renderType/numUnits/renderAs + per-pin unit, with
// pos ignored and width/height left zero (§7.6, FR-062c).
func TestParseComponentSubunit(t *testing.T) {
	path := writeYAML(t, `
type: "7400"
rendertype: subunit
numunits: 2
renderas: nand
pins:
  - { name: 1A, side: left,  unit: A, dir: in }
  - { name: 1B, side: left,  unit: A, dir: in }
  - { name: 1Y, side: right, unit: A, dir: out }
  - { name: 2A, side: left,  unit: B, dir: in }
  - { name: 2B, side: left,  unit: B, dir: in }
  - { name: 2Y, side: right, unit: B, dir: out }
`)

	got, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}

	want := ComponentType{
		ID:         "type-7400",
		Category:   "other", // FR-104a default: the fixture declares none
		Name:       "7400",
		RenderType: "subunit",
		NumUnits:   2,
		RenderAs:   "nand",
		Pins: []Pin{
			{Name: "1A", Side: "left", Unit: "A", Direction: "in"},
			{Name: "1B", Side: "left", Unit: "A", Direction: "in"},
			{Name: "1Y", Side: "right", Unit: "A", Direction: "out"},
			{Name: "2A", Side: "left", Unit: "B", Direction: "in"},
			{Name: "2B", Side: "left", Unit: "B", Direction: "in"},
			{Name: "2Y", Side: "right", Unit: "B", Direction: "out"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ParseComponent = %+v\nwant %+v", got, want)
	}
}

// With no outline:, dimensions derive from pins: top/bottom set width, left/right
// set height, plus margin, floored at minOutlineDim (§6.3).
func TestParseComponentDerivedOutline(t *testing.T) {
	path := writeYAML(t, `
type: T
pins:
  - { name: A0, side: left,   pos: 9, dir: in }
  - { name: C0, side: bottom, pos: 3, dir: in }
`)
	got, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Height != 9+outlineMargin {
		t.Errorf("Height = %d, want %d", got.Height, 9+outlineMargin)
	}
	if got.Width != 3+outlineMargin {
		t.Errorf("Width = %d, want %d", got.Width, 3+outlineMargin)
	}
}

// A side with no pins still gets at least minOutlineDim.
func TestParseComponentDerivedOutlineFloor(t *testing.T) {
	path := writeYAML(t, `
type: T
pins:
  - { name: A0, side: left, pos: 2, dir: in }
`)
	got, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Width != minOutlineDim {
		t.Errorf("Width = %d, want %d (floor)", got.Width, minOutlineDim)
	}
}

// Unknown top-level keys are ignored, not errors, so the format stays additive
// (FR-066).
func TestParseComponentIgnoresUnknownKeys(t *testing.T) {
	path := writeYAML(t, `
type: T
future_section: { anything: goes }
pins:
  - { name: A0, side: left, pos: 2, dir: in }
`)
	if _, err := ParseComponent(path); err != nil {
		t.Fatalf("unknown key should be ignored, got %v", err)
	}
}

func TestParseComponentErrors(t *testing.T) {
	cases := []struct {
		name    string
		yaml    string
		wantSub string
	}{
		{"missing type", "pins: []\n", "missing required field 'type'"},
		{"pin missing name", "type: T\npins:\n  - { side: left, pos: 1, dir: in }\n", "missing 'name'"},
		{"bad side", "type: T\npins:\n  - { name: A0, side: sideways, pos: 1, dir: in }\n", "invalid side"},
		{"missing pos", "type: T\npins:\n  - { name: A0, side: left, dir: in }\n", "missing 'pos'"},
		{"negative pos", "type: T\npins:\n  - { name: A0, side: left, pos: -1, dir: in }\n", "must be >= 0"},
		{"bad dir", "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: sideways }\n", "invalid dir"},
		{"group unknown pin", "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\ngroups:\n  - { name: G, pins: [A9] }\n", "unknown pin"},
		{"duplicate pin name", "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n  - { name: A0, side: left, pos: 2, dir: in }\n", "duplicate pin name"},
		{"duplicate group name", "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\ngroups:\n  - { name: G, pins: [A0] }\n  - { name: G, pins: [A0] }\n", "duplicate group name"},
		{"pin outside explicit outline", "type: T\noutline: [4, 4]\npins:\n  - { name: A0, side: left, pos: 9, dir: in }\n", "exceeds outline height"},
		{"outline wrong length", "type: T\noutline: [6]\npins: []\n", "outline must be"},
		{"outline non-positive", "type: T\noutline: [0, 5]\npins: []\n", "must be > 0"},
		{"bad rendertype", "type: T\nrendertype: weird\npins: []\n", "invalid rendertype"},
		{"subunit bad renderas", "type: T\nrendertype: subunit\nnumunits: 1\nrenderas: zorp\npins:\n  - { name: A, side: left, unit: A, dir: in }\n  - { name: Y, side: right, unit: A, dir: out }\n", "invalid renderas"},
		{"subunit missing unit", "type: T\nrendertype: subunit\nnumunits: 1\nrenderas: nand\npins:\n  - { name: A, side: left, dir: in }\n  - { name: Y, side: right, unit: A, dir: out }\n", "missing 'unit'"},
		{"subunit numunits mismatch", "type: T\nrendertype: subunit\nnumunits: 2\nrenderas: nand\npins:\n  - { name: A, side: left, unit: A, dir: in }\n  - { name: Y, side: right, unit: A, dir: out }\n", "distinct units"},
		{"subunit two outputs", "type: T\nrendertype: subunit\nnumunits: 1\nrenderas: nand\npins:\n  - { name: A, side: left, unit: A, dir: in }\n  - { name: Y, side: right, unit: A, dir: out }\n  - { name: Z, side: right, unit: A, dir: out }\n", "exactly 1 output"},
		{"mux wrong arity", "type: T\nrendertype: subunit\nnumunits: 1\nrenderas: mux2\npins:\n  - { name: I0, side: left, unit: A, dir: in }\n  - { name: S, side: top, unit: A, dir: in }\n  - { name: Y, side: right, unit: A, dir: out }\n", "data inputs"},
		{"clock unknown pin", "type: T\nclock: CP\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n", "clock names unknown pin"},
		// NC is the reserved no-connect pin name (FR-062f): it may repeat, but it may
		// not be a group member or the clock.
		{"NC in a group", "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n  - { name: NC, side: left, pos: 2, dir: in }\ngroups:\n  - { name: G, pins: [A0, NC] }\n", "no-connect pin"},
		{"NC as the clock", "type: T\nclock: NC\npins:\n  - { name: NC, side: left, pos: 1, dir: in }\n", "clock pin may not be"},
		{"clock non-input pin", "type: T\nclock: Q0\npins:\n  - { name: Q0, side: right, pos: 1, dir: out }\n", "must have dir in"},
		{"partnumber without gal", "type: T\npartnumber: PC-DECODE-A\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n", "only valid on a gal part"},
		{"group spans two sides", "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n  - { name: A1, side: right, pos: 1, dir: out }\ngroups:\n  - { name: A, pins: [A0, A1] }\n", "different sides"},
		{"group not contiguous", "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n  - { name: X, side: left, pos: 2, dir: in }\n  - { name: A1, side: left, pos: 3, dir: in }\ngroups:\n  - { name: A, pins: [A0, A1] }\n", "not contiguous"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseComponent(writeYAML(t, tc.yaml))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantSub)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.wantSub)
			}
		})
	}
}

// A GAL part is parsed leniently (FR-066j): every rule a non-GAL file is
// rejected for becomes a LoadErrors entry instead, the part still loads with a
// defined fallback, and only undecodable YAML is an error. The same faults in a
// file without gal: still reject (the table above).
func TestParseComponentGalLenient(t *testing.T) {
	const head = "id: type-X\ntype: \"22V10\"\ngal: GAL22V10\npartnumber: X\n"
	cases := []struct {
		name    string
		yaml    string
		wantSub string
	}{
		{"gal unknown device", "type: T\ngal: GAL99X9\npartnumber: X\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n", "gal names unknown device"},
		{"gal without partnumber", "type: \"22V10\"\ngal: GAL22V10\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n", "requires a 'partnumber'"},
		{"clock unknown pin", head + "clock: CP\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n", "clock names unknown pin"},
		{"clock non-input pin", head + "clock: Q0\npins:\n  - { name: Q0, side: right, pos: 1, dir: out }\n", "must have dir in"},
		{"NC in a group", head + "pins:\n  - { name: A0, side: left, pos: 1, dir: in }\n  - { name: NC, side: left, pos: 2, dir: in }\ngroups:\n  - { name: G, pins: [A0, NC] }\n", "no-connect pin"},
		{"group unknown pin", head + "pins:\n  - { name: A0, side: left, pos: 1, dir: in }\ngroups:\n  - { name: G, pins: [A9] }\n", "unknown pin"},
		{"duplicate pin name", head + "pins:\n  - { name: A0, side: left, pos: 1, dir: in }\n  - { name: A0, side: left, pos: 2, dir: in }\n", "duplicate pin name"},
		{"bad olmc", head + "pins:\n  - { name: Q0, side: right, pos: 1, dir: out, olmc: latch }\n", "invalid olmc"},
		{"olmc on input", head + "pins:\n  - { name: A0, side: left, pos: 1, dir: in, olmc: reg }\n", "on an input pin"},
		{"type mismatch", head + "pins:\n  - { name: A0, side: left, pos: abc, dir: in }\n", "cannot unmarshal"},
		{"physical incomplete", head + "physical:\n  pincount: 3\npins:\n  - { name: A0, side: left, pos: 1, dir: in, number: 1 }\n", "unaccounted for"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseComponent(writeYAML(t, tc.yaml))
			if err != nil {
				t.Fatalf("ParseComponent: %v (a GAL part must load)", err)
			}
			if len(got.LoadErrors) != 1 || !strings.Contains(got.LoadErrors[0], tc.wantSub) {
				t.Fatalf("LoadErrors = %q, want one containing %q", got.LoadErrors, tc.wantSub)
			}
		})
	}

	if _, err := ParseComponent(writeYAML(t, head+"pins: [\n")); err == nil {
		t.Fatal("undecodable YAML must still be an error for a GAL part")
	}
}

// The fallbacks a lenient GAL parse applies, and what it carries for the dialog:
// the declared olmc type, an unplaced pin, a bad group left out, a bad physical
// block kept, and unknown top-level keys in Extra (FR-066i/FR-066j).
func TestParseComponentGalCarries(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, `
id: type-X
type: "22V10"
gal: GAL22V10
partnumber: X
wip: { owner: me, steps: [1, 2] }
physical:
  pincount: 9
pins:
  - { name: A0, side: left,  pos: 1, dir: in }
  - { name: A1, side: middle, pos: 2, dir: in }
  - { name: Q0, side: right, pos: 1, dir: out, olmc: reg }
  - { name: Q1, side: right, pos: 2, dir: sideways }
groups:
  - { name: G, pins: [A0, NOSUCH] }
`))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Pins[2].OLMC != "reg" {
		t.Fatalf("Q0 olmc = %q, want reg", got.Pins[2].OLMC)
	}
	if !got.Pins[1].Unplaced || got.Pins[0].Unplaced {
		t.Fatalf("unplaced = %v,%v, want A0 placed and A1 unplaced", got.Pins[0].Unplaced, got.Pins[1].Unplaced)
	}
	if got.Pins[3].Direction != "in" {
		t.Fatalf("Q1 direction = %q, want the in fallback", got.Pins[3].Direction)
	}
	if len(got.PinGroups) != 0 {
		t.Fatalf("PinGroups = %v, want the bad group left out", got.PinGroups)
	}
	if got.Physical == nil || got.Physical.PinCount != 9 {
		t.Fatalf("Physical = %+v, want the failing block carried", got.Physical)
	}
	if w, ok := got.Extra["wip"].(map[string]any); !ok || w["owner"] != "me" {
		t.Fatalf("Extra = %v, want wip carried", got.Extra)
	}
	if len(got.LoadErrors) != 4 { // side, dir, group, physical
		t.Fatalf("LoadErrors = %q, want 4", got.LoadErrors)
	}

	// olmc is ignored, and nothing is carried, on a non-GAL type.
	plain, err := ParseComponent(writeYAML(t, "type: T\nwip: 1\npins:\n  - { name: Q0, side: right, pos: 1, dir: out, olmc: reg }\n"))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if plain.Pins[0].OLMC != "" || plain.Extra != nil || plain.LoadErrors != nil {
		t.Fatalf("non-GAL type carried GAL-only data: %+v", plain)
	}
}

// A valid clock: key names an existing input pin and lands in Clock (FR-062d).
func TestParseComponentClock(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, `
type: "74574"
clock: CP
pins:
  - { name: D0, side: left,  pos: 2, dir: in }
  - { name: Q0, side: right, pos: 2, dir: tristate }
  - { name: CP, side: top,   pos: 2, dir: in }
`))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Clock != "CP" {
		t.Fatalf("Clock = %q, want %q", got.Clock, "CP")
	}
}

// NC is the reserved no-connect pin name (FR-062f) and the ONE pin name a file may
// repeat: nothing may ever reference it, so the ambiguity that motivates the
// uniqueness rule cannot arise. Every other duplicate stays rejected (the error
// table above), and the NC pins are ordinary pins otherwise — they are parsed,
// kept in order, and drawn.
func TestParseComponentRepeatedNCPins(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, `
type: "NCPART"
pins:
  - { name: A0, side: left,  pos: 1, dir: in }
  - { name: NC, side: left,  pos: 2, dir: in }
  - { name: NC, side: left,  pos: 3, dir: in }
  - { name: Y0, side: right, pos: 1, dir: out }
`))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if len(got.Pins) != 4 {
		t.Fatalf("Pins = %d, want 4 (both NC pins kept)", len(got.Pins))
	}
	if got.Pins[1].Name != "NC" || got.Pins[2].Name != "NC" {
		t.Fatalf("pins 1,2 = %q,%q, want NC,NC", got.Pins[1].Name, got.Pins[2].Name)
	}
}

// A valid gal: device name lands in Gal (FR-066a); the dialect it selects is
// enforced client-side, so the server only checks the name. A gal part also
// carries a partnumber (FR-066b): type names the device family, partnumber the
// display name. With no explicit id the key is derived as "type-"+partnumber
// (FR-066e).
func TestParseComponentGal(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, `
type: "22V10"
gal: GAL22V10
partnumber: PC-DECODE-A
pins:
  - { name: A0, side: left, pos: 1, dir: in }
`))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Gal != "GAL22V10" {
		t.Fatalf("Gal = %q, want %q", got.Gal, "GAL22V10")
	}
	if got.Name != "22V10" {
		t.Fatalf("Name = %q, want %q (device family)", got.Name, "22V10")
	}
	if got.PartNumber != "PC-DECODE-A" {
		t.Fatalf("PartNumber = %q, want %q", got.PartNumber, "PC-DECODE-A")
	}
	if got.Key() != "type-PC-DECODE-A" {
		t.Fatalf("Key() = %q, want the derived id type-PC-DECODE-A", got.Key())
	}
}

// An explicit id: in the YAML is honored verbatim and is divorced from the
// display name, so editing type/partnumber never moves the key (FR-066e).
func TestParseComponentExplicitID(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, `
id: "type-stable-key"
type: "74138"
pins:
  - { name: A0, side: left, pos: 1, dir: in }
`))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.ID != "type-stable-key" || got.Key() != "type-stable-key" {
		t.Fatalf("ID/Key() = %q/%q, want explicit type-stable-key", got.ID, got.Key())
	}
	if got.Name != "74138" {
		t.Fatalf("Name = %q, want the free-form display name 74138", got.Name)
	}
}

// A full 24-pin GAL22V10 skeleton — the shape the New GAL part dialog emits
// (FR-066c): 12 left inputs (pin 1 the clock), 10 right OLMC outputs, an explicit
// outline, physical pin numbers, and a behavior block — parses cleanly and yields
// 22 signal pins (power pins omitted) with the gal/partnumber/clock fields set.
func TestParse22V10Skeleton(t *testing.T) {
	var b strings.Builder
	b.WriteString("type: \"22V10\"\ngal: GAL22V10\npartnumber: \"PC-DECODE-A\"\n")
	b.WriteString("clock: \"CLK\"\noutline: [8, 14]\npins:\n")
	inNums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13}
	for pos, num := range inNums {
		name := "CLK"
		if pos > 0 {
			name = "I" + itoa(num)
		}
		b.WriteString("  - { name: \"" + name + "\", side: left, pos: " + itoa(pos+1) + ", dir: in, number: " + itoa(num) + " }\n")
	}
	for i := 0; i < 10; i++ {
		num := 14 + i
		b.WriteString("  - { name: \"IO" + itoa(num) + "\", side: right, pos: " + itoa(i+1) + ", dir: out, number: " + itoa(num) + " }\n")
	}
	b.WriteString("behavior: |\n  IO14.R = I2 * /I3\n")

	got, err := ParseComponent(writeYAML(t, b.String()))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Gal != "GAL22V10" || got.PartNumber != "PC-DECODE-A" || got.Clock != "CLK" {
		t.Fatalf("gal/partnumber/clock = %q/%q/%q", got.Gal, got.PartNumber, got.Clock)
	}
	if len(got.Pins) != 22 {
		t.Fatalf("pins = %d, want 22 (power pins omitted)", len(got.Pins))
	}
	outs := 0
	for _, p := range got.Pins {
		if p.Direction == "out" {
			outs++
		}
	}
	if outs != 10 {
		t.Fatalf("output pins = %d, want 10 (OLMC)", outs)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// The optional documentation fields (FR-104) round-trip onto ComponentType:
// description, datasheet, and per-pin desc.
func TestParseComponentDocumentation(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, `
type: T
description: "3-to-8 decoder"
datasheet:
  vendor: Nexperia
  title: "74HC138"
  rev: "Rev. 10"
  url: "https://example.com/138.pdf"
pins:
  - { name: A0, side: left, pos: 1, dir: in, desc: "address bit 0" }
`))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Description != "3-to-8 decoder" {
		t.Errorf("Description = %q", got.Description)
	}
	if !reflect.DeepEqual(got.Datasheet, &Datasheet{Vendor: "Nexperia", Title: "74HC138", Rev: "Rev. 10", URL: "https://example.com/138.pdf"}) {
		t.Errorf("Datasheet = %+v", got.Datasheet)
	}
	if got.Pins[0].Desc != "address bit 0" {
		t.Errorf("Pin desc = %q", got.Pins[0].Desc)
	}
}

// Documentation is entirely optional: a file with none of it leaves the fields
// zero/nil (FR-104), not an error.
func TestParseComponentNoDocumentation(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n"))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Description != "" || got.Datasheet != nil {
		t.Errorf("expected empty documentation, got desc=%q ds=%v", got.Description, got.Datasheet)
	}
}

// Free-form notes (FR-125a) parse for ANY component, not only a GAL, and are a
// field of their own — never merged into the one-line Description, which the
// palette tooltip (FR-005a) and properties panel (FR-105) show and notes do not.
func TestParseComponentNotes(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, `
type: T
description: "3-to-8 decoder"
notes: |
  E3 must be tied high on the PRAM board.

  The pull-up is on the backplane, not the card.
pins:
  - { name: A0, side: left, pos: 1, dir: in }
`))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	want := "E3 must be tied high on the PRAM board.\n\nThe pull-up is on the backplane, not the card.\n"
	if got.Notes != want {
		t.Errorf("Notes = %q, want %q", got.Notes, want)
	}
	if got.Description != "3-to-8 decoder" {
		t.Errorf("Description = %q; notes must not disturb it", got.Description)
	}
}

// The client writes notes with an EXPLICIT block indentation indicator
// (`notes: |2`, galPartYaml) because a bare `|` infers the indent from the first
// non-empty line: notes whose first line is itself indented would then make every
// later line read as less-indented and the file would not parse at all — the app
// having written a part definition it cannot load. This test pins the emitted
// form against the real parser so the two halves cannot drift apart.
func TestParseComponentNotesExplicitIndent(t *testing.T) {
	base := "id: x\ntype: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n"

	// What a bare `|` would produce for such notes: a hard parse failure.
	bare := base + "notes: |\n      pasted, already indented\n  plain line\n"
	if _, err := ParseComponentBytes([]byte(bare), "t.yaml"); err == nil {
		t.Fatal("expected the bare-| form to fail; if YAML now tolerates it, galPartYaml may drop the indicator")
	}

	// What galPartYaml actually writes: parses, and the leading spaces are content.
	explicit := base + "notes: |2\n      pasted, already indented\n  plain line\n\n  after a blank line\n"
	got, err := ParseComponentBytes([]byte(explicit), "t.yaml")
	if err != nil {
		t.Fatalf("explicit-indicator notes failed to parse: %v", err)
	}
	want := "    pasted, already indented\nplain line\n\nafter a blank line\n"
	if got.Notes != want {
		t.Errorf("Notes = %q, want %q", got.Notes, want)
	}
}

// Notes are optional like every other documentation key (FR-125a).
func TestParseComponentNoNotes(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, "type: T\npins:\n  - { name: A0, side: left, pos: 1, dir: in }\n"))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Notes != "" {
		t.Errorf("Notes = %q, want empty", got.Notes)
	}
}

// yaml.v3 coerces a bare-digit type: scalar into the string name (the §7.6
// "quote it" guidance is a safety recommendation, not enforced by the parser).
func TestParseComponentBareIntTypeCoerced(t *testing.T) {
	got, err := ParseComponent(writeYAML(t, "type: 74138\npins: []\n"))
	if err != nil {
		t.Fatalf("ParseComponent: %v", err)
	}
	if got.Name != "74138" {
		t.Errorf("Name = %q, want %q", got.Name, "74138")
	}
}

// A missing file returns an error, not a panic.
func TestParseComponentMissingFile(t *testing.T) {
	if _, err := ParseComponent(filepath.Join(t.TempDir(), "nope.yaml")); err == nil {
		t.Fatal("expected error for missing file")
	}
}

// A generated memory device's mem block parses onto ComponentType.Mem (FR-114f).
func TestParseComponentMem(t *testing.T) {
	path := writeYAML(t, `
id: "type-FONT_ROM"
type: "FONT_ROM"
mem: { kind: rom, addressBits: 4, dataWidth: 16, locations: 16, romFile: "/r/x.bin" }
pins:
  - { name: A0, side: left, pos: 1, dir: in }
  - { name: D0, side: right, pos: 1, dir: tristate }
`)
	ct, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ct.Mem == nil {
		t.Fatal("expected mem block")
	}
	if ct.Mem.Kind != "rom" || ct.Mem.AddressBits != 4 || ct.Mem.DataWidth != 16 || ct.Mem.RomFile != "/r/x.bin" {
		t.Fatalf("mem parse wrong: %+v", ct.Mem)
	}
}

func TestParseComponentMemRamPersistence(t *testing.T) {
	path := writeYAML(t, `
id: "type-SCRATCH"
type: "SCRATCH"
mem: { kind: ram, addressBits: 8, dataWidth: 8, locations: 256, ramFile: "/s/scratch.bin", ramLoad: true }
pins:
  - { name: A0, side: left, pos: 1, dir: in }
  - { name: D0, side: right, pos: 1, dir: bidir }
`)
	ct, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ct.Mem == nil {
		t.Fatal("expected mem block")
	}
	if ct.Mem.Kind != "ram" || ct.Mem.RamFile != "/s/scratch.bin" || !ct.Mem.RamLoad {
		t.Fatalf("RAM persistence parse wrong: %+v", ct.Mem)
	}
}

// An invalid mem block (bad data width) is rejected (FR-114f).
func TestParseComponentMemInvalid(t *testing.T) {
	path := writeYAML(t, `
type: "BAD"
mem: { kind: ram, addressBits: 8, dataWidth: 7, locations: 256 }
pins:
  - { name: A0, side: left, pos: 1, dir: in }
`)
	if _, err := ParseComponent(path); err == nil {
		t.Fatal("expected error for invalid mem.dataWidth")
	}
}

// A valid physical: block (FR-062e) maps onto PhysicalSpec: signal + power + nc
// numbers tile exactly 1..pincount, and the block is carried through verbatim.
func TestParseComponentPhysicalValid(t *testing.T) {
	path := writeYAML(t, `
type: "7420-ish"
pins:
  - { name: A, side: left,  pos: 1, dir: in,  number: 1 }
  - { name: B, side: left,  pos: 2, dir: in,  number: 2 }
  - { name: Y, side: right, pos: 1, dir: out, number: 4 }
physical:
  package: DIP-6
  pincount: 6
  power:
    - { name: VCC, number: 6 }
    - { name: GND, number: 3 }
  nc: [5]
`)
	ct, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := &PhysicalSpec{
		Package:  "DIP-6",
		PinCount: 6,
		Power:    []PowerPin{{Name: "VCC", Number: 6}, {Name: "GND", Number: 3}},
		NC:       []int{5},
	}
	if !reflect.DeepEqual(ct.Physical, want) {
		t.Fatalf("Physical = %+v\nwant %+v", ct.Physical, want)
	}
}

// Without a physical: block nothing changes: pin numbers stay optional
// metadata (FR-062b) and Physical is nil.
func TestParseComponentPhysicalAbsent(t *testing.T) {
	path := writeYAML(t, `
type: "PLAIN"
pins:
  - { name: A, side: left,  pos: 1, dir: in }
  - { name: Y, side: right, pos: 1, dir: out, number: 3 }
`)
	ct, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if ct.Physical != nil {
		t.Fatalf("expected nil Physical, got %+v", ct.Physical)
	}
}

// The physical-completeness violations of FR-062e each reject the component:
// unnumbered signal pin, duplicate/out-of-range numbers, unaccounted-for pins,
// power-name collision, missing pincount, and unnamed/unnumbered power entries.
func TestParseComponentPhysicalInvalid(t *testing.T) {
	base := `
type: "BADPHYS"
pins:
  - { name: A, side: left,  pos: 1, dir: in%s }
  - { name: Y, side: right, pos: 1, dir: out, number: 2 }
physical:
%s`
	cases := []struct {
		name    string
		pinAttr string // appended inside pin A's mapping
		phys    string // the physical: block body
		wantSub string // substring expected in the error
	}{
		{"signal pin unnumbered", "",
			"  pincount: 3\n  power: [{ name: VCC, number: 3 }]\n", "has no 'number'"},
		{"missing pincount", ", number: 1",
			"  power: [{ name: VCC, number: 3 }]\n", "pincount"},
		{"duplicate number", ", number: 2",
			"  pincount: 3\n  power: [{ name: VCC, number: 3 }]\n", "claimed by both"},
		{"out of range", ", number: 9",
			"  pincount: 3\n  power: [{ name: VCC, number: 3 }]\n", "outside 1..3"},
		{"unaccounted pins", ", number: 1",
			"  pincount: 4\n  power: [{ name: VCC, number: 3 }]\n", "unaccounted"},
		{"power collides with pin name", ", number: 1",
			"  pincount: 3\n  power: [{ name: Y, number: 3 }]\n", "collides"},
		{"power missing name", ", number: 1",
			"  pincount: 3\n  power: [{ number: 3 }]\n", "missing 'name'"},
		{"power missing number", ", number: 1",
			"  pincount: 3\n  power: [{ name: VCC }]\n", "missing 'number'"},
		{"nc duplicates power", ", number: 1",
			"  pincount: 3\n  power: [{ name: VCC, number: 3 }]\n  nc: [3]\n", "claimed by both"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeYAML(t, fmt.Sprintf(base, tc.pinAttr, tc.phys))
			_, err := ParseComponent(path)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.wantSub)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("error %q does not contain %q", err, tc.wantSub)
			}
		})
	}
}

// Multiple power entries may share a rail name (multi-ground packages, FR-062e).
func TestParseComponentPhysicalRepeatedRailName(t *testing.T) {
	path := writeYAML(t, `
type: "WIDE"
pins:
  - { name: A, side: left,  pos: 1, dir: in,  number: 1 }
  - { name: Y, side: right, pos: 1, dir: out, number: 2 }
physical:
  pincount: 4
  power:
    - { name: GND, number: 3 }
    - { name: GND, number: 4 }
`)
	ct, err := ParseComponent(path)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(ct.Physical.Power) != 2 || ct.Physical.Power[0].Name != "GND" || ct.Physical.Power[1].Name != "GND" {
		t.Fatalf("Power = %+v, want two GND entries", ct.Physical.Power)
	}
}

// Palette category (FR-104a): normalized by the server and defaulted to "other",
// so every type carries one; a non-scalar is malformed.
func TestParseComponentCategory(t *testing.T) {
	const pins = "pins:\n  - { name: A0, side: left, pos: 1, dir: in }\n"
	cases := []struct{ name, key, want string }{
		{"normalized", "category: \"  Logic \t Gates \"\n", "logic gates"},
		{"absent", "", "other"},
		{"null", "category:\n", "other"},
		{"blank", "category: \"   \"\n", "other"},
		{"explicit other", "category: Other\n", "other"},
		{"numeric scalar", "category: 7400\n", "7400"},
	}
	for _, c := range cases {
		got, err := ParseComponentBytes([]byte("type: T\n"+c.key+pins), "t.yaml")
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if got.Category != c.want {
			t.Errorf("%s: Category = %q, want %q", c.name, got.Category, c.want)
		}
	}

	// A list is malformed: a 74-series file is rejected...
	if _, err := ParseComponentBytes([]byte("type: T\ncategory: [a, b]\n"+pins), "t.yaml"); err == nil {
		t.Error("list category on a non-GAL file: expected rejection")
	}
	// ...a GAL part loads with a definition error and the default category.
	gal := "id: type-X\ntype: \"22V10\"\ngal: GAL22V10\npartnumber: X\ncategory: [a, b]\n" + pins
	got, err := ParseComponentBytes([]byte(gal), "t.yaml")
	if err != nil {
		t.Fatalf("list category on a GAL part must load leniently: %v", err)
	}
	if got.Category != "other" || len(got.LoadErrors) == 0 {
		t.Errorf("GAL list category: Category = %q, LoadErrors = %v", got.Category, got.LoadErrors)
	}

	// category is a known key, so a GAL part does not carry it in Extra.
	gal = "id: type-X\ntype: \"22V10\"\ngal: GAL22V10\npartnumber: X\ncategory: \"programmable logic\"\n" + pins
	got, err = ParseComponentBytes([]byte(gal), "t.yaml")
	if err != nil {
		t.Fatalf("GAL with category: %v", err)
	}
	if got.Category != "programmable logic" {
		t.Errorf("GAL Category = %q", got.Category)
	}
	if _, ok := got.Extra["category"]; ok {
		t.Error("category leaked into Extra")
	}
}
