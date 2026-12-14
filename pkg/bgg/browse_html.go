package bgg

import (
	"fmt"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type BrowseRankRow struct {
	Rank int
	ID   int64
	Name string
}

var (
	reCollectionChunks = regexp.MustCompile(`(?i)collection_rank`)
	reRankViewSource   = regexp.MustCompile(`name</span>="<a class="attribute-value">(\d+)</a>"`)
	reRankPlain        = regexp.MustCompile(`<a\s+name="(\d+)"`)
	reBoardgameID      = regexp.MustCompile(`/boardgame/(\d+)/`)
	reNameViewSource   = regexp.MustCompile(`class=['"]primary['"]\s*&gt;</span><span>([^<]+)</span>`)
	reNamePlain        = regexp.MustCompile(`class=['"]primary['"][^>]*>([^<]+)<`)
)

// ParseBrowseBoardgameHTML extracts boardgame id and BGG rank from a browse/boardgame HTML
// page (saved page source or Firefox view-source wrapper).
func ParseBrowseBoardgameHTML(r io.Reader) ([]BrowseRankRow, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	text := string(raw)

	parts := reCollectionChunks.Split(text, -1)
	if len(parts) <= 1 {
		return nil, fmt.Errorf("no collection_rank rows found")
	}

	out := []BrowseRankRow{}
	seen := map[int64]struct{}{}

	for _, part := range parts[1:] {
		rank, ok := rankFromChunk(part)
		if !ok {
			continue
		}
		m := reBoardgameID.FindStringSubmatch(part)
		if m == nil {
			continue
		}
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || id == 0 {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}

		name := ""
		if nm := reNameViewSource.FindStringSubmatch(part); len(nm) > 1 {
			name = strings.TrimSpace(nm[1])
		} else if nm := reNamePlain.FindStringSubmatch(part); len(nm) > 1 {
			name = strings.TrimSpace(nm[1])
		}

		out = append(out, BrowseRankRow{Rank: rank, ID: id, Name: name})
	}

	if len(out) == 0 {
		return nil, fmt.Errorf("no boardgame rows parsed")
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].Rank == out[j].Rank {
			return out[i].ID < out[j].ID
		}
		return out[i].Rank < out[j].Rank
	})

	return out, nil
}

func rankFromChunk(part string) (int, bool) {
	if m := reRankViewSource.FindStringSubmatch(part); len(m) > 1 {
		n, err := strconv.Atoi(m[1])
		if err == nil {
			return n, true
		}
	}
	if m := reRankPlain.FindStringSubmatch(part); len(m) > 1 {
		n, err := strconv.Atoi(m[1])
		if err == nil {
			return n, true
		}
	}
	return 0, false
}