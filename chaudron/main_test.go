package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Une commande sans potion doit être refusée.
func TestCommandeIllisible(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/brasser", strings.NewReader(`{}`))
	rep := httptest.NewRecorder()
	brasser(rep, req)
	if rep.Code != http.StatusBadRequest {
		t.Fatalf("attendu 400, obtenu %d", rep.Code)
	}
}

// Tous les ingrédients proposés par la vitrine ont un temps de cuisson.
func TestIngredientsConnus(t *testing.T) {
	for _, i := range []string{"racine de mandragore", "plume de phénix", "bave de crapaud", "poussière de fée", "écaille de dragon"} {
		if _, ok := tempsDeCuisson[i]; !ok {
			t.Errorf("ingrédient inconnu : %s", i)
		}
	}
}
