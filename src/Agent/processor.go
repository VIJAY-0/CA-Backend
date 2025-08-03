package agent

import (
	llm "Architect/src/Agent/LLM"
	queue "Architect/src/Agent/MessageQueue"
	types "Architect/src/Types"
	"fmt"
)

type Processor interface {
	init()
	// add_worker(string, *Agent)
	set_agent(*Agent)
	get_tools() types.Tools
	process_llm_response(llm.LLM_response) (string, error)
	process_processor_response(types.ProcessorResponse)
	activate_processor_response_worker()
}

func NewProcessor(level int) Processor {
	var processor Processor
	switch level {
	case 0:
		processor = NewL0Processor()
	case 1:
		processor = NewL1Processor()
	}

	// processor.set_agent(agent)
	return processor

}

type BaseProcessor struct {
	agent          *Agent
	workers        map[string]*Agent
	response_queue queue.ResponseQueue
}

func NewBase() BaseProcessor {
	base := BaseProcessor{
		workers:        make(map[string]*Agent),
		response_queue: queue.NewResponseQueue(),
	}
	return base
}

func (p *BaseProcessor) set_agent(agent *Agent) {
	p.agent = agent
}
func (p *BaseProcessor) get_agent_name() string {
	return p.agent.Name
}
func (p *BaseProcessor) get_parent_agent_name() string {
	return p.agent.Parent.Name
}
func (p *BaseProcessor) get_task() string {
	return p.agent.Task
}
func (p *BaseProcessor) add_worker(name string, agent *Agent) {
	p.workers[name] = agent
}

func (p *BaseProcessor) prompt(prompt types.ProcessorResponse) llm.LLM_response {
	return p.agent.LLM.Prompt(prompt)
}

func (p *BaseProcessor) message(message types.Message) {
	p.agent.message(message)
}

func (p *BaseProcessor) message_worker(name string, message types.Message) {
	p.workers[name].message(message)
}

func (p *BaseProcessor) message_parent(message types.Message) {
	p.agent.Parent.message(message)
}
func (p *BaseProcessor) send_response(response types.ProcessorResponse) {
	p.response_queue.Push(response)
}

func (p *BaseProcessor) activate_processor_response_worker() {
	fmt.Println("Agent ", p.agent.Name, ":: Response Queue Worker Started")
	for response := range p.response_queue.Response_Stream() {
		p.agent.Processor.process_processor_response(response)
	}
}

func (p *BaseProcessor) save_plan(plan string) (string, error) {
	return "exit", nil
}
