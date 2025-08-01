package agent

import (
	llm "Architect/src/Agent/LLM"
	types "Architect/src/Types"
	"fmt"
	"log"
	"os"
	"path"

	"google.golang.org/genai"
)

type L1 struct {
	BaseProcessor
	task    string
	workers map[string]*Agent
}

func NewL1Processor() *L1 {
	return &L1{
		workers: make(map[string]*Agent),
	}
}

func (p *L1) init() {
	var prompt types.ProcessorResponse
	prompt.Text = p.agent.Task
	for {
		// log.Println(p.agent.name, prompt)
		if prompt.Text == "WAIT" {
			continue
		}
		response := p.agent.LLM.Prompt(prompt)
		processor_response := p.process(response)

		if processor_response.Text == "EXIT" {
			fmt.Println("AGENT ", p.agent.Name, " Exiting")
			break
		}

		prompt = processor_response

	}
}

func (p *L1) process(response llm.LLM_response) types.ProcessorResponse {
	/// gemini specific code
	if response.GeminiResponse == nil {
		return types.ProcessorResponse{Text: "EXIT"}
	}

	parts := response.GeminiResponse.Candidates[0].Content.Parts
	if len(parts) > 0 && parts[0].Text != "" {
		fmt.Println("Text:", parts[0].Text)
		return types.ProcessorResponse{Text: "WAIT"}
	}

	if len(parts) > 0 && parts[0].FunctionCall != nil {
		func_call := response.GeminiResponse.Candidates[0].Content.Parts[0].FunctionCall
		fmt.Println("Function Call:", func_call.Name)

		resp := p.process_func_call(func_call)

		return types.ProcessorResponse{
			Is_func_call_response: true,
			Func_name:             func_call.Name,
			Id:                    func_call.ID,
			Func_response:         resp,
		}
	}

	return types.ProcessorResponse{Text: "EXIT"}

}

func (p *L1) process_func_call(fc *genai.FunctionCall) string {
	func_name := fc.Name
	func_args := fc.Args
	switch func_name {
	case "message_parent_agent":
		return p.handle_message_parent_agent(func_args)
	case "create_file":
		return p.handle_create_file(func_args)
	case "message_fellow_agents":
		return p.handle_message_fellow_agents(func_args)
	case "broadcast_to_fellow_agent":
		return p.handle_broadcast_fellow_agents(func_args)
	}
	fmt.Println("Agentic call to : ", func_name)

	return "EXIT"
}

// / Handlers
func (p *L1) handle_message_fellow_agents(func_args map[string]any) string {

	agent_names := []string{}
	messages := []string{}
	for _, agentData := range func_args["agents"].([]interface{}) {
		if agent, ok := agentData.(map[string]interface{}); ok {
			agent_names = append(agent_names, agent["name"].(string))
			messages = append(messages, agent["message"].(string))
		}
	}
	ret, err := p.message_fellow_agents(agent_names, messages)
	if err != nil {
		return "ERROR SENDING MESSAGE"
	}
	return ret
	// }
}
func (p *L1) handle_message_parent_agent(func_args map[string]any) string {
	message := func_args["message"].(string)
	ret, err := p.message_parent_agent(message)
	if err != nil {
		return "ERROR SENDING MESSAGE"
	}
	return ret
}

func (p *L1) handle_broadcast_fellow_agents(func_args map[string]any) string {
	message := func_args["message"].(string)
	ret, err := p.broadcast_fellow_agents(message)
	if err != nil {
		return "ERROR SENDING MESSAGE"
	}
	return ret
}
func (p *L1) handle_create_file(func_args map[string]any) string {
	file_name := func_args["file_name"].(string)
	file_path := func_args["file_path"].(string)
	contents := func_args["contents"].(string)

	ret, err := p.create_file(file_path, file_name, contents)
	if err != nil {
		return "ERROR SENDING MESSAGE"
	}
	return ret
}

// //// LLM tools
func (p *L1) add_L1_agents(agent_names []string, tasks []string, others []string) (string, error) {
	for i, name := range agent_names {
		fmt.Println("New Agent :", name)
		fmt.Println("Task :", tasks[i])
		fmt.Println("Others Guidelines :", others[i])
		a := NewAgent(1)
		a.Parent = p.agent
		a.add_task(tasks[i])
		p.workers[name] = a
	}
	return "DONE", nil
}

func (p *L1) message_fellow_agents(agent_names []string, messages []string) (string, error) {

	return "DONE", nil
}

func (p *L1) broadcast_fellow_agents(messages string) (string, error) {
	return "DONE", nil
}

func (p *L1) message_parent_agent(messages string) (string, error) {

	message := types.Message{Sender: p.agent.Name, Message: messages}
	p.agent.Parent.message(message)
	return "DONE", nil
}

func (p *L1) create_file(file_path string, file_name string, contents string) (string, error) {
	test_dir := "ZZZZ"
	file_path = path.Join(test_dir, file_path)
	err := os.MkdirAll(file_path, os.ModePerm)
	if err != nil {
		log.Printf("Error creating directory: %v", err)
	}
	file_path = path.Join(file_path, file_name)
	file, err := os.Create(file_path)
	if err != nil {
		fmt.Println("Error creating file:", err)
	}
	defer file.Close()

	_, err = file.WriteString(contents)
	if err != nil {
		fmt.Println("Error writing to file:", err)
	}

	fmt.Printf("File created::%s\n", file_name)
	return "DONE", nil
}
