import { describe, expect, it } from "vitest";
import { dictionaries } from "./i18n";

describe("i18n catalogs", () => {
  it("has the same keys in every locale", () => {
    const locales = Object.keys(dictionaries) as (keyof typeof dictionaries)[];
    const base = Object.keys(dictionaries.en).sort();
    for (const locale of locales) {
      expect(Object.keys(dictionaries[locale]).sort()).toEqual(base);
    }
  });

  it("has no empty translations", () => {
    for (const table of Object.values(dictionaries)) {
      for (const [key, value] of Object.entries(table)) {
        expect(value.trim(), key).not.toBe("");
      }
    }
  });
});
