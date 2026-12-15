package business

// What this workspace is on, in one answer for every screen that shows it.
// This build has no commercial plan tiers: every workspace is unlimited and
// every company control is included.

import (
	"context"
	"strings"

	settingsBusiness "github.com/akashc777/OneCamp/business/Settings"
	userDomain "github.com/akashc777/OneCamp/domain/User"
	"github.com/akashc777/OneCamp/helpers"
)

// The historical plan kinds, kept for older clients.
const (
	KindFree     = "free"
	KindLicensed = "licensed"
	KindCloud    = "cloud"
	KindSource   = "source"
)

// Plan is GET /admin/plan's answer. used, limit, upgrade_url, free_plan and
// locked are /admin/seats' keys, kept as they were for older web builds.
type Plan struct {
	Plan       string                `json:"plan"`
	Used       int                   `json:"used"`
	Limit      int                   `json:"limit"` // 0 = unlimited
	FreePlan   bool                  `json:"free_plan"`
	Locked     []helpers.PlanFeature `json:"locked"`
	Controls   []Control             `json:"controls"`
	Release    Release               `json:"release"`
	Managed    bool                  `json:"managed"`
	Hosting    string                `json:"hosting"`
	UpgradeURL string                `json:"upgrade_url"`
	Links      Links                 `json:"links"`
}

// Control is one company control and whether this plan includes it.
type Control struct {
	Key      helpers.PlanFeature `json:"key"`
	Included bool                `json:"included"`
}

// Release is the build that is running, "" for both from source.
type Release struct {
	Running string `json:"running"`
	Edition string `json:"edition"`
}

// Links is kept in the response shape for older clients. All values are empty
// because this build has no paid upgrade destinations.
type Links struct {
	Licence string `json:"licence"`
	Cloud   string `json:"cloud"`
	Account string `json:"account"`
	Pricing string `json:"pricing"`
}

// Seams.
var (
	seatUsage   = userDomain.SeatUsage
	isManaged   = settingsBusiness.Managed
	whereHosted = settingsBusiness.Hosting
)

// Current is this workspace's plan. A failed member count is an error, never
// a made-up number.
func Current(ctx context.Context) (Plan, error) {
	used, _, err := seatUsage(ctx)
	if err != nil {
		return Plan{}, err
	}
	managed := isManaged()
	running := strings.TrimSpace(helpers.ReleaseVersion)
	controls := make([]Control, 0, len(helpers.CompanyControls))
	for _, f := range helpers.CompanyControls {
		controls = append(controls, Control{Key: f, Included: true})
	}
	return Plan{
		Plan:       KindSource,
		Used:       used,
		Limit:      0,
		FreePlan:   false,
		Locked:     []helpers.PlanFeature{},
		Controls:   controls,
		Release:    Release{Running: running, Edition: helpers.ReleaseLine(running)},
		Managed:    managed,
		Hosting:    whereHosted(),
		UpgradeURL: "",
		Links:      Links{},
	}, nil
}
