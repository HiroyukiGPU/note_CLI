package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var (
	notesDir   string
	archiveDir string
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "ホームディレクトリを取得できません: %v\n", err)
		os.Exit(1)
	}
	notesDir = filepath.Join(home, ".notes")
	archiveDir = filepath.Join(notesDir, ".archive")
}

var rootCmd = &cobra.Command{
	Use:   "note",
	Short: "CLIマークダウンメモアプリ",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return ensureNotesDir()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func NotesDir() string   { return notesDir }
func ArchiveDir() string { return archiveDir }

func ensureNotesDir() error {
	for _, dir := range []string{notesDir, archiveDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("ディレクトリを作成できませんでした: %w", err)
		}
	}
	return nil
}
