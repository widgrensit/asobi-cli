package main

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/widgrensit/asobi-cli/internal/auth"
	"github.com/widgrensit/asobi-cli/internal/client"
	"github.com/widgrensit/asobi-cli/internal/config"
	"github.com/widgrensit/asobi-cli/internal/dev"
	"github.com/widgrensit/asobi-cli/internal/scaffold"
	"github.com/widgrensit/asobi-cli/internal/template"
	"github.com/widgrensit/asobi-cli/internal/update"
)

const selfHostURL = "https://asobi.dev/docs/self-host"

// cloudCommands talked to Asobi Cloud, the hosted service, which closed on
// 2026-11-30. They stay recognised so a script or a habit gets the reason
// instead of "Unknown command".
var cloudCommands = []string{
	"login", "whoami", "games", "use", "create", "deploy", "stop", "start",
	"resize", "retention", "delete", "envs", "destroy", "env", "logs",
}

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		exit(1)
	}

	if slices.Contains(cloudCommands, os.Args[1]) {
		cloudClosed(os.Stderr)
		exit(1)
	}

	switch os.Args[1] {
	case "logout":
		cmdLogout()
	case "init":
		cmdInit()
	case "dev":
		cmdDev()
	case "health":
		cmdHealth()
	case "config":
		cmdConfig()
	case "upgrade":
		cmdUpgrade()
	case "version", "--version", "-v":
		cmdVersion()
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", os.Args[1])
		usage()
		exit(1)
	}

	notifyUpdate()
}

func usage() {
	fmt.Println(`asobi - Asobi game backend CLI

Usage:
  asobi init [dir]             Scaffold a starter Lua game
  asobi init [dir] --template <name>
                              Scaffold a runnable project. Genre starter:
                              arena|chat|turn-based|world (server Lua), or a full
                              demo: defold|godot|unity (client) / backend (server)
  asobi dev [--port N] [--dir <lua>]
                              Run a local backend for your Lua game (Docker)
  asobi health                 Check the health of the engine at the configured URL
  asobi config set <k> <v>     Set config (url, api_key)
  asobi config show            Show current config
  asobi logout                 Remove credentials stored by an earlier asobi login
  asobi upgrade                Update asobi to the latest release
  asobi version                Show version, commit, and build date
  asobi help                   Show this help

Asobi Cloud, the hosted service, closed on 2026-11-30. Run asobi yourself:
  ` + selfHostURL)
}

func cloudClosed(w io.Writer) {
	fmt.Fprintf(w, `asobi %s talked to Asobi Cloud, the hosted service, which closed on 2026-11-30.

Asobi itself carries on as open source. To run your game:
  locally:      asobi dev
  self-hosted:  %s

Former customers can still ask for an export of their data at hello@asobi.dev.
`, os.Args[1], selfHostURL)
}

// --- Version ---

func cmdVersion() {
	fmt.Printf("asobi %s\n", version)
	fmt.Printf("  commit: %s\n", commit)
	fmt.Printf("  built:  %s\n", date)
}

func cmdUpgrade() {
	if err := update.SelfUpgrade(version, os.Stdout); err != nil {
		fatal("%v", err)
	}
}

// --- Logout ---

// Logout stays so credentials left by asobi login against the closed hosted
// service can still be removed.
func cmdLogout() {
	if err := auth.DeleteCredentials(); err != nil {
		fatal("logout: %v", err)
	}
	if err := auth.RemoveLegacyCredentials(); err != nil {
		fmt.Fprintf(os.Stderr, "warning: %v\n", err)
	}
	fmt.Println("Logged out. Credentials removed.")
}

// --- Health ---

func cmdHealth() {
	cfg, err := config.Load()
	if err != nil {
		fatal("load config: %v", err)
	}
	url := cfg.URL

	c := client.New(&config.Config{URL: url})
	result, err := c.Health()
	if err != nil {
		fatal("health check failed for %s: %v", url, err)
	}

	status, _ := result["status"].(string)
	if isHealthy(status) {
		fmt.Printf("Engine at %s is healthy.\n", url)
	} else {
		fmt.Printf("Engine at %s returned: %v\n", url, result)
	}
}

func isHealthy(status string) bool {
	return status == "ok" || status == "healthy"
}

// --- Config ---

func cmdConfig() {
	if len(os.Args) < 3 {
		fmt.Println("Usage: asobi config <set|show>")
		exit(1)
	}

	switch os.Args[2] {
	case "show":
		cfg, err := config.Load()
		if err != nil {
			fatal("load config: %v", err)
		}
		fmt.Printf("Engine URL: %s\n", cfg.URL)
		if cfg.APIKey != "" {
			fmt.Printf("API Key:    %s...%s\n", cfg.APIKey[:10], cfg.APIKey[len(cfg.APIKey)-4:])
		} else {
			fmt.Println("API Key:    (not set)")
		}

	case "set":
		if len(os.Args) < 5 {
			fmt.Println("Usage: asobi config set <key> <value>")
			fmt.Println("Keys: url, api_key")
			exit(1)
		}
		key, value := os.Args[3], os.Args[4]
		cfg, err := config.Load()
		if err != nil {
			fatal("load config: %v", err)
		}
		switch key {
		case "url":
			if err := config.RequireSecureURL(value); err != nil {
				fatal("%v", err)
			}
			cfg.URL = value
		case "api_key":
			cfg.APIKey = value
		default:
			fatal("unknown config key: %s (valid: url, api_key)", key)
		}
		if err := config.Save(cfg); err != nil {
			fatal("save config: %v", err)
		}
		fmt.Printf("Set %s.\n", key)

	default:
		fmt.Println("Usage: asobi config <set|show>")
		exit(1)
	}
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", args...)
	exit(1)
}

// exit is the single process-exit chokepoint. It surfaces the update notice
// before terminating, so a failing command (which reaches os.Exit via fatal,
// bypassing any deferred main-level notice) still nudges the user to upgrade.
func exit(code int) {
	notifyUpdate()
	os.Exit(code)
}

func notifyUpdate() { notifyUpdateTo(os.Stderr) }

func notifyUpdateTo(w io.Writer) {
	if len(os.Args) > 1 {
		update.Notify(version, os.Args[1], w)
	}
}

// --- Init ---

func cmdInit() {
	args := os.Args[2:]
	tmpl, args := extractFlag(args, "--template")

	dir := "."
	for _, a := range args {
		if !strings.HasPrefix(a, "--") {
			dir = a
			break
		}
	}
	if dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fatal("create %s: %v", dir, err)
		}
	}

	// A genre name scaffolds server Lua locally; an engine name fetches a full
	// demo repo. Everything else is an error listing both.
	if tmpl != "" && !scaffold.IsGenre(tmpl) {
		if _, ok := template.Get(tmpl); ok {
			initFromTemplate(tmpl, dir)
			return
		}
		fatal("unknown template %q; genre starters: %s; full demos: %s",
			tmpl, strings.Join(scaffold.Genres(), ", "), strings.Join(template.Names(), ", "))
	}

	created, err := scaffold.Init(dir, tmpl)
	if err != nil {
		fatal("init: %v", err)
	}

	if tmpl == "" {
		fmt.Printf("Scaffolded a starter Asobi game in %s\n", dir)
	} else {
		fmt.Printf("Scaffolded a %s starter in %s\n", tmpl, dir)
	}
	for _, f := range created {
		fmt.Printf("  created %s\n", f)
	}
	fmt.Println("\nNext steps:")
	n := 1
	step := func(s string) { fmt.Printf("  %d. %s\n", n, s); n++ }
	if dir != "." {
		step("cd " + dir)
	}
	step("asobi dev              (run it locally on http://localhost:8084 - Docker, no login)")
	step("Run it in production:  " + selfHostURL)
	step("Connect a client - Defold quickstart: https://github.com/widgrensit/asobi-defold")
}

func initFromTemplate(engine, dir string) {
	t, _ := template.Get(engine)
	fmt.Printf("Fetching the %s template into %s ...\n", t.Name, dir)
	created, err := template.Fetch(engine, dir)
	if err != nil {
		fatal("init: %v", err)
	}
	fmt.Printf("Scaffolded the %s game template in %s\n", t.Name, dir)
	for _, f := range created {
		fmt.Printf("  created %s\n", f)
	}
	fmt.Println("\nNext steps:")
	n := 1
	step := func(s string) { fmt.Printf("  %d. %s\n", n, s); n++ }
	if dir != "." {
		step("cd " + dir)
	}
	if engine == "backend" {
		step("docker compose up -d   (asobi_lua image + Postgres on :8084)")
		step("Open README.md - it covers running it with Docker Compose and adding modes in lua/config.lua.")
	} else {
		step("Open README.md - it walks through starting the backend and opening the project in " + t.Name + ".")
	}
}

func cmdDev() {
	args := os.Args[2:]
	portStr, args := extractFlag(args, "--port")
	luaDir, _ := extractFlag(args, "--dir")

	port := 8084
	if portStr != "" {
		n, err := strconv.Atoi(portStr)
		if err != nil || n < 1 || n > 65535 {
			fatal("--port must be a number 1-65535, got %q", portStr)
		}
		port = n
	}

	root, err := os.Getwd()
	if err != nil {
		fatal("dev: %v", err)
	}
	if err := dev.Run(dev.Options{Root: root, LuaOverride: luaDir, Port: port}); err != nil {
		fatal("%v", err)
	}
}

// --- Game resolution helpers ---

// extractFlag pulls a "--name value" pair out of args, returning the value
// (empty if absent) and the remaining positional/other args.
func extractFlag(args []string, name string) (string, []string) {
	var val string
	rest := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == name {
			if i+1 < len(args) {
				val = args[i+1]
				i++
			}
			continue
		}
		rest = append(rest, args[i])
	}
	return val, rest
}
