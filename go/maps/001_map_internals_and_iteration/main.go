package main

import "fmt"

type Counter struct {
	Value int
}

func main() {
	m := map[string]Counter{
		"a": {Value: 1},
		"b": {Value: 2},
		"c": {Value: 3},
	}

	// p := &m["a"] // Ошибка компиляции: нужно сначала получить результат и потом уже адрес брать от переменной
	// m["a"].Value++ // Ошибка компиляции: Value у map должен быть указателем
	// fmt.Println(p)

	fmt.Println("iteration 1:")
	for k, v := range m { // выведутся рандомно
		fmt.Println(k, v.Value)
	}

	fmt.Println("iteration 2:")
	for k, v := range m { // выведутся рандомно
		fmt.Println(k, v.Value)
	}

	big := make(map[int][128]byte)
	for i := 0; i < 100_000; i++ {
		big[i] = [128]byte{}
	}
	// до перехода на swistable у нас было бы две копии мапы из-за эвакуации
	// на swisstable одна
	for i := 0; i < 100_000; i++ {
		delete(big, i) // delete помечвет что элементы удалены, затирая ключ и значение. Но выделенная память под это еще остается
	}
	fmt.Println("after delete len:", len(big)) // 0, len возвращает счетчик живых элементов, помеченные на удаление туда не входят

	clear(big)                                // затирает все ключи и значнеия, но память остается
	fmt.Println("after clear len:", len(big)) // 0, len возвращает счетчик живых элементов, помеченные на удаление туда не входят

	dyn := map[int]int{1: 10, 2: 20}
	for k := range dyn {
		dyn[k+10] = k * 10 // for range идет по старой таблице. новые dyn у нас не будут. Мы тут пройдемся только по 1 и 2 ключу
		if len(dyn) > 6 {
			break
		}
	}
	fmt.Println("dyn len:", len(dyn)) // 4
}
