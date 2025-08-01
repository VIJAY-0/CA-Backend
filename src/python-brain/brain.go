package brain

import (
	ast "Architect/src/AST"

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
	}
}

func (b *Brain) scan_files() {
	log.Println("scan files")
	root := "./TESTT/Agent/"

	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	files := []string{}
	filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		if filepath.Ext(path) == ".py" {
			files = append(files, path)
		}
		return nil
	})

	b.files = files
	log.Println("scaning done")
}
