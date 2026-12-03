package progress

type Summary struct {
	Lessons  int
	Done     int
	Stars    int
	BestWPM  float64
	Accuracy float64
}

func (s Summary) Percent() int {
	if s.Lessons == 0 {
		return 0
	}
	return s.Done * 100 / s.Lessons
}

func (b *Board) Summary(lessons []int) Summary {
	s := Summary{Lessons: len(lessons)}
	total, played := 0.0, 0
	for _, number := range lessons {
		e := b.entries[number]
		if e.Completed {
			s.Done++
		}
		s.Stars += e.Stars
		s.BestWPM = max(s.BestWPM, e.WPM)
		if e.Accuracy > 0 {
			total += e.Accuracy
			played++
		}
	}
	if played > 0 {
		s.Accuracy = total / float64(played)
	}
	return s
}
