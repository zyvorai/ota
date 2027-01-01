// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
package ota

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDigestFile(t *testing.T) {
	sum := strings.Repeat("a", 64)
	got, err := digestFile("/var/cache", sum)
	if err != nil || got != filepath.Join("/var/cache", sum+".raucb") {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "..", "../" + sum, sum + "/..", strings.ToUpper(sum), sum[:63]} {
		if _, err := digestFile("/var/cache", bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
}
