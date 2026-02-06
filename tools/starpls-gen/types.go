package main

// JSON input types matching Maestro's JSONDocGenerator() output.
// Defined in: src/maestro/internal/scriptrt/module_docs.go

type StarModuleDoc struct {
	Name      string           `json:"name"`
	Doc       string           `json:"doc"`
	Constants []StarGenericDoc `json:"constants"`
	Functions []StarFnDoc      `json:"functions"`
	Types     []StarTypeDoc    `json:"types"`
}

type StarFnDoc struct {
	Name    string           `json:"name"`
	Doc     string           `json:"doc"`
	Params  []StarGenericDoc `json:"params"`
	Returns []StarGenericDoc `json:"returns"`
}

type StarTypeDoc struct {
	Name       string           `json:"name"`
	Doc        string           `json:"doc"`
	Attributes []StarGenericDoc `json:"attributes"`
	Functions  []StarFnDoc      `json:"functions"`
}

type StarGenericDoc struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Doc      string `json:"doc"`
	Optional *bool  `json:"optional,omitempty"`
}
