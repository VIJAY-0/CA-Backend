package main

import agent "Architect/src/Agent"

func main() {

	RootAgent := agent.NewAgent(0)
	RootAgent.Name = "Parent"
	RootAgent.Activate()
}
