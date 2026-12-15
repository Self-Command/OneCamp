package helpers

// PlanFeature names a company control reported by the plan endpoints.
type PlanFeature string

const (
	FeatureSSO         PlanFeature = "sso"
	FeatureLDAP        PlanFeature = "ldap"
	FeatureSCIM        PlanFeature = "scim"
	FeatureAuditExport PlanFeature = "audit_export"
)

// CompanyControls lists every company control in display order.
var CompanyControls = []PlanFeature{FeatureSSO, FeatureLDAP, FeatureSCIM, FeatureAuditExport}

// OnFreePlan is always false in this self-hosted build: commercial plan gates
// have been removed and every workspace has all company controls.
func OnFreePlan() bool { return false }

// PlanAllows is retained for callers that ask about a named control. Every
// control is available without a commercial plan check.
func PlanAllows(PlanFeature) bool { return true }

// LockedFeatures is always empty. It is never nil so JSON renders [].
func LockedFeatures() []PlanFeature { return []PlanFeature{} }
