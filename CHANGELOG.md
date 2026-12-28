# Changelog

## [0.48.2](https://github.com/wera-jobs/Wera/compare/wera-v0.48.1...wera-v0.48.2) (2026-12-28)


### Bug Fixes

* December 27 review ([59bad0b](https://github.com/wera-jobs/Wera/commit/59bad0b75aba797e41fc6fb9c8287af9727e2bff))
* **deploy:** keep database backups private to the account ([#471](https://github.com/wera-jobs/Wera/issues/471)) ([8d67d52](https://github.com/wera-jobs/Wera/commit/8d67d52631fc12257978a44fc9d9b8cc8674a8ed))
* **fetch:** keep visible posting text that was read as hidden or as a tag ([#468](https://github.com/wera-jobs/Wera/issues/468)) ([3916308](https://github.com/wera-jobs/Wera/commit/39163088f1954456b0fe32d3a57dd31b90eb4044))
* **filter:** catch refusals with curly apostrophes and cities with accents ([#467](https://github.com/wera-jobs/Wera/issues/467)) ([4035b08](https://github.com/wera-jobs/Wera/commit/4035b08a3b0a7f17d162d7fd1f67ff6c097188f2))
* **interview:** stop the best reply from always being the longest ([#473](https://github.com/wera-jobs/Wera/issues/473)) ([c0f250b](https://github.com/wera-jobs/Wera/commit/c0f250b0130865c9d1a81f716aeb8f8daa36e825))
* **notify:** leave out an unknown work mode and keep U.S. whole ([#472](https://github.com/wera-jobs/Wera/issues/472)) ([89d34f6](https://github.com/wera-jobs/Wera/commit/89d34f6cf2a8bd83654aca6cb81420295605f1fc))
* **pay:** read pay that names a bonus on top ([#472](https://github.com/wera-jobs/Wera/issues/472)) ([eacef81](https://github.com/wera-jobs/Wera/commit/eacef81b25dd831696070019b4ce9827642a5c62))
* **pipeline:** give a new user the whole day's scores in the first run ([#469](https://github.com/wera-jobs/Wera/issues/469)) ([671d630](https://github.com/wera-jobs/Wera/commit/671d630b83058a7502c8089d389c0943ea2e0c30))
* **profile:** end a long draft at a sentence ([#472](https://github.com/wera-jobs/Wera/issues/472)) ([23ebf36](https://github.com/wera-jobs/Wera/commit/23ebf36aed87bee2a3378895b2693cadf94e72b6))
* **scoring:** hold a sponsorship refusal to the posting's own words ([#466](https://github.com/wera-jobs/Wera/issues/466)) ([106366e](https://github.com/wera-jobs/Wera/commit/106366ecdbb0f79daa8f4d408bba3692b2488d4d))
* **scoring:** keep requirements the trap rules mistook for orders ([#465](https://github.com/wera-jobs/Wera/issues/465)) ([f9b8e86](https://github.com/wera-jobs/Wera/commit/f9b8e86f79c6e4a1a6944e7f295fea5eecc4c567))
* **scoring:** report a streamed reply that was cut short ([#470](https://github.com/wera-jobs/Wera/issues/470)) ([a76e534](https://github.com/wera-jobs/Wera/commit/a76e534aafe667c86087e3a631ef48ab8dfaabaa))

## [0.48.1](https://github.com/wera-jobs/Wera/compare/wera-v0.48.0...wera-v0.48.1) (2026-12-24)


### Bug Fixes

* AI answers and file names from the Dec 24 hands-on test ([a6cb48c](https://github.com/wera-jobs/Wera/commit/a6cb48cd16144c4468cabfb51682b9a2808c80ea))
* **ai:** keep dates whole and answers to what the person said ([5dbfc48](https://github.com/wera-jobs/Wera/commit/5dbfc482b2ef9240f5a82225831c4df25ae89555))
* **api:** steady paging, plain-text search, real run state, and costs only for admins ([ffccdec](https://github.com/wera-jobs/Wera/commit/ffccdecbf73a71baac65ce81ac9cc235b1187d9c))
* **debug:** keep an attempt open when the test runner is busy ([f811e7a](https://github.com/wera-jobs/Wera/commit/f811e7a2dbc85bcb795a75fcefc46ad4d96085b2)), refs [#450](https://github.com/wera-jobs/Wera/issues/450)
* **files:** keep accented letters readable in file names ([059a157](https://github.com/wera-jobs/Wera/commit/059a157617143ffa681b3d4c73d69cfd787dee5c))
* **pay:** read amounts from the salary field without a pay word ([6ccf365](https://github.com/wera-jobs/Wera/commit/6ccf365f703a3c0e250f9274f8f775f672bd21bd)), refs [#442](https://github.com/wera-jobs/Wera/issues/442)
* **pipeline:** keep listed postings fresh and matches with work on them ([6d97bd7](https://github.com/wera-jobs/Wera/commit/6d97bd737361d10ea675589a8038661789e8c84c))
* **places:** read state, country and city names the same way everywhere ([9d29027](https://github.com/wera-jobs/Wera/commit/9d2902760580f010039101dd2651e63d38c3db43))
* **resume:** keep every part of an entry through LaTeX, and phones from any country ([c5bfb4d](https://github.com/wera-jobs/Wera/commit/c5bfb4d8c6dd1d46bf692e861082ee41ebd6f578)), refs [#441](https://github.com/wera-jobs/Wera/issues/441)
* second batch from the December 23 audit ([09297d7](https://github.com/wera-jobs/Wera/commit/09297d7a4adb259fca123630ba2126db192184cd))
* **tracker:** set the applied date once, count notices by what is new, and use the user's own weeks ([2c5e027](https://github.com/wera-jobs/Wera/commit/2c5e027024755783306f1c000a15aef70341e09c))

## [0.48.0](https://github.com/wera-jobs/Wera/compare/wera-v0.47.2...wera-v0.48.0) (2026-12-24)


### Features

* **tracker:** Undo brings a removed application back whole ([a0fd748](https://github.com/wera-jobs/Wera/commit/a0fd748e2347adc3bd28f147ffc90176409fdc79))


### Bug Fixes

* **autofill:** match options that have en or em dashes ([5f7dcba](https://github.com/wera-jobs/Wera/commit/5f7dcba46c1c73792075f435af402d0ecf396565)), refs [#440](https://github.com/wera-jobs/Wera/issues/440)
* December audit, batch 1 ([dd86820](https://github.com/wera-jobs/Wera/commit/dd86820b5d37bc1589d985890878ac549c50637c))
* **filter:** read state codes as codes, not words ([398c3cf](https://github.com/wera-jobs/Wera/commit/398c3cf5a3d51ac53db18172fba7ffe2125e5464)), refs [#435](https://github.com/wera-jobs/Wera/issues/435)
* **jobs:** match a posting by id only where it belongs, and keep applications intact ([f7d3218](https://github.com/wera-jobs/Wera/commit/f7d3218e5748636671cd96d9e508dde3fce36df0))
* **pipeline:** keep to the schedule and give up on a job system that refuses ([782708e](https://github.com/wera-jobs/Wera/commit/782708ea4c6167e2b49b9c49d2652fe6afc5b307))
* **sources:** say when a board is larger than its listing ([5c54092](https://github.com/wera-jobs/Wera/commit/5c54092f6a47ddc964bfa3cab1be2094a73d34c2)), refs [#432](https://github.com/wera-jobs/Wera/issues/432)

## [0.47.2](https://github.com/wera-jobs/Wera/compare/wera-v0.47.1...wera-v0.47.2) (2026-12-17)


### Bug Fixes

* **api:** let other sites show company logos ([9486111](https://github.com/wera-jobs/Wera/commit/9486111697686a87e13d9944799c7a6788d11b0e)), refs [#421](https://github.com/wera-jobs/Wera/issues/421)
* **api:** let test servers take jobs from 127.0.0.1 ([7111494](https://github.com/wera-jobs/Wera/commit/7111494d2251eaa28e00d0cb6e03d3fec1a8cd89))
* **api:** let test servers take jobs from 127.0.0.1 ([e51575f](https://github.com/wera-jobs/Wera/commit/e51575f6ee49bbadd0547987b8170b3b24c12137))
* **api:** refuse jobs from localhost and private networks ([666367a](https://github.com/wera-jobs/Wera/commit/666367a79338c204cc8f3f74c14f6d891bc10851)), refs [#422](https://github.com/wera-jobs/Wera/issues/422)
* **api:** score a waiting job when the user tracks or re-adds it ([f12993e](https://github.com/wera-jobs/Wera/commit/f12993e50cea26603bbf4e5cb6097805170a6726))
* **store:** match Indeed jobs whatever tracking the link carries ([778f60a](https://github.com/wera-jobs/Wera/commit/778f60a1cdb6a71d0c5d3e3e302aca8107fd3eb1)), refs [#423](https://github.com/wera-jobs/Wera/issues/423)
* swarm Dec 16 server fixes ([3a9d984](https://github.com/wera-jobs/Wera/commit/3a9d9846a1efc94af2218e0ba4f3d3037e9d08de))

## [0.47.1](https://github.com/wera-jobs/Wera/compare/wera-v0.47.0...wera-v0.47.1) (2026-12-12)


### Bug Fixes

* alerts, stale and dead boards, Oracle ID collisions and write deadlocks found by the Dec 11 sweep ([0bd3a91](https://github.com/wera-jobs/Wera/commit/0bd3a911fa79385244b960e67bb902bfcb27f950))
* **alerts:** send again what could not be sent, and say how long a problem lasted ([4b3c747](https://github.com/wera-jobs/Wera/commit/4b3c747d0f2a6fe905d02ea0f47436a7b362dfc8)), closes [#411](https://github.com/wera-jobs/Wera/issues/411)
* **api:** a client that gave up is not a server error ([8da80c2](https://github.com/wera-jobs/Wera/commit/8da80c2dc07bc7a8684dbdc7df574496c26253a4)), closes [#412](https://github.com/wera-jobs/Wera/issues/412)
* **oracle:** scope requisition numbers to their board ([195c7b6](https://github.com/wera-jobs/Wera/commit/195c7b65dc3fa37419299a8b5fad46a317495e5c)), closes [#415](https://github.com/wera-jobs/Wera/issues/415)
* **pipeline:** close unseen postings only on boards swept post by post, and let it run ([c80d8bd](https://github.com/wera-jobs/Wera/commit/c80d8bd303b7081419ee51ee05ff989c8729fa76)), closes [#413](https://github.com/wera-jobs/Wera/issues/413)
* **pipeline:** try dead boards again weekly, and let a revived board reopen its postings ([2a24b15](https://github.com/wera-jobs/Wera/commit/2a24b15300fdec7ef2485dd64f8130681f2cc8a3)), closes [#414](https://github.com/wera-jobs/Wera/issues/414)
* **store:** write embeddings and request counts in key order ([71ef494](https://github.com/wera-jobs/Wera/commit/71ef494c44b1fc9745e9b80e8abda5605eef32f5)), closes [#416](https://github.com/wera-jobs/Wera/issues/416)

## [0.47.0](https://github.com/wera-jobs/Wera/compare/wera-v0.46.4...wera-v0.47.0) (2026-12-12)


### Features

* **admin:** name the industries for the console ([d915be2](https://github.com/wera-jobs/Wera/commit/d915be2e1ca2a7d518c1314eaeecfad5b075e938))
* **admin:** name the industries for the console ([5b51d62](https://github.com/wera-jobs/Wera/commit/5b51d627ef1b330826d1bff7d59097555e3ab088))

## [0.46.4](https://github.com/wera-jobs/Wera/compare/wera-v0.46.3...wera-v0.46.4) (2026-12-11)


### Bug Fixes

* **pipeline:** use per-job advisory lock in ScoreNow ([#405](https://github.com/wera-jobs/Wera/issues/405)) ([ccaf03c](https://github.com/wera-jobs/Wera/commit/ccaf03c50e8ea54ebea7f638afe35aed454fc275))

## [0.46.3](https://github.com/wera-jobs/Wera/compare/wera-v0.46.2...wera-v0.46.3) (2026-12-10)


### Bug Fixes

* fast first profile save, faster active grading drain + /api/today metadata, dead 404 board handling, stale partial-sweep closing, and HTTP metrics ([#401](https://github.com/wera-jobs/Wera/issues/401)) ([6b64187](https://github.com/wera-jobs/Wera/commit/6b64187c395ee995fb0fcb42a1db03c45fc72f95))

## [0.46.2](https://github.com/wera-jobs/Wera/compare/wera-v0.46.1...wera-v0.46.2) (2026-12-09)


### Bug Fixes

* **deps:** bump golang.org/x/crypto ([feea069](https://github.com/wera-jobs/Wera/commit/feea069556668c110cb938c4bf86a98679f11a97))
* **deps:** bump golang.org/x/crypto from 0.59.0 to 0.60.0 in the go-modules group ([f55025f](https://github.com/wera-jobs/Wera/commit/f55025fbd89782f8da57ec3b895b0f137a17178d))
* Workday retries no longer stall runs ([14d37e8](https://github.com/wera-jobs/Wera/commit/14d37e8dad046d40a5b2d51389e59a29eb182bc4))
* **workday:** wait out refusals outside the shared throttle ([dcff811](https://github.com/wera-jobs/Wera/commit/dcff8117ba4299a1d74d1cc094c5d9c57f4a8a00))

## [0.46.1](https://github.com/wera-jobs/Wera/compare/wera-v0.46.0...wera-v0.46.1) (2026-12-05)


### Bug Fixes

* a new user's first AI scores come in about a minute ([05a67f5](https://github.com/wera-jobs/Wera/commit/05a67f5dae547f75e409a4d5d220510c7987012a))
* first profile save timed out embedding postings ([a0780d5](https://github.com/wera-jobs/Wera/commit/a0780d564a82be7ccb08281d6d00acdbc37708f1))
* **match:** a new user's first AI scores come in about a minute ([3373693](https://github.com/wera-jobs/Wera/commit/337369316649675382df34401806ec313a8d7e61)), closes [#169](https://github.com/wera-jobs/Wera/issues/169)
* **rank:** a first profile save no longer times out embedding postings ([f0af04e](https://github.com/wera-jobs/Wera/commit/f0af04e1054069034614cd3234f6f628c802de8e))

## [0.46.0](https://github.com/wera-jobs/Wera/compare/wera-v0.45.0...wera-v0.46.0) (2026-12-05)


### Features

* **companies:** track 1,164 more companies (round 2) ([a52ba44](https://github.com/wera-jobs/Wera/commit/a52ba44792e436ca60a1fc748fcac48ccec9d94f)), closes [#370](https://github.com/wera-jobs/Wera/issues/370)
* **notify:** push users' notices to their phones and computers ([be777bb](https://github.com/wera-jobs/Wera/commit/be777bb7f0de0d28fd8e14cb94b6e303bea07297))
* track 1,164 more companies (round 2) ([48f8992](https://github.com/wera-jobs/Wera/commit/48f8992c7de46b59d16b253803d542ba8f7f9309))
* Web Push for users' notices ([c7dd5c2](https://github.com/wera-jobs/Wera/commit/c7dd5c295f1fa314efe24b0d0f7ed130241d2704))


### Bug Fixes

* **deps:** bump github.com/pressly/goose/v3 ([8d36d2c](https://github.com/wera-jobs/Wera/commit/8d36d2c81dedd07da271c4bf3c5343d9c5f46e34))
* **deps:** bump github.com/pressly/goose/v3 from 3.30.1 to 3.30.2 in the go-modules group across 1 directory ([99bb7fe](https://github.com/wera-jobs/Wera/commit/99bb7fe29341a1bd43dc5be45c9e4ba2a803099d))
* **fetch:** retry boards that failed for a passing reason before giving up ([6b8b298](https://github.com/wera-jobs/Wera/commit/6b8b298bea1b255e5a90b50134fe9c4304c41de2))
* **fetch:** retry boards that failed for a passing reason before giving up ([89fa3a2](https://github.com/wera-jobs/Wera/commit/89fa3a20e3cb95ab966fe338be48f2e58a88df38))

## [0.45.0](https://github.com/wera-jobs/Wera/compare/wera-v0.44.0...wera-v0.45.0) (2026-12-05)


### Features

* **companies:** track 2,098 more companies ([10ffe12](https://github.com/wera-jobs/Wera/commit/10ffe1227dee32278272112fa2915ae8d4e057bf))
* **companies:** track 2,098 more companies found from H1B filings and Common Crawl ([51849c0](https://github.com/wera-jobs/Wera/commit/51849c0c99ba49a3b99f2a60cecca1b3c3d05925)), closes [#370](https://github.com/wera-jobs/Wera/issues/370)
* **companies:** track the company of every job a user adds ([f81cb4b](https://github.com/wera-jobs/Wera/commit/f81cb4b5bc093ad4951e8436ea5d80ab3c2138a2))
* **companies:** track the company of every job a user adds ([b84e31a](https://github.com/wera-jobs/Wera/commit/b84e31a4235edd1bb8d72a1b013f722a698bce72))
* **pipeline:** find a company's job board by its name ([e79a4b4](https://github.com/wera-jobs/Wera/commit/e79a4b44bd53bcc0690a06900d5683b57987293d))
* **ranking:** learn each user's taste from quick grades too ([aaaa190](https://github.com/wera-jobs/Wera/commit/aaaa1905192859c8639eec965ddea5d8d2675ef3))
* **ranking:** learn each user's taste from quick grades too ([3ab25ea](https://github.com/wera-jobs/Wera/commit/3ab25ea15a4886b0a83e27f74c5580681d1fb11d))
* **store:** list quick-graded job vectors for learning ([5867bfc](https://github.com/wera-jobs/Wera/commit/5867bfc8c414d5d905457f96091f610089430b8e))


### Refactoring

* **sources:** share board-slug guessing with the API ([45fd8f2](https://github.com/wera-jobs/Wera/commit/45fd8f23205540fd6e6559a6849b86ee2dc4f041))

## [0.44.0](https://github.com/wera-jobs/Wera/compare/wera-v0.43.0...wera-v0.44.0) (2026-12-05)


### Features

* **admin:** alerts for the admin, sent to phones by Web Push and ntfy ([af6ac19](https://github.com/wera-jobs/Wera/commit/af6ac197fbd68b0e7b4b3d6384daff1f76a9bf74))
* **admin:** authenticator codes for admins and no admin routes on the public API ([23f485a](https://github.com/wera-jobs/Wera/commit/23f485a6b1933243447cde4e600a763071a6fab9)), closes [#365](https://github.com/wera-jobs/Wera/issues/365)
* **admin:** MFA, alerts to phones, admin routes off the public API, and Dec 4 fixes ([31c3a50](https://github.com/wera-jobs/Wera/commit/31c3a507e399338354cf5d586cbca0b8c8d87ffb))


### Bug Fixes

* **admin:** a wrong authenticator code is a 400, not a sign-out ([079c390](https://github.com/wera-jobs/Wera/commit/079c390312459da20e8fb37b2be6b9f9fe3ffdde))
* **alerts:** the test alert opens the console's Alerts page ([5eabe61](https://github.com/wera-jobs/Wera/commit/5eabe61c47f261ef5a04a822b51e6c26fe6bda1a))
* **live-test:** give the nightly run typst and migrate before serving ([e87c020](https://github.com/wera-jobs/Wera/commit/e87c020ac2b25f354730a513bca45d975cc63751)), closes [#364](https://github.com/wera-jobs/Wera/issues/364)
* **scoring:** stop a user's background work when their account is deleted ([2dbafa6](https://github.com/wera-jobs/Wera/commit/2dbafa67e68827b8233409b150c44bb65d8674d7)), closes [#362](https://github.com/wera-jobs/Wera/issues/362)
* **store:** adding a job the user had before reopens it instead of failing ([c8b830e](https://github.com/wera-jobs/Wera/commit/c8b830e15a141ba0bcbbe7291349db42dedfa467)), closes [#363](https://github.com/wera-jobs/Wera/issues/363)

## [0.43.0](https://github.com/wera-jobs/Wera/compare/wera-v0.42.0...wera-v0.43.0) (2026-12-03)


### Features

* **assistant:** warm Ask Wera up before the first question ([3729d61](https://github.com/wera-jobs/Wera/commit/3729d61a834c67babbd5a7d3ea71877b40715f69))

## [0.42.0](https://github.com/wera-jobs/Wera/compare/wera-v0.41.1...wera-v0.42.0) (2026-12-03)


### Features

* **interview:** add the debug-a-codebase practice API ([852ba7c](https://github.com/wera-jobs/Wera/commit/852ba7cf78ea0d5829d2d70779266478fb282c6a)), closes [#351](https://github.com/wera-jobs/Wera/issues/351)
* **interview:** add the debugging-practice runner and the Tasks project ([9bf39f0](https://github.com/wera-jobs/Wera/commit/9bf39f064baf3477d258be102feb0e5a5dfdb1fc)), closes [#351](https://github.com/wera-jobs/Wera/issues/351)
* **interview:** add the Room Bookings and Shared Expenses debugging projects ([7de1589](https://github.com/wera-jobs/Wera/commit/7de15893775e59a93d8c5e79f676aa32528335cc)), closes [#351](https://github.com/wera-jobs/Wera/issues/351)
* **scoring:** keep the fit reason to what decides it, quote the posting in deep reviews ([836f413](https://github.com/wera-jobs/Wera/commit/836f41390330e0e5df2c4ec4f64bca80d8bf6f94))


### Documentation

* **interview:** describe the debug-a-codebase practice and its runner ([a0ac19a](https://github.com/wera-jobs/Wera/commit/a0ac19a0043c116404a72c66f31747db5a4b50ca))

## [0.41.1](https://github.com/wera-jobs/Wera/compare/wera-v0.41.0...wera-v0.41.1) (2026-12-03)


### Bug Fixes

* **ext:** autofill resume/education context, LinkedIn URL canonicalization, catalog matching, and manual salary ([#352](https://github.com/wera-jobs/Wera/issues/352)) ([3177854](https://github.com/wera-jobs/Wera/commit/3177854d671e23b07eaec19169957ca015d648d5))

## [0.41.0](https://github.com/wera-jobs/Wera/compare/wera-v0.40.0...wera-v0.41.0) (2026-11-28)


### Features

* **api:** all recent applications in one call, for a job board's cards ([6868849](https://github.com/wera-jobs/Wera/commit/6868849d019246924d899b5987121a2521d3399e))
* **api:** the user's recent applications at a company, for the repost warning ([605b9b0](https://github.com/wera-jobs/Wera/commit/605b9b0ca4c7ea245b3d0e834edeeea145ea6955))


### Bug Fixes

* **deploy:** the nightly live test runs under cron ([140a922](https://github.com/wera-jobs/Wera/commit/140a922b2f49fb62d7fa816d52c15580ad4868e3))

## [0.40.0](https://github.com/wera-jobs/Wera/compare/wera-v0.39.0...wera-v0.40.0) (2026-11-28)


### Features

* **api:** autofill quality from real use ([c874cc0](https://github.com/wera-jobs/Wera/commit/c874cc0365b11ba38fddf9d56739048445cda418))
* **api:** look up a job board's cards in one request ([5917306](https://github.com/wera-jobs/Wera/commit/591730635444f40ce6a78b44948c6faf60fd196b))
* **api:** serve the extension's site rules as data ([64117d4](https://github.com/wera-jobs/Wera/commit/64117d451e98e9def6b00ae48c40d20fd83bdc3d))
* record and show the extension's nightly live test ([2b0fc15](https://github.com/wera-jobs/Wera/commit/2b0fc15030d5373db4891483193f575eefe7816d))


### Bug Fixes

* **answers:** never claim a tool the question assumes ([596cf94](https://github.com/wera-jobs/Wera/commit/596cf940983ebe0048f3011d4726fdabd55bfd4e)), closes [#335](https://github.com/wera-jobs/Wera/issues/335)
* **details:** store "not a protected veteran" as not a veteran ([b6753a8](https://github.com/wera-jobs/Wera/commit/b6753a8182981299dc96cdaa376b28e36349aee2))

## [0.39.0](https://github.com/wera-jobs/Wera/compare/wera-v0.38.0...wera-v0.39.0) (2026-11-28)


### Features

* **api:** Ask Wera, an assistant grounded on the user's data ([708a689](https://github.com/wera-jobs/Wera/commit/708a689addb565c8ad47d569e12f6eb31e55f2db)), closes [#199](https://github.com/wera-jobs/Wera/issues/199)
* **api:** suggest tracker updates from forwarded recruiter replies ([7b8de72](https://github.com/wera-jobs/Wera/commit/7b8de726828272931280c4035d01cebaf7cf04ac)), closes [#201](https://github.com/wera-jobs/Wera/issues/201)
* **pipeline:** rank postings before their facts exist ([d2f3694](https://github.com/wera-jobs/Wera/commit/d2f36941706e2bc40492c758006ea26ed6c31316)), closes [#173](https://github.com/wera-jobs/Wera/issues/173)


### Bug Fixes

* **api:** keep assistant answers to the confirmed details ([93deb16](https://github.com/wera-jobs/Wera/commit/93deb16a8202225c48b3d7aeb67b42b51b92b539)), closes [#199](https://github.com/wera-jobs/Wera/issues/199)


### Refactoring

* satisfy golangci-lint in the assistant and email code ([ee9c2f7](https://github.com/wera-jobs/Wera/commit/ee9c2f7840d478c27ca1eeb43bb28aadae2ed8a5))

## [0.38.0](https://github.com/wera-jobs/Wera/compare/wera-v0.37.0...wera-v0.38.0) (2026-11-28)


### Features

* **api:** add applied_at to job views and reply rates by fit band to application analytics ([3a2e972](https://github.com/wera-jobs/Wera/commit/3a2e97283442d48cb56c95c428f6df887f0ee248))

## [0.37.0](https://github.com/wera-jobs/Wera/compare/wera-v0.36.1...wera-v0.37.0) (2026-11-26)


### Features

* **scoring:** ask for JSON mode and read JSON past bracketed prose ([55db7ce](https://github.com/wera-jobs/Wera/commit/55db7ced882d7d0261fbde602ba5e50064bbe224)), closes [#294](https://github.com/wera-jobs/Wera/issues/294)
* **scoring:** reuse facts across a role's postings for other cities ([2b9de33](https://github.com/wera-jobs/Wera/commit/2b9de33008e6ff1fd28c71f63b17b95a289a1d9a))
* **store:** show a role posted for several cities once in lists ([91bdb98](https://github.com/wera-jobs/Wera/commit/91bdb98e6fe33bbf6ba4b90226cf274055adf648)), closes [#293](https://github.com/wera-jobs/Wera/issues/293)


### Bug Fixes

* **sources:** stop false closures on large Workday boards, list Eightfold incrementally ([84a79b4](https://github.com/wera-jobs/Wera/commit/84a79b4bd5128b8b08dada90c3516df0d0adcc20)), closes [#292](https://github.com/wera-jobs/Wera/issues/292)
* **store:** keep fact-excluded jobs as excluded rows with their reason ([44a8db2](https://github.com/wera-jobs/Wera/commit/44a8db2f2fc0ff034925e29ac8c96c952249fbc6)), closes [#291](https://github.com/wera-jobs/Wera/issues/291)

## [0.36.1](https://github.com/wera-jobs/Wera/compare/wera-v0.36.0...wera-v0.36.1) (2026-11-25)


### Bug Fixes

* extract facts only as far as an inactive user's scores reach ([85ea6b0](https://github.com/wera-jobs/Wera/commit/85ea6b046f40cb1e94334f594f466dd505c64e18)), closes [#314](https://github.com/wera-jobs/Wera/issues/314)

## [0.36.0](https://github.com/wera-jobs/Wera/compare/wera-v0.35.5...wera-v0.36.0) (2026-11-25)


### Features

* add a cached public feed of recently found jobs ([acf6e19](https://github.com/wera-jobs/Wera/commit/acf6e1902e0d5aa6d38562dbf23f281d8b1d9125)), closes [#305](https://github.com/wera-jobs/Wera/issues/305)
* add a skill to the profile in one click and rescore the job ([951f537](https://github.com/wera-jobs/Wera/commit/951f537d2d8a98fd4e2a61767052f93377ed1441)), closes [#309](https://github.com/wera-jobs/Wera/issues/309)
* filter jobs and Today to followed companies ([bcc5179](https://github.com/wera-jobs/Wera/commit/bcc517908db4204da9e2a550f69e1ae95d9c0015)), closes [#311](https://github.com/wera-jobs/Wera/issues/311)
* keep contacts per application ([0db2c17](https://github.com/wera-jobs/Wera/commit/0db2c17479942d6004a60e3ad42c72965c36fb5e)), closes [#307](https://github.com/wera-jobs/Wera/issues/307)
* keep interview practice threads with follow-up questions ([2653486](https://github.com/wera-jobs/Wera/commit/26534861af4c2dcdc483b58c74ef694e26f2b2fa)), closes [#312](https://github.com/wera-jobs/Wera/issues/312)
* let signed-out visitors look up H-1B employers ([2bb66f6](https://github.com/wera-jobs/Wera/commit/2bb66f6cb75319a50acb3a724923e7bcc41e3dc0)), closes [#306](https://github.com/wera-jobs/Wera/issues/306)
* store a weekly application goal and count goal streaks ([a68fe21](https://github.com/wera-jobs/Wera/commit/a68fe21043bb2c6aade1bb0e38910ff467fdee73)), closes [#313](https://github.com/wera-jobs/Wera/issues/313)
* store offers and compare them with H-1B wage data ([3292db7](https://github.com/wera-jobs/Wera/commit/3292db7a44f67c236c825eb7e044f3cae4a861a2)), closes [#310](https://github.com/wera-jobs/Wera/issues/310)
* support several named base resumes and pick one to tailor from ([d2941f5](https://github.com/wera-jobs/Wera/commit/d2941f52413df1b461fe4fb7b4239423a38bd67f)), closes [#308](https://github.com/wera-jobs/Wera/issues/308)

## [0.35.5](https://github.com/wera-jobs/Wera/compare/wera-v0.35.4...wera-v0.35.5) (2026-11-24)


### Bug Fixes

* keep single line breaks in the cover letter PDF ([b0f6f68](https://github.com/wera-jobs/Wera/commit/b0f6f6819b09bec251a3a39f176f6a70d7f2340b))

## [0.35.4](https://github.com/wera-jobs/Wera/compare/wera-v0.35.3...wera-v0.35.4) (2026-11-23)


### Bug Fixes

* **api:** filter jobs again after a resolved work authorization conflict ([96c57f4](https://github.com/wera-jobs/Wera/commit/96c57f423cc24a0fafbdfb67e504240f39bee7ad)), closes [#286](https://github.com/wera-jobs/Wera/issues/286)
* **pipeline:** keep a job scored on demand when its facts exclude it ([4d8bbe3](https://github.com/wera-jobs/Wera/commit/4d8bbe3a1c2abeef7eedd25251ee3bc10c78ae70)), closes [#284](https://github.com/wera-jobs/Wera/issues/284)
* **pipeline:** keep sweeping a board until its new postings are saved ([01ab97b](https://github.com/wera-jobs/Wera/commit/01ab97bb5ad9b0e22af426dc1b6bdd9ba92a4105)), closes [#282](https://github.com/wera-jobs/Wera/issues/282)
* **resume:** read links back from LaTeX without their escapes ([5c3ec05](https://github.com/wera-jobs/Wera/commit/5c3ec0571c2c78a7dd674cb183630dec0828eb9c)), closes [#290](https://github.com/wera-jobs/Wera/issues/290)
* **sources:** report a Workday or Eightfold listing with failed pages ([b24aae4](https://github.com/wera-jobs/Wera/commit/b24aae4a6f7a3d23cf0fec207e14653444d233f1)), closes [#283](https://github.com/wera-jobs/Wera/issues/283)
* **sources:** treat an empty SmartRecruiters board as empty, not missing ([829c258](https://github.com/wera-jobs/Wera/commit/829c258e02afeea9089b1c35c02b3bc0b9f248c4)), closes [#287](https://github.com/wera-jobs/Wera/issues/287)
* **store:** clean and hash added jobs like fetched ones ([2d0e676](https://github.com/wera-jobs/Wera/commit/2d0e676d4af0ca0b967c4af353ba68ebf45fac21)), closes [#288](https://github.com/wera-jobs/Wera/issues/288)
* **store:** free advisory locks when the release context is canceled ([2c77577](https://github.com/wera-jobs/Wera/commit/2c775774f6a23eef1d4a937eb86b3fec1f36b648)), closes [#285](https://github.com/wera-jobs/Wera/issues/285)
* **store:** learn from linked scores and skip stale facts in resumes ([938b22a](https://github.com/wera-jobs/Wera/commit/938b22a17be6aff703303fb3257c3f05dd1c16b2)), closes [#289](https://github.com/wera-jobs/Wera/issues/289)

## [0.35.3](https://github.com/wera-jobs/Wera/compare/wera-v0.35.2...wera-v0.35.3) (2026-11-23)


### Bug Fixes

* **admin:** count every AI call in the admin spend figures ([1397f26](https://github.com/wera-jobs/Wera/commit/1397f267603b3d145cf7fb94a544a482046b5747)), closes [#265](https://github.com/wera-jobs/Wera/issues/265)
* **auth:** check reset links before hashing and keep account actions to the dashboard ([c18cd51](https://github.com/wera-jobs/Wera/commit/c18cd5178d011e9bf83ab971e4985fa42c79e026)), closes [#264](https://github.com/wera-jobs/Wera/issues/264) [#268](https://github.com/wera-jobs/Wera/issues/268)
* **jobs:** keep pay in other currencies out of the US-dollar minimum ([0ac0157](https://github.com/wera-jobs/Wera/commit/0ac0157f522e267800e46d41249bb0e2faa50357)), closes [#269](https://github.com/wera-jobs/Wera/issues/269)
* **jobs:** limit job additions and stop them spending other users' AI ([e5c8a53](https://github.com/wera-jobs/Wera/commit/e5c8a53d1c39829df7aebd13fce7962d4d56832b)), closes [#263](https://github.com/wera-jobs/Wera/issues/263)
* **resumes:** answer 500 when a saved resume can't be read back ([0bdeef4](https://github.com/wera-jobs/Wera/commit/0bdeef4e960c7874be96d5fa26e828ab30f8d472)), closes [#270](https://github.com/wera-jobs/Wera/issues/270)
* **resumes:** name .tex and .txt downloads with their own extension ([85eee58](https://github.com/wera-jobs/Wera/commit/85eee58c4a49bef7084bea12cb1a3aebb9c21e87)), closes [#266](https://github.com/wera-jobs/Wera/issues/266)
* **serve:** use one database pool and stop background work on shutdown ([99309e3](https://github.com/wera-jobs/Wera/commit/99309e3b9a827b01980b293ea541d6fe40005b6f)), closes [#267](https://github.com/wera-jobs/Wera/issues/267)

## [0.35.2](https://github.com/wera-jobs/Wera/compare/wera-v0.35.1...wera-v0.35.2) (2026-11-22)


### Bug Fixes

* **resume:** drop the colon for unlabeled skill groups ([0897b15](https://github.com/wera-jobs/Wera/commit/0897b15b288646a2496af901f246e7a9b8d4d743)), closes [#253](https://github.com/wera-jobs/Wera/issues/253)

## [0.35.1](https://github.com/wera-jobs/Wera/compare/wera-v0.35.0...wera-v0.35.1) (2026-11-22)


### Bug Fixes

* **deps:** bump the go-modules group with 3 updates ([7916668](https://github.com/wera-jobs/Wera/commit/7916668664999c0e53d086d6d3e486567716fe4a))


### Documentation

* **readme:** make README more concise and scannable ([52f1698](https://github.com/wera-jobs/Wera/commit/52f1698816201d3ab7b8535ee157eafa7d9ad79f))

## [0.35.0](https://github.com/wera-jobs/Wera/compare/wera-v0.34.0...wera-v0.35.0) (2026-11-21)


### Features

* **api:** interview prep for a tracked job ([f05b0f4](https://github.com/wera-jobs/Wera/commit/f05b0f4))

## [0.34.0](https://github.com/wera-jobs/Wera/compare/wera-v0.33.0...wera-v0.34.0) (2026-11-21)


### Features

* **api:** a weekly review of the search, from the user's own data ([f38afca](https://github.com/wera-jobs/Wera/commit/f38afca5d9695abdd4667ea1311da042cabf5539)), closes [#203](https://github.com/wera-jobs/Wera/issues/203)
* **api:** weekly review (C6) ([2f1e591](https://github.com/wera-jobs/Wera/commit/2f1e59105a06f270c03a81b2e886090d3a12a8b2))

## [0.33.0](https://github.com/wera-jobs/Wera/compare/wera-v0.32.0...wera-v0.33.0) (2026-11-19)


### Features

* **api:** connect the extension from the dashboard, without a password ([eb05897](https://github.com/wera-jobs/Wera/commit/eb05897eb23b31f8412d0d4a94d1e988a58b8ff0))
* **api:** how a job's posted pay compares with H-1B wages ([e997bbd](https://github.com/wera-jobs/Wera/commit/e997bbde74c00969d6c6259f62c226c3d4417168)), closes [#202](https://github.com/wera-jobs/Wera/issues/202)

## [0.32.0](https://github.com/wera-jobs/Wera/compare/wera-v0.31.0...wera-v0.32.0) (2026-11-19)


### Features

* **api:** import tracked jobs from a spreadsheet ([8c59567](https://github.com/wera-jobs/Wera/commit/8c595675b3141cc2994c08c8e4f543945307a974)), closes [#192](https://github.com/wera-jobs/Wera/issues/192)

## [0.31.0](https://github.com/wera-jobs/Wera/compare/wera-v0.30.0...wera-v0.31.0) (2026-11-19)


### Features

* **api:** draft follow-ups, thank-yous, referral requests and offer replies ([85b273e](https://github.com/wera-jobs/Wera/commit/85b273ee10b5330433f593122c200ac9f4834209)), closes [#195](https://github.com/wera-jobs/Wera/issues/195)


### Bug Fixes

* **api:** draft each kind of email only when the application has reached it ([8ed7cae](https://github.com/wera-jobs/Wera/commit/8ed7cae772e758992f5424d472b1dee721e9c5f0)), closes [#195](https://github.com/wera-jobs/Wera/issues/195)

## [0.30.0](https://github.com/wera-jobs/Wera/compare/wera-v0.29.0...wera-v0.30.0) (2026-11-19)


### Features

* **api:** company pages and following companies ([9fb66d1](https://github.com/wera-jobs/Wera/commit/9fb66d15db2fb6e5c762d4e81dde8372ecd3f9d3)), closes [#194](https://github.com/wera-jobs/Wera/issues/194)


### Bug Fixes

* **api:** count a company's matches instead of capping the list at 100 ([61e4a1d](https://github.com/wera-jobs/Wera/commit/61e4a1d3f02bb22bcb84abc5740b18553941b251)), closes [#194](https://github.com/wera-jobs/Wera/issues/194)

## [0.29.0](https://github.com/wera-jobs/Wera/compare/wera-v0.28.0...wera-v0.29.0) (2026-11-19)


### Features

* **api:** record which resume and letter went with each application ([1eb252e](https://github.com/wera-jobs/Wera/commit/1eb252e72c8a333a2a441156f227c9d79a5a3c2b))

## [0.28.0](https://github.com/wera-jobs/Wera/compare/wera-v0.27.0...wera-v0.28.0) (2026-11-19)


### Features

* **api:** record status history and summarize how applications are going ([e9bc6e3](https://github.com/wera-jobs/Wera/commit/e9bc6e3d672f8b7934bc35dd8aa7a0fdf4f0c2d5)), closes [#193](https://github.com/wera-jobs/Wera/issues/193)

## [0.27.0](https://github.com/wera-jobs/Wera/compare/wera-v0.26.0...wera-v0.27.0) (2026-11-19)


### Features

* **api:** saved searches ([a152926](https://github.com/wera-jobs/Wera/commit/a152926ea68ed2c78ae76303ac2a70c0f45065e5)), closes [#197](https://github.com/wera-jobs/Wera/issues/197)

## [0.26.0](https://github.com/wera-jobs/Wera/compare/wera-v0.25.0...wera-v0.26.0) (2026-11-19)


### Features

* **api:** in-app notifications for strong matches, closed postings and reminders ([1d8c873](https://github.com/wera-jobs/Wera/commit/1d8c87375d65af967a21598a875f52de8a8ecb30)), closes [#196](https://github.com/wera-jobs/Wera/issues/196)

## [0.25.0](https://github.com/wera-jobs/Wera/compare/wera-v0.24.0...wera-v0.25.0) (2026-11-19)


### Features

* **api:** find, keep and serve company logos ([832ea41](https://github.com/wera-jobs/Wera/commit/832ea4114eef471dffe0c4d98d978ab939b7ec95)), closes [#188](https://github.com/wera-jobs/Wera/issues/188)

## [0.24.0](https://github.com/wera-jobs/Wera/compare/wera-v0.23.0...wera-v0.24.0) (2026-11-19)


### Features

* **api:** flag postings the user can be early to ([ff90d24](https://github.com/wera-jobs/Wera/commit/ff90d2427083a141138301a5083cf10bd7caa1f8)), closes [#190](https://github.com/wera-jobs/Wera/issues/190)
* **api:** learn from why the user passed on a job ([48d5ff2](https://github.com/wera-jobs/Wera/commit/48d5ff24361fec11853260ca30796db273839b10)), closes [#191](https://github.com/wera-jobs/Wera/issues/191)
* **api:** next steps, a contact, interview events and archive per application ([b5367e2](https://github.com/wera-jobs/Wera/commit/b5367e2fb7da47872db98ac76f5e6d6839ac2c8a)), closes [#192](https://github.com/wera-jobs/Wera/issues/192)


### Bug Fixes

* **api:** only suggest dropping the level at the edge the reason points to ([2c6cf7e](https://github.com/wera-jobs/Wera/commit/2c6cf7e0fe351dc4c713ff4876eb06a61d7a2ecf)), closes [#191](https://github.com/wera-jobs/Wera/issues/191)

## [0.23.0](https://github.com/wera-jobs/Wera/compare/wera-v0.22.0...wera-v0.23.0) (2026-11-19)


### Features

* **api:** return the parts each fit score was computed from ([9b37254](https://github.com/wera-jobs/Wera/commit/9b3725473f8379cc4f5511df8867704963b458f3)), closes [#189](https://github.com/wera-jobs/Wera/issues/189)
* **api:** store each posting's pay, serve it with jobs, filter by it ([b66c2d9](https://github.com/wera-jobs/Wera/commit/b66c2d9f74fbd92a15a65951844afd1da9a03eed)), closes [#187](https://github.com/wera-jobs/Wera/issues/187)
* **pay:** read the pay a posting states from its text ([f6ad62f](https://github.com/wera-jobs/Wera/commit/f6ad62f6d46a9906cd78d6036a90070a25e2c422))

## [0.22.0](https://github.com/wera-jobs/Wera/compare/wera-v0.21.0...wera-v0.22.0) (2026-11-19)


### Features

* **api:** list where application details disagree with the profile ([336f707](https://github.com/wera-jobs/Wera/commit/336f7070ba38ef283929356cf802dfa3efc411a7))


### Bug Fixes

* **api:** give answers and cover letters the application details ([d9dfe60](https://github.com/wera-jobs/Wera/commit/d9dfe605eeb549a5091fd8dd431de6859da9da0c))
* **api:** rework a drafted answer that breaks the answer rules ([196d06c](https://github.com/wera-jobs/Wera/commit/196d06c6e8dd2e8b6ddc4a87e7c6961386222ef2))
* **profile:** application details win over the profile and resume in AI writing ([59d33ea](https://github.com/wera-jobs/Wera/commit/59d33ea2f6fa4bac6eaa103a8f39fb77ded58ee3))
* **profile:** never let the AI's request marker reach a form ([c044334](https://github.com/wera-jobs/Wera/commit/c0443347567892bcb48a135bdb686d442ea52c80))
* **profile:** work-rights facts stop at the candidate's own country ([d778db1](https://github.com/wera-jobs/Wera/commit/d778db189828b3c08b71fa87325e468f847398ad))

## [0.21.0](https://github.com/wera-jobs/Wera/compare/wera-v0.20.3...wera-v0.21.0) (2026-11-19)


### Features

* **api:** problem reports from the extension, listed for admins ([469c9b6](https://github.com/wera-jobs/Wera/commit/469c9b6453d853d8fe9c059c252d27f7ccb897aa))

## [0.20.3](https://github.com/wera-jobs/Wera/compare/wera-v0.20.2...wera-v0.20.3) (2026-11-17)


### Performance

* **api:** queue matching after profile saves beyond MATCH_CONCURRENCY ([4d6c1ec](https://github.com/wera-jobs/Wera/commit/4d6c1ec069595364ee65d4efeff7bfa74f92b096))
* **pipeline:** match users concurrently ([60e73f3](https://github.com/wera-jobs/Wera/commit/60e73f3b5d899b16509fcff1d4ff7ef4040d4b54))
* **ranking:** read only the postings TF-IDF needs and write only changed estimates ([34cc0f6](https://github.com/wera-jobs/Wera/commit/34cc0f6f322b432e088b385077f6888df0516785))
* **scoring:** cap shared facts per user per run ([c9755c9](https://github.com/wera-jobs/Wera/commit/c9755c9a867f2ebbc0b03c7543341a197ab57002))


### Documentation

* **env:** document FACTS_PER_RUN and MATCH_CONCURRENCY ([ae50ec5](https://github.com/wera-jobs/Wera/commit/ae50ec5e14c1c4ee35a9c65fc1e43ef01b525913))

## [0.20.2](https://github.com/wera-jobs/Wera/compare/wera-v0.20.1...wera-v0.20.2) (2026-11-17)


### Bug Fixes

* **resume:** render a link with no address as text instead of failing the preview ([a25dfcb](https://github.com/wera-jobs/Wera/commit/a25dfcb8cf1c75270f87c0ca74e20caa3baa5c11))

## [0.20.1](https://github.com/wera-jobs/Wera/compare/wera-v0.20.0...wera-v0.20.1) (2026-11-11)


### Bug Fixes

* **deps:** bump excelize, x/net and x/crypto for security fixes ([e3d90b5](https://github.com/wera-jobs/Wera/commit/e3d90b5d41d0a99d300ba87fb2b3d0b7f1c5ffd2))

## [0.20.0](https://github.com/wera-jobs/Wera/compare/wera-v0.19.0...wera-v0.20.0) (2026-11-11)


### Features

* **interview:** role tracks, stack tags and workplace email simulations ([082d7e1](https://github.com/wera-jobs/Wera/commit/082d7e125f19f8e90f1fd08c3e872d88214910a9))


### Documentation

* interview tracks and simulations ([3ddeeb5](https://github.com/wera-jobs/Wera/commit/3ddeeb596745451ce8de8eda05acab3e7233d49f))

## [0.19.0](https://github.com/wera-jobs/Wera/compare/wera-v0.18.1...wera-v0.19.0) (2026-11-11)


### Features

* **analytics:** site traffic without cookies, and API request counts ([cde0516](https://github.com/wera-jobs/Wera/commit/cde0516d1f3a41e5a8b64a7bd9fd7f82c775b34c))


### Bug Fixes

* **deps:** build with Go 1.27.4 for the net/http crash fix ([59502dc](https://github.com/wera-jobs/Wera/commit/59502dc4feeb303591475185db059aeec3a2656a))

## [0.18.1](https://github.com/wera-jobs/Wera/compare/wera-v0.18.0...wera-v0.18.1) (2026-11-11)


### Bug Fixes

* **ai:** read model replies that close their JSON too early ([48fc853](https://github.com/wera-jobs/Wera/commit/48fc85393b82428c84424c883ca72c545914d59a))
* **resume:** keep tailoring edits keyed b:ID and retry an unreadable reply ([e0ceb9f](https://github.com/wera-jobs/Wera/commit/e0ceb9f44e84c2f5633729ebbb57cf4d59133e77))

## [0.18.0](https://github.com/wera-jobs/Wera/compare/wera-v0.17.0...wera-v0.18.0) (2026-11-06)


### Features

* daily backups with weekly rotation and offsite copies ([da75364](https://github.com/wera-jobs/Wera/commit/da7536487bd281f8a006e94243188ad5514e2ecd))
* prune long-closed postings and superseded scores ([3774d68](https://github.com/wera-jobs/Wera/commit/3774d68084ba4355af2f0d99de87853e0d3ff26c))
* remove the excluded jobs API ([de51d51](https://github.com/wera-jobs/Wera/commit/de51d5181c253686ee63395015f9bf961bcbbf7d))
* store only matches per user ([5e565c2](https://github.com/wera-jobs/Wera/commit/5e565c2325d2bb0bf4fa07d42707be6c61a930ca))


### Documentation

* describe storage limits and their measurements ([c6467b7](https://github.com/wera-jobs/Wera/commit/c6467b7fde84cd8b65e99ab2a8130dbfe0addfc1))

## [0.17.0](https://github.com/wera-jobs/Wera/compare/wera-v0.16.0...wera-v0.17.0) (2026-11-06)


### Features

* put fresh postings first in Today and the scoring queue ([0485c0b](https://github.com/wera-jobs/Wera/commit/0485c0b851dd74ffba3d0ad630d66766cae12e1e))


### Documentation

* describe the freshness penalty in Today and the queue ([11ebfb0](https://github.com/wera-jobs/Wera/commit/11ebfb03338f254360cbe190d1f9cfed0390b778))

## [0.16.0](https://github.com/wera-jobs/Wera/compare/wera-v0.15.1...wera-v0.16.0) (2026-11-05)


### Features

* **api:** filter a new user's jobs while they set up ([7b648d2](https://github.com/wera-jobs/Wera/commit/7b648d26045fddeb4075210b50a6abd1954f46ff))
* **scoring:** grade every match with batched quick grades ([c2cb4e2](https://github.com/wera-jobs/Wera/commit/c2cb4e2449d8d72e5941a079e7eca869862dc928))


### Performance

* **store:** copy a user's new rule outcomes straight into user_jobs ([f6c784e](https://github.com/wera-jobs/Wera/commit/f6c784e7c4e40a36c205ee64a0dc0d9dd5be8d24))


### Documentation

* explain quick grades and the setup filter ([e0493f3](https://github.com/wera-jobs/Wera/commit/e0493f3978def1e5f49b5adf1c5abf0356964e4e))

## [0.15.1](https://github.com/wera-jobs/Wera/compare/wera-v0.15.0...wera-v0.15.1) (2026-11-04)


### Bug Fixes

* **api:** keep the profile hash when only spacing changes ([63ca4c1](https://github.com/wera-jobs/Wera/commit/63ca4c10911691b0add7552e8b327b391734e3c5))
* **pipeline:** keep scores when preferences change ([4f6a838](https://github.com/wera-jobs/Wera/commit/4f6a838fc5aed36094d03be5e2063e0a8520860c))

## [0.15.0](https://github.com/wera-jobs/Wera/compare/wera-v0.14.0...wera-v0.15.0) (2026-11-04)


### Features

* **api:** take a job off the tracker ([078db86](https://github.com/wera-jobs/Wera/commit/078db866ad23e2f3477613bf21c6c4ce6b70f5c7))


### Bug Fixes

* "Applied this week" counted every application row touched in the ([0d02f19](https://github.com/wera-jobs/Wera/commit/0d02f19ceaaa439056de3325a177ddfd2d5c1b98))
* **scoring:** write fit reasons to the user as "you" ([7fe9e08](https://github.com/wera-jobs/Wera/commit/7fe9e08fea850f9719c74108402fb892ed77e112))


### Performance

* **api:** count industries, companies and stats from live matches only ([0d02f19](https://github.com/wera-jobs/Wera/commit/0d02f19ceaaa439056de3325a177ddfd2d5c1b98))
* **store:** index postings by company and matches by stage ([041c474](https://github.com/wera-jobs/Wera/commit/041c4743b86fa6e0601a8efa5a9f4eb9b6f45e63))

## [0.14.0](https://github.com/wera-jobs/Wera/compare/wera-v0.13.0...wera-v0.14.0) (2026-11-04)


### Features

* **api:** filter and sort jobs by when they were posted ([a36332a](https://github.com/wera-jobs/Wera/commit/a36332a09ab0c9d8cf67177aa6f8742d99c7d73f))
* **api:** keep the posting date of jobs added from a page ([c574b2b](https://github.com/wera-jobs/Wera/commit/c574b2bca7277263722647af1e94116ccab20b8d))
* **pipeline:** close postings of boards unread for a week ([4725f61](https://github.com/wera-jobs/Wera/commit/4725f61e619730f975e389205c4023b738672772))
* **scoring:** score fresh postings before months-old ones ([eef2e81](https://github.com/wera-jobs/Wera/commit/eef2e81c49c167c093cf4b2e3a3401c03d930288))


### Documentation

* explain the run schedule and how stale postings are handled ([fcccdf5](https://github.com/wera-jobs/Wera/commit/fcccdf5d16f26bb8b0e72d8dbf6c75f3c13d7bf8))

## [0.13.0](https://github.com/wera-jobs/Wera/compare/wera-v0.12.0...wera-v0.13.0) (2026-11-04)


### Features

* **ext:** match a job page's keywords against the resume ([41776c3](https://github.com/wera-jobs/Wera/commit/41776c3907c61db852159da1999b93104965ac82))
* **resumes:** show the fit score a tailored resume earns ([540e07c](https://github.com/wera-jobs/Wera/commit/540e07caec7c9a45df8815b78ff65aa143188ef6))
* **worker:** run on chosen weekdays with RUN_DAYS ([d11c59c](https://github.com/wera-jobs/Wera/commit/d11c59c56510b63693393990ea5d38d3c1ccda96))


### Bug Fixes

* **deps:** bump github.com/jackc/pgx/v5 ([#108](https://github.com/wera-jobs/Wera/issues/108)) ([ef3f873](https://github.com/wera-jobs/Wera/commit/ef3f873a7f1920bb1a866715fc1effc4229121c6))

## [0.12.0](https://github.com/wera-jobs/Wera/compare/wera-v0.11.0...wera-v0.12.0) (2026-11-03)


### Features

* **mail:** send digests of new matches after pipeline runs ([dbdfe5e](https://github.com/wera-jobs/Wera/commit/dbdfe5e58c7c485e90da286593abe691ab29c0bb))
* **mail:** welcome accounts when they confirm their address ([2fb82b7](https://github.com/wera-jobs/Wera/commit/2fb82b7332d20a7258f089825930d7101c3250d2))


### Bug Fixes

* **fetch:** name wera-jobs.com in the User-Agent ([a2dc957](https://github.com/wera-jobs/Wera/commit/a2dc957c893d0dee6616ecd3e8935db6d31fed9b))
* **privacy:** remove email and AI notes with the account ([76e4c3a](https://github.com/wera-jobs/Wera/commit/76e4c3af069a67c341520bc51bfd1b1856739555))
* **rank:** spend no inactive scores on digests that cannot arrive ([96f6189](https://github.com/wera-jobs/Wera/commit/96f6189fc7518e2c88563ec48855dbad4e3de6d5))


### Documentation

* **readme:** describe Wera as the service it is today ([0499167](https://github.com/wera-jobs/Wera/commit/049916794f8ca251063000104fd73d4888a7f0eb))

## [0.11.0](https://github.com/wera-jobs/Wera/compare/wera-v0.10.0...wera-v0.11.0) (2026-11-01)


### Features

* **deploy:** run the public site on a named tunnel ([e7a7d5d](https://github.com/wera-jobs/Wera/commit/e7a7d5d3f0947c7d545688ae50f4dd229a2c724c))


### Documentation

* **readme:** point links at the wera-jobs org ([8253bc6](https://github.com/wera-jobs/Wera/commit/8253bc65042a8c61baaa07e9964ae2d0acf7fe87))

## [0.10.0](https://github.com/jessechumo/Wera/compare/wera-v0.9.1...wera-v0.10.0) (2026-10-31)


### Features

* **rank:** learn each user's fit from the AI's own scores ([27c1aaf](https://github.com/jessechumo/Wera/commit/27c1aafee6de830acd1135c155cbb62ff99c3738))
* **rank:** rank on what the fit score weighs ([0dc26c9](https://github.com/jessechumo/Wera/commit/0dc26c929c739fb5818e30cda3dc85bf92aa9842))


### Bug Fixes

* **companies:** follow five boards that moved and stop fetching five that are gone ([ab1e106](https://github.com/jessechumo/Wera/commit/ab1e1067c803c4608435303c891b22ccb04553a2))
* **rank:** keep the best jobs in order when many share an estimate ([2139dda](https://github.com/jessechumo/Wera/commit/2139ddac0c62e8de9d6a04344809741e2ca247ee))


### Documentation

* **home:** keep the Wi-Fi finding to what the logs show ([8fdf138](https://github.com/jessechumo/Wera/commit/8fdf1384ceb52eab54b0d549917ebcde0b630cd2))
* **home:** say that the server's Wi-Fi caused the long outages ([0584680](https://github.com/jessechumo/Wera/commit/0584680e62ff6f7acf3513cec74c9e50ee0acc9f))
* **readme:** describe how ranking learns from the AI's scores ([14655e7](https://github.com/jessechumo/Wera/commit/14655e7656fa50d555454fa7c23d4ba9e9df19b8))

## [0.9.1](https://github.com/jessechumo/Wera/compare/wera-v0.9.0...wera-v0.9.1) (2026-10-31)


### Bug Fixes

* **api:** never cut a character in half when shortening text ([8493c0b](https://github.com/jessechumo/Wera/commit/8493c0bf0caae86a9e30a8a1e9054548e0112ac9))
* **autofill:** never give a confident no that the data does not state ([6b1d292](https://github.com/jessechumo/Wera/commit/6b1d2924795a44bd1fc552c6ea2515a88b8a42a9))
* **deploy:** bring the public site back after a long network outage ([#82](https://github.com/jessechumo/Wera/issues/82)) ([7d890fa](https://github.com/jessechumo/Wera/commit/7d890fa30bf769acaae1e7209256bda0910ccab7))
* **fetch:** save postings with text Postgres refuses ([dd32b42](https://github.com/jessechumo/Wera/commit/dd32b42eac4150f79aa636a82c21b8acaa61a688))
* **fetch:** stop reading a company's name as a maintenance page ([29d7add](https://github.com/jessechumo/Wera/commit/29d7adde0168adb65553fd95de1dc4725d4179cf))
* **fetch:** stop reading a job's title as a maintenance page, and say why details fail ([6c8c853](https://github.com/jessechumo/Wera/commit/6c8c8530894525072b24c1b50048f47c0bc2ec21))
* **jobs:** keep added jobs open when their company is fetched ([58c8f45](https://github.com/jessechumo/Wera/commit/58c8f45d5ce780cb615945910771f72f5ce31603))
* release the outage recovery, the fetch fixes and the tracker fix ([b4b2721](https://github.com/jessechumo/Wera/commit/b4b2721992d275dfa28e16276e5e76936771c5c4))
* **resume:** count bullet suggestions against the user's AI budget ([944b7c0](https://github.com/jessechumo/Wera/commit/944b7c04d94f9dea0e64b015267f7f475126ba4b))
* **scoring:** stop a batch when the AI provider keeps failing ([b1d5a59](https://github.com/jessechumo/Wera/commit/b1d5a59951ef048ea96eeb185f12eec71de882c0))
* **serve:** schedule a catch-up run only after a run that happened ([bf8fe08](https://github.com/jessechumo/Wera/commit/bf8fe08e58be78661ee29e7e7d6a5f61f27c6119))
* **tracker:** keep applications whose posting has closed ([1e10009](https://github.com/jessechumo/Wera/commit/1e1000916cc8cbee8ec6778fe69a1296aa0c3557))


### Documentation

* **contributing:** say pull requests go to dev first ([4dcb813](https://github.com/jessechumo/Wera/commit/4dcb813e72f09d88bed7101d25826771be6c0629))
* **readme:** describe the home server, backups and what to do when things break ([ce0a097](https://github.com/jessechumo/Wera/commit/ce0a097d15faf803e443a9c83902e70b5fec958c))

## [0.9.0](https://github.com/jessechumo/Wera/compare/wera-v0.8.2...wera-v0.9.0) (2026-10-31)


### Features

* **scoring:** take traps for AI tools out of what models read ([54084f0](https://github.com/jessechumo/Wera/commit/54084f0e3963545755f49f0a97c4431c39c875b1))
* **scoring:** take traps for AI tools out of what models read ([#78](https://github.com/jessechumo/Wera/issues/78)) ([bb94da4](https://github.com/jessechumo/Wera/commit/bb94da4bed3b2ec82f4e6b7ae78f892cd44198b2))


### Documentation

* **security:** say how traps for AI tools are handled ([#79](https://github.com/jessechumo/Wera/issues/79)) ([3847eb5](https://github.com/jessechumo/Wera/commit/3847eb5b4b8d27b333a43853a6bcb06bc268dec6))

## [0.8.2](https://github.com/jessechumo/Wera/compare/wera-v0.8.1...wera-v0.8.2) (2026-10-28)


### Bug Fixes

* **scoring:** score from 0-10 ratings of each part of fit, rescore old scores in place ([#75](https://github.com/jessechumo/Wera/issues/75)) ([56f3742](https://github.com/jessechumo/Wera/commit/56f3742dca772015282f3a53e89712b13384a331))

## [0.8.1](https://github.com/jessechumo/Wera/compare/wera-v0.8.0...wera-v0.8.1) (2026-10-24)


### Bug Fixes

* **api:** recover panics in background tasks instead of crashing the server ([#72](https://github.com/jessechumo/Wera/issues/72)) ([a7afcdb](https://github.com/jessechumo/Wera/commit/a7afcdb0f7f78fef71e28775922f684bd74ec18e))

## [0.8.0](https://github.com/jessechumo/Wera/compare/wera-v0.7.2...wera-v0.8.0) (2026-10-22)


### Features

* **ai:** rework answers on request, from the user's own stories ([c5359db](https://github.com/jessechumo/Wera/commit/c5359db9e5997c480798d05dac5350e65e94f2a7))
* **ai:** rework answers on request, from the user's own stories ([bb29129](https://github.com/jessechumo/Wera/commit/bb291292d4dd8adcce86ec6e9ae8bc5494b4b326))

## [0.7.2](https://github.com/jessechumo/Wera/compare/wera-v0.7.1...wera-v0.7.2) (2026-10-22)


### Bug Fixes

* **ai:** tell form answers today's date ([18927e4](https://github.com/jessechumo/Wera/commit/18927e4c8ba476b6e6f47f16240266aee97749fd))
* **ai:** tell form answers today's date and drop start dates that have passed ([61d08f7](https://github.com/jessechumo/Wera/commit/61d08f714ec67b9a9c88d68077a71b77e196e10b))

## [0.7.1](https://github.com/jessechumo/Wera/compare/wera-v0.7.0...wera-v0.7.1) (2026-10-22)


### Bug Fixes

* **api:** reading application details never starts an AI import ([170fc5e](https://github.com/jessechumo/Wera/commit/170fc5e51e0af4fbfa5ca73968e35fafa337fe8d))
* **api:** self-identification starts unanswered, never declined ([54b45fe](https://github.com/jessechumo/Wera/commit/54b45fe4348862d7c0bb4a13f778ebe3a6d78499))

## [0.7.0](https://github.com/jessechumo/Wera/compare/wera-v0.6.0...wera-v0.7.0) (2026-10-22)


### Features

* **api:** fill application details from the profile and resume ([0ae9ca5](https://github.com/jessechumo/Wera/commit/0ae9ca5fe22bd32541017e9111255df47a3b14f5))
* **resume:** read a resume's jobs, schools and contact details ([43b84bd](https://github.com/jessechumo/Wera/commit/43b84bd70f050682c0da8fd25f1453ea4dcd99c1))

## [0.6.0](https://github.com/jessechumo/Wera/compare/wera-v0.5.0...wera-v0.6.0) (2026-10-21)


### Features

* **api:** cover letter as a PDF file ([8b18fb5](https://github.com/jessechumo/Wera/commit/8b18fb5817b044ac62e7dd5cd8af083fd58d8022))
* **api:** show which jobs the extension filled ([2e52cba](https://github.com/jessechumo/Wera/commit/2e52cba9539eec4d25f97517819a3c0cab22160d))
* better job ranking: Arctic Embed M plus a blended score ([8a6733e](https://github.com/jessechumo/Wera/commit/8a6733e19de77b6ad60b5e56ed526e3396c90e53))
* **embed:** give the model the query and document prefixes it expects ([cb359ba](https://github.com/jessechumo/Wera/commit/cb359ba0e80afdd44284029a52d8cacbdf9c41a3))
* **embed:** rank with Snowflake Arctic Embed M v1.5 ([928406f](https://github.com/jessechumo/Wera/commit/928406f71fbc52ea1b45923094e64c92eafbf9b8))
* **pipeline:** rank jobs by a blend of embeddings, words, skills and years ([dd4cd00](https://github.com/jessechumo/Wera/commit/dd4cd00d723b6a838b7a2bee8a76269bb85edb30))
* **relevance:** add similarity, skill-overlap and standardize helpers ([7ed9564](https://github.com/jessechumo/Wera/commit/7ed9564a28e7d0765e4da915041ac0313e1a1bcf))


### Bug Fixes

* **deps:** build with Go 1.27.3 ([c8c0a7c](https://github.com/jessechumo/Wera/commit/c8c0a7c4aed6156684e294773c5d5ab5fd5a0d79))
* **deps:** build with Go 1.27.3 ([a3e8db1](https://github.com/jessechumo/Wera/commit/a3e8db1eafb3c7bf273cf9f5422a9a95b0f5bf72))

## [0.5.0](https://github.com/jessechumo/Wera/compare/wera-v0.4.0...wera-v0.5.0) (2026-10-20)


### Features

* **companies:** accept Oracle, Workable and Rippling boards ([1678653](https://github.com/jessechumo/Wera/commit/1678653b106e758a87c86ab9f630aed3712ab8c4))
* **companies:** add 190 employers beyond tech ([2e9ceab](https://github.com/jessechumo/Wera/commit/2e9ceab539f34a56d7508e2a6581f5596a1c49f8))
* **companies:** add 2,688 employers found in public job lists ([faf94ed](https://github.com/jessechumo/Wera/commit/faf94edcf0f00cfcf5948aef697135519a60a353))
* **companies:** add 304 public companies and hospitals ([0b97056](https://github.com/jessechumo/Wera/commit/0b9705677db63e9b3b496e8205294d17c73e194e))
* **companies:** add 384 employers on Oracle, Workable and Rippling ([498743d](https://github.com/jessechumo/Wera/commit/498743d5da09cbdb89cc65f6db35bb409fa3b2b7))
* **companies:** add 987 employers found through Common Crawl ([e695ff2](https://github.com/jessechumo/Wera/commit/e695ff2b76b332b489a7a50ea4418de6657d7a34))
* **companies:** watch the job boards of jobs users add ([96af442](https://github.com/jessechumo/Wera/commit/96af4422a36cbd45503561c67740c24e0d99b7fa))
* **pipeline:** bound the time a run spends on job details ([897a30d](https://github.com/jessechumo/Wera/commit/897a30dcddf4049350d7878e26b13d8c5f6b5865))
* **profile:** write profiles and score jobs for any career ([b8821ef](https://github.com/jessechumo/Wera/commit/b8821ef972d3a537dd48e9d13ad48228e1b972fa))
* **roles:** add healthcare, business, education and trades careers ([c800ea7](https://github.com/jessechumo/Wera/commit/c800ea715eb4e6d88f875496f416e3de76113973))
* **roles:** group role families into career fields ([72103fd](https://github.com/jessechumo/Wera/commit/72103fdcca5065ac6478906b083264fc2115ce69))
* **sources:** read Oracle Recruiting Cloud career sites ([3ce2445](https://github.com/jessechumo/Wera/commit/3ce244525741fd1925156974ce337577b20b08de))
* **sources:** read Rippling job boards ([fb56075](https://github.com/jessechumo/Wera/commit/fb5607555cb9456dcc792a3ceedc72c7d0721fcd))
* **sources:** read the job board from a posting's address ([cdeeecc](https://github.com/jessechumo/Wera/commit/cdeeecc12efd7a8c5d627d0c85442738bcfcef9e))
* **sources:** read Workable job boards ([989d6ae](https://github.com/jessechumo/Wera/commit/989d6aebfb2a527d83bfca44eac80a2f45410bd7))
* support careers beyond tech and 190 more employers ([d891fc4](https://github.com/jessechumo/Wera/commit/d891fc4854b22af452d1444bd4dc72878f280fea))
* thousands of employers, three new job boards, and boards found from added jobs ([660aa6c](https://github.com/jessechumo/Wera/commit/660aa6c78df73a0e2a8a089aafeefab0e774b81c))


### Bug Fixes

* **store:** hand a board to the companies.yaml entry that lists it ([26b858f](https://github.com/jessechumo/Wera/commit/26b858f1cae0ce2c72c688b3c04928638013031b))


### Documentation

* describe career fields and the wider company list ([c19d7df](https://github.com/jessechumo/Wera/commit/c19d7df04ba1917d825302151e36eb422ad0717a))

## [0.4.0](https://github.com/jessechumo/Wera/compare/wera-v0.3.1...wera-v0.4.0) (2026-10-20)


### Features

* **applicant:** ask more application and self-identification questions ([717ddaa](https://github.com/jessechumo/Wera/commit/717ddaa2c13fe5fc085ad35d368b9682f878100a))
* **applicant:** remember answers given on application forms ([cab1713](https://github.com/jessechumo/Wera/commit/cab17131a9f7bf9168de15a5f68054f4859a7fc9))
* **ext:** record each application the extension fills ([a64a89f](https://github.com/jessechumo/Wera/commit/a64a89fb13bb7e00fa9389ed29564c0b530ce254))
* **ext:** suggest answers for a whole form page in one AI call ([4677494](https://github.com/jessechumo/Wera/commit/4677494be488ecf58ae99f9a4ba5b956da58bce9))
* **letters:** steer cover letters and tailored resumes ([40334bb](https://github.com/jessechumo/Wera/commit/40334bbe2483f7c5e921d3132f289eba7b6ac842))
* smarter autofill backend (answers bank, page suggestions, runs, new questions) ([e2ed2d5](https://github.com/jessechumo/Wera/commit/e2ed2d5f7122b286fee8b6c04cb75bad5f871782))
* smarter autofill backend (answers bank, page suggestions, runs, new questions) ([b1c38c8](https://github.com/jessechumo/Wera/commit/b1c38c8cc611dc8fd9778096d918b0949c9b4559))


### Bug Fixes

* **deps:** bump github.com/go-chi/chi/v5 ([41bf088](https://github.com/jessechumo/Wera/commit/41bf0888eaed9ee175f8acb5debdcdff564e12b9))
* **deps:** bump github.com/go-chi/chi/v5 from 5.4.0 to 5.5.0 in the go-modules group ([3db7e45](https://github.com/jessechumo/Wera/commit/3db7e45f050b8228c9779643c060c2b9a472f199))

## [0.3.1](https://github.com/jessechumo/Wera/compare/wera-v0.3.0...wera-v0.3.1) (2026-10-19)


### Documentation

* redraw architecture diagrams with logos and legends ([beaa4ca](https://github.com/jessechumo/Wera/commit/beaa4ca84034ecf7edab53088a78c8fb1e288159))

## [0.3.0](https://github.com/jessechumo/Wera/compare/wera-v0.2.1...wera-v0.3.0) (2026-10-19)


### Features

* **config:** AI_* settings with coral, deepinfra and openai presets ([f4b67ee](https://github.com/jessechumo/Wera/commit/f4b67eeab1a3ce633807f58c8a7d419967c5083e))
* **deploy:** one-folder server deploy with Caddy HTTPS ([b657b7a](https://github.com/jessechumo/Wera/commit/b657b7ac3210d547ef0f8b98621a81e52dfcf69a))
* **deploy:** one-folder server deploy with Caddy HTTPS ([1c4b1c8](https://github.com/jessechumo/Wera/commit/1c4b1c8af228e11152d1b45e43607bf61d29503a))
* **deploy:** run a local embedding model alongside the API ([9002f50](https://github.com/jessechumo/Wera/commit/9002f507a767bcdb93074782abc636337be8be43))
* **embed:** client for OpenAI-compatible embedding endpoints ([b6fc97a](https://github.com/jessechumo/Wera/commit/b6fc97aa66d0eac333176e1053373032716fd766))
* **pipeline:** rank by embeddings and limit AI scores per user ([915f26e](https://github.com/jessechumo/Wera/commit/915f26ec21a430d6918e25f279133bad97f5bf00))
* rank jobs by embeddings and limit per-user AI scores ([f70dded](https://github.com/jessechumo/Wera/commit/f70ddedf6283af540f0590f39adb09ff2d99d1e7))
* **scoring:** provider-neutral client and cost accounting ([0b4a0f7](https://github.com/jessechumo/Wera/commit/0b4a0f74ee99f8fc48321b594df4c276c7f757c8))
* **scoring:** shorter fit replies and a warm prompt cache ([e0668db](https://github.com/jessechumo/Wera/commit/e0668db9e85ba1740070950247d32faddcdf90d7))


### Documentation

* describe embedding ranking and the AI score limits ([f7297e4](https://github.com/jessechumo/Wera/commit/f7297e4aa551db4caf23a94b4bfeec7390917f68))
* document switching AI providers ([dd7d348](https://github.com/jessechumo/Wera/commit/dd7d3484286aaeaf8dbe16990be588d5949f8481))

## [0.2.1](https://github.com/jessechumo/Wera/compare/wera-v0.2.0...wera-v0.2.1) (2026-10-16)


### Bug Fixes

* **deps:** bump chi to 5.4.0 and goose to 3.29.0 ([ae81860](https://github.com/jessechumo/Wera/commit/ae818600081d16066dd0132603f6946a32114f0a))
* **deps:** bump chi to 5.4.0 and goose to 3.29.0 ([f5265c9](https://github.com/jessechumo/Wera/commit/f5265c97af04e25e90e661f200f3735b4e1c5da8))
* **deps:** close 15 security alerts and update CI ([709db14](https://github.com/jessechumo/Wera/commit/709db14b3e6bf46f860810d8057a34ce4fa3e3e4))
* **deps:** update excelize to close 15 security alerts ([32d0c5a](https://github.com/jessechumo/Wera/commit/32d0c5acf1fcc2da1004d64c5819c8c0566ccfd6))

## [0.2.0](https://github.com/jessechumo/Wera/compare/wera-v0.1.0...wera-v0.2.0) (2026-10-14)


### Features

* **admin:** an admin API for the wera-admin app ([be0515e](https://github.com/jessechumo/Wera/commit/be0515e3e7728e04be104a4420c979cb82dd78b5))
* **api:** add a community blog with comments and reactions ([93cb090](https://github.com/jessechumo/Wera/commit/93cb090c551b199299e710b46fbfcd18293b8283))
* **api:** add interview practice questions ([091cd58](https://github.com/jessechumo/Wera/commit/091cd58728512c0c684af1eacd608dc96dcea63d))
* **api:** add profile pictures and resume file viewing ([9193427](https://github.com/jessechumo/Wera/commit/9193427465feff3b78068a9deb5a4a0022f3723c))
* **api:** add resume documents, previews, PDF and tailoring per job ([85d9614](https://github.com/jessechumo/Wera/commit/85d9614cb31ea9457033d66ef04cfefb58b52981))
* **api:** add the browser extension endpoints ([47e5619](https://github.com/jessechumo/Wera/commit/47e56198aec10a77b9a999958ea4f7d85eebf0a2))
* **api:** add user settings, hidden companies and account deletion ([ac863e0](https://github.com/jessechumo/Wera/commit/ac863e0595ba6b97eb079c55d844d0d149c205b0))
* **api:** compare a job with H-1B filings at its wage level ([4c9035a](https://github.com/jessechumo/Wera/commit/4c9035a5472a8f2d6af6f93381b18b0f11831c0f))
* **api:** email verification and password reset, off until configured ([e48b927](https://github.com/jessechumo/Wera/commit/e48b927576a6f2139a92beab7fbe34a433fcb0a6))
* **api:** filter and rank synchronously when a profile is saved ([130a6fc](https://github.com/jessechumo/Wera/commit/130a6fc24628722cef1dcf2ee2f8df6ad01d80aa))
* **api:** find a board job from its company's careers page ([20bb3c4](https://github.com/jessechumo/Wera/commit/20bb3c42f1f13ec3b0b9199d609093a907dd1d7f))
* **api:** generate cover letters for a job ([88ad4f8](https://github.com/jessechumo/Wera/commit/88ad4f89eb4e16e7baeae865053fdc5a44a58266))
* **api:** H-1B filings per company, per employer and per job ([761cc69](https://github.com/jessechumo/Wera/commit/761cc69cac1655b874836fd0bcb57659cd39d556))
* **api:** list industries A to Z ([ff845b0](https://github.com/jessechumo/Wera/commit/ff845b00fa2bdc758396e9edb073855be68c58ce))
* **api:** list role families A to Z ([bade9bd](https://github.com/jessechumo/Wera/commit/bade9bda5046acde27ccce7618ee9b4e8acea9fb))
* **api:** page the sponsorship list and summarize it server-side ([c835976](https://github.com/jessechumo/Wera/commit/c835976698b85468fa3dea09476c31ae3b0f6c0b))
* **api:** public headline numbers for the landing page ([87fd8d7](https://github.com/jessechumo/Wera/commit/87fd8d75e12164e5ac5241abfea37bf14411b1eb))
* **api:** show community authors' profile pictures ([ca0f1b1](https://github.com/jessechumo/Wera/commit/ca0f1b154aebfd0025593890e1d73bc379b06de3))
* **api:** show estimated matches instantly and score jobs on demand ([d4528df](https://github.com/jessechumo/Wera/commit/d4528df264eb8d6d738e092821a999843e1dfe69))
* **api:** summarize visa sponsorship signals by company ([63d439b](https://github.com/jessechumo/Wera/commit/63d439b84ec5ef1d5c71e0f182038f8b124166cb))
* **build:** stamp binaries with their version and commit ([f545f6d](https://github.com/jessechumo/Wera/commit/f545f6ddc7b97e79e63938d6bba71fc8d8c5039b))
* **config:** make the sign-up rate limit configurable ([e673eb6](https://github.com/jessechumo/Wera/commit/e673eb6cfffa2123265cf361175439cfb1159423))
* **config:** name the H-1B filers of 51 companies ([b437747](https://github.com/jessechumo/Wera/commit/b437747143b4e8e9651a823bfb59eae32e1125a1))
* **deploy:** opt-in public API behind a Cloudflare quick tunnel ([28af536](https://github.com/jessechumo/Wera/commit/28af536b6a4f9786ea189c36b9812920b620abd0))
* **deploy:** serve the wera-admin console on port 3001 ([b1d278f](https://github.com/jessechumo/Wera/commit/b1d278fa60b72be285d237412f8370444edf840d))
* **h1b:** load the Department of Labor's H-1B disclosure data ([88d9e1a](https://github.com/jessechumo/Wera/commit/88d9e1ad85b3a9bf71cdde014b170c6d86cbf767))
* **h1b:** load the Department of Labor's H-1B disclosure data ([3fa463c](https://github.com/jessechumo/Wera/commit/3fa463ca1953deeef4504f6abad786adb6ab3195))
* **jobs:** share added jobs with every user they suit ([821e628](https://github.com/jessechumo/Wera/commit/821e62886084e0da8fc47a83a2e0a2ac9ee3723d))
* **mail:** email templates and SMTP delivery ([f0ed098](https://github.com/jessechumo/Wera/commit/f0ed09899d70015376f6b95d0cad8069f1064abd))
* **moderation:** review community content before it is published ([1114972](https://github.com/jessechumo/Wera/commit/1114972e2757dc34d5fd9ed85dfe043f8d182148))
* **notify:** email outbox, verification and reset tokens ([4e11994](https://github.com/jessechumo/Wera/commit/4e11994d9772e2da522e3599748705cbe7402ce7))
* **pipeline:** apply known job facts when filtering ([97e6dec](https://github.com/jessechumo/Wera/commit/97e6decacc1def0496b4d2df2c61948c9563f07d))
* **pipeline:** defer companies during maintenance and catch up after ([dc24aac](https://github.com/jessechumo/Wera/commit/dc24aacbf4702d9187efbdab8b5be445c536fdbe))
* **pipeline:** rank unscored matches locally before LLM scoring ([5011f5f](https://github.com/jessechumo/Wera/commit/5011f5f8448ccb5073bb796179bd19c421ccdf55))
* **profile:** read job pages, draft answers and tailor resumes ([9ee213b](https://github.com/jessechumo/Wera/commit/9ee213b7b672f704d6f3ef58a1f919dc8cc6f182))
* **resume:** four polished templates, bundled fonts, A4 and accents ([c451dc4](https://github.com/jessechumo/Wera/commit/c451dc477394dafb914bfb67c63d113c6e2d831d))
* **resume:** import resumes with AI and tailor them to a job ([25cba19](https://github.com/jessechumo/Wera/commit/25cba19b341989fb2c53b3c39814f8880c8f0b19))
* **resume:** LaTeX in every template, in-site LaTeX editing, a resume review ([4fafbfa](https://github.com/jessechumo/Wera/commit/4fafbfa57249d940d9f5c1eb23384cb9d994a715))
* **resumes:** build the main resume in the background after an upload ([2e93841](https://github.com/jessechumo/Wera/commit/2e938414f86088a42f6cd839080cc7d09bc4e518))
* **resume:** structured resumes rendered in the classic LaTeX layout ([f9dfaf0](https://github.com/jessechumo/Wera/commit/f9dfaf0997a292af30b228ade1805e8174d731ae))
* **resume:** suggest stronger rewrites of a bullet ([8a02b62](https://github.com/jessechumo/Wera/commit/8a02b622ea81817b75b48a2bf7f9ae829a524224))
* **store:** add extension tokens, application details and added jobs ([575a9fe](https://github.com/jessechumo/Wera/commit/575a9fe71eeac3b289f9ba09b79a9f8594fa74a5))
* **store:** add extension tokens, application details and added jobs ([3a8b660](https://github.com/jessechumo/Wera/commit/3a8b6600913bc42ee1b8ef6c4bf948f36c5ef039))
* **workday:** recognize job board maintenance ([795057e](https://github.com/jessechumo/Wera/commit/795057ec1946eec560651d0ee7cd39936826d3d1))
* **workday:** recognize job board maintenance ([44236a3](https://github.com/jessechumo/Wera/commit/44236a30fa4b5ba25e588f018ec88f7694d47bd0))


### Bug Fixes

* **api:** a status-only application update keeps the saved notes ([84ec9fb](https://github.com/jessechumo/Wera/commit/84ec9fb2eaf947040d87e8eae08b5dce8367dcbe))
* **api:** cap application bodies and add server timeouts ([c167658](https://github.com/jessechumo/Wera/commit/c1676585305dd57a349d8124ddac64998b53137f))
* **api:** check the AI is configured before counting a request ([1998c05](https://github.com/jessechumo/Wera/commit/1998c055136c96110a206744b5387508f570dc0e))
* **api:** count new matches per day in the user's time zone ([0182b99](https://github.com/jessechumo/Wera/commit/0182b993540fd64abf8b36388fbdd93ca3f6e75e))
* **api:** count new matches per day in the user's time zone ([6580b52](https://github.com/jessechumo/Wera/commit/6580b52f4c9bc1933bac6d8906a742b1bea71cfd))
* **api:** find a saved job from its /apply page ([7810ed4](https://github.com/jessechumo/Wera/commit/7810ed49554fd52c3abe3e5a44701af2b416b15b))
* **api:** read jobs saved without a location ([3f2c535](https://github.com/jessechumo/Wera/commit/3f2c5359e2d41b6d0c10be91d2b35877483a9f29))
* **api:** read jobs saved without a location ([52638c2](https://github.com/jessechumo/Wera/commit/52638c2fe4ddd7d1187e6dd762eddf7cd6802e24))
* **auth:** limit logins per account, stop IP spoofing, add headers ([b2d2f0a](https://github.com/jessechumo/Wera/commit/b2d2f0aa0946d247df6ff417f8fd5d6c056da412))
* **config:** require HTTPS for the inference API ([7639ed7](https://github.com/jessechumo/Wera/commit/7639ed7458d2249a0510f27051598bf8e56bb5ca))
* **deps:** upgrade excelize, x/net and x/crypto for known vulnerabilities ([c0be4b6](https://github.com/jessechumo/Wera/commit/c0be4b67acd383dff6d05e8c6b6ce895ae71523a))
* **deps:** upgrade pgx, x/image and x/text for security advisories ([4004a2e](https://github.com/jessechumo/Wera/commit/4004a2e2ede502695278100f4e8c91424defc26b))
* **jobs:** keep shared jobs when the account that added them is deleted ([6997245](https://github.com/jessechumo/Wera/commit/6997245100c2d439805ab0af3e368a7b5fd9e7ed))
* **jobs:** keep shared jobs when the account that added them is deleted ([6e71046](https://github.com/jessechumo/Wera/commit/6e71046a5abcc99be56d8f4945cb168941d8fbdb))
* **llm:** fence untrusted text in every prompt ([5e831ed](https://github.com/jessechumo/Wera/commit/5e831ed0c15d94efa799ec5eed1a2d02bdbd0b5b))
* **notify:** keep digest reasons to one short sentence ([89a0fb7](https://github.com/jessechumo/Wera/commit/89a0fb7a98ed527e617c9190876895e0cea8202e))
* **pipeline:** restore existing scores when jobs are refiltered ([b7cdf95](https://github.com/jessechumo/Wera/commit/b7cdf954986c84913f558913407c2f316d4b4ea8))
* **profile:** send empty preference lists instead of null ([f2c2e38](https://github.com/jessechumo/Wera/commit/f2c2e38df22c6cac2a0e7072b24c417840d397f6))
* **relevance:** scale estimates by similarity so top matches differ ([4318126](https://github.com/jessechumo/Wera/commit/4318126c0e113b33bb8efdda262c068d1bcd857c))
* **resume:** count a keyword met when any named alternative appears ([37ac697](https://github.com/jessechumo/Wera/commit/37ac697407f3934e7d655e84efa1d51222890c1b))
* **resume:** hide bullets in a tailored copy only when the page is full ([ae4f280](https://github.com/jessechumo/Wera/commit/ae4f28037e32fab68481b8550b47ae738ddd6bf4))
* **resume:** readable dashes in LaTeX, no short-bullet nag on education ([ed485df](https://github.com/jessechumo/Wera/commit/ed485df5b70fa4fd76fa3cb2efbbac43efd4c69d))
* **sources:** retry when a response breaks off mid-body ([a3dceca](https://github.com/jessechumo/Wera/commit/a3dcecaf1659f53c3550c62a3c97345c21f26f1e))
* **sources:** stop retrying when a board asks to wait over a minute ([5c17876](https://github.com/jessechumo/Wera/commit/5c178764115145ca47abda99245ee9c29dabda13))


### Performance

* **api:** cache H-1B and sponsorship answers ([7b67bcf](https://github.com/jessechumo/Wera/commit/7b67bcf66582e806dba9cd6676ed5840ee1d6eca))
* **api:** cache H-1B and sponsorship answers ([a3eb94a](https://github.com/jessechumo/Wera/commit/a3eb94a2ac6592029203d278a8c6549b70440d2a))
* **api:** share one computation between concurrent cache misses ([b035fa4](https://github.com/jessechumo/Wera/commit/b035fa423e9ee9e5b67ee8fa61c83340cffa3ac9))
* **fetch:** send ETags so unchanged boards answer 304 ([38b0d33](https://github.com/jessechumo/Wera/commit/38b0d33d172f4be87c86a08cc0f8f4b401d0c942))
* **filter:** filter a new user's 40k jobs in seconds ([303e34c](https://github.com/jessechumo/Wera/commit/303e34c0d0f3c357d915b1b3fa2e9c8bffbd1098))
* **pipeline:** prune matches for long-closed postings ([4d1a66b](https://github.com/jessechumo/Wera/commit/4d1a66be193f43398c576b998efce7424a226e58))
* **scoring:** extract job facts once and share them across users ([e90fdf2](https://github.com/jessechumo/Wera/commit/e90fdf2be09c8f69d4a0c127e7108c60fe2ab723))
* **scoring:** score in priority order and save each result as it lands ([63f3c04](https://github.com/jessechumo/Wera/commit/63f3c04af9eb7f96c8f76f5adc91cf52a1982a97))
* **store:** index the extension's job lookups ([90d8498](https://github.com/jessechumo/Wera/commit/90d8498db3759bd83ff31aea9a43fa347b6b29e9))
* **store:** write only new or changed postings ([c7e01fa](https://github.com/jessechumo/Wera/commit/c7e01fa439dd44db699222fd2b3fed49f734409d))
* **workday:** list only new postings, sweep the full board daily ([11c8bfd](https://github.com/jessechumo/Wera/commit/11c8bfd92585a643a60bbee988890fc0b873aff4))


### Refactoring

* **api:** parse URL ids in one place ([9338ac1](https://github.com/jessechumo/Wera/commit/9338ac1697d305395b5010e5548b916d8e421641))
* wrap errors with %w and compare them with errors.Is ([6c8f641](https://github.com/jessechumo/Wera/commit/6c8f64136d3045497c21d1c1e4c379cf84ed41cc))


### Documentation

* add a security policy and summary of protections ([886f8d1](https://github.com/jessechumo/Wera/commit/886f8d173ea47bd86adc4c395e61f8a19317f7fb))
* add architecture and pipeline diagrams, refresh the README ([a7c9cf1](https://github.com/jessechumo/Wera/commit/a7c9cf1ed97ec765a9bb50d287dd288b54b4a383))
* describe email, its settings and the DNS records it needs ([b82db95](https://github.com/jessechumo/Wera/commit/b82db95ae64bf2f1867c8afb3e999376b5af11ef))
* describe resumes, tailoring and the typst requirement ([e5e1d88](https://github.com/jessechumo/Wera/commit/e5e1d88780ac1322d00a1f671442f741024693b8))
* describe the Chrome extension API in the README ([b8db0ba](https://github.com/jessechumo/Wera/commit/b8db0ba9b697f1d48a4c3bfb0ad03421baf43d2a))
* describe the H-1B data and how to load it ([79642bf](https://github.com/jessechumo/Wera/commit/79642bf9535e175b9303aa8585a7f3192f50ad5d))
* describe the resume templates, LaTeX export and review ([cf688d0](https://github.com/jessechumo/Wera/commit/cf688d0ab190ca360d066b4ae8a7aaaf90dacff3))
* README — add wera deep to quick start ([fb5e651](https://github.com/jessechumo/Wera/commit/fb5e65134e50000f8bf723a24d4564ca9ce83cb1))
