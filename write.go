package main

import (
	"go.yaml.in/yaml/v3"
	"os"
	"path"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type Create struct {
	Title    string `json:"title"`
	Vault    string `json:"vault,omitempty"`
	Folder   string `json:"folder,omitempty"`
	Body     string `json:"body,omitempty"`
	Due      string `json:"due,omitempty"`
	Timezone string `json:"timezone,omitempty"`
	Allow    bool   `json:"allow_similar,omitempty"`
}
type Update struct {
	Target   Target  `json:"target"`
	Revision string  `json:"revision"`
	Status   string  `json:"status,omitempty" jsonschema:"open, in-progress, done or cancelled"`
	Due      any     `json:"due,omitempty" jsonschema:"YYYY-MM-DD or null to clear"`
	Title    string  `json:"title,omitempty"`
	Folder   *string `json:"folder,omitempty"`
	Body     *string `json:"body,omitempty"`
	Append   string  `json:"append,omitempty"`
	Progress string  `json:"progress,omitempty"`
	Archived *bool   `json:"archived,omitempty"`
	Timezone string  `json:"timezone,omitempty"`
	clearDue bool
}

func words(s string) map[string]bool {
	set := map[string]bool{}
	for _, w := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		set[w] = true
	}
	return set
}
func similar(a, b string) bool {
	x, y := words(a), words(b)
	shared := 0
	for w := range x {
		if y[w] {
			shared++
			if utf8.RuneCountInString(w) >= 6 && min(len(x), len(y)) <= 4 {
				return true
			}
		}
	}
	return strings.EqualFold(a, b) || shared > 0 && 3*shared >= len(x)+len(y)
}
func taskPath(dir, title string) (string, error) {
	n := strings.TrimSpace(title)
	if !validName(n) || marker(n+".md") || dir != "" && !safeFolder(dir) {
		return "", invalid
	}
	return path.Join(dir, n+".md"), nil
}
func safeFolder(dir string) bool {
	for _, n := range strings.Split(dir, "/") {
		if !validName(n) {
			return false
		}
	}
	return true
}
func load(r *os.Root, t Target) (*document, error) {
	if !strings.EqualFold(path.Ext(t.Path), ".md") {
		return nil, missing
	}
	raw, e := read(r, t.Path)
	if e != nil {
		return nil, e
	}
	info, e := r.Stat(t.Path)
	if e != nil {
		return nil, e
	}
	d, e := parse(t, raw, info.ModTime())
	if e == note {
		return nil, missing
	}
	return d, e
}
func (s *service) create(in Create) (object, error) {
	if in.Vault == "" {
		if len(s.vaults) != 1 {
			return nil, fail("ambiguous_scope", "Choose a vault.")
		}
		for k := range s.vaults {
			in.Vault = k
		}
	}
	if _, e := s.location(in.Timezone); e != nil {
		return nil, e
	}
	if in.Due != "" && !day(in.Due) {
		return nil, invalid
	}
	p, e := taskPath(in.Folder, in.Title)
	if e != nil {
		return nil, e
	}
	t := Target{in.Vault, p}
	r := s.vaults[in.Vault]
	unlock, e := lock(r)
	if e != nil {
		return nil, e
	}
	defer unlock()
	if e = check(r, in.Folder, true, true); e != nil {
		return nil, e
	}
	if !in.Allow {
		hits := []Summary{}
		e = walk(r, in.Folder, func(name string) error {
			if len(hits) < 5 && similar(in.Title, strings.TrimSuffix(path.Base(name), path.Ext(name))) {
				d, err := load(r, Target{in.Vault, name})
				if err == nil && !d.Archived && active(d.Status) {
					hits = append(hits, d.Summary)
				}
			}
			return nil
		})
		if e != nil && !os.IsNotExist(e) {
			return nil, e
		}
		if len(hits) > 0 {
			return object{"outcome": "similar", "candidates": hits}, nil
		}
	}
	now := time.Now().UTC()
	d, _ := parse(t, "---\ntags: [task]\nstatus: open\n---\n", now)
	d.body = "\n" + normalize(in.Body)
	stamp := now.Format(time.RFC3339)
	d.set("due", in.Due)
	d.set("dateCreated", stamp)
	raw, e := d.render(stamp, "Created task.")
	if e != nil {
		return nil, e
	}
	if e = save(r, "", p, "", raw); e != nil {
		return nil, e
	}
	d, e = load(r, t)
	if e != nil {
		return nil, e
	}
	return object{"outcome": "created", "task": d.Summary}, nil
}
func (s *service) update(in Update) (object, error) {
	z, e := s.location(in.Timezone)
	if e != nil {
		return nil, e
	}
	if in.Revision == "" || strings.ContainsAny(in.Progress, "\r\n") || in.Append != "" && in.Body != nil {
		return nil, invalid
	}
	t := in.Target
	r := s.vaults[t.Vault]
	unlock, e := lock(r)
	if e != nil {
		return nil, e
	}
	defer unlock()
	d, e := load(r, t)
	if e != nil {
		return nil, e
	}
	if d.Revision != in.Revision {
		return nil, conflict
	}
	if d.Archived && (in.Archived == nil || *in.Archived) {
		return nil, fail("invalid_input", "Restore this task before editing.")
	}
	now := time.Now()
	stamp := now.UTC().Format(time.RFC3339)
	changed := []string{}
	var events []string
	change := func(field, text string) {
		changed = append(changed, field)
		if text != "" {
			events = append(events, text)
		}
	}
	if in.Status != "" && in.Status != d.Status {
		if !statusOK(in.Status) {
			return nil, invalid
		}
		if in.Status == "done" {
			d.set("completedDate", now.In(z).Format(time.DateOnly))
		} else if d.Status == "done" {
			d.set("completedDate", "")
		}
		d.set("status", in.Status)
		change("status", "Status changed to "+in.Status+".")
	}
	if in.Due != nil || in.clearDue {
		v, ok := in.Due.(string)
		if !in.clearDue && (!ok || !day(v)) {
			return nil, invalid
		}
		if v != "" && (d.Due == nil || v != *d.Due) {
			d.set("due", v)
			change("due", "Due "+v+".")
		} else if in.clearDue && d.Due != nil {
			d.set("due", "")
			change("due", "Removed due date.")
		}
	}
	if in.Archived != nil && *in.Archived != d.Archived {
		tags := d.field("tags")
		if *in.Archived {
			tags.Content = append(tags.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "archived"})
			change("archived", "Archived.")
		} else {
			tags.Content = slices.DeleteFunc(tags.Content, func(n *yaml.Node) bool { return n.Value == "archived" })
			change("archived", "Restored.")
		}
	}
	dest := t
	if in.Title != "" || in.Folder != nil {
		title, dir := d.Title, folder(t.Path)
		if in.Title != "" && in.Title != title {
			title = in.Title
			change("title", "Renamed from "+d.Title+".")
		}
		if in.Folder != nil && *in.Folder != dir {
			dir = *in.Folder
			change("folder", "Moved from "+t.Path+".")
		}
		dest.Path, e = taskPath(dir, title)
		if e != nil {
			return nil, e
		}
	}
	if in.Body != nil {
		body := "\n" + normalize(*in.Body)
		if body != d.body {
			d.body = body
			change("body", "")
		}
	}
	if in.Append != "" {
		if !strings.HasSuffix(d.body, "\n\n") {
			d.body += "\n\n"
		}
		d.body += normalize(in.Append)
		change("append", "")
	}
	if in.Progress != "" {
		change("progress", in.Progress)
	}
	var entry any
	if len(changed) > 0 {
		summary := strings.Join(events, " ")
		if summary != "" {
			entry = stamp + " — " + summary
		}
		raw, e := d.render(stamp, summary)
		if e != nil {
			return nil, e
		}
		if _, e = parse(dest, raw, now); e != nil {
			return nil, unsafeEdit
		}
		if e = save(r, t.Path, dest.Path, in.Revision, raw); e != nil {
			return nil, e
		}
		d, e = load(r, dest)
		if e != nil {
			return nil, e
		}
	}
	return object{"task": d.Summary, "changed": changed, "activityEntry": entry}, nil
}
