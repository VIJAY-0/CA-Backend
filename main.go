package main

import agent "Architect/src/Agent"

func main() {

	RootAgent := agent.NewAgent("ROOT", 0, "ROOT agent")
	RootAgent.Name = "Parent"
	RootAgent.Activate()
}
