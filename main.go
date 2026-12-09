package main

import (
	"fmt"
	"os"
)

func main() {
	symTable := NewSymbolTable()

	sourceBytes, err := os.ReadFile("program.sgo")
	if err != nil {
		fmt.Println("Ошибка чтения файла:", err)
		return
	}
	source := string(sourceBytes)
	lexer := NewLexer(source, symTable)

	fmt.Println("1. Лексический анализ")
	fmt.Println()
	fmt.Println("Список лексем:")
	fmt.Println("Лексема:             | Тип: | Значение: | Строка: | Позиция:")
	fmt.Println("-----------------------------------------------------")
	for {
		tok := lexer.getToken()
		if tok.Type != TokenEOF {
			fmt.Printf("%-20s | %-4d | %-9d | %-7d | %-8d\n", tok.Literal, tok.Type, tok.Value, tok.Line, tok.Col)
		} else {
			break
		}
	}
	fmt.Println("Лексический анализ закончен.")
	symTable.Print()

	if NoErrors {
		parser := NewParser(source, symTable)
		if operationTree, ok := parser.Parse(); ok {
			symTable.Print()
			parser.IntermediateRepresentationPrint(operationTree)

			// Интерпретация (Выполнение программы)
			interpreter := NewInterpreter(symTable)
			interpreter.Interpret(operationTree)

			// Финальная таблица символов с вычисленными значениями
			symTable.Print()
		}
	}
}
