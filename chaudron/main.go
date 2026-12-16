// Le chaudron : brasse les potions commandées au comptoir.
//
// Il est volontairement capricieux : le brassage prend un temps variable
// et le chaudron explose de temps en temps (erreur 500).
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// Commande reçue du comptoir.
type Commande struct {
	Potion     string `json:"potion"`
	Ingredient string `json:"ingredient"`
}

// Temps de cuisson supplémentaire selon l'ingrédient.
var tempsDeCuisson = map[string]time.Duration{
	"racine de mandragore": 150 * time.Millisecond,
	"plume de phénix":      80 * time.Millisecond,
	"bave de crapaud":      40 * time.Millisecond,
	"poussière de fée":     20 * time.Millisecond,
	"écaille de dragon":    3 * time.Second,
}

// Probabilité qu'un brassage tourne mal.
const probabiliteExplosion = 0.07

var (
	traceur       = otel.Tracer("chaudron")
	mesureur      = otel.Meter("chaudron")
	brassees      metric.Int64Counter
	explosions    metric.Int64Counter
	dureeBrassage metric.Float64Histogram
)

func main() {
	ctx := context.Background()

	// Branche traces, métriques et logs sur OpenTelemetry (voir telemetrie.go).
	arreter, err := demarrerTelemetrie(ctx)
	if err != nil {
		slog.Error("télémétrie impossible à démarrer", "erreur", err)
		os.Exit(1)
	}
	defer arreter(ctx)

	brassees, _ = mesureur.Int64Counter("chaudron.potions.brassees",
		metric.WithDescription("Nombre de potions réussies"))
	explosions, _ = mesureur.Int64Counter("chaudron.explosions",
		metric.WithDescription("Nombre de chaudrons qui ont explosé"))
	dureeBrassage, _ = mesureur.Float64Histogram("chaudron.brassage.duree",
		metric.WithUnit("s"), metric.WithDescription("Durée d'un brassage"),
		// Bornes en secondes : celles par défaut sont prévues pour des millisecondes.
		metric.WithExplicitBucketBoundaries(0.1, 0.25, 0.5, 0.75, 1, 2, 3, 4, 5))

	mux := http.NewServeMux()
	mux.HandleFunc("POST /brasser", brasser)
	mux.HandleFunc("GET /sante", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok"))
	})

	// otelhttp crée automatiquement un span par requête reçue.
	gestionnaire := otelhttp.NewHandler(mux, "chaudron")
	slog.Info("le chaudron chauffe sur le port 8080")
	if err := http.ListenAndServe(":8080", gestionnaire); err != nil {
		slog.Error("arrêt du chaudron", "erreur", err)
	}
}

func brasser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var c Commande
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.Potion == "" {
		http.Error(w, "commande illisible", http.StatusBadRequest)
		return
	}

	// Un span à nous, enrichi d'attributs métier, pour le retrouver dans Tempo.
	ctx, span := traceur.Start(ctx, "brassage",
		trace.WithAttributes(
			attribute.String("potion.nom", c.Potion),
			attribute.String("potion.ingredient", c.Ingredient),
		))
	defer span.End()

	debut := time.Now()
	time.Sleep(time.Duration(100+rand.IntN(400))*time.Millisecond + tempsDeCuisson[c.Ingredient])
	attributs := metric.WithAttributes(attribute.String("ingredient", c.Ingredient))
	dureeBrassage.Record(ctx, time.Since(debut).Seconds(), attributs)

	if rand.Float64() < probabiliteExplosion {
		explosions.Add(ctx, 1, attributs)
		span.SetStatus(codes.Error, "explosion")
		slog.ErrorContext(ctx, "💥 le chaudron a explosé", "potion", c.Potion, "ingredient", c.Ingredient)
		http.Error(w, "le chaudron a explosé", http.StatusInternalServerError)
		return
	}

	brassees.Add(ctx, 1, attributs)
	slog.InfoContext(ctx, "potion prête", "potion", c.Potion, "ingredient", c.Ingredient)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"statut": "prete"})
}
