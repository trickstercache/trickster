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
	"errors"
	"fmt"

	"github.com/trickstercache/trickster/v2/pkg/kube/gateway/internal/translate"
	"github.com/trickstercache/trickster/v2/pkg/kube/gateway/ir"

	corev1 "k8s.io/api/core/v1"
	gwapiv1 "sigs.k8s.io/gateway-api/apis/v1"
	gwapix "sigs.k8s.io/gateway-api/apisx/v1alpha1"
)

const kindBackend = ir.KindBackend

// Reasons an XBackend cannot be reached
var (
	errBackendPort        = errors.New("spec.port.number is required")
	errBackendType        = errors.New("spec.type must be ExternalHostname or EndpointSelector")
	errBackendHostname    = errors.New("spec.externalHostname is required for type ExternalHostname")
	errBackendSelector    = errors.New("spec.endpointSelector.matchLabels is required for type EndpointSelector")
	errBackendClientCert  = errors.New("tls mode ClientAndServer is not supported")
	errBackendTLSMode     = errors.New("tls mode must be None or ServerOnly")
	errBackendValidation  = errors.New("tls mode ServerOnly requires tls.validation")
	errBackendProtocol    = errors.New("protocol is not supported")
	errBackendH2CWithTLS  = errors.New("protocol H2C cannot be used with tls")
	errBackendHTTP11TLS   = errors.New("protocol HTTP11 cannot be pinned over tls, where the version is negotiated")
	errBackendNeedsTLS    = errors.New("protocol requires tls")
	errBackendSessionType = errors.New("sessionPersistence requires type EndpointSelector")
)

// backendState is one XBackend and what it lowers to, worked out once however many backendRefs
// name it
type backendState struct {
	obj     *gwapix.XBackend
	src     ir.Source
	lowered bool
	target  ir.ServiceTarget
	tls     *ir.BackendTLS
	session *ir.Session
	reason  string
}

// indexBackends maps each XBackend by namespace/name
func (t *translator) indexBackends() map[string]*backendState {
	backends := t.cfg.Cache.Backends()
	out := make(map[string]*backendState, len(backends))
	for _, b := range backends {
		out[translate.NamespacedName(b.Namespace, b.Name)] = &backendState{
			obj: b, src: translate.Source(kindBackend, b),
		}
	}
	return out
}

// isBackendRef reports whether a backendRef names an XBackend rather than a Service
func isBackendRef(ref gwapiv1.BackendObjectReference) bool {
	return translate.GroupOf(ref.Group) == gwapix.GroupName &&
		translate.KindOf(ref.Kind, kindService) == kindBackend
}

// resolveBackend resolves a backendRef naming an XBackend, which carries its own port and TLS
func (t *translator) resolveBackend(routeKind, routeNS string, ref gwapiv1.BackendObjectReference,
	transport corev1.Protocol,
) (ir.ServiceTarget, *ir.BackendTLS, string, gwapiv1.RouteConditionReason) {
	var none ir.ServiceTarget
	ns, name := translate.NamespaceOf(ref.Namespace, routeNS), string(ref.Name)
	if ns != routeNS && !t.grants.permits(
		reference{group: gwapiv1.GroupName, kind: routeKind, namespace: routeNS},
		reference{group: gwapix.GroupName, kind: kindBackend, namespace: ns, name: name}) {
		return none, nil, fmt.Sprintf("XBackend %s/%s is not permitted by any ReferenceGrant",
			ns, name), gwapiv1.RouteReasonRefNotPermitted
	}
	if ref.Port != nil {
		return none, nil, fmt.Sprintf("XBackend %s/%s: a backendRef port is not allowed, since "+
			"the XBackend names its own", ns, name), gwapiv1.RouteReasonUnsupportedValue
	}
	if transport != corev1.ProtocolTCP {
		return none, nil, fmt.Sprintf("XBackend %s/%s cannot be reached over %s", ns, name,
			transport), gwapiv1.RouteReasonUnsupportedProtocol
	}
	b := t.backends[translate.NamespacedName(ns, name)]
	if b == nil {
		return none, nil, fmt.Sprintf("XBackend %s/%s not found", ns, name),
			gwapiv1.RouteReasonBackendNotFound
	}
	if !b.lowered {
		b.lowered = true
		if err := t.lowerBackend(b); err != nil {
			b.reason = fmt.Sprintf("XBackend %s/%s: %s", ns, name, err)
			t.reject(b.src, "%s; it answers with an error", err)
		}
	}
	if b.reason != "" {
		return none, nil, b.reason, gwapiv1.RouteReasonUnsupportedValue
	}
	return b.target, b.tls, "", ""
}

// backendSession returns a copy of the session the member's XBackend asks for, or nil
func (t *translator) backendSession(target ir.ServiceTarget) *ir.Session {
	if b := t.backends[translate.NamespacedName(target.Namespace, target.Name)]; b != nil {
		return b.session.Clone()
	}
	return nil
}

func (t *translator) lowerBackend(b *backendState) error {
	spec := &b.obj.Spec
	if spec.Port.Number <= 0 {
		return errBackendPort
	}
	target := ir.ServiceTarget{
		Backend: true, Namespace: b.obj.Namespace, Name: b.obj.Name,
		Port: int32(spec.Port.Number), Scheme: ir.ProtocolHTTP,
	}
	switch spec.Type {
	case gwapix.BackendTypeExternalHostname:
		if spec.ExternalHostname == nil {
			return errBackendHostname
		}
		host, err := translate.Hostname(string(spec.ExternalHostname.Hostname), translate.HostnamePrecise)
		if err != nil {
			return fmt.Errorf("externalHostname: %w", err)
		}
		target.Hostname = host
	case gwapix.BackendTypeEndpointSelector:
		if spec.EndpointSelector == nil || len(spec.EndpointSelector.MatchLabels) == 0 {
			return errBackendSelector
		}
		target.Selector = make(map[string]string, len(spec.EndpointSelector.MatchLabels))
		for k, v := range spec.EndpointSelector.MatchLabels {
			target.Selector[string(k)] = string(v)
		}
	default:
		return fmt.Errorf("%w (got %q)", errBackendType, spec.Type)
	}
	tls, err := t.lowerBackendSpecTLS(b.obj.Namespace, spec.TLS)
	if err != nil {
		return err
	}
	if tls != nil {
		target.Scheme = ir.ProtocolHTTPS
	}
	if target.H2C, err = backendH2C(spec.Protocol, tls != nil); err != nil {
		return err
	}
	b.target, b.tls = target, tls
	if spec.SessionPersistence == nil {
		return nil
	}
	// a session that cannot be kept leaves the XBackend reachable without one
	if spec.Type != gwapix.BackendTypeEndpointSelector {
		t.reject(b.src, "%s; sessions are not kept", errBackendSessionType)
		return nil
	}
	if b.session, err = lowerSession(spec.SessionPersistence); err != nil {
		t.reject(b.src, "%s; sessions are not kept", err)
	}
	return nil
}

func (t *translator) lowerBackendSpecTLS(namespace string, in *gwapix.BackendTLS) (*ir.BackendTLS, error) {
	if in == nil {
		return nil, nil
	}
	switch in.Mode {
	case "", gwapix.BackendTLSModeNone:
		return nil, nil
	case gwapix.BackendTLSModeServerOnly:
	case gwapix.BackendTLSModeClientAndServer:
		// connecting without the client certificate asked for would be refused, or worse, accepted
		return nil, errBackendClientCert
	default:
		return nil, fmt.Errorf("%w (got %q)", errBackendTLSMode, in.Mode)
	}
	if in.Validation == nil {
		return nil, errBackendValidation
	}
	tls, err := t.lowerTLSValidation(namespace, *in.Validation)
	if err != nil {
		return nil, fmt.Errorf("tls.validation: %w", err)
	}
	return tls, nil
}

// backendH2C reports whether the XBackend's protocol is HTTP/2 by prior knowledge, and refuses a
// protocol the connection's TLS setting cannot carry
func backendH2C(p *gwapix.BackendProtocol, tls bool) (bool, error) {
	if p == nil {
		return false, nil
	}
	switch *p {
	case gwapix.BackendProtocolHTTP, gwapix.BackendProtocolMCP:
		return false, nil
	case gwapix.BackendProtocolHTTP11:
		if tls {
			return false, errBackendHTTP11TLS
		}
		return false, nil
	case gwapix.BackendProtocolH2C:
		if tls {
			return false, errBackendH2CWithTLS
		}
		return true, nil
	case gwapix.BackendProtocolGRPC:
		// gRPC is HTTP/2, which a cleartext connection speaks only by prior knowledge
		return !tls, nil
	case gwapix.BackendProtocolHTTP2, gwapix.BackendProtocolWSS:
		if !tls {
			return false, fmt.Errorf("%w: %s", errBackendNeedsTLS, *p)
		}
		return false, nil
	}
	return false, fmt.Errorf("%w: %s", errBackendProtocol, *p)
}
