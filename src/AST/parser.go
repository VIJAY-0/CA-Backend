package ast

import (
	"path"

	sitter "github.com/smacker/go-tree-sitter"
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

	}
	return nil, nil
}
