package agent

import (
	llm "Architect/src/Agent/LLM"
	messagequeue "Architect/src/Agent/MessageQueue"
	types "Architect/src/Types"
	"context"
	"fmt"
	"log"
)

type Agent struct {
	level     int
	Name      string
	Task      string
	context   context.Context
	LLM       llm.LLM
	Processor Processor
	Parent    *Agent

	MessageQueue messagequeue.MessageQueue
}

func NewAgent(agent_level int) *Agent {
	Agent := &Agent{
		level:        agent_level,
		LLM:          llm.NewGeminiLLM(),
		Processor:    NewProcessor(agent_level),
		MessageQueue: messagequeue.NewMessageQueue(),
	}

	return Agent
}

func (ag *Agent) Activate() {
	fmt.Println("starting AGENT")
	ag.init_LLM()

	go ag.ActivateMessageWorker()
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

func (ag *Agent) prompt(prompt string) {

}

func (ag *Agent) add_task(task string) {
	ag.Task = task
}

func (ag *Agent) message(message types.Message) {
	go ag.MessageQueue.Push(message)
}

func (ag *Agent) ActivateMessageWorker() {
	for message := range ag.MessageQueue.Message_Stream() {

		log.Printf(" # Message : %s -> %s  \n", message.Sender, message.Reciver)
		log.Printf(" # Message : %s  \n\n", message.Message)

		reply := "reply not needed"
		if message.ReplyNeeded {
			reply = "and reply is needed"
		}

		prompt := types.ProcessorResponse{
			Text: fmt.Sprintf("Message from %s : %s %s", message.Sender, message.Message, reply),
		}

		for {

			llm_response := ag.LLM.Prompt(prompt)
			log.Println(" LLM response :", llm_response)

			processor_response := ag.Processor.process(llm_response)

			if processor_response.Text == "WAIT" || processor_response.Text == "EXIT" {
				log.Println("Message Processed completely")
				break
			}
			prompt = processor_response
		}

	}

}
