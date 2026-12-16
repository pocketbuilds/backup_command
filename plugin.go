package backupcommand

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/hook"
	"github.com/pocketbuilds/xpb"
	"github.com/spf13/cobra"
)

type Plugin struct {
	// Optional prefix to prepend the command to avoid possible name collisions.
	//   - default: "" (no prefix)
	CommandPrefix string `json:"command_prefix"`
}

func init() {
	xpb.Register(&Plugin{})
}

// Name implements xpb.Plugin.
func (p *Plugin) Name() string {
	return "backup_command"
}

// This variable will automatically be set at build time by xpb
var version string

// Version implements xpb.Plugin.
func (p *Plugin) Version() string {
	return version
}

// Description implements xpb.Plugin.
func (p *Plugin) Description() string {
	return "Adds a CLI command for creating database backups."
}

// Init implements xpb.Plugin.
func (p *Plugin) Init(app core.App) error {
	pbApp, ok := app.(*pocketbase.PocketBase)
	if !ok {
		return nil
	}

	rootCmd := pbApp.RootCmd
	if p.CommandPrefix != "" {
		prefixCmd := &cobra.Command{
			Use:   p.CommandPrefix,
			Short: p.Description(),
		}
		rootCmd.AddCommand(prefixCmd)
		rootCmd = prefixCmd
	}

	rootCmd.AddCommand(p.BackupCommand(app))
	return nil
}

// Matches the backup name validation used by the PocketBase backups API.
var backupNameRegex = regexp.MustCompile(`^[a-z0-9_-]+\.zip$`)

const backupNameCaptureHookId = "__xpb_backup_command_capture_name__"

// BackupCommand creates the "backup" console command.
//
// Usage:
//
//	pocketbase backup [name]
//	pocketbase backup --name my_backup
func (p *Plugin) BackupCommand(app core.App) *cobra.Command {
	var name string

	cmd := &cobra.Command{
		Use:   "backup [name]",
		Short: "Create a database backup",
		Long: "Create a backup of the application data directory using the " +
			"built-in PocketBase backup API.\n\n" +
			"If no name is provided, a name is generated automatically.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				if name != "" && name != args[0] {
					return errors.New("backup name provided both as an argument and with --name")
				}
				name = args[0]
			}

			if name != "" {
				name = strings.TrimSpace(name)
				if !strings.HasSuffix(name, ".zip") {
					name += ".zip"
				}
				if !backupNameRegex.MatchString(name) {
					return fmt.Errorf(
						"invalid backup name %q: must match %s",
						name,
						backupNameRegex.String(),
					)
				}
			}

			if name == "" {
				fmt.Fprintln(cmd.OutOrStdout(), "Creating backup with an auto-generated name...")
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "Creating backup %q...\n", name)
			}

			createdName, err := createBackup(app, name)
			if err != nil {
				return fmt.Errorf("failed to create backup: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Backup %q created successfully.\n", createdName)
			return nil
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "Backup file name (a .zip extension is added automatically)")

	return cmd
}

// createBackup calls app.CreateBackup and returns the final backup name.
// For auto-generated names it captures the name assigned by PocketBase.
func createBackup(app core.App, name string) (string, error) {
	if name != "" {
		if err := app.CreateBackup(context.Background(), name); err != nil {
			return "", err
		}
		return name, nil
	}

	var createdName string
	app.OnBackupCreate().Bind(&hook.Handler[*core.BackupEvent]{
		Id: backupNameCaptureHookId,
		Func: func(e *core.BackupEvent) error {
			if err := e.Next(); err != nil {
				return err
			}
			createdName = e.Name
			return nil
		},
	})
	defer app.OnBackupCreate().Unbind(backupNameCaptureHookId)

	if err := app.CreateBackup(context.Background(), ""); err != nil {
		return "", err
	}

	return createdName, nil
}
