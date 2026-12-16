// Le catalogue : partagé par la page et par le client automatique.
const POTIONS = ["Potion de soin", "Élixir de force", "Philtre d'invisibilité", "Potion de mana"];
const INGREDIENTS = [
  "racine de mandragore",
  "plume de phénix",
  "bave de crapaud",
  "poussière de fée",
  "écaille de dragon",
];
const AVENTURIERS = ["Gaëlle la barde", "Bruno le nain", "Ysolde l'elfe", "Mérovée le paladin", "Zoé la voleuse"];

const auHasard = (liste) => liste[Math.floor(Math.random() * liste.length)];

function commandeAuHasard() {
  return { aventurier: auHasard(AVENTURIERS), potion: auHasard(POTIONS), ingredient: auHasard(INGREDIENTS) };
}

module.exports = { POTIONS, INGREDIENTS, commandeAuHasard };
