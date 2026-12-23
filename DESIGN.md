Design: likert v0.1.0

likert (github.com/mesotron-dev/likert) maps dense text-embedding vectors
onto calibrated 5-point ordinal Likert probability mass functions (PMFs) via
reference-anchor cosine similarity. Semantic Similarity Rating 
(SSR; Maier et al., 2025, arXiv:2510.08338) inspires the design.

Exported types and functions go in v0.1.0.

Scope & Non-Goals

* In Scope: the in-memory float64 cosine similarity vectors, the 5-point ordinal 
Likert calibration, PMF pooling and ordinal Kolmogorov-Smirnov (KS) comparison.
* Non-Goals: text encoding, embedding generation, model calls, prompt
formatting, third party dependencies, cgo and filesystem/network I/O.

likert operates in memory on caller-supplied []float64 vectors and
[5]float64 PMFs. Callers remain responsible for authenticating upstream
embedding the sources and bounding the input slice sizes prior to calling the package.

Calibration Model

Callers supply []float64 embeddings from an external encoder: a finite,
non-zero response vector v and K ≥ 1 anchor sets, each holding five
finite, non-zero reference vectors a_1..a_5 (one per ordinal level 1..5)
sharing a single dimension d ≥ 1.

For each anchor set k and level r in 1..5, raw cosine similarities are
computed and clamped to [-1, 1]:

s_{k,r} = (v · a_{k,r}) / (||v|| ||a_{k,r}||)

Per-set weights subtract the set minimum s_{k,min} = min_j s_{k,j} and add
uniform smoothing epsilon ≥ 0. The resulting per-set PMFs are averaged
across the K sets then power-scaled by post-ensemble temperature
T > 0:

w_{k,r}    = (s_{k,r} - s_{k,min}) + epsilon
p_{k,r}    = w_{k,r} / sum_j w_{k,j}
ensemble_r = (1 / K) * sum_k p_{k,r}
out_r      ∝ ensemble_r^(1 / T)

Alongside the calibrated distribution, ensemble calibration records the global
similarity bounds (MinCosine = min_{k,r} s_{k,r} and
MaxCosine = max_{k,r} s_{k,r}) and the mean per-set cosine range
(MeanSpread = (1 / K) * sum_k (s_{k,max} - s_{k,min}), where
s_{k,max} = max_j s_{k,j}).

Relationship to Maier et al. (Eq. 7–9)

* Baseline Conformance: At Epsilon = 0 and Temperature = 1,
calibration matches Eq. 7–9 of Maier et al. within floating-point rounding
on non-tie inputs, except an all-tie set (sum_j w_{k,j} = 0) returns
ErrZeroSpread rather than NaN.
* Uniform Smoothing (Epsilon > 0): Uniform smoothing across all five
bins replaces Eq. 8’s argmin-only Kronecker delta term, which can invert
ordinal ranks when two low similarities lie within epsilon of each other.
* Post-Ensemble Temperature: Temperature scaling runs after the K-set
ensemble average, corresponding to the reference implementation's 'mean' mode.
Evaluating (ensemble_r / max_j ensemble_j)^(1 / T) in log space bounds
non-zero ratios in (0, 1] so finite T > 0 avoids 0/0 underflow and
Inf/Inf overflow.
* Zero Semantics: Zero-probability bins (p_r = 0) are valid PMF
values. In Options{} and DefaultOptions(), zero Temperature selects
1.0 whereas standalone PMF.Scale rejects 0 with ErrInvalidOptions.

Anchor-Set Preconditions & Ordinal Comparison

* Construction-Time & JSON Validation: Anchor sets are validated and
L2-normalized once at construction (NewAnchorSet). A valid set satisfies
bilateral endpoint ordering—Cosine(a_1, a_5) < Cosine(a_4, a_5) and
Cosine(a_1, a_5) < Cosine(a_1, a_2)—without constraining interior
anchors. MarshalJSON encodes a validated set as
{"id": ..., "unit_vectors": ...} and returns ErrInvalidAnchorSet on a
zero-value AnchorSet; UnmarshalJSON passes decoded vectors through
NewAnchorSet, returning an error without modifying the receiver if JSON
parsing or anchor validation fails.
* Ordinal KS Metrics: KSDistance and KSSimilarity compare two valid
PMFs over the four cumulative cutpoints
(max_{r=1..4} |F_a(r) - F_b(r)| and 1 - KSDistance), following Eq. 3 of
Maier et al. They are optional comparison helpers, not inputs to
calibration and you should not assume equal spacing between the ordinal levels.

v0.1.0 API

* Bins, PMF — scale cardinality constant (5) and [5]float64
distribution over levels 1..5 with Mean, Variance, Validate,
Scale, and String.
* AnchorSet — five L2-normalized reference vectors constructed via
NewAnchorSet, with ID, Dim, UnitVectors, Cosines, MarshalJSON,
and re-validating UnmarshalJSON.
* Options, DefaultOptions, Result — calibration parameters
(Epsilon: 0, Temperature: 1.0 default) and ensemble output bundling Dist
(PMF), Mean, Variance, MeanSpread (mean per-set cosine range
max - min), MinCosine, and MaxCosine.
* Calibrate — projects a response vector across K >= 1 anchor sets
into a calibrated Result.
* Cosine, FromCosines, CalibrateCosines — lower-level primitives for
callers that precompute similarities and sweep (Epsilon, Temperature).
* Aggregate (equal weighted pooling of valid PMFs across evaluators).
* KSDistance, KSSimilarity — 4-cutpoint ordinal Kolmogorov-Smirnov
distance and similarity in [0,1]
* Sentinel Errors — ErrDimensionMismatch, ErrNonFinite, ErrZeroNorm,
ErrPolarityInversion, ErrInvalidAnchorSet, ErrEmptySets,
ErrInvalidOptions, ErrInvalidCosine, ErrZeroSpread, ErrEmptyPMFs,
and ErrInvalidPMF.

Defect Boundaries

Once v0.1.0 ships, security-relevant defects include:

* A panic (for example, an out-of-bounds index or zero-value AnchorSet
dereference) on malformed or mismatched input where an error return is
documented.
* A NaN, Inf, negative, or unnormalized PMF reaching the caller as a
result instead of an error, which could allow a downstream threshold check
to pass silently.

Two behaviors are intentional and are not defects: an all-tie anchor set at
Epsilon = 0 returns ErrZeroSpread, and PMF.Scale rejects a zero
temperature with ErrInvalidOptions.
