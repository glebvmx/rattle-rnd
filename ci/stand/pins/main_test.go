// SPDX-License-Identifier: Apache-2.0
package main

import (
	"strings"
	"testing"
)

func TestProofManifest(t *testing.T) {
	prefix := strings.Repeat("a", 64) + "  bazel-bin/lz4."
	c, h, ty := prefix+"contracts\n", prefix+"theorem\n", prefix+"typing\n"
	if err := validate([]byte(ty + c + h)); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"empty": "", "no contracts": h + ty, "no theorem": c + ty, "no typing": c + h,
		"duplicate": c + h + c, "extra": c + h + ty + c, "unexpected": c + h + prefix + "other\n",
		"traversal": c + h + prefix + "../typing\n", "short": c[1:] + h + ty,
		"invalid hex": "x" + c[1:] + h + ty, "comment": c + h + "#" + ty, "trailing": c + h + ty + " ",
	} {
		t.Run(name, func(t *testing.T) {
			if validate([]byte(data)) == nil {
				t.Fatal("accepted an incomplete or malformed manifest")
			}
		})
	}
}
