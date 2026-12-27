// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

// Package api calls the local API of the running Project Notes app: JSON-RPC
// 2.0, one message per line, over a socket only the current user can open.
package api

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// Version is the API version this client is written for.
const Version = 1

const (
	connectTimeout = 5 * time.Second
	callTimeout    = 60 * time.Second
	maxReply       = 32 << 20
)

// ErrNotRunning means no Project Notes with its API on was found.
var ErrNotRunning = errors.New("Project Notes is closed, or its API is off. " +
	"Ask the user to open Project Notes and turn on Settings > Preferences > Enable the API, then try again. " +
	"The option needs a version of Project Notes that has the local API")

// Error is a failure reported by Project Notes.
type Error struct {
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func (e *Error) Error() string { return e.Message }

// Call runs one method and returns its result. clientName appears in the
// Project Notes log.
//
// Every call has its own connection. That is cheap on a local socket, leaves
// the app's connection limit to others, and means a restart of Project Notes
// between two calls goes unnoticed.
func Call(ctx context.Context, clientName, method string, params json.RawMessage) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()

	conn, err := connect(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	defer context.AfterFunc(ctx, func() { conn.Close() })()

	s := session{conn: conn, reader: bufio.NewReader(io.LimitReader(conn, maxReply))}
	hello, _ := json.Marshal(map[string]any{"client": clientName, "apiVersion": Version})
	if _, err := s.call("api.hello", hello); err != nil {
		return nil, explain(ctx, err)
	}
	if len(params) == 0 || string(params) == "null" {
		params = json.RawMessage("{}")
	}
	result, err := s.call(method, params)
	var refused *Error
	if err != nil && !errors.As(err, &refused) {
		return nil, fmt.Errorf("the connection to Project Notes was lost during %s, so a change may or may not have been saved. "+
			"Read the record before repeating it (%w)", method, explain(ctx, err))
	}
	return result, err
}

func explain(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("Project Notes did not answer in time: %w", ctx.Err())
	}
	return err
}

// connect tries every data folder. A file left by a crash has nothing
// listening behind it, which is the same as not running.
func connect(ctx context.Context) (net.Conn, error) {
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	for _, folder := range DataFolders() {
		if e, ok := readEndpoint(folder); ok {
			if conn, err := dial(ctx, e.Socket); err == nil {
				return conn, nil
			}
		}
	}
	return nil, ErrNotRunning
}

type session struct {
	conn   net.Conn
	reader *bufio.Reader
	id     int
}

func (s *session) call(method string, params json.RawMessage) (json.RawMessage, error) {
	s.id++
	request, err := json.Marshal(struct {
		Version string          `json:"jsonrpc"`
		ID      int             `json:"id"`
		Method  string          `json:"method"`
		Params  json.RawMessage `json:"params"`
	}{"2.0", s.id, method, params}) // Marshal also puts params on one line
	if err != nil {
		return nil, err
	}
	if _, err := s.conn.Write(append(request, '\n')); err != nil {
		return nil, err
	}
	line, err := s.reader.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var reply struct {
		ID     int             `json:"id"`
		Result json.RawMessage `json:"result"`
		Error  *Error          `json:"error"`
	}
	if err := json.Unmarshal(line, &reply); err != nil {
		return nil, fmt.Errorf("unreadable reply: %w", err)
	}
	if reply.Error != nil {
		return nil, reply.Error
	}
	if reply.ID != s.id {
		return nil, fmt.Errorf("reply %d does not match request %d", reply.ID, s.id)
	}
	return reply.Result, nil
}
