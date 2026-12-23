# likert

Maps dense text-embedding vectors onto calibrated 5-point ordinal Likert
probability mass functions via reference-anchor cosine similarity.

**Status: pre-alpha (`v0.0.1`).** No exported functions are available yet. The
`v0.1.0` API and calibration model are specified in [DESIGN.md](DESIGN.md).

Inspired by Semantic Similarity Rating (SSR; Maier et al., 2025,
[arXiv:2510.08338](https://arxiv.org/abs/2510.08338)).

Uses only the Go standard library. No cgo, no third-party dependencies,
no filesystem or network I/O.

Licensed under Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
