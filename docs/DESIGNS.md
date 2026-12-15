# AURUM designs · Beta 10

Classic retains the existing dark/gold presentation. Court supplies the navy/cyan
sports editorial look without any other product name. Two labelled circles beside
the wordmark select the design; arrows/Home/End move focus, Enter/Space selects.
Each design remembers its last accent. Existing accent settings remain available.

The full UI follows the design, including menus, dialog controls, calendar,
Player Props, ladders and Studio controls. Native Windows frame colours follow
on supported Windows versions; Windows high contrast takes precedence. Research
websites and existing PNG/PDF/Studio graphics keep their own presentation.

A successful preference save precedes a 360 ms View Transition snapshot
crossfade. Only composited opacity is animated; the shell does not slide or
blink. No disk request is awaited inside the snapshot callback. Reduced-motion,
hidden windows and runtimes without the API update directly. Skipped/failed
transitions retain the saved change and apply the UI once. Frame rate depends
on the device/runtime; actual Windows acceptance remains a manual step.

Optional `designTheme`/`designAccents` fields preserve journal schema 5. Old
journals keep Classic and their accent, with no startup rewrite. Unknown or
removed experimental designs fall back to Classic. Per-design accents are
included in normal JSON backups. No financial or betting records are migrated.

Dialog scroll tracks remain in the inner content panes. Headers/footers and
rounded shells do not scroll. Settings, Profit chart and Studio accept genuine
backdrop clicks through their existing close controls. Inside clicks, drags,
saves, exports, child dialogs and open selection/date/context popovers are guarded.
