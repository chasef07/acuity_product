# Changelog

## [3.12.2](https://github.com/chasef07/acuity_product/compare/v3.12.1...v3.12.2) (2027-01-01)


### Performance Improvements

* **calling:** answer unchanged softphone polls with one query ([#719](https://github.com/chasef07/acuity_product/issues/719)) ([d49757b](https://github.com/chasef07/acuity_product/commit/d49757b9cb921d86770df90a9133b085e5e88e28))
* **calling:** slow the softphone heartbeat without losing readiness ([#715](https://github.com/chasef07/acuity_product/issues/715)) ([aef8d35](https://github.com/chasef07/acuity_product/commit/aef8d35d291457eb109707d444395af0becf3ea6))

## [3.12.1](https://github.com/chasef07/acuity_product/compare/v3.12.0...v3.12.1) (2026-12-30)


### Bug Fixes

* **web:** update better-auth to 1.7.16 and es-toolkit to 1.53.1 ([#714](https://github.com/chasef07/acuity_product/issues/714)) ([a79da40](https://github.com/chasef07/acuity_product/commit/a79da40fb1c74b3329859dcee13e7b0877679b47))


### Performance Improvements

* **deploy:** roll out backend services in parallel ([#717](https://github.com/chasef07/acuity_product/issues/717)) ([7fe20dc](https://github.com/chasef07/acuity_product/commit/7fe20dc05518f83130dd5edf64756beb145928a4))

## [3.12.0](https://github.com/chasef07/acuity_product/compare/v3.11.6...v3.12.0) (2026-12-20)


### Features

* **marketing:** bring Who We Are, the blog, and Security onto the platform design ([#696](https://github.com/chasef07/acuity_product/issues/696)) ([4e4345d](https://github.com/chasef07/acuity_product/commit/4e4345d8db65db9c00375badf85de3b06e163f51))
* **marketing:** rebuild the integrations pages and remove Stedi ([#694](https://github.com/chasef07/acuity_product/issues/694)) ([c9467ab](https://github.com/chasef07/acuity_product/commit/c9467ab5cf7bc36ad92f396e8e2f158d10f17aa8))
* **web:** make closing Tasks the path of least resistance ([#693](https://github.com/chasef07/acuity_product/issues/693)) ([320c933](https://github.com/chasef07/acuity_product/commit/320c9337363722dbbd57dd142825269f7663602e))

## [3.11.6](https://github.com/chasef07/acuity_product/compare/v3.11.5...v3.11.6) (2026-12-18)


### Bug Fixes

* **web:** release Node.js 26.15.1 security update (CVE-2026-143945) ([9ca18f6](https://github.com/chasef07/acuity_product/commit/9ca18f6e73bbb2b0bc638622f706b109238cd94b))

## [3.11.5](https://github.com/chasef07/acuity_product/compare/v3.11.4...v3.11.5) (2026-12-17)


### Bug Fixes

* **portal:** keep the Work list from getting stuck on old data ([#684](https://github.com/chasef07/acuity_product/issues/684)) ([ff48c59](https://github.com/chasef07/acuity_product/commit/ff48c59ee5f982e45e894605c3ddf8dc4b678a97))
* **workspace:** keep the patient readable in the phone top bar ([#685](https://github.com/chasef07/acuity_product/issues/685)) ([0a2b3ad](https://github.com/chasef07/acuity_product/commit/0a2b3ad3ea2e43a43381caaba9daec653e600339))

## [3.11.4](https://github.com/chasef07/acuity_product/compare/v3.11.3...v3.11.4) (2026-12-17)


### Bug Fixes

* **messaging:** show every picture in a patient's text ([#681](https://github.com/chasef07/acuity_product/issues/681)) ([8f39cc6](https://github.com/chasef07/acuity_product/commit/8f39cc626e971acff26d568ebdd8f5c302600971))

## [3.11.3](https://github.com/chasef07/acuity_product/compare/v3.11.2...v3.11.3) (2026-12-16)


### Performance Improvements

* **calling:** send the softphone state validator without losing the cached preflight ([#676](https://github.com/chasef07/acuity_product/issues/676)) ([c852e1c](https://github.com/chasef07/acuity_product/commit/c852e1c9d120884242a2df057ffb824f1e1fd4fe))

## [3.11.2](https://github.com/chasef07/acuity_product/compare/v3.11.1...v3.11.2) (2026-12-16)


### Bug Fixes

* **deps:** pin semver 6.3.2 and 7.8.6 for GHSA-rfgr-cjwv-66j6 ([#678](https://github.com/chasef07/acuity_product/issues/678)) ([d8e54ef](https://github.com/chasef07/acuity_product/commit/d8e54efa1220259e3cddd16cbc9e5b3370886835))

## [3.11.1](https://github.com/chasef07/acuity_product/compare/v3.11.0...v3.11.1) (2026-12-15)


### Bug Fixes

* **deps:** build with Go 1.27.5 to clear four standard library advisories ([#671](https://github.com/chasef07/acuity_product/issues/671)) ([a72a27f](https://github.com/chasef07/acuity_product/commit/a72a27fd6188243b4eec69155b74ff4fc33292fb))


### Performance Improvements

* **calling:** accept the softphone state validator in a preflight-cacheable header ([#675](https://github.com/chasef07/acuity_product/issues/675)) ([21fb8b7](https://github.com/chasef07/acuity_product/commit/21fb8b7a54c1bca1ccb05afd8e27460b1c9103bb))
* **worker:** poll slowly while every queue is quiet ([#674](https://github.com/chasef07/acuity_product/issues/674)) ([e0e6023](https://github.com/chasef07/acuity_product/commit/e0e6023e58a26a97866f0a9333d1325b6867b12b))

## [3.11.0](https://github.com/chasef07/acuity_product/compare/v3.10.0...v3.11.0) (2026-11-30)


### Features

* **marketing:** photo and long-exposure imagery for platform pages and stories ([#668](https://github.com/chasef07/acuity_product/issues/668)) ([4e441ad](https://github.com/chasef07/acuity_product/commit/4e441ad78d1d32744462ce71a780ce2a23efb0d0))

## [3.10.0](https://github.com/chasef07/acuity_product/compare/v3.9.0...v3.10.0) (2026-11-29)


### Features

* **marketing:** add the Acuity Teammates platform page ([#666](https://github.com/chasef07/acuity_product/issues/666)) ([1a22afb](https://github.com/chasef07/acuity_product/commit/1a22afb80c036fbd8f49b9e3f0ec7ca66cdc3563))

## [3.9.0](https://github.com/chasef07/acuity_product/compare/v3.8.0...v3.9.0) (2026-11-21)


### Features

* **analytics:** price GPT-6.1 Terra delegator usage alongside Luna ([#663](https://github.com/chasef07/acuity_product/issues/663)) ([6fe6320](https://github.com/chasef07/acuity_product/commit/6fe632018d575010de52220b9c80f6ea2c73df7a))
* **workspace:** newest-first Work rail with group filter, routed text replies, blocked senders, and close all ([#662](https://github.com/chasef07/acuity_product/issues/662)) ([5d247bd](https://github.com/chasef07/acuity_product/commit/5d247bdcc4a6cdd915e9d1779681710b78a92e0d))

## [3.8.0](https://github.com/chasef07/acuity_product/compare/v3.7.2...v3.8.0) (2026-11-21)


### Features

* **workspace:** count patients who need attention and say Task created on AI calls ([#659](https://github.com/chasef07/acuity_product/issues/659)) ([1a3f77b](https://github.com/chasef07/acuity_product/commit/1a3f77b7d2f69483eb3aebdd45b9bf0a15d1c457))
* **workspace:** start the Work rail on Mine, with a footer link to everyone's patients ([#660](https://github.com/chasef07/acuity_product/issues/660)) ([21e9424](https://github.com/chasef07/acuity_product/commit/21e9424245de99cbf4b95a3025141876f5ce9045))

## [3.7.2](https://github.com/chasef07/acuity_product/compare/v3.7.1...v3.7.2) (2026-11-20)


### Bug Fixes

* **cost:** price gpt-live-1.1 voice minutes like gpt-live-1 ([#656](https://github.com/chasef07/acuity_product/issues/656)) ([262c5f4](https://github.com/chasef07/acuity_product/commit/262c5f43e27eaadad4737b9246cfe119347c678d))

## [3.7.1](https://github.com/chasef07/acuity_product/compare/v3.7.0...v3.7.1) (2026-11-20)


### Bug Fixes

* **workspace:** show open Tasks in the patient panel as empty circles ([#654](https://github.com/chasef07/acuity_product/issues/654)) ([b56d850](https://github.com/chasef07/acuity_product/commit/b56d8502c015c21ac1bee4bbd952b838b4189319))

## [3.7.0](https://github.com/chasef07/acuity_product/compare/v3.6.0...v3.7.0) (2026-11-20)


### Features

* re-land the post-3.5 Task and thread changes ([#646](https://github.com/chasef07/acuity_product/issues/646)) ([ea4541f](https://github.com/chasef07/acuity_product/commit/ea4541ff02adeca22486f14c3041240e80742313))
* **workspace:** patient-first Work tab, one acknowledgement a day, and search as you type ([#649](https://github.com/chasef07/acuity_product/issues/649)) ([46d12ed](https://github.com/chasef07/acuity_product/commit/46d12ed6dd507db178633ef169bf776c6eb5583c))


### Bug Fixes

* **calling:** let staff transfers dial while a ring window is ambiguous ([#653](https://github.com/chasef07/acuity_product/issues/653)) ([dff4519](https://github.com/chasef07/acuity_product/commit/dff451927372c05bf8c092b1dbdef7f2e125393d))

## [3.6.0](https://github.com/chasef07/acuity_product/compare/v3.5.0...v3.6.0) (2026-11-17)


### Features

* **calling:** tick off the patient's open Tasks when a connected call ends ([#640](https://github.com/chasef07/acuity_product/issues/640)) ([9e75f06](https://github.com/chasef07/acuity_product/commit/9e75f06e83484a44f6d36fe6525e3f972c39063f))
* **insurance:** export and update insurance lists from the operator command ([#644](https://github.com/chasef07/acuity_product/issues/644)) ([85bc953](https://github.com/chasef07/acuity_product/commit/85bc9531221eb423f595f8e40af4c958e9d73d3f))
* **thread:** show each call as one line with its outcome and add thread tabs ([#639](https://github.com/chasef07/acuity_product/issues/639)) ([1387987](https://github.com/chasef07/acuity_product/commit/13879877cf8ce7d334d66c4a04fe11265af39ce9))
* **work:** record why a Task closed ([#633](https://github.com/chasef07/acuity_product/issues/633)) ([f07c040](https://github.com/chasef07/acuity_product/commit/f07c040ed723557ee801aea90d11569cbeec309a))
* **workspace:** list patients instead of Tasks in the Work sidebar ([#641](https://github.com/chasef07/acuity_product/issues/641)) ([5654493](https://github.com/chasef07/acuity_product/commit/56544936c55e2e5994b0107f82a5646510c33277))
* **workspace:** show the patient's open Tasks beside every conversation and call ([#638](https://github.com/chasef07/acuity_product/issues/638)) ([9a60a53](https://github.com/chasef07/acuity_product/commit/9a60a53a35fbb4f6f3684947a05f0912a0576271))


### Bug Fixes

* **deps:** build with Go 1.27.4 to clear GO-2026-6859 ([#643](https://github.com/chasef07/acuity_product/issues/643)) ([7a121a8](https://github.com/chasef07/acuity_product/commit/7a121a81d04e69390cea6467d770c9064f435cb0))
* **deps:** upgrade Next.js to 16.4.5 to clear GHSA-mfr8-8qww-v76h ([#647](https://github.com/chasef07/acuity_product/issues/647)) ([a433477](https://github.com/chasef07/acuity_product/commit/a43347700ce3f214df31dcbb76296fa4efca7f75))
* **work:** close text reviews as expired after 120 hours ([#637](https://github.com/chasef07/acuity_product/issues/637)) ([b33a8ed](https://github.com/chasef07/acuity_product/commit/b33a8edee907ce7c74a2eec0b84bda2fa06ce31c))
* **work:** give every missed call and voicemail its own recovery Task ([#634](https://github.com/chasef07/acuity_product/issues/634)) ([e8d64ac](https://github.com/chasef07/acuity_product/commit/e8d64ac8b99df8a4d89c2373a13552d1360d1f46))


### Reverts

* hold the post-3.5 Task and thread changes for a later release ([#645](https://github.com/chasef07/acuity_product/issues/645)) ([8c63fce](https://github.com/chasef07/acuity_product/commit/8c63fce54e90d0c20fb590a7c95945a56335dc65))

## [3.5.0](https://github.com/chasef07/acuity_product/compare/v3.4.0...v3.5.0) (2026-11-10)


### Features

* **deploy:** deploy every verified merge to staging before production ([#636](https://github.com/chasef07/acuity_product/issues/636)) ([378775a](https://github.com/chasef07/acuity_product/commit/378775a6470ac59924050a69cbcbea06733da5b4))
* **deploy:** keep production URLs and people out of a staging release ([#632](https://github.com/chasef07/acuity_product/issues/632)) ([f13b3c7](https://github.com/chasef07/acuity_product/commit/f13b3c7f48286f766146b13cca7484b60b154c9d))

## [3.4.0](https://github.com/chasef07/acuity_product/compare/v3.3.2...v3.4.0) (2026-11-10)


### Features

* **tasks:** load the task responsibility roster on every release ([#630](https://github.com/chasef07/acuity_product/issues/630)) ([611b666](https://github.com/chasef07/acuity_product/commit/611b666fe4efa6f7633f5dfb68a709d4db8a204d))


### Bug Fixes

* **migrations:** index the command dependency key so 0120's delete finishes ([#628](https://github.com/chasef07/acuity_product/issues/628)) ([0b205bb](https://github.com/chasef07/acuity_product/commit/0b205bb2e2d6275eecd5c8e20663e5b3cb1a42b8))
* **work:** retire open review Tasks that no staff folder shows ([#629](https://github.com/chasef07/acuity_product/issues/629)) ([d898a58](https://github.com/chasef07/acuity_product/commit/d898a588fabb6f4555ace1a430d1746889186cf3))

## [3.3.2](https://github.com/chasef07/acuity_product/compare/v3.3.1...v3.3.2) (2026-11-07)


### Bug Fixes

* close six calling, scorecard, and Task bugs from the code audit ([#626](https://github.com/chasef07/acuity_product/issues/626)) ([fe9d0ec](https://github.com/chasef07/acuity_product/commit/fe9d0ec71d5a8fde5bddd1c36a89b42b47b75cff))

## [3.3.1](https://github.com/chasef07/acuity_product/compare/v3.3.0...v3.3.1) (2026-11-05)


### Bug Fixes

* **calling,messaging:** end rejected outbound Bridges and keep outages out of denials ([#619](https://github.com/chasef07/acuity_product/issues/619)) ([725a88e](https://github.com/chasef07/acuity_product/commit/725a88e1a3b9019d787bcc5f2b97fd5cbd00eeaa))
* **deploy:** roll back when the worker does not become ready ([#624](https://github.com/chasef07/acuity_product/issues/624)) ([c678b23](https://github.com/chasef07/acuity_product/commit/c678b23cabd988c0930e3d1e32c3ac0e758c26d5))

## [3.3.0](https://github.com/chasef07/acuity_product/compare/v3.2.2...v3.3.0) (2026-11-04)


### Features

* **analytics:** accept jury call labels and leave unlabeled calls out of label shares ([#613](https://github.com/chasef07/acuity_product/issues/613)) ([c7b3672](https://github.com/chasef07/acuity_product/commit/c7b367240bba564333d49a2f93d968c2268a467d))
* **analytics:** show resolution over time, overall and by intent ([#614](https://github.com/chasef07/acuity_product/issues/614)) ([3eaa67f](https://github.com/chasef07/acuity_product/commit/3eaa67fe5d67d39f6ecee948d73f353f3d00bcb8))


### Bug Fixes

* **e2e:** start the portal server directly so the harness stops it ([#615](https://github.com/chasef07/acuity_product/issues/615)) ([9475a7a](https://github.com/chasef07/acuity_product/commit/9475a7a81f96e34b8d308eeeedc1cdd932fe9d10))

## [3.2.2](https://github.com/chasef07/acuity_product/compare/v3.2.1...v3.2.2) (2026-11-02)


### Bug Fixes

* **workspace:** tighten the staff texting thread, header, and Texts list ([#609](https://github.com/chasef07/acuity_product/issues/609)) ([0c09c44](https://github.com/chasef07/acuity_product/commit/0c09c440b4acaab987b52f40f8fe354dd6d80f7a))

## [3.2.1](https://github.com/chasef07/acuity_product/compare/v3.2.0...v3.2.1) (2026-11-02)


### Bug Fixes

* **messaging:** copy patient MMS photos up to 5 MiB and show them inline ([#607](https://github.com/chasef07/acuity_product/issues/607)) ([0ef2729](https://github.com/chasef07/acuity_product/commit/0ef27297724713a722b171230e9fd1a747cebd98))

## [3.2.0](https://github.com/chasef07/acuity_product/compare/v3.1.0...v3.2.0) (2026-11-02)


### Features

* **deploy:** apply production provisioning on every release ([#605](https://github.com/chasef07/acuity_product/issues/605)) ([6d4a7a5](https://github.com/chasef07/acuity_product/commit/6d4a7a5446d9b8adeea19be1ef907c2f86f76c8b))

## [3.1.0](https://github.com/chasef07/acuity_product/compare/v3.0.0...v3.1.0) (2026-10-31)


### Features

* **insurance:** fix calls whose insurance is missing from the list on Home ([#602](https://github.com/chasef07/acuity_product/issues/602)) ([39c7629](https://github.com/chasef07/acuity_product/commit/39c7629a472c4f73cdcf2b2976e5bcffc4018877))

## [3.0.0](https://github.com/chasef07/acuity_product/compare/v2.10.0...v3.0.0) (2026-10-31)


### ⚠ BREAKING CHANGES

* **insurance:** simplify the insurance list to catalog v2 and rework its editor ([#601](https://github.com/chasef07/acuity_product/issues/601))

### Features

* **insurance:** simplify the insurance list to catalog v2 and rework its editor ([#601](https://github.com/chasef07/acuity_product/issues/601)) ([6a31d58](https://github.com/chasef07/acuity_product/commit/6a31d5812cc27d29a8a905043b86d2978ff0dadc))

## [2.10.0](https://github.com/chasef07/acuity_product/compare/v2.9.0...v2.10.0) (2026-10-31)


### Features

* **insurance:** edit and publish an office's insurance list in Manage agent ([#598](https://github.com/chasef07/acuity_product/issues/598)) ([9fb3bfa](https://github.com/chasef07/acuity_product/commit/9fb3bfa29aa8be2c4e7dfebb22b25f4b05030af1))
* **insurance:** show insurance list history and restore an earlier version ([#599](https://github.com/chasef07/acuity_product/issues/599)) ([486941a](https://github.com/chasef07/acuity_product/commit/486941a6ccd5a6bb1f3908939e0fc85e7f0e5b0a))

## [2.9.0](https://github.com/chasef07/acuity_product/compare/v2.8.0...v2.9.0) (2026-10-30)


### Features

* **calling:** reject illegal Call and CallLeg moves in the database ([#536](https://github.com/chasef07/acuity_product/issues/536)) ([ae251c0](https://github.com/chasef07/acuity_product/commit/ae251c0b27745bbae07ecdc59ddddee88d371b22))
* **insurance:** publish insurance list revisions checked by the middleware ([#591](https://github.com/chasef07/acuity_product/issues/591)) ([1f90eb5](https://github.com/chasef07/acuity_product/commit/1f90eb5f74b1ebf2f810369e67a2134cb42f2aa2))
* **web:** show speaking and teaching on Who We Are ([#590](https://github.com/chasef07/acuity_product/issues/590)) ([0dcf6b4](https://github.com/chasef07/acuity_product/commit/0dcf6b4d367bb31e4b37f32092294e35321480d3))

## [2.8.0](https://github.com/chasef07/acuity_product/compare/v2.7.0...v2.8.0) (2026-10-30)


### Features

* **scorecard:** support the typesafe-scorecard-v11 jury ([#592](https://github.com/chasef07/acuity_product/issues/592)) ([4d7a787](https://github.com/chasef07/acuity_product/commit/4d7a7875da27a2a39b6e78257af59b50b9d38896))

## [2.7.0](https://github.com/chasef07/acuity_product/compare/v2.6.0...v2.7.0) (2026-10-30)


### Features

* **scorecard:** support the typesafe-scorecard-v10 jury ([#588](https://github.com/chasef07/acuity_product/issues/588)) ([5a268b9](https://github.com/chasef07/acuity_product/commit/5a268b9526e7aea9af0f4b57953ff251c0a99284))

## [2.6.0](https://github.com/chasef07/acuity_product/compare/v2.5.0...v2.6.0) (2026-10-29)


### Features

* **blog:** publish the Abita Eye Group case study and lighten post pages ([#586](https://github.com/chasef07/acuity_product/issues/586)) ([255f9be](https://github.com/chasef07/acuity_product/commit/255f9be743b075637b9179fbc3af5913893cdd6e))

## [2.5.0](https://github.com/chasef07/acuity_product/compare/v2.4.0...v2.5.0) (2026-10-29)


### Features

* **knowledge:** show and highlight the caller's unanswered question ([#582](https://github.com/chasef07/acuity_product/issues/582)) ([66ba21c](https://github.com/chasef07/acuity_product/commit/66ba21c34475a7261d324e7cab2be0d925204e19))

## [2.4.0](https://github.com/chasef07/acuity_product/compare/v2.3.0...v2.4.0) (2026-10-29)


### Features

* **scorecard:** support the typesafe-scorecard-v9 jury ([#583](https://github.com/chasef07/acuity_product/issues/583)) ([8a472de](https://github.com/chasef07/acuity_product/commit/8a472de2ba536951a6b345a5271290093379f153))

## [2.3.0](https://github.com/chasef07/acuity_product/compare/v2.2.0...v2.3.0) (2026-10-28)


### Features

* **knowledge:** list calls that need knowledge on All offices ([#580](https://github.com/chasef07/acuity_product/issues/580)) ([c185008](https://github.com/chasef07/acuity_product/commit/c18500868a0aa822e17ac7bd903ecdb89010da9e))

## [2.2.0](https://github.com/chasef07/acuity_product/compare/v2.1.0...v2.2.0) (2026-10-28)


### Features

* **knowledge:** fix calls that need knowledge from the Home page ([#578](https://github.com/chasef07/acuity_product/issues/578)) ([3c04292](https://github.com/chasef07/acuity_product/commit/3c04292c2fec9a3a441067285bb053e74e5c2510))
* **web:** platform pages, mega menu, case cards, blog redesign and social cards ([#577](https://github.com/chasef07/acuity_product/issues/577)) ([dfbaf45](https://github.com/chasef07/acuity_product/commit/dfbaf452bb56277bb30ddf7c34b7baf8adf4e86a))

## [2.1.0](https://github.com/chasef07/acuity_product/compare/v2.0.1...v2.1.0) (2026-10-28)


### Features

* **analytics:** Call volume page and booking-by-intent trend ([#572](https://github.com/chasef07/acuity_product/issues/572)) ([bdaac0c](https://github.com/chasef07/acuity_product/commit/bdaac0c46622d6e94d1adf19de0f1436280a4441))


### Bug Fixes

* **analytics:** bucket every portal report by Eastern day ([#570](https://github.com/chasef07/acuity_product/issues/570)) ([5745a06](https://github.com/chasef07/acuity_product/commit/5745a069b3fc7c77c88ef7d254bfe12ab39c86fb))
* **auth:** upgrade better-auth to 1.7.14 for the sign-in advisories ([#574](https://github.com/chasef07/acuity_product/issues/574)) ([be931c7](https://github.com/chasef07/acuity_product/commit/be931c7213312ef2a805d175eb81afddd00f00cf))
* **web:** drop the Optional tags from the agent tools list ([#571](https://github.com/chasef07/acuity_product/issues/571)) ([464bf33](https://github.com/chasef07/acuity_product/commit/464bf336bc6e5e0d1a94be849c662d254457a626))

## [2.0.1](https://github.com/chasef07/acuity_product/compare/v2.0.0...v2.0.1) (2026-10-27)


### Bug Fixes

* **web:** use one access-denied predicate for portal failures ([#567](https://github.com/chasef07/acuity_product/issues/567)) ([2cb99f2](https://github.com/chasef07/acuity_product/commit/2cb99f2b63ed5ed69d2d17624d81777d65ef01e7))

## [2.0.0](https://github.com/chasef07/acuity_product/compare/v1.49.0...v2.0.0) (2026-10-27)


### ⚠ BREAKING CHANGES

* **knowledge:** retire office knowledge search and embeddings ([#566](https://github.com/chasef07/acuity_product/issues/566))

### Features

* **web:** Inter on Windows and Linux, and a 1.75 icon stroke ([#564](https://github.com/chasef07/acuity_product/issues/564)) ([6a5446b](https://github.com/chasef07/acuity_product/commit/6a5446bb1f4c909c8d8fa6d0c9942ae53c257433))


### Code Refactoring

* **knowledge:** retire office knowledge search and embeddings ([#566](https://github.com/chasef07/acuity_product/issues/566)) ([5d09199](https://github.com/chasef07/acuity_product/commit/5d091991e546ae92c6b5a76d3970a5b0b0d406f6))

## [1.49.0](https://github.com/chasef07/acuity_product/compare/v1.48.0...v1.49.0) (2026-10-26)


### Features

* **knowledge-import:** publish updates to offices that already have knowledge ([#562](https://github.com/chasef07/acuity_product/issues/562)) ([f1e0ca9](https://github.com/chasef07/acuity_product/commit/f1e0ca9456aaa36d377c6eac0e8948acc67c45f1))
* **knowledge:** allow markdown in office knowledge entries and preview titles as headings ([#561](https://github.com/chasef07/acuity_product/issues/561)) ([7f9a5ee](https://github.com/chasef07/acuity_product/commit/7f9a5ee95cc48476148333c16fbaf66e389a3050))

## [1.48.0](https://github.com/chasef07/acuity_product/compare/v1.47.0...v1.48.0) (2026-10-25)


### Features

* **knowledge:** show staff what Abita sees and cap office knowledge at 20,000 characters ([#556](https://github.com/chasef07/acuity_product/issues/556)) ([f55e529](https://github.com/chasef07/acuity_product/commit/f55e5296071e862774cbdcfa199c3fb565147ca8))


### Bug Fixes

* **analytics:** precompute per-call AI analytics facts so 30-day summaries fit the budget ([#558](https://github.com/chasef07/acuity_product/issues/558)) ([d96b6c3](https://github.com/chasef07/acuity_product/commit/d96b6c31ee5d900107fb3f1d3ea8adb94d2ddd4b))

## [1.47.0](https://github.com/chasef07/acuity_product/compare/v1.46.2...v1.47.0) (2026-10-25)


### Features

* **knowledge:** let Abita read an office's whole active knowledge revision (ACU-187) ([#555](https://github.com/chasef07/acuity_product/issues/555)) ([0f919f3](https://github.com/chasef07/acuity_product/commit/0f919f3448e005c5ddb7eb1168a451bc2480691e))


### Performance Improvements

* **humancalling:** bound stale CallLeg reconciliation to live candidates ([#557](https://github.com/chasef07/acuity_product/issues/557)) ([50b4e89](https://github.com/chasef07/acuity_product/commit/50b4e892b7109a8088247dcef29d78cb5a50e175))

## [1.46.2](https://github.com/chasef07/acuity_product/compare/v1.46.1...v1.46.2) (2026-10-23)


### Bug Fixes

* **deps:** move runtimes to Node 26, pnpm 12, and Go 1.27 ([32a44cc](https://github.com/chasef07/acuity_product/commit/32a44cc5ea181b633739b95bc622603616d19148))
* **deps:** pin zod 4.6.7 for GHSA-mrhx-c7xc-m3w5 ([#545](https://github.com/chasef07/acuity_product/issues/545)) ([3139374](https://github.com/chasef07/acuity_product/commit/31393743b5f19df8eb30560d80a3520f03513354))

## [1.46.1](https://github.com/chasef07/acuity_product/compare/v1.46.0...v1.46.1) (2026-10-22)


### Bug Fixes

* **calling:** fence softphone results by lease, Call, and leg identity ([#540](https://github.com/chasef07/acuity_product/issues/540)) ([261727d](https://github.com/chasef07/acuity_product/commit/261727d63b2af15471957a0a6df64767e104113e))
* **calling:** keep a stopped softphone from touching media after a fenced takeover ([#541](https://github.com/chasef07/acuity_product/issues/541)) ([a163707](https://github.com/chasef07/acuity_product/commit/a163707593da0656f5aea4ae6cee2fa6216e2cba))

## [1.46.0](https://github.com/chasef07/acuity_product/compare/v1.45.1...v1.46.0) (2026-10-22)


### Features

* **marketing:** add LiveKit and ModMed partners and tighten integrations SEO ([#518](https://github.com/chasef07/acuity_product/issues/518)) ([43c99b5](https://github.com/chasef07/acuity_product/commit/43c99b559e80b370baefbc5fdf810a303fc00e6d))
* **web:** one vocabulary for generated enum labels, formatters, and portal failures ([#538](https://github.com/chasef07/acuity_product/issues/538)) ([1ba01c4](https://github.com/chasef07/acuity_product/commit/1ba01c478ee1a50d38b561409c1397337790f7e4))


### Bug Fixes

* **calling:** close client-state types, keep historical bridges to their Call, and quarantine outbound Calls ([#539](https://github.com/chasef07/acuity_product/issues/539)) ([3affc15](https://github.com/chasef07/acuity_product/commit/3affc153e0342dc7f182c7502c3cd64fc73e01dc))

## [1.45.1](https://github.com/chasef07/acuity_product/compare/v1.45.0...v1.45.1) (2026-10-22)


### Bug Fixes

* **calling:** advance Call versions and send calling hints from the database ([#527](https://github.com/chasef07/acuity_product/issues/527)) ([9dea578](https://github.com/chasef07/acuity_product/commit/9dea578c6a2130e3372494f270d7abe19482da1a))
* **calling:** derive the Calling state ETag from one batched read of the body ([#529](https://github.com/chasef07/acuity_product/issues/529)) ([f92a4ff](https://github.com/chasef07/acuity_product/commit/f92a4ff0bc8f92a9794e409548ad1029524bf26f))
* **calling:** route provider facts through one total table with typed client-state kinds ([#531](https://github.com/chasef07/acuity_product/issues/531)) ([95eaf47](https://github.com/chasef07/acuity_product/commit/95eaf475b07c6d995e6fb1e155bf227b32eec9b2))
* **calling:** stop late failures from rewriting Call outcomes and ENDED legs ([#526](https://github.com/chasef07/acuity_product/issues/526)) ([b5cde2c](https://github.com/chasef07/acuity_product/commit/b5cde2c1577436feb9366bd5d60606c58e6d6b2a))
* **deps:** upgrade Next.js to 16.4.1 for GHSA-2464-fhr4-w9xw ([#530](https://github.com/chasef07/acuity_product/issues/530)) ([6f63691](https://github.com/chasef07/acuity_product/commit/6f63691daac4ce138e5de1eb4b6cd991aae76236))

## [1.45.0](https://github.com/chasef07/acuity_product/compare/v1.44.1...v1.45.0) (2026-10-22)


### Features

* **calling:** observe illegal CallLeg and Call outcome moves ([#524](https://github.com/chasef07/acuity_product/issues/524)) ([0290ea2](https://github.com/chasef07/acuity_product/commit/0290ea2cff771e5d47f086c40ac960bf8d62baef))


### Bug Fixes

* **calling:** classify call state in one view that every reader uses ([#523](https://github.com/chasef07/acuity_product/issues/523)) ([7fc8892](https://github.com/chasef07/acuity_product/commit/7fc8892dfb6bf0433b4b507ea0c476e4dd617b18))

## [1.44.1](https://github.com/chasef07/acuity_product/compare/v1.44.0...v1.44.1) (2026-10-21)


### Bug Fixes

* **api:** publish one CallState schema for every call state ([#517](https://github.com/chasef07/acuity_product/issues/517)) ([b335456](https://github.com/chasef07/acuity_product/commit/b3354564374ee5cdf4ea0119381af446ade226c4))
* build with Go 1.26.10 and keep the Home mark animating every day ([#520](https://github.com/chasef07/acuity_product/issues/520)) ([628bc43](https://github.com/chasef07/acuity_product/commit/628bc4313d33995f2ca2ee58e938da07b80f7a8d))
* **database:** run integration tests as runtime roles and grant worker office-route reads ([#521](https://github.com/chasef07/acuity_product/issues/521)) ([4e3a010](https://github.com/chasef07/acuity_product/commit/4e3a010cb975047a92f9a5a17690d7aa30c0d885))

## [1.44.0](https://github.com/chasef07/acuity_product/compare/v1.43.2...v1.44.0) (2026-10-20)


### Features

* **breakdowns:** select calls from a call-flow Sankey ([#516](https://github.com/chasef07/acuity_product/issues/516)) ([c6e367b](https://github.com/chasef07/acuity_product/commit/c6e367b2fc4b3e6910a162cd7ea79eae3c84c66d))


### Bug Fixes

* **calling:** stabilize state validators and remove unused access paths ([#513](https://github.com/chasef07/acuity_product/issues/513)) ([9bfb1f8](https://github.com/chasef07/acuity_product/commit/9bfb1f8931d8f649e7bf48029664bf9c451b2a6e))

## [1.43.2](https://github.com/chasef07/acuity_product/compare/v1.43.1...v1.43.2) (2026-10-19)


### Bug Fixes

* **calls:** keep Command Center stable during live updates ([#512](https://github.com/chasef07/acuity_product/issues/512)) ([8641b63](https://github.com/chasef07/acuity_product/commit/8641b63804cb608a5f509cdab003b321892596d8))

## [1.43.1](https://github.com/chasef07/acuity_product/compare/v1.43.0...v1.43.1) (2026-10-19)


### Bug Fixes

* **calls:** keep live updates without loading flashes ([#510](https://github.com/chasef07/acuity_product/issues/510)) ([cefb93f](https://github.com/chasef07/acuity_product/commit/cefb93f3f22bae2f41f4955b47798153ec6814df))

## [1.43.0](https://github.com/chasef07/acuity_product/compare/v1.42.3...v1.43.0) (2026-10-18)


### Features

* **workspace:** refresh Home greeting and simplify agent details ([#508](https://github.com/chasef07/acuity_product/issues/508)) ([7124fb1](https://github.com/chasef07/acuity_product/commit/7124fb111099271fab5f5ec10cc2686a2a6e13d6))

## [1.42.3](https://github.com/chasef07/acuity_product/compare/v1.42.2...v1.42.3) (2026-10-18)


### Bug Fixes

* restore caller sentiment in v8 evaluations ([#504](https://github.com/chasef07/acuity_product/issues/504)) ([d4b4a6b](https://github.com/chasef07/acuity_product/commit/d4b4a6b7eacfc59e96f681dad8e5f05176b558cb))

## [1.42.2](https://github.com/chasef07/acuity_product/compare/v1.42.1...v1.42.2) (2026-10-18)


### Bug Fixes

* **ci:** sync generated API and inline Home date tests ([#502](https://github.com/chasef07/acuity_product/issues/502)) ([c7090ab](https://github.com/chasef07/acuity_product/commit/c7090ab3a4dc2772fadc4cfd8b224cf5ab0f8204))
* simplify staff call details and workspace headers ([#501](https://github.com/chasef07/acuity_product/issues/501)) ([c2c9654](https://github.com/chasef07/acuity_product/commit/c2c965459daadaf3107e130fafe7c029436dc79d))

## [1.42.1](https://github.com/chasef07/acuity_product/compare/v1.42.0...v1.42.1) (2026-10-17)


### Bug Fixes

* keep call judging in S2S and remove Product inference ([252e4dc](https://github.com/chasef07/acuity_product/commit/252e4dc8020d131beb7fc7d1084dd1ca8c9636e6))

## [1.42.0](https://github.com/chasef07/acuity_product/compare/v1.41.0...v1.42.0) (2026-10-17)


### Features

* add sidebar analytics and call scorecard flows ([#497](https://github.com/chasef07/acuity_product/issues/497)) ([16a7c7a](https://github.com/chasef07/acuity_product/commit/16a7c7ad52792c8b89c7c126b1b1a44b496e68ad))

## [1.41.0](https://github.com/chasef07/acuity_product/compare/v1.40.0...v1.41.0) (2026-10-17)


### Features

* **scorecard:** support six failure judges ([#495](https://github.com/chasef07/acuity_product/issues/495)) ([533872a](https://github.com/chasef07/acuity_product/commit/533872a41fe8d32651db98904e81536beb94d49e))

## [1.40.0](https://github.com/chasef07/acuity_product/compare/v1.39.1...v1.40.0) (2026-10-16)


### Features

* **portal:** open on the agent Home, move tasks to Work, and stop the loading flash ([#477](https://github.com/chasef07/acuity_product/issues/477)) ([49fe22b](https://github.com/chasef07/acuity_product/commit/49fe22baabb4302659cea8eed8cbb806779a2266))

## [1.39.1](https://github.com/chasef07/acuity_product/compare/v1.39.0...v1.39.1) (2026-10-16)


### Performance Improvements

* **access:** resolve Platform Operator status with one lookup ([#489](https://github.com/chasef07/acuity_product/issues/489)) ([8c7fe24](https://github.com/chasef07/acuity_product/commit/8c7fe246bc01754aca963499c0f81431db303864))

## [1.39.0](https://github.com/chasef07/acuity_product/compare/v1.38.2...v1.39.0) (2026-10-15)


### Features

* **calling:** South Florida after-hours voicemail emergency number, drop Tampa on-call number ([#486](https://github.com/chasef07/acuity_product/issues/486)) ([2b5eae9](https://github.com/chasef07/acuity_product/commit/2b5eae937a85f43946e79f5c609c2a15a0872e87))

## [1.38.2](https://github.com/chasef07/acuity_product/compare/v1.38.1...v1.38.2) (2026-10-15)


### Bug Fixes

* **calling:** classify late bridged and ringtone facts after hangup as obsolete ([#483](https://github.com/chasef07/acuity_product/issues/483)) ([8842908](https://github.com/chasef07/acuity_product/commit/8842908cc7341adc702cba29d2f0f2f2db828d0f))
* **calling:** reclaim this browser's own softphone lease after it lapses during sleep ([#484](https://github.com/chasef07/acuity_product/issues/484)) ([3b08414](https://github.com/chasef07/acuity_product/commit/3b084145e62a6f1b9615ed0bd55fc1c955fa0eab))

## [1.38.1](https://github.com/chasef07/acuity_product/compare/v1.38.0...v1.38.1) (2026-10-14)


### Bug Fixes

* **work:** grant portal UPDATE on task interactions so new Tasks can be created ([#478](https://github.com/chasef07/acuity_product/issues/478)) ([594c10b](https://github.com/chasef07/acuity_product/commit/594c10bdf03256cc74f7ff3b9e7df6b00672d611))

## [1.38.0](https://github.com/chasef07/acuity_product/compare/v1.37.0...v1.38.0) (2026-10-14)


### Features

* **knowledge:** keep Publish beside search and show how many edits it sends ([#472](https://github.com/chasef07/acuity_product/issues/472)) ([7d1f495](https://github.com/chasef07/acuity_product/commit/7d1f4955916761967900d4f764d7c261bb1afabc))
* **tasks:** keep one open item per caller across Tasks and Missed Calls ([#471](https://github.com/chasef07/acuity_product/issues/471)) ([06bb4b3](https://github.com/chasef07/acuity_product/commit/06bb4b33fc81afe5b49eaf14624362d3d988e5c5))

## [1.37.0](https://github.com/chasef07/acuity_product/compare/v1.36.0...v1.37.0) (2026-10-13)


### Features

* **calling:** measure whether each calling change arrived by hint or by poll ([#467](https://github.com/chasef07/acuity_product/issues/467)) ([6a467a7](https://github.com/chasef07/acuity_product/commit/6a467a747703fd5d6bc1e5b470f1fd235ef340ba))


### Bug Fixes

* **calling:** apply Telnyx receipts concurrently per call session ([#466](https://github.com/chasef07/acuity_product/issues/466)) ([810bda5](https://github.com/chasef07/acuity_product/commit/810bda570338921fd396f72221fd3e234fbe8076))
* **calling:** stop locking staff out on DB errors and lost softphone leases ([#464](https://github.com/chasef07/acuity_product/issues/464)) ([93624e9](https://github.com/chasef07/acuity_product/commit/93624e92c850b37633edfa69bf5051a0d0bca25c))


### Performance Improvements

* **calling:** index the /v1/calling/state validator reads ([#463](https://github.com/chasef07/acuity_product/issues/463)) ([1fb5d88](https://github.com/chasef07/acuity_product/commit/1fb5d88ea611eb92a4c0697c594bda46531b285b))
* **calling:** push calling-state hints and poll idle softphones every 10s ([#425](https://github.com/chasef07/acuity_product/issues/425)) ([a06c574](https://github.com/chasef07/acuity_product/commit/a06c57450e4ff8cdd58c41b1e7653cacae14a86b))

## [1.36.0](https://github.com/chasef07/acuity_product/compare/v1.35.0...v1.36.0) (2026-10-13)


### Features

* **call-review:** let reviewers change answers after the judge is revealed ([#461](https://github.com/chasef07/acuity_product/issues/461)) ([51ed0f6](https://github.com/chasef07/acuity_product/commit/51ed0f664a3e13e1316f40f376d59a1d7f45d281))

## [1.35.0](https://github.com/chasef07/acuity_product/compare/v1.34.1...v1.35.0) (2026-10-13)


### Features

* **scorecard:** v7 judge questions, per-caller booking conversion, code checks, and 4 PM ET review days ([#459](https://github.com/chasef07/acuity_product/issues/459)) ([c65b777](https://github.com/chasef07/acuity_product/commit/c65b77767cc86ac070f03a5afca43b19d940a692))

## [1.34.1](https://github.com/chasef07/acuity_product/compare/v1.34.0...v1.34.1) (2026-10-13)


### Bug Fixes

* **knowledge:** stop the 3s search timeout from cutting off Portal publishes ([#457](https://github.com/chasef07/acuity_product/issues/457)) ([784242b](https://github.com/chasef07/acuity_product/commit/784242b0445a135f01e8848cae39b05f2e665d71))

## [1.34.0](https://github.com/chasef07/acuity_product/compare/v1.33.0...v1.34.0) (2026-10-13)


### Features

* **knowledge:** show office knowledge history and restore an earlier version ([#456](https://github.com/chasef07/acuity_product/issues/456)) ([74858e4](https://github.com/chasef07/acuity_product/commit/74858e42186069830d67563d289da1e2b48fb4d8))


### Bug Fixes

* **tasks:** match AI task caller names case-insensitively ([#455](https://github.com/chasef07/acuity_product/issues/455)) ([9c0fa8f](https://github.com/chasef07/acuity_product/commit/9c0fa8fab4899bae4948845e7cb3be2bc3182c28))
* **tasks:** preserve authorization infrastructure errors ([#451](https://github.com/chasef07/acuity_product/issues/451)) ([8b8c929](https://github.com/chasef07/acuity_product/commit/8b8c929d814547baf733eac9bd09bb18654cbe31))
* **web:** reconnect stalled realtime streams ([#452](https://github.com/chasef07/acuity_product/issues/452)) ([eb050d9](https://github.com/chasef07/acuity_product/commit/eb050d9b298103858aec79776115e7e82fdb28ee))

## [1.33.0](https://github.com/chasef07/acuity_product/compare/v1.32.0...v1.33.0) (2026-10-12)


### Features

* **knowledge:** let staff publish office knowledge through the backend ([#447](https://github.com/chasef07/acuity_product/issues/447)) ([1cf848f](https://github.com/chasef07/acuity_product/commit/1cf848ffc7781f7180aa4b1fc4861ce40037d928))
* **web:** edit, add, and remove office knowledge entries in the Portal ([#449](https://github.com/chasef07/acuity_product/issues/449)) ([8db6313](https://github.com/chasef07/acuity_product/commit/8db6313451cef70c2878e100fa1901e74f0c4f11))

## [1.32.0](https://github.com/chasef07/acuity_product/compare/v1.31.0...v1.32.0) (2026-10-12)


### Features

* **manage-agent:** let staff explain a flagged call in a note ([#445](https://github.com/chasef07/acuity_product/issues/445)) ([9dc88d5](https://github.com/chasef07/acuity_product/commit/9dc88d540527e8f6fe4028d09a5f29f07ce836a0))


### Bug Fixes

* **knowledge:** correct North Miami Beach operating days ([#444](https://github.com/chasef07/acuity_product/issues/444)) ([26374a2](https://github.com/chasef07/acuity_product/commit/26374a26d29d35971175d280bb55f282c5adce87))

## [1.31.0](https://github.com/chasef07/acuity_product/compare/v1.30.0...v1.31.0) (2026-10-11)


### Features

* **scorecard:** yes/no scorecard, daily review golden set, and a weighted trust rule for the judge jury (ACU-99, ACU-93) ([#436](https://github.com/chasef07/acuity_product/issues/436)) ([de805a4](https://github.com/chasef07/acuity_product/commit/de805a4d9bc685d638bafe570a5ff7c93d1e88ba))
* **web:** white marketing site, editorial blog cards, and platform positioning ([#443](https://github.com/chasef07/acuity_product/issues/443)) ([6284274](https://github.com/chasef07/acuity_product/commit/628427466375806fb6550c7d91008665b6620326))

## [1.30.0](https://github.com/chasef07/acuity_product/compare/v1.29.0...v1.30.0) (2026-10-11)


### Features

* **web:** add the Name the Slot blog post ([#439](https://github.com/chasef07/acuity_product/issues/439)) ([95883ba](https://github.com/chasef07/acuity_product/commit/95883badb72396d88b800c267342fe9a6a815f43))

## [1.29.0](https://github.com/chasef07/acuity_product/compare/v1.28.4...v1.29.0) (2026-10-08)


### Features

* **web:** search the knowledge base by title and text ([#432](https://github.com/chasef07/acuity_product/issues/432)) ([1f08d9f](https://github.com/chasef07/acuity_product/commit/1f08d9f8c989211a22dd371d308c68711466553e))


### Bug Fixes

* **knowledge:** standardize Abita office entries and cover common caller questions ([#431](https://github.com/chasef07/acuity_product/issues/431)) ([3a64d4f](https://github.com/chasef07/acuity_product/commit/3a64d4fc8c5078930b6c6b09dd45c44060bd22db))

## [1.28.4](https://github.com/chasef07/acuity_product/compare/v1.28.3...v1.28.4) (2026-10-08)


### Performance Improvements

* **workspace:** one refresh path for your own Task changes ([#426](https://github.com/chasef07/acuity_product/issues/426)) ([8990e45](https://github.com/chasef07/acuity_product/commit/8990e453998387d373d1c8331a5e82484989b474))

## [1.28.3](https://github.com/chasef07/acuity_product/compare/v1.28.2...v1.28.3) (2026-10-07)


### Bug Fixes

* **migrations:** keep the recovery queue table until the old worker is gone ([#423](https://github.com/chasef07/acuity_product/issues/423)) ([78e6f8e](https://github.com/chasef07/acuity_product/commit/78e6f8e247438155b2c443fe136f308d9c23a39b))


### Performance Improvements

* **httpapi:** allow two concurrent analytics requests per instance ([#424](https://github.com/chasef07/acuity_product/issues/424)) ([7e525ff](https://github.com/chasef07/acuity_product/commit/7e525ffa1fde5c9a03d8cd21713c43d9478742cf))
* **workspace:** serve Task search from trigram indexes ([#427](https://github.com/chasef07/acuity_product/issues/427)) ([ac77e38](https://github.com/chasef07/acuity_product/commit/ac77e38af354256de62fcd1356b5be7a5e2287c2))

## [1.28.2](https://github.com/chasef07/acuity_product/compare/v1.28.1...v1.28.2) (2026-10-06)


### Bug Fixes

* **access:** harden sign-up eligibility, signing-key outages and Location errors ([#416](https://github.com/chasef07/acuity_product/issues/416)) ([638a281](https://github.com/chasef07/acuity_product/commit/638a28111ce1c63f1028ead87bb2c989ee694e7a))
* **interaction:** bound receipt retries and stop reporting outages as denials ([#415](https://github.com/chasef07/acuity_product/issues/415)) ([1c4e97d](https://github.com/chasef07/acuity_product/commit/1c4e97d38ec6c902e8b78287f1c361e1b8d5faa6))
* **telnyx:** accept webhook retries and project every delivery status ([#414](https://github.com/chasef07/acuity_product/issues/414)) ([3ed7b44](https://github.com/chasef07/acuity_product/commit/3ed7b44b9c4c766a9e35e7fe2dc9c889a3921566))
* **work:** keep Task completion tied to human decisions and current evidence ([#413](https://github.com/chasef07/acuity_product/issues/413)) ([42726ed](https://github.com/chasef07/acuity_product/commit/42726ed440b7c8deae3a761e353bfcd83c92c71f))
* **workspace:** harden call context, projection windows and rail behavior ([#417](https://github.com/chasef07/acuity_product/issues/417)) ([a73477e](https://github.com/chasef07/acuity_product/commit/a73477ee1eddc4ec4e8c2bef5040b0bc1765ab56))
* **workspace:** show who placed callbacks and acted on Tasks, and guard accidental reopen ([#419](https://github.com/chasef07/acuity_product/issues/419)) ([cfa66fe](https://github.com/chasef07/acuity_product/commit/cfa66feb9d31ccc9db1901d32a7c5a8c05852f42))


### Performance Improvements

* **db:** index hot Task, Texts and agent-call reads and drop dead schema ([#412](https://github.com/chasef07/acuity_product/issues/412)) ([b523a86](https://github.com/chasef07/acuity_product/commit/b523a8648e9b9debb3e5b91da4624cfc331276f1))

## [1.28.1](https://github.com/chasef07/acuity_product/compare/v1.28.0...v1.28.1) (2026-10-06)


### Bug Fixes

* **workspace:** reconnect live updates quietly and only surface prolonged outages ([#410](https://github.com/chasef07/acuity_product/issues/410)) ([3f57771](https://github.com/chasef07/acuity_product/commit/3f577716f9e9af6edb86abe5a5211061c340918b))

## [1.28.0](https://github.com/chasef07/acuity_product/compare/v1.27.0...v1.28.0) (2026-10-06)


### Features

* **workspace:** add Knowledge base and Insurance list to Manage agent ([#408](https://github.com/chasef07/acuity_product/issues/408)) ([f042670](https://github.com/chasef07/acuity_product/commit/f042670dd182f8b64f486c9061f6de1c9359deda))

## [1.27.0](https://github.com/chasef07/acuity_product/compare/v1.26.0...v1.27.0) (2026-10-05)


### Features

* **workspace:** keep the selected Task and view in the URL across refresh ([#405](https://github.com/chasef07/acuity_product/issues/405)) ([d03099b](https://github.com/chasef07/acuity_product/commit/d03099bd3ff936ac430c0d74b44f498df81907a9))


### Bug Fixes

* **workspace:** drop the gray tile behind the loading mark ([#406](https://github.com/chasef07/acuity_product/issues/406)) ([cefdd30](https://github.com/chasef07/acuity_product/commit/cefdd300a223adb21cc809e18633ae8c1e6dfc3d))

## [1.26.0](https://github.com/chasef07/acuity_product/compare/v1.25.0...v1.26.0) (2026-10-05)


### Features

* **web:** add MDX blog with The Dead Air Problem ([#403](https://github.com/chasef07/acuity_product/issues/403)) ([24339a3](https://github.com/chasef07/acuity_product/commit/24339a3b3135f66a8483fabd2fd2fc86068c4e5c))

## [1.25.0](https://github.com/chasef07/acuity_product/compare/v1.24.0...v1.25.0) (2026-10-05)


### Features

* **workspace:** show the Acuity mark for operators and tidy the rail header ([#401](https://github.com/chasef07/acuity_product/issues/401)) ([f7ca1b6](https://github.com/chasef07/acuity_product/commit/f7ca1b6239419eb064bcfbc76b1cf682a7371efb))

## [1.24.0](https://github.com/chasef07/acuity_product/compare/v1.23.3...v1.24.0) (2026-10-02)


### Features

* **workspace:** add icon rail and card layout to the staff workspace ([#399](https://github.com/chasef07/acuity_product/issues/399)) ([796bc6a](https://github.com/chasef07/acuity_product/commit/796bc6add793ab98d8b26740712b0c3c0dab6c73))

## [1.23.3](https://github.com/chasef07/acuity_product/compare/v1.23.2...v1.23.3) (2026-10-02)


### Bug Fixes

* **knowledge:** add titanium, Meta eyewear, and adjustment answers for optical offices ([#393](https://github.com/chasef07/acuity_product/issues/393)) ([b604d5c](https://github.com/chasef07/acuity_product/commit/b604d5c1c3a6d24dd29c79b48ab21dbf9e150529))
* **knowledge:** stop hyphenated titles and broad entries from hiding the answer ([#395](https://github.com/chasef07/acuity_product/issues/395)) ([469606f](https://github.com/chasef07/acuity_product/commit/469606f5881ed55e395d13a1f43bb55be9970525))
* **knowledge:** stop Spring Hill address questions returning the Lutz address ([#396](https://github.com/chasef07/acuity_product/issues/396)) ([7f5e54e](https://github.com/chasef07/acuity_product/commit/7f5e54e2f6e8944fa8ba86accad09e488ff05a21))

## [1.23.2](https://github.com/chasef07/acuity_product/compare/v1.23.1...v1.23.2) (2026-10-02)


### Bug Fixes

* **evaluation:** support scorecard v5 after judge removal ([a7d9682](https://github.com/chasef07/acuity_product/commit/a7d9682f26726ea0d838f9e20b7e6117ca4149b7))
* **evaluation:** support scorecard v5 after judge removal ([241a27d](https://github.com/chasef07/acuity_product/commit/241a27d8159f02c9b734dd932c1a52c86bc7ab8b))

## [1.23.1](https://github.com/chasef07/acuity_product/compare/v1.23.0...v1.23.1) (2026-10-01)


### Bug Fixes

* **web:** upgrade Next.js to 16.3.6 for GHSA-vcvr-r3jv-pc5j ([#386](https://github.com/chasef07/acuity_product/issues/386)) ([ed25f56](https://github.com/chasef07/acuity_product/commit/ed25f56cbe2f50fc2f07024aec3ebd54ede8a0b3))

## [1.23.0](https://github.com/chasef07/acuity_product/compare/v1.22.0...v1.23.0) (2026-09-29)


### Features

* **diagnostics:** flag judge scores at 0.4 and support scorecard v4 ([#383](https://github.com/chasef07/acuity_product/issues/383)) ([8a74b8e](https://github.com/chasef07/acuity_product/commit/8a74b8ed6eda9d94b4d23e02b3fd015c0085e1d8))

## [1.22.0](https://github.com/chasef07/acuity_product/compare/v1.21.1...v1.22.0) (2026-09-29)


### Features

* **analytics:** simplify conversion view to match bookings ([#381](https://github.com/chasef07/acuity_product/issues/381)) ([a098dd9](https://github.com/chasef07/acuity_product/commit/a098dd9ea335d5a7d6993e01bcd101138ff595ac))

## [1.21.1](https://github.com/chasef07/acuity_product/compare/v1.21.0...v1.21.1) (2026-09-28)


### Bug Fixes

* **diagnostics:** price LiveKit usage summaries without a type ([#379](https://github.com/chasef07/acuity_product/issues/379)) ([c22a280](https://github.com/chasef07/acuity_product/commit/c22a2808989c0863fa4652a941ce625357074f76))

## [1.21.0](https://github.com/chasef07/acuity_product/compare/v1.20.2...v1.21.0) (2026-09-28)


### Features

* **agent:** flag calls by reason and review flags in AI diagnostics ([#377](https://github.com/chasef07/acuity_product/issues/377)) ([8e73237](https://github.com/chasef07/acuity_product/commit/8e732377ab8b63ad90a60c7061a613f83c8b48a3))
* **diagnostics:** add judge review alerts and filtered call tab ([#376](https://github.com/chasef07/acuity_product/issues/376)) ([8f9f6f7](https://github.com/chasef07/acuity_product/commit/8f9f6f7b13129f561a0572f77e49b68c2c9ac542))

## [1.20.2](https://github.com/chasef07/acuity_product/compare/v1.20.1...v1.20.2) (2026-09-27)


### Bug Fixes

* **calling:** clear transfer pending when the Call changes mid-load ([#370](https://github.com/chasef07/acuity_product/issues/370)) ([1bf84c9](https://github.com/chasef07/acuity_product/commit/1bf84c950558335280174f0d25491b073bbc94e7))
* **calling:** retry failed credential creation for active Staff ([#374](https://github.com/chasef07/acuity_product/issues/374)) ([0679205](https://github.com/chasef07/acuity_product/commit/06792058a0f35bf9a16cf50881db4c9aa178aaca))
* **work:** return conflicts instead of 503 for equivalent open Tasks ([#371](https://github.com/chasef07/acuity_product/issues/371)) ([8de3acd](https://github.com/chasef07/acuity_product/commit/8de3acdc21455f97d5e479b596135c1b5259c83c))
* **workspace:** keep the sender office within the selected Task's offices ([#372](https://github.com/chasef07/acuity_product/issues/372)) ([a6917f9](https://github.com/chasef07/acuity_product/commit/a6917f91f72b69754235b686d0edfacb14aa8599))

## [1.20.1](https://github.com/chasef07/acuity_product/compare/v1.20.0...v1.20.1) (2026-09-25)


### Bug Fixes

* **analytics:** correct costs, conversion, and daily trends ([#367](https://github.com/chasef07/acuity_product/issues/367)) ([e2f92f5](https://github.com/chasef07/acuity_product/commit/e2f92f55808564e50e08e87a98fd0e9c09d8d319))


### Performance Improvements

* **workspace:** optimize indexed phone history lookups ([#368](https://github.com/chasef07/acuity_product/issues/368)) ([757353c](https://github.com/chasef07/acuity_product/commit/757353c70dd7d9531b274e3b96fe913cdd6978c9))

## [1.20.0](https://github.com/chasef07/acuity_product/compare/v1.19.3...v1.20.0) (2026-09-25)


### Features

* **workspace:** add agent call review and refine staff workflows ([#349](https://github.com/chasef07/acuity_product/issues/349)) ([71183c0](https://github.com/chasef07/acuity_product/commit/71183c07c6c703d920392257713799f3d88f7802))


### Bug Fixes

* **workspace:** harden refresh, history, and attachment handling ([#365](https://github.com/chasef07/acuity_product/issues/365)) ([bb6a577](https://github.com/chasef07/acuity_product/commit/bb6a577407e1ac7252ad180b261498109dc45562))

## [1.19.3](https://github.com/chasef07/acuity_product/compare/v1.19.2...v1.19.3) (2026-09-25)


### Bug Fixes

* **interaction:** authorize agent receipts by office route ([#362](https://github.com/chasef07/acuity_product/issues/362)) ([524565f](https://github.com/chasef07/acuity_product/commit/524565f10087b3e040fc86594f755dde70584ca6))

## [1.19.2](https://github.com/chasef07/acuity_product/compare/v1.19.1...v1.19.2) (2026-09-24)


### Bug Fixes

* **analytics:** render v2 conversation responsiveness scores ([#360](https://github.com/chasef07/acuity_product/issues/360)) ([5d7d8ac](https://github.com/chasef07/acuity_product/commit/5d7d8aca68476b212ce8e0c50e239a97d3aac39b))

## [1.19.1](https://github.com/chasef07/acuity_product/compare/v1.19.0...v1.19.1) (2026-09-24)


### Bug Fixes

* **analytics:** display judge scorecard results ([#357](https://github.com/chasef07/acuity_product/issues/357)) ([19f730a](https://github.com/chasef07/acuity_product/commit/19f730a82f9632296c55c5172ac613d6a5c3fd83))

## [1.19.0](https://github.com/chasef07/acuity_product/compare/v1.18.0...v1.19.0) (2026-09-24)


### Features

* **eligibility:** show booked provider medical and vision benefits ([#355](https://github.com/chasef07/acuity_product/issues/355)) ([89a16e8](https://github.com/chasef07/acuity_product/commit/89a16e827f648604b46dcbf1b08233fd40928e67))

## [1.18.0](https://github.com/chasef07/acuity_product/compare/v1.17.1...v1.18.0) (2026-09-23)


### Features

* **marketing:** link CTO spotlight on Stedi partner page ([#353](https://github.com/chasef07/acuity_product/issues/353)) ([2c4b2e4](https://github.com/chasef07/acuity_product/commit/2c4b2e46e7b5aaaa62882fc5ee439a059267681f))

## [1.17.1](https://github.com/chasef07/acuity_product/compare/v1.17.0...v1.17.1) (2026-09-23)


### Bug Fixes

* **ci:** separate knowledge publication from application releases ([#351](https://github.com/chasef07/acuity_product/issues/351)) ([2355525](https://github.com/chasef07/acuity_product/commit/2355525f126e4e092806f281516874c0e5e7b0a9))

## [1.17.0](https://github.com/chasef07/acuity_product/compare/v1.16.5...v1.17.0) (2026-09-23)


### Features

* **analytics:** add Jev call review and reusable manual tags ([#347](https://github.com/chasef07/acuity_product/issues/347)) ([b46e645](https://github.com/chasef07/acuity_product/commit/b46e6453fad921e99095d6d747ed6187ba9f8ce4))

## [1.16.5](https://github.com/chasef07/acuity_product/compare/v1.16.4...v1.16.5) (2026-09-21)


### Bug Fixes

* **knowledge:** close Hollywood, Sweetwater, and NMB on September 21 ([8baa005](https://github.com/chasef07/acuity_product/commit/8baa005faf42ff1bfd3d59b83f8b9f28cdeedf1c))
* **knowledge:** name Yom Kippur in office closure notices ([01a3d01](https://github.com/chasef07/acuity_product/commit/01a3d014a462595d85819843a5b24a4362e41221))
* **knowledge:** update three office closures to September 21 ([5aea0a5](https://github.com/chasef07/acuity_product/commit/5aea0a5c550a8eaceef647c1d585d4fc6e35d149))

## [1.16.4](https://github.com/chasef07/acuity_product/compare/v1.16.3...v1.16.4) (2026-09-21)


### Bug Fixes

* **auth:** reuse portal sessions and streamline Google sign-in ([#343](https://github.com/chasef07/acuity_product/issues/343)) ([9280a9c](https://github.com/chasef07/acuity_product/commit/9280a9c82fa65798c4ecf8a8f221d2eaad3095f9))
* stabilize release verification and office hours retrieval ([#342](https://github.com/chasef07/acuity_product/issues/342)) ([7484927](https://github.com/chasef07/acuity_product/commit/7484927c6123d52c057666431210ab438a060c4c))

## [1.16.3](https://github.com/chasef07/acuity_product/compare/v1.16.2...v1.16.3) (2026-09-20)


### Bug Fixes

* **calling:** classify tracked WebRTC receipts as ignored ([#340](https://github.com/chasef07/acuity_product/issues/340)) ([a701814](https://github.com/chasef07/acuity_product/commit/a7018147541791eaa0e9747601e6a8153bfb3be6))
* **knowledge:** replace rheumatology demo corpus with Isla ([#339](https://github.com/chasef07/acuity_product/issues/339)) ([ec579a4](https://github.com/chasef07/acuity_product/commit/ec579a41f6f98e5e22a16effd346770c3d54847c))

## [1.16.2](https://github.com/chasef07/acuity_product/compare/v1.16.1...v1.16.2) (2026-09-15)


### Bug Fixes

* align South Florida task responsibilities and routing ([#337](https://github.com/chasef07/acuity_product/issues/337)) ([06abfd8](https://github.com/chasef07/acuity_product/commit/06abfd8ca9aab91f876905b1829351e6e8de060c))

## [1.16.1](https://github.com/chasef07/acuity_product/compare/v1.16.0...v1.16.1) (2026-09-15)


### Bug Fixes

* **knowledge:** focus retrieval and fix automatic publication ([#335](https://github.com/chasef07/acuity_product/issues/335)) ([427aa8e](https://github.com/chasef07/acuity_product/commit/427aa8e6da540167695a3bf0fe8768a9ec185375))

## [1.16.0](https://github.com/chasef07/acuity_product/compare/v1.15.1...v1.16.0) (2026-09-14)


### Features

* **knowledge:** customize ophthalmology demo for Frantz EyeCare ([#333](https://github.com/chasef07/acuity_product/issues/333)) ([58eb446](https://github.com/chasef07/acuity_product/commit/58eb446aa08596a82b7b8ee43e6432996aab7aa6))

## [1.15.1](https://github.com/chasef07/acuity_product/compare/v1.15.0...v1.15.1) (2026-09-14)


### Bug Fixes

* **workspace:** restore sidebar folders and separate review queues ([#330](https://github.com/chasef07/acuity_product/issues/330)) ([34b66ad](https://github.com/chasef07/acuity_product/commit/34b66ad097e6e4e68e70aaef711f5f58107aeb75))

## [1.15.0](https://github.com/chasef07/acuity_product/compare/v1.14.0...v1.15.0) (2026-09-14)


### Features

* **workspace:** restore compact folders and expire text attention ([#328](https://github.com/chasef07/acuity_product/issues/328)) ([52dc5c7](https://github.com/chasef07/acuity_product/commit/52dc5c7de25aaf4bf75c9a3eb8cba6235b5be999))

## [1.14.0](https://github.com/chasef07/acuity_product/compare/v1.13.0...v1.14.0) (2026-09-14)


### Features

* **marketing:** refresh partnerships and add Stedi eligibility page ([#326](https://github.com/chasef07/acuity_product/issues/326)) ([98e296c](https://github.com/chasef07/acuity_product/commit/98e296cd6c788cd7c54868f81b896b8e44de1db9))

## [1.13.0](https://github.com/chasef07/acuity_product/compare/v1.12.1...v1.13.0) (2026-09-13)


### Features

* **workspace:** unify shared staff inbox and completion ([#317](https://github.com/chasef07/acuity_product/issues/317)) ([a40e033](https://github.com/chasef07/acuity_product/commit/a40e033abc58b4384f2ad53a443bc938f8ad154d))


### Bug Fixes

* add South Florida records intake and billing knowledge ([#324](https://github.com/chasef07/acuity_product/issues/324)) ([f384832](https://github.com/chasef07/acuity_product/commit/f384832d81cefb91fc07356c1d555b23a961ef9d))

## [1.12.1](https://github.com/chasef07/acuity_product/compare/v1.12.0...v1.12.1) (2026-09-13)


### Bug Fixes

* **knowledge:** allow unrelated merges during publication ([#322](https://github.com/chasef07/acuity_product/issues/322)) ([2d43e8d](https://github.com/chasef07/acuity_product/commit/2d43e8d0cbebb84ce5a7b26dc9a1247652a58dd6))

## [1.12.0](https://github.com/chasef07/acuity_product/compare/v1.11.0...v1.12.0) (2026-09-13)


### Features

* **knowledge:** record verified publications as GitHub releases ([#319](https://github.com/chasef07/acuity_product/issues/319)) ([7cb8d5a](https://github.com/chasef07/acuity_product/commit/7cb8d5af7966c8ad736d283aea890887111f5aac))

## [1.11.0](https://github.com/chasef07/acuity_product/compare/v1.10.0...v1.11.0) (2026-09-13)


### Features

* automatically publish changed office knowledge ([#315](https://github.com/chasef07/acuity_product/issues/315)) ([77bb2e1](https://github.com/chasef07/acuity_product/commit/77bb2e16f23f450ea8892aae98ddbc329f439e39))


### Bug Fixes

* **knowledge:** publish after deployment and stabilize release checks ([#316](https://github.com/chasef07/acuity_product/issues/316)) ([0c69ec9](https://github.com/chasef07/acuity_product/commit/0c69ec9f7a0a4fcfb645886b806b918a3ca0eabc))

## [1.10.0](https://github.com/chasef07/acuity_product/compare/v1.9.0...v1.10.0) (2026-09-11)


### Features

* **knowledge:** version office facts and fix analytics chart clipping ([#313](https://github.com/chasef07/acuity_product/issues/313)) ([b0206ba](https://github.com/chasef07/acuity_product/commit/b0206ba9b46426a5a5bdf0c5641eb48ff8869c69))

## [1.9.0](https://github.com/chasef07/acuity_product/compare/v1.8.0...v1.9.0) (2026-09-10)


### Features

* **knowledge:** add scoped vector search for all office corpora ([#311](https://github.com/chasef07/acuity_product/issues/311)) ([7ec9313](https://github.com/chasef07/acuity_product/commit/7ec9313fe35fbd2a1ed5a67bcc921546092d7709))

## [1.8.0](https://github.com/chasef07/acuity_product/compare/v1.7.0...v1.8.0) (2026-09-09)


### Features

* **workspace:** add seven-day sidebar attention and bulk clearing ([#306](https://github.com/chasef07/acuity_product/issues/306)) ([a23bb08](https://github.com/chasef07/acuity_product/commit/a23bb08b2f3a9667e6b402a1606e74b33ac622c3))


### Bug Fixes

* **analytics:** surface correlated middleware tool diagnostics ([#308](https://github.com/chasef07/acuity_product/issues/308)) ([c2c2f27](https://github.com/chasef07/acuity_product/commit/c2c2f27ac52b059a84a9feddb0cc4baa29dbf4c3))
* **auth:** remove loading flash when opening sign-in dialog ([#307](https://github.com/chasef07/acuity_product/issues/307)) ([b03ae16](https://github.com/chasef07/acuity_product/commit/b03ae162147bd3effa5f046140613591445eda15))

## [1.7.0](https://github.com/chasef07/acuity_product/compare/v1.6.2...v1.7.0) (2026-09-09)


### Features

* **analytics:** add staff text counts and average call time ([#300](https://github.com/chasef07/acuity_product/issues/300)) ([d34114f](https://github.com/chasef07/acuity_product/commit/d34114ffef50a3035473dd09d410e9527b3b971a))


### Bug Fixes

* **calling:** prevent operator readiness workspace deadlocks ([#305](https://github.com/chasef07/acuity_product/issues/305)) ([4a9485a](https://github.com/chasef07/acuity_product/commit/4a9485a271094f5f0e7597154d1c98ea82959f6c))


### Performance Improvements

* **ci:** streamline verification and isolate build caches ([#303](https://github.com/chasef07/acuity_product/issues/303)) ([acdd464](https://github.com/chasef07/acuity_product/commit/acdd46491f51447dd870bfa7f29940b7108697be))

## [1.6.2](https://github.com/chasef07/acuity_product/compare/v1.6.1...v1.6.2) (2026-09-09)


### Bug Fixes

* **ci:** unblock Chromium setup from stale Chrome package indexes ([#301](https://github.com/chasef07/acuity_product/issues/301)) ([140c4f9](https://github.com/chasef07/acuity_product/commit/140c4f9b7fa259b424b968a21d1c266b97f06e7f))

## [1.6.1](https://github.com/chasef07/acuity_product/compare/v1.6.0...v1.6.1) (2026-09-09)


### Bug Fixes

* **calling:** play quiet keypad feedback through call output ([#299](https://github.com/chasef07/acuity_product/issues/299)) ([f06c7cc](https://github.com/chasef07/acuity_product/commit/f06c7cc438a4c3eed0b3e11d93290ec067120f8f))
* repair calling failures and remove unused vulnerable dependency ([#295](https://github.com/chasef07/acuity_product/issues/295)) ([87a2930](https://github.com/chasef07/acuity_product/commit/87a293058f72228268cc459293db0db01101a409))

## [1.6.0](https://github.com/chasef07/acuity_product/compare/v1.5.1...v1.6.0) (2026-09-08)


### Features

* **marketing:** refresh website design and brand assets ([#294](https://github.com/chasef07/acuity_product/issues/294)) ([896229d](https://github.com/chasef07/acuity_product/commit/896229dcf75ec3fac3e18d284ccb098a318debbd))


### Bug Fixes

* **analytics:** preserve historical patient classification ([#291](https://github.com/chasef07/acuity_product/issues/291)) ([5dfeb1f](https://github.com/chasef07/acuity_product/commit/5dfeb1fe257e18bceddec9602a7cc53811a2cca8))
* **backend:** repair provider reconciliation and reliability monitoring ([#292](https://github.com/chasef07/acuity_product/issues/292)) ([b6436e2](https://github.com/chasef07/acuity_product/commit/b6436e27d8d4210f3303fc880072c143f0ce3153))

## [1.5.1](https://github.com/chasef07/acuity_product/compare/v1.5.0...v1.5.1) (2026-09-08)


### Bug Fixes

* **analytics:** classify patient outcomes and remove P90 ([43d6a25](https://github.com/chasef07/acuity_product/commit/43d6a251cd3d32a362649b3b3c44dbe4055b791e))

## [1.5.0](https://github.com/chasef07/acuity_product/compare/v1.4.0...v1.5.0) (2026-09-07)


### Features

* **analytics:** add AI call trends and refine call diagnostics ([#288](https://github.com/chasef07/acuity_product/issues/288)) ([3fdfe22](https://github.com/chasef07/acuity_product/commit/3fdfe22292a368f3fe5bf667d9c0911df5fcba52))


### Bug Fixes

* **demo:** migrate New Tampa office identity in place ([#286](https://github.com/chasef07/acuity_product/issues/286)) ([2cc3800](https://github.com/chasef07/acuity_product/commit/2cc38005fdf274396793d2c37d6ea204d74b2e18))

## [1.4.0](https://github.com/chasef07/acuity_product/compare/v1.3.0...v1.4.0) (2026-09-06)


### Features

* **marketing:** add clinical leadership and integration pages ([#284](https://github.com/chasef07/acuity_product/issues/284)) ([c598e75](https://github.com/chasef07/acuity_product/commit/c598e7571e06b7af204eed5fba05703d61da2f4a))


### Bug Fixes

* **calling:** restrict NMB inbound ring group to its optical account ([#276](https://github.com/chasef07/acuity_product/issues/276)) ([c52f3e0](https://github.com/chasef07/acuity_product/commit/c52f3e001da51befa19f96fc576d7b5d56b92e25))

## [1.3.0](https://github.com/chasef07/acuity_product/compare/v1.2.4...v1.3.0) (2026-09-06)


### Features

* **analytics:** add tool and pipeline latency diagnostics ([#279](https://github.com/chasef07/acuity_product/issues/279)) ([b05f1d5](https://github.com/chasef07/acuity_product/commit/b05f1d5b742ac9a8be1eba218fe47a092dcc1db7))


### Bug Fixes

* **sidebar:** align navigation styling with T3 Code ([#280](https://github.com/chasef07/acuity_product/issues/280)) ([60e124d](https://github.com/chasef07/acuity_product/commit/60e124d8413f004985d881da61a99ad40136c903))
* **workspace:** unify call history without duplicate entries ([#281](https://github.com/chasef07/acuity_product/issues/281)) ([db8beee](https://github.com/chasef07/acuity_product/commit/db8beeefe5f08b2550184e576642420764f8efa6))

## [1.2.4](https://github.com/chasef07/acuity_product/compare/v1.2.3...v1.2.4) (2026-09-06)


### Bug Fixes

* **calling:** clarify call states and simplify controls ([#277](https://github.com/chasef07/acuity_product/issues/277)) ([a1206df](https://github.com/chasef07/acuity_product/commit/a1206dfaa6286b6cd51782baeb94783dbf87a736))

## [1.2.3](https://github.com/chasef07/acuity_product/compare/v1.2.2...v1.2.3) (2026-09-05)


### Bug Fixes

* **workspace:** preserve counts when opening Task context ([cbd23ca](https://github.com/chasef07/acuity_product/commit/cbd23caf73f9d1d2f31e1545e0371d28f3966569))


### Performance Improvements

* **analytics:** avoid repeated range scans and transcript reads ([#273](https://github.com/chasef07/acuity_product/issues/273)) ([e85bf0a](https://github.com/chasef07/acuity_product/commit/e85bf0a95bb3a8bf1465956a245075896ce916a3))
* **auth:** isolate signing-key refresh and cache CORS preflights ([#271](https://github.com/chasef07/acuity_product/issues/271)) ([64f3781](https://github.com/chasef07/acuity_product/commit/64f3781657b993ebd80c82db626c71f04f53d803))
* **messaging:** release database capacity and isolate storage maintenance ([#274](https://github.com/chasef07/acuity_product/issues/274)) ([997c58d](https://github.com/chasef07/acuity_product/commit/997c58d9b9bbcff55a93b3d3cae8c7361d337929))
* **workspace:** coalesce refreshes and preserve indexed location reads ([ced8e1e](https://github.com/chasef07/acuity_product/commit/ced8e1e9c26d78856c0375f801ee757a7c27bbb7))
* **workspace:** coalesce refreshes and preserve indexed location reads ([242bc62](https://github.com/chasef07/acuity_product/commit/242bc628e87c88587e12477e6d648eebbc392f9d))
* **workspace:** coalesce refreshes and preserve indexed location reads ([#272](https://github.com/chasef07/acuity_product/issues/272)) ([ced8e1e](https://github.com/chasef07/acuity_product/commit/ced8e1e9c26d78856c0375f801ee757a7c27bbb7))

## [1.2.2](https://github.com/chasef07/acuity_product/compare/v1.2.1...v1.2.2) (2026-09-05)


### Bug Fixes

* **analytics:** connect daily charts and add call volume ([#268](https://github.com/chasef07/acuity_product/issues/268)) ([5049bba](https://github.com/chasef07/acuity_product/commit/5049bbac8568b1c3f7ab4fc53265694fd90bc07e))
* **backend:** reduce calling delays and bound analytics and recovery work ([#267](https://github.com/chasef07/acuity_product/issues/267)) ([a70bc6f](https://github.com/chasef07/acuity_product/commit/a70bc6fe90d68f631044260081a3e4e9504ea7c2))

## [1.2.1](https://github.com/chasef07/acuity_product/compare/v1.2.0...v1.2.1) (2026-09-04)


### Bug Fixes

* **analytics:** align conversion cohorts and charts ([#264](https://github.com/chasef07/acuity_product/issues/264)) ([f344844](https://github.com/chasef07/acuity_product/commit/f34484434b253f03cd2b50425664c8f59e1dffbf))
* **analytics:** exclude duplicate fallback wrapper from cost coverage ([#265](https://github.com/chasef07/acuity_product/issues/265)) ([e3534ea](https://github.com/chasef07/acuity_product/commit/e3534ead416df99963d803620775a10574644227))

## [1.2.0](https://github.com/chasef07/acuity_product/compare/v1.1.0...v1.2.0) (2026-09-04)


### Features

* **analytics:** add AI cost diagnostics and chart motion ([#261](https://github.com/chasef07/acuity_product/issues/261)) ([6b51d40](https://github.com/chasef07/acuity_product/commit/6b51d40fff1fc7615a80ff0b7bc3b5de0c0e7c65))


### Bug Fixes

* **analytics:** clarify booking conversion evidence ([#263](https://github.com/chasef07/acuity_product/issues/263)) ([28e522f](https://github.com/chasef07/acuity_product/commit/28e522f2b092bfbdec25bca34d2f41f77dc955d5))

## [1.1.0](https://github.com/chasef07/acuity_product/compare/v1.0.7...v1.1.0) (2026-09-02)


### Features

* **analytics:** add practice booking and staff performance dashboards ([#258](https://github.com/chasef07/acuity_product/issues/258)) ([765b160](https://github.com/chasef07/acuity_product/commit/765b16023aaadaab82c6b6450a0a4b521a081fb5))


### Bug Fixes

* prevent backend acknowledgement and receipt buildup ([#254](https://github.com/chasef07/acuity_product/issues/254)) ([6aef432](https://github.com/chasef07/acuity_product/commit/6aef432e1aa10c00e5778ba5856ba0a02d3735bc))

## [1.0.7](https://github.com/chasef07/acuity_product/compare/v1.0.6...v1.0.7) (2026-09-02)


### Bug Fixes

* **calling:** bound status polling and recover availability warnings ([#255](https://github.com/chasef07/acuity_product/issues/255)) ([931e2b4](https://github.com/chasef07/acuity_product/commit/931e2b4f9ca04dd4098af87378813c83e27a78d5))

## [1.0.6](https://github.com/chasef07/acuity_product/compare/v1.0.5...v1.0.6) (2026-09-02)


### Bug Fixes

* **deploy:** use packaged Python for release verification ([#251](https://github.com/chasef07/acuity_product/issues/251)) ([f08eb51](https://github.com/chasef07/acuity_product/commit/f08eb51f75617ffb959ddf85b202e80b23f9e388))

## [1.0.5](https://github.com/chasef07/acuity_product/compare/v1.0.4...v1.0.5) (2026-09-02)


### Bug Fixes

* **reliability:** prevent database pool saturation ([#249](https://github.com/chasef07/acuity_product/issues/249)) ([a22b96a](https://github.com/chasef07/acuity_product/commit/a22b96a25632f850360d8e057c26c47283158e6a))

## [1.0.4](https://github.com/chasef07/acuity_product/compare/v1.0.3...v1.0.4) (2026-09-01)


### Bug Fixes

* **calling:** preserve recoverable Telnyx media errors ([#247](https://github.com/chasef07/acuity_product/issues/247)) ([545e2f2](https://github.com/chasef07/acuity_product/commit/545e2f2a8384af7fc941ae6e87f0171112113325))

## [1.0.3](https://github.com/chasef07/acuity_product/compare/v1.0.2...v1.0.3) (2026-09-01)


### Bug Fixes

* **calling:** accept outbound ringtone receipts ([#245](https://github.com/chasef07/acuity_product/issues/245)) ([b26ae77](https://github.com/chasef07/acuity_product/commit/b26ae779a201b68f2d6867a20f8473096c486f1c))

## [1.0.2](https://github.com/chasef07/acuity_product/compare/v1.0.1...v1.0.2) (2026-08-31)


### Bug Fixes

* **calling:** add ringback and reduce outbound bridge latency ([#243](https://github.com/chasef07/acuity_product/issues/243)) ([a0eaf90](https://github.com/chasef07/acuity_product/commit/a0eaf9095fec08b983a128a7ca075885640ae372))

## [1.0.1](https://github.com/chasef07/acuity_product/compare/v1.0.0...v1.0.1) (2026-08-31)


### Bug Fixes

* **workspace:** preserve state across session refreshes ([#241](https://github.com/chasef07/acuity_product/issues/241)) ([75c8e6b](https://github.com/chasef07/acuity_product/commit/75c8e6bfc14c97a07b415385adcf077fab5d8a50))

## [1.0.0](https://github.com/chasef07/acuity_product/compare/v0.7.0...v1.0.0) (2026-08-31)


### Miscellaneous Chores

* **release:** prepare 1.0.0 ([eb5eae9](https://github.com/chasef07/acuity_product/commit/eb5eae9f25713181167a48bad2db838531a4fd11))

## [0.7.0](https://github.com/chasef07/acuity_product/compare/v0.6.0...v0.7.0) (2026-08-31)


### Features

* complete patient-access SEO migration and stabilize release CI ([#234](https://github.com/chasef07/acuity_product/issues/234)) ([29f61a1](https://github.com/chasef07/acuity_product/commit/29f61a14e97933dbfc37d268f84eb7a4b47ea6ff))

## [0.6.0](https://github.com/chasef07/acuity_product/compare/v0.5.0...v0.6.0) (2026-08-30)


### Features

* **calling:** add staff-to-staff call transfer ([#205](https://github.com/chasef07/acuity_product/issues/205)) ([fc80a17](https://github.com/chasef07/acuity_product/commit/fc80a179615a39a75915533864cb1e25d86fd01a))

## [0.5.0](https://github.com/chasef07/acuity_product/compare/v0.4.11...v0.5.0) (2026-08-30)


### Features

* **marketing:** redesign the Acuity Health public site ([#197](https://github.com/chasef07/acuity_product/issues/197)) ([ee046ab](https://github.com/chasef07/acuity_product/commit/ee046ab0fa32c3de4b90a0b19525beb3ac979cf0))

## [0.4.11](https://github.com/chasef07/acuity_product/compare/v0.4.10...v0.4.11) (2026-08-28)


### Miscellaneous Chores

* **release:** trigger v0.4.11 ([a2bd7f2](https://github.com/chasef07/acuity_product/commit/a2bd7f29572e2564131a10ee3ce059229d7c8009))

## [0.4.10](https://github.com/chasef07/acuity_product/compare/v0.4.9...v0.4.10) (2026-08-28)


### Bug Fixes

* **calling:** give Staff a clear recovery alert ([#221](https://github.com/chasef07/acuity_product/issues/221)) ([c0ca498](https://github.com/chasef07/acuity_product/commit/c0ca498c53c4374a978c21ffbd77160e800762d4))
* **calling:** keep readiness heartbeats quiet and staggered ([#227](https://github.com/chasef07/acuity_product/issues/227)) ([d979c8d](https://github.com/chasef07/acuity_product/commit/d979c8d2e376110d02b493dc007b78e029b8c0dc))
* **calling:** recover same-call Hangup receipts ([#224](https://github.com/chasef07/acuity_product/issues/224)) ([01fcc36](https://github.com/chasef07/acuity_product/commit/01fcc36914b7c7dbf96d7ef8a8c9a36abea37348))

## [0.4.9](https://github.com/chasef07/acuity_product/compare/v0.4.8...v0.4.9) (2026-08-28)


### Bug Fixes

* **calling:** preserve audio across repeated media updates ([#218](https://github.com/chasef07/acuity_product/issues/218)) ([b14990a](https://github.com/chasef07/acuity_product/commit/b14990a370ab0f3cfba0b8a4c66e95c66b7a0141))

## [0.4.8](https://github.com/chasef07/acuity_product/compare/v0.4.7...v0.4.8) (2026-08-27)


### Bug Fixes

* **calling:** make the browser softphone runtime authoritative ([#215](https://github.com/chasef07/acuity_product/issues/215)) ([cabbb8f](https://github.com/chasef07/acuity_product/commit/cabbb8f2b63d21209d36e899ccb083722b3102a6))


### Performance Improvements

* **observability:** stop logging successful database work ([#217](https://github.com/chasef07/acuity_product/issues/217)) ([daa78a6](https://github.com/chasef07/acuity_product/commit/daa78a6921e171574995bc31916982ae12387ea1))

## [0.4.7](https://github.com/chasef07/acuity_product/compare/v0.4.6...v0.4.7) (2026-08-27)


### Bug Fixes

* **web:** align workspace UI with shadcn primitives ([#213](https://github.com/chasef07/acuity_product/issues/213)) ([3a98d27](https://github.com/chasef07/acuity_product/commit/3a98d270444e54cbb37caf6d11a0301f0625d23c))

## [0.4.6](https://github.com/chasef07/acuity_product/compare/v0.4.5...v0.4.6) (2026-08-26)


### Bug Fixes

* **workspace:** clarify activity and visual hierarchy ([#209](https://github.com/chasef07/acuity_product/issues/209)) ([2d6250b](https://github.com/chasef07/acuity_product/commit/2d6250b1aea7812a559bb76361fd1dcb6a4763bb))

## [0.4.5](https://github.com/chasef07/acuity_product/compare/v0.4.4...v0.4.5) (2026-08-26)


### Bug Fixes

* **calling:** authorize deferred hangup target binding ([#208](https://github.com/chasef07/acuity_product/issues/208)) ([a5d648c](https://github.com/chasef07/acuity_product/commit/a5d648cab33533c3625843d868945b30fa4c1e86))
* **calling:** deepen outgoing CallLeg control ([4808775](https://github.com/chasef07/acuity_product/commit/480877581842134b40afec5cdac67bb86f969852)), closes [#188](https://github.com/chasef07/acuity_product/issues/188)

## [0.4.4](https://github.com/chasef07/acuity_product/compare/v0.4.3...v0.4.4) (2026-08-26)


### Bug Fixes

* **calling:** keep End available through outbound calls ([#198](https://github.com/chasef07/acuity_product/issues/198)) ([ab5c198](https://github.com/chasef07/acuity_product/commit/ab5c19811d5838a2dec3de37431d9ace3b9e5d79))
* **interaction:** consume native LiveKit call closeout ([#191](https://github.com/chasef07/acuity_product/issues/191)) ([42337e0](https://github.com/chasef07/acuity_product/commit/42337e0b2937e7fc8ce390fd5f6259c3f41c1dde))
* **observability:** ignore zero-count histogram samples ([#202](https://github.com/chasef07/acuity_product/issues/202)) ([ea73213](https://github.com/chasef07/acuity_product/commit/ea7321346d3c37b60beb6d419f24d236caf4abde))
* **workspace:** simplify activity timeline ([#206](https://github.com/chasef07/acuity_product/issues/206)) ([5bc11de](https://github.com/chasef07/acuity_product/commit/5bc11def7c3250db892842072dfe2c205e7f32be))


### Performance Improvements

* **worker:** coordinate idle provider command polling ([#203](https://github.com/chasef07/acuity_product/issues/203)) ([bedcae5](https://github.com/chasef07/acuity_product/commit/bedcae554f40575fbe4eb6fae819bf577136d9a9))

## [0.4.3](https://github.com/chasef07/acuity_product/compare/v0.4.2...v0.4.3) (2026-08-26)


### Bug Fixes

* **release:** restore available Node image ([#199](https://github.com/chasef07/acuity_product/issues/199)) ([5015994](https://github.com/chasef07/acuity_product/commit/501599473e4b1fe06ad1126a992a7a5351fd5c46))

## [0.4.2](https://github.com/chasef07/acuity_product/compare/v0.4.1...v0.4.2) (2026-08-26)


### Bug Fixes

* **calling:** require hangup evidence for bridged calls ([#194](https://github.com/chasef07/acuity_product/issues/194)) ([cf5aebe](https://github.com/chasef07/acuity_product/commit/cf5aebe9dd60d5f98135ffe5b058e6504bfaa571))

## [0.4.1](https://github.com/chasef07/acuity_product/compare/v0.4.0...v0.4.1) (2026-08-26)


### Bug Fixes

* **web-calling:** gate Answer on matching media invite ([#192](https://github.com/chasef07/acuity_product/issues/192)) ([d7cf3de](https://github.com/chasef07/acuity_product/commit/d7cf3de1f2d48f2747dae63411511740ce57a098))

## [0.4.0](https://github.com/chasef07/acuity_product/compare/v0.3.0...v0.4.0) (2026-08-22)


### Features

* add specialty demo Locations ([#186](https://github.com/chasef07/acuity_product/issues/186)) ([fab5da9](https://github.com/chasef07/acuity_product/commit/fab5da979eec57c688a8ee2165742c0222ed0c86))

## [0.3.0](https://github.com/chasef07/acuity_product/compare/v0.2.0...v0.3.0) (2026-08-22)


### Features

* **workspace:** refine visual hierarchy ([#183](https://github.com/chasef07/acuity_product/issues/183)) ([550751b](https://github.com/chasef07/acuity_product/commit/550751be8af9fa789e6013c0fdda69bad48e30d2))


### Bug Fixes

* **e2e:** align Slice 5 with compact Task rows ([#184](https://github.com/chasef07/acuity_product/issues/184)) ([945c72d](https://github.com/chasef07/acuity_product/commit/945c72de15e5d1c736e266957e765b8efe165474))

## [0.2.0](https://github.com/chasef07/acuity_product/compare/v0.1.4...v0.2.0) (2026-08-20)


### Features

* **messaging:** acknowledge AI-created tasks automatically ([#176](https://github.com/chasef07/acuity_product/issues/176)) ([94f95da](https://github.com/chasef07/acuity_product/commit/94f95dad726d67e9fc72a0d66f6d64591669efa8))


### Bug Fixes

* **database:** authorize worker recovery row locks ([#182](https://github.com/chasef07/acuity_product/issues/182)) ([1278bdb](https://github.com/chasef07/acuity_product/commit/1278bdbd85b3f5dd41d39e57491c0318500e5e5a))

## [0.1.4](https://github.com/chasef07/acuity_product/compare/v0.1.3...v0.1.4) (2026-08-20)


### Bug Fixes

* **calling:** preserve completed recovery tasks on replay ([#178](https://github.com/chasef07/acuity_product/issues/178)) ([5f86015](https://github.com/chasef07/acuity_product/commit/5f860158d254aedb3c73bcff33029ee616d2506f))

## [0.1.3](https://github.com/chasef07/acuity_product/compare/v0.1.2...v0.1.3) (2026-08-20)


### Bug Fixes

* **calling:** accept late voicemail recording receipts ([#174](https://github.com/chasef07/acuity_product/issues/174)) ([26fc029](https://github.com/chasef07/acuity_product/commit/26fc029cbd93d7b71ce14f610e17e9a2c73be3bf))

## [0.1.2](https://github.com/chasef07/acuity_product/compare/v0.1.1...v0.1.2) (2026-08-19)


### Bug Fixes

* accept cleanup recording receipts with durable evidence ([#171](https://github.com/chasef07/acuity_product/issues/171)) ([006df51](https://github.com/chasef07/acuity_product/commit/006df51d18a32270103b3ecd278cb7c4943652be))
* **calling:** dial staff call legs concurrently ([#173](https://github.com/chasef07/acuity_product/issues/173)) ([ade2013](https://github.com/chasef07/acuity_product/commit/ade201332b57099858c1c8ae8b64404a7d5bdf2a))

## [0.1.1](https://github.com/chasef07/acuity_product/compare/v0.1.0...v0.1.1) (2026-08-18)


### Bug Fixes

* **calling:** prevent release provisioning deadlock ([#165](https://github.com/chasef07/acuity_product/issues/165)) ([d43271b](https://github.com/chasef07/acuity_product/commit/d43271bf815f7a62bdd2fad2f60e219a5a33836d))
* **calling:** reconcile stop ring-window outcomes ([#168](https://github.com/chasef07/acuity_product/issues/168)) ([cbad561](https://github.com/chasef07/acuity_product/commit/cbad5616d940f4abaa7d2c558cf4e9213d64fca9))
* **realtime:** avoid operator lock contention ([#166](https://github.com/chasef07/acuity_product/issues/166)) ([6db1409](https://github.com/chasef07/acuity_product/commit/6db1409eb2368390de283fbf526de26c3e53349b))

## Changelog

All notable changes to Acuity Product will be documented in this file.
