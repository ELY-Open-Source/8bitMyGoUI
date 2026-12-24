# AGENTS.md

8bitMyGoUI: pixel-art components in the manner of 16-bit consoles, for MyGo native UI. Go module `github.com/ELY-Open-Source/8bitMyGoUI`.
Progress truth: `TASKS.md`; for v1.0 CrychicUI's `TASKS.md`, section "v1.0". Requirements: `PRD.md` and `docs/prd/components-*.md`.

## Stack

| Item | Value |
| --- | --- |
| Go | 1.27.3 (MyGo's minimum) |
| MyGo | `github.com/egoist/mygo v1.0.0-beta.15`, pinned in go.mod |
| Font | Ark Pixel Font 12px proportional zh_Hans v2026.09.25 (OFL-1.1, `pixel/OFL.txt`). Rebuild: `go run ./tools/fontpack -in ark-pixel-12px-proportional-zh_hans.bdf` (BDF sha256 `535f7024…8c86`) |
| QR | `rsc.io/qr v0.2.0` (BSD-3), encoder behind `display.QRCode` |
| Diagrams | `github.com/Broderick-Westrope/pele-go v0.2.0` (MIT), pinned: Pele 1.10.0 in Go, Mermaid source to SVG, 33 types; only `diagram` imports it |
| Web | `cmd/web` built with `GOOS=js GOARCH=wasm`; the browser runs the gallery under `ui.Tester`, whose clock the host moves with real time (at most 500 ms a call), and blits frames to a canvas |
| Hosting | Cloudflare Workers static assets from `web/dist`; code on GitHub `github.com/ELY-Open-Source/8bitMyGoUI` |

Read MyGo source before using an API: `$(go env GOMODCACHE)/github.com/egoist/mygo@v1.0.0-beta.15` (`ui/*.go`, `style/*.go`, `docs/ui/*.md`). Never guess.

## Layout

```text
pixel/             engine: settings, palette, canvas, dither, font, sprites, clock, editor, messages
icon/              hand-placed sprites
<category>/        one component per file, package = folder name
gallery/           registry, demos (demos_<category>.go), app view, invariant tests
cmd/gallery/       native window
cmd/web/           js/wasm host
web/               shell, glue JS, build.sh, deploy.sh, wrangler.jsonc, _headers, Playwright tests; web/dist is build output
tools/fontpack/    BDF to font12.bin
docs/              README image; specs in docs/prd (not committed)
internal/archtest/ import and API rules
internal/uitest/   test window on `ui.Tester`: `Open`, `Set`, `Click`, `Dots`, `MustPanic`; `_test.go` files only
```

## Tiers

Imports point down only. Same-tier imports are forbidden. `internal/archtest` enforces it.

0 pixel · 1 icon · 2 layout, text, display · 3 input · 4 feedback · 5 navigation, data, overlay, datetime, chart, fx, diagram · 6 game, chat, media, code, account, files, project, shop, agent, desk, tabletop · 7 gallery · 8 cmd

## Style rules

- Draw on the dot grid through `pixel.Canvas`. One dot is `Dot` DIPs.
- Name palette slots, never colors. Every pixel must be a palette color.
- Only axis-aligned rectangles reach the screen: no radius, path, shadow, gradient, opacity, scaled bitmap.
- Tone comes from Bayer dither between two slots.
- Animation steps through `Canvas.Step` or `Canvas.Busy` in `Draw`, and through the signal of `pixel.Tick(fps)` where text or structure changes. No easing. Color cycling turns a band of slots a place each step: `Canvas.Cycled` remaps a drawn picture's slots; procedural art indexes `pixel.Cycle(band, step)`, which may repeat a slot.
- Text through the pixel font only.

## MyGo rules

- A view or component body runs once. What changes is a signal, read in a binding, memo or `Effect`, which write nothing. Handlers read with `Peek` and write with `Set`; a `Watch` writes in its apply.
- Structure changes through `pixel`'s `Show`, `For`, `Dynamic`, `DynamicOn`, `List`, `Overlay`, `PopoverBase` and `DialogBase`: bodies run later, so these capture the settings and enter them again. Other late bodies (rows of `ui.TreeBase` and `ui.ForStore`, `ui.MenuBase`, `ui.AttachTo`, `ui.ToastViewportBase`) enter them with `in := pixel.Keep()`, made in the component body. archtest bans the raw `ui` forms of the first eight outside `pixel`.
- Use Bases, containers, `Router`, `FocusGroup`, `OnKey`, `OnShortcut`, `OnPointer`, `Shortcut`, the clipboard. Split panes, trees and menus sit on `ui.Split`, `ui.TreeBase` and `ui.MenuBase`. A split sets `Gap` and the component draws the divider; the pixel theme's clear accent hides the line MyGo draws while it is dragged. A table is a `pixel.List` with the roles `RoleTable`, `RoleRow`, `RoleColumnHeader` and `RoleCell`, `RowCount` and `ColumnCount`.
- Never call other styled widgets, `ui.Table` (its line, padding and row height miss the dots), `ui.OutlineTable`, `ui.GridView` (theme gaps, tinted choice), `mygo/style`'s `s.Background`, `s.Border*`, `s.Radius`, `s.Shadow`, `s.Opacity`, `s.Blur`, `s.Scale`, `s.Rotate`, `s.Enter`, `s.Exit`, state styles such as `s.Hover`, `ui.GradientFill`, `ui.BorderGradient`, `ui.Stripes`, `Tooltip`, `Menu`, `ContextMenu`, `Animate*`, `Spring`, `Keyframes`, `Loop`, `LivePose`, `LiveOpacity`, `ui.Dialog`, `ui.DialogFor`, toasts other than `ui.ToastViewportBase` with `c.AddToast`, or painter calls other than `Fill` and `Clip`. Only `pixel` calls `RepaintAfter` and `c.After`.
- State made in a component, branch or row goes with it. A row is remade when its item changes, a `List` row when it scrolls back: keep what must last outside. Never return an element made in a deferred body.
- `Bounds` is for handlers and `Draw`; a binding that needs the laid-out size reads `el.Size()`, zero in the body. A goroutine touches no element or signal: it calls `c.Post`.

## Component rules

- `Name` takes its required values, then `NameOptions`, then a container's content as a final `func()`; no `*ui.Context`, one component per file. `c := ui.Current()` inside, only for a window service. Zero options give the default look. Sizes in options are dots.
- An edited value is a `*ui.Signal[T]` the caller owns, never `*T`; slices and maps come in a `ui.NewSignalFunc`. An edit sets it, then calls `root.SetChanged()` once, not when the value is unchanged. A click that ends a mixed state is an edit even if the signal already held the result. Callers use `OnChange`. It does not bubble: around an inner input, forward with `inner.OnChange(func() { root.SetChanged() })`. A root that is itself a MyGo base or input reports its own edits: no `SetChanged` beside it.
- The component owns `OnClick`, `OnHover` and `OnPress` on every element it returns: a second call replaces the first. An action is a required func when it is the component's purpose (`input.Button("Save", save, …)`), else `OnX func(...)` in the options. Nobody chains those three on a library element.
- Return the root only; another element, root first, only when the caller needs it for layout or focus. Never return a result to poll. A component whose root is a dialog or a `ui.ToastViewportBase` returns nothing: it reports through `OnAction func(id string)` and `OnClose func()`.
- State in options (`Loading`, `Busy`, `Open`, `Error`, `ReadOnly`) is `func() T`, nil for zero. `Disabled` for the whole root is left out: callers chain `.Disabled(v)`. A component never calls it on the root it returns: `Loading` and `Busy` guard the handler and set `.Busy(v)`. A parameter whose change v0.8.3 showed (it animated it, redrew it, or a demo or test changes it) takes `ui.StringValue`, `ui.FloatValue`, another constraint of `ui/reactive.go`, or `ui.ListValue[T]`, else `func() T`. Names, variants, sizes, icons and fixed choices are plain, read once. Unsure: follow it.
- Lists take items and a key, never an index alone, fixed lists included. `pixel.For` panics on twins. `pixel.List` does not check: the caller keeps its keys unique.
- Fail fast: panic on programmer errors, with the component's name and the caller's label. Checked first in the body: a nil signal, a nil required func or pointer, an invalid required element, an empty required slice, a fixed value outside its domain. Checked in the binding: a followed value, and a caller func's result that feeds an index or a range. A helper that would hang or draw wrong in silence checks too. Never a panic: an option whose nil or zero has a meaning, and runtime data. A wrapper hands on a nil that the wrapped func gives a meaning. Never swallow an error.
- `k := pixel.K()` once per component; `Dot` and `Locale` are fixed for a view's life, so layout sizes are plain `k.D(n)`. A func option becomes a memo with `pixel.Flag`, `pixel.Str` or `pixel.Num`. Integer options default through `pixel.Or`.
- `Draw` reads signals with `Peek`; `k.Follow(el, reads)` reads the same signals and repaints. Pick palette slots inside `Draw`, never in the body; a cached picture is a memo of the palette, and text takes `TextOptions.Pick`.
- Custom-drawn controls end their Draw with `g.Finish`; `pixel.Editor` does not, as the field around it shows the state. Grids of cells moved by arrows use `pixel.Pad`: with `cur` outside the grid, Enter and Space pick nothing and an arrow goes to the nearest cell; custom-drawn sliders use `input.SlideBase`.
- Time is the window's clock (`c.Now`, `g.Now` in `Draw`), never `time.Now`; randomness is seeded; demos too. `pixel` cancels every `c.After` in `ui.OnCleanup`.
- Every clock runs at S5's 4–15 fps (`checkFPS` panics otherwise): a blink is `g.Step(4)%4 < 2`, a timer counts quarter seconds, drawing from time quantizes it to whole frames (`Truncate(time.Second / 15)`). A view that changes at a known moment reads `pixel.At(next)`, whose `next(now)` gives that moment. A two-way slide makes `m := pixel.Toward(el, on, fps, n)` in the body and steps with `g.Slide(m)` in `Draw`, turning from where it is. Time since a stored start is `g.Now()` less that start, held at zero when the clock steps back.
- A one-shot effect inside a lasting view starts when its cue changes (`m := pixel.Cued(el, cue, fps, done)` in the body, `g.Shot(m)` in `Draw`) or a value rises, never as it mounts. A state screen (`ErrorState`, `SuccessState`) starts when it appears. Decorative motion jumps to its end under Reduce Motion; countdowns and loaders keep time.
- Controls are built with `pixel.Shell`, which turns MyGo's focus ring off and parks the focus under `pixel.Settings.Inert`; it never calls `.Disabled`, which the caller owns. A busy veil is one `.Disabled(busy)` on a container inside the root, around the veiled part, whose content enters a `pixel.Scope` with `Inert` set, so `g.Finish` does not dither it. A disabled element, with all inside it, takes no pointer, key, wheel or focus, and a press held on it ends in `PointerCancel`. The pixel theme sets `DisableAutoDimming`, so it draws at full color and `g.Finish` shows the state as it paints.
- An element that turns off drops the focus for good: `pixel.Park(el, off)` gives it back. `Shell` parks for inert parts only: whoever chains `.Disabled(v)` on a control also calls `pixel.Park(el, v)` where the focus should return. A popup stays open and live when its anchor turns off: the control closes it, and parks the focus the popup held.
- A dialog focuses its first focusable element (`AutoFocus` picks another), keeps Tab inside and hands the focus back to its opener. Leave its panel unfocusable, or the panel takes the focus.
- A press focuses the nearest focusable element under it, or nothing; a focusable or clickable element keeps the click from its ancestors. Enter and Space click the focused element unless its `OnKey` takes them, as it must where a click reads the pointer's position. A pressed element stays hovered as the pointer leaves it: ask `Pressed`. The elements around it hover only while the pointer is over them. A link takes Enter alone; on a toggle a window shortcut for Enter goes first.
- Lone modifiers and Caps Lock reach `OnKey` as `ui.KeyUnknown`: a handler for any key returns false for them, so Alt stays the menu bar's. The web host sends a key's release with its press: tell a held key by its repeats, not by `OnKeyUp`.
- `ui.Shortcut` leaves typing keys to a focused field; any other handler of such keys asks `c.FocusTakesText()` first.
- Never call `Element.Selected(v)`, which adds the accent look (a row's `r.Selected()` only asks); `Checked` tells the state. The pixel theme keeps MyGo's row highlights clear: draw chosen rows yourself.
- Every field, button and plot has a name; name, value and states follow the picture.
- Clip only boxes that sit on whole dots; split widths with whole-dot shares, not equal `s.Grow`, which starts from zero size: never use it on a content-sized child.
- Copy shown by a component comes from `k.Msg`; business copy comes from the caller. Ark Pixel 12px lacks some hanzi: `TestMessagesHaveGlyphs` holds every message to the font, `TestGalleryTextHasGlyphs` every gallery name and summary.
- Item slots look alike everywhere: draw them with `data.DrawSlot` or `data.ItemSlot`.
- Composites log state changes: `slog.Debug("8bit: <component> <event>", …)`. Never log secrets, nor anything typed or copied: log counts. The gallery logs which demo spoke, not what it said.
- `diagram` walks pele-go's SVG once (`parse`) onto a plate of dots, a palette slot each: Pele measures text with `pixel.Measure` at the font's 12 px, so one unit of its layout is one dot. Paths flatten to polylines (`flatten`); fills take the dots whose centers the outline winds around, strokes walk whole dots with a square brush that inks its leading edges inside the plate, and the plate leaves as rectangles (`cells`). No style's length may cost more work than the plate holds: a length is held to two plates' sides (`dots`). An element, attribute, transform or Pele token (`--_*`, `--pele-*`) the walker does not know is an error, never a guess, fallback or not: add it when pele-go moves. `testdata/corpus.json` holds Mermaid's documentation examples for all 33 types.
- What the dot grid makes of a diagram: a color takes the nearest palette slot; opacity is a Bayer dither level; the pixel font has one face, so font weight, style and family are read and dropped, and a font size picks a whole scale of 1–4; text under a quarter turn turns with its dots, under any other turn it stays level at its anchor; outlined text rings its dots.
- A diagram's own `style` values read as CSS within this subset: colors as hex, names, `rgb()`, `hsl()` in degrees, `color-mix(in srgb)` and `var()`; opacity as a number or a percentage; lengths in px, pt, pc, in, cm, mm, q, em and rem; font-size keywords and percentages. A style beats an attribute, a later declaration an earlier one, em reads the element's final font size. A value outside the subset drops as CSS drops an invalid one and leaves the earlier value.
- `diagram.Mermaid` keeps its plate in a memo of the source and the palette's colors. With room it draws one dot a unit; in a narrower box it shrinks by a whole factor (`shrink`), each block keeping the dot farthest in color from Back, so frames and edges hold while 12 px text stops reading from a factor of 2: give a diagram its width, or scroll it. Cells are kept per factor. A source Pele rejects shows `feedback.Alert` with Pele's message after its line and column; nothing panics on a diagram's text. Its log holds byte counts, sizes and Pele's code, line and column, never the source.
- Files under 500 lines. Comments: one line, ten words at most, only when needed. No dead code, no `TODO(mygo 1.0)`, no old and new form side by side, no versioned APIs.

## Gallery entry

Each component adds one `Entry` in `gallery/demos_<category>.go`: ID, Name, Zh, Category, Summary, Demo. The demo reports every event through `log`. The code panel shows the demo function's own source. An exported `…Base` (like `input.SlideBase`) is an undrawn behavior other packages draw on; it needs no demo of its own.

## Tests

- Before reporting done, per package: `go vet`, `go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.15 vet ./<package>` (it covers the folders below too), the `silent` linter, the test that gallery, docs and examples chain no `OnClick`, `OnHover` or `OnPress` on a library element, and `go test` with `-run` or `-timeout 60m`; then look at pictures from before and after. Every UI test ends with `Untracked`, `OwnedWrites`, `StaticEffects` and `StoreWrites` empty.
- Output with `[no tests to run]` is a failure, though Go exits 0: run one package a call. A table test with `t.Run` counts the cases that ran and fails at zero.
- Every value-bound component has a test that edits as a user and asserts the caller's `OnChange`, and one that sets the signal from outside and asserts the new look.
- `tt.Click(label)` refuses a label whose center reaches another control, as a veil over it or a list row inside a labeled list: click those by position with `find` and `tt.ClickAt`. On a disabled control it returns nil and does nothing: assert the value.
- Behavior tests drive `ui.Tester` and assert values. Its clock starts at `TesterOptions.Now` and moves 16 ms with every step; wait with `Advance`; `NextTimer` and `FrameRequested` tell the next repaint. After setting a signal, call `tt.Frame()`. The Tester's clock never steps back: test that on `pixel`'s step funcs. `Tester.Focused(label)` is also true when the focusable element around it holds the focus.
- `gallery` checks every entry under every palette: only palette colors, whole dots. Demos that call `pixel.Scope`, and the home and entry pages, may show other palettes. `PIXEL_SHOTS=<dir> go test ./gallery -run TestInvariants` writes PNGs for visual review.
- `gallery` also sweeps all demos: keys, typing, clicks and the wheel as a veil falls log nothing; every Tab stop has a name; every gallery word has glyphs; the README's counts match the registry.
- Web: `npm install && npm test` in `web/` builds `web/dist` and runs Playwright on a local server; `BASE_URL=<url> npx playwright test` checks a deployed site. Tests read `window.__8bit` (`ready`, `stats()`, `texts()`, `page()`, `find(label)`, `log`). Every page must end without console or page errors; a test that expects some says so in an annotation. The budget test logs first frame, p50 and p95 (Go's share plus the canvas blit) and the wasm's brotli bytes, and holds them to PRD §6.

## Deploy

- `npm run deploy` in `web/` (clean tree only) ships in two steps, because a rollout serves old and new versions side by side for a while. Step one promotes the live `index.html` with the new files beside the live ones; step two uploads the new page with both file sets, runs Playwright on its preview URL, promotes it, and runs Playwright on https://8bitmygoui.zhangyanghaha0407.workers.dev. A page from either build then finds its files on either version.
- Rollback: `npx wrangler rollback <version-id>` in `web/`; `npx wrangler deployments list` shows versions.
- Scripts and wasm sit under `a/`, named by content hash, and `_headers` makes them immutable; `index.html` revalidates. Never cache a path whose content can change.
- Workers serve no file over 25 MiB, so `build.sh` cuts the wasm into 20 MiB parts and the page joins them, checking the byte count; the budget test holds each part to the limit.

## Review

Each TASKS.md item is reviewed in the Herdr pane `mygo-reviewer` (Codex, read-only). At most three rounds. The reviewer reports defects against PRD and this file, ends with `VERDICT: PASS` or `VERDICT: FAIL`, and does not reject work for missing enhancements. After a third FAIL the item is marked `[!]` in TASKS.md with what is unsolved, committed and pushed, and the next one starts.

## Secrets

Tokens (GitHub, Cloudflare) live only in the environment. Never write one to a file, a commit or a log.
