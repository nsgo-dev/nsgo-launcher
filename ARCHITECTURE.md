# NSGo Launcher architecture

NSGo Launcher is one desktop program: an importable package holds the state, the views and the calls to outside tools, and a thin command line wires it to project creation and opens the window.

## Code map

| Path | Responsibility |
| --- | --- |
| `main.go`, `nsgo.yaml`, `assets/` | The packaged app: entry point, build settings and icon |
| `internal/cli` | Command-line flags and the hooks that create projects |
| `pkg/launcher` | State, views, configuration, plugins and the default hooks that run tools |
| `pkg/launcher/launcherassets` | Embedded covers and Kiln example scenes, with their credits |
| `internal/gotoolchain` | Finding Go when a desktop session gives the app a minimal `PATH` |
| `internal/toolexec` | Starting commands without console windows on Windows |
| `internal/atomicfile` | Durable writes of the files the launcher keeps |
| `internal/formattest`, `internal/loaderrtest` | Test helpers for the YAML formats and their errors |
| `docs/public` | User guide, file formats and the plugin manifest's schema |

## Boundaries

- The launcher depends on `nsgo-game`, never the reverse, so it can serve every NSGo project. It imports only that module's public packages, and reaches everything else, such as templates, the editor and releases, through the `game` CLI.
- `game new` owns the game templates and `nsgo init` the app templates. The catalog here adds only their presentation; a test keeps the game list equal to the one in the required `nsgo-game` version.
- `Launcher` owns all state behind one lock, and views only read snapshots and call its methods. Processes, network and files outside its own configuration go through `Hooks`, so tests and embedders can replace them.
- Hooks that may take long run off the UI thread when `AsyncHooks` is set; tests leave it off to stay deterministic.
- The launcher draws its own title bar, and the system keeps the window controls. Whatever sits at the window's top edge must stay clear of the area `desktop.TitleBar` reports.
- `pkg/launcher` compiles for the web without the desktop hooks; code that starts processes stays behind build tags.

## Core flows

**Creating a project.** The dialog's request goes to the `CreateProject` hook. A game is written by `game new`, an app by `nsgo init` of the selected engine, so its template matches the NSGo it requires; `internal/cli` then applies the dialog's settings. A template that cannot be written is an error, never replaced by another. The project joins the workspace only once it is on disk, and an app's `go mod tidy` then runs as a separate step whose failure keeps the app.

**Finding the `game` CLI.** A project's own pinned tool wins over one on `PATH`, so a project is never edited or released with another version than it declares; `go run` is the last resort because it compiles first.

## Data and state

- `launcher.yaml` in the user's configuration directory holds preferences and the project list. It stays under `nsgo-game/`, where the launcher kept it while it lived in that repository, so existing users keep their projects.
- Caches live under `nsgo-launcher/` in the user's cache directory and can be deleted at any time.
- Installed community games are recorded beside the games themselves, under the games folder.
- The plugin manifest's schema is published at the `nsgo.games` address manifests already name.

## Verification

Tests drive every view headlessly and check each documented YAML example. `go tool nsgo test -target macos|windows|linux ./pkg/launcher` also takes screenshots, which need a person's review. Packaging, signing and updates need a real build.
