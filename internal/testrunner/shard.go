package testrunner

import (
	"encoding/json"
	"os"
	"sort"
)

// Item is a test file with a relative cost.
type Item struct {
	Path   string
	Weight float64
	Solo   bool
}

// Job is one tester process: the files it runs, all from one compiled chunk.
type Job struct {
	Files []string
	Chunk int
}

// Weights costs each file by its previous duration when known, else by size
// scaled to seconds with the ratio observed on the files that have timings.
func Weights(files []TestFile, timings map[string]float64) []Item {
	var knownSecs, knownBytes float64
	for _, f := range files {
		if d, ok := timings[f.Path]; ok {
			knownSecs += d
			knownBytes += float64(f.Size)
		}
	}
	ratio := 1.0
	if knownBytes > 0 && knownSecs > 0 {
		ratio = knownSecs / knownBytes
	}
	items := make([]Item, len(files))
	for i, f := range files {
		w := float64(f.Size) * ratio
		if d, ok := timings[f.Path]; ok {
			w = d
		}
		items[i] = Item{Path: f.Path, Weight: w, Solo: f.Fonts}
	}
	return items
}

// SplitChunks cuts items, in path order, into the fewest chunks of at most
// size items, of nearly equal length. A size under 1 keeps one chunk.
func SplitChunks(items []Item, size int) [][]Item {
	if len(items) == 0 {
		return nil
	}
	sorted := append([]Item(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	n := 1
	if size > 0 {
		n = 1 + (len(sorted)-1)/size
	}
	chunks := make([][]Item, 0, n)
	for i := 0; i < n; i++ {
		chunks = append(chunks, sorted[i*len(sorted)/n:(i+1)*len(sorted)/n])
	}
	return chunks
}

// PlanJobs turns chunks into the queue testers pull from, in chunk order. Each
// chunk's ordinary files are balanced over k jobs (more when a job would hold
// over batch files), the longest first. A solo item gets its own job after
// them. A fresh tester per job bounds what a long-lived one accumulates.
func PlanJobs(chunks [][]Item, k, batch int) []Job {
	if k < 1 {
		k = 1
	}
	var jobs []Job
	for c, items := range chunks {
		var normal, solo []Item
		for _, it := range items {
			if it.Solo {
				solo = append(solo, it)
			} else {
				normal = append(normal, it)
			}
		}
		byWeight := func(s []Item) {
			sort.SliceStable(s, func(i, j int) bool {
				if s[i].Weight != s[j].Weight {
					return s[i].Weight > s[j].Weight
				}
				return s[i].Path < s[j].Path
			})
		}
		byWeight(normal)
		byWeight(solo)
		bins := min(len(normal), k)
		if batch > 0 && len(normal) > 0 {
			bins = max(bins, 1+(len(normal)-1)/batch)
		}
		load := make([]float64, bins)
		files := make([][]string, bins)
		for _, it := range normal {
			best := -1
			for i := range load {
				if batch > 0 && len(files[i]) >= batch {
					continue
				}
				if best < 0 || load[i] < load[best] || (load[i] == load[best] && len(files[i]) < len(files[best])) {
					best = i
				}
			}
			load[best] += it.Weight
			files[best] = append(files[best], it.Path)
		}
		order := make([]int, bins)
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool { return load[order[a]] > load[order[b]] })
		for _, i := range order {
			jobs = append(jobs, Job{Files: files[i], Chunk: c})
		}
		for _, it := range solo {
			jobs = append(jobs, Job{Files: []string{it.Path}, Chunk: c})
		}
	}
	return jobs
}

// LoadTimings reads per-file seconds saved by an earlier run.
func LoadTimings(path string) map[string]float64 {
	var decoded map[string]float64
	if b, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(b, &decoded); err == nil && decoded != nil {
			return decoded
		}
	}
	return map[string]float64{}
}

// SaveTimings merges new into the file at path.
func SaveTimings(path string, fresh map[string]float64) error {
	m := LoadTimings(path)
	for k, v := range fresh {
		m[k] = v
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
