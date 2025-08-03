package llm

import (
	types "Architect/src/Types"
	"context"
	"fmt"
	"log"

	"google.golang.org/genai"
)

type GeminiLLM struct {
	basic_LLM
	client *genai.Client
	chat   *genai.Chat
	tools  []*genai.Tool
	ctx    context.Context
}

func NewGeminiLLM() *GeminiLLM {
	gemiini_llm := &GeminiLLM{}
	return gemiini_llm
}

func (g *GeminiLLM) Activate() {
	g.init()
}

func (g *GeminiLLM) init() {
	g.ctx = context.Background()

	var err error
	APIkeys := "AIzaSyDmokcdg8cqizswcxhLLaofKv5uNo1HVm8"
	g.client, err = genai.NewClient(g.ctx, &genai.ClientConfig{
		APIKey:  APIkeys,
		Backend: genai.BackendGeminiAPI,
	})

	if err != nil {
		log.Fatal(err)
	}
	config := g.get_config()
	g.chat, err = g.client.Chats.Create(g.ctx, "gemini-2.0-flash", config, nil)

}

func (g *GeminiLLM) get_config() *genai.GenerateContentConfig {
	config := &genai.GenerateContentConfig{
		Tools: g.tools,
		ToolConfig: &genai.ToolConfig{
			FunctionCallingConfig: &genai.FunctionCallingConfig{
				Mode: genai.FunctionCallingConfigModeAny,
			},
		},
	}

	return config
}

func (g *GeminiLLM) Add_tools(tools types.Tools) {
	fmt.Printf("GeminiLLM:: Adding Tools \n")
	g.tools = []*genai.Tool{
		{
			FunctionDeclarations: tools.Gemini_tools,
		},
	}

}

func (g *GeminiLLM) Chat() {}

func (g *GeminiLLM) Prompt(prompt types.ProcessorResponse) LLM_response {

	var part genai.Part
	if prompt.Is_func_call_response {
		func_resp := &genai.FunctionResponse{
			ID:   prompt.Id,
			Name: prompt.Func_name,
			Response: map[string]interface{}{
				"output": prompt.Func_response,
			},
		}
		part = genai.Part{FunctionResponse: func_resp}
	} else if prompt.Text != "" {
		part = genai.Part{Text: prompt.Text}
	}

	res, err := g.chat.SendMessage(g.ctx, part)
	if err != nil {
		log.Println("GeminiLLM:: LLM end chat error", err)
	}

	return LLM_response{GeminiResponse: res}
}

func (g *GeminiLLM) Set_history(history History) {}

func (g *GeminiLLM) Get_history() {}
