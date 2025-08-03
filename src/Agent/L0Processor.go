package agent

import (
	llm "Architect/src/Agent/LLM"
	tools "Architect/src/Agent/Tools"
	types "Architect/src/Types"
	"bufio"
	"fmt"
	"os"

	"google.golang.org/genai"
)

type L0 struct {
	BaseProcessor
	task string
}

func NewL0Processor() *L0 {
	return &L0{
		BaseProcessor: NewBase(),
	}
}

func (p *L0) get_tools() types.Tools {

	return types.Tools{Gemini_tools: []*genai.FunctionDeclaration{
		tools.Query_user,
		tools.Add_L1_Agents,
		tools.Messsage_worker_agents,
	}}
}

func (p *L0) init() {
	p.agent.prompt_manager.Load("NULL")

	//
	var prompt types.ProcessorResponse
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter the task for L0 Agnet: ")
	input, err := reader.ReadString('\n')
	if err != nil {

	}
	prompt.Text, err = p.agent.prompt_manager.Get("L0")

	prompt.Text += " user input: " + input

	p.agent.Task = input

	fmt.Println("User prompt :: ", input)
	llm_response := p.agent.LLM.Prompt(prompt)

	p.process_llm_response(llm_response)
}

func (p *L0) process_processor_response(response types.ProcessorResponse) {
	if response.Text == "ERROR" {

	}
	p.prompt(response)
}

func (p *L0) process_llm_response(response llm.LLM_response) (string, error) {
	/// gemini specific code
	if response.GeminiResponse == nil {
		fmt.Println("LLM response is null")
		return "EXIT", nil
	}

	if len(response.GeminiResponse.Candidates) == 0 {
		return "EXIT", nil
	}
	if response.GeminiResponse.Candidates[0] == nil {
		return "EXIT", nil
	}

	if response.GeminiResponse.Candidates[0].Content == nil {
		return "EXIT", nil
	}
	if response.GeminiResponse.Candidates[0].Content.Parts == nil {
		return "EXIT", nil
	}

	parts := response.GeminiResponse.Candidates[0].Content.Parts

	if len(parts) > 0 && parts[0].Text != "" {
		fmt.Println("Text:", parts[0].Text)
		return "WAIT", nil
	}

	if parts[0].FunctionCall != nil {
		func_call := response.GeminiResponse.Candidates[0].Content.Parts[0].FunctionCall
		fmt.Println("Function Call:", func_call.Name)
		p.process_func_call(func_call)
	}

	return "EXIT", nil
}

func (p *L0) process_func_call(fc *genai.FunctionCall) {
	func_name := fc.Name
	switch func_name {
	case "query_user":
		p.handle_query_user(fc)
	case "add_L1_agents":
		p.handle_add_L1_agents(fc)
	case "message_worker_agents":
		p.handle_message_worker_agents(fc)
	}
}

// / Handlers
func (p *L0) handle_add_L1_agents(fc *genai.FunctionCall) {

	agent_names := []string{}
	tasks := []string{}
	others := []string{}

	for _, agent_data := range fc.Args["agents"].([]interface{}) {
		if agent, ok := agent_data.(map[string]interface{}); ok {
			agent_names = append(agent_names, agent["name"].(string))
			tasks = append(tasks, agent["task"].(string))
			others = append(others, agent["others"].(string))
		}
	}
	ret, err := p.add_L1_agents(agent_names, tasks, others)
	response := types.ProcessorResponse{
		Is_func_call_response: true,
		Func_response:         ret,
		Func_name:             fc.Name,
		Id:                    fc.ID,
	}
	if err != nil {
		response.Text = "ERROR"
	}
	p.send_response(response)

}

func (p *L0) handle_query_user(fc *genai.FunctionCall) {

	query, _ := fc.Args["query"].(string)

	ret, err := p.query_user(query)
	response := types.ProcessorResponse{
		Is_func_call_response: true,
		Func_response:         ret,
		Func_name:             fc.Name,
		Id:                    fc.ID,
	}

	if err != nil {
		response.Text = "ERROR"
	}
	p.send_response(response)

}
func (p *L0) handle_message_worker_agents(fc *genai.FunctionCall) {
	agent_names := []string{}
	messages := []string{}
	reply := []bool{}

	for _, agent_data := range fc.Args["agents"].([]interface{}) {
		if agent, ok := agent_data.(map[string]interface{}); ok {
			agent_names = append(agent_names, agent["name"].(string))
			messages = append(messages, agent["message"].(string))
			reply = append(reply, agent["reply_needed"].(bool))
		}
	}

	ret, err := p.message_worker_agents(agent_names, messages, reply)
	response := types.ProcessorResponse{
		Is_func_call_response: true,
		Func_response:         ret,
		Func_name:             fc.Name,
		Id:                    fc.ID,
	}

	if err != nil {
		response.Text = "ERROR"
	}
	p.send_response(response)

}

// //// LLM tools

func (p *L0) query_user(query string) (string, error) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return input, nil
}

func (p *L0) add_L1_agents(agent_names []string, tasks []string, others []string) (string, error) {
	for i, name := range agent_names {
		fmt.Println("New Agent :", name)
		fmt.Println("Task :", tasks[i])
		fmt.Println("Others Guidelines :", others[i])

		a := NewAgent(name, 1, tasks[i])
		a.set_parent(p.agent)

		p.add_worker(name, a)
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
