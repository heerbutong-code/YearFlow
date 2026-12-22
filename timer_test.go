package main

import (
	"testing"
	"time"
)

func TestCycle(t *testing.T) {
	var tm timer
	for i := 1; i <= 8; i++ {
		tm.start(0, standard)
		if tm.advance(25*time.Minute-time.Millisecond) != clock || tm.mode != focus {
			t.Fatal("early finish")
		}
		if tm.advance(25*time.Minute) != focus || tm.rounds != i {
			t.Fatalf("round %d", i)
		}
		want, mins := shortBreak, 5
		if i%4 == 0 {
			want, mins = longBreak, 15
		}
		if tm.mode != want || tm.length != time.Duration(mins)*time.Minute {
			t.Fatal("incorrect break", i)
		}
		if tm.advance(tm.deadline) != want || tm.mode != clock || tm.advance(24*time.Hour) != clock {
			t.Fatal("unexpected restart")
		}
	}
}

func TestPauseAndStop(t *testing.T) {
	var tm timer
	tm.start(0, schedule{50, 10, 30})
	tm.toggle(time.Minute)
	if tm.advance(2*time.Hour) != clock || tm.remaining(2*time.Hour) != 49*time.Minute {
		t.Fatal("paused time changed")
	}
	tm.toggle(2 * time.Hour)
	if tm.advance(169*time.Minute) != focus || tm.length != 10*time.Minute {
		t.Fatal("resume failed")
	}
	tm.toggle(170 * time.Minute)
	if tm.advance(4*time.Hour) != clock || tm.remaining(4*time.Hour) != 9*time.Minute {
		t.Fatal("break pause")
	}
	tm.stop()
	tm.start(5*time.Hour, standard)
	tm.stop()
	if tm.mode != clock || tm.rounds != 1 || tm.remaining(0) != 0 {
		t.Fatal("abort counted")
	}
}

func TestSleep(t *testing.T) {
	var tm timer
	tm.start(0, standard)
	if tm.advance(28*time.Minute) != focus || tm.remaining(28*time.Minute) != 2*time.Minute {
		t.Fatal("delayed tick")
	}
	tm.start(0, standard)
	if tm.advance(10*time.Hour) != shortBreak || tm.mode != clock || tm.rounds != 2 {
		t.Fatal("slept across break")
	}
}

func TestCountdown(t *testing.T) {
	for d, want := range map[time.Duration]string{-1: "00:00", 0: "00:00", 1: "00:01", time.Minute - time.Millisecond: "01:00", 25 * time.Minute: "25:00"} {
		if countdown(d) != want {
			t.Error(d, want)
		}
	}
}
