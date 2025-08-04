package agent

import (
	llm "Architect/src/Agent/LLM"
	tools "Architect/src/Agent/Tools"
	types "Architect/src/Types"
	"bufio"
	"fmt"
	"log"
	"os"
	"path"

	"google.golang.org/genai"
)

type L1 struct {
	BaseProcessor
	task string
}

func NewL1Processor() *L1 {
	return &L1{
		BaseProcessor: NewBase(),
	}
}

func (p *L1) get_tools() types.Tools {
	return types.Tools{Gemini_tools: []*genai.FunctionDeclaration{
		tools.Query_user,
		tools.Add_L1_Agents,
		tools.Create_file,
		tools.Messsage_parent_agent,
		tools.Messsage_worker_agents,
		tools.Messsage_fellow_agent,
		tools.Broadcast_to_fellow_agents,
	}}
}

func (p *L1) init() {

	var prompt types.ProcessorResponse
	var err error
	prompt.Text, err = p.agent.prompt_manager.Get("L1")
	if err != nil {

	}

	prompt.Text += "Task : " + p.get_task()
	response := p.prompt(prompt)

	p.process_llm_response(response)
}

func (p *L1) process_processor_response(response types.ProcessorResponse) {
	if response.Text == "ERROR" {

	}
	p.prompt(response)
}

func (p *L1) process_llm_response(response llm.LLM_response) (string, error) {
	/// gemini specific code
	if response.GeminiResponse == nil {
		return "EXIT", fmt.Errorf("null response form LLM")
	}
	parts := response.GeminiResponse.Candidates[0].Content.Parts
	if len(parts) > 0 && parts[0].Text != "" {
		fmt.Println("Text:", parts[0].Text)
		return "TEXT", nil
	}

	if len(parts) > 0 && parts[0].FunctionCall != nil {
		func_call := response.GeminiResponse.Candidates[0].Content.Parts[0].FunctionCall
		fmt.Println("Function Call:", func_call.Name)
		p.process_func_call(func_call)
		// return "NULL", false
	}
	return "EXIT", nil
}

func (p *L1) process_func_call(fc *genai.FunctionCall) {
	func_name := fc.Name
	fmt.Println("Agentic call to : ", func_name)

	switch func_name {
	case "query_user":
		p.handle_query_user(fc)
	case "message_parent_agent":
		p.handle_message_parent_agent(fc)
	case "create_file":
		p.handle_create_file(fc)
	case "message_fellow_agents":
		p.handle_message_fellow_agents(fc)
	case "broadcast_to_fellow_agent":
		p.handle_broadcast_fellow_agents(fc)
	}

}

// / Handlers

func (p *L1) handle_query_user(fc *genai.FunctionCall) {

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

func (p *L1) handle_message_fellow_agents(fc *genai.FunctionCall) {
	func_args := fc.Args

	agent_names := []string{}
	messages := []string{}
	for _, agent_data := range func_args["agents"].([]interface{}) {
		if agent, ok := agent_data.(map[string]interface{}); ok {
			agent_names = append(agent_names, agent["name"].(string))
			messages = append(messages, agent["message"].(string))
		}
	}

	ret, err := p.message_fellow_agents(agent_names, messages)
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
func (p *L1) handle_message_parent_agent(fc *genai.FunctionCall) {
	func_args := fc.Args
	message := func_args["message"].(string)
	ret, err := p.message_parent_agent(message)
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

func (p *L1) handle_broadcast_fellow_agents(fc *genai.FunctionCall) {
	func_args := fc.Args
	message := func_args["message"].(string)
	ret, err := p.broadcast_fellow_agents(message)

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

func (p *L1) handle_create_file(fc *genai.FunctionCall) {
	func_args := fc.Args
	file_name := func_args["file_name"].(string)
	file_path := func_args["file_path"].(string)
	contents := func_args["contents"].(string)

	ret, err := p.create_file(file_path, file_name, contents)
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

func (p *L1) query_user(query string) (string, error) {
	fmt.Println("Query from ", p.agent.Name, ":")
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return input, nil
}

func (p *L1) add_L1_agents(agent_names []string, tasks []string, others []string) (string, error) {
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

func (p *L1) message_fellow_agents(agent_names []string, messages []string) (string, error) {
	return "DONE", nil
}

func (p *L1) broadcast_fellow_agents(messages string) (string, error) {
	return "DONE", nil
}

func (p *L1) message_parent_agent(messages string) (string, error) {
	message := types.Message{
		Sender:  p.get_agent_name(),
		Reciver: p.get_parent_agent_name(),
		Message: messages,
	}
	p.message_parent(message)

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
