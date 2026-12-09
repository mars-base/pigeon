// Command pigeon is a simple, local-first email client with a web UI, a REST
// API and an MCP server.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	iofs "io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/mars-base/pigeon/internal/api"
	"github.com/mars-base/pigeon/internal/mailer"
	"github.com/mars-base/pigeon/internal/mcpsrv"
	"github.com/mars-base/pigeon/internal/store"
	"github.com/mars-base/pigeon/internal/version"
	"github.com/mars-base/pigeon/web"
)

func main() {
	if len(os.Args) < 2 {
		serveCmd(nil)
		return
	}
	switch os.Args[1] {
	case "serve":
		serveCmd(os.Args[2:])
	case "mcp":
		mcpCmd(os.Args[2:])
	case "token":
		tokenCmd(os.Args[2:])
	case "account":
		accountCmd(os.Args[2:])
	case "digest":
		digestCmd(os.Args[2:])
	case "backup":
		backupCmd(os.Args[2:])
	case "restore":
		restoreCmd(os.Args[2:])
	case "version", "-v", "--version":
		fmt.Println("pigeon", version.Version)
	case "help", "-h", "--help":
		usage()
	default:
		if strings.HasPrefix(os.Args[1], "-") {
			serveCmd(os.Args[1:])
			return
		}
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Print(`pigeon — a simple, local-first email client

Usage:
  pigeon serve [--addr ADDR] [--data DIR] [--no-browser]   start the web UI, REST API and MCP endpoint
  pigeon mcp [--data DIR]                   run the MCP server over stdio (prefer the /mcp endpoint)
  pigeon digest [flags]                     print a mail summary from the local cache
  pigeon backup [--data DIR] [-o FILE | --to-dir DIR]  back up the database and secret key to a tar.gz archive
  pigeon restore [--data DIR] -f FILE       restore the database and secret key from a tar.gz archive
  pigeon token create|list|delete ...       manage API tokens
  pigeon account list|lock|unlock ...       inspect and lock mail accounts
  pigeon version

Environment:
  PIGEON_ADDR   listen address (default 127.0.0.1:8787)
  PIGEON_DATA   data directory (default ` + defaultDataDir() + `)
  PIGEON_DEBUG  set to enable debug logging
`)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func defaultDataDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ".pigeon"
	}
	return filepath.Join(home, ".pigeon")
}

func newLogger(w io.Writer) *slog.Logger {
	level := slog.LevelInfo
	if os.Getenv("PIGEON_DEBUG") != "" {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}

// openLogger logs to <dataDir>/logs/pigeon-YYYY-MM-DD.log only. Nothing goes to
// stderr: a double-clicked pigeon.exe has a console nobody is reading, and a
// terminal launch would interleave log lines with the command's own output.
// The returned closer is safe to call even when the log file could not be
// opened.
func openLogger(dataDir string) (*slog.Logger, func()) {
	logDir := filepath.Join(dataDir, "logs")
	lw, err := newDailyLogWriter(logDir)
	if err != nil {
		log := newLogger(io.Discard)
		log.Warn("could not open log directory, logging disabled", "dir", logDir, "error", err)
		return log, func() {}
	}
	return newLogger(lw), func() { _ = lw.Close() }
}

func fatal(msg string, args ...any) {
	slog.Error(msg, args...)
	messageBox("Pigeon", msg+": "+fmt.Sprint(args...))
	os.Exit(1)
}

func dataFlag(fs *flag.FlagSet) *string {
	return fs.String("data", envOr("PIGEON_DATA", defaultDataDir()), "data directory")
}

func openStore(dir string) *store.Store {
	st, err := store.Open(dir)
	if err != nil {
		fatal("open data directory", "dir", dir, "error", err)
	}
	return st
}

func serveCmd(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", envOr("PIGEON_ADDR", "127.0.0.1:8787"), "listen address")
	data := dataFlag(fs)
	webDir := fs.String("web", "", "serve the web UI from this directory with live reload (development)")
	noBrowser := fs.Bool("no-browser", false, "do not open a browser window on start")
	fs.Parse(args)

	// Before anything can print: a double-clicked exe owns a console window
	// that would otherwise sit on the desktop for the whole session.
	desktop := prepareDesktopLaunch()

	st := openStore(*data)
	defer st.Close()

	log, closeLog := openLogger(*data)
	defer closeLog()

	if token, created, err := st.EnsureInitialToken(); err != nil {
		log.Warn("could not create initial API token", "error", err)
	} else if created {
		log.Info("created initial API token (shown once, keep it safe)", "token", token)
	}

	var assets iofs.FS = web.FS
	if *webDir != "" {
		if _, err := os.Stat(filepath.Join(*webDir, "index.html")); err != nil {
			fatal("web directory must contain index.html", "dir", *webDir, "error", err)
		}
		assets = os.DirFS(*webDir)
	}

	m := mailer.New(st, log)
	apiSrv := api.New(st, m, log, version.Version, assets)
	if *webDir != "" {
		apiSrv.EnableDevReload()
		log.Info("serving web UI from disk with live reload", "dir", *webDir)
	}
	handler := apiSrv.Handler()
	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Listen up front so a port clash is reported before the browser opens on
	// a URL that nothing is serving.
	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Error("http server", "addr", *addr, "error", err)
		messageBox("Pigeon", "Could not start Pigeon on "+*addr+".\n\n"+
			err.Error()+"\n\n"+
			"Another copy may already be running.\n"+
			"Open "+urlFor(*addr)+" in your browser to use it.")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go runServerSync(ctx, st, m, log)

	url := urlFor(*addr)
	fmt.Println(url)
	go func() {
		log.Info("pigeon is listening", "url", url, "data", *data,
			"logs", filepath.Join(*data, "logs"), "version", version.Version)
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("http server", "error", err)
			stop()
		}
	}()

	if desktop && !*noBrowser {
		if err := openBrowser(url); err != nil {
			log.Warn("could not open a browser", "url", url, "error", err)
		}
	}

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Info("pigeon stopped")
}

func urlFor(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "http://127.0.0.1" + addr
	}
	return "http://" + addr
}

func mcpCmd(args []string) {
	fs := flag.NewFlagSet("mcp", flag.ExitOnError)
	data := dataFlag(fs)
	fs.Parse(args)

	st := openStore(*data)
	defer st.Close()
	log, closeLog := openLogger(*data)
	defer closeLog()
	server := mcpsrv.New(st, mailer.New(st, log), version.Version)
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintln(os.Stderr, "pigeon mcp:", err)
		os.Exit(1)
	}
}

func tokenCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: pigeon token create|list|delete")
		os.Exit(2)
	}
	sub := args[0]
	fs := flag.NewFlagSet("token "+sub, flag.ExitOnError)
	data := dataFlag(fs)
	switch sub {
	case "create":
		name := fs.String("name", "api", "token name")
		expire := fs.Int("expire", 0, "token lifetime in days (0 = never expires)")
		fs.Parse(args[1:])
		if *expire < 0 {
			fmt.Fprintln(os.Stderr, "pigeon token create: --expire must be >= 0")
			os.Exit(2)
		}
		var expiresAt int64
		if *expire > 0 {
			expiresAt = time.Now().AddDate(0, 0, *expire).Unix()
		}
		st := openStore(*data)
		defer st.Close()
		token, tok, err := st.CreateToken(*name, expiresAt)
		if err != nil {
			fatal("create token", "error", err)
		}
		fmt.Println(token)
		if tok.ExpiresAt == 0 {
			fmt.Fprintf(os.Stderr, "created token %s (%s), never expires\n", tok.ID, tok.Name)
		} else {
			fmt.Fprintf(os.Stderr, "created token %s (%s), expires %s\n", tok.ID, tok.Name,
				time.Unix(tok.ExpiresAt, 0).Format("2006-01-02 15:04"))
		}
	case "list":
		fs.Parse(args[1:])
		st := openStore(*data)
		defer st.Close()
		tokens, err := st.ListTokens()
		if err != nil {
			fatal("list tokens", "error", err)
		}
		w := tabwriter.NewWriter(os.Stdout, 2, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tCREATED\tLAST USED\tEXPIRES")
		for _, t := range tokens {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", t.ID, t.Name,
				time.Unix(t.CreatedAt, 0).Format("2006-01-02 15:04"),
				formatLastUsed(t.LastUsedAt), formatExpiry(t.ExpiresAt))
		}
		w.Flush()
	case "delete":
		fs.Parse(args[1:])
		if fs.NArg() != 1 {
			fmt.Fprintln(os.Stderr, "usage: pigeon token delete <id|name>")
			os.Exit(2)
		}
		st := openStore(*data)
		defer st.Close()
		target := fs.Arg(0)
		err := st.RevokeToken(target)
		if err == nil {
			fmt.Fprintln(os.Stderr, "token revoked")
			return
		}
		if !errors.Is(err, store.ErrNotFound) {
			fatal("delete token", "error", err)
		}
		n, err := st.RevokeTokenByName(target)
		if err != nil {
			fatal("delete token", "error", err)
		}
		if n == 0 {
			fmt.Fprintf(os.Stderr, "no token with id or name %q\n", target)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "revoked %d token(s) named %q\n", n, target)
	default:
		fmt.Fprintf(os.Stderr, "unknown token subcommand %q\n", sub)
		os.Exit(2)
	}
}

func accountCmd(args []string) {
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: pigeon account list|lock|unlock")
		os.Exit(2)
	}
	sub := args[0]
	fs := flag.NewFlagSet("account "+sub, flag.ExitOnError)
	data := dataFlag(fs)
	switch sub {
	case "list":
		fs.Parse(args[1:])
		st := openStore(*data)
		defer st.Close()
		accounts, err := st.ListAccounts()
		if err != nil {
			fatal("list accounts", "error", err)
		}
		w := tabwriter.NewWriter(os.Stdout, 2, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tEMAIL\tNAME\tLOCKED")
		for _, a := range accounts {
			locked := "-"
			if a.Locked {
				locked = "yes"
			}
			fmt.Fprintf(w, "%d\t%s\t%s\t%s\n", a.ID, a.Email, a.Name, locked)
		}
		w.Flush()
	case "lock", "unlock":
		fs.Parse(args[1:])
		if fs.NArg() != 1 {
			fmt.Fprintf(os.Stderr, "usage: pigeon account %s <id|email|name>\n", sub)
			os.Exit(2)
		}
		st := openStore(*data)
		defer st.Close()
		accounts, err := st.ListAccounts()
		if err != nil {
			fatal("list accounts", "error", err)
		}
		acct, err := pickAccount(accounts, fs.Arg(0))
		if err != nil {
			fatal("account", "error", err)
		}
		locked := sub == "lock"
		if err := st.SetAccountLocked(acct.ID, locked); err != nil {
			fatal(sub+" account", "error", err)
		}
		state := "unlocked"
		if locked {
			state = "locked"
		}
		fmt.Fprintf(os.Stderr, "account %d (%s) %s\n", acct.ID, acct.Email, state)
	default:
		fmt.Fprintf(os.Stderr, "unknown account subcommand %q\n", sub)
		os.Exit(2)
	}
}

func formatLastUsed(unix int64) string {
	if unix == 0 {
		return "never"
	}
	return time.Unix(unix, 0).Format("2006-01-02 15:04")
}

func formatExpiry(unix int64) string {
	if unix == 0 {
		return "never"
	}
	label := time.Unix(unix, 0).Format("2006-01-02 15:04")
	if time.Now().Unix() >= unix {
		return label + " (expired)"
	}
	return label
}

type digestOutput struct {
	Account  string          `json:"account"`
	Mailbox  string          `json:"mailbox"`
	Unread   int             `json:"unread"`
	Total    int             `json:"total"`
	Messages []store.Message `json:"messages"`
}

func digestCmd(args []string) {
	fs := flag.NewFlagSet("digest", flag.ExitOnError)
	data := dataFlag(fs)
	accountRef := fs.String("account", "", "account id, email or name (default: the only account)")
	mailboxRef := fs.String("mailbox", "", "mailbox path or name (default: INBOX)")
	limit := fs.Int("limit", 10, "number of messages")
	unread := fs.Bool("unread", false, "only unread messages")
	syncFirst := fs.Bool("sync", false, "fetch new mail before printing")
	asJSON := fs.Bool("json", false, "print JSON instead of a table")
	fs.Parse(args)

	st := openStore(*data)
	defer st.Close()

	accounts, err := st.ListAccounts()
	if err != nil {
		fatal("list accounts", "error", err)
	}
	if len(accounts) == 0 {
		fmt.Fprintln(os.Stderr, "no mail account configured yet — add one via the REST API (see README)")
		os.Exit(1)
	}
	acct, err := pickAccount(accounts, *accountRef)
	if err != nil {
		fatal("account", "error", err)
	}

	if *syncFirst {
		log, closeLog := openLogger(*data)
		defer closeLog()
		if _, err := mailer.New(st, log).SyncAccount(acct.ID, *mailboxRef); err != nil {
			fmt.Fprintln(os.Stderr, "sync failed, showing cached mail:", err)
		}
	}

	mailboxes, err := st.ListMailboxes(acct.ID)
	if err != nil {
		fatal("list mailboxes", "error", err)
	}
	mb, err := pickMailbox(mailboxes, *mailboxRef)
	if err != nil {
		fatal("mailbox", "error", err)
	}
	messages, err := st.ListMessages(mb.ID, store.ListOptions{Limit: *limit, UnseenOnly: *unread})
	if err != nil {
		fatal("list messages", "error", err)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(digestOutput{
			Account: acct.Email, Mailbox: mb.Path, Unread: mb.Unread, Total: mb.Total, Messages: messages,
		})
		return
	}

	name := mb.Name
	if strings.EqualFold(mb.Path, "INBOX") {
		name = "Inbox"
	}
	fmt.Printf("%s · %s · %d unread / %d total\n\n", name, acct.Email, mb.Unread, mb.Total)
	if len(messages) == 0 {
		fmt.Println("(no messages)")
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 2, 0, 2, ' ', 0)
	for _, msg := range messages {
		marker := " "
		if !msg.Seen {
			marker = "●"
		}
		star := " "
		if msg.Flagged {
			star = "★"
		}
		fmt.Fprintf(w, "%s %s %s\t%s\t%s\n",
			time.Unix(msg.Date, 0).Format("01-02 15:04"),
			marker, star,
			formatSender(msg.From),
			msg.Subject)
	}
	w.Flush()
}

func pickAccount(accounts []store.Account, ref string) (*store.Account, error) {
	if ref == "" {
		if len(accounts) == 1 {
			return &accounts[0], nil
		}
		parts := make([]string, 0, len(accounts))
		for _, a := range accounts {
			parts = append(parts, fmt.Sprintf("%d=%s", a.ID, a.Email))
		}
		return nil, fmt.Errorf("multiple accounts configured; pass --account with one of: %s", strings.Join(parts, ", "))
	}
	if id, err := strconv.ParseInt(ref, 10, 64); err == nil {
		for i := range accounts {
			if accounts[i].ID == id {
				return &accounts[i], nil
			}
		}
	}
	for i := range accounts {
		if strings.EqualFold(accounts[i].Email, ref) || strings.EqualFold(accounts[i].Name, ref) {
			return &accounts[i], nil
		}
	}
	return nil, fmt.Errorf("account %q not found", ref)
}

func pickMailbox(mailboxes []store.Mailbox, ref string) (*store.Mailbox, error) {
	if len(mailboxes) == 0 {
		return nil, errors.New("no mailboxes cached yet — run with --sync first")
	}
	if ref == "" {
		for i := range mailboxes {
			if strings.EqualFold(mailboxes[i].Path, "INBOX") {
				return &mailboxes[i], nil
			}
		}
		return &mailboxes[0], nil
	}
	for i := range mailboxes {
		if strings.EqualFold(mailboxes[i].Path, ref) || strings.EqualFold(mailboxes[i].Name, ref) {
			return &mailboxes[i], nil
		}
	}
	return nil, fmt.Errorf("mailbox %q not found", ref)
}

func formatSender(from []store.Address) string {
	if len(from) == 0 {
		return "(unknown sender)"
	}
	a := from[0]
	who := a.Address
	if a.Name != "" {
		who = a.Name
	}
	runes := []rune(who)
	if len(runes) > 28 {
		who = string(runes[:28]) + "…"
	}
	return who
}
