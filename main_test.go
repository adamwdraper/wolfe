package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func setup(t testing.TB) (*service, string) {
	t.Helper()
	d := t.TempDir()
	s := &service{map[string]*os.Root{}, time.UTC}
	if e := s.add("Home=" + d); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { s.vaults["Home"].Close() })
	return s, d
}
func TestBoundaries(t *testing.T) {
	s, dir := setup(t)
	os.Mkdir(filepath.Join(dir, "child"), 0700)
	if s.add("Child="+filepath.Join(dir, "child")) == nil {
		t.Fatal("overlap")
	}
	for _, p := range []string{"../bad", ".secret", "/abs", "x//y", "a/../b", "x\\y"} {
		if _, e := s.create(Create{Title: "Title", Folder: p}); e == nil {
			t.Fatal(p)
		}
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, "escape")); err == nil {
		if _, e := s.create(Create{Title: "Title", Folder: "escape"}); e == nil {
			t.Fatal("symlink")
		}
	}
	if _, e := s.create(Create{Title: "README"}); e == nil {
		t.Fatal("reserved")
	}
	if _, e := s.get(Get{Target: Target{"Missing", "A.md"}}); e != missing {
		t.Fatal(e)
	}
}
func TestCreateRace(t *testing.T) {
	s, _ := setup(t)
	var wg sync.WaitGroup
	results := make(chan string, 8)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, e := s.create(Create{Title: "Printer"})
			if e != nil {
				t.Error(e)
				return
			}
			results <- out["outcome"].(string)
		}()
	}
	wg.Wait()
	close(results)
	counts := map[string]int{}
	for v := range results {
		counts[v]++
	}
	if counts["created"] != 1 || counts["similar"] != 7 {
		t.Fatal(counts)
	}
}
func BenchmarkList(b *testing.B) {
	s, dir := setup(b)
	for i := 0; i < 10000; i++ {
		e := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%05d.md", i)), []byte("---\ntags: [task]\nstatus: open\n---\n\nExample body\n"), 0600)
		if e != nil {
			b.Fatal(e)
		}
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		o, e := s.list(List{})
		if e != nil || len(o["items"].([]Summary)) != 25 {
			b.Fatal(e)
		}
	}
}

func TestManualEdit(t *testing.T) {
	s, dir := setup(t)
	body := "---\ntags: [task, work]\nstatus: open\ncustom: keep # comment\n---\n\nAlready here\n"
	name := filepath.Join(dir, "Task.md")
	write := func(content string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(strings.ReplaceAll(content, "\n", "\r\n")), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(body)
	task := Target{"Home", "Task.md"}
	d, e := load(s.vaults["Home"], task)
	if e != nil {
		t.Fatal(e)
	}
	write(body + "More\n")
	if _, e = s.update(Update{Target: task, Revision: d.Revision, Status: "done"}); e != conflict {
		t.Fatal(e)
	}
	out, e := s.list(List{})
	if e != nil {
		t.Fatal(e)
	}
	item := out["items"].([]Summary)[0]
	_, e = s.update(Update{Target: task, Revision: item.Revision, Folder: new("Nested"), Status: "done"})
	if e != nil {
		t.Fatal(e)
	}
	after, e := os.ReadFile(filepath.Join(dir, "Nested", "Task.md"))
	if e != nil {
		t.Fatal(e)
	}
	for _, v := range []string{"More\r\n", "custom: keep # comment", "[task, work]", "status: done", "completedDate:"} {
		if !strings.Contains(string(after), v) {
			t.Fatal(string(after))
		}
	}
	if _, e = os.Stat(name); !os.IsNotExist(e) {
		t.Fatal("old file remains")
	}
}

func TestRecognition(t *testing.T) {
	s, dir := setup(t)
	for name, header := range map[string]string{"A": "tags: [task]\nstatus: open", "B": "tags:\n  - task\nstatus: in-progress", "C": "status: open", "D": "tags: [task]\nstatus: open\nstatus: done", "E": "tags: [task]\nstatus: open\ndue: 2025-02-29", "F": "tags: [task]\nstatus: cancelled"} {
		if e := os.WriteFile(filepath.Join(dir, name+".md"), []byte("---\n"+header+"\n---\n\n- [ ] hello\n"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	o, e := s.list(List{Limit: 1})
	if e != nil {
		t.Fatal(e)
	}
	if o["diagnostics"].(object)["count"] != 2 {
		t.Fatal(o)
	}
	next := o["nextCursor"].(string)
	if _, e = s.list(List{Limit: 1, Cursor: next, Status: "done"}); e == nil {
		t.Fatal("cursor accepted")
	}
	o, e = s.list(List{Limit: 1, Cursor: next})
	if e != nil || o["nextCursor"] != nil || o["items"].([]Summary)[0].Title != "B" {
		t.Fatal(o, e)
	}
	o, e = s.list(List{Status: "all", Query: "hello"})
	if e != nil || len(o["items"].([]Summary)) != 3 {
		t.Fatal(o, e)
	}
}

func TestFolderContext(t *testing.T) {
	s, dir := setup(t)
	name := filepath.Join(dir, "README.md")
	prefix := "---\ncustom: 42 # unchanged\n---\n"
	if err := os.WriteFile(name, []byte(prefix+"Before"), 0600); err != nil {
		t.Fatal(err)
	}
	revision := rev(prefix + "Before")
	if _, err := s.setContext(ContextEdit{"Home", "", "After", &revision}); err != nil {
		t.Fatal(err)
	}
	if raw, e := os.ReadFile(name); e != nil || string(raw) != prefix+"After" {
		t.Fatal(string(raw), e)
	}
	if _, err := s.setContext(ContextEdit{"Home", "", "Overwrite", &revision}); err != conflict {
		t.Fatal(err)
	}
}
