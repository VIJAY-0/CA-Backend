package agent

import (
	llm "Architect/src/Agent/LLM"
	types "Architect/src/Types"
	"bufio"
	"fmt"
	"os"

	"google.golang.org/genai"
)

type L0 struct {
	BaseProcessor
	task      string
	workers   map[string]*Agent
	Functions map[string]L0_functions
}

type L0_functions func(args ...interface{}) string

type AgentConfig struct {
	name   string
	task   string
	others string
}

func NewL0Processor() *L0 {
	return &L0{
		workers:   make(map[string]*Agent),
		Functions: map[string]L0_functions{},
	}
}

func (p *L0) init() {
	var prompt types.ProcessorResponse

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter the task for L0 Agnet: ")
	prompt.Text, _ = reader.ReadString('\n')
	p.agent.Task = prompt.Text

	for {
		fmt.Println("User prompt :: ", prompt.Text, "\n")
		response := p.agent.LLM.Prompt(prompt)

		processor_response := p.process(response)

		prompt = processor_response

		if processor_response.Text == "EXIT" {
			break
		}

		if processor_response.Text == "WAIT" {
			prompt.Text, _ = reader.ReadString('\n')
		}

	}

}

func (p *L0) process(response llm.LLM_response) types.ProcessorResponse {
	/// gemini specific code
	if response.GeminiResponse == nil {
		fmt.Println("LLM response is null")
		return types.ProcessorResponse{Text: "EXIT"}
	}

	if len(response.GeminiResponse.Candidates) == 0 {
		return types.ProcessorResponse{Text: "EXIT"}

	}
	if response.GeminiResponse.Candidates[0] == nil {
		return types.ProcessorResponse{Text: "EXIT"}

	}

	if response.GeminiResponse.Candidates[0].Content == nil {
		return types.ProcessorResponse{Text: "EXIT"}

	}
	if response.GeminiResponse.Candidates[0].Content.Parts == nil {
		return types.ProcessorResponse{Text: "EXIT"}

	}

	parts := response.GeminiResponse.Candidates[0].Content.Parts

	if len(parts) > 0 && parts[0].Text != "" {
		fmt.Println("Text:", parts[0].Text)
		return types.ProcessorResponse{Text: "WAIT"}
	}

	if parts[0].FunctionCall != nil {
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

func (p *L0) process_func_call(fc *genai.FunctionCall) string {
	func_name := fc.Name
	func_args := fc.Args
	switch func_name {
	case "add_L1_agents":
		return p.handle_add_L1_agents(func_args)
	case "message_worker_agents":
		return p.handle_message_worker_agents(func_args)
	}

	fmt.Println("Agentic call to : ", func_name)
	return "EXIT"
}

// / Handlers
func (p *L0) handle_add_L1_agents(func_args map[string]any) string {

	agent_names := []string{}
	tasks := []string{}
	others := []string{}
	for _, agentData := range func_args["agents"].([]interface{}) {
		if agent, ok := agentData.(map[string]interface{}); ok {
			agent_names = append(agent_names, agent["name"].(string))
			tasks = append(tasks, agent["task"].(string))
			others = append(others, agent["others"].(string))
		}
	}
	ret, err := p.add_L1_agents(agent_names, tasks, others)
	if err != nil {
		return "ERROR SENDING MESSAGE"
	}
	return ret
	// }
}
func (p *L0) handle_message_worker_agents(func_args map[string]any) string {

	agent_names := []string{}
	messages := []string{}
	reply := []bool{}

	for _, agentData := range func_args["agents"].([]interface{}) {
		if agent, ok := agentData.(map[string]interface{}); ok {
			agent_names = append(agent_names, agent["name"].(string))
			messages = append(messages, agent["message"].(string))
			reply = append(reply, agent["reply_needed"].(bool))
		}
	}

	ret, err := p.message_worker_agents(agent_names, messages, reply)
	if err != nil {
		return "ERROR SENDING MESSAGE"
	}
	return ret
	// }
}

// //// LLM tools
func (p *L0) add_L1_agents(agent_names []string, tasks []string, others []string) (string, error) {
	for i, name := range agent_names {
		fmt.Println("New Agent :", name)
		fmt.Println("Task :", tasks[i])
		fmt.Println("Others Guidelines :", others[i])
		a := NewAgent(1)
		a.Name = name
		a.Parent = p.agent
		a.add_task(tasks[i])
		p.workers[name] = a
		go a.Activate()
	}
	return "DONE", nil
}
func (p *L0) message_worker_agents(agent_names []string, messages []string, reply []bool) (string, error) {
	for i, name := range agent_names {
		fmt.Println("Sending Message to worker Agnet :", name)
		agentx := p.workers[name]

		message := types.Message{
			Sender:      p.agent.Name,
			Reciver:     agent_names[i],
			Message:     messages[i],
			ReplyNeeded: reply[i],
		}
		agentx.message(message)
	}
	return "DONE", nil
}
