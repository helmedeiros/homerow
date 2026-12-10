package main

import (
	"io"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/helmedeiros/homerow/internal/adapters/tui"
	"github.com/helmedeiros/homerow/internal/app"
)

func practice(trainer *app.Trainer, path string, in io.Reader, out io.Writer) error {
	text, err := readPractice(path, in)
	if err != nil {
		return err
	}
	plan, err := trainer.Practice(practiceTitle(path), string(text))
	if err != nil {
		return err
	}
	opts := []tea.ProgramOption{tea.WithAltScreen(), tea.WithOutput(out)}
	if path == "-" {
		opts = append(opts, tea.WithInputTTY())
	} else {
		opts = append(opts, tea.WithInput(in))
	}
	_, err = tea.NewProgram(tui.NewPractice(trainer, plan, tuiOptions()), opts...).Run()
	return err
}

func readPractice(path string, in io.Reader) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(in)
	}
	return os.ReadFile(path)
}

func practiceTitle(path string) string {
	if path == "-" {
		return "stdin"
	}
	return filepath.Base(path)
}
