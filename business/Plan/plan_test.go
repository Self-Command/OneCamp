package business

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/akashc777/OneCamp/helpers"
)

func withPlanSeams(t *testing.T, used int, managed bool) {
	t.Helper()
	oldUsage, oldManaged, oldHosting, oldRelease := seatUsage, isManaged, whereHosted, helpers.ReleaseVersion
	t.Cleanup(func() {
		seatUsage, isManaged, whereHosted, helpers.ReleaseVersion = oldUsage, oldManaged, oldHosting, oldRelease
	})
	seatUsage = func(context.Context) (int, int, error) { return used, 0, nil }
	isManaged = func() bool { return managed }
	whereHosted = func() string { return "self" }
	helpers.ReleaseVersion = "v2.79.0"
}

func TestPlanIsAlwaysUnlimitedAndUnlocked(t *testing.T) {
	helpers.SeatLimit = "25"
	t.Cleanup(func() { helpers.SeatLimit = "" })
	withPlanSeams(t, 140, true)
	p, err := Current(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.Plan != KindSource || p.Used != 140 || p.Limit != 0 || p.FreePlan || len(p.Locked) != 0 {
		t.Fatalf("unlimited plan: %+v", p)
	}
	if p.Release.Running != "v2.79.0" || p.Release.Edition != "v2" {
		t.Errorf("release: %+v", p.Release)
	}
	if len(p.Controls) != len(helpers.CompanyControls) {
		t.Fatalf("controls: %+v", p.Controls)
	}
	for i, c := range p.Controls {
		if c.Key != helpers.CompanyControls[i] || !c.Included {
			t.Errorf("control %s must be included: %+v", helpers.CompanyControls[i], c)
		}
	}
	if p.UpgradeURL != "" || p.Links != (Links{}) {
		t.Errorf("vendor upgrade links must be empty: %q %+v", p.UpgradeURL, p.Links)
	}

	raw, _ := json.Marshal(p)
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"used", "limit", "upgrade_url", "free_plan", "locked"} {
		if _, ok := got[key]; !ok {
			t.Errorf("plan response lost %q: %s", key, raw)
		}
	}
	if got["limit"] != float64(0) || got["free_plan"] != false || got["upgrade_url"] != "" {
		t.Errorf("legacy keys: %s", raw)
	}
	if locked, ok := got["locked"].([]any); !ok || len(locked) != 0 {
		t.Errorf("locked must be an empty list: %s", raw)
	}
	if prices := CurrentPrices(context.Background()); prices.Available || prices.Licence != nil {
		t.Errorf("prices must be unavailable: %+v", prices)
	}
}

func TestPlanSaysSoWhenItCannotCount(t *testing.T) {
	withPlanSeams(t, 0, false)
	seatUsage = func(context.Context) (int, int, error) { return 0, 0, errors.New("down") }
	if _, err := Current(context.Background()); err == nil {
		t.Fatal("a failed count must be an error")
	}
}
