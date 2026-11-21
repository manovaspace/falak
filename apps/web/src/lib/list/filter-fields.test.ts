import assert from "node:assert/strict";
import { describe, it } from "node:test";
import type { ReactNode } from "react";
import { singleField } from "./filter-fields";

const options = [
  { value: "all", label: "All" },
  { value: "a", label: "A" },
  { value: "b", label: "B" },
];

describe("singleField", () => {
  it("extracts the all option into allLabel and removes it from the choices", () => {
    const field = singleField({
      id: "status",
      label: "Status",
      options,
      value: "a",
      allValue: "all",
      onChange: () => {},
    });
    assert.equal(field.kind, "single");
    if (field.kind !== "single") return;
    assert.equal(field.id, "status");
    assert.equal(field.label, "Status");
    assert.equal(field.allLabel, "All");
    assert.deepEqual(field.options, [
      { value: "a", label: "A" },
      { value: "b", label: "B" },
    ]);
  });

  it("maps the allValue to a null value and back", () => {
    const calls: string[] = [];
    const onChange = (value: string) => calls.push(value);

    const atAll = singleField({
      id: "status",
      label: "Status",
      options,
      value: "all",
      allValue: "all",
      onChange,
    });
    assert.equal(atAll.kind, "single");
    if (atAll.kind !== "single") return;
    assert.equal(atAll.value, null);

    const atA = singleField({
      id: "status",
      label: "Status",
      options,
      value: "a",
      allValue: "all",
      onChange,
    });
    assert.equal(atA.kind, "single");
    if (atA.kind !== "single") return;
    assert.equal(atA.value, "a");

    atA.onValueChange(null);
    atA.onValueChange("b");
    assert.deepEqual(calls, ["all", "b"]);
  });

  it("passes the value through and ignores null when no allValue is given", () => {
    const calls: string[] = [];
    const field = singleField({
      id: "status",
      label: "Status",
      options,
      value: "all",
      onChange: (value) => calls.push(value),
    });
    assert.equal(field.kind, "single");
    if (field.kind !== "single") return;
    assert.equal(field.allLabel, undefined);
    assert.equal(field.value, "all");
    assert.deepEqual(field.options, options);

    field.onValueChange(null);
    assert.deepEqual(calls, []);
    field.onValueChange("b");
    assert.deepEqual(calls, ["b"]);
  });

  it("leaves allLabel undefined when allValue has no matching option", () => {
    const field = singleField({
      id: "status",
      label: "Status",
      options: [
        { value: "a", label: "A" },
        { value: "b", label: "B" },
      ],
      value: "a",
      allValue: "none",
      onChange: () => {},
    });
    assert.equal(field.kind, "single");
    if (field.kind !== "single") return;
    assert.equal(field.allLabel, undefined);
    assert.equal(field.value, "a");
    assert.equal(field.options.length, 2);
  });

  it("treats an empty-string allValue as a real sentinel", () => {
    const field = singleField({
      id: "category",
      label: "Category",
      options: [
        { value: "", label: "All categories" },
        { value: "c1", label: "Cold" },
      ],
      value: "",
      allValue: "",
      onChange: () => {},
    });
    assert.equal(field.kind, "single");
    if (field.kind !== "single") return;
    assert.equal(field.allLabel, "All categories");
    assert.equal(field.value, null);
    assert.deepEqual(field.options, [{ value: "c1", label: "Cold" }]);
  });

  it("passes search, after, status, summary and icon through", () => {
    const search = { placeholder: "Search" };
    const after: ReactNode = "after";
    const status: ReactNode = "status";
    const icon: ReactNode = "icon";
    const field = singleField({
      id: "location",
      label: "Location",
      options,
      value: "a",
      onChange: () => {},
      search,
      after,
      status,
      summary: "Summary",
      icon,
    });
    assert.equal(field.kind, "single");
    if (field.kind !== "single") return;
    assert.equal(field.search, search);
    assert.equal(field.after, after);
    assert.equal(field.status, status);
    assert.equal(field.summary, "Summary");
    assert.equal(field.icon, icon);
  });
});
