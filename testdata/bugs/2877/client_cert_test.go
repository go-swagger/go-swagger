// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package restapi

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-openapi/loads"
	httptransport "github.com/go-openapi/runtime/client"
	"github.com/go-openapi/runtime/client/credentials"
	"github.com/go-openapi/runtime/security"

	"github.com/go-swagger/go-swagger/testdata/bugs/2877/client"
	"github.com/go-swagger/go-swagger/testdata/bugs/2877/restapi/operations"
)

type certificate struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
}

// newCertificate signs a certificate with ca, or creates an authority when ca is nil.
func newCertificate(t *testing.T, name string, ca *certificate) *certificate {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: name},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		IsCA:                  ca == nil,
		BasicConstraintsValid: true,
	}
	if ca == nil {
		ca = &certificate{cert: template, key: key}
	}
	der, err := x509.CreateCertificate(rand.Reader, template, ca.cert, &key.PublicKey, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}

	return &certificate{cert: cert, key: key}
}

func newPartnersAPI(t *testing.T) *operations.PartnersAPI {
	t.Helper()

	doc, err := loads.Analyzed(SwaggerJSON, "")
	if err != nil {
		t.Fatal(err)
	}

	return operations.NewPartnersAPI(doc)
}

func startTLS(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()

	srv := httptest.NewUnstartedServer(handler)
	srv.TLS = &tls.Config{ClientAuth: tls.RequestClientCert}
	srv.StartTLS()
	t.Cleanup(srv.Close)

	return srv
}

func httpClient(t *testing.T, srv *httptest.Server, cert *certificate) *http.Client {
	t.Helper()

	opts := httptransport.TLSClientOptions{LoadedCA: srv.Certificate()}
	if cert != nil {
		opts.LoadedCertificate, opts.LoadedKey = cert.cert, cert.key
	}
	cli, err := httptransport.TLSClient(opts)
	if err != nil {
		t.Fatal(err)
	}

	return cli
}

func TestClientCert(t *testing.T) {
	ca := newCertificate(t, "ca", nil)
	acme := newCertificate(t, "acme", ca)
	stranger := newCertificate(t, "acme", newCertificate(t, "other ca", nil))
	authorities := x509.NewCertPool()
	authorities.AddCert(ca.cert)
	srv := startTLS(t, newHandler(newPartnersAPI(t), []security.ClientCertOption{security.WithClientCAs(authorities)}))

	for _, tc := range []struct {
		name, path string
		cert       *certificate
		key        string
		status     int
		body       string
	}{
		{"public", "/health", nil, "", http.StatusOK, ""},
		{"public, unknown authority", "/health", stranger, "", http.StatusOK, ""},
		{"certificate", "/partner", acme, "", http.StatusOK, "CN=acme"},
		{"no certificate", "/partner", nil, "", http.StatusUnauthorized, ""},
		{"key instead of a certificate", "/partner", nil, "good", http.StatusUnauthorized, ""},
		{"unknown authority", "/partner", stranger, "", http.StatusUnauthorized, ""},
		{"either, certificate", "/either", acme, "", http.StatusOK, "CN=acme"},
		{"either, key", "/either", nil, "good", http.StatusOK, "key"},
		{"either, unknown authority and key", "/either", stranger, "good", http.StatusOK, "key"},
		{"either, nothing", "/either", nil, "", http.StatusUnauthorized, ""},
		{"both", "/both", acme, "good", http.StatusOK, ""},
		{"both, no key", "/both", acme, "", http.StatusUnauthorized, ""},
		{"both, no certificate", "/both", nil, "good", http.StatusUnauthorized, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(http.MethodGet, srv.URL+tc.path, nil)
			if tc.key != "" {
				req.Header.Set("X-API-Key", tc.key)
			}
			req.Header.Set("Client-Cert", ":"+base64.StdEncoding.EncodeToString(acme.cert.Raw)+":") // ignored
			resp, err := httpClient(t, srv, tc.cert).Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body := make([]byte, 200)
			n, _ := resp.Body.Read(body)
			if resp.StatusCode != tc.status || !strings.Contains(string(body[:n]), tc.body) {
				t.Errorf("got %d %s, want %d %s", resp.StatusCode, body[:n], tc.status, tc.body)
			}
		})
	}
}

func TestClientCertFromProxy(t *testing.T) {
	acme := newCertificate(t, "acme", newCertificate(t, "ca", nil))
	handler := newHandler(newPartnersAPI(t), []security.ClientCertOption{
		security.WithClientCertHeader(func(r *http.Request) bool { return strings.HasPrefix(r.RemoteAddr, "10.0.0.1:") }),
	})

	for remote, want := range map[string]int{"10.0.0.1:1234": http.StatusOK, "10.0.0.2:1234": http.StatusUnauthorized} {
		r := httptest.NewRequest(http.MethodGet, "/partner", nil)
		r.RemoteAddr = remote
		r.Header.Set("Client-Cert", ":"+base64.StdEncoding.EncodeToString(acme.cert.Raw)+":")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: got %d %s, want %d", remote, w.Code, w.Body, want)
		}
	}
}

func TestGeneratedClient(t *testing.T) {
	ca := newCertificate(t, "ca", nil)
	authorities := x509.NewCertPool()
	authorities.AddCert(ca.cert)
	srv := startTLS(t, newHandler(newPartnersAPI(t), []security.ClientCertOption{security.WithClientCAs(authorities)}))

	newClient := func(cert *certificate, auth client.Authentication) *client.Partners {
		transport := httptransport.NewWithClient(strings.TrimPrefix(srv.URL, "https://"), "/", []string{"https"}, httpClient(t, srv, cert))

		return client.New(client.NewAuthTransport(transport, auth), nil)
	}

	withCert := newClient(newCertificate(t, "acme", ca), client.Authentication{Partner: true, Key: credentials.Static("good")})
	partner, err := withCert.Operations.GetPartner(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if partner.Payload != "CN=acme" {
		t.Errorf("got %q", partner.Payload)
	}
	if _, err := withCert.Operations.GetBoth(nil, nil); err != nil {
		t.Error(err)
	}

	withKey := newClient(nil, client.Authentication{Key: credentials.Static("good")})
	either, err := withKey.Operations.GetEither(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if either.Payload != "key" {
		t.Errorf("got %q", either.Payload)
	}
	if _, err := withKey.Operations.GetPartner(nil, nil); err == nil || !strings.Contains(err.Error(), "no credential set") {
		t.Errorf("got error %v, want no credential set", err)
	}
}
