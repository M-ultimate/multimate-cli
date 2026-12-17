// Command multimate is the M-Ultimate command-line client.
//
//	multimate login --server http://127.0.0.1:8080 --user ivan
//	multimate asset list [--kind server] [--q web]
//	multimate asset inspect <id>
//	multimate agent list
//	multimate agent revoke <id> --reason "..."
//	multimate enroll-token create --component agent
//	multimate topology
//	multimate audit search [--action enrollment.]
//	multimate audit verify
//	multimate logout
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/M-ultimate/multimate-cli/internal/api"
)

var version = "0.1.0-dev"

type session struct {
	Server    string `json:"server"`
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

func sessionPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "multimate", "session.json")
}

func loadSession() (*session, error) {
	b, err := os.ReadFile(sessionPath())
	if err != nil {
		return nil, errors.New("not logged in: run `multimate login` first")
	}
	var s session
	if err := json.Unmarshal(b, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func saveSession(s *session) error {
	p := sessionPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(p, b, 0o600)
}

func client() (*api.Client, error) {
	s, err := loadSession()
	if err != nil {
		return nil, err
	}
	return api.New(s.Server, s.Token), nil
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return // the flag package already printed the subcommand help
		}
		fmt.Fprintln(os.Stderr, "error:", err)
		var apiErr *api.Error
		if errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized {
			fmt.Fprintln(os.Stderr, "hint: run `multimate login` again")
		}
		os.Exit(1)
	}
}

const usageText = `M-Ultimate Eye of God command line

usage: multimate <command> [options]

  login                 open a session
  logout                close the session
  asset list|inspect    inventory
  agent list|revoke     enrolled agents and collectors
  enroll-token create   issue a one-time enrollment token
  topology              print the asset graph as edges
  audit search|verify   audit log
  version               print the version
  help, -h, --help      show this help

environment:
  MULTIMATE_SERVER      default server URL for login (http://127.0.0.1:8080)
  MULTIMATE_PASSWORD    password for login, instead of the prompt
`

func usage() error {
	return errors.New(usageText)
}

func run(args []string) error {
	if len(args) == 0 {
		return usage()
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "help", "-h", "--help":
		fmt.Print(usageText)
		return nil
	case "version":
		fmt.Println("multimate", version)
		return nil
	case "login":
		return login(rest)
	case "logout":
		return logout()
	case "asset", "node":
		return sub(rest, map[string]func([]string) error{"list": assetList, "inspect": assetInspect})
	case "agent":
		return sub(rest, map[string]func([]string) error{"list": agentList, "revoke": agentRevoke})
	case "enroll-token":
		return sub(rest, map[string]func([]string) error{"create": tokenCreate})
	case "topology":
		return topology()
	case "audit":
		return sub(rest, map[string]func([]string) error{"search": auditSearch, "verify": auditVerify})
	case "ha", "pam", "grc", "soar", "simulation":
		// Enterprise or later capabilities: fail clearly instead of "unknown command".
		return fmt.Errorf("MU-CAP-001: `%s` is not available in this edition/version", cmd)
	default:
		return usage()
	}
}

func sub(args []string, table map[string]func([]string) error) error {
	if len(args) == 0 {
		return usage()
	}
	f, ok := table[args[0]]
	if !ok {
		return usage()
	}
	return f(args[1:])
}

func login(args []string) error {
	fs := flag.NewFlagSet("login", flag.ContinueOnError)
	server := fs.String("server", envOr("MULTIMATE_SERVER", "http://127.0.0.1:8080"), "server URL")
	user := fs.String("user", os.Getenv("USER"), "username")
	if err := fs.Parse(args); err != nil {
		return err
	}
	password := os.Getenv("MULTIMATE_PASSWORD")
	if password == "" {
		fmt.Fprint(os.Stderr, "password: ")
		// Note: echoes on terminals; a no-echo prompt needs x/term (v0.2).
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return err
		}
		password = strings.TrimRight(line, "\r\n")
	}
	var out struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expires_at"`
	}
	c := api.New(strings.TrimRight(*server, "/"), "")
	if err := c.Do(http.MethodPost, "/v1/auth/login", nil, map[string]string{"username": *user, "password": password}, &out); err != nil {
		return err
	}
	if err := saveSession(&session{Server: c.BaseURL, Token: out.Token, ExpiresAt: out.ExpiresAt}); err != nil {
		return err
	}
	fmt.Println("logged in, session expires", out.ExpiresAt)
	return nil
}

func logout() error {
	c, err := client()
	if err != nil {
		return err
	}
	err = c.Do(http.MethodPost, "/v1/auth/logout", nil, nil, nil)
	_ = os.Remove(sessionPath())
	return err
}

func assetList(args []string) error {
	fs := flag.NewFlagSet("asset list", flag.ContinueOnError)
	kind := fs.String("kind", "", "filter by kind")
	q := fs.String("q", "", "search text")
	limit := fs.Int("limit", 50, "page size")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c, err := client()
	if err != nil {
		return err
	}
	v := url.Values{"limit": {fmt.Sprint(*limit)}}
	if *kind != "" {
		v.Set("kind", *kind)
	}
	if *q != "" {
		v.Set("q", *q)
	}
	var page api.Page[api.Asset]
	if err := c.Do(http.MethodGet, "/v1/assets", v, nil, &page); err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tKIND\tNAME\tLIFECYCLE\tSOURCE\tLAST SEEN")
	for _, a := range page.Items {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", a.ID, a.Kind, a.Name, a.Lifecycle, a.Source, ago(a.LastSeen))
	}
	return w.Flush()
}

func assetInspect(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: multimate asset inspect <asset-id>")
	}
	c, err := client()
	if err != nil {
		return err
	}
	var out map[string]any
	if err := c.Do(http.MethodGet, "/v1/assets/"+url.PathEscape(args[0]), nil, nil, &out); err != nil {
		return err
	}
	return printJSON(out)
}

func agentList(_ []string) error {
	c, err := client()
	if err != nil {
		return err
	}
	var page api.Page[api.Agent]
	if err := c.Do(http.MethodGet, "/v1/agents", nil, nil, &page); err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tKIND\tSTATUS\tVERSION\tLAST HEARTBEAT\tCERT EXPIRES")
	for _, a := range page.Items {
		ver, hb := "-", "never"
		if a.Version != nil {
			ver = *a.Version
		}
		if a.LastHeartbeat != nil {
			hb = ago(*a.LastHeartbeat)
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", a.ID, a.Kind, a.Status, ver, hb, a.CertNotAfter)
	}
	return w.Flush()
}

func agentRevoke(args []string) error {
	fs := flag.NewFlagSet("agent revoke", flag.ContinueOnError)
	reason := fs.String("reason", "", "why (required, audited)")
	if len(args) == 0 {
		return errors.New("usage: multimate agent revoke <agent-id> --reason \"...\"")
	}
	id := args[0]
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if len(strings.TrimSpace(*reason)) < 5 {
		return errors.New("--reason is required (at least 5 characters)")
	}
	c, err := client()
	if err != nil {
		return err
	}
	if err := c.Do(http.MethodPost, "/v1/agents/"+url.PathEscape(id)+"/revoke", nil, map[string]string{"reason": *reason}, nil); err != nil {
		return err
	}
	fmt.Println("revoked", id)
	return nil
}

func tokenCreate(args []string) error {
	fs := flag.NewFlagSet("enroll-token create", flag.ContinueOnError)
	component := fs.String("component", "agent", "agent or collector")
	ttl := fs.Int("ttl", 86400, "lifetime in seconds (300-86400)")
	caOut := fs.String("ca-out", "multimate-ca.pem", "where to write the CA certificate")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c, err := client()
	if err != nil {
		return err
	}
	var out struct {
		ID          string `json:"id"`
		Token       string `json:"token"`
		Fingerprint string `json:"ca_fingerprint_sha256"`
		CAPEM       string `json:"ca_certificate_pem"`
		ExpiresAt   string `json:"expires_at"`
	}
	if err := c.Do(http.MethodPost, "/v1/enrollment-tokens", nil, map[string]any{"component": *component, "ttl_seconds": *ttl}, &out); err != nil {
		return err
	}
	if err := os.WriteFile(*caOut, []byte(out.CAPEM), 0o644); err != nil {
		return err
	}
	fmt.Printf("token (shown once, expires %s):\n  %s\n\nCA written to %s, fingerprint:\n  %s\n\n", out.ExpiresAt, out.Token, *caOut, out.Fingerprint)
	fmt.Printf("on the machine:\n  MULTIMATE_ENROLL_TOKEN=<token> multimate-agent enroll --server <host> --ca-file %s --ca-fingerprint %s\n", filepath.Base(*caOut), out.Fingerprint)
	return nil
}

func topology() error {
	c, err := client()
	if err != nil {
		return err
	}
	var out struct {
		Nodes []api.Asset `json:"nodes"`
		Edges []struct {
			Src, Dst, Kind string
		} `json:"edges"`
	}
	if err := c.Do(http.MethodGet, "/v1/topology", nil, nil, &out); err != nil {
		return err
	}
	names := map[string]string{}
	for _, n := range out.Nodes {
		names[n.ID] = n.Name
	}
	fmt.Printf("%d nodes, %d edges\n", len(out.Nodes), len(out.Edges))
	for _, e := range out.Edges {
		fmt.Printf("  %s --%s--> %s\n", names[e.Src], e.Kind, names[e.Dst])
	}
	return nil
}

func auditSearch(args []string) error {
	fs := flag.NewFlagSet("audit search", flag.ContinueOnError)
	action := fs.String("action", "", "action prefix, e.g. enrollment.")
	actor := fs.String("actor", "", "exact actor, e.g. user:<id>")
	limit := fs.Int("limit", 50, "page size")
	if err := fs.Parse(args); err != nil {
		return err
	}
	c, err := client()
	if err != nil {
		return err
	}
	v := url.Values{"limit": {fmt.Sprint(*limit)}}
	if *action != "" {
		v.Set("action", *action)
	}
	if *actor != "" {
		v.Set("actor", *actor)
	}
	var page api.Page[api.AuditEntry]
	if err := c.Do(http.MethodGet, "/v1/audit", v, nil, &page); err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 2, 2, ' ', 0)
	fmt.Fprintln(w, "SEQ\tTIME\tOUTCOME\tACTION\tACTOR\tTARGET")
	for _, e := range page.Items {
		t := "-"
		if e.Target != nil {
			t = *e.Target
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\t%s\n", e.Seq, e.TS, e.Outcome, e.Action, e.Actor, t)
	}
	return w.Flush()
}

func auditVerify(_ []string) error {
	c, err := client()
	if err != nil {
		return err
	}
	var out struct {
		Valid           bool   `json:"valid"`
		Checked         int64  `json:"checked"`
		FirstInvalidSeq *int64 `json:"first_invalid_seq"`
		HeadHash        string `json:"head_hash"`
	}
	if err := c.Do(http.MethodPost, "/v1/audit/verify", nil, nil, &out); err != nil {
		return err
	}
	if !out.Valid {
		return fmt.Errorf("MU-AUD-001: audit chain broken at entry %d", *out.FirstInvalidSeq)
	}
	fmt.Printf("audit chain valid: %d entries, head %s\n", out.Checked, out.HeadHash)
	return nil
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func ago(ts string) string {
	t, err := time.Parse(time.RFC3339, ts)
	if err != nil {
		return ts
	}
	d := time.Since(t).Round(time.Second)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds ago", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	default:
		return t.Local().Format("2006-01-02 15:04")
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
