// Command leaveword runs the server and manages forms until there is a dashboard.
package main

import (
	"context"
	"crypto/rand"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/giordano137/leaveword/server/internal/adminapi"
	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/clientip"
	"github.com/giordano137/leaveword/server/internal/dashboardui"
	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/forms"
	"github.com/giordano137/leaveword/server/internal/httpapi"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/storage/sqlite"
	"github.com/giordano137/leaveword/server/internal/submission"
	"github.com/giordano137/leaveword/server/internal/webhook"
	"github.com/giordano137/leaveword/server/internal/widgetjs"
)

// version is set when the program is built (-X main.version=0.1.0), "dev" otherwise.
var version = "dev"

const usage = `usage:
  leaveword version                         prints the version
  leaveword serve
  leaveword form add -name NAME -origin https://example.org [-origin ...] [-role ROLE ...]
  leaveword form design FORM_ID < design.json
  leaveword form retention FORM_ID MONTHS    0 keeps submissions
  leaveword list FORM_ID
  leaveword account reset-password EMAIL    prints a link to set a new password
  leaveword account reset-2fa EMAIL         removes keys, codes and sessions
  leaveword account make-owner EMAIL        names the owner, for when that account is lost

environment:
  DATABASE_PATH      default leaveword.db
  LISTEN_ADDR        default 127.0.0.1:8080
  RATE_LIMIT_MAX     default 20
  RATE_LIMIT_WINDOW  default 1h
  SUBMISSIONS_PER_DAY  per form, from everyone together, default 1000, 0 means no limit
  TRUSTED_PROXIES    addresses or ranges of reverse proxies, default none
  SETUP_TOKEN        for creating the first admin, at least 32 characters,
                     default a new one in the log
  REQUIRE_ADMIN_2FA  default true
  DASHBOARD          "off", or a directory instead of the built-in dashboard
  PUBLIC_URL         address of the server, needed for passkeys and security keys
  WEBHOOK_URL        where to tell that there are new messages (docs/webhooks.md)
  WEBHOOK_FORMAT     json (default, signed) or ntfy
  WEBHOOK_SECRET     json: signs the messages, "whsec_" and base64 of 24 to 64 bytes
  WEBHOOK_TOKEN      ntfy: access token, if the server asks for one
  SESSION_IDLE_DAYS  default 7
  SESSION_MAX_DAYS   default 30, at most 90`

const suspectRetention = 30 * 24 * time.Hour

// Attempts to set up or sign in per client.
const (
	signInAttempts = 10
	signInWindow   = 15 * time.Minute
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "leaveword:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, env func(string) string, out io.Writer) error {
	get := func(name, fallback string) string {
		if v := env(name); v != "" {
			return v
		}
		return fallback
	}
	var command func(storage.Store) error
	switch {
	case len(args) == 1 && args[0] == "version":
		// It needs no database.
		_, err := fmt.Fprintln(out, "leaveword", version)
		return err
	case len(args) == 1 && args[0] == "serve":
		command = func(s storage.Store) error { return serve(ctx, s, get) }
	case len(args) >= 2 && args[0] == "form" && args[1] == "add":
		command = func(s storage.Store) error { return addForm(ctx, s, args[2:], out) }
	case len(args) == 3 && args[0] == "form" && args[1] == "design":
		command = func(s storage.Store) error { return publishDesign(ctx, s, args[2], os.Stdin) }
	case len(args) == 4 && args[0] == "form" && args[1] == "retention":
		command = func(s storage.Store) error { return setRetention(ctx, s, args[2], args[3]) }
	case len(args) == 3 && args[0] == "account" && args[1] == "reset-2fa":
		command = func(s storage.Store) error { return resetSecondFactor(ctx, s, args[2]) }
	case len(args) == 3 && args[0] == "account" && args[1] == "make-owner":
		command = func(s storage.Store) error { return makeOwner(ctx, s, args[2], out) }
	case len(args) == 3 && args[0] == "account" && args[1] == "reset-password":
		command = func(s storage.Store) error {
			return resetPassword(ctx, s, args[2], get("PUBLIC_URL", ""), time.Now(), out)
		}
	case len(args) == 2 && args[0] == "list":
		command = func(s storage.Store) error { return list(ctx, s, args[1], out) }
	default:
		return errors.New(usage)
	}
	s, err := sqlite.Open(ctx, get("DATABASE_PATH", "leaveword.db"))
	if err != nil {
		return err
	}
	defer s.Close()
	return command(s)
}

func serve(ctx context.Context, s storage.Store, get func(string, string) string) error {
	max, err := strconv.Atoi(get("RATE_LIMIT_MAX", "20"))
	if err != nil || max < 1 {
		return errors.New("RATE_LIMIT_MAX must be a positive number")
	}
	window, err := time.ParseDuration(get("RATE_LIMIT_WINDOW", "1h"))
	if err != nil || window <= 0 {
		return errors.New("RATE_LIMIT_WINDOW must be a duration such as 1h or 30m")
	}
	daily, err := strconv.Atoi(get("SUBMISSIONS_PER_DAY", "1000"))
	if err != nil || daily < 0 {
		return errors.New("SUBMISSIONS_PER_DAY must be 0 or a positive number")
	}
	clients, err := clientip.New(get("TRUSTED_PROXIES", ""))
	if err != nil {
		return fmt.Errorf("TRUSTED_PROXIES: %w", err)
	}
	lifetimes, err := auth.ParseLifetimes(get("SESSION_IDLE_DAYS", ""), get("SESSION_MAX_DAYS", ""))
	if err != nil {
		return err
	}
	secondFactor := get("REQUIRE_ADMIN_2FA", "true")
	if secondFactor != "true" && secondFactor != "false" {
		return errors.New("REQUIRE_ADMIN_2FA must be true or false")
	}
	key, err := s.Secret(ctx, "form-token")
	if err != nil {
		return fmt.Errorf("load key: %w", err)
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	sender, err := webhook.New(webhook.Config{URL: get("WEBHOOK_URL", ""), Format: get("WEBHOOK_FORMAT", ""), Secret: get("WEBHOOK_SECRET", ""),
		Token: get("WEBHOOK_TOKEN", ""), Public: get("PUBLIC_URL", "")})
	if err != nil {
		return err
	}
	api := &httpapi.API{Store: s, Key: key, Widget: widgetjs.Script(), Limiter: ratelimit.New(max, window), Clients: clients, Log: logger, Daily: daily}
	if api.Widget == nil {
		logger.Warn("built without the widget, /v1/widget.js is not served")
	}
	setupToken, err := adminapi.CheckSetup(ctx, s, get("SETUP_TOKEN", ""), logger)
	if err != nil {
		return err
	}
	if secondFactor == "true" {
		// The setting may have been off before.
		if err := s.EndSessionsOfUnprotectedAdmins(ctx); err != nil {
			return err
		}
	}
	admin := &adminapi.API{Store: s, Clients: clients, Log: logger,
		Auth:       &auth.Service{Store: s, Lifetimes: lifetimes, Now: time.Now, Wait: auth.Sleep},
		Limiter:    ratelimit.New(signInAttempts, signInWindow),
		Starts:     ratelimit.New(3*signInAttempts, signInWindow),
		SetupToken: setupToken, RequireSecondFactor: secondFactor == "true", Version: version}
	if public := get("PUBLIC_URL", ""); public != "" {
		if admin.Keys, err = auth.NewKeys(s, public); err != nil {
			return err
		}
	} else if secondFactor == "true" {
		logger.Warn("PUBLIC_URL is not set, so no admin can add a passkey or security key and finish signing in")
	}
	if admin.Keys != nil {
		// NewKeys has checked the address.
		u, err := url.Parse(get("PUBLIC_URL", ""))
		if err != nil {
			return err
		}
		origin, err := forms.Origin(u.Scheme + "://" + u.Host)
		if err != nil {
			return fmt.Errorf("PUBLIC_URL: %w", err)
		}
		api.Own, admin.Own = origin, origin
	}
	routes := http.NewServeMux()
	routes.Handle("/api/admin/", admin.Handler())
	routes.Handle("/", api.Handler())
	dashboard, err := dashboardui.Handler(get("DASHBOARD", ""))
	if err != nil {
		return fmt.Errorf("DASHBOARD: %w", err)
	}
	if dashboard != nil {
		routes.Handle("GET /{$}", dashboard)
		routes.Handle("GET /assets/", dashboard)
	}
	srv := &http.Server{
		Addr: get("LISTEN_ADDR", "127.0.0.1:8080"),
		Handler: clients.WarnOnUntrustedForwarding(routes, func() {
			logger.Warn("a request with a forwarding header came from an address that TRUSTED_PROXIES does not list. " +
				"Behind a reverse proxy every visitor then counts as one and shares one rate limit, so a few attempts lock everyone out. " +
				"Set TRUSTED_PROXIES to the address of your proxy, see docs/self-hosting.md")
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
		// net/http writes client addresses into its error log (ADR 0002).
		ErrorLog: log.New(io.Discard, "", 0),
	}

	go func() {
		tick := time.NewTicker(time.Hour)
		defer tick.Stop()
		for {
			if err := s.PurgeSuspects(ctx, time.Now().Add(-suspectRetention)); err != nil && ctx.Err() == nil {
				logger.Error("purge suspects", "error", err)
			}
			if err := s.PurgeSessions(ctx, time.Now(), time.Now().Add(-lifetimes.Idle)); err != nil && ctx.Err() == nil {
				logger.Error("purge sessions", "error", err)
			}
			if err := s.PurgeExpired(ctx, time.Now()); err != nil && ctx.Err() == nil {
				logger.Error("purge expired", "error", err)
			}
			if err := s.PurgeOutbox(ctx, time.Now().Add(-webhook.KeepEvents)); err != nil && ctx.Err() == nil {
				logger.Error("purge outbox", "error", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
	}()

	if sender != nil {
		go (&webhook.Dispatcher{Store: s, Sender: sender, Log: logger}).Run(ctx)
		logger.Info("webhook on")
	}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	logger.Info("listening", "address", srv.Addr, "version", version)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

// roles collects repeated -role flags.
type roles []string

func (r *roles) String() string { return strings.Join(*r, ", ") }

func (r *roles) Set(v string) error {
	v = strings.TrimSpace(v)
	if v == "" || slices.Contains(*r, v) {
		return errors.New("a role must not be empty or repeated")
	}
	*r = append(*r, v)
	return nil
}

type origins []string

func (o *origins) String() string { return strings.Join(*o, " ") }

func (o *origins) Set(v string) error {
	clean, err := forms.Origin(v)
	if err != nil {
		return err
	}
	*o = append(*o, clean)
	return nil
}

func addForm(ctx context.Context, s storage.Store, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("form add", flag.ContinueOnError)
	name := flags.String("name", "", "name of the form")
	var allowed origins
	flags.Var(&allowed, "origin", "website that may use the form, repeatable")
	var offered roles
	flags.Var(&offered, "role", "role a sender can choose, repeatable")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *name == "" || len(allowed) == 0 || flags.NArg() > 0 {
		return errors.New(usage)
	}
	form := storage.Form{
		ID:      strings.ToLower(rand.Text()),
		Name:    *name,
		Origins: allowed,
		Options: submission.Options{Intents: submission.BuiltinIntents, Roles: offered},
	}
	if err := s.CreateForm(ctx, form); err != nil {
		return err
	}
	_, err := fmt.Fprintln(out, form.ID)
	return err
}

// publishDesign reads from standard input, so that it also works with
// "docker compose exec -T".
func publishDesign(ctx context.Context, s storage.Store, formID string, in io.Reader) error {
	parsed, err := design.Parse(in)
	if err != nil {
		return err
	}
	if err := s.Publish(ctx, formID, parsed); err != nil {
		return fmt.Errorf("form %q: %w", formID, err)
	}
	return nil
}

func setRetention(ctx context.Context, s storage.Store, formID, value string) error {
	months, err := strconv.Atoi(value)
	if err != nil || months < 0 || months > forms.MaxRetention {
		return errors.New("MONTHS must be 0 or a number of months")
	}
	if err := s.SetRetention(ctx, formID, months); err != nil {
		return fmt.Errorf("form %q: %w", formID, err)
	}
	return nil
}

func list(ctx context.Context, s storage.Store, formID string, out io.Writer) error {
	if _, err := s.Form(ctx, formID); err != nil {
		return fmt.Errorf("form %q: %w", formID, err)
	}
	items, err := s.List(ctx, formID)
	if err != nil {
		return err
	}
	for _, it := range items {
		mark := ""
		if it.Suspect {
			mark = "  [suspected spam]"
		}
		// Hidden characters were removed on the way in. Indenting keeps a
		// message from imitating the header of another one.
		fmt.Fprintf(out, "#%d  %s  %s%s\n  role: %s\n  email: %s\n  page: %s\n  | %s\n\n",
			it.ID, it.CreatedAt.Format(time.RFC3339), it.Intent, mark,
			it.Role, it.Email, it.Page, strings.ReplaceAll(it.Message, "\n", "\n  | "))
	}
	return nil
}

// resetSecondFactor is the last resort for someone without keys and codes.
func resetSecondFactor(ctx context.Context, s storage.Store, email string) error {
	account, err := s.AccountByEmail(ctx, auth.NormalizeEmail(email))
	if err != nil {
		return fmt.Errorf("account %q: %w", email, err)
	}
	return s.RemoveSecondFactor(ctx, account.ID)
}

// resetPassword is for the case that no admin can sign in any more. It prints
// the same one-time link the dashboard makes, so that no password passes through
// the command line and its history. A second factor stays and is asked for.
func resetPassword(ctx context.Context, s storage.Store, email, public string, now time.Time, out io.Writer) error {
	account, err := s.AccountByEmail(ctx, auth.NormalizeEmail(email))
	if err != nil {
		return fmt.Errorf("account %q: %w", email, err)
	}
	if !account.DisabledAt.IsZero() {
		return fmt.Errorf("account %q is disabled, enable it in the dashboard first", email)
	}
	token := rand.Text() + rand.Text()
	err = s.CreateLink(ctx, storage.Link{TokenHash: auth.TokenHash(token), Purpose: storage.LinkReset, AccountID: account.ID,
		Email: account.Email, Name: account.Name, Role: account.Role, CreatedBy: account.ID, ExpiresAt: now.Add(24 * time.Hour)})
	if err != nil {
		return err
	}
	address := strings.TrimSuffix(public, "/")
	if address == "" {
		address = "https://YOUR-SERVER"
	}
	_, err = fmt.Fprintf(out, "Open this within 24 hours, it works once:\n%s/#invite/%s\n", address, token)
	return err
}

// makeOwner names the owner without asking who it is now. It is for the case
// that the account of the owner is lost, and it needs access to the server like
// every command here. The previous owner becomes an admin.
func makeOwner(ctx context.Context, s storage.Store, email string, out io.Writer) error {
	account, err := s.AccountByEmail(ctx, auth.NormalizeEmail(email))
	if err != nil {
		return fmt.Errorf("account %q: %w", email, err)
	}
	if err := s.MakeOwner(ctx, account.ID); err != nil {
		if errors.Is(err, storage.ErrHandOver) {
			return fmt.Errorf("account %q is disabled, enable it in the dashboard first", email)
		}
		return fmt.Errorf("account %q: %w", email, err)
	}
	_, err = fmt.Fprintf(out, "%s is the owner now. The earlier owner is an admin, everyone whose role changed has to sign in again.\n", account.Email)
	return err
}
