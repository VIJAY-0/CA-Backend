package llm

import (
	types "Architect/src/Types"

	"google.golang.org/genai"
)

type LLM interface {
	Activate()
	Add_tools(tools types.Tools)
	Prompt(types.ProcessorResponse) LLM_response
	Chat()
	Set_history(History)
	Get_history()
}

type History struct {
}

type LLM_response struct {
	GeminiResponse *genai.GenerateContentResponse
}

type basic_LLM struct {
}
