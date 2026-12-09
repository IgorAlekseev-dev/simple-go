package main

import "fmt"

type Parser struct {
	l  *Lexer
	t  Token
	ts *SymbolTable
}

func NewParser(source string, ts *SymbolTable) *Parser {
	p := &Parser{
		l:  NewLexer(source, ts),
		ts: ts,
	}
	p.nextToken()
	return p
}

// nextToken запрашивает следующую лексему у лексера
func (p *Parser) nextToken() {
	p.t = p.l.getToken()
}

// Parse запускает синтаксический анализ и возвращает (Дерево операций, успешность)
func (p *Parser) Parse() (Node, bool) {
	fmt.Println()
	fmt.Println("2. Синтаксический анализ")
	fmt.Println()
	fmt.Println("Дерево грамматического разбора:")
	fmt.Println()

	pr, ok := p.parseProg(0)
	if ok && NoErrors {
		fmt.Println("Синтаксический анализ окончен.")
	}
	return pr, ok && NoErrors
}

// IntermediateRepresentationPrint выводит готовое Дерево операций (AST)
func (p *Parser) IntermediateRepresentationPrint(pr Node) {
	fmt.Println()
	fmt.Println("Дерево операций (промежуточная форма представления программы):")
	fmt.Println()
	if pr != nil {
		pr.Display(0, 0)
	}
}

// 1. prog = "package" "main" "func" "main" "(" ")" block
func (p *Parser) parseProg(lev int) (Node, bool) {
	cv := NewComposite(NodeProg, "prog")
	f := false

	if p.t.Type == TokenPackage {
		p.nextToken()
		if p.t.Type == TokenMain {
			p.nextToken()
			if p.t.Type == TokenFunc {
				p.nextToken()
				if p.t.Type == TokenMain {
					p.nextToken()
					if p.t.Type == TokenLParen {
						p.nextToken()
						if p.t.Type == TokenRParen {
							p.nextToken()
							if blk, ok := p.parseBlock(lev + 1); ok {
								// Переносим детей блока (список операторов) в корень prog
								if comp, isComp := blk.(*Composite); isComp {
									cv.AddRange(comp.children)
								}
								if p.t.Type == TokenEOF {
									f = true
									NodeTreePrint("prog main", lev)
								} else {
									ErrorPrint("Ожидается конец файла (обнаружен лишний код после main).", p.t.Line, p.t.Col)
								}
							}
						} else {
							ErrorPrint("Ожидается \")\".", p.t.Line, p.t.Col)
						}
					} else {
						ErrorPrint("Ожидается \"(\".", p.t.Line, p.t.Col)
					}
				} else {
					ErrorPrint("Ожидается имя главной функции \"main\".", p.t.Line, p.t.Col)
				}
			} else {
				ErrorPrint("Ожидается ключевое слово \"func\".", p.t.Line, p.t.Col)
			}
		} else {
			ErrorPrint("Ожидается имя пакета \"main\".", p.t.Line, p.t.Col)
		}
	} else {
		ErrorPrint("Ожидается ключевое слово \"package\".", p.t.Line, p.t.Col)
	}

	return cv, f
}

// 2. block = "{" stmt_list "}"
func (p *Parser) parseBlock(lev int) (Node, bool) {
	cv := NewComposite(NodeBlock, "block")
	f := false

	if p.t.Type == TokenLBrace {
		p.nextToken()

		// Временно поддерживаем пустой блок {} для проверки Шага 3.
		// Когда добавим все операторы, внутри будет обязательный parseStmtList.
		if p.t.Type == TokenRBrace {
			p.nextToken()
			f = true
			NodeTreePrint("block (empty)", lev)
			return cv, f
		}

		if sl, ok := p.parseStmtList(lev + 1); ok {
			if comp, isComp := sl.(*Composite); isComp {
				cv.AddRange(comp.children)
			}
			if p.t.Type == TokenRBrace {
				p.nextToken()
				f = true
				NodeTreePrint("block", lev)
			} else {
				ErrorPrint("Ожидается закрывающая фигурная скобка \"}\".", p.t.Line, p.t.Col)
			}
		}
	} else {
		ErrorPrint("Ожидается открывающая фигурная скобка \"{\".", p.t.Line, p.t.Col)
	}

	return cv, f
}

// 3. stmt_list = stmt { ";" stmt } [ ";" ]
func (p *Parser) parseStmtList(lev int) (Node, bool) {
	cv := NewComposite(NodeStmtList, "stmt_list")
	f := false

	if st1, ok := p.parseStmt(lev + 1); ok {
		f = true
		cv.Add(st1)

		for f {
			if p.t.Type == TokenSemicolon {
				p.nextToken() // съедаем ';'
				// Если после ';' сразу идет '}' (завершающая точка с запятой) — выходим
				if p.t.Type == TokenRBrace || p.t.Type == TokenEOF {
					break
				}
				if st2, ok := p.parseStmt(lev + 1); ok {
					cv.Add(st2)
				} else {
					f = false
				}
			} else if p.t.Type == TokenRBrace {
				// Конец блока без последней точки с запятой — допускается грамматикой
				break
			} else {
				ErrorPrint("Ожидается \";\" после оператора.", p.t.Line, p.t.Col)
				f = false
			}
		}
	}

	if f {
		NodeTreePrint("stmt_list", lev)
	}
	return cv, f
}

// 4. stmt = var_decl | const_decl | assign | inc_dec | if_stmt | for_stmt | in_out
func (p *Parser) parseStmt(lev int) (Node, bool) {
	var res Node
	f := false

	switch p.t.Type {
	case TokenVar:
		res, f = p.parseVarDecl(lev + 1)
	case TokenConst:
		res, f = p.parseConstDecl(lev + 1)
	case TokenIdent:
		// И assign, и inc_dec начинаются с имени переменной.
		// Читаем имя и смотрим следующий токен: '=', '++' или '--'
		idTok := p.t
		p.nextToken()
		if p.t.Type == TokenAssign {
			res, f = p.parseAssign(idTok, lev+1)
		} else if p.t.Type == TokenInc || p.t.Type == TokenDec {
			res, f = p.parseIncDec(idTok, lev+1)
		} else {
			ErrorPrint(fmt.Sprintf("Ожидается \"=\", \"++\" или \"--\" после \"%s\".", idTok.Literal), p.t.Line, p.t.Col)
		}
	default:
		ErrorPrint(fmt.Sprintf("Неизвестный или пока не реализованный оператор \"%s\".", p.t.Literal), p.t.Line, p.t.Col)
	}

	if f {
		NodeTreePrint("stmt", lev)
	}
	return res, f
}

// 5. var_decl = "var" ( id_list type | id type "=" exp )
func (p *Parser) parseVarDecl(lev int) (Node, bool) {
	cv := NewComposite(NodeVarDecl, "var_decl")
	f := false

	if p.t.Type == TokenVar {
		p.nextToken()
		if il, idTokens, ok := p.parseIdList(lev + 1); ok {
			if tl, tp, ok := p.parseType(lev + 1); ok {
				cv.AddRange(il.(*Composite).children)
				cv.Add(tl)

				// Записываем тип переменным в Таблицу символов и проверяем повторное объявление
				for _, idTok := range idTokens {
					if p.ts.Symbols[idTok.Value].Type != "-" {
						ErrorPrint(fmt.Sprintf("Переменная \"%s\" уже была объявлена ранее.", idTok.Literal), idTok.Line, idTok.Col)
						return cv, false
					}
					p.ts.Symbols[idTok.Value].Type = string(tp)
				}

				// Проверяем необязательную инициализацию "= exp"
				if p.t.Type == TokenAssign {
					if len(idTokens) > 1 {
						ErrorPrint("Нельзя присваивать одно значение сразу списку переменных при объявлении.", p.t.Line, p.t.Col)
						return cv, false
					}
					p.nextToken() // съедаем '='
					if e, ok := p.parseExp(lev + 1); ok {
						if !isTypeCompatible(tp, e.GetType()) {
							ErrorPrint(fmt.Sprintf("Несовместимость типов: нельзя присвоить %s переменной типа %s.", e.GetType(), tp), idTokens[0].Line, idTokens[0].Col)
							return cv, false
						}
						cv.Add(e)
						f = true
					}
				} else {
					f = true
				}

				if f {
					NodeTreePrint("var_decl", lev)
				}
			}
		}
	}
	return cv, f
}

// 6. const_decl = "const" id type "=" exp
func (p *Parser) parseConstDecl(lev int) (Node, bool) {
	cv := NewComposite(NodeConstDecl, "const_decl")
	f := false

	if p.t.Type == TokenConst {
		p.nextToken()
		if p.t.Type == TokenIdent {
			idTok := p.t
			if p.ts.Symbols[idTok.Value].Type != "-" {
				ErrorPrint(fmt.Sprintf("Идентификатор \"%s\" уже объявлен ранее.", idTok.Literal), idTok.Line, idTok.Col)
				return cv, false
			}
			v := NewTerm(NodeVar, "const_id")
			v.token = idTok
			cv.Add(v)
			p.nextToken()

			if tl, tp, ok := p.parseType(lev + 1); ok {
				cv.Add(tl)
				// Меняем вид в Таблице символов на "Константа" и ставим тип
				p.ts.Symbols[idTok.Value].Kind = KindConst
				p.ts.Symbols[idTok.Value].Type = string(tp)

				if p.t.Type == TokenAssign {
					p.nextToken()
					if e, ok := p.parseExp(lev + 1); ok {
						if !isTypeCompatible(tp, e.GetType()) {
							ErrorPrint(fmt.Sprintf("Несовместимость типов в константе \"%s\": ожидается %s, получено %s.", idTok.Literal, tp, e.GetType()), idTok.Line, idTok.Col)
							return cv, false
						}
						cv.Add(e)
						f = true
						NodeTreePrint("const_decl", lev)
					}
				} else {
					ErrorPrint("Ожидается \"=\" при объявлении константы.", p.t.Line, p.t.Col)
				}
			}
		} else {
			ErrorPrint("Ожидается имя константы.", p.t.Line, p.t.Col)
		}
	}
	return cv, f
}

// 7. type = "int" | "float" | "string" | "bool"
func (p *Parser) parseType(lev int) (Node, ExpType, bool) {
	cv := NewTerm(NodeTypeKind, "type")
	tp := ExpTypeNone
	f := false

	switch p.t.Type {
	case TokenInt:
		tp = ExpTypeInt
	case TokenFloat:
		tp = ExpTypeFloat
	case TokenString:
		tp = ExpTypeString
	case TokenBool:
		tp = ExpTypeBool
	default:
		ErrorPrint(fmt.Sprintf("Ожидается тип данных (int, float, string, bool), а встречено \"%s\".", p.t.Literal), p.t.Line, p.t.Col)
		return cv, tp, false
	}

	cv.token = p.t
	cv.typeEl = tp
	f = true
	NodeTreePrint("type "+string(tp), lev)
	p.nextToken()

	return cv, tp, f
}

// 8. id_list = id { "," id }
func (p *Parser) parseIdList(lev int) (Node, []Token, bool) {
	cv := NewComposite(NodeIdList, "id_list")
	var tokens []Token
	f := false
	names := ""

	if p.t.Type == TokenIdent {
		f = true
		v1 := NewTerm(NodeVar, "var")
		v1.token = p.t
		cv.Add(v1)
		tokens = append(tokens, p.t)
		names = p.t.Literal
		p.nextToken()

		for p.t.Type == TokenComma && f {
			p.nextToken()
			if p.t.Type == TokenIdent {
				v2 := NewTerm(NodeVar, "var")
				v2.token = p.t
				cv.Add(v2)
				tokens = append(tokens, p.t)
				names += ", " + p.t.Literal
				p.nextToken()
			} else {
				ErrorPrint("Ожидается идентификатор после \",\".", p.t.Line, p.t.Col)
				f = false
			}
		}
	} else {
		ErrorPrint("Ожидается идентификатор переменной.", p.t.Line, p.t.Col)
	}

	if f {
		NodeTreePrint("id_list "+names, lev)
	}
	return cv, tokens, f
}

// 9. assign = id "=" exp
func (p *Parser) parseAssign(idTok Token, lev int) (Node, bool) {
	cv := NewComposite(NodeAssign, "assign")
	f := false

	// Проверяем, объявлена ли переменная и не является ли она константой
	sym := p.ts.Symbols[idTok.Value]
	if sym.Type == "-" {
		ErrorPrint(fmt.Sprintf("Переменная \"%s\" используется без объявления.", idTok.Literal), idTok.Line, idTok.Col)
		return cv, false
	}
	if sym.Kind == KindConst {
		ErrorPrint(fmt.Sprintf("Нельзя изменять значение константы \"%s\".", idTok.Literal), idTok.Line, idTok.Col)
		return cv, false
	}

	v := NewTerm(NodeVar, "var")
	v.token = idTok
	v.typeEl = ExpType(sym.Type)
	cv.Add(v)

	p.nextToken() // съедаем '='
	if e, ok := p.parseExp(lev + 1); ok {
		if !isTypeCompatible(v.typeEl, e.GetType()) {
			ErrorPrint(fmt.Sprintf("Несовместимость типов при присваивании: переменная \"%s\" имеет тип %s, а выражение %s.", idTok.Literal, v.typeEl, e.GetType()), idTok.Line, idTok.Col)
			return cv, false
		}
		cv.Add(e)
		f = true
		NodeTreePrint("assign "+idTok.Literal+" =", lev)
	}
	return cv, f
}

// 10. inc_dec = id ( "++" | "--" )
func (p *Parser) parseIncDec(idTok Token, lev int) (Node, bool) {
	cv := NewComposite(NodeIncDec, "inc_dec")
	f := false

	sym := p.ts.Symbols[idTok.Value]
	if sym.Type == "-" {
		ErrorPrint(fmt.Sprintf("Переменная \"%s\" используется без объявления.", idTok.Literal), idTok.Line, idTok.Col)
		return cv, false
	}
	if sym.Kind == KindConst {
		ErrorPrint(fmt.Sprintf("Нельзя изменять константу \"%s\".", idTok.Literal), idTok.Line, idTok.Col)
		return cv, false
	}
	if sym.Type != string(ExpTypeInt) && sym.Type != string(ExpTypeFloat) {
		ErrorPrint(fmt.Sprintf("Операция %s применима только к числам, а \"%s\" имеет тип %s.", p.t.Literal, idTok.Literal, sym.Type), p.t.Line, p.t.Col)
		return cv, false
	}

	v := NewTerm(NodeVar, "var")
	v.token = idTok
	v.typeEl = ExpType(sym.Type)
	cv.Add(v)

	op := NewTerm(NodeOp, "op")
	op.token = p.t
	cv.Add(op)

	opLit := p.t.Literal
	p.nextToken()
	f = true
	NodeTreePrint("inc_dec "+idTok.Literal+opLit, lev)

	return cv, f
}

// Вспомогательная проверка совместимости типов (допускаем int -> float)
func isTypeCompatible(target, source ExpType) bool {
	if target == source {
		return true
	}
	if target == ExpTypeFloat && source == ExpTypeInt {
		return true
	}
	return false
}

// 19. exp = log_or
func (p *Parser) parseExp(lev int) (Node, bool) {
	return p.parseLogOr(lev)
}

// 20. log_or = log_and { "||" log_and }
func (p *Parser) parseLogOr(lev int) (Node, bool) {
	cv := NewComposite(NodeLogOr, "log_or")
	f := false
	s := "log_and"

	if left, ok := p.parseLogAnd(lev + 1); ok {
		f = true
		if p.t.Type != TokenOr {
			NodeTreePrint("log_or: "+s, lev)
			return left, true
		}

		cv.Add(left)
		resType := left.GetType()
		for p.t.Type == TokenOr && f {
			op := NewTerm(NodeOp, "op")
			op.token = p.t
			cv.Add(op)
			s += " || log_and"
			opTok := p.t
			p.nextToken()

			if right, ok := p.parseLogAnd(lev + 1); ok {
				if resType != ExpTypeBool || right.GetType() != ExpTypeBool {
					ErrorPrint(fmt.Sprintf("Операция \"||\" применима только к типу bool (получены %s и %s).", resType, right.GetType()), opTok.Line, opTok.Col)
					return cv, false
				}
				cv.Add(right)
				resType = ExpTypeBool
			} else {
				f = false
			}
		}
		cv.SetType(resType)
	}
	if f {
		NodeTreePrint("log_or: "+s, lev)
	}
	return cv, f
}

// 21. log_and = equality { "&&" equality }
func (p *Parser) parseLogAnd(lev int) (Node, bool) {
	cv := NewComposite(NodeLogAnd, "log_and")
	f := false
	s := "equality"

	if left, ok := p.parseEquality(lev + 1); ok {
		f = true
		if p.t.Type != TokenAnd {
			NodeTreePrint("log_and: "+s, lev)
			return left, true
		}

		cv.Add(left)
		resType := left.GetType()
		for p.t.Type == TokenAnd && f {
			op := NewTerm(NodeOp, "op")
			op.token = p.t
			cv.Add(op)
			s += " && equality"
			opTok := p.t
			p.nextToken()

			if right, ok := p.parseEquality(lev + 1); ok {
				if resType != ExpTypeBool || right.GetType() != ExpTypeBool {
					ErrorPrint(fmt.Sprintf("Операция \"&&\" применима только к типу bool (получены %s и %s).", resType, right.GetType()), opTok.Line, opTok.Col)
					return cv, false
				}
				cv.Add(right)
				resType = ExpTypeBool
			} else {
				f = false
			}
		}
		cv.SetType(resType)
	}
	if f {
		NodeTreePrint("log_and: "+s, lev)
	}
	return cv, f
}

// 22. equality = relational [ ( "==" | "!=" ) relational ]
func (p *Parser) parseEquality(lev int) (Node, bool) {
	cv := NewComposite(NodeEquality, "equality")
	f := false
	s := "relational"

	if left, ok := p.parseRelational(lev + 1); ok {
		f = true
		if p.t.Type != TokenEqual && p.t.Type != TokenNotEqual {
			NodeTreePrint("equality: "+s, lev)
			return left, true
		}

		cv.Add(left)
		op := NewTerm(NodeOp, "op")
		op.token = p.t
		cv.Add(op)
		s += " " + p.t.Literal + " relational"
		opTok := p.t
		p.nextToken()

		if right, ok := p.parseRelational(lev + 1); ok {
			t1, t2 := left.GetType(), right.GetType()
			// Сравнивать можно одинаковые типы, либо int и float
			bothNum := (t1 == ExpTypeInt || t1 == ExpTypeFloat) && (t2 == ExpTypeInt || t2 == ExpTypeFloat)
			if t1 != t2 && !bothNum {
				ErrorPrint(fmt.Sprintf("Нельзя сравнить %s и %s операцией \"%s\".", t1, t2, opTok.Literal), opTok.Line, opTok.Col)
				return cv, false
			}
			cv.Add(right)
			cv.SetType(ExpTypeBool)
		} else {
			f = false
		}
	}
	if f {
		NodeTreePrint("equality: "+s, lev)
	}
	return cv, f
}

// 23. relational = add_exp [ ( "<" | "<=" | ">" | ">=" ) add_exp ]
func (p *Parser) parseRelational(lev int) (Node, bool) {
	cv := NewComposite(NodeRelational, "relational")
	f := false
	s := "add_exp"

	if left, ok := p.parseAddExp(lev + 1); ok {
		f = true
		isRel := p.t.Type == TokenLess || p.t.Type == TokenLessEq || p.t.Type == TokenGreat || p.t.Type == TokenGreatEq
		if !isRel {
			NodeTreePrint("relational: "+s, lev)
			return left, true
		}

		cv.Add(left)
		op := NewTerm(NodeOp, "op")
		op.token = p.t
		cv.Add(op)
		s += " " + p.t.Literal + " add_exp"
		opTok := p.t
		p.nextToken()

		if right, ok := p.parseAddExp(lev + 1); ok {
			t1, t2 := left.GetType(), right.GetType()
			bothNum := (t1 == ExpTypeInt || t1 == ExpTypeFloat) && (t2 == ExpTypeInt || t2 == ExpTypeFloat)
			if !bothNum {
				ErrorPrint(fmt.Sprintf("Операция \"%s\" применима только к числам (получены %s и %s).", opTok.Literal, t1, t2), opTok.Line, opTok.Col)
				return cv, false
			}
			cv.Add(right)
			cv.SetType(ExpTypeBool)
		} else {
			f = false
		}
	}
	if f {
		NodeTreePrint("relational: "+s, lev)
	}
	return cv, f
}

// 24. add_exp = mult_exp { ( "+" | "-" ) mult_exp }
func (p *Parser) parseAddExp(lev int) (Node, bool) {
	cv := NewComposite(NodeAddExp, "add_exp")
	f := false
	s := "mult_exp"

	if left, ok := p.parseMultExp(lev + 1); ok {
		f = true
		if p.t.Type != TokenPlus && p.t.Type != TokenMinus {
			NodeTreePrint("add_exp: "+s, lev)
			return left, true
		}

		cv.Add(left)
		resType := left.GetType()
		for (p.t.Type == TokenPlus || p.t.Type == TokenMinus) && f {
			op := NewTerm(NodeOp, "op")
			op.token = p.t
			cv.Add(op)
			s += " " + p.t.Literal + " mult_exp"
			opTok := p.t
			p.nextToken()

			if right, ok := p.parseMultExp(lev + 1); ok {
				t2 := right.GetType()
				if opTok.Type == TokenPlus && resType == ExpTypeString && t2 == ExpTypeString {
					resType = ExpTypeString // конкатенация строк
				} else if (resType == ExpTypeInt || resType == ExpTypeFloat) && (t2 == ExpTypeInt || t2 == ExpTypeFloat) {
					if resType == ExpTypeFloat || t2 == ExpTypeFloat {
						resType = ExpTypeFloat
					} else {
						resType = ExpTypeInt
					}
				} else {
					ErrorPrint(fmt.Sprintf("Несовместимые типы %s и %s для операции \"%s\".", resType, t2, opTok.Literal), opTok.Line, opTok.Col)
					return cv, false
				}
				cv.Add(right)
			} else {
				f = false
			}
		}
		cv.SetType(resType)
	}
	if f {
		NodeTreePrint("add_exp: "+s, lev)
	}
	return cv, f
}

// 25. mult_exp = unary_exp { ( "*" | "/" | "%" ) unary_exp }
func (p *Parser) parseMultExp(lev int) (Node, bool) {
	cv := NewComposite(NodeMultExp, "mult_exp")
	f := false
	s := "unary_exp"

	if left, ok := p.parseUnaryExp(lev + 1); ok {
		f = true
		if p.t.Type != TokenStar && p.t.Type != TokenSlash && p.t.Type != TokenPercent {
			NodeTreePrint("mult_exp: "+s, lev)
			return left, true
		}

		cv.Add(left)
		resType := left.GetType()
		for (p.t.Type == TokenStar || p.t.Type == TokenSlash || p.t.Type == TokenPercent) && f {
			op := NewTerm(NodeOp, "op")
			op.token = p.t
			cv.Add(op)
			s += " " + p.t.Literal + " unary_exp"
			opTok := p.t
			p.nextToken()

			if right, ok := p.parseUnaryExp(lev + 1); ok {
				t2 := right.GetType()
				if opTok.Type == TokenPercent {
					if resType != ExpTypeInt || t2 != ExpTypeInt {
						ErrorPrint(fmt.Sprintf("Операция \"%%\" применима только к типу int (получены %s и %s).", resType, t2), opTok.Line, opTok.Col)
						return cv, false
					}
					resType = ExpTypeInt
				} else if (resType == ExpTypeInt || resType == ExpTypeFloat) && (t2 == ExpTypeInt || t2 == ExpTypeFloat) {
					if resType == ExpTypeFloat || t2 == ExpTypeFloat {
						resType = ExpTypeFloat
					} else {
						resType = ExpTypeInt
					}
				} else {
					ErrorPrint(fmt.Sprintf("Несовместимые типы %s и %s для операции \"%s\".", resType, t2, opTok.Literal), opTok.Line, opTok.Col)
					return cv, false
				}
				cv.Add(right)
			} else {
				f = false
			}
		}
		cv.SetType(resType)
	}
	if f {
		NodeTreePrint("mult_exp: "+s, lev)
	}
	return cv, f
}

// 26. unary_exp = ( "!" | "-" ) unary_exp | primary
func (p *Parser) parseUnaryExp(lev int) (Node, bool) {
	if p.t.Type == TokenNot || p.t.Type == TokenMinus {
		cv := NewComposite(NodeUnaryExp, "unary_exp")
		op := NewTerm(NodeOp, "op")
		op.token = p.t
		cv.Add(op)
		opTok := p.t
		p.nextToken()

		if operand, ok := p.parseUnaryExp(lev + 1); ok {
			opType := operand.GetType()
			if opTok.Type == TokenNot {
				if opType != ExpTypeBool {
					ErrorPrint(fmt.Sprintf("Операция \"!\" применима только к типу bool (получен %s).", opType), opTok.Line, opTok.Col)
					return cv, false
				}
				cv.SetType(ExpTypeBool)
			} else { // унарный минус
				if opType != ExpTypeInt && opType != ExpTypeFloat {
					ErrorPrint(fmt.Sprintf("Унарный минус применим только к числам (получен %s).", opType), opTok.Line, opTok.Col)
					return cv, false
				}
				cv.SetType(opType)
			}
			cv.Add(operand)
			NodeTreePrint("unary_exp "+opTok.Literal, lev)
			return cv, true
		}
		return cv, false
	}

	return p.parsePrimary(lev + 1)
}

// 27. primary = id | int_lit | float_lit | string_lit | "true" | "false" | "(" exp ")"
func (p *Parser) parsePrimary(lev int) (Node, bool) {
	if p.t.Type == TokenLParen {
		p.nextToken() // съели '('
		if e, ok := p.parseExp(lev + 1); ok {
			if p.t.Type == TokenRParen {
				p.nextToken() // съели ')'
				NodeTreePrint("primary (exp)", lev)
				return e, true
			}
			ErrorPrint("Ожидается закрывающая скобка \")\".", p.t.Line, p.t.Col)
			return e, false
		}
		return NewTerm(NodeNone, "none"), false
	}

	var cv *Term
	switch p.t.Type {
	case TokenIdent:
		sym := p.ts.Symbols[p.t.Value]
		if sym.Type == "-" {
			ErrorPrint(fmt.Sprintf("Переменная \"%s\" используется, не имея объявления.", p.t.Literal), p.t.Line, p.t.Col)
			return NewTerm(NodeNone, "none"), false
		}
		cv = NewTerm(NodeVar, "var")
		cv.typeEl = ExpType(sym.Type)
	case TokenIntLit:
		cv = NewTerm(NodeIntLit, "int")
		cv.typeEl = ExpTypeInt
	case TokenFloatLit:
		cv = NewTerm(NodeFloatLit, "float")
		cv.typeEl = ExpTypeFloat
	case TokenStringLit:
		cv = NewTerm(NodeStringLit, "string")
		cv.typeEl = ExpTypeString
	case TokenTrue, TokenFalse:
		cv = NewTerm(NodeBoolLit, "bool")
		cv.typeEl = ExpTypeBool
	default:
		ErrorPrint(fmt.Sprintf("Ожидалось значение, переменная или \"(\", встречено \"%s\".", p.t.Literal), p.t.Line, p.t.Col)
		return NewTerm(NodeNone, "none"), false
	}

	cv.token = p.t
	NodeTreePrint("primary "+p.t.Literal, lev)
	p.nextToken()
	return cv, true
}
