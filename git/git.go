package git

import (
	"errors"
	"fmt"
	"time"

	gogit "github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/object"
)

type Git interface {
	Init(remoteURL string) error
	Push() error
	Pull() error
}

type GoGit struct {
	dir  string
	repo *gogit.Repository
}

func New(dir string) (*GoGit, error) {
	repo, err := gogit.PlainOpen(dir)
	if err != nil && !errors.Is(err, gogit.ErrRepositoryNotExists) {
		return nil, fmt.Errorf("リポジトリを開けませんでした: %w", err)
	}
	return &GoGit{dir: dir, repo: repo}, nil
}

// InitBare はテスト用のbareリポジトリを作成する
func InitBare(dir string) (*gogit.Repository, error) {
	return gogit.PlainInit(dir, true)
}

func (g *GoGit) Init(remoteURL string) error {
	repo, err := gogit.PlainInit(g.dir, false)
	if err != nil && !errors.Is(err, gogit.ErrRepositoryAlreadyExists) {
		return fmt.Errorf("git init に失敗しました: %w", err)
	}
	if errors.Is(err, gogit.ErrRepositoryAlreadyExists) {
		repo, err = gogit.PlainOpen(g.dir)
		if err != nil {
			return fmt.Errorf("リポジトリを開けませんでした: %w", err)
		}
	}
	g.repo = repo

	// リモートを設定
	_, err = repo.CreateRemote(&config.RemoteConfig{
		Name: "origin",
		URLs: []string{remoteURL},
	})
	if err != nil && !errors.Is(err, gogit.ErrRemoteExists) {
		return fmt.Errorf("リモートの設定に失敗しました: %w", err)
	}
	return nil
}

func (g *GoGit) Push() error {
	if g.repo == nil {
		return fmt.Errorf("git リポジトリが初期化されていません。note sync init <url> を実行してください")
	}

	wt, err := g.repo.Worktree()
	if err != nil {
		return fmt.Errorf("worktree を取得できませんでした: %w", err)
	}

	if err := wt.AddWithOptions(&gogit.AddOptions{All: true}); err != nil {
		return fmt.Errorf("git add に失敗しました: %w", err)
	}

	status, err := wt.Status()
	if err != nil {
		return fmt.Errorf("status の取得に失敗しました: %w", err)
	}
	if status.IsClean() {
		fmt.Println("変更なし。pushをスキップします。")
		return nil
	}

	_, err = wt.Commit("note: sync notes", &gogit.CommitOptions{
		Author: &object.Signature{
			Name:  "note",
			Email: "note@localhost",
			When:  time.Now(),
		},
	})
	if err != nil {
		return fmt.Errorf("commit に失敗しました: %w", err)
	}

	err = g.repo.Push(&gogit.PushOptions{RemoteName: "origin"})
	if err != nil && !errors.Is(err, gogit.NoErrAlreadyUpToDate) {
		return fmt.Errorf("push に失敗しました: %w", err)
	}
	return nil
}

func (g *GoGit) Pull() error {
	if g.repo == nil {
		return fmt.Errorf("git リポジトリが初期化されていません。note sync init <url> を実行してください")
	}

	wt, err := g.repo.Worktree()
	if err != nil {
		return fmt.Errorf("worktree を取得できませんでした: %w", err)
	}

	err = wt.Pull(&gogit.PullOptions{RemoteName: "origin"})
	if err != nil && !errors.Is(err, gogit.NoErrAlreadyUpToDate) {
		if err.Error() == "merge conflict" {
			return fmt.Errorf("マージ競合が発生しました。~/.notes/ で手動解決してください")
		}
		return fmt.Errorf("pull に失敗しました: %w", err)
	}
	return nil
}
