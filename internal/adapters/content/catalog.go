package content

import "github.com/helmedeiros/homerow/internal/domain/curriculum"

type Catalog struct{}

func (Catalog) Course() curriculum.Course {
	return Course()
}

func Course() curriculum.Course {
	return curriculum.Course{Modules: []curriculum.Module{HomeRow(), TopRow(), BottomRow(), ShiftKey(), Numbers(), Symbols(), Punctuation(), Go(), Shell(), SQL()}}
}
