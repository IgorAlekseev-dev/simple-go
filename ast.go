package main

import (
	"strconv"
)

type NodeType int

const (
	NodeNone NodeType = iota
	NodeProg
	NodeBlock
	NodeStmtList
	NodeStmt
	NodeVarDecl
	NodeConstDecl
	NodeTypeKind
	NodeIdList
	NodeAssign
	NodeIncDec
	NodeIfStmt
	NodeForStmt
	NodeForHeader
	NodeInOut
	NodeScanStmt
	NodePrintStmt
	NodePrintlnStmt
	NodeExpList
	NodeExp
	NodeLogOr
	NodeLogAnd
	NodeEquality
	NodeRelational
	NodeAddExp
	NodeMultExp
	NodeUnaryExp
	NodePrimary
	NodeVar
	NodeIntLit
	NodeFloatLit
	NodeStringLit
	NodeBoolLit
	NodeOp
)

type ExpType string

const (
	ExpTypeNone   ExpType = "none"
	ExpTypeInt    ExpType = "int"
	ExpTypeFloat  ExpType = "float"
	ExpTypeString ExpType = "string"
	ExpTypeBool   ExpType = "bool"
)

type Node interface {
	Display(level int, num int)
	Add(node Node)
	AddRange(nodeList []Node)
	Remove(node Node)
	GetType() ExpType
	SetType(t ExpType)
}

type Composite struct {
	node     NodeType
	name     string
	typeEl   ExpType
	children []Node
}

func NewComposite(nodeType NodeType, name string) *Composite {
	return &Composite{
		node:   nodeType,
		name:   name,
		typeEl: ExpTypeNone,
	}
}

func (c *Composite) Display(level int, num int) {
	NodeTreePrint(strconv.Itoa(num)+" "+c.name, level)
	for i, ch := range c.children {
		ch.Display(level+1, i)
	}
}

func (c *Composite) Add(node Node) {
	c.children = append(c.children, node)
}

func (c *Composite) AddRange(nodeList []Node) {
	c.children = append(c.children, nodeList...)
}

func (c *Composite) Remove(node Node) {
	index := -1
	for p, v := range c.children {
		if v == node {
			index = p
			break
		}
	}

	if index >= 0 {
		c.children = append(c.children[:index], c.children[index+1:]...)
	}
}

func (c *Composite) GetType() ExpType {
	return c.typeEl
}

func (c *Composite) SetType(t ExpType) {
	c.typeEl = t
}

type Term struct {
	node   NodeType
	name   string
	typeEl ExpType
	token  Token
}

func NewTerm(nodeType NodeType, name string) *Term {
	return &Term{
		node:   nodeType,
		name:   name,
		typeEl: ExpTypeNone,
	}
}

func (t *Term) Display(level int, num int) {
	NodeTreePrint(strconv.Itoa(num)+" "+t.name+" "+t.token.Literal, level)
}

func (t *Term) GetType() ExpType {
	return t.typeEl
}

func (t *Term) SetType(tp ExpType) {
	t.typeEl = tp
}

func (t *Term) Add(node Node)            {}
func (t *Term) AddRange(nodeList []Node) {}
func (t *Term) Remove(node Node)         {}
