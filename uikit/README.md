# uikit

Retained-mode MyGo primitives using the pure-Go design system in
`github.com/hehehai/actnowkit/theme`. This is an independent Go module;
users of the core module do not pull in MyGo.

## Integration

In the app's `go.mod`, require `github.com/hehehai/actnowkit v0.26.0` and
`github.com/hehehai/actnowkit/uikit` at the version you are adopting. Add:

```go
require github.com/egoist/mygo v1.0.0-beta.9

replace github.com/egoist/mygo => github.com/hehehai/mygo v1.0.0-beta.9-actnow.7
```

Go only applies replacements from the main module or workspace, not from
its dependencies. No local checkout of the core is required.

During window setup (or in an event handler after a palette change):

```go
light := theme.TokensFor(themeID, accent, false)
dark := theme.TokensFor(themeID, accent, true)
uikit.BindTheme(ui.Current(), &light, &dark, uikit.WithScale(scale))
```

For a fixed appearance, call `ui.Current().SetTheme(uikit.StyleTheme(&dark))`
instead. `StyleTheme` and `ApplyTheme` bind a token snapshot to the resulting
`*ui.Theme`; `TokOf` reads it without subscribing. Install a new theme pointer
on updates. Use `Tokens` within reactive color bindings when the color must
update, and `Theme`, `TokOf` and `Preferences` for deliberate snapshots. Native
widgets and styles built on `style.Palette` follow MyGo's window theme.
`NewLightDark` / `SetLightDark` are optional handles for distinct custom roles
that must update without subscriptions. Allocate them once, not per widget or
per theme change; MyGo limits their number process-wide. Replace the window
theme after updating pairs to trigger repaint.

| Package | Purpose |
| --- | --- |
| `uikit` | Color conversions, window theme installation, scale and context helpers |
| `uikit/rx` | Signal initialization, safe writes, watching and visibility-gated updates |
| `uikit/markdown` | CommonMark parsing with table, task list and strike extensions; retained rendering |
| `uikit/form` | Settings layout, standard 4×2 theme previews and accent selection |
| `uikit/widgets` | Shared dialog, backdrop, notice, slider, tooltip and icon controls |

Keep settings signals in the app's owning view. Supply localized strings or
translation callbacks to components, and keep business-specific previews in
the app's theme preview callback. `markdown` does not execute HTML or load
images. If you supply `OnLink`, the app is responsible for validating and
routing the destination.
