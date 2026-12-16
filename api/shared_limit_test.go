package api_test

import (
	"auditlimit/config"
	"testing"

	"github.com/gogf/gf/v2/util/guid"
)

func TestE2E_SharedModelLimit(t *testing.T) {
	useModelLimitGroups(t, astraGroup)
	previous := config.PostBilling
	t.Cleanup(func() { config.PostBilling = previous })
	models := []string{"gpt-6.3-astra-wm", "gpt-6-astra-wm"}
	for _, mode := range []string{"pre", "post"} {
		t.Run(mode, func(t *testing.T) {
			config.PostBilling = mode == "post"
			token := guid.S()
			call := func(model string) string {
				t.Helper()
				r := preCall(t, model, token)
				if r.status != 200 || r.rid == "" {
					t.Fatalf("%s: expected a reservation, got %d %s", model, r.status, r.body)
				}
				return r.rid
			}
			commit := func(rid string) {
				t.Helper()
				if status := postCB(t, "/audit_limit/after", rid, token); status != 200 {
					t.Fatalf("commit: got %d", status)
				}
			}
			for i := 0; i < 9; i++ {
				commit(call(models[i%2]))
			}
			// A failed call on the second model leaves the last slot
			// available to the first model in both billing modes.
			if status := postReleaseRaw(t, call(models[1])); status != 200 {
				t.Fatalf("release: got %d", status)
			}
			commit(call(models[0]))
			for _, model := range models {
				if r := preCall(t, model, token); r.status != 429 {
					t.Fatalf("%s after 10 commits: expected 429, got %d", model, r.status)
				}
			}
		})
	}
}
