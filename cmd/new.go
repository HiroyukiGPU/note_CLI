package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/miyaderahiroyuki/note/tui"
	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new <name>",
	Short: "新しいメモを作成する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		name := args[0]

		if _, err := os.Stat(filepath.Join(NotesDir(), name+".md")); err == nil {
			return fmt.Errorf("メモ '%s' は既に存在します。note open %s を使ってください", name, name)
		}

		note, err := s.Create(name)
		if err != nil {
			return fmt.Errorf("メモを作成できませんでした: %w", err)
		}

		return tui.Open(note, s.Save)
	},
}

func init() {
	rootCmd.AddCommand(newCmd)
}
