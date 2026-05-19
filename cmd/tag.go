package cmd

import (
	"fmt"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/spf13/cobra"
)

var tagCmd = &cobra.Command{
	Use:   "tag <name> <tag>",
	Short: "メモにタグを追加する",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		name, tag := args[0], args[1]

		if err := s.AddTag(name, tag); err != nil {
			return fmt.Errorf("タグの追加に失敗しました: %w", err)
		}
		fmt.Printf("メモ '%s' にタグ '%s' を追加しました。\n", name, tag)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(tagCmd)
}
