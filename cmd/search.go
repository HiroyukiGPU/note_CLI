package cmd

import (
	"fmt"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "メモ内容を全文検索する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		notes, err := s.Search(args[0])
		if err != nil {
			return fmt.Errorf("検索に失敗しました: %w", err)
		}
		if len(notes) == 0 {
			fmt.Printf("'%s' に一致するメモはありません。\n", args[0])
			return nil
		}
		fmt.Printf("'%s' の検索結果 (%d件):\n", args[0], len(notes))
		for _, n := range notes {
			fmt.Printf("  %s\n", n.Title)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
