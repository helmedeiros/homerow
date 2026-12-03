package progress

import "time"

type Session struct {
	Day      string
	Attempts int
	WPM      float64
	Accuracy float64
}

func Sessions(history []Attempt, n int) []Session {
	var sessions []Session
	for _, a := range history {
		day := a.At.Format(time.DateOnly)
		if len(sessions) == 0 || sessions[len(sessions)-1].Day != day {
			sessions = append(sessions, Session{Day: day})
		}
		s := &sessions[len(sessions)-1]
		s.WPM = (s.WPM*float64(s.Attempts) + a.WPM) / float64(s.Attempts+1)
		s.Accuracy = (s.Accuracy*float64(s.Attempts) + a.Accuracy) / float64(s.Attempts+1)
		s.Attempts++
	}
	return sessions[max(0, len(sessions)-n):]
}
