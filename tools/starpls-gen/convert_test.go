package main

import (
	"encoding/json"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func boolPtr(b bool) *bool { return &b }

func TestNamedModuleWithMethod(t *testing.T) {
	docs := []StarModuleDoc{{
		Name: "command",
		Doc:  "Command module",
		Functions: []StarFnDoc{{
			Name: "execute",
			Doc:  "Execute a command",
			Params: []StarGenericDoc{
				{Name: "node_id", Type: "string", Doc: "Node ID"},
			},
			Returns: []StarGenericDoc{
				{Name: "result", Type: "command.ExecuteCommandResult"},
			},
		}},
	}}

	builtins := Convert(docs, nil)

	if len(builtins.Types) != 1 {
		t.Fatalf("expected 1 type, got %d", len(builtins.Types))
	}
	if builtins.Types[0].Name != "command" {
		t.Errorf("expected type name 'command', got %q", builtins.Types[0].Name)
	}
	if builtins.Types[0].Doc != "Command module" {
		t.Errorf("expected type doc 'Command module', got %q", builtins.Types[0].Doc)
	}
	if len(builtins.Types[0].Fields) != 1 {
		t.Fatalf("expected 1 field, got %d", len(builtins.Types[0].Fields))
	}
	field := builtins.Types[0].Fields[0]
	if field.Name != "execute" {
		t.Errorf("expected field name 'execute', got %q", field.Name)
	}
	if field.Callable == nil {
		t.Fatal("expected callable to be set")
	}
	if field.Callable.ReturnType != "command.ExecuteCommandResult" {
		t.Errorf("expected return type 'command.ExecuteCommandResult', got %q", field.Callable.ReturnType)
	}
	if len(field.Callable.Params) != 1 {
		t.Fatalf("expected 1 param, got %d", len(field.Callable.Params))
	}
	if field.Callable.Params[0].Name != "node_id" {
		t.Errorf("expected param name 'node_id', got %q", field.Callable.Params[0].Name)
	}

	// Global value referencing the type
	if len(builtins.Globals) != 1 {
		t.Fatalf("expected 1 global, got %d", len(builtins.Globals))
	}
	if builtins.Globals[0].Name != "command" {
		t.Errorf("expected global name 'command', got %q", builtins.Globals[0].Name)
	}
	if builtins.Globals[0].Type != "command" {
		t.Errorf("expected global type 'command', got %q", builtins.Globals[0].Type)
	}
}

func TestBuiltinGlobalFunctions(t *testing.T) {
	docs := []StarModuleDoc{{
		Name: "",
		Functions: []StarFnDoc{
			{Name: "print", Doc: "Print values", Returns: []StarGenericDoc{{Type: "None"}}},
			{Name: "len", Doc: "Get length", Returns: []StarGenericDoc{{Type: "int"}}},
		},
	}}

	builtins := Convert(docs, nil)

	if len(builtins.Types) != 0 {
		t.Errorf("expected 0 types for builtin module, got %d", len(builtins.Types))
	}
	if len(builtins.Globals) != 2 {
		t.Fatalf("expected 2 globals, got %d", len(builtins.Globals))
	}
	if builtins.Globals[0].Name != "print" {
		t.Errorf("expected 'print', got %q", builtins.Globals[0].Name)
	}
	if builtins.Globals[0].Callable == nil {
		t.Fatal("expected callable for print")
	}
	if builtins.Globals[1].Name != "len" {
		t.Errorf("expected 'len', got %q", builtins.Globals[1].Name)
	}
}

func TestModuleWithConstants(t *testing.T) {
	docs := []StarModuleDoc{{
		Name: "config",
		Doc:  "Config module",
		Constants: []StarGenericDoc{
			{Name: "MAX_RETRIES", Type: "int", Doc: "Max retry count"},
			{Name: "VERSION", Type: "string", Doc: "Current version"},
		},
	}}

	builtins := Convert(docs, nil)

	if len(builtins.Types) != 1 {
		t.Fatalf("expected 1 type, got %d", len(builtins.Types))
	}
	typ := builtins.Types[0]
	if len(typ.Fields) != 2 {
		t.Fatalf("expected 2 fields, got %d", len(typ.Fields))
	}
	if typ.Fields[0].Name != "MAX_RETRIES" {
		t.Errorf("expected 'MAX_RETRIES', got %q", typ.Fields[0].Name)
	}
	if typ.Fields[0].Type != "int" {
		t.Errorf("expected type 'int', got %q", typ.Fields[0].Type)
	}
	if typ.Fields[0].Callable != nil {
		t.Error("constants should not be callable")
	}
}

func TestModuleWithReturnTypes(t *testing.T) {
	docs := []StarModuleDoc{{
		Name: "command",
		Doc:  "Command module",
		Functions: []StarFnDoc{{
			Name:    "execute",
			Doc:     "Execute",
			Returns: []StarGenericDoc{{Name: "result", Type: "command.ExecuteCommandResult"}},
		}},
		Types: []StarTypeDoc{{
			Name: "command.ExecuteCommandResult",
			Doc:  "Result type",
			Attributes: []StarGenericDoc{
				{Name: "exit_code", Type: "int", Doc: "Exit code"},
				{Name: "stdout", Type: "string", Doc: "Standard output"},
			},
		}},
	}}

	builtins := Convert(docs, nil)

	// Should have 2 types: "command" module + "command.ExecuteCommandResult" return type
	if len(builtins.Types) != 2 {
		t.Fatalf("expected 2 types, got %d", len(builtins.Types))
	}
	retType := builtins.Types[1]
	if retType.Name != "command.ExecuteCommandResult" {
		t.Errorf("expected type name 'command.ExecuteCommandResult', got %q", retType.Name)
	}
	if len(retType.Fields) != 2 {
		t.Fatalf("expected 2 attribute fields, got %d", len(retType.Fields))
	}
	if retType.Fields[0].Name != "exit_code" {
		t.Errorf("expected 'exit_code', got %q", retType.Fields[0].Name)
	}
}

func TestOptionalParamHandling(t *testing.T) {
	docs := []StarModuleDoc{{
		Name: "",
		Functions: []StarFnDoc{{
			Name: "test_fn",
			Doc:  "Test",
			Params: []StarGenericDoc{
				{Name: "required", Type: "string", Optional: nil},
				{Name: "also_required", Type: "string", Optional: boolPtr(false)},
				{Name: "optional", Type: "string", Optional: boolPtr(true)},
			},
		}},
	}}

	builtins := Convert(docs, nil)

	params := builtins.Globals[0].Callable.Params
	if len(params) != 3 {
		t.Fatalf("expected 3 params, got %d", len(params))
	}
	if !params[0].IsMandatory {
		t.Error("nil Optional should be mandatory")
	}
	if !params[1].IsMandatory {
		t.Error("false Optional should be mandatory")
	}
	if params[2].IsMandatory {
		t.Error("true Optional should NOT be mandatory")
	}
}

func TestRoundTrip(t *testing.T) {
	docs := []StarModuleDoc{
		{
			Name: "command",
			Doc:  "Command module",
			Functions: []StarFnDoc{{
				Name: "execute",
				Doc:  "Execute a command",
				Params: []StarGenericDoc{
					{Name: "node_id", Type: "string", Doc: "Node ID", Optional: boolPtr(false)},
					{Name: "timeout", Type: "string", Doc: "Timeout", Optional: boolPtr(true)},
				},
				Returns: []StarGenericDoc{{Name: "result", Type: "command.ExecuteCommandResult"}},
			}},
			Constants: []StarGenericDoc{
				{Name: "MAX_RETRIES", Type: "int", Doc: "Max retries"},
			},
			Types: []StarTypeDoc{{
				Name: "command.ExecuteCommandResult",
				Doc:  "Result",
				Attributes: []StarGenericDoc{
					{Name: "exit_code", Type: "int", Doc: "Exit code"},
				},
			}},
		},
		{
			Name: "",
			Functions: []StarFnDoc{
				{Name: "print", Doc: "Print", Returns: []StarGenericDoc{{Type: "None"}}},
			},
		},
	}

	builtins := Convert(docs, nil)
	data := builtins.Marshal()

	if len(data) == 0 {
		t.Fatal("marshaled data should not be empty")
	}

	// Verify the binary is valid protobuf by walking the wire format
	decoded := decodeBuiltins(t, data)

	// Should have: command Type, command.ExecuteCommandResult Type
	if decoded.typeCount != 2 {
		t.Errorf("expected 2 types, got %d", decoded.typeCount)
	}
	// Should have: command global, print global
	if decoded.globalCount != 2 {
		t.Errorf("expected 2 globals, got %d", decoded.globalCount)
	}
}

func TestModuleFiltering(t *testing.T) {
	docs := []StarModuleDoc{
		{Name: "command", Doc: "Command"},
		{Name: "ssh", Doc: "SSH"},
		{Name: "", Functions: []StarFnDoc{{Name: "print"}}},
	}

	filter := map[string]bool{"command": true, "": true}
	builtins := Convert(docs, filter)

	// Should only have command type (not ssh)
	if len(builtins.Types) != 1 {
		t.Fatalf("expected 1 type, got %d", len(builtins.Types))
	}
	if builtins.Types[0].Name != "command" {
		t.Errorf("expected 'command', got %q", builtins.Types[0].Name)
	}
	// command global + print global
	if len(builtins.Globals) != 2 {
		t.Fatalf("expected 2 globals, got %d", len(builtins.Globals))
	}
}

func TestFunctionWithNoReturns(t *testing.T) {
	docs := []StarModuleDoc{{
		Name: "",
		Functions: []StarFnDoc{
			{Name: "do_something", Doc: "Does something"},
		},
	}}

	builtins := Convert(docs, nil)
	if builtins.Globals[0].Callable.ReturnType != "Unknown" {
		t.Errorf("expected 'Unknown' return type, got %q", builtins.Globals[0].Callable.ReturnType)
	}
}

func TestTypeDocWithFunctions(t *testing.T) {
	docs := []StarModuleDoc{{
		Name: "ssh",
		Types: []StarTypeDoc{{
			Name: "ssh.Result",
			Doc:  "SSH result",
			Attributes: []StarGenericDoc{
				{Name: "stdout", Type: "string"},
			},
			Functions: []StarFnDoc{
				{Name: "to_json", Doc: "Convert to JSON", Returns: []StarGenericDoc{{Type: "string"}}},
			},
		}},
	}}

	builtins := Convert(docs, nil)

	// ssh module type + ssh.Result type
	if len(builtins.Types) != 2 {
		t.Fatalf("expected 2 types, got %d", len(builtins.Types))
	}
	resultType := builtins.Types[1]
	if resultType.Name != "ssh.Result" {
		t.Errorf("expected 'ssh.Result', got %q", resultType.Name)
	}
	if len(resultType.Fields) != 2 {
		t.Fatalf("expected 2 fields (1 attr + 1 fn), got %d", len(resultType.Fields))
	}
	// First field is attribute
	if resultType.Fields[0].Callable != nil {
		t.Error("attribute should not be callable")
	}
	// Second field is function
	if resultType.Fields[1].Callable == nil {
		t.Error("function should be callable")
	}
	if resultType.Fields[1].Callable.ReturnType != "string" {
		t.Errorf("expected return type 'string', got %q", resultType.Fields[1].Callable.ReturnType)
	}
}

func TestJSONRoundTrip(t *testing.T) {
	jsonInput := `[
		{
			"name": "command",
			"doc": "Command module",
			"constants": [{"name": "MAX", "type": "int", "doc": "Maximum"}],
			"functions": [{
				"name": "run",
				"doc": "Run command",
				"params": [
					{"name": "cmd", "type": "string", "doc": "Command", "optional": false},
					{"name": "timeout", "type": "int", "doc": "Timeout", "optional": true}
				],
				"returns": [{"name": "result", "type": "string", "doc": "Output"}]
			}],
			"types": []
		},
		{
			"name": "",
			"doc": "",
			"constants": [],
			"functions": [{"name": "print", "doc": "Print", "params": [], "returns": []}],
			"types": []
		}
	]`

	var docs []StarModuleDoc
	if err := json.Unmarshal([]byte(jsonInput), &docs); err != nil {
		t.Fatalf("failed to parse JSON: %v", err)
	}

	builtins := Convert(docs, nil)
	data := builtins.Marshal()

	if len(data) == 0 {
		t.Fatal("marshaled data should not be empty")
	}

	decoded := decodeBuiltins(t, data)
	if decoded.typeCount != 1 {
		t.Errorf("expected 1 type, got %d", decoded.typeCount)
	}
	if decoded.globalCount != 2 {
		t.Errorf("expected 2 globals, got %d", decoded.globalCount)
	}
}

// decodedBuiltins holds counts from walking the wire format.
type decodedBuiltins struct {
	typeCount   int
	globalCount int
}

// decodeBuiltins walks the Builtins message wire format to count types and globals.
func decodeBuiltins(t *testing.T, data []byte) decodedBuiltins {
	t.Helper()
	var result decodedBuiltins
	for len(data) > 0 {
		num, typ, n := protowire.ConsumeTag(data)
		if n < 0 {
			t.Fatalf("invalid tag at offset %d", len(data))
		}
		data = data[n:]

		switch typ {
		case protowire.BytesType:
			v, n := protowire.ConsumeBytes(data)
			if n < 0 {
				t.Fatalf("invalid bytes at field %d", num)
			}
			data = data[n:]
			switch num {
			case 1:
				result.typeCount++
				_ = v // Type message bytes
			case 2:
				result.globalCount++
				_ = v // Value message bytes
			}
		default:
			t.Fatalf("unexpected wire type %d for field %d", typ, num)
		}
	}
	return result
}
