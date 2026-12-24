package task

import (
	"errors"
	"fmt"
	"sync"
)

// CompletionResult records the outcome for one input ID.
type CompletionResult struct {
	ID  int
	Err error
}

// CompleteTasksConcurrently demonstrates a bounded worker pool. Results
// appear in input order even though jobs can finish in any order.
// Missing IDs fail individually; duplicate IDs are harmless.
func (m *TaskManager) CompleteTasksConcurrently(ids []int, workers int) ([]CompletionResult, error) {
	if workers < 1 {
		return nil, errors.New("worker count must be positive")
	}
	for _, id := range ids {
		if id < 1 {
			return nil, fmt.Errorf("invalid task ID: %d", id)
		}
	}
	results := make([]CompletionResult, len(ids))
	if len(ids) == 0 {
		return results, nil
	}
	// No need to start more workers than jobs.
	if workers > len(ids) {
		workers = len(ids)
	}

	jobs := make(chan int) // sends input indexes, not task IDs
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				id := ids[index]
				results[index] = CompletionResult{
					ID: id, Err: m.CompleteTask(id),
				}
			}
		}()
	}

	// Workers are already running and can receive each job.
	for i := range ids {
		jobs <- i
	}
	close(jobs) // tell every worker there are no more jobs
	wg.Wait()   // wait until all result slots have been written
	return results, nil
}
