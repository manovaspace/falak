-- +goose Up
-- Server-side list search. pg_trgm provides trigram similarity and the GIN
-- operator class used by leading-wildcard LIKE; the extension is available on
-- the Manova PostgreSQL host and CREATE ... IF NOT EXISTS keeps this migration
-- idempotent. unaccent is deliberately not installed: both unaccent()
-- overloads are STABLE, so they cannot back an IMMUTABLE indexed expression
-- (the dictionary can be altered at runtime). Latin diacritics are folded with
-- a bounded translate() map below instead.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- fryto_norm is the one normalisation used by search predicates, ranking and
-- the trigram indexes below. In order it:
--   1. maps Arabic letter forms to their Persian equivalents;
--   2. drops ZWNJ, tatweel and Arabic harakat;
--   3. collapses runs of whitespace to one space and trims the ends;
--   4. maps Arabic-Indic and Persian digits to ASCII;
--   5. lowercases Latin and folds common Latin diacritics to ASCII.
-- It is IMMUTABLE so it can appear in an index expression, and STRICT so a
-- NULL column stays NULL instead of crashing. The two translate() argument
-- strings must stay the same length; the mapping is 1:1 by construction.
-- +goose StatementBegin
CREATE FUNCTION fryto_norm(value text) RETURNS text
LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
AS $$
  SELECT translate(
    lower(
      translate(
        btrim(
          regexp_replace(
            translate(
              translate(value, 'يىكۀةأإآؤئ', 'ییکههاااوی'),
              U&'\200C\0640\064B\064C\064D\064E\064F\0650\0651\0652',
              ''
            ),
            '[[:space:]]+', ' ', 'g'
          )
        ),
        '٠١٢٣٤٥٦٧٨٩۰۱۲۳۴۵۶۷۸۹',
        '01234567890123456789'
      )
    ),
    'àáâãäåāăąçćĉċčďđèéêëēĕėęěĝğġģìíîïīĭįıĺļľłñńņňòóôõöøōŏőŕŗřśŝşšţťŧùúûüūŭůűųýÿŷźżž',
    'aaaaaaaaacccccddeeeeeeeeeggggiiiiiiiillllnnnnooooooooorrrsssstttuuuuuuuuuyyyzzz'
  )
$$;
-- +goose StatementEnd

-- Trigram indexes cover every column the list search reads. Queries compare
-- fryto_norm(column) with the same expression so these indexes match.
CREATE INDEX receipts_title_trgm_idx ON receipts USING gin (fryto_norm(title) gin_trgm_ops);
CREATE INDEX receipts_notes_trgm_idx ON receipts USING gin (fryto_norm(notes) gin_trgm_ops);
CREATE INDEX receipts_filename_trgm_idx ON receipts USING gin (fryto_norm(original_filename) gin_trgm_ops);
CREATE INDEX items_name_fa_trgm_idx ON items USING gin (fryto_norm(name_fa) gin_trgm_ops);
CREATE INDEX items_name_en_trgm_idx ON items USING gin (fryto_norm(name_en) gin_trgm_ops);
CREATE INDEX items_sku_trgm_idx ON items USING gin (fryto_norm(sku) gin_trgm_ops);

-- Ranking is shared by the receipts and items list queries:
--   0  the field starts with the normalised query (an exact match is a prefix);
--   1  the field contains the query;
--   2  trigram similarity to the query is greater than 0.3 (a typo still hits).
-- Receipts break ties by purchase_at DESC; items keep their stable SKU/id order.

-- +goose Down
DROP INDEX items_sku_trgm_idx;
DROP INDEX items_name_en_trgm_idx;
DROP INDEX items_name_fa_trgm_idx;
DROP INDEX receipts_filename_trgm_idx;
DROP INDEX receipts_notes_trgm_idx;
DROP INDEX receipts_title_trgm_idx;
DROP FUNCTION fryto_norm(text);
-- pg_trgm is intentionally left installed: it is database-wide, may already
-- have existed before this migration, and dropping it would take unrelated
-- objects with it.
