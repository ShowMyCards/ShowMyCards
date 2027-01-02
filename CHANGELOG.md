# Changelog

## [0.6.0](https://github.com/ShowMyCards/ShowMyCards/compare/v0.5.1...v0.6.0) (2027-01-02)


### Features

* **backend:** local Scryfall-syntax collection search ([#261](https://github.com/ShowMyCards/ShowMyCards/issues/261)) ([#276](https://github.com/ShowMyCards/ShowMyCards/issues/276)) ([2753f23](https://github.com/ShowMyCards/ShowMyCards/commit/2753f235a1c923cdb545f06aa7432881e47eb68a))
* **backend:** stack-merging inventory write helpers ([#262](https://github.com/ShowMyCards/ShowMyCards/issues/262)) ([#278](https://github.com/ShowMyCards/ShowMyCards/issues/278)) ([9f0f4aa](https://github.com/ShowMyCards/ShowMyCards/commit/9f0f4aab029923755ce4fd72aad54e8ddaf0c986))
* **cards:** unified cards page replacing search and inventory browsing ([#280](https://github.com/ShowMyCards/ShowMyCards/issues/280)) ([9f2f00c](https://github.com/ShowMyCards/ShowMyCards/commit/9f2f00cde894e68444cf26b0bae17e501c15593f))


### Bug Fixes

* prevent multi-select action bar buttons from overflowing ([#282](https://github.com/ShowMyCards/ShowMyCards/issues/282)) ([998aa71](https://github.com/ShowMyCards/ShowMyCards/commit/998aa71046dc88676c529de691ca318ab61cd7f3))
* raise modal max-height so Add to deck actions fit without scrolling ([#283](https://github.com/ShowMyCards/ShowMyCards/issues/283)) ([6312be1](https://github.com/ShowMyCards/ShowMyCards/commit/6312be1d8060af47b4506239bd3cd89527c13e11))

## [0.5.1](https://github.com/ShowMyCards/ShowMyCards/compare/v0.5.0...v0.5.1) (2026-12-23)


### Bug Fixes

* **frontend:** merge inventory cards split across pages ([#259](https://github.com/ShowMyCards/ShowMyCards/issues/259)) ([37b3178](https://github.com/ShowMyCards/ShowMyCards/commit/37b31781f5d7e210cb9f11e696dbd1c805e52bec))


### Dependencies

* **deps:** update dependency daisyui to v5.8.3 ([#254](https://github.com/ShowMyCards/ShowMyCards/issues/254)) ([15fcc54](https://github.com/ShowMyCards/ShowMyCards/commit/15fcc54bb1bd2034206fc4af784bf268a525253e))
* **deps:** update dependency prettier to v3.10.3 ([#255](https://github.com/ShowMyCards/ShowMyCards/issues/255)) ([435944b](https://github.com/ShowMyCards/ShowMyCards/commit/435944b0732bb158605ac2753fa4d8749d402c57))

## [0.5.0](https://github.com/ShowMyCards/ShowMyCards/compare/v0.4.0...v0.5.0) (2026-12-20)


### Features

* determine deck format legality ([#209](https://github.com/ShowMyCards/ShowMyCards/issues/209)) ([b89f45c](https://github.com/ShowMyCards/ShowMyCards/commit/b89f45c966162643e8a81d4389188ee3e94879bb))
* edit task schedules on the Jobs page ([#217](https://github.com/ShowMyCards/ShowMyCards/issues/217)) ([45ec52a](https://github.com/ShowMyCards/ShowMyCards/commit/45ec52af3f642f15022cacc0f04dd6e2df1cbd5c))
* export cards from decks and lists ([#206](https://github.com/ShowMyCards/ShowMyCards/issues/206)) ([10fd5a9](https://github.com/ShowMyCards/ShowMyCards/commit/10fd5a968e9731002c15cc2102891d2a0afad098))
* **frontend:** load more search results beyond Scryfall's first page ([#244](https://github.com/ShowMyCards/ShowMyCards/issues/244)) ([57b4ab1](https://github.com/ShowMyCards/ShowMyCards/commit/57b4ab1795882c259fb8cbcdb2d5a313ddf96864))
* incremental scryfall sync ([#229](https://github.com/ShowMyCards/ShowMyCards/issues/229)) ([67f242d](https://github.com/ShowMyCards/ShowMyCards/commit/67f242df08e0bb60e7d16771fd5864bdad042b38))
* job detail view and registry-driven job history labels ([#218](https://github.com/ShowMyCards/ShowMyCards/issues/218)) ([20ef7bd](https://github.com/ShowMyCards/ShowMyCards/commit/20ef7bdf8629556cb864ffe0d36818ae3f2e160c))
* localize card names in deck view ([#220](https://github.com/ShowMyCards/ShowMyCards/issues/220)) ([c332857](https://github.com/ShowMyCards/ShowMyCards/commit/c33285741a66f0283a1cdc741be5a8e45f047478))
* move tokens and other extras into a separate Other deck section ([#213](https://github.com/ShowMyCards/ShowMyCards/issues/213)) ([95ed0d5](https://github.com/ShowMyCards/ShowMyCards/commit/95ed0d5886517e286162294b9e7ee0b257f207e2))
* order storage locations ([#227](https://github.com/ShowMyCards/ShowMyCards/issues/227)) ([fb7626a](https://github.com/ShowMyCards/ShowMyCards/commit/fb7626aa408f587446d55606c229721f246edd82))
* preserve search query in the URL ([#132](https://github.com/ShowMyCards/ShowMyCards/issues/132)) ([#212](https://github.com/ShowMyCards/ShowMyCards/issues/212)) ([01f2aa0](https://github.com/ShowMyCards/ShowMyCards/commit/01f2aa068d4f8c266b778815cde8bf90ef0e49e9))
* record a Job for every scheduled task run ([#215](https://github.com/ShowMyCards/ShowMyCards/issues/215)) ([4762dd7](https://github.com/ShowMyCards/ShowMyCards/commit/4762dd7e2902b8181cc1af6e622f87ed02a86d75))
* redesign dashboard with actionable KPIs, alerts, decks, lists, … ([#241](https://github.com/ShowMyCards/ShowMyCards/issues/241)) ([ec034f4](https://github.com/ShowMyCards/ShowMyCards/commit/ec034f409fca72355ff9ffe05586696a4f8cba57))
* run any scheduled task on demand ([#216](https://github.com/ShowMyCards/ShowMyCards/issues/216)) ([db2b908](https://github.com/ShowMyCards/ShowMyCards/commit/db2b9088c647bcba56133daff1f0d63fcdc23beb))
* show reason for deck overcommitment ([#208](https://github.com/ShowMyCards/ShowMyCards/issues/208)) ([3d95c52](https://github.com/ShowMyCards/ShowMyCards/commit/3d95c5297791bca8755fbfef8276ac42b871d987))
* standardize task settings keys and drive scheduler API from the registry ([#214](https://github.com/ShowMyCards/ShowMyCards/issues/214)) ([d58437f](https://github.com/ShowMyCards/ShowMyCards/commit/d58437f98773aa66f38fe9581b6fe3fc2126cefb))


### Bug Fixes

* backfill English prices for non-English cards in dashboard and s… ([#239](https://github.com/ShowMyCards/ShowMyCards/issues/239)) ([58b4449](https://github.com/ShowMyCards/ShowMyCards/commit/58b44495766cb0b275ad6a94c86d8b1712ee4c71))
* **deps:** resolve Go and css-what security advisories ([#246](https://github.com/ShowMyCards/ShowMyCards/issues/246)) ([4936e94](https://github.com/ShowMyCards/ShowMyCards/commit/4936e94687888c7ea25f4f0726588f02b78e7131))
* **frontend:** fetch set icons from /api/sets/code/:code/icon in SetIcon ([#240](https://github.com/ShowMyCards/ShowMyCards/issues/240)) ([920d4b1](https://github.com/ShowMyCards/ShowMyCards/commit/920d4b168160ed932e522d3a44e2819a41b66419))
* record deck re-sort result on bulk import job ([#224](https://github.com/ShowMyCards/ShowMyCards/issues/224)) ([4b9002e](https://github.com/ShowMyCards/ShowMyCards/commit/4b9002eba8eac159987646434bed1cfc52234081))
* redownload set icon when a set code is reassigned ([#238](https://github.com/ShowMyCards/ShowMyCards/issues/238)) ([d3b47bb](https://github.com/ShowMyCards/ShowMyCards/commit/d3b47bb5e4c1d15ceb0c5d9cf68d8b81cab52441))
* replace sets catalog transactionally to avoid code unique constr… ([#225](https://github.com/ShowMyCards/ShowMyCards/issues/225)) ([320e046](https://github.com/ShowMyCards/ShowMyCards/commit/320e046b5811292d7a0b846ade9999e722b09b53))
* show clickable non-english owned other printings ([#228](https://github.com/ShowMyCards/ShowMyCards/issues/228)) ([359b5da](https://github.com/ShowMyCards/ShowMyCards/commit/359b5da6c58c0432ec5d736369983b16884379b8))
* show empty state, typo suggestions and Scryfall warnings in search ([#243](https://github.com/ShowMyCards/ShowMyCards/issues/243)) ([3aaf326](https://github.com/ShowMyCards/ShowMyCards/commit/3aaf3262051740e8ccf4392a6b5d7651fdf36f13))


### Dependencies

* **deps:** update golang:1.26-alpine docker digest to 4d2cf55 ([#251](https://github.com/ShowMyCards/ShowMyCards/issues/251)) ([f90be40](https://github.com/ShowMyCards/ShowMyCards/commit/f90be407221ce50054206430e21b592b19d2695e))
* **deps:** update golang:1.26-alpine docker digest to d343892 ([#248](https://github.com/ShowMyCards/ShowMyCards/issues/248)) ([2c297f8](https://github.com/ShowMyCards/ShowMyCards/commit/2c297f88621565c5ec61ade922b137a91c54d508))
* **deps:** update oven/bun:1-alpine docker digest to da81667 ([#235](https://github.com/ShowMyCards/ShowMyCards/issues/235)) ([62f01a6](https://github.com/ShowMyCards/ShowMyCards/commit/62f01a64b8dc2c186ad62dae3f74a07f8ab20644))

## [0.4.0](https://github.com/ShowMyCards/ShowMyCards/compare/v0.3.0...v0.4.0) (2026-11-19)


### Features

* **#98:** add deck building with collection availability ([#157](https://github.com/ShowMyCards/ShowMyCards/issues/157)) ([021d80d](https://github.com/ShowMyCards/ShowMyCards/commit/021d80ddb6052d3c10f87eeaf8896dba8d74b24a))
* add all cards view with sorting by price ([#162](https://github.com/ShowMyCards/ShowMyCards/issues/162)) ([e17f0c1](https://github.com/ShowMyCards/ShowMyCards/commit/e17f0c102c797bfc897425d0534909085e1dd020))
* add support for ManaBox syntax in import screen ([#145](https://github.com/ShowMyCards/ShowMyCards/issues/145)) ([dec0507](https://github.com/ShowMyCards/ShowMyCards/commit/dec05074b33f33cf2a9076555ed7d9d9e6ddfd07))
* allow partial card relocation ([#122](https://github.com/ShowMyCards/ShowMyCards/issues/122)) ([1a54d8b](https://github.com/ShowMyCards/ShowMyCards/commit/1a54d8be6865d3a174236f5bc5f2668f33a6641a))
* **backend:** add deck lists foundation (FR98 milestone 1a) ([#113](https://github.com/ShowMyCards/ShowMyCards/issues/113)) ([7020498](https://github.com/ShowMyCards/ShowMyCards/commit/702049810b629f2f5ca6558b44d6a9f00e56dbf0))
* **backend:** add scheduled gzipped JSON backups (FR90) ([#131](https://github.com/ShowMyCards/ShowMyCards/issues/131)) ([ff7d014](https://github.com/ShowMyCards/ShowMyCards/commit/ff7d014f4653e8887d8990dec375f9c6885682cb))
* **backend:** add symbology scheduled task and symbol SVG endpoint ([#104](https://github.com/ShowMyCards/ShowMyCards/issues/104)) ([#130](https://github.com/ShowMyCards/ShowMyCards/issues/130)) ([255998f](https://github.com/ShowMyCards/ShowMyCards/commit/255998f4021d800f7d19d2b31b714a6f82e748a9))
* **backend:** deck allocation service + deck item endpoints (FR98 1b) ([#146](https://github.com/ShowMyCards/ShowMyCards/issues/146)) ([28a976a](https://github.com/ShowMyCards/ShowMyCards/commit/28a976a61fadca282fea6a15f86172058a933cdc))
* **backend:** ingest Scryfall bulk data as gzipped JSONL ([#155](https://github.com/ShowMyCards/ShowMyCards/issues/155)) ([38c0019](https://github.com/ShowMyCards/ShowMyCards/commit/38c0019b2e63bcbf5ed5c8eee57ff5d9580ac7f0))
* **decks:** merge cards moved between zones and return 409 for duplicates ([#191](https://github.com/ShowMyCards/ShowMyCards/issues/191)) ([29a01fd](https://github.com/ShowMyCards/ShowMyCards/commit/29a01fd1d1244b9f70f50ccb30b8ab6e674314ff))
* display card title in card language ([#110](https://github.com/ShowMyCards/ShowMyCards/issues/110)) ([137e34f](https://github.com/ShowMyCards/ShowMyCards/commit/137e34ff08613f732699503af8b66586db146f3a))


### Bug Fixes

* **#171:** raise frontend body size limit so large backups can be res… ([#172](https://github.com/ShowMyCards/ShowMyCards/issues/172)) ([40f3fbb](https://github.com/ShowMyCards/ShowMyCards/commit/40f3fbb13f2287d452be8a5bfa0dbbdbdc70a7f2))
* **#173:** make set code comparisons in sorting rules case-insensitive ([#174](https://github.com/ShowMyCards/ShowMyCards/issues/174)) ([7db2034](https://github.com/ShowMyCards/ShowMyCards/commit/7db2034bd87a2c488d85586992fdba890b9db778))
* **#190:** handle remaining collector-number gaps on import ([#192](https://github.com/ShowMyCards/ShowMyCards/issues/192)) ([0280e80](https://github.com/ShowMyCards/ShowMyCards/commit/0280e80a86cad0cf605e3224c69a380f8ef3daa3))
* add edit and delete controls for lists ([#124](https://github.com/ShowMyCards/ShowMyCards/issues/124)) ([#127](https://github.com/ShowMyCards/ShowMyCards/issues/127)) ([8e6776e](https://github.com/ShowMyCards/ShowMyCards/commit/8e6776ed3247f788053716cbf5047641462c459c))
* allow sending cards to arbitrary locations ([#147](https://github.com/ShowMyCards/ShowMyCards/issues/147)) ([cab66c1](https://github.com/ShowMyCards/ShowMyCards/commit/cab66c129b029036211a87183f00a8880b85ed24))
* back-fill English prices for non-English list items ([#128](https://github.com/ShowMyCards/ShowMyCards/issues/128)) ([e2a7735](https://github.com/ShowMyCards/ShowMyCards/commit/e2a7735a6d0027be672b1f1097f128d9fa98aa85))
* **backend:** bump Go toolchain to 1.26.4 for stdlib vulns ([#120](https://github.com/ShowMyCards/ShowMyCards/issues/120)) ([30f7ac7](https://github.com/ShowMyCards/ShowMyCards/commit/30f7ac7d8785bc31bd62ed3003c317d378db7d7d))
* dashboard currency ([#163](https://github.com/ShowMyCards/ShowMyCards/issues/163)) ([5193f96](https://github.com/ShowMyCards/ShowMyCards/commit/5193f96ab24917c53bb80e49c90f20345d0ebfe8))
* **deps:** catch up dependencies and clear all security advisories ([#186](https://github.com/ShowMyCards/ShowMyCards/issues/186)) ([c76776d](https://github.com/ShowMyCards/ShowMyCards/commit/c76776dd810c87fa548c5e8f4e8578b0793e3972))
* **deps:** clear govulncheck and bun audit findings blocking all merges ([#150](https://github.com/ShowMyCards/ShowMyCards/issues/150)) ([2dcbd34](https://github.com/ShowMyCards/ShowMyCards/commit/2dcbd3448750bb2d94d5656b46ce9f4906066879))
* **deps:** pin esbuild &gt;=0.28.1 to clear RCE advisory GHSA-gv7w-rqvm-qjhr ([#142](https://github.com/ShowMyCards/ShowMyCards/issues/142)) ([2f02e0f](https://github.com/ShowMyCards/ShowMyCards/commit/2f02e0fd8c0ba8472d6851db6bcdb005f78ecb87))
* display prices for non-english cards ([#118](https://github.com/ShowMyCards/ShowMyCards/issues/118)) ([409fe62](https://github.com/ShowMyCards/ShowMyCards/commit/409fe62a37d11f70ae7d0290b2367d288c43bc76))
* **docker:** repin golang base image to digest shipping Go 1.26.4 ([#121](https://github.com/ShowMyCards/ShowMyCards/issues/121)) ([d109bde](https://github.com/ShowMyCards/ShowMyCards/commit/d109bde3e0d671c666ad0f48e6998db2377de724))
* expose set_type to sorting rule expressions ([#175](https://github.com/ShowMyCards/ShowMyCards/issues/175)) ([99df025](https://github.com/ShowMyCards/ShowMyCards/commit/99df0253a2a1a797a76543cd8a5d008c147ac28c))
* **frontend:** card back button returns to originating page ([#116](https://github.com/ShowMyCards/ShowMyCards/issues/116)) ([#129](https://github.com/ShowMyCards/ShowMyCards/issues/129)) ([77c0fb4](https://github.com/ShowMyCards/ShowMyCards/commit/77c0fb4f2a2e990824361dda0e7e69280d5a0a87))
* **frontend:** close create-list dialog and surface feedback ([#123](https://github.com/ShowMyCards/ShowMyCards/issues/123)) ([#126](https://github.com/ShowMyCards/ShowMyCards/issues/126)) ([ef5c838](https://github.com/ShowMyCards/ShowMyCards/commit/ef5c8386997344f9784d256df692e7919d4dd140))
* group card instances by storage location ([#114](https://github.com/ShowMyCards/ShowMyCards/issues/114)) ([bd97ff9](https://github.com/ShowMyCards/ShowMyCards/commit/bd97ff9c0c3019eb458b49bfe294ef196dfceba7))
* load all storage locations in non-paginating views ([#148](https://github.com/ShowMyCards/ShowMyCards/issues/148)) ([f06e485](https://github.com/ShowMyCards/ShowMyCards/commit/f06e485945437329e7c570ef64b4d29edbecba2d))


### Dependencies

* **deps:** update actions/checkout action to v7 ([#193](https://github.com/ShowMyCards/ShowMyCards/issues/193)) ([52e8d52](https://github.com/ShowMyCards/ShowMyCards/commit/52e8d52da148d75c0b157113ca79375df8574fab))
* **deps:** update actions/setup-go action to v7 ([#194](https://github.com/ShowMyCards/ShowMyCards/issues/194)) ([3353ded](https://github.com/ShowMyCards/ShowMyCards/commit/3353dedce5feb182ff6ef92df6305935191a4ebb))
* **deps:** update alpine:3.23 docker digest to 469c9ea ([#185](https://github.com/ShowMyCards/ShowMyCards/issues/185)) ([65b7db2](https://github.com/ShowMyCards/ShowMyCards/commit/65b7db28064075f75fa848ff8aa611cf781ad924))
* **deps:** update astral-sh/setup-uv action to v10 ([#195](https://github.com/ShowMyCards/ShowMyCards/issues/195)) ([01db878](https://github.com/ShowMyCards/ShowMyCards/commit/01db878c152857df4674cff2a31807f19328a0ca))
* **deps:** update dependency @lucide/svelte to v1 ([#196](https://github.com/ShowMyCards/ShowMyCards/issues/196)) ([2154055](https://github.com/ShowMyCards/ShowMyCards/commit/21540554e279dd9718d67a73867cd1568cdc972e))
* **deps:** update dependency postcss-selector-parser to v7 ([#197](https://github.com/ShowMyCards/ShowMyCards/issues/197)) ([5ffedd3](https://github.com/ShowMyCards/ShowMyCards/commit/5ffedd3e90c9630f7eb0aca6f0ae16c79cde9012))
* **deps:** update dependency prettier-plugin-svelte to v4 ([#198](https://github.com/ShowMyCards/ShowMyCards/issues/198)) ([2048fef](https://github.com/ShowMyCards/ShowMyCards/commit/2048fefe2fdc217feba099d3019049c05cad4e94))
* **deps:** update dependency theme-change to v3 ([#199](https://github.com/ShowMyCards/ShowMyCards/issues/199)) ([178b2de](https://github.com/ShowMyCards/ShowMyCards/commit/178b2deef294626a84ebdd26ce53fb3e83c1068f))
* **deps:** update dependency vitest-browser-svelte to v3 ([#201](https://github.com/ShowMyCards/ShowMyCards/issues/201)) ([ba08ace](https://github.com/ShowMyCards/ShowMyCards/commit/ba08acef2f1bb777b36723ece8d7c818d8f8ed75))
* **deps:** update golang:1.26-alpine docker digest to ecb67f9 ([#161](https://github.com/ShowMyCards/ShowMyCards/issues/161)) ([595ebd2](https://github.com/ShowMyCards/ShowMyCards/commit/595ebd20fdaf4950f6a4a145f32464c0c30cf082))
* **deps:** update googleapis/release-please-action action to v5 ([#202](https://github.com/ShowMyCards/ShowMyCards/issues/202)) ([ab2b630](https://github.com/ShowMyCards/ShowMyCards/commit/ab2b630efd1c87c2571e0dd60cbc24ae6cd5eba9))

## [0.3.0](https://github.com/ShowMyCards/ShowMyCards/compare/v0.2.0...v0.3.0) (2026-05-26)


### Features

* add filter for cards in collection ([#87](https://github.com/ShowMyCards/ShowMyCards/issues/87)) ([9348ad8](https://github.com/ShowMyCards/ShowMyCards/commit/9348ad89609a5621eb2fe48f6b458462153e8a59))
* add search builder ([#101](https://github.com/ShowMyCards/ShowMyCards/issues/101)) ([00ca3b4](https://github.com/ShowMyCards/ShowMyCards/commit/00ca3b4b5a3a6e8191b7cd9ae3999c8e7dbf6e55))
* enable SQLite WAL mode for safer hot backups ([#100](https://github.com/ShowMyCards/ShowMyCards/issues/100)) ([68bb8a1](https://github.com/ShowMyCards/ShowMyCards/commit/68bb8a1799d5c619aa12305e2505d1cce7e285ac))
* Scryfall shows sync state and failures in a UI Banner ([#99](https://github.com/ShowMyCards/ShowMyCards/issues/99)) ([8f014fd](https://github.com/ShowMyCards/ShowMyCards/commit/8f014fd3213be1230e7d3f3df65bb4d3592f0566))


### Bug Fixes

* address govulns, remove vendor directory ([#108](https://github.com/ShowMyCards/ShowMyCards/issues/108)) ([982e752](https://github.com/ShowMyCards/ShowMyCards/commit/982e752e5f30c62cfb2a4fae4865fa0d3ce9f938))
* drop non-valid settings keys ([#91](https://github.com/ShowMyCards/ShowMyCards/issues/91)) ([af8399b](https://github.com/ShowMyCards/ShowMyCards/commit/af8399b7cff534dc876d6f55866e9fd5276ec16d))
* frontend tests locally and in ci now work correctly ([#102](https://github.com/ShowMyCards/ShowMyCards/issues/102)) ([ec33819](https://github.com/ShowMyCards/ShowMyCards/commit/ec338196130afc44c75615ee41d7f2df10049a85))
* inventory reduction handling ([#96](https://github.com/ShowMyCards/ShowMyCards/issues/96)) ([e5903e1](https://github.com/ShowMyCards/ShowMyCards/commit/e5903e1de630bb2257fa350d68d4e66bc768a0cf))
* use proper import icon ([#97](https://github.com/ShowMyCards/ShowMyCards/issues/97)) ([05376b6](https://github.com/ShowMyCards/ShowMyCards/commit/05376b68acca32e9254fc6fc4c7a7edcf9d22e10))

## [0.2.0](https://github.com/ShowMyCards/ShowMyCards/compare/v0.1.0...v0.2.0) (2026-05-14)


### Features

* add card language for searching ([#81](https://github.com/ShowMyCards/ShowMyCards/issues/81)) ([8c5356d](https://github.com/ShowMyCards/ShowMyCards/commit/8c5356d92211573c7582c9cf2dded2205fed3349))
* display card language ([#67](https://github.com/ShowMyCards/ShowMyCards/issues/67)) ([6f1bb20](https://github.com/ShowMyCards/ShowMyCards/commit/6f1bb2069d1ca67087395d3acbb180950d9ab587))


### Bug Fixes

* **backend:** stabilise bulk data test on Linux CI ([#77](https://github.com/ShowMyCards/ShowMyCards/issues/77)) ([563b385](https://github.com/ShowMyCards/ShowMyCards/commit/563b3853fe3699b8c006d956d3b5484978239b5c))
* **ci:** allow GitHub Actions to create PRs in repo-settings script ([5f007db](https://github.com/ShowMyCards/ShowMyCards/commit/5f007db0124fcd71c081fbf1bd20bead74a29ebe))
* **ci:** allow GitHub Actions to create PRs in repo-settings script ([2d5f83b](https://github.com/ShowMyCards/ShowMyCards/commit/2d5f83bcd065c8527e972250fc832e8a7fd38800))
* **ci:** unblock release-please PRs from required checks ([#85](https://github.com/ShowMyCards/ShowMyCards/issues/85)) ([80e6be8](https://github.com/ShowMyCards/ShowMyCards/commit/80e6be8b22eb40162169b4bf82495a92b851d4ef))
* database location ([69f2752](https://github.com/ShowMyCards/ShowMyCards/commit/69f27525d05a8d61ef49a0a78e47f60f06e90f50))
* database location ([5590e62](https://github.com/ShowMyCards/ShowMyCards/commit/5590e62987420b19826bae76e9d5454246808438))
* inconsistent backend api path usage ([#64](https://github.com/ShowMyCards/ShowMyCards/issues/64)) ([0ffc268](https://github.com/ShowMyCards/ShowMyCards/commit/0ffc2686447dc103040dabf3f65f0fe882800d1e))
* scryfall rate limit ([#70](https://github.com/ShowMyCards/ShowMyCards/issues/70)) ([b624472](https://github.com/ShowMyCards/ShowMyCards/commit/b624472c0598673b6cc5f5e03430354b06f7785f))
* **security:** bump go toolchain to 1.26.3 to resolve govulncheck findings ([#82](https://github.com/ShowMyCards/ShowMyCards/issues/82)) ([c5bb30b](https://github.com/ShowMyCards/ShowMyCards/commit/c5bb30bd6c01c50c953a7ebbdb74932070764a9f)), closes [#74](https://github.com/ShowMyCards/ShowMyCards/issues/74)
* **security:** resolve bun audit findings in frontend and website ([#78](https://github.com/ShowMyCards/ShowMyCards/issues/78)) ([ea26ed8](https://github.com/ShowMyCards/ShowMyCards/commit/ea26ed861c1c2735b237865c21e2d24b400749fd))
