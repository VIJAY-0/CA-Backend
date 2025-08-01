package brain

import (
	ast "Architect/src/AST"

	sitter "github.com/smacker/go-tree-sitter"
)

type Method struct {
	Node       *sitter.Node
	name       string
	doc_string string
	decorators []string
	args       []string
	body       []string
}

type Class struct {
	Node        *sitter.Node
	decorators  []string
	doc_string  string
	class_name  string
	super_class []string
	constructor Method
	methods     map[string]Method
}

func NewMethod(Node *sitter.Node) Method {
	method := Method{
		Node: Node,
	}
	return method
}

func (m *Method) intit(ast *ast.AST) {
	m.name = ast.Get_src_data(m.Node.ChildByFieldName("name"))
}

func NewClass(Node *sitter.Node) Class {
	cls := Class{
		Node: Node,
	}
	return cls
}

func (c *Class) intit(ast *ast.AST) {
	c.class_name = ast.Get_src_data(c.Node.ChildByFieldName("name"))
	c.extract_methods(ast)
}

func (c *Class) extract_methods(ast *ast.AST) {
	c.methods = make(map[string]Method)
	methods := ast.Exec_query_on_node(get_query(function_definition), c.Node)
	for _, method := range methods {
		meth := NewMethod(method[0])
		meth.intit(ast)
		c.methods[meth.name] = meth
	}
}

func check_decorators(Node *sitter.Node, ast *ast.AST) []string {
	decorators := []string{}
	parent := Node.Parent()
	if parent.Type() == "decorated_definition" {
		for i := range int(parent.ChildCount()) {
			if parent.Child(i).Type() == "decorator" {
				decorators = append(decorators, ast.Get_src_data(parent.Child(i).Child(0)))
			}
		}
	}
	return decorators
}
