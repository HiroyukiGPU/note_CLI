package store

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Note struct {
	Title    string    `yaml:"title"`
	Tags     []string  `yaml:"tags"`
	Created  time.Time `yaml:"created"`
	Updated  time.Time `yaml:"updated"`
	Archived bool      `yaml:"archived"`
	Body     string    `yaml:"-"`
	Path     string    `yaml:"-"`
}

type Store interface {
	Create(name string) (*Note, error)
	Get(name string) (*Note, error)
	Save(note *Note) error
	Delete(name string) error
	List(tag string) ([]*Note, error)
	Search(query string) ([]*Note, error)
	AddTag(name, tag string) error
	Archive(name string) error
}

type FileStore struct {
	dir     string
	archive string
}

func NewFileStore(dir, archive string) Store {
	return &FileStore{dir: dir, archive: archive}
}

func (s *FileStore) path(name string) string {
	return filepath.Join(s.dir, name+".md")
}

func (s *FileStore) Create(name string) (*Note, error) {
	note := &Note{
		Title:   name,
		Tags:    []string{},
		Created: time.Now().UTC(),
		Updated: time.Now().UTC(),
		Body:    "",
	}
	note.Path = s.path(name)
	if err := s.Save(note); err != nil {
		return nil, err
	}
	return note, nil
}

func (s *FileStore) Get(name string) (*Note, error) {
	p := s.path(name)
	data, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	note, err := Unmarshal(data)
	if err != nil {
		return nil, err
	}
	note.Path = p
	return note, nil
}

func (s *FileStore) Save(note *Note) error {
	note.Updated = time.Now().UTC()
	data, err := Marshal(note)
	if err != nil {
		return err
	}
	return os.WriteFile(note.Path, data, 0644)
}

func (s *FileStore) Delete(name string) error {
	return os.Remove(s.path(name))
}

func (s *FileStore) List(tag string) ([]*Note, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var notes []*Note
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		name := strings.TrimSuffix(e.Name(), ".md")
		note, err := s.Get(name)
		if err != nil {
			continue
		}
		if tag != "" && !containsTag(note.Tags, tag) {
			continue
		}
		notes = append(notes, note)
	}
	return notes, nil
}

func (s *FileStore) Search(query string) ([]*Note, error) {
	all, err := s.List("")
	if err != nil {
		return nil, err
	}
	var result []*Note
	q := strings.ToLower(query)
	for _, n := range all {
		if strings.Contains(strings.ToLower(n.Body), q) ||
			strings.Contains(strings.ToLower(n.Title), q) {
			result = append(result, n)
		}
	}
	return result, nil
}

func (s *FileStore) AddTag(name, tag string) error {
	note, err := s.Get(name)
	if err != nil {
		return err
	}
	if containsTag(note.Tags, tag) {
		return nil
	}
	note.Tags = append(note.Tags, tag)
	return s.Save(note)
}

func (s *FileStore) Archive(name string) error {
	src := s.path(name)
	dst := filepath.Join(s.archive, name+".md")
	if err := os.MkdirAll(s.archive, 0755); err != nil {
		return err
	}
	return os.Rename(src, dst)
}

func containsTag(tags []string, tag string) bool {
	for _, t := range tags {
		if t == tag {
			return true
		}
	}
	return false
}

const separator = "---\n"

func Marshal(note *Note) ([]byte, error) {
	type frontMatter struct {
		Title    string    `yaml:"title"`
		Tags     []string  `yaml:"tags"`
		Created  time.Time `yaml:"created"`
		Updated  time.Time `yaml:"updated"`
		Archived bool      `yaml:"archived"`
	}
	fm := frontMatter{
		Title:    note.Title,
		Tags:     note.Tags,
		Created:  note.Created,
		Updated:  note.Updated,
		Archived: note.Archived,
	}
	fmBytes, err := yaml.Marshal(fm)
	if err != nil {
		return nil, fmt.Errorf("front matter のシリアライズに失敗: %w", err)
	}
	var buf bytes.Buffer
	buf.WriteString(separator)
	buf.Write(fmBytes)
	buf.WriteString(separator)
	if note.Body != "" {
		buf.WriteString("\n")
		buf.WriteString(note.Body)
	}
	return buf.Bytes(), nil
}

func Unmarshal(data []byte) (*Note, error) {
	s := string(data)
	if !strings.HasPrefix(s, separator) {
		return &Note{Body: s}, nil
	}
	rest := s[len(separator):]
	idx := strings.Index(rest, separator)
	if idx < 0 {
		return nil, fmt.Errorf("front matter の終端が見つかりません")
	}
	fmStr := rest[:idx]
	body := strings.TrimPrefix(rest[idx+len(separator):], "\n")

	type frontMatter struct {
		Title    string    `yaml:"title"`
		Tags     []string  `yaml:"tags"`
		Created  time.Time `yaml:"created"`
		Updated  time.Time `yaml:"updated"`
		Archived bool      `yaml:"archived"`
	}
	var fm frontMatter
	if err := yaml.Unmarshal([]byte(fmStr), &fm); err != nil {
		return nil, fmt.Errorf("front matter のパースに失敗: %w", err)
	}
	return &Note{
		Title:    fm.Title,
		Tags:     fm.Tags,
		Created:  fm.Created,
		Updated:  fm.Updated,
		Archived: fm.Archived,
		Body:     body,
	}, nil
}
