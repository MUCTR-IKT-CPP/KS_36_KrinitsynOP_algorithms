package main

import (
	"fmt"
	"math/rand"
	"time"
)

// ===================== БИНАРНАЯ КУЧА (MIN-HEAP) =====================

// BinaryHeap — минимальная бинарная куча на основе массива.
// Хранит элементы так, что родитель всегда <= обоих потомков.
// Индексация: для элемента i — левый потомок 2i+1, правый 2i+2, родитель (i-1)/2.
type BinaryHeap struct {
	data []int
}

// Insert добавляет элемент в кучу и просеивает его вверх (siftUp).
// Сложность: O(log n) в худшем случае.
func (h *BinaryHeap) Insert(val int) {
	h.data = append(h.data, val)
	h.siftUp(len(h.data) - 1)
}

// siftUp поднимает элемент по дереву, пока он меньше родителя.
func (h *BinaryHeap) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.data[i] >= h.data[parent] {
			break
		}
		h.data[i], h.data[parent] = h.data[parent], h.data[i]
		i = parent
	}
}

// FindMin возвращает минимальный элемент (корень). Сложность: O(1).
func (h *BinaryHeap) FindMin() int {
	return h.data[0]
}

// ExtractMin удаляет и возвращает минимальный элемент.
// Корень заменяется последним элементом, затем просеивается вниз (siftDown).
// Сложность: O(log n).
func (h *BinaryHeap) ExtractMin() int {
	min := h.data[0]
	last := len(h.data) - 1
	h.data[0] = h.data[last]
	h.data = h.data[:last]
	if len(h.data) > 0 {
		h.siftDown(0)
	}
	return min
}

// siftDown опускает элемент по дереву, меняясь с меньшим из потомков.
func (h *BinaryHeap) siftDown(i int) {
	n := len(h.data)
	for {
		smallest := i
		left := 2*i + 1
		right := 2*i + 2
		if left < n && h.data[left] < h.data[smallest] {
			smallest = left
		}
		if right < n && h.data[right] < h.data[smallest] {
			smallest = right
		}
		if smallest == i {
			break
		}
		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
}

// Size возвращает количество элементов в куче.
func (h *BinaryHeap) Size() int {
	return len(h.data)
}

// ===================== БИНОМИАЛЬНАЯ КУЧА (MIN) =====================

// BinomialNode — узел биномиального дерева.
// Degree — степень дерева (кол-во потомков корня), Child — указатель на
// первого (левого) потомка, Sibling — следующий брат на том же уровне.
type BinomialNode struct {
	Key     int
	Degree  int
	Child   *BinomialNode
	Sibling *BinomialNode
}

// BinomialHeap — биномиальная куча: список биномиальных деревьев
// с возрастающими степенями, аналогия с двоичным представлением числа.
// head указывает на корень первого дерева в списке.
type BinomialHeap struct {
	head *BinomialNode
	size int
}

// mergeTrees объединяет два биномиальных дерева одинаковой степени d в одно степени d+1.
// Дерево с бо́льшим корнем становится потомком дерева с меньшим корнем.
// ВАЖНО: sibling обоих деревьев должен быть обработан вызывающей стороной.
func mergeTrees(a, b *BinomialNode) *BinomialNode {
	if a.Key > b.Key {
		a, b = b, a
	}
	// b подвешивается как первый потомок a, его sibling указывает на прежних потомков a
	b.Sibling = a.Child
	a.Child = b
	a.Degree++
	return a
}

// mergeHeaps сливает списки корней двух куч в один отсортированный по степени список.
// Аналогия: сложение двух двоичных чисел — деревья одинаковой степени объединяются.
func mergeHeaps(h1, h2 *BinomialNode) *BinomialNode {
	if h1 == nil {
		return h2
	}
	if h2 == nil {
		return h1
	}

	// Слияние двух отсортированных списков (merge sort-style)
	var head *BinomialNode
	var tail *BinomialNode
	a, b := h1, h2

	// Выбираем голову — дерево с наименьшей степенью
	if a.Degree <= b.Degree {
		head = a
		a = a.Sibling
	} else {
		head = b
		b = b.Sibling
	}
	tail = head

	for a != nil && b != nil {
		if a.Degree <= b.Degree {
			tail.Sibling = a
			a = a.Sibling
		} else {
			tail.Sibling = b
			b = b.Sibling
		}
		tail = tail.Sibling
	}
	if a != nil {
		tail.Sibling = a
	} else {
		tail.Sibling = b
	}

	return head
}

// unionHeaps объединяет два списка корней и «уплотняет» — объединяет деревья
// одинаковой степени (как перенос при сложении двоичных чисел).
func unionHeaps(h1, h2 *BinomialNode) *BinomialNode {
	head := mergeHeaps(h1, h2)
	if head == nil {
		return nil
	}

	var prev *BinomialNode
	curr := head
	next := curr.Sibling

	for next != nil {
		// Случай 1 и 2: степени разные, или три подряд одинаковых — пропускаем
		if curr.Degree != next.Degree ||
			(next.Sibling != nil && next.Sibling.Degree == curr.Degree) {
			prev = curr
			curr = next
		} else {
			// Объединяем curr и next в одно дерево
			afterNext := next.Sibling // сохраняем хвост списка
			// Обнуляем sibling у обоих перед слиянием, чтобы не создать цикл
			curr.Sibling = nil
			next.Sibling = nil
			merged := mergeTrees(curr, next)
			merged.Sibling = afterNext // подключаем хвост обратно
			if prev == nil {
				head = merged
			} else {
				prev.Sibling = merged
			}
			curr = merged
		}
		next = curr.Sibling
	}

	return head
}

// Insert добавляет элемент в биномиальную кучу.
// Создаёт новую кучу из одного элемента и объединяет с текущей.
// Амортизированная сложность: O(1), худший случай: O(log n).
func (h *BinomialHeap) Insert(val int) {
	node := &BinomialNode{Key: val}
	h.head = unionHeaps(h.head, node)
	h.size++
}

// FindMin находит минимальный ключ среди корней всех деревьев.
// Сложность: O(log n) — количество деревьев не более log₂(n)+1.
func (h *BinomialHeap) FindMin() int {
	min := h.head.Key
	curr := h.head.Sibling
	for curr != nil {
		if curr.Key < min {
			min = curr.Key
		}
		curr = curr.Sibling
	}
	return min
}

// ExtractMin удаляет корень с минимальным ключом.
// Его потомки (список биномиальных деревьев) разворачиваются и сливаются
// обратно с основной кучей. Сложность: O(log n).
func (h *BinomialHeap) ExtractMin() int {
	// Ищем дерево с минимальным корнем
	var prevMin *BinomialNode
	minNode := h.head
	prev := (*BinomialNode)(nil)
	curr := h.head

	for curr != nil {
		if curr.Key < minNode.Key {
			minNode = curr
			prevMin = prev
		}
		prev = curr
		curr = curr.Sibling
	}

	// Удаляем minNode из списка корней
	if prevMin == nil {
		h.head = minNode.Sibling
	} else {
		prevMin.Sibling = minNode.Sibling
	}

	// Разворачиваем список потомков minNode (они идут в убывающем порядке степени)
	var reversed *BinomialNode
	child := minNode.Child
	for child != nil {
		next := child.Sibling
		child.Sibling = reversed
		reversed = child
		child = next
	}

	// Сливаем потомков обратно с кучей
	h.head = unionHeaps(h.head, reversed)
	h.size--
	return minNode.Key
}

// Size возвращает количество элементов.
func (h *BinomialHeap) Size() int {
	return h.size
}

// ===================== ЗАМЕР ВРЕМЕНИ С ОТЛОВОМ МАКСИМУМА =====================

// benchOp выполняет op count раз, возвращает общее время и максимальное время
// на 1 операцию (усреднение по блокам из blockSize для отлова деградации).
func benchOp(count int, blockSize int, op func()) (total time.Duration, maxPer time.Duration) {
	start := time.Now()
	blockStart := start
	for i := 0; i < count; i++ {
		op()
		// Каждые blockSize операций замеряем среднее время блока
		if (i+1)%blockSize == 0 {
			blockElapsed := time.Since(blockStart)
			perOp := blockElapsed / time.Duration(blockSize)
			if perOp > maxPer {
				maxPer = perOp
			}
			blockStart = time.Now()
		}
	}
	total = time.Since(start)
	return
}

// ===================== MAIN =====================

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Лабораторная работа №8: Бинарная куча vs Биномиальная куча (min) ===")
	fmt.Println("N = 10^i, i от 3 до 7, по 1000 операций каждого типа")
	fmt.Println()

	blockSize := 10 // блок для отлова максимального времени на 1 операцию

	for i := 3; i <= 7; i++ {
		n := 1
		for j := 0; j < i; j++ {
			n *= 10
		}
		maxVal := n * 10

		fmt.Printf("=== N = %d (10^%d) ===\n", n, i)

		// --- Заполнение ---
		bh := &BinaryHeap{}
		bnH := &BinomialHeap{}

		data := make([]int, n)
		for k := range data {
			data[k] = rand.Intn(maxVal)
		}

		start := time.Now()
		for _, v := range data {
			bh.Insert(v)
		}
		bhFillTime := time.Since(start)

		start = time.Now()
		for _, v := range data {
			bnH.Insert(v)
		}
		bnFillTime := time.Since(start)

		fmt.Printf("  Заполнение BinaryHeap:   %v\n", bhFillTime)
		fmt.Printf("  Заполнение BinomialHeap: %v\n", bnFillTime)

		// --- FindMin 1000 раз (неразрушающая операция — выполняем первой) ---
		bhFindTotal, bhFindMax := benchOp(1000, blockSize, func() {
			bh.FindMin()
		})
		bnFindTotal, bnFindMax := benchOp(1000, blockSize, func() {
			bnH.FindMin()
		})

		fmt.Printf("  FindMin  BinaryHeap:   %v (всего), %v/оп, макс %v/оп\n",
			bhFindTotal, bhFindTotal/1000, bhFindMax)
		fmt.Printf("  FindMin  BinomialHeap: %v (всего), %v/оп, макс %v/оп\n",
			bnFindTotal, bnFindTotal/1000, bnFindMax)

		// --- Insert 1000 новых элементов ---
		newKeys := make([]int, 1000)
		for k := range newKeys {
			newKeys[k] = rand.Intn(maxVal)
		}

		idx := 0
		bhInsTotal, bhInsMax := benchOp(1000, blockSize, func() {
			bh.Insert(newKeys[idx])
			idx++
		})
		idx = 0
		bnInsTotal, bnInsMax := benchOp(1000, blockSize, func() {
			bnH.Insert(newKeys[idx])
			idx++
		})

		fmt.Printf("  Insert   BinaryHeap:   %v (всего), %v/оп, макс %v/оп\n",
			bhInsTotal, bhInsTotal/1000, bhInsMax)
		fmt.Printf("  Insert   BinomialHeap: %v (всего), %v/оп, макс %v/оп\n",
			bnInsTotal, bnInsTotal/1000, bnInsMax)

		// --- ExtractMin 1000 раз (разрушающая — выполняем последней) ---
		// Для бинарной кучи делаем быструю копию массива
		bhCopy := &BinaryHeap{data: make([]int, len(bh.data))}
		copy(bhCopy.data, bh.data)

		bhExtTotal, bhExtMax := benchOp(1000, blockSize, func() {
			if bhCopy.Size() > 0 {
				bhCopy.ExtractMin()
			}
		})
		// Для биномиальной кучи работаем с оригиналом (она больше не нужна)
		bnExtTotal, bnExtMax := benchOp(1000, blockSize, func() {
			if bnH.Size() > 0 {
				bnH.ExtractMin()
			}
		})

		fmt.Printf("  ExtractMin BinaryHeap:   %v (всего), %v/оп, макс %v/оп\n",
			bhExtTotal, bhExtTotal/1000, bhExtMax)
		fmt.Printf("  ExtractMin BinomialHeap: %v (всего), %v/оп, макс %v/оп\n",
			bnExtTotal, bnExtTotal/1000, bnExtMax)

		fmt.Println()
	}
}