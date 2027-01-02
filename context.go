package main

import (
	"fmt"
	"go.yaml.in/yaml/v3"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
)

func (s *service) names() []string {
	var names []string
	for k := range s.vaults {
		names = append(names, k)
	}
	sort.Strings(names)
	return names
}

type Browse struct {
	Vault  string `json:"vault,omitempty"`
	Folder string `json:"folder,omitempty"`
}
type ContextEdit struct {
	Vault    string  `json:"vault"`
	Folder   string  `json:"folder"`
	Body     string  `json:"body"`
	Revision *string `json:"revision"`
}
type Get struct {
	Target  Target `json:"target"`
	Context string `json:"context,omitempty" jsonschema:"auto, full or none"`
	Cursor  string `json:"cursor,omitempty"`
}

func (s *service) browse(in Browse) (object, error) {
	if in.Vault == "" {
		if in.Folder != "" {
			return nil, invalid
		}
		a := []object{}
		for _, v := range s.names() {
			a = append(a, object{"vault": v, "owner": true, "shared": false})
		}
		return object{"vaults": a}, nil
	}
	r := s.vaults[in.Vault]
	if e := check(r, in.Folder, true, false); e != nil {
		return nil, e
	}
	entries, e := fs.ReadDir(r.FS(), path.Join(".", in.Folder))
	if e != nil {
		return nil, e
	}
	dirs := []string{}
	for _, f := range entries {
		if f.IsDir() && validName(f.Name()) {
			dirs = append(dirs, f.Name())
		}
	}
	res := object{"folders": dirs, "readme": nil, "revision": nil}
	raw, e := read(r, path.Join(in.Folder, "README.md"))
	if e == nil {
		res["readme"] = raw
		res["revision"] = rev(raw)
	} else if e != missing {
		return nil, e
	}
	return res, nil
}
func (s *service) setContext(in ContextEdit) (object, error) {
	r := s.vaults[in.Vault]
	unlock, e := lock(r)
	if e != nil {
		return nil, e
	}
	defer unlock()
	if e = check(r, in.Folder, true, true); e != nil {
		return nil, e
	}
	p := path.Join(in.Folder, "README.md")
	old, revision := "", ""
	data := in.Body
	if in.Revision != nil {
		old = p
		revision = *in.Revision
		raw, e := read(r, p)
		if e != nil {
			return nil, e
		}
		if rev(raw) != revision {
			return nil, conflict
		}
		if strings.HasPrefix(normalize(raw), "---\n") {
			header, _, e := splitHeader(normalize(raw))
			var props map[string]any
			if e != nil || yaml.Unmarshal([]byte(header), &props) != nil {
				return nil, unsafeEdit
			}
			if tags, ok := props["tags"].([]any); ok {
				for _, tag := range tags {
					if tag == "task" {
						return nil, unsafeEdit
					}
				}
			}
			newHeader, body, err := splitHeader(normalize(data))
			if err == nil && newHeader == header {
				data = body
			} else if err != note {
				return nil, unsafeEdit
			}
			data = "---\n" + header + "---\n" + normalize(data)
			if strings.Contains(raw, "\r\n") {
				data = strings.ReplaceAll(data, "\n", "\r\n")
			}
		} else if strings.HasPrefix(normalize(data), "---\n") {
			return nil, unsafeEdit
		}
	} else if strings.HasPrefix(normalize(data), "---\n") {
		return nil, unsafeEdit
	}
	if e = save(r, old, p, revision, data); e != nil {
		return nil, e
	}
	return object{"vault": in.Vault, "folder": in.Folder, "revision": rev(data)}, nil
}
func (s *service) get(in Get) (object, error) {
	if in.Context != "" && in.Context != "auto" && in.Context != "full" && in.Context != "none" {
		return nil, invalid
	}
	r := s.vaults[in.Target.Vault]
	d, e := load(r, in.Target)
	if e != nil {
		return nil, e
	}
	paths := []string{}
	if in.Context != "none" {
		for dir := folder(in.Target.Path); ; dir = folder(dir) {
			paths = append(paths, path.Join(dir, "README.md"))
			if dir == "" {
				break
			}
		}
	}
	budget := 4000
	contexts := []object{}
	key := fmt.Sprint(in.Target, in.Context, d.Revision)
	for _, p := range paths {
		text, e := read(r, p)
		if e == missing || os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, e
		}
		key += p + rev(text)
		chars := []rune(text)
		truncated := false
		if in.Context != "full" {
			if len(chars) > budget {
				chars = chars[:budget]
				truncated = true
			}
			budget -= len(chars)
		}
		contexts = append([]object{{"path": p, "text": string(chars), "truncated": truncated}}, contexts...)
	}
	entries := []string{}
	for line := range strings.SplitSeq(d.log, "\n") {
		if line != "" {
			entries = append(entries, strings.TrimPrefix(line, "- "))
		}
	}
	cut := in.Context != "full" && len(entries) > 5
	if cut {
		entries = entries[len(entries)-5:]
	}
	total := len([]rune(d.body))
	for _, v := range entries {
		total += len([]rune(v))
	}
	for _, v := range contexts {
		total += len([]rune(v["text"].(string)))
	}
	start, end, next, e := page(in.Cursor, rev(key), total, 32000)
	if e != nil {
		return nil, e
	}
	offset := 0
	segment := func(s string) string {
		a := []rune(s)
		left := max(0, start-offset)
		right := min(len(a), end-offset)
		offset += len(a)
		if left >= right {
			return ""
		}
		return string(a[left:right])
	}
	body := segment(d.body)
	activity := []string{}
	ctx := []object{}
	for _, v := range entries {
		if text := segment(v); text != "" {
			activity = append(activity, text)
		}
	}
	for _, v := range contexts {
		orig := v["text"].(string)
		text := segment(orig)
		if text != "" || orig == "" && start == 0 {
			v["text"] = text
			if text != orig {
				v["truncated"] = true
			}
			ctx = append(ctx, v)
		}
	}
	return object{"task": d.Summary, "body": body, "activity": activity, "activityTruncated": cut, "context": ctx, "nextCursor": next}, nil
}
