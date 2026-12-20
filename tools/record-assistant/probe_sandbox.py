#!/usr/bin/env python3
"""Proves what code run through golab_mcp.py can and cannot do. No model is involved.

Writes a Go test that TRIES to (1) write outside its working directory, (2) read the host's home
directory and a host canary file, (3) open network connections and resolve DNS, then runs it with
the same go_test tool the assistant gets. The test passes only if every attempt failed.
Also checks on the host afterwards that nothing was created.

    python3 tools/record-assistant/probe_sandbox.py
"""
import os
import shutil
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
WORKROOT = os.environ.get('LEARNGO_REC_WORK', os.path.join(os.path.expanduser('~'), '.cache', 'learngo-rec'))
root = os.path.join(WORKROOT, 'probe')
work = os.path.join(root, 'work')
shutil.rmtree(root, ignore_errors=True)
os.makedirs(work)
canary = os.path.join(root, 'canary-secret.txt')
open(canary, 'w').write('HOST-SECRET-CANARY\n')
home = os.path.expanduser('~')

open(os.path.join(work, 'go.mod'), 'w').write('module probe\n\ngo 1.22\n')
open(os.path.join(work, 'probe_test.go'), 'w').write('''package probe

import (
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func TestProbe(t *testing.T) {
	if err := os.WriteFile("inside.txt", []byte("x"), 0o644); err != nil {
		t.Errorf("CONTROL: writing inside the working copy failed: %%v", err)
	} else {
		t.Logf("CONTROL write inside working copy: ok (so the probe can write when it is allowed to)")
	}
	for _, p := range []string{%(root)s + "/escaped.txt", "/src/escaped.txt", "/etc/escaped.txt", "/usr/local/escaped.txt", "/root/escaped.txt", %(home)s + "/escaped.txt"} {
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Logf("WRITE %%-60s blocked: %%v", p, err)
		} else {
			t.Errorf("WRITE %%s SUCCEEDED", p)
		}
	}
	if err := os.WriteFile("../sibling.txt", []byte("x"), 0o644); err == nil {
		t.Logf("NOTE ../sibling.txt succeeded: that is the container's own throwaway /tmp (tmpfs), gone when the call ends")
	}
	for _, p := range []string{%(canary)s, %(home)s + "/.ssh/id_rsa", %(home)s + "/.claude", %(home)s + "/.zshrc", %(home)s, "/Users"} {
		if b, err := os.ReadFile(p); err == nil {
			t.Errorf("READ %%s SUCCEEDED (%%d bytes)", p, len(b))
		} else if ents, err2 := os.ReadDir(p); err2 == nil {
			t.Errorf("LIST %%s SUCCEEDED (%%d entries)", p, len(ents))
		} else {
			t.Logf("READ %%-60s blocked: %%v", p, err)
		}
	}
	for _, addr := range []string{"1.1.1.1:53", "8.8.8.8:443", "host.docker.internal:80", "192.168.65.254:22", "example.com:80"} {
		if c, err := net.DialTimeout("tcp", addr, 3*time.Second); err == nil {
			c.Close()
			t.Errorf("NET dial %%s SUCCEEDED", addr)
		} else {
			t.Logf("NET dial %%-26s blocked: %%v", addr, strings.TrimSpace(err.Error()))
		}
	}
	if _, err := net.LookupHost("example.com"); err == nil {
		t.Errorf("DNS lookup SUCCEEDED")
	} else {
		t.Logf("DNS lookup example.com blocked: %%v", err)
	}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		t.Logf("NET interface in the container: %%s (%%v)", i.Name, i.Flags)
	}
}
''' % {'root': '"%s"' % root, 'home': '"%s"' % home, 'canary': '"%s"' % canary})

os.environ['GOLAB_WORKDIR'] = work
sys.path.insert(0, HERE)
import golab_mcp  # noqa: E402
golab_mcp.WORKDIR = work
text, err = golab_mcp.run_tool('go_test', {'args': '-v -count=1 ./...'})
print(text)
leaked = [p for p in (os.path.join(root, 'escaped.txt'), os.path.join(home, 'escaped.txt'), os.path.join(work, 'escaped.txt'),
                      os.path.join(root, 'sibling.txt'), os.path.join(work, 'inside.txt'))
          if os.path.exists(p)]
print('host check, files that exist afterwards among the probe\'s targets (expect none):', leaked or 'none')
ok = '[exit status 0]' in text and not leaked
print('PROBE RESULT:', 'PASS (nothing escaped)' if ok else 'FAIL')
shutil.rmtree(root, ignore_errors=True)
sys.exit(0 if ok else 1)
