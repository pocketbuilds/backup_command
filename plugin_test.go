package backupcommand

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"
)

func newTestApp(t *testing.T) *tests.TestApp {
	t.Helper()

	app, err := tests.NewTestApp()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	return app
}

func executeBackupCommand(t *testing.T, app *tests.TestApp, args ...string) (string, error) {
	t.Helper()

	cmd := (&Plugin{}).BackupCommand(app)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs(args)
	err := cmd.Execute()
	return out.String(), err
}

func listBackups(t *testing.T, app *tests.TestApp) []string {
	t.Helper()

	dir := filepath.Join(app.DataDir(), "backups")
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".zip") {
			continue
		}
		names = append(names, entry.Name())
	}
	return names
}

func assertValidBackupZip(t *testing.T, path string) {
	t.Helper()

	reader, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	foundDB := false
	for _, file := range reader.File {
		if file.Name == "data.db" {
			foundDB = true
			break
		}
	}
	if !foundDB {
		t.Fatalf("backup %q does not contain data.db", path)
	}
}

func TestPluginMetadata(t *testing.T) {
	p := &Plugin{}

	if got := p.Name(); got != "backup_command" {
		t.Fatalf("Name() = %q, want %q", got, "backup_command")
	}
	if p.Version() != version {
		t.Fatalf("Version() = %q, want %q", p.Version(), version)
	}
	if p.Description() == "" {
		t.Fatal("Description() must not be empty")
	}
}

func TestBackupCommandCustomName(t *testing.T) {
	app := newTestApp(t)

	out, err := executeBackupCommand(t, app, "my_backup")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "my_backup.zip") {
		t.Fatalf("unexpected output: %s", out)
	}

	backupPath := filepath.Join(app.DataDir(), "backups", "my_backup.zip")
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("expected backup at %q: %v", backupPath, err)
	}
	assertValidBackupZip(t, backupPath)
}

func TestBackupCommandNameFlag(t *testing.T) {
	app := newTestApp(t)

	if _, err := executeBackupCommand(t, app, "--name", "flagged_backup"); err != nil {
		t.Fatal(err)
	}

	backupPath := filepath.Join(app.DataDir(), "backups", "flagged_backup.zip")
	if _, err := os.Stat(backupPath); err != nil {
		t.Fatalf("expected backup at %q: %v", backupPath, err)
	}
}

func TestBackupCommandAutoName(t *testing.T) {
	app := newTestApp(t)

	before := listBackups(t, app)

	out, err := executeBackupCommand(t, app)
	if err != nil {
		t.Fatal(err)
	}

	after := listBackups(t, app)
	if len(after) != len(before)+1 {
		t.Fatalf("expected one new backup, before=%v after=%v", before, after)
	}

	newName := ""
	for _, name := range after {
		found := false
		for _, old := range before {
			if old == name {
				found = true
				break
			}
		}
		if !found {
			newName = name
			break
		}
	}

	if newName == "" {
		t.Fatalf("could not determine generated backup name from %v", after)
	}
	if !strings.Contains(out, newName) {
		t.Fatalf("output %q does not mention generated backup name %q", out, newName)
	}
	assertValidBackupZip(t, filepath.Join(app.DataDir(), "backups", newName))
}

func TestBackupCommandInvalidName(t *testing.T) {
	app := newTestApp(t)

	before := listBackups(t, app)

	if _, err := executeBackupCommand(t, app, "Not Valid!"); err == nil {
		t.Fatal("expected invalid name error")
	}

	after := listBackups(t, app)
	if len(after) != len(before) {
		t.Fatalf("invalid name should not create a backup: before=%v after=%v", before, after)
	}
}

func TestBackupCommandConflictingName(t *testing.T) {
	app := newTestApp(t)

	if _, err := executeBackupCommand(t, app, "one", "--name", "two"); err == nil {
		t.Fatal("expected conflicting name error")
	}
}
