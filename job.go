package main

import "time"

type Job struct {
	ID       int
	Name     string
	Duration time.Duration
}
