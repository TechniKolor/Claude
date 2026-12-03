// Package mcp serves an af.Engine over the Model Context Protocol (JSON-RPC 2.0,
// one message per line). Transport-agnostic: Handle takes and returns one line.
package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/TechniKolor/Claude/plugins/anytime-fitness/core/af"
)

type Server struct{ Engine *af.Engine }

func respond(id any, result any, rpcErr any) []byte {
	msg := af.NewOMap()
	msg.Set("jsonrpc", "2.0")
	msg.Set("id", id)
	if rpcErr != nil {
		msg.Set("error", rpcErr)
	} else {
		msg.Set("result", result)
	}
	b, _ := json.Marshal(msg)
	return b
}

func rpcError(code int, message string) af.Obj { return af.Obj{"code": code, "message": message} }

// Handle processes one JSON-RPC message. It returns nil when there is nothing
// to send back (notifications), and an error for input it cannot parse.
func (s *Server) Handle(line []byte) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(line))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	req, ok := v.(map[string]any)
	if !ok {
		return nil, errors.New("request is not a JSON object")
	}
	m, _ := req["method"].(string)
	id := req["id"]
	params, _ := req["params"].(map[string]any)
	switch m {
	case "initialize":
		pv, ok := params["protocolVersion"]
		if !ok {
			pv = "2025-06-18"
		}
		return respond(id, af.Obj{"protocolVersion": pv, "capabilities": af.Obj{"tools": af.Obj{}},
			"serverInfo": af.Obj{"name": af.ServerName, "version": af.ServerVersion}}, nil), nil
	case "ping":
		return respond(id, af.Obj{}, nil), nil
	case "tools/list":
		tools := make([]af.Obj, 0, len(s.Engine.ToolList()))
		for _, t := range s.Engine.ToolList() {
			tools = append(tools, af.Obj{"name": t.Name, "description": t.Description, "inputSchema": t.InputSchema})
		}
		return respond(id, af.Obj{"tools": tools}, nil), nil
	case "tools/call":
		name, _ := params["name"].(string)
		args, _ := params["arguments"].(map[string]any)
		out, err := s.Engine.Call(name, args)
		var unknown af.ErrUnknownTool
		if errors.As(err, &unknown) {
			return respond(id, nil, rpcError(-32602, fmt.Sprintf("Unknown tool %v", params["name"]))), nil
		}
		if err != nil { // tool errors go back to the model, not as protocol errors
			return respond(id, af.Obj{"content": []af.Obj{{"type": "text", "text": "Error: " + err.Error()}}, "isError": true}, nil), nil
		}
		text, err := af.MarshalIndent(out)
		if err != nil {
			return respond(id, af.Obj{"content": []af.Obj{{"type": "text", "text": "Error: " + err.Error()}}, "isError": true}, nil), nil
		}
		return respond(id, af.Obj{"content": []af.Obj{{"type": "text", "text": string(text)}}}, nil), nil
	}
	if id != nil {
		return respond(id, nil, rpcError(-32601, "Method not found: "+fmt.Sprint(req["method"]))), nil
	}
	return nil, nil
}

// ServeStdio reads messages line by line until EOF. Bad lines are reported on errOut.
func (s *Server) ServeStdio(in io.Reader, out io.Writer, errOut io.Writer) error {
	r := bufio.NewReader(in)
	w := bufio.NewWriter(out)
	for {
		line, readErr := r.ReadBytes('\n')
		if t := strings.TrimSpace(string(line)); t != "" {
			resp, err := s.Handle([]byte(t))
			if err != nil {
				fmt.Fprintf(errOut, "%s: %v\n", af.ServerName, err)
			} else if resp != nil {
				w.Write(resp)
				w.WriteByte('\n')
				if err := w.Flush(); err != nil {
					return err
				}
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}
