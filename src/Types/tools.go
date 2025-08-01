package types

import "google.golang.org/genai"

type Tools struct {
	Gemini_tools []*genai.FunctionDeclaration
}
