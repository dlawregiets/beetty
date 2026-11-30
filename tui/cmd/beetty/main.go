// Command beetty is the terminal client for Beetty.
//
//	go install github.com/dlawregiets/beetty/tui/cmd/beetty@latest
//
// It reads the same config.json format as the graphical clients, by default
// from the settings directory:
//
//	~/.config/beetty/config.json (or $XDG_CONFIG_HOME/beetty/config.json)
//
// A config left at the old location, ~/.local/share/beetty/config.json, is
// copied there on first start. A version-1 config (one broker) is rewritten
// for multiple brokers on start, keeping the original as config.v1.json.
//
// With --server it runs an embedded MQTT broker configured from server.json in
// the same directory (or ./server.json when only that exists) and, unless
// --no-tui is passed, opens the TUI against that broker.
package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"strings"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gen2brain/beeep"

	"github.com/dlawregiets/beetty/tui/internal/config"
	"github.com/dlawregiets/beetty/tui/internal/mqtt"
	"github.com/dlawregiets/beetty/tui/internal/server"
	"github.com/dlawregiets/beetty/tui/internal/ui"
)

func main() {
	beeep.AppName = "beetty"
	configPath := flag.String("config", config.DefaultPath(), "path to config.json (same format as the Flutter client)")
	runServer := flag.Bool("server", false, "run the embedded MQTT broker")
	serverConfig := flag.String("server-config", "", "path to server.json (with --server; default "+server.DefaultPath()+", or ./server.json when only that exists)")
	noTUI := flag.Bool("no-tui", false, "with --server, run the broker without the TUI")
	showVersion := flag.Bool("version", false, "print the version and exit")
	showLicenses := flag.Bool("licenses", false, "print the licenses of beetty and the code it includes, and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("beetty", ui.Version)
		return
	}
	if *showLicenses {
		printLicenses(os.Stdout)
		return
	}

	explicit := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { explicit[f.Name] = true })
	if !explicit["config"] {
		// Older versions kept config.json under ~/.local/share/beetty.
		if from, moved, err := config.MigrateLegacy(); err != nil {
			fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		} else if moved {
			fmt.Fprintf(os.Stderr, "beetty: copied %s to %s (the old file is left in place)\n", from, *configPath)
		}
	}
	// Version-1 configs had one broker; rewrite them for multiple brokers.
	if backup, migrated, err := config.MigrateFile(*configPath); err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
	} else if migrated {
		fmt.Fprintf(os.Stderr, "beetty: migrated %s to multiple brokers (backup: %s)\n", *configPath, backup)
	}
	if *serverConfig == "" {
		*serverConfig = server.ResolvePath()
	}
	if *runServer {
		os.Exit(runServerMode(*serverConfig, *configPath, *noTUI))
	}

	os.Exit(runTUI(*configPath))
}

// runServerMode starts the embedded broker. Unless noTUI is set it then opens
// the TUI connected to that broker, using the client config's topics when one
// exists.
func runServerMode(serverPath, clientPath string, noTUI bool) int {
	cfg, err := server.Load(serverPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n\nCopy server.example.json to %s and set credentials.\n", err, serverPath)
		return 1
	}
	// With the TUI running, capture broker logs for the logs screen instead of
	// letting them write over the alternate screen.
	var manager *server.Manager
	if noTUI {
		manager, err = server.NewManager(serverPath, cfg)
	} else {
		manager, err = server.NewManagerCapturing(serverPath, cfg, 500)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		return 1
	}
	defer manager.Close()

	addresses, _ := manager.Summary()

	if noTUI {
		_, users := manager.Summary()
		fmt.Fprintf(os.Stderr, "beetty broker %s listening on %s\n", ui.Version, strings.Join(addresses, ", "))
		fmt.Fprintf(os.Stderr, "users: %s\n", strings.Join(users, ", "))
		fmt.Fprintln(os.Stderr, "press ctrl-c to stop")
		waitForSignal()
		fmt.Fprintln(os.Stderr, "stopping")
		return 0
	}

	// Nothing is printed before the TUI starts: the broker status screen shows
	// the listeners, users and logs.

	base, err := loadOptionalClientConfig(clientPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		return 1
	}
	if base != nil {
		// Same rule as the standalone TUI: keep the persisted client id.
		if err := config.EnsureClientID(clientPath, base); err != nil {
			fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
			return 1
		}
	}
	dial, _ := manager.TCPAddress()
	client, err := server.ClientConfig(cfg, dial, base)
	if err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		return 1
	}
	return runTUIWith(client, manager)
}

// loadOptionalClientConfig returns nil when no client config exists, so the
// server can still run on its own defaults.
func loadOptionalClientConfig(path string) (*config.Config, error) {
	cfg, err := config.Load(path)
	if errors.Is(err, fs.ErrNotExist) || os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func waitForSignal() {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
}

// runTUI loads the client config and runs the feed, opening the configuration
// screen when no usable config exists.
func runTUI(path string) int {
	cfg, err := config.Load(path)
	needsSetup := false
	if err != nil || cfg.Validate() != nil {
		if err != nil {
			fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "beetty: %v\n", cfg.Validate())
		}
		fmt.Fprintln(os.Stderr, "beetty: opening the configuration screen")
		cfg = config.Default()
		needsSetup = true
	}
	if !needsSetup {
		// Keep the persisted client id: brokers reject an empty one for a
		// persistent session, and own-message suppression needs it stable.
		if err := config.EnsureClientID(path, &cfg); err != nil {
			fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
			return 1
		}
	}

	events, states, brokers := newBrokers()
	// Every connection is replaced when the setup screen saves.
	defer brokers.Close()

	apply := func(next config.Config) error {
		// Check the brokers before saving, so a config that cannot connect
		// is never written.
		if err := mqtt.Validate(next); err != nil {
			return err
		}
		if err := config.Save(path, next); err != nil {
			return err
		}
		return brokers.Apply(next)
	}

	model := ui.New(cfg, nil)
	model.Events = events
	model.States = states
	model.ConfigPath = path
	model.OnApply = apply
	model.Publish = brokers.Publish
	model.Notify = desktopNotify

	if needsSetup {
		model.OpenSetup()
	} else {
		if err := brokers.Apply(cfg); err != nil {
			// Open setup so the broker can be fixed instead of exiting.
			fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
			model.OpenSetupWithError(err.Error())
		}
	}

	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		return 1
	}
	return 0
}

func runTUIWith(cfg config.Config, broker ui.BrokerBridge) int {
	events, states, brokers := newBrokers()
	defer brokers.Close()
	if err := brokers.Apply(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		return 1
	}

	model := ui.New(cfg, nil)
	model.Events = events
	model.States = states
	model.Broker = broker
	model.Publish = brokers.Publish
	model.Notify = desktopNotify

	program := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "beetty: %v\n", err)
		return 1
	}
	return 0
}

//go:embed icon.png
var notifyIcon []byte

// desktopNotify shows a message as a desktop notification. Failures are
// ignored: the message is already in the feed and the bell already rang.
func desktopNotify(title, body string) {
	_ = beeep.Notify(title, body, notifyIcon)
}

// newBrokers returns the MQTT connection manager (one connection per broker
// with topics) and the channels feeding its events and per-broker states to
// the model.
func newBrokers() (<-chan mqtt.Event, <-chan ui.StateMsg, *mqtt.Manager) {
	events := make(chan mqtt.Event, 64)
	// The relay never drops a broker's latest state, however busy the UI is.
	report, states := ui.NewStateRelay()
	manager := mqtt.NewManager(func(event mqtt.Event) { events <- event }, report)
	return events, states, manager
}
