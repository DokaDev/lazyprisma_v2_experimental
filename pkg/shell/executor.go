package shell

import (
	"context"
	"sync"
	"time"
)

// HistoryEntry represents a task execution in history
type HistoryEntry struct {
	ID          int
	Task        Task
	Result      *Result
	SubmittedAt time.Time
}

// Executor manages async task execution with concurrency control
type Executor struct {
	maxConcurrent int
	history       []*HistoryEntry
	nextID        int
	subscribers   []chan *HistoryEntry
	mu            sync.RWMutex
	semaphore     chan struct{}
	ctx           context.Context
	cancel        context.CancelFunc
	wg            sync.WaitGroup
}

// NewExecutor creates a new executor with max concurrent tasks limit
func NewExecutor(maxConcurrent int) *Executor {
	ctx, cancel := context.WithCancel(context.Background())
	return &Executor{
		maxConcurrent: maxConcurrent,
		history:       make([]*HistoryEntry, 0),
		nextID:        1,
		subscribers:   make([]chan *HistoryEntry, 0),
		semaphore:     make(chan struct{}, maxConcurrent),
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Submit submits a task for async execution
func (e *Executor) Submit(task Task) *HistoryEntry {
	e.mu.Lock()

	// Create history entry
	entry := &HistoryEntry{
		ID:          e.nextID,
		Task:        task,
		Result:      nil, // Will be set when execution starts
		SubmittedAt: time.Now(),
	}
	e.nextID++

	// Add to history
	e.history = append(e.history, entry)

	e.mu.Unlock()

	// Start execution in goroutine
	e.wg.Add(1)
	go e.execute(entry)

	return entry
}

// execute runs the task with concurrency control
func (e *Executor) execute(entry *HistoryEntry) {
	defer e.wg.Done()

	// Acquire semaphore (block if at max concurrency)
	e.semaphore <- struct{}{}
	defer func() { <-e.semaphore }()

	// Mark as running
	entry.Result = &Result{
		Status: StatusRunning,
	}
	e.notifySubscribers(entry)

	// Execute task
	result := entry.Task.Execute(e.ctx)

	// Update entry with result
	e.mu.Lock()
	entry.Result = result
	e.mu.Unlock()

	// Notify subscribers
	e.notifySubscribers(entry)
}

// Subscribe returns a channel that receives updates when tasks change status
func (e *Executor) Subscribe() <-chan *HistoryEntry {
	e.mu.Lock()
	defer e.mu.Unlock()

	ch := make(chan *HistoryEntry, 100) // Buffered to prevent blocking
	e.subscribers = append(e.subscribers, ch)
	return ch
}

// Unsubscribe removes a subscriber channel
func (e *Executor) Unsubscribe(ch <-chan *HistoryEntry) {
	e.mu.Lock()
	defer e.mu.Unlock()

	for i, sub := range e.subscribers {
		if sub == ch {
			close(sub)
			e.subscribers = append(e.subscribers[:i], e.subscribers[i+1:]...)
			break
		}
	}
}

// notifySubscribers sends updates to all subscribers
func (e *Executor) notifySubscribers(entry *HistoryEntry) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	for _, ch := range e.subscribers {
		select {
		case ch <- entry:
		default:
			// Skip if channel is full (non-blocking)
		}
	}
}

// GetHistory returns all execution history
func (e *Executor) GetHistory() []*HistoryEntry {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Return a copy to prevent concurrent modification
	history := make([]*HistoryEntry, len(e.history))
	copy(history, e.history)
	return history
}

// GetRunningTasks returns currently running tasks
func (e *Executor) GetRunningTasks() []*HistoryEntry {
	e.mu.RLock()
	defer e.mu.RUnlock()

	running := make([]*HistoryEntry, 0)
	for _, entry := range e.history {
		if entry.Result != nil && entry.Result.IsRunning() {
			running = append(running, entry)
		}
	}
	return running
}

// ClearHistory clears all completed tasks from history
func (e *Executor) ClearHistory() {
	e.mu.Lock()
	defer e.mu.Unlock()

	// Keep only running tasks
	newHistory := make([]*HistoryEntry, 0)
	for _, entry := range e.history {
		if entry.Result != nil && entry.Result.IsRunning() {
			newHistory = append(newHistory, entry)
		}
	}
	e.history = newHistory
}

// Shutdown gracefully shuts down the executor
func (e *Executor) Shutdown() {
	// Cancel all running tasks
	e.cancel()

	// Wait for all goroutines to finish
	e.wg.Wait()

	// Close all subscriber channels
	e.mu.Lock()
	for _, ch := range e.subscribers {
		close(ch)
	}
	e.subscribers = nil
	e.mu.Unlock()
}
