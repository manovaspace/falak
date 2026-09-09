import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  buildCategoryTree,
  buildLocationTree,
  computePath,
  findNode,
  flattenTree,
  getAncestors,
  getDescendantIds,
} from "./trees";
import type { Category, Location } from "./types";

describe("trees", () => {
  it("computes materialized paths correctly", () => {
    assert.equal(computePath(null, "loc-kitchen"), "/loc-kitchen");
    assert.equal(computePath(null, "/loc-kitchen"), "/loc-kitchen");
    assert.equal(
      computePath("loc-kitchen", "loc-cooler"),
      "/loc-kitchen/loc-cooler",
    );
    assert.equal(
      computePath("loc-cooler", "shelf-1", "/loc-kitchen/loc-cooler"),
      "/loc-kitchen/loc-cooler/shelf-1",
    );
    assert.equal(
      computePath("loc-cooler", "/shelf-1", "/loc-kitchen/loc-cooler/"),
      "/loc-kitchen/loc-cooler/shelf-1",
    );
  });

  it("builds location tree and looks up descendants/ancestors", () => {
    const locations: Location[] = [
      {
        id: "loc-kitchen",
        name: "Main Kitchen",
        parentId: null,
        path: "/loc-kitchen",
        depth: 0,
        isFacility: true,
        storageCapability: "ambient",
        zoneSlug: "inventory_storage",
        classSlug: "non_perishable",
        active: true,
      },
      {
        id: "loc-walk-in",
        name: "Walk-in Cooler",
        parentId: "loc-kitchen",
        path: "/loc-kitchen/loc-walk-in",
        depth: 1,
        isFacility: false,
        storageCapability: "fridge",
        zoneSlug: "inventory_storage",
        classSlug: "perishable",
        active: true,
      },
      {
        id: "loc-shelf-a",
        name: "Shelf A",
        parentId: "loc-walk-in",
        path: "/loc-kitchen/loc-walk-in/loc-shelf-a",
        depth: 2,
        isFacility: false,
        storageCapability: "fridge",
        zoneSlug: "inventory_storage",
        classSlug: "perishable",
        active: true,
      },
      {
        id: "loc-shelf-b",
        name: "Shelf B",
        parentId: "loc-walk-in",
        path: "/loc-kitchen/loc-walk-in/loc-shelf-b",
        depth: 2,
        isFacility: false,
        storageCapability: "fridge",
        zoneSlug: "inventory_storage",
        classSlug: "perishable",
        active: true,
      },
      {
        id: "loc-dry",
        name: "Dry Storage",
        parentId: null,
        path: "/loc-dry",
        depth: 0,
        isFacility: true,
        storageCapability: "ambient",
        zoneSlug: "inventory_storage",
        classSlug: "non_perishable",
        active: true,
      },
    ];

    const tree = buildLocationTree(locations);
    assert.equal(tree.length, 2);
    assert.equal(tree[0]?.id, "loc-kitchen");
    assert.equal(tree[0]?.children.length, 1);
    assert.equal(tree[0]?.children[0]?.id, "loc-walk-in");
    assert.equal(tree[0]?.children[0]?.children.length, 2);

    const kitchenDescendants = getDescendantIds(locations, "loc-kitchen");
    assert.deepEqual(kitchenDescendants.sort(), [
      "loc-shelf-a",
      "loc-shelf-b",
      "loc-walk-in",
    ]);

    const walkInDescendants = getDescendantIds(locations, "loc-walk-in");
    assert.deepEqual(walkInDescendants.sort(), ["loc-shelf-a", "loc-shelf-b"]);

    const shelfAncestors = getAncestors(locations, "loc-shelf-a");
    assert.equal(shelfAncestors.length, 2);
    assert.equal(shelfAncestors[0]?.id, "loc-kitchen");
    assert.equal(shelfAncestors[1]?.id, "loc-walk-in");

    const found = findNode(tree, "loc-shelf-b");
    assert.equal(found?.id, "loc-shelf-b");
    assert.equal(flattenTree(tree).length, 5);
  });

  it("builds category tree and computes breadcrumbs", () => {
    const categories: Category[] = [
      {
        id: "cat-food",
        name: "Food",
        parentId: null,
        path: "/cat-food",
        depth: 0,
        active: true,
      },
      {
        id: "cat-protein",
        name: "Protein",
        parentId: "cat-food",
        path: "/cat-food/cat-protein",
        depth: 1,
        active: true,
      },
      {
        id: "cat-chicken",
        name: "Chicken",
        parentId: "cat-protein",
        path: "/cat-food/cat-protein/cat-chicken",
        depth: 2,
        active: true,
      },
    ];

    const tree = buildCategoryTree(categories);
    assert.equal(tree.length, 1);
    assert.equal(tree[0]?.children[0]?.children[0]?.id, "cat-chicken");

    const breadcrumbs = getAncestors(categories, "cat-chicken");
    assert.deepEqual(
      breadcrumbs.map((c) => c.id),
      ["cat-food", "cat-protein"],
    );
  });
});
