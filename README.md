# asobi-cli

Command-line tool for building multiplayer games on [Asobi](https://github.com/widgrensit/asobi).

Asobi Cloud, the hosted service, closed on 2026-11-30. Asobi carries on as
open source: build and run your game locally with `asobi dev`, and run it in
production yourself with the [self-hosting guide](https://asobi.dev/docs/self-host).
The commands that talked to the hosted service (`login`, `create`, `deploy`,
`envs`, `logs` and the rest) now print that notice and exit. Former customers
can ask for an export of their data at hello@asobi.dev.

## Install

**Linux / macOS:**

```bash
curl -fsSL https://raw.githubusercontent.com/widgrensit/asobi-cli/main/install.sh | sh
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/widgrensit/asobi-cli/main/install.ps1 | iex
```

Or with a package manager:

```powershell
winget install widgrensit.asobi
# or
scoop bucket add asobi https://github.com/widgrensit/scoop-bucket
scoop install asobi
```

The scripts download the latest release binary for your OS and architecture
(amd64 and arm64), verify its checksum, and install it to `~/.local/bin` on
Linux/macOS or `%LOCALAPPDATA%\asobi\bin` on Windows (override with
`ASOBI_INSTALL_DIR`). Pin a version with `ASOBI_VERSION=v0.1.0`.

Verify the install:

```bash
asobi version
```

**From source (requires Go 1.26+):**

```bash
git clone https://github.com/widgrensit/asobi-cli
cd asobi-cli
go build -o bin/asobi ./cmd/asobi
ln -s $(pwd)/bin/asobi ~/bin/asobi
```

## Quick start

```bash
asobi init mygame      # scaffold lua/match.lua + README.md
cd mygame
asobi dev              # run it locally on :8084 (Docker, no login)
```

Pick a genre starter instead of the plain scaffold - each writes a runnable
`lua/match.lua` shaped for that style of game:

```bash
asobi init mygame --template arena       # real-time movement + combat
asobi init mygame --template chat        # a real-time chat room
asobi init mygame --template turn-based  # server-enforced turn order
asobi init mygame --template world       # a persistent shared world
```

To see a full client + backend project instead, use a demo template
(`defold`, `godot`, `unity`, or `backend`) - these fetch a pinned repo:

```bash
asobi init mygame --template defold
```

## Commands

| Command | Description |
|---|---|
| `asobi init [dir]` | Scaffold a minimal working starter Lua game |
| `asobi init [dir] --template <name>` | Scaffold a genre starter (`arena`, `chat`, `turn-based`, `world`) or fetch a full demo (`defold`, `godot`, `unity`, `backend`) |
| `asobi dev [--port N] [--dir <lua>]` | Run a local backend for your Lua game (Docker) |
| `asobi health` | Check the health of the engine at the configured URL |
| `asobi config set <k> <v>` | Set config (`url`, `api_key`) |
| `asobi config show` | Show current config |
| `asobi logout` | Remove credentials stored by an earlier `asobi login` |
| `asobi upgrade` | Update asobi to the latest release |
| `asobi version` | Show version, commit and build date |

Point `asobi health` at your own engine:

```bash
asobi config set url https://your-engine.example.com
asobi health
```

## Configuration

| File | Purpose |
|---|---|
| `~/.asobi/config.json` | Engine URL and API key |
| `~/.asobi/credentials.json` | Left by `asobi login` against the hosted service; `asobi logout` removes it |

TLS is always required for non-localhost URLs; there is no `--insecure` flag.

## License

[Apache-2.0](LICENSE)
