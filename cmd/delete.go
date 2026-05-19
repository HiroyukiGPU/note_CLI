package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "メモを削除する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		name := args[0]

		if _, err := s.Get(name); err != nil {
			return fmt.Errorf("メモ '%s' が見つかりません", name)
		}

		fmt.Printf("メモ '%s' を削除しますか？ (y/N): ", name)
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))
		if input != "y" {
			fmt.Println("キャンセルしました。")
			return nil
		}

		if err := s.Delete(name); err != nil {
			return fmt.Errorf("削除に失敗しました: %w", err)
		}
		fmt.Printf("メモ '%s' を削除しました。\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}
