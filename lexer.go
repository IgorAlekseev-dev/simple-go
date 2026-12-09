package main

import "log"

func isDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

type Lexer struct {
	SourceProgram string       // Исходный текст программы
	Index         int          // Индекс текущего символа в коде
	RowNumber     int          // Номер строки
	RowIndex      int          // Номер текущего символа в строке
	CurrentSymbol byte         // Текущий символ
	Table         *SymbolTable // Семантическая таблица
}

func NewLexer(source string, table *SymbolTable) *Lexer {
	l := &Lexer{
		SourceProgram: source,
		Index:         0,
		RowNumber:     1,
		RowIndex:      0,
		Table:         table,
	}
	l.getChar()
	return l
}

func (l *Lexer) getChar() byte {
	if l.Index >= len(l.SourceProgram) {
		l.CurrentSymbol = 0
		return 0
	}

	ch := l.SourceProgram[l.Index]
	l.Index++

	if ch == '\n' {
		l.RowNumber++
		l.RowIndex = 0
	} else {
		l.RowIndex++
	}

	l.CurrentSymbol = ch

	return l.CurrentSymbol
}

func (l *Lexer) peekChar() byte {
	if l.Index >= len(l.SourceProgram) {
		return 0
	}

	return l.SourceProgram[l.Index]
}

func (l *Lexer) skipWhitespace() {
	for {
		if l.CurrentSymbol == ' ' ||
			l.CurrentSymbol == '\t' ||
			l.CurrentSymbol == '\n' ||
			l.CurrentSymbol == '\r' {
			l.getChar()
			continue
		}
		if l.CurrentSymbol == '/' {
			if l.peekChar() == '/' {
				l.getChar()
				l.getChar()
				for l.CurrentSymbol != '\n' &&
					l.CurrentSymbol != 0 {
					l.getChar()
				}
				continue
			} else if l.peekChar() == '*' {
				l.getChar()
				l.getChar()
				for !(l.CurrentSymbol == '*' && l.peekChar() == '/') {
					if l.CurrentSymbol == 0 {
						log.Printf("Не закрыт многострочный комментарий. Строка %d, Позиция %d", l.RowNumber, l.RowIndex)
						break
					}
					l.getChar()
				}
				l.getChar()
				l.getChar()
				continue
			}
		}
		break
	}
}

func (l *Lexer) readIdentifier() string {
	var word string

	for isLetter(l.CurrentSymbol) || isDigit(l.CurrentSymbol) {
		word += string(l.CurrentSymbol)
		l.getChar()
	}

	return word
}

func (l *Lexer) readNumber() (string, TokenType) {
	tokType := TokenIntLit
	number := ""

	for isDigit(l.CurrentSymbol) {
		number += string(l.CurrentSymbol)
		l.getChar()
	}
	if l.CurrentSymbol == '.' && isDigit(l.peekChar()) {
		tokType = TokenFloatLit
		number += "."
		l.getChar()
		for isDigit(l.CurrentSymbol) {
			number += string(l.CurrentSymbol)
			l.getChar()
		}
	}

	return number, tokType
}

func (l *Lexer) readString() string {
	l.getChar()
	var bytes []byte

	for l.CurrentSymbol != '"' && l.CurrentSymbol != 0 {
		bytes = append(bytes, l.CurrentSymbol)
		l.getChar()
	}

	l.getChar()
	return string(bytes)
}

func (l *Lexer) getToken() Token {
	l.skipWhitespace()
	line := l.RowNumber
	col := l.RowIndex

	if isLetter(l.CurrentSymbol) {
		literal := l.readIdentifier()
		tokType := evaluate(literal)
		tok := Token{
			Type:    tokType,
			Literal: literal,
			Line:    line,
			Col:     col,
		}
		if tokType == TokenIdent {
			tok.Value = l.Table.Evaluate(tok)
		}
		return tok
	} else if isDigit(l.CurrentSymbol) {
		number, tokType := l.readNumber()
		tok := Token{
			Type:    tokType,
			Literal: number,
			Line:    line,
			Col:     col,
		}
		tok.Value = l.Table.Evaluate(tok)
		return tok
	}

	switch l.CurrentSymbol {
	case '(':
		tokType := TokenLParen
		l.getChar()
		return Token{
			Type:    tokType,
			Literal: "(",
			Line:    line,
			Col:     col,
		}
	case ')':
		tokType := TokenRParen
		l.getChar()
		return Token{
			Type:    tokType,
			Literal: ")",
			Line:    line,
			Col:     col,
		}
	case '{':
		tokType := TokenLBrace
		l.getChar()
		return Token{
			Type:    tokType,
			Literal: "{",
			Line:    line,
			Col:     col,
		}
	case '}':
		tokType := TokenRBrace
		l.getChar()
		return Token{
			Type:    tokType,
			Literal: "}",
			Line:    line,
			Col:     col,
		}
	case ';':
		tokType := TokenSemicolon
		l.getChar()
		return Token{
			Type:    tokType,
			Literal: ";",
			Line:    line,
			Col:     col,
		}
	case '=':
		if l.peekChar() == '=' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenEqual,
				Literal: "==",
				Line:    line,
				Col:     col,
			}
		}
		l.getChar()
		return Token{
			Type:    TokenAssign,
			Literal: "=",
			Line:    line,
			Col:     col,
		}
	case '"':
		str := l.readString()
		tok := Token{
			Type:    TokenStringLit,
			Literal: str,
			Line:    line,
			Col:     col,
		}
		tok.Value = l.Table.Evaluate(tok)
		return tok
	case '+':
		if l.peekChar() == '+' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenInc,
				Literal: "++",
				Line:    line,
				Col:     col,
			}
		} else {
			l.getChar()
			return Token{
				Type:    TokenPlus,
				Literal: "+",
				Line:    line,
				Col:     col,
			}
		}
	case '-':
		if l.peekChar() == '-' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenDec,
				Literal: "--",
				Line:    line,
				Col:     col,
			}
		} else {
			l.getChar()
			return Token{
				Type:    TokenMinus,
				Literal: "-",
				Line:    line,
				Col:     col,
			}
		}
	case '!':
		if l.peekChar() == '=' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenNotEqual,
				Literal: "!=",
				Line:    line,
				Col:     col,
			}
		} else {
			l.getChar()
			return Token{
				Type:    TokenNot,
				Literal: "!",
				Line:    line,
				Col:     col,
			}
		}
	case '<':
		if l.peekChar() == '=' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenLessEq,
				Literal: "<=",
				Line:    line,
				Col:     col,
			}
		} else {
			l.getChar()
			return Token{
				Type:    TokenLess,
				Literal: "<",
				Line:    line,
				Col:     col,
			}
		}
	case '>':
		if l.peekChar() == '=' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenGreatEq,
				Literal: ">=",
				Line:    line,
				Col:     col,
			}
		} else {
			l.getChar()
			return Token{
				Type:    TokenGreat,
				Literal: ">",
				Line:    line,
				Col:     col,
			}
		}
	case '&':
		if l.peekChar() == '&' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenAnd,
				Literal: "&&",
				Line:    line,
				Col:     col,
			}
		} else {
			l.getChar()
			return Token{
				Type:    TokenIllegal,
				Literal: "&",
				Line:    line,
				Col:     col,
			}
		}
	case '|':
		if l.peekChar() == '|' {
			l.getChar()
			l.getChar()
			return Token{
				Type:    TokenOr,
				Literal: "||",
				Line:    line,
				Col:     col,
			}
		} else {
			l.getChar()
			return Token{
				Type:    TokenIllegal,
				Literal: "|",
				Line:    line,
				Col:     col,
			}
		}
	case '*':
		l.getChar()
		return Token{
			Type:    TokenStar,
			Literal: "*",
			Line:    line,
			Col:     col,
		}
	case '%':
		l.getChar()
		return Token{
			Type:    TokenPercent,
			Literal: "%",
			Line:    line,
			Col:     col,
		}
	case ',':
		l.getChar()
		return Token{
			Type:    TokenComma,
			Literal: ",",
			Line:    line,
			Col:     col,
		}
	case '/':
		l.getChar()
		return Token{
			Type:    TokenSlash,
			Literal: "/",
			Line:    line,
			Col:     col,
		}
	case 0:
		tokType := TokenEOF
		return Token{
			Type:    tokType,
			Literal: "EOF",
			Line:    line,
			Col:     col,
		}
	default:
		badChar := string(l.CurrentSymbol)
		l.getChar()
		return Token{
			Type:    TokenIllegal,
			Literal: badChar,
			Line:    line,
			Col:     col,
		}
	}
}
