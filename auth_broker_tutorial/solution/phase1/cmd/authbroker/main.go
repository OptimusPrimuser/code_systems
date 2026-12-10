package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"example.com/auth-broker/pkg/broker"
	"example.com/auth-broker/pkg/provider"
	"example.com/auth-broker/pkg/provider/dcr"
	"example.com/auth-broker/pkg/provider/inmemory"
	"example.com/auth-broker/pkg/provider/keycloak"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printUsage()
		return nil
	}

	switch args[0] {
	case "provider":
		if len(args) < 2 || args[1] != "ping" {
			return fmt.Errorf("usage: authbroker provider ping [flags]")
		}
		return runProviderPing(args[2:])
	case "client":
		if len(args) < 2 {
			return fmt.Errorf("usage: authbroker client <create|get|update|delete|list> [flags]")
		}
		switch args[1] {
		case "create":
			return runClientCreate(args[2:])
		case "get":
			return runClientGet(args[2:])
		case "update":
			return runClientUpdate(args[2:])
		case "delete":
			return runClientDelete(args[2:])
		case "list":
			return runClientList(args[2:])
		default:
			return fmt.Errorf("unknown client subcommand %q", args[1])
		}
	default:
		return fmt.Errorf("unknown command %q (run --help)", args[0])
	}
}

type commonFlags struct {
	providerType string
	baseURL      string
	realm        string
	username     string
	password     string
	issuerURL    string
	iat          string
	stateFile    string
}

func registerCommonFlags(fs *flag.FlagSet, cf *commonFlags) {
	defaultState := filepath.Join(os.TempDir(), "authbroker-state.json")
	fs.StringVar(&cf.providerType, "provider", envOr("AUTHBROKER_PROVIDER", "keycloak"), "Provider type: keycloak, dcr, or inmemory")
	fs.StringVar(&cf.baseURL, "base-url", envOr("KEYCLOAK_URL", "http://127.0.0.1:8080"), "Keycloak base URL")
	fs.StringVar(&cf.realm, "realm", envOr("KEYCLOAK_REALM", "broker-demo"), "Keycloak realm")
	fs.StringVar(&cf.username, "username", envOr("KEYCLOAK_ADMIN", "admin"), "Keycloak admin username")
	fs.StringVar(&cf.password, "password", envOr("KEYCLOAK_ADMIN_PASSWORD", "admin"), "Keycloak admin password")
	fs.StringVar(&cf.issuerURL, "issuer-url", os.Getenv("OIDC_ISSUER_URL"), "OIDC/OAuth2 issuer URL for dcr provider")
	fs.StringVar(&cf.iat, "iat", os.Getenv("KEYCLOAK_IAT"), "Initial Access Token for dcr provider")
	fs.StringVar(&cf.stateFile, "state-file", envOr("AUTHBROKER_STATE_FILE", defaultState), "Path to local registration token state JSON")
}

func buildService(cf commonFlags) (*broker.Service, error) {
	reg := provider.NewRegistry()
	reg.Register("keycloak", keycloak.NewFromMap)
	reg.Register("dcr", dcr.NewFromMap)
	reg.Register("inmemory", func(map[string]string) (provider.Provider, error) {
		return inmemory.New(), nil
	})

	issuer := cf.issuerURL
	if issuer == "" && cf.providerType == "dcr" {
		issuer = strings.TrimRight(cf.baseURL, "/") + "/realms/" + cf.realm
	}

	p, err := reg.Build(cf.providerType, map[string]string{
		"baseURL":            cf.baseURL,
		"realm":              cf.realm,
		"username":           cf.username,
		"password":           cf.password,
		"issuerURL":          issuer,
		"initialAccessToken": cf.iat,
	})
	if err != nil {
		return nil, err
	}
	return broker.NewService(p, broker.NewStateStore(cf.stateFile))
}

func runProviderPing(args []string) error {
	fs := flag.NewFlagSet("provider ping", flag.ContinueOnError)
	var cf commonFlags
	registerCommonFlags(fs, &cf)
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := buildService(cf)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := svc.Ping(ctx); err != nil {
		return err
	}
	return printJSON(map[string]string{"status": "ok", "provider": cf.providerType})
}

func runClientCreate(args []string) error {
	fs := flag.NewFlagSet("client create", flag.ContinueOnError)
	var cf commonFlags
	var specFile string
	registerCommonFlags(fs, &cf)
	fs.StringVar(&specFile, "file", "", "Path to ClientSpec JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	spec, err := readSpecFile(specFile)
	if err != nil {
		return err
	}
	svc, err := buildService(cf)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rec, err := svc.Create(ctx, spec)
	if err != nil {
		return err
	}
	return printJSON(rec)
}

func runClientGet(args []string) error {
	fs := flag.NewFlagSet("client get", flag.ContinueOnError)
	var cf commonFlags
	var id string
	registerCommonFlags(fs, &cf)
	fs.StringVar(&id, "id", "", "Client ID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("--id is required")
	}
	svc, err := buildService(cf)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rec, err := svc.Get(ctx, id)
	if err != nil {
		return err
	}
	return printJSON(rec)
}

func runClientUpdate(args []string) error {
	fs := flag.NewFlagSet("client update", flag.ContinueOnError)
	var cf commonFlags
	var id, specFile string
	registerCommonFlags(fs, &cf)
	fs.StringVar(&id, "id", "", "Client ID")
	fs.StringVar(&specFile, "file", "", "Path to ClientSpec JSON file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("--id is required")
	}
	spec, err := readSpecFile(specFile)
	if err != nil {
		return err
	}
	svc, err := buildService(cf)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	rec, err := svc.Update(ctx, id, spec)
	if err != nil {
		return err
	}
	return printJSON(rec)
}

func runClientDelete(args []string) error {
	fs := flag.NewFlagSet("client delete", flag.ContinueOnError)
	var cf commonFlags
	var id string
	registerCommonFlags(fs, &cf)
	fs.StringVar(&id, "id", "", "Client ID")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if id == "" {
		return fmt.Errorf("--id is required")
	}
	svc, err := buildService(cf)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := svc.Delete(ctx, id); err != nil {
		return err
	}
	return printJSON(map[string]string{"deleted": id})
}

func runClientList(args []string) error {
	fs := flag.NewFlagSet("client list", flag.ContinueOnError)
	var cf commonFlags
	registerCommonFlags(fs, &cf)
	if err := fs.Parse(args); err != nil {
		return err
	}
	svc, err := buildService(cf)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	list, err := svc.List(ctx)
	if err != nil {
		return err
	}
	return printJSON(list)
}

func readSpecFile(path string) (broker.ClientSpec, error) {
	if path == "" {
		return broker.ClientSpec{}, fmt.Errorf("--file is required")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return broker.ClientSpec{}, err
	}
	var spec broker.ClientSpec
	if err := json.Unmarshal(raw, &spec); err != nil {
		return broker.ClientSpec{}, fmt.Errorf("parse spec JSON %s: %w", path, err)
	}
	return spec, nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func printUsage() {
	fmt.Println(`authbroker - Unified OAuth2, OIDC, and SAML 2.0 client registration CLI

Usage:
  authbroker provider ping [flags]
  authbroker client create --file spec.json [flags]
  authbroker client get --id <client-id> [flags]
  authbroker client update --id <client-id> --file spec.json [flags]
  authbroker client delete --id <client-id> [flags]
  authbroker client list [flags]

Common flags:
  --provider     keycloak | dcr | inmemory (default: keycloak)
  --base-url     Keycloak base URL (default: http://127.0.0.1:8080)
  --realm        Keycloak realm (default: broker-demo)
  --username     Keycloak admin username (default: admin)
  --password     Keycloak admin password (default: admin)
  --issuer-url   OIDC/OAuth2 issuer URL (for dcr)
  --iat          Initial Access Token (for dcr)
  --state-file   Local DCR token state file`)
}
