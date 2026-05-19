package git_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/miyaderahiroyuki/note/git"
)

func TestGoGit_InitAndPush(t *testing.T) {
	// bare リポジトリをリモートとして作成
	remoteDir := t.TempDir()
	_, err := git.InitBare(remoteDir)
	if err != nil {
		t.Fatal(err)
	}

	// ローカルリポジトリを作成
	localDir := t.TempDir()
	// ダミーファイルを追加
	if err := os.WriteFile(filepath.Join(localDir, "test.md"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	g, err := git.New(localDir)
	if err != nil {
		t.Fatal(err)
	}

	if err := g.Init("file://" + remoteDir); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	if err := g.Push(); err != nil {
		t.Fatalf("Push failed: %v", err)
	}
}

func TestGoGit_Pull(t *testing.T) {
	// bare リポジトリをリモートとして作成
	remoteDir := t.TempDir()
	_, err := git.InitBare(remoteDir)
	if err != nil {
		t.Fatal(err)
	}

	// ローカルリポジトリを初期化・pushしてからpull
	localDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(localDir, "test.md"), []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	g, err := git.New(localDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Init("file://" + remoteDir); err != nil {
		t.Fatal(err)
	}
	if err := g.Push(); err != nil {
		t.Fatal(err)
	}

	// pull は最新なので ErrNoChange 相当が期待される（エラーなし）
	if err := g.Pull(); err != nil {
		t.Fatalf("Pull failed: %v", err)
	}
}
