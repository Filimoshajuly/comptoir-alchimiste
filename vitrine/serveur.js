// La vitrine : la page web du Comptoir, et un client automatique
// qui passe des commandes tout seul pour faire vivre la boutique.
//
// Variables : COMPTOIR_URL (ex. http://comptoir:8000), CLIENT_AUTO (true/false).
const express = require("express");
const pino = require("pino");
const { trace } = require("@opentelemetry/api");
const { POTIONS, INGREDIENTS, commandeAuHasard } = require("./potions");

const journal = pino();
const traceur = trace.getTracer("vitrine");
const COMPTOIR_URL = process.env.COMPTOIR_URL ?? "http://localhost:8000";
const app = express();

app.use(express.json());
app.use(express.static("public"));

app.get("/api/catalogue", (req, res) => res.json({ potions: POTIONS, ingredients: INGREDIENTS }));

// La page n'appelle jamais le comptoir directement : la vitrine relaie.
app.get("/api/commandes", async (req, res) => {
  const reponse = await fetch(`${COMPTOIR_URL}/commandes`);
  res.status(reponse.status).json(await reponse.json());
});

app.post("/api/commandes", async (req, res) => {
  const resultat = await commander(req.body);
  res.status(resultat.statut === "erreur" ? 502 : 200).json(resultat);
});

app.get("/sante", (req, res) => res.send("ok"));

async function commander(commande) {
  try {
    const reponse = await fetch(`${COMPTOIR_URL}/commandes`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(commande),
    });
    const resultat = await reponse.json();
    journal.info({ ...commande, statut: resultat.statut }, "commande transmise au comptoir");
    return resultat;
  } catch (e) {
    journal.error({ erreur: e.message }, "comptoir injoignable");
    return { statut: "erreur" };
  }
}

// Client automatique : une commande toutes les 2 secondes.
// Chaque visite est un span racine : la trace complète part d'ici.
if (process.env.CLIENT_AUTO === "true") {
  setInterval(() => {
    const commande = commandeAuHasard();
    traceur.startActiveSpan("visite d'un aventurier", async (span) => {
      span.setAttribute("aventurier", commande.aventurier);
      await commander(commande);
      span.end();
    });
  }, 2000);
  journal.info("client automatique activé");
}

app.listen(3000, () => journal.info("la vitrine est ouverte sur le port 3000"));
