package ast

import (
	"fmt"

	sitter "github.com/smacker/go-tree-sitter"
)

func (a *AST) Exec_query_on_node(queryStr string, Node *sitter.Node) [][]*sitter.Node {

	query, err := sitter.NewQuery([]byte(queryStr), a.lang.Language)

	if err != nil {
		panic(err)
	}
	qc := sitter.NewQueryCursor()
	qc.Exec(query, Node)
	matches := [][]*sitter.Node{}
	for {
		match, ok := qc.NextMatch()
		if !ok {
			break
		}
		//all the parameters
		if len(match.Captures) > 0 {
			capture := []*sitter.Node{}
			for _, cap := range match.Captures {
				capture = append(capture, cap.Node)
			}
			matches = append(matches, capture)
		}
	}
	return matches
}

func (a *AST) Trav(n *sitter.Node) {
	fmt.Println(n.Type())
	for ch := 0; ch < int(n.ChildCount()); ch++ {
		a.Trav(n.Child(ch))
	}
}

func (a *AST) Get_src_data(node *sitter.Node) string {
	sb := node.StartByte()
	eb := node.EndByte()
	return string(a.src[sb:eb])

}
