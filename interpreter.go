package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Interpreter struct {
	ts     *SymbolTable
	values map[int]any
	reader *bufio.Reader
}

func NewInterpreter(ts *SymbolTable) *Interpreter {
	return &Interpreter{
		ts:     ts,
		values: make(map[int]any),
		reader: bufio.NewReader(os.Stdin),
	}
}

// Interpret запускает выполнение программы по Дереву операций
func (in *Interpreter) Interpret(pr Node) {
	fmt.Println()
	fmt.Println("3. Выполнение программы")
	fmt.Println()

	comp, ok := pr.(*Composite)
	if !ok || comp.node != NodeProg {
		ErrorPrint("Некорректная структура дерева операций.", 0, 0)
		return
	}

	success := true
	for _, stmt := range comp.children {
		if !in.execStmt(stmt) {
			success = false
			break
		}
	}

	if success && NoErrors {
		fmt.Println()
		fmt.Println("Выполнение программы окончено.")
	}
}

// setVar сохраняет значение в памяти и обновляет Таблицу символов для печати
func (in *Interpreter) setVar(idx int, val any) {
	in.values[idx] = val
	in.ts.Symbols[idx].Value = formatVal(val)
}

func formatVal(val any) string {
	switch v := val.(type) {
	case int:
		return strconv.Itoa(v)
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64)
	case string:
		return v
	case bool:
		return strconv.FormatBool(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func defaultValue(tp ExpType) any {
	switch tp {
	case ExpTypeInt:
		return 0
	case ExpTypeFloat:
		return 0.0
	case ExpTypeString:
		return ""
	case ExpTypeBool:
		return false
	default:
		return nil
	}
}

// execStmt выполняет один оператор AST
func (in *Interpreter) execStmt(n Node) bool {
	comp, ok := n.(*Composite)
	if !ok {
		return true
	}

	switch comp.node {
	case NodeConstDecl:
		return in.execConstDecl(comp)
	case NodeVarDecl:
		return in.execVarDecl(comp)
	case NodeAssign:
		return in.execAssign(comp)
	case NodeIncDec:
		return in.execIncDec(comp)
	case NodeIfStmt:
		return in.execIf(comp)
	case NodeForStmt:
		return in.execFor(comp)
	case NodeScanStmt:
		return in.execScan(comp)
	case NodePrintStmt:
		return in.execPrint(comp, false)
	case NodePrintlnStmt:
		return in.execPrint(comp, true)
	case NodeBlock:
		for _, child := range comp.children {
			if !in.execStmt(child) {
				return false
			}
		}
		return true
	}
	return true
}

func (in *Interpreter) execConstDecl(c *Composite) bool {
	// children: [0]=const_id, [1]=type, [2]=exp
	idNode := c.children[0].(*Term)
	val, _, ok := in.evalExp(c.children[2])
	if !ok {
		return false
	}
	in.setVar(idNode.token.Value, val)
	return true
}

func (in *Interpreter) execVarDecl(c *Composite) bool {
	// Вариант 1: без инициализации (последний ребенок - NodeTypeKind)
	lastIdx := len(c.children) - 1
	if term, ok := c.children[lastIdx].(*Term); ok && term.node == NodeTypeKind {
		for i := 0; i < lastIdx; i++ {
			varNode := c.children[i].(*Term)
			in.setVar(varNode.token.Value, defaultValue(term.typeEl))
		}
		return true
	}

	// Вариант 2: с инициализацией ([0]=var, [1]=type, [2]=exp)
	varNode := c.children[0].(*Term)
	typeNode := c.children[1].(*Term)
	val, valType, ok := in.evalExp(c.children[2])
	if !ok {
		return false
	}
	// Приведение int -> float, если переменная имеет тип float
	if typeNode.typeEl == ExpTypeFloat && valType == ExpTypeInt {
		val = float64(val.(int))
	}
	in.setVar(varNode.token.Value, val)
	return true
}

func (in *Interpreter) execAssign(c *Composite) bool {
	// children: [0]=var, [1]=exp
	varNode := c.children[0].(*Term)
	val, valType, ok := in.evalExp(c.children[1])
	if !ok {
		return false
	}
	if varNode.typeEl == ExpTypeFloat && valType == ExpTypeInt {
		val = float64(val.(int))
	}
	in.setVar(varNode.token.Value, val)
	return true
}

func (in *Interpreter) execIncDec(c *Composite) bool {
	// children: [0]=var, [1]=op (++ или --)
	varNode := c.children[0].(*Term)
	opNode := c.children[1].(*Term)
	idx := varNode.token.Value

	curVal := in.values[idx]
	delta := 1
	if opNode.token.Type == TokenDec {
		delta = -1
	}

	switch v := curVal.(type) {
	case int:
		in.setVar(idx, v+delta)
	case float64:
		in.setVar(idx, v+float64(delta))
	}
	return true
}

func (in *Interpreter) execIf(c *Composite) bool {
	// children: [0]=cond, [1]=thenBlock, [2]=elseBlock (необязательно)
	condVal, _, ok := in.evalExp(c.children[0])
	if !ok {
		return false
	}
	if condVal.(bool) {
		return in.execStmt(c.children[1])
	} else if len(c.children) == 3 {
		return in.execStmt(c.children[2])
	}
	return true
}

func (in *Interpreter) execFor(c *Composite) bool {
	// children: [0]=init, [1]=cond, [2]=post, [3]=block
	if initComp, ok := c.children[0].(*Composite); ok {
		if !in.execStmt(initComp) {
			return false
		}
	}

	for {
		condVal, _, ok := in.evalExp(c.children[1])
		if !ok {
			return false
		}
		if !condVal.(bool) {
			break
		}

		// Выполняем тело цикла
		if !in.execStmt(c.children[3]) {
			return false
		}

		// Выполняем шаг цикла (post)
		if postComp, ok := c.children[2].(*Composite); ok {
			if !in.execStmt(postComp) {
				return false
			}
		}
	}
	return true
}

func (in *Interpreter) execScan(c *Composite) bool {
	for _, child := range c.children {
		varNode := child.(*Term)
		idx := varNode.token.Value
		sym := in.ts.Symbols[idx]

		fmt.Printf("Введите значение переменной \"%s\" (%s): ", sym.Name, sym.Type)
		input, err := in.reader.ReadString('\n')
		if err != nil {
			ErrorPrint("Ошибка чтения с клавиатуры.", varNode.token.Line, varNode.token.Col)
			return false
		}
		input = strings.TrimSpace(input)

		switch ExpType(sym.Type) {
		case ExpTypeInt:
			val, err := strconv.Atoi(input)
			if err != nil {
				ErrorPrint("Введенное значение не является целым числом (int).", varNode.token.Line, varNode.token.Col)
				return false
			}
			in.setVar(idx, val)
		case ExpTypeFloat:
			val, err := strconv.ParseFloat(input, 64)
			if err != nil {
				ErrorPrint("Введенное значение не является вещественным числом (float).", varNode.token.Line, varNode.token.Col)
				return false
			}
			in.setVar(idx, val)
		case ExpTypeBool:
			val, err := strconv.ParseBool(input)
			if err != nil {
				ErrorPrint("Введенное значение не является логическим (true/false).", varNode.token.Line, varNode.token.Col)
				return false
			}
			in.setVar(idx, val)
		case ExpTypeString:
			in.setVar(idx, input)
		}
	}
	return true
}

func (in *Interpreter) execPrint(c *Composite, newLine bool) bool {
	for i, child := range c.children {
		val, _, ok := in.evalExp(child)
		if !ok {
			return false
		}
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(formatVal(val))
	}
	if newLine {
		fmt.Println()
	}
	return true
}

// ---------------- Вычисление выражений ----------------

func toFloat(val any) float64 {
	switch v := val.(type) {
	case int:
		return float64(v)
	case float64:
		return v
	}
	return 0
}

func (in *Interpreter) evalExp(n Node) (any, ExpType, bool) {
	// Если это лист (переменная или литерал)
	if term, isTerm := n.(*Term); isTerm {
		switch term.node {
		case NodeVar:
			val, exists := in.values[term.token.Value]
			if !exists {
				val = defaultValue(term.typeEl)
			}
			return val, term.typeEl, true
		case NodeIntLit:
			v, _ := strconv.Atoi(term.token.Literal)
			return v, ExpTypeInt, true
		case NodeFloatLit:
			v, _ := strconv.ParseFloat(term.token.Literal, 64)
			return v, ExpTypeFloat, true
		case NodeStringLit:
			return term.token.Literal, ExpTypeString, true
		case NodeBoolLit:
			return term.token.Literal == "true", ExpTypeBool, true
		}
		return nil, ExpTypeNone, false
	}

	// Если это составной узел выражения
	comp := n.(*Composite)
	switch comp.node {
	case NodeUnaryExp:
		opNode := comp.children[0].(*Term)
		val, tp, ok := in.evalExp(comp.children[1])
		if !ok {
			return nil, ExpTypeNone, false
		}
		if opNode.token.Type == TokenNot {
			return !val.(bool), ExpTypeBool, true
		}
		// Унарный минус
		if tp == ExpTypeInt {
			return -val.(int), ExpTypeInt, true
		}
		return -val.(float64), ExpTypeFloat, true

	case NodeMultExp:
		val, tp, ok := in.evalExp(comp.children[0])
		if !ok {
			return nil, ExpTypeNone, false
		}
		for i := 1; i < len(comp.children); i += 2 {
			opNode := comp.children[i].(*Term)
			v2, tp2, ok := in.evalExp(comp.children[i+1])
			if !ok {
				return nil, ExpTypeNone, false
			}

			switch opNode.token.Type {
			case TokenStar:
				if tp == ExpTypeInt && tp2 == ExpTypeInt {
					val = val.(int) * v2.(int)
				} else {
					val = toFloat(val) * toFloat(v2)
					tp = ExpTypeFloat
				}
			case TokenSlash:
				if toFloat(v2) == 0 {
					ErrorPrint("Попытка деления на 0.", opNode.token.Line, opNode.token.Col)
					return nil, ExpTypeNone, false
				}
				if tp == ExpTypeInt && tp2 == ExpTypeInt {
					val = val.(int) / v2.(int)
				} else {
					val = toFloat(val) / toFloat(v2)
					tp = ExpTypeFloat
				}
			case TokenPercent:
				if v2.(int) == 0 {
					ErrorPrint("Попытка деления по модулю на 0.", opNode.token.Line, opNode.token.Col)
					return nil, ExpTypeNone, false
				}
				val = val.(int) % v2.(int)
			}
		}
		return val, tp, true

	case NodeAddExp:
		val, tp, ok := in.evalExp(comp.children[0])
		if !ok {
			return nil, ExpTypeNone, false
		}
		for i := 1; i < len(comp.children); i += 2 {
			opNode := comp.children[i].(*Term)
			v2, tp2, ok := in.evalExp(comp.children[i+1])
			if !ok {
				return nil, ExpTypeNone, false
			}

			if opNode.token.Type == TokenPlus {
				if tp == ExpTypeString {
					val = val.(string) + v2.(string)
				} else if tp == ExpTypeInt && tp2 == ExpTypeInt {
					val = val.(int) + v2.(int)
				} else {
					val = toFloat(val) + toFloat(v2)
					tp = ExpTypeFloat
				}
			} else { // TokenMinus
				if tp == ExpTypeInt && tp2 == ExpTypeInt {
					val = val.(int) - v2.(int)
				} else {
					val = toFloat(val) - toFloat(v2)
					tp = ExpTypeFloat
				}
			}
		}
		return val, tp, true

	case NodeRelational:
		v1, _, ok1 := in.evalExp(comp.children[0])
		opNode := comp.children[1].(*Term)
		v2, _, ok2 := in.evalExp(comp.children[2])
		if !ok1 || !ok2 {
			return nil, ExpTypeNone, false
		}
		f1, f2 := toFloat(v1), toFloat(v2)
		switch opNode.token.Type {
		case TokenLess:
			return f1 < f2, ExpTypeBool, true
		case TokenLessEq:
			return f1 <= f2, ExpTypeBool, true
		case TokenGreat:
			return f1 > f2, ExpTypeBool, true
		case TokenGreatEq:
			return f1 >= f2, ExpTypeBool, true
		}

	case NodeEquality:
		v1, tp1, ok1 := in.evalExp(comp.children[0])
		opNode := comp.children[1].(*Term)
		v2, tp2, ok2 := in.evalExp(comp.children[2])
		if !ok1 || !ok2 {
			return nil, ExpTypeNone, false
		}
		var eq bool
		if (tp1 == ExpTypeInt || tp1 == ExpTypeFloat) && (tp2 == ExpTypeInt || tp2 == ExpTypeFloat) {
			eq = toFloat(v1) == toFloat(v2)
		} else {
			eq = v1 == v2
		}
		if opNode.token.Type == TokenNotEqual {
			return !eq, ExpTypeBool, true
		}
		return eq, ExpTypeBool, true

	case NodeLogAnd:
		res := true
		for i := 0; i < len(comp.children); i += 2 {
			v, _, ok := in.evalExp(comp.children[i])
			if !ok {
				return nil, ExpTypeNone, false
			}
			if !v.(bool) {
				res = false
				break // ленивое вычисление: если слева false, дальше проверять не надо
			}
		}
		return res, ExpTypeBool, true

	case NodeLogOr:
		res := false
		for i := 0; i < len(comp.children); i += 2 {
			v, _, ok := in.evalExp(comp.children[i])
			if !ok {
				return nil, ExpTypeNone, false
			}
			if v.(bool) {
				res = true
				break // ленивое вычисление: если слева true, дальше проверять не надо
			}
		}
		return res, ExpTypeBool, true
	}

	return nil, ExpTypeNone, false
}
