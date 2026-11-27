package content

import (
	"strings"

	"github.com/helmedeiros/homerow/internal/domain/curriculum"
	"github.com/helmedeiros/homerow/internal/domain/keyboard"
)

const codeGoal = 8

func Go() curriculum.Module {
	return curriculum.Module{Number: 8, Title: "Go", Lessons: goLessons()}
}

func goLessons() []curriculum.Lesson {
	return []curriculum.Lesson{
		{Number: 219, Title: "Typing Go", Kind: curriculum.Intro, Pages: goPages},
		introducing("\n", code(220, "var, := and const",
			"Inside a function, := declares a variable and gives it a value in one go, and Go works out the type. Use var for a zero value or a type that differs from the value, and const for values fixed at compile time.",
			"const maxRetries = 3\nvar total int\nname := \"homerow\"",
			"count := 0\nratio := 0.75\nvar ready bool",
		)),
		code(221, "Practice: declarations",
			"The three forms side by side. := needs at least one new name on its left, and a const block groups related constants.",
			"limit := 10\nvar buf []byte\nconst unit = \"wpm\"",
			"x, y := 1, 2\nx, z := 3, 4\nvar err error",
			"const (\n\tlow  = 8\n\thigh = 40\n)",
		),
		code(222, "Functions",
			"A function lists its parameters with their types, then its result type. Parameters of the same type can share it, as in a, b int.",
			"func add(a, b int) int {\n\treturn a + b\n}",
			"func greet(name string) string {\n\treturn \"hi \" + name\n}",
		),
		code(223, "Multiple returns",
			"A Go function can return several values. The last one is often an error, and the caller takes both at once with :=.",
			"func divide(a, b float64) (float64, error) {\n\tif b == 0 {\n\t\treturn 0, errDivide\n\t}\n\treturn a / b, nil\n}",
			"q, err := divide(10, 4)",
		),
		code(224, "Practice: functions",
			"Small functions with clear results. Blank identifiers like _ drop the values you do not need.",
			"func minMax(xs []int) (int, int) {\n\tlo, hi := xs[0], xs[0]\n\tfor _, x := range xs {\n\t\tlo = min(lo, x)\n\t\thi = max(hi, x)\n\t}\n\treturn lo, hi\n}",
			"func swap(a, b string) (string, string) {\n\treturn b, a\n}",
		),
		code(225, "if err != nil",
			"Errors are values. Check each one right where it happens and return early, so the happy path stays at the left edge of the code.",
			"f, err := os.Open(path)\nif err != nil {\n\treturn err\n}\ndefer f.Close()",
			"n, err := strconv.Atoi(s)\nif err != nil {\n\treturn 0, err\n}",
		),
		code(226, "Wrapping errors",
			"Add context as an error travels up with fmt.Errorf and the %w verb. The message says what failed, and the caller can still reach the original error.",
			"if err != nil {\n\treturn fmt.Errorf(\"open %s: %w\", path, err)\n}",
			"return fmt.Errorf(\"parse port %q: %w\", s, err)",
		),
		code(227, "Sentinel errors",
			"Declare errors the caller may want to recognise with errors.New, and compare with errors.Is. Unlike ==, it also finds them inside wrapped errors.",
			"var ErrNotFound = errors.New(\"not found\")",
			"if errors.Is(err, ErrNotFound) {\n\treturn nil\n}",
		),
		code(228, "Practice: errors",
			"One function that checks, wraps and returns. Every error leaves with context, and success returns nil for the error.",
			"func load(path string) ([]byte, error) {\n\tdata, err := os.ReadFile(path)\n\tif err != nil {\n\t\treturn nil, fmt.Errorf(\"load: %w\", err)\n\t}\n\treturn data, nil\n}",
		),
		code(229, "Structs",
			"A struct groups related fields under one name. Build one with a composite literal and name the fields, so the code still reads well when fields are added.",
			"type Lesson struct {\n\tNumber int\n\tTitle  string\n\tKeys   []rune\n}",
			"l := Lesson{Number: 1, Title: \"Home row\"}",
		),
		code(230, "Methods",
			"A method is a function with a receiver, written before its name. A value receiver suits a small type that the method only reads.",
			"func (l Lesson) Name() string {\n\treturn fmt.Sprint(l.Number, l.Title)\n}",
			"func (p Point) Dist() float64 {\n\treturn math.Hypot(p.X, p.Y)\n}",
		),
		code(231, "Pointer receivers",
			"Use a pointer receiver when the method changes the value or the struct is large. Keep every method of a type on the same kind of receiver.",
			"type Counter struct {\n\tn int\n}",
			"func (c *Counter) Add(d int) {\n\tc.n += d\n}",
			"c := &Counter{}\nc.Add(3)",
		),
		code(232, "Small interfaces",
			"An interface lists the methods a caller needs, and any type with those methods satisfies it. Keep interfaces small and declare them where they are used.",
			"type Store interface {\n\tLoad() (Board, error)\n\tSave(b Board) error\n}",
			"func reset(s Store) error {\n\treturn s.Save(Board{})\n}",
		),
		code(233, "Slices",
			"A slice is a view over an array that grows with append. Give make a capacity when you know the size, and range over a slice for each index and value.",
			"xs := make([]int, 0, 8)\nxs = append(xs, 1, 2, 3)",
			"for i, x := range xs {\n\tfmt.Println(i, x)\n}",
			"head, tail := xs[0], xs[1:]",
		),
		code(234, "Maps",
			"A map stores values by key. Reading a missing key gives the zero value, so use the comma ok form when you need to know whether the key is there.",
			"seen := map[rune]int{}\nfor _, r := range text {\n\tseen[r]++\n}",
			"n, ok := seen['f']\nif !ok {\n\treturn 0\n}",
			"delete(seen, 'f')",
		),
		code(235, "Goroutines and channels",
			"go runs a function in its own goroutine. Goroutines talk over channels: send with ch <- v, receive with <-ch, and close the channel when no more values come.",
			"ch := make(chan int)\ngo func() {\n\tdefer close(ch)\n\tfor i := range 3 {\n\t\tch <- i\n\t}\n}()",
			"for v := range ch {\n\tfmt.Println(v)\n}",
		),
		code(236, "select and defer",
			"select waits on several channel operations and runs the first one that is ready. defer runs a call when the function returns, so cleanup sits next to setup.",
			"select {\ncase v := <-results:\n\treturn v, nil\ncase <-ctx.Done():\n\treturn 0, ctx.Err()\n}",
			"mu.Lock()\ndefer mu.Unlock()",
		),
		code(237, "Table-driven tests",
			"A table-driven test lists its cases as a slice of structs and runs each one with t.Run, so a new case is one more line and a failure names its case.",
			"tests := []struct {\n\tin   string\n\twant int\n}{\n\t{\"fj\", 2},\n\t{\"\", 0},\n}",
			"for _, tt := range tests {\n\tt.Run(tt.in, func(t *testing.T) {\n\t\tif got := count(tt.in); got != tt.want {\n\t\t\tt.Errorf(\"got %d\", got)\n\t\t}\n\t})\n}",
		),
		code(238, "Generics",
			"Type parameters let one function work for many types. A constraint such as cmp.Ordered or any says which operations the type must support.",
			"func Max[T cmp.Ordered](a, b T) T {\n\tif a > b {\n\t\treturn a\n\t}\n\treturn b\n}",
			"func Map[T, U any](xs []T, f func(T) U) []U {\n\tys := make([]U, len(xs))\n\tfor i, x := range xs {\n\t\tys[i] = f(x)\n\t}\n\treturn ys\n}",
		),
		vocabulary(balloons(239, "Play: Go keywords", ""), goWords...),
		{Number: 240, Title: "Dynamic practice", Kind: curriculum.Dynamic, Keys: []rune(allMarks), GoalWPM: codeGoal},
	}
}

var goWords = []string{
	"func", "return", "if", "else", "for", "range", "go", "chan", "select",
	"defer", "struct", "interface", "map", "type", "var", "const", "switch",
	"case", "package", "import", "nil", "err", "error", ":=", "!=", "<-", "[]byte",
}

var goPages = []string{
	"Code is typing with a purpose. Every bracket, quote and operator you have learned now has a job. Each lesson in this module shows one Go pattern, says when to use it, and asks you to type it exactly as written.",
	"Press enter at the end of each line, shown as ↵. The indentation on the next line is typed for you, as gofmt and your editor would do, so you only type the code itself.",
	"Go is read far more often than it is written. Short names for short scopes, early returns and small functions keep it easy to read, and the snippets here follow those habits.",
}

func code(number int, title, note string, snippets ...string) curriculum.Lesson {
	return curriculum.Lesson{
		Number: number, Title: title, Kind: curriculum.Code,
		Pages: []string{note}, Snippets: snippets, Keys: codeKeys(snippets), GoalWPM: codeGoal,
	}
}

func vocabulary(l curriculum.Lesson, words ...string) curriculum.Lesson {
	l.Vocabulary = words
	l.Keys = codeKeys(words)
	return l
}

func introducing(keys string, l curriculum.Lesson) curriculum.Lesson {
	l.NewKeys = []rune(keys)
	return l
}

func codeKeys(snippets []string) []rune {
	var keys []rune
	add := func(r rune) {
		if !strings.ContainsRune(string(keys), r) {
			keys = append(keys, r)
		}
	}
	for _, r := range curriculum.Typed(strings.Join(snippets, "\n")) {
		add(r)
		if key, ok := keyboard.Lookup(r); ok && key.Shifted {
			add(key.Base)
		}
	}
	return keys
}
