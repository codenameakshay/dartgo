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

// Job is one tester process: the files it runs.
type Job struct {
	Files []string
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

// Plan spreads items over k slots, longest first onto the least loaded slot.
// A solo item gets its own job and pays soloCost for the extra process start.
// Each slot runs its jobs one after another: its ordinary files in jobs of at
// most batch files (0 for one job), then its solo jobs. A fresh tester per batch
// bounds what a long-lived tester accumulates. Empty slots are dropped.
func Plan(items []Item, k int, soloCost float64, batch int) [][]Job {
	if k < 1 {
		k = 1
	}
	sorted := append([]Item(nil), items...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Weight != sorted[j].Weight {
			return sorted[i].Weight > sorted[j].Weight
		}
		return sorted[i].Path < sorted[j].Path
	})
	load := make([]float64, k)
	normal := make([][]string, k)
	solo := make([][]string, k)
	for _, it := range sorted {
		best := 0
		for i := range load {
			if load[i] < load[best] {
				best = i
			}
		}
		load[best] += it.Weight
		if it.Solo {
			load[best] += soloCost
			solo[best] = append(solo[best], it.Path)
		} else {
			normal[best] = append(normal[best], it.Path)
		}
	}
	var slots [][]Job
	for i := 0; i < k; i++ {
		var jobs []Job
		for rest := normal[i]; len(rest) > 0; {
			n := len(rest)
			if batch > 0 && n > batch {
				n = batch
			}
			jobs = append(jobs, Job{Files: rest[:n]})
			rest = rest[n:]
		}
		for _, p := range solo[i] {
			jobs = append(jobs, Job{Files: []string{p}})
		}
		if len(jobs) > 0 {
			slots = append(slots, jobs)
		}
	}
	return slots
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
