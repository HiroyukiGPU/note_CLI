package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/miyaderahiroyuki/note/store"
	"github.com/spf13/cobra"
	"github.com/yuin/goldmark"
)

var exportCmd = &cobra.Command{
	Use:   "export <name>",
	Short: "メモをHTMLとしてエクスポートする",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s := store.NewFileStore(NotesDir(), ArchiveDir())
		name := args[0]

		note, err := s.Get(name)
		if err != nil {
			return fmt.Errorf("メモ '%s' が見つかりません", name)
		}

		var buf bytes.Buffer
		if err := goldmark.Convert([]byte(note.Body), &buf); err != nil {
			return fmt.Errorf("Markdownの変換に失敗しました: %w", err)
		}

		html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="ja">
<head>
  <meta charset="UTF-8">
  <title>%s</title>
</head>
<body>
%s
</body>
</html>`, note.Title, buf.String())

		outPath := filepath.Join(".", name+".html")
		if err := os.WriteFile(outPath, []byte(html), 0644); err != nil {
			return fmt.Errorf("ファイルの書き込みに失敗しました: %w", err)
		}
		fmt.Printf("エクスポートしました: %s\n", outPath)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(exportCmd)
}
