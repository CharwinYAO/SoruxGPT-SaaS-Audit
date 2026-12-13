package api_test

import (
	"auditlimit/api"
	"os"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/util/guid"
)

func TestGetVisitorWithModel_DottedName(t *testing.T) {
	const model = "gpt-6.3-astra-wm"
	// Isolate YAML and fallback cases from the deployment environment.
	for _, key := range []string{model, "GPT-6.3-ASTRA-WM", "GPT-6_3-ASTRA-WM"} {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name, yaml, env string
		wantLimit       int
		wantPer         time.Duration
	}{
		{"lowercase YAML", `gpt-6.3-astra-wm: "20/5h"`, "", 20, 5 * time.Hour},
		{"uppercase YAML", `GPT-6.3-ASTRA-WM: "20/5h"`, "", 20, 5 * time.Hour},
		{"lowercase env", "", model, 20, 5 * time.Hour},
		{"uppercase env", "", "GPT-6.3-ASTRA-WM", 20, 5 * time.Hour},
		{"legacy env overrides YAML", `GPT-6.3-ASTRA-WM: "10/1h"`, "GPT-6_3-ASTRA-WM", 20, 5 * time.Hour},
		{"missing", "", "", 40, 3 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			adapter, err := gcfg.NewAdapterContent("PORT: 8080\n" + tc.yaml)
			if err != nil {
				t.Fatal(err)
			}
			previous := g.Cfg().GetAdapter()
			g.Cfg().SetAdapter(adapter)
			t.Cleanup(func() { g.Cfg().SetAdapter(previous) })
			if tc.env != "" {
				t.Setenv(tc.env, "20/5h")
			}

			limit, per, limiter, err := api.GetVisitorWithModel(gctx.New(), guid.S(), model, 1)
			if err != nil || limit != tc.wantLimit || per != tc.wantPer {
				t.Fatalf("got %d/%v, err=%v, want %d/%v", limit, per, err, tc.wantLimit, tc.wantPer)
			}
			for i := 0; i < limit; i++ {
				if !limiter.Take() {
					t.Fatalf("request %d rejected too early", i+1)
				}
			}
			if limiter.Take() {
				t.Fatalf("request %d exceeded the burst limit", limit+1)
			}
		})
	}
}

func TestGetVisitorWithModel(t *testing.T) {
	ctx := gctx.New()
	limit, per, limiter, err := api.GetVisitorWithModel(ctx, "token", "text-davinci-002-render-sha", 1)
	if err != nil {
		g.Log().Error(ctx, "GetVisitorWithModel", err)
		return
	}
	g.Dump(limiter)
	g.Log().Info(ctx, "limit:", limit, "per:", per, "limiter:", limiter)
}

// TestGetVisitorWithModel_Multiplier verifies the tier multiplier is applied
// to the base rate and that different multipliers yield distinct limiter
// instances (different cache keys), so a tier change is reflected on the very
// next request without waiting for cleanup.
func TestGetVisitorWithModel_Multiplier(t *testing.T) {
	ctx := gctx.New()
	base, _, lim1, err := api.GetVisitorWithModel(ctx, "tier-test-token", "test-model", 1)
	if err != nil {
		t.Fatalf("base lookup failed: %v", err)
	}
	scaled, _, lim5, err := api.GetVisitorWithModel(ctx, "tier-test-token", "test-model", 5)
	if err != nil {
		t.Fatalf("scaled lookup failed: %v", err)
	}
	if scaled != base*5 {
		t.Fatalf("expected scaled=%d (base*5), got %d", base*5, scaled)
	}
	if lim1 == lim5 {
		t.Fatalf("expected distinct limiters per multiplier; got the same instance")
	}
}
