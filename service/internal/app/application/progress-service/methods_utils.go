package progress_service

import (
	"math"
	"slices"
	"sort"
	"word/internal/app/domain/progress"
	"word/internal/app/domain/word"
)

func appendWords(iters []progress.IterationProgress) []word.Word {
	var all []word.Word
	for _, i := range iters {
		all = append(all, i.Words...)
	}
	return all
}

func extractFloats(words []word.Word, f func(word.Word) float64) []float64 {
	values := make([]float64, len(words))
	for i, w := range words {
		values[i] = f(w)
	}
	return values
}

func collectLemmas(iters []progress.IterationProgress) []string {
	var out []string
	for _, i := range iters {
		for _, w := range i.Words {
			out = append(out, w.Lemma)
		}
	}
	return slices.Compact(out)
}

func meanStdDev(vals []float64) (mean, std float64) {
	if len(vals) == 0 {
		return 0, 1
	}
	sum := 0.0
	for _, v := range vals {
		sum += v
	}
	mean = sum / float64(len(vals))
	variance := 0.0
	for _, v := range vals {
		variance += (v - mean) * (v - mean)
	}
	std = math.Sqrt(variance / float64(len(vals)))
	if std == 0 {
		std = 1
	}
	return
}

func minPercentile(vals []float64, perc float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sort.Float64s(vals)
	k := int(math.Floor(perc / 100 * float64(len(vals)-1)))
	return vals[k]
}

func maxPercentile(vals []float64, perc float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	sort.Float64s(vals)
	k := int(math.Ceil(perc / 100 * float64(len(vals)-1)))
	return vals[k]
}
