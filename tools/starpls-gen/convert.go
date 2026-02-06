package main

// Convert transforms StarModuleDoc JSON input into PBBuiltins proto output.
func Convert(docs []StarModuleDoc, filter map[string]bool) *PBBuiltins {
	builtins := &PBBuiltins{}
	for _, mod := range docs {
		if filter != nil && !filter[mod.Name] {
			continue
		}
		if mod.Name == "" {
			convertBuiltinModule(builtins, &mod)
		} else {
			convertNamedModule(builtins, &mod)
		}
	}
	return builtins
}

// convertBuiltinModule handles modules with name="" — functions and constants
// go directly into Builtins.global[].
func convertBuiltinModule(builtins *PBBuiltins, mod *StarModuleDoc) {
	for _, fn := range mod.Functions {
		builtins.Globals = append(builtins.Globals, convertFunction(&fn))
	}
	for _, c := range mod.Constants {
		builtins.Globals = append(builtins.Globals, convertConstant(&c))
	}
	for _, t := range mod.Types {
		builtins.Types = append(builtins.Types, convertTypeDoc(&t))
	}
}

// convertNamedModule handles modules with a name — creates a Type entry with
// methods/constants as fields, plus a global Value referencing the type.
func convertNamedModule(builtins *PBBuiltins, mod *StarModuleDoc) {
	typ := PBType{
		Name: mod.Name,
		Doc:  mod.Doc,
	}
	for _, fn := range mod.Functions {
		typ.Fields = append(typ.Fields, convertFunction(&fn))
	}
	for _, c := range mod.Constants {
		typ.Fields = append(typ.Fields, convertConstant(&c))
	}
	builtins.Types = append(builtins.Types, typ)

	// Global variable referencing the module type
	builtins.Globals = append(builtins.Globals, PBValue{
		Name: mod.Name,
		Type: mod.Name,
		Doc:  mod.Doc,
	})

	// Separate Type entries for return types
	for _, t := range mod.Types {
		builtins.Types = append(builtins.Types, convertTypeDoc(&t))
	}
}

func convertFunction(fn *StarFnDoc) PBValue {
	callable := &PBCallable{
		ReturnType: returnType(fn.Returns),
	}
	for _, p := range fn.Params {
		callable.Params = append(callable.Params, convertParam(&p))
	}
	return PBValue{
		Name:     fn.Name,
		Doc:      fn.Doc,
		Callable: callable,
	}
}

func convertConstant(c *StarGenericDoc) PBValue {
	return PBValue{
		Name: c.Name,
		Type: c.Type,
		Doc:  c.Doc,
	}
}

func convertParam(p *StarGenericDoc) PBParam {
	return PBParam{
		Name:        p.Name,
		Type:        p.Type,
		Doc:         p.Doc,
		IsMandatory: p.Optional == nil || !*p.Optional,
	}
}

func convertTypeDoc(t *StarTypeDoc) PBType {
	typ := PBType{
		Name: t.Name,
		Doc:  t.Doc,
	}
	for _, attr := range t.Attributes {
		typ.Fields = append(typ.Fields, convertConstant(&attr))
	}
	for _, fn := range t.Functions {
		typ.Fields = append(typ.Fields, convertFunction(&fn))
	}
	return typ
}

func returnType(returns []StarGenericDoc) string {
	if len(returns) > 0 && returns[0].Type != "" {
		return returns[0].Type
	}
	return "Unknown"
}
