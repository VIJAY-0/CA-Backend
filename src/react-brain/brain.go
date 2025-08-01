package brain

import (
	ast "Architect/src/react-brain/ast"
	"log"
	"os"
	"path/filepath"
)

type Brain struct {
	files []string
	asts  map[string]*ast.AST
}

func NewBrain() *Brain {
	return &Brain{files: []string{}}
}

func (b *Brain) Activate() {
	ast.InitParser()
	b.intit()
}

func (b *Brain) intit() {
	b.scan_files()
	b.intit_asts()
}

func (b *Brain) intit_asts() {
	log.Println("Initing ast")
	b.asts = make(map[string]*ast.AST)

	for _, file := range b.files {
		b.asts[file] = ast.NewAST(file)
		b.asts[file].Intit()

	}
}

func (b *Brain) scan_files() {
	log.Println("scan files")
	root := "./TESTT/temp/"
	// root = "./TESTT/temp"
	// root = "./TESTT/temp/"

	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	files := []string{}

	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {

		if err != nil || d.IsDir() {
			return err
		}
		switch filepath.Ext(path) {
		case ".jsx":
			files = append(files, path)
		case ".tsx":
			files = append(files, path)
		}
		return nil
	})

	b.files = files

	// for _, file := range files {
	// 	fmt.Println(file)
	// }
	log.Println("scaning done")

}
