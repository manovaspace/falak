import { toLatinNumerals } from "../shared/numerals";

// Mirrors the SQL search_norm() normalisation used by server-side search so a
// query typed on the client finds the same rows it would on the API. It maps
// Arabic letter forms to Persian, drops ZWNJ/tatweel/harakat, collapses
// whitespace, folds Persian and Arabic digits to ASCII, lowercases Latin and
// removes Latin diacritics.
const ARABIC_FORMS: Record<string, string> = {
  ي: "ی",
  ى: "ی",
  ك: "ک",
  ۀ: "ه",
  ة: "ه",
  أ: "ا",
  إ: "ا",
  آ: "ا",
  ؤ: "و",
  ئ: "ی",
};
const ARABIC_FORMS_PATTERN = /[يىكۀةأإآؤئ]/g;
// ZWNJ, tatweel and Arabic harakat carry no searchable meaning.
const IGNORED_MARKS = /[\u200C\u0640\u064B-\u0652]/g;
const LATIN_DIACRITICS = /[\u0300-\u036f]/g;

export function normalizeSearchText(value: string): string {
  return toLatinNumerals(value)
    .replace(ARABIC_FORMS_PATTERN, (char) => ARABIC_FORMS[char] ?? char)
    .replace(IGNORED_MARKS, "")
    .replace(/\s+/g, " ")
    .trim()
    .toLowerCase()
    .normalize("NFD")
    .replace(LATIN_DIACRITICS, "");
}
