package main

import (
	"fmt"
	"math/rand"
	"time"
)

// ===================== УЗЕЛ ДЕРЕВА =====================

// Node — узел бинарного дерева. Хранит ключ, указатели на левого и правого потомков,
// а также высоту поддерева (используется только для AVL).
type Node struct {
	Key    int
	Left   *Node
	Right  *Node
	Height int
}

// ===================== БИНАРНОЕ ДЕРЕВО ПОИСКА (BST) =====================

// BST — обычное бинарное дерево поиска без балансировки.
// Для случайных данных среднее время операций O(log n),
// но для отсортированных данных дерево вырождается в список — O(n).
type BST struct {
	Root *Node
}

// Insert добавляет ключ в BST. Рекурсивно спускается по дереву:
// если ключ меньше текущего — идём влево, иначе — вправо.
func (t *BST) Insert(key int) {
	t.Root = bstInsert(t.Root, key)
}

func bstInsert(node *Node, key int) *Node {
	// Базовый случай: нашли пустое место — создаём новый узел
	if node == nil {
		return &Node{Key: key, Height: 1}
	}
	if key < node.Key {
		node.Left = bstInsert(node.Left, key)
	} else if key > node.Key {
		node.Right = bstInsert(node.Right, key)
	}
	// Дубликаты игнорируются
	return node
}

// Search ищет ключ в BST. Возвращает true, если ключ найден.
func (t *BST) Search(key int) bool {
	return bstSearch(t.Root, key)
}

func bstSearch(node *Node, key int) bool {
	if node == nil {
		return false
	}
	if key == node.Key {
		return true
	}
	if key < node.Key {
		return bstSearch(node.Left, key)
	}
	return bstSearch(node.Right, key)
}

// Delete удаляет ключ из BST. Три случая:
// 1) Лист — просто удаляем.
// 2) Один потомок — заменяем узел потомком.
// 3) Два потомка — заменяем минимальным из правого поддерева.
func (t *BST) Delete(key int) {
	t.Root = bstDelete(t.Root, key)
}

func bstDelete(node *Node, key int) *Node {
	if node == nil {
		return nil
	}
	if key < node.Key {
		node.Left = bstDelete(node.Left, key)
	} else if key > node.Key {
		node.Right = bstDelete(node.Right, key)
	} else {
		// Нашли узел для удаления
		if node.Left == nil {
			return node.Right
		}
		if node.Right == nil {
			return node.Left
		}
		// Два потомка: ищем минимум в правом поддереве
		min := findMin(node.Right)
		node.Key = min.Key
		node.Right = bstDelete(node.Right, min.Key)
	}
	return node
}

// findMin возвращает узел с минимальным ключом в поддереве.
func findMin(node *Node) *Node {
	for node.Left != nil {
		node = node.Left
	}
	return node
}

// ===================== AVL ДЕРЕВО =====================

// AVL — самобалансирующееся бинарное дерево поиска.
// После каждой вставки/удаления выполняется балансировка,
// гарантирующая высоту O(log n) и время операций O(log n).
type AVL struct {
	Root *Node
}

// height возвращает высоту узла (0 для nil).
func height(node *Node) int {
	if node == nil {
		return 0
	}
	return node.Height
}

// updateHeight пересчитывает высоту узла по высотам потомков.
func updateHeight(node *Node) {
	lh := height(node.Left)
	rh := height(node.Right)
	if lh > rh {
		node.Height = lh + 1
	} else {
		node.Height = rh + 1
	}
}

// balanceFactor вычисляет баланс-фактор: разницу высот левого и правого поддеревьев.
// |bf| > 1 означает нарушение AVL-свойства.
func balanceFactor(node *Node) int {
	if node == nil {
		return 0
	}
	return height(node.Left) - height(node.Right)
}

// rotateRight — правый (малый) поворот. Применяется при левом перекосе (bf > 1).
func rotateRight(y *Node) *Node {
	x := y.Left
	b := x.Right
	x.Right = y
	y.Left = b
	updateHeight(y)
	updateHeight(x)
	return x
}

// rotateLeft — левый (малый) поворот. Применяется при правом перекосе (bf < -1).
func rotateLeft(x *Node) *Node {
	y := x.Right
	b := y.Left
	y.Left = x
	x.Right = b
	updateHeight(x)
	updateHeight(y)
	return y
}

// balance выполняет балансировку узла после вставки/удаления.
// Проверяет баланс-фактор и применяет один из 4 случаев поворотов:
// Left-Left, Left-Right, Right-Right, Right-Left.
func balance(node *Node) *Node {
	updateHeight(node)
	bf := balanceFactor(node)

	// Left-Left case
	if bf > 1 && balanceFactor(node.Left) >= 0 {
		return rotateRight(node)
	}
	// Left-Right case
	if bf > 1 && balanceFactor(node.Left) < 0 {
		node.Left = rotateLeft(node.Left)
		return rotateRight(node)
	}
	// Right-Right case
	if bf < -1 && balanceFactor(node.Right) <= 0 {
		return rotateLeft(node)
	}
	// Right-Left case
	if bf < -1 && balanceFactor(node.Right) > 0 {
		node.Right = rotateRight(node.Right)
		return rotateLeft(node)
	}

	return node
}

// Insert добавляет ключ в AVL-дерево с автоматической балансировкой.
func (t *AVL) Insert(key int) {
	t.Root = avlInsert(t.Root, key)
}

func avlInsert(node *Node, key int) *Node {
	if node == nil {
		return &Node{Key: key, Height: 1}
	}
	if key < node.Key {
		node.Left = avlInsert(node.Left, key)
	} else if key > node.Key {
		node.Right = avlInsert(node.Right, key)
	} else {
		return node // дубликаты игнорируются
	}
	return balance(node) // балансировка после вставки
}

// Search ищет ключ в AVL-дереве (идентично BST, т.к. структура та же).
func (t *AVL) Search(key int) bool {
	return bstSearch(t.Root, key)
}

// Delete удаляет ключ из AVL-дерева с автоматической балансировкой.
func (t *AVL) Delete(key int) {
	t.Root = avlDelete(t.Root, key)
}

func avlDelete(node *Node, key int) *Node {
	if node == nil {
		return nil
	}
	if key < node.Key {
		node.Left = avlDelete(node.Left, key)
	} else if key > node.Key {
		node.Right = avlDelete(node.Right, key)
	} else {
		if node.Left == nil {
			return node.Right
		}
		if node.Right == nil {
			return node.Left
		}
		min := findMin(node.Right)
		node.Key = min.Key
		node.Right = avlDelete(node.Right, min.Key)
	}
	return balance(node) // балансировка после удаления
}

// ===================== ПОИСК В МАССИВЕ =====================

// ArraySearch выполняет линейный поиск ключа в массиве.
// Сложность O(n) — для сравнения с деревьями.
func ArraySearch(arr []int, key int) bool {
	for _, v := range arr {
		if v == key {
			return true
		}
	}
	return false
}

// ===================== MAIN: БЕНЧМАРК =====================

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Лабораторная работа: BST vs AVL дерево ===")
	fmt.Println("10 серий тестов, 20 циклов в каждой (10 случайных + 10 отсортированных)")
	fmt.Println()

	// 10 серий тестов
	for series := 0; series < 10; series++ {
		n := 1 << (10 + series) // 2^(10+i): 1024, 2048, ..., 524288
		fmt.Printf("=== Серия %d: N = %d (2^%d) ===\n", series+1, n, 10+series)

		// Диапазон генерируемых значений
		maxVal := n * 10

		// Суммарные времена для усреднения по 10 циклам
		// [0] = случайные данные, [1] = отсортированные данные
		var bstInsertTime [2]time.Duration
		var avlInsertTime [2]time.Duration
		var bstSearchTime [2]time.Duration
		var avlSearchTime [2]time.Duration
		var arrSearchTime [2]time.Duration
		var bstDeleteTime [2]time.Duration
		var avlDeleteTime [2]time.Duration

		// 20 циклов: первые 10 — случайные, вторые 10 — отсортированные
		for cycle := 0; cycle < 20; cycle++ {
			dataType := 0 // 0 = случайные
			if cycle >= 10 {
				dataType = 1 // 1 = отсортированные
			}

			// Генерация массива
			arr := make([]int, n)
			if dataType == 0 {
				// Случайное заполнение
				for i := range arr {
					arr[i] = rand.Intn(maxVal)
				}
			} else {
				// Отсортированный массив (по возрастанию)
				for i := range arr {
					arr[i] = i
				}
			}

			// --- Вставка в BST ---
			bst := &BST{}
			start := time.Now()
			for _, v := range arr {
				bst.Insert(v)
			}
			bstInsertTime[dataType] += time.Since(start)

			// --- Вставка в AVL ---
			avl := &AVL{}
			start = time.Now()
			for _, v := range arr {
				avl.Insert(v)
			}
			avlInsertTime[dataType] += time.Since(start)

			// --- Поиск в BST (1000 операций) ---
			start = time.Now()
			for i := 0; i < 1000; i++ {
				bst.Search(rand.Intn(maxVal))
			}
			bstSearchTime[dataType] += time.Since(start)

			// --- Поиск в AVL (1000 операций) ---
			start = time.Now()
			for i := 0; i < 1000; i++ {
				avl.Search(rand.Intn(maxVal))
			}
			avlSearchTime[dataType] += time.Since(start)

			// --- Поиск в массиве (1000 операций) ---
			start = time.Now()
			for i := 0; i < 1000; i++ {
				ArraySearch(arr, rand.Intn(maxVal))
			}
			arrSearchTime[dataType] += time.Since(start)

			// --- Удаление из BST (1000 операций) ---
			start = time.Now()
			for i := 0; i < 1000; i++ {
				bst.Delete(rand.Intn(maxVal))
			}
			bstDeleteTime[dataType] += time.Since(start)

			// --- Удаление из AVL (1000 операций) ---
			start = time.Now()
			for i := 0; i < 1000; i++ {
				avl.Delete(rand.Intn(maxVal))
			}
			avlDeleteTime[dataType] += time.Since(start)
		}

		// Вывод результатов серии (среднее по 10 циклам)
		labels := [2]string{"Случайные", "Отсортированные"}
		for dt := 0; dt < 2; dt++ {
			fmt.Printf("\n  [%s данные]\n", labels[dt])
			fmt.Printf("    Вставка BST:       %12v (всего),  %v / элемент\n",
				bstInsertTime[dt]/10, bstInsertTime[dt]/time.Duration(10*n))
			fmt.Printf("    Вставка AVL:       %12v (всего),  %v / элемент\n",
				avlInsertTime[dt]/10, avlInsertTime[dt]/time.Duration(10*n))
			fmt.Printf("    Поиск BST:         %12v (1000 оп), %v / операция\n",
				bstSearchTime[dt]/10, bstSearchTime[dt]/10000)
			fmt.Printf("    Поиск AVL:         %12v (1000 оп), %v / операция\n",
				avlSearchTime[dt]/10, avlSearchTime[dt]/10000)
			fmt.Printf("    Поиск массив:      %12v (1000 оп), %v / операция\n",
				arrSearchTime[dt]/10, arrSearchTime[dt]/10000)
			fmt.Printf("    Удаление BST:      %12v (1000 оп), %v / операция\n",
				bstDeleteTime[dt]/10, bstDeleteTime[dt]/10000)
			fmt.Printf("    Удаление AVL:      %12v (1000 оп), %v / операция\n",
				avlDeleteTime[dt]/10, avlDeleteTime[dt]/10000)
		}
		fmt.Println()
	}
}