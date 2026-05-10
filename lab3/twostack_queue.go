// twostack_queue.go — очередь на двух стеках
package main

// TwoStackQueue — очередь, реализованная через два стека (слайса).
// inStack — стек для добавления, outStack — стек для извлечения.
type TwoStackQueue[T any] struct {
	inStack  []T // сюда кладём новые элементы
	outStack []T // отсюда забираем элементы
}

// NewTwoStackQueue создаёт пустую очередь на двух стеках.
func NewTwoStackQueue[T any]() *TwoStackQueue[T] {
	return &TwoStackQueue[T]{}
}

// transfer перекладывает все элементы из inStack в outStack.
// Элементы при этом разворачиваются — последний положенный
// оказывается на дне outStack, а первый — наверху.
// Это и даёт нам порядок FIFO.
func (q *TwoStackQueue[T]) transfer() {
	for len(q.inStack) > 0 {
		// берём верхний элемент из inStack
		top := q.inStack[len(q.inStack)-1]
		q.inStack = q.inStack[:len(q.inStack)-1]
		// кладём его в outStack
		q.outStack = append(q.outStack, top)
	}
}

// Enqueue добавляет элемент в конец очереди.
// Просто кладём его на вершину inStack.
func (q *TwoStackQueue[T]) Enqueue(value T) {
	q.inStack = append(q.inStack, value)
}

// Dequeue извлекает элемент из начала очереди.
// Если outStack пуст — сначала переливаем из inStack.
func (q *TwoStackQueue[T]) Dequeue() (T, bool) {
	if len(q.outStack) == 0 {
		q.transfer()
	}
	if len(q.outStack) == 0 {
		var zero T
		return zero, false
	}
	// берём верхний элемент из outStack — это самый старый элемент
	top := q.outStack[len(q.outStack)-1]
	q.outStack = q.outStack[:len(q.outStack)-1]
	return top, true
}

// Peek смотрит на первый элемент, не удаляя.
func (q *TwoStackQueue[T]) Peek() (T, bool) {
	if len(q.outStack) == 0 {
		q.transfer()
	}
	if len(q.outStack) == 0 {
		var zero T
		return zero, false
	}
	return q.outStack[len(q.outStack)-1], true
}

// IsEmpty проверяет, пуста ли очередь.
func (q *TwoStackQueue[T]) IsEmpty() bool {
	return len(q.inStack) == 0 && len(q.outStack) == 0
}

// Size возвращает общее количество элементов.
func (q *TwoStackQueue[T]) Size() int {
	return len(q.inStack) + len(q.outStack)
}

// Iterator возвращает итератор для range-цикла.
// Сначала проходит по outStack (с вершины — это начало очереди),
// потом по inStack (с дна — это следующие по очерёдности).
func (q *TwoStackQueue[T]) Iterator() func(func(T) bool) {
	return func(yield func(T) bool) {
		// outStack обходим с конца — это начало очереди
		for i := len(q.outStack) - 1; i >= 0; i-- {
			if !yield(q.outStack[i]) {
				return
			}
		}
		// inStack обходим с начала — это продолжение очереди
		for i := 0; i < len(q.inStack); i++ {
			if !yield(q.inStack[i]) {
				return
			}
		}
	}
}