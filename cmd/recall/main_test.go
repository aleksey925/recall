package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/aleksey925/recall/internal/db"
	"github.com/aleksey925/recall/internal/store"
)

func TestServeDefaults(t *testing.T) {
	// act
	cmds, name, err := parseCommands([]string{"serve"})

	// assert
	require.NoError(t, err)
	assert.Equal(t, serveCommand, name)
	opts := cmds.Serve
	assert.Equal(t, ":7575", opts.Listen)
	assert.Equal(t, "/data", opts.DataDir)
	assert.Equal(t, "/data/session.key", opts.Auth.SecretFile)
	assert.Equal(t, "auto", opts.Auth.Secure)
	assert.Equal(t, 720*time.Hour, opts.Auth.SessionTTL)
	assert.Equal(t, 24*time.Hour, opts.Backup.Every)
	assert.Equal(t, 7, opts.Backup.Keep)
	assert.Empty(t, opts.Library.Dir)
	assert.Empty(t, opts.Auth.Users)
	assert.Empty(t, opts.Auth.UsersFile)
	assert.Empty(t, opts.AI.Provider)
	assert.Equal(t, 45*time.Second, opts.AI.Timeout)
}

func TestServeFromEnv(t *testing.T) {
	// arrange
	env := map[string]string{
		"LISTEN":           "127.0.0.1:9000",
		"DATA_DIR":         "/srv/recall",
		"AUTH_USERS":       "alice:h1,bob:h2",
		"AUTH_USERS_FILE":  "/srv/users",
		"AUTH_SECURE":      "always",
		"AUTH_SESSION_TTL": "1h",
		"LIBRARY_DIR":      "/library",
		"BACKUP_EVERY":     "0",
		"BACKUP_KEEP":      "3",
		"AI_PROVIDER":      "qwen",
		"AI_MODEL":         "qwen-plus",
		"AI_API_KEY":       "sk-1",
		"AI_BASE_URL":      "http://localhost:8080/v1",
		"AI_TIMEOUT":       "20s",
		"AI_PROMPT_DIR":    "/prompts",
	}
	for key, value := range env {
		t.Setenv(key, value)
	}

	// act
	cmds, _, err := parseCommands([]string{"serve"})

	// assert
	require.NoError(t, err)
	opts := cmds.Serve
	assert.Equal(t, "127.0.0.1:9000", opts.Listen)
	assert.Equal(t, "/srv/recall", opts.DataDir)
	assert.Equal(t, []string{"alice:h1", "bob:h2"}, opts.Auth.Users)
	assert.Equal(t, "/srv/users", opts.Auth.UsersFile)
	assert.Equal(t, "/srv/recall/session.key", opts.Auth.SecretFile)
	assert.Equal(t, "always", opts.Auth.Secure)
	assert.Equal(t, time.Hour, opts.Auth.SessionTTL)
	assert.Equal(t, "/library", opts.Library.Dir)
	assert.Equal(t, time.Duration(0), opts.Backup.Every)
	assert.Equal(t, 3, opts.Backup.Keep)
	assert.Equal(t, "qwen", opts.AI.Provider)
	assert.Equal(t, "qwen-plus", opts.AI.Model)
	assert.Equal(t, "sk-1", opts.AI.APIKey)
	assert.Equal(t, "http://localhost:8080/v1", opts.AI.BaseURL)
	assert.Equal(t, 20*time.Second, opts.AI.Timeout)
	assert.Equal(t, "/prompts", opts.AI.PromptDir)
}

func TestSecretFileFlagWins(t *testing.T) {
	// act
	cmds, _, err := parseCommands([]string{"serve", "--data-dir=/x", "--auth.secret-file=/keys/s"})

	// assert
	require.NoError(t, err)
	assert.Equal(t, "/keys/s", cmds.Serve.Auth.SecretFile)
}

func TestSecureRefusesUnknownMode(t *testing.T) {
	// act
	_, _, err := parseCommands([]string{"serve", "--auth.secure=sometimes"})

	// assert
	require.Error(t, err)
}

func TestHashFromStdin(t *testing.T) {
	// arrange
	var out, errOut bytes.Buffer

	// act
	code := runCommand([]string{"hash"}, strings.NewReader("secret\n"), &out, &errOut)

	// assert
	require.Equal(t, 0, code, errOut.String())
	assert.Equal(t, "Password: ", errOut.String())
	hash := strings.TrimSpace(out.String())
	assert.NoError(t, bcrypt.CompareHashAndPassword([]byte(hash), []byte("secret")))
}

func TestHashRefusesEmptyStdin(t *testing.T) {
	// arrange
	var out, errOut bytes.Buffer

	// act
	code := runCommand([]string{"hash"}, strings.NewReader(""), &out, &errOut)

	// assert
	assert.Equal(t, 1, code)
	assert.Contains(t, errOut.String(), "no password given")
}

func TestBackupNeedsTo(t *testing.T) {
	// act
	_, _, err := parseCommands([]string{"backup"})

	// assert
	require.Error(t, err)
}

func TestPurgeUserNeedsName(t *testing.T) {
	// act
	_, _, err := parseCommands([]string{"purge-user"})

	// assert
	require.Error(t, err)
}

func TestVersion(t *testing.T) {
	// arrange
	var out, errOut bytes.Buffer

	// act
	code := runCommand([]string{"--version"}, strings.NewReader(""), &out, &errOut)

	// assert
	assert.Equal(t, 0, code)
	assert.Equal(t, "recall "+versionInfo()+"\n", out.String())
}

func TestNoCommand(t *testing.T) {
	// arrange
	var out, errOut bytes.Buffer

	// act
	code := runCommand(nil, strings.NewReader(""), &out, &errOut)

	// assert
	assert.Equal(t, 1, code)
	assert.Contains(t, errOut.String(), "a command is required")
}

func seedData(t *testing.T, dir string) {
	t.Helper()
	ctx := context.Background()
	d, err := openData(ctx, dir)
	require.NoError(t, err)
	defer d.Close(ctx)
	require.NoError(t, store.New(d).Tx(ctx, func(tx *store.Tx) error {
		_, err := tx.CreateCategory("alice", "Verbs", "el", "")
		return err
	}))
}

func TestBackupCommandWritesACopy(t *testing.T) {
	// arrange
	dir := t.TempDir()
	seedData(t, dir)
	to := filepath.Join(t.TempDir(), "copy.db")
	var out, errOut bytes.Buffer

	// act
	code := runCommand([]string{"backup", "--data-dir=" + dir, "--to=" + to}, strings.NewReader(""), &out, &errOut)

	// assert
	require.Equal(t, 0, code, errOut.String())
	ctx := context.Background()
	copied, err := db.Open(ctx, to)
	require.NoError(t, err)
	defer copied.Close(ctx)
	snap, err := store.New(copied).Snapshot(ctx, "alice", -1)
	require.NoError(t, err)
	assert.Len(t, snap.Categories, 1)
}

func TestBackupCommandNeedsADatabase(t *testing.T) {
	// arrange
	var out, errOut bytes.Buffer

	// act
	code := runCommand([]string{"backup", "--data-dir=" + t.TempDir(), "--to=/tmp/x.db"}, strings.NewReader(""), &out, &errOut)

	// assert
	assert.Equal(t, 1, code)
	assert.Contains(t, errOut.String(), "no database")
}

func TestPurgeUserCommand(t *testing.T) {
	// arrange
	dir := t.TempDir()
	seedData(t, dir)
	var out, errOut bytes.Buffer

	// act
	code := runCommand([]string{"purge-user", "--data-dir=" + dir, "alice"}, strings.NewReader(""), &out, &errOut)

	// assert
	assert.Equal(t, 0, code)
	assert.Contains(t, out.String()+errOut.String(), "erased")
}
