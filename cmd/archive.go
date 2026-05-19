package cmd

import (
	"fmt"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/spf13/cobra"
)

var archiveCmd = &cobra.Command{
	Use:   "archive <name>",
	Short: "メモをアーカイブする",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		name := args[0]

		if err := s.Archive(name); err != nil {
			return fmt.Errorf("アーカイブに失敗しました: %w", err)
		}
		fmt.Printf("メモ '%s' をアーカイブしました。\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(archiveCmd)
}
