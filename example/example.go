package main

import "fmt"

func main() {
	var a, b_b int
	c_c, d_d := 1, 2
	for _, j_j := range []int{1, 2, 3} {
		fmt.Println(j_j)
	}
	fmt.Println(a, b_b, c_c, d_d)
}

func ok_args(a, b int) {}

func badArgs(a, b, c, d int) {}
