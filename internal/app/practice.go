package app

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"github.com/helmedeiros/homerow/internal/domain/curriculum"
)

const PracticeLesson = 0

var ErrCannotPractise = errors.New("cannot practise this text")

func (t *Trainer) Practice(title, text string) (Plan, error) {
	if problems := curriculum.CheckPractice(text); len(problems) > 0 {
		lines := make([]string, len(problems))
		for i, p := range problems {
			lines[i] = "  " + p.Error()
		}
		return Plan{}, fmt.Errorf("%w:\n%s", ErrCannotPractise, strings.Join(lines, "\n"))
	}
	seed := t.seeds()
	lesson := curriculum.PracticeLesson(title, text)
	return Plan{Lesson: lesson, Steps: lesson.Steps(rand.New(rand.NewPCG(seed, seed)))}, nil
}
