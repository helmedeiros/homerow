package main

import (
	"io"

	"github.com/helmedeiros/homerow/internal/adapters/report"
	"github.com/helmedeiros/homerow/internal/app"
)

func printStats(trainer *app.Trainer, out io.Writer) error {
	s, err := trainer.Stats()
	if err != nil {
		return err
	}
	report.Write(out, s)
	return nil
}
