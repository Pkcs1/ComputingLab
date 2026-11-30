package main

import "fmt"

func main() {
	var n, i, tot, streak, com, max int32

	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		fmt.Scan(&com)
		tot = com + tot
		if com > 0 {
			streak = streak + 1
			if streak > max {
				max = streak
			}
		} else {
			streak = 0
		}
	}
	fmt.Println(tot, max)
}
