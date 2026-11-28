// Port of HeapPriorityQueue from package:collection; the heap layout decides the
// order of solutions that compare equal, so it is copied exactly.
package format

type priorityQueue struct {
	queue  []*Solution
	length int
}

func newPriorityQueue() *priorityQueue { return &priorityQueue{queue: make([]*Solution, 7)} }

func (q *priorityQueue) isNotEmpty() bool { return q.length != 0 }

func (q *priorityQueue) add(e *Solution) {
	if q.length == len(q.queue) {
		nq := make([]*Solution, len(q.queue)*2+1)
		copy(nq, q.queue[:q.length])
		q.queue = nq
	}
	q.bubbleUp(e, q.length)
	q.length++
}

func (q *priorityQueue) removeFirst() *Solution {
	result := q.queue[0]
	newLength := q.length - 1
	last := q.queue[newLength]
	q.queue[newLength] = nil
	q.length = newLength
	if q.length > 0 {
		q.bubbleDown(last, 0)
	}
	return result
}

func (q *priorityQueue) bubbleUp(e *Solution, index int) {
	for index > 0 {
		parentIndex := (index - 1) / 2
		parent := q.queue[parentIndex]
		if e.CompareTo(parent) > 0 {
			break
		}
		q.queue[index] = parent
		index = parentIndex
	}
	q.queue[index] = e
}

func (q *priorityQueue) bubbleDown(e *Solution, index int) {
	rightChildIndex := index*2 + 2
	for rightChildIndex < q.length {
		leftChildIndex := rightChildIndex - 1
		leftChild, rightChild := q.queue[leftChildIndex], q.queue[rightChildIndex]
		var minChild *Solution
		var minChildIndex int
		if leftChild.CompareTo(rightChild) < 0 {
			minChild, minChildIndex = leftChild, leftChildIndex
		} else {
			minChild, minChildIndex = rightChild, rightChildIndex
		}
		if e.CompareTo(minChild) <= 0 {
			q.queue[index] = e
			return
		}
		q.queue[index] = minChild
		index = minChildIndex
		rightChildIndex = index*2 + 2
	}
	leftChildIndex := rightChildIndex - 1
	if leftChildIndex < q.length {
		child := q.queue[leftChildIndex]
		if e.CompareTo(child) > 0 {
			q.queue[index] = child
			index = leftChildIndex
		}
	}
	q.queue[index] = e
}
