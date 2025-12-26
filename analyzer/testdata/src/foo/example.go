package foo

import "fmt"

func main() {
	var a, b_b int                       // want "var b_b is in snake case"
	c_c, d_d := 1, 2                     // want "var c_c is in snake case" "var d_d is in snake case"
	for _, j_j := range []int{1, 2, 3} { // want "var j_j is in snake case"
		fmt.Println(j_j)
	}
	fmt.Println(a, b_b, c_c, d_d)
}

func ok_args(a, b int) {} // want "fn ok_args is in snake case"

func badArgs(a, b, c, d int) {} // want "fn badArgs has more than 3 fields"
