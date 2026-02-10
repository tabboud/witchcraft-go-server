// Copyright (c) 2026 Palantir Technologies. All rights reserved.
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

package wstdlib

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/palantir/witchcraft-go-server/v3/wrouter"
)

// New returns a wrouter.RouterImpl backed by a new http.ServeMux
// configured using the provided parameters.
func New(params ...Param) wrouter.RouterImpl {
	r := &router{
		mux: http.NewServeMux(),
	}
	for _, p := range params {
		p.apply(r)
	}
	// Register a catch-all handler that delegates to the notFoundHandler if set,
	// or returns a default 404. All method-specific route patterns registered via
	// Register are more specific than "/" and take precedence in ServeMux.
	r.mux.HandleFunc("/", func(w http.ResponseWriter, req *http.Request) {
		if r.notFoundHandler != nil {
			r.notFoundHandler.ServeHTTP(w, req)
			return
		}
		http.NotFound(w, req)
	})
	return r
}

type Param interface {
	apply(*router)
}

type paramFunc func(*router)

func (f paramFunc) apply(r *router) {
	f(r)
}

func NotFoundHandler(h http.Handler) Param {
	return paramFunc(func(r *router) {
		r.notFoundHandler = h
	})
}

type router struct {
	mux             *http.ServeMux
	notFoundHandler http.Handler
}

func (r *router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

func (r *router) Register(method string, pathSegments []wrouter.PathSegment, handler http.Handler) {
	pattern := fmt.Sprintf("%s %s", method, convertPathParams(pathSegments))
	r.mux.Handle(pattern, handler)
}

func (r *router) RegisterNotFoundHandler(handler http.Handler) {
	r.notFoundHandler = handler
}

func (r *router) PathParams(req *http.Request, pathVarNames []string) map[string]string {
	if len(pathVarNames) == 0 {
		return nil
	}
	params := make(map[string]string)
	for _, name := range pathVarNames {
		// TrimPrefix for trailing wildcards: ServeMux includes a leading "/" in
		// the value for {name...} wildcards, but the wrouter contract expects
		// the value without it (consistent with the httprouter implementation).
		params[name] = strings.TrimPrefix(req.PathValue(name), "/")
	}
	return params
}

func convertPathParams(pathSegments []wrouter.PathSegment) string {
	// Special case: root path "/" is represented as a single empty literal segment.
	// Use "/{$}" to match exactly "/" without becoming a subtree catch-all.
	if len(pathSegments) == 1 && pathSegments[0].Type == wrouter.LiteralSegment && pathSegments[0].Value == "" {
		return "/{$}"
	}
	pathParts := make([]string, len(pathSegments))
	for i, segment := range pathSegments {
		switch segment.Type {
		case wrouter.TrailingPathParamSegment:
			pathParts[i] = fmt.Sprintf("{%s...}", segment.Value)
		case wrouter.PathParamSegment:
			pathParts[i] = fmt.Sprintf("{%s}", segment.Value)
		default:
			pathParts[i] = segment.Value
		}
	}
	return "/" + strings.Join(pathParts, "/")
}
