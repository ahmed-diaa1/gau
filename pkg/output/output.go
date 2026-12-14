package output

import (
	"io"
	"net/url"
	"path"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"
	jsoniter "github.com/json-iterator/go"
	"github.com/valyala/bytebufferpool"
)

type JSONResult struct {
	Url string `json:"url"`
}

// blacklist holds the --blacklist filter split into the two things it can
// match: file extensions and path prefixes. Keeping them apart means a run
// does not walk the whole list for every result.
type blacklist struct {
	extensions mapset.Set[string]
	paths      []string
}

func newBlacklist(entries mapset.Set[string]) blacklist {
	b := blacklist{extensions: mapset.NewThreadUnsafeSet[string]()}
	for _, entry := range entries.ToSlice() {
		e := strings.ToLower(strings.TrimSpace(entry))
		if e == "" {
			continue
		}
		if strings.HasPrefix(e, "/") {
			b.paths = append(b.paths, strings.TrimSuffix(e, "/"))
			continue
		}
		b.extensions.Add(strings.TrimPrefix(e, "."))
	}
	return b
}

// match reports whether u is filtered out. A path entry matches the path
// itself and anything below it, so /admin drops /admin and /admin/users but
// leaves /administrator alone.
func (b blacklist) match(u *url.URL) bool {
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(u.Path)), ".")
	if ext != "" && b.extensions.Contains(ext) {
		return true
	}
	p := strings.ToLower(u.Path)
	for _, entry := range b.paths {
		if p == entry || strings.HasPrefix(p, entry+"/") {
			return true
		}
	}
	return false
}

func WriteURLs(writer io.Writer, results <-chan string, blacklistMap mapset.Set[string], RemoveParameters bool) error {
	lastURL := mapset.NewThreadUnsafeSet[string]()
	bl := newBlacklist(blacklistMap)
	for result := range results {
		buf := bytebufferpool.Get()
		u, err := url.Parse(result)
		if err != nil {
			continue
		}
		if bl.match(u) {
			continue
		}

		if RemoveParameters {
			if lastURL.Contains(u.Host + u.Path) {
				continue // already seen this endpoint, skip duplicate params
			}
			lastURL.Add(u.Host + u.Path)
		}

		buf.B = append(buf.B, []byte(result)...)
		buf.B = append(buf.B, "\n"...)
		_, err = writer.Write(buf.B)
		if err != nil {
			return err
		}
		bytebufferpool.Put(buf)
	}
	return nil
}

func WriteURLsJSON(writer io.Writer, results <-chan string, blacklistMap mapset.Set[string], RemoveParameters bool) {
	var jr JSONResult
	enc := jsoniter.NewEncoder(writer)
	bl := newBlacklist(blacklistMap)
	lastURL := mapset.NewThreadUnsafeSet[string]()
	for result := range results {
		u, err := url.Parse(result)
		if err != nil {
			continue
		}
		if bl.match(u) {
			continue
		}
		if RemoveParameters {
			if lastURL.Contains(u.Host + u.Path) {
				continue
			}
			lastURL.Add(u.Host + u.Path)
		}
		jr.Url = result
		if err := enc.Encode(jr); err != nil {
			// todo: handle this error
			continue
		}
	}
}
