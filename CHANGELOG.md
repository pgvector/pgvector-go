## 0.5.0 (unreleased)

- Improved validation for `SparseVector`
- Improved validation for `Parse` methods
- Changed `NewSparseVectorFromMap` to return error
- Fixed possible partial updates with `Parse`, `DecodeBinary`, and `UnmarshalJSON` methods
- Dropped support for Go < 1.26

## 0.4.1 (2026-07-29)

- Fixed possible panics with `Parse` and `DecodeBinary` methods

## 0.4.0 (2026-05-18)

- Changed `ent` and `pgx` packages to modules
- Dropped support for Go < 1.25

## 0.3.0 (2025-03-11)

- Added distance functions for Ent
- Added support for binary format for `HalfVector` and pgx
- Dropped support for Go < 1.23

## 0.2.3 (2025-01-15)

- Added support for Postgres arrays for pgx

## 0.2.2 (2024-08-10)

- Added support for `CopyFrom` with `string` values

## 0.2.1 (2024-07-23)

- Added `pgx` package
- Added `EncodeBinary` and `DecodeBinary` methods to `Vector`
- Added `EncodeBinary` and `DecodeBinary` methods to `SparseVector`

## 0.2.0 (2024-06-25)

- Added support for `halfvec` and `sparsevec` types
- Added support for JSON serialization
- Improved performance of serialization
- Dropped support for Go < 1.21

## 0.1.1 (2023-04-20)

- Fixed `Scan` for pgx

## 0.1.0 (2023-03-13)

- First release
