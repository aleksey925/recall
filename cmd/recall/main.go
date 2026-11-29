package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"
	"time"

	"github.com/fatih/color"
	"github.com/go-pkgz/lgr"
	"github.com/jessevdk/go-flags"

	"github.com/aleksey925/recall/internal/assist"
	"github.com/aleksey925/recall/internal/auth"
	"github.com/aleksey925/recall/internal/library"
	"github.com/aleksey925/recall/internal/server"
	"github.com/aleksey925/recall/internal/store"
)

var revision = "0.0.0"

const (
	serveCommand     = "serve"
	hashCommand      = "hash"
	backupCommand    = "backup"
	purgeUserCommand = "purge-user"
)

type dataOptions struct {
	DataDir string `long:"data-dir" env:"DATA_DIR" default:"/data" description:"directory of recall.db, the session key and the backups"`
}

type serveOptions struct {
	Listen       string `long:"listen" env:"LISTEN" default:":7575" description:"address to listen on"`
	TrustedProxy bool   `long:"trusted-proxy" env:"TRUSTED_PROXY" description:"take the client address from X-Forwarded-For, for the limit on wrong passwords"`
	dataOptions

	Auth struct {
		Users      []string      `long:"users" env:"USERS" env-delim:"," description:"name:bcrypt-hash pairs"`
		UsersFile  string        `long:"users-file" env:"USERS_FILE" description:"file of name:bcrypt-hash pairs, one per line"`
		SecretFile string        `long:"secret-file" env:"SECRET_FILE" description:"session signing key, created on the first start (default: <data-dir>/session.key)"`
		Secure     string        `long:"secure" env:"SECURE" default:"auto" choice:"auto" choice:"always" choice:"never" description:"Secure flag of the session cookie"`
		SessionTTL time.Duration `long:"session-ttl" env:"SESSION_TTL" default:"720h" description:"session lifetime"`
	} `group:"auth" namespace:"auth" env-namespace:"AUTH"`

	Library struct {
		Dir string `long:"dir" env:"DIR" description:"extra CSV files of built-in categories, <word language>/<translation language>/<name>.csv"`
	} `group:"library" namespace:"library" env-namespace:"LIBRARY"`

	Backup struct {
		Every time.Duration `long:"every" env:"EVERY" default:"24h" description:"how often to back up the database, 0 disables it"`
		Keep  int           `long:"keep" env:"KEEP" default:"7" description:"how many backups to keep"`
	} `group:"backup" namespace:"backup" env-namespace:"BACKUP"`

	AI struct {
		Provider  string        `long:"provider" env:"PROVIDER" description:"AI service that fills in words: openai, anthropic, qwen, deepseek, gemini, mistral, xai, groq, openrouter, together, fireworks, moonshot, zhipu, ollama, lmstudio or custom; empty turns it off"`
		Model     string        `long:"model" env:"MODEL" description:"model of the AI service"`
		APIKey    string        `long:"api-key" env:"API_KEY" description:"API key of the AI service"`
		BaseURL   string        `long:"base-url" env:"BASE_URL" description:"address of the AI service API instead of the provider's own; required for custom"`
		Timeout   time.Duration `long:"timeout" env:"TIMEOUT" default:"45s" description:"how long to wait for the AI service"`
		PromptDir string        `long:"prompt-dir" env:"PROMPT_DIR" description:"folder of prompt.md and rules/<word language>/<translation language>.md that replace the built-in prompt of the AI service; filled with the built-in files when empty"`
	} `group:"ai" namespace:"ai" env-namespace:"AI"`
}

type backupOptions struct {
	dataOptions
	To string `long:"to" required:"yes" description:"file to write the copy of the database to"`
}

type purgeUserOptions struct {
	dataOptions
	Args struct {
		Name string `positional-arg-name:"NAME" required:"yes" description:"the user whose data is erased"`
	} `positional-args:"yes"`
}

type commands struct {
	Version bool `short:"v" long:"version" description:"show version and exit"`

	Serve     serveOptions     `command:"serve" description:"run the web app"`
	Hash      struct{}         `command:"hash" description:"print a bcrypt hash of the password typed after Password:, for --auth.users"`
	Backup    backupOptions    `command:"backup" description:"copy the database while the server runs"`
	PurgeUser purgeUserOptions `command:"purge-user" description:"erase every word, category and answer of a user"`
}

func main() {
	os.Exit(runCommand(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func runCommand(args []string, in io.Reader, out, errOut io.Writer) int {
	cmds, name, err := parseCommands(args)
	if err != nil {
		var flagsErr *flags.Error
		if errors.As(err, &flagsErr) && flagsErr.Type == flags.ErrHelp {
			_, _ = fmt.Fprintln(out, flagsErr.Message)
			return 0
		}
		_, _ = fmt.Fprintf(errOut, "recall: %v\n", err)
		return 1
	}
	if cmds.Version {
		_, _ = fmt.Fprintf(out, "recall %s\n", versionInfo())
		return 0
	}

	switch name {
	case serveCommand:
		return runServe(&cmds.Serve)
	case hashCommand:
		hash, hashErr := genHash(in, errOut)
		if hashErr != nil {
			_, _ = fmt.Fprintf(errOut, "recall %s: %v\n", name, hashErr)
			return 1
		}
		_, _ = fmt.Fprintln(out, hash)
		return 0
	case backupCommand:
		return report(errOut, name, runBackup(&cmds.Backup))
	case purgeUserCommand:
		return report(errOut, name, runPurgeUser(&cmds.PurgeUser, out))
	}
	_, _ = fmt.Fprintln(errOut, "recall: a command is required: serve, hash, backup, purge-user; see recall --help")
	return 1
}

func parseCommands(args []string) (*commands, string, error) {
	var cmds commands
	p := flags.NewParser(&cmds, flags.HelpFlag)
	p.SubcommandsOptional = true
	rest, err := p.ParseArgs(args)
	name := ""
	if p.Active != nil {
		name = p.Active.Name
	}
	if err != nil {
		return nil, name, fmt.Errorf("parse flags: %w", err)
	}
	if len(rest) > 0 {
		return nil, "", fmt.Errorf("parse flags: unknown command or argument %q", rest[0])
	}
	if name == serveCommand && cmds.Serve.Auth.SecretFile == "" {
		cmds.Serve.Auth.SecretFile = filepath.Join(cmds.Serve.DataDir, "session.key")
	}
	return &cmds, name, nil
}

func runServe(opts *serveOptions) int {
	secrets := userSecrets(opts.Auth.Users)
	if opts.AI.APIKey != "" {
		secrets = append(secrets, opts.AI.APIKey)
	}
	setupLog(secrets...)
	log.Printf("[INFO] recall %s", versionInfo())

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, opts); err != nil {
		log.Printf("[ERROR] recall failed: %v", err)
		return 1
	}
	return 0
}

func run(ctx context.Context, opts *serveOptions) error {
	database, err := openData(ctx, opts.DataDir)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := database.Close(context.WithoutCancel(ctx)); closeErr != nil {
			log.Printf("[WARN] close the database: %v", closeErr)
		}
	}()
	authSvc, err := auth.NewService(auth.Config{
		Users:        opts.Auth.Users,
		UsersFile:    opts.Auth.UsersFile,
		SecretFile:   opts.Auth.SecretFile,
		TTL:          opts.Auth.SessionTTL,
		Secure:       opts.Auth.Secure,
		TrustedProxy: opts.TrustedProxy,
	})
	if err != nil {
		return fmt.Errorf("setup auth: %w", err)
	}
	var assistant *assist.Assistant
	if opts.AI.Provider != "" {
		assistant, err = assist.New(assist.Config{
			Provider: opts.AI.Provider, Model: opts.AI.Model, APIKey: opts.AI.APIKey, BaseURL: opts.AI.BaseURL, Timeout: opts.AI.Timeout,
			PromptDir: opts.AI.PromptDir,
		})
		if err != nil {
			return fmt.Errorf("setup the AI service: %w", err)
		}
	}
	st := store.New(database)
	if err = st.ForceFullSnapshots(ctx); err != nil {
		return fmt.Errorf("start a new rev: %w", err)
	}
	if syncErr := library.Sync(ctx, st, opts.Library.Dir, authSvc.Users()); syncErr != nil {
		return syncErr
	}

	srv := &server.Web{
		ListenAddr: opts.Listen,
		Version:    versionInfo(),
		Auth:       authSvc,
		Store:      st,
		Assist:     assistant,
	}

	workers, stopWorkers := context.WithCancel(ctx)
	done := startWorkers(workers, opts, st)
	runErr := srv.Run(ctx)
	stopWorkers()
	for _, ch := range done {
		<-ch
	}

	if runErr != nil {
		return fmt.Errorf("run server: %w", runErr)
	}
	return nil
}

func versionInfo() string {
	if revision != "0.0.0" {
		return revision
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return revision
}

func setupLog(secrets ...string) {
	logOpts := []lgr.Option{lgr.Msec, lgr.LevelBraces}
	colorizer := lgr.Mapper{
		ErrorFunc:  func(s string) string { return color.New(color.FgHiRed).Sprint(s) },
		WarnFunc:   func(s string) string { return color.New(color.FgRed).Sprint(s) },
		InfoFunc:   func(s string) string { return color.New(color.FgYellow).Sprint(s) },
		DebugFunc:  func(s string) string { return color.New(color.FgWhite).Sprint(s) },
		CallerFunc: func(s string) string { return color.New(color.FgBlue).Sprint(s) },
		TimeFunc:   func(s string) string { return color.New(color.FgCyan).Sprint(s) },
	}
	logOpts = append(logOpts, lgr.Map(colorizer))
	if len(secrets) > 0 {
		logOpts = append(logOpts, lgr.Secret(secrets...))
	}
	lgr.SetupStdLogger(logOpts...)
	lgr.Setup(logOpts...)
}

func userSecrets(entries []string) []string {
	res := make([]string, 0, len(entries))
	for _, entry := range entries {
		if _, secret, found := strings.Cut(entry, ":"); found && secret != "" {
			res = append(res, secret)
		}
	}
	return res
}
