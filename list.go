package main

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

type List struct {
	Vault   string `json:"vault,omitempty"`
	Folder  string `json:"folder,omitempty"`
	Topic   string `json:"topic,omitempty"`
	Query   string `json:"query,omitempty"`
	Status  string `json:"status,omitempty" jsonschema:"active (default), all, open, in-progress, done or cancelled"`
	Archive string `json:"archive,omitempty" jsonschema:"exclude, include or only"`
	View    string `json:"view,omitempty" jsonschema:"list, today or recent"`
	From    string `json:"due_from,omitempty"`
	To      string `json:"due_to,omitempty"`
	Changed string `json:"changed_on,omitempty"`
	Zone    string `json:"timezone,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	Cursor  string `json:"cursor,omitempty"`
}

func active(s string) bool { return s == "open" || s == "in-progress" }
func walk(r *os.Root, dir string, visit func(string) error) error {
	return fs.WalkDir(r.FS(), path.Join(".", dir), func(p string, f fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if p != "." && !validName(f.Name()) {
			if f.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if f.Type().IsRegular() && strings.EqualFold(path.Ext(p), ".md") {
			return visit(p)
		}
		return nil
	})
}

type Scope struct {
	Vault  string `json:"vault"`
	Folder string `json:"folder"`
	Shared bool   `json:"shared"`
}

func (s *service) scopes(in List) ([]Scope, string, error) {
	var scopes, exact, partial []Scope
	if in.Vault == "" && in.Folder != "" {
		return nil, "", invalid
	}
	for _, v := range s.names() {
		if in.Vault != "" && v != in.Vault {
			continue
		}
		r := s.vaults[v]
		if e := check(r, in.Folder, true, false); e != nil {
			return nil, "", e
		}
		scopes = append(scopes, Scope{v, in.Folder, false})
		if in.Topic == "" {
			continue
		}
		e := fs.WalkDir(r.FS(), path.Join(".", in.Folder), func(p string, f fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if p == "." || !f.IsDir() {
				return nil
			}
			if !validName(f.Name()) {
				return fs.SkipDir
			}
			if strings.EqualFold(f.Name(), in.Topic) {
				exact = append(exact, Scope{v, p, false})
			} else if strings.Contains(strings.ToLower(f.Name()), strings.ToLower(in.Topic)) {
				partial = append(partial, Scope{v, p, false})
			}
			return nil
		})
		if e != nil {
			return nil, "", e
		}
	}
	if len(scopes) == 0 {
		return nil, "", missing
	}
	if in.Topic == "" {
		return scopes, "scope", nil
	}
	if len(exact) > 0 {
		partial = exact
	}
	if len(partial) > 1 {
		return nil, "", fail("ambiguous_scope", fmt.Sprintf("Choose a matching folder: %v", partial[:min(len(partial), 8)]))
	}
	if len(partial) == 1 {
		return partial, "folder", nil
	}
	return scopes, "text", nil
}
func page(cursor, key string, total, limit int) (int, int, any, error) {
	start := 0
	if cursor != "" {
		prefix, num, _ := strings.Cut(cursor, ":")
		n, e := strconv.Atoi(num)
		if prefix != key || e != nil || n < 1 || n >= total {
			return 0, 0, nil, fail("invalid_cursor", "Restart this query.")
		}
		start = n
	}
	end := min(total, start+limit)
	if end < total {
		return start, end, key + ":" + strconv.Itoa(end), nil
	}
	return start, end, nil, nil
}
func (s *service) list(in List) (object, error) {
	z, e := s.location(in.Zone)
	if e != nil {
		return nil, e
	}
	today := time.Now().In(z).Format(time.DateOnly)
	for _, v := range []string{in.From, in.To, in.Changed} {
		if v != "" && !day(v) {
			return nil, invalid
		}
	}
	if in.Limit == 0 {
		in.Limit = 25
	}
	if in.Limit < 1 || in.Limit > 100 || in.Status != "" && in.Status != "active" && in.Status != "all" && !statusOK(in.Status) || in.View != "" && in.View != "list" && in.View != "recent" && in.View != "today" || in.Archive != "" && in.Archive != "include" && in.Archive != "exclude" && in.Archive != "only" {
		return nil, invalid
	}
	scopes, by, e := s.scopes(in)
	if e != nil {
		return nil, e
	}
	items := []Summary{}
	examples := []object{}
	bad := 0
	for _, sc := range scopes {
		r := s.vaults[sc.Vault]
		var paths []string
		e = walk(r, sc.Folder, func(p string) error { paths = append(paths, p); return nil })
		if e != nil {
			return nil, e
		}
		scan(r, sc.Vault, paths, in.Query != "" || by == "text", func(p string, d *document, err error) {
			t := Target{sc.Vault, p}
			if err == note || err == missing {
				return
			}
			if err != nil {
				bad++
				if len(examples) < 5 {
					examples = append(examples, object{"target": t, "reason": "Unreadable file or invalid task format"})
				}
				return
			}
			if in.Archive != "include" && d.Archived != (in.Archive == "only") {
				return
			}
			switch in.Status {
			case "", "active":
				if !active(d.Status) {
					return
				}
			case "all":
			default:
				if in.Status != d.Status {
					return
				}
			}
			if in.Changed != "" && d.Modified.In(z).Format(time.DateOnly) != in.Changed {
				return
			}
			if in.From != "" && (d.Due == nil || *d.Due < in.From) || in.To != "" && (d.Due == nil || *d.Due > in.To) {
				return
			}
			if in.View == "today" && (!active(d.Status) || d.Status != "in-progress" && (d.Due == nil || *d.Due > today)) {
				return
			}
			queries := []string{in.Query}
			if by == "text" {
				queries = append(queries, in.Topic)
			}
			for _, q := range queries {
				if q == "" {
					continue
				}
				q = strings.ToLower(q)
				if strings.Contains(strings.ToLower(p), q) {
					continue
				}
				body := d.body + "\n" + d.log
				lower := strings.ToLower(body)
				i := strings.Index(lower, q)
				if i < 0 {
					return
				}
				start := max(0, len([]rune(lower[:i]))-40)
				chars := []rune(body)
				d.Excerpt = string(chars[start:min(start+160, len(chars))])
			}
			items = append(items, d.Summary)
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if in.View == "recent" {
			return a.Modified.After(b.Modified)
		}
		if b.Due == nil {
			return a.Due != nil
		}
		return a.Due != nil && *a.Due < *b.Due
	})
	cursor := in.Cursor
	in.Cursor = ""
	key := rev(fmt.Sprintf("%#v%v", in, scopes))
	start, end, next, e := page(cursor, key, len(items), in.Limit)
	if e != nil {
		return nil, e
	}
	for i := start; i < end; i++ {
		item := &items[i]
		d, err := load(s.vaults[item.Target.Vault], item.Target)
		if err == unsafeEdit {
			bad++
			if len(examples) < 5 {
				examples = append(examples, object{"target": item.Target, "reason": "Cannot safely parse task body"})
			}
			item.Revision = ""
			continue
		}
		if err != nil || !item.Modified.Equal(d.Modified) || item.Status != d.Status || item.Archived != d.Archived {
			return nil, conflict
		}
		item.Revision = d.Revision
	}
	pageItems := slices.DeleteFunc(items[start:end], func(v Summary) bool { return v.Revision == "" })
	return object{"scope": scopes, "matchedBy": by, "items": pageItems, "nextCursor": next, "timezone": z.String(), "diagnostics": object{"count": bad, "examples": examples}}, nil
}
