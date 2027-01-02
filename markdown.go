package main

import (
	"errors"
	"fmt"
	"go.yaml.in/yaml/v3"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type Target struct {
	Vault string `json:"vault"`
	Path  string `json:"path"`
}
type Summary struct {
	Target   Target    `json:"target"`
	Title    string    `json:"title"`
	Status   string    `json:"status"`
	Due      *string   `json:"due"`
	Archived bool      `json:"archived"`
	Revision string    `json:"revision"`
	Modified time.Time `json:"modified"`
	Excerpt  string    `json:"excerpt,omitempty"`
}
type document struct {
	Summary
	mapping       *yaml.Node
	body, log, nl string
}

var note = errors.New("ordinary note")

func day(date string) bool { _, e := time.Parse(time.DateOnly, date); return e == nil }
func statusOK(s string) bool {
	return slices.Contains([]string{"open", "in-progress", "done", "cancelled"}, s)
}
func marker(s string) bool { return strings.EqualFold(path.Base(s), "README.md") }
func (d *document) field(k string) *yaml.Node {
	a := d.mapping.Content
	for i := 0; i < len(a); i += 2 {
		if a[i].Value == k {
			return a[i+1]
		}
	}
	return nil
}
func (d *document) set(k, v string) {
	a := d.mapping.Content
	for i := 0; i < len(a); i += 2 {
		if a[i].Value == k {
			if v == "" {
				d.mapping.Content = slices.Delete(a, i, i+2)
			} else {
				a[i+1].Value = v
			}
			return
		}
	}
	if v != "" {
		d.mapping.Content = append(a, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v})
	}
}
func normalize(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }
func splitHeader(s string) (string, string, error) {
	if !strings.HasPrefix(s, "---\n") {
		return "", s, note
	}
	off := 4
	for off <= len(s) {
		line, rest, more := strings.Cut(s[off:], "\n")
		if line == "---" {
			return s[4:off], rest, nil
		}
		if !more {
			break
		}
		off += len(line) + 1
	}
	return "", "", unsafeEdit
}
func splitBody(s string) (string, string, error) {
	var fence string
	off, activity := 0, -1
	for line := range strings.SplitSeq(s, "\n") {
		t := strings.TrimSpace(line)
		if fence != "" {
			if strings.HasPrefix(t, fence) && strings.Trim(t, fence[:1]) == "" {
				fence = ""
			}
		} else if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			fence = t[:len(t)-len(strings.TrimLeft(t, t[:1]))]
		} else if t == "## Activity" {
			if activity >= 0 {
				return "", "", unsafeEdit
			}
			activity = off
		} else if activity >= 0 && t != "" && !strings.HasPrefix(t, "- ") {
			return "", "", unsafeEdit
		}
		off += len(line) + 1
	}
	if fence != "" {
		return "", "", unsafeEdit
	}
	if activity < 0 {
		return s, "", nil
	}
	_, log, _ := strings.Cut(s[activity:], "\n")
	return s[:activity], log, nil
}
func parse(t Target, raw string, mod time.Time) (*document, error) {
	if !utf8.ValidString(raw) {
		return nil, unsafeEdit
	}
	header, body, e := splitHeader(normalize(raw))
	if e != nil {
		return nil, e
	}
	var tree yaml.Node
	if yaml.Unmarshal([]byte(header), &tree) != nil || len(tree.Content) != 1 || tree.Content[0].Kind != yaml.MappingNode {
		return nil, unsafeEdit
	}
	d := &document{mapping: tree.Content[0], nl: "\n"}
	if strings.Contains(raw, "\r\n") {
		d.nl = "\r\n"
	}
	tags := d.field("tags")
	if tags == nil || tags.Kind != yaml.SequenceNode {
		return nil, note
	}
	found := false
	for _, n := range tags.Content {
		if n.Kind != yaml.ScalarNode {
			return nil, unsafeEdit
		}
		found = found || n.Value == "task"
		d.Archived = d.Archived || n.Value == "archived"
	}
	if !found {
		return nil, note
	}
	if marker(t.Path) {
		return nil, unsafeEdit
	}
	d.Target = t
	d.Modified = mod.UTC()
	d.Title = strings.TrimSuffix(path.Base(t.Path), path.Ext(t.Path))
	a := d.mapping.Content
	seen := map[string]bool{}
	for i := 0; i < len(a); i += 2 {
		k, v := a[i].Value, a[i+1]
		if seen[k] || a[i].Kind != yaml.ScalarNode || k == "<<" {
			return nil, unsafeEdit
		}
		seen[k] = true
		switch k {
		case "status":
			d.Status = v.Value
		case "due", "completedDate":
			if !day(v.Value) {
				return nil, unsafeEdit
			}
			if k == "due" {
				d.Due = &v.Value
			}
		case "dateCreated", "dateModified":
			z, e := time.Parse(time.RFC3339, v.Value)
			if e != nil {
				return nil, unsafeEdit
			}
			if k == "dateModified" && z.After(mod) {
				d.Modified = z.UTC()
			}
		default:
			continue
		}
		if v.Kind != yaml.ScalarNode || v.Anchor != "" {
			return nil, unsafeEdit
		}
	}
	if !statusOK(d.Status) {
		return nil, unsafeEdit
	}
	d.body, d.log, e = splitBody(body)
	if e != nil {
		return nil, e
	}
	d.Revision = rev(raw)
	return d, nil
}
func (d *document) render(now string, entry string) (string, error) {
	if _, log, e := splitBody(d.body); e != nil || log != "" || strings.HasSuffix(strings.TrimSpace(d.body), "## Activity") {
		return "", unsafeEdit
	}
	d.set("dateModified", now)
	h, e := yaml.Marshal(d.mapping)
	if e != nil {
		return "", unsafeEdit
	}
	out := "---\n" + string(h) + "---\n" + d.body
	if entry != "" {
		if d.log != "" && !strings.HasSuffix(d.log, "\n") {
			d.log += "\n"
		}
		d.log += fmt.Sprintf("- %s — %s\n", now, entry)
	}
	if d.log != "" {
		if !strings.HasSuffix(out, "\n\n") {
			out += "\n"
			if !strings.HasSuffix(out, "\n\n") {
				out += "\n"
			}
		}
		out += "## Activity\n" + d.log
	}
	return strings.ReplaceAll(out, "\n", d.nl), nil
}
