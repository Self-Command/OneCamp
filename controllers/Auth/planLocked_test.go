package controllers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/akashc777/OneCamp/helpers"
)

func TestSignInMethodsAreNeverPlanLocked(t *testing.T) {
	old := helpers.SeatLimit
	t.Cleanup(func() { helpers.SeatLimit = old })

	helpers.SeatLimit = "25"
	for _, feature := range helpers.CompanyControls {
		rec := httptest.NewRecorder()
		if planLocked(rec, httptest.NewRequest(http.MethodGet, "/saml/login", nil), feature, true) {
			t.Fatalf("%s was plan-locked", feature)
		}
		if rec.Header().Get("Location") != "" || rec.Body.Len() != 0 {
			t.Fatalf("%s wrote a refusal: %d %s", feature, rec.Code, rec.Body.String())
		}
	}
}
