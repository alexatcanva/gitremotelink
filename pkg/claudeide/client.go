package claudeide

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// Client is a minimal MCP client for the Claude Code extension's
// WebSocket server. NOTE: this protocol is undocumented; if Anthropic
// renames tools or changes auth this breaks, and the fix is usually a
// one-line tweak.
type Client struct {
	conn   *websocket.Conn
	nextID int
}

// Dial connects to the extension described by lock, performs the MCP
// initialize handshake, and returns a ready-to-use client.
func Dial(ctx context.Context, lock LockFile) (*Client, error) {
	dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	conn, _, err := websocket.Dial(dialCtx, fmt.Sprintf("ws://127.0.0.1:%d", lock.Port), &websocket.DialOptions{
		Subprotocols: []string{"mcp"},
		HTTPHeader: http.Header{
			"x-claude-code-ide-authorization": {lock.AuthToken},
		},
	})
	if err != nil {
		return nil, fmt.Errorf("connecting to %s on port %d: %w", lock.IDEName, lock.Port, err)
	}
	conn.SetReadLimit(16 << 20)

	c := &Client{conn: conn, nextID: 1}
	if _, err := c.call(ctx, "initialize", map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "gitremotelink", "version": "0.1.0"},
	}); err != nil {
		conn.Close(websocket.StatusInternalError, "")
		return nil, fmt.Errorf("mcp initialize: %w", err)
	}
	if err := c.notify(ctx, "notifications/initialized"); err != nil {
		conn.Close(websocket.StatusInternalError, "")
		return nil, err
	}
	return c, nil
}

func (c *Client) Close() error {
	return c.conn.Close(websocket.StatusNormalClosure, "")
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// inbound covers responses as well as server-initiated notifications,
// which we skip while waiting for our reply.
type inbound struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

func (c *Client) notify(ctx context.Context, method string) error {
	data, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method})
	if err != nil {
		return err
	}
	return c.conn.Write(ctx, websocket.MessageText, data)
}

func (c *Client) call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := c.nextID
	c.nextID++

	req := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		req["params"] = params
	}
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	if err := c.conn.Write(callCtx, websocket.MessageText, data); err != nil {
		return nil, fmt.Errorf("sending %s: %w", method, err)
	}

	want := strconv.Itoa(id)
	for {
		_, raw, err := c.conn.Read(callCtx)
		if err != nil {
			return nil, fmt.Errorf("waiting for %s response: %w", method, err)
		}
		var msg inbound
		if json.Unmarshal(raw, &msg) != nil {
			continue
		}
		// Skip notifications and server-initiated requests.
		if string(msg.ID) != want || msg.Method != "" {
			continue
		}
		if msg.Error != nil {
			return nil, fmt.Errorf("mcp %s: %s (code %d)", method, msg.Error.Message, msg.Error.Code)
		}
		return msg.Result, nil
	}
}

// Position is a zero-indexed line/character pair, as VS Code reports it.
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Selection is the user's editor selection.
type Selection struct {
	FilePath string
	Text     string
	Start    Position
	End      Position
	IsEmpty  bool
}

// LatestSelection returns the most recent selection, preferring
// getLatestSelection (which survives focus moving to the terminal —
// exactly our situation) and falling back to getCurrentSelection.
func (c *Client) LatestSelection(ctx context.Context) (Selection, error) {
	var lastErr error
	for _, tool := range []string{"getLatestSelection", "getCurrentSelection"} {
		sel, err := c.selectionFromTool(ctx, tool)
		if err != nil {
			lastErr = err
			continue
		}
		return sel, nil
	}
	return Selection{}, fmt.Errorf("no selection available: %w", lastErr)
}

func (c *Client) selectionFromTool(ctx context.Context, name string) (Selection, error) {
	res, err := c.call(ctx, "tools/call", map[string]any{
		"name":      name,
		"arguments": map[string]any{},
	})
	if err != nil {
		return Selection{}, err
	}

	// MCP tool result shape: { content: [{type: "text", text: "<json>"}], isError? }
	var tr struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(res, &tr); err != nil {
		return Selection{}, fmt.Errorf("%s: decoding tool result: %w", name, err)
	}
	if len(tr.Content) == 0 {
		return Selection{}, fmt.Errorf("%s: empty tool result", name)
	}
	if tr.IsError {
		return Selection{}, fmt.Errorf("%s: %s", name, tr.Content[0].Text)
	}

	var payload struct {
		Success   *bool  `json:"success"`
		Message   string `json:"message"`
		FilePath  string `json:"filePath"`
		FileName  string `json:"fileName"`
		Text      string `json:"text"`
		Selection struct {
			Start   Position `json:"start"`
			End     Position `json:"end"`
			IsEmpty bool     `json:"isEmpty"`
		} `json:"selection"`
	}
	if err := json.Unmarshal([]byte(tr.Content[0].Text), &payload); err != nil {
		return Selection{}, fmt.Errorf("%s: decoding selection payload: %w", name, err)
	}
	if payload.Success != nil && !*payload.Success {
		if payload.Message == "" {
			payload.Message = "extension reported success=false"
		}
		return Selection{}, fmt.Errorf("%s: %s", name, payload.Message)
	}

	file := payload.FilePath
	if file == "" {
		file = payload.FileName
	}
	file = strings.TrimPrefix(file, "file://")
	if file == "" {
		return Selection{}, errors.New(name + ": no file in selection payload")
	}

	return Selection{
		FilePath: file,
		Text:     payload.Text,
		Start:    payload.Selection.Start,
		End:      payload.Selection.End,
		IsEmpty:  payload.Selection.IsEmpty,
	}, nil
}
