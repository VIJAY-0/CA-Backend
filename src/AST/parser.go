package ast

import (
	"path"

	sitter "github.com/smacker/go-tree-sitter"
	py "github.com/smacker/go-tree-sitter/python"
)

type Parser struct {
	*sitter.Parser
}

type Language struct {
	*sitter.Language
}

var parsers map[string]*Parser

func GetParser(file_name string) (*Parser, *Language) {

	if parsers == nil {
		parsers = make(map[string]*Parser)
	}

	ext := path.Ext(file_name)

	switch ext {
	case ".py":
		{
			return get_py_parser(), &Language{py.GetLanguage()}
		}
	}
	return nil, nil
}

func get_py_parser() *Parser {

	if _, ok := parsers["python"]; ok {
		return parsers["python"]
	}
	parsers["python"] = &Parser{sitter.NewParser()}
	parsers["python"].SetLanguage(py.GetLanguage())
	return parsers["python"]
}
