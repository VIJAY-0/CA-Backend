package promptmgr

import (
	"os"
)

type PromptManager struct {
	prompts map[string]string
}

func NewPromptManager() *PromptManager {
	return &PromptManager{
		prompts: make(map[string]string),
	}
}

func (pm *PromptManager) Load(prompts_dir string) {

	L1, err := os.ReadFile("Prompts/L0.md")
	if err != nil {
		panic(err)
	}
	L2, err := os.ReadFile("Prompts/L1.md")
	if err != nil {
		panic(err)
	}
	L3, err := os.ReadFile("Prompts/L2.md")
	if err != nil {
		panic(err)
	}
	pm.prompts["L0"] = string(L1)
	pm.prompts["L1"] = string(L2)
	pm.prompts["L2"] = string(L3)
}

func (pm *PromptManager) Get(key string) (string, error) {
	return pm.prompts[key], nil
}
