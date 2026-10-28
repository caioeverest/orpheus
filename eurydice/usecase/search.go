package usecase

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/caioeverest/orpheus/internal/domain"
)

// enrichLimit bounds how many top candidates are enriched with catalog metadata.
const enrichLimit = 8

type SearchResult struct {
	Candidate domain.VideoCandidate
	Metadata  domain.TrackMetadata
}

type SearchSongs struct {
	searcher domain.VideoSearcher
	metadata domain.MetadataProvider
}

func NewSearchSongs(searcher domain.VideoSearcher, metadata domain.MetadataProvider) *SearchSongs {
	return &SearchSongs{searcher: searcher, metadata: metadata}
}

// Search returns ranked candidates for query. Enrichment of the top results is
// best-effort and concurrent; a metadata miss never fails the search.
func (s *SearchSongs) Search(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	candidates, err := s.searcher.Search(ctx, withKaraoke(query), limit)
	if err != nil {
		return nil, err
	}

	// Surface karaoke (and especially karaoke + lyrics) videos first; ties keep
	// YouTube's original relevance order via the stable sort.
	sort.SliceStable(candidates, func(i, j int) bool {
		return candidatePriority(candidates[i]) > candidatePriority(candidates[j])
	})

	results := make([]SearchResult, len(candidates))
	for i := range candidates {
		results[i].Candidate = candidates[i]
	}

	var wg sync.WaitGroup
	for i := range candidates {
		if i >= enrichLimit {
			break
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := candidates[i]
			if meta, mErr := s.metadata.Lookup(ctx, "", c.Title, c.Duration); mErr == nil {
				results[i].Metadata = meta
			}
		}(i)
	}
	wg.Wait()

	return results, nil
}

func withKaraoke(query string) string {
	q := strings.TrimSpace(query)
	if strings.Contains(strings.ToLower(q), "karaoke") {
		return q
	}
	return q + " karaoke"
}

func candidatePriority(c domain.VideoCandidate) int {
	title := strings.ToLower(c.Title)
	p := 0
	if strings.Contains(title, "karaoke") {
		p += 2
	}
	if strings.Contains(title, "lyric") {
		p++
	}
	if c.IsKaraoke {
		p++
	}
	return p
}
