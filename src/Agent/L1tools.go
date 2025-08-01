package agent

import (
	types "Architect/src/Types"

	"google.golang.org/genai"
)

func (p *L1) get_tools() types.Tools {
	addL1Agents := &genai.FunctionDeclaration{
		Name:        "add_L1_agents",
		Description: "Add one or more L1 agents and give them tasks to compplete",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"agents": {
					Type:        genai.TypeArray,
					Description: "A list of agents to create",
					Items: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name":   {Type: genai.TypeString, Description: "Name of the agent to refer it afterwards"},
							"task":   {Type: genai.TypeString, Description: "Detailed desription of the  task that this agent is responsible to complete"},
							"others": {Type: genai.TypeString, Description: "Other information like contract and rules etc that it needs to adhere"},
						},
						Required: []string{"name", "task", "others"},
					},
				},
			},
			Required: []string{"agents"},
		},
	}

	messsage_worker_agents := &genai.FunctionDeclaration{
		Name:        "message_worker_agents",
		Description: "send a message , query or any form of communication to your worker agents",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"agents": {
					Type:        genai.TypeArray,
					Description: "A list of agents to create",
					Items: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"name":         {Type: genai.TypeString, Description: "Name of the agent to send the message to"},
							"message":      {Type: genai.TypeString, Description: "message contents , it can be a question or a information or anything else, etc"},
							"reply_needed": {Type: genai.TypeBoolean, Description: "if the reply is needed for this message 0 for no 1 for yes"},
						},
						Required: []string{"name", "message", "reply_needed"},
					},
				},
			},
			Required: []string{"agents"},
		},
	}

	create_file := &genai.FunctionDeclaration{
		Name:        "create_file",
		Description: "create file with file name and contents",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"file_path": {Type: genai.TypeString, Description: "path to the dir where file to be created"},
				"file_name": {Type: genai.TypeString, Description: "name of the file"},
				"contents":  {Type: genai.TypeBoolean, Description: "the contents of the file ,a long string"},
			},
			Required: []string{"file_path", "file_name", "contents"},
		},
	}

	messsage_parent_agent := &genai.FunctionDeclaration{
		Name:        "message_parent_agent",
		Description: "send a message , query or any form of communication to your parent agent",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"message":      {Type: genai.TypeString, Description: "message contents , it can be a question or a information or anything else, etc"},
				"reply_needed": {Type: genai.TypeBoolean, Description: "if the reply is needed for this message 0 for no 1 for yes"},
			},
			Required: []string{"message", "reply_needed"},
		},
	}

	messsage_fellow_agent := &genai.FunctionDeclaration{
		Name:        "message_fellow_agent",
		Description: "send a message , query or any form of communication to your fellow  agent",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"name":         {Type: genai.TypeString, Description: "Name of the agent to send the message to"},
				"message":      {Type: genai.TypeString, Description: "message contents , it can be a question or a information or anything else, etc"},
				"reply_needed": {Type: genai.TypeBoolean, Description: "if the reply is needed for this message 0 for no 1 for yes"},
			},
			Required: []string{"name", "message", "reply_needed"},
		},
	}

	broadcast_to_fellow_agents := &genai.FunctionDeclaration{
		Name:        "broadcast_to_fellow_agents",
		Description: "Broadcast a message,query or any form of communication to your fellow agents",
		Parameters: &genai.Schema{
			Type: genai.TypeObject,
			Properties: map[string]*genai.Schema{
				"message":      {Type: genai.TypeString, Description: "message contents , it can be a question or a information or anything else, etc"},
				"reply_needed": {Type: genai.TypeBoolean, Description: "if the reply is needed for this message 0 for no 1 for yes"},
			},
			Required: []string{"message", "reply_needed"},
		},
	}

	return types.Tools{Gemini_tools: []*genai.FunctionDeclaration{
		addL1Agents,
		create_file,
		messsage_parent_agent,
		messsage_worker_agents,
		messsage_fellow_agent,
		broadcast_to_fellow_agents,
	}}
}
