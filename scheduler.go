// I am implementing the very basic scheduler in go to get the concept (practically).
//
// Tiny OS-Like Round-Robin Scheduler Simulation in Go.
//
//  This simulates how an operating system shares CPU time among multiple
// "processes" by giving each a fixed time slice (quantum).
//
// It’s NOT a real OS scheduler — it just models the same logic at a conceptual level.

package main

import (
	"fmt"
	"time"
)

// Task represents a lightweight "process".
type Task struct {
	ID       int    // Unique process ID
	WorkLeft int    // How much "work" remains (in time slices)
	State    string // "ready", "running", or "done"
}

// Scheduler simulates a CPU scheduler.
type Scheduler struct {
	queue []*Task // List of ready tasks
}

// AddTask adds a new task to the ready queue.
func (s *Scheduler) AddTask(t *Task) {
	t.State = "ready"
	s.queue = append(s.queue, t)
}

// Run executes the round-robin scheduling algorithm.
func (s *Scheduler) Run(quantum time.Duration) {
	for len(s.queue) > 0 {
		// Take the first task from the queue.
		current := s.queue[0]
		s.queue = s.queue[1:] // dequeue

		// Mark task as running.
		current.State = "running"
		fmt.Printf("Running Task %d (WorkLeft=%d)\n", current.ID, current.WorkLeft)

		// Simulate the CPU doing work for one quantum.
		time.Sleep(quantum)

		// Reduce remaining work.
		current.WorkLeft--

		// If work remains, put it back at the end of the queue.
		if current.WorkLeft > 0 {
			current.State = "ready"
			s.queue = append(s.queue, current)
		} else {
			current.State = "done"
			fmt.Printf("Task %d completed\n", current.ID)
		}

		// (Optional) Print queue state after each step.
		fmt.Print("Queue: [")
		for _, t := range s.queue {
			fmt.Printf("T%d:%s ", t.ID, t.State)
		}
		fmt.Println("]")
		fmt.Println("----")
	}
	fmt.Println("All tasks finished!")
}

func main() {
	// Create the scheduler
	s := &Scheduler{}

	// Add some "processes" — each with different amounts of work.
	s.AddTask(&Task{ID: 1, WorkLeft: 3})
	s.AddTask(&Task{ID: 2, WorkLeft: 5})
	s.AddTask(&Task{ID: 3, WorkLeft: 2})

	// Run the scheduler with a quantum of 500ms.
	// In a real OS, this would correspond to the CPU time slice.
	s.Run(500 * time.Millisecond)
}
