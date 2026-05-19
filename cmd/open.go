package cmd

import (
	"fmt"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/miyaderahiroyuki/note/tui"
	"github.com/spf13/cobra"
)

var openCmd = &cobra.Command{
	Use:   "open <name>",
	Short: "既存のメモを開く",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		name := args[0]

		note, err := s.Get(name)
		if err != nil {
			return fmt.Errorf("メモ '%s' が見つかりません", name)
		}

		return tui.Open(note, s.Save)
	},
}

func init() {
	rootCmd.AddCommand(openCmd)
}
