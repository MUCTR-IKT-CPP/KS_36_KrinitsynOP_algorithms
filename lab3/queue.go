// queue.go — общий интерфейс очереди
package main

// Queue — обобщённый интерфейс очереди.
// T any означает, что очередь может хранить данные любого типа.
type Queue[T any] interface {
	// Enqueue кладёт элемент в конец очереди.
	Enqueue(value T)

	// Dequeue достаёт элемент из начала.
	// Второй результат false, если очередь пуста.
	Dequeue() (T, bool)

	// Peek возвращает элемент из начала, не удаляя его.
	Peek() (T, bool)

	// IsEmpty проверяет, пуста ли очередь.
	IsEmpty() bool

	// Size возвращает количество элементов.
	Size() int

	// Iterator возвращает итератор для обхода в цикле range.
	// Используется механизм range-over-func из Go 1.23.
	Iterator() func(func(T) bool)
}