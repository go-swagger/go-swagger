// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

//go:build ignore

package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

var serving = regexp.MustCompile(`Serving .* at https://(\S+)`)

// The certificate and the key are throwaway ones. The passphrase of the key is "throwaway".
func TestEncryptedKey(t *testing.T) {
	mains, err := filepath.Glob(filepath.Join("cmd", "*-server"))
	if err != nil || len(mains) != 1 {
		t.Fatalf("expected one server: %v %v", mains, err)
	}
	bin := filepath.Join(t.TempDir(), "server.exe")
	if out, err := exec.Command("go", "build", "-o", bin, "./"+filepath.ToSlash(mains[0])).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}

	passphraseFile := func(content string) string {
		name := filepath.Join(t.TempDir(), "passphrase")
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		return name
	}

	for _, test := range []struct {
		name     string
		args     []string
		env      []string
		expected string // error. The server starts when it is empty
	}{
		{name: "flag", args: []string{"--tls-key-passphrase-file=" + passphraseFile("throwaway")}},
		{name: "line break at the end", args: []string{"--tls-key-passphrase-file=" + passphraseFile("throwaway\r\n")}},
		{name: "environment", env: []string{"TLS_PRIVATE_KEY_PASSPHRASE_FILE=" + passphraseFile("throwaway\n")}},
		{name: "no passphrase", expected: "a passphrase is required"},
		{name: "wrong passphrase", args: []string{"--tls-key-passphrase-file=" + passphraseFile("wrong")}, expected: "wrong passphrase"},
		{name: "missing file", args: []string{"--tls-key-passphrase-file=nowhere"}, expected: "nowhere"},
	} {
		t.Run(test.name, func(t *testing.T) {
			args := append([]string{"--tls-host=127.0.0.1", "--tls-certificate=cert.pem", "--tls-key=encrypted-key.pem"}, test.args...)
			addr, output := start(t, exec.Command(bin, args...), test.env)
			if test.expected != "" {
				if addr != "" || !strings.Contains(output, test.expected) {
					t.Fatalf("expected the error %q, got address %q and output: %s", test.expected, addr, output)
				}

				return
			}
			if addr == "" {
				t.Fatalf("the server did not start: %s", output)
			}

			handshake(t, addr)
		})
	}
}

// start returns the address of the server, or its output when it stops before listening.
func start(t *testing.T, cmd *exec.Cmd, env []string) (addr, output string) {
	t.Helper()

	cmd.Env = append(os.Environ(), env...)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	timeout := time.AfterFunc(time.Minute, func() { _ = cmd.Process.Kill() })
	t.Cleanup(func() {
		timeout.Stop()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	for lines := bufio.NewScanner(stderr); lines.Scan(); {
		output += lines.Text() + "\n"
		if match := serving.FindStringSubmatch(lines.Text()); match != nil {
			return match[1], output
		}
	}

	return "", output
}

func handshake(t *testing.T, addr string) {
	t.Helper()

	data, err := os.ReadFile("cert.pem")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(data)
	want, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}

	conn, err := tls.Dial("tcp", addr, &tls.Config{InsecureSkipVerify: true}) // the test compares the certificate below
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if !conn.ConnectionState().PeerCertificates[0].Equal(want) {
		t.Fatal("unexpected certificate")
	}
}
