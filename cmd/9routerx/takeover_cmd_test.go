// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v2"

	"github.com/yanstd888/9routerx/internal/config"
	"github.com/yanstd888/9routerx/internal/service"
)

func TestMigrationConfirmation(t *testing.T) {
	for _, tc := range []struct {
		name, input         string
		yes, terminal, want bool
	}{
		{"accept", "y\n", false, true, true}, {"decline", "n\n", false, true, false}, {"default", "\n", false, true, false},
		{"pipe cannot approve", "y\n", false, false, false}, {"explicit yes", "", true, false, true}, {"EOF", "", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			p := migrationPrompts{yes: tc.yes, terminal: tc.terminal, in: bufio.NewReader(strings.NewReader(tc.input)), out: &out}
			err := p.confirm("stop?")
			if (err == nil) != tc.want {
				t.Fatal(err)
			}
			if !strings.Contains(out.String(), "stop?") {
				t.Fatal("action not reported")
			}
		})
	}
}
func TestMigrationCountsReadOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.sqlite")
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"providerConnections", "apiKeys"} {
		if _, err := conn.Exec(`CREATE TABLE "` + table + `" (id TEXT); INSERT INTO "` + table + `" VALUES ('fixture')`); err != nil {
			t.Fatal(err)
		}
	}
	conn.Close()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	printMigrationData(&out, path)
	for _, text := range []string{"providerConnections: 1", "apiKeys: 1"} {
		if !strings.Contains(out.String(), text) {
			t.Fatalf("missing %s: %s", text, &out)
		}
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Fatal("read-only summary modified database")
	}
}
func TestMissingMigrationDatabaseNotCreated(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.sqlite")
	var out bytes.Buffer
	printMigrationData(&out, path)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("created missing database")
	}
	if !strings.Contains(out.String(), "location checked:") {
		t.Fatal(out.String())
	}
}
func TestServiceConfigPersistsEffectiveLocations(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DATA_DIR", dir)
	t.Setenv("PORT", "20129")
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	c := cli.NewContext(&cli.App{}, set, nil)
	c.Context = context.Background()
	args, err := serviceArgs(c)
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(args, " ")
	for _, text := range []string{"--port=20129", "--data-dir=" + dir, "--db-path=" + filepath.Join(dir, "db", "data.sqlite")} {
		if !strings.Contains(joined, text) {
			t.Fatal(fmt.Sprint(args))
		}
	}
}

func TestInstallGatewayReportsHalfMigratedState(t *testing.T) {
	oldInstall, oldHealthy := takeoverInstallService, takeoverWaitHealthy
	t.Cleanup(func() { takeoverInstallService, takeoverWaitHealthy = oldInstall, oldHealthy })

	info := service.Info{
		Backend: service.BackendSystemdUser,
		Path:    "/home/user/.config/systemd/user/9routerx.service",
		Enabled: true,
		Active:  true,
	}
	takeoverInstallService = func([]string) (service.Info, error) { return info, nil }
	takeoverWaitHealthy = func(string) error { return errors.New("health check timed out") }

	t.Setenv("DATA_DIR", t.TempDir())
	t.Setenv("PORT", "20129")
	set := flag.NewFlagSet("test", flag.ContinueOnError)
	c := cli.NewContext(&cli.App{}, set, nil)
	c.Context = context.Background()
	var out bytes.Buffer
	p := migrationPrompts{yes: true, in: bufio.NewReader(strings.NewReader("")), out: &out}

	_, err := p.installGateway(c, &config.Config{Port: 20129}, "http://127.0.0.1:20129", []string{"systemd legacy-gateway.service"})
	if err == nil {
		t.Fatal("expected handoff error")
	}
	for _, want := range []string{"health check timed out", "take-over incomplete", info.Path, "legacy-gateway.service", "9routerx service uninstall"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q missing %q", err, want)
		}
	}
}
