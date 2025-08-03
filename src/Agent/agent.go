package agent

import (
	llm "Architect/src/Agent/LLM"
	queue "Architect/src/Agent/MessageQueue"
	promptmgr "Architect/src/PromptMgr"
	types "Architect/src/Types"
	"context"
	"fmt"
	"log"
)

type Agent struct {
	level          int
	Name           string
	Task           string
	context        context.Context
	LLM            llm.LLM
	Processor      Processor
	Parent         *Agent
	prompt_manager promptmgr.PromptManager

	MessageQueue queue.MessageQueue
}

func NewAgent(name string, agent_level int, task string) *Agent {
	Agent := &Agent{
		Name:           name,
		level:          agent_level,
		Task:           task,
		LLM:            llm.NewGeminiLLM(),
		Processor:      NewProcessor(agent_level),
		MessageQueue:   queue.NewMessageQueue(),
		prompt_manager: *promptmgr.NewPromptManager(),
	}
	return Agent
}

func (ag *Agent) Activate() {
	fmt.Println("Agent:: Starting AGENT")
	ag.init_LLM()

	go ag.ActivateMessageWorker()
	go ag.ActivateResponseWorker()
	ag.Processor.set_agent(ag)

	ag.Processor.init()

	for {
		//Infinite loop allowing agent to not exit
	}

}

func (ag *Agent) init_LLM() {
	tools := ag.Processor.get_tools()
	ag.LLM.Add_tools(tools)
	ag.LLM.Activate()
}

func (ag *Agent) set_parent(agent *Agent) {
	ag.Parent = agent
}

func (ag *Agent) get_parent() *Agent {
	return ag.Parent
}

func (ag *Agent) prompt(prompt string) {
}
func (ag *Agent) add_task(task string) {
	ag.Task = task
}
func (ag *Agent) message(message types.Message) {
	ag.MessageQueue.Push(message)
	// go ag.MessageQueue.Push(message)
}

func (ag *Agent) ActivateResponseWorker() {
	ag.Processor.activate_processor_response_worker()
}
func (ag *Agent) ActivateMessageWorker() {
	for message := range ag.MessageQueue.Message_Stream() {
		log.Printf(" # Message : %s -> %s  \n", message.Sender, message.Reciver)
		log.Printf(" # Message : %s  \n\n", message.Message)

		reply := "reply not needed"
		if message.ReplyNeeded {
			reply = "reply is needed"
		}

		prompt := types.ProcessorResponse{
			Text: fmt.Sprintf("Message from %s : %s %s", message.Sender, message.Message, reply),
		}

		llm_response := ag.LLM.Prompt(prompt)
		log.Println(ag.Name, ":: LLM response :", llm_response)
		ag.Processor.process_llm_response(llm_response)
		// processor_response, err := ag.Processor.process_llm_response(llm_response)
		// if processor_response == "WAIT" || processor_response.Text == "EXIT" {
		// 	log.Println("Message Processed completely")
		// 	break
		// }
		// prompt = processor_response
	}

}
