package ast

import (
	"context"
	"os"

	sitter "github.com/smacker/go-tree-sitter"
)

type AST struct {
	file_path string
	src       []byte
	tree      *sitter.Tree
	parser    *Parser
	lang      *Language
}

func NewAST(file_path string) *AST {
	parser, language := GetParser(file_path)
	ast := &AST{
		file_path: file_path,
		parser:    parser,
		lang:      language,
	}
	ast.init()
	return ast
}

func (a *AST) init() {
	var err error
	a.src, err = os.ReadFile(a.file_path)
	if err != nil {
		panic(err)
	}
	a.tree, err = a.parser.ParseCtx(context.Background(), nil, a.src)
	if err != nil {
		panic(err)
	}
}

func (a *AST) Get_root_node() *sitter.Node {
	return a.tree.RootNode()
}

func (a *AST) Get_file_path() string {
	return a.file_path
}
