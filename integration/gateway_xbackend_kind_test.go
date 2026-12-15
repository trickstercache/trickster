/*
 * Copyright 2018 The Trickster Authors
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGatewayXBackendKind(t *testing.T) {
	skipUnlessKind(t)
	const (
		host       = "xbackend.example.com"
		cookieName = "xb-session"
	)
	waitForTrickster(t, gatewayMetricsAddr)
	waitRoute(t, gatewayHTTPAddr, host, "/", http.StatusOK, 2*time.Minute)

	t.Run("endpoint selector", func(t *testing.T) {
		// the pool is the pods the labels select, discovered with no Service between
		spreads(t, gatewayHTTPAddr, host, "/", answeredBy)

		// the XBackend's own sessionPersistence keeps a client on the pod it first reached
		resp, body := hostGet(t, gatewayHTTPAddr, host, "/")
		require.Equal(t, http.StatusOK, resp.StatusCode, body)
		var session *http.Cookie
		for _, c := range resp.Cookies() {
			if c.Name == cookieName {
				session = c
			}
		}
		require.NotNil(t, session, "the XBackend's cookie.name names the cookie")
		holdsSession(t, gatewayHTTPAddr, host, "/",
			http.Header{"Cookie": {cookieName + "=" + session.Value}}, answeredBy(body), answeredBy)
	})

	t.Run("external hostname", func(t *testing.T) {
		// a hostname is dialed directly, in the endpoint routing mode too
		waitRoute(t, gatewayHTTPAddr, host, "/get", http.StatusOK, time.Minute)
		resp, body := hostGet(t, gatewayHTTPAddr, host, "/get")
		require.Equal(t, http.StatusOK, resp.StatusCode, body)
		require.Contains(t, body, `"headers"`, "go-httpbin answers /get with the request it saw")
	})
}
