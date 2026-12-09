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

// 3. stmt_list = stmt { ";" stmt } [ ";" ]  (ЗАГЛУШКА ДЛЯ ШАГА 3)
func (p *Parser) parseStmtList(lev int) (Node, bool) {
	cv := NewComposite(NodeStmtList, "stmt_list")
	ErrorPrint(fmt.Sprintf("Разбор операторов ещё не реализован (встречен токен \"%s\").", p.t.Literal), p.t.Line, p.t.Col)
	return cv, false
}
