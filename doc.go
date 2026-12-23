// Package likert maps dense text-embedding vectors onto calibrated 5-point
// ordinal Likert probability mass functions (PMFs) via reference-anchor
// cosine similarity.
//
// The approach is inspired by Semantic Similarity Rating (SSR; Maier et al.,
// 2025, arXiv:2510.08338). Callers supply float64 embeddings from an external
// encoder together with one or more anchor sets of five reference statements.
// The package does not encode text or call a model.
//
// This package is in pre-alpha: no exported functions are available yet.
// See DESIGN.md in the repository for the calibration model and v0.1.0 contract.
package likert
