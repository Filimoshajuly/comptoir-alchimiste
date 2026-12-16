"""Tests sans base de données : seules les règles métier sont vérifiées."""
from comptoir import app, valider


def test_commande_valide():
    assert valider({"potion": "Potion de soin", "ingredient": "bave de crapaud"}) is None


def test_potion_inconnue():
    assert valider({"potion": "Bière", "ingredient": "houblon"}) == "potion inconnue"


def test_ingredient_manquant():
    assert valider({"potion": "Potion de mana"}) == "ingrédient manquant"


def test_sante_sans_base():
    assert app.test_client().get("/sante").status_code == 200
