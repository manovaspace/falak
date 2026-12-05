// Package imports stages external data as import batches of lines that a person
// reviews (money design section 20, manovaspace/falak#832). A source adapter
// hands in a batch with each line's external id. Lines are stored once per
// (organization, source, external id), so importing the same data twice creates
// nothing new. A reviewer accepts a line as a draft, matches it to an existing
// record or skips it. Accepting never posts money. The module has no adapter yet.
package imports
