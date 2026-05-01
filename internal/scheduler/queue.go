package scheduler

import (
	"container/heap"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/logger"
)

// JobQueue manages the scheduling queue
type JobQueue struct {
	items    *PriorityQueue
	itemsMap map[string]*JobQueueItem
	mu       sync.RWMutex
	policy   SchedulingPolicy
	logger   *zap.Logger
}

// NewJobQueue creates a new job queue
func NewJobQueue(policy SchedulingPolicy) *JobQueue {
	pq := make(PriorityQueue, 0)
	heap.Init(&pq)

	return &JobQueue{
		items:    &pq,
		itemsMap: make(map[string]*JobQueueItem),
		policy:   policy,
		logger:   logger.Get().With(zap.String("component", "job-queue")),
	}
}

// Enqueue adds a job to the queue
func (jq *JobQueue) Enqueue(item *JobQueueItem) error {
	jq.mu.Lock()
	defer jq.mu.Unlock()

	// Check if job already in queue
	if _, exists := jq.itemsMap[item.JobID]; exists {
		jq.logger.Warn("Job already in queue", zap.String("job_id", item.JobID))
		return nil
	}

	// Add to heap
	heap.Push(jq.items, item)
	jq.itemsMap[item.JobID] = item

	jq.logger.Info("Job enqueued",
		zap.String("job_id", item.JobID),
		zap.Int("priority", item.Priority),
		zap.Int("queue_size", jq.items.Len()),
	)

	return nil
}

// Dequeue removes and returns the highest priority job
func (jq *JobQueue) Dequeue() *JobQueueItem {
	jq.mu.Lock()
	defer jq.mu.Unlock()

	if jq.items.Len() == 0 {
		return nil
	}

	item := heap.Pop(jq.items).(*JobQueueItem)
	delete(jq.itemsMap, item.JobID)

	jq.logger.Info("Job dequeued",
		zap.String("job_id", item.JobID),
		zap.Int("priority", item.Priority),
	)

	return item
}

// Peek returns the highest priority job without removing it
func (jq *JobQueue) Peek() *JobQueueItem {
	jq.mu.RLock()
	defer jq.mu.RUnlock()

	if jq.items.Len() == 0 {
		return nil
	}

	return (*jq.items)[0]
}

// Remove removes a job from the queue by ID
func (jq *JobQueue) Remove(jobID string) bool {
	jq.mu.Lock()
	defer jq.mu.Unlock()

	item, exists := jq.itemsMap[jobID]
	if !exists {
		return false
	}

	// Find and remove from heap
	for i, queueItem := range *jq.items {
		if queueItem.JobID == jobID {
			heap.Remove(jq.items, i)
			delete(jq.itemsMap, jobID)

			jq.logger.Info("Job removed from queue",
				zap.String("job_id", jobID),
			)
			return true
		}
	}

	delete(jq.itemsMap, item.JobID)
	return false
}

// Get retrieves a job from the queue without removing it
func (jq *JobQueue) Get(jobID string) *JobQueueItem {
	jq.mu.RLock()
	defer jq.mu.RUnlock()

	return jq.itemsMap[jobID]
}

// List returns all jobs in the queue
func (jq *JobQueue) List(limit, offset int) []JobQueueItem {
	jq.mu.RLock()
	defer jq.mu.RUnlock()

	// Create a copy of the queue items
	items := make([]JobQueueItem, 0, jq.items.Len())
	for _, item := range *jq.items {
		items = append(items, *item)
	}

	// Sort by priority (already sorted in heap, but make a copy)
	// Apply pagination
	start := offset
	if start > len(items) {
		start = len(items)
	}

	end := start + limit
	if end > len(items) {
		end = len(items)
	}

	return items[start:end]
}

// Size returns the number of jobs in the queue
func (jq *JobQueue) Size() int {
	jq.mu.RLock()
	defer jq.mu.RUnlock()

	return jq.items.Len()
}

// GetStatistics returns queue statistics
func (jq *JobQueue) GetStatistics() QueueStatistics {
	jq.mu.RLock()
	defer jq.mu.RUnlock()

	stats := QueueStatistics{
		TotalJobs:      jq.items.Len(),
		PendingJobs:    jq.items.Len(),
		JobsByPriority: make(map[int]int),
		JobsByTenant:   make(map[string]int),
	}

	var totalWaitTime float64
	var oldestWaitTime float64
	now := time.Now()

	for _, item := range *jq.items {
		// Count by priority
		stats.JobsByPriority[item.Priority]++

		// Count by tenant
		stats.JobsByTenant[item.TenantID]++

		// Calculate wait times
		waitTime := now.Sub(item.QueuedAt).Seconds()
		totalWaitTime += waitTime

		if waitTime > oldestWaitTime {
			oldestWaitTime = waitTime
		}
	}

	if jq.items.Len() > 0 {
		stats.AverageWaitTime = totalWaitTime / float64(jq.items.Len())
	}
	stats.OldestJobWaitTime = oldestWaitTime

	return stats
}

// Clear removes all jobs from the queue
func (jq *JobQueue) Clear() {
	jq.mu.Lock()
	defer jq.mu.Unlock()

	jq.items = &PriorityQueue{}
	heap.Init(jq.items)
	jq.itemsMap = make(map[string]*JobQueueItem)

	jq.logger.Info("Queue cleared")
}

// PriorityQueue implements heap.Interface for JobQueueItem
type PriorityQueue []*JobQueueItem

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// Higher priority comes first
	if pq[i].Priority != pq[j].Priority {
		return pq[i].Priority > pq[j].Priority
	}

	// If same priority, FIFO (earlier queued time comes first)
	return pq[i].QueuedAt.Before(pq[j].QueuedAt)
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	item := x.(*JobQueueItem)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil // avoid memory leak
	*pq = old[0 : n-1]
	return item
}
