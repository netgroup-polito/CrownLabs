// Copyright 2020-2026 Politecnico di Torino
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package examagent contains the main logic and helpers
// for the crownlabs exam agent component.
package examagent

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"text/template"

	"github.com/go-logr/logr"
)

var crownStringLookup = "%%CROWN%%"

//go:embed assets/crown.svg
var crownSvg string

//go:embed assets/error.html.tmpl
var httpPageError string

//go:embed assets/redirecting.html
var httpPageStartingUp string

var httpPageErrorTemplate *template.Template

// HTTPErrorModel is the model for the error page.
type HTTPErrorModel struct {
	Code int    `json:"code"`
	Text string `json:"text"`
}

func init() {
	httpPageError = strings.ReplaceAll(httpPageError, crownStringLookup, crownSvg)
	httpPageStartingUp = strings.ReplaceAll(httpPageStartingUp, crownStringLookup, crownSvg)
	httpPageErrorTemplate = template.Must(template.New("error").Parse(httpPageError))
}

// WriteErrorPage writes the error page to the given writer.
func WriteErrorPage(w http.ResponseWriter, code int, text string) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	return httpPageErrorTemplate.Execute(w, HTTPErrorModel{Code: code, Text: text})
}

// WriteErrorJSON writes the error as a JSON to the given writer.
func WriteErrorJSON(w http.ResponseWriter, code int, text string) error {
	return WriteJSON(w, code, HTTPErrorModel{Code: code, Text: text})
}

// WriteError writes the error in the selected response format.
func WriteError(w http.ResponseWriter, log logr.Logger, code int, text string, asHTML bool) {
	var err error
	if asHTML {
		err = WriteErrorPage(w, code, text)
	} else {
		err = WriteErrorJSON(w, code, text)
	}
	if err != nil {
		log.Error(err, "error rendering error")
	}
}

// WriteStartupPage writes the startup page to the given writer.
func WriteStartupPage(w http.ResponseWriter) error {
	_, err := fmt.Fprint(w, httpPageStartingUp)
	return err
}

// WriteJSON writes the given object as JSON with the specified status code.
func WriteJSON(w http.ResponseWriter, code int, obj interface{}) error {
	body, err := json.Marshal(obj)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return err
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, err = w.Write(append(body, '\n'))
	return err
}

// AcceptsHTML returns true if the request accepts HTML.
func AcceptsHTML(r *http.Request) bool {
	return strings.Contains(r.Header.Get("Accept"), "text/html")
}
