# AURUM application source · v0.1.0-beta.15

Windows x64 application, editable UI, vendored dependencies and tests. See the [project introduction](../README.md), [German introduction](../docs/README.de.md), [user guide](../docs/GUIDE.en.md) and [release workflow](../docs/RELEASE_WORKFLOW.md).

Build commands are in [DEVELOPMENT.md](DEVELOPMENT.md). Regenerate ui.html with `python build_ui.py` and resources with `python resource.py`, then build Windows amd64. The public release is portable, uses the normal data folder and is built **without** `-X main.TestBuild=1`. Legacy installer sources are not shipped as an installer. Required dependency licences remain with the source.

The journal writes format 6 and reads 1–6; a first native format upgrade preserves the previous bytes in a migration snapshot. Existing amounts and prices remain unchanged. Entry and all reports use the bet date. See [compatibility](../docs/COMPATIBILITY.md) and [CSV support](../docs/CSV_IMPORT.md).

Focused coverage: `beta15_core_test.cjs`, `csv_import_test.cjs`, `beta15_browser_test.cjs`, `beta15_regression_browser_test.cjs`, `beta15_setup_browser_test.cjs`, `entry_workflow_browser_test.cjs`, `complete_backup_browser_test.cjs` and `internal/storage/beta15_test.go`. Browser tests simulate the native bridge. Cross-builds do not replace a real Windows/WebView2 launch or update/restart test.
