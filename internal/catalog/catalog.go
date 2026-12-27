// Copyright (C) 2026 Paul McKinney
// SPDX-License-Identifier: GPL-3.0-only

// Package catalog holds the published list of Project Notes API methods.
//
// projectnotes-api-v1.json is a copy of docs/api/projectnotes-api-v1.json in
// the ProjectNotes repository. It is built in so the tools can be listed while
// Project Notes is closed.
package catalog

import (
	_ "embed"
	"encoding/json"
)

//go:embed projectnotes-api-v1.json
var file []byte

// Method is one API method.
type Method struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Effect      string          `json:"effect"` // read, add, change, delete or restore
	Params      json.RawMessage `json:"params"`
}

// Catalog is the whole file.
type Catalog struct {
	APIVersion int      `json:"apiVersion"`
	Methods    []Method `json:"methods"`
}

// Load parses the built-in catalog.
func Load() (Catalog, error) {
	var c Catalog
	err := json.Unmarshal(file, &c)
	return c, err
}
