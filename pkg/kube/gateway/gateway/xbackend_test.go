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

package gateway

import (
	"path/filepath"
	"testing"

	"github.com/trickstercache/trickster/v2/pkg/kube/gateway/class"
	"github.com/trickstercache/trickster/v2/pkg/kube/gateway/ir"

	"github.com/stretchr/testify/require"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"
	gwapix "sigs.k8s.io/gateway-api/apisx/v1alpha1"
)

const xbackendFixture = "xbackend"

// membersOf returns the first member of each of the source's backend groups, by rule
func membersOf(m *ir.IR, src string) map[int]ir.BackendMember {
	out := make(map[int]ir.BackendMember)
	for _, g := range m.Backends {
		if g.Source.Key() == src && len(g.Members) > 0 {
			out[g.RuleIndex] = g.Members[0]
		}
	}
	return out
}

func TestTranslateXBackend(t *testing.T) {
	problems := golden(t, xbackendFixture, endpointRouting)
	containing(t, problems, "XBackend/shop/mtls", "tls mode ClientAndServer is not supported")
	containing(t, problems, shopRoute, "backendRef 0: XBackend shop/mtls: tls mode ClientAndServer")
	containing(t, problems, "XBackend/shop/ext", "sessionPersistence requires type EndpointSelector; sessions are not kept")
	containing(t, problems, shopRoute, "XBackend shop/missing not found")
	containing(t, problems, shopRoute, "XBackend shop/web: a backendRef port is not allowed")
	containing(t, problems, shopRoute, "XBackend other/web is not permitted by any ReferenceGrant")

	model, _, _ := translateFixture(t, xbackendFixture, endpointRouting)
	members := membersOf(model, shopRoute)
	web := members[0]
	require.Equal(t, ir.ServiceTarget{
		Backend: true, Namespace: "shop", Name: "web", Port: 8080, Scheme: ir.ProtocolHTTP,
		Selector: map[string]string{"app": "web"},
	}, web.Service)
	require.Equal(t, &ir.Session{Type: ir.SessionCookie, Name: "web", AbsoluteMS: 3600000, Permanent: true},
		web.Session)
	api := members[1]
	require.Equal(t, "api.example.net", api.Service.Hostname)
	require.Equal(t, ir.ProtocolHTTPS, api.Service.Scheme)
	require.Equal(t, &ir.BackendTLS{Hostname: "api.example.net", System: true}, api.TLS)
	require.True(t, members[2].Service.H2C)
	require.False(t, members[4].Invalid, "a session that cannot be kept leaves the host reachable")
	require.Nil(t, members[4].Session)
	for _, rule := range []int{3, 5, 6, 7} {
		require.True(t, members[rule].Invalid, "rule %d", rule)
	}

	// the generated configuration loads as the daemon's reload would
	_, err := loadsInEndpointMode(t, load(t, filepath.Join("testdata", xbackendFixture+".yaml")))
	require.NoError(t, err)
}

func TestTranslateXBackendServiceRouting(t *testing.T) {
	// with no Service to dial, selected pods are reached only where the endpoints are discovered
	model, problems, _ := translateFixture(t, xbackendFixture)
	containing(t, problems, shopRoute, "backendRef 0: XBackend shop/web selects its endpoints by label",
		"endpoint routing mode")
	members := membersOf(model, shopRoute)
	require.True(t, members[0].Invalid)
	require.True(t, members[2].Invalid)
	require.False(t, members[1].Invalid, "an external host is dialed in either mode")
}

func TestXBackendSharesNoServiceState(t *testing.T) {
	// a Service of the XBackend's name lends it neither its traffic policy's session nor its port
	c := load(t, filepath.Join("testdata", sessionsFixture+".yaml"))
	c.backends = append(c.backends, &gwapix.XBackend{
		Spec: gwapix.BackendSpec{
			Type: gwapix.BackendTypeEndpointSelector, Port: gwapix.BackendPort{Number: 8080},
			EndpointSelector: &gwapix.EndpointSelectorBackend{
				MatchLabels: map[gwapiv1.LabelKey]gwapiv1.LabelValue{"app": "carts"},
			},
		},
	})
	c.backends[0].Namespace, c.backends[0].Name = "shop", "carts"
	ref := &c.routes[0].Spec.Rules[2].BackendRefs[0]
	ref.Group, ref.Kind, ref.Port = new(gwapiv1.Group(gwapix.GroupName)), new(gwapiv1.Kind(kindBackend)), nil
	model, _, problems := Translate(Config{
		Cache: c, Claimer: class.New(controllerName, ""), Options: options(t, endpointRouting),
	})
	for _, p := range details(problems) {
		require.NotContains(t, p, "shop/carts: ", "the XBackend lowers cleanly: %s", p)
	}
	carts := membersOf(model, shopRoute)[2]
	require.True(t, carts.Service.Backend)
	require.Nil(t, carts.Session)
}

func TestBackendH2C(t *testing.T) {
	for _, test := range []struct {
		protocol gwapix.BackendProtocol
		tls      bool
		h2c      bool
		err      error
	}{
		{gwapix.BackendProtocolHTTP, false, false, nil},
		{gwapix.BackendProtocolHTTP, true, false, nil},
		{gwapix.BackendProtocolMCP, true, false, nil},
		{gwapix.BackendProtocolHTTP11, false, false, nil},
		{gwapix.BackendProtocolHTTP11, true, false, errBackendHTTP11TLS},
		{gwapix.BackendProtocolH2C, false, true, nil},
		{gwapix.BackendProtocolH2C, true, false, errBackendH2CWithTLS},
		{gwapix.BackendProtocolGRPC, false, true, nil},
		{gwapix.BackendProtocolGRPC, true, false, nil},
		{gwapix.BackendProtocolHTTP2, true, false, nil},
		{gwapix.BackendProtocolHTTP2, false, false, errBackendNeedsTLS},
		{gwapix.BackendProtocolWSS, true, false, nil},
		{gwapix.BackendProtocolWSS, false, false, errBackendNeedsTLS},
		{gwapix.BackendProtocolTCP, false, false, errBackendProtocol},
	} {
		h2c, err := backendH2C(&test.protocol, test.tls)
		require.ErrorIs(t, err, test.err, "%s tls=%v", test.protocol, test.tls)
		require.Equal(t, test.h2c, h2c, "%s tls=%v", test.protocol, test.tls)
	}
	h2c, err := backendH2C(nil, true)
	require.NoError(t, err)
	require.False(t, h2c)
}

func TestLowerBackendRefusals(t *testing.T) {
	selector := &gwapix.EndpointSelectorBackend{
		MatchLabels: map[gwapiv1.LabelKey]gwapiv1.LabelValue{"app": "web"},
	}
	port := gwapix.BackendPort{Number: 8080}
	tr := &translator{}
	for label, test := range map[string]struct {
		spec gwapix.BackendSpec
		err  error
	}{
		"no port":     {gwapix.BackendSpec{Type: gwapix.BackendTypeEndpointSelector, EndpointSelector: selector}, errBackendPort},
		"no type":     {gwapix.BackendSpec{Port: port}, errBackendType},
		"no hostname": {gwapix.BackendSpec{Type: gwapix.BackendTypeExternalHostname, Port: port}, errBackendHostname},
		"no selector": {gwapix.BackendSpec{Type: gwapix.BackendTypeEndpointSelector, Port: port}, errBackendSelector},
		"bad tls mode": {gwapix.BackendSpec{
			Type: gwapix.BackendTypeEndpointSelector, Port: port, EndpointSelector: selector,
			TLS: &gwapix.BackendTLS{Mode: "Opportunistic"},
		}, errBackendTLSMode},
		"no validation": {gwapix.BackendSpec{
			Type: gwapix.BackendTypeEndpointSelector, Port: port, EndpointSelector: selector,
			TLS: &gwapix.BackendTLS{Mode: gwapix.BackendTLSModeServerOnly},
		}, errBackendValidation},
	} {
		b := &backendState{obj: &gwapix.XBackend{Spec: test.spec}}
		require.ErrorIs(t, tr.lowerBackend(b), test.err, label)
	}
	// an explicit None is no TLS
	b := &backendState{obj: &gwapix.XBackend{Spec: gwapix.BackendSpec{
		Type: gwapix.BackendTypeEndpointSelector, Port: port, EndpointSelector: selector,
		TLS: &gwapix.BackendTLS{Mode: gwapix.BackendTLSModeNone},
	}}}
	require.NoError(t, tr.lowerBackend(b))
	require.Nil(t, b.tls)
	require.Equal(t, ir.ProtocolHTTP, b.target.Scheme)
}
