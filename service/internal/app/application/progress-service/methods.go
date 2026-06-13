package progress_service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"word/internal/app/domain/progress"
	"word/internal/app/domain/word"
	"word/internal/pkg/nullable"
)

func (svc *ProgressService) WordsFromTextParameters(ctx context.Context, prog progress.Progress) (word.FromTextFilterParameters, error) {
	fmt.Println(prog, "prog")
	freq := svc.deriveFreqParameters(prog)
	exclude := svc.deriveExcludeLemmas(prog)
	pos := svc.derivePOS(prog)
	topic, err := svc.deriveTopicParameters(ctx, prog)
	if err != nil {
		return word.FromTextFilterParameters{}, err
	}

	parameters := word.FromTextFilterParameters{
		FreqParameters:  freq,
		TopicParameters: topic,
		POS:             pos,
		ExcludeLemmas:   exclude,
	}

	parametersJSON, _ := json.Marshal(parameters)

	fmt.Println(string(parametersJSON))

	return parameters, nil
}

func (svc *ProgressService) deriveFreqParameters(prog progress.Progress) word.FreqPercentiles {
	allKnown := appendWords(prog.Known)
	allUnknown := appendWords(prog.Unknown)

	allWords := append(allKnown, allUnknown...) // учитываем все слова

	if len(allWords) == 0 {
		return word.FreqPercentiles{}
	}

	localKnown := extractFloats(allKnown, func(w word.Word) float64 { return w.LocalFreqPercentile })
	globalKnown := extractFloats(allKnown, func(w word.Word) float64 { return w.GlobalFreqPercentile })

	localAll := extractFloats(allWords, func(w word.Word) float64 { return w.LocalFreqPercentile })
	globalAll := extractFloats(allWords, func(w word.Word) float64 { return w.GlobalFreqPercentile })

	localMean, localStd := meanStdDev(localKnown)
	globalMean, globalStd := meanStdDev(globalKnown)

	localMin := minPercentile(localAll, 10)
	localMax := maxPercentile(localAll, 90)
	globalMin := minPercentile(globalAll, 10)
	globalMax := maxPercentile(globalAll, 90)

	// Ограничиваем по ±3σ известных слов
	if localMin < localMean-3*localStd {
		localMin = localMean - 3*localStd
	}
	if localMax > localMean+3*localStd {
		localMax = localMean + 3*localStd
	}
	if globalMin < globalMean-3*globalStd {
		globalMin = globalMean - 3*globalStd
	}
	if globalMax > globalMean+3*globalStd {
		globalMax = globalMean + 3*globalStd
	}

	return word.FreqPercentiles{
		LocalMin:  localMin,
		LocalMax:  localMax,
		GlobalMin: globalMin,
		GlobalMax: globalMax,
	}
}

func (svc *ProgressService) deriveTopicParameters(
	ctx context.Context,
	prog progress.Progress,
) (word.TopicParameters, error) {

	knownLemmas := collectLemmas(prog.Known)

	if len(knownLemmas) == 0 {
		return word.TopicParameters{}, nil
	}

	unknownEmb, err := svc.coreProvider.EmbeddingByLemmas(ctx, knownLemmas)
	if err != nil {
		return word.TopicParameters{}, err
	}

	n := float64(len(knownLemmas))
	raw := 0.3 + 0.7*math.Exp(-n/10)
	thresh := nullable.Float64From(raw)

	return word.TopicParameters{
		Embedding: unknownEmb,
		IsExclude: true,
		Threshold: thresh,
	}, nil
}

func (svc *ProgressService) derivePOS(prog progress.Progress) []string {
	posKnown := make(map[string]int)
	posUnknown := make(map[string]int)

	for _, it := range prog.Known {
		for _, w := range it.Words {
			posKnown[w.Pos]++
		}
	}
	for _, it := range prog.Unknown {
		for _, w := range it.Words {
			posUnknown[w.Pos]++
		}
	}

	type diff struct {
		pos  string
		rate float64
	}
	var diffs []diff

	for pos, cntUnk := range posUnknown {
		cntKnown := posKnown[pos]
		d := float64(cntUnk) / float64(cntKnown+1)
		diffs = append(diffs, diff{pos, d})
	}

	sort.Slice(diffs, func(i, j int) bool { return diffs[i].rate > diffs[j].rate })

	result := make([]string, 0, min(3, len(diffs)))
	for i := 0; i < len(diffs) && i < 3; i++ {
		result = append(result, diffs[i].pos)
	}
	return result
}

func (svc *ProgressService) deriveExcludeLemmas(prog progress.Progress) []string {
	var exclude []string
	for _, it := range prog.Known {
		for _, w := range it.Words {
			exclude = append(exclude, w.Lemma)
		}
	}

	for _, it := range prog.Unknown {
		for _, w := range it.Words {
			exclude = append(exclude, w.Lemma)
		}
	}
	return exclude
}
