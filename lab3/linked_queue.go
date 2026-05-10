// linked_queue.go — очередь на односвязном списке
package main

// node — узел односвязного списка.
// Хранит значение и ссылку на следующий узел.
type node[T any] struct {
	value T
	next  *node[T]
}

// LinkedQueue — очередь, построенная на односвязном списке.
// head указывает на начало (откуда берём), tail — на конец (куда кладём).
type LinkedQueue[T any] struct {
	head *node[T]
	tail *node[T]
	size int
}

// NewLinkedQueue создаёт пустую очередь на списке.
func NewLinkedQueue[T any]() *LinkedQueue[T] {
	return &LinkedQueue[T]{}
}

// Enqueue добавляет элемент в конец очереди.
// Создаём новый узел и привязываем его к текущему хвосту.
func (q *LinkedQueue[T]) Enqueue(value T) {
	newNode := &node[T]{value: value}
	if q.tail != nil {
		q.tail.next = newNode // старый хвост ссылается на новый узел
	} else {
		q.head = newNode // если очередь была пуста — это и голова тоже
	}
	q.tail = newNode
	q.size++
}

// Dequeue извлекает элемент из начала очереди.
// Возвращает значение и true, или нулевое значение и false, если пусто.
func (q *LinkedQueue[T]) Dequeue() (T, bool) {
	if q.head == nil {
		var zero T
		return zero, false
	}
	val := q.head.value
	q.head = q.head.next // сдвигаем голову вперёд
	if q.head == nil {
		q.tail = nil // очередь стала пустой
	}
	q.size--
	return val, true
}

// Peek смотрит на первый элемент, не удаляя его.
func (q *LinkedQueue[T]) Peek() (T, bool) {
	if q.head == nil {
		var zero T
		return zero, false
	}
	return q.head.value, true
}

// IsEmpty возвращает true, если в очереди нет элементов.
func (q *LinkedQueue[T]) IsEmpty() bool {
	return q.size == 0
}

// Size возвращает текущее количество элементов.
func (q *LinkedQueue[T]) Size() int {
	return q.size
}

// Iterator возвращает функцию-итератор для использования в range.
// Проходит от головы к хвосту — то есть в порядке FIFO.
func (q *LinkedQueue[T]) Iterator() func(func(T) bool) {
	return func(yield func(T) bool) {
		for cur := q.head; cur != nil; cur = cur.next {
			if !yield(cur.value) {
				return // прерываем, если yield вернул false
			}
		}
	}
}