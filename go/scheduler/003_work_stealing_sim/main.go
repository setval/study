package main

import "fmt"

type task struct {
	id int
}

type proc struct {
	id        int
	runnext   *task
	lrq       []*task
	schedtick int
}

type Scheduler struct {
	procs    []*proc
	grq      []*task
	localCap int
}

func NewScheduler(numP, localCap int) *Scheduler {
	// TODO: реализовать инициализацию P и ограничений
	return nil
}

func (s *Scheduler) Spawn(pID int, t *task) {
	// TODO: положить в runnext, вытеснив старую задачу в lrq; при переполнении сбросить половину в grq
}

func (s *Scheduler) Next(pID int) (*task, string) {
	// TODO: реализовать 1/61 grq -> runnext -> lrq -> grq batch -> work stealing -> idle
	return nil, "idle"
}

func main() {
	fmt.Println("implement Scheduler and demonstrate runnext, overflow, 1/61, and work stealing")
}
