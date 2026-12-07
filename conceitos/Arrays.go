package conceitos

import (
	"fmt"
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

}