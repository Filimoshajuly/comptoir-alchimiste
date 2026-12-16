"""Le comptoir : prend les commandes de potions et les fait brasser.

Chaque commande est enregistrée dans Postgres, envoyée au chaudron,
puis mise à jour selon le résultat (prête ou explosée).

Connexion à Postgres : variables standard PGHOST, PGUSER, PGPASSWORD, PGDATABASE.
Adresse du chaudron   : variable CHAUDRON_URL (ex. http://chaudron:8080).

La télémétrie est ajoutée sans toucher au code, par `opentelemetry-instrument`
(voir README) ; on ajoute seulement une métrique métier.
"""
import logging
import os

import psycopg
import requests
from flask import Flask, jsonify, request
from opentelemetry import metrics

POTIONS = ["Potion de soin", "Élixir de force", "Philtre d'invisibilité", "Potion de mana"]

app = Flask(__name__)
journal = logging.getLogger("comptoir")
logging.basicConfig(level=logging.INFO, format="%(asctime)s %(levelname)s %(message)s")

commandees = metrics.get_meter("comptoir").create_counter(
    "comptoir.potions.commandees", description="Nombre de potions commandées"
)


def connexion():
    # Chaîne vide : psycopg lit les variables PG* de l'environnement.
    return psycopg.connect("", connect_timeout=3)


def initialiser_base():
    with connexion() as cnx:
        cnx.execute(
            """CREATE TABLE IF NOT EXISTS commandes (
                   id SERIAL PRIMARY KEY,
                   potion TEXT NOT NULL,
                   ingredient TEXT NOT NULL,
                   statut TEXT NOT NULL,
                   cree_le TIMESTAMPTZ DEFAULT now())"""
        )


def valider(commande):
    """Renvoie un message d'erreur, ou None si la commande est correcte."""
    if not isinstance(commande, dict):
        return "commande illisible"
    if commande.get("potion") not in POTIONS:
        return "potion inconnue"
    if not commande.get("ingredient"):
        return "ingrédient manquant"
    return None


@app.post("/commandes")
def commander():
    commande = request.get_json(silent=True)
    erreur = valider(commande)
    if erreur:
        return jsonify(erreur=erreur), 400

    potion, ingredient = commande["potion"], commande["ingredient"]
    commandees.add(1, {"potion": potion})

    with connexion() as cnx:
        (numero,) = cnx.execute(
            "INSERT INTO commandes (potion, ingredient, statut) VALUES (%s, %s, 'en_cours') RETURNING id",
            (potion, ingredient),
        ).fetchone()
    journal.info("commande n°%s : %s (ingrédient : %s)", numero, potion, ingredient)

    try:
        reponse = requests.post(
            f"{os.environ['CHAUDRON_URL']}/brasser",
            json={"potion": potion, "ingredient": ingredient},
            timeout=10,
        )
        statut = "prete" if reponse.ok else "explosee"
    except requests.RequestException as e:
        journal.error("chaudron injoignable : %s", e)
        statut = "explosee"

    if statut == "explosee":
        journal.warning("commande n°%s perdue dans une explosion", numero)

    with connexion() as cnx:
        cnx.execute("UPDATE commandes SET statut = %s WHERE id = %s", (statut, numero))
    return jsonify(id=numero, potion=potion, ingredient=ingredient, statut=statut)


@app.get("/commandes")
def dernieres_commandes():
    with connexion() as cnx:
        lignes = cnx.execute(
            "SELECT id, potion, ingredient, statut FROM commandes ORDER BY id DESC LIMIT 15"
        ).fetchall()
    return jsonify([dict(zip(["id", "potion", "ingredient", "statut"], l)) for l in lignes])


@app.get("/sante")
def sante():
    """Le processus répond : ne touche pas à la base."""
    return "ok"


@app.get("/pret")
def pret():
    """Le comptoir peut servir : la base répond."""
    try:
        with connexion() as cnx:
            cnx.execute("SELECT 1")
        return "ok"
    except psycopg.Error:
        return "base injoignable", 503


if os.environ.get("PGHOST"):
    initialiser_base()
