package conceitos

import (
	"fmt"
	"sort"
)

func Arrays() {
	fmt.Println("Arrays are fixed-size sequences of elements of the same type")
	var arr [5]int
	var arr2 = [2]string{"hello", "world"}
	arr3 := [...]int{1, 2, 3, 4, 5}
	arr[0] = 1
	arr[1] = 2
	arr[2] = 3
	arr[3] = 4
	arr[4] = 5
	fmt.Println(arr, arr2, arr3)
// Literal
	s := []int{1, 2, 3, 4, 5}

	// make(tipo, length, capacity)
	s2 := make([]int, 0, 10) // len=0, cap=10

	// A partir de array
	arr4 := [5]int{10, 20, 30, 40, 50}
	s3 := arr4[1:4] // [20, 30, 40]

	// Nil slice vs empty slice
	var nilSlice []int          // nil, len=0, cap=0
	emptySlice := []int{}       // não-nil, len=0, cap=0

	fmt.Println(s, s2, s3, nilSlice == nil, emptySlice == nil)
	// Copiar um slice (evitar compartilhar backing array)
	copia := make([]int, len(s))
	copy(copia, s)

	// Filtrar
	var pares []int
	for _, v := range s {
		if v%2 == 0 {
			pares = append(pares, v)
		}
	}

	// Deletar índice 2
	i := 2
	s = append(s[:i], s[i+1:]...)

	// Converter para array (Go 1.20+)
	arr5 := [3]int([]int{10, 20, 30})

	fmt.Println(copia, pares, s, arr5)
	m := map[string]int{
		"alice": 90,
		"bob":   85,
	}

	// make
	m2 := make(map[string][]string) // map de slices

	// Set
	m["carol"] = 95

	// Get
	nota := m["alice"]

	// Get com verificação (comma ok idiom)
	nota, ok := m["dave"]
	if !ok {
		fmt.Println("dave não encontrado")
	}

	// Delete
	delete(m, "bob")

	// Tamanho
	fmt.Println(len(m))

	fmt.Println(m, m2, nota)
	for k, v := range m {
		fmt.Printf("%s: %d\n", k, v)
	}

	// Iteração ordenada por chave
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s: %d\n", k, m[k])
	}
}