package brain

import (
	"fmt"
)

type Component struct {
	Name            string   `json:"name"`             // Component name (e.g., "Navbar")
	File            string   `json:"file"`             // File path
	StartLine       int      `json:"start_line"`       // Line number where component starts
	EndLine         int      `json:"end_line"`         // Line number where component ends
	HelperFunctions []string `json:"helper_functions"` // e.g. ["onclick", "ondoubleclick"]
	StateHooks      []string `json:"state_hooks"`      // e.g. ["useState", "useReducer"]
	Returns         string   `json:"returns"`          // "Element" | "Fragment" | "Null" | "Unknown"
}

func (b *Brain) Get_components_hierarchy() ([]string, []map[int]struct{}) {

	List := make(map[string][]string)
	Set := make(map[string]struct{})
	TotalComps := 0

	for _, ast := range b.asts {
		list := ast.Get_components()
		for parent_comp, children := range list {
			List[parent_comp] = children
			Set[parent_comp] = struct{}{}
			for _, child := range children {
				Set[child] = struct{}{}
				TotalComps++
			}
		}
	}

	mapping := make(map[string]int)

	i := 1
	for comp := range Set {
		mapping[comp] = i
		i++
	}

	N := len(Set) + 1

	var graph = make([]map[int]struct{}, N)
	Components := []string{"ROOT"}

	for component := range Set {
		graph[mapping[component]] = make(map[int]struct{})
		Components = append(Components, component)
	}

	for parent_comp, children := range List {
		for _, child := range children {
			graph[mapping[parent_comp]][mapping[child]] = struct{}{}
		}
	}

	fmt.Println("TotalComps", len(Set), " maping Len ", i)

	// for parent_comp, children := range graph {
	// 	fmt.Println(parent_comp, Components[parent_comp])
	// 	fmt.Println(children)
	// 	fmt.Println(" ")
	// }
	return Components, graph
}

func (b *Brain) Components_heirarcy() string {

	for _, ast := range b.asts {
		list := ast.Get_components()

		for item, ch := range list {
			fmt.Println(item)
			for _, comp := range ch {
				fmt.Println(" ", comp)
			}
		}
		if len(list) > 0 {
			fmt.Println("----------------")
		}
	}
	return ""
}
