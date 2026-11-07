/**
 * Food and ingredient logo set. Logos are stored in object storage under
 * `item-logos/<slug>.svg` and served by the API at `/api/v1/item-logos/<slug>`.
 * Style rules and the generation fallback are in
 * handbook/docs/clients/manova/products/falak/item-logos.md.
 */
import type { Locale } from "./i18n";
import { normalizeSearchText } from "./search-text";

export type ItemLogo = {
  slug: string;
  nameFa: string;
  /** English label, when the logo has one. The bundled set is Persian-only. */
  nameEn?: string;
  /** Extra search terms, for example synonyms a user might type. */
  keywords?: readonly string[];
};

export const ITEM_LOGOS: readonly ItemLogo[] = [
  { slug: "chicken", nameFa: "مرغ" },
  { slug: "beef", nameFa: "گوشت گاو" },
  { slug: "bacon", nameFa: "بیکن" },
  { slug: "fish", nameFa: "ماهی" },
  { slug: "shrimp", nameFa: "میگو" },
  { slug: "egg", nameFa: "تخم‌مرغ" },
  { slug: "cheese", nameFa: "پنیر" },
  { slug: "milk", nameFa: "شیر" },
  { slug: "butter", nameFa: "کره" },
  { slug: "potato", nameFa: "سیب‌زمینی" },
  { slug: "fries", nameFa: "سیب‌زمینی سرخ‌کرده" },
  { slug: "bread", nameFa: "نان" },
  { slug: "burger", nameFa: "همبرگر" },
  { slug: "onion", nameFa: "پیاز" },
  { slug: "garlic", nameFa: "سیر" },
  { slug: "tomato", nameFa: "گوجه‌فرنگی" },
  { slug: "lettuce", nameFa: "کاهو" },
  { slug: "chili", nameFa: "فلفل تند" },
  { slug: "bell-pepper", nameFa: "فلفل دلمه‌ای" },
  { slug: "lemon", nameFa: "لیمو" },
  { slug: "pickle", nameFa: "خیار شور" },
  { slug: "salt", nameFa: "نمک" },
  { slug: "rice", nameFa: "برنج" },
  { slug: "corn", nameFa: "ذرت" },
  { slug: "mushroom", nameFa: "قارچ" },
  { slug: "oil", nameFa: "روغن" },
  { slug: "ice", nameFa: "یخ" },
  { slug: "water", nameFa: "آب" },
  { slug: "sauce", nameFa: "سس" },
  { slug: "fry-box", nameFa: "جعبه سرخ‌کردنی" },
  { slug: "soda", nameFa: "نوشابه" },
  { slug: "meat", nameFa: "گوشت با استخوان" },
  { slug: "sausage", nameFa: "سوسیس" },
  { slug: "squid", nameFa: "کالاماری" },
  { slug: "yogurt", nameFa: "ماست" },
  { slug: "sweet-potato", nameFa: "سیب‌زمینی شیرین" },
  { slug: "herb", nameFa: "سبزی تازه" },
  { slug: "apple", nameFa: "سیب" },
  { slug: "orange", nameFa: "پرتقال" },
  { slug: "banana", nameFa: "موز" },
  { slug: "flatbread", nameFa: "نان تورتیلا" },
  { slug: "flour", nameFa: "آرد" },
  { slug: "beans", nameFa: "حبوبات" },
  { slug: "honey", nameFa: "عسل" },
  { slug: "nuts", nameFa: "آجیل" },
  { slug: "pasta", nameFa: "ماکارونی" },
  { slug: "juice", nameFa: "آب میوه" },
  { slug: "coffee", nameFa: "قهوه" },
  { slug: "tea", nameFa: "چای" },
  { slug: "bag", nameFa: "کیسه" },
  { slug: "box", nameFa: "جعبه" },
  { slug: "roll", nameFa: "رول" },
  { slug: "paper", nameFa: "کاغذ" },
  { slug: "cutlery", nameFa: "قاشق و چنگال" },
  { slug: "label", nameFa: "برچسب" },
  { slug: "gloves", nameFa: "دستکش" },
  { slug: "apron", nameFa: "پیشبند" },
  { slug: "cap", nameFa: "کلاه" },
  { slug: "trash", nameFa: "کیسه زباله" },
  { slug: "soap", nameFa: "صابون" },
  { slug: "sponge", nameFa: "اسفنج" },
  { slug: "spoon", nameFa: "قاشق" },
  { slug: "pan", nameFa: "تابه" },
  { slug: "knife", nameFa: "چاقو" },
  { slug: "thermometer", nameFa: "دماسنج" },
  { slug: "scale", nameFa: "ترازو" },
  { slug: "dish", nameFa: "ظرف غذا" },
  { slug: "basket", nameFa: "سبد" },
  { slug: "tool", nameFa: "ابزار" },
  { slug: "bulb", nameFa: "لامپ" },
  { slug: "gas", nameFa: "گاز" },
  { slug: "shirt", nameFa: "تی‌شرت" },
  { slug: "shoe", nameFa: "کفش" },
  { slug: "pen", nameFa: "خودکار" },
  { slug: "battery", nameFa: "باتری" },
  { slug: "bottle", nameFa: "بطری" },
  { slug: "spice", nameFa: "ادویه" },
  { slug: "sugar", nameFa: "شکر" },
  { slug: "sesame", nameFa: "کنجد" },
];

const LOGO_SLUGS = new Set(ITEM_LOGOS.map((logo) => logo.slug));

/**
 * Search terms for one logo: the active locale's name first, then everything
 * else a user might type. Slugs are split so "bell pepper" finds bell-pepper.
 */
function logoSearchTerms(logo: ItemLogo, locale: Locale): string[] {
  const localized = locale === "en" ? logo.nameEn : logo.nameFa;
  const other = locale === "en" ? logo.nameFa : logo.nameEn;
  return [
    localized ?? "",
    other ?? "",
    logo.slug,
    logo.slug.replaceAll("-", " "),
    ...(logo.keywords ?? []),
  ];
}

/**
 * In-memory filter for the bundled logo set. This is reference data, not
 * business records, so it is filtered on the client instead of the API.
 */
export function filterItemLogos(
  query: string,
  locale: Locale,
  logos: readonly ItemLogo[] = ITEM_LOGOS,
): readonly ItemLogo[] {
  const needle = normalizeSearchText(query);
  if (!needle) return logos;
  return logos.filter((logo) =>
    logoSearchTerms(logo, locale).some((term) =>
      normalizeSearchText(term).includes(needle),
    ),
  );
}

/** API URL of an item's logo, or undefined when the slug is not in the set. */
export function itemLogoSrc(slug: string | null | undefined) {
  if (!slug || !LOGO_SLUGS.has(slug)) return undefined;
  return `/api/v1/item-logos/${slug}`;
}
