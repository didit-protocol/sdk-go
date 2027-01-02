# Changelog

## [1.102.0](https://github.com/didit-protocol/sdk-go/compare/v1.101.0...v1.102.0) (2027-01-02)


### Features

* **spec:** sync API spec 2027-01-02 ([af75f74](https://github.com/didit-protocol/sdk-go/commit/af75f747fb21cc1016278b46e7099ae51a3bf171))


### API changes that can break typed code

* **spec:** `POST /v3/phone/risk/` request body `tier`: enum value "social" removed ([af75f74](https://github.com/didit-protocol/sdk-go/commit/af75f747fb21cc1016278b46e7099ae51a3bf171))

## [1.101.0](https://github.com/didit-protocol/sdk-go/compare/v1.100.0...v1.101.0) (2027-01-02)


### Features

* **spec:** sync API spec 2027-01-02 ([32b8c2b](https://github.com/didit-protocol/sdk-go/commit/32b8c2b56c31984e78eba366ccec16a68c1d30ae))


### API changes that can break typed code

* **spec:** `GET /v3/session/{sessionId}/decision/` response `id_verifications[].personal_number`: can now be null ([32b8c2b](https://github.com/didit-protocol/sdk-go/commit/32b8c2b56c31984e78eba366ccec16a68c1d30ae))
* **spec:** `POST /v3/session/import-shared/` response `id_verifications[].personal_number`: can now be null ([32b8c2b](https://github.com/didit-protocol/sdk-go/commit/32b8c2b56c31984e78eba366ccec16a68c1d30ae))

## [1.100.0](https://github.com/didit-protocol/sdk-go/compare/v1.99.0...v1.100.0) (2026-12-31)


### Features

* **spec:** sync API spec 2026-12-31 ([55d5591](https://github.com/didit-protocol/sdk-go/commit/55d559165c6119922691bf39a404297f0ca71e48))

## [1.99.0](https://github.com/didit-protocol/sdk-go/compare/v1.98.0...v1.99.0) (2026-12-31)


### Features

* **spec:** sync API spec 2026-12-31 ([fd099db](https://github.com/didit-protocol/sdk-go/commit/fd099db3bfd068c990be5dab5a0035ee907a9b47))

## [1.98.0](https://github.com/didit-protocol/sdk-go/compare/v1.97.0...v1.98.0) (2026-12-30)


### Features

* **spec:** sync API spec 2026-12-30 ([bbb25c7](https://github.com/didit-protocol/sdk-go/commit/bbb25c7d19cf88a2e7dcd58ca865358794cd206b))

## [1.97.0](https://github.com/didit-protocol/sdk-go/compare/v1.96.0...v1.97.0) (2026-12-30)


### Features

* **spec:** sync API spec 2026-12-30 ([3e95e07](https://github.com/didit-protocol/sdk-go/commit/3e95e07ca610d7c150e9a582cd1723f4c28f1908))

## [1.96.0](https://github.com/didit-protocol/sdk-go/compare/v1.95.0...v1.96.0) (2026-12-26)


### Features

* **spec:** sync API spec 2026-12-26 ([caa8e90](https://github.com/didit-protocol/sdk-go/commit/caa8e909a5f467fdeaea29e99d7106dd447b7648))

## [1.95.0](https://github.com/didit-protocol/sdk-go/compare/v1.94.0...v1.95.0) (2026-12-26)


### Features

* **webhooks:** type the wallet.alert.triggered event ([c782e01](https://github.com/didit-protocol/sdk-go/commit/c782e016c766dfcf67ac88488014b13a542b9366))

## [1.94.0](https://github.com/didit-protocol/sdk-go/compare/v1.93.2...v1.94.0) (2026-12-26)


### Features

* **spec:** sync API spec 2026-12-26 ([7408925](https://github.com/didit-protocol/sdk-go/commit/740892570cc783b1e8007d3fe8241bbf12cdf608))

## [1.93.2](https://github.com/didit-protocol/sdk-go/compare/v1.93.1...v1.93.2) (2026-12-26)


### Performance Improvements

* **pagination:** avoid quadratic cycle scans in PageIterator ([#346](https://github.com/didit-protocol/sdk-go/issues/346)) ([b00e5d8](https://github.com/didit-protocol/sdk-go/commit/b00e5d84a2c318242bbbf8d90e6a42de37d356a3))

## [1.93.1](https://github.com/didit-protocol/sdk-go/compare/v1.93.0...v1.93.1) (2026-12-26)


### Bug Fixes

* **apijson:** validate quoted floats and exact integer coercion ([#347](https://github.com/didit-protocol/sdk-go/issues/347)) ([c490d0b](https://github.com/didit-protocol/sdk-go/commit/c490d0b72e8a9b7d2055493bdbde62d3035af58d))

## [1.93.0](https://github.com/didit-protocol/sdk-go/compare/v1.92.0...v1.93.0) (2026-12-26)


### Features

* **spec:** sync API spec 2026-12-26 ([1f65967](https://github.com/didit-protocol/sdk-go/commit/1f659679d3904d151c87b820ba784280b76032ae))

## [1.92.0](https://github.com/didit-protocol/sdk-go/compare/v1.91.0...v1.92.0) (2026-12-26)


### Features

* **spec:** sync API spec 2026-12-25 ([e2a12ce](https://github.com/didit-protocol/sdk-go/commit/e2a12ce1aeecb57f0875ac03e23cb6a581d398c1))
* **spec:** sync API spec 2026-12-26 ([6f15bfa](https://github.com/didit-protocol/sdk-go/commit/6f15bfaedfe387b348f07ed62c415f211d82d961))


### API changes that can break typed code

* **spec:** `POST /v3/poa/` response `poa.poa_parsed_address.formatted_address`: removed ([6f15bfa](https://github.com/didit-protocol/sdk-go/commit/6f15bfaedfe387b348f07ed62c415f211d82d961))
* **spec:** `POST /v3/poa/` response `poa.poa_parsed_address.raw_results`: removed ([6f15bfa](https://github.com/didit-protocol/sdk-go/commit/6f15bfaedfe387b348f07ed62c415f211d82d961))

## [1.91.0](https://github.com/didit-protocol/sdk-go/compare/v1.90.0...v1.91.0) (2026-12-25)


### Features

* **spec:** sync API spec 2026-12-25 ([2266704](https://github.com/didit-protocol/sdk-go/commit/2266704c571f88d8f890ec665eddb73089b7310b))

## [1.90.0](https://github.com/didit-protocol/sdk-go/compare/v1.89.0...v1.90.0) (2026-12-24)


### Features

* **spec:** sync API spec 2026-12-24 ([7347f02](https://github.com/didit-protocol/sdk-go/commit/7347f026fc2a5afdb36f95b1d2f6ea7c6e9190ec))

## [1.89.0](https://github.com/didit-protocol/sdk-go/compare/v1.88.0...v1.89.0) (2026-12-24)


### Features

* **spec:** sync API spec 2026-12-24 ([9aea480](https://github.com/didit-protocol/sdk-go/commit/9aea4800b5a02842c5e00dda520d559fd0cd4ed8))

## [1.88.0](https://github.com/didit-protocol/sdk-go/compare/v1.87.0...v1.88.0) (2026-12-24)


### Features

* **spec:** sync API spec 2026-12-24 ([67f3d49](https://github.com/didit-protocol/sdk-go/commit/67f3d493163474aff47789d447e40ea209c35a53))

## [1.87.0](https://github.com/didit-protocol/sdk-go/compare/v1.86.0...v1.87.0) (2026-12-24)


### Features

* **spec:** sync API spec 2026-12-24 ([d850551](https://github.com/didit-protocol/sdk-go/commit/d850551682db61d85ead507119964bff6ac4a27e))

## [1.86.0](https://github.com/didit-protocol/sdk-go/compare/v1.85.0...v1.86.0) (2026-12-24)


### Features

* **spec:** sync API spec 2026-12-24 ([98cbde1](https://github.com/didit-protocol/sdk-go/commit/98cbde1505a378568b17c1acf0e20446681800af))


### API changes that can break typed code

* **spec:** `GET /v3/session/{sessionId}/decision/` response `signatures[].documents[].fields[].value_unavailable_reason`: enum value "source_empty" removed ([98cbde1](https://github.com/didit-protocol/sdk-go/commit/98cbde1505a378568b17c1acf0e20446681800af))
* **spec:** `POST /v3/session/{sessionId}/signatures/{nodeId}/signers/{signerId}/resend/` response `signatures[].documents[].fields[].value_unavailable_reason`: enum value "source_empty" removed ([98cbde1](https://github.com/didit-protocol/sdk-go/commit/98cbde1505a378568b17c1acf0e20446681800af))
* **spec:** `POST /v3/session/{sessionId}/signatures/{nodeId}/validate/` response `signatures[].documents[].fields[].value_unavailable_reason`: enum value "source_empty" removed ([98cbde1](https://github.com/didit-protocol/sdk-go/commit/98cbde1505a378568b17c1acf0e20446681800af))
* **spec:** `POST /v3/session/{sessionId}/signatures/{nodeId}/void/` response `signatures[].documents[].fields[].value_unavailable_reason`: enum value "source_empty" removed ([98cbde1](https://github.com/didit-protocol/sdk-go/commit/98cbde1505a378568b17c1acf0e20446681800af))
* **spec:** `POST /v3/session/import-shared/` response `signatures[].documents[].fields[].value_unavailable_reason`: enum value "source_empty" removed ([98cbde1](https://github.com/didit-protocol/sdk-go/commit/98cbde1505a378568b17c1acf0e20446681800af))

## [1.85.0](https://github.com/didit-protocol/sdk-go/compare/v1.84.0...v1.85.0) (2026-12-23)


### Features

* **spec:** sync API spec 2026-12-23 ([190f10a](https://github.com/didit-protocol/sdk-go/commit/190f10ac487311edb7c3a2371131b050f495c6ee))

## [1.84.0](https://github.com/didit-protocol/sdk-go/compare/v1.83.0...v1.84.0) (2026-12-23)


### Features

* **spec:** sync API spec 2026-12-23 ([b3b3890](https://github.com/didit-protocol/sdk-go/commit/b3b389078dfed1a8afe7b6abfbba7361c6e74a19))


### API changes that can break typed code

* **spec:** `POST /v3/id-verification/` response `id_verification.barcodes[].data_raw`: removed ([b3b3890](https://github.com/didit-protocol/sdk-go/commit/b3b389078dfed1a8afe7b6abfbba7361c6e74a19))

## [1.83.0](https://github.com/didit-protocol/sdk-go/compare/v1.82.0...v1.83.0) (2026-12-23)


### Features

* **spec:** sync API spec 2026-12-23 ([1542225](https://github.com/didit-protocol/sdk-go/commit/154222533b0ece03112cfc6f1cc6546197a84df9))

## [1.82.0](https://github.com/didit-protocol/sdk-go/compare/v1.81.0...v1.82.0) (2026-12-22)


### Features

* **spec:** sync API spec 2026-12-22 ([c65c736](https://github.com/didit-protocol/sdk-go/commit/c65c736f3c56b933a1d01fed520bbbb3b971b175))

## [1.81.0](https://github.com/didit-protocol/sdk-go/compare/v1.80.0...v1.81.0) (2026-12-22)


### Features

* **spec:** sync API spec 2026-12-22 ([9dae067](https://github.com/didit-protocol/sdk-go/commit/9dae067352fd4b32f76dc0b8b425cd2af8d077b1))

## [1.80.0](https://github.com/didit-protocol/sdk-go/compare/v1.79.0...v1.80.0) (2026-12-22)


### Features

* **spec:** sync API spec 2026-12-22 ([ced40ba](https://github.com/didit-protocol/sdk-go/commit/ced40ba819f562afc7598e1f0907560aea91b30e))


### API changes that can break typed code

* **spec:** `GET /v3/session/{sessionId}/decision/` response `signatures[].signer.name_source`: enum value "verified_id" removed ([ced40ba](https://github.com/didit-protocol/sdk-go/commit/ced40ba819f562afc7598e1f0907560aea91b30e))
* **spec:** `POST /v3/session/{sessionId}/signatures/{nodeId}/signers/{signerId}/resend/` response `signatures[].signer.name_source`: enum value "verified_id" removed ([ced40ba](https://github.com/didit-protocol/sdk-go/commit/ced40ba819f562afc7598e1f0907560aea91b30e))
* **spec:** `POST /v3/session/{sessionId}/signatures/{nodeId}/validate/` response `signatures[].signer.name_source`: enum value "verified_id" removed ([ced40ba](https://github.com/didit-protocol/sdk-go/commit/ced40ba819f562afc7598e1f0907560aea91b30e))
* **spec:** `POST /v3/session/{sessionId}/signatures/{nodeId}/void/` response `signatures[].signer.name_source`: enum value "verified_id" removed ([ced40ba](https://github.com/didit-protocol/sdk-go/commit/ced40ba819f562afc7598e1f0907560aea91b30e))
* **spec:** `POST /v3/session/` response `signers[].name`: can now be null ([ced40ba](https://github.com/didit-protocol/sdk-go/commit/ced40ba819f562afc7598e1f0907560aea91b30e))
* **spec:** `POST /v3/session/import-shared/` response `signatures[].signer.name_source`: enum value "verified_id" removed ([ced40ba](https://github.com/didit-protocol/sdk-go/commit/ced40ba819f562afc7598e1f0907560aea91b30e))

## [1.79.0](https://github.com/didit-protocol/sdk-go/compare/v1.78.0...v1.79.0) (2026-12-22)


### Features

* **spec:** sync API spec 2026-12-22 ([a30437e](https://github.com/didit-protocol/sdk-go/commit/a30437edfe70a68617f9c1e5405b789d5dcd0bff))

## [1.78.0](https://github.com/didit-protocol/sdk-go/compare/v1.77.0...v1.78.0) (2026-12-21)


### Features

* **spec:** sync API spec 2026-12-21 ([74fb2d2](https://github.com/didit-protocol/sdk-go/commit/74fb2d23422fba81bc6647b781b7b55547db34eb))


### API changes that can break typed code

* **spec:** `GET /v3/session/{sessionId}/decision/` response `signatures[].documents[].fields[].role`: can now be null ([74fb2d2](https://github.com/didit-protocol/sdk-go/commit/74fb2d23422fba81bc6647b781b7b55547db34eb))
* **spec:** `POST /v3/session/{sessionId}/signatures/{nodeId}/validate/` response `signatures[].documents[].fields[].role`: can now be null ([74fb2d2](https://github.com/didit-protocol/sdk-go/commit/74fb2d23422fba81bc6647b781b7b55547db34eb))
* **spec:** `POST /v3/session/import-shared/` response `signatures[].documents[].fields[].role`: can now be null ([74fb2d2](https://github.com/didit-protocol/sdk-go/commit/74fb2d23422fba81bc6647b781b7b55547db34eb))

## [1.77.0](https://github.com/didit-protocol/sdk-go/compare/v1.76.0...v1.77.0) (2026-12-21)


### Features

* **spec:** sync API spec 2026-12-21 ([3967ea8](https://github.com/didit-protocol/sdk-go/commit/3967ea8c25a16cc03db43cd8173671057240dcdf))

## [1.76.0](https://github.com/didit-protocol/sdk-go/compare/v1.75.0...v1.76.0) (2026-12-21)


### Features

* **spec:** sync API spec 2026-12-21 ([c5720ed](https://github.com/didit-protocol/sdk-go/commit/c5720edffa9276e351f90d5e27577c8a7205f189))

## [1.75.0](https://github.com/didit-protocol/sdk-go/compare/v1.74.0...v1.75.0) (2026-12-21)


### Features

* **spec:** sync API spec 2026-12-21 ([cbd44fe](https://github.com/didit-protocol/sdk-go/commit/cbd44fe90b6cae7c296b0bebc0743bd1e078f030))

## [1.74.0](https://github.com/didit-protocol/sdk-go/compare/v1.73.0...v1.74.0) (2026-12-20)


### Features

* **spec:** sync API spec 2026-12-20 ([3bfe2c1](https://github.com/didit-protocol/sdk-go/commit/3bfe2c1c9adf95d6a8734ab1f45d850991c0bea2))


### API changes that can break typed code

* **spec:** `GET /v3/organization/bank-verification-coverage/{country}/` response `banks[].logo_url`: can now be null ([3bfe2c1](https://github.com/didit-protocol/sdk-go/commit/3bfe2c1c9adf95d6a8734ab1f45d850991c0bea2))

## [1.73.0](https://github.com/didit-protocol/sdk-go/compare/v1.72.0...v1.73.0) (2026-12-20)


### Features

* **spec:** sync API spec 2026-12-20 ([6cfceec](https://github.com/didit-protocol/sdk-go/commit/6cfceecd0ad92852f30a863ba90a5adf44efc20b))


### API changes that can break typed code

* **spec:** `GET /v3/session/{sessionId}/decision/` response `face_matches[].source_image`: can now be null ([6cfceec](https://github.com/didit-protocol/sdk-go/commit/6cfceecd0ad92852f30a863ba90a5adf44efc20b))
* **spec:** `POST /v3/session/import-shared/` response `face_matches[].source_image`: can now be null ([6cfceec](https://github.com/didit-protocol/sdk-go/commit/6cfceecd0ad92852f30a863ba90a5adf44efc20b))

## [1.72.0](https://github.com/didit-protocol/sdk-go/compare/v1.71.0...v1.72.0) (2026-12-20)


### Features

* **spec:** sync API spec 2026-12-20 ([572588f](https://github.com/didit-protocol/sdk-go/commit/572588fc5e011a81f4641d6a407b416a2594b9cc))

## [1.71.0](https://github.com/didit-protocol/sdk-go/compare/v1.70.0...v1.71.0) (2026-12-20)


### Features

* **spec:** sync API spec 2026-12-20 ([32c6d66](https://github.com/didit-protocol/sdk-go/commit/32c6d66e08b6ac5954718527a3a921bf448f58e4))
* **spec:** sync API spec 2026-12-20 ([af6b665](https://github.com/didit-protocol/sdk-go/commit/af6b665d0dcb843c63958c76a7a70aac76405b03))


### API changes that can break typed code

* **spec:** `GET /v3/session/{sessionId}/decision/` response `liveness_checks[].video_url`: can now be null ([32c6d66](https://github.com/didit-protocol/sdk-go/commit/32c6d66e08b6ac5954718527a3a921bf448f58e4))
* **spec:** `POST /v3/session/import-shared/` response `liveness_checks[].video_url`: can now be null ([32c6d66](https://github.com/didit-protocol/sdk-go/commit/32c6d66e08b6ac5954718527a3a921bf448f58e4))

## [1.70.0](https://github.com/didit-protocol/sdk-go/compare/v1.69.0...v1.70.0) (2026-12-19)


### Features

* **spec:** sync API spec 2026-12-19 ([0b8f743](https://github.com/didit-protocol/sdk-go/commit/0b8f743d506d5d6e88d46ddbd1427e088a5659b3))

## [1.69.0](https://github.com/didit-protocol/sdk-go/compare/v1.68.0...v1.69.0) (2026-12-19)


### Features

* **spec:** sync API spec 2026-12-19 ([f09e3fc](https://github.com/didit-protocol/sdk-go/commit/f09e3fc1d4d651d02d3014a07c50b407fe44544d))

## [1.68.0](https://github.com/didit-protocol/sdk-go/compare/v1.67.0...v1.68.0) (2026-12-18)


### Features

* **spec:** sync API spec 2026-12-18 ([7755ca6](https://github.com/didit-protocol/sdk-go/commit/7755ca633ceb87955ea1a028146bdc1a1df255c1))

## [1.67.0](https://github.com/didit-protocol/sdk-go/compare/v1.66.0...v1.67.0) (2026-12-18)


### Features

* **spec:** sync API spec 2026-12-18 ([69c4093](https://github.com/didit-protocol/sdk-go/commit/69c4093b660934c620ea1f8c73b16f063ee5deab))

## [1.66.0](https://github.com/didit-protocol/sdk-go/compare/v1.65.0...v1.66.0) (2026-12-17)


### Features

* **spec:** sync API spec 2026-12-16 ([b9fbb74](https://github.com/didit-protocol/sdk-go/commit/b9fbb74ac26408a5d38f27f3684447c5a3f63095))
* **spec:** sync API spec 2026-12-16 ([5507626](https://github.com/didit-protocol/sdk-go/commit/55076263d4684ab5f80ba236aba9add59d600ea9))
* **spec:** sync API spec 2026-12-16 ([1a8c5c3](https://github.com/didit-protocol/sdk-go/commit/1a8c5c352b5bf68a92cea3bc3912dce205aa40fd))
* **spec:** sync API spec 2026-12-16 ([e43bc1c](https://github.com/didit-protocol/sdk-go/commit/e43bc1cf75ae026954f63205cd682b2739adbe24))
* **spec:** sync API spec 2026-12-16 ([f133303](https://github.com/didit-protocol/sdk-go/commit/f1333039436a6c3f3552e9d7c7c4e6d07473e151))
* **webhook:** read connection_ids from bank.link events ([b9fbb74](https://github.com/didit-protocol/sdk-go/commit/b9fbb74ac26408a5d38f27f3684447c5a3f63095))
* **webhook:** read connection_ids from bank.link events ([5507626](https://github.com/didit-protocol/sdk-go/commit/55076263d4684ab5f80ba236aba9add59d600ea9))
* **webhook:** read connection_ids from bank.link events ([1a8c5c3](https://github.com/didit-protocol/sdk-go/commit/1a8c5c352b5bf68a92cea3bc3912dce205aa40fd))
* **webhook:** read connection_ids from bank.link events ([e43bc1c](https://github.com/didit-protocol/sdk-go/commit/e43bc1cf75ae026954f63205cd682b2739adbe24))
* **webhook:** read connection_ids from bank.link events ([f133303](https://github.com/didit-protocol/sdk-go/commit/f1333039436a6c3f3552e9d7c7c4e6d07473e151))

## [1.65.0](https://github.com/didit-protocol/sdk-go/compare/v1.64.0...v1.65.0) (2026-12-12)


### Features

* **spec:** sync API spec 2026-12-12 ([7105835](https://github.com/didit-protocol/sdk-go/commit/7105835030609ddd642b801b758c3ec0fcbce16a))

## [1.64.0](https://github.com/didit-protocol/sdk-go/compare/v1.63.0...v1.64.0) (2026-12-11)


### Features

* **spec:** sync API spec 2026-12-11 ([6052a17](https://github.com/didit-protocol/sdk-go/commit/6052a17045b1c16dfb03226adea1b7fc8b1d27b0))

## [1.63.0](https://github.com/didit-protocol/sdk-go/compare/v1.62.0...v1.63.0) (2026-12-10)


### Features

* **spec:** sync API spec 2026-12-08 ([214a700](https://github.com/didit-protocol/sdk-go/commit/214a700961962f65922cc65eb33eb800fb2eed19))


### Bug Fixes

* redact credentials on errors, enforce webhook/retry invariants and optimize hot paths ([a7bd1ca](https://github.com/didit-protocol/sdk-go/commit/a7bd1ca538dd77bcde73f3e1d97b52f7130ba7e2))
* redact credentials on errors, enforce webhook/retry invariants and optimize hot paths ([#213](https://github.com/didit-protocol/sdk-go/issues/213)) ([a7bd1ca](https://github.com/didit-protocol/sdk-go/commit/a7bd1ca538dd77bcde73f3e1d97b52f7130ba7e2))

## [1.62.0](https://github.com/didit-protocol/sdk-go/compare/v1.61.0...v1.62.0) (2026-12-08)


### Features

* **spec:** sync API spec 2026-12-08 ([76fc046](https://github.com/didit-protocol/sdk-go/commit/76fc0462be8cd0332437b34f71443f4d2454c6a4))
* **webhooks:** type alert webhooks and verify their signatures ([6f6e037](https://github.com/didit-protocol/sdk-go/commit/6f6e037083c57b8e79887f71afcc767dd0d109e8))

## [1.61.0](https://github.com/didit-protocol/sdk-go/compare/v1.60.0...v1.61.0) (2026-12-08)


### Features

* **spec:** sync API spec 2026-12-08 ([234e8bf](https://github.com/didit-protocol/sdk-go/commit/234e8bff2792da778bd1793a8245e45d1077a8d6))

## [1.60.0](https://github.com/didit-protocol/sdk-go/compare/v1.59.0...v1.60.0) (2026-12-06)


### Features

* **spec:** sync API spec 2026-12-06 ([1ffe257](https://github.com/didit-protocol/sdk-go/commit/1ffe25712ab1850f4df97ff8d8673e0726ccf9dd))

## [1.59.0](https://github.com/didit-protocol/sdk-go/compare/v1.58.0...v1.59.0) (2026-12-06)


### Features

* **spec:** sync API spec 2026-12-06 ([02799f3](https://github.com/didit-protocol/sdk-go/commit/02799f3e18a13a7007801c7a81c442e09fe47229))

## [1.58.0](https://github.com/didit-protocol/sdk-go/compare/v1.57.0...v1.58.0) (2026-12-06)


### Features

* **spec:** sync API spec 2026-12-06 ([8ef26db](https://github.com/didit-protocol/sdk-go/commit/8ef26db677f98876fec246d652bf755477e57993))

## [1.57.0](https://github.com/didit-protocol/sdk-go/compare/v1.56.0...v1.57.0) (2026-12-01)


### Features

* **spec:** sync API spec 2026-12-01 ([3f5217f](https://github.com/didit-protocol/sdk-go/commit/3f5217f6d6b75c9c71e06e66f143a57825ccb36f))

## [1.56.0](https://github.com/didit-protocol/sdk-go/compare/v1.55.0...v1.56.0) (2026-11-30)


### Features

* **spec:** sync API spec 2026-11-30 ([7da67a0](https://github.com/didit-protocol/sdk-go/commit/7da67a0986a73f89a92d37c81e7dffdca042147a))

## [1.55.0](https://github.com/didit-protocol/sdk-go/compare/v1.54.0...v1.55.0) (2026-11-29)


### Features

* **spec:** sync API spec 2026-11-29 ([d904538](https://github.com/didit-protocol/sdk-go/commit/d9045384917cff7a72b50424c7934fdb49015ce9))

## [1.54.0](https://github.com/didit-protocol/sdk-go/compare/v1.53.0...v1.54.0) (2026-11-28)


### Features

* **spec:** sync API spec 2026-11-28 ([72e2a32](https://github.com/didit-protocol/sdk-go/commit/72e2a3222d651e5b98fa2e761a39250931a6ec32))

## [1.53.0](https://github.com/didit-protocol/sdk-go/compare/v1.52.0...v1.53.0) (2026-11-28)


### Features

* **spec:** sync API spec 2026-11-28 ([37ad739](https://github.com/didit-protocol/sdk-go/commit/37ad739b25dc642e356c24f5d741983ef115e3d7))

## [1.52.0](https://github.com/didit-protocol/sdk-go/compare/v1.51.0...v1.52.0) (2026-11-28)


### Features

* **spec:** sync API spec 2026-11-28 ([1161a4d](https://github.com/didit-protocol/sdk-go/commit/1161a4d8629e31881c0c452d2b5cda56f3b1f62f))

## [1.51.0](https://github.com/didit-protocol/sdk-go/compare/v1.50.0...v1.51.0) (2026-11-27)


### Features

* **spec:** sync API spec 2026-11-27 ([b47d869](https://github.com/didit-protocol/sdk-go/commit/b47d869f1a525485e5499bc8eae24cbbaaeaf8c7))

## [1.50.0](https://github.com/didit-protocol/sdk-go/compare/v1.49.0...v1.50.0) (2026-11-26)


### Features

* **spec:** sync API spec 2026-11-26 ([c85dee4](https://github.com/didit-protocol/sdk-go/commit/c85dee4e40a68b6f64799f5231f3ef12b28f9e02))

## [1.49.0](https://github.com/didit-protocol/sdk-go/compare/v1.48.0...v1.49.0) (2026-11-26)


### Features

* **spec:** sync API spec 2026-11-26 ([f48b5be](https://github.com/didit-protocol/sdk-go/commit/f48b5be4dbd70523dc04043227b82052b212cc90))

## [1.48.0](https://github.com/didit-protocol/sdk-go/compare/v1.47.0...v1.48.0) (2026-11-26)


### Features

* **spec:** sync API spec 2026-11-25 ([5f044e3](https://github.com/didit-protocol/sdk-go/commit/5f044e33df6915ba0ec9ef6d83cffb439c3a9cdd))
* **spec:** sync API spec 2026-11-25 ([4f7b5b5](https://github.com/didit-protocol/sdk-go/commit/4f7b5b5bc30e0b8c060de8b0f53578dd25b06485))
* **spec:** sync API spec 2026-11-25 ([370cd2e](https://github.com/didit-protocol/sdk-go/commit/370cd2ed2ded10521c50146b7064204227ce6024))


### API changes that can break typed code

* **spec:** `GET /v1/sandbox/scenarios/` response `sample_identity.documents[].document_name`: removed ([5f044e3](https://github.com/didit-protocol/sdk-go/commit/5f044e33df6915ba0ec9ef6d83cffb439c3a9cdd))
* **spec:** `GET /v1/sandbox/scenarios/` response `sample_identity.documents[].document_name`: removed ([4f7b5b5](https://github.com/didit-protocol/sdk-go/commit/4f7b5b5bc30e0b8c060de8b0f53578dd25b06485))
* **spec:** `GET /v1/sandbox/scenarios/` response `sample_identity.documents[].document_name`: removed ([370cd2e](https://github.com/didit-protocol/sdk-go/commit/370cd2ed2ded10521c50146b7064204227ce6024))
* **spec:** `GET /v3/sessions/` query parameter `document_name`: removed ([5f044e3](https://github.com/didit-protocol/sdk-go/commit/5f044e33df6915ba0ec9ef6d83cffb439c3a9cdd))
* **spec:** `GET /v3/sessions/` query parameter `document_name`: removed ([4f7b5b5](https://github.com/didit-protocol/sdk-go/commit/4f7b5b5bc30e0b8c060de8b0f53578dd25b06485))
* **spec:** `GET /v3/sessions/` query parameter `document_name`: removed ([370cd2e](https://github.com/didit-protocol/sdk-go/commit/370cd2ed2ded10521c50146b7064204227ce6024))
* **spec:** `POST /v3/sessions/delete/` request body `filter_document_name`: removed ([5f044e3](https://github.com/didit-protocol/sdk-go/commit/5f044e33df6915ba0ec9ef6d83cffb439c3a9cdd))
* **spec:** `POST /v3/sessions/delete/` request body `filter_document_name`: removed ([4f7b5b5](https://github.com/didit-protocol/sdk-go/commit/4f7b5b5bc30e0b8c060de8b0f53578dd25b06485))
* **spec:** `POST /v3/sessions/delete/` request body `filter_document_name`: removed ([370cd2e](https://github.com/didit-protocol/sdk-go/commit/370cd2ed2ded10521c50146b7064204227ce6024))

## [1.47.0](https://github.com/didit-protocol/sdk-go/compare/v1.46.0...v1.47.0) (2026-11-25)


### Features

* **spec:** sync API spec 2026-11-25 ([55333e3](https://github.com/didit-protocol/sdk-go/commit/55333e30fdab2d69215aff481ac3fa7f5bfa160b))
* **webhooks:** Bank link and connection event fields (renews_connection_id, ends_at, unpaid) in the hand-written webhook events [sdk-go ([#157](https://github.com/didit-protocol/sdk-go/issues/157)) ([6e334ea](https://github.com/didit-protocol/sdk-go/commit/6e334eaace2a21688070d39f7bb4d10f6b1088a8))

## [1.46.0](https://github.com/didit-protocol/sdk-go/compare/v1.45.0...v1.46.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([cf50b4e](https://github.com/didit-protocol/sdk-go/commit/cf50b4e3188c2b173a2ef6fd2494c54f0587a8bb))

## [1.45.0](https://github.com/didit-protocol/sdk-go/compare/v1.44.0...v1.45.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([1fcfc65](https://github.com/didit-protocol/sdk-go/commit/1fcfc65b6d9e2ae719fc121f393e1807ec163a9d))

## [1.44.0](https://github.com/didit-protocol/sdk-go/compare/v1.43.0...v1.44.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([308c7c6](https://github.com/didit-protocol/sdk-go/commit/308c7c6d6475511b364ea63c1819c09627631208))

## [1.43.0](https://github.com/didit-protocol/sdk-go/compare/v1.42.0...v1.43.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([46a1c52](https://github.com/didit-protocol/sdk-go/commit/46a1c52eefb85617b2f6b6aac7075cf1462fd2e9))

## [1.42.0](https://github.com/didit-protocol/sdk-go/compare/v1.41.0...v1.42.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([8d42842](https://github.com/didit-protocol/sdk-go/commit/8d42842b51614f148e280151c999fb96142e2ed3))

## [1.41.0](https://github.com/didit-protocol/sdk-go/compare/v1.40.0...v1.41.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([532d6f7](https://github.com/didit-protocol/sdk-go/commit/532d6f7421853c30b6cb043382d0fd9c71119978))

## [1.40.0](https://github.com/didit-protocol/sdk-go/compare/v1.39.0...v1.40.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([85438ea](https://github.com/didit-protocol/sdk-go/commit/85438eadf94c2e81713931654b01a21ef6ac997f))

## [1.39.0](https://github.com/didit-protocol/sdk-go/compare/v1.38.0...v1.39.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-24 ([4fb00dd](https://github.com/didit-protocol/sdk-go/commit/4fb00ddca209f01c09b5fcfb2e1c789783ecf579))

## [1.38.0](https://github.com/didit-protocol/sdk-go/compare/v1.37.0...v1.38.0) (2026-11-24)


### Features

* **spec:** sync API spec 2026-11-23 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** sync API spec 2026-11-24 ([b3906ec](https://github.com/didit-protocol/sdk-go/commit/b3906ec8ad786e79ccd61ada8f3010e4debf849c))
* **spec:** sync API spec 2026-11-24 ([bc8a756](https://github.com/didit-protocol/sdk-go/commit/bc8a756fb0299a99d586a4c8cf272c2adf9b72da))


### API changes that can break typed code

* **spec:** `DELETE /v3/phone/factors/{factor_id}/`: operation removed; `phone.factors.delete` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `DELETE /v3/phone/network/registrations/{registration_id}/test-numbers/{phone_number}/`: operation removed; `phone.network.registrations.test_numbers.delete` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `DELETE /v3/phone/sdk-keys/{key_id}/`: operation removed; `phone.sdk_keys.revoke` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `GET /v3/phone/factors/{factor_id}/`: operation removed; `phone.factors.retrieve` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `GET /v3/phone/factors/`: operation removed; `phone.factors.list` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `GET /v3/phone/network/registrations/{registration_id}/`: operation removed; `phone.network.registrations.retrieve` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `GET /v3/phone/network/registrations/`: operation removed; `phone.network.registrations.list` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `GET /v3/phone/sdk-keys/`: operation removed; `phone.sdk_keys.list` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `GET /v3/phone/silent/coverage/`: operation removed; `phone.silent.coverage` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `GET /v3/phone/silent/registrations/{registration_id}/`: operation removed; `phone.silent.registrations.retrieve` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `PATCH /v3/phone/factors/{factor_id}/`: operation removed; `phone.factors.update` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/check/` request body `code`: now required ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/check/` request body `factor_id`: removed ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/check/` request body `phone_number`: now required ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/check/` request body: type changed from any to object ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/check/` request body: type changed: 1 anyOf variant(s) removed ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/check/` response `status`: no longer always present ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/check/` response: type changed: 1 oneOf variant(s) removed ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/factors/`: operation removed; `phone.factors.create` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/network/registrations/{registration_id}/test-numbers/`: operation removed; `phone.network.registrations.test_numbers.create` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/network/registrations/`: operation removed; `phone.network.registrations.create` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/sdk-keys/{key_id}/rotate/`: operation removed; `phone.sdk_keys.rotate` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/sdk-keys/`: operation removed; `phone.sdk_keys.create` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/silent/eligibility/`: operation removed; `phone.silent.eligibility` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))
* **spec:** `POST /v3/phone/silent/registrations/`: operation removed; `phone.silent.registrations.create` stays as a deprecated method until version 1.38.0 ([6edcabc](https://github.com/didit-protocol/sdk-go/commit/6edcabc7f86ec9520b9c23decef57eb1120d4bca))

## [1.37.0](https://github.com/didit-protocol/sdk-go/compare/v1.36.0...v1.37.0) (2026-11-23)


### Features

* **spec:** sync API spec 2026-11-23 ([e024902](https://github.com/didit-protocol/sdk-go/commit/e0249027372278db555ff802f767477f9a7c38cc))


### API changes that can break typed code

* **spec:** `POST /v3/phone/check/` request body `(anyOf 1)`: type changed from object to any ([e024902](https://github.com/didit-protocol/sdk-go/commit/e0249027372278db555ff802f767477f9a7c38cc))

## [1.36.0](https://github.com/didit-protocol/sdk-go/compare/v1.35.0...v1.36.0) (2026-11-23)


### Features

* **spec:** sync API spec 2026-11-23 ([5af4c22](https://github.com/didit-protocol/sdk-go/commit/5af4c22346814cb81e31f486b544c055ecc99074))

## [1.35.0](https://github.com/didit-protocol/sdk-go/compare/v1.34.0...v1.35.0) (2026-11-23)


### Features

* **spec:** sync API spec 2026-11-23 ([b295003](https://github.com/didit-protocol/sdk-go/commit/b295003befd015b1b1b3b155aa998891dcc86ffc))

## [1.34.0](https://github.com/didit-protocol/sdk-go/compare/v1.33.0...v1.34.0) (2026-11-23)


### Features

* **bank:** Bank data operations and typed bank.* webhook events ([#107](https://github.com/didit-protocol/sdk-go/issues/107)) ([cba70a4](https://github.com/didit-protocol/sdk-go/commit/cba70a427ee7da486382f9ec6a85dae2659797e2))

## [1.33.0](https://github.com/didit-protocol/sdk-go/compare/v1.32.0...v1.33.0) (2026-11-22)


### Features

* **spec:** sync API spec 2026-11-22 ([e28425b](https://github.com/didit-protocol/sdk-go/commit/e28425bb8d075ed16c3a6f2a994c8b9216af846b))

## [1.32.0](https://github.com/didit-protocol/sdk-go/compare/v1.31.0...v1.32.0) (2026-11-22)


### Features

* **spec:** sync API spec 2026-11-22 ([5bd9259](https://github.com/didit-protocol/sdk-go/commit/5bd92591bcd547cdb614463bce98b96a6481cb97))

## [1.31.0](https://github.com/didit-protocol/sdk-go/compare/v1.30.0...v1.31.0) (2026-11-21)


### Features

* **spec:** sync API spec 2026-11-21 ([922397e](https://github.com/didit-protocol/sdk-go/commit/922397ee7b69a0b75e1107595b8fab4c30240f54))

## [1.30.0](https://github.com/didit-protocol/sdk-go/compare/v1.29.0...v1.30.0) (2026-11-21)


### Features

* **spec:** sync API spec 2026-11-21 ([3dd3bdb](https://github.com/didit-protocol/sdk-go/commit/3dd3bdb71e3c8c9f10febc28b5d93e5faf6b4f6b))

## [1.29.0](https://github.com/didit-protocol/sdk-go/compare/v1.28.0...v1.29.0) (2026-11-21)


### Features

* **spec:** sync API spec 2026-11-21 ([2114a0f](https://github.com/didit-protocol/sdk-go/commit/2114a0ff8bde49f032673ced4c6e7fa29b68ea15))

## [1.28.0](https://github.com/didit-protocol/sdk-go/compare/v1.27.0...v1.28.0) (2026-11-20)


### Features

* **spec:** sync API spec 2026-11-20 ([ac475d3](https://github.com/didit-protocol/sdk-go/commit/ac475d3a3e11f49df0f42bf727612accc0511d85))

## [1.27.0](https://github.com/didit-protocol/sdk-go/compare/v1.26.0...v1.27.0) (2026-11-19)


### Features

* **spec:** sync API spec 2026-11-19 ([d97353b](https://github.com/didit-protocol/sdk-go/commit/d97353b0235d3398cf74b6a727ff4031ddd6472b))

## [1.26.0](https://github.com/didit-protocol/sdk-go/compare/v1.25.0...v1.26.0) (2026-11-19)


### Features

* **spec:** sync API spec 2026-11-19 ([df060e6](https://github.com/didit-protocol/sdk-go/commit/df060e6275f30f7cd40d558d3eefc1dc23ed6bfa))

## [1.25.0](https://github.com/didit-protocol/sdk-go/compare/v1.24.1...v1.25.0) (2026-11-14)


### Features

* **spec:** sync API spec 2026-11-14 ([ae171b3](https://github.com/didit-protocol/sdk-go/commit/ae171b3d6e3066ef1d3608f6cf45a3e3d6631630))

## [1.24.1](https://github.com/didit-protocol/sdk-go/compare/v1.24.0...v1.24.1) (2026-11-14)


### Bug Fixes

* **codegen:** skip the Idempotency-Key header except on the 28 operations that published it; refuse a non-ASCII key ([#84](https://github.com/didit-protocol/sdk-go/issues/84)) ([4c127c2](https://github.com/didit-protocol/sdk-go/commit/4c127c2c8657f5c7ff4ced4cf94a151728607abc))

## [1.24.0](https://github.com/didit-protocol/sdk-go/compare/v1.23.0...v1.24.0) (2026-11-14)


### Features

* per-request idempotency key ([#69](https://github.com/didit-protocol/sdk-go/issues/69)) ([45951af](https://github.com/didit-protocol/sdk-go/commit/45951af112975e92285bb06bdcd788927522d1b7))

## [1.23.0](https://github.com/didit-protocol/sdk-go/compare/v1.22.0...v1.23.0) (2026-11-14)


### Features

* **spec:** sync API spec 2026-11-14 ([92bf6d0](https://github.com/didit-protocol/sdk-go/commit/92bf6d0b3656aab778009b936863412b8e19823a))

## [1.22.0](https://github.com/didit-protocol/sdk-go/compare/v1.21.0...v1.22.0) (2026-11-14)


### Features

* **spec:** sync API spec 2026-11-14 ([5c7ef60](https://github.com/didit-protocol/sdk-go/commit/5c7ef60515eae31e071dfcbc2a861f0777b667ca))

## [1.21.0](https://github.com/didit-protocol/sdk-go/compare/v1.20.0...v1.21.0) (2026-11-14)


### Features

* **spec:** sync API spec 2026-11-14 ([53b096f](https://github.com/didit-protocol/sdk-go/commit/53b096ff6fcef5a5442284a424f4bcd00a762e4e))

## [1.20.0](https://github.com/didit-protocol/sdk-go/compare/v1.19.0...v1.20.0) (2026-11-14)


### Features

* **spec:** sync API spec 2026-11-14 ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))


### API changes that can break typed code

* **spec:** `GET /v3/travel-rule/networks/` response `networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/networks/` response `networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/settings/` response `networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `GET /v3/travel-rule/workspace/` response `settings.networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/billing/` response `settings.networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/claim/` response `settings.networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/confirm/` response `settings.networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `POST /v3/travel-rule/workspace/domain/dns/` response `settings.networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.gtr.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.gtr.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.gtr.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.gtr.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.gtr.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.gtr.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.sygna.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.sygna.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.sygna.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.sygna.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.sygna.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.sygna.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.trust.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.trust.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.trust.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.trust.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.trust.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.trust.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.verifyvasp.connected`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.verifyvasp.platform_available`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.verifyvasp.reason`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.verifyvasp.routed_30d`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.verifyvasp.state`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))
* **spec:** `PUT /v3/travel-rule/settings/` response `networks.verifyvasp.vasps_reachable`: can now be null ([68dc639](https://github.com/didit-protocol/sdk-go/commit/68dc639b93114c390e930d99eaae900417c86db7))

## [1.19.0](https://github.com/didit-protocol/sdk-go/compare/v1.18.0...v1.19.0) (2026-11-13)


### Features

* **spec:** sync API spec 2026-11-13 ([5781f5b](https://github.com/didit-protocol/sdk-go/commit/5781f5b1947ebd8abdbd5fc1cdc7bc2cbf16165b))

## [1.18.0](https://github.com/didit-protocol/sdk-go/compare/v1.17.0...v1.18.0) (2026-11-13)


### Features

* **spec:** sync API spec 2026-11-13 ([8b0ae7f](https://github.com/didit-protocol/sdk-go/commit/8b0ae7f74e2bd1d973454eb5c21816f0cf08efdc))

## [1.17.0](https://github.com/didit-protocol/sdk-go/compare/v1.16.0...v1.17.0) (2026-11-12)


### Features

* **spec:** sync API spec 2026-11-12 ([68b0b74](https://github.com/didit-protocol/sdk-go/commit/68b0b7465855842c83e189802af2a170755a84b9))

## [1.16.0](https://github.com/didit-protocol/sdk-go/compare/v1.15.2...v1.16.0) (2026-11-12)


### Features

* **spec:** sync API spec 2026-11-12 ([ab42c28](https://github.com/didit-protocol/sdk-go/commit/ab42c28a487e540ba1db357b42d03e694b4d2ca2))

## [1.15.2](https://github.com/didit-protocol/sdk-go/compare/v1.15.1...v1.15.2) (2026-11-12)


### Bug Fixes

* **authentication:** redact the parsed agent-consent response structurally ([#63](https://github.com/didit-protocol/sdk-go/issues/63)) ([843a22d](https://github.com/didit-protocol/sdk-go/commit/843a22d0dcff6d348814202a6f468e9f8ef6da12))

## [1.15.1](https://github.com/didit-protocol/sdk-go/compare/v1.15.0...v1.15.1) (2026-11-11)


### Bug Fixes

* **authentication:** redact secrets before capping an error body ([bcdd44e](https://github.com/didit-protocol/sdk-go/commit/bcdd44edfea7b66b80cd1033513e6f1a53d304ed))

## [1.15.0](https://github.com/didit-protocol/sdk-go/compare/v1.14.0...v1.15.0) (2026-11-11)


### Features

* **spec:** sync API spec 2026-11-11 ([331783a](https://github.com/didit-protocol/sdk-go/commit/331783ab27adf8a23985a01d10bb45de947642d9))


### API changes that can break typed code

* **spec:** `POST /v3/organization/{organization_id}/application/{application_id}/cases/` request body `links[].entity_type`: added (required) ([331783a](https://github.com/didit-protocol/sdk-go/commit/331783ab27adf8a23985a01d10bb45de947642d9))
* **spec:** `POST /v3/organization/{organization_id}/application/{application_id}/cases/` request body `links[].entity_uuid`: added (required) ([331783a](https://github.com/didit-protocol/sdk-go/commit/331783ab27adf8a23985a01d10bb45de947642d9))
* **spec:** `POST /v3/organization/{organization_id}/application/{application_id}/cases/blueprints/{blueprint_uuid}/publish/` response `content_config`: type changed from any to object ([331783a](https://github.com/didit-protocol/sdk-go/commit/331783ab27adf8a23985a01d10bb45de947642d9))

## [1.14.0](https://github.com/didit-protocol/sdk-go/compare/v1.13.0...v1.14.0) (2026-11-11)


### Features

* **spec:** sync API spec 2026-11-11 ([daebcb5](https://github.com/didit-protocol/sdk-go/commit/daebcb55a6697195870f2dd99a14981dd937a392))

## [1.13.0](https://github.com/didit-protocol/sdk-go/compare/v1.12.0...v1.13.0) (2026-11-11)


### Features

* **spec:** sync API spec 2026-11-11 ([d50aef6](https://github.com/didit-protocol/sdk-go/commit/d50aef6703ddb99e364b68a0dc209ba366fa1f21))

## [1.12.0](https://github.com/didit-protocol/sdk-go/compare/v1.11.0...v1.12.0) (2026-11-11)


### Features

* **spec:** sync API spec 2026-11-11 ([ffe5731](https://github.com/didit-protocol/sdk-go/commit/ffe57313d7b1230136c4ec80ebdf97f87970bca3))
* **spec:** sync API spec 2026-11-11 ([c43076b](https://github.com/didit-protocol/sdk-go/commit/c43076b7b482d55c1865b13c04bbf9020e16d9b7))
* **spec:** sync API spec 2026-11-11 ([fafdc5b](https://github.com/didit-protocol/sdk-go/commit/fafdc5ba60388b2b66eb24b9206cf88ad03f4fc0))
* **spec:** sync API spec 2026-11-11 ([f15ffe8](https://github.com/didit-protocol/sdk-go/commit/f15ffe833c9ee2ed4aad66f13a40f44abdd794de))
* **spec:** sync API spec 2026-11-11 ([22f2021](https://github.com/didit-protocol/sdk-go/commit/22f2021efca24bc4a52cfe36935bd56af7d75054))
* **spec:** sync API spec 2026-11-11 ([e1baed7](https://github.com/didit-protocol/sdk-go/commit/e1baed7b4b2a999e05a0a80116aedddbafc0c546))
* **spec:** sync API spec 2026-11-11 ([f725553](https://github.com/didit-protocol/sdk-go/commit/f7255534f92cfa8e6b3fcdeac6ef87f5e75e8dc3))
* **spec:** sync API spec 2026-11-11 ([7973f33](https://github.com/didit-protocol/sdk-go/commit/7973f338f2fea7472fefa4e0a42de717380f5bf1))

## [1.11.0](https://github.com/didit-protocol/sdk-go/compare/v1.10.0...v1.11.0) (2026-11-11)


### Features

* **spec:** sync API spec 2026-11-11 ([b2651d6](https://github.com/didit-protocol/sdk-go/commit/b2651d65cb0a793ceeb5f71bfdad1359db69b0a9))

## [1.10.0](https://github.com/didit-protocol/sdk-go/compare/v1.9.0...v1.10.0) (2026-11-10)


### Features

* **spec:** sync API spec 2026-11-10 ([a62a765](https://github.com/didit-protocol/sdk-go/commit/a62a765ac1cc42c71850f12fe03f01335d931712))

## [1.9.0](https://github.com/didit-protocol/sdk-go/compare/v1.8.0...v1.9.0) (2026-11-10)


### Features

* **spec:** sync API spec 2026-11-10 ([4d6bc05](https://github.com/didit-protocol/sdk-go/commit/4d6bc05266976ea398d7d1e9be0fed39b85d06e5))

## [1.8.0](https://github.com/didit-protocol/sdk-go/compare/v1.7.0...v1.8.0) (2026-11-10)


### Features

* **spec:** sync API spec 2026-11-10 ([c8993d3](https://github.com/didit-protocol/sdk-go/commit/c8993d343566e0ccc0511bf9739c7b0434562adc))

## [1.7.0](https://github.com/didit-protocol/sdk-go/compare/v1.6.0...v1.7.0) (2026-11-10)


### Features

* **spec:** sync API spec 2026-11-10 ([0c6b4e2](https://github.com/didit-protocol/sdk-go/commit/0c6b4e2b22547fe4780580ac057c508d5e6867b1))

## [1.6.0](https://github.com/didit-protocol/sdk-go/compare/v1.5.0...v1.6.0) (2026-11-10)


### Features

* **spec:** sync API spec 2026-11-10 ([ec7847c](https://github.com/didit-protocol/sdk-go/commit/ec7847c184f0e85424c8e935e8db11a92498c421))

## [1.5.0](https://github.com/didit-protocol/sdk-go/compare/v1.4.0...v1.5.0) (2026-11-10)


### Features

* **spec:** sync API spec 2026-11-10 ([db7cac4](https://github.com/didit-protocol/sdk-go/commit/db7cac442d08dde73ca695760b5ca6672dcfea58))

## [1.4.0](https://github.com/didit-protocol/sdk-go/compare/v1.3.0...v1.4.0) (2026-11-09)


### Features

* **spec:** sync API spec 2026-11-09 ([2df4a58](https://github.com/didit-protocol/sdk-go/commit/2df4a5826f690b20a2edd487f79ed0c9083c92f9))

## [1.3.0](https://github.com/didit-protocol/sdk-go/compare/v1.2.0...v1.3.0) (2026-11-07)


### Features

* **spec:** sync API spec 2026-11-07 ([079b00d](https://github.com/didit-protocol/sdk-go/commit/079b00d734cf1e434c0d01f3bb76ce50d5e3d93b))

## [1.2.0](https://github.com/didit-protocol/sdk-go/compare/v1.1.0...v1.2.0) (2026-11-07)


### Features

* **spec:** sync API spec 2026-11-07 ([61aa72c](https://github.com/didit-protocol/sdk-go/commit/61aa72c50e15a5178dcce6a170c4901aa434458c))

## [1.1.0](https://github.com/didit-protocol/sdk-go/compare/v1.0.2...v1.1.0) (2026-11-05)


### Features

* **spec:** sync API spec 2026-11-05 (application data location) ([68684f9](https://github.com/didit-protocol/sdk-go/commit/68684f939c45af0a40496122fcff96a3d2e9fa38))

## [1.0.2](https://github.com/didit-protocol/sdk-go/compare/v1.0.1...v1.0.2) (2026-11-05)


### Bug Fixes

* **codegen:** import only the packages the generated code uses ([2e098d3](https://github.com/didit-protocol/sdk-go/commit/2e098d33b3721abd977cf901c30939c32159dc3b))
* **codegen:** keep multipart for identical JSON and multipart schemas with files ([0e7ca0a](https://github.com/didit-protocol/sdk-go/commit/0e7ca0a454628b391d104f2c788258a0eb4a4a08))
* **codegen:** keep the params type of identical JSON and multipart schemas ([0d3f8c9](https://github.com/didit-protocol/sdk-go/commit/0d3f8c910bcf8120bbf238a46420f46bd30518f2))
* **codegen:** multipart file lists send one file part per file ([867e1ce](https://github.com/didit-protocol/sdk-go/commit/867e1cef28dc80b02465769dbc073bd6f2604e41))
* **examples:** blockchain is optional in the wallet screening request ([bb8adb7](https://github.com/didit-protocol/sdk-go/commit/bb8adb72dc53d24677434507ce92e22343e3419d))

## [1.0.1](https://github.com/didit-protocol/sdk-go/compare/v1.0.0...v1.0.1) (2026-10-29)


### Miscellaneous Chores

* release 1.0.1 ([e0fb65b](https://github.com/didit-protocol/sdk-go/commit/e0fb65bfd03fc388db8e55d4d7daccec69de141b))

## [1.0.0](https://github.com/didit-protocol/sdk-go/compare/v0.1.0...v1.0.0) (2026-10-29)


### ⚠ BREAKING CHANGES

* **spec:** the API spec sync changes the SDK surface (nullable fields, removed fields, account.organizations.list returns a page, the session decision response is the SessionDecision component).

### Features

* add bank.account_check (POST /v3/bank/account-check/) and bank_verifications on the decision ([3dfa1b0](https://github.com/didit-protocol/sdk-go/commit/3dfa1b08fe624c00d4f9a20f3ff2e4d3b14d7d6c))
* **spec:** sync API spec 2026-10-23 ([#2](https://github.com/didit-protocol/sdk-go/issues/2)) ([eed196a](https://github.com/didit-protocol/sdk-go/commit/eed196a12a23a865ea09215448f326173c744f29))
* **spec:** sync API spec 2026-10-27 ([#7](https://github.com/didit-protocol/sdk-go/issues/7)) ([55fba87](https://github.com/didit-protocol/sdk-go/commit/55fba87cc8e17ba9cf438d0d975aca469187c480))


### Miscellaneous Chores

* release 1.0.0 ([53e2047](https://github.com/didit-protocol/sdk-go/commit/53e204768729614e83013dcf463901e73e9f31bf))
