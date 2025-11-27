package tools

import "google.golang.org/genai"

var Write_to_scratchpad = &genai.FunctionDeclaration{
	Name:        "write_to_scratchpad",
	Description: "Write down your thoughts to scratch pad, which you can later review.",
	Parameters: &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"notes": {
				Type:        genai.TypeArray,
				Description: "List of points that needs to be added in the scratch pad.",
				Items: &genai.Schema{
					Type:        genai.TypeString,
					Description: "A single note or point to add to the scratch pad.",
				},
			},
		},
		Required: []string{"notes"},
	},
}

var Query_user = &genai.FunctionDeclaration{
	Name:        "query_user",
	Description: "Ask a query to the user, or take users opinion or just take user input.",
	Parameters: &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"query": {Type: genai.TypeString, Description: "Query for the user"},
		},
		Required: []string{"query"},
	},
}

var Add_L1_Agents = &genai.FunctionDeclaration{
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

var Messsage_worker_agents = &genai.FunctionDeclaration{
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

var Create_file = &genai.FunctionDeclaration{
	Name:        "create_file",
	Description: "create file with file name and contents",
	Parameters: &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"file_path": {Type: genai.TypeString, Description: "path to the dir where file to be created"},
			"file_name": {Type: genai.TypeString, Description: "name of the file"},
			"contents":  {Type: genai.TypeString, Description: "the contents of the file ,a long string"},
		},
		Required: []string{"file_path", "file_name", "contents"},
	},
}

var Messsage_parent_agent = &genai.FunctionDeclaration{
	Name:        "message_parent_agent",
	Description: "send a message,query or any form of communication to your parent agent",
	Parameters: &genai.Schema{
		Type: genai.TypeObject,
		Properties: map[string]*genai.Schema{
			"message":      {Type: genai.TypeString, Description: "message contents , it can be a question or a information or anything else, etc"},
			"reply_needed": {Type: genai.TypeBoolean, Description: "if the reply is needed for this message 0 for no 1 for yes"},
		},
		Required: []string{"message", "reply_needed"},
	},
}

var Messsage_fellow_agent = &genai.FunctionDeclaration{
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

var Broadcast_to_fellow_agents = &genai.FunctionDeclaration{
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
