package testrunner

import (
	"encoding/json"
	"os"
	"sort"
)

// Item is a test file with a relative cost.
type Item struct {
	Path     string
	Weight   float64
	Solo     bool
	Conflict bool
}

// Job is one tester process: the files it runs, all from one compiled chunk.
type Job struct {
	Files  []string
	Chunk  int
	Weight float64
	Solo   bool
}

func fileBaseWeight(f TestFile) float64 {
	if f.EstimatedWeight > 0 {
		return f.EstimatedWeight
	}
	return float64(f.Size)
}

// Weights costs each file by its previous duration when known, else by its
// estimated weight (or size) scaled to seconds with the ratio observed on the
// files that have timings.
func Weights(files []TestFile, timings map[string]float64) []Item {
	var knownSecs, knownWeight float64
	for _, f := range files {
		if d, ok := timings[f.Path]; ok {
			knownSecs += d
			knownWeight += fileBaseWeight(f)
		}
	}
	ratio := 1.0
	if knownWeight > 0 && knownSecs > 0 {
		ratio = knownSecs / knownWeight
	}
	items := make([]Item, len(files))
	for i, f := range files {
		w := fileBaseWeight(f) * ratio
		if d, ok := timings[f.Path]; ok {
			w = d
		}
		items[i] = Item{Path: f.Path, Weight: w, Solo: f.Fonts || f.Conflicts, Conflict: f.Conflicts}
	}
	return items
}

// SplitChunks cuts items, in path order, into the fewest chunks of at most
// size items, of nearly equal length. A size under 1 keeps one chunk.
// Conflict items get chunks of their own, after the others, because their
// libraries must never load into root's isolate group.
func SplitChunks(items []Item, size int) [][]Item {
	var plain, conflict []Item
	for _, it := range items {
		if it.Conflict {
			conflict = append(conflict, it)
		} else {
			plain = append(plain, it)
		}
	}
	return append(splitChunks(plain, size), splitChunks(conflict, size)...)
}

func splitChunks(items []Item, size int) [][]Item {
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

// PlanChunkJobs plans the normal and solo jobs for a single chunk, sorted by
// descending weight so heavy solo or normal jobs start first.
func PlanChunkJobs(chunkIdx int, items []Item, k, batch int) []Job {
	if k < 1 {
		k = 1
	}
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
	jobs := make([]Job, 0, bins+len(solo))
	for i := range bins {
		jobs = append(jobs, Job{Files: files[i], Chunk: chunkIdx, Weight: load[i]})
	}
	for _, it := range solo {
		jobs = append(jobs, Job{Files: []string{it.Path}, Chunk: chunkIdx, Weight: it.Weight, Solo: true})
	}
	sortJobsByWeight(jobs)
	return jobs
}

func sortJobsByWeight(jobs []Job) {
	sort.SliceStable(jobs, func(i, j int) bool {
		if jobs[i].Weight != jobs[j].Weight {
			return jobs[i].Weight > jobs[j].Weight
		}
		if jobs[i].Chunk != jobs[j].Chunk {
			return jobs[i].Chunk < jobs[j].Chunk
		}
		if len(jobs[i].Files) > 0 && len(jobs[j].Files) > 0 {
			return jobs[i].Files[0] < jobs[j].Files[0]
		}
		return false
	})
}

// PlanJobs turns chunks into the queue testers pull from. Each chunk's
// ordinary files are balanced over k jobs (more when a job would hold over
// batch files), and every solo item gets its own job. All jobs are sorted
// globally by descending weight so the heaviest jobs (normal or solo) start
// first without stranding solo work at the tail.
func PlanJobs(chunks [][]Item, k, batch int) []Job {
	var jobs []Job
	for c, items := range chunks {
		jobs = append(jobs, PlanChunkJobs(c, items, k, batch)...)
	}
	sortJobsByWeight(jobs)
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
