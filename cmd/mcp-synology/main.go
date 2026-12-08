// SPDX-License-Identifier: MIT
//
// mcp-synology is a Model Context Protocol server for Synology DSM 7.x.
//
// Subcommands:
//
//	mcp-synology                  — run the MCP server over stdio (default)
//	mcp-synology store-password   — read password from stdin, save to keyring
//	mcp-synology version          — print version and exit
//
// Security posture:
//   - Read-only by default; mutations require SYNOLOGY_ALLOW_WRITES=1.
//   - Outbound HTTP is host-locked to the configured DSM host.
//   - TLS verification is on by default; SYNOLOGY_INSECURE_SKIP_VERIFY=1
//     opts in for self-signed LAN certs only.
//   - Password is wrapped in a redacting secret.Secret. Raw value is
//     reached via secret.Reveal(), called only from the DSM login path.
//   - 2FA is supported via device-token persistence (0600 file in
//     SYNOLOGY_STATE_DIR / XDG_STATE_HOME/mcp-synology).
//   - Stdio transport; no inbound network surface.

package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bold-minds/mcp-synology/internal/config"
	"github.com/bold-minds/mcp-synology/internal/dsm"
	"github.com/bold-minds/mcp-synology/internal/secret"
	"github.com/bold-minds/mcp-synology/internal/tools"
)

var Version = "0.1.0"

func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)

	args := os.Args[1:]
	if len(args) > 0 {
		switch args[0] {
		case "store-password":
			if err := config.StorePasswordFromStdin(); err != nil {
				log.Printf("store-password: %v", dsm.Sanitize(err.Error()))
				os.Exit(1)
			}
			log.Printf("password stored in OS keyring")
			return
		case "version":
			fmt.Fprintln(os.Stderr, "mcp-synology", Version)
			return
		case "-h", "--help", "help":
			printUsage()
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown subcommand: %q\n", args[0])
			printUsage()
			os.Exit(2)
		}
	}

	if err := run(); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			log.Printf("mcp-synology shutting down: %v", err)
			return
		}
		log.Printf("fatal: %v", dsm.Sanitize(err.Error()))
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `mcp-synology — Synology DSM Model Context Protocol server

Usage:
  mcp-synology                 Run the MCP server on stdio (default)
  mcp-synology store-password  Read password from stdin and save to OS keyring
  mcp-synology version         Print version and exit

Required environment:
  SYNOLOGY_BASE_URL            e.g. https://nas.lan:5001
  SYNOLOGY_USERNAME            DSM account

Password resolution order:
  1. SYNOLOGY_PASSWORD         (environment variable)
  2. SYNOLOGY_PASSWORD_FILE    (file path)
  3. OS keyring                (service "mcp-synology", user = SYNOLOGY_USERNAME)

Optional environment:
  SYNOLOGY_OTP                 One-time code for first 2FA login
  SYNOLOGY_STATE_DIR           Device-token location (default: $XDG_STATE_HOME/mcp-synology)
  SYNOLOGY_INSECURE_SKIP_VERIFY=1   Accept self-signed certs (LAN only)
  SYNOLOGY_ALLOW_WRITES=1      Register mutation tools

Example:
  echo -n 'your-dsm-password' | SYNOLOGY_USERNAME=claude mcp-synology store-password`)
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	client, err := dsm.New(dsm.Options{
		BaseURL:            cfg.BaseURL,
		Username:           cfg.Username,
		Password:           secret.Reveal(cfg.Password),
		OTP:                cfg.OTP,
		StateDir:           cfg.StateDir,
		InsecureSkipVerify: cfg.InsecureSkipVerify,
		UserAgent:          "mcp-synology/" + Version,
	})
	if err != nil {
		return fmt.Errorf("build DSM client: %w", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	// Eager login: fail fast on bad creds rather than on first tool call.
	if err := client.Login(ctx); err != nil {
		return fmt.Errorf("DSM login: %w", err)
	}
	defer func() {
		if err := client.Logout(context.Background()); err != nil {
			log.Printf("logout: %v", dsm.Sanitize(err.Error()))
		}
	}()

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mcp-synology",
		Version: Version,
		Title:   "Synology DSM",
	}, nil)

	tools.Register(server, client, cfg.AllowWrites)

	log.Printf("mcp-synology %s starting on stdio (writes=%v)", Version, cfg.AllowWrites)
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		return fmt.Errorf("server run: %w", err)
	}
	return nil
}
