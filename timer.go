package main

import (
	"fmt"
	"time"
)

type phase int

const (
	clock phase = iota
	focus
	shortBreak
	longBreak
)

type schedule struct {
	Work, Rest, Long int // minutes
}

var standard = schedule{25, 5, 15}

type timer struct {
	mode                   phase
	rounds                 int
	paused                 bool
	length, deadline, held time.Duration
	plan                   schedule
}

// Times are measured since Windows boot. Wall clock changes cannot move a deadline.
func (t *timer) start(now time.Duration, plan schedule) {
	t.plan = plan
	t.begin(focus, now, plan.Work)
}

func (t *timer) begin(mode phase, now time.Duration, minutes int) {
	t.mode, t.paused = mode, false
	t.length = time.Duration(minutes) * time.Minute
	t.deadline = now + t.length
}

func (t *timer) stop() {
	*t = timer{rounds: t.rounds}
}

func (t timer) remaining(now time.Duration) time.Duration {
	if t.mode == clock {
		return 0
	}
	if t.paused {
		return t.held
	}
	return max(0, t.deadline-now)
}

func (t *timer) toggle(now time.Duration) {
	if t.mode == clock {
		return
	}
	if t.paused {
		t.deadline = now + t.held
	} else {
		t.held = t.remaining(now)
	}
	t.paused = !t.paused
}

// Return the last completed phase. A late wakeup consumes elapsed break time
// but never starts a new focus session without the user's input.
func (t *timer) advance(now time.Duration) phase {
	if t.mode == clock || t.paused || now < t.deadline {
		return clock
	}
	if t.mode == focus {
		t.rounds++
		if t.rounds%4 == 0 {
			t.begin(longBreak, t.deadline, t.plan.Long)
		} else {
			t.begin(shortBreak, t.deadline, t.plan.Rest)
		}
		if now < t.deadline {
			return focus
		}
	}
	done := t.mode
	t.stop()
	return done
}

func countdown(d time.Duration) string {
	seconds := int((max(0, d) + time.Second - 1) / time.Second)
	return fmt.Sprintf("%02d:%02d", seconds/60, seconds%60)
}
