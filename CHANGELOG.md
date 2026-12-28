## [0.9.5](https://github.com/CSKU-Lab/go-grader/compare/v0.9.4...v0.9.5) (2026-12-28)


### Bug Fixes

* **worker:** truncate retained test case message to stop OOM ([0e24766](https://github.com/CSKU-Lab/go-grader/commit/0e247662dbe51684e94c2a894c00aff8b63ceff3))

## [0.9.4](https://github.com/CSKU-Lab/go-grader/compare/v0.9.3...v0.9.4) (2026-12-10)


### Bug Fixes

* update isolate-with-compilers base image to 1.2.1 ([d7d39a4](https://github.com/CSKU-Lab/go-grader/commit/d7d39a4aadcd41551807ac2fa3fb8fadfc977ab4))

## [0.9.3](https://github.com/CSKU-Lab/go-grader/compare/v0.9.2...v0.9.3) (2026-12-10)


### Bug Fixes

* update isolate-with-compilers base image to 1.2.0 ([6b56a1c](https://github.com/CSKU-Lab/go-grader/commit/6b56a1c9e1e0761b4bbb1f9bfccc368d72e6f240))

## [0.9.2](https://github.com/CSKU-Lab/go-grader/compare/v0.9.1...v0.9.2) (2026-12-10)


### Bug Fixes

* **worker:** give build steps HOME and more open files ([ff5997a](https://github.com/CSKU-Lab/go-grader/commit/ff5997a1af5d7e11cdc4da98f8c8bdfdeaae9ea6))

## [0.9.1](https://github.com/CSKU-Lab/go-grader/compare/v0.9.0...v0.9.1) (2026-12-10)


### Bug Fixes

* update isolate-with-compilers base image to 1.1.2 ([3894902](https://github.com/CSKU-Lab/go-grader/commit/38949021260cb33ce657c33ba93cdfe60e80d11e))

# [0.9.0](https://github.com/CSKU-Lab/go-grader/compare/v0.8.0...v0.9.0) (2026-12-10)


### Features

* **worker:** opt-in cgroup memory limits for isolate (ISOLATE_CGROUP) ([a790824](https://github.com/CSKU-Lab/go-grader/commit/a7908245ccce364ec723c74b905765a162724498))

# [0.8.0](https://github.com/CSKU-Lab/go-grader/compare/v0.7.14...v0.8.0) (2026-08-30)


### Features

* **grader:** sync resource visibility proto ([ad6c0aa](https://github.com/CSKU-Lab/go-grader/commit/ad6c0aaa18472939ffb1e1d4afd46b2e0c12922d))

## [0.7.14](https://github.com/CSKU-Lab/go-grader/compare/v0.7.13...v0.7.14) (2026-08-30)


### Bug Fixes

* preserve explicit run failure statuses ([53e30f4](https://github.com/CSKU-Lab/go-grader/commit/53e30f4088c383bec9bba866032227ca568a1c8f))

## [0.7.13](https://github.com/CSKU-Lab/go-grader/compare/v0.7.12...v0.7.13) (2026-07-20)


### Bug Fixes

* update isolate-with-compilers base image to 1.0.0 ([8682185](https://github.com/CSKU-Lab/go-grader/commit/8682185bd7f4ae0235562093c86010660f7d9494))

## [0.7.12](https://github.com/CSKU-Lab/go-grader/compare/v0.7.11...v0.7.12) (2026-07-19)


### Bug Fixes

* **deps:** bump grpc, otel/sdk, x/net for security advisories ([144dde4](https://github.com/CSKU-Lab/go-grader/commit/144dde40b8f0426c710bb0eda6c7c31770b9afcc))

## [0.7.11](https://github.com/CSKU-Lab/go-grader/compare/v0.7.10...v0.7.11) (2026-07-19)


### Bug Fixes

* **ci:** normalize base image tag, strip leading v ([2b85496](https://github.com/CSKU-Lab/go-grader/commit/2b854964d153453c989f157870110d852ace5908))

## [0.7.10](https://github.com/CSKU-Lab/go-grader/compare/v0.7.9...v0.7.10) (2026-07-19)


### Bug Fixes

* update isolate-with-compilers base image to 1.1.1 ([92e78b3](https://github.com/CSKU-Lab/go-grader/commit/92e78b37d789fe82cfc9b7d86f0143ad9ab61fbc))

## [0.7.9](https://github.com/CSKU-Lab/go-grader/compare/v0.7.8...v0.7.9) (2026-07-19)


### Bug Fixes

* update isolate-with-compilers base image to v1.1.1 ([2a8ed90](https://github.com/CSKU-Lab/go-grader/commit/2a8ed9013651014eb0c4ef97901a100cb4c8739c))

## [0.7.8](https://github.com/CSKU-Lab/go-grader/compare/v0.7.7...v0.7.8) (2026-07-06)


### Bug Fixes

* **worker:** send error result when run result exceeds broker message limit ([e98a480](https://github.com/CSKU-Lab/go-grader/commit/e98a480ff2d0b41bc52cea7ac935187732c827ee))

## [0.7.7](https://github.com/CSKU-Lab/go-grader/compare/v0.7.6...v0.7.7) (2026-07-06)


### Bug Fixes

* **worker:** bound grade result to broker message limit ([fa23ecb](https://github.com/CSKU-Lab/go-grader/commit/fa23ecb1f43aa3dc7e6ff9b782c72cd7506f12e8))

## [0.7.6](https://github.com/CSKU-Lab/go-grader/compare/v0.7.5...v0.7.6) (2026-07-06)


### Bug Fixes

* **worker:** do not merge isolate stderr into program output ([81755f5](https://github.com/CSKU-Lab/go-grader/commit/81755f50b23293d6f23571ba19807aff1eb107b7))

## [0.7.5](https://github.com/CSKU-Lab/go-grader/compare/v0.7.4...v0.7.5) (2026-07-06)


### Bug Fixes

* **worker:** cap retained grade output per test case to stop OOM ([37209d1](https://github.com/CSKU-Lab/go-grader/commit/37209d16c2bd88f4fe8cd7f316bd5ce9e447e699))

## [0.7.4](https://github.com/CSKU-Lab/go-grader/compare/v0.7.3...v0.7.4) (2026-07-06)


### Bug Fixes

* **worker:** cap isolate output capture to stop OOM crash cascade ([aa92b96](https://github.com/CSKU-Lab/go-grader/commit/aa92b96f5d5912305058827d73bcf90da0b4614d))
* **worker:** enforce safe limits on run/generate path (CS-234) ([a3f80e9](https://github.com/CSKU-Lab/go-grader/commit/a3f80e954f8c9a4cd3e3b680d2960d5be5dda27e))

## [0.7.3](https://github.com/CSKU-Lab/go-grader/compare/v0.7.2...v0.7.3) (2026-07-01)


### Bug Fixes

* **worker:** recreate broadcast queue on reconnect to stop 404 spin ([dd82629](https://github.com/CSKU-Lab/go-grader/commit/dd826296dd47472e27d62689ccfae2b6275ff13c))

## [0.7.2](https://github.com/CSKU-Lab/go-grader/compare/v0.7.1...v0.7.2) (2026-07-01)


### Bug Fixes

* **grade:** bound grade fan-out to prevent OOM crash loop ([8f3da1c](https://github.com/CSKU-Lab/go-grader/commit/8f3da1c9ed4772a0c317d9353f610df35f11c727))

## [0.7.1](https://github.com/CSKU-Lab/go-grader/compare/v0.7.0...v0.7.1) (2026-06-25)


### Bug Fixes

* isolate max file size bug ([1a4da97](https://github.com/CSKU-Lab/go-grader/commit/1a4da9731379117cf82d0d5028dd16ff821e93e6))

# [0.7.0](https://github.com/CSKU-Lab/go-grader/compare/v0.6.0...v0.7.0) (2026-06-23)


### Bug Fixes

* **CS-107:** drop messages instead of requeuing on unrecoverable handler errors ([e1e5d03](https://github.com/CSKU-Lab/go-grader/commit/e1e5d0385d4f01ad7c7c6b898520db8d961f511e))


### Features

* **CS-217:** enforce system maximum safe limits when limit fields are zero or negative ([3e7302b](https://github.com/CSKU-Lab/go-grader/commit/3e7302bef798d2c831ee97df5042d3bdf6c33347))

# [0.6.0](https://github.com/CSKU-Lab/go-grader/compare/v0.5.0...v0.6.0) (2026-06-22)


### Features

* **CS-211:** regenerate genproto with Segment message in File ([8897d1e](https://github.com/CSKU-Lab/go-grader/commit/8897d1e7390b8c98ff08a1b74c0016eb7cbfc3ec))

# [0.5.0](https://github.com/CSKU-Lab/go-grader/compare/v0.4.0...v0.5.0) (2026-06-21)


### Bug Fixes

* **CS-209:** fix broadcast queue not reaching all workers ([7e7e2ec](https://github.com/CSKU-Lab/go-grader/commit/7e7e2eca0f3c0541fb4a540136af9d3c2c5f093d))


### Features

* **CS-197:** fall back to payload CompareScriptID when task has no compare script ([544c74a](https://github.com/CSKU-Lab/go-grader/commit/544c74a1197cc5d9833a277cbf8c643238820406))

# [0.4.0](https://github.com/CSKU-Lab/go-grader/compare/v0.3.5...v0.4.0) (2026-06-20)


### Features

* add workflow to auto-update isolate-with-compilers base image tag ([061e95b](https://github.com/CSKU-Lab/go-grader/commit/061e95b1279d480df2c2d733aaf921cee2e57dea))

## [0.3.5](https://github.com/CSKU-Lab/go-grader/compare/v0.3.4...v0.3.5) (2026-06-20)


### Bug Fixes

* guard against divide by zero when totalTestCases is 0 ([4445b1e](https://github.com/CSKU-Lab/go-grader/commit/4445b1ed532752d21f0596ea8d23bd40c1da85a0))

## [0.3.4](https://github.com/CSKU-Lab/go-grader/compare/v0.3.3...v0.3.4) (2026-06-20)


### Bug Fixes

* cleanup isolate box before init to handle crashed previous runs ([0945903](https://github.com/CSKU-Lab/go-grader/commit/0945903acaf2eea9fe29263d199b7a5e08cd468b))

## [0.3.3](https://github.com/CSKU-Lab/go-grader/compare/v0.3.2...v0.3.3) (2026-05-30)


### Bug Fixes

* restart consumers on RabbitMQ connection drop ([7e7a231](https://github.com/CSKU-Lab/go-grader/commit/7e7a231d11a59aa9bfd0458839cb48ad268af13a))

## [0.3.2](https://github.com/CSKU-Lab/go-grader/compare/v0.3.1...v0.3.2) (2026-05-23)


### Bug Fixes

* handle RabbitMQ connection drops with auto-reconnect ([fa2aaec](https://github.com/CSKU-Lab/go-grader/commit/fa2aaec3124fdda74100599db760b0216d40a958))

## [0.3.1](https://github.com/CSKU-Lab/go-grader/compare/v0.3.0...v0.3.1) (2026-05-20)


### Bug Fixes

* worker logging and master limit concurrency ([179e18b](https://github.com/CSKU-Lab/go-grader/commit/179e18bcc4201f0c2836f13e2b7af23e1d7756c3))
