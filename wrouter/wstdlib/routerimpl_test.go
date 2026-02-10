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

package wstdlib_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/palantir/witchcraft-go-server/v3/wrouter"
	"github.com/palantir/witchcraft-go-server/v3/wrouter/wstdlib"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	handlerCalled := false
	router := wstdlib.New(wstdlib.NotFoundHandler(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		handlerCalled = true
	})))
	server := httptest.NewServer(router)
	defer server.Close()

	resp, err := http.Get(server.URL + "/hello")
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.True(t, handlerCalled)
}

func TestMethodMismatchUsesNotFoundHandler(t *testing.T) {
	notFoundCalled := false
	impl := wstdlib.New()
	impl.RegisterNotFoundHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		notFoundCalled = true
		w.WriteHeader(http.StatusNotFound)
	}))
	impl.Register("GET", []wrouter.PathSegment{
		{Type: wrouter.LiteralSegment, Value: "foo"},
	}, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	server := httptest.NewServer(impl)
	defer server.Close()

	// POST to a path only registered for GET is routed to the not-found handler
	// because the catch-all "/" pattern matches before ServeMux's 405 logic.
	// This differs from wgorillamux and whttprouter (which return 405 and bypass
	// the not-found handler), but is operationally preferable because the response
	// goes through the full middleware chain (telemetry, JSON error format).
	resp, err := http.Post(server.URL+"/foo", "", nil)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.True(t, notFoundCalled)
}
