const test = require("node:test");
const assert = require("node:assert");
const { POTIONS, INGREDIENTS, commandeAuHasard } = require("../potions");

test("une commande au hasard vient du catalogue", () => {
  const c = commandeAuHasard();
  assert.ok(POTIONS.includes(c.potion));
  assert.ok(INGREDIENTS.includes(c.ingredient));
  assert.ok(c.aventurier);
});
