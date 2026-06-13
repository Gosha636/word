package word

func WordsToFreq(words []Word) []Freq {
	freqMap := make(map[string]*Freq)

	for _, w := range words {
		key := w.Lang + "|" + w.Lemma + "|" + w.Pos

		f, ok := freqMap[key]
		if ok {
			f.Count++

			continue
		}

		freqMap[key] = &Freq{
			LangCode: w.Lang,
			Word:     w.Lemma,
			Pos:      w.Pos,
			Count:    1,
		}
	}

	result := make([]Freq, 0, len(freqMap))
	for _, f := range freqMap {
		result = append(result, *f)
	}

	return result
}
