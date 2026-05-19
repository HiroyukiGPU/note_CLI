package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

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

func NotesDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}
	return filepath.Join(home, ".notes")
}

func ArchiveDir() string {
	return filepath.Join(NotesDir(), ".archive")
}

func ensureNotesDir() error {
	for _, dir := range []string{NotesDir(), ArchiveDir()} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("ディレクトリを作成できませんでした: %w", err)
		}
	}
	return nil
}
