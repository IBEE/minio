// SPDX-License-Identifier: AGPL-3.0-only

package cmd

import (
	"net/http/httptest"
	"testing"
)

func TestRequestWindow(t *testing.T) {
	for _, cap := range []int{10, 60} {
		var b requestWindow
		for i := 0; i < 100; i++ {
			w := httptest.NewRecorder()
			r := httptest.NewRequest("POST", "/", nil)
			if b.allow(w, r, cap) != (i < cap) || i >= cap && (w.Code != 429 || w.Header().Get("Retry-After") == "") {
				t.Fatalf("unexpected result at %d", i)
			}
		}
	}
}
