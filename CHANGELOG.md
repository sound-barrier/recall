# Changelog

## [0.37.2](https://github.com/sound-barrier/recall/compare/v0.37.1...v0.37.2) (2026-12-29)


### Bug Fixes

* **parser:** stop reading ReLive's non-game unknown_ captures ([7bb2e8e](https://github.com/sound-barrier/recall/commit/7bb2e8ef71cbf52df0b51c579e97a177700c4372))
* **settings:** point the ReLive card only at the Overwatch 2 folder ([1aa434e](https://github.com/sound-barrier/recall/commit/1aa434e5fa020be8ca78082394289efd08819694))


### Documentation

* drop ReLive's unknown folder ([312c0dc](https://github.com/sound-barrier/recall/commit/312c0dc48ba4e93ad877de56cfb329c358d56e35))

## [0.37.1](https://github.com/sound-barrier/recall/compare/v0.37.0...v0.37.1) (2026-12-29)


### Features

* **parser:** read Radeon ReLive captures named to the minute ([03f72e4](https://github.com/sound-barrier/recall/commit/03f72e44664d6a45e296e5a2beb9b3668a767cd8))
* **parser:** read ReLive captures of a recognized Overwatch 2 ([7095b49](https://github.com/sound-barrier/recall/commit/7095b4955b40509c362e1675add1b5c12c7fefcf))
* **settings:** detect the Radeon ReLive folder ([37d3eda](https://github.com/sound-barrier/recall/commit/37d3edaf3466c8e86896cfab1448d37ee41e9b69))


### Documentation

* list Radeon ReLive among the capture sources ([54bacfc](https://github.com/sound-barrier/recall/commit/54bacfcad81a6add37bc219f4daf0f61c8f36718))

## [0.37.0](https://github.com/sound-barrier/recall/compare/v0.36.3...v0.37.0) (2026-12-29)


### ⚠ BREAKING CHANGES

* **app:** on Windows Recall no longer uses a Tesseract the user installed or configured; it always runs the copy its installer bundles, and PUT /api/v1/settings/tesseract there answers 409 tesseract-bundled.

### Features

* **app:** always use the bundled Tesseract on Windows ([b74dffc](https://github.com/sound-barrier/recall/commit/b74dffc2a4fd46aa258d54464482aa685f581cea))
* **app:** list open-source licenses in the About dialog ([b0352fa](https://github.com/sound-barrier/recall/commit/b0352fa73b92bc6dd7dc77de2432b15f3f12ad74))
* **app:** prefer a Tesseract bundled beside the exe on Windows ([d6dd151](https://github.com/sound-barrier/recall/commit/d6dd151966e2818f1af9781af75fa4e650efcc3b))
* **build:** install the pinned Tesseract beside Recall.exe ([bb4aa1a](https://github.com/sound-barrier/recall/commit/bb4aa1aa6772f040293b1610215313cb693fa156))
* **build:** ship the license notices of every third-party component ([7f7c6fd](https://github.com/sound-barrier/recall/commit/7f7c6fd077c613521ebd009811d6be507b5e4978))
* **notices:** link the exact source of each copyleft component ([753ed23](https://github.com/sound-barrier/recall/commit/753ed23c9d08b3be7f7075079fa7d0b5a5ca48cf))


### Bug Fixes

* **api:** say focus item text must hold a non-space character ([dfe458b](https://github.com/sound-barrier/recall/commit/dfe458bfd2b58d46863a6258fff6f818c766ac05))
* **app:** scrub snapshot paths before logging them ([2485987](https://github.com/sound-barrier/recall/commit/2485987058a904853478e536623f8471b34c0d2f))
* **build:** list the shipped Go modules before the frontend is built ([af91efd](https://github.com/sound-barrier/recall/commit/af91efd2f1f9deb9753868a4de28c560ea20fd61))
* **deps:** override domutils and css-what to their patched majors ([2d929cb](https://github.com/sound-barrier/recall/commit/2d929cb44e7253325f2c953b23d2448fe03adb84))
* **frontend:** style the About dialog's links in its license list too ([81358dc](https://github.com/sound-barrier/recall/commit/81358dcda7d5c0fcbbaf9e0dbc9d7d2dcdbe7a45))
* **matches:** refuse a manual rank with an empty progress or RR change ([480c4a5](https://github.com/sound-barrier/recall/commit/480c4a5149da817b6078a9df232b6d65d163652f))
* **tesseract:** read the model shipped beside a bundled binary ([c5c98a5](https://github.com/sound-barrier/recall/commit/c5c98a508f4e298539d1d5e361e58bae15596ece))


### Documentation

* **security:** say where the updater fetches the exe from ([1c84e2c](https://github.com/sound-barrier/recall/commit/1c84e2c9bc0995a5519819dfed9ccdb715ba0348))


### Build & Packaging

* **deps:** bump jdx/mise-action ([90b9084](https://github.com/sound-barrier/recall/commit/90b90849c28d7856fcc72dba1cdcacb724ebbec8))
* **deps:** bump the weekly-deps group in /frontend with 23 updates ([b926a27](https://github.com/sound-barrier/recall/commit/b926a2702e8e0060a280b3d48c5243c2728904c6))
* **deps:** move the wails trio to v3.2.0 ([e21d756](https://github.com/sound-barrier/recall/commit/e21d7563573eb7c7050f7070d9de808eca86fbf4))
* **frontend:** bump axe 4.14.1 and monocart 3; patch semver ([0a9d1a3](https://github.com/sound-barrier/recall/commit/0a9d1a3173b772c86700f504bc0ef8f94c5bd74b))
* **frontend:** move the Vue content mapper to 4.0.0-alpha.20 ([c897fb9](https://github.com/sound-barrier/recall/commit/c897fb993b333c7a7a6ad022183b1e513d348be5))
* **frontend:** move to @testing-library/jest-dom 8 ([ffa2c03](https://github.com/sound-barrier/recall/commit/ffa2c03cbe9abb610bd693092c269ccb2a15e497))
* **frontend:** move to stylelint 18 and config-standard 41 ([738cf71](https://github.com/sound-barrier/recall/commit/738cf71ddf9b1daa21f46be17c36f4268db01cd8))
* **frontend:** take the pending minor and patch bumps ([b5cc085](https://github.com/sound-barrier/recall/commit/b5cc0854d88a5ba53697062ef73a93975c1c3e2c))
* pin the MSYS2 packages of the Tesseract Windows ships ([c238494](https://github.com/sound-barrier/recall/commit/c2384940cbfac247884638212c37d7622bdac28a))
* **tools:** bump mise and the pinned toolchain to latest ([bfad9f3](https://github.com/sound-barrier/recall/commit/bfad9f3bce74b5b6832ebbe5ac7d4b220904c713))
* **tools:** move to Honkit 8 and patch parse5 and semver ([52aa323](https://github.com/sound-barrier/recall/commit/52aa32311a3ca86a3f7ead5a9e2ce60ae0996482))
* **tools:** pin jsonschema-rs inside schemathesis 4.36.5's range ([713e75a](https://github.com/sound-barrier/recall/commit/713e75a5de217d8bcaf29df10061c12d86d090b7))


### CI

* **frontend:** re-baseline jscpd for 5.4.4's SFC template/style scan ([92ff0fc](https://github.com/sound-barrier/recall/commit/92ff0fcdc7f370c9703fa9eeb212dc0e4bb09c74))


### Tests

* **notices:** commit the nested npm fixture the ignore rule hid ([0efe25a](https://github.com/sound-barrier/recall/commit/0efe25a6c182b418ea9837222197fc1ba0a150a3))

## [0.36.3](https://github.com/sound-barrier/recall/compare/v0.36.2...v0.36.3) (2026-12-22)


### Features

* **db:** ship the schema as versioned migrations ([2d4a476](https://github.com/sound-barrier/recall/commit/2d4a476a1dc4a65a2e2d0ca309c4c0e681b5c49a))
* **parser:** move Sombra to Support ([efe9c39](https://github.com/sound-barrier/recall/commit/efe9c39af4d270ad6d1299c8e89596c19fbf5e63))


### Refactors

* **cmd:** enable the startup safety nets in one place ([5af6ef1](https://github.com/sound-barrier/recall/commit/5af6ef1788a510bdd70802c7331e86801c3084c5))


### Tests

* **e2e:** scan armed destructive confirms past their swap hold ([673cabb](https://github.com/sound-barrier/recall/commit/673cabbcd4c6b79696600e3eb91e37c155731889))
* **fixtures:** leave relabeled Clash out of the quickplay swap rate ([0e6ef4e](https://github.com/sound-barrier/recall/commit/0e6ef4e9e9b975cead0f4095f9d352ae21580772))

## [0.36.2](https://github.com/sound-barrier/recall/compare/v0.36.1...v0.36.2) (2026-12-21)


### Features

* add new-match hotkey and live capture checklist ([0935bc7](https://github.com/sound-barrier/recall/commit/0935bc764155dd2213a7f4dd04f48fe3898716f0))
* **correlate:** treat recorded match markers as hard boundaries ([4e6edb0](https://github.com/sound-barrier/recall/commit/4e6edb03fc79d30984c150a92ad74f06e90fa40e))
* **parser:** add Season 5/6 and the roster watch's new maps ([3c01d1d](https://github.com/sound-barrier/recall/commit/3c01d1d3ff1800fe168957f4c6c0bc11bbbaf75a))
* pop the capture checklist out to a second-screen window ([5183770](https://github.com/sound-barrier/recall/commit/51837706d9cdea8349c7d515dd347c5fb2b55d72))


### Bug Fixes

* **deps:** build with Go 1.27.5 for six stdlib advisories ([5300240](https://github.com/sound-barrier/recall/commit/530024022ddf1befb487d87fd1a326046a7e4f09))
* **journal:** drop a listener for an event CoachNoteBlock never emits ([484dda2](https://github.com/sound-barrier/recall/commit/484dda202ffbfe6b21f3ebd248f0f4f7ef13ff97))
* keep the tracker's event wiring out of the component layer ([1c27a9e](https://github.com/sound-barrier/recall/commit/1c27a9e72fa258b8ac00058b773555cd2cff860a))


### Documentation

* **api:** describe the capture-hotkey read and reset operations ([1afd6cb](https://github.com/sound-barrier/recall/commit/1afd6cb15b94551972576e81627d449b52471475))


### Build & Packaging

* **deps:** bump golang.org/x/text ([12fdebe](https://github.com/sound-barrier/recall/commit/12fdebe8f2d7452f39b0e1f32bf8a61e875d0a09))
* **deps:** bump the actions-composite group across 2 directories with 2 updates ([7c9dd02](https://github.com/sound-barrier/recall/commit/7c9dd028a271cc775f8e48a2c3d06ef11fc7c929))
* **deps:** bump the weekly-deps group in /frontend with 10 updates ([92360b0](https://github.com/sound-barrier/recall/commit/92360b069d4a48bd19f039eec1dc923e52b6bc93))
* **frontend:** type-check with TypeScript 7.1 and the Vue mapper ([346df4f](https://github.com/sound-barrier/recall/commit/346df4f137092b603b5d24c6725a69495132b73e))
* raise the app JS budgets for the capture assist ([12a085c](https://github.com/sound-barrier/recall/commit/12a085c48aab92570189dd5f4c8626310b24a209))


### Tests

* **e2e:** count the new maps in the matches structure snapshot ([5970156](https://github.com/sound-barrier/recall/commit/5970156baff1477e0289c3c25e50374e7afe9eb5))
* **e2e:** refresh settings structural snapshots for the hotkey row ([f14ba05](https://github.com/sound-barrier/recall/commit/f14ba05b8000a8f1462ddd7b00acb81d54320f00))

## [0.36.1](https://github.com/sound-barrier/recall/compare/v0.36.0...v0.36.1) (2026-12-08)


### Features

* **parser:** add Hudson, the new season's DPS hero ([4b9a703](https://github.com/sound-barrier/recall/commit/4b9a703cd4cf4a32b0b66eeb56bda104e259f555))


### Build & Packaging

* **deps:** move cross-spawn and ws past their new advisories ([627592d](https://github.com/sound-barrier/recall/commit/627592ddd20665fce395d2f89dcdca35f8f001ff))
* **deps:** move the minimatch override to 11.0.10 ([13775af](https://github.com/sound-barrier/recall/commit/13775af6d44455483ab829c3eb69323f4d8238b9))
* **deps:** move websocket-driver past its advisories ([94b3ad0](https://github.com/sound-barrier/recall/commit/94b3ad047345cb4e24d5c7fbec6cf4bd8449a860))
* **deps:** override glob to 14.0.7 under htmlhint ([e228c51](https://github.com/sound-barrier/recall/commit/e228c51511712f35c5a401e58e4e9613d6141b18))
* **deps:** roll up the open dependabot bumps ([58392df](https://github.com/sound-barrier/recall/commit/58392df23624f58ae924122639d6290f17c8db40))

## [0.36.0](https://github.com/sound-barrier/recall/compare/v0.35.0...v0.36.0) (2026-11-30)


### ⚠ BREAKING CHANGES

* **matches:** stats such as KDA, K/D and win rate can change after upgrading. A flagged reading stays out of them until it is confirmed or edited.

### Features

* **api:** serve a match's field regions ([511aa63](https://github.com/sound-barrier/recall/commit/511aa63e01a1e7c3b6b5cdd02218b3d5f186c614))
* confirm a flagged reading as read ([287d769](https://github.com/sound-barrier/recall/commit/287d7699dd4840e0a6e6f44deee14df3d0b374de))
* **crosscheck:** flag readings that disagree with each other ([679834a](https://github.com/sound-barrier/recall/commit/679834a31997572d8ef83d403318888dbd58a296))
* **db:** store per-field evidence for each screenshot ([d8d0d2c](https://github.com/sound-barrier/recall/commit/d8d0d2cc1f2e76b9cd45b108a920f43a255cd044))
* **glyphs:** add a pure-Go normalized cross-correlation matcher ([fec29d4](https://github.com/sound-barrier/recall/commit/fec29d4bfe9d67ea2665e24442c27734c723ef78))
* **glyphs:** cut digit references from corpus pixels ([1faf4aa](https://github.com/sound-barrier/recall/commit/1faf4aa0171c5ea7a9cb3e42bf27fc85ad874060))
* **matches:** leave flagged readings out of stats until reviewed ([befdf29](https://github.com/sound-barrier/recall/commit/befdf291a7d0c228f513c2cd5b67dfb2200e5562))
* **match:** show the source crop beside each read value ([86ba156](https://github.com/sound-barrier/recall/commit/86ba156e5626d411ba50043f61c27b18eecfbb4f))
* **parser:** cross-check stat digits against templates ([6a22f7b](https://github.com/sound-barrier/recall/commit/6a22f7b6d9dd121b7fb61e331f263cfa60070976))
* **parser:** record the source rect behind each read field ([7cc5122](https://github.com/sound-barrier/recall/commit/7cc5122d073327a858a3a164e32066e066468ac2))
* **unknown:** review flagged readings beside their source crop ([217f7e0](https://github.com/sound-barrier/recall/commit/217f7e04ae0b3e7a7ab3a041667c1820df6dafe6))


### Bug Fixes

* **a11y:** name the Markdown copy button by its visible glyph ([b90a368](https://github.com/sound-barrier/recall/commit/b90a36871691fb3da820812b0b0b015ae4884660))
* **app:** scrub the profile-open error before logging it ([b427801](https://github.com/sound-barrier/recall/commit/b42780151004710a45d7fea4bcf124688d148d67))
* **correlate:** stop splitting on a SUMMARY total its rate disowns ([3ccd32b](https://github.com/sound-barrier/recall/commit/3ccd32be931b7b1fb84285fa3a6add73b44124f3))
* **parser:** read each performance card apart from its icon ([3ff09d8](https://github.com/sound-barrier/recall/commit/3ff09d8a387ef84f454535a09aee5cd6b6fbd922))


### Performance

* **frontend:** keep the override editor out of the first-paint bundle ([82bbfd9](https://github.com/sound-barrier/recall/commit/82bbfd9fa67edb482154cb275cf7490c07bbdb2e))


### Documentation

* **spike:** record the Windows.Media.Ocr evaluation ([480ac49](https://github.com/sound-barrier/recall/commit/480ac49620f3ab01c105ce6772422352d5721cf7))
* **spike:** record what multi-monitor setups need from auto-capture ([8f97483](https://github.com/sound-barrier/recall/commit/8f974835e153ae85b2993b48423434393e250b4b))
* **spike:** weigh auto-capture through Windows Graphics Capture ([eda562f](https://github.com/sound-barrier/recall/commit/eda562f6620ef9ceaeecd2f85b7630d6b99d795a))


### Build & Packaging

* **deps:** bump jdx/mise-action ([f268730](https://github.com/sound-barrier/recall/commit/f268730897853ac8a51285e256c6e42eba809dd0))
* **deps:** bump jdx/mise-action ([0f0f78e](https://github.com/sound-barrier/recall/commit/0f0f78e45982977619d39faaa8fc0cc9f1754e17))
* **deps:** bump the weekly-deps group across 1 directory with 2 updates ([a7b85cb](https://github.com/sound-barrier/recall/commit/a7b85cbc942d0124a28923e6f159a202d79d8b91))
* **deps:** bump the weekly-deps group in /frontend with 23 updates ([1b9f847](https://github.com/sound-barrier/recall/commit/1b9f847208325f531afe43967d18c262e7f44381))
* **deps:** drop the re2js override now markdownlint ships a fixed one ([5a70d8c](https://github.com/sound-barrier/recall/commit/5a70d8cea7ef21543c1ba7820a6588770d359c0d))
* **deps:** move the minimatch override to 11.0.5 ([f166d03](https://github.com/sound-barrier/recall/commit/f166d03e4a47e3bf668be7945f435943243e6094))
* **deps:** override re2js to 2.8.8 in the tool CLIs ([5acb3b9](https://github.com/sound-barrier/recall/commit/5acb3b9b56398d01189d867703f13800dd4ca970))
* raise the app JS budgets for the flagged-reading review ([94a97e3](https://github.com/sound-barrier/recall/commit/94a97e3d143e00ed02cff0e288a78308194d7668))


### CI

* add a Windows.Media.Ocr evaluation lane ([2af29b5](https://github.com/sound-barrier/recall/commit/2af29b5c792ed3144472893bbe9e629842a7af62))
* keep a leftover native exit code from failing the WMO step ([5a6412d](https://github.com/sound-barrier/recall/commit/5a6412d8152aa913c42d20695ee9a9eaf52eb974))
* run the golden corpus one package per runner ([c623b7c](https://github.com/sound-barrier/recall/commit/c623b7ccb54f56e4b3ae759c271d7f94deec91bd))


### Tests

* **app:** wait out in-flight runs and late events in watcher tests ([2129816](https://github.com/sound-barrier/recall/commit/21298164f95414a490ed56987d10a864d73c5375))
* keep every test out of real app data ([d8c0f7c](https://github.com/sound-barrier/recall/commit/d8c0f7c8bb0e40655ec3e0e814fc774d5bd06f4f))

## [0.35.0](https://github.com/sound-barrier/recall/compare/v0.34.1...v0.35.0) (2026-11-14)


### ⚠ BREAKING CHANGES

* **db:** FailedFile on the wire requires `kind` and `attempts` may be 0. The four per-file tables change their keys, so an existing dev database must be wiped.
* **review:** SelfReview on the wire requires `status`, and edits to a finished sitting answer 409. self_reviews gains a status column, so an existing dev database must be wiped.
* **coach:** CoachSession on the wire requires `status`; the schema adds match_coach_notes.return_id, coach_focus_items.status and coach_sessions.status, so an existing dev database must be wiped.
* **app:** ErrStoreSwapInProgress (a coaching-session open during a swap) answers 503 store-swapping, not 409 conflict. Every store-backed operation may answer 503 (StoreUnavailable response).
* the parse-complete and parse-canceled events are replaced by run-finished. parse-progress gains run_id. POST /api/v1/parses answers 202 with {run_id}. GET /api/v1/parses/active returns a run-slot snapshot discriminated on state ({state: idle}, or {state, run_id, kind, done, total}) instead of {running, done, total, scope}.

### Features

* **app:** report what the folder watcher is doing as watch_state ([5605faa](https://github.com/sound-barrier/recall/commit/5605faaa7a1ac61939c704748edcc7d2be3ec474))


### Bug Fixes

* **ambiguous:** let a screenshot leave the sentinel with no candidates ([317fcd8](https://github.com/sound-barrier/recall/commit/317fcd83ca1bfbfeb5f7059560523b9cb6bd9327))
* **app:** keep a staged self-update and own its state in one place ([3d858db](https://github.com/sound-barrier/recall/commit/3d858db4d55591fbd2575135c56cca5e03cb8ee7))
* **app:** lease the store through a holder and hold the write gate ([18f34ad](https://github.com/sound-barrier/recall/commit/18f34addbcc5534e451a70a78df7ebabec063e87))
* **backup:** write snapshots whole and recover interrupted applies ([0191ab7](https://github.com/sound-barrier/recall/commit/0191ab770f0a411e774e81ea66514554348d68f8))
* **cmd:** give the two self-update refusals their own problem types ([1c32f8d](https://github.com/sound-barrier/recall/commit/1c32f8d2d6e4a36b782c1fe7d4346869445e135b))
* **coach:** keep a sitting's history row honest from open to end ([690fffa](https://github.com/sound-barrier/recall/commit/690fffadfb29b939e5088732c60ef4b2140f1ebc))
* **coach:** record which return wrote a block and how a sitting ended ([18eadb9](https://github.com/sound-barrier/recall/commit/18eadb97f03052ed4d3fcbb82df3d6b710a69468))
* **coach:** refuse a session open under the lock a swap takes ([db29ec7](https://github.com/sound-barrier/recall/commit/db29ec7209cbd66066512d497900574df7d11ac3))
* **db:** key the per-file ledgers by folder and name an OCR outage ([8b513b2](https://github.com/sound-barrier/recall/commit/8b513b217f1108b51bfc14d00f80441aea41be89))
* **db:** make the bundle import and Dismiss one transaction each ([b70a322](https://github.com/sound-barrier/recall/commit/b70a322921765f09e4697a72aad558acbd19b676))
* **db:** scope a reclassify's sibling wipe to the file's own folder ([7b71b37](https://github.com/sound-barrier/recall/commit/7b71b378115f733d7b3e4c54b08693ae0b749d34))
* **deps:** build with Go 1.27.4 for GO-2026-6859 ([8c7ba67](https://github.com/sound-barrier/recall/commit/8c7ba674efd5f7e16df1a56b4ee19431cd1cf675))
* **frontend:** drop late answers in the small state machines ([88b1e1d](https://github.com/sound-barrier/recall/commit/88b1e1dd0546f9603de24e637d3d23039dfddab1))
* **frontend:** hold each arm/confirm after it swaps in place ([4a6e308](https://github.com/sound-barrier/recall/commit/4a6e308a6929ffc560459b5a72f76b061365ba09))
* **frontend:** keep Restart on offer while an update is staged ([8550e19](https://github.com/sound-barrier/recall/commit/8550e19f7d4a8330d3f088c5bccdb7c953c33ab9))
* **frontend:** keep settings and screenshot reads in the query cache ([0e46cfe](https://github.com/sound-barrier/recall/commit/0e46cfe723c2eb241e7b9dbdd9fadd709f79d560))
* **frontend:** refuse a second request while the first is in flight ([4446b85](https://github.com/sound-barrier/recall/commit/4446b8581510cf2decb71cdc3b37d9d8a78dd49c))
* **frontend:** send one autosave write per key at a time ([743541e](https://github.com/sound-barrier/recall/commit/743541ee0b667be11c3353e243ad2747431496ae))
* give the Tesseract status a state, and let no stale probe win ([4979c04](https://github.com/sound-barrier/recall/commit/4979c04edd0fe723f791b8021d624aebca859da8))
* **import:** refuse a taken replay code before writing anything ([07f199a](https://github.com/sound-barrier/recall/commit/07f199af8afbbd1bd158f842a25b2fa4b4d85676))
* make the run slot an explicit state machine ([90e4035](https://github.com/sound-barrier/recall/commit/90e40355697c99c749efaaa71b40637c6559ec77))
* **profiles:** land a failed profile switch on a working profile ([d3f8f88](https://github.com/sound-barrier/recall/commit/d3f8f887cb3c49262bb269898bee8468d07c71ea))
* **review:** make a finished self review a state, not a timestamp ([9d2853f](https://github.com/sound-barrier/recall/commit/9d2853f75d5c4cf8abea81a50e96dae69afed1b3))
* **sse:** open the stream at once and never drop a state event ([0eb2ba5](https://github.com/sound-barrier/recall/commit/0eb2ba5e456b362ac4354452ebce8624055eb441))
* **watch:** keep a parse trigger that finds the slot busy ([b88e5d4](https://github.com/sound-barrier/recall/commit/b88e5d4aba91f7c8649b082ef8f50830b3bb45f2))


### Refactors

* **app:** keep the run slot in the file that drives it ([eb44eb6](https://github.com/sound-barrier/recall/commit/eb44eb6984a12fb2ac92c399630517efb3b55f9d))
* **dbtest:** split the Fake by concern and pin the ledger overlaps ([a68d024](https://github.com/sound-barrier/recall/commit/a68d024f0f8240e188464f28b83131d7ab5d7daa))
* **frontend:** keep the save and switcher step functions private ([4b6cad6](https://github.com/sound-barrier/recall/commit/4b6cad6c8bf464cbd591341edd9bffe97e757962))
* **matches:** drop the narrow popover's unused clause count ([42bf549](https://github.com/sound-barrier/recall/commit/42bf549f1014ece95c49c02f878b79636a44fe0e))
* type the discriminants still carried as bare strings ([e4a1dfc](https://github.com/sound-barrier/recall/commit/e4a1dfc3a6e03b65d5a7a627e33821e6ad201e30))


### Documentation

* **debt:** record the state machines this pass left implicit ([dbf453a](https://github.com/sound-barrier/recall/commit/dbf453ab48faea093fe7ec8fea1a356ceebcb65f))
* name the frontend state rules and pay the section 21 bullets ([7acb38b](https://github.com/sound-barrier/recall/commit/7acb38b95e335cca8c3a24ce2da819d8efce157b))
* record the store holder, write gate, watch_state and updater ([50bcf47](https://github.com/sound-barrier/recall/commit/50bcf47f64530ee722fabed69c6a5c1adf9ab4c3))
* **releases:** say when re-running the tag job cannot recover ([4eb4421](https://github.com/sound-barrier/recall/commit/4eb4421716df5887315eec8ce2ddba02ebf82ce4))
* state how an explicit state machine is written here ([b2e9335](https://github.com/sound-barrier/recall/commit/b2e93359418ad58f1cbaa81e7f2d3d4e6b8af9d5))


### Build & Packaging

* **deps:** bump jdx/mise-action from 5.2.3 to 5.2.6 ([60324c0](https://github.com/sound-barrier/recall/commit/60324c0bb2381701812ae57320fea614202c8b3f))
* **deps:** bump the weekly-deps group (frontend, tools, Go, actions) ([8ad8709](https://github.com/sound-barrier/recall/commit/8ad8709b93e43c1b3430494cf30f25689a01870a))
* **deps:** let @tiptap/vue-3 pin its menu extensions ([9498a9d](https://github.com/sound-barrier/recall/commit/9498a9db7e0f21c11d954108b9be4e4cf7c30d65))
* raise the app JS budgets for the explicit run machine ([7f6defb](https://github.com/sound-barrier/recall/commit/7f6defbd5fc8a5b54c94ea90134605e0785716ac))
* raise the app JS budgets for the frontend state machines ([38b747f](https://github.com/sound-barrier/recall/commit/38b747f492805a3bb5f3e8851dbca3c1026b40e5))


### CI

* add the alex-p tesseract-ocr5 PPA signing key ([9cde96d](https://github.com/sound-barrier/recall/commit/9cde96dfa95ab89830dcfb844843788888c24b39))
* allowlist the pinned Tesseract PPA key fingerprint in gitleaks ([3469adf](https://github.com/sound-barrier/recall/commit/3469adfb22b825c0265437c684b3587e9bf7f048))
* install Tesseract from the PPA without Launchpad's API ([ff8b15c](https://github.com/sound-barrier/recall/commit/ff8b15ce90a997eef6cd8d664570f6f66789122d))
* re-run a Dependabot PR's failed jobs once ([6c021d8](https://github.com/sound-barrier/recall/commit/6c021d86ce92fba71fdf06fc1fc8b06e4a299d17))
* tag a release even when release-please fails, and flag a stall ([f0fa745](https://github.com/sound-barrier/recall/commit/f0fa745b8da6dd13c6b871e3356d7c102f66f5a0))
* teach typos gpg's fpr record type ([8215ca5](https://github.com/sound-barrier/recall/commit/8215ca55bafc23b662836021f68b46e7429afe8d))


### Tests

* **release:** keep the update-check tests off the network ([987c29d](https://github.com/sound-barrier/recall/commit/987c29d3baff0e0e506c1f7dc0494a6ad3972b45))
* **snapshot:** pin the clock instead of racing the second boundary ([9cc799a](https://github.com/sound-barrier/recall/commit/9cc799a75a6ef4ac7a7a29cae8e0cf58f55242d8))

## [0.34.1](https://github.com/sound-barrier/recall/compare/v0.34.0...v0.34.1) (2026-11-02)


### Bug Fixes

* **a11y:** name controls by their visible text ([e2599c7](https://github.com/sound-barrier/recall/commit/e2599c77b528229aefff73f4de394128709089de))
* **deps:** move fast-uri to 3.1.9 and refresh zod, qs ([a8e12b7](https://github.com/sound-barrier/recall/commit/a8e12b739b1f6f8926bf62edb216f59ddbc1a87f))


### Build & Packaging

* budget vendor JS apart from app code in the bundle gate ([c7be084](https://github.com/sound-barrier/recall/commit/c7be084a8e4db6a253ea2a9325fb6ebb29b798ec))
* **ci:** keep ~2% bundle headroom for dependency drift ([02790c9](https://github.com/sound-barrier/recall/commit/02790c92c449295df625c6df350fbe30001992bd))
* **deps-dev:** bump the weekly-deps group in /tools with 2 updates ([c1d717b](https://github.com/sound-barrier/recall/commit/c1d717b4de98e4f50700e3b5b947168d7d5d9261))
* **deps:** bump jdx/mise-action ([533395d](https://github.com/sound-barrier/recall/commit/533395dd794c04808410ebd7b0924410f3605105))
* **deps:** bump jdx/mise-action ([dd1b259](https://github.com/sound-barrier/recall/commit/dd1b25988dd6c69df44d4bc65413c3bcfb3375cc))
* **deps:** bump jdx/mise-action from 5.2.1 to 5.2.2 ([782cbe3](https://github.com/sound-barrier/recall/commit/782cbe3b056976e06ebbb2e7a68b05f4d85c1cff))
* **deps:** bump modernc.org/sqlite ([dc1b6c0](https://github.com/sound-barrier/recall/commit/dc1b6c096d8933ff688646397bc0d18f644bad80))
* **deps:** bump the weekly-deps group (frontend, tools, actions) ([c732622](https://github.com/sound-barrier/recall/commit/c7326221e68abd1f6f19b402a90ad9ea71c4fe05))


### CI

* **deps:** exact-pin @axe-core/playwright and bump it by hand ([ea2fc9a](https://github.com/sound-barrier/recall/commit/ea2fc9a2c2955dd5be1f5ea3a87ad1858de81f4a))

## [0.34.0](https://github.com/sound-barrier/recall/compare/v0.33.8...v0.34.0) (2026-10-26)


### ⚠ BREAKING CHANGES

* **diagnostic:** the diagnostic manifest is recall-diagnostic/v3. `failures`/`failed_count` become `files`/`file_count`, and each file's ledger fields move under an optional `failure` object.
* **parser:** marks the Season 5 roster (Doctrine) as a minor release line; captures parsed before 0.33.7 need a re-parse to leave the Unknown tab.

### Features

* **diagnostic:** report any picked screenshot with notes ([217d5af](https://github.com/sound-barrier/recall/commit/217d5afc86bc3bb692c2d4497658fe10aadc7cd8))
* **github:** add a parse-problem issue form ([16619ca](https://github.com/sound-barrier/recall/commit/16619ca77215a5a4a4965613bf9d03dde76d3f70))
* **report:** add a report-parse-problem dialog on every screenshot ([3bfb8d5](https://github.com/sound-barrier/recall/commit/3bfb8d552094be520a730c03e4b5824b48b5723f))
* **scripts:** add task import-report for parse reports ([ab71063](https://github.com/sound-barrier/recall/commit/ab71063837266ae68f01bf843a5751d4c61b056a))


### Bug Fixes

* **deps:** build with Go 1.27.3 for GO-2026-6809 ([704806d](https://github.com/sound-barrier/recall/commit/704806d3f0b7a4d5c153e83418ac6b65931aa976))
* **deps:** move happy-dom to 21.0.4 for GHSA-834v-8h66-3h79 ([c04a485](https://github.com/sound-barrier/recall/commit/c04a485ee5a67e82aba315f35ec7f514e1fb65d3))
* **diagnostic:** gate a report filename with ValidBasename ([d22eed4](https://github.com/sound-barrier/recall/commit/d22eed4c52134fca609ef75c0602df4e08f8f114))
* **diagnostic:** keep a picked report file inside its folder ([f33be19](https://github.com/sound-barrier/recall/commit/f33be1927b107a6b35a022aae470f2fcc45af25d))


### Refactors

* **frontend:** share one title rule across sheet dialogs ([9024f98](https://github.com/sound-barrier/recall/commit/9024f98165cbc3401f54ca3b20059c90639c0bb5))


### Build & Packaging

* **deps-dev:** bump undici from 7.29.1 to 7.30.1 in /tools ([7d64f89](https://github.com/sound-barrier/recall/commit/7d64f89cb50f999be4d0adbf693c1bc94f249517))
* **deps-dev:** Bump vite from 8.3.2 to 8.3.4 in /frontend ([3f47ac5](https://github.com/sound-barrier/recall/commit/3f47ac5cb552d4d765214473e8235eee8aaf38d7))
* **deps:** Bump markdown-it and markdownlint-cli2 in /tools ([ac98e97](https://github.com/sound-barrier/recall/commit/ac98e97f18a923cbb647b6399d22f8adf8fec491))
* **deps:** Bump the actions-composite group across 2 directories with 2 updates ([dcc424f](https://github.com/sound-barrier/recall/commit/dcc424f997fbcea5e88f9c035b7922feef2fbab7))
* **deps:** bump the weekly-deps group (Go, actions, frontend) ([1f64162](https://github.com/sound-barrier/recall/commit/1f64162db1f984ceb57fe19c324474e370325348))
* raise bundle budgets for parse-problem reports ([c92a247](https://github.com/sound-barrier/recall/commit/c92a247b2131d93832658725d7d0ee9f031b4b8a))
* **tools:** move mise's typos pin to 1.51.1 with the CI action ([2236335](https://github.com/sound-barrier/recall/commit/22363356fdb0414e5df6eacb15a4d9976895f20a))


### CI

* pin every Linux job to ubuntu-24.04 ([ba6774d](https://github.com/sound-barrier/recall/commit/ba6774deda86489624deb3f97c80d92efdc324dc))
* summarize the report attached to parse-problem issues ([493047d](https://github.com/sound-barrier/recall/commit/493047dd8c30f355a5120821ec718d3017c7df90))


### Tests

* **app:** cover a report read from a picked screenshots folder ([20d0a2e](https://github.com/sound-barrier/recall/commit/20d0a2e929402b99de52af262346315b9f9358eb))
* **parser:** pin Doctrine PERSONAL captures as golden fixtures ([88da69c](https://github.com/sound-barrier/recall/commit/88da69c88dbbf76d88630276bae5fb67e75146e6))

## [0.33.8](https://github.com/sound-barrier/recall/compare/v0.33.7...v0.33.8) (2026-10-18)


### Features

* **api:** add an explicit override that takes screenshots over ([d42aefd](https://github.com/sound-barrier/recall/commit/d42aefddb4e49b32f5b2d5ba69dd1f02479f8c48))
* **app:** release screenshot claims on delete and dismiss ([7ba2875](https://github.com/sound-barrier/recall/commit/7ba2875b2fa6294dd02e9d3321817f2a4ca12fba))
* **app:** report screenshots other profiles own in the pending count ([aa764f5](https://github.com/sound-barrier/recall/commit/aa764f50bdfa1beff800d1919fab26e489c0ae34))
* **frontend:** offer to take screenshots other profiles own ([7fb775e](https://github.com/sound-barrier/recall/commit/7fb775e07588550bb3cbbb17fd72861c1eb7d9dc))
* **frontend:** say who gets unparsed screenshots before a switch ([182baa2](https://github.com/sound-barrier/recall/commit/182baa2163d9f6a0be06051aa01d204749d7d8a4))
* **profiles:** add an install-wide screenshot claims ledger ([2cfa6d9](https://github.com/sound-barrier/recall/commit/2cfa6d9ee92ffe6018c74837609d9f3fd7814e80))
* **profiles:** seed the claims ledger from existing profiles ([6dc2858](https://github.com/sound-barrier/recall/commit/6dc2858bdbb0150f576749b72f803831efb68da7))


### Bug Fixes

* **api:** answer a duplicate focus item_id with 409, not 400 ([dec4be5](https://github.com/sound-barrier/recall/commit/dec4be5cc6c3d616723f4ef2ea23ca5e9adf1bdf))
* **app:** hand moved screenshots to the move's target ([48ca843](https://github.com/sound-barrier/recall/commit/48ca84399cb5ff494f603ecc5b93aee9f96b9e20))
* **app:** scrub profile and file names in screenshot-claim logs ([01b5e0b](https://github.com/sound-barrier/recall/commit/01b5e0bc1c26ca0a43d04c976c610e72dfeceb3c))
* **app:** skip screenshots another profile already parsed ([e1b769b](https://github.com/sound-barrier/recall/commit/e1b769b85a2e965518f20a0001beee301ec4c402))
* **frontend:** keep one verb and the focus through the move row ([98a4d71](https://github.com/sound-barrier/recall/commit/98a4d7184380f364b7446d6ff7afcb3ccd922e94))
* **frontend:** put dark ink on danger fills under Dark and Night ([3957e5b](https://github.com/sound-barrier/recall/commit/3957e5b4dd5701e44ac881e2eb2d96057ccd7c45))


### Refactors

* **app:** move cross-profile claim hooks out of dedup.go ([8b03e4e](https://github.com/sound-barrier/recall/commit/8b03e4e63836c976dcd4daefe7093fb0fe2f5eea))


### Documentation

* explain which profile a shared screenshot belongs to ([2ac575a](https://github.com/sound-barrier/recall/commit/2ac575acb224874b104b8d75f94f195f5503e3e5))


### Tests

* **frontend:** pin the claimed-elsewhere and switch-notice UI ([90a0b76](https://github.com/sound-barrier/recall/commit/90a0b764dac7c10a8a5cfd5518e428f91f6c9117))

## [0.33.7](https://github.com/sound-barrier/recall/compare/v0.33.6...v0.33.7) (2026-10-12)


### Features

* **parser:** add Season 5's Doctrine and Watchpoint: Grímsvötn ([f843679](https://github.com/sound-barrier/recall/commit/f843679caf6c2a0fbda7a08ef720f31d2c42ca84))


### Bug Fixes

* **ci:** check nested npm overrides leaf by leaf in check-tool-pins ([f221263](https://github.com/sound-barrier/recall/commit/f2212635d47c5e5b8d15a6f6fcbf29bf107c9dba))
* **ci:** name upload-artifact's exact release in release.yml ([ba9c52c](https://github.com/sound-barrier/recall/commit/ba9c52cfa56c75841365b79936d0865a35d8cce8))
* **deps:** build with Go 1.27.2 for ten stdlib CVEs ([cfef6d5](https://github.com/sound-barrier/recall/commit/cfef6d50902dd5f25e784bd921c118f11d9bff89))
* **tools:** override the vulnerable npm CLI transitive deps ([cd0a4a0](https://github.com/sound-barrier/recall/commit/cd0a4a041a76d1893a6e4361c7d4ebb2e4b0cd9d))


### Documentation

* **ci:** describe mise-action v5.1.1 in setup-mise's comments ([372ee9b](https://github.com/sound-barrier/recall/commit/372ee9bfb0df7f8147ef33ad36c5a6a145e5d164))


### Build & Packaging

* **deps:** Bump jdx/mise-action ([71ec7ce](https://github.com/sound-barrier/recall/commit/71ec7cec7b8a829a03c53267eeaf761236f8f41a))
* **deps:** Bump modernc.org/sqlite ([13d57aa](https://github.com/sound-barrier/recall/commit/13d57aa881f6246bede67ff2d24ff929659b5ade))
* **deps:** move the tiptap menu overrides to 3.31.4 ([84b8ef0](https://github.com/sound-barrier/recall/commit/84b8ef0ee0bd17b1828dac23b4d56dc9f2bd10c7))
* **tools:** move mise's typos pin to 1.50.3 with the CI action ([7fd7572](https://github.com/sound-barrier/recall/commit/7fd7572c9a6a3357d47e16dc1ba1639e31468fd9))
* **tools:** point biome.jsonc's schema at 2.5.15 ([dd1c50c](https://github.com/sound-barrier/recall/commit/dd1c50c14049abdc65446f775ee3f0c59deff198))


### Tests

* **fixtures:** re-pick the sample profile seed for the new roster ([a2e1762](https://github.com/sound-barrier/recall/commit/a2e176251ffd0124650540a1e452b5cd7d6cba39))
* **frontend:** count Season 5's roster in the Matches snapshots ([2787cad](https://github.com/sound-barrier/recall/commit/2787cad83b8d5557815fafa7d8b7e712aa69e247))

## [0.33.6](https://github.com/sound-barrier/recall/compare/v0.33.5...v0.33.6) (2026-10-06)


### Bug Fixes

* **ci:** give Dependabot majors their own PR per ecosystem ([75452c2](https://github.com/sound-barrier/recall/commit/75452c27ee78111a2212521eed9b981404effacc))
* **ci:** keep major bumps out of the weekly Dependabot PR ([e2c3bc4](https://github.com/sound-barrier/recall/commit/e2c3bc4ea2530492627f2dd3cae09ac353586dd1))
* **ci:** set the PR limit on the Dependabot group, not its members ([2df01c3](https://github.com/sound-barrier/recall/commit/2df01c3900f3f2d22414c0230b31dc9656042f5f))
* **deps:** bump source-map-js to 1.2.2 for CVE-2026-93749 ([a8cc047](https://github.com/sound-barrier/recall/commit/a8cc047b344948be0e61d0b896cc618dff07323c))
* **frontend:** give layout primitives a --gap default ([ab169a2](https://github.com/sound-barrier/recall/commit/ab169a24abbe0f4237498f3d95cf36d11c7fcd99))
* **frontend:** keep the Tesseract-missing pill legible ([4faa568](https://github.com/sound-barrier/recall/commit/4faa568ccd3988f3382905b8636b7bfc575428c9))
* **frontend:** load the toast family in MatchUndoToast ([9342aea](https://github.com/sound-barrier/recall/commit/9342aead66d18edd014a8f8a3137e750b8b5b3f6))
* **frontend:** style armed settings rows from a global sheet ([af14c61](https://github.com/sound-barrier/recall/commit/af14c618cab9e0d5938d4be865e407ee5edcce94))


### Refactors

* **frontend:** add stack/cluster layout primitives ([e9124d0](https://github.com/sound-barrier/recall/commit/e9124d0f40b9e48dc74318a365a4bac2ef939822))
* **frontend:** move every mono button onto .btn-mono ([dd33a75](https://github.com/sound-barrier/recall/commit/dd33a75f5b0de6328a08738658f8c05a809e7087))
* **frontend:** move pure flex rows onto layout primitives ([b8caef7](https://github.com/sound-barrier/recall/commit/b8caef785d733025620e7f612a3986d6d9d90106))
* **frontend:** put every outer shadow on an elevation scale ([556b62c](https://github.com/sound-barrier/recall/commit/556b62c0bffc7eceb8029545ef3aa02b9fed7762))
* **frontend:** rename spacing tokens to 4px multiples ([3816ea4](https://github.com/sound-barrier/recall/commit/3816ea420bd804d8f84d5db3205b6bb9a588263b))
* **frontend:** share menu, mono-button and segmented styles ([b0e5572](https://github.com/sound-barrier/recall/commit/b0e5572a0d40296b57bc790a785a01852de5ad77))


### Documentation

* **frontend:** list the surface and overlay radius tokens ([2ac436e](https://github.com/sound-barrier/recall/commit/2ac436e93920ef122bbdfc2aab6bfa3f4ef3afc8))


### Build & Packaging

* **deps:** Bump jdx/mise-action ([5c16ec8](https://github.com/sound-barrier/recall/commit/5c16ec898879766a3d057ed9d038d7fa5265b820))
* **deps:** bump modernc.org/sqlite to v1.60.0 ([dcc32e9](https://github.com/sound-barrier/recall/commit/dcc32e9c21ddb9c7d58687dd5fce09591df95fc7))
* **deps:** move the wails trio to v3.0.0-beta.26 ([9f5aaca](https://github.com/sound-barrier/recall/commit/9f5aacae6df6060a3925327deca60af0ca10e84f))
* **deps:** refresh frontend npm lock within existing ranges ([d0e53e8](https://github.com/sound-barrier/recall/commit/d0e53e8034a330ad607eaf046e785d5f43ecc08f))
* **docker:** bump swagger-ui image and docker-in-docker feature ([4d7d287](https://github.com/sound-barrier/recall/commit/4d7d287e11cefc711edc5e451010e1a8b029af7a))
* **frontend:** enforce spacing tokens in stylelint ([33aaf2e](https://github.com/sound-barrier/recall/commit/33aaf2e27fde95335ada1b7fb98d23d2645ecd78))
* **frontend:** ratchet budgets after the button and shadow sweeps ([d6018a2](https://github.com/sound-barrier/recall/commit/d6018a281bb3dee657b5bf6626b8e63ccb973e9f))
* **frontend:** ratchet duplication and bundle budgets ([b3144cc](https://github.com/sound-barrier/recall/commit/b3144cc30d17fb498e8e4c1b64c403503225afa4))
* **frontend:** re-baseline jscpd after the spacing snap ([b76e752](https://github.com/sound-barrier/recall/commit/b76e7529ec4e8e8459cb1c16308a11796cd904ff))
* **frontend:** re-baseline jscpd threshold for jscpd 5.3 ([a8ec472](https://github.com/sound-barrier/recall/commit/a8ec47241e887681e0ef71f3b8cc7d53e1dd0cd4))
* **mise:** bump mise to 2026.9.16 ([93b9e1f](https://github.com/sound-barrier/recall/commit/93b9e1f21af79b9937cdd7b49d3fe717e68b7acd))
* **tools:** bump golangci-lint to v2.14.0 ([153a158](https://github.com/sound-barrier/recall/commit/153a158558ae94f492f2229a77c6930833a43598))
* **tools:** bump node, semgrep, schemathesis and jsonschema-rs ([4f37c66](https://github.com/sound-barrier/recall/commit/4f37c667e904cb3070a2d2906ec4c35bfca596be))


### CI

* **deps:** group routine Dependabot bumps into one weekly PR ([fbf5e11](https://github.com/sound-barrier/recall/commit/fbf5e11c91d90828542af606675def9442070d50))


### Tests

* **frontend:** assert the backup interval by its checked state ([27ad099](https://github.com/sound-barrier/recall/commit/27ad099c42d48440631b94aaf4e94917e424843d))
* **frontend:** fold the armed-row spec into the re-parse spec ([1a5e170](https://github.com/sound-barrier/recall/commit/1a5e170bae6ebbbff68b0145b08670b7a50efcbb))
* **frontend:** record the mono-button family in theme snapshots ([608d075](https://github.com/sound-barrier/recall/commit/608d07550d2fc988b5976c0bcffa34e16947bfda))
* **frontend:** sync theme snapshots with CI's on-accent text ([76033c6](https://github.com/sound-barrier/recall/commit/76033c65b29c5a849fd82a466ff3aae7e2bff592))

## [0.33.5](https://github.com/sound-barrier/recall/compare/v0.33.4...v0.33.5) (2026-09-30)


### Documentation

* explain the signing setup and the Defender false positive ([6692b90](https://github.com/sound-barrier/recall/commit/6692b9078b702d8d9757fdaa48a808163ec11064))
* publish a code signing policy and draft the SignPath application ([88678f4](https://github.com/sound-barrier/recall/commit/88678f42e2107ba0ef1fb5d5912b2b8c89cb8b9d))
* **signing:** point the SignPath reviewer at the privacy policy ([9f715e2](https://github.com/sound-barrier/recall/commit/9f715e2e5feef7e571579fed0f5e8e9b31c18078))
* **signing:** state that main now enforces pull requests ([6ff4d51](https://github.com/sound-barrier/recall/commit/6ff4d514231c1e5a45a49cdbe52654b0dcf49af1))


### Build & Packaging

* **deps:** Bump brace-expansion from 1.1.18 to 1.1.21 in /tools ([fc03056](https://github.com/sound-barrier/recall/commit/fc03056d16546c93886b3bf55939a183c3c683c3))
* **windows:** split the exe and installer into separate tasks ([022b8c5](https://github.com/sound-barrier/recall/commit/022b8c5507d6cd144ad83de7490e9530642a6ad9))


### CI

* **release:** Authenticode-sign the Windows artifacts ([f07e69a](https://github.com/sound-barrier/recall/commit/f07e69a50bf5219f53d9c5f931454f6037a307ba))
* **zizmor:** allow SignPath's signing-request action ([411abca](https://github.com/sound-barrier/recall/commit/411abca1d957bf170bd31fd9c5d4a77ded1f9a00))

## [0.33.4](https://github.com/sound-barrier/recall/compare/v0.33.3...v0.33.4) (2026-09-29)


### Features

* **app:** log one line per parse run with its tally ([7e47912](https://github.com/sound-barrier/recall/commit/7e479124177ec57ff1638d3919c95fe66541764f))
* **bundle:** make the diagnostic bundle self-diagnosing ([5a4d033](https://github.com/sound-barrier/recall/commit/5a4d0330f59f3f6abe47b4b3fd3f509a8979e32e))
* **parser:** diagnose a screenshot with every intermediate kept ([c4a914f](https://github.com/sound-barrier/recall/commit/c4a914f4aa460884d848b9773a52c5ebcd7bb19d))


### Bug Fixes

* **app:** keep recognized non-match screens out of match data ([9436113](https://github.com/sound-barrier/recall/commit/943611390ea7a5b1242d62447f4c7c81060181ee))
* **app:** log every parse run's outcome with a readable duration ([21ea8f5](https://github.com/sound-barrier/recall/commit/21ea8f535a79e0b933a8f02cf1158d7283d08a7d))
* **applog:** keep writing the log file when stderr is gone ([b376dc0](https://github.com/sound-barrier/recall/commit/b376dc0d995e75965791eaa34b59ae5128a79e20))
* **app:** retry parked failures once the parser that failed them changes ([9efffb2](https://github.com/sound-barrier/recall/commit/9efffb215915f58a04040869023d9d0974540b57))
* **bundle:** name a debug dir only when a diagnosis wrote one ([af4d3b5](https://github.com/sound-barrier/recall/commit/af4d3b580839afba5024b012f393b2104d6adce9))
* **parser:** binarize TEAMS stat cells before the gray OCR ladder ([c4ca9a9](https://github.com/sound-barrier/recall/commit/c4ca9a9a42f160ae25e3059ed245e8a091b2ade6))
* **parser:** bound the TEAMS row search by the friendly table ([51f1c58](https://github.com/sound-barrier/recall/commit/51f1c5805a7cb845c5a85f03ee8a3284b7cc395f))
* **parser:** bump the parser generation for the TEAMS and rank fixes ([b3c6d1a](https://github.com/sound-barrier/recall/commit/b3c6d1a2cfc6f2fe97c5bc0d28f2c018db15f2a2))
* **parser:** find the TEAMS highlighted row below the image midline ([0cff823](https://github.com/sound-barrier/recall/commit/0cff8231097e5a86d5f8cbc1cc6228ff9b896af2))
* **parser:** name a rejected override and find the language header ([1686b34](https://github.com/sound-barrier/recall/commit/1686b34a38975a4fdc2da0f91c7e2a759e112377))
* **parser:** read a settled rank screen behind a bright hero model ([85d237a](https://github.com/sound-barrier/recall/commit/85d237aedbf1bb2a202efcee9b01d4312c610daa))
* **parser:** recognize the career HISTORY list instead of failing it ([b0cacdf](https://github.com/sound-barrier/recall/commit/b0cacdf03f84f260d9ae06e1e5fed5ae9ead109f))
* **parser:** upscale TEAMS cells bilinearly before the threshold ([0cf01de](https://github.com/sound-barrier/recall/commit/0cf01decfa060a5e2deb90743551953e0b8a3437))


### Build & Packaging

* **deps-dev:** Bump markdownlint-cli2 ([e326c7a](https://github.com/sound-barrier/recall/commit/e326c7afbf921b86d314130de6071f2baef6f471))
* **deps:** Bump github.com/wailsapp/wails/v3 ([6716b69](https://github.com/sound-barrier/recall/commit/6716b6938404d22638603d21a4c6c5a44eed2334))
* **deps:** Bump the actions group with 3 updates ([f951a95](https://github.com/sound-barrier/recall/commit/f951a955e0ec53f547bd3007181b69c476f98914))
* report production Go and TypeScript lines in task cloc ([9f33fd7](https://github.com/sound-barrier/recall/commit/9f33fd77040119454d2b3941e478a6240997e326))
* **tools:** pin cloc in tools/ instead of Homebrew and apt ([f0307a3](https://github.com/sound-barrier/recall/commit/f0307a38f9b5305c1af4dcd90bc5ef2be6b7f9cd))


### Tests

* **fixtures:** pin the six diagnostic-bundle captures as goldens ([a89c396](https://github.com/sound-barrier/recall/commit/a89c396c8fea9f4d3d3452eaabb66c3d8ce9903f))
* **fixtures:** point the submodule at the merged fixture commit ([664c5c9](https://github.com/sound-barrier/recall/commit/664c5c91d9d212e6294ca0db2171bb8f87224253))
* register the fake-Tesseract skips the new tests carry ([0925255](https://github.com/sound-barrier/recall/commit/0925255bcb3a9b0af277608c36112a0385014075))

## [0.33.3](https://github.com/sound-barrier/recall/compare/v0.33.2...v0.33.3) (2026-09-17)


### Features

* **about:** explain a refused update ([861254b](https://github.com/sound-barrier/recall/commit/861254bbaf743c8668769f2e60d9bbf464ad8701))
* **selfupdate:** install only releases signed by the release key ([9184460](https://github.com/sound-barrier/recall/commit/91844606a1c5916c9ea558f54126ac620fbf8b69))


### Bug Fixes

* **release-please:** check manifest, release PR and tag before tagging ([ca622c6](https://github.com/sound-barrier/recall/commit/ca622c6223a76c079507550caee22a3c9ed3b1f8))
* **release:** verify the tag's commit before release-fire dispatches ([264d5b0](https://github.com/sound-barrier/recall/commit/264d5b025785c3a9ee667a63ea44109470c66907))
* **selfupdate:** hold update fetches to the GitHub redirect guard ([d270454](https://github.com/sound-barrier/recall/commit/d270454adcf6eab4856c1b8054144eafb0f1025b))
* **selfupdate:** let the update download finish on slow links ([7b2f1ce](https://github.com/sound-barrier/recall/commit/7b2f1ced797a5240f82c3c63ee207cd9d1396e5e))
* **selfupdate:** refuse a release that SHA256SUMS does not cover ([27aaaa9](https://github.com/sound-barrier/recall/commit/27aaaa97e57f0c376e66dd05fe61a947e7ee8dc6))


### Refactors

* **release:** split the release smoke suite by script ([d0049c2](https://github.com/sound-barrier/recall/commit/d0049c2addfa093094c4a29e24741113edfeee15))
* **selfupdate:** build the updater config behind a test seam ([7cf6524](https://github.com/sound-barrier/recall/commit/7cf6524d0417ec57285dcc34667c2b59e435a895))


### Documentation

* explain signed self-updates and how to verify a download ([1a2ed97](https://github.com/sound-barrier/recall/commit/1a2ed978b1046279ef5e23783e804575e5e93c29))
* **readme:** add Scorecard, Best Practices and gate badges ([2c1c656](https://github.com/sound-barrier/recall/commit/2c1c6562eade06f9b664a01d11a2e083a28fe37e))
* **releases:** document approval, key custody and first signed release ([495ef21](https://github.com/sound-barrier/recall/commit/495ef21cf255dcbfaee3059bb8cbe95092d22f48))
* **rules:** bring ci-cd.md in line with the gated workflows ([ee5f4e8](https://github.com/sound-barrier/recall/commit/ee5f4e8459baf6e96aaf3a2d49d166fa8bb6e9a7))
* **security:** rescope SECURITY.md and add the update trust model ([b10bf90](https://github.com/sound-barrier/recall/commit/b10bf901d0a1a76d38e7d878b8468fb7673925e7))


### Build & Packaging

* **deps:** Bump the actions group with 3 updates ([767ae58](https://github.com/sound-barrier/recall/commit/767ae582ff8fa2beea808e0d4d3c198645219223))
* **deps:** let Dependabot update composite actions and tools/ ([db02960](https://github.com/sound-barrier/recall/commit/db02960dcefa3aecc14dbbf89c8b0186ac7b948d))
* **mise:** commit mise.lock so CI installs tools --locked ([54c4269](https://github.com/sound-barrier/recall/commit/54c42696f5ffe738f898708cb91e4002d6e976a0))
* **mise:** pin every floating tool to an exact release ([c3a1bc0](https://github.com/sound-barrier/recall/commit/c3a1bc0e01f835b0c24de17bbcb287e80b986496))
* pin and checksum the mise bootstrap in setup scripts ([d7d6ff8](https://github.com/sound-barrier/recall/commit/d7d6ff8c3df4b7f7a108621a399cc2980b61ef26))
* **release:** add a keygen command for the update-signing key ([7245963](https://github.com/sound-barrier/recall/commit/7245963fd549e6fa3246138c2ddba42c9e5a9c34))
* **release:** bind every artifact hand-off to its producer's digest ([c2f1941](https://github.com/sound-barrier/recall/commit/c2f194109d26187430dc6653089e466eea7e1809))
* **release:** checksum and attest the SBOM ([a5da455](https://github.com/sound-barrier/recall/commit/a5da4553a73a972524c47122cf3eff265f3a0882))
* **release:** pin the update-signing key and add sign and verify ([7ec5273](https://github.com/sound-barrier/recall/commit/7ec527346130d5fe7d6191945357883fe1364188))
* **release:** provision the release toolchain without the mise cache ([197df08](https://github.com/sound-barrier/recall/commit/197df08984a7cd0a51a9a57fb168c9726d455be2))
* **release:** publish the provenance bundle as a release asset ([d2f5593](https://github.com/sound-barrier/recall/commit/d2f5593c726a7bceea0ccb0294ee307f007a5d6f))
* **release:** refuse tags that are not a release-please commit on main ([761abd5](https://github.com/sound-barrier/recall/commit/761abd5a65be647020709d44d94a510084f75dce))
* **release:** sign and attest in an approval-gated, isolated job ([d39158c](https://github.com/sound-barrier/recall/commit/d39158c2b21051863bffca1056fabc02c381dd14))
* **tools:** lock the npm CLIs in tools/ behind a 7-day age gate ([cd6b2d9](https://github.com/sound-barrier/recall/commit/cd6b2d997e78b2dd72b757e0c505a6b438fc52aa))


### CI

* audit workflows and actions with zizmor ([dfaf85e](https://github.com/sound-barrier/recall/commit/dfaf85e944c7b4bdeb3fc5d4bfce8cf083122d0c))
* **deps:** fail dependency review on dev and unknown scopes ([3c44538](https://github.com/sound-barrier/recall/commit/3c44538cd93b1696ae8408eed17e72c14c9010b9))
* **deps:** hold Dependabot patch bumps for the full seven days ([7af574f](https://github.com/sound-barrier/recall/commit/7af574fbaaa310b62babbfb8eaebe78834242443))
* drop test-unit's unused pull-request and issue scopes ([f23adcd](https://github.com/sound-barrier/recall/commit/f23adcd8bd1976eefdc83604e211a1d2d269cea7))
* **e2e:** run Playwright unless every changed path is known-safe ([86a76ac](https://github.com/sound-barrier/recall/commit/86a76aca1b122dcca8e032d94b6672f9dc41a59b))
* fail the build when a tool pin floats ([e971cce](https://github.com/sound-barrier/recall/commit/e971ccef0e375a27de71a86368d3daf88479ced1))
* gate merges on one ci-gate job instead of per-job checks ([40c4796](https://github.com/sound-barrier/recall/commit/40c4796437809c4f4eec75e285ba645a85d8c52f))
* grant write scopes per job instead of per workflow ([159ad65](https://github.com/sound-barrier/recall/commit/159ad6545ddbf4ea26b2f481070ab2b3153afbf0))
* hold every pull request commit to Conventional Commits ([42da959](https://github.com/sound-barrier/recall/commit/42da959a74d87a0a954d5163bd25a5c80e8e5fa7))
* install CI-only Go tools and actionlint at their pinned versions ([4a217e3](https://github.com/sound-barrier/recall/commit/4a217e3ae96f8d2c6be431fa6a2bd9172a59002c))
* install mise from one pinned, checksummed composite action ([71c4ca7](https://github.com/sound-barrier/recall/commit/71c4ca7226e4f492cefd10722bcb60a1cfe6f660))
* keep the checkout token out of jobs that never push ([f933ede](https://github.com/sound-barrier/recall/commit/f933edeac49acf4229bfe5378864335332dba328))
* **lint:** fail when a ci.yml job is missing from ci-gate ([5464d10](https://github.com/sound-barrier/recall/commit/5464d10c886b8c499d688b3fafd0fd95aa9cd2b9))
* **lint:** fail when go.mod or go.sum is not tidy ([4bbbd42](https://github.com/sound-barrier/recall/commit/4bbbd42a9f6c512ffa539b01b596724cc7a70e9e))
* name exact release tags in action version comments ([1daae3a](https://github.com/sound-barrier/recall/commit/1daae3a69ff51e269132fb6a868cbd3cbf3ef304))
* **pages:** build read-only and stage roster data only at deploy ([5565032](https://github.com/sound-barrier/recall/commit/5565032dc521168c2facef9d22ea5b8f8100fafd))
* publish OpenSSF Scorecard results ([5536c56](https://github.com/sound-barrier/recall/commit/5536c56f6863647f1edb3e3ae08639d6c0b8d120))
* **release-please:** move tagging into its own least-privilege job ([e9b3461](https://github.com/sound-barrier/recall/commit/e9b3461ffde63da9553b6054acf415bb9233a102))
* **roster-watch:** split the scrape from the write-scoped proposal ([c91faf4](https://github.com/sound-barrier/recall/commit/c91faf4abb5af303f2a1e2ed2d77667ba73231eb))
* run the release-script smoke suite on every CI run ([73a0dc4](https://github.com/sound-barrier/recall/commit/73a0dc42802a8b1fc6ce76265e8eb2266974cba7))
* scan the git history for secrets with gitleaks ([56d0c6d](https://github.com/sound-barrier/recall/commit/56d0c6d820a95ad524d78b5f9e3fe8b3b7a2ac7c))
* skip fork runs in the PR coverage comment workflow ([36cdcfe](https://github.com/sound-barrier/recall/commit/36cdcfe14a7f76d5be00fd461dab382d7fec4768))

## [0.33.2](https://github.com/sound-barrier/recall/compare/v0.33.1...v0.33.2) (2026-09-15)


### Bug Fixes

* **api:** answer the requests the spec says are valid ([bb21467](https://github.com/sound-barrier/recall/commit/bb214677da55c353cdecdb88cb48554b67d6c55a))
* **matchedit:** drop the unchecked capacity sum CodeQL flags ([f3ae9fc](https://github.com/sound-barrier/recall/commit/f3ae9fc340363a3aee448842b0a8435994410ad0))


### Documentation

* **rules:** re-verify build-tooling.md against the repo it describes ([079450e](https://github.com/sound-barrier/recall/commit/079450e37e5e52b7bdeb2644cfe99db18399124d))


### Build & Packaging

* **deps-dev:** move the unit suite to vitest 5 ([75945c6](https://github.com/sound-barrier/recall/commit/75945c6e06f3325bfcaceab74905e88b358003dc))
* **deps:** bring every pinned tool up to current ([c17f64d](https://github.com/sound-barrier/recall/commit/c17f64d01458878541e312780cf06937998de817))
* **deps:** bring the wails trio back to lockstep at beta.22 ([c6b1373](https://github.com/sound-barrier/recall/commit/c6b13733d4888f1be4cde6113d103e86a7f041d2))
* **deps:** Bump github.com/wailsapp/wails/v3 ([351a834](https://github.com/sound-barrier/recall/commit/351a834f9a6afdbf5f7fe04f976886909bc4f0f4))
* **deps:** Bump the actions group with 2 updates ([de4687e](https://github.com/sound-barrier/recall/commit/de4687ee229ba0d52a811c0e82b3cd91415cd341))
* **deps:** Bump the go-deps group with 2 updates ([32f2c8a](https://github.com/sound-barrier/recall/commit/32f2c8a68f9f0b5d621ad9d79c1cb9a8434b04fe))
* **deps:** take every npm dependency to its current release ([e67dbf0](https://github.com/sound-barrier/recall/commit/e67dbf0434ffcc5ebc5506d31d0ffea1acc20315))
* **deps:** take the Go modules to their current releases ([98defee](https://github.com/sound-barrier/recall/commit/98defeed47cd5cddf3b3aac8e3d0d7a1f0480e51))
* **devcontainer:** move the base image to Debian trixie ([442f9e0](https://github.com/sound-barrier/recall/commit/442f9e0d51a8604a05a24edbac1b6d12d7006101))
* point go.mod's toolchain at the Go the pins now name ([33d5f97](https://github.com/sound-barrier/recall/commit/33d5f97fc6204d475eb22f0e09e568513c7006a2))

## [0.33.1](https://github.com/sound-barrier/recall/compare/v0.33.0...v0.33.1) (2026-09-09)


### Features

* **desktop:** open the window where you left it, at a size that fits ([8280eb6](https://github.com/sound-barrier/recall/commit/8280eb62eb5b6af8611546dfcc855c5de0825913))
* **settings:** let the window size be reset from Settings ([5e0f2b5](https://github.com/sound-barrier/recall/commit/5e0f2b57c231145da9fec185465d71b169ba3a07))


### Bug Fixes

* **deps:** bump the tiptap set past the mergeAttributes prototype flaw ([bc9a689](https://github.com/sound-barrier/recall/commit/bc9a689773b0b66a06e8c75fb7a63d954971715f))
* **deps:** close four fast-uri SSRF and host-confusion advisories ([b87f66d](https://github.com/sound-barrier/recall/commit/b87f66d4eeb7fb4c7f6917f718cc8a3a289f42fb))
* **deps:** close the js-yaml and vitest advisories ([2510419](https://github.com/sound-barrier/recall/commit/2510419c5b57936dffb77daf3f2661120c7e5f66))
* **deps:** take tiptap to 3.30.5 for the Markdown parsing ReDoS ([1878487](https://github.com/sound-barrier/recall/commit/1878487bd772fdcd82d31bb0da9b99f75e385a3b))
* **desktop:** answer the adversarial review of the window geometry ([23bf1f2](https://github.com/sound-barrier/recall/commit/23bf1f24d560c879fd06242f5d52dadbff16685c))


### Documentation

* say where the window's size and position live ([c5457cb](https://github.com/sound-barrier/recall/commit/c5457cb29f572f9922c24eee32fa760d51c3a7e1))


### Build & Packaging

* **deps:** Bump github.com/wailsapp/wails/v3 ([54d7a97](https://github.com/sound-barrier/recall/commit/54d7a97d5e8f3d956282c09a900d21a0c2e4ace2))
* **deps:** Bump the actions group with 7 updates ([99e1987](https://github.com/sound-barrier/recall/commit/99e1987067bc4162c80d7650baeee295f96af07b))
* keep the placement rules out of the serveronly build ([1d47978](https://github.com/sound-barrier/recall/commit/1d479788eaa61c31a55195a47cbc753f76ab12ad))


### Tests

* classify the window reset in the two completeness gates ([6416ae1](https://github.com/sound-barrier/recall/commit/6416ae11ddafdd984a344654395ce4f93f1da3aa))

## [0.33.0](https://github.com/sound-barrier/recall/compare/v0.32.0...v0.33.0) (2026-09-06)


### ⚠ BREAKING CHANGES

* **parser:** let an unread SR pill say so instead of reading as zero
* **coach:** make an attached frame travel to the player
* **matches:** let the app keep a picture, not just point at one
* **coach:** coach_returns gains `kind`, match_coach_notes gains `for_team`, and MatchCoachNote carries `for_team` on the wire. No migration — pre-1.0, no deployed data.
* **coach:** three new tables and GET /api/v1/coach/players/{id}/sessions. No migration — pre-1.0, no deployed data.
* **correlate:** `correlate.FindDuplicateCandidates` remains, but callers sweeping many keys must use `NewDuplicateScan(snap).CandidatesFor(key)`.
* **matches:** new `duplicate_matches` table; MatchRecord gains `duplicate_of`. No migration — pre-1.0, no deployed data.
* **correlate:** ambiguous_candidates gains a `reason` column and the AmbiguousCandidate wire enum gains `same_instant`. No migration — pre-1.0, no deployed data.
* **matches:** `PUT /api/v1/matches/{key}/annotation` and the MatchAnnotation response both carry `exclusion_reason`, and match_annotations gains the column. No migration — pre-1.0, no deployed data.

### Features

* **app:** park a screenshot after three failed parse attempts ([dab509c](https://github.com/sound-barrier/recall/commit/dab509c7ddc2fce677871b094e009eb26dc58da2))
* **app:** report a parse run's outcome and let a parked file retry ([940a0f1](https://github.com/sound-barrier/recall/commit/940a0f13146c2b6fa9d96f60411b49a47e2d483d))
* **coach:** give every written word one grammar ([a9347e7](https://github.com/sound-barrier/recall/commit/a9347e767c25c15f5a61dccc1ed388ae6aafd115))
* **coach:** let a team review travel as a file, addressed to the team ([48fe724](https://github.com/sound-barrier/recall/commit/48fe724bcf23803ebe4db8e4086660b4dca28f95))
* **coach:** make an attached frame travel to the player ([58570d0](https://github.com/sound-barrier/recall/commit/58570d047cf1b0610e0baf3f226c1ea4d643e71d))
* **coach:** read the player's tendencies beside the frame ([b4d6e31](https://github.com/sound-barrier/recall/commit/b4d6e31955b8a0103eb71bbbd253a461db4c089b))
* **coach:** record the coach's own sittings ([23e8864](https://github.com/sound-barrier/recall/commit/23e886417191d4a667e50c24e9f4987cf422427f))
* **coach:** say when a replay code has probably expired ([483788f](https://github.com/sound-barrier/recall/commit/483788f5d4a6bfe086fda21ce7d0ef722e93c438))
* **compare:** give a season an ending you can keep ([fa89dce](https://github.com/sound-barrier/recall/commit/fa89dceddeaaa6612a4795d8d4937c943e133d87))
* **correlate:** catch a re-capture that has no TEAMS shot ([f276d29](https://github.com/sound-barrier/recall/commit/f276d2994ae8342c20efff65b7772d580770c3d6))
* **dashboard:** draw each hero's form as its own line ([f2550ff](https://github.com/sound-barrier/recall/commit/f2550ffd415ab2a3a9b723e58ebe3ceab1e14310))
* **dashboard:** measure the climb in SR, and the pool by time ([e984c1c](https://github.com/sound-barrier/recall/commit/e984c1c8b109236f5d4990ec2884b309cc4ea5ad))
* **dashboard:** split a history at the patch that changed it ([88f268c](https://github.com/sound-barrier/recall/commit/88f268c7b34ac1f09f155118064ccbb4df91f15a))
* **elo:** make the climb goal something you can be held to ([60776cc](https://github.com/sound-barrier/recall/commit/60776ccb71fad5cdfdb2e0763033f4254493850b))
* **ingest:** surface parked files and the run's own outcome ([c9f7740](https://github.com/sound-barrier/recall/commit/c9f7740a22e09538d06f3ba6e73e657b2f41f7f2))
* **matches:** let a BattleTag read as the name you call them ([215cd84](https://github.com/sound-barrier/recall/commit/215cd84dc3fe44ddcd8d69785e5613c604ca9623))
* **matches:** let the app keep a picture, not just point at one ([2b6de2c](https://github.com/sound-barrier/recall/commit/2b6de2c1f7dd08f082471b8f86ce01308de38d1c))
* **matches:** pin the frame a moment is about ([161bf54](https://github.com/sound-barrier/recall/commit/161bf543c4e843fc3f944435db60d7d9645d2c3a))
* **matches:** put the rank you're on above every tab ([4a1710c](https://github.com/sound-barrier/recall/commit/4a1710c1940509d6772a879e1b39b456685a39a0))
* **matches:** record why a match should not count ([23a804d](https://github.com/sound-barrier/recall/commit/23a804d0793efebb8f147c69ddcdb3c76c89465e))
* **matches:** remember that two matches were judged separate ([e936ae4](https://github.com/sound-barrier/recall/commit/e936ae420d2b147de6a1e7460007f0a82d1f16df))
* **notes:** give long writing somewhere to happen ([3e81f90](https://github.com/sound-barrier/recall/commit/3e81f90ffa7ee0bca62569604bdbd3f63de33d8d))
* **reviews:** propose what to send a coach, and let the user edit it ([c1775ae](https://github.com/sound-barrier/recall/commit/c1775ae4898f0c831f45bc7b72a59c948411e35d))
* **roster-watch:** report the drift as a command ([e9b41a7](https://github.com/sound-barrier/recall/commit/e9b41a74fb6de2246a96eee84cebd8f1b056a065))
* **rosterwatch:** compare the shipped roster against the live game ([836f497](https://github.com/sound-barrier/recall/commit/836f497164432a8d2de77f16e5ea4bf60111fc95))
* **unknown:** acknowledge a reference-gap warning instead of deleting it ([b3a6f7b](https://github.com/sound-barrier/recall/commit/b3a6f7b755061767d18a6a611e332abffa8913de))
* **unknown:** one Dismiss on every card, dismissing every file it carries ([adcb61c](https://github.com/sound-barrier/recall/commit/adcb61c47c6132b72db951adcd313983eabdc8d6))
* **unknown:** sweep the triage queue instead of dismissing card by card ([a5d6413](https://github.com/sound-barrier/recall/commit/a5d641309a1648e361a660180f2a78360fd23cfd))


### Bug Fixes

* **a11y:** name the parse meter, and stop printing three zero losses ([212c7c2](https://github.com/sound-barrier/recall/commit/212c7c24c7a161530fcc5054aa7672a7523bafd1))
* answer the adversarial review of the last three features ([c76e012](https://github.com/sound-barrier/recall/commit/c76e012e0bb2affa8645eb94973eb7f3dfab3454))
* **app:** give every parked surface one dir-scoped semantic ([7d0a9d0](https://github.com/sound-barrier/recall/commit/7d0a9d0a3ad9cc1707a3f75208730afe09322828))
* **app:** pin the Retry gate and stop overclaiming files_failed ([92d93c6](https://github.com/sound-barrier/recall/commit/92d93c6ea5f26db708e4f17712ec82be3d2456dd))
* **app:** scrub the keys the keep-separate failure logs ([e43269e](https://github.com/sound-barrier/recall/commit/e43269e273deb72a34fd09e4c476378885fd725d))
* **dashboard:** give the undo toast back the stylesheet it wears ([280b7ad](https://github.com/sound-barrier/recall/commit/280b7ad43e4b493b64b5b7b8daaf6e844a4a93f8))
* **dashboard:** measure the wait between games, not the span ([f861db3](https://github.com/sound-barrier/recall/commit/f861db37d9b329c63696a74852aacfe5edb74cc1))
* **dashboard:** say what the analytics tiles could not measure ([59aabe3](https://github.com/sound-barrier/recall/commit/59aabe3ef3ba69bf15169af207a684dcfd13506c))
* **db:** keep the dead-key candidate invariant inside the dismiss tx ([1b41836](https://github.com/sound-barrier/recall/commit/1b418362c44d41ab7870f36f60b09d03a50dbeab))
* **deps:** bump golang.org/x/image past CVE-2026-46603 ([d3a9536](https://github.com/sound-barrier/recall/commit/d3a95364c988db0e920ed52c4afe8f047b3dd791))
* **elo:** stop calling an empty form an unreachable goal ([2c32f58](https://github.com/sound-barrier/recall/commit/2c32f58141c1c35fc485c377abbfff1feba2020d))
* **matchedit:** make ignore keep a match's sibling screenshots ([aed00ea](https://github.com/sound-barrier/recall/commit/aed00ea50f4aca5a3128170712c921dc9af67bab))
* **matches:** stop three writes from erasing the exclusion reason ([c9c10e9](https://github.com/sound-barrier/recall/commit/c9c10e94cdfa5edaf6dac22377b628fd61504e72))
* **notes:** stop the expanded writer from being a keyboard trap ([0c3b12f](https://github.com/sound-barrier/recall/commit/0c3b12f608e6dc4cb5837d041347e16d09565fb5))
* **parser:** give a season start one home, and a real update path ([6dc7791](https://github.com/sound-barrier/recall/commit/6dc7791277a106c1b3bced5046e47773cbeb696c))
* **parser:** let an unread SR pill say so instead of reading as zero ([a93f913](https://github.com/sound-barrier/recall/commit/a93f913eba15bbd00cbb1e3fa5ebe7d9acd96834))
* **profiles:** carry reference-gap acks through Move and renames ([12d4880](https://github.com/sound-barrier/recall/commit/12d4880b493cb8fb2a2047e36f2f6ed770ad2ef2))
* **reviews:** stop a suggestion from sending a match the user hid ([c5f74a2](https://github.com/sound-barrier/recall/commit/c5f74a29ef73f614db3bf34844901607d687b01f))
* **unknown:** honest labels, an AA-safe settled state, a clear toast rung ([c81352b](https://github.com/sound-barrier/recall/commit/c81352bfc011d06a4d01f56c489c4890ae244f0c))
* **unknown:** make the bulk confirm mean what its comment claimed ([0cb89f9](https://github.com/sound-barrier/recall/commit/0cb89f9a804d2631b1cbe4afcbb80c5dfdaecf20))


### Performance

* **correlate:** index the duplicate sweep instead of rescanning per match ([6ee9aa9](https://github.com/sound-barrier/recall/commit/6ee9aa994dd36a644e53adf27fde3f44f4215307))


### Refactors

* **bundle:** split the import walk at the line the roster drew ([0e4a382](https://github.com/sound-barrier/recall/commit/0e4a38252ed7b19a7083bcd4fc4ea85951c26a3b))
* **profiles:** fold loadMoveSource into the loop-of-loaders shape ([0e38f42](https://github.com/sound-barrier/recall/commit/0e38f421c03c44501cf918b54e88de8b40ab1a18))
* **styles:** collapse seven toasts into one family ([256ea99](https://github.com/sound-barrier/recall/commit/256ea996b01c8fcf9df9fd408c36cd563e5184ef))


### Documentation

* add a privacy policy, and publish it ([ae4dd8e](https://github.com/sound-barrier/recall/commit/ae4dd8e0fd30ffa856ac3308cdb97ba5f1058d27))
* describe the seven features, and stop shipping their chrome eagerly ([bad9a5d](https://github.com/sound-barrier/recall/commit/bad9a5dc4af7d20117f866558b21610764efcda4))
* describe the thirteen, and move them out of the backlog ([52e9114](https://github.com/sound-barrier/recall/commit/52e9114d8bb07dc7043507d65f48f369e913d9e1))
* record the eleventh workflow, and two things that had gone stale ([0c8cbca](https://github.com/sound-barrier/recall/commit/0c8cbca8a12428af81186e31eaea19945177a1ef))
* **roster-watch:** correct why the watch runs twice a week ([baef275](https://github.com/sound-barrier/recall/commit/baef275b44f8da4e67fd3b519d6d930b5a20cc07))
* teach the Unknown tab's Dismiss and the parked-failure loop ([2a85369](https://github.com/sound-barrier/recall/commit/2a85369ca54beaa65f43a81125f03e63f2dcc1a1))


### Build & Packaging

* **deps:** Bump dawidd6/action-download-artifact ([3d92748](https://github.com/sound-barrier/recall/commit/3d9274812fe988693e439244f7da7d7318afc6af))
* **deps:** Bump github.com/wailsapp/wails/v3 ([82dc36d](https://github.com/sound-barrier/recall/commit/82dc36ddcdd89cf8266c7489c98eecf30a83ab16))
* **deps:** Bump modernc.org/sqlite in the go-deps group ([9522d43](https://github.com/sound-barrier/recall/commit/9522d43d26fd3b648f1f04e2d3f5a4e4e09071fa))
* **deps:** Bump the actions group with 3 updates ([ebb72a6](https://github.com/sound-barrier/recall/commit/ebb72a63287e60fb2c0854cc3fd80d4c21bf02bf))


### CI

* fail when a book chapter is not staged for publishing ([0e4564b](https://github.com/sound-barrier/recall/commit/0e4564b61c526da6755977dd30285184e6d0bfad))
* **roster-watch:** move the watch to Wednesday and Saturday ([601e378](https://github.com/sound-barrier/recall/commit/601e3785c211271e809fc52e1aedd805bb411037))
* run the roster watch every Thursday ([51d1303](https://github.com/sound-barrier/recall/commit/51d1303af96ec009915b5dfe64c72ac34c8a3190))


### Tests

* **elo:** record the deadline field in the scenario snapshots ([55cfa24](https://github.com/sound-barrier/recall/commit/55cfa24e04db63b9a38c4f0bc9cf8056375af04b))
* **frontend:** cover the branches the new components actually have ([caeea49](https://github.com/sound-barrier/recall/commit/caeea497c0ae979ffbbf3a51da90ebe40bd8108b))
* **frontend:** cover the four widgets the harness could not reach ([da210bc](https://github.com/sound-barrier/recall/commit/da210bc50bcba12a258c32547a8f4af78b64d327))
* **frontend:** give every component that had no test one, and say so in CLAUDE.md ([e536a16](https://github.com/sound-barrier/recall/commit/e536a16f492a929fabc56a9d25738634f8d0867e))
* **ingest:** pin the parked copy states and the Retry row at unit tier ([47c07e9](https://github.com/sound-barrier/recall/commit/47c07e9263c7c2ac97b9405d3dafdd307cc38da0))

## [0.32.0](https://github.com/sound-barrier/recall/compare/v0.31.0...v0.32.0) (2026-08-25)


### ⚠ BREAKING CHANGES

* **parser:** parser.ScreenshotType is now the TYPE; the classifier is parser.Classify. db.Store.DeleteScreenshotSiblings and match.Record.SourceTypes take the named type. The wire format is unchanged -- a named string type marshals identically, so source_types and screenshot_type are byte-for-byte what they were, golden fixtures included.
* **db:** a database holding two matches with one replay code will not open. Wipe it, per the pre-1.0 rule.
* **coachreturn:** coachreturn.Stage and coachreturn.Decide take a MatchMaker seam, and the Store interface requires LoadAnnotations. A replay note is no longer reported as an orphan.
* **coach:** POST /api/v1/coach/session/export now requires a `sheet_html` body, and coach.WriteNotesArchive takes the page as an argument. Go no longer renders it — it puts the bytes in the zip, bounds them at 8 MiB, and declines to parse them exactly as before.
* **coach:** CoachSessionView gains a required `source` field (bundle | replay). CoachMatchContext gains `replay_code`, which is load-bearing for a replay note: the player may not have the match, and that context is the only thing identifying what it is about.
* **coach:** coach.IsTrackedMatchKey is now coach.IsReviewableMatchKey and admits replay- keys. A notes archive whose replay note lacks a matching match.replay_code is rejected with ErrNotesMalformed.
* **match:** MatchRecord.source gains a fourth value, `replay`. Clients switching on the enum must handle it. MatchProvenanceBadge is the cautionary case: it collapsed anything it did not recognize to 'ocr', so without the new variant a coach-created match would have announced itself as "Parsed from screenshots" — a straight lie about the one match kind whose numbers somebody else typed.
* **match:** replay_code is validated on write. The manual-match form and the match journal accepted 12 and 32 characters; both now accept six, and the API answers 400 where it used to accept anything.
* **coach:** split the player's inbox out of the coach's desk

### Features

* **coach:** a roster row can be a team ([a7dc57f](https://github.com/sound-barrier/recall/commit/a7dc57f614e45331385a7f3880f8bb5998a30f5f))
* **coach:** open a session from replay codes ([b486df0](https://github.com/sound-barrier/recall/commit/b486df0b56d376d85b1133be1a631360f2c1e725))
* **coachreturn:** match on replay code, else create the match ([3247b22](https://github.com/sound-barrier/recall/commit/3247b22761272fbb9923a5dec5a13eccec24e00e))
* **coach:** the codes door can open for a team ([3c38852](https://github.com/sound-barrier/recall/commit/3c388520bf758eb81aa8dcc3616c3c5c4c1ad2c9))
* **coach:** the identity prompt knows who you have coached ([6219283](https://github.com/sound-barrier/recall/commit/621928318fc1b91fc59aee37a8acedf9cc1e9d5c))
* **coach:** the review page is built where the styles are ([8d07bbd](https://github.com/sound-barrier/recall/commit/8d07bbda7d9b3da4f6e7fc4c03c35f2783e1c8e2))
* **coach:** the room shelves what it cannot frame ([d1a74d1](https://github.com/sound-barrier/recall/commit/d1a74d100e47f7734a52ae0bcac8fb170c0e8e95))
* **coach:** the roster becomes a door — the player dossier ([8739c4e](https://github.com/sound-barrier/recall/commit/8739c4eca5f39bf311bca31b5d3ba9f066346a77))
* **match:** a replay- match-key kind ([e104e30](https://github.com/sound-barrier/recall/commit/e104e305df1d71abb71a7fdd22e4bc81b2d25176))
* **match:** pin the replay code to six characters ([22d5ab7](https://github.com/sound-barrier/recall/commit/22d5ab70e77654e2c5e9f2c8451270a4cdc1531f))
* **parser:** name the screenshot type so a seventh cannot slip through ([1464411](https://github.com/sound-barrier/recall/commit/1464411cfe8941a9246ffeca451d54ab80901875))


### Bug Fixes

* **applog:** fold the line breaks a stdlib log line carries ([7dffb75](https://github.com/sound-barrier/recall/commit/7dffb7526756337a48c516233ca4e3e06a3664ec))
* **ci:** pin action-download-artifact back to v21 ([d75e102](https://github.com/sound-barrier/recall/commit/d75e10229f9c124de48dd3b6f040b67861f7b451))
* **ci:** retry the PPA install, and un-interleave the masthead imports ([704e745](https://github.com/sound-barrier/recall/commit/704e7451ed8e7d4cfe3aa3c22778585cf1f12632))
* **ci:** the doc-path gate mis-parsed the task catalog under colour ([4c5d457](https://github.com/sound-barrier/recall/commit/4c5d4578877172681d37b95c40684e5b91473f63))
* **coach:** a team file can neither exist nor masquerade ([2ca4fbf](https://github.com/sound-barrier/recall/commit/2ca4fbf00ded4d64ab646a0e244215f172a0ee02))
* **coach:** correcting a team keeps it a team ([d0bd22a](https://github.com/sound-barrier/recall/commit/d0bd22aedf0a5773a96379f7fd8d41e3a8bc12ca))
* **coach:** escape user values in the new refusals ([66a758b](https://github.com/sound-barrier/recall/commit/66a758b2212c5cdd64a0446e5c0d24d1c8f32793))
* **coach:** keep the End protection when the page saves over a failed note ([e2b6807](https://github.com/sound-barrier/recall/commit/e2b6807a3b155fe839fe8a8df174fef5f69ac9d3))
* **coach:** keep the observed-context editor alive, quiet the desk card ([24803cd](https://github.com/sound-barrier/recall/commit/24803cd307798ec3b3a199713575d4c2f4b9c04c))
* **coach:** make the armed Finish agree with the banner it cites ([c5b7c9a](https://github.com/sound-barrier/recall/commit/c5b7c9aeaca66ede34e0edb4578d6f8fff8c8202))
* **coach:** make the return sheet's verdicts visible, reachable, honest ([0db1997](https://github.com/sound-barrier/recall/commit/0db1997672088b1ae727da73b5d192f884dcd230))
* **coach:** name the codes door once, and make its session tell the truth ([37d6579](https://github.com/sound-barrier/recall/commit/37d6579825b3b029ae0c1c431a50cd258d646ba5))
* **coach:** take a match clock as digits, and show it once ([eaa3ecd](https://github.com/sound-barrier/recall/commit/eaa3ecd65589c91c1f717b68981d617902910e3a))
* **coach:** the dossier tells the whole truth, and stays fresh ([0446b82](https://github.com/sound-barrier/recall/commit/0446b82baccb10dc84c2aaacdb66e74a18abd53e))
* **db:** no migration for the replay-code index; refuse duplicates ([80948f5](https://github.com/sound-barrier/recall/commit/80948f510b4ae3ad4056447b250e1b7e073af186))
* **profiles:** do not invalidate the profile list before a reload ([84fca8a](https://github.com/sound-barrier/recall/commit/84fca8a6788428a54b61e60f2d97168accd2f1b6))
* **reviews:** let the draft survive every retry path, not just one ([de69d0a](https://github.com/sound-barrier/recall/commit/de69d0afed68aae27402802b7b87442bf2f94b4f))
* **reviews:** make the send dialog honest about its fold, its draft, its doors ([c66a3fc](https://github.com/sound-barrier/recall/commit/c66a3fc88acc08ab0b71cb24cef6f4cef3cdc025))
* **reviews:** one focus-list save key, not two that happen to match ([1d8abdd](https://github.com/sound-barrier/recall/commit/1d8abddd38f7124b89bd7eae2b929f8f6ba40a09))
* **reviews:** put the writing surface where a 720-tall window can see it ([586f09e](https://github.com/sound-barrier/recall/commit/586f09e709700af20d07ae1685be1d3dda982550))
* **reviews:** remount the room per sitting, finish the backup stem ([7102b7d](https://github.com/sound-barrier/recall/commit/7102b7dde09fa09b7cc84f95b38db909213cacf7))
* **settings:** put coaching settings in the query cache ([7d821db](https://github.com/sound-barrier/recall/commit/7d821dbeb488c5cb2cf44e2178f5ae02718d46f8))
* **themes:** keep the danger fill under the pointer ([065d043](https://github.com/sound-barrier/recall/commit/065d04390fe1e9c5f50983f58b8d4289642e3da9))
* **themes:** stop the legibility theme being the least legible ([41ce40c](https://github.com/sound-barrier/recall/commit/41ce40c00e065ebfc606ee7776ab4864c3ae30c1))


### Performance

* **reviews:** keep a nine-line helper out of the entry chunk ([6822366](https://github.com/sound-barrier/recall/commit/68223661f271e6c78e0c536f38bbbcfb7d0afa74))


### Refactors

* **api:** name the return-status enum like its three siblings ([e961663](https://github.com/sound-barrier/recall/commit/e961663fefcec3779e1ce4a77cd56ea3296e9adb))
* **api:** split the wire surface along the seams already in it ([3f888fc](https://github.com/sound-barrier/recall/commit/3f888fc262f6ccd24b6b91edaa412a898df49f44))
* **coach:** a note may name a replay match ([ebc3515](https://github.com/sound-barrier/recall/commit/ebc35157df9e58005f55df33c62cf8a4a681509a))
* **coach:** give the room's corpus a name instead of ten props ([26a74c1](https://github.com/sound-barrier/recall/commit/26a74c1ee3dd9f6b63023a6f972aac6a40a7b566))
* **coach:** name the three status vocabularies ([e9aeb2b](https://github.com/sound-barrier/recall/commit/e9aeb2b7536e4eb915b522b35ca0070c1a7a55b8))
* **coach:** split the player's inbox out of the coach's desk ([8824ac9](https://github.com/sound-barrier/recall/commit/8824ac964402b26a8632983e2985e5b6ce71c1e1))
* **coach:** three Go cleanups, and a spike that settled a fourth ([9725f19](https://github.com/sound-barrier/recall/commit/9725f19a60481322d53eb7ef80cf86dfe7060a44))
* **components:** components render, the layer under them fetches ([7b0615d](https://github.com/sound-barrier/recall/commit/7b0615d25db2d38229ae5444ab795ccf6885c14b))
* **dashboard:** break the widget-registry import cycle ([74c3abe](https://github.com/sound-barrier/recall/commit/74c3abebe48dfd16cedb13ee9f4d8e33880880b4))
* **dashboard:** delete the Phase 1 legacy-attr shim ([0cb6eea](https://github.com/sound-barrier/recall/commit/0cb6eeadffe5fdfb65434e0d4b749d8a73379cc1))
* **db:** extract the fake's kind guards ([8e6f450](https://github.com/sound-barrier/recall/commit/8e6f4503838811f41a1ddf576132ec6103281e7d))
* **db:** give a self-review moment one addressable shape ([5c4cf1f](https://github.com/sound-barrier/recall/commit/5c4cf1fa8b65fc1f88e6596def2c5bd81464425d))
* **matchedit:** share one rule for placing a moment ([356dae3](https://github.com/sound-barrier/recall/commit/356dae33922cc58a6ab56df02217e89b462b5784))
* **matches:** move useMatchClock to the feature that reads it ([26ecfb6](https://github.com/sound-barrier/recall/commit/26ecfb6600ec2917b1cf39b39ee866d6a8f78cdc))
* **matches:** one open-state for the narrow panel ([d687bfb](https://github.com/sound-barrier/recall/commit/d687bfb7c7f66c0b7f830e309f1169fb71dd423e))
* **matches:** one registry for click-to-filter, not two if-chains ([ea8a8a6](https://github.com/sound-barrier/recall/commit/ea8a8a683524a545199553ea7b82265184b2e1f4))
* **pivot:** make an unhandled aggregation a compile error ([a2b00fd](https://github.com/sound-barrier/recall/commit/a2b00fd189c941913d43d9e98c34ad78686e0c63))
* **queries:** un-export invalidateProfiles, now that it has one caller ([aaedff9](https://github.com/sound-barrier/recall/commit/aaedff945b0243fa6b9fbc775b11745a581c18d8))
* **reviews:** take the index below the file ceiling, in three cuts ([25d4663](https://github.com/sound-barrier/recall/commit/25d46638e63ff7784834405061995384e23d0e2a))
* **settings:** every section reads the stores it renders ([f5a0c50](https://github.com/sound-barrier/recall/commit/f5a0c507a0a3840ec43a4c068c8274bb5f01c696))
* **settings:** one probe chip instead of three ([e7ccb1b](https://github.com/sound-barrier/recall/commit/e7ccb1b31d5b24a004704babcd15261a40c13dc3))
* **stores:** finish untangling the module graph ([5e88233](https://github.com/sound-barrier/recall/commit/5e8823302d505eaa3e89c20dae9a66521100db39))
* **stores:** point the shell and the cache the same way ([17224b8](https://github.com/sound-barrier/recall/commit/17224b8ea5218470a583b954b132192167b7e673))


### Documentation

* catalogue the post-restructure debt ([6f61a4f](https://github.com/sound-barrier/recall/commit/6f61a4f2c191ae751ccfe99ee5978b186f91d851))
* close seven ledger sections, re-argue the three that remain ([92cefd4](https://github.com/sound-barrier/recall/commit/92cefd4858c6d3d55a983d7fca5d926fc06684a1))
* close the last three ledger sections ([fa72d58](https://github.com/sound-barrier/recall/commit/fa72d5885dd1b0a8f03827744284d21e54384a9e))
* coaching from a replay code ([ba94a9c](https://github.com/sound-barrier/recall/commit/ba94a9ceae388472c9a7cc3de7f18af3548c0f3a))
* **pkg:** fix three citations that outlived what they pointed at ([bf4aa7d](https://github.com/sound-barrier/recall/commit/bf4aa7d8408cdea8defe9fcbf4d86230170fa25c))
* **reviews:** rewrite the coached flow the manual was lying about ([2f9a311](https://github.com/sound-barrier/recall/commit/2f9a3113388ae27d3640893a503935745ed734e3))
* **reviews:** teams, the dossier, and the visible second session ([ee2e3a3](https://github.com/sound-barrier/recall/commit/ee2e3a34d8fe03a4935d6979d522e5e73adf34c5))
* split the standards by language, three ways ([562bec7](https://github.com/sound-barrier/recall/commit/562bec7ddfec990e97fadf9c18c7b22f3cdc03dd))
* stop telling people to run a build system we deleted ([933ec3a](https://github.com/sound-barrier/recall/commit/933ec3aed58ce8d6334d0993300efe84134405d5))


### Build & Packaging

* **bundle:** ratchet the budgets for the coaching S-campaign ([13381bc](https://github.com/sound-barrier/recall/commit/13381bc24f6a4b444b41d1c4a52c6a2c6c66e7ac))
* **ci:** bump the JS bundle budgets for the extracted boundaries ([2d5258f](https://github.com/sound-barrier/recall/commit/2d5258fb5dc8df1394b3dbe22ae965ffda6ef106))
* **deps-dev:** Bump the npm-deps group in /frontend with 2 updates ([e6413c5](https://github.com/sound-barrier/recall/commit/e6413c5ce50c77eb0f5739b397451630dd9e4de7))
* **deps-dev:** Bump vue-tsc in /frontend in the npm-deps group ([c02cd8d](https://github.com/sound-barrier/recall/commit/c02cd8d9c2352e50908b7c5029c9463252a06f92))
* **deps:** Bump the actions group with 5 updates ([e5de88d](https://github.com/sound-barrier/recall/commit/e5de88d8ca94407c6072bbc147048018cf775e58))
* **deps:** let majors arrive, in their own PR ([af3fa04](https://github.com/sound-barrier/recall/commit/af3fa04d723f7097ed5829341ea8462bad3879e3))
* **deps:** take the safe half of the actions group bump ([7906d19](https://github.com/sound-barrier/recall/commit/7906d19fa251ca906caa29c6ea9ff60020b0086a))
* **lint:** close the gap between "task lint green" and CI green ([c0bd2f2](https://github.com/sound-barrier/recall/commit/c0bd2f2011e2a624633f25c1f60e92c3138f1fa9))
* **lint:** gate export_test.go against dead re-exports ([af38959](https://github.com/sound-barrier/recall/commit/af38959a86290c9b7d8983d70cea6bf040998edc))
* **lint:** gate the interrupted import block locally ([3870716](https://github.com/sound-barrier/recall/commit/387071688256864e3b30f1947dd7df6fa4a58624))
* **lint:** gate the module graph and duplication ([5f059a0](https://github.com/sound-barrier/recall/commit/5f059a036e4a82101c6b1550dfe0e82889d98622))
* **lint:** re-baseline the duplication ratchet, and say why it moved ([fb1c5eb](https://github.com/sound-barrier/recall/commit/fb1c5eb5c998e9742f499d8449102fcbd8306341))
* **lint:** stop a default arm from satisfying exhaustive ([0d5c025](https://github.com/sound-barrier/recall/commit/0d5c025b74e7ba627123a37dcaddb03ec7a10a89))
* track the rules files instead of hiding them ([520fe89](https://github.com/sound-barrier/recall/commit/520fe89ad8e4330a2c2a6a1c233eefa23126b915))


### CI

* gate the standards files against the repo they describe ([ae37236](https://github.com/sound-barrier/recall/commit/ae372364f5d90b7aaeb796c97997e422f9bed748))
* run the two new gates in the lint job ([010a2d6](https://github.com/sound-barrier/recall/commit/010a2d692d57e1b0aa254ddc1d50706833f39560))


### Tests

* **app:** pin the cheatsheet to the bindings it describes ([90bb3ad](https://github.com/sound-barrier/recall/commit/90bb3ad5a1fc70bca262a67370b4811bc82f0c66))
* **coach:** follow the export reason to 'this review' ([0c7afd4](https://github.com/sound-barrier/recall/commit/0c7afd45ad6606a3433ff6a8fab6b16679166a14))
* **db:** make the Fake ask for the focus vocabulary, not copy it ([9d4d2c3](https://github.com/sound-barrier/recall/commit/9d4d2c30b955ff60c7900afdbc4e58d934ba2d43))
* **e2e:** retire the audit's capture rig ([88bd73e](https://github.com/sound-barrier/recall/commit/88bd73e5443fe12ea179fde1be51ede4e6d410a0))
* **notes:** gate the note search on a hydrated editor ([6316e75](https://github.com/sound-barrier/recall/commit/6316e753eeeb8cc41524f23b6fa8669cee2ca93d))

## [0.31.0](https://github.com/sound-barrier/recall/compare/v0.30.2...v0.31.0) (2026-08-21)


### ⚠ BREAKING CHANGES

* **bundle:** data.json accepts only "recall-export/v1", and its shape is this build's. Bundles written by earlier builds are refused on import rather than misread.
* **db:** received_focus_items replaces coach_name / session_date with return_id. Pre-1.0 the schema is applied verbatim on open, so an existing database is wiped and relaunched.
* **db:** summary_screenshots renames perf_{elim,assists,deaths}_total to eliminations / assists / deaths. Pre-1.0 the schema is applied verbatim on open, so an existing database is wiped and relaunched (CONTRIBUTING.md has the per-platform path). Bundles are NOT affected — v1 through v3 still import, with their E/A/D carried across.
* **reviews:** sending matches to a coach gets its own dialog
* **reviews:** what to work on becomes a list you can act on
* **api:** focus items replace every summary on the wire
* **coach:** carry focus items through every hop that carried a summary
* **db:** "what to work on" becomes focus items
* **reviews:** the note is prose with a toolbar, and it renders everywhere
* **styles:** the paper plate follows the theme
* **matches:** a share with a coach requires a replay code on every match
* **profiles:** the tour's sample profile is a writable sandbox
* **reviews:** give the coach a roster
* **reviews:** record every share — the sent ledger
* **reviews:** restructure the index around starting a review
* **reviews:** review your own matches in the film room, as a saved sitting
* **review:** a player's saved review of their own matches, on disk and on the wire
* **reviews:** a seventh tab, and the film room moves inside it
* **coach:** one notes schema, not two
* **coach:** let a review point at several moments in one match
* **db:** SQLite cannot drop a NOT NULL in place, CREATE TABLE IF NOT EXISTS never alters, and ensureAdditiveColumns is deliberately limited to ADDING nullable columns, so an existing database keeps the old constraint forever. Because UpsertRank writes a parent and its children in one transaction, a rejected NULL would roll back the whole rank row — losing most rank rows on an upgraded install, silently, while the app still looked healthy. ensureNoStaleNotNull therefore refuses to open such a database and says what to do: clear it and Re-parse All. The screenshots are the source of truth, and re-parsing is what populates the new values anyway — a bundle restore would only carry the old zeros forward.
* **coach:** POST /api/v1/imports answers with a discriminated outcome — {kind, imported, skipped, return?} — instead of bare counts, so one affordance can accept either a player's bundle or a coach's notes archive. Per-match writes (annotation, data, pin, play-mode, queue, review, visibility, and the two bulk routes) return 404 for a match key that does not exist, where they previously wrote a sidecar row for it. MatchRecord gained coach_notes.

### Features

* **aggregate:** attach the coach layer to match records ([dbd9211](https://github.com/sound-barrier/recall/commit/dbd921115bfe54c22de8c187ad8435a41ddc7dd5))
* **api:** coaching routes and the import outcome union ([798f5dd](https://github.com/sound-barrier/recall/commit/798f5ddfaafe4c9c7b17d9bd0e7a1e81406171a6))
* **api:** focus items replace every summary on the wire ([e58e6bb](https://github.com/sound-barrier/recall/commit/e58e6bbe0c1a3cd90a6621a1156e50551ef22976))
* **app:** add a command palette on the mod+K chord ([df0688f](https://github.com/sound-barrier/recall/commit/df0688f502e76b027b14e96134075e687974bdb5))
* **app:** announce the Reviews tab to installs that predate it ([5ae597d](https://github.com/sound-barrier/recall/commit/5ae597df6c15dad2e6d4e01547cf82391c86cc8d))
* **app:** coaching session lifecycle and the write gate ([5e66c28](https://github.com/sound-barrier/recall/commit/5e66c280ee8aebcb34e5f6e824dd07cb94c7e0c1))
* **bundle:** player identity, an exported reader, and the received coach layer ([74d5f73](https://github.com/sound-barrier/recall/commit/74d5f730600f1722ae476deaa2ee3d2fedab1fb4))
* capture the rank percentile from the season-4 rank screen ([44a2125](https://github.com/sound-barrier/recall/commit/44a21250ea46a5948e478e9d560087a81c597272))
* **coach:** carry focus items through every hop that carried a summary ([b924f57](https://github.com/sound-barrier/recall/commit/b924f57e4164fd48cc54ff154b52e254a95b1957))
* **coach:** carry the moments home, and say when a file needs a newer build ([f1e8d52](https://github.com/sound-barrier/recall/commit/f1e8d52d53b3f43a6a929ce33cd99ff3fb366efc))
* **coach:** finish the flow fixes the plan listed for phase 4 ([59060bb](https://github.com/sound-barrier/recall/commit/59060bbd79d8829e33d6a41904146f1489aa6fda))
* **coach:** let a review point at several moments in one match ([efc3283](https://github.com/sound-barrier/recall/commit/efc3283531d9ab28ab95a527c8c7ca7ea5e9d683))
* **coach:** make coaching findable, and stop it succeeding in silence ([ac76790](https://github.com/sound-barrier/recall/commit/ac76790da26fda574b5ac1f9b428744d1527a0ba))
* **coach:** preserve imported instants, and fix every CI job ([1d0307c](https://github.com/sound-barrier/recall/commit/1d0307cad49709d1ee27a5fed87f55a1b25c1bc8))
* **coach:** the coaching session domain ([d96700e](https://github.com/sound-barrier/recall/commit/d96700e814f0f75f631b7351db1f116494b9e216))
* **coach:** the cue strip — mark what happened, and when ([a6602da](https://github.com/sound-barrier/recall/commit/a6602da568e4fe9919a43c07a24995bd641972a7))
* **db:** "what to work on" becomes focus items ([2e6d267](https://github.com/sound-barrier/recall/commit/2e6d267a4f5d8ba5cb584b39c0d8a4ac59cd20ee))
* **db:** coach note tables and store surface ([1346192](https://github.com/sound-barrier/recall/commit/134619269e22f0103a9b75b78ac2b0db8380c10c))
* **db:** tell an unread rank movement apart from a real zero ([cc8b1fa](https://github.com/sound-barrier/recall/commit/cc8b1fab7c5ad36698697ae9968df84cfe2b903d))
* **dossier:** ship Play-vs-rank by default, keep its siblings in the gallery ([86aa75a](https://github.com/sound-barrier/recall/commit/86aa75ada5ef117996f97ae1c2ec7ad425abd002))
* **dossier:** three climb insights over one trailing-window kernel ([c4d733f](https://github.com/sound-barrier/recall/commit/c4d733f80a89184dbab187844594117882aa0f69))
* **elo:** answer "where do I stand?" from the player's own screenshots ([10426ba](https://github.com/sound-barrier/recall/commit/10426ba662acea7165464dd9e1b8f3258733664c))
* **fixtures:** give seeded rank cards a population percentile ([2c406f1](https://github.com/sound-barrier/recall/commit/2c406f1e2c63f5e4368d6a9931a97ad2564548d7))
* **frontend:** coaching pure helpers and the paper surface ([f64a09c](https://github.com/sound-barrier/recall/commit/f64a09c918e58b52c9e3c837e1587418a986efa1))
* **frontend:** wire the coaching session through the app ([ce72a4a](https://github.com/sound-barrier/recall/commit/ce72a4a0783872162b0651e1d243578f33a5a9ba))
* **ingest:** tell the user when an older parser read their matches ([6fdb9fd](https://github.com/sound-barrier/recall/commit/6fdb9fd2f3225317af322c70e5e25a0e05dc5570))
* **keyboard:** Ctrl+F opens the palette, because nothing else does ([b71d46f](https://github.com/sound-barrier/recall/commit/b71d46fab8eda110006b0e3144116eda395f9269))
* **matches:** a share with a coach requires a replay code on every match ([edd2f07](https://github.com/sound-barrier/recall/commit/edd2f07361d71c5c2ef12b18c16313151861ecb1))
* **matches:** four front doors for sending matches to a coach ([798ce66](https://github.com/sound-barrier/recall/commit/798ce663a1750569c6678cc81e515361ceadbac9))
* **matches:** keep the session readout up while the session is still on ([2d1d4bb](https://github.com/sound-barrier/recall/commit/2d1d4bb8c83d59755ed2efce7ae7869073e836dd))
* **matches:** let a player mark their own moments ([d91ac98](https://github.com/sound-barrier/recall/commit/d91ac9817fc4b1fbd65b9741cbed530470e18649))
* **matches:** say what to work on while there is still a game left ([833d8e6](https://github.com/sound-barrier/recall/commit/833d8e621e492f63ef409f5e4886f615a8fd33d2))
* **matches:** show a partly-read rank screen, and let the user fill it ([b731f16](https://github.com/sound-barrier/recall/commit/b731f166318bd7af94c4934d569a35d9e743e6e9))
* **matches:** the player's own cue strip, in the journal ([403f384](https://github.com/sound-barrier/recall/commit/403f38438377a07acda72f9c121b0bbf18895720))
* **matches:** the plumbing for sending matches to a coach ([7c67550](https://github.com/sound-barrier/recall/commit/7c6755057227fc82c323502bf8b096c024f2c2b7))
* **narrow:** describe a date range in words, or be told it was not understood ([20fce39](https://github.com/sound-barrier/recall/commit/20fce3942a02863105616d7f104295a85c4e8c95))
* **notes:** a hand-entered match writes its note like every other ([cb7f36e](https://github.com/sound-barrier/recall/commit/cb7f36e07c0de89295e8e018ae2ce5750f4ee946))
* **notes:** the editor's schema is the note grammar, and nothing else ([5ab9f34](https://github.com/sound-barrier/recall/commit/5ab9f349873d9bda0392b90ef790179911040dc8))
* **notes:** the match journal renders the grammar it always stored ([29fe901](https://github.com/sound-barrier/recall/commit/29fe901d3b467e5adb13078ab6d4f25372c814ab))
* **notes:** the review note is a WYSIWYG, with the markdown one click away ([2285800](https://github.com/sound-barrier/recall/commit/22858002441d60ad4bd34cf5d66a610d38ebee10))
* **notes:** the surfaces that read a note stop showing its markers ([d79717a](https://github.com/sound-barrier/recall/commit/d79717a3423a21cdbd8bb27bada10d322eb9fb79))
* **notes:** the TipTap host, and one sheet for note prose ([834e45f](https://github.com/sound-barrier/recall/commit/834e45f7e9b5ebd4016ef18b28e0c3c1b2ad972d))
* **parser:** keep the modifier text the vocabulary cannot explain ([2eb3c6d](https://github.com/sound-barrier/recall/commit/2eb3c6d97196f79da94acf32e605e3050a74d5fe))
* **parser:** log a rank modifier chip the vocabulary cannot place ([d312e19](https://github.com/sound-barrier/recall/commit/d312e19aea6004e21bb95a84ae7c0e462e26aa7f))
* **parser:** recognize the VARIANCE rank modifier ([333135d](https://github.com/sound-barrier/recall/commit/333135d4b8f0ce05198498d280456447936d643e))
* **parser:** stamp a parser generation so staleness is countable ([2f6dd73](https://github.com/sound-barrier/recall/commit/2f6dd7323e529b702c798175c14617ebfe54a881))
* **profiles:** the tour's sample profile is a writable sandbox ([161e2de](https://github.com/sound-barrier/recall/commit/161e2de417a109a2779ebed27c9a85c8967b8751))
* **review:** a player's saved review of their own matches, on disk and on the wire ([c04402f](https://github.com/sound-barrier/recall/commit/c04402f002fbe50e470aa6ea613db57c619dee26))
* **reviews:** a seventh tab, and the film room moves inside it ([59fca5e](https://github.com/sound-barrier/recall/commit/59fca5e8db827a884807baab27aaa505c6be3097))
* **reviews:** close the loop's holes — remove a match, read again, chrome, a landing ([610f4cd](https://github.com/sound-barrier/recall/commit/610f4cd29499b162b7255811cdaf8831a61196d0))
* **reviews:** give the coach a roster ([a5dbed4](https://github.com/sound-barrier/recall/commit/a5dbed42d4ac0e39fb0fe6a834f97d7d82c579cd))
* **reviews:** make starting a review one press from anywhere ([5db6dad](https://github.com/sound-barrier/recall/commit/5db6dad56db4d94afd4de6a134ba4024507c1575))
* **reviews:** record every share — the sent ledger ([c08ef00](https://github.com/sound-barrier/recall/commit/c08ef00b031ebbe1d46d91a68352133d8ee4f08f))
* **reviews:** review your own matches in the film room, as a saved sitting ([75b4374](https://github.com/sound-barrier/recall/commit/75b437416d27b06f80011de6b422c49e90b057f5))
* **reviews:** sending matches to a coach gets its own dialog ([b112855](https://github.com/sound-barrier/recall/commit/b1128554ed2ac0091d57ab759d41bfa3d5cb0395))
* **reviews:** the note is prose with a toolbar, and it renders everywhere ([04c7620](https://github.com/sound-barrier/recall/commit/04c7620565fdecbf3ad2b1c963c4df3c75c0002c))
* **reviews:** what to work on becomes a list you can act on ([7f1e333](https://github.com/sound-barrier/recall/commit/7f1e33319ddf2524ad70f849d3f263352a767ef4))
* **search:** find the words coaching put on a match ([46a47c9](https://github.com/sound-barrier/recall/commit/46a47c9076efa56032dd82202b25c759fe3f38c5))
* surface the rank percentile in the dossier, Elo and Compare ([de6d4ab](https://github.com/sound-barrier/recall/commit/de6d4ab4eea83b3b085b9a3715b57e74d7aeaf07))
* **trends:** band the Ranked-above axis around the player's own readings ([8e03a1c](https://github.com/sound-barrier/recall/commit/8e03a1ce318a2a594f26ecb8f5758e90d37580ee))
* **trends:** chart the percentile, and stop the ladder printing "null%" ([69e39e8](https://github.com/sound-barrier/recall/commit/69e39e805ffe8eae77e981428c449aeef2f493a0))


### Bug Fixes

* a modifier the schema refuses must not cost the rank row ([20a696d](https://github.com/sound-barrier/recall/commit/20a696d9a11ab5c5a720716c2234baa0462251bf))
* **a11y:** a modal's focus ring has to include its note editor ([aaf98f4](https://github.com/sound-barrier/recall/commit/aaf98f4f99b928b8b0719a777252ba728ad31b95))
* **a11y:** name the app chrome's live regions ([3dd056b](https://github.com/sound-barrier/recall/commit/3dd056bb41f5d7b8d13e71639417006c8e923bd9))
* **api:** a share with no handle is a 409, not a 400 ([09f9726](https://github.com/sound-barrier/recall/commit/09f97267524ee4d0497c501cf8c5d0dbb6b716e3))
* **api:** declare the constraints the focus-items route enforces ([4698b93](https://github.com/sound-barrier/recall/commit/4698b93a6e99fbb45368750c97fb8add7cebd713))
* **app:** a missing match key is a 400, and the SSE hub survives its own zero value ([7cf6269](https://github.com/sound-barrier/recall/commit/7cf62696aa00cc38c112875dad3d0e3d5b270f13))
* **ci:** close a fail-open in the size gate and tighten its metric ([3ce095e](https://github.com/sound-barrier/recall/commit/3ce095e956cd8f6e24e2b36cf06bb548121f54f6))
* **ci:** point the dead-code allowance at the carved package ([4d40f88](https://github.com/sound-barrier/recall/commit/4d40f8814e15d08c2b34f23c261171bf6c2544b1))
* **ci:** un-export a type nothing imports, bump the total-JS budget ([c5b9908](https://github.com/sound-barrier/recall/commit/c5b9908aa9ee9b70fd876c7a55af36182b33bc4c))
* close eight defects the Phase 1 adversarial review confirmed ([dd287cc](https://github.com/sound-barrier/recall/commit/dd287ccb3b8e2076b8016639136be4bc173507a9))
* close eight defects the Phase 2 adversarial review confirmed ([8c00230](https://github.com/sound-barrier/recall/commit/8c00230d9a51df6a9edb87c4404729e02ee863bb))
* close what the Phase 3 adversarial review confirmed ([9a8383f](https://github.com/sound-barrier/recall/commit/9a8383f5c3823fd7755ffffa6dd7d04f4e0dc0b4))
* close what the Phase 4 adversarial review confirmed ([97d9567](https://github.com/sound-barrier/recall/commit/97d9567f06b679906fc71fe0056baec4dbf7db6d))
* **coach:** a cancelled save dialog is not an export ([45a7d53](https://github.com/sound-barrier/recall/commit/45a7d535b04eb86884fe374c313565cd3584cfdb))
* **coach:** block the summary too, and stop the clock leaking into copies ([c04c51f](https://github.com/sound-barrier/recall/commit/c04c51fedcb6dbb0d1238477c84a72e76afe9459))
* **coach:** close the identity loop and stop losing the coach's words ([4283514](https://github.com/sound-barrier/recall/commit/4283514f1a8aec39d0926709d48ab9ee74e730e1))
* **coach:** close what the Phase 1 adversarial review confirmed ([587f373](https://github.com/sound-barrier/recall/commit/587f373da3b2ae434cc7f3aae2923f4c9815c3ee))
* **coach:** close what the Phase 2 adversarial review confirmed ([2e98277](https://github.com/sound-barrier/recall/commit/2e98277b020124a67ed24c97d59b3b5fe325eafd))
* **coach:** close what the phase-4 adversarial review found ([e9d613e](https://github.com/sound-barrier/recall/commit/e9d613ea0487455c9d6ebc7c26988b33801b1648))
* **coach:** make one grammar of two markdown renderers ([3c00cf8](https://github.com/sound-barrier/recall/commit/3c00cf8181368731b8d5ac1cc980b590f244a720))
* **db:** a match rename moves the whole match, not just its screenshots ([05b3249](https://github.com/sound-barrier/recall/commit/05b324989dbcb7d85fa8f39b2a57294ebce2b93c))
* **db:** a screenshot is identified by its folder AND its name ([15af523](https://github.com/sound-barrier/recall/commit/15af523cfd47cbf0f4e8a4eaf54513ee7a5782be))
* **db:** close four vocabularies that shipped without a CHECK ([41784f5](https://github.com/sound-barrier/recall/commit/41784f5a24c757d26b7541be8bf7fb144a4acba7))
* **db:** correcting a match's wall clock moves its instant too ([65f31ea](https://github.com/sound-barrier/recall/commit/65f31eaf5fecac7d5bed9932acd04be20ab3d698))
* **db:** give the dedup registry a lifecycle, and declare duplicate_of ([f67f791](https://github.com/sound-barrier/recall/commit/f67f791ef80cd88f19010b27862f8498ba2073c1))
* **db:** give the player's E/A/D one home, under one name ([b8be6f0](https://github.com/sound-barrier/recall/commit/b8be6f062fb207d36385caecde9d814a432fdcfb))
* **db:** keep the match_key registry accessor out of the public surface ([ebf5ff8](https://github.com/sound-barrier/recall/commit/ebf5ff81d07a63f61771bc394dd63d26483c80e6))
* **db:** key the roster in both directions, so position is an order ([aad4531](https://github.com/sound-barrier/recall/commit/aad4531c12fe29ca169d0e66f6733aadffa06d82))
* **db:** refuse to guess which player a shared handle means ([4bf383b](https://github.com/sound-barrier/recall/commit/4bf383bdffff5ad66224e6f64dcd1718ca374ff7))
* **db:** stop discarding rank rows a trend modifier lands on ([8f4c1cd](https://github.com/sound-barrier/recall/commit/8f4c1cd0fbfcdf762c0246ee11f0f8c77302aa2f))
* **db:** tie a coach's focus items to the return that carried them ([d9a2735](https://github.com/sound-barrier/recall/commit/d9a273547877d4370dfd3286a3f017084cb151f8))
* **desktop:** answer a failed startup instead of segfaulting on it ([d3dba41](https://github.com/sound-barrier/recall/commit/d3dba413406c9b5c6af7bc0b39e58f1bc8096715))
* **dossier:** say what the net-rank total was built from ([9526947](https://github.com/sound-barrier/recall/commit/952694798b49e62b689772bdeba4b8bc2e015586))
* **e2e:** clear the disposable e2e database before each run ([b5ff18c](https://github.com/sound-barrier/recall/commit/b5ff18c16138984f56d6a018acba46a2dfbcf685))
* **e2e:** stamp the current layout version when seeding a dossier ([7d93214](https://github.com/sound-barrier/recall/commit/7d932147acb87aeee1a99e2141631ae9ed9b1692))
* **fixtures:** fit the seed percentile to the season-4 survey ([9c03c27](https://github.com/sound-barrier/recall/commit/9c03c27462fdad84bf8df1ebf60e59cf78a74662))
* four pre-existing bugs the carve made visible ([0018be2](https://github.com/sound-barrier/recall/commit/0018be27021ad4af599592bf72a416a2fab1ca4e))
* **matches:** close what the adversarial review of the frontend found ([ae429da](https://github.com/sound-barrier/recall/commit/ae429da002e6ea2fa5c40b3fd90e198d6af3360a))
* **matches:** declare the row menu's clamp before the watcher that reads it ([d415594](https://github.com/sound-barrier/recall/commit/d415594ab54a4469d65395126ebd44fe4b4cbc16))
* **matches:** float the bulk bar — ticking a row must not move the rows ([9803ddd](https://github.com/sound-barrier/recall/commit/9803ddd54dac4bc0202225272fe9b0ad9970a0dc))
* **matches:** show the rank movement's real sign, and keep a true zero ([83c7d52](https://github.com/sound-barrier/recall/commit/83c7d5235d65ee2973e9fe79d93517970c0d5f3b))
* **matches:** stop one stat edit from destroying a hand-entered match ([7f4f0e5](https://github.com/sound-barrier/recall/commit/7f4f0e5bc7b79e335f4461f21a371b86282f58b5))
* **matches:** the export dialog fits the window, and scrolls ([509e92a](https://github.com/sound-barrier/recall/commit/509e92abc2e112396a26a305ed189fe27181004e))
* **matches:** underline what looks wrong instead of rewriting it ([203a241](https://github.com/sound-barrier/recall/commit/203a241eca24e3f36b8c846372be2ec11ec5c00a))
* **moments:** close the thirteen holes the phase-3 review found ([bef2210](https://github.com/sound-barrier/recall/commit/bef2210a1ecd7c60d325c534b6450660ce095a50))
* **notes:** the toolbar's chips ask for a radius that exists ([f425e0e](https://github.com/sound-barrier/recall/commit/f425e0e0684f435ac5124dedd673aac041ae9179))
* **parser:** detect the placement rank screen ([807742a](https://github.com/sound-barrier/recall/commit/807742a48e2d724fbf43161baea56bbbd2195c3c))
* **parser:** read rank screens occluded by a hero model ([52f97ad](https://github.com/sound-barrier/recall/commit/52f97ad922eb3df592cecd778ce9c45f1660d2f5))
* **parser:** read the rank movement as signed, so a loss reads negative ([f2b57d3](https://github.com/sound-barrier/recall/commit/f2b57d3b088f5979d8b11b2c3d379efc59e80dbb))
* **parser:** stop reporting the endorsement toast as an unknown modifier ([f79a171](https://github.com/sound-barrier/recall/commit/f79a17120b7e2b35aac4aac3ac2a501679025f03))
* **review:** close what the Phase 2 review found in the sitting's persistence ([5e81c6a](https://github.com/sound-barrier/recall/commit/5e81c6a98959978f32aa2e8fd3b59675be6729e4))
* **reviews:** close what the adversarial re-review found ([2ff7fe8](https://github.com/sound-barrier/recall/commit/2ff7fe83c9d374e25d4a976021cb88150df09026))
* **reviews:** close what the adversarial reads of phases 3 and 4 found ([0c87ac1](https://github.com/sound-barrier/recall/commit/0c87ac17fc61472bbda99232f71656d1ed01ad3a))
* **reviews:** close what the Phase 1 review found in the room-in-tab ([a7c41db](https://github.com/sound-barrier/recall/commit/a7c41dbfd70513e13183de92b7b73b9a3b1325f5))
* **reviews:** close what the Phase 3 review found in the sitting's room ([1cb8ce2](https://github.com/sound-barrier/recall/commit/1cb8ce2a230de63ae844761539a0405e4e7c9e4f))
* **reviews:** drop the exports nothing reads ([1877ccf](https://github.com/sound-barrier/recall/commit/1877ccf7007b9fbee9d83227c752c0d539d06690))
* **reviews:** give the band the paper card's head, and re-record the snapshot ([45e6211](https://github.com/sound-barrier/recall/commit/45e62111b82596eaf3ac4d626ee1810fbc175396))
* **reviews:** make the shelf card and the journal block first-class ([df6980a](https://github.com/sound-barrier/recall/commit/df6980a26c18113cf45709c32e9f034b79aed6bb))
* **reviews:** restructure the index around starting a review ([40dc460](https://github.com/sound-barrier/recall/commit/40dc46039ac7c1f4779e99a1bfd28e605762306c))
* **reviews:** speak in the player's voice everywhere in a sitting ([0edcee8](https://github.com/sound-barrier/recall/commit/0edcee89cafc1421245c5e55bfa16ed15895338a))
* **seed:** stop the tour claiming its own matches need re-parsing ([573951c](https://github.com/sound-barrier/recall/commit/573951cae4fc2a6855916ff70e6e24dd231d3b8b))
* **styles:** close what the dark-paper review found ([086fcd7](https://github.com/sound-barrier/recall/commit/086fcd70975cf8879bf57370ede569e55ecf579c))
* **styles:** the paper plate follows the theme ([397b1ef](https://github.com/sound-barrier/recall/commit/397b1ef4450c09b4a1a6a397905c970f191d9eb0))
* the review's UI findings — a default nobody got, two wrong numbers ([06e4b80](https://github.com/sound-barrier/recall/commit/06e4b808a59b603e66507b96d3b3064738c7d4db))


### Refactors

* **app:** carve the backup engine into pkg/snapshot ([6ba502f](https://github.com/sound-barrier/recall/commit/6ba502f3f65b9de80972054bdd54b7a8a717b89d))
* **app:** carve the dev-corpus seeder into pkg/seed ([1368565](https://github.com/sound-barrier/recall/commit/1368565de59d7533bf0a6f69a97145cb312dea35))
* **app:** carve the per-match writes into pkg/matchedit ([0dff498](https://github.com/sound-barrier/recall/commit/0dff4989a8b2ce11265d3a4b4370f5b22aeb00e0))
* **app:** carve the release check into pkg/release ([b9d279d](https://github.com/sound-barrier/recall/commit/b9d279db63696276c8b2a6c97eb1e81a37047f52))
* **app:** carve the screenshot file surface into pkg/screenshot ([933893a](https://github.com/sound-barrier/recall/commit/933893a9a032ebfff3518aaf23bb3ab946d1334f))
* **app:** carve the SSE fan-out into pkg/sse ([454095f](https://github.com/sound-barrier/recall/commit/454095f762a65159c45c0c9ed26b32ca3cb221ab))
* **bundle:** one data.json schema, not a ladder of four ([79cd4ed](https://github.com/sound-barrier/recall/commit/79cd4edbaa0b55a645769688168f5379a0dd2b13))
* **coach:** finish scrubbing the premise the schema collapse killed ([463ad51](https://github.com/sound-barrier/recall/commit/463ad511a8b539dc3d7fc27f69ccb124ba201fe5))
* **coach:** one notes schema, not two ([187cb49](https://github.com/sound-barrier/recall/commit/187cb493fb048e94f8a577963de8926addf999ec))
* **css:** one capped-dialog shape instead of two copies of it ([6ef48fb](https://github.com/sound-barrier/recall/commit/6ef48fbdfbd93573c7f9b655b88c8aa5ef60e069))
* **frontend:** mirror components in composables, and dissolve the shared drawers ([9b1de3d](https://github.com/sound-barrier/recall/commit/9b1de3d83e1c77ed8e541a90ee04a1881018a021))
* **frontend:** split the coach, list and settings folders, and give parse and database their own stores ([ff61628](https://github.com/sound-barrier/recall/commit/ff616285c1d124a339c7e20e8b748258234ddcac))
* **match:** delete the unreachable month/week/day grouping tree ([2b84cf9](https://github.com/sound-barrier/recall/commit/2b84cf9c0d44c23f86af36d0ce9e2f613da3bcf8))
* **match:** group the helper layer into sub-domain folders ([e1d8e55](https://github.com/sound-barrier/recall/commit/e1d8e5518d2ec949764883105cf5d326f672bfb5))
* **notes:** split the note grammar's parser from its HTML emitter ([44ff6e1](https://github.com/sound-barrier/recall/commit/44ff6e11c6330bbfad3491d14d08739b429ae777))
* **parser:** extract the non-modifier validation ([2078e5c](https://github.com/sound-barrier/recall/commit/2078e5c62438da882119b18970878d98040f7c08))
* **parser:** split the rank reader, and carve out the Tesseract exec ([713f4fa](https://github.com/sound-barrier/recall/commit/713f4fa30c7166277e90a4781c1ee447eef50837))
* take MatchesView to a shell, and answer the widget-taxonomy question ([8d6a5ec](https://github.com/sound-barrier/recall/commit/8d6a5ec9ac5abce936e4bb394fa38eacf4968e7c))


### Documentation

* **coach:** the banner is app-wide, and a sheet can be discarded ([c9d698c](https://github.com/sound-barrier/recall/commit/c9d698c9a2992f2e303483519bf6707d81e4c8c4))
* cover the three Phase 1 surfaces the chapters had missed ([4e6a0ba](https://github.com/sound-barrier/recall/commit/4e6a0ba76215593d1d5e18db9b5bd8747519da82))
* **debt:** record what stays in pkg/app and why ([2d6e564](https://github.com/sound-barrier/recall/commit/2d6e56454ace12a46e030e5f9974525a155c3b02))
* explain the climb numbers, and what a blank one means ([3c26ca4](https://github.com/sound-barrier/recall/commit/3c26ca4a3a11b1158511973a5c9932b05f5e476f))
* **notes:** record what the editor costs and what holds it still ([5aa1aa3](https://github.com/sound-barrier/recall/commit/5aa1aa3ad00c79967ed89994af891022a3ca6ff4))
* record the coaching package and the frontend concepts it adds ([7191576](https://github.com/sound-barrier/recall/commit/71915766fc11b77640c767659037a6cfe470ef9d))
* **reviews:** describe the list, not the paragraph ([5d288f3](https://github.com/sound-barrier/recall/commit/5d288f34745d27b1bec7883605900b24f6e262a4))
* **reviews:** sweep the vocabulary the tab actually wears ([a02359d](https://github.com/sound-barrier/recall/commit/a02359dd0048b06f083bf0490a7804edabe350dd))
* **reviews:** the Coaching chapter becomes Reviews, and opens with reviewing yourself ([e53eb3f](https://github.com/sound-barrier/recall/commit/e53eb3f708710ff9a0f1b52db35031326192b9e0))
* state what earns a generation bump, and what earns a child table ([dae4902](https://github.com/sound-barrier/recall/commit/dae4902cc1409a08323101540bd0c7e3585a0ee5))


### Build & Packaging

* **ci:** budget every package and directory, and measure real branch coverage ([b178546](https://github.com/sound-barrier/recall/commit/b178546fd25951bd9bf80c5cf9cb119cfbbacc36))
* **deps:** move the Wails trio to v3.0.0-beta.9 ([fd2edd2](https://github.com/sound-barrier/recall/commit/fd2edd26bcdeaea5160d5aff9ecffd333c726a34))
* raise the initial-JS budget for the nudge's eager wiring ([170b9cd](https://github.com/sound-barrier/recall/commit/170b9cd3d276db5d30880fda95af6155c08fbccf))
* **reviews:** lazy-load the what's-new strip; ratchet the budgets ([8d94102](https://github.com/sound-barrier/recall/commit/8d941024e4a80873788dcfd376e5d8caff54e142))


### CI

* force the jsonschema-rs inject, which pipx declined ([ba1c783](https://github.com/sound-barrier/recall/commit/ba1c7837d8b925a6369d0140cba5d47c3289d51f))
* pin jsonschema-rs, the transitive that took every branch red ([29c7537](https://github.com/sound-barrier/recall/commit/29c7537f0f5a8071766892e7cde8fe99fa6e95ba))


### Tests

* **cmd:** guard the sentinel identity table against its own gaps ([122da3d](https://github.com/sound-barrier/recall/commit/122da3de4483bf894deb653f2496161f350a96d6))
* **cmd:** pin every app sentinel before the carve moves one ([235259a](https://github.com/sound-barrier/recall/commit/235259a3f161eeb2d24b1c656f02afb63fe2fb10))
* **coach:** the whole loop, on real bytes, in one test ([1744b4e](https://github.com/sound-barrier/recall/commit/1744b4e270c2f164e8ab55b5270e993cfcc71435))
* **coach:** walk a sitting to a coach and back, reading both archives ([7e4a95d](https://github.com/sound-barrier/recall/commit/7e4a95d97bde706d911f88b9914fe9d0b44d6fdf))
* **e2e:** follow the layout version to 3 in the packing spec ([75571e7](https://github.com/sound-barrier/recall/commit/75571e7ec993ae92e3d24c8d6fb4e1e58573af90))
* **e2e:** pin the coaching session contract, red ([6a485fd](https://github.com/sound-barrier/recall/commit/6a485fd5df3e58ddaa9f9376f4cedc7ea96e11e5))
* **e2e:** regroup the 173 specs into sixteen feature folders ([3e03ac5](https://github.com/sound-barrier/recall/commit/3e03ac57011d556bde7c059b62935cc4eb596e2c))
* **frontend:** the film room's presentational layer ([6188952](https://github.com/sound-barrier/recall/commit/618895268e393f5e0597a979950a516bb5feebe5))
* **matchedit:** pin the disruption-side dedupe and the all-blank list ([e1aa6f6](https://github.com/sound-barrier/recall/commit/e1aa6f677639e7b66be0db671900fff39bf388c6))
* **notes:** a failing spec for a note you can actually see ([e4a6cfe](https://github.com/sound-barrier/recall/commit/e4a6cfe03bce7f187c2babba7b84fa29b62b37c2))
* **notes:** stop hand-rolling an HTML unescape, and a self-replacement ([c8c5f03](https://github.com/sound-barrier/recall/commit/c8c5f03cbf23c0aead78d97ef11a182d7076ee17))
* **notes:** wait for the editor instead of sleeping and hoping ([854112a](https://github.com/sound-barrier/recall/commit/854112ac2004d39e6b55a89ab8f7c645adb8a43c))
* **parser:** add the season-4 fixtures and their goldens ([7c1bf16](https://github.com/sound-barrier/recall/commit/7c1bf16ec213ad5493a708191cd924c5b60ba11c))
* **reviews:** answer the coverage question — measure, then close the gaps ([af84b03](https://github.com/sound-barrier/recall/commit/af84b038038fe76287ef3afbbdc24ae64e9b8642))
* **reviews:** drive the send-to-coach dialog through the real transport ([cbcff00](https://github.com/sound-barrier/recall/commit/cbcff00f8f59bf1013a578add52adfc06b3240e7))
* **stores:** cover the database store's wiring, narrow the parse surface ([ba158ce](https://github.com/sound-barrier/recall/commit/ba158ce81f3d3c3bd13a8b2c5c2a375da8132f3b))

## [0.30.2](https://github.com/sound-barrier/recall/compare/v0.30.1...v0.30.2) (2026-08-16)


### Build & Packaging

* **hooks:** run the pre-push suites sequentially ([5997562](https://github.com/sound-barrier/recall/commit/599756265259705bfd51e5950bb2245fbf40b307))

## [0.30.1](https://github.com/sound-barrier/recall/compare/v0.30.0...v0.30.1) (2026-08-12)


### Features

* **parser:** add Season 4 and the tank hero D.Mon ([6279ab8](https://github.com/sound-barrier/recall/commit/6279ab87c226dc88be5084ddcb398de1b991892f))
* **parser:** add the Emerald tier between Platinum and Diamond ([0444423](https://github.com/sound-barrier/recall/commit/044442313874dbf9396449125fe815bf5b31fce2))


### Bug Fixes

* **matches:** reject a manual tier the ladder cannot place ([5e2a4d1](https://github.com/sound-barrier/recall/commit/5e2a4d19722026d717e025b984b11e00225269e0))


### Refactors

* **elo:** drop the superseded population percentile ([a928122](https://github.com/sound-barrier/recall/commit/a928122f708aacc0ae976735e814073c63c1b056))
* **parser:** make the rank ladder one source of truth ([a6dfb5c](https://github.com/sound-barrier/recall/commit/a6dfb5c3e57d8919107eac40607b31176525cdf6))


### Tests

* **e2e:** re-record the Elo captures for the new ladder ([553f9d3](https://github.com/sound-barrier/recall/commit/553f9d32ae8548d7f002f4a16ada6c47e78b2d41))

## [0.30.0](https://github.com/sound-barrier/recall/compare/v0.29.0...v0.30.0) (2026-08-11)


### ⚠ BREAKING CHANGES

* **api:** the stats entries of GET /api/v1/system/screenshots-folder-candidates/stats now carry `recognized_count` instead of `recognised_count`.
* **api:** the SSE/desktop event `parse-cancelled` is now `parse-canceled`; any external SSE consumer listening for the old name must update.
* **frontend:** the desktop frontend now talks to the backend exclusively over HTTP served by the asset-server middleware; the Call.ByName RPC transport for API methods is removed. Native dialogs and events still use the Wails runtime.
* **matches:** the persisted table-sort stack drops stored 'edited'/'manual' levels (the whole stack falls back to the default date-descending key on first load) and stored widths for the removed columns are ignored.

### Features

* **api:** describe the event payloads in the OpenAPI spec ([19bbadd](https://github.com/sound-barrier/recall/commit/19bbadde77adce2a88d769a98dc9c0855aab1e58))
* **dossier:** add form/recovery metrics and winrate-judged buckets ([5ccb5d2](https://github.com/sound-barrier/recall/commit/5ccb5d235b5072786a946e5d6a5d56de7ad5ddb6))
* **dossier:** climb-focused install defaults + layout re-seed ([115f15f](https://github.com/sound-barrier/recall/commit/115f15f705872fc7ee33aa538d94c29224ceebc7))
* **dossier:** climb-form widget family + winrate-judged buckets ([af84bd5](https://github.com/sound-barrier/recall/commit/af84bd5517e4c7b5e5a5dff2f1a22f9f799abb83))
* **frontend:** add the @tanstack/vue-query client + plugin ([1918b4c](https://github.com/sound-barrier/recall/commit/1918b4c54338918f26deb3e234abd605a27bdd54))
* **frontend:** unify the api transport on fetch via the generated SDK ([c807362](https://github.com/sound-barrier/recall/commit/c807362c5e5116c2fe26b44c4fccbeda4491c1bc))
* **masthead:** state the win rate under the W/L/D tally ([928d744](https://github.com/sound-barrier/recall/commit/928d7441146379627b5c1812db4661be350e8b03))
* **server:** serve the REST API through the Wails asset server ([8801f91](https://github.com/sound-barrier/recall/commit/8801f91a6b48048936429393c3f4b32f876d7472))
* **styles:** give the unproven verdict a type token ([aa1c82f](https://github.com/sound-barrier/recall/commit/aa1c82faee26bce083365a67c92a29d47a50bd0b))


### Bug Fixes

* **app:** reject non-200 release responses in the update check ([1b3b36f](https://github.com/sound-barrier/recall/commit/1b3b36fb533deeb7bba183d043263a89f459816f))
* **bundle:** carry pinned matches through export and import ([de01caa](https://github.com/sound-barrier/recall/commit/de01caaf91f6823a4d45643146d321badbf443f8))
* **ci:** fail readably when the bundle gate cannot measure the entry graph ([e9c0da6](https://github.com/sound-barrier/recall/commit/e9c0da65a98b6b651a27a25c54373ecbf4969d71))
* **ci:** measure the whole entry graph in the bundle-size gate ([88b5e98](https://github.com/sound-barrier/recall/commit/88b5e9820aff400d0012380c81d562d351c43651))
* **dossier:** carry the raw win tally on BucketEntry ([e951d9c](https://github.com/sound-barrier/recall/commit/e951d9c726c79ffba78cfd790cf1a7133664ddfa))
* **dossier:** clamp trailing-window cutoffs at month ends ([5ca0cbb](https://github.com/sound-barrier/recall/commit/5ca0cbb2b219dce720a2fcfa36cb64926d6ae22a))
* **dossier:** review findings — tally coherence, tour copy, budget ([aaf7077](https://github.com/sound-barrier/recall/commit/aaf7077216db68273222a4904e93090698fe924f))
* **dossier:** UX-review polish — role labels and sample vocabulary ([d6c55e2](https://github.com/sound-barrier/recall/commit/d6c55e20ae19673ce01e4e557f7c249956edee9d))
* **e2e:** normalize weekday labels glued to the preceding cell ([0467f67](https://github.com/sound-barrier/recall/commit/0467f67412a43c1454d010f013beb0594e704069))
* **frontend:** adversarial-review findings on the query migration ([af38dbd](https://github.com/sound-barrier/recall/commit/af38dbd3a1c2dfb4f16a42ce97eb31d262c3b864))
* **gamedata:** make the manifest actually be the commit point ([0814a37](https://github.com/sound-barrier/recall/commit/0814a37a65b0ec2292072b8a65802a6af145e4a5))
* **gamedata:** make the manifest the commit point of a data update ([2c4fb35](https://github.com/sound-barrier/recall/commit/2c4fb354c31ca72295b52da90ae9e4d7f60e3bca))
* **matches:** make the pivot cell agree with its own verdict ([216ed7f](https://github.com/sound-barrier/recall/commit/216ed7f466172a6cc2ab7cd479f5a669f14c6f9b))
* **profiles:** carry the review list when a match changes profile ([b7a1823](https://github.com/sound-barrier/recall/commit/b7a18234e55709fc41aca44c0c507a3a65f190d8))
* resolve every confirmed adversarial-review finding ([9ccfd32](https://github.com/sound-barrier/recall/commit/9ccfd32bf437ea555c0166074ec9bf7e46047a8d))
* stop a cleared edit, a spelled-out "off", and a Glob error lying ([6ff9bbc](https://github.com/sound-barrier/recall/commit/6ff9bbccb0b0f6090caf26a6c41e8355236d317d))
* stop losing OCR work silently, and speak the judgment a tint paints ([9c4d8a9](https://github.com/sound-barrier/recall/commit/9c4d8a9cbcf9ab093d828eb7c92e841208859344))
* **styles:** make every var() name a token that exists ([2112367](https://github.com/sound-barrier/recall/commit/21123670eea5b4b35657bbcc5db85213e92ee8f1))


### Refactors

* **api:** rename recognised_count to recognized_count ([fee6bc2](https://github.com/sound-barrier/recall/commit/fee6bc2c1e33898b76d03ff862fac987e0beff83))
* **api:** rename the parse-cancelled event to parse-canceled ([360d9ae](https://github.com/sound-barrier/recall/commit/360d9aeece10c0b7ce03b7ce3eb8431150d8009b))
* bring bundle, correlate, and aggregate under the complexity gate ([d15c93d](https://github.com/sound-barrier/recall/commit/d15c93d74970525ff57e98fe7f1bc5ddfdcc1027))
* bundle the OCR and sidecar parameter clumps into structs ([fcfa81c](https://github.com/sound-barrier/recall/commit/fcfa81ca976d3ac0af468c4de3c022554d674a7c))
* clear the last Go carve-outs; the gate now runs bare ([007538d](https://github.com/sound-barrier/recall/commit/007538dda5b78046f10409a4465837334083e1de))
* **cmd:** split the three flagged pkg/cmd functions ([ffd34c0](https://github.com/sound-barrier/recall/commit/ffd34c0910b1fe145acb946b27ae1ea725240cff))
* **db:** stage-split the store's three flagged read/write paths ([715a8c9](https://github.com/sound-barrier/recall/commit/715a8c957dece5ebb942c520cbba5225f52e87e3))
* **dbtest:** one generic row vocabulary for the five-table Fake ([cd82e0f](https://github.com/sound-barrier/recall/commit/cd82e0fff096da57f429197e46be1cf8f0a1b12e))
* drop the package-prefix stutter from exported Go names ([63305ab](https://github.com/sound-barrier/recall/commit/63305abe8cce99d244c9ab6d2a7744e6fbcf09ab))
* **fixtures:** registry-dispatch chaos, plan/emit match generation ([280ca11](https://github.com/sound-barrier/recall/commit/280ca11ba7d562c448ac219db3eed038e425acb3))
* **frontend:** clear the last 45 complexity carve-outs; the gate runs bare ([2b20826](https://github.com/sound-barrier/recall/commit/2b208266742078c81e48c7b3f4280ff2edd27074))
* **frontend:** drop openapi-typescript and api.gen.d.ts ([6bd19c4](https://github.com/sound-barrier/recall/commit/6bd19c4d634933445d4d81b48a86f65e685a7c9e))
* **frontend:** extract the dossier kernels and clear the helper tail ([964c648](https://github.com/sound-barrier/recall/commit/964c64869662f61e09971a4564680ad79ca84a77))
* **frontend:** matches cluster reads as queries ([67ffa8d](https://github.com/sound-barrier/recall/commit/67ffa8d9516932f7544c6ffce15c8b652d3b0e62))
* **frontend:** move the event stream + parse recovery to useServerEvents ([8f04095](https://github.com/sound-barrier/recall/commit/8f04095493edce8836165b883b1a389158e49cfb))
* **frontend:** one registry for the data table's column axis ([0613556](https://github.com/sound-barrier/recall/commit/06135563948a95631b122b32c0caae8988242679))
* **frontend:** reference-data + profiles as queries ([d23be1b](https://github.com/sound-barrier/recall/commit/d23be1b519e235b3eb79045db2144d034a49e537))
* **frontend:** resolve the QueryClient at call time from a globalThis slot ([f1de02a](https://github.com/sound-barrier/recall/commit/f1de02aa20e0f793f851f9186728eb4b9b7f646f))
* **frontend:** review cleanups — shared profiles derivation + hydrate helper ([4ad1901](https://github.com/sound-barrier/recall/commit/4ad19015b73811a104d2d75f64565f271d93fb08))
* **frontend:** route the binary paths through the SDK; origin-only Wails detection ([af886a2](https://github.com/sound-barrier/recall/commit/af886a2b1a95205e94b6c0d0667ffe71fb524449))
* **frontend:** settings domain as queries ([9c0a954](https://github.com/sound-barrier/recall/commit/9c0a954b4b861ad694a2033b646d27383c336863))
* **frontend:** strip dead store members left by the query migration ([80e3b74](https://github.com/sound-barrier/recall/commit/80e3b74a43a70b6a2202415a6f3b9e5c8c7db6cc))
* **frontend:** system surfaces as queries ([f6c67c2](https://github.com/sound-barrier/recall/commit/f6c67c247128fe72dd4f32929be561d62703357e))
* **frontend:** targeted mutation invalidation ([2c1d9e1](https://github.com/sound-barrier/recall/commit/2c1d9e135ab17dda3b13a060b83298240c9f7ac6))
* **frontend:** the file-size wave — every adjudicated exemption paid ([7201886](https://github.com/sound-barrier/recall/commit/72018869ea1aa43ce31701452bc07b4b48985f71))
* **matches:** rework the data-table columns for scanability ([e6f8b77](https://github.com/sound-barrier/recall/commit/e6f8b77777a73413aab189d645192e5afc1fc652))
* **parser:** stage-split the OCR pipeline under the complexity gate ([9e1951a](https://github.com/sound-barrier/recall/commit/9e1951a95b0d87df4f2635b43b13601c6de0d4ad))
* **styles:** one color language for every win-rate tint ([07d9dad](https://github.com/sound-barrier/recall/commit/07d9dad29e280f096627b292ff7b8b604c24b4c2))


### Documentation

* describe the single-transport client + query layer conventions ([cbaf696](https://github.com/sound-barrier/recall/commit/cbaf69638bc8f0d8a0beea20a30c314d8ddef902))
* fix the stale coverage default and playwright-pin notes ([db572f5](https://github.com/sound-barrier/recall/commit/db572f58ba6a27182036a6c8dbe8b32ca5f7de36))
* fix two accuracy defects in the TS 7.0-readiness entry ([aac1c3b](https://github.com/sound-barrier/recall/commit/aac1c3b552844cab95c73352793f2cc1a60410e1))
* import the stackable working-style standards ([466a246](https://github.com/sound-barrier/recall/commit/466a24601d80cfcccde214d691710d0886959ebb))
* record the campaign's residuals; root-fix the subpixel flake ([aaaa18a](https://github.com/sound-barrier/recall/commit/aaaa18a453fa1a4b91aa41ab2d967b1d6b9f4203))
* record the TS 6→7 readiness audit results ([e5d90e4](https://github.com/sound-barrier/recall/commit/e5d90e485b5d53c1e91d63acf0beefb4c1d5c835))
* replace the TS 7.0-readiness assumption with measured evidence ([1f15a56](https://github.com/sound-barrier/recall/commit/1f15a5683deab4f1896509790ce7485a3ed6e10c))
* **test:** retell cohort B's narrative for the fixed bridge ([170489b](https://github.com/sound-barrier/recall/commit/170489bd7b5243d19a5b07a1799eb3855d144d34))
* write down the two testing ladders ([017af2b](https://github.com/sound-barrier/recall/commit/017af2bcc216d08029939ccbcda875ae02a16453))


### Build & Packaging

* **ci:** raise the total-JS budget for the accessibility markup ([b6a7821](https://github.com/sound-barrier/recall/commit/b6a782110d023b92f19f779785724c5dba3a78fe))
* **frontend:** add @hey-api/openapi-ts pipeline alongside openapi-typescript ([59a1498](https://github.com/sound-barrier/recall/commit/59a1498c36435e83ba01f7d7a37a0e081bdc369e))
* **frontend:** add the e2e + config type-check program ([ef5e303](https://github.com/sound-barrier/recall/commit/ef5e30337cbf140ff015545723b5505a6ada08a4))
* **frontend:** ratchet the Vitest floors to the campaign's gains ([ef869e1](https://github.com/sound-barrier/recall/commit/ef869e1386998ade5b25d8ddc73a733253d87e4c))
* **frontend:** upgrade TypeScript to 6.0 ([2cf1e2e](https://github.com/sound-barrier/recall/commit/2cf1e2ed2e07abb7f308c8c254a40eb9b8f177ec))
* ratchet the Go coverage floor to 77 ([dc61046](https://github.com/sound-barrier/recall/commit/dc610461b707c88e37451c79e82c18e62a6d9e2d))
* **stylelint:** close the ignoreFunctions gap and fix the fallout ([15efd48](https://github.com/sound-barrier/recall/commit/15efd484db572a8f6eeafa65a49b2b4e262dc48a))


### CI

* enforce the Go complexity gate; retire the report-only sweep ([c606773](https://github.com/sound-barrier/recall/commit/c60677342fd211f5b6135d0a796abbfde149e172))
* **lint:** enforce the frontend complexity gate; drop the sweep config ([fc58dee](https://github.com/sound-barrier/recall/commit/fc58dee656465f9629c6fb664a98e043210bdd42))


### Tests

* **app:** finish the Testing Library migration, retire VTU ([e95ec92](https://github.com/sound-barrier/recall/commit/e95ec9274cd7d8468ff0001864dfc24a934e04dd))
* **composables:** move host-mount suites to Testing Library render ([9d32035](https://github.com/sound-barrier/recall/commit/9d32035a1cf429d325dbe7a3627a7e0a1263e807))
* **dashboard:** migrate widget + chrome tests to Testing Library ([fc7b953](https://github.com/sound-barrier/recall/commit/fc7b9536b9c1578f5a6da7879289b199ee2525d0))
* **e2e:** finish the spec sweep for the climb-focused defaults ([1c4be75](https://github.com/sound-barrier/recall/commit/1c4be7514fcc91a378e3563f697a72266fb1e04b))
* **e2e:** query the page the way a user reaches it ([727fdba](https://github.com/sound-barrier/recall/commit/727fdbabbb9083afe2754247eda1be07b42f7078))
* **e2e:** re-record the 21 elo snapshots the spelling sweep missed ([668be0b](https://github.com/sound-barrier/recall/commit/668be0b569c8ef69f9f07888213849c6365bcd0a))
* **e2e:** re-record the matches-view theme snapshot ([a76e679](https://github.com/sound-barrier/recall/commit/a76e6792bd976040c91878015fb744497e920a4e))
* **e2e:** seed demoted widgets in the remaining dossier specs ([64642be](https://github.com/sound-barrier/recall/commit/64642bebafebbda5c630d9dcbc203e9dd664fc68))
* **e2e:** type-check the Playwright tree, fixing 32 latent errors ([041cea5](https://github.com/sound-barrier/recall/commit/041cea5965a6a9d2664ab9d53d03a8ac69536eec))
* **frontend:** assert semantics, not the paint ([48072c7](https://github.com/sound-barrier/recall/commit/48072c7bf2ca765615640d3f2c8d6a6df2f375b4))
* **frontend:** cover the branches, and fix what they exposed ([154e244](https://github.com/sound-barrier/recall/commit/154e24421a1ddff31b02bc00a836129df5aa2bf4))
* **go:** cover the paths that eat data when they break ([4a7edf4](https://github.com/sound-barrier/recall/commit/4a7edf42f1a073a3e23e645d1d39b477d9c3d091))
* **matches:** migrate matches component tests to Testing Library ([7b209d8](https://github.com/sound-barrier/recall/commit/7b209d834d4fd7b21a780daff7dc265a05989180))
* migrate the seven white-box test files to external packages ([ed7b7af](https://github.com/sound-barrier/recall/commit/ed7b7af076e48f1b0e6dc494d99710ca125f8e56))
* **settings:** migrate settings/ingest/unknown/shared suites to TL ([0548993](https://github.com/sound-barrier/recall/commit/0548993bfc9a2814fa89d3d7d35cccd435b33255))
* **unit:** add Testing Library harness + pilot migrations ([751c428](https://github.com/sound-barrier/recall/commit/751c428521109f1c07e6aa35478744532c50b419))

## [0.29.0](https://github.com/sound-barrier/recall/compare/v0.28.0...v0.29.0) (2026-08-09)


### ⚠ BREAKING CHANGES

* **deps:** the app framework moves from the Wails v3 alpha channel to the beta channel (v3.0.0-alpha2.118 -> v3.0.0-beta.3), together with the wails3 CLI and the @wailsio/runtime JS package.

### Features

* **elo:** ceiling as a credible range; intervals follow the dial ([5d27e23](https://github.com/sound-barrier/recall/commit/5d27e232ddc6d0ca8ef9caa85dc8246542bfdf8d))
* **elo:** make the season simulator decay-aware — the one model ([34da1e6](https://github.com/sound-barrier/recall/commit/34da1e6454e1f7359847301fe9bc522c7b4e0c34))
* **elo:** verdict from the simulator, with an Early-read floor ([2728409](https://github.com/sound-barrier/recall/commit/2728409e95d8ff060219419ef572c18f37e4ef2b))


### Bug Fixes

* **app:** harden the reclassification wipe per adversarial review ([1295525](https://github.com/sound-barrier/recall/commit/129552596d6bd9e9de9c88774a06c9fb54427665))
* **db:** wipe stale sibling-type rows when a re-parse reclassifies a file ([8f33b6a](https://github.com/sound-barrier/recall/commit/8f33b6a606b8dc562bd8b5510ecf12189af1b724))
* **deps:** pin nanoid 3.3.17 for CVE-2026-67213 ([1ac6847](https://github.com/sound-barrier/recall/commit/1ac6847e8aa41bf1b4dd2b1c8bf6584483ae2d1e))
* **elo:** bucket the 2026-07 trend chips as streak games ([1b01933](https://github.com/sound-barrier/recall/commit/1b01933a0ac9a3536dc44c922290d198a7d017d7))
* **elo:** copy-coherence round two, from the adversarial diff review ([2cbd026](https://github.com/sound-barrier/recall/commit/2cbd0264c36340086c6594af4b8e0409ed9027f3))
* **elo:** nudges stop forging sample counts; pooled hero n capped ([9417397](https://github.com/sound-barrier/recall/commit/9417397f422b16ab9f2ea3392a5d7167b7c76608))
* **elo:** unify the plateau on the meter's real break-even rate ([2095c0e](https://github.com/sound-barrier/recall/commit/2095c0e37248eacedc0eb0ee057d0310023705bf))
* **parser:** classify rank screens by parse marker, not extracted tier ([41372bf](https://github.com/sound-barrier/recall/commit/41372bf10edef13d8d04c5a4a2e48aa9dc64bda4))
* **parser:** propagate detector-probe OCR errors instead of demoting ([01e077e](https://github.com/sound-barrier/recall/commit/01e077ea7fa807494722a9119a491e43eeda3d04))
* **parser:** recognize the 2026-07 WINNING/LOSING TREND modifier chips ([5702711](https://github.com/sound-barrier/recall/commit/5702711013d1911c58e69575f232cab91f8bf915))
* **parser:** recover the stylized rank division via a PSM-6 re-read ([f50149f](https://github.com/sound-barrier/recall/commit/f50149fbfa06d01a46b8501074c8e1b18907261c))
* **parser:** rename the poisoned Neon Function roster entry to Neon Junction ([b3b284e](https://github.com/sound-barrier/recall/commit/b3b284e8814e37decfae9cb246abbed27d08b4d7))
* **parser:** widen the rank modifier band to 76% for drifted chips ([20b8b2e](https://github.com/sound-barrier/recall/commit/20b8b2e56d655fa5dbff13ac1e94af2ce5af08b3))


### Refactors

* **elo:** one model per card — coherence pass over every stat ([bd2c891](https://github.com/sound-barrier/recall/commit/bd2c89131af7314e66fac303a193606fb90a8622))


### Documentation

* **frontend:** record the real TypeScript version ceiling ([d9c1083](https://github.com/sound-barrier/recall/commit/d9c1083698f34fc782ce5963a7ca855a541870e1))
* record the declined OpenAPI-generator migration ([635a2b2](https://github.com/sound-barrier/recall/commit/635a2b230ee2d4b502aba8f82a742d55ea499331))


### Build & Packaging

* **deps:** Bump the actions group with 4 updates ([8988800](https://github.com/sound-barrier/recall/commit/898880079a8b378745b0655c5f00ddf40edbacec))
* **deps:** Bump the go-deps group with 2 updates ([b7c97cd](https://github.com/sound-barrier/recall/commit/b7c97cd3c22493dd18bacf2dedcb7bfbda173dff))
* **deps:** move the app framework onto the Wails v3 beta channel ([a80ea76](https://github.com/sound-barrier/recall/commit/a80ea763af78ef053997e1f449c5bfb5d830992e))


### Tests

* **e2e:** settle layout before the theme audit's census ([d5ed182](https://github.com/sound-barrier/recall/commit/d5ed182a93f6177c037f8a67539a8756bbeaf8e2))
* **elo:** 30-scenario capture harness, snapshots, and catalog ([2052d4e](https://github.com/sound-barrier/recall/commit/2052d4e19df4870489094877afde831fa243808f))
* **elo:** align the calculator specs and theme snapshots with one-model copy ([02d23c2](https://github.com/sound-barrier/recall/commit/02d23c21edd4f0b817c2b27f1ca7811ddd0b19de))
* **elo:** harden the scenario harness; re-baseline after the review ([db82108](https://github.com/sound-barrier/recall/commit/db821082e6e66e5bf4cb000545cc1ec778cd9d52))
* **parser:** guard the probe fail-fast test against a vacuous pass ([1b9b792](https://github.com/sound-barrier/recall/commit/1b9b792b9308ed2596aadc098eec0bd79c214c6c))
* **testdata:** add 23 new-UI fixtures pinning 2026-07 parser drift ([55383a6](https://github.com/sound-barrier/recall/commit/55383a6162dc9b624c12fa46b030338c889c8aaa))

## [0.28.0](https://github.com/sound-barrier/recall/compare/v0.27.4...v0.28.0) (2026-07-28)


### ⚠ BREAKING CHANGES

* **api:** annotation.leaver (string) becomes annotation.leavers (array of side), and ManualMatchInput.leaver becomes .leavers. The match_annotations.leaver column is dropped in favour of match_annotation_leavers — an existing database keeps the now-dead column and stops reading its tags, so wipe it for a clean slate. ErrManualNeedsHero is gone: a hero-less manual match is valid now.

### Features

* **api:** track leavers and throwers as per-side sets ([db14c05](https://github.com/sound-barrier/recall/commit/db14c051895e2d6bbd7c864a9edf9f543de088ee))

## [0.27.4](https://github.com/sound-barrier/recall/compare/v0.27.3...v0.27.4) (2026-07-28)


### Build & Packaging

* **deps:** lift js-yaml and fast-uri onto their patched releases ([05fa34d](https://github.com/sound-barrier/recall/commit/05fa34d46c685c3c6340b9d304af812051c4f503))
* **deps:** override brace-expansion and minimatch off a DoS advisory ([11f7a24](https://github.com/sound-barrier/recall/commit/11f7a2485e28566ff025d8f91719bc5a865382ad))

## [0.27.3](https://github.com/sound-barrier/recall/compare/v0.27.2...v0.27.3) (2026-07-28)


### Bug Fixes

* **ingest:** count pending screenshots off the parse's own skip set ([7bf5b31](https://github.com/sound-barrier/recall/commit/7bf5b319cdb1c01946aa5a1ebc222c407a0e24f8))


### Documentation

* **talk:** add Claude Code lessons-learned slide deck ([d0f6948](https://github.com/sound-barrier/recall/commit/d0f69481f8c3d3bfb3f1f9133531c5172094905f))


### Tests

* **e2e:** pin the profile list in the theme-audit rig ([95eaa81](https://github.com/sound-barrier/recall/commit/95eaa818fc92edbabd2ce819597375597f41e257))

## [0.27.2](https://github.com/sound-barrier/recall/compare/v0.27.1...v0.27.2) (2026-07-20)


### Bug Fixes

* **ui:** judge win rates on the raw rate, consistently on every surface ([e9e69f6](https://github.com/sound-barrier/recall/commit/e9e69f6176a005a6f44d99c3a7fd9910afcc874c))

## [0.27.1](https://github.com/sound-barrier/recall/compare/v0.27.0...v0.27.1) (2026-07-20)


### Bug Fixes

* **dev:** bind the Vite dev server to loopback IPv4 ([9c246ad](https://github.com/sound-barrier/recall/commit/9c246ad1e20f1af2bb49ea2cb7e74c29a97cf73a))
* **ui:** make every theme correct, not just the audited one ([5eea9a1](https://github.com/sound-barrier/recall/commit/5eea9a10e6ae320b91f2c8648d2d74647ef47456))


### Refactors

* **ui:** adopt the design tokens the app already declared ([42a4e69](https://github.com/sound-barrier/recall/commit/42a4e6961a6cc5bfb523c619925de4cab3eeb6ad))
* **ui:** collapse the eyebrow family to one definition ([b266f2f](https://github.com/sound-barrier/recall/commit/b266f2facfb7732bf6cf11f89c50357dc4bc906d))


### Documentation

* document taplo/sqlfluff/Biome in the linter tables ([edf7da1](https://github.com/sound-barrier/recall/commit/edf7da11faa9f32a79606b0c5a01128e7366b372))


### Build & Packaging

* **deps:** Bump modernc.org/sqlite in the go-deps group ([e11c2ce](https://github.com/sound-barrier/recall/commit/e11c2ce14aa30e33e5a71fbbfc183efde00c1138))
* **deps:** Bump the actions group with 3 updates ([20c60bf](https://github.com/sound-barrier/recall/commit/20c60bffe7a02af31c4b63f5d95643b33b699e8b))
* **deps:** Bump the actions group with 7 updates ([2daa5be](https://github.com/sound-barrier/recall/commit/2daa5bef753cca226f5885d9f6cc7345ee808e1b))
* **deps:** Bump the go-deps group with 3 updates ([12982a5](https://github.com/sound-barrier/recall/commit/12982a5d2587165160be9f3873a1ae99e2df388e))
* **deps:** refresh npm dependencies, holding two deliberate pins ([07235b1](https://github.com/sound-barrier/recall/commit/07235b1888c62ccf654c0152b0313c7e38ff922b))
* **lint:** add taplo, sqlfluff, and Biome for TOML/SQL/JSON ([b54d091](https://github.com/sound-barrier/recall/commit/b54d091b22ae29ed1e76b00eff5c4d09a4778704))


### CI

* **deps:** hold dependency bumps for a cooldown window ([984d670](https://github.com/sound-barrier/recall/commit/984d67022a1b61ed1810032c71de7cbf34c41dd0))


### Tests

* **a11y:** audit every view against every theme, snapshot the system ([fcd424d](https://github.com/sound-barrier/recall/commit/fcd424d14488c7f1864b046e314cd3b0ab407382))
* **e2e:** wait for both preloads, not one, in the hover-thumbnail spec ([90580a4](https://github.com/sound-barrier/recall/commit/90580a48912c962986c635f0dc1788d5f2618932))

## [0.27.0](https://github.com/sound-barrier/recall/compare/v0.26.0...v0.27.0) (2026-07-12)


### ⚠ BREAKING CHANGES

* **db:** column datatypes and timestamp storage format changed with no migration provided. Existing databases must be wiped and re-created (pre-1.0 wipe + relaunch).

### Features

* **db:** make every table STRICT ([929f7f5](https://github.com/sound-barrier/recall/commit/929f7f57a98ca2b8625a2e213da588b0d630b45c))


### Documentation

* **db:** sweep stale CURRENT_TIMESTAMP/DATETIME comments post-STRICT ([675219c](https://github.com/sound-barrier/recall/commit/675219c71bcaf45f8c22c8ad5ddf909d353d7199))


### Tests

* **e2e:** anchor narrow-time-scope fixture to today, not Jan 2026 ([e5a0624](https://github.com/sound-barrier/recall/commit/e5a0624f0b2ebe6b274c7ed63b4eddf5fe679db4))

## [0.26.0](https://github.com/sound-barrier/recall/compare/v0.25.3...v0.26.0) (2026-07-11)


### ⚠ BREAKING CHANGES

* **profiles:** GET /api/v1/profiles gains a required `immutable: string[]` field, and profiles.json gains an additive `immutable` list. Pre-1.0, no migration — existing profiles load as mutable until re-seeded.

### Features

* **compare:** Form mode — window-vs-window comparison with a verdict ([6f40f23](https://github.com/sound-barrier/recall/commit/6f40f230d860c2485ba518f073a435352724a2e3))
* **compare:** season A/B comparison tab ([b6b3291](https://github.com/sound-barrier/recall/commit/b6b3291decaebb709762f22585614b3e4fd6238f))
* **db:** canonical played_at_utc alongside naive match time ([eb7c5fb](https://github.com/sound-barrier/recall/commit/eb7c5fbff46b12933acae911622e653bfed8d061))
* **db:** surface played_at_utc on MatchRecord ([cbb991a](https://github.com/sound-barrier/recall/commit/cbb991a41e7f324d7837aa666ae4bcc6c5cea0f6))
* **dossier:** Hero Pool as a full-width band, role-sorted; buckets ship visible ([7b195c6](https://github.com/sound-barrier/recall/commit/7b195c6742b64b45ea923e97758b11d22d5710ae))
* **dossier:** Hero Pool band — per-mode pools, ranked, scrollable, filter ([1dbdd8c](https://github.com/sound-barrier/recall/commit/1dbdd8c0c3f7d5f5eab50ab9bb4a0d05420d793d))
* **dossier:** Hero pool size KPI counts the derived pool ([e21050e](https://github.com/sound-barrier/recall/commit/e21050e7d45615562a5edc4d8cc684fe029c052a))
* **dossier:** hero-count buckets + hero-pool analysis widgets ([017266e](https://github.com/sound-barrier/recall/commit/017266e1e500cdba18ce21899e446c94e219ec77))
* **dossier:** win-rate colour is a judgment — tight bands, earned ([524c208](https://github.com/sound-barrier/recall/commit/524c2080d06a9858b12f11b7eadab4baba895f18))
* **elo:** consistency + tilt-queue coaching, skill-band layout fix ([e02ca65](https://github.com/sound-barrier/recall/commit/e02ca6571e843c1b78b4c9a52b3d62ceb6e55831))
* **elo:** drop the stat-drivers playbook block ([07759d0](https://github.com/sound-barrier/recall/commit/07759d05b7d3d081f36122a7e6abb390bbc22542))
* **elo:** Elo Calculator tab — plain-language climb projections ([6870bc8](https://github.com/sound-barrier/recall/commit/6870bc80ff2419f28f9302d1f8d8e07a4b9c9fb2))
* **elo:** hero picker rows toggle by click, with select/unselect all ([04bc5ac](https://github.com/sound-barrier/recall/commit/04bc5acccdd5f7e23b060a67fe4a70382e80a63d))
* **elo:** per-hero ±5 win-rate nudge arrows in the picker ([9bc7ca9](https://github.com/sound-barrier/recall/commit/9bc7ca95c1464df9aae4fbe4980680ef3d82feaf))
* **elo:** price the best-vs-worst hero gap in the playbook ([2eef4ae](https://github.com/sound-barrier/recall/commit/2eef4ae343470d5961af96ed385c66fe9b667329))
* **elo:** reorder the page arc + native hero rows + next-moves card ([baab7a8](https://github.com/sound-barrier/recall/commit/baab7a8363f6eb772d232e38182e922a8a5bf730))
* **elo:** season simulator + Kalman skill curve (phase 2) ([29df7de](https://github.com/sound-barrier/recall/commit/29df7de1f911fa9cfc95e672ba1fad6326285eda))
* **elo:** session hygiene, change-point, lift table (phase 3) ([d4f7d71](https://github.com/sound-barrier/recall/commit/d4f7d713a2196cc57ffb0ad06ef5274fb26104b6))
* **elo:** statistics layer — Bayes, measured slope, drivers, streaks ([4119c3a](https://github.com/sound-barrier/recall/commit/4119c3a1737d9eed6e2c3838d2625994d17a7bbd))
* **elo:** verdict and dials share one band, edits priced live ([58aa39c](https://github.com/sound-barrier/recall/commit/58aa39c8aaaa8f6b65ea1ffa89840dec92396b87))
* **fixtures:** realistic ELO rank climb in the tour seed ([35cf46f](https://github.com/sound-barrier/recall/commit/35cf46ff532894cb274092773ab2857e5cbc52db))
* **fixtures:** tour seed plays like a real account climbing slowly ([7df0410](https://github.com/sound-barrier/recall/commit/7df0410f717d12bee390a009ab50778d40a9fbda))
* **fixtures:** vacation breaks, return rust, and tilt spirals in seed ([7a86dc9](https://github.com/sound-barrier/recall/commit/7a86dc961008ffde90dd077eee129f574339f5ad))
* **gamedata:** publish seasons.yaml + surface Season diffs ([f839f77](https://github.com/sound-barrier/recall/commit/f839f776af6fa76ee78a006bb1a15346a4b80a4e))
* **gamedata:** structured season diff in the update-check ([a876aab](https://github.com/sound-barrier/recall/commit/a876aabcdaa36c2d20a9583e7fe44da3d05a9794))
* **matches:** highlight the picked season on the Campaign Log ([e9c7bf6](https://github.com/sound-barrier/recall/commit/e9c7bf6be6ef6650f0e5bd973d6433f9e5e866fe))
* **matches:** optional time inputs on the narrow custom date range ([3f4fdf3](https://github.com/sound-barrier/recall/commit/3f4fdf3672dd92c00b73d40ce255008090337b78))
* **matches:** pickedSeason narrow clause (Model B) ([c4c2569](https://github.com/sound-barrier/recall/commit/c4c2569d600682e91fe79858def7ed71320be14c))
* **matches:** render match times from the canonical UTC instant ([290c441](https://github.com/sound-barrier/recall/commit/290c4410329944e34f38d4b76b247d4e6161db4d))
* **matches:** season assignment helpers, UTC-direct by start time ([deb1354](https://github.com/sound-barrier/recall/commit/deb13546b1ce92729f8240a0975a6817e236f66c))
* **matches:** season selector in the narrow panel + active chip + e2e ([606a9d1](https://github.com/sound-barrier/recall/commit/606a9d1ecde857b4129ddb9652c8583a9634ea3c))
* **matches:** time-of-day bounds in the narrow state, presets, and range writers ([d4cd400](https://github.com/sound-barrier/recall/commit/d4cd4003e2c016cd5f273f9fd62ba36be144fdce))
* **onboarding:** Skip tour seeds the sample profile ([daefe3c](https://github.com/sound-barrier/recall/commit/daefe3c0f6f6c71de11b39e9e55f697dbd2e223f))
* **parser:** embed, load, and validate seasons.yaml ([2a47484](https://github.com/sound-barrier/recall/commit/2a4748426b740cb56f22d971d9ee89481786ff01))
* **profiles:** make the tour's sample profile read-only ([5b3de7a](https://github.com/sound-barrier/recall/commit/5b3de7a29a8fb935f7ffcb033d8d1cbbdb4efc35))
* **system:** serve competitive seasons in reference-data ([8b6b213](https://github.com/sound-barrier/recall/commit/8b6b213d781f98611ff2f2dbe86938b7fdf13e32))
* **ui:** fluid interface scale for 1440p+ displays ([e439236](https://github.com/sound-barrier/recall/commit/e43923689c630999c3ce046b17ffd99735b69c7a))


### Bug Fixes

* **ci:** green govulncheck + playwright — Go 1.26.5, full-dossier pool band ([983fd93](https://github.com/sound-barrier/recall/commit/983fd93b2ed1690cc7abc4515378d64c31f39a98))
* **db:** add played_at_utc to existing DBs via an additive-column guard ([4eb4cc9](https://github.com/sound-barrier/recall/commit/4eb4cc92481a6e702defe0d7ddf57fc5e1ea9bc3))
* **db:** heal legacy NULLs that today's loaders scan as strings ([4fb5f9a](https://github.com/sound-barrier/recall/commit/4fb5f9aa26cd1d09c64d423957509548d52e5dcb))
* **elo:** every receipt honest in every regime ([8a1cb7a](https://github.com/sound-barrier/recall/commit/8a1cb7a8007f4451e662ad42a7b0d19038b27a2e))
* **elo:** nudge arrows step 1 point, capped ±5 from the measured rate ([0d93df9](https://github.com/sound-barrier/recall/commit/0d93df954e9a46cb3bcb48d2ee99c5d5d5c9f6b5))
* **elo:** receipts speak honestly at volume — near even is an answer ([77faba7](https://github.com/sound-barrier/recall/commit/77faba73533de429df846db0d51feda0c85f1437))
* **elo:** self-contained streak-tilt gloss ([c02f488](https://github.com/sound-barrier/recall/commit/c02f488da0e7dd7702ec879963d743424b817177))
* **fixtures:** drop the ineffectual day-weight total assignment ([65a2d56](https://github.com/sound-barrier/recall/commit/65a2d56ac1cfaf1c3663b9a74a3e3478b17f7514))
* **manual-match:** derive match key and date from played_at's local wall clock ([c96a3ff](https://github.com/sound-barrier/recall/commit/c96a3ff3339a8bd30358969a90f8f12349065387))
* **matches:** date filter places matches by matchTime, not bare data.date ([2e4644e](https://github.com/sound-barrier/recall/commit/2e4644e6ff9f1e31e7f4339e4dcd5c94a9170b75))
* **onboarding:** wire the promised "Replay tour" into Settings ([f82e92f](https://github.com/sound-barrier/recall/commit/f82e92fd69090bc17b1dd58fd265507ab2767830))
* **profiles:** let the read-only sample keep small edits, block only imports ([7628058](https://github.com/sound-barrier/recall/commit/7628058255793fcd7ff2c3d86424e534dab38895))
* **profiles:** sanitize profile name before logging ([06fa99f](https://github.com/sound-barrier/recall/commit/06fa99fa109f478ead8c89f71d77dc4bc04c7d7c))
* **shortcuts:** correct inverted j/k scroll in the cheatsheet ([4333e49](https://github.com/sound-barrier/recall/commit/4333e49c8d7d4f0dce01d9f589289f4bf8d88d2d))


### Documentation

* competitive seasons + season-comparison design ([93ffeaf](https://github.com/sound-barrier/recall/commit/93ffeafd45559f16d77d90da9e2a442b2c5462b2))
* fold 2026-07 budget bumps into the history table ([3bc3342](https://github.com/sound-barrier/recall/commit/3bc3342b2068fa42f64b9969816c93fcef099950))
* new pre-push contract, task verify, hybrid CI provisioning ([afed5b7](https://github.com/sound-barrier/recall/commit/afed5b7d507f9cda195dc1f3249c9176046437ae))
* UTC-canonical match-time model ([46dd2d8](https://github.com/sound-barrier/recall/commit/46dd2d88523ffae2846bfaf7c88fea3e3275ec66))


### Build & Packaging

* **dev:** wipe the dev database before task dev boots the app ([6e16bcb](https://github.com/sound-barrier/recall/commit/6e16bcb335533a5ea0902a7b91756eef431e7de5))
* fast-core pre-push + task verify umbrella ([0d174b4](https://github.com/sound-barrier/recall/commit/0d174b4a8eb99a1168b0d7f2abe4f06dd6029017))


### CI

* bump total-JS bundle budget 1380000 -&gt; 1385000 ([6c6dcbf](https://github.com/sound-barrier/recall/commit/6c6dcbf69f96fdca3d42aef62f567becdb950284))
* split test-unit out of lint, hybrid setup-go/node, cancel stale runs ([3938ac8](https://github.com/sound-barrier/recall/commit/3938ac80af4660cfe8adb722d52c47ebfd35dfe2))


### Tests

* **aggregate:** drop the now-inlined strptr helper ([b8c9ebc](https://github.com/sound-barrier/recall/commit/b8c9ebce793deecf1255649d46d1c8d6b1630e4f))
* **app:** de-flake the lazy Elo view mount in tab-nav tests ([79210fa](https://github.com/sound-barrier/recall/commit/79210fae0e30d93a24683128022baa0f8b69c416))
* **applog:** pin Scrub's line-break-only contract ([6dfaf8c](https://github.com/sound-barrier/recall/commit/6dfaf8c31a8c8610b6447723dcced0b10ec94806))
* **app:** serve seasons.yaml in the Apply mock server ([29a94e2](https://github.com/sound-barrier/recall/commit/29a94e24df590ca7b8b6795b6e674ed5eba62c08))
* **app:** settle the lazy Elo view via dynamicImportSettled ([55cfbf9](https://github.com/sound-barrier/recall/commit/55cfbf94075818bccc206e37a26f94ce26c23df0))
* **ci:** allow the UTC time-model zoneinfo skips ([d03968e](https://github.com/sound-barrier/recall/commit/d03968e6011723d6b471d8bbebdf824adabfa36c))
* **dossier:** de-flake the open-queue role-overlap e2e ([b09523e](https://github.com/sound-barrier/recall/commit/b09523e79fd6c36fb4465f308b95644b215ef7d3))
* **e2e:** fix the detail-panel cheatsheet scroll test for the j/k swap ([f9d2389](https://github.com/sound-barrier/recall/commit/f9d238950a7502900aca37a1a40cef834ac36980))
* **e2e:** gate drag-reorder tests on grid hydration ([05acdb4](https://github.com/sound-barrier/recall/commit/05acdb4a20f386ccc74f64f5407d181313b6218c))
* **e2e:** gate reflow-drag tests on grid hydration ([eab24d0](https://github.com/sound-barrier/recall/commit/eab24d0c43248fb98506cbbf0959a953539e7acd))
* **e2e:** give the tour→first-run-modal handoff render room on CI ([abac9c5](https://github.com/sound-barrier/recall/commit/abac9c5e76e41d0e2478f5e92e9b0b2f8171e036))
* one CI retry for e2e + settle lazy imports in teardown ([cb0fa4c](https://github.com/sound-barrier/recall/commit/cb0fa4cade091080afe768a54cf13402f700365f))

## [0.25.3](https://github.com/sound-barrier/recall/compare/v0.25.2...v0.25.3) (2026-07-07)


### Features

* **bundle:** diagnostic zip export for parser triage ([c7b1d17](https://github.com/sound-barrier/recall/commit/c7b1d17ac1eb8c2acd0ce17d4ef707ead5748999))
* **parse:** record failed OCR files in a failed_files ledger ([922f293](https://github.com/sound-barrier/recall/commit/922f293bf6a395eaaae5f2eea8ec5183aeea7d5c))
* **unknown:** failed-files triage section on the Unknown tab ([be43492](https://github.com/sound-barrier/recall/commit/be43492195c5160eb17700c9ff69ee5091a76825))
* **unknown:** one-click diagnostic bundle from the failed-files section ([c824a49](https://github.com/sound-barrier/recall/commit/c824a4933d47e8454de060b51dbc3954f1087fd0))


### Documentation

* failed-file triage + diagnostic bundle ([be184cd](https://github.com/sound-barrier/recall/commit/be184cd0fb188980b65a445da83ac80549434e52))

## [0.25.2](https://github.com/sound-barrier/recall/compare/v0.25.1...v0.25.2) (2026-07-07)


### Features

* auto-run PRAGMA optimize after match-changing parse runs ([a068625](https://github.com/sound-barrier/recall/commit/a068625adcca25d40b8edbdd664191b37ed299f4))
* **backup:** automatic backup scheduler ([8390590](https://github.com/sound-barrier/recall/commit/83905900652ba6dad759cd6fe04da2e06275ffdf))
* **backup:** safety snapshot before Re-parse All ([7bbf45e](https://github.com/sound-barrier/recall/commit/7bbf45e2e334d5c84745df2767eb1101af2a26f8))
* **frontend:** apply previous annotation from the match journal ([ae93c8c](https://github.com/sound-barrier/recall/commit/ae93c8cecfbdd2d6777bfb06127cec5500e53a1b))
* **frontend:** copy match as markdown or one-line summary ([142bfd7](https://github.com/sound-barrier/recall/commit/142bfd7bf4ea72f5c1def214d9feccadbe0fb695))
* **frontend:** onboarding tour skip-ahead pips ([136d8fe](https://github.com/sound-barrier/recall/commit/136d8fe691c64e25e49fec81a380f12358544ad1))
* **frontend:** post-parse session summary toast ([79f36b2](https://github.com/sound-barrier/recall/commit/79f36b2d6b474c54c1431e16f28ef72cc0c8d336))
* **frontend:** tilt-detection nudge ([eb1bcfc](https://github.com/sound-barrier/recall/commit/eb1bcfc740ed2bf6851dc8abf315d911c19abc1d))
* **frontend:** Wilson confidence intervals on winrates ([bd65971](https://github.com/sound-barrier/recall/commit/bd6597132e82870bae524b90fa08de71359fefd2))
* **ingest:** skip byte-identical screenshots via content hashes ([eb1ef0f](https://github.com/sound-barrier/recall/commit/eb1ef0f4a9a1d6df048e84fbd0a48052c026a7a5))
* masthead watching dot with pending-screenshot tally ([984ce97](https://github.com/sound-barrier/recall/commit/984ce974cbc73a8e6cb0674e63acd8eb35a0f85c))
* **parser:** retry transient Tesseract failures ([78e9fd5](https://github.com/sound-barrier/recall/commit/78e9fd530ee701c65c6a135febcf9818ec988b7f))
* pin matches above the date groups ([691d792](https://github.com/sound-barrier/recall/commit/691d7923d106e7d4f4c4c8bcc3326f2474d8b8d1))


### Bug Fixes

* **a11y:** silence empty self-update alerts; calm the bar under reduced motion ([3f13abc](https://github.com/sound-barrier/recall/commit/3f13abc25a8c8d1bb1b80e1f2eef70a86f0d84fa))
* **api:** make the auto-backup interval a total bounded contract ([ad6e9ea](https://github.com/sound-barrier/recall/commit/ad6e9ea83f291896c16b8125baef193b3c6dfdfa))
* **frontend:** AA contrast on the active backup-interval cell ([be2356b](https://github.com/sound-barrier/recall/commit/be2356b299161187b86b0b6529e431b5be2cdde4))
* **frontend:** align breakdown bars and stat columns ([b4f5c8c](https://github.com/sound-barrier/recall/commit/b4f5c8ccf9f4292e5294a425681d2468c33f5870))
* **frontend:** keep dossier drags smooth while reflows settle ([aac1eae](https://github.com/sound-barrier/recall/commit/aac1eaedbffd06f7a40a694c71873745ab6217f4))
* **frontend:** smooth dossier widget drags by ignoring gap crossings ([310428a](https://github.com/sound-barrier/recall/commit/310428aaef233aa404900cb9cbb2cee094572a43))


### Performance

* **gamedata:** reuse one HTTP client per update operation ([965cad9](https://github.com/sound-barrier/recall/commit/965cad9766f52db4d7714fac9348e8180b76b9f2))


### Refactors

* **gamedata:** size flattenRoster from its input ([133de94](https://github.com/sound-barrier/recall/commit/133de94d8b32ae1962930f6ac9a04a2d9870dccc))


### Documentation

* accept the 2026-07 quality-of-life batch ([5f7cb26](https://github.com/sound-barrier/recall/commit/5f7cb26827b0e07b5002f21cac9b8bf22231ea03))
* move the 2026-07 quality-of-life batch to Shipped ([59cdf75](https://github.com/sound-barrier/recall/commit/59cdf7502b742376b39173f38a25af2abced7054))
* move the watcher status indicator to Shipped ([04880cf](https://github.com/sound-barrier/recall/commit/04880cfff6d91b1d0cff54a33f28b1753eda19dc))
* sync FEATURES.md with shipped features ([b4b661c](https://github.com/sound-barrier/recall/commit/b4b661c556ef287d29f68eb6dd2a0ed0166dd093))


### Build & Packaging

* **deps:** bump frontend dependencies for release ([aac65b3](https://github.com/sound-barrier/recall/commit/aac65b3200dccdf5b8f1d72ba308ac08de160b8b))
* **deps:** bump Go dependencies for release ([993e28b](https://github.com/sound-barrier/recall/commit/993e28b17711d07349c00012f15dcf7a16a06041))


### CI

* bump initial-CSS budget 68000 -&gt; 69000 ([f84f324](https://github.com/sound-barrier/recall/commit/f84f3244c3ebd9cc86ae72f4986455aad80c8290))
* bump total bundle budgets for the QoL batch ([d8747b3](https://github.com/sound-barrier/recall/commit/d8747b3e7b0087ba9297bd953318e2df30aadfee))
* bump total-JS bundle budget 1360000 -&gt; 1365000 ([c512912](https://github.com/sound-barrier/recall/commit/c512912b08a04faca9f9b4f1afe3ecd8cf038723))


### Tests

* **frontend:** pin Wails tags forwarding and non-Wails fetch routing ([6cf1734](https://github.com/sound-barrier/recall/commit/6cf173451b374ee017caf49686b5f5c4e00def28))

## [0.25.1](https://github.com/sound-barrier/recall/compare/v0.25.0...v0.25.1) (2026-07-06)


### Features

* flag duplicate captures of the same match for triage ([37df4e4](https://github.com/sound-barrier/recall/commit/37df4e4b98a1c9d6915cf809a5382411150cc0e7))


### Bug Fixes

* **gamedata:** base the game-data update signal on roster content ([b5dd296](https://github.com/sound-barrier/recall/commit/b5dd2969a482f68a1a604ce977102b8708abe2d8))


### Refactors

* **frontend:** extract SelfUpdateCta from AboutModal ([88b3443](https://github.com/sound-barrier/recall/commit/88b3443491fc8a2fdf8347b2e630d16efa91ce44))


### Documentation

* re-evaluate TECHNICAL_DEBT section 3 against source ([827ed1e](https://github.com/sound-barrier/recall/commit/827ed1ef5d4ca067770a52a75dfd96827a7b6bf9))


### Build & Packaging

* **deps:** Bump github.com/wailsapp/wails/v3 in the go-deps group ([1f5a284](https://github.com/sound-barrier/recall/commit/1f5a284d473957cdc1531ac215e13eec7ab4831b))
* **deps:** Bump marocchino/sticky-pull-request-comment ([7c63c28](https://github.com/sound-barrier/recall/commit/7c63c28500c6b2349266e0560061509be3cda76c))


### CI

* publish roster YAMLs only when changed; stamp version.json from the roster commit ([e4779d7](https://github.com/sound-barrier/recall/commit/e4779d78a883906af55c7bd3784acd28a4dbd75c))


### Tests

* **e2e:** assert content-based roster freshness, not "N days old" ([9553640](https://github.com/sound-barrier/recall/commit/95536404cb90bcc6a7b4270c5b148feeaff2914f))

## [0.25.0](https://github.com/sound-barrier/recall/compare/v0.24.0...v0.25.0) (2026-07-05)


### Bug Fixes

* **frontend:** detect Wails by serving origin, not just the UA ([151a758](https://github.com/sound-barrier/recall/commit/151a758b4e1d37a08057951b480e9866ed17fa96))


### Chores

* cut v0.25.0 ([5e81084](https://github.com/sound-barrier/recall/commit/5e810842900e726f839b541a37cb27e195d1cd1b))

## [0.24.0](https://github.com/sound-barrier/recall/compare/v0.23.2...v0.24.0) (2026-07-05)


### Bug Fixes

* **installer:** close running Recall before writing files ([9c135f5](https://github.com/sound-barrier/recall/commit/9c135f5669a1bf41712c0eca87c54f51f92d4018))
* **trends:** gate Reset view and move the window selector ([6601233](https://github.com/sound-barrier/recall/commit/660123361f4f311262ff93a4d02a920cf64fe757))


### Chores

* cut v0.24.0 ([66a80bb](https://github.com/sound-barrier/recall/commit/66a80bb3879d631d39b06a8107ab5b0bf880817e))

## [0.23.2](https://github.com/sound-barrier/recall/compare/v0.23.1...v0.23.2) (2026-07-04)


### Features

* **trends:** add a "Best times to play" heatmap ([cf3b819](https://github.com/sound-barrier/recall/commit/cf3b8191bfad7be7e696704994d32f490dd0815e))
* **trends:** add a "Combat per 10 min" chart ([687c95d](https://github.com/sound-barrier/recall/commit/687c95d7cc1b1a1e4da164bfee7b4108b36564a5))
* **trends:** add a "Win-rate by map" chart ([a498207](https://github.com/sound-barrier/recall/commit/a49820740f79b29fa7a1040015d2a023029cdd6b))
* **trends:** fill the area under the climb charts ([43b8354](https://github.com/sound-barrier/recall/commit/43b83542f9abde3863b441bbcb3570076242a883))
* **trends:** label the zoom-slider handles with the date ([75d7c8e](https://github.com/sound-barrier/recall/commit/75d7c8e46fa0b5315ae25c5753f5bde21eedf5a1))


### Refactors

* **trends:** demote "Modifiers over time" to opt-in ([fb38a0c](https://github.com/sound-barrier/recall/commit/fb38a0c6da40cab061cebd4b5bd02d976a26e432))
* **trends:** keep WinrateCell file-local ([3d65478](https://github.com/sound-barrier/recall/commit/3d65478bdce11bf863da6ad90ae30b26d9e88dbd))

## [0.23.1](https://github.com/sound-barrier/recall/compare/v0.23.0...v0.23.1) (2026-07-04)


### Bug Fixes

* **cmd:** log the Wails Run() failure via applog, not the println builtin ([877106b](https://github.com/sound-barrier/recall/commit/877106be16ec007615dd8288ac1b7278b54d2396))
* **ui:** remove leaked pointerdown listeners on popover unmount ([13fa0a2](https://github.com/sound-barrier/recall/commit/13fa0a29cb6206faaa7ad894cede638d51abb15a))

## [0.23.0](https://github.com/sound-barrier/recall/compare/v0.22.3...v0.23.0) (2026-07-04)


### ⚠ BREAKING CHANGES

* **release:** Linux (.deb/tar.gz) and macOS (.dmg) desktop builds and the self-hosted ghcr.io/<owner>/recall-server container image are no longer built or published. Existing self-hosted / non-Windows users stay on the last release that shipped them.
* **api:** GET /api/v1/matches with a cursor matching no record now returns an empty array instead of restarting pagination at the first page.

### Features

* **app:** carry the user layer in export bundles (recall-export/v2) ([b14986a](https://github.com/sound-barrier/recall/commit/b14986a0bbcf2a10b4d3eaa8eb115336e59b1a82))
* **app:** panic recovery on background goroutines + on-disk log ([aa6e5e0](https://github.com/sound-barrier/recall/commit/aa6e5e0fb7db57c5c5ba855c923e853cefa6290a))
* **dossier:** loss-quality breakdown widget (close / normal / stomp) ([9077ca1](https://github.com/sound-barrier/recall/commit/9077ca1b661a685b5bf0935799427a12caeae5ac))
* **dossier:** sample-size honesty on the winrate breakdowns ([8749356](https://github.com/sound-barrier/recall/commit/87493569c52a381a1f71009b4afcf9760cb7b66c))
* **frontend:** error boundary for uncaught errors + failed chunks ([9066dc2](https://github.com/sound-barrier/recall/commit/9066dc28a69a073af87186db07b453518355b4d4))
* **matches:** session grouping with W/L + span + average rollups ([43c8fc1](https://github.com/sound-barrier/recall/commit/43c8fc16f45e4a5a245a0fee2eb91d1ed6920a0b))
* **settings:** database health surface in Advanced ([76a5ce6](https://github.com/sound-barrier/recall/commit/76a5ce6802095e4ee29672bf19b4233d25515fad))
* **trends:** per-hero rolling win-rate chart ([36bab96](https://github.com/sound-barrier/recall/commit/36bab96e7708b0d8213f938db4f6201e3dbe45d4))
* **update:** add in-app self-update for Windows + Linux ([636a59c](https://github.com/sound-barrier/recall/commit/636a59c6579de108aae3fdea57ea42111f4babeb))
* **update:** scope in-app self-update to Windows only ([6a7858c](https://github.com/sound-barrier/recall/commit/6a7858c9da4b083f29d2b910b468760b9a68b95c))


### Bug Fixes

* **api:** document the real /_screenshot URL shape ([254a013](https://github.com/sound-barrier/recall/commit/254a013c423614c92b54c7ba4d6a83a31af5716a))
* **api:** unknown pagination cursor returns the empty page ([4750969](https://github.com/sound-barrier/recall/commit/4750969cae1ef1c50e9d18564f95c44cba503044))
* **app:** carry review state across a cross-profile match move ([5a0e138](https://github.com/sound-barrier/recall/commit/5a0e1386febe38971ac474fa13d4918c9ea6f035))
* **app:** guarantee SSE terminal-event delivery on a full buffer ([1db46a3](https://github.com/sound-barrier/recall/commit/1db46a3a78daeaafb93f9bb6364a1bd4e8c00109))
* **app:** refuse profile activation while a parse is in flight ([c9c94d0](https://github.com/sound-barrier/recall/commit/c9c94d0875a565b274574cfb00af90b37846ca6a))
* **app:** synchronize all App.settings access behind a lock ([26ee334](https://github.com/sound-barrier/recall/commit/26ee334e74bb564c73c861685d50591c20ce1412))
* **app:** validate update YAML before commit; allowlist the fetch ([b57c5d0](https://github.com/sound-barrier/recall/commit/b57c5d036ebb0c7c90416ba962e5f06fdbca3899))
* **build:** stamp the release version into the macOS app bundle ([f355cf6](https://github.com/sound-barrier/recall/commit/f355cf64d33bad6a9018c521b879d27e4dbd6b16))
* **build:** use the Recall icon, not the default Wails "W" ([a858f7e](https://github.com/sound-barrier/recall/commit/a858f7efe4835101f3b7d07edf04208720240e2d))
* **ci:** make the complexity sweep's exclusion filter actually match ([37fc143](https://github.com/sound-barrier/recall/commit/37fc1437e1be62ed4f7b68ac8434a4466d74c564))
* **ci:** make the release SBOM wait for the Windows installer ([70be8f6](https://github.com/sound-barrier/recall/commit/70be8f6c7f10436c0d4c1d8c08788c22e278b557))
* **ci:** make the trivy gate honor its documented severity filter ([eaf2dcf](https://github.com/sound-barrier/recall/commit/eaf2dcf6c8e7abce47e0c681942ac192a0058979))
* **ci:** pin the schemathesis seed ([7e9d23c](https://github.com/sound-barrier/recall/commit/7e9d23c97436fe98dffa9a370403fa9de0f7255b))
* **db:** enforce the rank-modifier vocabulary on the user override table ([396192d](https://github.com/sound-barrier/recall/commit/396192d24a052f3e83394bb524fe8d76e3ec26c9))
* **db:** purge ambiguous candidates when a match is hard-deleted ([1205aab](https://github.com/sound-barrier/recall/commit/1205aab6d816bb2f719a8a15739dbc4155082980))
* **db:** run Clear inside one transaction ([b8a2d57](https://github.com/sound-barrier/recall/commit/b8a2d57ed2cdedb463bb4f08218fd8ac9060ba87))
* **db:** run LoadAll inside one read transaction ([8629cf2](https://github.com/sound-barrier/recall/commit/8629cf2af6b0b4a1f17b050b9f1b802a03287b03))
* **db:** wrap store load errors with operation context ([c0f2052](https://github.com/sound-barrier/recall/commit/c0f20522ce87e4a4ca0bcd16f74110ff279aef97))
* **frontend:** carry all narrow dimensions through saved presets ([4c857b1](https://github.com/sound-barrier/recall/commit/4c857b164d183d3446a22e5e0de807226b1c330c))
* **frontend:** honor the modal contract in the two settings dialogs ([b153ae2](https://github.com/sound-barrier/recall/commit/b153ae23ad320176ea5c0deaab537dc627a50b1a))
* **frontend:** keep ? reachable while a modal is up ([d7e4cdc](https://github.com/sound-barrier/recall/commit/d7e4cdcb27c853fe99d8692a10331d6487534dae))
* **frontend:** keep the error banner announced and reachable over modals ([5113a18](https://github.com/sound-barrier/recall/commit/5113a18ce93a27ff6247dcbccc9b80dd1e6f49f8))
* **frontend:** make the journal's saved pulse a real persistence receipt ([6121fdb](https://github.com/sound-barrier/recall/commit/6121fdbcc72ab1dcacff1a263d6f25008076766e))
* **frontend:** mute global shortcuts while any non-panel modal is open ([77ad438](https://github.com/sound-barrier/recall/commit/77ad4383b246e45e8e007dc7b94976065e6a76d5))
* **frontend:** scope data-referencing localStorage keys per profile ([c6881dc](https://github.com/sound-barrier/recall/commit/c6881dc55cf0035eec47c20703530ab538323d76))
* **parser:** bound every Tesseract invocation with a timeout ([ae1ce5b](https://github.com/sound-barrier/recall/commit/ae1ce5b964a5a4f14a8a3adac09f6e3a91a2abba))


### Performance

* **app:** carry one correlation snapshot across the parse run ([9743dee](https://github.com/sound-barrier/recall/commit/9743deef5d2004359bab69aa266398a32f4cb5e1))
* **db:** adopt WAL journal mode + synchronous(NORMAL) ([a73af01](https://github.com/sound-barrier/recall/commit/a73af010462d81a8f58747a7e4dadc49db01e3c9))
* **db:** drop the dead idx_teams_ead index ([bc72cfa](https://github.com/sound-barrier/recall/commit/bc72cfad5406810c62403b83f27ebdb81cf4c654))


### Refactors

* **app:** carve the bundle pipeline into pkg/bundle ([d2a0fc1](https://github.com/sound-barrier/recall/commit/d2a0fc1a6f9006a949a0bd1345bce367c83932e5))
* **app:** carve the game-data pipeline into pkg/gamedata ([9826158](https://github.com/sound-barrier/recall/commit/9826158658576d1839c53dec2c382f2c331d1be8))
* **app:** carve the profile manager + move engine into pkg/profiles ([10be298](https://github.com/sound-barrier/recall/commit/10be2989ac0e250918886bb48ce42d344a6e0486))
* **frontend:** adjudicate the four never-ruled oversized SFCs ([0a9583f](https://github.com/sound-barrier/recall/commit/0a9583f960ccd8125f356792335e645efe511d4e))
* **frontend:** adopt the generated wire types in api.ts ([faec458](https://github.com/sound-barrier/recall/commit/faec4585c95f498643117d2bdd98dbfe77f9a5cc))
* **frontend:** declare narrow filter clauses once, in a registry ([d53706c](https://github.com/sound-barrier/recall/commit/d53706cfa577fed5b060f095cfd56c89b691a501))
* **frontend:** each store owns its boot loader; useAppBoot fans out ([be30f65](https://github.com/sound-barrier/recall/commit/be30f65045be045121f6b5017cdf11c63f5a4688))
* **frontend:** extract the dossier bands' shared header furniture ([9b33a97](https://github.com/sound-barrier/recall/commit/9b33a972adf9808449397ac147fcbcb891fa41df))


### Documentation

* **debt:** delete section 10 — the decomposition round paid it ([b428e7a](https://github.com/sound-barrier/recall/commit/b428e7a49ccbf9ba845f070e5fa84644c7bbd8b0))
* **debt:** delete the ledger entries Phase 2 paid ([ee5deb2](https://github.com/sound-barrier/recall/commit/ee5deb2716fe5e78b2db0e57c05cb02b1bf10090))
* **debt:** delete the ledger entries Phase 3 paid ([db17e06](https://github.com/sound-barrier/recall/commit/db17e061ea2a29f791c0a56206040b20d2235ca7))
* **debt:** note the pre-push playwright-smoke vs go-embed race ([36d19e3](https://github.com/sound-barrier/recall/commit/36d19e30fbafc30fa29adb66b0baa0568f227d39))
* **debt:** record the approved pkg/app decomposition plan ([d37e870](https://github.com/sound-barrier/recall/commit/d37e8706b46abadeaa4d0bad94b82016bfa7f44a))
* **debt:** true up the ledger against the 2026-07-02 audit ([62610ef](https://github.com/sound-barrier/recall/commit/62610efed6b19d39313c7147df39e701ea7f70a4))
* **features:** re-triage the backlog against what actually shipped ([9d17824](https://github.com/sound-barrier/recall/commit/9d17824796ace55f6b2abc67ccfe086c9acb9cc6))
* purge remaining Mac/Linux references from the Windows-only surface ([3e71304](https://github.com/sound-barrier/recall/commit/3e7130425b9b317b5f18b9642799ec8292d050b0))
* sweep stale references, dead anchors, and false code comments ([5d74c3f](https://github.com/sound-barrier/recall/commit/5d74c3f10cabbe79dff8cb325bf3fb84925a3d3f))
* trim to Windows-only — remove server/Docker + Linux/macOS docs ([d6ac816](https://github.com/sound-barrier/recall/commit/d6ac816c9c4f2366e6c244832575fba709dd3110))


### Build & Packaging

* **bundle:** +1KB initial-CSS headroom for the caveat chip ([b666bed](https://github.com/sound-barrier/recall/commit/b666bedb184be0b8782e906d1339e96544faa268))
* **bundle:** +50KB total-JS headroom for the echarts 6 major ([a2a1250](https://github.com/sound-barrier/recall/commit/a2a1250e8298d82477087102751e9fc6286937fa))
* **cover:** credit cross-package execution with -coverpkg ([e180ea3](https://github.com/sound-barrier/recall/commit/e180ea3c5ed7d627da38d228452cad80d58ec877))
* **deps:** Bump echarts and vue-echarts in /frontend ([566556f](https://github.com/sound-barrier/recall/commit/566556f955dced6b64ae087189fe91a997fc0fb6))
* **deps:** Bump the actions group with 4 updates ([a0d2979](https://github.com/sound-barrier/recall/commit/a0d2979db4af16b50229599b475c31e5dd02c5f7))
* drop the orphaned hadolint pre-commit hook ([df62d04](https://github.com/sound-barrier/recall/commit/df62d04ca9447b037bcc13a08ee2cf8b139cf951))
* **hooks:** isolate the smoke harness in a git worktree ([039532a](https://github.com/sound-barrier/recall/commit/039532ab86ddd78860c168878bd24087b34997e3))
* **hooks:** PID-suffix the smoke harness worktree path ([298864e](https://github.com/sound-barrier/recall/commit/298864ed2db329652bb366a52a59068d7994c0a5))
* **hooks:** stage the bundle-size build outside frontend/dist ([a0ddfee](https://github.com/sound-barrier/recall/commit/a0ddfee19dd865693a8e23924e927ada9e23ea40))
* **release:** ship Windows only — drop Linux/macOS builds and the server ([cb645b3](https://github.com/sound-barrier/recall/commit/cb645b37bd2ccd7d434fc5433809feeb16ff1b61))
* **release:** updater-consumable assets + per-user Windows install ([e688eee](https://github.com/sound-barrier/recall/commit/e688eeec528134f38858cb30b41add5539545dab))


### CI

* install the goldens' baseline Tesseract in the corpus lane ([cc22579](https://github.com/sound-barrier/recall/commit/cc2257942b3e2a2aa6ce3500857f3d4896931e46))
* run the parser golden corpus on a scheduled lane ([dc7ab59](https://github.com/sound-barrier/recall/commit/dc7ab59fc498bd702cac913f9cdab64a9a572a35))
* share one baseline-Tesseract installer across CI jobs ([fe3e772](https://github.com/sound-barrier/recall/commit/fe3e772e8838bbfb2cb1b1c3bca0c6a878b6946b))


### Tests

* **db:** pin the Store contract across SQLStore and dbtest.Fake ([d20192b](https://github.com/sound-barrier/recall/commit/d20192ba8767ceb91a5b81199ef978137d412c90))
* **e2e:** assert the anchor clear on its profile-scoped key ([d31e74c](https://github.com/sound-barrier/recall/commit/d31e74cc7eed9678906ae4348d759a3622c2cbc7))
* **e2e:** compute the heatmap fixture dates in local time ([0a4d0da](https://github.com/sound-barrier/recall/commit/0a4d0da4b810ce48832886603ee9ff6bd63e0256))
* **e2e:** migrate map-role-band window selectors to bh- classes ([149cfd5](https://github.com/sound-barrier/recall/commit/149cfd5a4d33fe6c1e9eb1b4c34ed0f0e4fd816a))
* **frontend:** give the App mount smoke test a load-tolerant budget ([1136d52](https://github.com/sound-barrier/recall/commit/1136d525e79b7f897bf14a5e3bd2ad1d30429d46))
* **frontend:** resolve unmocked unit-test fetches as an inert 503 ([598ad27](https://github.com/sound-barrier/recall/commit/598ad2729b7dbed5a000d02d4e1bc4ccebe16c65))
* **frontend:** stub @wailsio/runtime under Vitest ([01a8517](https://github.com/sound-barrier/recall/commit/01a8517ea3dee141b43029b992b8bca89b9c12e2))
* **parser:** widen the hung-tesseract bound; register its skip ([6b92a8c](https://github.com/sound-barrier/recall/commit/6b92a8cadc5df8d0e9ae0100652166d358ca0ef9))

## [0.22.3](https://github.com/sound-barrier/recall/compare/v0.22.2...v0.22.3) (2026-06-29)


### Build & Packaging

* **deps:** Bump github.com/wailsapp/wails/v3 in the go-deps group ([3d42c87](https://github.com/sound-barrier/recall/commit/3d42c873f355c7853d82354daf452e4a954cf984))
* **deps:** Bump the actions group with 3 updates ([fc22cb3](https://github.com/sound-barrier/recall/commit/fc22cb386377d5c6d37fb5ed1ea69be269289b94))

## [0.22.2](https://github.com/sound-barrier/recall/compare/v0.22.1...v0.22.2) (2026-06-29)


### Bug Fixes

* **build:** set the real app identity in the installers ([b37230d](https://github.com/sound-barrier/recall/commit/b37230d050bb3928b9c8a39c39ca41d6eb47eadc))
* **build:** stamp the release version into the Windows installer + .exe ([af036a2](https://github.com/sound-barrier/recall/commit/af036a251b0b3731b800d3a5c77a2960cbfe1f51))

## [0.22.1](https://github.com/sound-barrier/recall/compare/v0.22.0...v0.22.1) (2026-06-29)


### Features

* **seed:** seed realistic per-match annotations in the demo ([36ee9ab](https://github.com/sound-barrier/recall/commit/36ee9abb73ffb0d3ee8b8523a0294aaf5cdf7d58))
* **settings:** add a window-close behavior toggle ([534fe70](https://github.com/sound-barrier/recall/commit/534fe702b1dcd7c1ac4a2bdb184521724808ffcc))


### Bug Fixes

* **seed:** drop chaos from the walkthrough demo ([f0ee350](https://github.com/sound-barrier/recall/commit/f0ee35072cf7f881846378df2a998869942bff26))

## [0.22.0](https://github.com/sound-barrier/recall/compare/v0.21.1...v0.22.0) (2026-06-28)


### ⚠ BREAKING CHANGES

* the release pipeline now requires Wails v3.
* the desktop release pipeline now targets Wails v3.
* **frontend:** the frontend now talks to the Wails v3 runtime.
* **desktop:** the desktop layer now requires Wails v3.

### Features

* **desktop:** add a monochrome menu-bar template icon for macOS ([b0b542d](https://github.com/sound-barrier/recall/commit/b0b542dd98479d6183f82652537d62527532f234))
* **desktop:** native parse-complete notifications ([7b99638](https://github.com/sound-barrier/recall/commit/7b996381214027665fd4d5be2f1a6cf9a9903ab7))
* **desktop:** port the Go Wails layer to v3 ([12c5538](https://github.com/sound-barrier/recall/commit/12c553895f5784cf9c8a261dd68386e59182c874))
* **desktop:** single-instance lock ([cfb7e71](https://github.com/sound-barrier/recall/commit/cfb7e7199004ad77f48b72141de4b42590d093dc))
* **desktop:** system-tray background-watcher ([84d2b09](https://github.com/sound-barrier/recall/commit/84d2b094477eb78484c7526762f2df17cca6bf4b))
* **desktop:** use the Recall icon in the system tray ([4ec793f](https://github.com/sound-barrier/recall/commit/4ec793fd653ad9289c7e72490cc4c544d07c3560))
* **frontend:** move the transport seam to @wailsio/runtime ([b3e7d09](https://github.com/sound-barrier/recall/commit/b3e7d0937122c7be4b8ee3ded882b98c5b78b954))


### Bug Fixes

* **build:** add the build:dev npm script for wails3 dev ([da28e75](https://github.com/sound-barrier/recall/commit/da28e7543a25e80fbbf9d24b53e625fd2a841fce))
* **build:** add top-level build/package/run Taskfile delegators ([a7f9bec](https://github.com/sound-barrier/recall/commit/a7f9bece114770c2d3a2b6c8fa720a60699c376f))
* **desktop:** keep Recall in the tray on window close ([5492d17](https://github.com/sound-barrier/recall/commit/5492d17efb75f026f77db8d5e0f05ee7d8d0aa6d))
* **desktop:** render the macOS Info.plist bundle identifier ([d7ba484](https://github.com/sound-barrier/recall/commit/d7ba484389daa9db6cadd758cd01b1fc97d28585))
* **frontend:** detect Wails by UA marker, not the late _wails.flags ([94d446a](https://github.com/sound-barrier/recall/commit/94d446a9f6d45178d5c3ea44795ebf6c8a7317e7))
* **frontend:** detect Wails via _wails.flags, not a UA substring ([cf04fc7](https://github.com/sound-barrier/recall/commit/cf04fc791789b4a550228e1726bea2949f0855ca))
* **scripts:** port tour-test.sh to Wails v3 ([dec91f9](https://github.com/sound-barrier/recall/commit/dec91f92863f5fb5e8f42baf33bc70abdfee2396))


### Documentation

* build-windows is a native cross-compile (not Docker) ([e02ede4](https://github.com/sound-barrier/recall/commit/e02ede487233d9a72b879de7c6966be8de2c2ca9))
* update build/dev docs for the Wails v3 migration ([a5fa4af](https://github.com/sound-barrier/recall/commit/a5fa4afea5e93cddd95a7041d28ae2c4d6d9036a))


### Build & Packaging

* cross-compile the v3 desktop app (GTK4 Linux, CGo-free Windows) ([04a5c02](https://github.com/sound-barrier/recall/commit/04a5c023985dcb7ca6871488c1c1d1401ecdd2c1))
* port the release pipeline to Wails v3 ([5c8d615](https://github.com/sound-barrier/recall/commit/5c8d6159f0f72b173db3b6ede8a4ce946a624ab5))
* scaffold Wails v3 toolchain + build/ Taskfiles (v2 still active) ([430750e](https://github.com/sound-barrier/recall/commit/430750e6b068ece2b2408dde86e66a5647935db2))
* wire the wails3 build into the Taskfile + Linux webview deps ([edeebe6](https://github.com/sound-barrier/recall/commit/edeebe6f173ec5e79d1cad726645c7f293e6e43f))


### CI

* build the Windows app natively (wails3 + makensis), not via Docker ([c8e7977](https://github.com/sound-barrier/recall/commit/c8e79774ae39904057caadea9037a3fd37bbc07b))
* install WebKit deps before building the wails3 CLI on Linux ([059ec3e](https://github.com/sound-barrier/recall/commit/059ec3e5fc40aac53a74dc7c6147f8c09d81dc58))

## [0.21.1](https://github.com/sound-barrier/recall/compare/v0.21.0...v0.21.1) (2026-06-28)


### Bug Fixes

* **settings:** make the Settings dialog a proper fixed-height modal ([99a4c38](https://github.com/sound-barrier/recall/commit/99a4c3812729c0e0b4ab91b77f77426155c042b5))

## [0.21.0](https://github.com/sound-barrier/recall/compare/v0.20.0...v0.21.0) (2026-06-27)


### ⚠ BREAKING CHANGES

* **backup:** the JSON/CSV full-database export/import is removed. Existing JSON/CSV backups can no longer be restored; re-take a native .db backup. The Matches-view bundle export is unchanged.

### Features

* **backup:** native SQLite backup/restore, additive bundle import ([8f4762c](https://github.com/sound-barrier/recall/commit/8f4762c15727b7720877268728a4068c0e988dee))
* **desktop:** native menu so macOS has a maximize (Window ▸ Zoom) ([186c31b](https://github.com/sound-barrier/recall/commit/186c31bdf5e1f34184e740809aab7ef60aa8bd8d))
* **layout:** use the window width well when large/maximized ([e938775](https://github.com/sound-barrier/recall/commit/e938775ac847da296f835fd6811fda043a5fb6a6))
* **menu:** Chrome/Firefox-style app menu — About / Settings / Help ([7285a07](https://github.com/sound-barrier/recall/commit/7285a076309cd8e2bc9c87e3ad79b1e24f76ca05))


### Bug Fixes

* **layout:** raise the content ceiling to 1760 for 1440p displays ([20b56b5](https://github.com/sound-barrier/recall/commit/20b56b5be2b80a7d03a75567d35545c7b11aff79))
* **matches:** don't show a hover screenshot that isn't on disk ([903895c](https://github.com/sound-barrier/recall/commit/903895cbeca9d889420e053d5f5904daf8c6adf9))
* **matches:** wrap members-toolbar controls to stop undated overflow ([8ea3a90](https://github.com/sound-barrier/recall/commit/8ea3a90fe89ecee3b8219b7576c687a522f15e3e))


### Documentation

* **frontend:** vue-tsc is the type-check source of truth, not eslint ([396bed2](https://github.com/sound-barrier/recall/commit/396bed2e2896c3264d7443f1cd198f223a7a9a14))


### CI

* keep dead-code + schemathesis green for native backup/restore ([d7e05a4](https://github.com/sound-barrier/recall/commit/d7e05a4671457749a383f34bb679dc557d80b11d))


### Tests

* **parser:** move golden image corpus to recall-testdata submodule ([efbf81b](https://github.com/sound-barrier/recall/commit/efbf81b59f4d239452b1c2ff1dfc7364921ff9e4))

## [0.20.0](https://github.com/sound-barrier/recall/compare/v0.19.0...v0.20.0) (2026-06-23)


### ⚠ BREAKING CHANGES

* **match:** the unmatched-/ambiguous- sentinel key format changed (the filename is now base64url-encoded). These are transient pre-resolution sentinels — a re-parse regenerates them in place and the dev-DB stance is wipe-and-relaunch, so no migration. The match-<ts> form and HTTP status codes are unchanged.
* **api:** /api/v1 error responses are now application/problem+json (RFC 9457) instead of text/plain. Clients reading the raw error string should read the problem `detail` member; the HTTP status is unchanged.
* **api:** PUT /api/v1/matches/{match_key}/annotation no longer deletes on an all-empty body (now 409). Clear an annotation with DELETE /api/v1/matches/{match_key}/annotation.

### Features

* **api:** explicit DELETE for clearing a match annotation ([0c62e54](https://github.com/sound-barrier/recall/commit/0c62e54c55afdcb1005043feece4e1c7bb4283d6))
* **api:** RFC 9457 problem+json error bodies ([18c55e1](https://github.com/sound-barrier/recall/commit/18c55e1bec4750fd6e9ac33c911659dd07f15ed4))
* **db:** constrain rank_modifiers.modifier to the OW2 vocabulary ([09df0cb](https://github.com/sound-barrier/recall/commit/09df0cb900b6b0d54cccbdba9a4e55b2b69493c6))
* **db:** reclaim orphaned screenshots_dirs rows ([cf0695b](https://github.com/sound-barrier/recall/commit/cf0695b64fe8b984a9922d477813741f3e58b2a7))
* **ingest:** unify first-run prerequisites into a readiness checklist ([c439ade](https://github.com/sound-barrier/recall/commit/c439adebe8995f83bda6b0a3743ea332997d9541))
* **matches:** surface the cell-copy hint + derive panel scroll step ([401ca87](https://github.com/sound-barrier/recall/commit/401ca87fc86f0e565a4dfaece8ff1a7218705102))
* **matches:** undo toast when a match is hidden ([1abdac7](https://github.com/sound-barrier/recall/commit/1abdac7185d2f1b92b7a16f9eb14f620c46355f9))
* **match:** URL-safe unmatched/ambiguous match-key sentinels ([4ab04d6](https://github.com/sound-barrier/recall/commit/4ab04d689f9fd2d62f3c58fc7cf062aba1147406))


### Bug Fixes

* **parser:** fuzzy-snap mis-OCR'd rank tiers to the known vocabulary ([049fcc9](https://github.com/sound-barrier/recall/commit/049fcc9d7e6dfc1a6e1a9c3c591218c45e0ef7eb))
* **parser:** recover OCR-mangled hero names in the heroes panel ([d2c2a4b](https://github.com/sound-barrier/recall/commit/d2c2a4b778cabc3078a81c3be1838a299ad94e4b))


### Refactors

* **archive:** extract the bulk action bar into ArchiveBulkBar ([2cd9e66](https://github.com/sound-barrier/recall/commit/2cd9e66909a8608df4811544e428de3db9303e06))
* **detail:** split MatchDetailPanel keyboard nav + header out ([73e7178](https://github.com/sound-barrier/recall/commit/73e7178f5ffb7586c278e55753317ef8d3c431ee))
* **dossier:** extract the widget grid into useDashboardGrid ([ae16112](https://github.com/sound-barrier/recall/commit/ae16112edc533f80176f301f9985613440f2d006))
* **matches:** extract the members-list window into a composable ([2b67429](https://github.com/sound-barrier/recall/commit/2b67429592d35fcf199ffd25f22140b9d64b2a47))
* **matches:** split the manual-match form out of the modal shell ([5cd9c37](https://github.com/sound-barrier/recall/commit/5cd9c370b2896cb7e7a25bee64cc303ed65239cd))
* **settings:** extract IgnoredFileRow from IgnoredFilesPanel ([47f887b](https://github.com/sound-barrier/recall/commit/47f887bb86d48ba768c492125a6912151c2f4ebf))


### Documentation

* add 1.0 review recommendations and technical-debt findings ([9a44be2](https://github.com/sound-barrier/recall/commit/9a44be2edffcbaf6b24ac58a8cbf04c2b409d547))
* **api:** note ClearMatches always clears the All-Heroes skip-list ([ca694e3](https://github.com/sound-barrier/recall/commit/ca694e3f5d903b567cacef850abb36ad508ee3b1))
* close [#4](https://github.com/sound-barrier/recall/issues/4) (split oversized SFCs) — 6 split, 2 cohesive-shell KEEPs ([ad37a99](https://github.com/sound-barrier/recall/commit/ad37a992b673ef2a1ce3fa7dc4c6e8770c979a99))
* codify "releases are the maintainer's trigger" + Release-As carve-out ([baa56a1](https://github.com/sound-barrier/recall/commit/baa56a105f46a6886ec1e6c9e28039055319dfaf))
* consolidate RECOMMENDATIONS + REVIEW into TECHNICAL_DEBT ([e939527](https://github.com/sound-barrier/recall/commit/e939527b9b9197b39ff55b9104713f5d03ec0199))
* **eslint:** correct the no-unsafe-* rationale (false positives, not boundary any) ([b5e74d7](https://github.com/sound-barrier/recall/commit/b5e74d714d67aac7cb307b1e78ed3a716fe8ac64))
* move SPIKE writeups into spike/ ([11d0b95](https://github.com/sound-barrier/recall/commit/11d0b952a76d8cbca1a7ae4782a650ec360f4a61))
* prune paid debt items ([#6](https://github.com/sound-barrier/recall/issues/6)-[#10](https://github.com/sound-barrier/recall/issues/10)), trim [#4](https://github.com/sound-barrier/recall/issues/4) to remaining splits ([35a041c](https://github.com/sound-barrier/recall/commit/35a041cbba78ed1c7c5d70865d424cceabc70a72))
* reclassify MatchJournal from [#4](https://github.com/sound-barrier/recall/issues/4) (split) to [#3](https://github.com/sound-barrier/recall/issues/3) (cohesive shell) ([ae2abf0](https://github.com/sound-barrier/recall/commit/ae2abf0d2c6b2b70bee2fe503e1d1c56370fe150))


### Build & Packaging

* **deps:** Bump modernc.org/sqlite in the go-deps group ([6b7fbc6](https://github.com/sound-barrier/recall/commit/6b7fbc6c30f6f6e8cc3726ea3a2b567d6604e553))
* **deps:** Bump the actions group with 4 updates ([4b1a5a7](https://github.com/sound-barrier/recall/commit/4b1a5a7351aaeb10c0ff0ce5f441b7099e43ff81))
* **deps:** Bump the npm-deps group in /frontend with 4 updates ([29788d9](https://github.com/sound-barrier/recall/commit/29788d94b4cf599153c027982a2084e8aa64d404))
* raise bundle budget for the first-run UX additions ([#9](https://github.com/sound-barrier/recall/issues/9)) ([b03a9a5](https://github.com/sound-barrier/recall/commit/b03a9a53e01c3699eeeadd60b9fc932118007eab))
* raise JS bundle budget for the [#4](https://github.com/sound-barrier/recall/issues/4) SFC splitting overhead ([26ded3f](https://github.com/sound-barrier/recall/commit/26ded3ffe460983829cc28a922082ee0c6ea8cae))


### CI

* add whitespace linter + exclude gosec G104 (errcheck covers it) ([4fc2600](https://github.com/sound-barrier/recall/commit/4fc26002de0e90698367ed633a783ca37515be1d))
* adopt stricter golangci config, roll gosec in, fix all findings ([a07c5fb](https://github.com/sound-barrier/recall/commit/a07c5fb93b2e2c232d48f1a0f35bff2cfc88f055))
* **eslint:** add js.configs.recommended + typed-parser consistency, fix surfaced bugs ([57685fd](https://github.com/sound-barrier/recall/commit/57685fda93295e2f79a49f7169b622cd85e1f612))
* **eslint:** add vitest + playwright + vuejs-accessibility plugins ([a325322](https://github.com/sound-barrier/recall/commit/a32532231f48918ade55f610aca7bf1a79aad0d9))
* **eslint:** expand type-aware rules toward recommendedTypeChecked (16/23) ([6208ff8](https://github.com/sound-barrier/recall/commit/6208ff8fc21608c2dfdd4ce97371b83548ec52cd))
* **frontend:** add type-aware ESLint bug-catchers + reportUnusedDisableDirectives ([0f8ef5a](https://github.com/sound-barrier/recall/commit/0f8ef5a3d97002da6f769fba5be94bc7daa1ed3f))
* lint the windows GOOS variant (close the cross-platform gap) ([8e6558f](https://github.com/sound-barrier/recall/commit/8e6558fffdd11d303f4808c3a87def603a5b1964))
* retry govulncheck on transient vuln.go.dev fetch errors ([540c6a7](https://github.com/sound-barrier/recall/commit/540c6a78cf561d9cd1fa29c34b67e50b791e10de))


### Tests

* **aggregate:** cover the read-path sidecar + override attach ([443d5b6](https://github.com/sound-barrier/recall/commit/443d5b68fd25bcb31f0043afbd85bad6f1b586aa))
* **frontend:** cover the settings store + TSV cell rendering ([a41abc7](https://github.com/sound-barrier/recall/commit/a41abc79d7cd28f1b771e42c91d8d9fae92bed41))
* **parser:** add 12 new map fixtures from the screenshots corpus ([c56cf25](https://github.com/sound-barrier/recall/commit/c56cf2537e6c0800bbb23da10760973598dc093a))

## [0.19.0](https://github.com/sound-barrier/recall/compare/v0.18.0...v0.19.0) (2026-06-22)


### Features

* **campaign-log:** click a month label to filter to the whole calendar month ([cb10892](https://github.com/sound-barrier/recall/commit/cb10892d3db0822c520f2b58417ad76966cf1af1))
* **campaign-log:** combined-stats readout matching Geography ([2e4c7f1](https://github.com/sound-barrier/recall/commit/2e4c7f138c6f856a4d416f0aef34ae8ea1833dca))
* **campaign-log:** header Reset button for the date filter ([5129850](https://github.com/sound-barrier/recall/commit/5129850b39be8dc4fb5f9f3b78233db7ea5826c7))
* **campaign-log:** Shift+click extends the date range (Excel) ([274c969](https://github.com/sound-barrier/recall/commit/274c9691611755cf7857e5e048ce1a8b8b6a00e5))
* **dossier:** cross-band filtering via "narrow minus self" data ([539c0f2](https://github.com/sound-barrier/recall/commit/539c0f2ffb0a46afcc3c3dcfc24df4bdf456ff49))
* **dossier:** Hero×GameMode hybrid live-filters + selected headers stay lit ([52fffab](https://github.com/sound-barrier/recall/commit/52fffab20424f1744fc9ecab07bf24034adb7e6d))
* **geography:** add the map×role selection engine (composable) ([90fd2ab](https://github.com/sound-barrier/recall/commit/90fd2ab5a31183325bde052df45ef21d1be46ded))
* **geography:** facet header selection (maps × roles) with Excel modifiers ([cdfb37f](https://github.com/sound-barrier/recall/commit/cdfb37fd63009da64c5f9abd397377b123c74721))
* **geography:** game-mode group header selects the group's columns ([0a6dd72](https://github.com/sound-barrier/recall/commit/0a6dd725eb43469674a0401e33f36bb29e98e249))
* **geography:** header Reset + click/drag empty cells (calendar parity) ([d6ae2dc](https://github.com/sound-barrier/recall/commit/d6ae2dc420a49c82e6766ac08881ff661406bdb6))
* **geography:** live-filter on select (stable grid) + data-gate Clash maps ([30ab992](https://github.com/sound-barrier/recall/commit/30ab9929c3e0ef0fd22be0f637264fb26540f6b8))
* **geography:** spreadsheet-style cell/row/column selection + combined stats ([78569a7](https://github.com/sound-barrier/recall/commit/78569a7048624c33102f6cb16c939694cb98f9c7))
* **hero-mode:** Excel-hybrid selection on the root heatmap ([17a4f58](https://github.com/sound-barrier/recall/commit/17a4f58b52b9317a45cb2441d4ae255e7427b788))
* **hero-mode:** header Reset button for the drill + selection filter ([7a35a7d](https://github.com/sound-barrier/recall/commit/7a35a7d1d8422e21b1b039dea4608a92dbc63d38))
* **hero-mode:** hide the Clash column + open matches from the deepest drill ([44593b6](https://github.com/sound-barrier/recall/commit/44593b69fe6794322a25e302317caa788b119c1a))
* **hero-mode:** reserve the readout slot (no shift, consistent with the bands) ([1205d47](https://github.com/sound-barrier/recall/commit/1205d473d47db3e61f6be3367052ce51040bb249))
* **matches:** cell range-select + copy (TSV) in the data table ([7bcf05c](https://github.com/sound-barrier/recall/commit/7bcf05c206dd090131150b2a5a652a2b46f2bdd6))
* **matches:** click a Map or Result cell to filter the data table ([4d71a88](https://github.com/sound-barrier/recall/commit/4d71a88d67897d5ebb4a5b032b5cdcf11116bb60))
* **matches:** click Map/Mode/Queue in a cozy/compact row to filter ([f7add80](https://github.com/sound-barrier/recall/commit/f7add80173f34153875394a46bb0e02ff4a3cb38))
* **matches:** double-click a column handle auto-fits it to content ([05ff2b3](https://github.com/sound-barrier/recall/commit/05ff2b3d754d891266d4e47c6805cbe12ad5e9f1))
* **matches:** drag to resize data-table columns ([00c98b8](https://github.com/sound-barrier/recall/commit/00c98b84b3d54ec3903f6656d9f572ad5da84ca8))
* **matches:** filter polish — result strip, table funnel, drag auto-scroll ([08df94d](https://github.com/sound-barrier/recall/commit/08df94d99d8b104d7ff6189ec4a62f5f41fead2e))
* **matches:** freeze the leading data-table columns ([9a070c9](https://github.com/sound-barrier/recall/commit/9a070c9e432909497e53b734c74e1075682acab9))
* **matches:** pivot the data table by clicking a hero chip ([9a258c2](https://github.com/sound-barrier/recall/commit/9a258c25e3015d6d26342152437213e4dd7471a8))
* **matches:** pivot the leaf list + data table by role ([b2db768](https://github.com/sound-barrier/recall/commit/b2db7683439cd949a2900eb0b0579e091aa43aac))
* **matches:** pivot the list by clicking a hero chip ([9a431dd](https://github.com/sound-barrier/recall/commit/9a431dd95524ecd83c4b0ac77bfd8f7faedc6955))
* **matches:** show the active filter on cozy/compact Map/Mode/Queue cells ([53b853d](https://github.com/sound-barrier/recall/commit/53b853dbcc26cf406dd144c0369776d8c9a999de))
* **matches:** value-click filters everywhere; sorting is columns-only ([61ca2da](https://github.com/sound-barrier/recall/commit/61ca2daca7c6d7869c6c4c21d3a5258bea5d7bf9))


### Bug Fixes

* **fixtures:** never seed competitive Clash matches ([fe2247d](https://github.com/sound-barrier/recall/commit/fe2247d5c84f1dfa556dca0c5a50825e7a5aadb9))
* **geography:** keep a drag-box selection from being cleared by its own click ([0cc9163](https://github.com/sound-barrier/recall/commit/0cc9163292ebc373d334c977b0999ae5a9dcef1d))
* **geography:** reserve the readout slot so selecting never shifts layout ([5786e89](https://github.com/sound-barrier/recall/commit/5786e899b01850658b0423e3af74d6f3d4a69005))
* **matches:** broad-match the role filter (open-queue secondary roles) ([a4fae4b](https://github.com/sound-barrier/recall/commit/a4fae4ba11959883f45c09777b1673216e36b0c0))
* **matches:** widen the data-table When column so the time isn't clipped ([670a68f](https://github.com/sound-barrier/recall/commit/670a68f084333e1d541ca3d43c889f488eb4ae85))
* **narrow:** make the unknown-map exclusion a real smart-empty suggestion ([211ee52](https://github.com/sound-barrier/recall/commit/211ee52704ad2324d1c6137f36b73e3aca5242d9))
* **parser:** classify garbled-tier rank screens + recognize new modifier pills ([5045586](https://github.com/sound-barrier/recall/commit/504558642cbc7ed91b5a02c10740895a871bf80f))
* **parser:** pair each rank SR card with its own hero + SR ([24ffabc](https://github.com/sound-barrier/recall/commit/24ffabcbdf47334af8a454c221e685666c87c70a))
* **parser:** recover 3-card rank panels + right-shifted modifier pills ([22afb18](https://github.com/sound-barrier/recall/commit/22afb1828ea68b48dd7858c416b7042e4cc1ccee))


### Refactors

* **frontend:** route @/api through a swappable api-client seam ([205a3f5](https://github.com/sound-barrier/recall/commit/205a3f52297a76eaeca718757fd871e5716a5ba0))
* **match:** cut parseSearchQuery complexity by extracting helpers ([b90b058](https://github.com/sound-barrier/recall/commit/b90b058bfc018fd1c0a299c617e62df23d46bb06))
* **narrow:** extract NarrowChipFacet + move np chrome to narrow.css ([c15ca58](https://github.com/sound-barrier/recall/commit/c15ca588a13fcae22261556460549b6e788343ab))
* **narrow:** extract the Leaver-handling 3-way into its own SFC ([cb323bc](https://github.com/sound-barrier/recall/commit/cb323bc77536ee657e2527acf4b5f652f734434c))
* **narrow:** extract the Refinement section into its own SFC ([0c5b168](https://github.com/sound-barrier/recall/commit/0c5b1686835c6ab1e26fabc4f183fd4f78831dcb))
* **narrow:** extract the Since-anchor section into its own SFC ([9a2bf3d](https://github.com/sound-barrier/recall/commit/9a2bf3d759688ea258514bf5ce40967ab54169ad))
* **narrow:** extract the Time-scope section into its own SFC ([c40eef6](https://github.com/sound-barrier/recall/commit/c40eef641acc4ab822886424e47482c9ceb59b38))
* **narrow:** fold the dynamic chip facets into NarrowChipFacet ([311ebc4](https://github.com/sound-barrier/recall/commit/311ebc48a7289f62b1dfaf758e3135796027646e))
* **narrow:** fold the fixed-enum facets into NarrowChipFacet ([1ff7f81](https://github.com/sound-barrier/recall/commit/1ff7f81a4bcb008bae3c68d93f5529731556a042))
* **narrow:** move panel-content styles to the global narrow.css ([33ed9f1](https://github.com/sound-barrier/recall/commit/33ed9f1c2a1c15ab7e4d9d4fda6a078c5bb62d40))
* **narrow:** unify three predicate copies behind passesNarrow ([4130d60](https://github.com/sound-barrier/recall/commit/4130d60c3e7832780b018c9fcc32cf8dc362fa82))
* **styles:** split app.css into topical [@import](https://github.com/import) files ([39f5d62](https://github.com/sound-barrier/recall/commit/39f5d62d42577204399af0863b8b9d59637b4e2a))
* **unknown:** extract the ambiguous candidate-picker into its own SFC ([9fa0ee6](https://github.com/sound-barrier/recall/commit/9fa0ee64d42a134246281a4a0d33e4709bde8c7f))
* **unknown:** extract the reference-gap section into its own SFC ([0a7393b](https://github.com/sound-barrier/recall/commit/0a7393b4142f0bc2ace80679f51a9ad023a27f7b))
* **unknown:** extract the unmatched section into its own SFC ([a410c8c](https://github.com/sound-barrier/recall/commit/a410c8c6605d35517adefbeccc742b6ab1c80521))
* **unknown:** move shared card chrome to a global unknown.css ([b82627a](https://github.com/sound-barrier/recall/commit/b82627abf14b195d9f77c127f2b3c1e3ed9e5773))


### Documentation

* **filtering:** document row click-to-filter + the spreadsheet data view ([11c20bd](https://github.com/sound-barrier/recall/commit/11c20bdabb4a76f85ea560b4ef5f61fda25b772b))
* fix §4 worked-example prose + restore "-" list markers ([08b4f6f](https://github.com/sound-barrier/recall/commit/08b4f6f376e7495b644787c79abf8d9e52e3782e))
* **frontend:** document the @/api-client seam + topical app.css ([b900c15](https://github.com/sound-barrier/recall/commit/b900c155d15b4847e98abd3ba75138a46a577101))
* mark NarrowPopover split done in §4 ([e898925](https://github.com/sound-barrier/recall/commit/e8989259e0d208c1443fe3ff62e61f969a79a40d))
* mark UnknownMapsView split done; flag NarrowPopover np-btn coupling ([1d622e0](https://github.com/sound-barrier/recall/commit/1d622e000e0f33471aee7714ea98fca0e9b2351a))
* recommend high-quality PNG + default UI colours for capture ([a1b19ad](https://github.com/sound-barrier/recall/commit/a1b19ad70586a52df7e6e42c49cd9f412f96a2f1))
* track the oversized-SFC split as actionable debt (§4) ([4d1c51e](https://github.com/sound-barrier/recall/commit/4d1c51e09f57c76af8e2f0ec1cc669ad3995c44e))


### Build & Packaging

* **bundle:** bump total CSS budget for the data-table spreadsheet set ([9fbb770](https://github.com/sound-barrier/recall/commit/9fbb7701253a6426a44ea10b7eb411b6b05c7dd0))


### Tests

* **e2e:** align role-label + row-body-click specs with value-click model ([c0f6159](https://github.com/sound-barrier/recall/commit/c0f6159d9c0fe60d8f04f0ab379a1c8f49243e74))
* **parser:** add owleague multi-card rank SR goldens ([0225986](https://github.com/sound-barrier/recall/commit/0225986b55e49bad81822c4c494a24194541cde1))
* **parser:** add the 3 recovered rank captures (corpus now 20) ([2608631](https://github.com/sound-barrier/recall/commit/2608631209ad38471a85fd127131978be8cc13e0))
* **parser:** expand owleague rank corpus to all 17 captures ([fac0ca0](https://github.com/sound-barrier/recall/commit/fac0ca0bd0c3c272eb9b6505b259c290a67a4788))
* **setup:** stop the App.test :3000 flake (ref-data fetch leak) ([58e46a0](https://github.com/sound-barrier/recall/commit/58e46a0cccebf687f58bf886197b9f436ffe9642))


### Chores

* cut v0.19.0 ([3eb065a](https://github.com/sound-barrier/recall/commit/3eb065a73e35f6ea3863e5d6e87b68ca6a162562))

## [0.18.0](https://github.com/sound-barrier/recall/compare/v0.17.1...v0.18.0) (2026-06-19)


### ⚠ BREAKING CHANGES

* **metrics:** removes GET/PUT /api/v1/settings/prometheus, the Prometheus metrics endpoint (:9091), and the bundled Grafana stack. Use the in-app Matches -> Trends charts instead.

### Features

* **app:** probe Tesseract in the background so boot never blocks ([6cc867f](https://github.com/sound-barrier/recall/commit/6cc867f0bfdd45b256566c4ae763aaf74977857e))
* **app:** scale the initial window to the display size ([a585b5c](https://github.com/sound-barrier/recall/commit/a585b5cfa21318ade17f696558e9f157c25f1c45))
* **ci:** surface branch coverage for backend + frontend ([119b9a6](https://github.com/sound-barrier/recall/commit/119b9a671acccb68f7e12f92b09cfdc179731e26))
* **ingest:** refresh the pending-screenshot count on opening Parse ([cc91f73](https://github.com/sound-barrier/recall/commit/cc91f73abe27329654700d5fcc785a5942327a0c))
* **matches:** click a Geography cell to select it, click off to reset ([25732df](https://github.com/sound-barrier/recall/commit/25732df7b6dda5fa7aa1ec0efbd90d02cf71d826))
* **matches:** collapse-all / expand-all the group sections ([c4fa4fe](https://github.com/sound-barrier/recall/commit/c4fa4fe1095dfad658e7c8380dedd0ac45f9b1d0))
* **matches:** correct + complete the rank-update modifiers ([1db3796](https://github.com/sound-barrier/recall/commit/1db37967630db17eeb599127714081d7e2098a26))
* **matches:** Current Rank + win-rate-by-hero/map/role widgets ([eac0962](https://github.com/sound-barrier/recall/commit/eac0962c583e323ec749a125f597b4d06c87774d))
* **matches:** customizable Trends charts + interaction fixes ([6308cf0](https://github.com/sound-barrier/recall/commit/6308cf0d96a57fbd32c32022e96455a7fb1628a6))
* **matches:** drag + keyboard reorder the Trends charts ([f1a4745](https://github.com/sound-barrier/recall/commit/f1a4745831aa44ffdf1aebbf8b679cb5ed3df672))
* **matches:** drag-select a date range on the Campaign Log calendar ([be11471](https://github.com/sound-barrier/recall/commit/be11471e99fcadf85588e975b279e478eb939fd0))
* **matches:** hide never-played roles + prompt to play in the Geography band ([97c32f3](https://github.com/sound-barrier/recall/commit/97c32f3274c832fbd0f8e1929ed7bbc81d0d370e))
* **matches:** in-app ECharts time-series Trends section ([ee330d4](https://github.com/sound-barrier/recall/commit/ee330d42e6985b3ecda17a6365084009fed46fbc))
* **matches:** interactive Trends charts — brush, click, zoom ([7726e40](https://github.com/sound-barrier/recall/commit/7726e40cb95dd78daefbf97f765a123cdccbb61f))
* **matches:** keep the Geography grid stable when narrowing ([d4c45c7](https://github.com/sound-barrier/recall/commit/d4c45c7420178afd5ffd80117dc76d97e981e01c))
* **matches:** MatchesView reads narrow from the store (drop the prop) ([0f5a2e9](https://github.com/sound-barrier/recall/commit/0f5a2e93c9a1d8d352d8591531ad58c421fde48c))
* **matches:** MatchesView reads records from the store ([0f22c36](https://github.com/sound-barrier/recall/commit/0f22c36f71135c66b0ebe73f8516c538c0c4316c))
* **matches:** move parse-lifecycle state into the matches store ([f517bd0](https://github.com/sound-barrier/recall/commit/f517bd0c966347b8fe9d43b5292a3ed04f16c9cd))
* **matches:** move the narrow/anchor filter cluster into the store ([e61ed31](https://github.com/sound-barrier/recall/commit/e61ed3154effb235a9b40b73346c39374987920f))
* **matches:** move the remaining match-mutation handlers into useMatchActions ([49ffc92](https://github.com/sound-barrier/recall/commit/49ffc92f0401fc15394c3d4a66eafefcb37ce0d3))
* **matches:** per-role rank-ladder + win-rate Trends charts ([7835d79](https://github.com/sound-barrier/recall/commit/7835d79b08b7b19e7b6d6aeb47d8cd5cfb42c233))
* **matches:** reserve top-N widget height to the real item count ([1ed6e5e](https://github.com/sound-barrier/recall/commit/1ed6e5e3e721666f67def187ca862e2b8df64465))
* **matches:** show the play-a-match prompt in all three dossier bands ([f9a3cde](https://github.com/sound-barrier/recall/commit/f9a3cde0aa62a2b4d62963dfa069e1e9b249771b))
* **matches:** three more Trends charts ([f7d6236](https://github.com/sound-barrier/recall/commit/f7d62363e5037feed96ead55c965d9d58ab762bd))
* **matches:** tilt/momentum + climb/session KPI widgets ([864e4e0](https://github.com/sound-barrier/recall/commit/864e4e0a82c07c641af549bc1fce0f7360846b38))
* **metrics:** enrich Prometheus metrics + focused Grafana dashboards ([6769bc8](https://github.com/sound-barrier/recall/commit/6769bc80b6a90471e2ce60c67f9b7ee87e7d2657))
* **metrics:** remove the Prometheus/Grafana observability stack ([80c16bc](https://github.com/sound-barrier/recall/commit/80c16bc82aba6d56e499a79fdbffbb1415f19387))
* **narrow:** filter by leaver side, modifiers, and rank ([e3a87df](https://github.com/sound-barrier/recall/commit/e3a87dff0a52507514dab3b832cb4f2f02131f19))
* **parser:** add Neon Function to the map roster ([1c82f6b](https://github.com/sound-barrier/recall/commit/1c82f6b318ed106bdb34584b257bc8e5414a2efb))
* **parser:** add Shion to the hero roster ([a5bc5b0](https://github.com/sound-barrier/recall/commit/a5bc5b03c13032a3292cbea26c92bb2eff6c27fd))
* **store:** add a UI store for selection / preview / card-focus ([bfffab2](https://github.com/sound-barrier/recall/commit/bfffab2e809b11296120a1675ea5ebd8be9f5df0))
* **store:** add the settings store with Tesseract/OCR-engine config ([08d935e](https://github.com/sound-barrier/recall/commit/08d935e81e2c0abb25afa11e3074a894bfb63cf8))
* **store:** move app-shell state into a Pinia app store ([b6217ce](https://github.com/sound-barrier/recall/commit/b6217ce547f3079284b50aca3cf598310be9c0d3))
* **store:** move clear-DB + backup/restore into the matches store ([489b159](https://github.com/sound-barrier/recall/commit/489b159ef09b4f2a312872d97a21c1ca43e417c1))
* **store:** move folder-watch + screenshots-dir into the settings store ([b6f8764](https://github.com/sound-barrier/recall/commit/b6f8764be9a0ccbf1a9d015086bafc29deb93aa3))
* **store:** move ignored-screenshots into the matches store ([b14dd2b](https://github.com/sound-barrier/recall/commit/b14dd2b2d451c66fba7550c6559c52dd5e1cddf8))
* **store:** move records + derived triage lists into the matches store ([5e7ede5](https://github.com/sound-barrier/recall/commit/5e7ede5a11286ac4dd55b21e8ab455ba66402135))
* **store:** move the dossier into the matches store (+ weekStart to settings) ([a444312](https://github.com/sound-barrier/recall/commit/a444312d881f81f689a25f7e3f165b6bc94dcaed))
* **store:** move the ingest event stream into the matches store ([29c8632](https://github.com/sound-barrier/recall/commit/29c86320a0029654217e3de022d8ac1f5727d880))
* **store:** move the load() boot coordinator + tour swap into the matches store ([1717ee4](https://github.com/sound-barrier/recall/commit/1717ee4d021dfee0f472c5ff02ae1df90686909f))
* **store:** move the parse run controls into the matches store ([1646a4f](https://github.com/sound-barrier/recall/commit/1646a4fec22a093659400b1b780a1f66b96b7136))
* **store:** move theme/appearance into the settings store ([b99721c](https://github.com/sound-barrier/recall/commit/b99721cd3c6e63fd9ec3ce16994ab56afd34fe28))
* **store:** move view/nav into the app store ([221b041](https://github.com/sound-barrier/recall/commit/221b041e7271b881680121dbb5efbcfdf73c5c99))
* **unknown:** UnknownMapsView reads the triage lists from the store ([0c5c8c4](https://github.com/sound-barrier/recall/commit/0c5c8c44a4f2c52613adfc5bb1dc4de53400a4ed))
* **update:** plain-language update copy instead of commit SHAs ([7b7266b](https://github.com/sound-barrier/recall/commit/7b7266b470a40cc8494788b2878b02bdd8cb69a9))


### Bug Fixes

* **a11y:** meet AA contrast on the active band window-picker buttons ([2ca5b4d](https://github.com/sound-barrier/recall/commit/2ca5b4d90774b101927f5968367d21d6d4f53ed3))
* **app:** don't let a cold-boot Tesseract probe stall startup ([9e42a34](https://github.com/sound-barrier/recall/commit/9e42a3466f96a98290be6c206804198bfd7acc2f))
* **app:** only run the Tesseract probe where its emit is safe ([072b7ff](https://github.com/sound-barrier/recall/commit/072b7ffa46fcfbfe9a8ec58865aa1db0851d102f))
* **db:** set SQLite busy_timeout so reads don't 500 during a parse ([726df92](https://github.com/sound-barrier/recall/commit/726df922041c176bb4c9aed3b4e6998c3c1538a6))
* **dossier:** don't lock page scroll for the "+ Add" menu ([f60fc44](https://github.com/sound-barrier/recall/commit/f60fc44550d013fdfa386984aa4fe45cdaec30fe))
* **matches:** keep top-N dossier widgets a constant height when filtering ([d3810ed](https://github.com/sound-barrier/recall/commit/d3810edfac4fd953f78d0f0e1c71df627e3f8391))
* **matches:** restore alphabetical map order in the Hero × Game-Mode drill-down ([6517182](https://github.com/sound-barrier/recall/commit/65171829d51c499447af40b159bbd429c401ae59))
* **probe:** correct the Nvidia default screenshots dir ([802a825](https://github.com/sound-barrier/recall/commit/802a8255bc5a8db85a019d1a12890edb5ad0dc5c))
* **settings:** keep the source-picker grid within a narrow window ([c323c8b](https://github.com/sound-barrier/recall/commit/c323c8bdcd49c85324c4b4ea8a6f58a0d55aa845))


### Refactors

* **app:** dissolve the overlaysApi prop bundle — AppOverlays reads stores ([a7421fc](https://github.com/sound-barrier/recall/commit/a7421fc2dfe1acc19c40d51831c79f7182df77b5))
* **app:** extract anchor-toast + onboarding-tour bridges to composables ([8930f42](https://github.com/sound-barrier/recall/commit/8930f422513f77333ddc8d9abe661433334834d5))
* **app:** extract keyboard wiring into useAppKeyboard ([b1fd48e](https://github.com/sound-barrier/recall/commit/b1fd48ead7a3b36c3658c7eea5841ff5506a9e0c))
* **app:** extract match-action handlers into useMatchActions ([5f94cc8](https://github.com/sound-barrier/recall/commit/5f94cc8cc59656966937f8ecb38b3433b8b9e9fb))
* **app:** extract the boot-error + unsupported-version modals ([b505873](https://github.com/sound-barrier/recall/commit/b505873f3f3a04ce504234f40982116b3dabdb5b))
* **app:** extract the first-run gate into useFirstRun ([de4f929](https://github.com/sound-barrier/recall/commit/de4f929afbc7825c563687ed663d9252c0b08048))
* **app:** extract the masthead into AppMasthead ([568904b](https://github.com/sound-barrier/recall/commit/568904b5628b1c089210bb6818d47d10e85f5da2))
* **app:** extract the overlay cluster into AppOverlays ([d283bdb](https://github.com/sound-barrier/recall/commit/d283bdb426bc2ec80bcdb50648457ee226d13ccc))
* **app:** extract the system-alert + error banners ([0cfa4bd](https://github.com/sound-barrier/recall/commit/0cfa4bdc80628dacce46b46ee63ab269d0c373eb))
* **app:** group App-shell components under components/app/ ([0a39824](https://github.com/sound-barrier/recall/commit/0a3982480c509fbacbb58a4bb94b495466e8a43b))
* **app:** masthead reads stores + boot coordinator → useAppBoot ([c75e2ec](https://github.com/sound-barrier/recall/commit/c75e2ec5f943e8509f02248146d47dfd8b259208))
* **app:** move modal open-flags into the UI store; App ≤200 lines ([9e03542](https://github.com/sound-barrier/recall/commit/9e03542c4dbac4ce3fdef760871d9c5138da897d))
* **app:** SystemAlertBanner + ErrorBanner read stores + self-gate ([5f9a99d](https://github.com/sound-barrier/recall/commit/5f9a99d5735418ab02bfbd8af8da9fe5dcd4738e))
* **app:** UpdateReminderBanner owns the reminder feature via the store ([22d6330](https://github.com/sound-barrier/recall/commit/22d63309f0dbb58ad9769b815071438e6f192db7))
* **e2e:** consolidate the real-server specs ([8268e24](https://github.com/sound-barrier/recall/commit/8268e24dc155bcf54d345f094b748aafbfe90bca))
* **e2e:** split match-detail-panel spec by concern ([8c42560](https://github.com/sound-barrier/recall/commit/8c425603e6eca887d818e1efead93cc60c091bcd))
* **ingest:** IngestView reads stores — drop its 14 props + 6 emits ([8cf8168](https://github.com/sound-barrier/recall/commit/8cf81689d91f25f37dcc36d47bd6d0ff0d398af7))
* **ingest:** ParseStatusBar reads the parse lifecycle from the stores ([d68bfbc](https://github.com/sound-barrier/recall/commit/d68bfbc19a9e2ac7a706af308af6708e7b0f8d9f))
* **matches:** give the narrow filter types + state factory their own home ([b9d2d25](https://github.com/sound-barrier/recall/commit/b9d2d25df4c72692a0059af80519589bcab07c2d))
* **matches:** make useMatchActions stateless + store-reading ([6983bbf](https://github.com/sound-barrier/recall/commit/6983bbffdb10666d55446f81b34330f4bb2c8296))
* **matches:** MatchDetailPanel reads stores — drop 15 props + 17 emits ([e00f338](https://github.com/sound-barrier/recall/commit/e00f33870f02ac11d5296fd8b61947cd6746f0c9))
* **matches:** MatchesView reads stores — drop its prop + 14 mutation emits ([0a586d2](https://github.com/sound-barrier/recall/commit/0a586d2ccdc335beb4d403746a82b65e87e6b6ef))
* **matches:** type enterEditMode as MouseEvent | KeyboardEvent ([21f1ce3](https://github.com/sound-barrier/recall/commit/21f1ce34e6baa1fe0b57e8199bbc3e2503d431de))
* **settings:** SettingsView reads stores — drop its 54 props + 25 emits ([6369f50](https://github.com/sound-barrier/recall/commit/6369f504c9c75ab0b26c2e5a36225f463146256e))
* **styles:** drop the dead .matches-view view-fade-in selector ([c7f2ae9](https://github.com/sound-barrier/recall/commit/c7f2ae937c895db6cee4128b179265b3d33fb3e0))
* **unknown:** UnknownMapsView reads stores — drop cardState + 3 props + 4 emits ([0aac1b4](https://github.com/sound-barrier/recall/commit/0aac1b4233e5a7f5f4037f20b3b62a2a499adb82))


### Documentation

* add TECHNICAL_DEBT.md (app.css extraction + accepted-decision log) ([81944c3](https://github.com/sound-barrier/recall/commit/81944c3c2c2ff4f8c8ad4dac2d353223a8aba67b))
* app.css extraction likely not applicable — selectors are genuinely shared ([26d8043](https://github.com/sound-barrier/recall/commit/26d8043a8e40665df040017a1b88368251247854))
* codify the Vue 3 + Pinia thin-shell architecture as desired ([b237dce](https://github.com/sound-barrier/recall/commit/b237dce469453b1a5ab3f098c6e482aa411cf78c))
* **frontend:** App.vue is ~70 code lines now — chrome + overlays read stores ([3e0c5cd](https://github.com/sound-barrier/recall/commit/3e0c5cd4927ec7683405bbf6591b8cda5abba459))
* **frontend:** note the components/app/ shell folder in the layout guide ([1cdd863](https://github.com/sound-barrier/recall/commit/1cdd8630447556b9413e0d24cae0ec9bd2b79034))
* **frontend:** replace the "no Pinia" stance with the store architecture ([8db7166](https://github.com/sound-barrier/recall/commit/8db7166b1162f18ab2d13d50fbbb1edf8c5f5450))
* **parser:** drop the last two brittle parser.go:NNNN comment refs ([a910adf](https://github.com/sound-barrier/recall/commit/a910adfbe941b308b4c62fcea350ae5024df4af8))


### Build & Packaging

* **deps:** override js-yaml to 4.2.0 (security) ([072be4a](https://github.com/sound-barrier/recall/commit/072be4abfc1f3e8abcf751800f6fae14dc1d18a4))


### CI

* hard-fail the CI run on any unit-test failure ([3625633](https://github.com/sound-barrier/recall/commit/36256336c91bc39c99bbcd90b74eafdf6c2e34e0))


### Tests

* **app:** make App.test '@/api' assertions fork-count robust ([d8903b6](https://github.com/sound-barrier/recall/commit/d8903b65008170de1969ca7410672fbab795a428))
* **app:** reset modules in mountApp so store @/api mocks apply ([fd8804c](https://github.com/sound-barrier/recall/commit/fd8804cde2acada75d6f300c7ee1c329adf702c2))
* **db:** de-flake the concurrent read/write test under -race ([2043b51](https://github.com/sound-barrier/recall/commit/2043b51b3f4d8c3695667f9bd79972fdde39c085))
* **e2e:** a newly-added hero/map flows end-to-end via a mocked update ([f649d01](https://github.com/sound-barrier/recall/commit/f649d010a498d1846720b1ba6a3be779e58d3d25))
* **e2e:** accept 3 AI-finding suggestions, reject the broken one ([34e6751](https://github.com/sound-barrier/recall/commit/34e6751aa782bdef0b8e41077db0c2312cac48e4))
* **e2e:** edited OCR match survives a backup round-trip ([fb6a01e](https://github.com/sound-barrier/recall/commit/fb6a01e813888e9555a64e4ccf0eb49c5db2587f))
* **e2e:** exclude reserved placeholder rows from top-N widget li counts ([09e9bb6](https://github.com/sound-barrier/recall/commit/09e9bb62299242894cc02f9af2a847f883e75178))
* **e2e:** export a mixed match set to CSV (override-over-OCR) ([e1e2ddf](https://github.com/sound-barrier/recall/commit/e1e2ddf73ad9abef072a835a7307bc24bb80f0c1))
* **e2e:** settle the view fade before axe samples (de-flake) ([595488c](https://github.com/sound-barrier/recall/commit/595488cb255aeb16055535500e0cf59e5f5c04e7))
* **stores:** unit-test the consequential store logic the migration unlocked ([9803cd3](https://github.com/sound-barrier/recall/commit/9803cd384f9783e253c29b2ec0162152a5307455))
* **ui:** drop the backgroundFrozen getter tests ([e3501b9](https://github.com/sound-barrier/recall/commit/e3501b9c2f63cfc166bc4bf9e6ea877e942b0dfb))
* **ui:** restore the backgroundFrozen tests — they carry real value ([a1fedf4](https://github.com/sound-barrier/recall/commit/a1fedf4c73a62351792b338f9eeeb6cdcb1b017a))

## [0.17.1](https://github.com/sound-barrier/recall/compare/v0.17.0...v0.17.1) (2026-06-17)


### Bug Fixes

* **api:** reject out-of-range manual-match rank values ([5b5967d](https://github.com/sound-barrier/recall/commit/5b5967d5e8c379cbd80748adcdb2e973d1065144))
* **api:** validate match-input numeric ranges and map/hero roster ([6f54da0](https://github.com/sound-barrier/recall/commit/6f54da04c5ce0e45c2f258c8790f4feb2c426c30))
* **export:** include the user-override + sidecar layer in backups ([02682ab](https://github.com/sound-barrier/recall/commit/02682ab92b456d0afb8817064258dacec7af90ac))
* **export:** include the user-override layer in CSV-ZIP backups ([d3bf06e](https://github.com/sound-barrier/recall/commit/d3bf06e4f7dc0fa95eb3da7206b554fbed21f757))
* **matches:** client-side validation for stat edits and manual rank ([e08a19d](https://github.com/sound-barrier/recall/commit/e08a19d3d335bcb2fcd026918ec4c4bdfec495fc))
* **profile:** move the user-override layer across profiles ([a8cb871](https://github.com/sound-barrier/recall/commit/a8cb8717d45ac7415c598e34377e72c33a4d639e))


### CI

* **coverage:** show the Integration (e2e) coverage delta vs main ([94e1713](https://github.com/sound-barrier/recall/commit/94e1713b5786a91e76206eca1fb974bb20956ec5))
* **schemathesis:** exclude the dev-only seed endpoint from fuzzing ([e4db150](https://github.com/sound-barrier/recall/commit/e4db1503992f81f1a9aca45d765e0ffcc59b4a71))


### Tests

* **e2e:** drive the real Tesseract parse pipeline (golden screenshot) ([c77e4bf](https://github.com/sound-barrier/recall/commit/c77e4bfa1b4f219fb15121ffcbd6c767cd2204e5))
* **e2e:** real-server export/import backup round-trip ([7c5ac00](https://github.com/sound-barrier/recall/commit/7c5ac00440a7a62bd5f2aee47122526658e92975))
* **e2e:** real-server input-validation paths (400/409) ([6e64dd2](https://github.com/sound-barrier/recall/commit/6e64dd299249e4f986cef10f1ec54454424dd6f8))
* **e2e:** real-server match round-trips behind a dev-only reset seam ([7e3e801](https://github.com/sound-barrier/recall/commit/7e3e80165abe9490a292e681bd5deaa91e1d2ee0))
* **e2e:** real-server profile lifecycle + cross-profile move ([919d7b1](https://github.com/sound-barrier/recall/commit/919d7b1e18232d43f51503556ec7232d240665e2))
* **e2e:** real-server system flows (review, ignored, exports) ([c5d8bb8](https://github.com/sound-barrier/recall/commit/c5d8bb8de702967e574b91ef87d4a77e15513e9b))

## [0.17.0](https://github.com/sound-barrier/recall/compare/v0.16.1...v0.17.0) (2026-06-16)


### ⚠ BREAKING CHANGES

* **api:** `PUT /api/v1/matches/queue-type` is now `PUT /api/v1/matches/queue`.

### Refactors

* **aggregate:** extract fold sort + derived fields (gocyclo 17→8) ([a80a7a1](https://github.com/sound-barrier/recall/commit/a80a7a1c3107e1ad2eb80232deee699867e34140))
* **api:** rename bulk queue route to /matches/queue ([e48787b](https://github.com/sound-barrier/recall/commit/e48787bf3dd8ddbdbbc4eeb4325b5eab560c03ad))
* **app:** extract card-focus into useCardFocus (Q13) ([124272a](https://github.com/sound-barrier/recall/commit/124272a2d809e662223d3322d9b4df8251f84f62))
* **app:** extract useExportBundle (Q13) ([cda93c8](https://github.com/sound-barrier/recall/commit/cda93c873d2b18b13c808a37c82f36fc209e5a11))
* **app:** extract useIgnoredScreenshots (Q13) ([f8cfa46](https://github.com/sound-barrier/recall/commit/f8cfa4648705eaecfc522b06e6e88ffc1f3e73b1))
* **correlate:** extract closest-per-key scan (gocyclo 16→9) ([0a0b2e4](https://github.com/sound-barrier/recall/commit/0a0b2e4e9a50e957d5d567b48bf5d1462eafa0f5))
* **correlate:** extract SR + heroes-played merges (gocyclo 17→2) ([7ffa6c3](https://github.com/sound-barrier/recall/commit/7ffa6c391840c68e79f4566c7f8b9581d69a011b))
* **db:** extract re-aggregation helpers (gocyclo 16→6) ([298b707](https://github.com/sound-barrier/recall/commit/298b707b5fb0877b09c5563ceada4e0bd52aec4a))
* **db:** extract user-match child inserts (gocyclo 18→8) ([8623b1e](https://github.com/sound-barrier/recall/commit/8623b1ec641dba6f254ae32eef669bba543a00dd))
* **db:** split domain types into store_types.go (Q16) ([6c30f0e](https://github.com/sound-barrier/recall/commit/6c30f0e930d01bb2d5b5d8b7628dea04de43e528))
* **matches:** collect cross-cluster leaves into shared/ ([cbd840d](https://github.com/sound-barrier/recall/commit/cbd840d4e794e454c8b5e7f710cc0d5dd14295d1))
* **matches:** sub-group manual match entry into manual/ ([9b7bca1](https://github.com/sound-barrier/recall/commit/9b7bca1862141384ca15226e89e36da883c3e695))
* **matches:** sub-group the Campaign Log into timeline/ ([bb0cea4](https://github.com/sound-barrier/recall/commit/bb0cea431daf00c6a218fa2c38e9a8c67e67d55e))
* **matches:** sub-group the detail-panel cluster into detail/ ([1d3b646](https://github.com/sound-barrier/recall/commit/1d3b6461ebd90b5175d3e7830cafdda054abe6e2))
* **matches:** sub-group the dossier cluster into dossier/ ([4f4abcc](https://github.com/sound-barrier/recall/commit/4f4abcc4e84175cf53f3e3e4d1217a3c6338f6b9))
* **matches:** sub-group the members-list cluster into list/ ([f0417f2](https://github.com/sound-barrier/recall/commit/f0417f22ffbf9bd7d50dab839abb07b5e353cbac))
* **matches:** sub-group the narrow panel into narrow/ ([4b8a18e](https://github.com/sound-barrier/recall/commit/4b8a18ed150b50833f81b9bd7817459017c014da))
* **matches:** sub-group the pivot cluster into matches/pivot/ (Q14) ([f3f19f9](https://github.com/sound-barrier/recall/commit/f3f19f91c076c68855401258a89f334a0c7a6d74))


### Documentation

* make the README gamer-facing; move internals to ARCHITECTURE.md ([20401ac](https://github.com/sound-barrier/recall/commit/20401ac78c456d5cbfadf042d090ef74d2ba11de))
* **review:** drop paid-down items, keep only open work ([796851c](https://github.com/sound-barrier/recall/commit/796851c94d5fa118c983f1291f08360c8a161cd8))
* **review:** mark Q14 done — full matches/ carve into 8 folders ([59eb70d](https://github.com/sound-barrier/recall/commit/59eb70d434226540fdd1a1412e16d50a86a5e9ab))
* **review:** record Q13 (3 composables) + Q14 (pivot/) partial paydown ([bb6e4db](https://github.com/sound-barrier/recall/commit/bb6e4dba2d112c03a8d23c124c514eb6cfefb8c9))
* **review:** record Q15 engine-complexity + Q16 store-split paydown ([6c0d143](https://github.com/sound-barrier/recall/commit/6c0d1437a1a95cd0902bc3193cf04a6045086a27))


### CI

* render PR coverage comment after CI+E2E via workflow_run ([c1f7db3](https://github.com/sound-barrier/recall/commit/c1f7db3dc03b379dbf566bd81849e02ee0b6c42e))

## [0.16.1](https://github.com/sound-barrier/recall/compare/v0.16.0...v0.16.1) (2026-06-16)


### Features

* **matches:** vim motions, Narrow Tab-to-toggle, refreshed cheatsheet ([300558a](https://github.com/sound-barrier/recall/commit/300558a3c48eb28360ffb7f8ccebadb71ac22fe6))


### Documentation

* **e2e:** document unit vs integration coverage ([9e32336](https://github.com/sound-barrier/recall/commit/9e32336d34e69c4e55a53fb04fd6002ad54ef0cf))


### Build & Packaging

* **e2e:** collect Go + frontend integration coverage ([4679c96](https://github.com/sound-barrier/recall/commit/4679c962e300ce5a29096e0e691aae74dec040e8))
* migrate from make to task + mise toolchain ([555355d](https://github.com/sound-barrier/recall/commit/555355d8991350ac0113c3e2a39ba1fb0523c748))


### CI

* **e2e:** upload + report integration coverage ([a143d39](https://github.com/sound-barrier/recall/commit/a143d39cae20498f3472c4b92c773cf5d434b3a0))

## [0.16.0](https://github.com/sound-barrier/recall/compare/v0.15.0...v0.16.0) (2026-06-16)


### Features

* **aggregate:** overlay user overrides + synthesize manual matches ([474f9e5](https://github.com/sound-barrier/recall/commit/474f9e5789ff4760c8be58e361cc2c18911ee3db))
* **api:** expose manual-create + edit / reset match endpoints ([b8fbfb8](https://github.com/sound-barrier/recall/commit/b8fbfb8755a14489d81ec4941a55bd7e794189f2))
* **api:** record a leaver on hand-entered matches ([67cba60](https://github.com/sound-barrier/recall/commit/67cba60c916e27d13c5f4c19247cf302f8ee18b2))
* **app:** add edit / reset / manual-create match methods ([37d3257](https://github.com/sound-barrier/recall/commit/37d3257067c223e5f7e042e920b68ff003f72aab))
* **db:** add user-data override layer for edits + manual matches ([468fd55](https://github.com/sound-barrier/recall/commit/468fd55770066012ce10dcc07a222c506b56e6b8))
* **fixtures:** seed edited + manual matches for both personas ([a60fa47](https://github.com/sound-barrier/recall/commit/a60fa4749d010cbfea1252a9a4666eee47a44de0))
* **matches:** add drag-and-drop pivot view to the data table ([ab0a40a](https://github.com/sound-barrier/recall/commit/ab0a40acfc2f78577a91e8e4d62aafd9d71e1b53))
* **matches:** add flat one-row-per-match CSV export helper ([b382c12](https://github.com/sound-barrier/recall/commit/b382c12a7279bd41cf14d54d00ad39996d38c28c))
* **matches:** add manual match-entry modal + toolbar entry point ([774c8e8](https://github.com/sound-barrier/recall/commit/774c8e8976ebb5791d8d536c53a7f016071f121d))
* **matches:** add provenance badge (OCR / Edited / Manual) ([093d8e4](https://github.com/sound-barrier/recall/commit/093d8e42fc07076da3e4d0e4563350962bc63fe6))
* **matches:** add pure pivot engine for the matches set ([ad804eb](https://github.com/sound-barrier/recall/commit/ad804ebff016afb7844b4c0eddc6ccdf75fbfb18))
* **matches:** add replay code, notes, tags & group to Add-match ([e08bcdb](https://github.com/sound-barrier/recall/commit/e08bcdb6fef5085856da7292d7986a9335746555))
* **matches:** auto-highlight the first map/hero typeahead match ([57dcdaa](https://github.com/sound-barrier/recall/commit/57dcdaa54a492cb2f4467d8ab5d24180099e38ac))
* **matches:** collapse grouped sections in the cozy/compact list ([2402249](https://github.com/sound-barrier/recall/commit/24022495a3d9df2c7e1b22224b1524ad45d0cf8d))
* **matches:** export selected matches to a flat CSV ([cbfaca8](https://github.com/sound-barrier/recall/commit/cbfaca8502b1bd62ebcfbb9e111434fd84d5a3d8))
* **matches:** filter the set by provenance ([728dd73](https://github.com/sound-barrier/recall/commit/728dd738ca1850e8b2591ed5fb4a032df1339c70))
* **matches:** group the cozy/compact list by provenance ([9e56580](https://github.com/sound-barrier/recall/commit/9e5658089e8471f30ecd93989a11398df02b0c79))
* **matches:** inline-edit combat stats with ✎ revert + reset to OCR ([3f15819](https://github.com/sound-barrier/recall/commit/3f15819e926e9b8549b1503c852db7218d62e545))
* **matches:** keep modals open on in-field Esc ([d1cd4af](https://github.com/sound-barrier/recall/commit/d1cd4af01627712541159f31f07e705b940bea84))
* **matches:** prefix-match the map, hero, and tag typeaheads ([45b4abd](https://github.com/sound-barrier/recall/commit/45b4abdf1e5272ee9f78a6738654fe3c096242eb))
* **matches:** restyle Add-match modal — popup, combobox pickers, required * ([b913c73](https://github.com/sound-barrier/recall/commit/b913c73e54e1ab865856ae6ade5c013cad1d28ed))
* **matches:** restyle the manual-entry modal to match Filter matches ([9053b2d](https://github.com/sound-barrier/recall/commit/9053b2d4133801152dd7bac63bc303220e0d36a2))
* **matches:** split mode/queue and E/A/D into own table columns ([4ffd6ec](https://github.com/sound-barrier/recall/commit/4ffd6ecab1f77421ec05a2abfef9e085b4821fe0))
* **matches:** surface provenance in columns, on hover, and in the panel ([0bb36cc](https://github.com/sound-barrier/recall/commit/0bb36ccfd97c6a122d27cef6dbcc99a11d0876d4))
* **matches:** Tab-complete typeahead + no autocorrect on comboboxes ([3eb019c](https://github.com/sound-barrier/recall/commit/3eb019cc2831b3416100eefea8c44db8323804a2))


### Bug Fixes

* **api:** align manual-heroes + MatchAnnotation schema with the server ([e97e854](https://github.com/sound-barrier/recall/commit/e97e85435e9ababfaa140729c70353815696b5b6))
* **api:** bound manual + override inputs to match MatchResult ([35ae2a4](https://github.com/sound-barrier/recall/commit/35ae2a4f70da7759c840ad09b51332b90065c011))
* **db:** keep the default screenshots-dir row on Clear ([047edea](https://github.com/sound-barrier/recall/commit/047edeac2fc038c1b21888776617804db728bfc0))
* **matches:** keep the detail panel on its own layer (WebKit vanish) ([3bfabb5](https://github.com/sound-barrier/recall/commit/3bfabb5b0c9dfb6b50edf78ec2750e6afe1869c8))
* **matches:** make pivot filter feedback unmistakable ([272bef3](https://github.com/sound-barrier/recall/commit/272bef3adf5c2a7978d790249270cc2f327f48de))
* **matches:** pivot filter ticks were visually stuck ([b37e817](https://github.com/sound-barrier/recall/commit/b37e817dab9929957bac6e850e191ae82837017b))
* **matches:** pivot menu swallowed clicks in WKWebView ([b105603](https://github.com/sound-barrier/recall/commit/b1056034cce99bec8c09b63644f73264ccc18cdc))
* **matches:** require a single role for role-queue manual entry ([48c2aab](https://github.com/sound-barrier/recall/commit/48c2aabf537a5b5bab6cbb33b6bec3dc9e7c798d))
* **matches:** surface leaf provenance in the hover card, not a title ([ab6d225](https://github.com/sound-barrier/recall/commit/ab6d225b7d2baac00cbe20d25b5aa9f354752dda))


### Documentation

* document match editing, manual entry, and provenance ([6abcc3d](https://github.com/sound-barrier/recall/commit/6abcc3de4464845ff9b1b13057b1f9fef7e56f7b))


### Build & Packaging

* **bundle:** raise total JS/CSS budgets for editable + manual matches ([fee3116](https://github.com/sound-barrier/recall/commit/fee3116d3461fba30471ff58c23e468114042404))


### Tests

* **matches:** cover pivot filter checklist + clarify its label ([bb764cc](https://github.com/sound-barrier/recall/commit/bb764cc2e92ab04d510eee44ef045833f60c5fce))
* **matches:** e2e for split columns, pivot view & CSV export ([87e0f88](https://github.com/sound-barrier/recall/commit/87e0f8809f6713a31a68486c513de51eef53481e))
* **matches:** update sort-popover level count for split columns ([269e6fb](https://github.com/sound-barrier/recall/commit/269e6fbd56009787a25dd91627ad02520d4e9d94))


### Chores

* cut v0.0.16 ([bbf20ad](https://github.com/sound-barrier/recall/commit/bbf20ad09c9713810390fe5667a2d748d2d34939))

## [0.15.0](https://github.com/sound-barrier/recall/compare/v0.14.2...v0.15.0) (2026-06-15)


### ⚠ BREAKING CHANGES

* **db:** parser-scalar columns become NOT NULL DEFAULT ''. Pre-1.0 schema is applied verbatim on store open with no migration — wipe the dev DB and relaunch (single user; no data migration needed).

### Features

* **matches:** Excel-style Custom Sort dialog for the Data table ([c3dde73](https://github.com/sound-barrier/recall/commit/c3dde7365ff20f9c21ba1bb92db2c70283652cd8))
* **matches:** multi-column sort for the Data-density table ([a6f36d7](https://github.com/sound-barrier/recall/commit/a6f36d7f5d5a37f06160e2da47dfdb7c3c4d842d))
* **parser:** capture the full hero roster from the PERSONAL sidebar ([d6093cf](https://github.com/sound-barrier/recall/commit/d6093cf2d302f86a9373b6131ea62248bb6aa628))
* **parser:** recognize the PERSONAL All Heroes view as skip-only ([9033156](https://github.com/sound-barrier/recall/commit/90331568e669b3e55aaaf316b89f60a403704df7))


### Bug Fixes

* **db:** store empty parser scalars as '' not NULL ([d54eb30](https://github.com/sound-barrier/recall/commit/d54eb3064c0056cffd7192728f32d78c49119fdf))
* **matches:** order Hero x Game Mode heatmap alphabetically ([4c9e1d5](https://github.com/sound-barrier/recall/commit/4c9e1d5b6cb97744c98cfc90ba59f4ad562ca548))
* **parser:** anchor personal stat values on AVG-per-10-min ([37560d7](https://github.com/sound-barrier/recall/commit/37560d76210e7f1505ec62ef9250a7edc254e2a0))
* **parser:** correctly parse the competitive demotion screen ([2748123](https://github.com/sound-barrier/recall/commit/2748123efc9a24cdd88dcb9420644b0d8b494823))
* **parser:** keep 3-char abbreviation prefixes in PERSONAL labels ([c219ab6](https://github.com/sound-barrier/recall/commit/c219ab6ccc360925f2363c6c91cab5652cc1c805))
* **parser:** omit unknown percent_played for name-only PERSONAL heroes ([6e57eaf](https://github.com/sound-barrier/recall/commit/6e57eafced79b20aa6943f97ee5637dead2786f6))
* **parser:** recover bracket-mangled performance totals ([3347707](https://github.com/sound-barrier/recall/commit/33477077d68a26339f29874a4fb47e0db9539a54))
* **parser:** recover PERSONAL cells with letter-mangled values ([60eb90f](https://github.com/sound-barrier/recall/commit/60eb90fb2e467f8b0f63e565137d09058bcdef89))
* **parser:** recover the rank gain pill at 1080p ([347d40d](https://github.com/sound-barrier/recall/commit/347d40de9d5843c40c63223d856645fa1a4cc251))
* **parser:** snap hero-ability stat labels to canonical keys ([02cf677](https://github.com/sound-barrier/recall/commit/02cf6777749a3d20f8fc0a224055f7fde4e9592b))


### Documentation

* rank fixtures in the README gallery + summary/personal coverage ([f99ed38](https://github.com/sound-barrier/recall/commit/f99ed386884569572f81d3f07034f0f0c563e819))


### Build & Packaging

* **ci:** raise total-JS bundle budget to 512000 for multi-sort ([a9299a4](https://github.com/sound-barrier/recall/commit/a9299a4a670305bba11f1a7af38b82f1a11f8ddf))
* **deps-dev:** bump the npm-deps group in /frontend with 7 updates ([478d1e9](https://github.com/sound-barrier/recall/commit/478d1e9a8c531981edec35ba9f2f43e08545474f))
* **deps:** bump the go-deps group with 2 updates ([dc130c4](https://github.com/sound-barrier/recall/commit/dc130c42fa494dc9d18559450171fe571bba128c))


### Tests

* **app:** cover the complete open-queue match correlation ([069a9f7](https://github.com/sound-barrier/recall/commit/069a9f7469c61dd35c699ea8d9d6b8d6085b7e3c))
* **app:** cover the parse pipeline + match reads (71-&gt;76%) ([e1d9079](https://github.com/sound-barrier/recall/commit/e1d90794d7da8c5af85dcb326352fe4664ad76c8))
* **db:** cover untested SQLStore methods (62-&gt;75%) ([495f4af](https://github.com/sound-barrier/recall/commit/495f4af6b267e3e2f2004d0faa3c18a3ce6ab7b5))
* **frontend:** unit-test the narrow filter predicates ([1f08fef](https://github.com/sound-barrier/recall/commit/1f08fefd693b3a18d66a407d986c44ff820cd2e1))
* **parser:** add 3-hero SUMMARY + Wuyang PERSONAL golden fixtures ([5d27787](https://github.com/sound-barrier/recall/commit/5d27787d17d178c89bbf8fe082033b23de18dc33))
* **parser:** add gen-goldens tool + cross-tool audit fixtures ([3c42a2a](https://github.com/sound-barrier/recall/commit/3c42a2aedab1cae999a60e0a29f6b041a34e0eb6))

## [0.14.2](https://github.com/sound-barrier/recall/compare/v0.14.1...v0.14.2) (2026-06-14)


### Refactors

* **aggregate:** extract read-time aggregation into pkg/aggregate ([48af6d1](https://github.com/sound-barrier/recall/commit/48af6d1400dba74ea33979d575898bf626d5c951))
* **components:** group flat dir into feature subfolders ([8b1d2a7](https://github.com/sound-barrier/recall/commit/8b1d2a7138d80e642a79b1726a8dea84ce428499))
* **composables:** group flat dir into feature subfolders ([390885a](https://github.com/sound-barrier/recall/commit/390885a70daafb2db18a5a6dfc736d1aeb925b69))
* **correlate:** extract correlation engine into pkg/correlate ([c6e271d](https://github.com/sound-barrier/recall/commit/c6e271d61292598ca0cfd3d57c911c4a056112d3))
* **fixtures:** extract dev/seed generator into pkg/fixtures ([3e5e865](https://github.com/sound-barrier/recall/commit/3e5e8653ef91b71a97074b8008b8c4002bfd525b))
* **frontend:** adopt @/ alias for all intra-src imports ([4a4a379](https://github.com/sound-barrier/recall/commit/4a4a3798a0b0670abe0ddc506be8317c2dbcaff3))
* **match:** extract match-key identity into pkg/match ([92397de](https://github.com/sound-barrier/recall/commit/92397de25ad94fe721b4b3edd36744bbe15e573a))
* **match:** fold search-query into src/match/ ([5ee1549](https://github.com/sound-barrier/recall/commit/5ee15496e8ed83dd761479cdad8815ca886fe5f9))
* **match:** group match-*.ts helpers into src/match/ ([d7a95d8](https://github.com/sound-barrier/recall/commit/d7a95d864a26aaf19bec1907a8765374b10f6b51))
* **match:** move MatchRecord + domain types into pkg/match ([884bf55](https://github.com/sound-barrier/recall/commit/884bf55d264505122b622bbcb2c0565d03ad3b25))
* **probe:** extract screenshots-folder detection into pkg/probe ([b43fb97](https://github.com/sound-barrier/recall/commit/b43fb97ad4325f8110531fd3d62f35612bb16d9e))


### Documentation

* add package & directory size guidance (cohesion over count) ([56198c3](https://github.com/sound-barrier/recall/commit/56198c339bb6d7caef34c2009709b4305f499834))
* **frontend:** document @/ alias and bucketed component layout ([0d9700b](https://github.com/sound-barrier/recall/commit/0d9700baf01c3376183c1c2ce869c38b60ae9f4d))
* **frontend:** mark composables grouped into feature folders ([c38e5b7](https://github.com/sound-barrier/recall/commit/c38e5b746c970ac4825c273d801e9f266cb854fe))
* point pure-helper references at the src/match/ folder ([d39def6](https://github.com/sound-barrier/recall/commit/d39def6049f51424713c93b7b95d376f561247ca))
* require compile-time interface-compliance assertions ([b77277e](https://github.com/sound-barrier/recall/commit/b77277e00ca2315e22d8272cc47610b13accb267))


### Build & Packaging

* **frontend:** add @/ path alias for src/ imports ([b461684](https://github.com/sound-barrier/recall/commit/b4616845b27fc4cf4961632108aa7e7483a28d9c))

## [0.14.1](https://github.com/sound-barrier/recall/compare/v0.14.0...v0.14.1) (2026-06-14)


### Features

* **app:** SeedProfile + on-demand SeedTestProfile handler ([f9cf3c2](https://github.com/sound-barrier/recall/commit/f9cf3c2c48b57d40c7f5d86c255a947fd2dcc121))
* **onboarding:** seed + switch into the sample "test" profile, ending the tour there ([7449036](https://github.com/sound-barrier/recall/commit/74490369ed06fde6d7611f5f31423359bb585c32))


### Bug Fixes

* **app:** surface previously-swallowed settings/store/reload errors ([8bfb794](https://github.com/sound-barrier/recall/commit/8bfb7940c5f2e3ba4abd8f27b77ff097c49d4bce))
* **scripts:** cd the stack helpers to the repo root, not scripts/ ([4e96f32](https://github.com/sound-barrier/recall/commit/4e96f32811072b5f5c4a0cebad3d4d8de19bc25a))
* **scripts:** let shellcheck follow externally-sourced libs ([f4cd350](https://github.com/sound-barrier/recall/commit/f4cd350e658abec9a9ae7fa11060d69bf63ed8e1))
* **scripts:** point tour-test.sh at the real repo root ([c9b05e6](https://github.com/sound-barrier/recall/commit/c9b05e607f409d1e3c3bef9c04ce69e3b3fc9dbe))


### Refactors

* **app:** decompose CheckForUpdate into fetch/compare helpers ([f59ba92](https://github.com/sound-barrier/recall/commit/f59ba92ba2a71ffbb4aebf020a4d743749d9ed8d))
* **app:** decompose ExportBundle into phase helpers ([4600ac0](https://github.com/sound-barrier/recall/commit/4600ac0fe1e4c7fdf2d5282f839dec81a8e40d44))
* **app:** decompose GenerateMatchFixture into phase helpers ([c32f5d1](https://github.com/sound-barrier/recall/commit/c32f5d1763787beb869a194e13bd72be3988f30b))
* **app:** decompose importDataCSV; share parent-upsert with JSON path ([7d116b0](https://github.com/sound-barrier/recall/commit/7d116b0691b35b903c48bd509776a0baa57765ba))
* **app:** decompose importJSONv1 into validate/clear/import helpers ([2ad026e](https://github.com/sound-barrier/recall/commit/2ad026e5df698090100a8f7505fbd0b604a35d62))
* **app:** decompose matchByEAD into scan/sort/resolve helpers ([920cdc8](https://github.com/sound-barrier/recall/commit/920cdc805247760b27c4a99e064452487c2f064a))
* **app:** decompose MoveMatches into validate/load/phase helpers ([e08d40c](https://github.com/sound-barrier/recall/commit/e08d40ca4f67f051eef1256be7b521681cc36d96))
* **app:** decompose ValidateBundle into per-check helpers ([a62de31](https://github.com/sound-barrier/recall/commit/a62de314b60d931daa27055e5436852849fbea74))
* **app:** drop unreachable post-Startup wiring assertion ([49ec3c2](https://github.com/sound-barrier/recall/commit/49ec3c23c192940ad0adadf156cf0d85b82fb1e9))
* **app:** extract collectViewsForKey + sidecars from aggregateMatchKey ([8aa0ce9](https://github.com/sound-barrier/recall/commit/8aa0ce937418fde82022f1a27502f3d1ef6995cd))
* **app:** extract parseRunState from runClaimedParse; drop dead value ([4e500a3](https://github.com/sound-barrier/recall/commit/4e500a32fa13ed156b587ad544e433340e89b10c))
* **app:** extract resolveScreenshotPath from ScreenshotHandler ([23fa11f](https://github.com/sound-barrier/recall/commit/23fa11f956c6c281e7b2ed9f4c92a385fa8611fd))
* **app:** lift ensureCoverage's shared state into coveragePatcher ([46c1df3](https://github.com/sound-barrier/recall/commit/46c1df3dc3a08db0752074a6ab778d737aca150f))
* **app:** roll the synthetic-match date window off time.Now ([8faca58](https://github.com/sound-barrier/recall/commit/8faca5827e4d9ad2faedac22713a12b4e577c632))
* **app:** split aggregate.go by concern ([68eb03a](https://github.com/sound-barrier/recall/commit/68eb03af0cd7e23abd1e2e8c1651779d201c0b05))
* **app:** split correlation.go by concern ([04f04da](https://github.com/sound-barrier/recall/commit/04f04da89410235aaf9cf6a0c690f9c99f8c16db))
* **app:** split export_csv.go by concern ([88f3cee](https://github.com/sound-barrier/recall/commit/88f3cee7184d6d9e5ce113047c6166a61b31e413))
* **app:** split fixtures.go by concern ([cac8f26](https://github.com/sound-barrier/recall/commit/cac8f265c8b61a74677f9432f0f8ab1db4eca747))
* **app:** split pickHero into per-style methods ([3cd18c2](https://github.com/sound-barrier/recall/commit/3cd18c227189c4a034e5bb3ff64284732cdd5741))
* **app:** split Startup into phase helpers ([9ccae39](https://github.com/sound-barrier/recall/commit/9ccae399dda3dc99d68ad15f248a1c844262871e))
* **app:** split update.go by concern ([64e42cb](https://github.com/sound-barrier/recall/commit/64e42cb508335e30b5afad7f5f2c3a2c4daaa65c))
* **cmd:** extract handlers from the profile/backup/settings routes ([f9b2d87](https://github.com/sound-barrier/recall/commit/f9b2d87d560c5c7acd6f96720012206907c5681e))
* **cmd:** extract match-route handlers from registerMatchRoutes ([ddb53cd](https://github.com/sound-barrier/recall/commit/ddb53cd19e5b7661b4953d29525bf5cb93985a3d))
* **dashboard:** decompose MatchHeroModeBand into drill-nav + levels ([ec92310](https://github.com/sound-barrier/recall/commit/ec92310262a6b043064ec4a7172cb378d8821863))
* **dashboard:** drop unused WINDOW_MONTHS export ([0354dbf](https://github.com/sound-barrier/recall/commit/0354dbfcc9ffe779d0e592940053478eeac340ee))
* **dashboard:** extract shared useWindowMonths composable ([1a9ecd4](https://github.com/sound-barrier/recall/commit/1a9ecd414f88ba85c64f9a841157e2337554a7d9))
* **dbtest:** split fake.go by Store-method domain ([da2f51e](https://github.com/sound-barrier/recall/commit/da2f51eb7386df5760e1f4cc8b89506c24e0d577))
* **detail:** extract useSmoothScroll composable ([9f8c1f7](https://github.com/sound-barrier/recall/commit/9f8c1f71af764776af1bcf7da0457fc82a4b9b6f))
* **dossier:** extract type contract into its own module ([9427a3d](https://github.com/sound-barrier/recall/commit/9427a3d7a37113f9410bd83658cbfd8eb86cfd7e))
* **dossier:** split query-helper tier into sibling composable ([ca038e1](https://github.com/sound-barrier/recall/commit/ca038e16c1c8fb195b6d1526f94dc29ef869de52))
* **ignored:** extract useHoverThumbnail composable ([845a201](https://github.com/sound-barrier/recall/commit/845a2014667b5073a9b0062cfbd41cf3642d5e50))
* **matchcard:** extract annotation editor into a composable ([4a73849](https://github.com/sound-barrier/recall/commit/4a73849b75838894069699113d160fe07c51b8f5))
* **matchcard:** extract MatchHeroesPlayed sub-component ([fa187f3](https://github.com/sound-barrier/recall/commit/fa187f37d32dbe5779ca02eb24cba576865205f5))
* **matchcard:** extract MatchJournal sub-component ([bcb9ffc](https://github.com/sound-barrier/recall/commit/bcb9ffc6763b473086ab7e9fa3f0699334ad0064))
* **matchcard:** extract MatchLeaverChooser sub-component ([7aea795](https://github.com/sound-barrier/recall/commit/7aea7956e0b183f3d90bc08919bd679f3f33ddcf))
* **matchcard:** extract MatchRankBlock sub-component ([52a1849](https://github.com/sound-barrier/recall/commit/52a18498bfcc5216da377eac421b4b13532699ba))
* **matchcard:** extract MatchSources sub-component ([d88f623](https://github.com/sound-barrier/recall/commit/d88f623b79fa74c8636a5f25ce8c80031befa5eb))
* **matchcard:** extract MatchStatusChoosers sub-component ([c2d0a0c](https://github.com/sound-barrier/recall/commit/c2d0a0c54ddec29a678e3f7fc69f1307a43962ed))
* **matches:** decompose MatchesView shell into composables + toolbar ([6352cf9](https://github.com/sound-barrier/recall/commit/6352cf98e266ccdd63a826ce503df4f4f335dacf))
* **matches:** extract MatchesTable from MatchesMembersList ([9296c91](https://github.com/sound-barrier/recall/commit/9296c91e3a1dece5fb8bf16ea159c23742dc859d))
* **narrow:** extract NarrowPresets from NarrowPopover ([c27a8cc](https://github.com/sound-barrier/recall/commit/c27a8cc58531172fb89d974d437aa680f097430b))
* **parser:** decompose findStatColumns into scan/cluster/merge ([f085281](https://github.com/sound-barrier/recall/commit/f085281ab4de1f844664418c3824aeeefd27db34))
* **profiles:** extract useProfileSwitcher composable ([ebf3933](https://github.com/sound-barrier/recall/commit/ebf393366d98fbfd222ca3420cd3267367da59fb))
* **settings:** extract SupportedSourcesRow sub-component ([d933133](https://github.com/sound-barrier/recall/commit/d933133b53d77fa014b8af88fd0ffa054dd25a11))
* **tour:** extract computeCalloutPosition placement solver ([8957a02](https://github.com/sound-barrier/recall/commit/8957a02fd4452fc3879039abeadd0b53159e7b30))
* **unknown:** reuse useHoverThumbnail in UnknownMapsView ([aa0bbbd](https://github.com/sound-barrier/recall/commit/aa0bbbddcb140a1aa3bc11204828a4ba3a938dc6))
* **update:** split UpdateCheckModal game-data logic + diff manifest ([8ebd94d](https://github.com/sound-barrier/recall/commit/8ebd94d1acce8d265fe93dd78f507062d180fbce))


### Documentation

* **claude:** add best-effort file-length guideline (~500 lines) ([d3d8afd](https://github.com/sound-barrier/recall/commit/d3d8afd86baca2ab31922b7a13daed310ae53f83))
* **faq:** explain profiles and how to delete the sample "test" one ([45ed3bb](https://github.com/sound-barrier/recall/commit/45ed3bb38ca2b48e135a4a8af8149ee2acd6f8f5))
* **review:** clear Q3 large TS composables ([5e728ff](https://github.com/sound-barrier/recall/commit/5e728ff56d96b547f54884416f025a98f1aae8fa))
* **review:** clear Q4 and refresh complexity baseline paths ([3ccebae](https://github.com/sound-barrier/recall/commit/3ccebae9da1e924632b879205dc4f100a69ac74c))
* **review:** clear Q6 coverage floor ([2e2a7e7](https://github.com/sound-barrier/recall/commit/2e2a7e7115e391894fed4fdf285edcb8a9e84347))
* **review:** record Q2 outcome (decomposed; two dense shells best-effort) ([0e999be](https://github.com/sound-barrier/recall/commit/0e999bed2d1eb36c789d5359ee264dc5b27c0825))
* **review:** record Q5 done — all Go tests black-box via bridges ([8ead8cd](https://github.com/sound-barrier/recall/commit/8ead8cd6417b55033be6521c413c5a2c80ffd55c))
* **review:** record Q5 outcome (black-box where exported surface allows) ([ccdccb4](https://github.com/sound-barrier/recall/commit/ccdccb4e8b4055ded59274ddd83462f17c488dee))
* **review:** record the CLAUDE.md code-quality audit ([7a508de](https://github.com/sound-barrier/recall/commit/7a508debef5c1b1405b87268ccaf7f853e83eac9))


### Build & Packaging

* **bundle:** bump total JS budget to 498000 for the Q2 composable split ([ea03286](https://github.com/sound-barrier/recall/commit/ea0328601e4c7ce338d199ba129a3b998ca9d500))
* **bundle:** bump total JS budget to 500000 for the card decomposition ([8f1548a](https://github.com/sound-barrier/recall/commit/8f1548a62b92e0cd907e086d63a2d15359da1ddc))
* **bundle:** bump total JS budget to 502000 for the medium SFC trims ([c745e8d](https://github.com/sound-barrier/recall/commit/c745e8db483f4e67c3705f389b3688cd6731786f))
* **bundle:** bump total JS budget to 506000 for the dense-view split ([d71949f](https://github.com/sound-barrier/recall/commit/d71949f051070d9498c49caaa850d619954b3006))
* **lint:** add ruff for Python; clean render-pr-report.py ([e656e8b](https://github.com/sound-barrier/recall/commit/e656e8bf19b19d87b450db72efcf867e081cdba0))
* **lint:** bring initialize.sh + devcontainer under shfmt/shellcheck ([bd60e26](https://github.com/sound-barrier/recall/commit/bd60e2672bf8c9dec32efe98beab6183df1a30e4))
* **lint:** htmlhint the Swagger UI page too, not just the SPA index ([3d26abb](https://github.com/sound-barrier/recall/commit/3d26abbd7c2c5864f129cab194b3b2639a21cc95))
* **lint:** run ESLint over the whole frontend, not just src/ ([3b9eb17](https://github.com/sound-barrier/recall/commit/3b9eb173943375b44ea0967bf4569f538e860437))
* **lint:** stop enforcing YAML line length ([894bc6d](https://github.com/sound-barrier/recall/commit/894bc6d9374b501a22b990402713017c6c64e5e1))


### Tests

* **app:** externalize all 47 test files to package app_test ([85ba341](https://github.com/sound-barrier/recall/commit/85ba34197ead965f1c39ed5736bfaeb7baf82cbe))
* **app:** externalize check-state + match-key tests to package app_test ([1b9b2e9](https://github.com/sound-barrier/recall/commit/1b9b2e9bb7de871736789ec3396b564d98dc0bff))
* bump test-skips allow-list line numbers after externalizing ([6286c7e](https://github.com/sound-barrier/recall/commit/6286c7e0125294048a0974c3845ba88cc6391663))
* **cmd:** externalize HTTP route tests to package cmd_test ([9b3d517](https://github.com/sound-barrier/recall/commit/9b3d51760c25dbb351b9d20b96c61bdfe82970dc))
* **cmd:** externalize middleware + hardening tests to package cmd_test ([8a70a0f](https://github.com/sound-barrier/recall/commit/8a70a0f63068491999a52d7d3cf9845ec7c7baaf))
* **db:** externalize migrate_test to package db_test ([ad79587](https://github.com/sound-barrier/recall/commit/ad79587552a9b5121bf025f0e39a5791ef744e5e))
* **db:** externalize store round-trip tests to package db_test ([7eb595c](https://github.com/sound-barrier/recall/commit/7eb595c541735c766d677aa01d47fc8ea7f1780e))
* **e2e:** hold the SSE mock instance on a static field ([9bc8b47](https://github.com/sound-barrier/recall/commit/9bc8b47604df97f6f1d38db7959c06fb365b5917))
* externalize metrics + applog tests to package &lt;pkg&gt;_test ([f6e8b8d](https://github.com/sound-barrier/recall/commit/f6e8b8d859f5566762a95a867ca445ea56d9e798))
* **parser:** externalize all 13 test files to package parser_test ([0ddb598](https://github.com/sound-barrier/recall/commit/0ddb598fcca3df54751bcc43a89fd726aadd1fbc))
* **tesseract:** cover detectTesseractBinary probe paths ([e33be94](https://github.com/sound-barrier/recall/commit/e33be94e976f5435405524d3da3abff021caef0b))

## [0.14.0](https://github.com/sound-barrier/recall/compare/v0.13.0...v0.14.0) (2026-06-12)


### ⚠ BREAKING CHANGES

* **parse:** POST /api/v1/parses returns 202 the instant the run is accepted (not when it finishes) and returns 409 when a parse is already in flight. Clients must treat parse-complete (SSE) + GET /api/v1/parses/active as the completion/resync signal, not the POST resolving. Pre-1.0, no migration.

### Features

* **dossier:** add mapCounts + recentMatches aggregates ([38f5620](https://github.com/sound-barrier/recall/commit/38f5620f77a91e7be105982ed9160507ced3a991))
* **dossier:** add win-rate-by-teammate widget ([7ec5bf4](https://github.com/sound-barrier/recall/commit/7ec5bf4ec1bfdb0c995edfa39488ca9f06b0dedd))
* **dossier:** scope heroGameModeCounts to a trailing window ([3295f57](https://github.com/sound-barrier/recall/commit/3295f570fd64f03185878c1916d33256fd0681ae))
* **matches:** add teammate (member) narrow filter ([18e217d](https://github.com/sound-barrier/recall/commit/18e217d88251a40d1c9c4a45f100411ec8cd06b7))
* **matches:** data density is a flat sortable spreadsheet in a scroll pane ([33d245b](https://github.com/sound-barrier/recall/commit/33d245b062b8ba2018ce6addf8d1b517670d7e85))
* **matches:** drill-down stack + Go back for the Hero × Game-Mode band ([b8ef752](https://github.com/sound-barrier/recall/commit/b8ef7529a9fb204f396a34fc7127d1359122bccb))
* **matches:** Hero × Game-Mode is a movable, configurable dossier row ([f52988c](https://github.com/sound-barrier/recall/commit/f52988cadad6067df62bc0af8c09495abd2d27bb))
* **parse:** event-driven parseBusy + SSE-drop recovery UI ([b7f02d9](https://github.com/sound-barrier/recall/commit/b7f02d99e89ad98fd12fe00914d391a6bc5f9676))
* **parse:** run parses as a background job + GET /parses/active ([6550cc5](https://github.com/sound-barrier/recall/commit/6550cc58ff4f856fbfaed8878b4b1e80729cc22f))
* **windows:** single Reset-Database.bat to wipe the DB (backs up first) ([ca8fd2c](https://github.com/sound-barrier/recall/commit/ca8fd2c4d8f44978de2ca08fddd9f6aa891c4af4))


### Bug Fixes

* **matches:** data-table sort by match time + most-played hero; year-aware dates ([b4de44e](https://github.com/sound-barrier/recall/commit/b4de44e6b8d1887a4f5326169c08dca0dfdcfc01))
* **matches:** keep the Hero × Game-Mode band a constant height when drilling ([10b1784](https://github.com/sound-barrier/recall/commit/10b17848565bdd8566614c69dcf53144b7657b8c))
* **matches:** stop the page jumping when narrowing from a dossier affordance ([82d38bd](https://github.com/sound-barrier/recall/commit/82d38bdee0f0d713ac64d324f623f8a0ca8f782d))
* **tour:** settle on the target's final rect, not a timed guess ([75da588](https://github.com/sound-barrier/recall/commit/75da5880bfe840d50236425afb960884bf894037))


### Refactors

* **api:** single shared EventSource + connection-status handler ([bcd337f](https://github.com/sound-barrier/recall/commit/bcd337f5bde171313fc92f919579314f4a20b627))
* **matches:** extract MatchesDossierHead.vue ([16c8fa5](https://github.com/sound-barrier/recall/commit/16c8fa50daa037367d3d10dde5f4e6467d51b59b))
* **matches:** extract MatchesDossierSections.vue ([0b8de2b](https://github.com/sound-barrier/recall/commit/0b8de2be8478c5a292ba1fccd71d8b5fc508ac5f))
* **matches:** extract useMatchesRowContext composable ([5d3f7a8](https://github.com/sound-barrier/recall/commit/5d3f7a89cfaadda11be9eb08eaf85c0b2304cc7e))


### Documentation

* document resetting the database (no migrations) + FAQ ([1f0d03d](https://github.com/sound-barrier/recall/commit/1f0d03dc75e83c57b7ea193cce4e17680237a929))
* **review:** drop B1 — parse pipeline is now drop-resilient ([2b64b78](https://github.com/sound-barrier/recall/commit/2b64b78f0a04983c0388dd5208fc0f66281f81bf))
* **review:** drop D1 — teammate feature supersedes the member index ([9f215c6](https://github.com/sound-barrier/recall/commit/9f215c66b87ba64254b381f69f7ebd98a5bf0941))
* **review:** drop the paid D2 MatchesView-split item ([c479935](https://github.com/sound-barrier/recall/commit/c479935ee593b959ac1e3802fa8d26d39e81e2f8))
* **review:** park F3 + D4 in out-of-scope ([37c2afd](https://github.com/sound-barrier/recall/commit/37c2afd433cb4601f14357b23db71e258782050b))


### Build & Packaging

* **bundle:** raise total-JS budget to 488000 for teammate analysis ([47dbc58](https://github.com/sound-barrier/recall/commit/47dbc583de1376895393463d1b0f6b0351e3b549))
* **deadcode:** allow-list ReParseAll as Wails-only ([f6f902c](https://github.com/sound-barrier/recall/commit/f6f902cdb2bc5b1620761de7f0d8fdea56e96519))
* **release:** publish + bundle the Windows reset-DB script ([59a3bca](https://github.com/sound-barrier/recall/commit/59a3bca853e0fe1cb4842af221a813f09045882f))
* **windows:** keep scripts/windows in the Docker context for the installer ([3b10f9e](https://github.com/sound-barrier/recall/commit/3b10f9e1b7a29f735fd38af4f42ead645a5b7f79))

## [0.13.0](https://github.com/sound-barrier/recall/compare/v0.12.0...v0.13.0) (2026-06-12)


### ⚠ BREAKING CHANGES

* **db:** teams_screenshots drops map/map_raw/playlist/hero/hero_raw; teams.csv backups from older versions no longer import.
* DB tables scoreboard_screenshots/scoreboard_hero_stats renamed to teams_screenshots/teams_hero_stats; the ScreenshotType API value "scoreboard"→"teams"; the export-bundle field scoreboards→teams and ScoreboardExportRow→TeamsExportRow. Pre-1.0, no migration — wipe the dev DB.
* MatchData.type → game_mode; the OWData reference-data field maps_by_type → maps_by_game_mode; the "type" Prometheus label → "game_mode". Pre-1.0, no migration.
* summary_screenshots.mode + scoreboard_screenshots.mode columns renamed to playlist; the MatchData.mode JSON field, the "mode" Prometheus label, and the CSV "mode" column are now playlist. Pre-1.0, no migration — wipe the dev DB and relaunch.
* scoreboard_screenshots gains a queue_type column. Pre-1.0 there is no migration — wipe the dev DB (per-OS paths in CONTRIBUTING.md) and relaunch.

### Features

* auto-detect queue type from scoreboard player count ([54c14c6](https://github.com/sound-barrier/recall/commit/54c14c67323da570c168d7d15563f6a35a9d7912))
* **matches:** data-density table with sortable columns ([83377b1](https://github.com/sound-barrier/recall/commit/83377b132364e01b6db35fea0c3f4aba4d7d3312))
* **matches:** scoped-clause search in the narrow panel ([53ff591](https://github.com/sound-barrier/recall/commit/53ff5915da8cc0696fdc261bdeede810d48053ad))
* **scripts:** Windows desktop-user maintenance scripts ([7308f54](https://github.com/sound-barrier/recall/commit/7308f5418b7c7a348e022eaa750af26f1c196da3))
* **theme:** add --identity-accent for OW-identity typography ([96d3d66](https://github.com/sound-barrier/recall/commit/96d3d66e319dba8a07094e03155fbfeedb908c25))


### Bug Fixes

* rank-only playlist, mode→playlist rename, OCR digit fixes ([b00e83e](https://github.com/sound-barrier/recall/commit/b00e83e5967bfabff179d3c0cff272067aa4bdd5))


### Refactors

* **db:** drop unused teams identity columns ([1e6f362](https://github.com/sound-barrier/recall/commit/1e6f362c86a141a1c8eaaf1a35fe4e91acf9f4e8))
* finish game_mode rename through internal frontend names ([55a8d12](https://github.com/sound-barrier/recall/commit/55a8d129491de4cd1825259ddac279f82b4c9523))
* **log:** migrate remaining log.Printf sites to slog ([738183d](https://github.com/sound-barrier/recall/commit/738183d1d0e6b0a4e8c97e773d99b403890ec358))
* **matches:** extract MatchesArchiveDrawer.vue from MatchesView ([d43a50f](https://github.com/sound-barrier/recall/commit/d43a50f9f6a007064d6b794b9de965423162c60b))
* **matches:** extract MatchesDossier.vue from MatchesView ([53eb4b7](https://github.com/sound-barrier/recall/commit/53eb4b73ff98a159dd89fc65e2b15ee28efdc666))
* **matches:** extract MatchesMembersList.vue from MatchesView ([c01a982](https://github.com/sound-barrier/recall/commit/c01a982265c5334e2c23acdf525d92c935cf7e43))
* **matches:** extract MatchLeafRow.vue from MatchesView ([4cd0a8d](https://github.com/sound-barrier/recall/commit/4cd0a8dae029ecd5982a6708ff405e8734b9cae1))
* **matches:** hoist leaf/archive row formatters to match-helpers ([40526b2](https://github.com/sound-barrier/recall/commit/40526b2abe4873dd571d322fc10ba724b45129e4))
* **parser:** teams screenshot contributes combat stats only ([5227aef](https://github.com/sound-barrier/recall/commit/5227aefc936ee79a1ec832613a535641f21b0f00))
* remove the dev-only Analysis tab ([3bab2a3](https://github.com/sound-barrier/recall/commit/3bab2a37cf4ff0f95a288cc480bab85fea3f83b8))
* rename scoreboard→teams (screenshot type) ([937a364](https://github.com/sound-barrier/recall/commit/937a364ec4932f74bae3fc96602fb682aef172df))
* rename type→game_mode (control/escort dimension) ([036d33f](https://github.com/sound-barrier/recall/commit/036d33fbe83a7d7dee5005ae6e10a8fe219a49e1))
* **scripts:** organise into lib/db/ci/stack subdirs ([2e2acbd](https://github.com/sound-barrier/recall/commit/2e2acbddb1cbae04fa10afe789bb819b144ba023))


### Documentation

* expand working-style + TDD conventions in CLAUDE.md ([4b09bf9](https://github.com/sound-barrier/recall/commit/4b09bf9cea2c5024a3aaf1b3446e8b50f969d20d))
* **faq:** advise post-match screenshots + add FAQ chapter ([56da972](https://github.com/sound-barrier/recall/commit/56da972756352173a85ad5beb4015ca6ecea44ef))
* fix coverage make-target reference (make coverage → make cover) ([50d2efc](https://github.com/sound-barrier/recall/commit/50d2efcd22f81e3a6118d2895f691e7e3e61fbba))
* fold release-plan/followups/roadmap into REVIEW.md ([56f063b](https://github.com/sound-barrier/recall/commit/56f063b23cd0c13925d67c9fbc0494a1f6fc70fe))


### CI

* **lefthook:** fail-fast in multi-command pre-push run blocks ([72e0d28](https://github.com/sound-barrier/recall/commit/72e0d2813ec1ab43e8dac3b0e1de87d79cf9b3f7))


### Tests

* **e2e:** de-flake the tour-callout geometry assertions ([ab81cef](https://github.com/sound-barrier/recall/commit/ab81cefbc7ffd86569c9add6c6aa93b67df85361))
* **e2e:** fix missed mode→playlist mocks ([b777b3e](https://github.com/sound-barrier/recall/commit/b777b3ec1c61207d9b681348daa55e6ae6ab3a94))
* **e2e:** rename mode→playlist in match mocks ([8e5348f](https://github.com/sound-barrier/recall/commit/8e5348f92ec78881813f5388bd7f7ffa02985e3e))
* **e2e:** rename reference-data mocks maps_by_type→maps_by_game_mode ([d34f456](https://github.com/sound-barrier/recall/commit/d34f456a9adaf6f05bf7fec4a303f0ce1b8f6af1))
* **matches:** target #np-search, not the changed placeholder ([917ff90](https://github.com/sound-barrier/recall/commit/917ff90a8c55a2ac147721d53302db7ec3af0bbd))
* **parser:** drop never-derived playlist from non-rank goldens ([71dee3c](https://github.com/sound-barrier/recall/commit/71dee3c4d726fc5a9672deab98d06fc369d460f0))
* **parser:** pin open-queue detection with a 6v6 golden ([66c286c](https://github.com/sound-barrier/recall/commit/66c286cf7a2402be8fca0e1b1e13018e251b37e6))

## [0.12.0](https://github.com/sound-barrier/recall/compare/v0.11.0...v0.12.0) (2026-06-11)


### ⚠ BREAKING CHANGES

* handler-level 400 vs 500 routing for the two settings PUT endpoints is now consistently 400 + the canonical error message. The export-import 400-vs-409 split is tightened — inner struct decode failures land on 409 (was 400 in the PR #1 follow-up; the PR #1 split for the outer schema-peek decode remains 400).
* `screenshots_dir_id` columns are now `NOT NULL`. Any pre-existing DB with a NULL dir_id won't open; dev DBs must be wiped (CONTRIBUTING.md carries the per-OS wipe path). The OpenAPI `SummaryExportRow.screenshots_dir_id` description loses the "0 = NULL" clause (and gains `minimum: 1`); `POST /api/v1/imports` now returns 400 for malformed payloads (was 409 unconditionally); the import error message prefix changed from "import csv: ..." / "import: ..." to "import: malformed payload: ..." on the 400 branch.

### Features

* **matches:** gear filter for the Geography (Map × Role) band ([aef9c52](https://github.com/sound-barrier/recall/commit/aef9c5250a7adb7823244599b05173c81d0a01f1))
* **matches:** Geography Map × Role performance band ([72b6499](https://github.com/sound-barrier/recall/commit/72b6499f44f1454c7d1d099889e16149c0b3de48))
* **matches:** inline dossier management, no edit mode ([4d741e1](https://github.com/sound-barrier/recall/commit/4d741e13a271127d988f4702ea67483fa962248d))


### Bug Fixes

* **a11y:** pre-1.0 sweep (1.0 plan §C) ([2720937](https://github.com/sound-barrier/recall/commit/2720937fef2d3dce7c0287abed4b78ad5196d02d))
* apply 3 of 7 code-quality AI findings (decline 4) ([b03ae95](https://github.com/sound-barrier/recall/commit/b03ae95fcf29dff779aef3a69ca0ce4988db06b3))
* **cheatsheet:** install Esc handler at mount, not on prop change ([2062834](https://github.com/sound-barrier/recall/commit/20628342f730d521637266ad582d45d174a6dd8b))
* **import:** bound decompressed ZIP reads against zip bombs ([ba39b66](https://github.com/sound-barrier/recall/commit/ba39b669dc2797af4d2faf26f322ae869e9f2d84))
* **matches:** even vertical spacing between dossier and the bands ([a75656b](https://github.com/sound-barrier/recall/commit/a75656b03344b1cd5457bb664cf2a9643c0bfeff))
* **matches:** freeze background scroll under every overlay; no jump ([52d44c6](https://github.com/sound-barrier/recall/commit/52d44c6dd90a0e40a85faeb2b5e7134b96521be2))
* **matches:** smaller hover-only dossier controls, on-screen Add menu ([61627fb](https://github.com/sound-barrier/recall/commit/61627fbaf6ed5b791e9cb9f1bc0899ae79dee550))
* **matches:** stabilize sticky Campaign Log below tall content ([21e9426](https://github.com/sound-barrier/recall/commit/21e94266df2461dd9d7913ebfdff3c9b707b73b2))
* **metrics:** warn on non-loopback metrics bind + document exposure ([4a8fec6](https://github.com/sound-barrier/recall/commit/4a8fec61fdb29c6bdad3d563e9d3e4463a53b3ab))
* **perf:** boot pre-fetch + lazy-view loading overlay (P1-C) ([bc2eea9](https://github.com/sound-barrier/recall/commit/bc2eea99f95683a9dc1c066811a22a6b7afadf60))
* **server:** cap request bodies + nosniff header ([b47dd13](https://github.com/sound-barrier/recall/commit/b47dd13cf9de4c70705a2945bc39b58c78b3e265))
* **server:** warn on exposed pprof + pin metrics label escaping ([7dc015e](https://github.com/sound-barrier/recall/commit/7dc015e655034a20d44f6ef936870f64e2c31326))
* **stylelint:** empty-line-before-comment in MatchCardDanger ([f9e0832](https://github.com/sound-barrier/recall/commit/f9e08328ff6ac8ddbc4a0dc92b6830e2742f3248))
* **stylelint:** hoist countdown-ring comment above the rule block ([1f683fd](https://github.com/sound-barrier/recall/commit/1f683fd66008d34ffbc9dc84ab9b7042184016da))
* **ts:** annotate lazyView loader signature to break circular inference ([412e9d0](https://github.com/sound-barrier/recall/commit/412e9d05d9138e6fa2e76501f16cf730838c5e87))
* **update:** restrict redirect targets on update fetches ([85778a5](https://github.com/sound-barrier/recall/commit/85778a558dd189840b16080f6e6cddb32d4b62e9))
* **ux:** first-run + error states (1.0 plan §C — 5 of 6 items) ([0f726e4](https://github.com/sound-barrier/recall/commit/0f726e41471d3e9f5230c1299d39b9cbb7f0230a))
* **ux:** Matches/Unknown polish (1.0 plan §C — Matches/Unknown) ([03fb1b0](https://github.com/sound-barrier/recall/commit/03fb1b043a6e45127a1578a8a9f1551ec4f5628a))
* **ux:** microcopy sweep (1.0 plan §C — P1-D) ([53efa06](https://github.com/sound-barrier/recall/commit/53efa064160670173f5a19c600c26236cb736b9c))
* **ux:** Settings + Parse polish (1.0 plan §C — P1-A) ([3138b9b](https://github.com/sound-barrier/recall/commit/3138b9b0d3c5ef04ff947cd177be13766cf2d1ee))
* **ux:** Unknown view polish (1.0 plan §C — P1-B) ([d74be18](https://github.com/sound-barrier/recall/commit/d74be181b6b48aee771470867aa5b13406f4a149))


### Refactors

* API + DB hardening (1.0 plan section A) ([8471806](https://github.com/sound-barrier/recall/commit/84718060a8d36e46babf8c6b2892aab7b9327e55))
* **app:** nil-safe SSEHub broadcast removes teardown race ([63a41ab](https://github.com/sound-barrier/recall/commit/63a41ab311d1c8dc58342b38af29b55f3ce983dd))
* **log:** pkg/applog seam + watcher.go + server.go sweep (P2-E) ([94e8b0e](https://github.com/sound-barrier/recall/commit/94e8b0eb4d920a178b134b6a034ad2844b7a543e))
* **matches:** remove Campaign Log collapse-on-scroll ([3cac2df](https://github.com/sound-barrier/recall/commit/3cac2dffcdf88f70ac0102bb54a8f16ecce49510))
* **parser:** name magic numbers + audit-confirm doc comments ([ceaff20](https://github.com/sound-barrier/recall/commit/ceaff20eec1b51cffe468d4b1c5b269c9bb884f3))
* server-side helpers + invariants (1.0 plan section A) ([195e2e2](https://github.com/sound-barrier/recall/commit/195e2e2d335ef0abff611918257e6ff0f3b8adbd))
* **ui:** design system tightening (1.0 plan §C subset) ([6028a9b](https://github.com/sound-barrier/recall/commit/6028a9bdbf648ecc6a38a54076b4e1dd8e6c257e))


### Documentation

* add 1-0-RELEASE-PLAN.md (comprehensive pre-1.0 audit) ([03ef9b6](https://github.com/sound-barrier/recall/commit/03ef9b61d14d63a7aa75608891f7e329d976b4e4))
* add README troubleshooting section (1.0 plan §C) ([7a9b7bc](https://github.com/sound-barrier/recall/commit/7a9b7bce0b0efbec6b274843dfa102ca57cf4c23))
* audit split-large-components items (1.0 plan §C) ([8fd5c41](https://github.com/sound-barrier/recall/commit/8fd5c413ca73fe1a276dff84f1315ff14a1d8d7e))
* prep README + user docs for 1.0 ([f8a97b7](https://github.com/sound-barrier/recall/commit/f8a97b7f61b287dd29f094dfec5bccc53f34fb74))
* **release:** audit P1-G design-system items (2 done, 1 deferred) ([0e0fd6a](https://github.com/sound-barrier/recall/commit/0e0fd6ad6e8fb0fb753bf60cb0744693e082a5d4))
* **release:** P1-H large-Vue-split round-2 audit confirms defer ([cf85d59](https://github.com/sound-barrier/recall/commit/cf85d59a6d2ecea69ed05e18fb6da4a39996a993))
* **release:** roll P1/P2 follow-ups into 1-0-FOLLOWUPS.md ([adf6dfe](https://github.com/sound-barrier/recall/commit/adf6dfef56ed16313d956ebd110e63d4ce7afe4f))
* test-only API + no-telemetry sections (P2-D) ([b9dc044](https://github.com/sound-barrier/recall/commit/b9dc044f679b7e482a9c6c988103e25bf0ae7637))


### CI

* expand pre-push playwright smoke filter (P2-A) ([b3e0344](https://github.com/sound-barrier/recall/commit/b3e03440bfc2f23f0677553af634b7928505bd51))


### Tests

* **e2e:** add import roundtrip + prometheus toggle specs ([0fc58a5](https://github.com/sound-barrier/recall/commit/0fc58a59db86592ae8d11cdf7993a1259cb40702))
* **e2e:** high-contrast theme structural snapshot (P1-E) ([b3e59a7](https://github.com/sound-barrier/recall/commit/b3e59a7cb7ec7f3ec98049819e9f61ea31100e95))
* **e2e:** swap remaining narrow-text selectors to data attr ([1d4120b](https://github.com/sound-barrier/recall/commit/1d4120bf5e87618b41d031c5c9150ccebcd8a95c))
* **e2e:** update profile-delete spec for the new step label ([9372173](https://github.com/sound-barrier/recall/commit/93721736564a47deba86a02932a573be87dd7e52))
* **fuzz:** parser helpers + screenshot handler (P2-C) ([27e65e8](https://github.com/sound-barrier/recall/commit/27e65e82c7889fb732e1778fbdf183703ecea255))

## [0.11.0](https://github.com/sound-barrier/recall/compare/v0.10.0...v0.11.0) (2026-06-09)


### ⚠ BREAKING CHANGES

* GET /api/v1/system/update response no longer includes the `data` field; the `main` field is renamed to `game_data` and its schema MainStatus is renamed GameDataStatus. POST /api/v1/system/data-update no longer accepts a body and ignores the `source` discriminator. DataUpdateResult drops `source` and `applied_tag`. The Wails-exposed methods App.ApplyDataUpdate and App.ApplyMainDataUpdate are gone; the single survivor is App.ApplyGameDataUpdate.
* **db:** SQLite DBs from any prior release will fail to open against the new schema (the `schema_version` table reference is gone; legacy colon-form match_keys won't be rewritten). Pre-1.0 — no migration path. Wipe per CONTRIBUTING.md and relaunch.
* HTTP path params change from camelCase to snake_case; POST /screenshots/{filename}/ignore replaced by PUT; resolution invalid-target status changes from 409 to 400; DB columns distance_s and set_at renamed; screenshots_dir_id FKs are now RESTRICT not SET NULL (delete dependent rows first). Pre-1.0 — no migration path.

### Features

* **lefthook:** add whole-project lint sweep to pre-push ([9079567](https://github.com/sound-barrier/recall/commit/90795677c26b20b560d225ba3bd15e212713fb01))
* single "Update game data" button + diff preview manifest ([4ac2421](https://github.com/sound-barrier/recall/commit/4ac2421c8e9d4a346149ee87532fcd6403ea15f5))


### Bug Fixes

* **ci:** close two CI gates the prior commit tripped ([b419b71](https://github.com/sound-barrier/recall/commit/b419b71c6a2681ce67116c7541f074b0a216620f))
* **e2e:** two CI-only layout/transition flakes blocking PR [#248](https://github.com/sound-barrier/recall/issues/248) ([0125d6c](https://github.com/sound-barrier/recall/commit/0125d6c130b4958a8cebd6fe72bd888928056475))
* **lefthook:** port collision between schemathesis + playwright-smoke ([1b75bfe](https://github.com/sound-barrier/recall/commit/1b75bfeb92ff32ea644baf87278d38a421887cbf))


### Refactors

* **db:** drop migration framework for single-file schema ([b8a9cca](https://github.com/sound-barrier/recall/commit/b8a9cca94d06431f41a93b3bb7bf48d1a177c0a4))
* **db:** keep migration scaffolding, inert until 1.0 ([338ce73](https://github.com/sound-barrier/recall/commit/338ce73d2ff6e745d8bad38e7983e3bbc4c2bd99))
* pay down all 17 technical-debt items ([7561b71](https://github.com/sound-barrier/recall/commit/7561b711d634ad15c8a3377ba09d424d73334de6))


### Documentation

* **lefthook:** explicit "do not LEFTHOOK=0 to fix a blocked push" ([c63d5e2](https://github.com/sound-barrier/recall/commit/c63d5e2ebb75fcb05e7bb307a20ad726ac531afd))
* refresh UI_RECOMMENDATIONS audit signal post-completion ([c434c9b](https://github.com/sound-barrier/recall/commit/c434c9b92316f26171c20cfc75a44769ac0afef4))


### CI

* close the pre-push gap; zero-tolerance flake/skip policy ([95b5dba](https://github.com/sound-barrier/recall/commit/95b5dba465202f56630b33c9ae4ff1c3e0dad07d))


### Tests

* **e2e:** scope update-check selectors so success state stops 2-matching ([6f868fc](https://github.com/sound-barrier/recall/commit/6f868fc65433265e91209e5a5d2ea0a6d6e3e34f))

## [0.10.0](https://github.com/sound-barrier/recall/compare/v0.9.1...v0.10.0) (2026-06-09)


### ⚠ BREAKING CHANGES

* **updates:** parser.HeroesByRole / parser.MapsByType / parser.ScreenshotSources package vars become parser.HeroesByRole() / .MapsByType() / .Sources() accessor functions so the dataset can swap atomically. /api/v1/system/update grows a required `data` field carrying the diff against the user's applied manifest; /api/v1/system/data-update is the new POST endpoint that applies a release's YAMLs in-place.
* **api:** GET /api/v1/system/screenshots-folder-probe and the Wails-bound ProbeScreenshotsDir method have been removed. Callers should switch to GET /api/v1/system/screenshots-folder- candidates (or the Wails ProbeScreenshotsCandidates method) and pick the first entry whose `exists` field is true. macOS / Linux return an empty list — auto-detect is Windows-only by design.
* **parser:** MatchResult JSON shape gains hero_raw + map_raw fields; UnknownMapsView's referenceGapRecords prop is required (no optional default); migration 0006 adds new columns to three parent screenshot tables; POST /api/v1/parses takes a new ?scope=all query branch. No existing user data to migrate (pre-release posture), but any downstream consumer keying off the old wire shape breaks. release-please picks this up for the next minor cut pre-1.0.

### Features

* **api:** remove ProbeScreenshotsDir endpoint ([95eb1a7](https://github.com/sound-barrier/recall/commit/95eb1a7b7a609953a9792ac81f56228b90acd8b1))
* **matches:** bulk-tag from selected rows (item 3) ([10a51d2](https://github.com/sound-barrier/recall/commit/10a51d283c7ae800f6d13f8e6f17629c25f15241))
* **matches:** extend right-click menu with 5 actions (item 7) ([da2c3d1](https://github.com/sound-barrier/recall/commit/da2c3d138890fa18f9b122c25437872efc3b4958))
* **matches:** Hero × map-type heatmap dossier widget (item 2) ([ec54739](https://github.com/sound-barrier/recall/commit/ec54739e98171a15e4083d79a0a72947f818f7eb))
* **matches:** inline tag autocomplete in Match Journal (item 5) ([e65de95](https://github.com/sound-barrier/recall/commit/e65de9576f0fa6e677d29e8d52a8a4dbef11f670))
* **matches:** leaf-row hover preview (item 4) ([ce5c29c](https://github.com/sound-barrier/recall/commit/ce5c29c5758b6a7311028c40c647a04067a31ace))
* **matches:** leaf-row virtualization wired into the flat-mode list (item 1) ([0244487](https://github.com/sound-barrier/recall/commit/0244487aed45dfe8115395f10e71a89e6d89dbbc))
* **matches:** saved-set / preset feature (item 8) ([a4761b2](https://github.com/sound-barrier/recall/commit/a4761b2f2a687a49cd4bd4be88b3f14a7449ba38))
* **matches:** smart-empty filter suggestions (item 6) ([fe68db5](https://github.com/sound-barrier/recall/commit/fe68db5c32ddeca009eaeee1e67c866b1ad6915f))
* **matches:** useVirtualWindow primitive (item 1 partial — integration deferred) ([eed6f06](https://github.com/sound-barrier/recall/commit/eed6f0699d0ced5642b43242a3070399e406d6c1))
* **onboarding:** contextual callout on reference-data-gaps (item 13 surface C) ([8a1f3ba](https://github.com/sound-barrier/recall/commit/8a1f3ba7f864cce59d005215e873e52e07c96853))
* **onboarding:** contextual callout on the screenshot-source picker (item 13 surface B) ([ab76030](https://github.com/sound-barrier/recall/commit/ab76030a08d30af1ff5af1c04b7d581fec76ac8c))
* **onboarding:** contextual-callout primitive (item 13 prep) ([cdd6f75](https://github.com/sound-barrier/recall/commit/cdd6f750a0df7b1de55f8bc3d0c72a2d55c7d4d9))
* **onboarding:** first-run modal multi-step picker (item 14) ([f50d6c8](https://github.com/sound-barrier/recall/commit/f50d6c8d2d5de87da03d91e9b61f3eb02812c15b))
* **onboarding:** rewrite set-workspace tour copy (item 13 surface A) ([919c576](https://github.com/sound-barrier/recall/commit/919c57683f909f7182ae4f7f85974cb5e1b48cde))
* **parse:** re-parse "matches updated" progress (item 12) ([f76f1b5](https://github.com/sound-barrier/recall/commit/f76f1b5495d005c6f4ecc60e4023395ac04c0eed))
* **parser:** extract filenameFormats to embedded YAML + release asset ([22d678d](https://github.com/sound-barrier/recall/commit/22d678d01e4647726e69b65e4d1a368e7d75d999))
* **parser:** recognise PrntScn + Win Snip screenshot filename formats ([9a153e2](https://github.com/sound-barrier/recall/commit/9a153e2928c3acfd9880a62f9556fb4bae28f2ac))
* **parser:** recognise Steam F12 screenshot filenames (4th source) ([03b5291](https://github.com/sound-barrier/recall/commit/03b5291e297053684d4de2dc8827b48921f4c380))
* **parser:** reject short-name fuzzy matches; surface OCR'd Unknown heroes/maps ([0741322](https://github.com/sound-barrier/recall/commit/074132275c6ca021cc8258dfa3d5d1360849371a))
* **release:** publish heroes.yaml + maps.yaml as attested release assets ([bfea6ca](https://github.com/sound-barrier/recall/commit/bfea6ca21aacac7a883b45709af631ecc7b0aecc))
* **settings:** per-source diagnostics on the picker grid (item 9) ([f267825](https://github.com/sound-barrier/recall/commit/f267825b40e5d1cf9dc6228317f142b9720bc742))
* **settings:** supported filename formats surface (item 10) ([cae86dc](https://github.com/sound-barrier/recall/commit/cae86dcd0b7db009fbf298f474fc561a19dedb4a))
* **settings:** Windows screenshot source picker with four named sources ([0e01210](https://github.com/sound-barrier/recall/commit/0e01210028d5b7ae8b6358f27b0d5197aebf3f42))
* **unknown:** "Fixed in vX.Y.Z" CTA on reference-data-gap cards (item 11) ([476b66e](https://github.com/sound-barrier/recall/commit/476b66ef0858fc3316e45da0fe4655d7d9757744))
* **updates:** publish heroes/maps/sources from main as a live data channel ([4658c55](https://github.com/sound-barrier/recall/commit/4658c55fc4b8941657fe6c2ebfa7a3be5899cecd))
* **updates:** replace silent roster fetch with explicit modal + reminder ([afb7e24](https://github.com/sound-barrier/recall/commit/afb7e249c51ea315eb4487676419478b080887f5))


### Bug Fixes

* **api:** drop double URL-decode on screenshots/{filename}/ignore + close vue-tsc readonly array ([8541132](https://github.com/sound-barrier/recall/commit/8541132c11c8adaad8b1cdcbbefe37825d2cef32))
* **fixtures:** chaos categories for missing play_mode + queue_type (coverage gap) ([0760867](https://github.com/sound-barrier/recall/commit/0760867675fd8c1386f27b369ad59dd73e575348))
* **lint:** drop unused vi import + reflow callout buttons for vue-html lint ([595ab3b](https://github.com/sound-barrier/recall/commit/595ab3b51238bec46e2e534fd70e5c602431d1b4))
* **matches:** restore right-click context menu after broken records ref ([2238960](https://github.com/sound-barrier/recall/commit/223896082b241cb7796191f0650d83f7b85661dc))
* **onboarding:** drop the global tour-completed gate on contextual callouts ([dd50251](https://github.com/sound-barrier/recall/commit/dd50251d2ae193dfdb01b99f539e68b1ebc2e5de))
* **types:** close vue-tsc errors uncovered by the lint CI job ([453f4a5](https://github.com/sound-barrier/recall/commit/453f4a57a5febdb1e55258ad1889e9a685c4f247))
* **updates:** scope modal e2e selectors + stylelint blank-line cleanup ([5ae68b6](https://github.com/sound-barrier/recall/commit/5ae68b676947aee898bdaf1849b3d149b215bb90))


### Refactors

* **db:** derive latestMigrationVersion in migrate_test.go ([0016e93](https://github.com/sound-barrier/recall/commit/0016e9326ecb3243c9ddd48e45d0d95b334687e2))
* **frontend:** extract TypeaheadDropdown primitive ([57699f6](https://github.com/sound-barrier/recall/commit/57699f622dfe0d5c33ebf4961dd480e9e9522248))
* **frontend:** split match-helpers.ts by topic ([aa1d264](https://github.com/sound-barrier/recall/commit/aa1d264181d7fc5135339867f8e3025acfe1ffda))


### Documentation

* feature sweep for recent updates flow + 17 tech-debt items + PR-only rule ([120beb1](https://github.com/sound-barrier/recall/commit/120beb15b584e017a7e6d3b4980e1698cd9d8dbe))
* post-PR-227 sweep across README + docs + debt + UI backlog ([e93301b](https://github.com/sound-barrier/recall/commit/e93301b72c235cc404c5eb232178e3caf2c76957))


### Tests

* **matches:** fix e2e chip-selector to match actual class names ([fb0d365](https://github.com/sound-barrier/recall/commit/fb0d36521c19f82455204d8efc59684a3c4b270b))
* **matches:** make leaf-virtualization scroll test environment-independent ([ea0419a](https://github.com/sound-barrier/recall/commit/ea0419a7447424d31157f707038774b3534d583e))
* **matches:** switch leaf-virtualization e2e to the real sort/group popover selectors ([0ee8435](https://github.com/sound-barrier/recall/commit/0ee8435843eb826e099a86f959fd62a2ca9e851e))
* **matches:** unit tests for useNarrowPresets / useSummaryThumbnail / MatchesEmptySuggestions ([fa2ddaf](https://github.com/sound-barrier/recall/commit/fa2ddaf7cfa5638b72f35781c5ddf93da98b03a5))
* **settings:** mock api in SettingsAdvanced.test for useOWData fetch ([475ecb5](https://github.com/sound-barrier/recall/commit/475ecb5ca399f1bbcde11b8ffdc6205d5aad9115))
* **unknown:** e2e clicks the masthead button by role, not title ([1d6bd18](https://github.com/sound-barrier/recall/commit/1d6bd1843e64157a69331e3203ebeabd68290922))
* **unknown:** mock /_screenshot/** in auto-open preview spec to kill CI flake ([8b8f845](https://github.com/sound-barrier/recall/commit/8b8f84560c88a9e1056695597f6a0dab7731890a))

## [0.9.1](https://github.com/sound-barrier/recall/compare/v0.9.0...v0.9.1) (2026-06-08)


### Features

* **matches:** bulk-set play-mode + queue-type on the selected rows ([7a0d818](https://github.com/sound-barrier/recall/commit/7a0d81837a2d13ed76d1ff23f6f6694be2929595))
* **matches:** harmonize sort / density / jump controls onto a shared button-row shape ([fd33a4c](https://github.com/sound-barrier/recall/commit/fd33a4c294ee9a095f46f428b4261f7271314092))
* **matches:** leaf ↔ chooser ↔ filter all read the same play-mode bucket ([92b09f6](https://github.com/sound-barrier/recall/commit/92b09f63c27dcddad2a79d23b16013c68d5ea56d))
* **matches:** leaf row carries a queue-type chip next to the play-mode chip ([474829b](https://github.com/sound-barrier/recall/commit/474829b775940818fbf6477aaa08b69f2aa32f19))
* **matches:** scroll-to-top button + jump-to-undated affordance ([dc7d258](https://github.com/sound-barrier/recall/commit/dc7d258ba88d683adf83de737b38b585dc58cc69))


### Bug Fixes

* **ci:** disable schemathesis negative_data_rejection — flaky on DELETE matches ([e063088](https://github.com/sound-barrier/recall/commit/e063088604915ccf18205bd6f3bb8de21c128014))
* **matches:** jump-to-undated expands the window so the "No date" section reaches the DOM ([2fa704c](https://github.com/sound-barrier/recall/commit/2fa704cdf5a7ee8f2d68eff82b29c7555e12d9eb))
* **matches:** jump-to-undated lands the section header below the sticky Campaign Log ([05fb04d](https://github.com/sound-barrier/recall/commit/05fb04d32c941480d5c2978dd1fc82826ced3680))
* **matches:** open-queue leaf row lists every role the player touched, not just primary ([6b982ce](https://github.com/sound-barrier/recall/commit/6b982ce0fc6651eca89bbc1436ae4b01c92de8a9))
* **release-please:** fail loudly when the label-flip lookup returns empty ([d314308](https://github.com/sound-barrier/recall/commit/d31430819d93356190543431f27177e97c901f6f))

## [0.9.0](https://github.com/sound-barrier/recall/compare/v0.8.0...v0.9.0) (2026-06-05)


### Features

* **dev:** chaos seeding via CHAOS=&lt;0..1&gt; on make seed-dev ([c988dd5](https://github.com/sound-barrier/recall/commit/c988dd58710315f1d99d3d8dff595fc072551b0b))
* **dev:** default seed-dev to flex + cover every map and hero ([acfcdc2](https://github.com/sound-barrier/recall/commit/acfcdc2bb7e301f2d5e71567c5aaa830d0a13268))
* **dev:** realistic seed-dev distribution + make seed-clear / SEED=time ([9e12982](https://github.com/sound-barrier/recall/commit/9e12982c1988142039bb0fd947348ee096d80e1c))
* **dev:** seed-dev covers the full canonical OW roster ([bb0c7ee](https://github.com/sound-barrier/recall/commit/bb0c7ee84c4c3b558c9b1a5829062f1c1c58e3f4))
* **dev:** seed-dev draws realistic W/L/D + ~1.5% reviewed matches ([c69f729](https://github.com/sound-barrier/recall/commit/c69f7297844a02f20a324a4dfeb63af0bd310d46))
* **dev:** seed-dev models 1-4 hero swaps per match ([66d8cac](https://github.com/sound-barrier/recall/commit/66d8cac7df61e2b7831869f81ac103dfeca90d90))
* **dev:** seed-dev models real screenshot coverage gaps ([49d6f50](https://github.com/sound-barrier/recall/commit/49d6f502a5f547fa6f76aa570275aaf188502a8f))
* **dev:** seed-dev tool for populating a profile with synthetic matches ([371f96b](https://github.com/sound-barrier/recall/commit/371f96b272e31da3cb10c070c4edb334666ead8d))
* **dev:** seed-dev writes companion PNGs for ambiguous screenshots ([3e6f88b](https://github.com/sound-barrier/recall/commit/3e6f88b15de1258b113e9209471f93652e81616e))
* **dossier:** non-default widgets for play-mode share + winrate ([a306866](https://github.com/sound-barrier/recall/commit/a306866a14a7fd0c7cd708a104df25c865bc6b39))
* **matches:** combined Sort + Group dropdown above the leaves list (PR 6) ([8a777f1](https://github.com/sound-barrier/recall/commit/8a777f1073c5321e5dc2833e3c84bd2affd04b1a))
* **matches:** density toggle for the leaves list (PR E) ([82a9c7d](https://github.com/sound-barrier/recall/commit/82a9c7d2bcb65ebcac574f9720f7c28c24362c38))
* **matches:** persistent filter rail at ≥1400 px (PR 7) ([14ec846](https://github.com/sound-barrier/recall/commit/14ec846d8d96201c6303877f85a5115b579fe609))
* **matches:** quickplay/competitive play-mode toggle + narrow filter ([6219e6b](https://github.com/sound-barrier/recall/commit/6219e6b609babdf3f1abb42868bec9c0b6feec60))
* **matches:** role/open queue type per match — toggle + narrow filter ([096b8f0](https://github.com/sound-barrier/recall/commit/096b8f0ace10be91d335e63a558a5d6a5ed46c92))
* **matches:** sticky Campaign Log with compact-when-sticky (PR 5) ([f198de8](https://github.com/sound-barrier/recall/commit/f198de8aa997254e63eeda16ad3ac641fe93d60e))
* **styles:** tokenize spacing / type / motion (PR A of the design-system pass) ([256a8bd](https://github.com/sound-barrier/recall/commit/256a8bdba9e23999c89ecb293d0a4a294082e1ac))
* **unknown:** "Delete forever" suppress-list with new screenshots API (PR 4) ([0b1d9f3](https://github.com/sound-barrier/recall/commit/0b1d9f3f79bbdb4b5eb39f3b0cbdad1a9a0541e6))
* **unknown:** hover thumb + click-to-lightbox on Manage ignored panel ([807a889](https://github.com/sound-barrier/recall/commit/807a889aad0b3fddfd4436770928da612b6c2f81))
* **unknown:** in-page section nav + record deferred design-pass items (PR F) ([9f1a8f6](https://github.com/sound-barrier/recall/commit/9f1a8f6fdb48e78efd84e6e65522b33e14b58654))
* **unknown:** long-press touch fallback for the hover thumbnail (PR 2) ([301ae4a](https://github.com/sound-barrier/recall/commit/301ae4a79866c72329229c7a5744db0803041c0e))
* **unknown:** restore "Delete forever"d screenshots from Settings ([624a771](https://github.com/sound-barrier/recall/commit/624a771ced921470231e9033016cc4832edae345))
* **unknown:** side-by-side candidate preview + auto-open source on expand ([7560f0a](https://github.com/sound-barrier/recall/commit/7560f0afdaaafd8c76ec7308bdd60312f87baaf7))
* **unknown:** visual candidate thumbnails in the ambiguous picker (PR 3) ([9512d6b](https://github.com/sound-barrier/recall/commit/9512d6b9655ae4cab1bf4b2680707d115ab815b0))


### Bug Fixes

* **a11y:** day-theme color-contrast pass — close TECHNICAL_DEBT.md #20 ([c085321](https://github.com/sound-barrier/recall/commit/c0853214df80caafd1052688f8d24777846ea940))
* **a11y:** defer day-theme axe to follow-up; route seg-btn through text-on-accent token ([24ea0a1](https://github.com/sound-barrier/recall/commit/24ea0a1df4bdfa0ef716029fb81bea115f762858))
* **a11y:** light-text override for .alert-cta in day theme ([e730173](https://github.com/sound-barrier/recall/commit/e7301732c5d2fb03d3410d247022cb330db1b610))
* **a11y:** touch targets / live regions / form polish / themed axe (PR C) ([01e0d69](https://github.com/sound-barrier/recall/commit/01e0d691ef18456c054e95e30f3deda16a3da67b))
* **api:** drop the strict pattern; rely on minLength/maxLength only ([94f29a1](https://github.com/sound-barrier/recall/commit/94f29a1ed8370fd4e5ffb1eb8cf478a3dde26c56))
* **api:** drop unused default: false on keep_ignored param ([1ac2094](https://github.com/sound-barrier/recall/commit/1ac20943f347610c488a4229d8730aa29cb5a391))
* **api:** handler-side filename pattern validation matches the spec ([6319c6e](https://github.com/sound-barrier/recall/commit/6319c6e59c77dae92448de998bd73a2f6aa64a64))
* **db:** Store.Clear must wipe match_reviews + annotations + hidden + ambiguous ([a1664e8](https://github.com/sound-barrier/recall/commit/a1664e8180f6573537147b8893ba98f424c6101a))
* **dev:** role-queue matches lock the player to one role ([2d78dbb](https://github.com/sound-barrier/recall/commit/2d78dbb05c25e0de1a921f9eb01b6e6bf17e0282))
* **lint:** drop the unused POPOVER_WIDTH_ESTIMATE constant ([7787199](https://github.com/sound-barrier/recall/commit/77871994a5b805d8f862afad273622f99bc1c92a))
* **matches:** MatchDetailPanel re-emits set-match-queue + set-match-play-mode ([8a69fd8](https://github.com/sound-barrier/recall/commit/8a69fd8d71f8c84fb022da9f2692e91080812752))
* **matches:** play_mode is override-only — "Not set" defaults + sticks ([6e1af69](https://github.com/sound-barrier/recall/commit/6e1af69f9c6730cbb16540a6cf963727e4403d5f))
* **security:** reject path separators + NUL in screenshot filenames ([30fccc1](https://github.com/sound-barrier/recall/commit/30fccc1bd40539b602fc5974b0bb5b8bb3bfde66))
* **unknown:** Delete forever wipes the actual match_key, not just unmatched-/ambiguous- ([2588dfb](https://github.com/sound-barrier/recall/commit/2588dfb638600dce4dc50be1232f92059805b773))


### Refactors

* **shell:** commit to numbered-tab typesetting + dialog landmark (PR D) ([cddcea4](https://github.com/sound-barrier/recall/commit/cddcea4e32fa0b10252861ad81795d33b3cadf43))


### Documentation

* **debt:** record day-theme axe pass as item 20 ([bb693b5](https://github.com/sound-barrier/recall/commit/bb693b5d622df7c930feafc7f845b03805112745))

## [0.8.0](https://github.com/sound-barrier/recall/compare/v0.7.0...v0.8.0) (2026-06-04)


### ⚠ BREAKING CHANGES

* **dashboard:** refactor widgets to inject dossier + populate schemas (PR C)
* **dossier:** query-layer refactor + useDossier inject helper (PR B)
* **dashboard:** schema foundation for per-widget config (PR A)

### Features

* **dashboard:** gear icon + WidgetConfigPopover (PR D) ([2c9f52f](https://github.com/sound-barrier/recall/commit/2c9f52fd743154b1899227ffa7c06f0e192c051a))
* **dashboard:** refactor widgets to inject dossier + populate schemas (PR C) ([de8be92](https://github.com/sound-barrier/recall/commit/de8be9292ded30b316355f42c67eb9307fef431e))
* **dashboard:** schema foundation for per-widget config (PR A) ([3ba2743](https://github.com/sound-barrier/recall/commit/3ba27431c945519a95e048fff9f18a9afb92dc21))
* **dashboard:** show the widget gear independent of edit mode ([f420e45](https://github.com/sound-barrier/recall/commit/f420e4527a6d255abcd6f07bb682b897af4ac22b))
* **dossier:** query-layer refactor + useDossier inject helper (PR B) ([a4c8633](https://github.com/sound-barrier/recall/commit/a4c86339d4a8a56ed2ade5e14943e1d534b57a8a))


### Bug Fixes

* **dashboard:** flip widget-config popover above the gear near the viewport bottom ([3400b94](https://github.com/sound-barrier/recall/commit/3400b941f6944fed06f26aeed72152def348b461))


### Documentation

* **dashboard:** close out the widget-config refactor (PR E) ([d3bba4c](https://github.com/sound-barrier/recall/commit/d3bba4c3c26d0ce82f83566f3bf9f0af58b8cd70))
* drop stale TECHNICAL_DEBT.md item references from code comments ([91f84cb](https://github.com/sound-barrier/recall/commit/91f84cb3de4c96ff02f624ba065f5c8c955ac699))


### Tests

* **cmd:** handler gap coverage for /matches routes ([37b59c4](https://github.com/sound-barrier/recall/commit/37b59c4d2ad119acb04597567dcb8b84418e73f3))

## [0.7.0](https://github.com/sound-barrier/recall/compare/v0.6.0...v0.7.0) (2026-06-04)


### ⚠ BREAKING CHANGES

* **app:** cancel-in-flight parse via ctx seam + parse-cancelled SSE

### Features

* **api:** DELETE /api/v1/parses/active cancels an in-flight parse ([e79e847](https://github.com/sound-barrier/recall/commit/e79e84749818ca3231c0d48967029f5710d09776))
* **api:** expose GetStartupError on App + GET /api/v1/system/startup-error ([830888e](https://github.com/sound-barrier/recall/commit/830888e3cf234c5b2b4c3c37eea5ca2a3d82c46a))
* **app:** blocking startup-error modal in App.vue ([cd4e46d](https://github.com/sound-barrier/recall/commit/cd4e46d188935feb125529041ad070e04c1fc52c))
* **app:** cancel-in-flight parse via ctx seam + parse-cancelled SSE ([f3e16cf](https://github.com/sound-barrier/recall/commit/f3e16cf2e98207eec7c67d85445eceeec8412e7c))
* **ingest:** Stop button + cancelling state + parse-cancelled wiring ([835de3a](https://github.com/sound-barrier/recall/commit/835de3a7fe4a53dfe373dfba98bb39ee5d894653))
* **matches:** client-side window + IntersectionObserver infinite-scroll ([d6a73fb](https://github.com/sound-barrier/recall/commit/d6a73fb4d2a993907cf3abbfb1ea81bf376639c5))
* **status-bar:** ABORT tile — global Stop from any tab ([25804ea](https://github.com/sound-barrier/recall/commit/25804ea25ded9149cf09976bdf28f896518d8ddb))


### Bug Fixes

* **api:** reject `?limit=` (present-but-empty) on GET /api/v1/matches ([3ed9935](https://github.com/sound-barrier/recall/commit/3ed9935000f6f63fbfe073d9521d2174d2e9f036))
* **matches:** drop dead `used = cap` in windowedSections overflow branch ([e6e9f83](https://github.com/sound-barrier/recall/commit/e6e9f832869980eb76eabec9b36ddbea07481be3))


### Refactors

* **app:** extract useGlobalKeyboard composable ([6b3210d](https://github.com/sound-barrier/recall/commit/6b3210de7c0c295798c17d0d1e0a7e30f264bec5))
* **matches:** extract BulkActionBar from MatchesView ([6cf5288](https://github.com/sound-barrier/recall/commit/6cf528854f5c4c4a2ed49eeeb174c40a7587e082))
* **matches:** extract NarrowPopover from MatchesView ([12c40b3](https://github.com/sound-barrier/recall/commit/12c40b3bb31c8522b6fb9f7739c8012ce32c2ff6))
* **matches:** lazy-load NarrowPopover into its own chunk ([22594d5](https://github.com/sound-barrier/recall/commit/22594d57a99e07c4408e3898b89935d9f91dcc2a))


### Documentation

* **debt:** add [#15](https://github.com/sound-barrier/recall/issues/15) — cancel-in-flight parse ([af355cb](https://github.com/sound-barrier/recall/commit/af355cbc77b95f08e68e811d772fec8f0959981a))
* **debt:** close [#7](https://github.com/sound-barrier/recall/issues/7) as intentional design — POST /parses stays ([0b9a8d1](https://github.com/sound-barrier/recall/commit/0b9a8d1f75cfb7b8c6af02c3eb3802fa18d45cf0))
* **debt:** finish [#12](https://github.com/sound-barrier/recall/issues/12) — bundle audit cadence + drop item ([fdd0071](https://github.com/sound-barrier/recall/commit/fdd007160e326949d675c049d026e212a5ff3aec))
* **debt:** finish [#15](https://github.com/sound-barrier/recall/issues/15) — cancel-in-flight parse ships ([dee51ca](https://github.com/sound-barrier/recall/commit/dee51ca554f01864f9c2f32754cd5a61f41ed682))
* **debt:** finish [#4](https://github.com/sound-barrier/recall/issues/4) — SFC split paid down across 3 commits ([b7575a4](https://github.com/sound-barrier/recall/commit/b7575a43bf5bb95db8aca2521606e7cea805c1ce))
* **debt:** finish [#6](https://github.com/sound-barrier/recall/issues/6) — frontend window ships, list view paginates ([b821980](https://github.com/sound-barrier/recall/commit/b8219804d97cb347cadfb1e5f239748332a72e6e))
* **debt:** finish [#8](https://github.com/sound-barrier/recall/issues/8) — drop item, log.Fatal startup paths fully covered ([49d3bb4](https://github.com/sound-barrier/recall/commit/49d3bb474e6883ed44cae8e625c64eded77ea14c))
* **debt:** populate TECHNICAL_DEBT.md with 14-item audit ([a725582](https://github.com/sound-barrier/recall/commit/a725582f1d5eb80c8c413fa6833dd99f8fcd3557))


### CI

* McCabe complexity sweep (gocyclo + eslint) — report-only ([13508ec](https://github.com/sound-barrier/recall/commit/13508ec69bfe983690e427a87b6f217dc9492849))


### Tests

* **cancel-parse:** correct tesseract-status mock URL ([b105254](https://github.com/sound-barrier/recall/commit/b105254b1ab98366a4729ad2bef2e6fbf3fd1608))
* **ingest:** playwright e2e for cancel-parse flow ([77d758b](https://github.com/sound-barrier/recall/commit/77d758b721566c95698c87ed61a357ad7a367f9f))
* **matches:** playwright e2e for infinite-scroll window ([91ca1ce](https://github.com/sound-barrier/recall/commit/91ca1ce7283145b17652448445d6bba03d498fb7))

## [0.6.0](https://github.com/sound-barrier/recall/compare/v0.5.0...v0.6.0) (2026-06-03)


### ⚠ BREAKING CHANGES

* **dossier:** direct-manipulation edit mode + single-source-of-truth layout
* **matches:** per-match review-status tag + sidebar toggle

### Features

* **dossier:** "Matches reviewed" + "Days since last review" tiles ([93e0e6f](https://github.com/sound-barrier/recall/commit/93e0e6fb0da0e478cb71f4e4b1f5d238f853eb3a))
* **dossier:** "Most played roles" bar-graph breakdown ([5eac8ed](https://github.com/sound-barrier/recall/commit/5eac8ed00e026cf6a93be46771813ef6c1dbe265))
* **dossier:** "W / L / D since last review" KPI tile ([db868d8](https://github.com/sound-barrier/recall/commit/db868d86f0246a4f55b131cb70f5fb6fb197c8e8))
* **dossier:** 8 opt-in widgets (current/longest streak, hero pool, best winrate hero, map types, time/day of week, recent 5 matches) ([6198658](https://github.com/sound-barrier/recall/commit/619865897c3d30fd3b6a1bb28ddc9025e30dd2ca))
* **dossier:** drag-to-reorder dashboard widgets, incl. cross-row ([c447cf9](https://github.com/sound-barrier/recall/commit/c447cf9474a67a09402b3c917ad8185022dbfd92))
* **dossier:** edit-mode UX polish — pill toggle, banner, hover controls, undo toast ([c87e294](https://github.com/sound-barrier/recall/commit/c87e29413feb4a8c8b25972d4f71efcebb289f3a))
* **dossier:** hide/show dashboard widgets via "Edit dashboard" modal ([07a6ae3](https://github.com/sound-barrier/recall/commit/07a6ae352481826e4f65c9438400d577e5cc3e2a))
* **dossier:** live-reflow drag with ghost source + off-grid revert ([9b4fd6a](https://github.com/sound-barrier/recall/commit/9b4fd6a6a4f91aeb56aed325efa55348ffb2d777))
* **dossier:** surface "Reset" in the edit banner with two-step confirm ([2fc1e57](https://github.com/sound-barrier/recall/commit/2fc1e577bebf947066af29ed454e601442295cde))
* **matches:** anchor workflow — plainer copy, set/clear toast, right-click ([e7f6e24](https://github.com/sound-barrier/recall/commit/e7f6e2416aab45f0fe69578a9b1cc2d2dfea5b95))
* **matches:** per-match review-status tag + sidebar toggle ([93a9003](https://github.com/sound-barrier/recall/commit/93a90032bad993b9f97d2cf0c992a5eb7e12dbf4))
* **matches:** polish anchor workflow — clearer copy, list pin, jump-to ([fdaaafd](https://github.com/sound-barrier/recall/commit/fdaaafd995faaedcc8ec93e8c2de347f71069244))
* **matches:** reviewed-by filter + "since this match" anchor ([34917c9](https://github.com/sound-barrier/recall/commit/34917c9ab511c625590b9038e9198703e0b2be3a))
* **matches:** right-click "Hide match" — third context menu item ([192da97](https://github.com/sound-barrier/recall/commit/192da97206e616d906dacd575a113711bdf389da))


### Bug Fixes

* **dossier:** pack overflow rows, span breakdowns, lift AddTile out of grid ([2dece21](https://github.com/sound-barrier/recall/commit/2dece21c74f5a3fa20fb6c9f5edbd5873a6d67f9))
* **matches:** rename "Unreviewed" → "Not reviewed", drop ✓ from default ([5633376](https://github.com/sound-barrier/recall/commit/5633376c5bebd671f0e113fba8f5bb0321ef315e))


### Refactors

* **dossier:** direct-manipulation edit mode + single-source-of-truth layout ([42b3b41](https://github.com/sound-barrier/recall/commit/42b3b41e6bea60c9574f55a13ca3cbaeb0f34850))
* **dossier:** registry-driven dashboard widgets (Phase 1 of 3) ([3e4850f](https://github.com/sound-barrier/recall/commit/3e4850f0f7f45a396766574fd9e7d0d0c63b5ca5))


### Documentation

* **contributing:** flesh out the Windows-via-WSL2 dev section ([194ac63](https://github.com/sound-barrier/recall/commit/194ac63e8af18bc4f9a7c896f94fa89aa2f24889))
* **contributing:** per-OS Dev Container notes + VS Code WSL workflow ([3595101](https://github.com/sound-barrier/recall/commit/35951010c19c2b3de1281c6d010cde4779122f85))


### CI

* GOTOOLCHAIN=auto in Dockerfile.build go-base stage ([27fed47](https://github.com/sound-barrier/recall/commit/27fed4770fd9c7754dc511cdeed85b204d5076c3))
* pin Dockerfile.build go-base 1.26 → 1.26.4 ([e5cc602](https://github.com/sound-barrier/recall/commit/e5cc602c6fa60d5cff98ba85d531d7ec0e25ca52))
* pin go-version 1.26 → 1.26.4 to match go.mod directive ([33cf048](https://github.com/sound-barrier/recall/commit/33cf0487e27ecab10b3d88224fb50ac4b644715a))
* switch go-base 1.26-bookworm → 1.26.4-trixie ([1068929](https://github.com/sound-barrier/recall/commit/106892932c515fc8cf560c1d12ce10f3403771f5))

## [0.5.0](https://github.com/sound-barrier/recall/compare/v0.4.0...v0.5.0) (2026-06-02)


### ⚠ BREAKING CHANGES

* OWMETRICS_DEBUG_DIR and OWMETRICS_METRICS_ADDR are no longer read. Use RECALL_DEBUG_DIR and RECALL_METRICS_ADDR.
* **card-state:** CardStateApi.previewOpen / previewError are gone. Use isPreviewOpen(filename) and hasPreviewError(filename) instead.
* **match-key:** the match_key format moved from `match:<ISO-with-colons>` / `unmatched:<filename>` / `ambiguous:<filename>` to `match-<ISO-with-dashes>` / `unmatched-<filename>` / `ambiguous-<filename>`. Old clients that hard-coded the colon shape stop working.
* **screenshots:** the URL shape for serving screenshot bytes changed from `/_screenshot/<filename>` to `/_screenshot/<dir-id>/<filename>`. Old URLs return 404.

### Features

* **db:** introduce SQLite migrations framework ([88ba528](https://github.com/sound-barrier/recall/commit/88ba528aa4323a42b81fe025930ab1160653be2a))
* **export:** compressed selection-aware bundle for backups + bug reports ([da5411f](https://github.com/sound-barrier/recall/commit/da5411f66937b93c28bf282a3eb4b9f46a938c48))
* **match-key:** URL-safe format — colon swapped for dash ([67110cf](https://github.com/sound-barrier/recall/commit/67110cf346c4c8bff3e45d2fe72ffbbebf51e288))
* **screenshots:** embed dir-id in screenshot URLs ([f5ce233](https://github.com/sound-barrier/recall/commit/f5ce23304517fc13f23ac1f4ee2606a8bfbbabb5))


### Bug Fixes

* **api:** boundary-validate setters, enable positive_data_acceptance ([8743eac](https://github.com/sound-barrier/recall/commit/8743eac6bf778dc8e62ada1f9ed8a429578a0e30))
* **api:** explicit 405 stubs for transfers/active path collisions ([ad0fe11](https://github.com/sound-barrier/recall/commit/ad0fe11fcd9e759d99d8935d3ba5c590b6345e12))
* **export:** non-1980 ZIP timestamps + drop screenshots_dirs leak; add bug-finder ([4e43fdd](https://github.com/sound-barrier/recall/commit/4e43fddbd7e49217c917bc216f433310989e2f2c))
* **first-run:** gate modal on active profile name, not just localStorage ([05b4bd3](https://github.com/sound-barrier/recall/commit/05b4bd31d65dab65e4ef0d3193f91371d5eebfa4))
* **matches:** j/k nav walks rendered order, not narrowedRecords ([50e8e92](https://github.com/sound-barrier/recall/commit/50e8e9283e8692481789bd12a49f3540cafcb8a1))
* **matches:** wire narrow search → matchQuery, re-arm note hit highlight ([9dec35b](https://github.com/sound-barrier/recall/commit/9dec35bb30bf1ad3a27782fd9bb7a987d01d484a))


### Refactors

* **card-state:** replace ref-bearing fields with getter functions ([c296b33](https://github.com/sound-barrier/recall/commit/c296b333401dc256f8fde3c0cf976141a07b5a12))
* **export:** dispatch import on schema version, add v1 fixture ([69ae6ff](https://github.com/sound-barrier/recall/commit/69ae6ff57be5d93ba26bdc1a58f4a58fa80db7df))
* **frontend:** consolidate preview state behind useScreenshotPreview ([63ec2fb](https://github.com/sound-barrier/recall/commit/63ec2fbb446a883e76f51e5a3038dbaaeb348eb3))
* **loading:** rename loading→parseBusy, initialLoading→firstLoadPending ([945a658](https://github.com/sound-barrier/recall/commit/945a6584be6ce7e1c245db6e9b61eefebb4ebb35))
* **matches:** extract useArchiveSelection composable ([945b3e6](https://github.com/sound-barrier/recall/commit/945b3e6131174a5f76a21bd34ad8d9624e94ad03))
* **onboarding:** extract storage key constant to its own module ([d2966ea](https://github.com/sound-barrier/recall/commit/d2966ea445d176502cd511a98b1f19679aee0cb0))
* rename OWMETRICS_* env vars to RECALL_* ([7afd4b4](https://github.com/sound-barrier/recall/commit/7afd4b420d55393e1fdc86a4fc6eca129839cb31))


### Documentation

* **bug-template:** encourage Export bundle attachments on bug reports ([b488f3b](https://github.com/sound-barrier/recall/commit/b488f3bbf801404915da93d6463852ed64ee03f3))
* **contributing:** document bug-report bundles + recall-bug-finder ([716d96c](https://github.com/sound-barrier/recall/commit/716d96c9a064331cc2f3520387e5c15c7f5e90ee))
* **debt:** prune stale Next-release-focus header ([baf6db3](https://github.com/sound-barrier/recall/commit/baf6db3a36d0d3f6c9173d027b0fbf2e184a511b))
* **debt:** refresh inventory with 17 accrued items + risk dim ([0a1601c](https://github.com/sound-barrier/recall/commit/0a1601c23c6c3b55236910981ab32ae7c6b70ece))
* drain TECHNICAL_DEBT.md to template; move 7 + 13 to ROADMAP ([534d0bc](https://github.com/sound-barrier/recall/commit/534d0bcf913de3ec4be8a90a0a675512ea18ba7f))
* embed Matches view + Match detail panel screenshots in README + book ([077a9b0](https://github.com/sound-barrier/recall/commit/077a9b05c5dc7d8e80061b0e33a238e4b61fbf65))


### Tests

* **e2e:** unskip all 10 dormant describe blocks + fix 2 prod bugs ([ae0e2da](https://github.com/sound-barrier/recall/commit/ae0e2dac314c5cbea5c80fda0f20593235f2ee74))
* **frontend:** lift SFC coverage on the four hot surfaces ([8307ac7](https://github.com/sound-barrier/recall/commit/8307ac796ea197bbc5766a8794559ed6eb6185ad))
* **metrics:** pin competitive-only filter against mixed inputs ([d2a1657](https://github.com/sound-barrier/recall/commit/d2a1657a05fa4be460afb4674660a05e02e7d545))
* **server:** smoke-test mux wiring + bump Go coverage floor to 60% ([de73b8e](https://github.com/sound-barrier/recall/commit/de73b8e6a3255d76b96310d30797272ce7568c00))
* **sse:** cover SSEHub from 0 % — 6 cases, race-tested ([01615c7](https://github.com/sound-barrier/recall/commit/01615c7d42d9d40827ba2254fe08a49ca4750b73))
* **wails:** unit-test AssetServer shim, add smoke-wails target ([75eff75](https://github.com/sound-barrier/recall/commit/75eff75d6233c6a32fbcc076530ebff536c297ef))

## [0.4.0](https://github.com/sound-barrier/recall/compare/v0.3.2...v0.4.0) (2026-06-01)


### ⚠ BREAKING CHANGES

* **profiles:** LoadProfiles no longer migrates a pre-profile <base>/{settings.json,db/} layout into profiles/main/. The earlier feat(profiles)! commit's footer promised auto-migration; this commit retracts that promise. Anyone with pre-profile data needs to either: (1) move <base>/settings.json + <base>/db/ into <base>/profiles/main/ manually before first launch, or (2) start fresh and re-parse from the screenshots folder.
* **profiles:** On-disk data layout moved from <base>/{settings.json, db/recall.db} to <base>/profiles/<name>/{settings.json,db/recall.db}. Pre-profile installs auto-migrate into profiles/main/ on first launch, so the dev's existing data carries over — but any tool or script that hard-coded the old paths (db-where.sh, ad-hoc `sqlite3 $RECALL_DATA_DIR/db/recall.db`) needs to update. The GetDataLocation endpoint still surfaces the active base, so the UI's Settings → Directories pane reflects the new layout automatically.

### Features

* **api:** add /api/v1/profiles CRUD endpoints ([5af382f](https://github.com/sound-barrier/recall/commit/5af382f5365bb349bc63103895f73fba13a7e55a))
* **api:** add `unknown` to ScreenshotType enum ([2956099](https://github.com/sound-barrier/recall/commit/2956099b3f7f7218679496f8ddc14aeea27c72ec))
* **api:** add DELETE /api/v1/matches/{matchKey} for hard-delete ([d714240](https://github.com/sound-barrier/recall/commit/d7142402717dcc06921f3f5c3f025d24fceb1c1c))
* **masthead:** add ProfileSwitcher chip for multi-profile UX ([7d8863f](https://github.com/sound-barrier/recall/commit/7d8863fb639a001842acfdb2c03f439499baacbf))
* **matches:** bulk-hide selection + Archive drawer with Delete forever ([f99add7](https://github.com/sound-barrier/recall/commit/f99add7365dc971ef41844c8fe68b4ba7bc84ab5))
* **matches:** masthead parse-queue chip + first-paint skeleton rows ([6b9be2f](https://github.com/sound-barrier/recall/commit/6b9be2fd0be56f513dd18f846776e86cbdff037f))
* **metrics:** exclude hidden matches from Prometheus scrape ([ed458a1](https://github.com/sound-barrier/recall/commit/ed458a198c32da49e3ecf219e0acf87d9f099b8f))
* **profiles:** delete affordance in Settings + first-run name modal ([2b418fb](https://github.com/sound-barrier/recall/commit/2b418fbea343e70a6ffeae90637cd4fa126d4297))
* **profiles:** introduce per-installation profiles with isolated data dirs ([c7226c2](https://github.com/sound-barrier/recall/commit/c7226c27221dfe63e695b65f5814c7ec224efb81))
* **profiles:** rename profiles + bulk-move matches between them ([2e3ccb6](https://github.com/sound-barrier/recall/commit/2e3ccb6ea1b1c238f34fe65263a2be31ea65c228))
* **scripts:** make db-*.sh family profile-aware ([5ac8d49](https://github.com/sound-barrier/recall/commit/5ac8d498558846120d770e531aaea18cd0e9fc55))
* **unknown:** hover an entry reveals a peek thumbnail ([f717a03](https://github.com/sound-barrier/recall/commit/f717a03a3629ecb0c60080ed9f0ddcb23c872a11))


### Bug Fixes

* **api:** reject null in required JSON request bodies ([561a098](https://github.com/sound-barrier/recall/commit/561a0984cfdd84f667250706cabed501c605015a))
* **api:** set Content-Type before WriteHeader on POST /profiles ([250511a](https://github.com/sound-barrier/recall/commit/250511a2b450e264625cb1f7330db65eb7685c30))
* **profiles:** gate first-run modal on the onboarding tour ([8ca446f](https://github.com/sound-barrier/recall/commit/8ca446fb01adaf18904e332d17ac2f9a97b22d8e))
* **profiles:** reload after first-run rename so masthead chip updates ([cdb2595](https://github.com/sound-barrier/recall/commit/cdb2595fdb190366ffb0137941bddb14e09dfb14))
* **profiles:** sanitise target_profile via regex before path use ([216fcfc](https://github.com/sound-barrier/recall/commit/216fcfc170dcd24af399c15ffa70d612331c4eff))
* **unknown:** anchor hover thumbnail to cursor + bump size 240→360 ([2cc2750](https://github.com/sound-barrier/recall/commit/2cc2750c81ecaa7fbe5ba7fb9d3b74d4fcb801d3))
* **unknown:** preload screenshots on view mount so hover thumb shows ([68b52a9](https://github.com/sound-barrier/recall/commit/68b52a91b13021b5e194fd086dedee7e24931f0e))


### Refactors

* **matches:** contextual multi-select + Archive bulk ops ([12bde99](https://github.com/sound-barrier/recall/commit/12bde99a400768b077a90a3495d2a67acc0ae21d))
* **profiles:** drop pre-profile migration; fresh installs only ([50eea10](https://github.com/sound-barrier/recall/commit/50eea105a0361dc6633062448b328007976810bd))


### Documentation

* document multi-profile layout across README + docs + CLAUDE.md ([7fb745f](https://github.com/sound-barrier/recall/commit/7fb745f3ea4d60848fdad35a8e842afaeade2277))
* **readme:** surface ROADMAP.md via badge + TOC ([7220d34](https://github.com/sound-barrier/recall/commit/7220d34e01199e3cce2cb86821632798e54508fd))


### CI

* **schemathesis:** extract to shared script + add pre-push lefthook hook ([3d8e5c4](https://github.com/sound-barrier/recall/commit/3d8e5c4b70c0d1445a6c99f52180ab0753b32b16))


### Tests

* **matches:** cover the Move-to-profile picker in MatchesView SFC ([13e5d2f](https://github.com/sound-barrier/recall/commit/13e5d2f998b634025adcbfc91274f0f80b4bd0b3))
* **profiles:** pin &gt;2-profile + per-profile-screenshots invariants ([a45c9fa](https://github.com/sound-barrier/recall/commit/a45c9fadffd83f1f058043a3b74466971468b527))

## [0.3.2](https://github.com/sound-barrier/recall/compare/v0.3.1...v0.3.2) (2026-05-31)


### Features

* **lightbox:** screenshot prev/next within the match + h/l aliases ([4a800c6](https://github.com/sound-barrier/recall/commit/4a800c61a942bd6421dcbfd1fc904d98aaf10178))
* **theme:** map prefers-color-scheme: dark to OW-gray "dark" not "night" ([435569f](https://github.com/sound-barrier/recall/commit/435569fce3521a0724e758b060256a8dcbae1002))
* **tour:** cover ambiguous attribution in the onboarding walkthrough ([cb61204](https://github.com/sound-barrier/recall/commit/cb61204a67995a1497e54ee4208e1d88a0c452a1))
* **tour:** make the walkthrough actively demonstrate UI interactions ([0804a13](https://github.com/sound-barrier/recall/commit/0804a13b5955d135f15b103ca504e379174a82a1))
* **tour:** spotlighted product walkthrough with demo data overlay ([ecede2b](https://github.com/sound-barrier/recall/commit/ecede2b68fe8de45a2b00718205acbd3ae333396))
* **tour:** UX polish — callout placement, scroll lock, drag, step 4 retarget ([65312a1](https://github.com/sound-barrier/recall/commit/65312a100a53340a3874a3b55af0ecee898c9f06))
* **tour:** wire App.vue handlers for narrow + filter actions ([fe5b591](https://github.com/sound-barrier/recall/commit/fe5b59114b0408e5cc431a36436b4a3f7b0a16b9))


### Bug Fixes

* **tour:** honor explicit placement + wait for target slide-in to settle ([d601531](https://github.com/sound-barrier/recall/commit/d601531875c96370adc9759670c230592938e368))


### Refactors

* **nav:** move Analysis tab after Unknown so Unknown stays 04 ([20cba82](https://github.com/sound-barrier/recall/commit/20cba826b0ceacfa8703dbea2e66a501fb27d1a4))


### CI

* **bundle-size:** extract budget check to scripts/, add lefthook gate ([cbae1e9](https://github.com/sound-barrier/recall/commit/cbae1e9443041cc0d2860d73c338bed12c95a097))


### Tests

* **theme:** update e2e to expect "dark" on OS-driven dark preference ([9625f02](https://github.com/sound-barrier/recall/commit/9625f02d3bc7ac0f00b7897454314901a3363dcb))
* **tour:** extract rectsOverlap helper + lower lines threshold 68→67 ([eef3746](https://github.com/sound-barrier/recall/commit/eef374663f11bd5f61b87816fbb5dfc025a581f5))
* **tour:** update step counts + pin active-demo behaviour ([518e1ce](https://github.com/sound-barrier/recall/commit/518e1ce445fc8e562e55002995ccbb11bc3408ae))

## [0.3.1](https://github.com/sound-barrier/recall/compare/v0.3.0...v0.3.1) (2026-05-31)


### Features

* **dossier:** show in-bar play-count on Most-played-maps rows ([ae48192](https://github.com/sound-barrier/recall/commit/ae48192fc76fe497c33692c1263ca802c76ae6c6))
* **matches:** rank Top heroes by play time, surface time in the bar ([7d361e9](https://github.com/sound-barrier/recall/commit/7d361e9c20dae988e488a49110ba787020da5993))
* **matches:** rename Top→Most played, add Total time played tile ([38644a4](https://github.com/sound-barrier/recall/commit/38644a4b72c9f31d9e3f5dc5c3d05e50a8c08da3))
* **matches:** replace Record tile with Avg K/D/A per 10min ([0e05011](https://github.com/sound-barrier/recall/commit/0e05011fdf2741adb7814007a15e3887502ee11f))
* **matches:** show top hero win rate over ≥20% matches in the KPI tile ([29098d8](https://github.com/sound-barrier/recall/commit/29098d8ac2f4deb26b60aff2743596d3f25f3671))
* **settings:** add Detect/Change/Reset cluster to the Tesseract row ([0a48221](https://github.com/sound-barrier/recall/commit/0a4822136daa0e7a3dddc05643d57ea6df3948a0))
* **settings:** replace Reveal scheme call with backend action, add Reset ([0313696](https://github.com/sound-barrier/recall/commit/03136969135672a896d197f98556d1ce105a916a))
* **theme:** add OW Dark theme grounded on Overwatch brand gray ([c62975d](https://github.com/sound-barrier/recall/commit/c62975d320b84047646957532d0dc2e38b210ff3))
* **theme:** add OW Light theme grounded on Overwatch white ([43ae8bd](https://github.com/sound-barrier/recall/commit/43ae8bd570b00ca2e9958a39eb4264588a9bbd99))
* **theme:** collapse to Day / Dark / Night / High contrast set ([4c3c6c2](https://github.com/sound-barrier/recall/commit/4c3c6c26cc14ef9b64a3bf564b9c5de76d59b1b6))


### Bug Fixes

* **correlation:** auto-adopt corroborated EAD candidates in 5-30m zone ([7fb9de8](https://github.com/sound-barrier/recall/commit/7fb9de89171ce5f692b9e44b366541c803bf54dd))
* **masthead:** restore RECALL brandmark legibility in high-contrast ([59e7ebb](https://github.com/sound-barrier/recall/commit/59e7ebb441c389d7833bdec486d6dd035e11e927))
* **masthead:** user-pulled update check + dev-build gate for Analysis ([64bbff3](https://github.com/sound-barrier/recall/commit/64bbff3477e05f34201686bf9fd9a9d817250b31))
* **matches:** align masthead W/L/D with MatchesView Record tile ([329dc5a](https://github.com/sound-barrier/recall/commit/329dc5a22264c420dea8f4c57afc9dfac76dedff))
* **settings:** keep ScreenshotsDir on transient access failures ([d890815](https://github.com/sound-barrier/recall/commit/d890815df37107df96e28121142e7d3303b1d30b))
* **settings:** show Tesseract install paths for the host OS only ([0e88442](https://github.com/sound-barrier/recall/commit/0e884426f4bd73829a1a40f54cc79daf019bbebe))
* **theme:** bump --loss in Dark to clear AA on tinted bg ([8877595](https://github.com/sound-barrier/recall/commit/88775952c81810d3b0c24564a63caf9787ef069e))
* **unknown:** clickable screenshot previews + ambiguous source preview ([d37dc60](https://github.com/sound-barrier/recall/commit/d37dc60793b63c9dd92f39bc693c2622bb42935e))
* **unknown:** local expand state — stop opening Matches detail panel ([5a4fd9b](https://github.com/sound-barrier/recall/commit/5a4fd9bde6824c1c92de56bee08e9e0c388e4883))


### Refactors

* **api:** drop unused IS_WAILS export ([4a76e77](https://github.com/sound-barrier/recall/commit/4a76e77e4cb3470d69608f558830400b65617a40))
* **settings:** drop unused isReadableDir helper ([e94cf82](https://github.com/sound-barrier/recall/commit/e94cf82aa6f16620c1cdba616f657b8fc5ddbba8))


### Documentation

* **claude:** document theme set, dev-build gate, update-check pattern ([f706338](https://github.com/sound-barrier/recall/commit/f706338c156a9a5ed00001ed161d209b79e48745))


### CI

* bump total JS budget 270 → 275 KB for the Engine cluster ([152eed4](https://github.com/sound-barrier/recall/commit/152eed48f1f3f74e07cb09d476f2706a5cf54718))

## [0.3.0](https://github.com/sound-barrier/recall/compare/v0.2.5...v0.3.0) (2026-05-30)


### ⚠ BREAKING CHANGES

* Matches view UX is rebuilt. The FilterRail multi-popover is replaced by a consolidated left side panel; nested Y/M/W/D group expand is replaced by single-axis sort + group controls; per-match cards are replaced by compact leaf rows that drill into the existing detail panel. Unknown-map matches hidden by default. No backwards-compatible shim — pre-1.0, no deployed users to migrate.
* dropped App methods `SetLeaverAnnotation` and `ClearLeaverAnnotation` from the Wails IPC + HTTP surface. Callers must use `SetMatchAnnotation` with the full annotation row. The SQLite migrations layer is gone — in-place upgrades from older binaries that lacked `screenshots_dir_id` won't auto-add the column. `useWeekStart` localStorage values `"sunday"` / `"monday"` no longer hydrate; affected users fall back to the default of 0.
* filter-preset snapshots with the legacy `noteSearch` key no longer hydrate the search clause. Users with old presets will see the saved search field empty on first load.
* filter-preset snapshot field renamed from `noteSearch` to `matchQuery`. Legacy `noteSearch` localStorage values are still accepted via the parser's fallback, so existing presets keep loading.

### Features

* **api:** add PUT /api/v1/matches/{matchKey}/resolution ([a275aed](https://github.com/sound-barrier/recall/commit/a275aed6a4fed6c5ef07a0cbcb744bf1b50ddba3))
* **app:** surface ambiguous candidates on MatchRecord ([79a1c3a](https://github.com/sound-barrier/recall/commit/79a1c3af08732f41ccf722de75e34ff12363b49a))
* **cheatsheet:** context-gated bindings + capture-phase Esc ([b18efae](https://github.com/sound-barrier/recall/commit/b18efaec79199bf0ee56e7a62edf3ec6aa937416))
* **cheatsheet:** scroll with j / ↑ / k / ↓; swallow every other key ([4fde277](https://github.com/sound-barrier/recall/commit/4fde27714c22175774c53e38181c392425224401))
* **correlation:** allow multi-hero bridging via per-match hero set ([6321caf](https://github.com/sound-barrier/recall/commit/6321caf4ab8c1dea06bb52541d5489b1878b00c4))
* **correlation:** surface timestamp-window ties as ambiguous ([dcf2d87](https://github.com/sound-barrier/recall/commit/dcf2d878bdd51bbe378622c261d7713c428a7b32))
* **correlation:** time-bound EAD bridge to 30 min ([ecbdb2d](https://github.com/sound-barrier/recall/commit/ecbdb2d4fc45c766265a85d652e0452e712ed930))
* **db:** add ambiguous_screenshots tables + resolver methods ([e3d5461](https://github.com/sound-barrier/recall/commit/e3d5461c320f237add4a9935a089208ea2262b18))
* **detail-panel:** float Rank Update above Match Journal when present ([cc32e24](https://github.com/sound-barrier/recall/commit/cc32e24ec5a5ed2884627da12625f440ceb37d78))
* **detail-panel:** fullscreen screenshot lightbox ([e1e49b1](https://github.com/sound-barrier/recall/commit/e1e49b117c2918164eb53a029af25cb823e471fd))
* **detail-panel:** heroes-played always starts expanded on match select ([1930792](https://github.com/sound-barrier/recall/commit/1930792b6443890fcac7ba73dd6f983616433271))
* **detail-panel:** move Leaver + Match Stats above Match Journal ([da0da51](https://github.com/sound-barrier/recall/commit/da0da51d6e863e0860c21115beaef65932b34df6))
* **detail-panel:** rAF momentum scroll for ↑ / ↓ in the panel body ([835e283](https://github.com/sound-barrier/recall/commit/835e28321c52b58ed04ec0c4dbc0139a70b56f83))
* **detail-panel:** reorder sections + Match Stats label + rare Rank framing ([4f695b1](https://github.com/sound-barrier/recall/commit/4f695b1b3c875f917c685e64c1f4f8ffd7ad2f25))
* **detail-panel:** treat the panel as a real modal — Tab + / stay inside ([c0b4a83](https://github.com/sound-barrier/recall/commit/c0b4a83c7895dc443e28438ff2dba40ce8355a86))
* drop legacy noteSearch fallback in filter-preset parser ([cca121e](https://github.com/sound-barrier/recall/commit/cca121ed6d9d51f724fa7004046fd49b3fb0fad6))
* drop legacy paths — fresh-install only ([171541f](https://github.com/sound-barrier/recall/commit/171541feda544902e47b8c62e854d08594631675))
* global match search with vim-style scoped clauses ([5934fbf](https://github.com/sound-barrier/recall/commit/5934fbf50b4d964c1c656c4a9d2828de2347f2d3))
* **matches:** collapsible Heroes Played + Match Journal redesign ([79d47fd](https://github.com/sound-barrier/recall/commit/79d47fd13acd117e763a5d2f28de2ff137012b0e))
* **matches:** detail panel instead of inline expansion (EVAL) ([a1665a5](https://github.com/sound-barrier/recall/commit/a1665a54e48004c1a88b45124e1e494c8fef8f76))
* **matches:** filter-preset save & recall menu ([a01a979](https://github.com/sound-barrier/recall/commit/a01a979a7e38c5385ece637d20428efb1fe4b147))
* **matches:** hit highlighting + click-to-edit preview on note row ([0579de3](https://github.com/sound-barrier/recall/commit/0579de391a0ffef42e2a0d6f3485fcec2c9742ff))
* **matches:** resolve ambiguous attribution in Unknown tab ([4e3bef5](https://github.com/sound-barrier/recall/commit/4e3bef5693d910f75ed6be904beb41fc4832f987))
* **matches:** sticky group-jump timeline rail ([e356542](https://github.com/sound-barrier/recall/commit/e3565426e511b095cd79b6e3d794079a3cc3ff70))
* **matches:** timeline arrow keys + search auto-reveal in detail panel ([6699cbd](https://github.com/sound-barrier/recall/commit/6699cbd6ef90aaa0972ae8e7f337e6006f6f86a5))
* **onboarding:** first-launch briefing overlay ([4faa545](https://github.com/sound-barrier/recall/commit/4faa54579a161a305cca63f11ce00c678c7cc0cb))
* redesign Matches view as set-workspace ([e41a6c5](https://github.com/sound-barrier/recall/commit/e41a6c5b847b25df5409a8e9352469297944f87e))
* **shortcuts:** keyboard bindings + cheatsheet modal ([9c40eb1](https://github.com/sound-barrier/recall/commit/9c40eb1ed774d7f3f3a224ac44bd3b53a797c30a))
* **theme:** high-contrast variant + OS-preference autodetect ([86ad1e0](https://github.com/sound-barrier/recall/commit/86ad1e078d46bad58b8618b06826cf8f6f6a2b99))


### Bug Fixes

* **api:** require note arg in SetLeaverAnnotation for Wails bridge ([d809175](https://github.com/sound-barrier/recall/commit/d809175b66d53444c18bbd0a375683dc70046722))
* **cheatsheet:** Esc routes through [@close](https://github.com/close) so ? reopen works ([5973012](https://github.com/sound-barrier/recall/commit/597301258e95e93d004eaa4bbb92aaa0bd4a03c7))
* **detail-panel:** Esc in a text field blurs the field, not the panel ([98bf056](https://github.com/sound-barrier/recall/commit/98bf056dabc470840beaf59c0ffac4b876b42cbd))
* **detail-panel:** inert background to fully contain focus ([707d17d](https://github.com/sound-barrier/recall/commit/707d17dec13e0fde8277284129c1022316f893f3))
* **detail-panel:** nav buttons show ← / → to match key bindings ([8331e32](https://github.com/sound-barrier/recall/commit/8331e32cabc2dd123dd9547194f5a3582590e37f))
* **matches:** dossier breakdown share + no-date section position ([ea9d91a](https://github.com/sound-barrier/recall/commit/ea9d91a6c3fb99a8178769f4de1b819db6a02aec))
* **matches:** Esc clears + blurs the match-search input ([a079a41](https://github.com/sound-barrier/recall/commit/a079a416ee08a3389b893c368046a688e0aa561c))
* **matches:** preserve other annotation fields on leaver-chip click ([27f5279](https://github.com/sound-barrier/recall/commit/27f5279ef32e407a1406e82f565220d59eee2305))
* **settings:** validate screenshots folder on startup + clarify the Folders UI ([0234390](https://github.com/sound-barrier/recall/commit/0234390de83777a5bdcb33475b78adabde2a7d33))
* **update:** use semver comparison so installed releases stop prompting upgrades ([1c49eae](https://github.com/sound-barrier/recall/commit/1c49eae6631d726f88333d9e46cae9e883abeebd))


### Refactors

* **ambiguous:** drop the marker-only parent table ([6ba93fa](https://github.com/sound-barrier/recall/commit/6ba93fa4e1c2b742e5ea470bb208887341a36632))
* **matches:** extract FilterCombobox component ([49a1a82](https://github.com/sound-barrier/recall/commit/49a1a821a29fc8b16fa30c2d6a1a29cb3cf7b05a))
* **matches:** extract narrow + group + dossier composables ([598b136](https://github.com/sound-barrier/recall/commit/598b1369ce4d2186e55a1b6a22a5fc58943a6860))
* **matches:** lift narrow state so selection tracks the filter ([416df5e](https://github.com/sound-barrier/recall/commit/416df5eaa7509eea3082a3110bfe8c4f6f16d766))
* **matches:** rip dead Expand All button + rename isExpanded → isSelected ([7b4b4c7](https://github.com/sound-barrier/recall/commit/7b4b4c75e062c27c5fec6ef5589dbbcd24b47588))


### Documentation

* **claude:** allow breaking changes declared via Conventional Commits ([7cd9a48](https://github.com/sound-barrier/recall/commit/7cd9a485172db8d56a0a112a8a6ccdbb968a7baa))
* **claude:** extend Helper scripts table to cover newer entries ([5e78368](https://github.com/sound-barrier/recall/commit/5e7836885f27159d5d0611f9b4db76cfab135e8b))
* **claude:** pin gotchas surfaced by the detail-panel PR + fix stylelint ([01fba93](https://github.com/sound-barrier/recall/commit/01fba93a8f4dd475d29d08397e83eea42aa743b4))
* describe detail panel + remove dead Expand/Collapse-all entries ([dd99a07](https://github.com/sound-barrier/recall/commit/dd99a07fc90a6cffb637213b4456b61c1817a43a))
* explain Needs-your-review section in unknown-screenshots.md ([ffb7708](https://github.com/sound-barrier/recall/commit/ffb7708b48e60158a240a16aabfa2e5487bbbf61))
* **features:** mark "Match notes search" as shipped ([0273c9a](https://github.com/sound-barrier/recall/commit/0273c9a1dfbd95b2ad3a0adf550bf25e608a67e2))
* log detail-panel + lightbox + cheatsheet feature surface ([5dddcf8](https://github.com/sound-barrier/recall/commit/5dddcf83a9ffb45dea99fb9f881d48541c4bb34a))
* refresh feature backlog + UI recommendations + filtering chapter ([26d4b22](https://github.com/sound-barrier/recall/commit/26d4b228074e742e780034fcb27125eeca56897c))
* refresh for set-workspace redesign ([2a4c546](https://github.com/sound-barrier/recall/commit/2a4c546f05ce9c8c54aff9ea87dd84b52b5eab76))
* **releases:** correct wall-clock estimate against measured runs ([7258dc9](https://github.com/sound-barrier/recall/commit/7258dc91818a593eba1ed68fdfac59c2e7e524d7))


### Tests

* **app:** 400-screenshot correlation stress dataset ([0cbac62](https://github.com/sound-barrier/recall/commit/0cbac6229f6684b0cf8e4b89f41c88a3bfdc7d43))
* **app:** cohort E exercises real timestamp-window ambiguity ([f0b04d6](https://github.com/sound-barrier/recall/commit/f0b04d6d7b4c0acb2f6c8feb22a3b5a39cc9109e))
* **app:** update cohort F + G stress expectations ([9dabafc](https://github.com/sound-barrier/recall/commit/9dabafc66f64acc38706bc1dd78a56f886e72841))
* **e2e:** cover auto-close + cheatsheet + lightbox click-outside contracts ([53aee7d](https://github.com/sound-barrier/recall/commit/53aee7d6d2f4ca6a82df1eec765d5d0a74f5f7e9))
* **e2e:** pre-dismiss the onboarding tour for non-tour specs ([d12e71a](https://github.com/sound-barrier/recall/commit/d12e71acb26ba1e3538567787c21e7b9b4ff7095))
* **e2e:** skip pre-redesign specs pending set-workspace rewrites ([fdcd496](https://github.com/sound-barrier/recall/commit/fdcd496cae2b9c72be65bbdfd74b50c2a89b9126))
* **matches:** cover useIncludeUnknown + drop unused heatmap exports ([b65bb87](https://github.com/sound-barrier/recall/commit/b65bb8739a5634e0c832ff135b0807b483be6f8c))
* **matches:** migrate body assertions from MatchCard.test.ts to MatchDetailPanel.test.ts ([357f7f7](https://github.com/sound-barrier/recall/commit/357f7f7af189189b51e0acef000056ae2fd8a03f))

## [0.2.5](https://github.com/sound-barrier/recall/compare/v0.2.4...v0.2.5) (2026-05-27)


### Bug Fixes

* **release-please:** repair stale-label cleanup in push-release-tag.sh ([8e4a484](https://github.com/sound-barrier/recall/commit/8e4a4849563bc42d5275738ac14cd53202e4ae8e))

## [0.2.4](https://github.com/sound-barrier/recall/compare/v0.2.3...v0.2.4) (2026-05-27)


### Documentation

* **releases:** align RELEASES.md with current pipeline state ([0559c3f](https://github.com/sound-barrier/recall/commit/0559c3f9dba7411ae22dd580604c971aaa860fbd))


### CI

* **release-please:** auto-push the release tag after PR merge ([e30cd65](https://github.com/sound-barrier/recall/commit/e30cd65bbb82cc52adfde731dcf4a5c4c522fe3c))
* **release-please:** drop RELEASE_PLEASE_TOKEN PAT, use GITHUB_TOKEN ([f6d02d9](https://github.com/sound-barrier/recall/commit/f6d02d9895a32420bf60ecdcb038d0064bb4d6c5))

## [0.2.3](https://github.com/sound-barrier/recall/compare/v0.2.2...v0.2.3) (2026-05-27)


### CI

* bump Node 20 actions to Node 24 ahead of June 2 forced cutover ([2038d68](https://github.com/sound-barrier/recall/commit/2038d689bb4b898e9bc5184feaa3cb65f43efa9d))
* **release:** matrix-parallel builds + shared cache + post-release container push ([bff6318](https://github.com/sound-barrier/recall/commit/bff63188ccb48f2ac2b39c3d66c88dbbf8bf391a))

## [0.2.2](https://github.com/sound-barrier/recall/compare/v0.2.1...v0.2.2) (2026-05-27)


### Bug Fixes

* **release:** retry hdiutil create on "Resource busy" flake ([7cc4262](https://github.com/sound-barrier/recall/commit/7cc42625a758f50ef3ef80c2d7e01c6c68e90199))
* **release:** skip-github-release so release-please pushes the tag ([29d3cc5](https://github.com/sound-barrier/recall/commit/29d3cc550def3165d5147aed76145c05f27f97d5))

## [0.2.1](https://github.com/sound-barrier/recall/compare/v0.2.0...v0.2.1) (2026-05-27)


### Bug Fixes

* **release:** create draft release first to dodge GitHub immutability race ([4606fb6](https://github.com/sound-barrier/recall/commit/4606fb6fdce0848bc7cb5c90ab71892bce3cdec3))

## [0.2.0](https://github.com/sound-barrier/recall/compare/v0.1.4...v0.2.0) (2026-05-27)


### ⚠ BREAKING CHANGES

* **api:** version under /api/v1/ and use REST-conventional verbs
* **db:** per-screenshot 3NF schema + read-time aggregation

### Features

* **data:** CSV export/import alongside JSON (auto-detect on import) ([5e2b48b](https://github.com/sound-barrier/recall/commit/5e2b48b663070b28a21a5549573d934bef6970c4))
* **data:** expose DB location + JSON export/import for backups ([42d03d2](https://github.com/sound-barrier/recall/commit/42d03d20091c5ccc1a625b9e03d6bb2c13513453))
* **db:** record screenshots-folder per parsed screenshot (3NF) ([2b4c0b4](https://github.com/sound-barrier/recall/commit/2b4c0b4a734a99a8b3516cc2fb99c5bada514fe3))
* **ingest:** live-stream matches + persistent parse-status footer ([5c8c32a](https://github.com/sound-barrier/recall/commit/5c8c32a2f921dbb82c1ff392a691e014096ab421))
* **matches:** aggregate-stats panel + active-filter pills + filtered-empty state ([aa18b46](https://github.com/sound-barrier/recall/commit/aa18b46a4ce85ae661afa926ddddcb902cfa414b))
* **matches:** compact-density toggle with inline E/A/D + damage ([70feb59](https://github.com/sound-barrier/recall/commit/70feb5962f1f346712fb1c120b5087d47a4ef483))
* **matches:** free-text note search in the FilterRail ([f527f27](https://github.com/sound-barrier/recall/commit/f527f27249fafbc1a426cd154266c399a2e9e2e7))
* **matches:** per-match leaver annotation + W/L/D handling preference ([20fb54d](https://github.com/sound-barrier/recall/commit/20fb54dbd02732f837cd2efb6e286b9042bbb407))
* **matches:** per-match notes, replay code, group members ([bdea028](https://github.com/sound-barrier/recall/commit/bdea0285c629f082058380fbe1c6fff2332dc805))
* **matches:** soft-delete (hide) matches with confirmation + unhide ([e153c19](https://github.com/sound-barrier/recall/commit/e153c19fee27f53f1dfb1f7a3f5611c952df382b))
* **matches:** user-defined match tags with quick-add + filter ([c6992c2](https://github.com/sound-barrier/recall/commit/c6992c2440a206fac8ff7327cff0cb6428a388e1))
* **owdata:** YAML source-of-truth for OW hero + map roster ([74cc3de](https://github.com/sound-barrier/recall/commit/74cc3defaebd0e67978c30d60bf1c91645f3fcfb))
* **settings:** auto-detect screenshots folder on first run ([5e03b66](https://github.com/sound-barrier/recall/commit/5e03b6665aff0151e528872aad31e4eb59d7856b))
* **settings:** RECALL_DATA_DIR env override for dev DB inspection ([6a913fe](https://github.com/sound-barrier/recall/commit/6a913fee553950d262c4da9f34862341da4d9135))
* **settings:** remove Open-folder buttons from Data Location rows ([aa45b09](https://github.com/sound-barrier/recall/commit/aa45b097ba3ac7c8ebfd18caa24e18228ae3684d))
* **settings:** UX pass — empty-state hero, swatch theme picker, compact calendar grid ([bf4268e](https://github.com/sound-barrier/recall/commit/bf4268e80482bb77c7214c900d35c169a068352b))


### Bug Fixes

* **a11y:** bump --text-mute + drop .min-play-or opacity for WCAG AA ([f463bc2](https://github.com/sound-barrier/recall/commit/f463bc2c554ddd0a43b6f1a0cb3df6e581153538))
* **api:** pass single struct arg to SetMatchAnnotation in Wails mode ([a6fbb95](https://github.com/sound-barrier/recall/commit/a6fbb9576e5d02224bc03e60bca234cdc1cf3312))
* **app:** one failing endpoint no longer fakes a "Tesseract not detected" banner ([1816d89](https://github.com/sound-barrier/recall/commit/1816d898e08c7c4d01ec488cbab596c6771801ee))
* **ci:** point schemathesis at /api/v1/ routes ([da5e98d](https://github.com/sound-barrier/recall/commit/da5e98d3e2524f48468f5cb5eb3f0245992c3814))
* close out all three TECHNICAL_DEBT.md items ([5029a8e](https://github.com/sound-barrier/recall/commit/5029a8ee3b98df27e2260c789e930891b9e989fb))
* **matches:** a11y role on annotation marks + hermetic RECALL_DATA_DIR for e2e ([e5e4872](https://github.com/sound-barrier/recall/commit/e5e4872296f6e64a21d8a5db5817d43972a173e0))
* **parse:** emit match-updated during OCR, not after ([4a2be81](https://github.com/sound-barrier/recall/commit/4a2be81b0849cfa46a6c6531ef1ea68d417488c3))
* **security:** quote parseErr in parse-failure log (CodeQL go/log-injection) ([dd30572](https://github.com/sound-barrier/recall/commit/dd30572ff374741c1aa7e3ec803644bf2d9f2cdb))
* **security:** sanitize log lines with user-controlled paths (CodeQL go/log-injection) ([6f6112f](https://github.com/sound-barrier/recall/commit/6f6112fe26825e2d2fe3486fc194aea684fa6754))
* **settings:** move shared Settings CSS out of scoped block ([38c028e](https://github.com/sound-barrier/recall/commit/38c028e0612f84cfaecd85d8ce369f436de5a8a2))
* **settings:** un-clip help tooltip + cap long path-value chips ([54da338](https://github.com/sound-barrier/recall/commit/54da338f98ba3035720c46e35602ef21a8590b61))
* **test:** allow .steam / .wine prefixes under HOME in probe test ([277563c](https://github.com/sound-barrier/recall/commit/277563c171ee1df1ec02441cb7a6d8e4a03a4541))
* **theme:** drop Settings-only Futura typeface override ([56f9989](https://github.com/sound-barrier/recall/commit/56f998982c7db32f75bfb13fdad5be10eb07e7ca))
* **theme:** page-wide opacity wash after first Settings visit ([80a2c66](https://github.com/sound-barrier/recall/commit/80a2c668443293e2b0d6ea947dcff2c472a9226a))
* **theme:** rebuild light palette to clear WCAG AA across surfaces ([eb7ae87](https://github.com/sound-barrier/recall/commit/eb7ae87c3f0ad37a1da5b3aa1481a8110346c154))


### Refactors

* **api:** collapse Wails-vs-fetch branching into _dualVoid helper ([404bf05](https://github.com/sound-barrier/recall/commit/404bf058afb4a6767366a64ec2b8902c752b65ae))
* **api:** version under /api/v1/ and use REST-conventional verbs ([239ca4e](https://github.com/sound-barrier/recall/commit/239ca4edf89ce1e7c0504e852e03dbefd2228845))
* **app:** extract backup/restore flow into useBackupRestore composable ([f2c1687](https://github.com/sound-barrier/recall/commit/f2c16879ae897167a3a1f3d6e4f10cec807d4d7b))
* **app:** extract clear-database flow into useClearDatabase composable ([4b58791](https://github.com/sound-barrier/recall/commit/4b587914d0842f51339089d8ad4e53da1085e133))
* **app:** extract feature toggle pattern into useFeatureToggle ([abfc735](https://github.com/sound-barrier/recall/commit/abfc7353173b9dfef23f96dde92a1637c7822d00))
* **app:** extract modal focus trap into useModalFocusTrap composable ([4e922ce](https://github.com/sound-barrier/recall/commit/4e922ce5d6d8810fd612f0df06b2021e0055081a))
* **app:** extract screenshots dir + probe into useScreenshotsDir ([4b0483e](https://github.com/sound-barrier/recall/commit/4b0483e4b1025166f3bd80020dfc5df745caa80b))
* **app:** extract SSE event subscriptions into useEventStream ([48ab518](https://github.com/sound-barrier/recall/commit/48ab5187119445f977e755aa5019f0548e278cfa))
* **app:** extract tab keyboard nav into useTabKeyboardNav composable ([3474c2a](https://github.com/sound-barrier/recall/commit/3474c2a10fb3a4dc88b885ee722b0e85423fb04b))
* **app:** extract Tesseract status into useTesseractStatus composable ([8b9bb9d](https://github.com/sound-barrier/recall/commit/8b9bb9d245a48477985e03022a04cfa300982a38))
* **composables:** collapse 7-way persisted-preference duplication into usePersistedRef ([5728ba6](https://github.com/sound-barrier/recall/commit/5728ba6a02faf7aa8eed6c8c6493c31dfef432d9))
* **db:** drop match_annotations migration plumbing — 0.2.0 is a clean cut ([1c35c59](https://github.com/sound-barrier/recall/commit/1c35c59f5a79c9b7b9a4de8d4a3f3ec1e8cf8a35))
* **db:** per-screenshot 3NF schema + read-time aggregation ([ecc4f2f](https://github.com/sound-barrier/recall/commit/ecc4f2f1832c00ecc7e17704c88092b5d652c0e8))
* **db:** split store.go into file-per-concern ([1328879](https://github.com/sound-barrier/recall/commit/13288798a49e72c6c68e1f91614c46941418dbca))
* **filter-rail:** extract MinPlayInput + LeaverSegmented sub-components ([f1810b5](https://github.com/sound-barrier/recall/commit/f1810b55b37e722613028f7e90c542bbdcde13cb))
* **match-card:** extract MatchCardDanger for the soft-delete row ([577a82a](https://github.com/sound-barrier/recall/commit/577a82a04d753624e4251991ee5742e50a280d21))
* **matches:** extract MatchCardExpanded (annotation + stats + sources) ([b956c29](https://github.com/sound-barrier/recall/commit/b956c29904aa1d2ecfb47e4cff305ce114cb04d2))
* **matches:** extract MatchCardHeader (collapsed view) ([dd7a155](https://github.com/sound-barrier/recall/commit/dd7a155c7ed7070f7b9d9a456ada2e0a73103a2c))
* **settings:** extract SettingsAdvanced panel (Grafana + Clear DB) ([a56d8dd](https://github.com/sound-barrier/recall/commit/a56d8ddfd2344a1f808f1446a06ec398ef319e9b))
* **settings:** extract SettingsAppearance panel (theme swatches) ([5010f8f](https://github.com/sound-barrier/recall/commit/5010f8fd4c4036be7502bb7659637bf89625c5b4))
* **settings:** extract SettingsBackupRestore panel ([c1d0aba](https://github.com/sound-barrier/recall/commit/c1d0aba1020b6bf7c2c8e5be045e41b8b3ace49b))
* **settings:** extract SettingsCalendar panel; downscope item [#5](https://github.com/sound-barrier/recall/issues/5) ([fe3076e](https://github.com/sound-barrier/recall/commit/fe3076eaa28f73ddde0361a6dd281e5ecc96bf0b))
* **settings:** extract SettingsEngine panel (Tesseract) ([07b42b4](https://github.com/sound-barrier/recall/commit/07b42b485f26a9a553d155c84d488bca4c5c8fd3))
* **settings:** extract SettingsFolders panel (Directories) ([7cef0eb](https://github.com/sound-barrier/recall/commit/7cef0eb92c725c697c6b5192d2e9adc1b942124b))
* **testing:** single dbtest.Fake replaces the two divergent fakeStores ([031b100](https://github.com/sound-barrier/recall/commit/031b100dcd56f3c3c6e047aa60d8a757f62aa1fb))
* **ui:** consolidate config in Settings; Parse tab does one job ([c09c48b](https://github.com/sound-barrier/recall/commit/c09c48b8913dae5dbcde27c0eeaabc48435c6ccc))


### Documentation

* add FEATURES.md feature backlog with triage workflow ([746c589](https://github.com/sound-barrier/recall/commit/746c589b3558fb9282032b0a659ce7c9e9f48f30))
* **api:** add operationId to every OpenAPI route ([e8adf23](https://github.com/sound-barrier/recall/commit/e8adf23bf0e5619d17a94bb0323f57fd02ac40cb))
* **app:** drop orphan TECHNICAL_DEBT.md [#1](https://github.com/sound-barrier/recall/issues/1) reference ([6e081b7](https://github.com/sound-barrier/recall/commit/6e081b7b5846be6089b43a191c2bda831a118d71))
* capture future Matches-view UX recommendations ([a49b7ce](https://github.com/sound-barrier/recall/commit/a49b7ce135d6a4a3df09acd1ba5c286c9aa165f2))
* **claude:** canonical REST API design guide ([f90c138](https://github.com/sound-barrier/recall/commit/f90c1388e2b18c325ca55760d37d0ee948231217))
* **claude:** fix stale references after API redesign ([97da36b](https://github.com/sound-barrier/recall/commit/97da36b7f0ecc06710266eea0635d55fc7637541))
* **claude:** pin three conventions surfaced by the match-deletion PR ([8fb943b](https://github.com/sound-barrier/recall/commit/8fb943bcc1c770f87eaa17009232f6f19ef03df5))
* **claude:** refresh stale rosters + surface e2e in make/composables sections ([bbf8df0](https://github.com/sound-barrier/recall/commit/bbf8df06d6e3cc7e875cdc426d2d0da6c454964f))
* **claude:** repair currency drift from per-screenshot-table refactor ([e774107](https://github.com/sound-barrier/recall/commit/e774107a9c320ba1d38a741b7a7011cd52e2bd23))
* **claude:** require failing Playwright e2e before any UI feature ([2f8a9c0](https://github.com/sound-barrier/recall/commit/2f8a9c0fa393fb80655080c1d2f85e0eae021de8))
* **claude:** tighten CLAUDE.md prose — drop ~22% of bytes, keep all rules ([6a86b88](https://github.com/sound-barrier/recall/commit/6a86b8892677d0e9eb9474a713923178dd232c24))
* **claude:** trim CLAUDE.md by ~36% via 6 targeted reductions ([64c53c2](https://github.com/sound-barrier/recall/commit/64c53c24adaeb301451d85c18f2575581626c4e1))
* **debt:** capture audit findings — 10 prioritized debt items ([2c999b2](https://github.com/sound-barrier/recall/commit/2c999b22f20fae49d8e4077475a11d7027260a3c))
* **debt:** delete paid-down SFC-extraction item ([71c5b3e](https://github.com/sound-barrier/recall/commit/71c5b3ed894785d48d793bd85bde1862e064325d))
* **features:** record what's shipped + expand the triaging backlog ([324fb2a](https://github.com/sound-barrier/recall/commit/324fb2a0d13b887cf1f884682c6f67e7767c4c26))
* Mei→Mizuki, Ingest→Parse, Windows-first landing page ([3897006](https://github.com/sound-barrier/recall/commit/3897006009dd2c8470ea5db4ef17d507115270fe))
* record three debt items accrued this session ([68c04b3](https://github.com/sound-barrier/recall/commit/68c04b3f5f7541dcb06cedef9287210e3f1b46c7))
* reflect the per-screenshot 3NF schema in user-facing copy ([f9db9dd](https://github.com/sound-barrier/recall/commit/f9db9dd6c0d7a303997fc511905c71b6a92073dc))
* rephrase to dodge typos false-positives on SELECT-s / SUMMARY-s ([b394404](https://github.com/sound-barrier/recall/commit/b394404876efbef11e4dc79c42dd625787348dd6))


### CI

* always report playwright + required-checkboxes contexts ([59778bd](https://github.com/sound-barrier/recall/commit/59778bdbd61ae9573c2ecf48db6c0e6b8cde58ff))
* **codeql:** switch to security-and-quality query suite ([bc9ca46](https://github.com/sound-barrier/recall/commit/bc9ca46bac04f6e855d309af87509b02394602ab))


### Tests

* **annotations:** migration rebuild + server e2e + member edge cases ([71a4c32](https://github.com/sound-barrier/recall/commit/71a4c3262b6f5ad9f34cbcca25de294b48fdc3aa))
* **data:** vitest coverage for export/import + data-location UI ([56dec0e](https://github.com/sound-barrier/recall/commit/56dec0ea438ba29710499e22961d3b112756e357))
* **frontend:** cover ParseProgressPanel + useOWData ([de49be3](https://github.com/sound-barrier/recall/commit/de49be3104d1eb16aa0f6a218f5a099faf3b0d93))
* **matches:** cover soft-delete end-to-end + fix 204 JSON-parse bug ([dd7f5b9](https://github.com/sound-barrier/recall/commit/dd7f5b9307cd519b352890e9bbce78787f555e08))
* **parser:** assert screenshot_type alongside MatchResult in goldens ([b41a504](https://github.com/sound-barrier/recall/commit/b41a504e4436b93fe896b363812a0ee939db5926))
* **parser:** pin scoreboard-geometry helpers with crafted image fixtures ([004a6b3](https://github.com/sound-barrier/recall/commit/004a6b3d9a745323a3a7ffa848e3805364a534d0))
* **parser:** project goldens onto per-screenshot-type shapes ([fd5d7a5](https://github.com/sound-barrier/recall/commit/fd5d7a58b71166d78ce408af40f15ec20339c179))

## [0.1.4](https://github.com/sound-barrier/recall/compare/v0.1.3...v0.1.4) (2026-05-25)


### Bug Fixes

* **ci:** release job needs actions/checkout to run extracted scripts ([eb9f117](https://github.com/sound-barrier/recall/commit/eb9f117566b14eea66c3be7a46bf532e45af826c))

## [0.1.3](https://github.com/sound-barrier/recall/compare/v0.1.2...v0.1.3) (2026-05-25)


### Bug Fixes

* **ci:** docker-build-env description must not contain ${{ }} syntax ([2f3db5f](https://github.com/sound-barrier/recall/commit/2f3db5fdbc40786efe687925105635029d50537d))


### Documentation

* **claude:** add nav block + split three paragraph-shaped bullets ([91566cd](https://github.com/sound-barrier/recall/commit/91566cd6be603ba001506b006e3f6ba27613ef94))

## [0.1.2](https://github.com/sound-barrier/recall/compare/v0.1.1...v0.1.2) (2026-05-25)


### Features

* **dev:** make Debian/Ubuntu a first-class wails dev host ([d9b8970](https://github.com/sound-barrier/recall/commit/d9b8970b34effccc717383fe66cd2cf464e427bf))


### Bug Fixes

* **a11y:** retire KNOWN_CONTRAST_DEBT — clear WCAG 2 AA on all views ([536a5e8](https://github.com/sound-barrier/recall/commit/536a5e82158136d7bd2c76fc99b2ab8de1f2a406))
* **app:** SetScreenshotsDir now restarts the watcher (server-mode parity) ([a408442](https://github.com/sound-barrier/recall/commit/a4084427dddfa33965cdb8646105f799f519e4c2))
* **ci:** add node types to vue-tsc scope ([c8f34a3](https://github.com/sound-barrier/recall/commit/c8f34a39aff5b8f44bb79921a645f7c10d77de23))
* **ci:** unbreak Docker builds + tool-versions env-file loading ([ccc24aa](https://github.com/sound-barrier/recall/commit/ccc24aa66f0b6448765f9b75829ea8eedc520fc4))


### Refactors

* **app:** split pkg/app/app.go into per-concern files ([5fa86cd](https://github.com/sound-barrier/recall/commit/5fa86cdcebdf52fa4fa46935918eb34833573025))
* **frontend:** extract App.vue style block into styles/app.css ([6794700](https://github.com/sound-barrier/recall/commit/6794700a804a3a5307a55007c8d82c3b6a5021b5))
* **frontend:** extract FilterRail CSS into scoped style block ([b27925c](https://github.com/sound-barrier/recall/commit/b27925c919fd3fb4bb639dfebaa986bc13531282))
* **frontend:** extract IngestView CSS into scoped style block ([1d7da16](https://github.com/sound-barrier/recall/commit/1d7da1643b85622199dcfe68775dc55efeee338b))
* **frontend:** extract MatchCard CSS into scoped style block ([c3bad4c](https://github.com/sound-barrier/recall/commit/c3bad4ce974ee7d58e45c59509871e28f47c14d7))
* **frontend:** extract MatchesView CSS into scoped style block ([460ea06](https://github.com/sound-barrier/recall/commit/460ea06dafaf4b7084001e95164347336ffddd7b))
* **frontend:** extract SettingsView CSS into scoped style block ([1fee7fe](https://github.com/sound-barrier/recall/commit/1fee7fead982ff9a27e2bd2f4dc3ea117a01e495))
* **frontend:** extract UnknownMapsView CSS; close TECHNICAL_DEBT [#1](https://github.com/sound-barrier/recall/issues/1) ([a07c947](https://github.com/sound-barrier/recall/commit/a07c94798ff122f8f9a1a646bdf6f54611a8718c))
* **parser:** split pkg/parser/parser.go into per-concern files ([a2d23b8](https://github.com/sound-barrier/recall/commit/a2d23b80c322984b27716ba1d006d606f50568b7))


### Documentation

* add TECHNICAL_DEBT.md inventory and remediation plan ([da68ca3](https://github.com/sound-barrier/recall/commit/da68ca3f9227df4d710eb9c24aad49d6d3fd0761))
* **book:** add how-it-works, settings, filtering, unknown chapters ([8016f11](https://github.com/sound-barrier/recall/commit/8016f1132ab9269d633285d51ba473b6868ad715))
* **book:** add Windows install + feedback chapter; add feature_request template ([d39e566](https://github.com/sound-barrier/recall/commit/d39e566a5ebe561b5e44c69843ebddd4a8e8e54e))
* **claude:** capture TECHNICAL_DEBT delete-policy + pre-push cover hook ([e2e4b68](https://github.com/sound-barrier/recall/commit/e2e4b68a74d8aaded3909b3a89dd2e094be29c1c))
* **claude:** note new check-wailsjs guard in struct-field bullet ([b4690e7](https://github.com/sound-barrier/recall/commit/b4690e7f58ff1c2232fbcc7cdd9f89b43f0b4274))
* **claude:** refresh stale file-path refs after pkg/app split ([5a111d2](https://github.com/sound-barrier/recall/commit/5a111d2993b17df2796a4a834b2f9d6d43fbc5a4))
* **debt:** honor the file's own delete-when-paid policy ([67b88cd](https://github.com/sound-barrier/recall/commit/67b88cd9bc2ad91f105a74d6b8b3cf154c9c064d))
* **debt:** rescope KNOWN_CONTRAST_DEBT item after deeper investigation ([5457555](https://github.com/sound-barrier/recall/commit/545755509e9530df632187f3afcf9ad8a5fe108c))
* embed testdata screenshots as visual examples in README + book ([50cd258](https://github.com/sound-barrier/recall/commit/50cd258f195901c64e792a9514a308483a6d0fb9))
* **releases:** document GHCR visibility-flip workaround; close [#10](https://github.com/sound-barrier/recall/issues/10) ([3a358ae](https://github.com/sound-barrier/recall/commit/3a358ae28edea48656a12415a0244aa824410a09))
* **testdata:** trim privacy/licensing paragraph ([731d378](https://github.com/sound-barrier/recall/commit/731d37826edfa49d3facc057178d53d5d80bc72b))


### CI

* add smoke-test harness for scripts/release/*.sh ([27453ce](https://github.com/sound-barrier/recall/commit/27453ce779f42b0617150ff7dd1f78fe221742dc))
* extract frontend/dist prep into a composite action ([8d673d8](https://github.com/sound-barrier/recall/commit/8d673d8985e4474a767e93cb89cff698129c176b))
* extract wails-build-env + docker-build-env composite actions ([30698b9](https://github.com/sound-barrier/recall/commit/30698b99ddcea7e2dab728dc59260e2b9a1cb7ec))
* **release:** extract release.yml shell bodies into scripts/release/ ([a8932ba](https://github.com/sound-barrier/recall/commit/a8932bad7f54610273908671f485fab0e18d6f2a))
* **security:** SHA-pin every third-party GitHub Action ([f33dbf9](https://github.com/sound-barrier/recall/commit/f33dbf9f5cb894356f0d4037058ac991ef633c24))
* **wails:** guard against wailsjs/models.ts drift from Go struct edits ([0e9dee5](https://github.com/sound-barrier/recall/commit/0e9dee502405db7bd6f4da359bc9329e49524cc6))


### Tests

* **app:** cite TestScreenshotType in screenshotType's ordering note ([37437fc](https://github.com/sound-barrier/recall/commit/37437fccd1656836660f4b4d3a7502048bebe053))
* **app:** lock read-time inference invariant with explicit tests ([7639019](https://github.com/sound-barrier/recall/commit/763901928d62ab94fc0ee90b895f1ccc000811c3))
* **parser:** commit 5 golden-file fixtures, close TECHNICAL_DEBT [#12](https://github.com/sound-barrier/recall/issues/12) ([764c88c](https://github.com/sound-barrier/recall/commit/764c88cac9cc839e5f7308aed7a73314637c6844))
* **parser:** wire golden-file fixtures + make update-goldens ([43adffe](https://github.com/sound-barrier/recall/commit/43adffe0b94697c73a18d6f13a464c0c1d7d3f50))

## [0.1.1](https://github.com/sound-barrier/recall/compare/v0.1.0...v0.1.1) (2026-05-24)


### Features

* **github:** declarative repo labels + sync workflow ([6e31959](https://github.com/sound-barrier/recall/commit/6e31959a8d74b614f0e92eda33a0e5634ab57b60))
* **lint:** add actionlint workflow linter + fix two pre-existing bugs ([2772115](https://github.com/sound-barrier/recall/commit/2772115dc06429db0cea14887e866fe9dafa0d97))
* **lint:** add gosec Go SAST + fix 3 real findings it surfaced ([8fb7be3](https://github.com/sound-barrier/recall/commit/8fb7be338a34f898750ca2e8d63d7161d93c648b))
* **lint:** add markdownlint-cli2 (CI + lefthook + Makefile) ([7f8ff06](https://github.com/sound-barrier/recall/commit/7f8ff0692e535f7e6437b3617070172bc89808ff))
* **lint:** add typos spell-checker (CI + lefthook + Makefile + tooling) ([a648053](https://github.com/sound-barrier/recall/commit/a6480531da428698fed33612637a00e450f22618))
* **release:** sign container images with cosign keyless OIDC ([a00da13](https://github.com/sound-barrier/recall/commit/a00da13daf61fd83c8e574dfce50e2b55640953a))
* **test:** add Playwright browser E2E suite ([c94cf6f](https://github.com/sound-barrier/recall/commit/c94cf6fe5c9805d5bb061432f5cf614d9053a52a))


### Bug Fixes

* **ci:** bump gosec to v2.26.1 and run via go install, not docker ([5642557](https://github.com/sound-barrier/recall/commit/564255752c93f85689044a6b32439af61bdcbb93))
* **ci:** stub frontend/dist so gosec can load the main package ([a68285f](https://github.com/sound-barrier/recall/commit/a68285f5d67741dbcaca973563671389c7690262))
* **github:** quote hex color values in labels.yml ([295f655](https://github.com/sound-barrier/recall/commit/295f65587750bb06f3f26669102ce66e4db5daf4))
* **test:** exclude Playwright e2e specs from Vitest discovery ([da0765b](https://github.com/sound-barrier/recall/commit/da0765bc4b4ab6949cf84792601512979da105f2))


### Documentation

* add SECURITY.md and route CoC reports through it ([45b2ae5](https://github.com/sound-barrier/recall/commit/45b2ae5a9ef7dd299228e8aa59c1d3540e303171))
* **claude:** capture two-test-runner glob ownership + gosec version check ([9db8ebf](https://github.com/sound-barrier/recall/commit/9db8ebf1d5433474a4647db0b0d1c0074295eb11))
* **macos:** quote actual Gatekeeper warning text in approval steps ([339e942](https://github.com/sound-barrier/recall/commit/339e942514268ab41f52dacb8393f2bec890d910))


### Tests

* **a11y:** integrate axe-core via Playwright + baseline known debt ([0591888](https://github.com/sound-barrier/recall/commit/0591888f9c66bac9cf6962c86800fe0229f7c6ad))

## [0.1.0](https://github.com/sound-barrier/recall/compare/v0.0.17...v0.1.0) (2026-05-24)


### Features

* **docs:** publish a Honkit documentation book alongside the API site ([c362526](https://github.com/sound-barrier/recall/commit/c36252691c08aee9fbcb0a1b33cb37e73e712255))
* **docs:** publish OpenAPI spec via GitHub Pages + Swagger UI ([83f5dd5](https://github.com/sound-barrier/recall/commit/83f5dd50b83a0afd703ffd88ce7107daf8100902))
* **frontend:** add &lt;main&gt; landmark and skip-to-content link ([931dbf8](https://github.com/sound-barrier/recall/commit/931dbf8f0b756a621b9427bf8c446de692e7faa9))
* **frontend:** pulse the scoreboard when watcher imports new records ([94804d7](https://github.com/sound-barrier/recall/commit/94804d7b21e2d42883a03e529366c30dc9d4b013))
* **frontend:** wire arrow/Home/End on the masthead tablist ([b5b7bbb](https://github.com/sound-barrier/recall/commit/b5b7bbbfcfbfb542240397da9fed90ce92ad0499))
* **github:** add issue + PR templates with CI-enforced attestations ([b55449e](https://github.com/sound-barrier/recall/commit/b55449eb20e663af75e8887f4e62daead87545cf))
* **macos:** drop -arm64 suffix from .app, add Applications + README to DMG ([f81dfda](https://github.com/sound-barrier/recall/commit/f81dfdabc7b4f090b1783749ae7cbae1b78f8ba4))
* **make:** add pages-build and pages-preview for local docs preview ([dbd1e0c](https://github.com/sound-barrier/recall/commit/dbd1e0cf5a211f3a730dbba6ea90325a23143d89))
* **setup:** add initialize.sh for fresh-clone setup on macOS + Debian ([ff3bd9a](https://github.com/sound-barrier/recall/commit/ff3bd9ae334124c0abf7d592e9e20a150e862928))


### Bug Fixes

* **frontend:** demote engine-version warning from alert to status ([9ac2ac1](https://github.com/sound-barrier/recall/commit/9ac2ac19f89f44c2b15a95ba458e6f7163abb323))
* **frontend:** promote click-only chips and inline links to buttons ([7776482](https://github.com/sound-barrier/recall/commit/7776482d4068d7c94569a4645adb785209b30b96))
* **frontend:** regenerate wails bindings for parsed_at fields ([001f0f1](https://github.com/sound-barrier/recall/commit/001f0f1b4e807aa35ce6ecad5a0b6f3cbe0fa3a6))
* **frontend:** trap focus and handle Escape on unsupported-Tesseract modal ([081cae3](https://github.com/sound-barrier/recall/commit/081cae3491737160ce7e35924a88c095c3b0fd09))
* **pages:** build Honkit out of a staging dir, not book/ in place ([64dd2e8](https://github.com/sound-barrier/recall/commit/64dd2e8b5a812ebbf881f177d7ea865cc47e793c))
* **pages:** run honkit from inside book/ so chapter paths resolve ([5863536](https://github.com/sound-barrier/recall/commit/58635361f38eda2a131eb88fad553b967fc361b4))
* **pr-compliance:** exempt release-please PRs by branch-name prefix ([2ca15d6](https://github.com/sound-barrier/recall/commit/2ca15d638954d1b1e1cc1966e798af0f3ea5834c))


### Refactors

* **app:** collapse mergeMatchResult with a generic firstNonEmpty ([08bea82](https://github.com/sound-barrier/recall/commit/08bea8267cd104d247b1210e8ce3e0627651699c))
* **frontend:** dedupe month names, fix orphaned comment, reuse tallyWLD ([532cf50](https://github.com/sound-barrier/recall/commit/532cf502be9789193fa1b44c4d7b4648d0596c9e))
* **frontend:** extract formatHourMinute helper ([0ce27a0](https://github.com/sound-barrier/recall/commit/0ce27a008b3321bf8b89b068201d6e4b0cdc51d8))
* **go:** drop decorative wrappers, reuse the union helper ([2cb2d52](https://github.com/sound-barrier/recall/commit/2cb2d521afcd75a977176e750f05b083f25fe00f))
* **go:** pin interface implementations with compile-time assertions ([eba3d0a](https://github.com/sound-barrier/recall/commit/eba3d0a6810d70a243b01a6ca670bccb551b05e2))
* **server:** extract methodGuard for single-method routes ([fa5317f](https://github.com/sound-barrier/recall/commit/fa5317f63cd996e4c7247c01a1a81eb3ac4bd358))


### Documentation

* add CODE_OF_CONDUCT.md and link from README + CONTRIBUTING + CLAUDE ([d602aa8](https://github.com/sound-barrier/recall/commit/d602aa8301289606ccf592a7bc19b6be99258443))
* **claude:** bound make check-deps scope and document Spectral 3-place pin ([1bfff22](https://github.com/sound-barrier/recall/commit/1bfff226a087969ff7ac2220fb3159b7a5c6eb4f))
* **claude:** capture httptest, URL-seam, and methodGuard patterns ([207623b](https://github.com/sound-barrier/recall/commit/207623bc68252a8733f0b869bfb693223737576c))
* **claude:** correct docs/book split and capture Honkit silent-failure modes ([d0a3ba6](https://github.com/sound-barrier/recall/commit/d0a3ba6eeeedb97a3495860a18459b18f0efe894))
* **claude:** document the macOS README.txt ↔ install-macos.md sync ([6ad50b9](https://github.com/sound-barrier/recall/commit/6ad50b9b28182034fd8741675abc08a328aa2f69))
* **claude:** list pages-build and pages-preview in the make table ([9c34f57](https://github.com/sound-barrier/recall/commit/9c34f5792f3184647f66ed60ea25ebe2ab22e00c))
* **claude:** note that pr-compliance.yml needs branch protection to gate ([df6f551](https://github.com/sound-barrier/recall/commit/df6f551f5260a04edae06c7a8a5093f1f252c8ed))
* **claude:** refresh bundle baseline and add a11y patterns anchor ([115e2a2](https://github.com/sound-barrier/recall/commit/115e2a2445fd114147e5f3f10dd4b55e72d91220))
* **claude:** refresh cloc table row and document cloc-detail ([31b9004](https://github.com/sound-barrier/recall/commit/31b9004fb6b0da7f834dee48e47cf5385734b11c))
* link the new Honkit docs site from README and CLAUDE.md ([205792e](https://github.com/sound-barrier/recall/commit/205792ecb4de464aba09f6701cb89e7c879547e1))
* **macos:** align install guide sections 2-3 with the in-DMG README.txt ([b57d0b7](https://github.com/sound-barrier/recall/commit/b57d0b7d87e26dbeb53e7b4222903189643d7fca))
* **macos:** sync install guide + CLAUDE.md to the new app/DMG layout ([a8d68eb](https://github.com/sound-barrier/recall/commit/a8d68eb598566c4eaaa9a42082dbe9c8a991602f))
* **readme:** add Pages, Vue, Docs, API, Code of Conduct badges ([dc496a3](https://github.com/sound-barrier/recall/commit/dc496a33fe2ad1867e95164ae030b90fbfe3fa2b))
* surface the hosted Swagger UI in README and CLAUDE.md ([1930475](https://github.com/sound-barrier/recall/commit/19304756b18a1d7a4a4de9496a81959c369bf5da))


### CI

* **pages:** track devcontainer Node 26 instead of CI-only 22 ([ab90c8b](https://github.com/sound-barrier/recall/commit/ab90c8b2ded92ba9bdf0f40ca22fb10c3d99079d))


### Tests

* **app:** cover ScreenshotHandler path-traversal guards via httptest ([daac0a5](https://github.com/sound-barrier/recall/commit/daac0a502e08482a1207bab25d8131f1f8d4c3f2))
* **app:** mock GitHub via httptest, cover CheckForUpdate branches ([021431f](https://github.com/sound-barrier/recall/commit/021431f4d4270f96798c74a3dfd3d65193d75727))


### Chores

* cut v0.1.0 ([6797ee2](https://github.com/sound-barrier/recall/commit/6797ee246eb1833eb6faefaeb7ffd5b562446a31))

## [0.0.17](https://github.com/sound-barrier/recall/compare/v0.0.16...v0.0.17) (2026-05-24)


### Features

* add `make cover` umbrella target ([bc1c613](https://github.com/sound-barrier/recall/commit/bc1c613abe1aeb55863d34a4131c345067e558ce))
* **ci:** add frontend JS/TS code coverage via Vitest + V8 ([9f76af4](https://github.com/sound-barrier/recall/commit/9f76af4507c3bf48c13a4939e77bfeec2d3064a5))
* **ci:** add Go coverage make target and CI job ([645b0b0](https://github.com/sound-barrier/recall/commit/645b0b04ea00bad12a0849ce6194fe430e69043d))
* enforce coverage thresholds in cover-go, vitest, and pre-push ([12cb4d6](https://github.com/sound-barrier/recall/commit/12cb4d661869dae1ce4e02fa7210c2a11e2bd824))
* **frontend:** "Undated" toggle in FilterRail (default off) ([15425d6](https://github.com/sound-barrier/recall/commit/15425d6ef283d32eaef46a4583df63777769a9ed))
* **frontend:** brandmark links to the GitHub repo ([8ac20fd](https://github.com/sound-barrier/recall/commit/8ac20fdf931ab392acbba897e4d350a1f4683b75))
* **frontend:** collapsible Month/Week/Day grouping with W/L/D tallies ([9a012d4](https://github.com/sound-barrier/recall/commit/9a012d4c196b450a9a4b4b704ac757d6ce5ea1b7))
* **frontend:** minimum-play threshold filter (percent or minutes) ([93a8779](https://github.com/sound-barrier/recall/commit/93a87799f26350f4e967ff261aa916d40f1fc441))
* **frontend:** pick any day as first-day-of-week, spell out names ([7f1517e](https://github.com/sound-barrier/recall/commit/7f1517ec4d31e54c1b7feccf6ff1301a3411097d))
* **frontend:** Settings → Calendar → First Day of Week (Sun/Mon) ([401aaf2](https://github.com/sound-barrier/recall/commit/401aaf2e7e4b65bdd38e94fcf45dfd3b3eca936f))
* **frontend:** Year level on top of the Month/Week/Day outline ([c5ba275](https://github.com/sound-barrier/recall/commit/c5ba275798f6f39ffbaafc7ec6c9d014d3132e12))
* surface match + per-screenshot parsed dates ([a7ddddc](https://github.com/sound-barrier/recall/commit/a7ddddc7c8eec0f694498b4da381969e076dcbe3))


### Bug Fixes

* **frontend:** add *.vue module shim for IDE TypeScript resolution ([1c94181](https://github.com/sound-barrier/recall/commit/1c9418132f3c6c0fe6103274fec0b1a4abe70735))
* **frontend:** min-play threshold — clear, m+s split, mutex ([cf01e89](https://github.com/sound-barrier/recall/commit/cf01e899b0a0b0a169ddd9714c09af0f5dbc4290))
* **frontend:** stylelint autofix on FilterRail and SettingsView ([07f7320](https://github.com/sound-barrier/recall/commit/07f73203274125693b62126e20fd2f093197d21a))
* **frontend:** surface dateless matches in an UNKNOWN DATE group ([e079abb](https://github.com/sound-barrier/recall/commit/e079abb90fca49b9318d16713a6f4f30bb7fca7d))
* **parser:** keep parsing other files after one screenshot fails ([2967805](https://github.com/sound-barrier/recall/commit/29678057933667889acd6fc4536e335a62683b8e))
* **parser:** suppress Windows cmd.exe flash when invoking tesseract ([97f0717](https://github.com/sound-barrier/recall/commit/97f07174c64c8b0779fd71b72ae417ab68878ca8))


### Refactors

* **app:** extract settings I/O, watcher events, server mux ([be4cebb](https://github.com/sound-barrier/recall/commit/be4cebb9c01ba081871f5cca2f317cbe44b2b6b4))
* **db:** extract Store interface, inject into App ([64eaa3f](https://github.com/sound-barrier/recall/commit/64eaa3f9b5b719b6225edbc7172c9518f754f191))
* **frontend:** DRY Unknown Maps view state (Phase 4) ([73f176d](https://github.com/sound-barrier/recall/commit/73f176de666bc483c08e92a646088bdf69ae491b))
* **frontend:** extract FilterRail component (Phase 3c) ([349ed54](https://github.com/sound-barrier/recall/commit/349ed54f76e0396f1c4337fa7333ad9e165cb801))
* **frontend:** extract IngestView.vue from App.vue ([167f38a](https://github.com/sound-barrier/recall/commit/167f38a8f0be23d2c7e80338b6c3f4cc018a1a36))
* **frontend:** extract MatchCard component (Phase 3b) ([7b50969](https://github.com/sound-barrier/recall/commit/7b509698448045a75e442e402930cb3f35fa79be))
* **frontend:** extract MatchesView.vue from App.vue ([a7fd229](https://github.com/sound-barrier/recall/commit/a7fd22936762b533b020143be0b2e94f62f25434))
* **frontend:** extract ParseProgressPanel component (Phase 3a) ([54422c5](https://github.com/sound-barrier/recall/commit/54422c593b604c603b3181da3095e323527f7fee))
* **frontend:** extract pure helpers from App.vue into match-helpers ([388a01f](https://github.com/sound-barrier/recall/commit/388a01fa45de748ae765db7262cc069be3404beb))
* **frontend:** extract SettingsView.vue from App.vue ([ba088ea](https://github.com/sound-barrier/recall/commit/ba088eaf4de9bdc17dd9ee9674b42f32c95540df))
* **frontend:** extract UnknownMapsView.vue from App.vue ([485f25a](https://github.com/sound-barrier/recall/commit/485f25a81e104e93cc290f71952c3b74aca26b1a))
* **frontend:** extract useFilterPanel composable from App.vue ([08d1803](https://github.com/sound-barrier/recall/commit/08d1803fa8445fd7e328ae099651afce4df97ede))
* **frontend:** extract useMatchFilters composable (Phase 2c) ([559cc19](https://github.com/sound-barrier/recall/commit/559cc191b5beae15339e9a96232990a03a08f7df))
* **frontend:** extract useTheme composable from App.vue ([6e0431b](https://github.com/sound-barrier/recall/commit/6e0431bf096f08dd082ec3f2da5a8e8d9c16181c))
* **frontend:** harden api.ts types and add fetch error class (Phase 5) ([db1cac2](https://github.com/sound-barrier/recall/commit/db1cac2f8b07852190cafc8a3328070cce317ab9))
* **parser:** add OCR seam; extract parseTesseractVersion ([d898598](https://github.com/sound-barrier/recall/commit/d8985988f0a8f852c2db479cafa5d26899238dd5))


### Documentation

* **claude:** add cover-go target and update CI coverage job list ([bf28f6f](https://github.com/sound-barrier/recall/commit/bf28f6fef53414a95c4f24af05ce822730facf2e))
* **claude:** add coverage target, knip, and CI numbering notes ([584f7a2](https://github.com/sound-barrier/recall/commit/584f7a2dd1fcb812525b920cad910a764326e041))
* **claude:** codify code-style + TDD directives Claude follows by default ([91c2700](https://github.com/sound-barrier/recall/commit/91c27004469d35b6292cceef66783dff4cb8d9a8))
* **claude:** currency pass — bound methods, schema, bundle, test files ([b916a44](https://github.com/sound-barrier/recall/commit/b916a44197531aa745b1d93cfa35aa949eb5d88e))
* **claude:** document the four view extractions ([a0e67c9](https://github.com/sound-barrier/recall/commit/a0e67c99d5aa3a4d38e00ec1de9411eeccee9cba))
* **claude:** fix stale frontend, test, Unknown Maps, and CI descriptions ([7abe36e](https://github.com/sound-barrier/recall/commit/7abe36e6338d78bc64e5bdb428b3577e00cf74f6))
* **claude:** name PR-comment actions + stylelint autofix one-liner ([d00f229](https://github.com/sound-barrier/recall/commit/d00f229d62f3313c17cb7e07d72b64b53e31a00e))
* **claude:** name the third deadcode-filter copy (CI workflow) ([2e62121](https://github.com/sound-barrier/recall/commit/2e6212144044ac1108f01ea16f3b05a6f5daff82))
* **frontend:** drop "ISO-8601 weeks" copy from week-start description ([c7626d5](https://github.com/sound-barrier/recall/commit/c7626d55b47b52bdb5e64b3dd103896bb16ee027))
* reflect view-extraction reality + capture session gotchas ([da88cd9](https://github.com/sound-barrier/recall/commit/da88cd90974b181b1ccedc2afa6ca32f5ffd8422))


### CI

* build frontend before coverage-go (fix missing frontend/dist) ([b5b3f49](https://github.com/sound-barrier/recall/commit/b5b3f4965f955e378ee5b26bae0082d062f97d2b))
* collapse PR test + coverage into one comment with delta vs main ([989ea9f](https://github.com/sound-barrier/recall/commit/989ea9fac3ad7dfd25d81a4b3714e9e7f6a25d01))
* enforce single CI-authored comment per PR ([0681e9d](https://github.com/sound-barrier/recall/commit/0681e9d30ac8d31377c37f9b5d27814ef008cb8b))
* post unit-test results + coverage summary on PRs ([520f3ac](https://github.com/sound-barrier/recall/commit/520f3acb7cc8cefd959962019b77ec2102facd57))
* sync deadcode known-good filter with Makefile and lefthook ([29463c4](https://github.com/sound-barrier/recall/commit/29463c48bf267a26bd24cdd176e246fb487e2980))


### Tests

* **app:** cover pure merge orchestration helpers; enable -race ([9a86113](https://github.com/sound-barrier/recall/commit/9a86113f1ad9fcc161fc8c9fda528874875475af))
* **frontend:** add @vue/test-utils plumbing + App.vue smoke tests ([7f10cf2](https://github.com/sound-barrier/recall/commit/7f10cf2d9bfd6008d81f9cbe6d6fbac78ac0a8ae))
* **frontend:** FilterRail smoke + behavior tests ([93407cc](https://github.com/sound-barrier/recall/commit/93407cc149be429015b59e714ad44e1f875f7db8))
* **frontend:** MatchCard rendering + interaction tests ([15fb9d7](https://github.com/sound-barrier/recall/commit/15fb9d7007e220ea9718944fdf07d45108b977a9))
* **frontend:** MatchGroupSection recursive tree tests ([6be22ed](https://github.com/sound-barrier/recall/commit/6be22edcc8338a731713dd1c71352c42518898d7))
* **metrics:** cover collector via stub Reader; extract newMux helper ([609c34a](https://github.com/sound-barrier/recall/commit/609c34a58d19edee28ba8e18bc6ba6bf76b1b28e))

## [0.0.16](https://github.com/sound-barrier/recall/compare/v0.0.15...v0.0.16) (2026-05-20)


### Features

* **ci:** add dead-code analysis via deadcode and knip ([b3d2b6e](https://github.com/sound-barrier/recall/commit/b3d2b6eceef753f4c37f2753c0c4710de61ebee5))
* **ui:** gate parse on Tesseract version; warn on unsupported (&lt;5.x) ([1b45a7b](https://github.com/sound-barrier/recall/commit/1b45a7bb4b92cfe4ac77788e1f0e8eb58dc4eaa7))
* **ui:** show confirmed up-to-date indicator alongside update badge ([3cf6864](https://github.com/sound-barrier/recall/commit/3cf68644a2f352d260031126b92ffd06f609fcf5))
* **ui:** show update badge when a newer release is available ([3cf6864](https://github.com/sound-barrier/recall/commit/3cf68644a2f352d260031126b92ffd06f609fcf5))


### Bug Fixes

* **ci:** sync api.gen.d.ts with updated openapi.yaml description ([11f1e2d](https://github.com/sound-barrier/recall/commit/11f1e2db4b5b0d66b260a8d847d1ed7749f90688))
* **ui:** show most-recent indicator for dev builds ([3cf6864](https://github.com/sound-barrier/recall/commit/3cf68644a2f352d260031126b92ffd06f609fcf5))


### Documentation

* audit user-facing docs for audience fit ([0824cae](https://github.com/sound-barrier/recall/commit/0824cae46a3d546dc40a926bc63605e50ad7906b))
* **contributing:** document gen-types pre-commit hook in hooks table ([ee5d8f8](https://github.com/sound-barrier/recall/commit/ee5d8f83e4898fd2e64a359c18581e23601c2724))
* **contributing:** document pre-push hooks in git hooks section ([4cbf0a6](https://github.com/sound-barrier/recall/commit/4cbf0a6ab020c4049f14499c33645ee78994868c))
* document Tesseract 5.x requirement and wailsjs struct-field pattern ([3b0de75](https://github.com/sound-barrier/recall/commit/3b0de752daf46089697876f866fb1d98eaef2b72))
* extract server, Grafana, and advanced guides into docs/ ([7db4572](https://github.com/sound-barrier/recall/commit/7db4572cbab5869845883f147f61997a5741d386))
* make Windows the primary install target; extract macOS/Linux guides ([589b81c](https://github.com/sound-barrier/recall/commit/589b81c8bdd425d9d077ad0e1dc3d2d4a832f28b))
* move Docker deployment details to docs/docker.md ([60a54c2](https://github.com/sound-barrier/recall/commit/60a54c22f34e41443dc3a2c06f50b7df5b9dd4bc))
* **readme:** add CI, release, CodeQL, version, license, and Go badges ([cdfa033](https://github.com/sound-barrier/recall/commit/cdfa033a18988f4590f8f9f525a75e7272f46c98))
* **scripts:** add quick-reference table to scripts/README.md ([cebeafc](https://github.com/sound-barrier/recall/commit/cebeafc81dd13c1db1179312e531404081f45b5f))


### Build & Packaging

* **windows:** add NSIS installer via Wails -nsis flag ([ba6d51a](https://github.com/sound-barrier/recall/commit/ba6d51a0e98e72a1512d9c7fed311bad0918208a))


### CI

* **dead-code:** build frontend before running deadcode ([b9d8699](https://github.com/sound-barrier/recall/commit/b9d86997cc9c9a196bf2e2aed7df1bfb3e16cb66))
* **release:** attest build provenance with GitHub Sigstore ([3d9c031](https://github.com/sound-barrier/recall/commit/3d9c031a3417cdf4dbd4ce4b1e04261675f9b518))
* **release:** attest sha256 checksum files; document verification chain ([71d5da8](https://github.com/sound-barrier/recall/commit/71d5da85f46393ba5905e153351b4e678c720c6c))

## [0.0.15](https://github.com/sound-barrier/recall/compare/v0.0.14-beta.0...v0.0.15) (2026-05-20)


### Features

* **ui:** display build version in masthead ([0777bd0](https://github.com/sound-barrier/recall/commit/0777bd0aba74720928805c678f1915ec8cc07766))


### Chores

* cut v0.0.15 ([e2da599](https://github.com/sound-barrier/recall/commit/e2da599e124762baf03e59971817ec9d7f3e8c96))

## [0.0.14-beta.0](https://github.com/sound-barrier/recall/compare/v0.0.13-beta.0...v0.0.14-beta.0) (2026-05-20)


### Documentation

* **claude:** add check-deps.sh to scripts table ([dd64cfc](https://github.com/sound-barrier/recall/commit/dd64cfc98292116adf5f5deac8bcf71dfe0ce035))
* **claude:** capture check-deps, npm update distinction, TS 6 blocker ([c308f9e](https://github.com/sound-barrier/recall/commit/c308f9e90b92d7053665af9a5237b08f545c0162))
* **scripts:** add README.md documenting all helper scripts ([add9b08](https://github.com/sound-barrier/recall/commit/add9b086ca83824dc2b70eb82c082fe5a2d48c26))

## [0.0.13-beta.0](https://github.com/sound-barrier/recall/compare/v0.0.12-beta.0...v0.0.13-beta.0) (2026-05-20)


### Documentation

* **claude:** fix stale "in JS" reference in Vue ref convention ([79f9702](https://github.com/sound-barrier/recall/commit/79f97022fcb7dec9d68612a399f76190c97cca74))
* **claude:** update CLAUDE.md for TypeScript migration and CI notes ([bde3f18](https://github.com/sound-barrier/recall/commit/bde3f186e3e1045a23f9a6dd9309002f8e45bb00))
* **release:** split release docs to RELEASES.md and add make shortcuts ([e1b439b](https://github.com/sound-barrier/recall/commit/e1b439bd0d90a62e645b7445bd6ae41ba68d0ecf))
* update CLAUDE.md ([6f9d04a](https://github.com/sound-barrier/recall/commit/6f9d04ac6354a2f69e9a32ce5da51a0e5117be2b))


### Build & Packaging

* **deps:** bump esbuild and vitest in /frontend ([a05a9f3](https://github.com/sound-barrier/recall/commit/a05a9f3a3599ee1c2e1fc467f253a1bcc124c0e8))
* **deps:** bump the actions group across 1 directory with 3 updates ([5080d58](https://github.com/sound-barrier/recall/commit/5080d58b27a5f91c19eb39c2c79cc9c6bc51c3e0))
* **devcontainer:** add shfmt and update toolchain comments ([858bc2d](https://github.com/sound-barrier/recall/commit/858bc2d4dd4a5b83f83053847658ccf203aa6df3))
* **devcontainer:** bump hadolint, lefthook, and trivy versions ([5d7ad09](https://github.com/sound-barrier/recall/commit/5d7ad09cca36c2ea581e41f9e0c98f6d5dcbbb40))
* fix eslint lefthook glob and update CONTRIBUTING for full TS ([f3ecfd0](https://github.com/sound-barrier/recall/commit/f3ecfd04d41b55e8a9b0a15d7d38af7877c6953b))
* **frontend:** add typescript-eslint for TS-aware linting ([6f9fac2](https://github.com/sound-barrier/recall/commit/6f9fac230b794a613e518619effc723c8b0c0ca8))
* **frontend:** add vue-tsc and enable lang="ts" in App.vue ([18ef307](https://github.com/sound-barrier/recall/commit/18ef3079791ef50ddc18ed0cb61c5cce0881be36))
* **frontend:** bump vue, htmlhint, and postcss-html minor versions ([9f6dfb1](https://github.com/sound-barrier/recall/commit/9f6dfb11810207083a3de8445ff0398314c9f25b))
* **frontend:** rename main.js and vite.config.js to TypeScript ([8339593](https://github.com/sound-barrier/recall/commit/833959326fe1adb72a89e73664c4f74d4776fdc0))
* **lint:** expand golangci-lint from 5 linters to 16 ([b167e8a](https://github.com/sound-barrier/recall/commit/b167e8a00dfa9a83a3a75a78d34e284b37ef3be4))
* **scripts:** add check-deps target to report outdated tool pins ([db176d3](https://github.com/sound-barrier/recall/commit/db176d3bab045a9c1d265a16e0dd6836289b6e0b))
* **scripts:** enforce shellcheck + shfmt on bash in scripts/ ([8929d88](https://github.com/sound-barrier/recall/commit/8929d88947ff48a24c71e9a4225d7a72669aec63))


### CI

* **dependabot:** ignore major-version bumps in weekly grouped PRs ([85d7c1d](https://github.com/sound-barrier/recall/commit/85d7c1df76b31bdc32bdb8a707f95397e7dd8c47))
* fix stale match-helpers.js reference in comment ([be75f87](https://github.com/sound-barrier/recall/commit/be75f879eed3efcf09b3d4cd5e52af0aecbb0aff))

## [0.0.12-beta.0](https://github.com/sound-barrier/recall/compare/v0.0.11-beta.0...v0.0.12-beta.0) (2026-05-19)


### Build & Packaging

* harden frontend npm ci against esbuild ETXTBSY race ([3979e96](https://github.com/sound-barrier/recall/commit/3979e96c7eef5315b24c0f2b4419b416aedbc006))


### CI

* **release:** unblock release.yml when release-please created the tag ([d0dde68](https://github.com/sound-barrier/recall/commit/d0dde68e129246d422fdd6339186e1d2ebb4bdf5))

## [0.0.11-beta.0](https://github.com/sound-barrier/recall/compare/v0.0.10-beta.0...v0.0.11-beta.0) (2026-05-19)


### Bug Fixes

* **security:** sanitize user-controlled paths into exec.Command / os.Stat ([9cec3a1](https://github.com/sound-barrier/recall/commit/9cec3a116dd0366496de1ba097d135e7d0eada79))


### Documentation

* document path-validation behavior on settings endpoints ([95e1f79](https://github.com/sound-barrier/recall/commit/95e1f79c663fa8d607a26fb4c60c816c91edfc7b))


### Chores

* cut v0.0.11-beta.0 ([a828804](https://github.com/sound-barrier/recall/commit/a82880477ebc88e7d1d84cc2dd4bd119eb0481d8))

## [0.0.10-beta.0](https://github.com/sound-barrier/recall/compare/v0.0.8...v0.0.10-beta.0) (2026-05-19)


### Features

* add test suites, typed API client, release automation, and CI gates ([04b5e50](https://github.com/sound-barrier/recall/commit/04b5e507a2f17b9732fc7a930c4f3660c1b9f17b))
* **devcontainer:** mirror Brewfile tooling on a Debian base ([18b9a1b](https://github.com/sound-barrier/recall/commit/18b9a1b56ce1a34504c898d2a71765990f6709cf))


### Bug Fixes

* **api:** reject invalid screenshots dirs with 400, not 500 ([2a4f6c4](https://github.com/sound-barrier/recall/commit/2a4f6c474d39d52af6dbf9845dc6f13b08e62a71))
* **api:** return [] for an empty GET /api/match-results, not null ([1019e54](https://github.com/sound-barrier/recall/commit/1019e54b6c8b4585739cb35b9d63dfe494160077))
* **ci:** opt schemathesis into OpenAPI 3.1 support ([073e7b5](https://github.com/sound-barrier/recall/commit/073e7b509eecb729f75bb3b0e726a5cafb793f74))
* **ci:** scope rolling container tags to stable releases only ([766e52c](https://github.com/sound-barrier/recall/commit/766e52c1d2bb855d2b87749c94dd6a3361bb4f2a))
* **ci:** unblock golangci-lint, schemathesis, and release-please ([99a9d88](https://github.com/sound-barrier/recall/commit/99a9d8814c8f51ec975d27629036ae81c80708ef))


### Documentation

* add stable-vs-prerelease release flow table and mermaid diagram ([58d4e50](https://github.com/sound-barrier/recall/commit/58d4e50a00991012534345214710b30be1db0b01))
* **claude:** capture session learnings on API conventions and tag rules ([d5826b0](https://github.com/sound-barrier/recall/commit/d5826b02e2b94d5ab08c106cc041df5a08fa4b9e))
* **contributing:** expose make test/typecheck/gen-types; drop stale bits ([5299ea6](https://github.com/sound-barrier/recall/commit/5299ea6da6404f9c08ca51de38e48486a7d1fd81))
* document Release-As trailer for cutting prereleases ([eeecd9b](https://github.com/sound-barrier/recall/commit/eeecd9b313eaf5ad30fed82f0544fde44498ef9c))
* **readme:** fix versioned filenames, persistent docker example, latest-tag note ([ca7ac23](https://github.com/sound-barrier/recall/commit/ca7ac23579c12515c2485665da8cea412519c01a))
* rename "Overwatch 2"/"OW2" back to "Overwatch"/"OW" ([fac4da1](https://github.com/sound-barrier/recall/commit/fac4da171c31aba17b6b743ead873d5af2721d33))
* require Linux kernel commit style for body and trailers ([06cbeda](https://github.com/sound-barrier/recall/commit/06cbeda7b1bf9b8754e2d20028a9c04ec4468fa0))


### CI

* **schemathesis:** exclude /api/events from API fuzzing ([446eba8](https://github.com/sound-barrier/recall/commit/446eba8bf5686864730a6b636acbb1a8bfdce76f))


### Chores

* cut v0.0.10-beta.0 ([0d1d104](https://github.com/sound-barrier/recall/commit/0d1d104c4ec04f743d282546c86c9fcf3dc95489))
* cut v0.0.9-beta.0 ([dbb2bb1](https://github.com/sound-barrier/recall/commit/dbb2bb1f7ea89accfa4f69551312642848f2e310))
