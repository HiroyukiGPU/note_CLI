package cmd

import (
	"fmt"

	notegit "github.com/miyaderahiroyuki/note/git"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "git同期コマンド",
}

var syncInitCmd = &cobra.Command{
	Use:   "init <remote-url>",
	Short: "~/.notes/ を git リポジトリとして初期化しリモートを設定する",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		g, err := notegit.New(NotesDir())
		if err != nil {
			return fmt.Errorf("git の初期化に失敗しました: %w", err)
		}
		if err := g.Init(args[0]); err != nil {
			return fmt.Errorf("sync init に失敗しました: %w", err)
		}
		fmt.Printf("~/.notes/ を git リポジトリとして初期化しました。リモート: %s\n", args[0])
		return nil
	},
}

var syncPushCmd = &cobra.Command{
	Use:   "push",
	Short: "メモをリモートにpushする",
	RunE: func(cmd *cobra.Command, args []string) error {
		g, err := notegit.New(NotesDir())
		if err != nil {
			return fmt.Errorf("git の初期化に失敗しました: %w", err)
		}
		if err := g.Push(); err != nil {
			return fmt.Errorf("push に失敗しました: %w", err)
		}
		fmt.Println("pushが完了しました。")
		return nil
	},
}

var syncPullCmd = &cobra.Command{
	Use:   "pull",
	Short: "リモートからメモをpullする",
	RunE: func(cmd *cobra.Command, args []string) error {
		g, err := notegit.New(NotesDir())
		if err != nil {
			return fmt.Errorf("git の初期化に失敗しました: %w", err)
		}
		if err := g.Pull(); err != nil {
			return fmt.Errorf("pull に失敗しました: %w", err)
		}
		fmt.Println("pullが完了しました。")
		return nil
	},
}

func init() {
	syncCmd.AddCommand(syncInitCmd, syncPushCmd, syncPullCmd)
	rootCmd.AddCommand(syncCmd)
}
