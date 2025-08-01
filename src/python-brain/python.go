package brain

import (
	ast "Architect/src/AST"
	"fmt"
)

func (b *Brain) Scan_module() {
	for _, ast := range b.asts {
		fmt.Println("Module ", ast.Get_file_path())
		classes := b.get_classes(ast)
		for _, class := range classes {
			fmt.Println("  Class:", class.class_name)
			for method, _ := range class.methods {
				fmt.Println("		method: ", method)
			}
		}
		fmt.Println("")
	}
}

func (b *Brain) get_classes(ast *ast.AST) []Class {
	Classes := []Class{}
	classes := ast.Exec_query_on_node(get_query(class_definition), ast.Get_root_node())
	for _, matches := range classes {
		for _, class := range matches {
			Class := NewClass(class)
			Class.intit(ast)
			Classes = append(Classes, Class)
		}
	}
	return Classes
}
