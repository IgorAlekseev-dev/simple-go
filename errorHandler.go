package main

import "fmt"

var NoErrors = true

func NodeTreePrint(name string, level int) {
	s := ""
	for i := 0; i < level; i++ {
		s += "   "
	}
	fmt.Println(s + name)
}

func ErrorPrint(name string, row int, col int) {
	NoErrors = false
	if row == 0 {
		fmt.Printf("Ошибка! %s\n", name)
	} else {
		fmt.Printf("Ошибка! %s строка %d позиция %d\n", name, row, col)
	}
}
