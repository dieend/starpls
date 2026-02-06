package main

import "google.golang.org/protobuf/encoding/protowire"

// Proto message structs matching builtin.proto wire format.
// Hand-encoded using protowire to avoid protoc code generation.

type PBBuiltins struct {
	Types   []PBType
	Globals []PBValue
}

type PBType struct {
	Name   string
	Fields []PBValue
	Doc    string
}

type PBValue struct {
	Name     string
	Type     string
	Callable *PBCallable
	Doc      string
}

type PBCallable struct {
	Params     []PBParam
	ReturnType string
}

type PBParam struct {
	Name          string
	Type          string
	Doc           string
	DefaultValue  string
	IsMandatory   bool
	IsStarArg     bool
	IsStarStarArg bool
}

func (b *PBBuiltins) Marshal() []byte {
	var buf []byte
	for _, t := range b.Types {
		buf = appendMessage(buf, 1, t.Marshal())
	}
	for _, g := range b.Globals {
		buf = appendMessage(buf, 2, g.Marshal())
	}
	return buf
}

func (t *PBType) Marshal() []byte {
	var buf []byte
	buf = appendString(buf, 1, t.Name)
	for _, f := range t.Fields {
		buf = appendMessage(buf, 2, f.Marshal())
	}
	buf = appendString(buf, 3, t.Doc)
	return buf
}

func (v *PBValue) Marshal() []byte {
	var buf []byte
	buf = appendString(buf, 1, v.Name)
	buf = appendString(buf, 2, v.Type)
	if v.Callable != nil {
		buf = appendMessage(buf, 3, v.Callable.Marshal())
	}
	buf = appendString(buf, 4, v.Doc)
	return buf
}

func (c *PBCallable) Marshal() []byte {
	var buf []byte
	for _, p := range c.Params {
		buf = appendMessage(buf, 1, p.Marshal())
	}
	buf = appendString(buf, 2, c.ReturnType)
	return buf
}

func (p *PBParam) Marshal() []byte {
	var buf []byte
	buf = appendString(buf, 1, p.Name)
	buf = appendString(buf, 2, p.Type)
	buf = appendString(buf, 3, p.Doc)
	buf = appendString(buf, 4, p.DefaultValue)
	buf = appendBool(buf, 5, p.IsMandatory)
	buf = appendBool(buf, 6, p.IsStarArg)
	buf = appendBool(buf, 7, p.IsStarStarArg)
	return buf
}

// Proto3 wire format helpers: only emit non-default values.

func appendString(buf []byte, fieldNum protowire.Number, s string) []byte {
	if s == "" {
		return buf
	}
	buf = protowire.AppendTag(buf, fieldNum, protowire.BytesType)
	buf = protowire.AppendString(buf, s)
	return buf
}

func appendMessage(buf []byte, fieldNum protowire.Number, msg []byte) []byte {
	buf = protowire.AppendTag(buf, fieldNum, protowire.BytesType)
	buf = protowire.AppendBytes(buf, msg)
	return buf
}

func appendBool(buf []byte, fieldNum protowire.Number, v bool) []byte {
	if !v {
		return buf
	}
	buf = protowire.AppendTag(buf, fieldNum, protowire.VarintType)
	buf = protowire.AppendVarint(buf, 1)
	return buf
}
