package cmd

import (
	"fmt"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/spf13/cobra"
)

var listTag string

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "メモ一覧を表示する",
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		notes, err := s.List(listTag)
		if err != nil {
			return fmt.Errorf("メモの一覧取得に失敗しました: %w", err)
		}
		if len(notes) == 0 {
			fmt.Println("メモがありません。")
			return nil
		}
		for _, n := range notes {
			tags := ""
			if len(n.Tags) > 0 {
				tags = fmt.Sprintf(" [%s]", joinTags(n.Tags))
			}
			fmt.Printf("  %s%s\n", n.Title, tags)
		}
		return nil
	},
}

func joinTags(tags []string) string {
	result := ""
	for i, t := range tags {
		if i > 0 {
			result += ", "
		}
		result += t
	}
	return result
}

func init() {
	listCmd.Flags().StringVarP(&listTag, "tag", "t", "", "タグでフィルタ")
	rootCmd.AddCommand(listCmd)
}
