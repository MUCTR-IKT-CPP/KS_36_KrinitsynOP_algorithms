package main

import (
	"fmt"
	"math/rand"
	"time"
)

// ===================== AVL ДЕРЕВО =====================

// AVLNode — узел AVL-дерева. Хранит ключ, указатели на потомков и высоту поддерева.
type AVLNode struct {
	Key    int
	Left   *AVLNode
	Right  *AVLNode
	Height int
}

// AVL — самобалансирующееся бинарное дерево поиска.
// После каждой вставки/удаления проверяется баланс-фактор
// и применяются повороты для поддержания высоты O(log n).
type AVL struct {
	Root *AVLNode
}

// avlHeight возвращает высоту узла (0 для nil).
func avlHeight(n *AVLNode) int {
	if n == nil {
		return 0
	}
	return n.Height
}

// avlUpdateHeight пересчитывает высоту узла по высотам потомков.
// Высота = 1 + max(высота_левого, высота_правого).
func avlUpdateHeight(n *AVLNode) {
	l, r := avlHeight(n.Left), avlHeight(n.Right)
	if l > r {
		n.Height = l + 1
	} else {
		n.Height = r + 1
	}
}

// avlBF вычисляет баланс-фактор узла = высота_левого - высота_правого.
// |bf| > 1 означает нарушение AVL-инварианта и необходимость поворота.
func avlBF(n *AVLNode) int {
	if n == nil {
		return 0
	}
	return avlHeight(n.Left) - avlHeight(n.Right)
}

// avlRotateRight — правый поворот вокруг y. Применяется при левом перекосе.
func avlRotateRight(y *AVLNode) *AVLNode {
	x := y.Left
	b := x.Right // поддерево B переезжает к y слева
	x.Right = y
	y.Left = b
	// Порядок важен: сначала пересчитываем высоту нижнего узла (y), потом верхнего (x)
	avlUpdateHeight(y)
	avlUpdateHeight(x)
	return x
}

// avlRotateLeft — левый поворот (зеркально к правому).
func avlRotateLeft(x *AVLNode) *AVLNode {
	y := x.Right
	b := y.Left
	y.Left = x
	x.Right = b
	avlUpdateHeight(x)
	avlUpdateHeight(y)
	return y
}

// avlBalance выполняет балансировку узла после изменения.
// Проверяет 4 случая поворотов: LL, LR, RR, RL.
func avlBalance(n *AVLNode) *AVLNode {
	avlUpdateHeight(n)
	bf := avlBF(n)
	// Left-Left: перекос влево, левый потомок тоже тяжелее слева
	if bf > 1 && avlBF(n.Left) >= 0 {
		return avlRotateRight(n)
	}
	// Left-Right: перекос влево, но левый потомок тяжелее справа — двойной поворот
	if bf > 1 && avlBF(n.Left) < 0 {
		n.Left = avlRotateLeft(n.Left)
		return avlRotateRight(n)
	}
	// Right-Right: перекос вправо
	if bf < -1 && avlBF(n.Right) <= 0 {
		return avlRotateLeft(n)
	}
	// Right-Left: двойной поворот
	if bf < -1 && avlBF(n.Right) > 0 {
		n.Right = avlRotateRight(n.Right)
		return avlRotateLeft(n)
	}
	return n
}

// Insert добавляет ключ в AVL-дерево с автобалансировкой.
func (t *AVL) Insert(key int) {
	t.Root = avlInsert(t.Root, key)
}

func avlInsert(n *AVLNode, key int) *AVLNode {
	if n == nil {
		return &AVLNode{Key: key, Height: 1}
	}
	if key < n.Key {
		n.Left = avlInsert(n.Left, key)
	} else if key > n.Key {
		n.Right = avlInsert(n.Right, key)
	} else {
		return n
	}
	return avlBalance(n)
}

// Search ищет ключ в AVL-дереве.
func (t *AVL) Search(key int) bool {
	n := t.Root
	for n != nil {
		if key == n.Key {
			return true
		}
		if key < n.Key {
			n = n.Left
		} else {
			n = n.Right
		}
	}
	return false
}

// avlFindMin возвращает узел с минимальным ключом.
func avlFindMin(n *AVLNode) *AVLNode {
	for n.Left != nil {
		n = n.Left
	}
	return n
}

// Delete удаляет ключ из AVL-дерева с автобалансировкой.
func (t *AVL) Delete(key int) {
	t.Root = avlDelete(t.Root, key)
}

func avlDelete(n *AVLNode, key int) *AVLNode {
	if n == nil {
		return nil
	}
	if key < n.Key {
		n.Left = avlDelete(n.Left, key)
	} else if key > n.Key {
		n.Right = avlDelete(n.Right, key)
	} else {
		// Нашли узел. Три случая:
		if n.Left == nil {
			return n.Right // случаи «нет потомков» и «только правый»
		}
		if n.Right == nil {
			return n.Left // только левый потомок
		}
		// Два потомка: заменяем ключ минимумом из правого поддерева и удаляем его
		m := avlFindMin(n.Right)
		n.Key = m.Key
		n.Right = avlDelete(n.Right, m.Key)
	}
	return avlBalance(n)
}

// ===================== РАНДОМИЗИРОВАННОЕ ДЕРЕВО ПОИСКА =====================

// RNode — узел рандомизированного дерева. Помимо ключа и потомков хранит size —
// количество узлов в поддереве. Это поле используется для вероятностного выбора
// при вставке: новый узел становится корнем с вероятностью 1/(size+1).
type RNode struct {
	Key   int
	Left  *RNode
	Right *RNode
	Size  int
}

// Randomized — рандомизированное бинарное дерево поиска.
// Балансировка не требуется в явном виде: случайные решения при вставке
// обеспечивают математическое ожидание высоты O(log n).
type Randomized struct {
	Root *RNode
}

// rSize возвращает размер поддерева (0 для nil).
func rSize(n *RNode) int {
	if n == nil {
		return 0
	}
	return n.Size
}

// rFixSize пересчитывает размер поддерева как 1 + size(L) + size(R).
// Вызывается после любой перестройки (поворот, вставка, удаление).
func rFixSize(n *RNode) {
	if n != nil {
		n.Size = 1 + rSize(n.Left) + rSize(n.Right)
	}
}

// rRotateRight — правый поворот. Структурно тот же, что в AVL, но без учёта высот.
// Оптимизация: размер нового корня q равен старому размеру p (подсчёт не нужен),
// а для p пересчитываем size полностью через rFixSize.
func rRotateRight(p *RNode) *RNode {
	q := p.Left
	p.Left = q.Right
	q.Right = p
	q.Size = p.Size // новый корень «наследует» общий размер поддерева
	rFixSize(p)
	return q
}

// rRotateLeft — левый поворот (зеркально к правому).
func rRotateLeft(q *RNode) *RNode {
	p := q.Right
	q.Right = p.Left
	p.Left = q
	p.Size = q.Size
	rFixSize(q)
	return p
}

// insertRoot выполняет вставку ключа В КОРЕНЬ поддерева.
// Рекурсивно спускается по BST-пути, а на обратном ходе выполняет повороты,
// которые «поднимают» новый узел в корень поддерева.
// Ключевая идея: после возврата из insertRoot, новый узел гарантированно — корень.
func insertRoot(p *RNode, key int) *RNode {
	if p == nil {
		return &RNode{Key: key, Size: 1}
	}
	if key < p.Key {
		p.Left = insertRoot(p.Left, key)
		// новый узел теперь в корне левого поддерева — поворачиваем вправо, чтобы поднять его
		return rRotateRight(p)
	}
	p.Right = insertRoot(p.Right, key)
	// аналогично справа: поднимаем новый узел левым поворотом
	return rRotateLeft(p)
}

// Insert — основная вставка в рандомизированное дерево.
// Суть рандомизации: в каждом узле с размером s принимается случайное решение —
// с вероятностью 1/(s+1) новый узел становится корнем этого поддерева (insertRoot),
// иначе обычная рекурсивная вставка как в BST.
// Это даёт ожидаемую высоту O(log n) независимо от порядка входных данных.
func (t *Randomized) Insert(key int) {
	t.Root = rInsert(t.Root, key)
}

func rInsert(p *RNode, key int) *RNode {
	if p == nil {
		return &RNode{Key: key, Size: 1}
	}
	// rand.Intn(p.Size+1) == 0 даёт вероятность ровно 1/(size+1)
	if rand.Intn(p.Size+1) == 0 {
		return insertRoot(p, key)
	}
	if key < p.Key {
		p.Left = rInsert(p.Left, key)
	} else if key > p.Key {
		p.Right = rInsert(p.Right, key)
	} else {
		return p
	}
	rFixSize(p)
	return p
}

// Search — обычный BST-поиск.
func (t *Randomized) Search(key int) bool {
	n := t.Root
	for n != nil {
		if key == n.Key {
			return true
		}
		if key < n.Key {
			n = n.Left
		} else {
			n = n.Right
		}
	}
	return false
}

// joinRandomized объединяет два поддерева в одно, сохраняя BST-свойство.
// Предполагается, что все ключи в p меньше всех ключей в q.
// Корень результата выбирается случайно пропорционально размерам:
// p становится корнем с вероятностью p.Size/(p.Size+q.Size), иначе — q.
// Такой выбор сохраняет равномерное распределение форм дерева после удаления.
func joinRandomized(p, q *RNode) *RNode {
	if p == nil {
		return q
	}
	if q == nil {
		return p
	}
	// Если выпал «p» — спускаемся в его правое поддерево и объединяем там с q
	if rand.Intn(p.Size+q.Size) < p.Size {
		p.Right = joinRandomized(p.Right, q)
		rFixSize(p)
		return p
	}
	// Иначе корнем становится q, а p уходит в его левое поддерево
	q.Left = joinRandomized(p, q.Left)
	rFixSize(q)
	return q
}

// Delete удаляет ключ через joinRandomized.
// Преимущество: не нужен поиск минимума как в AVL — достаточно случайно
// слить левое и правое поддеревья удаляемого узла.
func (t *Randomized) Delete(key int) {
	t.Root = rDelete(t.Root, key)
}

func rDelete(p *RNode, key int) *RNode {
	if p == nil {
		return nil
	}
	if key == p.Key {
		// Найден — возвращаем случайное объединение его поддеревьев
		return joinRandomized(p.Left, p.Right)
	}
	if key < p.Key {
		p.Left = rDelete(p.Left, key)
	} else {
		p.Right = rDelete(p.Right, key)
	}
	rFixSize(p)
	return p
}

// ===================== ИЗМЕРЕНИЕ ВЫСОТ =====================

// avlMaxDepth вычисляет максимальную глубину AVL-дерева.
func avlMaxDepth(n *AVLNode) int {
	if n == nil {
		return 0
	}
	l := avlMaxDepth(n.Left)
	r := avlMaxDepth(n.Right)
	if l > r {
		return l + 1
	}
	return r + 1
}

// rMaxDepth вычисляет максимальную глубину рандомизированного дерева.
func rMaxDepth(n *RNode) int {
	if n == nil {
		return 0
	}
	l := rMaxDepth(n.Left)
	r := rMaxDepth(n.Right)
	if l > r {
		return l + 1
	}
	return r + 1
}

// avlLeafDepths собирает глубины всех листьев AVL-дерева (для гистограммы веток).
// Обход в глубину: дошли до узла без потомков — записываем текущую глубину.
func avlLeafDepths(n *AVLNode, depth int, out *[]int) {
	if n == nil {
		return
	}
	if n.Left == nil && n.Right == nil {
		*out = append(*out, depth)
		return
	}
	avlLeafDepths(n.Left, depth+1, out)
	avlLeafDepths(n.Right, depth+1, out)
}

// rLeafDepths — аналогично для рандомизированного дерева.
func rLeafDepths(n *RNode, depth int, out *[]int) {
	if n == nil {
		return
	}
	if n.Left == nil && n.Right == nil {
		*out = append(*out, depth)
		return
	}
	rLeafDepths(n.Left, depth+1, out)
	rLeafDepths(n.Right, depth+1, out)
}

// ===================== MAIN =====================

func main() {
	rand.Seed(time.Now().UnixNano())

	fmt.Println("=== Лабораторная работа №7: AVL vs Рандомизированное дерево ===")
	fmt.Println("Серии для N = 2^i, i от 10 до 18, по 50 повторений в серии")
	fmt.Println()

	// Буферы для гистограмм последней серии
	var lastAvlMaxDepths []int
	var lastRandMaxDepths []int
	var lastAvlLeafDepths []int
	var lastRandLeafDepths []int

	// Главный цикл: 9 серий, N = 2^10, 2^11, ..., 2^18
	for i := 10; i <= 18; i++ {
		n := 1 << i
		fmt.Printf("=== Серия: N = %d (2^%d) ===\n", n, i)

		repeats := 50
		var avlInsTotal, randInsTotal time.Duration
		var avlDelTotal, randDelTotal time.Duration
		var avlSrchTotal, randSrchTotal time.Duration
		var avlMaxD, randMaxD int       // глобальный максимум по повторениям
		var avlMaxDSum, randMaxDSum int // сумма для усреднения

		collectHist := (i == 18)
		if collectHist {
			// сбрасываем буферы, оставляя capacity
			lastAvlMaxDepths = lastAvlMaxDepths[:0]
			lastRandMaxDepths = lastRandMaxDepths[:0]
			lastAvlLeafDepths = lastAvlLeafDepths[:0]
			lastRandLeafDepths = lastRandLeafDepths[:0]
		}

		maxVal := n * 10

		for rep := 0; rep < repeats; rep++ {
			// Генерация общего набора данных (одинаковый для обоих деревьев)
			data := make([]int, n)
			for k := range data {
				data[k] = rand.Intn(maxVal)
			}

			// Заполнение деревьев в одном и том же порядке
			avl := &AVL{}
			for _, v := range data {
				avl.Insert(v)
			}
			rnd := &Randomized{}
			for _, v := range data {
				rnd.Insert(v)
			}

			// Замер максимальных глубин после заполнения
			ad := avlMaxDepth(avl.Root)
			rd := rMaxDepth(rnd.Root)
			if ad > avlMaxD {
				avlMaxD = ad
			}
			if rd > randMaxD {
				randMaxD = rd
			}
			avlMaxDSum += ad
			randMaxDSum += rd

			if collectHist {
				lastAvlMaxDepths = append(lastAvlMaxDepths, ad)
				lastRandMaxDepths = append(lastRandMaxDepths, rd)
				avlLeafDepths(avl.Root, 1, &lastAvlLeafDepths)
				rLeafDepths(rnd.Root, 1, &lastRandLeafDepths)
			}

			// 1000 операций вставки (одинаковые ключи для обоих деревьев)
			insertKeys := make([]int, 1000)
			for k := range insertKeys {
				insertKeys[k] = rand.Intn(maxVal * 2)
			}
			start := time.Now()
			for _, v := range insertKeys {
				avl.Insert(v)
			}
			avlInsTotal += time.Since(start)

			start = time.Now()
			for _, v := range insertKeys {
				rnd.Insert(v)
			}
			randInsTotal += time.Since(start)

			// 1000 операций удаления (ключи из исходных данных — гарантированно существуют)
			delKeys := make([]int, 1000)
			for k := range delKeys {
				delKeys[k] = data[rand.Intn(n)]
			}
			start = time.Now()
			for _, v := range delKeys {
				avl.Delete(v)
			}
			avlDelTotal += time.Since(start)

			start = time.Now()
			for _, v := range delKeys {
				rnd.Delete(v)
			}
			randDelTotal += time.Since(start)

			// 1000 операций поиска
			searchKeys := make([]int, 1000)
			for k := range searchKeys {
				searchKeys[k] = rand.Intn(maxVal)
			}
			start = time.Now()
			for _, v := range searchKeys {
				avl.Search(v)
			}
			avlSrchTotal += time.Since(start)

			start = time.Now()
			for _, v := range searchKeys {
				rnd.Search(v)
			}
			randSrchTotal += time.Since(start)
		}

		// Вывод результатов серии (усреднение по repeats повторений)
		r := time.Duration(repeats)
		fmt.Printf("  Вставка    AVL:  %v / 1000 оп (всего), %v / оп\n",
			avlInsTotal/r, avlInsTotal/(r*1000))
		fmt.Printf("  Вставка    RAND: %v / 1000 оп (всего), %v / оп\n",
			randInsTotal/r, randInsTotal/(r*1000))
		fmt.Printf("  Удаление   AVL:  %v / 1000 оп (всего), %v / оп\n",
			avlDelTotal/r, avlDelTotal/(r*1000))
		fmt.Printf("  Удаление   RAND: %v / 1000 оп (всего), %v / оп\n",
			randDelTotal/r, randDelTotal/(r*1000))
		fmt.Printf("  Поиск      AVL:  %v / 1000 оп (всего), %v / оп\n",
			avlSrchTotal/r, avlSrchTotal/(r*1000))
		fmt.Printf("  Поиск      RAND: %v / 1000 оп (всего), %v / оп\n",
			randSrchTotal/r, randSrchTotal/(r*1000))
		fmt.Printf("  Макс. глубина AVL:  макс=%d, среднее=%.1f\n",
			avlMaxD, float64(avlMaxDSum)/float64(repeats))
		fmt.Printf("  Макс. глубина RAND: макс=%d, среднее=%.1f\n",
			randMaxD, float64(randMaxDSum)/float64(repeats))
		fmt.Println()
	}

	fmt.Println("=== Гистограмма распределения максимальных глубин (последняя серия) ===")
	fmt.Printf("AVL:  собрано %d замеров\n", len(lastAvlMaxDepths))
	fmt.Printf("RAND: собрано %d замеров\n", len(lastRandMaxDepths))
	fmt.Printf("Глубины листьев AVL:  собрано %d\n", len(lastAvlLeafDepths))
	fmt.Printf("Глубины листьев RAND: собрано %d\n", len(lastRandLeafDepths))
}