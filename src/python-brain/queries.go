package brain

type QueryType int

const (
	NULL QueryType = iota
	class_definition
	function_definition
	variable_assignment
)

func get_query(querytype QueryType) string {
	switch querytype {
	case class_definition:
		return class_definition_query()
	case function_definition:
		return function_definition_query()
	case variable_assignment:
		return variable_assignment_query()
	}
	return ""
}

func class_definition_query() string {
	return `
	(
		class_definition
			name: (identifier)
	)@class
	`
}

func function_definition_query() string {
	return `
	(
		function_definition
			name: (identifier)
	)@function
	`
}

func variable_assignment_query() string {
	return `
	(
		variable_declarator
		name: (identifier) @variable.name
	)`
}
