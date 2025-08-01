package agent

import (
	llm "Architect/src/Agent/LLM"
	types "Architect/src/Types"
)

type Processor interface {
	init()
	// add_worker(string, *Agent)
	set_agent(*Agent)
	get_tools() types.Tools
	process(llm.LLM_response) types.ProcessorResponse
}

func NewProcessor(level int) Processor {
	switch level {
	case 0:
		return NewL0Processor()

	case 1:
		return NewL1Processor()
	}
	return nil
}

type BaseProcessor struct {
	agent *Agent
	// wait_group sync.WaitGroup
	// channel    chan<- string
}

func (p *BaseProcessor) set_agent(agent *Agent) {
	p.agent = agent
}

func (p *BaseProcessor) save_plan(plan string) (string, error) {
	return "exit", nil
}
