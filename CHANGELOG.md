# Changelog

## [0.57.0](https://github.com/manovaspace/falak/compare/v0.56.0...v0.57.0) (2027-01-02)


### Features

* **cheques:** hide blank drafted cheque-book leaves by default ([#1515](https://github.com/manovaspace/falak/issues/1515)) ([5190cb7](https://github.com/manovaspace/falak/commit/5190cb78c664ee1a5f6c9deb076f04e7099d94b4))
* **console:** migrate shell and list pages to @manovaspace/ui 1.26.0 SaaS patterns ([#1518](https://github.com/manovaspace/falak/issues/1518)) ([73576c5](https://github.com/manovaspace/falak/commit/73576c51ef8ceaecb600247145dd82a3e1223573))
* **finance:** use PaymentMethodSelect dropdown in TransactionWizard ([#1509](https://github.com/manovaspace/falak/issues/1509)) ([21bb0b9](https://github.com/manovaspace/falak/commit/21bb0b9615d57c6213e0af055f89ad57d52593c2))
* **finance:** use shared Select dropdown for payment methods ([#1508](https://github.com/manovaspace/falak/issues/1508)) ([525726e](https://github.com/manovaspace/falak/commit/525726e527289ea650f54a107d56ebec830ddb2a))
* **shell:** add home button next to menu bar off root route ([#1501](https://github.com/manovaspace/falak/issues/1501)) ([dccd9ae](https://github.com/manovaspace/falak/commit/dccd9ae82e20c25cb0893100c5b6b2ac56e27d6c))
* **storybook:** add console page stories and speed up ui:gallery ([ae1bffe](https://github.com/manovaspace/falak/commit/ae1bffefecfa01efb4de5276fc4505472991ed53))
* **storybook:** add console page stories and speed up ui:gallery ([b917ab5](https://github.com/manovaspace/falak/commit/b917ab5b462605904cddac205ddbf95bcbe8bebe))


### Bug Fixes

* **cheques:** align mobile layout, sync URL filters, and label blank leaves ([#1513](https://github.com/manovaspace/falak/issues/1513)) ([7bf5bd0](https://github.com/manovaspace/falak/commit/7bf5bd0d5b502fbd9603e2eef495dd3a0498489e))
* **finance:** declutter ProviderDetailSheet balance card and remove row chevron ([#1505](https://github.com/manovaspace/falak/issues/1505)) ([670151e](https://github.com/manovaspace/falak/commit/670151e0a60a8605c94636e2d7fbbbb7aa89545d))
* **finance:** upload queued payment attachments and invalidate caches ([#1500](https://github.com/manovaspace/falak/issues/1500)) ([8e7f7a9](https://github.com/manovaspace/falak/commit/8e7f7a923a86e04bace63ea760ee7f45965584da))
* **org:** handle audit reason, clone edits, role view, and missing labels ([#1520](https://github.com/manovaspace/falak/issues/1520)) ([eae2e1f](https://github.com/manovaspace/falak/commit/eae2e1f0a4444414a3a7bef3e3f428363070c53b))
* **shell:** drop mobile module icon badge and shrink title to avoid overlap ([#1503](https://github.com/manovaspace/falak/issues/1503)) ([65ee43b](https://github.com/manovaspace/falak/commit/65ee43b0bfa3edb844d62d016ef9539818a294d3))
* **tenant-data:** register /api/v1/tenant-data route and surface status load errors ([#1502](https://github.com/manovaspace/falak/issues/1502)) ([090f59f](https://github.com/manovaspace/falak/commit/090f59f83d8df6d392f2d31eb64b47817518fb80))
* **tenant-data:** remove double /api/v1 prefix in tenant-data-client ([#1504](https://github.com/manovaspace/falak/issues/1504)) ([cdc4978](https://github.com/manovaspace/falak/commit/cdc497817cc4206f57ff6f3d90b412785b88b653))
* **ui:** restore chevron on interactive detail field buttons and codify rule ([#1506](https://github.com/manovaspace/falak/issues/1506)) ([219670f](https://github.com/manovaspace/falak/commit/219670f170666ac0c654b1ee5cc21d5ec998995b))


### Code Refactoring

* **discrepancies:** move inbox into each module and fix root drawer ([#1514](https://github.com/manovaspace/falak/issues/1514)) ([eee1a33](https://github.com/manovaspace/falak/commit/eee1a33393937a704ab4f79ff8c910aeb51d0c81))
* **finance:** replace status radio cards with single toggle action ([#1519](https://github.com/manovaspace/falak/issues/1519)) ([9d2ef82](https://github.com/manovaspace/falak/commit/9d2ef82f3642e538fc9bbdf44ef08d5bf2b42e4f))
* **finance:** reuse EntityStatusField in ProviderDetailSheet ([#1507](https://github.com/manovaspace/falak/issues/1507)) ([b5cc7a3](https://github.com/manovaspace/falak/commit/b5cc7a3a6ee428fe58d2c83a6778f7f0a33bb390))

## [0.56.0](https://github.com/manovaspace/falak/compare/v0.55.0...v0.56.0) (2026-12-23)


### Features

* **finance,db:** add is_petty_cash flag and simplify money account creation model ([#1495](https://github.com/manovaspace/falak/issues/1495)) ([27ee9a1](https://github.com/manovaspace/falak/commit/27ee9a117a630a86d007467794c39ad7fe57b3a9))
* **finance:** keep ?transaction=&lt;id&gt; in URL while sheet is open ([#1497](https://github.com/manovaspace/falak/issues/1497)) ([467c319](https://github.com/manovaspace/falak/commit/467c3194d16d00a07067eee46457778ab02df5b3))


### Bug Fixes

* **db:** lift FORCE RLS in 00125_money_account_petty_flag migration ([#1496](https://github.com/manovaspace/falak/issues/1496)) ([b9fd8d7](https://github.com/manovaspace/falak/commit/b9fd8d7fa4f7c3ccee522ca1b764ed7f0b32c4f6))
* **finance,api:** improve payment 409 errors, error_code logging, MRU sorting, and account defaults ([#1493](https://github.com/manovaspace/falak/issues/1493)) ([be509bb](https://github.com/manovaspace/falak/commit/be509bb45dd9774d0340212d2f65e8cedec8f63f))


### Code Refactoring

* **web:** rename expenses to transactions and unify row convention ([#1494](https://github.com/manovaspace/falak/issues/1494)) ([d169b55](https://github.com/manovaspace/falak/commit/d169b55275ae571292b52926d731e695a1cdff35))

## [0.55.0](https://github.com/manovaspace/falak/compare/v0.54.0...v0.55.0) (2026-12-21)


### Features

* **api,web:** add MCP settings and connections OpenAPI schemas ([#1426](https://github.com/manovaspace/falak/issues/1426)) ([4c66770](https://github.com/manovaspace/falak/commit/4c6677040fc1aa86fe989828fe9076d0679afd19)), closes [#1419](https://github.com/manovaspace/falak/issues/1419)
* **auth:** embed capabilities in /auth/session to skip cold-boot fetch ([#1441](https://github.com/manovaspace/falak/issues/1441)) ([#1458](https://github.com/manovaspace/falak/issues/1458)) ([67f6bca](https://github.com/manovaspace/falak/commit/67f6bca38035853ed5beb718ed4f8bc162fa5b22))
* **categories:** add hybrid bill-line category filter, custom owner direction, and deactivation copy ([#1462](https://github.com/manovaspace/falak/issues/1462)) ([5589f1d](https://github.com/manovaspace/falak/commit/5589f1dba35bca79d192ac72367963f374275d18))
* **cheques:** consolidate Finance cheque nav and align guarantee enforce flow ([#1446](https://github.com/manovaspace/falak/issues/1446)) ([#1463](https://github.com/manovaspace/falak/issues/1463)) ([3feb161](https://github.com/manovaspace/falak/commit/3feb16171db669382d8693945897299f8c9213fe))
* **finance:** move provider status toggle into dedicated status sheet ([#1438](https://github.com/manovaspace/falak/issues/1438)) ([#1456](https://github.com/manovaspace/falak/issues/1456)) ([114d5cf](https://github.com/manovaspace/falak/commit/114d5cf52f56376946dffb532baf64ec90538e17))
* **finance:** support payment attachments in PaymentSheet, standalone payments, and transaction detail ([#1465](https://github.com/manovaspace/falak/issues/1465)) ([7d58158](https://github.com/manovaspace/falak/commit/7d58158f2e8ba196d101189fecb38dfbb4de182c))
* **finance:** wire cheque picker into standalone payments and enforce cheque_id ([#1448](https://github.com/manovaspace/falak/issues/1448)) ([#1460](https://github.com/manovaspace/falak/issues/1460)) ([56ec41a](https://github.com/manovaspace/falak/commit/56ec41a814a79c702b387975797e312107d95d86))
* **mcp,jalali,web:** add Persian/Jalali support, RBAC tools/list filtering, and PR fixes ([#1400](https://github.com/manovaspace/falak/issues/1400)) ([c8f71c5](https://github.com/manovaspace/falak/commit/c8f71c520bea15739d1207d8bcdbb97a98d8699f))
* **mcp:** add server-side aggregation, uniform filtering, and pagination metadata ([#1405](https://github.com/manovaspace/falak/issues/1405)) ([a3cd10c](https://github.com/manovaspace/falak/commit/a3cd10c1cb21ca911805763c4c01e420f94929ec))
* **mcp:** expose system metadata in whoami, fix instructions, and add plan/cheques/people tools ([#1394](https://github.com/manovaspace/falak/issues/1394)) ([482775d](https://github.com/manovaspace/falak/commit/482775dacfc1ce6a1eb6682852d38d7f2821dc29))
* **storybook:** add AppVersionToast component stories ([910a2ec](https://github.com/manovaspace/falak/commit/910a2ecf5a486f584489bfcabbddb243011de663))
* **storybook:** add AppVersionToast component stories ([0d97bc3](https://github.com/manovaspace/falak/commit/0d97bc3670738df57393de216816f96ee8ac265c))
* **tips:** move tips into /sales/day-closes sheet and fix payout gaps ([#1447](https://github.com/manovaspace/falak/issues/1447)) ([#1466](https://github.com/manovaspace/falak/issues/1466)) ([91188cc](https://github.com/manovaspace/falak/commit/91188cc31cabfa93bb9a60fab72efd5b53bdbf24))
* **web:** add org overview and MCP governance route ([#1432](https://github.com/manovaspace/falak/issues/1432)) ([2033380](https://github.com/manovaspace/falak/commit/2033380dd106c4360134d5d76c1677b27e4b7c64)), closes [#1418](https://github.com/manovaspace/falak/issues/1418)
* **web:** pilot /finance/accounts/[id] parallel and intercepting routes ([#1441](https://github.com/manovaspace/falak/issues/1441)) ([#1455](https://github.com/manovaspace/falak/issues/1455)) ([440ddc4](https://github.com/manovaspace/falak/commit/440ddc47eedd8c70a3b9e5c9694ff81d609e1886))
* **web:** redesign list rows with full-width dividers and uniform height ([#1402](https://github.com/manovaspace/falak/issues/1402)) ([d1a01dd](https://github.com/manovaspace/falak/commit/d1a01dd9c6483fdddf6c6ed8abd8694c308b5a6c))


### Bug Fixes

* **categories:** fix inventory edit/seed/filter bugs, align other_income, and record [#1449](https://github.com/manovaspace/falak/issues/1449) decisions ([#1451](https://github.com/manovaspace/falak/issues/1451)) ([707f172](https://github.com/manovaspace/falak/commit/707f172916c0b7abb079c3765b945917cbacb73f))
* **discrepancies:** routing, unit-conversion math, describers, masking, and nav ([#1443](https://github.com/manovaspace/falak/issues/1443), [#1445](https://github.com/manovaspace/falak/issues/1445)) ([#1452](https://github.com/manovaspace/falak/issues/1452)) ([7b6cc57](https://github.com/manovaspace/falak/commit/7b6cc57c442a12c6fd8a9898a701203e1f444095))
* **finance,people:** scope payment methods per flow and preserve saved method ([#1448](https://github.com/manovaspace/falak/issues/1448)) ([#1459](https://github.com/manovaspace/falak/issues/1459)) ([a703ac6](https://github.com/manovaspace/falak/commit/a703ac673183b0a196436178e99e2cf28c9bd663))
* **finance:** align provider_id/counterparty_party_id, credits, cheques, and sheet ([#1442](https://github.com/manovaspace/falak/issues/1442)) ([#1450](https://github.com/manovaspace/falak/issues/1450)) ([8e50099](https://github.com/manovaspace/falak/commit/8e500994665c016663bc1fe35d284e3b50f055d8))
* **finance:** allow closing ExpenseWizard after upload failure and improve mobile UX ([#1386](https://github.com/manovaspace/falak/issues/1386)) ([bb957d6](https://github.com/manovaspace/falak/commit/bb957d6ca300165d6490691c4c91c670bc35b257))
* **finance:** place expense row status pill before remaining amount ([6d73a91](https://github.com/manovaspace/falak/commit/6d73a9129a5a0653889d4478bf59e7958a17db69))
* **finance:** place expense row status pill before remaining amount ([c38c81f](https://github.com/manovaspace/falak/commit/c38c81f0e9e806c816e719d08e1a8cc218489d8b))
* **finance:** polish transaction rows, detail sheet, and category picker ([cc1cbd8](https://github.com/manovaspace/falak/commit/cc1cbd8bd0ca30507cbdcb5571247b4f86146db9))
* **finance:** polish transaction rows, detail sheet, and category picker ([1a6d0e7](https://github.com/manovaspace/falak/commit/1a6d0e70403f683bd8f64b46427678fcd7607f67))
* **finance:** refine transaction wizard type banner, site sheet, correction label, and wheel alignment ([#1404](https://github.com/manovaspace/falak/issues/1404)) ([be1154d](https://github.com/manovaspace/falak/commit/be1154d25f96415cac36f84c87f45de9a83a4664))
* **finance:** rename current accounts, exclude personal from cash total, and fix 4 defects ([#1444](https://github.com/manovaspace/falak/issues/1444)) ([#1461](https://github.com/manovaspace/falak/issues/1461)) ([03ab43a](https://github.com/manovaspace/falak/commit/03ab43a9951d8a9e695658c4087994f0bcfcabf9))
* **identity,mcp,web:** migrate identity rate limiting to platform/ratelimit and add [#1399](https://github.com/manovaspace/falak/issues/1399) verification tests ([19faef3](https://github.com/manovaspace/falak/commit/19faef3572a3c62aa27dd21ad274e67f2f5fd475))
* **identity,mcp,web:** migrate identity rate limiting to platform/ratelimit and complete [#1399](https://github.com/manovaspace/falak/issues/1399)/[#1387](https://github.com/manovaspace/falak/issues/1387) ([1fd367e](https://github.com/manovaspace/falak/commit/1fd367e7cabd0ba931334876d6024655e4cda77f))
* **mcp,web,seed:** resolve tenant name dynamically in MCP and fix فرایتو spelling ([#1401](https://github.com/manovaspace/falak/issues/1401)) ([978c44c](https://github.com/manovaspace/falak/commit/978c44cca9633b62b7ea1f97762c73b352ea807b))
* **sales:** day close settings, cashier lookups, validation, and tip-box adjustment ([#1437](https://github.com/manovaspace/falak/issues/1437)) ([#1464](https://github.com/manovaspace/falak/issues/1464)) ([171759a](https://github.com/manovaspace/falak/commit/171759a0cd508b1b1c669babb07491b3078dd182))
* **storybook:** render AppVersionToast modal via controlled open prop ([d0eb60c](https://github.com/manovaspace/falak/commit/d0eb60cc4fa3dd7a22a98d7895bee8bcc2dd45d4))
* **storybook:** render AppVersionToast modal via controlled open prop ([e6896ab](https://github.com/manovaspace/falak/commit/e6896ab92e76ef0eaef724dc213a0f1b918a266d))
* **versioning,storybook:** align AppVersionToast direction and lang with locale ([b4eb9ee](https://github.com/manovaspace/falak/commit/b4eb9eedaeb0622c8aba6742461f885bb83e6467))
* **versioning,storybook:** align AppVersionToast direction and lang with locale ([a725def](https://github.com/manovaspace/falak/commit/a725defff2271d81960af02657e504fdaa840b6d)), closes [#1425](https://github.com/manovaspace/falak/issues/1425)
* **versioning,web:** replace blocking update modal with in-flow banner ([51a3371](https://github.com/manovaspace/falak/commit/51a3371a554ccbd617dbdc3d712fbe63e4e11f64))
* **versioning,web:** replace blocking update modal with in-flow banner ([d2e0062](https://github.com/manovaspace/falak/commit/d2e00620d449ece809073dddbbd69a2cf0173327)), closes [#1395](https://github.com/manovaspace/falak/issues/1395)
* **versioning,web:** restore AlertDialog update modal and document rule ([5ede6ea](https://github.com/manovaspace/falak/commit/5ede6ea165df4985de9067425edac1fcecb4eae2))
* **versioning,web:** restore AlertDialog update modal and document rule ([95535a8](https://github.com/manovaspace/falak/commit/95535a84164a79f79f5ab89ad3810145a7cd5d63))
* **versioning:** show Persian build date and time in SystemVersion ([e5d827d](https://github.com/manovaspace/falak/commit/e5d827d93793d6d6198bd20cb0895a2ffdc180b9))
* **versioning:** show Persian build date and time in SystemVersion ([24660ce](https://github.com/manovaspace/falak/commit/24660ce312aef331940ce042bd1ecd348a619ff4))
* **web:** align members page sections with list gutter ([#1429](https://github.com/manovaspace/falak/issues/1429)) ([579dfb2](https://github.com/manovaspace/falak/commit/579dfb2bc92c21291d516330ad5d9e163c073c0b)), closes [#1411](https://github.com/manovaspace/falak/issues/1411)
* **web:** fix access request table markup, error handling, and identifiers ([#1422](https://github.com/manovaspace/falak/issues/1422)) ([a03594c](https://github.com/manovaspace/falak/commit/a03594cd4b294c288b10c55d458d88982cd59f4e)), closes [#1412](https://github.com/manovaspace/falak/issues/1412)
* **web:** fix MCP write settings states and controls ([#1428](https://github.com/manovaspace/falak/issues/1428)) ([eea8dae](https://github.com/manovaspace/falak/commit/eea8daecfacb7926ddd82404499e3a52eb16ddb5)), closes [#1413](https://github.com/manovaspace/falak/issues/1413)
* **web:** fix offboarding loading, error copy, and checklist rows ([#1424](https://github.com/manovaspace/falak/issues/1424)) ([41e7121](https://github.com/manovaspace/falak/commit/41e71218a40f71d84d3474884d95c0b5922ca1c5)), closes [#1421](https://github.com/manovaspace/falak/issues/1421)
* **web:** improve MCP connections and audit UI ([#1431](https://github.com/manovaspace/falak/issues/1431)) ([5163f99](https://github.com/manovaspace/falak/commit/5163f991c9bb46b04bfdc86674fbdb223c2df9fb)), closes [#1414](https://github.com/manovaspace/falak/issues/1414)
* **web:** lock admin grants and label roles in AccountAccessSheet ([#1423](https://github.com/manovaspace/falak/issues/1423)) ([b144a1a](https://github.com/manovaspace/falak/commit/b144a1aa2662ff3bf5fd8eb68b3342abf10f3b41)), closes [#1420](https://github.com/manovaspace/falak/issues/1420)


### Code Refactoring

* **mcp,web:** extract platform ratelimit, service boundaries, and setup UI ([#1392](https://github.com/manovaspace/falak/issues/1392)) ([ee1bbd0](https://github.com/manovaspace/falak/commit/ee1bbd076af3d9ffa2b249850b0453bc3616b5e7))
* **web:** record [#1441](https://github.com/manovaspace/falak/issues/1441) decisions and land phase 1 client perf wins ([#1454](https://github.com/manovaspace/falak/issues/1454)) ([80fe3a6](https://github.com/manovaspace/falak/commit/80fe3a69e92d0df7467b18263f5b17e79d93fc70))
* **web:** replace 400ms skeleton floor with 150ms delayed loading ([#1441](https://github.com/manovaspace/falak/issues/1441)) ([#1457](https://github.com/manovaspace/falak/issues/1457)) ([40b664d](https://github.com/manovaspace/falak/commit/40b664d42769e4e76e8dd5e5e328e5d58eeac0a3))
* **web:** standardize org member permissions and helpers ([#1434](https://github.com/manovaspace/falak/issues/1434)) ([069ef72](https://github.com/manovaspace/falak/commit/069ef7270aa5aa0147270de1c8ec4a8c289d0294)), closes [#1417](https://github.com/manovaspace/falak/issues/1417)

## [0.54.0](https://github.com/manovaspace/falak/compare/v0.53.0...v0.54.0) (2026-12-14)


### Features

* **attachments:** add direct-to-R2 presigned uploads and client magic-byte/compression checks ([#1350](https://github.com/manovaspace/falak/issues/1350)) ([579d1bd](https://github.com/manovaspace/falak/commit/579d1bdfdcca114ad2e02c320a0fb956dfea11be))
* **auth,mcp:** add OAuth 2.1 consent/org picker, mcp host reservation, and connection proxy ([#1363](https://github.com/manovaspace/falak/issues/1363)) ([060c732](https://github.com/manovaspace/falak/commit/060c732ee8f5e35e1f76360bdff3330ce8b7d1b6))
* **finance:** hide unused category fields in restaurant template ([#1361](https://github.com/manovaspace/falak/issues/1361)) ([daed956](https://github.com/manovaspace/falak/commit/daed9565449ff99e6efef2e03ea14d13e0807411))
* **finance:** hints for sales_correction and typing-mistake guidance ([#1362](https://github.com/manovaspace/falak/issues/1362)) ([3b25f73](https://github.com/manovaspace/falak/commit/3b25f73bacb4d8d49064e7ff9aa356386856fd91))
* **identity:** add unified MCP authorization, mcp_user role, and mcp_audit ([#1365](https://github.com/manovaspace/falak/issues/1365)) ([c02424f](https://github.com/manovaspace/falak/commit/c02424fedee7902925b0f0f0287ebca5e3bc1eb1))
* **mcp,web:** add read-only MCP server, parity tests, and Connected AI assistants UI ([#1366](https://github.com/manovaspace/falak/issues/1366)) ([992860e](https://github.com/manovaspace/falak/commit/992860e6e96afa7faf6dd31026dbc21046975d05))
* **mcp,web:** controlled MCP write tools (create_expense_draft) ([#1377](https://github.com/manovaspace/falak/issues/1377)) ([96bf6fa](https://github.com/manovaspace/falak/commit/96bf6faa97eacb5476c665c8d38ce51c47da397c))
* **mcp:** staff-specific site/location-scoped MCP tools ([#1378](https://github.com/manovaspace/falak/issues/1378)) ([89d9f83](https://github.com/manovaspace/falak/commit/89d9f83a1b05723d2159de3e66244b900dd17506))
* **seed,admin:** generic time-relative seed data and factory reset ([c56d289](https://github.com/manovaspace/falak/commit/c56d2898d545c4f3538d8608eb37229dda8fa7db))
* **seed,admin:** generic time-relative seed data and factory reset ([a384f63](https://github.com/manovaspace/falak/commit/a384f636ffcb3911cda41b5d3721ff4eee0dc03f))
* **shell:** app-wide active site selector with form default ([#1364](https://github.com/manovaspace/falak/issues/1364)) ([8086f63](https://github.com/manovaspace/falak/commit/8086f63770a54ec6d06f7e3244f259ec10a97df1))


### Bug Fixes

* **api:** repair tenant factory reset table lists ([#1380](https://github.com/manovaspace/falak/issues/1380)) ([37bd7dd](https://github.com/manovaspace/falak/commit/37bd7dd146e6bb0d17d2c62b538fd1413e9923f2)), closes [#1379](https://github.com/manovaspace/falak/issues/1379)
* **mcp,expenses:** preserve limit_minor_units in MCP refusals, hash postDraft overrides, and mark ADR-091 accepted ([#1376](https://github.com/manovaspace/falak/issues/1376)) ([9211b51](https://github.com/manovaspace/falak/commit/9211b51990cdc9273504dd8e5367630ac22a44fc))
* **mcp:** align v1 tool schemas and query parameters with /api/v1 handlers ([#1375](https://github.com/manovaspace/falak/issues/1375)) ([ef921b3](https://github.com/manovaspace/falak/commit/ef921b3002151369813d24c302817e94c3a138f5))
* **mcp:** omit disabled ObjectStore from /readyz health check ([#1367](https://github.com/manovaspace/falak/issues/1367)) ([0668846](https://github.com/manovaspace/falak/commit/0668846ec977c7dc4d14b46a9ca00f0d94d0e9a6))
* repair release-check auth tests and MCP draft state ([3cdec37](https://github.com/manovaspace/falak/commit/3cdec372ec651345fa37a8ec1c27d50184ae5f1a))
* repair release-check auth tests and MCP draft state ([cc794fb](https://github.com/manovaspace/falak/commit/cc794fb9f82cea54daa2ec2f38bae0c806cbbbf0))
* **seed:** complete Persian demo data and tenant reset reload ([11d339d](https://github.com/manovaspace/falak/commit/11d339df3b0c611c42e4909efce79c8f7d75c4e6))
* **seed:** complete Persian demo data and tenant reset reload ([759c740](https://github.com/manovaspace/falak/commit/759c740402e40d661a1f145fe759b33d1351160f))
* **seed:** Persianize labels, seed providers, and reset provider rows ([7c2947f](https://github.com/manovaspace/falak/commit/7c2947f2343c9fb1bc2dea73da80229b6c6f96e6))
* **seed:** Persianize labels, seed providers, and reset provider rows ([1bac102](https://github.com/manovaspace/falak/commit/1bac1026ac695498a00de98c6ce816b2a067bdab))
* **seed:** remove unused asset slice ([c044816](https://github.com/manovaspace/falak/commit/c0448163dac48bb0c7aa5f2e3b879bd45bd29976))
* **web:** update leftover expense UI copy to transaction terminology ([#1345](https://github.com/manovaspace/falak/issues/1345)) ([e438dc3](https://github.com/manovaspace/falak/commit/e438dc37822388ce00fe65dee52327360d81fc62))


### Code Refactoring

* **api:** migrate auth, scope, and masking helpers to context.Context ([#1372](https://github.com/manovaspace/falak/issues/1372)) ([c1b5af4](https://github.com/manovaspace/falak/commit/c1b5af4a553da7012285251de8605135986ec5ba))
* **api:** migrate remaining modules to context auth helpers and fail-close AllowedSites/AllowedLocations ([#1374](https://github.com/manovaspace/falak/issues/1374)) ([2aef360](https://github.com/manovaspace/falak/commit/2aef3602d7f4b27211cfd6c28da97deb226eb3cf))

## [0.53.0](https://github.com/manovaspace/falak/compare/v0.52.0...v0.53.0) (2026-12-13)


### Features

* **seed:** expand preview seed across all modules and anchor dates ([4c7cfca](https://github.com/manovaspace/falak/commit/4c7cfca4be5c807c7eb696214a123629d13c95b0))
* **seed:** expand preview seed across all modules and anchor dates ([8e0ff45](https://github.com/manovaspace/falak/commit/8e0ff45c1513bd303931aac07cc0ecf529daa884))
* **storage:** normalize finance images and enforce org storage quotas ([700e4f9](https://github.com/manovaspace/falak/commit/700e4f9481936079bf0b89f609f65af3a4f096a2))
* **storage:** normalize finance images and govern organization storage ([cfa50cf](https://github.com/manovaspace/falak/commit/cfa50cf52fdf2e1aae229b3007bd16ab1e602653))


### Bug Fixes

* **api:** document conversion, import, and ledger routes ([a9310ad](https://github.com/manovaspace/falak/commit/a9310ad3cdfe32b467a4a71933aa562d48d6a927))
* **api:** document conversion, import, and ledger routes ([45226e9](https://github.com/manovaspace/falak/commit/45226e9b9f540f069f5801865bd05030d8714fb6))
* **finance:** center icon-only frosted preview trigger on attachment card ([f6c2c11](https://github.com/manovaspace/falak/commit/f6c2c11ed52b453c3f72a41221a54b3441ae10c4))
* **finance:** center icon-only frosted preview trigger on attachment card ([c592ac9](https://github.com/manovaspace/falak/commit/c592ac9290f411c9c126d52e2f1e911907e1acc4))
* **finance:** make wizard drafts and attachment posting durable ([867c50f](https://github.com/manovaspace/falak/commit/867c50f9a935efc48ab93caff13898c1c71aeb02))
* **finance:** make wizard drafts and attachment posting durable ([b42dc6e](https://github.com/manovaspace/falak/commit/b42dc6ea93dfb2556280beef8d95d890899fec0d))
* **seed:** check ops discrepancy kinds instead of totalDisc == 0 ([#1341](https://github.com/manovaspace/falak/issues/1341)) ([b4ccf49](https://github.com/manovaspace/falak/commit/b4ccf49ff89883d57daa4042ea75f5f99ef37234))
* **seed:** create hourly engagements before recording rates and work logs ([#1336](https://github.com/manovaspace/falak/issues/1336)) ([2a7356d](https://github.com/manovaspace/falak/commit/2a7356da9fee28a6dfded98379035bddaa6509aa))
* **seed:** handle ErrGuaranteeNotFound and idempotent due-soon cheque ([f79de8d](https://github.com/manovaspace/falak/commit/f79de8d8937320d7d60041e4c61c5f1d1b62f84f))
* **seed:** handle ErrGuaranteeNotFound and idempotent due-soon cheque ([d33d18d](https://github.com/manovaspace/falak/commit/d33d18d7b1cb2fbf1c765ad149efbeb190cdd4af))
* **seed:** query assets.asset_classes and assets.asset_counts in seed test ([#1340](https://github.com/manovaspace/falak/issues/1340)) ([fc8bf8e](https://github.com/manovaspace/falak/commit/fc8bf8e7a45e3b5ea42ab4d074af73aa93bd2bc5))
* **seed:** query subject_id from identity.access_subjects ([8cb2daf](https://github.com/manovaspace/falak/commit/8cb2daf664f99d59586d55b4eb7d0025ac3e3d73))
* **seed:** query subject_id from identity.access_subjects ([b23a369](https://github.com/manovaspace/falak/commit/b23a369a0faf4538e39ebfa181d412e12f07bd2f))
* **seed:** read S3 env directly for attachment uploads ([df27971](https://github.com/manovaspace/falak/commit/df279713af97a21fd3ec89f6c40950cafc78b8bd))
* **seed:** read S3 env directly for attachment uploads ([1934211](https://github.com/manovaspace/falak/commit/1934211d293abaddc7c9ff7827ae4a2f9f3c60a8))
* **seed:** register issued cheques before delivering them ([28d421b](https://github.com/manovaspace/falak/commit/28d421b4be8299d157e8687aa9a43b1c4fab1d93))
* **seed:** register issued cheques before delivering them ([57a4c18](https://github.com/manovaspace/falak/commit/57a4c18fdb1f612bc094c4e05284eb85e00e8a47))
* **seed:** set deterministic UUID on seeded assets ([078ae2c](https://github.com/manovaspace/falak/commit/078ae2c4ffa70a51790fdb122cb4418dcdc465d7))
* **seed:** set deterministic UUID on seeded assets ([8796bac](https://github.com/manovaspace/falak/commit/8796bac84d23a78d83fcc0fcbf1cf6aec27d6b76))
* **seed:** skip modules not in org plan when enabling entitlements ([fd26812](https://github.com/manovaspace/falak/commit/fd26812eeda83f5b83a5175befece919ff890802))
* **seed:** skip modules not in org plan when enabling entitlements ([1bb466b](https://github.com/manovaspace/falak/commit/1bb466bb3611378115f486152bd185a2b3e56f13))
* **seed:** supply difference_note when closing seeded day closes ([da40ed2](https://github.com/manovaspace/falak/commit/da40ed24114b7cb4b19a318df05d8dad97075995))
* **seed:** supply difference_note when closing seeded day closes ([96c3fcb](https://github.com/manovaspace/falak/commit/96c3fcb0071470107ce0c66bc0c86f3ae0a3801d))
* **seed:** use denomination_code column for opening balance inserts ([6274f1f](https://github.com/manovaspace/falak/commit/6274f1fd0fe8e72c0533a6b0815104f4e6d629aa))
* **seed:** use denomination_code column for opening balance inserts ([ad3908a](https://github.com/manovaspace/falak/commit/ad3908a45a027df69ecc8d380ad6f72aa191e16f))
* **seed:** use valid supplier party role for marketplace party ([7b63384](https://github.com/manovaspace/falak/commit/7b6338426eb6a856efea286705b633c6adc5825f))
* **seed:** use valid supplier party role for marketplace party ([1ba23ec](https://github.com/manovaspace/falak/commit/1ba23eccaa3ae4c253244115ffafb7e87ecdd394))
* **web:** wire attachment upload retry UI and classify upload errors ([#1339](https://github.com/manovaspace/falak/issues/1339)) ([8b109fc](https://github.com/manovaspace/falak/commit/8b109fc6abe110a3fdf74eaaf5216632abc11afa))

## [0.52.0](https://github.com/manovaspace/falak/compare/v0.51.0...v0.52.0) (2026-12-12)


### Features

* **finance:** 3-step expense wizard with compressed multi-file attachments ([#1314](https://github.com/manovaspace/falak/issues/1314)) ([53b6336](https://github.com/manovaspace/falak/commit/53b6336a2de473f1c720503d0c5210d51b8c24ad))
* **finance:** make bill line inventory linking visible and testable ([#1311](https://github.com/manovaspace/falak/issues/1311)) ([14c2261](https://github.com/manovaspace/falak/commit/14c2261de24b0a20fd821829011592c429a96f60))
* **finance:** redesign Step 1 attachments with photo-first cards and type sheet ([#1316](https://github.com/manovaspace/falak/issues/1316)) ([6f5d675](https://github.com/manovaspace/falak/commit/6f5d6754e5d73170c6e9d633995d82f7570c8aa0))


### Bug Fixes

* **ci:** pin manovaspace/ci to commit SHA 6b79941 ([#1300](https://github.com/manovaspace/falak/issues/1300)) ([3ffb5d3](https://github.com/manovaspace/falak/commit/3ffb5d32914971d6d32f6a1aef9f68839b379040))
* **ci:** pin manovaspace/ci to commit SHA 6b79941 ([#1300](https://github.com/manovaspace/falak/issues/1300)) ([28f1a23](https://github.com/manovaspace/falak/commit/28f1a2348c4eeb1411bd9ae5c5d025fd8ac31d43))
* **finance:** move expense row marker into Row leading slot ([#1308](https://github.com/manovaspace/falak/issues/1308)) ([0cb9d5c](https://github.com/manovaspace/falak/commit/0cb9d5c0afc2ec52f81c6d1b7f0b503bfdb8c17f))
* **finance:** render transaction detail metadata as full-width rows ([0dce149](https://github.com/manovaspace/falak/commit/0dce1498c54542578b97631ac587f8e2cd3c600e))
* **finance:** render transaction detail metadata as full-width rows ([e293cca](https://github.com/manovaspace/falak/commit/e293cca858d5cc379cfd8628ea46e148eb05dad5))
* **finance:** unify expense wizard attachment state, draft sync, and retry safety ([f225e12](https://github.com/manovaspace/falak/commit/f225e1209ba99dfc94785b624f3b5313725d2d58))
* **finance:** unify expense wizard attachment state, draft sync, and retry safety ([d5960f3](https://github.com/manovaspace/falak/commit/d5960f377b2c80b32605ea51db7b1d7eb68ccc7b))


### Code Refactoring

* **web:** burn down kit-look-override allowances 167 -&gt; 150 ([#1257](https://github.com/manovaspace/falak/issues/1257)) ([4a34db8](https://github.com/manovaspace/falak/commit/4a34db881ee33eef963138f31c9ec9bc6ab2ac79))
* **web:** burn down kit-look-override allowances 167 to 150 ([#1257](https://github.com/manovaspace/falak/issues/1257)) ([edf91b7](https://github.com/manovaspace/falak/commit/edf91b74dd5767e09cdfa32aae03db42b7facda6))
* **web:** retire .module-navbar-desktop and finish unblocked [#1257](https://github.com/manovaspace/falak/issues/1257) cleanup ([af0e1ab](https://github.com/manovaspace/falak/commit/af0e1ab39d9e7add824afc7e4fbb23b90c066ccc))
* **web:** retire .module-navbar-desktop and finish unblocked [#1257](https://github.com/manovaspace/falak/issues/1257) cleanup ([86126e8](https://github.com/manovaspace/falak/commit/86126e870f6148610d145abe39384317428537d1))

## [0.51.0](https://github.com/manovaspace/falak/compare/v0.50.0...v0.51.0) (2026-12-11)


### Features

* **api:** add reference_no, credit allocations, installments, and party balances ([76385c5](https://github.com/manovaspace/falak/commit/76385c5e340ffd742ad90a26b2aa4b96809b145e))
* **core:** regenerate API client for money-domain endpoints ([8140bc0](https://github.com/manovaspace/falak/commit/8140bc08616f0a7ae4ce7ef878ffc40ffd4e3930))
* **finance:** resolve money-domain gaps, balances, credit allocations, installments, and reference numbers ([18bc915](https://github.com/manovaspace/falak/commit/18bc915076de389e49f3e7787baa04c8480c4002))
* **ledger:** support asset sale on credit (Ledger Q7) ([f68af5e](https://github.com/manovaspace/falak/commit/f68af5e62083e3f172a5d66f0d2b15ef92b7833c))
* **ledger:** support asset sale on credit (Ledger Q7) ([086add0](https://github.com/manovaspace/falak/commit/086add066fedbe6832482ae79992bac7da2cf1ec))
* **web:** add credit allocation sheet and installment schedule view ([da1874a](https://github.com/manovaspace/falak/commit/da1874af3fe12abb0c6745d8d6367d135f1f895c))
* **web:** add party balances and aging report tab ([8d96291](https://github.com/manovaspace/falak/commit/8d96291a9104e98f34a7d628f8e68f313e769791))
* **web:** add reference_no and installment schedule to expense wizard ([681eaa2](https://github.com/manovaspace/falak/commit/681eaa21207b430d517180a33ac9fca3da9c44e9))
* **web:** add wizard payment method, payment date, and party lookup ([ae62f1f](https://github.com/manovaspace/falak/commit/ae62f1f6c42c24141bedf5e0488cf277c97ebb91))
* **web:** move drawer version to /me and add settings shortcut ([#1254](https://github.com/manovaspace/falak/issues/1254)) ([632f850](https://github.com/manovaspace/falak/commit/632f8506d640d83c4141a256884ff8e19253d9a3))
* **web:** redesign the expenses list row ([#1278](https://github.com/manovaspace/falak/issues/1278)) ([5d9ec76](https://github.com/manovaspace/falak/commit/5d9ec760bdc73def8fbc2f43685751da4dd45403))


### Bug Fixes

* **api:** add new error codes to OpenAPI ErrorEnvelope enum ([aebb0e0](https://github.com/manovaspace/falak/commit/aebb0e02f695596340fb5f17f7c7fcb3f4751f47))
* **api:** bump Go to 1.27.5 and golang.org/x/net to v0.64.0 for govulncheck ([#1290](https://github.com/manovaspace/falak/issues/1290)) ([5b68a50](https://github.com/manovaspace/falak/commit/5b68a50141eaf903d58f0f01038bac2042547f67))
* **api:** fix cash asset sale test payload and Fryto unlabeled personal account seed ([c936d4a](https://github.com/manovaspace/falak/commit/c936d4a2a47cf1eb449d1be4be76d5355e6543ca))
* **api:** fix cash asset sale test payload and Fryto unlabeled personal account seed ([120f7f9](https://github.com/manovaspace/falak/commit/120f7f9038db7e50733d81f5d37a5bdc9c98c4b7))
* **api:** keep voided entries out of status-filtered entry lists ([#1275](https://github.com/manovaspace/falak/issues/1275)) ([954b3dc](https://github.com/manovaspace/falak/commit/954b3dccf6c8256c546fc7317c20336026ded11c))
* **api:** repair three integration tests failing in release-check ([b21faeb](https://github.com/manovaspace/falak/commit/b21faeb4cb8c5129b00c3e7868ea85333414e55e))
* **api:** repair three integration tests failing in release-check ([22e2c17](https://github.com/manovaspace/falak/commit/22e2c17b0e2aa11a85929bf88377261f78a357c5))
* **api:** resolve release 0.51.0 CI and release-check failures ([#1284](https://github.com/manovaspace/falak/issues/1284)) ([6dfde0e](https://github.com/manovaspace/falak/commit/6dfde0ed13d1ee7aa8f16283180f2fa2e5df9be7))
* **ci:** give JetStream 12G tmpfs store and clean up test streams ([#1299](https://github.com/manovaspace/falak/issues/1299)) ([c9ec5e3](https://github.com/manovaspace/falak/commit/c9ec5e3427a7d9a8e0f17d0f143f89b562ce1edf))
* **finance:** open stacked account and provider sheets from transaction detail ([066cf62](https://github.com/manovaspace/falak/commit/066cf6253b218db4bc7923a26ee9e829bb01ace9))
* **finance:** open stacked account and provider sheets from transaction detail ([4467fba](https://github.com/manovaspace/falak/commit/4467fbae16cdd9a178b7b73d2602debfbd30bdc4))
* **finance:** update expense row layout, RTL sign, padding, and date year ([#1287](https://github.com/manovaspace/falak/issues/1287)) ([0d484ec](https://github.com/manovaspace/falak/commit/0d484ec869a4ba2537c0dff6b381902f5a61a86b))
* **imports:** convert LineInput to lineRequest directly (S1016) ([b30ed2c](https://github.com/manovaspace/falak/commit/b30ed2cf2f285efcdb688403384cc144479b2f56))
* **imports:** convert LineInput to lineRequest directly (S1016) ([5edab12](https://github.com/manovaspace/falak/commit/5edab12e9913632182d5127ccae667c674679e79))
* **ledger:** apply De Morgan's law in postEntry (QF1001) ([441d623](https://github.com/manovaspace/falak/commit/441d623fd0a686c33249ab3940f711adccc4fdf9))
* **ledger:** apply De Morgan's law in postEntry (QF1001) ([01b4ad3](https://github.com/manovaspace/falak/commit/01b4ad3f63f5db7be94a54a4439f219d25185f87))
* **web:** clean up DOM and session after render tests ([bc439ca](https://github.com/manovaspace/falak/commit/bc439caca4641ed9e19fd6d4f6f7e2ee76742180))
* **web:** clean up DOM and session after render tests ([eaa8865](https://github.com/manovaspace/falak/commit/eaa8865f7e3b1ad85c10ebd7e031f7296b5f4884))


### Code Refactoring

* **web:** adopt Button size='xs' and drop redundant Skeleton rounded (batch 5) ([#1265](https://github.com/manovaspace/falak/issues/1265)) ([0c7c319](https://github.com/manovaspace/falak/commit/0c7c319afd118b97407076e91813f49b7aa2dff9))
* **web:** adopt kit experimental tiles, pills, and pickers ([#1259](https://github.com/manovaspace/falak/issues/1259)) ([c90ff4f](https://github.com/manovaspace/falak/commit/c90ff4fc1858e4fe1808991f7a82d7d561842fef))
* **web:** adopt kit size='touch' across auth invite and login forms (batch 4) ([#1264](https://github.com/manovaspace/falak/issues/1264)) ([97087d4](https://github.com/manovaspace/falak/commit/97087d4a209142078db346a3670252e566bd5089))
* **web:** adopt kit size='touch' across shell, auth, org, and inventory (batch 2) ([#1261](https://github.com/manovaspace/falak/issues/1261)) ([635e3c1](https://github.com/manovaspace/falak/commit/635e3c1b412910db89582e1136d941df43e154a0))
* **web:** adopt kit size='touch' and drop redundant look overrides (batch 1) ([#1260](https://github.com/manovaspace/falak/issues/1260)) ([aede0d5](https://github.com/manovaspace/falak/commit/aede0d5dd121cad583c8e1f71702805f52d6c240))
* **web:** adopt kit size='touch' and drop redundant SelectTrigger defaults (batch 3) ([#1262](https://github.com/manovaspace/falak/issues/1262)) ([28224c3](https://github.com/manovaspace/falak/commit/28224c3738590da1842c05ebaa3a5aa31a3e7c2e))
* **web:** adopt kit Spinner size='sm', Button size='touch', and iconProps across shell and branding ([#1267](https://github.com/manovaspace/falak/issues/1267)) ([fba4ffe](https://github.com/manovaspace/falak/commit/fba4ffe1c0be16bf3353955134cc1604cd8c4470))
* **web:** adopt TableRow interactive and TableRowAction in inventory tables ([#1288](https://github.com/manovaspace/falak/issues/1288)) ([aca4d05](https://github.com/manovaspace/falak/commit/aca4d0521173562389b4c13c423715dfb5d62384))
* **web:** adopt ToneBadge and drop redundant Badge defaults (batch 6) ([#1266](https://github.com/manovaspace/falak/issues/1266)) ([9c605f4](https://github.com/manovaspace/falak/commit/9c605f45a538ffcbda23a82f29a3fbd1d5bd30d1))
* **web:** bump @manovaspace/tokens to ^2.2.0 and retire specificity hacks ([#1247](https://github.com/manovaspace/falak/issues/1247)) ([2e8306c](https://github.com/manovaspace/falak/commit/2e8306cd9d8badcf9457e46ac9d4f93dd636ad0c))
* **web:** bump @manovaspace/ui to ^1.24.0 and retire arbitrary gutter classes ([#1258](https://github.com/manovaspace/falak/issues/1258)) ([9cd3e43](https://github.com/manovaspace/falak/commit/9cd3e435f1e8e831a0bec04310d046643ebf337d))
* **web:** bump @manovaspace/ui to ^1.25.0 and adopt Alert warning and Progress size/tone ([#1286](https://github.com/manovaspace/falak/issues/1286)) ([8aff95a](https://github.com/manovaspace/falak/commit/8aff95a4b2ddd60f2b1bede7d1aa6c7a9196c087))
* **web:** clear 8 files to 0 kit-look-override via iconProps, Button size='icon-touch', and Row defaults ([#1268](https://github.com/manovaspace/falak/issues/1268)) ([fa0d134](https://github.com/manovaspace/falak/commit/fa0d13434ebe9a293ac8af5e02861079e72eb496))
* **web:** entry row model (status, sign, route, labels) and direction mapping ([#1277](https://github.com/manovaspace/falak/issues/1277)) ([33de4e8](https://github.com/manovaspace/falak/commit/33de4e8df5242113c5556c56426fe7e51ee333ff))
* **web:** keep ExpenseWizard and ExpenseWizardFieldsStep under 400 lines ([2a84119](https://github.com/manovaspace/falak/commit/2a841192f7c56f17856fc97c8930d70e107aa46b))
* **web:** move query invalidation out of ExpenseDetailView ([afd1674](https://github.com/manovaspace/falak/commit/afd1674faf22ae81294ead420a7fd475eb83ac69))
* **web:** remove dead expense row code and duplicate copy ([#1279](https://github.com/manovaspace/falak/issues/1279)) ([a254ae0](https://github.com/manovaspace/falak/commit/a254ae0ec9646e4d5daabf57470fa2ee14cbe3ba))
* **web:** retire .falak-skeleton, [&&gt;button]:flex-1, and TableCell/LoginPage look overrides ([#1285](https://github.com/manovaspace/falak/issues/1285)) ([96a4fca](https://github.com/manovaspace/falak/commit/96a4fca47d70a5e4915356ff2ef732f3b2f52450))
* **web:** retire catalog detail and form global CSS classes ([#1252](https://github.com/manovaspace/falak/issues/1252)) ([1446f57](https://github.com/manovaspace/falak/commit/1446f572bbdaade0e39fad9b1fb10a4d2cc46511))
* **web:** retire chart global CSS classes ([#1250](https://github.com/manovaspace/falak/issues/1250)) ([de4038b](https://github.com/manovaspace/falak/commit/de4038bea71c8e8aa56b667deb5097bab5597df0))
* **web:** retire inventory and profile global CSS classes ([#1253](https://github.com/manovaspace/falak/issues/1253)) ([7b3997c](https://github.com/manovaspace/falak/commit/7b3997c5c9663c455400a552c76f730ca1a4b523))
* **web:** retire remaining global CSS classes and update plan 004 ([#1256](https://github.com/manovaspace/falak/issues/1256)) ([51a1246](https://github.com/manovaspace/falak/commit/51a1246fe75504abc16edcb98a0e277e51d519d9))
* **web:** retire wizard global CSS classes ([#1251](https://github.com/manovaspace/falak/issues/1251)) ([597ce0e](https://github.com/manovaspace/falak/commit/597ce0e292fc353190231bbe4f5c26e35b3d629b))

## [0.50.0](https://github.com/manovaspace/falak/compare/v0.49.0...v0.50.0) (2026-12-10)


### Features

* **assets:** add M5 assets web UI (/assets, /assets/[id], /assets/counts) ([#1244](https://github.com/manovaspace/falak/issues/1244)) ([f333ca6](https://github.com/manovaspace/falak/commit/f333ca61392b9a25db133e60bc7b4a511e19a725)), closes [#457](https://github.com/manovaspace/falak/issues/457)
* **cheques:** add front_photo, back_photo, and sayad_screenshot attachment kinds ([#1238](https://github.com/manovaspace/falak/issues/1238)) ([e6df03b](https://github.com/manovaspace/falak/commit/e6df03bae5a76dfd62b7e786e8fbaeaf6f3543b0)), closes [#1231](https://github.com/manovaspace/falak/issues/1231)
* **cheques:** add sort, search, and multi-status filter on GET /api/v1/cheques ([#1240](https://github.com/manovaspace/falak/issues/1240)) ([0444c8b](https://github.com/manovaspace/falak/commit/0444c8bc44dee8591a804ed51d4f81d52ae46aa9)), closes [#1232](https://github.com/manovaspace/falak/issues/1232)
* **cheques:** link or create supplier payment on cheque transfer ([#1241](https://github.com/manovaspace/falak/issues/1241)) ([082727c](https://github.com/manovaspace/falak/commit/082727c33d25f537630327970d5512f9666ceef6)), closes [#1230](https://github.com/manovaspace/falak/issues/1230)
* **discrepancies:** add supplier unit conversion table and missing_conversion check ([e8d9457](https://github.com/manovaspace/falak/commit/e8d9457d8b451acce23c570e6a8beca47d7659b9))
* **discrepancies:** add supplier unit conversion table and missing_conversion check ([714becb](https://github.com/manovaspace/falak/commit/714becbb99c9f444717beccebf80ee8c672b468f)), closes [#675](https://github.com/manovaspace/falak/issues/675)
* **finance:** add bank statement import UI (/finance/imports) ([326ca55](https://github.com/manovaspace/falak/commit/326ca550179c84850e26421bd69650cca22ce632))
* **finance:** add bank statement import UI (/finance/imports) ([070c9db](https://github.com/manovaspace/falak/commit/070c9db897383a377f778c284651edf89b60fec9)), closes [#461](https://github.com/manovaspace/falak/issues/461)
* **finance:** add purchases linking UI for bill-first and receive-first flows ([#1243](https://github.com/manovaspace/falak/issues/1243)) ([dd07040](https://github.com/manovaspace/falak/commit/dd07040b18d955794194293aaca92f9c870ff3cc)), closes [#459](https://github.com/manovaspace/falak/issues/459)
* **guarantees:** post money movement on guarantee enforce ([#1239](https://github.com/manovaspace/falak/issues/1239)) ([aa1f4a0](https://github.com/manovaspace/falak/commit/aa1f4a02801e9f7eb19afeb66ab0dfde550be72e)), closes [#1233](https://github.com/manovaspace/falak/issues/1233)
* **imports:** add bank statement CSV/TSV adapter and flow spec ([5cfa049](https://github.com/manovaspace/falak/commit/5cfa049af4712f78b2da44ed881f24a89bb19687))
* **imports:** add bank statement CSV/TSV adapter and flow spec ([ef569b4](https://github.com/manovaspace/falak/commit/ef569b4260dd4785f1cbe3cda86da8435f725a65)), closes [#461](https://github.com/manovaspace/falak/issues/461)
* **inventory:** add supplier unit conversion table UI on item detail ([fdab2c3](https://github.com/manovaspace/falak/commit/fdab2c37eed922f9660bea6728cc02c1366b6de5))
* **inventory:** add supplier unit conversion table UI on item detail ([603aca2](https://github.com/manovaspace/falak/commit/603aca2437cb194ba360550a909315a3b85b1e1c)), closes [#675](https://github.com/manovaspace/falak/issues/675)
* **ledger:** add staff/ops report-source writer endpoint ([62ee3f8](https://github.com/manovaspace/falak/commit/62ee3f89fd38635ccb9461221445840ec3ad12fb))
* **ledger:** add staff/ops report-source writer endpoint ([239f4da](https://github.com/manovaspace/falak/commit/239f4daea3bad5970849e4a5a3beac01f88c34d0)), closes [#460](https://github.com/manovaspace/falak/issues/460)
* **web:** adopt capability field schema in finance forms ([948c436](https://github.com/manovaspace/falak/commit/948c436a2ffa21dfc2a63a24ae944bcb1c224ed5))
* **web:** adopt capability field schema in finance forms ([937dad2](https://github.com/manovaspace/falak/commit/937dad20be0c9150f08166b5b691f30b03dcaedd)), closes [#1160](https://github.com/manovaspace/falak/issues/1160)


### Bug Fixes

* **web:** fix viewport, sheet scroll, sticky navbar, RTL, and tablet responsiveness ([0ad7ba7](https://github.com/manovaspace/falak/commit/0ad7ba7af091607d2e138e8579c3b6da71c8efb2))
* **web:** fix viewport, sheet scroll, sticky navbar, RTL, and tablet responsiveness ([8838bb9](https://github.com/manovaspace/falak/commit/8838bb9752bd2945a741e64167e72f6b33463d43))
* **web:** keep searchable picker sheet sized above mobile keyboard ([fd685a4](https://github.com/manovaspace/falak/commit/fd685a416f4ccc1e0f4f7d354c8c0c777bed398d))
* **web:** keep searchable picker sheet sized above mobile keyboard ([449ad20](https://github.com/manovaspace/falak/commit/449ad2072e73aa09a2c5ac31579fadee0af81b1b)), closes [#1201](https://github.com/manovaspace/falak/issues/1201)
* **web:** remove nested scroll containers in ExpenseDetailDialog ([#1242](https://github.com/manovaspace/falak/issues/1242)) ([49b0500](https://github.com/manovaspace/falak/commit/49b0500208bade35491bf013e1b553fd3bae5ed5))

## [0.49.0](https://github.com/manovaspace/falak/compare/v0.48.0...v0.49.0) (2026-12-08)


### Features

* **ledger:** post advance settlements and cleared cheque payments ([#1222](https://github.com/manovaspace/falak/issues/1222)) ([513a2d8](https://github.com/manovaspace/falak/commit/513a2d811782a198b56be0bab7ad74a5c157c1b9))
* **ui:** advances on the employee page and settlement ([#1221](https://github.com/manovaspace/falak/issues/1221)) ([16ce967](https://github.com/manovaspace/falak/commit/16ce9678b693b18ffa748949206ea87d56031a04))
* **ui:** cheque calendar and reminders ([#1215](https://github.com/manovaspace/falak/issues/1215)) ([c876919](https://github.com/manovaspace/falak/commit/c876919b81cf5e15c4e405beb855ce280556ecab)), closes [#1170](https://github.com/manovaspace/falak/issues/1170)
* **ui:** employee party link, account and hours blocks ([#1216](https://github.com/manovaspace/falak/issues/1216)) ([7776fc1](https://github.com/manovaspace/falak/commit/7776fc1c930cfd5999b1df62be1beb93250a1a0e)), closes [#1179](https://github.com/manovaspace/falak/issues/1179)
* **ui:** server payslips list, detail and pay flow ([#1218](https://github.com/manovaspace/falak/issues/1218)) ([12f1118](https://github.com/manovaspace/falak/commit/12f11187f1a0dfbd94e12875e7e3ad57f69ac241)), closes [#1180](https://github.com/manovaspace/falak/issues/1180)
* **ui:** tips payout ([#1220](https://github.com/manovaspace/falak/issues/1220)) ([e313b33](https://github.com/manovaspace/falak/commit/e313b3374d3c4e2eaef4c4b02d29ce1e99b4ce19)), closes [#1183](https://github.com/manovaspace/falak/issues/1183)
* **ui:** work logs, record and rate sheets ([#1219](https://github.com/manovaspace/falak/issues/1219)) ([6869ffe](https://github.com/manovaspace/falak/commit/6869ffe5ff45617328bceb814bebd00040f19936)), closes [#1181](https://github.com/manovaspace/falak/issues/1181)

## [0.48.0](https://github.com/manovaspace/falak/compare/v0.47.1...v0.48.0) (2026-12-08)


### Features

* **api:** cheque allowed_actions, owner reverse bounce, and cheque_id on expense payments ([#1194](https://github.com/manovaspace/falak/issues/1194)) ([f284f97](https://github.com/manovaspace/falak/commit/f284f9720d3638045f94250f6e9910e763e5c06c)), closes [#1165](https://github.com/manovaspace/falak/issues/1165)
* **api:** employee party link on the people state and advance settlement on the payslip read ([#1195](https://github.com/manovaspace/falak/issues/1195)) ([fb3708d](https://github.com/manovaspace/falak/commit/fb3708dc19d9af31f29cb9437829ae5cf54e989b)), closes [#1175](https://github.com/manovaspace/falak/issues/1175)
* **api:** engagement rate read, work log void, and engagement type filter ([#1199](https://github.com/manovaspace/falak/issues/1199)) ([8e98cdc](https://github.com/manovaspace/falak/commit/8e98cdcbc7ea43c1daaf82ff8c28555f715cfa78))
* **api:** one refusal code per work log, rate, advance and settlement refusal ([#1202](https://github.com/manovaspace/falak/issues/1202)) ([15eb7d9](https://github.com/manovaspace/falak/commit/15eb7d99a277bed6403d7442cd448c7dd0e4804d))
* **api:** whole-Toman rule for tip payouts ([#1205](https://github.com/manovaspace/falak/issues/1205)) ([e82cafa](https://github.com/manovaspace/falak/commit/e82cafac776b1c886cd9e109f4e8eaf8faca3159))
* **console,api:** complete staff console polish, tenant lifecycle, plans CRUD, and usage ([#1073](https://github.com/manovaspace/falak/issues/1073)) ([e37a616](https://github.com/manovaspace/falak/commit/e37a616411ef5a11b772280897cbd89fb8a0fe55))
* **iam:** add scoped_permissions to session and scope dashboard reads ([#1132](https://github.com/manovaspace/falak/issues/1132)) ([ab2b045](https://github.com/manovaspace/falak/commit/ab2b045c461b2f3314840f741408571fb787999e))
* **iam:** resolve or dismiss member access requests ([#1157](https://github.com/manovaspace/falak/issues/1157)) ([d8730fb](https://github.com/manovaspace/falak/commit/d8730fb0b6fc23926538729e3175436a34665b00)), closes [#1123](https://github.com/manovaspace/falak/issues/1123)
* **identity:** org-wide default amount limit with per-assignment override ([#1152](https://github.com/manovaspace/falak/issues/1152)) ([460e3d1](https://github.com/manovaspace/falak/commit/460e3d14039586ee4366d03559f0740839afc777)), closes [#1102](https://github.com/manovaspace/falak/issues/1102)
* **parties:** name-only party lookup for accountants and cashiers ([#1149](https://github.com/manovaspace/falak/issues/1149)) ([23a9e60](https://github.com/manovaspace/falak/commit/23a9e60504d5aed1ee02af222871d767b9b5f9fc)), closes [#1106](https://github.com/manovaspace/falak/issues/1106)
* **reports:** allow reports.read on reference units; cash report stays currency-only ([#1158](https://github.com/manovaspace/falak/issues/1158)) ([a4cb06a](https://github.com/manovaspace/falak/commit/a4cb06ad259859d28963a3168d077764782cdd8a)), closes [#1124](https://github.com/manovaspace/falak/issues/1124)
* **ui:** access review page ([#1209](https://github.com/manovaspace/falak/issues/1209)) ([2af62fa](https://github.com/manovaspace/falak/commit/2af62fad88fe3b38022252ca5c8f90316523ecc1)), closes [#1172](https://github.com/manovaspace/falak/issues/1172)
* **ui:** cheque books register and detail sheet ([#1213](https://github.com/manovaspace/falak/issues/1213)) ([f1faefb](https://github.com/manovaspace/falak/commit/f1faefba7d4b407cac4ce8e846e9133d4ab67185)), closes [#1167](https://github.com/manovaspace/falak/issues/1167)
* **ui:** cheque payments and transitions ([#1212](https://github.com/manovaspace/falak/issues/1212)) ([0cd052e](https://github.com/manovaspace/falak/commit/0cd052eb5d319b9b2df496a7ca7e02d98a96de90)), closes [#1168](https://github.com/manovaspace/falak/issues/1168)
* **ui:** cheques register ([#1198](https://github.com/manovaspace/falak/issues/1198)) ([abea2be](https://github.com/manovaspace/falak/commit/abea2be26a2b42325059aa825770882c95a4b54f))
* **ui:** discrepancies inbox and detail ([#1193](https://github.com/manovaspace/falak/issues/1193)) ([1eddd36](https://github.com/manovaspace/falak/commit/1eddd3664352032550222f1ec50f1bf09ca88771)), closes [#573](https://github.com/manovaspace/falak/issues/573)
* **ui:** finance reports (P&L, Cash, Totals) ([#1208](https://github.com/manovaspace/falak/issues/1208)) ([a0c92fa](https://github.com/manovaspace/falak/commit/a0c92fa9c6853d20a42ce99e8284f491fd3d3199)), closes [#1171](https://github.com/manovaspace/falak/issues/1171)
* **ui:** guarantee cheques ([#1214](https://github.com/manovaspace/falak/issues/1214)) ([bb60b01](https://github.com/manovaspace/falak/commit/bb60b01769d24fc2fc6fbf4b0754f8542b5f5836)), closes [#1169](https://github.com/manovaspace/falak/issues/1169)
* **ui:** money account reconciliation ([#1187](https://github.com/manovaspace/falak/issues/1187)) ([ff82154](https://github.com/manovaspace/falak/commit/ff82154d17dcbcd656d5d099476d0c22f4bbde31)), closes [#571](https://github.com/manovaspace/falak/issues/571)
* **ui:** offboarding checklist sheet ([#1210](https://github.com/manovaspace/falak/issues/1210)) ([d4a677c](https://github.com/manovaspace/falak/commit/d4a677cebf36ba4c52515915e5188753c41542fb)), closes [#1173](https://github.com/manovaspace/falak/issues/1173)
* **ui:** refusal and request access dialog ([#1211](https://github.com/manovaspace/falak/issues/1211)) ([8b8d7dc](https://github.com/manovaspace/falak/commit/8b8d7dc84dd9d2c55d2fe916da94fe5fe3199898)), closes [#1174](https://github.com/manovaspace/falak/issues/1174)
* **ui:** sales day close ([#1189](https://github.com/manovaspace/falak/issues/1189)) ([d5e4b7f](https://github.com/manovaspace/falak/commit/d5e4b7fa9d31c13ae127e8885ff364260e63b0b6)), closes [#572](https://github.com/manovaspace/falak/issues/572)
* **ui:** unified shell notification bell ([#1197](https://github.com/manovaspace/falak/issues/1197)) ([6cbd651](https://github.com/manovaspace/falak/commit/6cbd651073637effdd56ce9bd0d73f0ed5f56580))
* **ui:** workspace needs-attention strip ([#1196](https://github.com/manovaspace/falak/issues/1196)) ([9809a36](https://github.com/manovaspace/falak/commit/9809a3678bb61e62a18085bd7f57649879995ae1)), closes [#574](https://github.com/manovaspace/falak/issues/574)
* **web:** page and form builder from the capability manifest ([#1159](https://github.com/manovaspace/falak/issues/1159)) ([a0ce5af](https://github.com/manovaspace/falak/commit/a0ce5afbe5f2d56efc0a88a52db6b2a174795922)), closes [#538](https://github.com/manovaspace/falak/issues/538)


### Bug Fixes

* **api:** align OpenAPI EntityRefSummary with refs.Summary wire shape ([#1204](https://github.com/manovaspace/falak/issues/1204)) ([427305f](https://github.com/manovaspace/falak/commit/427305f183cc0f3fa49c2629bb8690a2e5825fa6))
* **api:** fail closed in allowed_actions when no permission checker is present ([#1141](https://github.com/manovaspace/falak/issues/1141)) ([c8f9827](https://github.com/manovaspace/falak/commit/c8f9827a84abd85c5db8c3d58c7f25aab8276d7f)), closes [#1100](https://github.com/manovaspace/falak/issues/1100)
* **api:** hide payroll rows from every finance list without people.payroll.read ([#1203](https://github.com/manovaspace/falak/issues/1203)) ([7657957](https://github.com/manovaspace/falak/commit/7657957907b11819733f140fcf019dd7f2edcb6e))
* **api:** resolve golangci-lint errors and start nats in go-integration ([#1135](https://github.com/manovaspace/falak/issues/1135)) ([a5ac10f](https://github.com/manovaspace/falak/commit/a5ac10ffacebebe241edd78b44f758406ec57c9f))
* **api:** update auth-event revoke test and movement visibility fixture ([#1136](https://github.com/manovaspace/falak/issues/1136)) ([a413675](https://github.com/manovaspace/falak/commit/a41367554562f74af46d10442c1755abf020a412))
* **ci:** pass FALAK_TEST_NATS_URL to release-tier Go integration tests ([#1138](https://github.com/manovaspace/falak/issues/1138)) ([db07f3b](https://github.com/manovaspace/falak/commit/db07f3b59e3eb41801dc014ccc67e79fd11888d2))
* **ci:** set GOFLAGS=-timeout=25m for release-tier Go integration tests ([#1137](https://github.com/manovaspace/falak/issues/1137)) ([b1a2a6e](https://github.com/manovaspace/falak/commit/b1a2a6e169eecc2579e3e92ac056132716903a63))
* **expenses:** keep the last Rial digit in payslip entry amounts ([#1155](https://github.com/manovaspace/falak/issues/1155)) ([712612c](https://github.com/manovaspace/falak/commit/712612c822ae8aef922425b509d0b68ba721867e)), closes [#1148](https://github.com/manovaspace/falak/issues/1148)
* **iam:** count owner in last-admin guard, derive fixable_by and developer role ([#1133](https://github.com/manovaspace/falak/issues/1133)) ([4c5a93f](https://github.com/manovaspace/falak/commit/4c5a93f71ea5114f4ed2c76eb88cc432364fa542))
* **iam:** enforce permissions and mask contacts on member routes ([#1128](https://github.com/manovaspace/falak/issues/1128)) ([0adda24](https://github.com/manovaspace/falak/commit/0adda246244e0f48cdcb8a556d2747353604032f))
* **iam:** retire users.staff.manage and align members/invite UI with server rules ([#1131](https://github.com/manovaspace/falak/issues/1131)) ([6ef8191](https://github.com/manovaspace/falak/commit/6ef819154bab080afa3f2c716eb7772e6b50df60))
* **identity:** developer is a Manova system role tenants cannot grant ([#1145](https://github.com/manovaspace/falak/issues/1145)) ([2de6fed](https://github.com/manovaspace/falak/commit/2de6fede1fe5125c23c6df3438d283dfcc444897)), closes [#1103](https://github.com/manovaspace/falak/issues/1103)
* **inventory:** enforce per-location movement visibility in SQL ([#1129](https://github.com/manovaspace/falak/issues/1129)) ([5053e69](https://github.com/manovaspace/falak/commit/5053e698a143006206232c5bbdd66fb51c11035a))
* **people:** mask payslip mutation responses without people.payroll.read ([#1163](https://github.com/manovaspace/falak/issues/1163)) ([cf11f98](https://github.com/manovaspace/falak/commit/cf11f987317107034e3311e12a84efd605efb942)), closes [#1162](https://github.com/manovaspace/falak/issues/1162)
* **people:** refuse fractional Toman amounts instead of skipping them ([#1147](https://github.com/manovaspace/falak/issues/1147)) ([642a16c](https://github.com/manovaspace/falak/commit/642a16c6a9bd26ab2d574fac2cce8685305e3d0c)), closes [#1105](https://github.com/manovaspace/falak/issues/1105)
* **sales:** persist the tip-box discrepancy id on the day close ([#1144](https://github.com/manovaspace/falak/issues/1144)) ([d869267](https://github.com/manovaspace/falak/commit/d869267f61d52bf0f2bf384309d4dfc6fe7f85d0)), closes [#1101](https://github.com/manovaspace/falak/issues/1101)
* **staff:** surface and retry tenant domain registration failures ([#1146](https://github.com/manovaspace/falak/issues/1146)) ([1d99cb9](https://github.com/manovaspace/falak/commit/1d99cb92b7bb444536d7a12f74b2e373a01dc22e)), closes [#1104](https://github.com/manovaspace/falak/issues/1104)
* **web:** add accessible name to EmployeeAccountField Combobox ([#1206](https://github.com/manovaspace/falak/issues/1206)) ([435be7d](https://github.com/manovaspace/falak/commit/435be7d05dc368cf83c647ffd1b3ce85b282a928))
* **web:** focus the selected sort option when the sort sheet opens ([#1139](https://github.com/manovaspace/falak/issues/1139)) ([dae5ed4](https://github.com/manovaspace/falak/commit/dae5ed41a1c8fb0f367f612d570346782a5d7fc4)), closes [#980](https://github.com/manovaspace/falak/issues/980)
* **web:** keep loading status outside hidden skeleton row lists ([#1140](https://github.com/manovaspace/falak/issues/1140)) ([fc4f643](https://github.com/manovaspace/falak/commit/fc4f643f0105fe91857a5769b2c49ca7c234015e)), closes [#1064](https://github.com/manovaspace/falak/issues/1064)
* **web:** keep pressable text-only row actions at full row height ([#1143](https://github.com/manovaspace/falak/issues/1143)) ([832c91b](https://github.com/manovaspace/falak/commit/832c91b3bddb08d88c49608ce7fa6bc7b6cabdff)), closes [#1089](https://github.com/manovaspace/falak/issues/1089)
* **web:** label scrollable Sheet body region for keyboard users ([#1207](https://github.com/manovaspace/falak/issues/1207)) ([234540a](https://github.com/manovaspace/falak/commit/234540a630d05af1f94ddd141ca7495d388d542e)), closes [#1188](https://github.com/manovaspace/falak/issues/1188)
* **web:** replace role gates with permission checks ([#1130](https://github.com/manovaspace/falak/issues/1130)) ([3109cc7](https://github.com/manovaspace/falak/commit/3109cc7f5de3c204a2bee7380a26f654358c0171))
* **web:** resolve remaining frontend audit findings ([#210](https://github.com/manovaspace/falak/issues/210)) ([#1118](https://github.com/manovaspace/falak/issues/1118)) ([3087965](https://github.com/manovaspace/falak/commit/30879650ae5b918b1dc5d4182675585690397a7d))


### Code Refactoring

* **web:** trim ProfilePage.tsx look overrides from 7 to 4 ([#1126](https://github.com/manovaspace/falak/issues/1126)) ([d8ef071](https://github.com/manovaspace/falak/commit/d8ef0715aa7828480571319a12566d772ca5133d))

## [0.47.1](https://github.com/manovaspace/falak/compare/v0.47.0...v0.47.1) (2026-12-07)


### Bug Fixes

* **api:** register tenant hosts on Vercel for HTTP-01 TLS ([#1074](https://github.com/manovaspace/falak/issues/1074)) ([56f943f](https://github.com/manovaspace/falak/commit/56f943f2d4b7461e33d28ab55f747bf09fdc6184))
* **web:** use size="touch" on Auth password toggle and ServerUnavailable retry ([#1117](https://github.com/manovaspace/falak/issues/1117)) ([1d5010d](https://github.com/manovaspace/falak/commit/1d5010d9647e637aa1843ca0241f8aef9e7d34bd))
* **web:** use size="touch" on InlineLoadError retry button ([#1096](https://github.com/manovaspace/falak/issues/1096)) ([aaca4af](https://github.com/manovaspace/falak/commit/aaca4afd99d1aa147fc8daef355d64c17a307d16))


### Code Refactoring

* **console:** share i18n provider and token generation ([#1078](https://github.com/manovaspace/falak/issues/1078)) ([ad9b28e](https://github.com/manovaspace/falak/commit/ad9b28e867ef5c43cf361aa8622d4126ac39cc09))
* **console:** split UserDetail and TenantDetailView ([#1048](https://github.com/manovaspace/falak/issues/1048)) ([#1049](https://github.com/manovaspace/falak/issues/1049)) ([129efd6](https://github.com/manovaspace/falak/commit/129efd6ab71c4476fe0bee6b143f0696b96bb7c6))
* **web:** move AdjustWizard onto react-hook-form and zod ([#995](https://github.com/manovaspace/falak/issues/995)) ([0289f2f](https://github.com/manovaspace/falak/commit/0289f2ff7e4239bde35e25f1d4f9032a36719ad3))
* **web:** move ExpenseWizard onto react-hook-form and zod ([#986](https://github.com/manovaspace/falak/issues/986)) ([4a38a2f](https://github.com/manovaspace/falak/commit/4a38a2ffdea1d62427cf156551b32c11c5f97f21))
* **web:** move MovementWizard onto react-hook-form and zod ([#994](https://github.com/manovaspace/falak/issues/994)) ([ad62192](https://github.com/manovaspace/falak/commit/ad62192ea6be912a723c7285405dd37055b0c066))
* **web:** move the invite forms onto react-hook-form and zod ([#984](https://github.com/manovaspace/falak/issues/984)) ([ac91c1f](https://github.com/manovaspace/falak/commit/ac91c1f958858aedbdbdf6c925a173a76738bc62))
* **web:** move the login form onto react-hook-form and zod ([#985](https://github.com/manovaspace/falak/issues/985)) ([608b20f](https://github.com/manovaspace/falak/commit/608b20f351f014c302efdaa161b134f2c08c59e6))
* **web:** reduce look overrides in Dialog.tsx ([#1098](https://github.com/manovaspace/falak/issues/1098)) ([e1f720e](https://github.com/manovaspace/falak/commit/e1f720e57e1f0a3496620d5c7abeb26ccbbf6ba7))
* **web:** reduce look overrides in ExpenseLightbox.tsx ([#1088](https://github.com/manovaspace/falak/issues/1088)) ([073de47](https://github.com/manovaspace/falak/commit/073de4742d5ce187df0b52497c1b8d265bd784d6))
* **web:** reduce look overrides in ExpenseRevisionView.tsx ([#1061](https://github.com/manovaspace/falak/issues/1061)) ([951730e](https://github.com/manovaspace/falak/commit/951730e54edfb40d31a5d3c6d648493c42cc7918))
* **web:** reduce look overrides in ExpenseRowsSkeleton.tsx ([#1063](https://github.com/manovaspace/falak/issues/1063)) ([75a3834](https://github.com/manovaspace/falak/commit/75a3834abebc80911d159bcc47217f826dc34c59))
* **web:** reduce look overrides in InvitePage.tsx ([#1075](https://github.com/manovaspace/falak/issues/1075)) ([10d49cf](https://github.com/manovaspace/falak/commit/10d49cfa63c0963fd8d7c4480d4a967850066d3a))
* **web:** reduce look overrides in list-results.tsx ([#1076](https://github.com/manovaspace/falak/issues/1076)) ([0f22105](https://github.com/manovaspace/falak/commit/0f22105e7171bb7c04b7db3433a85c0510764404))
* **web:** reduce look overrides in PendingInvites.tsx ([#1062](https://github.com/manovaspace/falak/issues/1062)) ([3043eae](https://github.com/manovaspace/falak/commit/3043eaecdc214f811de0fe5e21bcb282f9c478bc))
* **web:** reduce look overrides in WizardComponents.tsx ([#1087](https://github.com/manovaspace/falak/issues/1087)) ([f654e6a](https://github.com/manovaspace/falak/commit/f654e6a7219972543db93f09d8e8959b69e14764))
* **web:** remove kit look overrides in AccountAccessSheet.tsx ([#1034](https://github.com/manovaspace/falak/issues/1034)) ([#1041](https://github.com/manovaspace/falak/issues/1041)) ([8d1197c](https://github.com/manovaspace/falak/commit/8d1197c0a417d77182d8eba1a2b8bae0f83b233f))
* **web:** remove kit look overrides in AccountActions.tsx ([#1035](https://github.com/manovaspace/falak/issues/1035)) ([#1042](https://github.com/manovaspace/falak/issues/1042)) ([8f3c874](https://github.com/manovaspace/falak/commit/8f3c874101e3591f097ae640e2b3951b965bfcc3))
* **web:** remove kit look overrides in AppDrawer.tsx ([#1045](https://github.com/manovaspace/falak/issues/1045)) ([#1052](https://github.com/manovaspace/falak/issues/1052)) ([377b895](https://github.com/manovaspace/falak/commit/377b895bd609e2e53cd7bb9c20118a2b9277327d))
* **web:** remove kit look overrides in CatalogItemFields.tsx ([#1022](https://github.com/manovaspace/falak/issues/1022)) ([#1029](https://github.com/manovaspace/falak/issues/1029)) ([4d8039c](https://github.com/manovaspace/falak/commit/4d8039cb7545b27bb922fe252071e9032af04eb6))
* **web:** remove kit look overrides in DetailsStep.tsx ([#1047](https://github.com/manovaspace/falak/issues/1047)) ([#1050](https://github.com/manovaspace/falak/issues/1050)) ([e0e14f9](https://github.com/manovaspace/falak/commit/e0e14f91e56528f3a51550ee4a57bc9fc4e239c8))
* **web:** remove kit look overrides in ExpenseEditView.tsx ([#1033](https://github.com/manovaspace/falak/issues/1033)) ([#1038](https://github.com/manovaspace/falak/issues/1038)) ([35b8a8c](https://github.com/manovaspace/falak/commit/35b8a8c08922795727bfb571da4cc3bf292222db))
* **web:** remove kit look overrides in ExpenseHistoryView.tsx ([#1046](https://github.com/manovaspace/falak/issues/1046)) ([#1053](https://github.com/manovaspace/falak/issues/1053)) ([4428937](https://github.com/manovaspace/falak/commit/442893706c2f09ec82deda007ba3a28566e78901))
* **web:** remove kit look overrides in ExpensePaymentsTimeline.tsx ([#1023](https://github.com/manovaspace/falak/issues/1023)) ([#1030](https://github.com/manovaspace/falak/issues/1030)) ([fa76b2e](https://github.com/manovaspace/falak/commit/fa76b2e8498062356e5cb165673625082d75a60f))
* **web:** remove kit look overrides in MemberListItems.tsx ([#1024](https://github.com/manovaspace/falak/issues/1024)) ([#1027](https://github.com/manovaspace/falak/issues/1027)) ([ce94620](https://github.com/manovaspace/falak/commit/ce9462093ec7b05497df90daf71b5047559e8c42))
* **web:** remove look overrides in ActivityPage ([#981](https://github.com/manovaspace/falak/issues/981)) ([0726a4f](https://github.com/manovaspace/falak/commit/0726a4f00b5602b03fc67993261fcf872c705214))
* **web:** remove look overrides in AppShell ([#1017](https://github.com/manovaspace/falak/issues/1017)) ([a3038c8](https://github.com/manovaspace/falak/commit/a3038c82a1b467b8e7fe392c90f3f6b91c12a1ca))
* **web:** remove look overrides in AuditPage ([#1004](https://github.com/manovaspace/falak/issues/1004)) ([54fea73](https://github.com/manovaspace/falak/commit/54fea73c0a22263d361a494deb9dc534e8b7a495))
* **web:** remove look overrides in ItemList ([#1007](https://github.com/manovaspace/falak/issues/1007)) ([1debeab](https://github.com/manovaspace/falak/commit/1debeabdb29e9a8da8db733f0a1f5c0818e0aca7))
* **web:** remove look overrides in ListToolbar ([#1018](https://github.com/manovaspace/falak/issues/1018)) ([16d9b09](https://github.com/manovaspace/falak/commit/16d9b09a78b8e29735c0b1c79e676abe7b896b3c))
* **web:** remove look overrides in LocationList ([#1016](https://github.com/manovaspace/falak/issues/1016)) ([a0ffab6](https://github.com/manovaspace/falak/commit/a0ffab69e5d01108e4ded9f3a8ff91bfb31d9df6))
* **web:** remove look overrides in RolesPage ([#1005](https://github.com/manovaspace/falak/issues/1005)) ([cd9a5f0](https://github.com/manovaspace/falak/commit/cd9a5f0b07752a402cc012cecc67655e9b1d61b9))
* **web:** remove look overrides in Skeletons ([#993](https://github.com/manovaspace/falak/issues/993)) ([15cd160](https://github.com/manovaspace/falak/commit/15cd1609396534ed6d28e64d1f93a1a747175ba5))
* **web:** retire .page, .page-back, and .page-title CSS family ([#1119](https://github.com/manovaspace/falak/issues/1119)) ([51d93af](https://github.com/manovaspace/falak/commit/51d93affcb52422409f563f1e8ba637840a04100))
* **web:** retire item-avatar--* CSS family ([#1086](https://github.com/manovaspace/falak/issues/1086)) ([84c6b55](https://github.com/manovaspace/falak/commit/84c6b55314bbbbb1c0aab877e6afd0f60354fa3a))
* **web:** retire management-list and management-row CSS family ([#1044](https://github.com/manovaspace/falak/issues/1044)) ([#1051](https://github.com/manovaspace/falak/issues/1051)) ([19a35d9](https://github.com/manovaspace/falak/commit/19a35d944605975d44ceaa6988b704ba8d94fac4))
* **web:** retire report-card CSS family ([#1021](https://github.com/manovaspace/falak/issues/1021)) ([#1028](https://github.com/manovaspace/falak/issues/1028)) ([a6abe14](https://github.com/manovaspace/falak/commit/a6abe14f645cf17d79f61ee88ea3568c1f37cd11))
* **web:** retire review-* and split-card CSS family ([#1060](https://github.com/manovaspace/falak/issues/1060)) ([b2f0ac0](https://github.com/manovaspace/falak/commit/b2f0ac0cc0f3a9eab27a08d7b305b11aac3aa8a3))
* **web:** retire section-block and section-heading CSS family ([#1032](https://github.com/manovaspace/falak/issues/1032)) ([#1037](https://github.com/manovaspace/falak/issues/1037)) ([ad9fc27](https://github.com/manovaspace/falak/commit/ad9fc274e638923a79b1c8cc1ae6c4153b39e92c))
* **web:** retire swatch and swatch-row CSS family ([#1072](https://github.com/manovaspace/falak/issues/1072)) ([3dd275b](https://github.com/manovaspace/falak/commit/3dd275b10fb480ee725458b590f92eb5ad686918))
* **web:** retire touch-target* CSS family ([#1097](https://github.com/manovaspace/falak/issues/1097)) ([d459594](https://github.com/manovaspace/falak/commit/d45959456111433f3aa1eee26ca31baf3ddf4e0f))
* **web:** trim ListToolbar.tsx look overrides from 13 to 12 ([#1121](https://github.com/manovaspace/falak/issues/1121)) ([fe613c2](https://github.com/manovaspace/falak/commit/fe613c271f2dd9ddb345b094df68fad866564ff2))
* **web:** trim Sheet.tsx look overrides from 17 to 4 ([#1120](https://github.com/manovaspace/falak/issues/1120)) ([e664e7a](https://github.com/manovaspace/falak/commit/e664e7a13ae686f6d4efc4025505c792e776b6ed))

## [0.47.0](https://github.com/manovaspace/falak/compare/v0.46.0...v0.47.0) (2026-12-06)


### Features

* **web:** enforce the API client boundary in check-arch ([#921](https://github.com/manovaspace/falak/issues/921)) ([999fd6a](https://github.com/manovaspace/falak/commit/999fd6a9fc4200051b0153c21eaf517bafc2c6d6)), closes [#919](https://github.com/manovaspace/falak/issues/919)
* **web:** shared react-hook-form and zod layer, first form migrated ([#946](https://github.com/manovaspace/falak/issues/946)) ([5634d2f](https://github.com/manovaspace/falak/commit/5634d2f3a755c29bd8d9170ba3bd91931bfe44cf)), closes [#941](https://github.com/manovaspace/falak/issues/941)


### Bug Fixes

* **scripts:** css-usage must not count build output as references ([#938](https://github.com/manovaspace/falak/issues/938)) ([edcff6d](https://github.com/manovaspace/falak/commit/edcff6d597354660241e8a1c41539ac18cebf1ef)), closes [#936](https://github.com/manovaspace/falak/issues/936)
* **web:** cap scroll-to-load at 10 pages, hide loaded count, and rename expenses to transactions ([#974](https://github.com/manovaspace/falak/issues/974)) ([0400678](https://github.com/manovaspace/falak/commit/04006781a2008f45938769b7d4501e5c1cb74c78))


### Code Refactoring

* **core:** route file downloads through the generated SDK ([#920](https://github.com/manovaspace/falak/issues/920)) ([387704f](https://github.com/manovaspace/falak/commit/387704fa1a69b7a81ac7edd5be2d7cc7433bdd2d)), closes [#918](https://github.com/manovaspace/falak/issues/918)
* enforce feature boundaries in check:arch ([#905](https://github.com/manovaspace/falak/issues/905)) ([1b7aa4d](https://github.com/manovaspace/falak/commit/1b7aa4d6e2f8d87176318c69d84f9171b8c22c14))
* move account screens into features/me ([#903](https://github.com/manovaspace/falak/issues/903)) ([147f48d](https://github.com/manovaspace/falak/commit/147f48d8276cc8c509088640948dc4c8634c19bb))
* move finance screens into features/finance ([#907](https://github.com/manovaspace/falak/issues/907)) ([9dffcbd](https://github.com/manovaspace/falak/commit/9dffcbdb498015ec4c21d79697cce1b79dccfc51))
* move inventory screens into features/inventory ([#906](https://github.com/manovaspace/falak/issues/906)) ([9b3d17b](https://github.com/manovaspace/falak/commit/9b3d17bd75ac7eddf94df8e6f93905e4ee089974))
* move inventory wizards into features/inventory ([#908](https://github.com/manovaspace/falak/issues/908)) ([6591afb](https://github.com/manovaspace/falak/commit/6591afb28e71a7bb4b008cf8e9181db994496cf6))
* move org screens into features/org ([#901](https://github.com/manovaspace/falak/issues/901)) ([3c959e6](https://github.com/manovaspace/falak/commit/3c959e62fdf4ad15798f35f1d6c4b97d85924418))
* move People screens into features/people ([#904](https://github.com/manovaspace/falak/issues/904)) ([e67cfbb](https://github.com/manovaspace/falak/commit/e67cfbbcdd38af0df88d10da5f6457db69c7bb1e))
* **web:** build every query key on one root per data area ([#910](https://github.com/manovaspace/falak/issues/910)) ([3b3243a](https://github.com/manovaspace/falak/commit/3b3243a9fb445b37b4fc176eebf76f346a736ea4))
* **web:** choose API error copy in one place ([#917](https://github.com/manovaspace/falak/issues/917)) ([68b8773](https://github.com/manovaspace/falak/commit/68b8773d6f88b435971526e5752ce864ac04d032))
* **web:** drop the falak-skeleton class from kit Skeleton usages (plan 004 wave 2.3) ([#897](https://github.com/manovaspace/falak/issues/897)) ([e4d2441](https://github.com/manovaspace/falak/commit/e4d244149df009eb6fbecaea870bf3f22cd8d75e))
* **web:** lib no longer imports from components ([#886](https://github.com/manovaspace/falak/issues/886)) ([3afe05a](https://github.com/manovaspace/falak/commit/3afe05a7fa5c2b0462c05238161511f9a2469459))
* **web:** make every route file a server component ([#948](https://github.com/manovaspace/falak/issues/948)) ([0f86e2b](https://github.com/manovaspace/falak/commit/0f86e2b7d94f98d3f5dbf98efbf8d87d60ad8301)), closes [#943](https://github.com/manovaspace/falak/issues/943)
* **web:** move CatalogEntryDialog onto react-hook-form and zod ([#964](https://github.com/manovaspace/falak/issues/964)) ([2364189](https://github.com/manovaspace/falak/commit/23641893da525d5f9dc928bb0ab4e2382b336f13))
* **web:** move cross-feature modules to src/shared (plan 004 wave 3.1) ([#899](https://github.com/manovaspace/falak/issues/899)) ([615af43](https://github.com/manovaspace/falak/commit/615af439c109872d77036260600eec5910e89453))
* **web:** move ExpenseEditView onto react-hook-form and zod ([#972](https://github.com/manovaspace/falak/issues/972)) ([2fb0786](https://github.com/manovaspace/falak/commit/2fb07867630223ab8a016f12ec6c667f99f5cb48))
* **web:** move ExpensePartyForms onto react-hook-form and zod ([#968](https://github.com/manovaspace/falak/issues/968)) ([389ce0d](https://github.com/manovaspace/falak/commit/389ce0dfc0793e8c9ca529a46debf9f972f3dd12))
* **web:** move finance data into features/finance/api and model ([#913](https://github.com/manovaspace/falak/issues/913)) ([91cc5f5](https://github.com/manovaspace/falak/commit/91cc5f510b653ba9321076bbd9ed62f9aa84e52d))
* **web:** move FinanceTipsPage payout form onto react-hook-form and zod ([#970](https://github.com/manovaspace/falak/issues/970)) ([8bea4f7](https://github.com/manovaspace/falak/commit/8bea4f75971b54825d5b9439b7e2e7c5007e087c))
* **web:** move inventory data into features/inventory/api and model ([#912](https://github.com/manovaspace/falak/issues/912)) ([ca875a1](https://github.com/manovaspace/falak/commit/ca875a12df2c5262e128df36e648135e2c990cba))
* **web:** move org data into features/org/api and model ([#911](https://github.com/manovaspace/falak/issues/911)) ([a51df62](https://github.com/manovaspace/falak/commit/a51df62e5a9457f187bfd53b76a8b2cef46b5afd))
* **web:** move role and brand forms onto react-hook-form and zod ([#960](https://github.com/manovaspace/falak/issues/960)) ([42c078b](https://github.com/manovaspace/falak/commit/42c078b6f204c91d40904b95bc632fbc3e2fb784))
* **web:** move StaffPage and EmployeeProfileSection onto react-hook-form and zod ([#966](https://github.com/manovaspace/falak/issues/966)) ([eeb701f](https://github.com/manovaspace/falak/commit/eeb701f59f703f3500c9c81a4696133f5fb2a61a))
* **web:** move the app frame into shell/ ([#915](https://github.com/manovaspace/falak/issues/915)) ([d720be1](https://github.com/manovaspace/falak/commit/d720be15e7558551790fdec336938c1b7708c465))
* **web:** move the finance forms onto react-hook-form and zod ([#957](https://github.com/manovaspace/falak/issues/957)) ([2d09e66](https://github.com/manovaspace/falak/commit/2d09e66582ebcd5d960098fc272ca4dbc6a7ca38)), closes [#947](https://github.com/manovaspace/falak/issues/947)
* **web:** move the store hook into the inventory feature ([#909](https://github.com/manovaspace/falak/issues/909)) ([22ec592](https://github.com/manovaspace/falak/commit/22ec592ff083d58a6594c0423933f91cae215995))
* **web:** read server state only through feature hooks ([#914](https://github.com/manovaspace/falak/issues/914)) ([977d7dd](https://github.com/manovaspace/falak/commit/977d7ddeb20b76f16f3322aec072f9269248381b))
* **web:** remove the look overrides on the privacy page ([#958](https://github.com/manovaspace/falak/issues/958)) ([29832ae](https://github.com/manovaspace/falak/commit/29832ae45e2935d8b03b113a704ec3d6d57931f7)), closes [#954](https://github.com/manovaspace/falak/issues/954)
* **web:** split auth-client, LoginPage, members and expense-edit ([#944](https://github.com/manovaspace/falak/issues/944)) ([8bae44c](https://github.com/manovaspace/falak/commit/8bae44c6a84b66081499b4f3e90558a5609fff17)), closes [#939](https://github.com/manovaspace/falak/issues/939)
* **web:** split ExpenseWizard into hooks and step components ([#930](https://github.com/manovaspace/falak/issues/930)) ([0c58e23](https://github.com/manovaspace/falak/commit/0c58e23593807344e41d653acac1282ad144586c)), closes [#923](https://github.com/manovaspace/falak/issues/923)
* **web:** split InvitePage into steps and pure helpers ([#928](https://github.com/manovaspace/falak/issues/928)) ([9c78819](https://github.com/manovaspace/falak/commit/9c78819ceded852ef66e878ff1454b1bfad64ed0)), closes [#924](https://github.com/manovaspace/falak/issues/924)
* **web:** split RolesPage into editor, delete sheet and page ([#926](https://github.com/manovaspace/falak/issues/926)) ([d177895](https://github.com/manovaspace/falak/commit/d1778953a8a6d57d5c66f0dffb6e1345c58a2954)), closes [#925](https://github.com/manovaspace/falak/issues/925)
* **web:** split the copy catalog by area ([#952](https://github.com/manovaspace/falak/issues/952)) ([54b68b6](https://github.com/manovaspace/falak/commit/54b68b65dd33899a842ea477d91ed5b7c883bdc3))
* **web:** split the large finance sheets ([#935](https://github.com/manovaspace/falak/issues/935)) ([e8bd675](https://github.com/manovaspace/falak/commit/e8bd675aed7e2eb4bbc536ee6551cf30913b061d)), closes [#931](https://github.com/manovaspace/falak/issues/931)
* **web:** split the large inventory screens ([#932](https://github.com/manovaspace/falak/issues/932)) ([ecf286f](https://github.com/manovaspace/falak/commit/ecf286fae7568b9337951eecc4a4afe64f95e373)), closes [#927](https://github.com/manovaspace/falak/issues/927)
* **web:** split the large org, me and people screens ([#940](https://github.com/manovaspace/falak/issues/940)) ([343c972](https://github.com/manovaspace/falak/commit/343c97285bbc07b1315e62b6c54a6afe79dd3846)), closes [#933](https://github.com/manovaspace/falak/issues/933)
* **web:** split the remaining expense views and ActivityFilters ([#942](https://github.com/manovaspace/falak/issues/942)) ([91d39e5](https://github.com/manovaspace/falak/commit/91d39e5fe0dbfe0b3483b5f9fab825bef4fbc6bf)), closes [#937](https://github.com/manovaspace/falak/issues/937)
* **web:** ToneIcon replaces the tone and icon tile classes ([#953](https://github.com/manovaspace/falak/issues/953)) ([43e5e48](https://github.com/manovaspace/falak/commit/43e5e48642b7ca7145466237ad126efa108811d2)), closes [#951](https://github.com/manovaspace/falak/issues/951)
* **web:** use kit token names instead of product aliases (plan 004 wave 1.4) ([#898](https://github.com/manovaspace/falak/issues/898)) ([7dbb392](https://github.com/manovaspace/falak/commit/7dbb39248e891461356889b1c357cd462103bab9))

## [0.46.0](https://github.com/manovaspace/falak/compare/v0.45.0...v0.46.0) (2026-12-05)


### Features

* **assets:** asset counts with discrepancies ([8c91a95](https://github.com/manovaspace/falak/commit/8c91a95cf7bf878266e45120e03889730d66036f))
* **assets:** asset counts with discrepancies ([23525dd](https://github.com/manovaspace/falak/commit/23525ddd2ba0fb744c2faf1d1491978510b82cee))
* **assets:** assets module with classes, assets, statuses, moves and history ([98d02b7](https://github.com/manovaspace/falak/commit/98d02b7f7f102126fac66adcd96a3bbe590abbb2))
* **assets:** assets module with classes, assets, statuses, moves and history ([531ac83](https://github.com/manovaspace/falak/commit/531ac8316e300b99880929f39b37e13475f22876))
* **assets:** draft assets from bill lines, repairs, improvements and disposal proposal ([c561963](https://github.com/manovaspace/falak/commit/c5619637cb4f17788ab348df0ce8b29639fb4145))
* **assets:** draft assets from bill lines, repairs, improvements and disposal proposal ([f346bcf](https://github.com/manovaspace/falak/commit/f346bcfba1da9d420d78ca185e79212bd9dfff70))
* **assets:** QR tag payloads and scan lookup ([#842](https://github.com/manovaspace/falak/issues/842)) ([acb313d](https://github.com/manovaspace/falak/commit/acb313d8f5e2f1f5577a1235f75975226ba7fe8f)), closes [#837](https://github.com/manovaspace/falak/issues/837)
* **finance:** cheque calendar and reminders API (M4 slice 6) ([#615](https://github.com/manovaspace/falak/issues/615)) ([93d446e](https://github.com/manovaspace/falak/commit/93d446e4ab626636e61d9025ba71a5299cef0a68))
* **finance:** minimal periods and tip payouts pages ([#852](https://github.com/manovaspace/falak/issues/852)) ([9e209ce](https://github.com/manovaspace/falak/commit/9e209ced4ce287c713197299258b75a5e6f22dad))
* **iam:** add inventory.receive permission ([#672](https://github.com/manovaspace/falak/issues/672)) ([8865e8e](https://github.com/manovaspace/falak/commit/8865e8e73595292f7d360773b8d209fbe9da2885)), closes [#636](https://github.com/manovaspace/falak/issues/636)
* **imports:** import batches, staged lines and external-id idempotency ([#839](https://github.com/manovaspace/falak/issues/839)) ([f30673f](https://github.com/manovaspace/falak/commit/f30673faf1ace1ae3049f0d737e9409401c190ff)), closes [#832](https://github.com/manovaspace/falak/issues/832)
* **inventory:** show receive batch summary to discrepancy and finance readers ([#688](https://github.com/manovaspace/falak/issues/688)) ([48b0d9e](https://github.com/manovaspace/falak/commit/48b0d9e123c68bc0110c0541ee9461207ed8a12d))
* **ledger:** chart of accounts and pure postings ([#845](https://github.com/manovaspace/falak/issues/845)) ([1086402](https://github.com/manovaspace/falak/commit/10864023a513abb20559c5482cbd199eb9186a06)), closes [#833](https://github.com/manovaspace/falak/issues/833)
* **ledger:** Jalali fiscal periods and locks ([#849](https://github.com/manovaspace/falak/issues/849)) ([cdf0fb8](https://github.com/manovaspace/falak/commit/cdf0fb88d0997318268294e055c7615120dc3f12)), closes [#835](https://github.com/manovaspace/falak/issues/835)
* **ledger:** journal tables, write path and idempotent backfill ([#847](https://github.com/manovaspace/falak/issues/847)) ([c37d069](https://github.com/manovaspace/falak/commit/c37d06944bd5e802e2c5b9e6af4a9b3f13c51f0a)), closes [#834](https://github.com/manovaspace/falak/issues/834)
* **ledger:** post bill payable, re-post on received shortfall, restore green backend suite ([#854](https://github.com/manovaspace/falak/issues/854)) ([78ca499](https://github.com/manovaspace/falak/commit/78ca499bf7b6a992a24dc99c646bc3da4bb2e4be))
* **ledger:** posting hooks for the remaining money record types ([#848](https://github.com/manovaspace/falak/issues/848)) ([a1696e8](https://github.com/manovaspace/falak/commit/a1696e819cdec7c1a46c2829353fb57bee5dddf6)), closes [#846](https://github.com/manovaspace/falak/issues/846)
* **ledger:** report source flag and ledger balance reads ([#850](https://github.com/manovaspace/falak/issues/850)) ([434d15d](https://github.com/manovaspace/falak/commit/434d15d2ddd77ff1d89d3b1699cd722009e8006a)), closes [#836](https://github.com/manovaspace/falak/issues/836)
* **people:** advances through the current account ([#844](https://github.com/manovaspace/falak/issues/844)) ([f7e9479](https://github.com/manovaspace/falak/commit/f7e94792063e97cc96a7912d63c78bc9fe3bbd61)), closes [#546](https://github.com/manovaspace/falak/issues/546)
* **people:** hourly couriers ([#840](https://github.com/manovaspace/falak/issues/840)) ([f3c9a4f](https://github.com/manovaspace/falak/commit/f3c9a4f386f44dcbda236353d99488bd120327a8)), closes [#545](https://github.com/manovaspace/falak/issues/545)
* **people:** keep every employee as a party with a staff engagement ([7bd196e](https://github.com/manovaspace/falak/commit/7bd196ef2491869c0035fac12d5130586d9a2a17))
* **people:** keep every employee as a party with a staff engagement ([1b3ca1a](https://github.com/manovaspace/falak/commit/1b3ca1a0b78c361e047845cba24383b7f34d38a4))
* **people:** payroll periods on Jalali months ([#855](https://github.com/manovaspace/falak/issues/855)) ([1522353](https://github.com/manovaspace/falak/commit/15223531cf2d0698cb5b7df06d415d8bf0aa97d0))
* **people:** payslips post money ([f0f14e8](https://github.com/manovaspace/falak/commit/f0f14e83b63f2d7167f6612161528267a020e292))
* **people:** payslips post money ([ee56b62](https://github.com/manovaspace/falak/commit/ee56b62f1c46a1dd914f28f9b8a99b412ec8b045))
* **people:** relational payslips ([f972b0a](https://github.com/manovaspace/falak/commit/f972b0a79ae299975845fb1e6f148604c562d246))
* **people:** relational payslips ([282962a](https://github.com/manovaspace/falak/commit/282962ae935a860396da292a640cd3548302ce9e))
* **people:** reverse payslip payments and align SQL payroll filters ([959a175](https://github.com/manovaspace/falak/commit/959a175b6d3ba8b41b5c3f8b56a9cff992d67cb5))
* **purchases:** consumer inbox and bill-first purchase that records a receive ([7e11405](https://github.com/manovaspace/falak/commit/7e11405031f48d81dc07fc458038e3917a60006b))
* **purchases:** consumer inbox and bill-first purchase that records a receive ([9451f32](https://github.com/manovaspace/falak/commit/9451f32e551c047d58187c5333cb4ff595d07876))
* **purchases:** quantity, price and unbilled-receipt discrepancies ([d80a84e](https://github.com/manovaspace/falak/commit/d80a84e5f8a39c01ba62b57b07c44f12956ccdd6))
* **purchases:** quantity, price and unbilled-receipt discrepancies ([2577b7a](https://github.com/manovaspace/falak/commit/2577b7a1040b3d6e61848cc81a54464cb90abda0))
* **purchases:** receive-first path with unbilled receipts and bill linking ([98160d9](https://github.com/manovaspace/falak/commit/98160d9582c44ca83f9381e14d921eb7c3a27025))
* **purchases:** receive-first path with unbilled receipts and bill linking ([912f9c0](https://github.com/manovaspace/falak/commit/912f9c058b84a9f653eec1f2ffc228ad66fe28b9))
* **sales:** tips payout from the tip box ([#843](https://github.com/manovaspace/falak/issues/843)) ([c690276](https://github.com/manovaspace/falak/commit/c6902767d6ebfcfc1a0a6df535b481bc6ea10e59)), closes [#547](https://github.com/manovaspace/falak/issues/547)


### Bug Fixes

* **app:** declare relay streams only on the NATS bus ([b5786d9](https://github.com/manovaspace/falak/commit/b5786d9f79a51a44f4cdcbafdf76cadfecb3435b))
* **assets:** consume bill asset lines in the expenses process too ([c1388f0](https://github.com/manovaspace/falak/commit/c1388f01a0ee967c12b49d24b3af18e1a0991188))
* **deploy:** fail the demo deploy while the host compose file is stale ([#670](https://github.com/manovaspace/falak/issues/670)) ([9c03cfd](https://github.com/manovaspace/falak/commit/9c03cfd82c57015a577c8a3430e7ebf61aedf7f7)), closes [#313](https://github.com/manovaspace/falak/issues/313)
* **deps:** bump orbit-kit to v0.1.3 for JetStream subscribe races ([#695](https://github.com/manovaspace/falak/issues/695)) ([7bdfae8](https://github.com/manovaspace/falak/commit/7bdfae8972aac13d2367dd844804b0f6e6a22de1)), closes [#637](https://github.com/manovaspace/falak/issues/637)
* **discrepancies:** judge purchase discrepancies at once and cover them with tests ([#680](https://github.com/manovaspace/falak/issues/680)) ([b8e2be2](https://github.com/manovaspace/falak/commit/b8e2be232d787c36638a586adbb0c659064b7f23))
* **expenses:** close discrepancies of bill lines an edit removes ([#690](https://github.com/manovaspace/falak/issues/690)) ([d08866e](https://github.com/manovaspace/falak/commit/d08866e334c0516cd1836933539a877ff9819e48))
* **expenses:** coalesce null entered_amount in offboarding draft list ([#763](https://github.com/manovaspace/falak/issues/763)) ([2417f01](https://github.com/manovaspace/falak/commit/2417f01105c55624da2b58bae1629d09db68fd22)), closes [#747](https://github.com/manovaspace/falak/issues/747)
* **expenses:** describe legacy expense_line closing refs as bill lines ([#691](https://github.com/manovaspace/falak/issues/691)) ([7e5b939](https://github.com/manovaspace/falak/commit/7e5b939d8506d0435a5782307137d3ea90b26948))
* **expenses:** offboarding lists and hands over only bill drafts ([bab5fde](https://github.com/manovaspace/falak/commit/bab5fdef2fd3f450eaefcc72364224aaf27749eb))
* **expenses:** offboarding lists and hands over only bill drafts ([593ecb3](https://github.com/manovaspace/falak/commit/593ecb386c953829a8f75335319ca77ea9f92d61))
* **expenses:** owe the received quantity on short bill lines ([#692](https://github.com/manovaspace/falak/issues/692)) ([f1aad25](https://github.com/manovaspace/falak/commit/f1aad2589e11165fa220e3292c0a92a9bb91c961))
* **expenses:** refuse duplicate active provider names per organization ([#694](https://github.com/manovaspace/falak/issues/694)) ([2047352](https://github.com/manovaspace/falak/commit/20473523b7bce096272d85746f6808a7c9266ec3))
* **expenses:** restrict personal-account entry titles on current accounts ([#664](https://github.com/manovaspace/falak/issues/664)) ([0262535](https://github.com/manovaspace/falak/commit/0262535a060c2dbaaa145e019ea6b29c553f16df)), closes [#630](https://github.com/manovaspace/falak/issues/630)
* **finance:** enforce closed-period check on legacy and initial payments ([#646](https://github.com/manovaspace/falak/issues/646)) ([8a57f83](https://github.com/manovaspace/falak/commit/8a57f83a99fae88b528ea85e46c47d99c6cddc21))
* **finance:** enforce money account site scope for writers ([89352a9](https://github.com/manovaspace/falak/commit/89352a90eef9d4e5c33154dd01d208588c114f8e))
* **finance:** enforce money account site scope for writers ([64e9c1d](https://github.com/manovaspace/falak/commit/64e9c1df449ac5bfa765b8e04dfa50c8e9aedcb7))
* **finance:** guard and classify receipt-link routes for payroll entries ([4039ba4](https://github.com/manovaspace/falak/commit/4039ba424447583635ae4f9a6dee1b29409c4c83))
* **finance:** hide entry details of out-of-scope payment allocations ([998e2dd](https://github.com/manovaspace/falak/commit/998e2dde8bac7efff45917fd2942c83745d4f42d))
* **finance:** hide entry details of out-of-scope payment allocations ([9688322](https://github.com/manovaspace/falak/commit/96883229689c7bcbd1cf5ab777dbde456a73d469))
* **finance:** wire closed-period checks in the production store ([#662](https://github.com/manovaspace/falak/issues/662)) ([50f970d](https://github.com/manovaspace/falak/commit/50f970d52def9d4029c57c8212b47f83cc301b90)), closes [#645](https://github.com/manovaspace/falak/issues/645)
* **identity:** refuse role grants to non-members ([#671](https://github.com/manovaspace/falak/issues/671)) ([ed35e31](https://github.com/manovaspace/falak/commit/ed35e314ba57d9b68a7663369a02e2846a498685)), closes [#377](https://github.com/manovaspace/falak/issues/377)
* **migrations:** renumber asset bill lines to 00097 ([83b46f9](https://github.com/manovaspace/falak/commit/83b46f9a52047432b0a6b7be9dca366027ac2c8f))
* **migrations:** renumber asset bill lines to 00097 ([c0d7e6a](https://github.com/manovaspace/falak/commit/c0d7e6ac5fea8c93367ac63678d60ae419b06d00))
* **people:** judge released receipts when a payslip is voided ([#689](https://github.com/manovaspace/falak/issues/689)) ([9335f0e](https://github.com/manovaspace/falak/commit/9335f0e93e3706d0a813e8dc908d3cc82bb43aa2))
* **people:** people.manage no longer unmasks payroll ([ff4551f](https://github.com/manovaspace/falak/commit/ff4551f23bf286e291740cccf312463d3942ff5a))
* **people:** people.manage no longer unmasks payroll ([6c55585](https://github.com/manovaspace/falak/commit/6c55585b450c3cea5edf6b4fc1e23312ea17dbb9))
* **people:** require people.payroll.read on the people state document ([#665](https://github.com/manovaspace/falak/issues/665)) ([b90f178](https://github.com/manovaspace/falak/commit/b90f178e2c543fcd993b010b8f541f5c4e648e18)), closes [#653](https://github.com/manovaspace/falak/issues/653)
* **platform:** a failing event domain no longer blocks the outbox relay ([c3cf1ad](https://github.com/manovaspace/falak/commit/c3cf1ad474a188194e878bc99e98e4b623605a9d))
* **platform:** a failing event domain no longer blocks the outbox relay ([4c5dee9](https://github.com/manovaspace/falak/commit/4c5dee9e066f2ca9d9ea068f0db6e5ad89c10f9e))
* **web:** clear query cache on /me sign-out ([#684](https://github.com/manovaspace/falak/issues/684)) ([b1ca8be](https://github.com/manovaspace/falak/commit/b1ca8bee983dd733e15a17ef833d44159862d8bf))
* **web:** gate empty expense hint by finance write permission ([#697](https://github.com/manovaspace/falak/issues/697)) ([21a66dd](https://github.com/manovaspace/falak/commit/21a66dd687676679341b0e0ef239d3b857cebcec)), closes [#687](https://github.com/manovaspace/falak/issues/687)
* **web:** gate finance payments empty hint by record permission ([#700](https://github.com/manovaspace/falak/issues/700)) ([06aac3d](https://github.com/manovaspace/falak/commit/06aac3d74b0abd26ebcb17d92a6447db638aacd3)), closes [#698](https://github.com/manovaspace/falak/issues/698)
* **web:** gate inventory empty hint by catalog manage permission ([#704](https://github.com/manovaspace/falak/issues/704)) ([f9f6516](https://github.com/manovaspace/falak/commit/f9f6516fd05b90d912adf13507218bdc92ed4b19)), closes [#702](https://github.com/manovaspace/falak/issues/702)
* **web:** gate new-expense buttons by the finance write permission ([#685](https://github.com/manovaspace/falak/issues/685)) ([419e781](https://github.com/manovaspace/falak/commit/419e7814adf22e595fab7f09e7fafbef768a8849))
* **web:** remove expense wizard OCR upcoming-release notice ([#724](https://github.com/manovaspace/falak/issues/724)) ([33c872f](https://github.com/manovaspace/falak/commit/33c872f01f7c2ebb564ae55378ff3b5bd9294ced))

## [0.45.0](https://github.com/manovaspace/falak/compare/v0.44.0...v0.45.0) (2026-12-04)


### Features

* **finance:** cheque bounce, reversal and replacement (M4 slice 4) ([#613](https://github.com/manovaspace/falak/issues/613)) ([52909a0](https://github.com/manovaspace/falak/commit/52909a0fbba7d230b4ee5311ede4299352409c73))
* **finance:** cheque payments, money effects and balances after due cheques ([#611](https://github.com/manovaspace/falak/issues/611)) ([9142b8c](https://github.com/manovaspace/falak/commit/9142b8c15be0fb3a59abea6a22abb72e66e3f981))
* **finance:** guarantee cheque register (M4 slice 5) ([#614](https://github.com/manovaspace/falak/issues/614)) ([c681786](https://github.com/manovaspace/falak/commit/c681786081cf253e4a15ecd1e5ea0c144d43939c))

## [0.44.0](https://github.com/manovaspace/falak/compare/v0.43.0...v0.44.0) (2026-12-03)


### Features

* **finance:** cheque books and drafted leaves ([#610](https://github.com/manovaspace/falak/issues/610)) ([e4304c1](https://github.com/manovaspace/falak/commit/e4304c1cb5e93a9ff7e02c349d04e492b09716e4))
* **finance:** cheque register for issued and received payment cheques ([#609](https://github.com/manovaspace/falak/issues/609)) ([326e5f9](https://github.com/manovaspace/falak/commit/326e5f957c180d04bec6e9ed6d12af621041049c))
* **money-accounts:** expense summary, holder and site names ([#600](https://github.com/manovaspace/falak/issues/600)) ([e063758](https://github.com/manovaspace/falak/commit/e06375894086c35a07fb4d3e1e2c957450bd7d05))

## [0.43.0](https://github.com/manovaspace/falak/compare/v0.42.0...v0.43.0) (2026-12-03)


### Features

* **expenses:** categories read permission, nature-locked flag and single-category GET ([#599](https://github.com/manovaspace/falak/issues/599)) ([4a9898f](https://github.com/manovaspace/falak/commit/4a9898f0f348cc2d8585983fbf68b3fecd62afdc))
* **web:** entry wizard sends the attachment on create ([#598](https://github.com/manovaspace/falak/issues/598)) ([ade2ae8](https://github.com/manovaspace/falak/commit/ade2ae8fa94249ddf5e8715cb72a8b98d625d507))


### Bug Fixes

* **expenses:** revisions for in and transfer entries; attachment-required on entry create ([#595](https://github.com/manovaspace/falak/issues/595)) ([f3981d0](https://github.com/manovaspace/falak/commit/f3981d0131c8d1a27e2a2555e8ff73d45893cd2d))

## [0.42.0](https://github.com/manovaspace/falak/compare/v0.41.0...v0.42.0) (2026-12-03)


### Features

* **web:** M1 party directory, invitations, payment details and current accounts ([#562](https://github.com/manovaspace/falak/issues/562)) ([#592](https://github.com/manovaspace/falak/issues/592)) ([12cac3b](https://github.com/manovaspace/falak/commit/12cac3b2d077529822a1bacac20ee544ab8e9b72))
* **web:** M1 standalone payments and supplier spreading ([#559](https://github.com/manovaspace/falak/issues/559)) ([#591](https://github.com/manovaspace/falak/issues/591)) ([7fa0b0d](https://github.com/manovaspace/falak/commit/7fa0b0da5a390f6a242dbb0be21a6038778ace65))

## [0.41.0](https://github.com/manovaspace/falak/compare/v0.40.0...v0.41.0) (2026-12-03)


### Features

* **iam:** M3 capabilities, structured refusals, access review, reports and offboarding ([#556](https://github.com/manovaspace/falak/issues/556)) ([3e03176](https://github.com/manovaspace/falak/commit/3e031760cf52cb648f1ec2c03b37419fc5395cd7))
* **ui:** M1 categories with natures, hierarchy, and field toggles ([#561](https://github.com/manovaspace/falak/issues/561)) ([#588](https://github.com/manovaspace/falak/issues/588)) ([01e73b4](https://github.com/manovaspace/falak/commit/01e73b423983d4f939f84c328348cc4d44aaff48))
* **ui:** M1 typed money accounts list and detail ([#584](https://github.com/manovaspace/falak/issues/584)) ([b6e1354](https://github.com/manovaspace/falak/commit/b6e135476038fa8b7b61a4a6c7cd3a49a745708d))


### Bug Fixes

* **discrepancies:** close M2 inbox, history, due-date, resolution and allowed_actions gaps ([#583](https://github.com/manovaspace/falak/issues/583)) ([35560d5](https://github.com/manovaspace/falak/commit/35560d5139ae487c96b8102c97e5e868e0edc8f2)), closes [#570](https://github.com/manovaspace/falak/issues/570)
* **expenses:** mask account_number for callers without parties.sensitive.read ([#587](https://github.com/manovaspace/falak/issues/587)) ([a333fb5](https://github.com/manovaspace/falak/commit/a333fb578fabc839ddf019a192fd449282862792))
* **finance:** enforce tip-box guard, server time, Tehran staleness and discrepancy status ([#579](https://github.com/manovaspace/falak/issues/579)) ([f51ec22](https://github.com/manovaspace/falak/commit/f51ec22481846c5d5cfb2b0af47c53ca99b799b7))
* **iam:** rename sales.day_close.finalize and align M2 role templates ([df6a0bd](https://github.com/manovaspace/falak/commit/df6a0bd4a9a27a6228f2ba1c145f1a06ba9c7878))
* **iam:** rename sales.day_close.finalize and align M2 role templates ([4041e60](https://github.com/manovaspace/falak/commit/4041e60ad913f66321b2678bfdca5a98b08d6336))
* **sales:** close M2 day-close API gaps ([#569](https://github.com/manovaspace/falak/issues/569)) ([#581](https://github.com/manovaspace/falak/issues/581)) ([ee275e9](https://github.com/manovaspace/falak/commit/ee275e9fe53c21f11012e8747baa8c4f89595f2c))

## [0.40.0](https://github.com/manovaspace/falak/compare/v0.39.0...v0.40.0) (2026-12-01)


### ⚠ BREAKING CHANGES

* **iam:** remove the legacy admin user routes

### Features

* **finance:** categories with ten closed natures, field toggles and restaurant template ([#517](https://github.com/manovaspace/falak/issues/517)) ([d8d689c](https://github.com/manovaspace/falak/commit/d8d689cb3e21bf6f4c9dffbf30f79fd792c01e8e)), closes [#490](https://github.com/manovaspace/falak/issues/490)
* **finance:** derived current account per party and owner-party rule ([#550](https://github.com/manovaspace/falak/issues/550)) ([20e47ed](https://github.com/manovaspace/falak/commit/20e47ed99d8555c5d4d44dbc14e6ee67e6dc774b)), closes [#496](https://github.com/manovaspace/falak/issues/496)
* **finance:** multi-bill payments, allocations and account balances ([#523](https://github.com/manovaspace/falak/issues/523)) ([05560d7](https://github.com/manovaspace/falak/commit/05560d7dff10fbe4479ce8490333a2aaddf85818)), closes [#494](https://github.com/manovaspace/falak/issues/494)
* **finance:** multi-file captioned attachments and no-receipt labelling ([#549](https://github.com/manovaspace/falak/issues/549)) ([3b192d8](https://github.com/manovaspace/falak/commit/3b192d88870a5680dabdb0cf75f018bdc2b37133)), closes [#495](https://github.com/manovaspace/falak/issues/495)
* **finance:** server drafts for expenses ([ebd08d7](https://github.com/manovaspace/falak/commit/ebd08d7abfda0939fc12c15443df366be13492d5))
* **finance:** server drafts for expenses ([c96c10f](https://github.com/manovaspace/falak/commit/c96c10f27b3a5f06096c017ec8814a6f6a8c24f2))
* **finance:** site on expenses and payments with site-scoped access ([5f94c5b](https://github.com/manovaspace/falak/commit/5f94c5b1aa020d0a5149f04b281361e8f3fc38e6))
* **finance:** site on expenses and payments with site-scoped access ([1794408](https://github.com/manovaspace/falak/commit/17944082928212be0fb5c39e2df7793bd0addb2e))
* **finance:** typed money accounts with site scope and holder parties ([#519](https://github.com/manovaspace/falak/issues/519)) ([d08eeca](https://github.com/manovaspace/falak/commit/d08eeca7497a42e6399c740583d6e1e1546f7c49)), closes [#492](https://github.com/manovaspace/falak/issues/492)
* **finance:** unified entries, transfers and site allocations ([#520](https://github.com/manovaspace/falak/issues/520)) ([0e543da](https://github.com/manovaspace/falak/commit/0e543daca985a0bca3aed30a3d748b955b9f821f)), closes [#493](https://github.com/manovaspace/falak/issues/493)
* **finance:** valuation snapshot in USD and 18k gold with platform rate feed ([#551](https://github.com/manovaspace/falak/issues/551)) ([62e83bf](https://github.com/manovaspace/falak/commit/62e83bf359a6690b0fdbbde966b896d1cc746a1a)), closes [#497](https://github.com/manovaspace/falak/issues/497)
* **iam:** restaurant role templates and role cloning ([e0a088f](https://github.com/manovaspace/falak/commit/e0a088fc695230fd1af0db612a737adcb9efa54d))
* **iam:** restaurant role templates and role cloning ([9e09d38](https://github.com/manovaspace/falak/commit/9e09d38b8060928a70b911422a2a6ad376a7f020))
* **iam:** site scope with containment ([212fb48](https://github.com/manovaspace/falak/commit/212fb48d38c0e52ec089fe23816bc07b25da68f5))
* **iam:** site scope with containment ([b54d76d](https://github.com/manovaspace/falak/commit/b54d76d68c506942fc4ca3c079c6bad7301c0d1d))
* **parties:** core party directory, invitation links and payment details ([#518](https://github.com/manovaspace/falak/issues/518)) ([76f0a90](https://github.com/manovaspace/falak/commit/76f0a9052ce1f412760444f6c1607485083195ca)), closes [#491](https://github.com/manovaspace/falak/issues/491)
* **platform:** shared refs package and Describer.DescribeMany port ([#515](https://github.com/manovaspace/falak/issues/515)) ([17a1a7b](https://github.com/manovaspace/falak/commit/17a1a7b17ddf72d8dd8c3285f360a1391aca433f)), closes [#487](https://github.com/manovaspace/falak/issues/487)
* **revisions:** Recorder helper and per-entity edit, void and immutability rules ([#516](https://github.com/manovaspace/falak/issues/516)) ([054da28](https://github.com/manovaspace/falak/commit/054da2878798f0682a45ae0385d230957e0bbead)), closes [#488](https://github.com/manovaspace/falak/issues/488)


### Bug Fixes

* **api:** make the M0 database tests pass and let custom roles authorize ([#512](https://github.com/manovaspace/falak/issues/512)) ([8242b5c](https://github.com/manovaspace/falak/commit/8242b5c4aa171619b61dd8a4d28472402473f505))
* **api:** run the site migrations as a non-superuser owner ([#513](https://github.com/manovaspace/falak/issues/513)) ([6d45f1e](https://github.com/manovaspace/falak/commit/6d45f1e24e7735ed26479d19b0abd2befbfc9de0))
* **identity:** include custom roles in the session ([#514](https://github.com/manovaspace/falak/issues/514)) ([2814d71](https://github.com/manovaspace/falak/commit/2814d716d051212e09dccc258e5cfc66bda0d2a6))
* **web:** capture real Asia/Tehran purchase and payment times with WheelDateTimePicker ([68bc9ad](https://github.com/manovaspace/falak/commit/68bc9aded35a82ba07beeb3cf2b7aea657203b44))
* **web:** capture real Asia/Tehran purchase and payment times with WheelDateTimePicker ([36efc65](https://github.com/manovaspace/falak/commit/36efc65ebffd3ca8b7edd2464667f93ef291893f))


### Code Refactoring

* **iam:** remove the legacy admin user routes ([777a5a4](https://github.com/manovaspace/falak/commit/777a5a43fd93352132d99e8c8c9b470beb0dd0a6))

## [0.39.0](https://github.com/manovaspace/falak/compare/v0.38.0...v0.39.0) (2026-11-29)


### Features

* **branding:** adopt @manovaspace/tokens v2 brand.tokens.json and M3 HCT tenant branding ([7e9fc12](https://github.com/manovaspace/falak/commit/7e9fc129938f888537f98d375e8e04683ff8600b))
* **lint:** add kit-look-override and kit-name-clash aliases ([95ba0af](https://github.com/manovaspace/falak/commit/95ba0afe9af79517c4c0ca0415f6650614d39c38))

## [0.38.0](https://github.com/manovaspace/falak/compare/v0.37.0...v0.38.0) (2026-11-29)


### Features

* **iam:** permission metadata and catalog endpoint ([#474](https://github.com/manovaspace/falak/issues/474)) ([b39702f](https://github.com/manovaspace/falak/commit/b39702f8a42e763e24ed1c6e813e99d762a09df0))
* orbit.yaml and dev env sources for o setup ([cdc10e8](https://github.com/manovaspace/falak/commit/cdc10e8b85e78a5d4766ef2f25e5d36e153f6ae1))
* **setup:** move env schema to apps/api and add local dev mode ([9a40a39](https://github.com/manovaspace/falak/commit/9a40a39f402f0b89de7b434b054b02822ad3b3d6))
* **setup:** move env schema to apps/api and add local dev mode ([c534de9](https://github.com/manovaspace/falak/commit/c534de960d039a5efd63510c8961fa7378f4a591))
* **structure:** sites with a default site per organization ([#476](https://github.com/manovaspace/falak/issues/476)) ([c8af262](https://github.com/manovaspace/falak/commit/c8af262fb80d1ba011861c7ca1bfa73ceafd8cbd))
* **web:** search and page the expenses provider filter ([#432](https://github.com/manovaspace/falak/issues/432)) ([44dae25](https://github.com/manovaspace/falak/commit/44dae254127e249b04c736a77f09f827d20ebdf2))


### Bug Fixes

* **api:** resolve main Go lint and integration test failures ([7b55b6f](https://github.com/manovaspace/falak/commit/7b55b6fd005fb6c2f0a2edbd1775339a6551939f))
* **api:** resolve main Go lint and integration test failures ([36053cc](https://github.com/manovaspace/falak/commit/36053cc02a1ad564bdd3e319ada7048362e9c443))
* **setup:** default APP_DB_ROLE to falak_app for local dev migrations ([d10d35e](https://github.com/manovaspace/falak/commit/d10d35e8642994c5ca006aee9ee837fb050e1de6))
* **setup:** default APP_DB_ROLE to falak_app for local dev migrations ([28c8b8c](https://github.com/manovaspace/falak/commit/28c8b8cae1e6100f888420ac6ae9c13e4150f49d))


### Code Refactoring

* **iam:** rename expenses permissions to finance with aliases ([#475](https://github.com/manovaspace/falak/issues/475)) ([322879f](https://github.com/manovaspace/falak/commit/322879ff8089efd27a6a85c5fc9ab6d43f64fadc))

## [0.37.0](https://github.com/manovaspace/falak/compare/v0.36.0...v0.37.0) (2026-11-24)


### Features

* **api:** members carry the phone or email of their invitation ([#426](https://github.com/manovaspace/falak/issues/426)) ([66be8a2](https://github.com/manovaspace/falak/commit/66be8a257ed836007cce940fa30311f8c4a339b4))
* **web:** module states, on/off switches and upgrade requests on /org/plan ([#422](https://github.com/manovaspace/falak/issues/422)) ([7007121](https://github.com/manovaspace/falak/commit/70071213d935d3b169ac906bf6e74cce478df53d))
* **web:** name members by name, phone or email, never an id; label the organization tier ([#427](https://github.com/manovaspace/falak/issues/427)) ([daa30ec](https://github.com/manovaspace/falak/commit/daa30ec4224179e74f64236e058235fdb5ab877e))
* **web:** needs-attention strip under the tiles on module homes ([#423](https://github.com/manovaspace/falak/issues/423)) ([1df18fa](https://github.com/manovaspace/falak/commit/1df18fac868bce6a3dcfb1fe0efb5f464bfc2c9a))


### Bug Fixes

* **ci:** run release and Renovate gates on branch pushes, not feature PRs ([#429](https://github.com/manovaspace/falak/issues/429)) ([8cf5b63](https://github.com/manovaspace/falak/commit/8cf5b63ca00cd83ea523c20623b69eb9df6873c7))
* **web:** confirm dialogs put cancel first; guard expense rows against nested controls ([#421](https://github.com/manovaspace/falak/issues/421)) ([b6be942](https://github.com/manovaspace/falak/commit/b6be942eac0d7cedb219fa83fed17e10ea9fa528))


### Code Refactoring

* **web:** filter sheet on every list; history item filter in the shared picker ([#425](https://github.com/manovaspace/falak/issues/425)) ([c41825e](https://github.com/manovaspace/falak/commit/c41825e97638b8467f76681224c26d4329dee34f))
* **web:** list pages render through the kit ListPage ([#430](https://github.com/manovaspace/falak/issues/430)) ([a48e1de](https://github.com/manovaspace/falak/commit/a48e1de73c5c6ded3c3c1306eb87a68717d7f460))

## [0.36.0](https://github.com/manovaspace/falak/compare/v0.35.0...v0.36.0) (2026-11-24)


### Features

* **scripts:** add ui:gallery screenshot contact sheet ([#409](https://github.com/manovaspace/falak/issues/409)) ([c2b6a7b](https://github.com/manovaspace/falak/commit/c2b6a7b11c495af77178a8476c335db2dade57fd))
* **web:** enforce UI rules with check:ui and clear all violations ([#410](https://github.com/manovaspace/falak/issues/410)) ([b623e5b](https://github.com/manovaspace/falak/commit/b623e5b1c3d2b364f6f7affdfc46e0925db92093))


### Bug Fixes

* **seed:** key demo stock batches by day offset so later runs add nothing ([57b8ee0](https://github.com/manovaspace/falak/commit/57b8ee04e4b674c5074c9847be0c76501f09fa9f))
* **seed:** key demo stock batches by day offset so later runs add nothing ([1fb13de](https://github.com/manovaspace/falak/commit/1fb13de6e83700d053916aefc8907c787867f878))

## [0.35.0](https://github.com/manovaspace/falak/compare/v0.34.1...v0.35.0) (2026-11-23)


### Features

* **demo:** server-side quick sign-in buttons on the demo login page ([53feff9](https://github.com/manovaspace/falak/commit/53feff9d473fdaff89b17c0a6cfd3b0e2ffb85a0))
* **demo:** server-side quick sign-in buttons on the demo login page ([c571cdc](https://github.com/manovaspace/falak/commit/c571cdca442d3ab11133039e7b9326516bbe0bcc))


### Bug Fixes

* **provisioning:** drop org events with no name and no slug ([db6b456](https://github.com/manovaspace/falak/commit/db6b4565cf78baad95f29852f77d5aec122a405c))
* **provisioning:** drop org events with no name and no slug ([b4da1b0](https://github.com/manovaspace/falak/commit/b4da1b0afc10a964987f994a030926ceb3ea193f))

## [0.34.1](https://github.com/manovaspace/falak/compare/v0.34.0...v0.34.1) (2026-11-23)


### Bug Fixes

* **web:** product and reserved hosts never serve the tenant app ([bcb19bd](https://github.com/manovaspace/falak/commit/bcb19bdca57f9e1b8ae1b366986e6b3fac6f23e6))
* **web:** product and reserved hosts never serve the tenant app ([8cbadee](https://github.com/manovaspace/falak/commit/8cbadeef0cac5e34cf8f064e6657f76629f21412))

## [0.34.0](https://github.com/manovaspace/falak/compare/v0.33.0...v0.34.0) (2026-11-23)


### Features

* **web:** public /privacy page on every Falak host ([8fb1492](https://github.com/manovaspace/falak/commit/8fb14927e42c3763e2f26b15d53c0495220d5c80))
* **web:** public /privacy page on every Falak host ([be3d7bf](https://github.com/manovaspace/falak/commit/be3d7bfb88f476b025bfdb935124597fe936b3dd))


### Bug Fixes

* **console:** build sign-in redirects from the public origin ([#382](https://github.com/manovaspace/falak/issues/382)) ([b5eb17f](https://github.com/manovaspace/falak/commit/b5eb17f459c0b88130a89a3875a82fa72ed4732b))
* **provisioning:** follow auth.org.slug_changed instead of renamed/updated ([473e8d8](https://github.com/manovaspace/falak/commit/473e8d82e877a57933e23dafb67ada092abd4a24))
* **provisioning:** follow auth.org.slug_changed instead of renamed/updated ([d9b82be](https://github.com/manovaspace/falak/commit/d9b82be46dcadfe5ba3d2bd4438abf42ca2ed07b)), closes [#366](https://github.com/manovaspace/falak/issues/366)

## [0.33.0](https://github.com/manovaspace/falak/compare/v0.32.0...v0.33.0) (2026-11-23)


### Features

* **demo:** deploy the staff console with the demo API ([e0b8767](https://github.com/manovaspace/falak/commit/e0b876717e31e0199035ab323a585a1c6299e14b))
* **demo:** deploy the staff console with the demo API ([d8ac982](https://github.com/manovaspace/falak/commit/d8ac98200a6c1f26eef6da660667c28dc595464d)), closes [#369](https://github.com/manovaspace/falak/issues/369)
* **invites:** confirm phone invitations with a texted code ([f87cb6d](https://github.com/manovaspace/falak/commit/f87cb6d60ceeb699729f173eeab451805acacb6c))
* **invites:** confirm phone invitations with a texted code ([4636b4d](https://github.com/manovaspace/falak/commit/4636b4d4c08d27330dc2e0636757bb31e569a4fa)), closes [#378](https://github.com/manovaspace/falak/issues/378)


### Bug Fixes

* **iam:** apply the privileged-role check to invites and role edits ([cc88387](https://github.com/manovaspace/falak/commit/cc88387b64185243458e100a30c94b5d3b0c6602)), closes [#375](https://github.com/manovaspace/falak/issues/375)
* **iam:** stop admins granting or revoking admin-level roles ([181ad75](https://github.com/manovaspace/falak/commit/181ad7516d478825fabee2a15e0f9890a5995112))
* **iam:** stop admins granting or revoking admin-level roles ([a6e382a](https://github.com/manovaspace/falak/commit/a6e382a1fdc7f720d44748264e7acb93355e7f0c)), closes [#375](https://github.com/manovaspace/falak/issues/375)

## [0.32.0](https://github.com/manovaspace/falak/compare/v0.31.2...v0.32.0) (2026-11-22)


### Features

* **api:** follow membership, tenant and account states from Orbit Auth ([#367](https://github.com/manovaspace/falak/issues/367)) ([2ea0afa](https://github.com/manovaspace/falak/commit/2ea0afaad89e7ad2d0fdaa5c6d87c4168ef09f76))
* **api:** rename expense payer/receiver to account/provider ([419c5d3](https://github.com/manovaspace/falak/commit/419c5d37b3c3531b1052df02608d352987a49de7))
* **console:** Users page with account states ([#372](https://github.com/manovaspace/falak/issues/372)) ([79e9425](https://github.com/manovaspace/falak/commit/79e9425c5328159424677ff97d778cda4314e80e))
* **deploy:** move the demo to the preview sign-in stack ([#365](https://github.com/manovaspace/falak/issues/365)) ([9d6b7bc](https://github.com/manovaspace/falak/commit/9d6b7bca7918795896107dd568a613ff42ff06e8))
* finance accounts and providers (payer/receiver rename) ([86b89d7](https://github.com/manovaspace/falak/commit/86b89d77c29a497c4ec4b62b0d8810bfcae1ce30))
* Google sign-in, sign-in methods and access screens ([#370](https://github.com/manovaspace/falak/issues/370)) ([b0095ef](https://github.com/manovaspace/falak/commit/b0095ef65c7e7bb434afd351b5e658c87c43bfe4))
* new sign-in page, and invitations for tenant owners and members ([#360](https://github.com/manovaspace/falak/issues/360)) ([9841bf1](https://github.com/manovaspace/falak/commit/9841bf11901fe45f36ddf2faed793af8fce883ee))
* seats on invitations, required role and reactivating members ([#371](https://github.com/manovaspace/falak/issues/371)) ([fce8a8d](https://github.com/manovaspace/falak/commit/fce8a8d0187252b97ec73eead7d1382adffffade))
* **web:** expenses name an account and a provider ([92bdc0b](https://github.com/manovaspace/falak/commit/92bdc0b1a5e7af8468d8dd4d50bd5bf8f704620d))
* **web:** Finance › Accounts and Finance › Providers ([62c3c36](https://github.com/manovaspace/falak/commit/62c3c363560b4c75456aaf26543451c543d3a456))
* **web:** open finance categories on their own page ([1d35ae5](https://github.com/manovaspace/falak/commit/1d35ae5d175955304e8f8d7fd231ca4db30b3082))
* **web:** open finance categories on their own page ([ea28164](https://github.com/manovaspace/falak/commit/ea2816494191c7935652f38954702fd43c094537)), closes [#348](https://github.com/manovaspace/falak/issues/348)


### Bug Fixes

* **deploy:** attach demo inventory and expenses to the Garage network ([#373](https://github.com/manovaspace/falak/issues/373)) ([ea11e21](https://github.com/manovaspace/falak/commit/ea11e2189364af5e12e3ff74263d82da7af43b2c))
* **deploy:** reach Orbit Auth by Docker alias in the demo ([#354](https://github.com/manovaspace/falak/issues/354)) ([c7ab748](https://github.com/manovaspace/falak/commit/c7ab748c63defd1647716a8f9b901953539a9124))
* **deps:** move to orbit-kit from the retired Orbit libraries ([#350](https://github.com/manovaspace/falak/issues/350)) ([2a7833c](https://github.com/manovaspace/falak/commit/2a7833c2d0a49c2ade19e70656373e797811f1d8))
* **expenses:** mark 00051 renames as transaction-wrapped for squawk ([f0bf3b8](https://github.com/manovaspace/falak/commit/f0bf3b81f35bbed92c774f876e501b36e6e1074a))
* move dev ports to the registry block ([#356](https://github.com/manovaspace/falak/issues/356)) ([3834ffe](https://github.com/manovaspace/falak/commit/3834ffeb12f70c16d9042029a74dc52de57d792e))
* serve the web Storybook on 10112, away from the console's 10103 ([#345](https://github.com/manovaspace/falak/issues/345)) ([94c5617](https://github.com/manovaspace/falak/commit/94c561724e9c291667f13a96efcacf507055ca7c))
* **web:** expenses sticky search, outlined filter, held neutral skeletons, early edit pen ([b3dd962](https://github.com/manovaspace/falak/commit/b3dd96256e1938f37f8fbaac8bc5de0435f93f42))
* **web:** expenses sticky search, outlined filter, held neutral skeletons, early edit pen ([0446a3a](https://github.com/manovaspace/falak/commit/0446a3a2a30001bc794d24f324542936b8479b30))
* **web:** remove the dev quick login ([#352](https://github.com/manovaspace/falak/issues/352)) ([8f16f9e](https://github.com/manovaspace/falak/commit/8f16f9e8355731dd4ceaf9ab90aaa2734e5ab094))

## [0.31.2](https://github.com/manovaspace/falak/compare/v0.31.1...v0.31.2) (2026-11-21)


### Bug Fixes

* **web:** tidy version dialog spacing, title, build id and time ([#340](https://github.com/manovaspace/falak/issues/340)) ([7f6f4ff](https://github.com/manovaspace/falak/commit/7f6f4ff9df7d285c983296b7baa75353a11080c7))

## [0.31.1](https://github.com/manovaspace/falak/compare/v0.31.0...v0.31.1) (2026-11-21)


### Bug Fixes

* **web:** expenses count in search placeholder, divider and type scale ([#338](https://github.com/manovaspace/falak/issues/338)) ([48fab89](https://github.com/manovaspace/falak/commit/48fab8962a2bc5bfe57e779ace3579cf8e1f6552))

## [0.31.0](https://github.com/manovaspace/falak/compare/v0.30.0...v0.31.0) (2026-11-21)


### Features

* **web:** expenses count in header and framed search toolbar ([#336](https://github.com/manovaspace/falak/issues/336)) ([a7d3e21](https://github.com/manovaspace/falak/commit/a7d3e2195b4995fb7238fab8d06a4a0dc03f4722))

## [0.30.0](https://github.com/manovaspace/falak/compare/v0.29.0...v0.30.0) (2026-11-21)


### Features

* **web:** row-based filter sheet on the kit FilterSheet ([#334](https://github.com/manovaspace/falak/issues/334)) ([1a9a04d](https://github.com/manovaspace/falak/commit/1a9a04d987b2119417f4a6ebf48942bb31e917ce))

## [0.29.0](https://github.com/manovaspace/falak/compare/v0.28.0...v0.29.0) (2026-11-20)


### Features

* **web:** filter chip row collapses, animates and clears all first ([#331](https://github.com/manovaspace/falak/issues/331)) ([a379caf](https://github.com/manovaspace/falak/commit/a379cafbf910f0bce1d6437249cf81cf6e34dbd1))

## [0.28.0](https://github.com/manovaspace/falak/compare/v0.27.3...v0.28.0) (2026-11-20)


### Features

* **api:** report corpus for the finance demo seed ([#328](https://github.com/manovaspace/falak/issues/328)) ([27f742d](https://github.com/manovaspace/falak/commit/27f742d74ab227c9ced9fc1bd8b76cf55686c2e2))
* **web:** wheel date picker for due and filter dates, RTL chevron and chip row ([#329](https://github.com/manovaspace/falak/issues/329)) ([b67ee5d](https://github.com/manovaspace/falak/commit/b67ee5d49d0be5dda54556cb5a4f799c334f34d3))

## [0.27.3](https://github.com/manovaspace/falak/compare/v0.27.2...v0.27.3) (2026-11-20)


### Bug Fixes

* **web:** flat expense list, category slugs in URL, update notice dialog ([#326](https://github.com/manovaspace/falak/issues/326)) ([e1144ab](https://github.com/manovaspace/falak/commit/e1144ab7e65afa18e8b97fb4a7d1fc1b129c627c))

## [0.27.2](https://github.com/manovaspace/falak/compare/v0.27.1...v0.27.2) (2026-11-20)


### Bug Fixes

* **web:** unify list pages, sheets, wizards, module homes and gate screens ([#321](https://github.com/manovaspace/falak/issues/321)) ([8b10d00](https://github.com/manovaspace/falak/commit/8b10d00d227ae3b82b11ae2d593b1f48b9c885ec))

## [0.27.1](https://github.com/manovaspace/falak/compare/v0.27.0...v0.27.1) (2026-11-20)


### Bug Fixes

* **deps:** patch vulnerable Go and npm dependencies ([#319](https://github.com/manovaspace/falak/issues/319)) ([15d01ba](https://github.com/manovaspace/falak/commit/15d01ba5743fb58fd8fb00176c0dae635ca003f1))
* **web:** compare the web build, not the API build, for the update notice ([#320](https://github.com/manovaspace/falak/issues/320)) ([9ceb7f5](https://github.com/manovaspace/falak/commit/9ceb7f564058c1f3884897fdd951c7d2769e7cb4))
* **web:** load payer and receiver lists through the generated client ([#315](https://github.com/manovaspace/falak/issues/315)) ([2682487](https://github.com/manovaspace/falak/commit/2682487a356302edb0239e2192a9ac744e6ea477))
* **web:** make expense sheets, flows and lists consistent ([#317](https://github.com/manovaspace/falak/issues/317)) ([325b7bd](https://github.com/manovaspace/falak/commit/325b7bd240e213ed4953fcd5128994ad10f20097))

## [0.27.0](https://github.com/manovaspace/falak/compare/v0.26.0...v0.27.0) (2026-11-18)


### Features

* **web:** use the wheel date picker for the expense date ([#309](https://github.com/manovaspace/falak/issues/309)) ([5e146fa](https://github.com/manovaspace/falak/commit/5e146fac0c8674358990db81c15fb3ccaf0903bb))


### Bug Fixes

* **api:** lift forced row security for the expenses rename rewrites ([#311](https://github.com/manovaspace/falak/issues/311)) ([6686cec](https://github.com/manovaspace/falak/commit/6686cec866c6794fb111149237cbd5d7bd05a341))

## [0.26.0](https://github.com/manovaspace/falak/compare/v0.25.0...v0.26.0) (2026-11-18)


### ⚠ BREAKING CHANGES

* rename receipts to expenses across the stack ([#307](https://github.com/manovaspace/falak/issues/307))

### Code Refactoring

* rename receipts to expenses across the stack ([#307](https://github.com/manovaspace/falak/issues/307)) ([a5516d8](https://github.com/manovaspace/falak/commit/a5516d8f5d1a5ed140deeded603afbf3ba1ba487))

## [0.25.0](https://github.com/manovaspace/falak/compare/v0.24.0...v0.25.0) (2026-11-17)


### Features

* **console:** route staff API calls through a same-origin proxy (WEB-4b) ([#304](https://github.com/manovaspace/falak/issues/304)) ([a0cfc24](https://github.com/manovaspace/falak/commit/a0cfc24022e0a3a09f23e0c904ce64c5903fa18f))


### Code Refactoring

* **web:** use the kit DatePicker (WEB-7) ([#299](https://github.com/manovaspace/falak/issues/299)) ([07a118a](https://github.com/manovaspace/falak/commit/07a118a187bc0a59bdbfd449709e734278cf20fb))

## [0.24.0](https://github.com/manovaspace/falak/compare/v0.23.0...v0.24.0) (2026-11-17)


### Features

* **api:** idempotent receipt creation and payment replay checks (API-6, API-7) ([#302](https://github.com/manovaspace/falak/issues/302)) ([f2e88f5](https://github.com/manovaspace/falak/commit/f2e88f50e7b57fae526d431915ea87570e8977d7))
* **console:** Keycloak OIDC sign-in routes with PKCE (WEB-4a) ([#303](https://github.com/manovaspace/falak/issues/303)) ([2759e87](https://github.com/manovaspace/falak/commit/2759e87d13068a3640ef4173b54c4c10ac3d5108))


### Bug Fixes

* **web:** hide header add button below lg ([#296](https://github.com/manovaspace/falak/issues/296)) ([62d4264](https://github.com/manovaspace/falak/commit/62d4264ba394a84281459a3c8025a7d3b046edec))
* **web:** scope receipt drafts to the organization and clear them on sign-out (WEB-8) ([#300](https://github.com/manovaspace/falak/issues/300)) ([cb20bce](https://github.com/manovaspace/falak/commit/cb20bceb39941123610757f76602153f73b967da))


### Code Refactoring

* **web:** catalog lists use the shared inventory hooks (WEB-1 wave D) ([#301](https://github.com/manovaspace/falak/issues/301)) ([fd75ef5](https://github.com/manovaspace/falak/commit/fd75ef5da2d77901855a736d09f87f0f5fbffd9b))
* **web:** remove the inventory preload (WEB-1 wave D) ([#297](https://github.com/manovaspace/falak/issues/297)) ([cbb4b2e](https://github.com/manovaspace/falak/commit/cbb4b2e1323f31108ac7cb2b240700059b90f9d8))

## [0.23.0](https://github.com/manovaspace/falak/compare/v0.22.0...v0.23.0) (2026-11-16)


### Features

* **web:** floating add button and sticky list search ([#292](https://github.com/manovaspace/falak/issues/292)) ([1c17b84](https://github.com/manovaspace/falak/commit/1c17b84f5b6273474dc41b6d744f16683f107309))

## [0.22.0](https://github.com/manovaspace/falak/compare/v0.21.0...v0.22.0) (2026-11-16)


### Features

* **inventory:** stock on item and location rows ([#278](https://github.com/manovaspace/falak/issues/278)) ([c46da70](https://github.com/manovaspace/falak/commit/c46da7051041ed87d45785a0b4a6bdff85012b8b))
* **web:** inventory lookup and paging hooks ([#286](https://github.com/manovaspace/falak/issues/286)) ([0e30118](https://github.com/manovaspace/falak/commit/0e301187a107ab102633c38032656bcd9c4b24a6))
* **web:** page catalog screens on the server (WEB-1 C1) ([#287](https://github.com/manovaspace/falak/issues/287)) ([65365a5](https://github.com/manovaspace/falak/commit/65365a5fad063a6086a1bcb58e1db3e14f166b3d))
* **web:** page inventory lists and details on the server (WEB-1 C2) ([#289](https://github.com/manovaspace/falak/issues/289)) ([e3da039](https://github.com/manovaspace/falak/commit/e3da039a9df0add5185842c17838f8b1a25a9a2f))
* **web:** resolve history names from the server (WEB-1 C4) ([#288](https://github.com/manovaspace/falak/issues/288)) ([e9f7f63](https://github.com/manovaspace/falak/commit/e9f7f631b1b449652c170769fad7120d6103eec8))
* **web:** server-searched pickers in the movement wizards (WEB-1 C3) ([#291](https://github.com/manovaspace/falak/issues/291)) ([4fc1b50](https://github.com/manovaspace/falak/commit/4fc1b50cb2cf1760c93c5dab7a1377d25ab7a73f))
* **web:** server-side stock alerts in the app shell (WEB-1 C5) ([#290](https://github.com/manovaspace/falak/issues/290)) ([ba32ca5](https://github.com/manovaspace/falak/commit/ba32ca5cc282c5d3f802da5cff354d31629c96f3))

## [0.21.0](https://github.com/manovaspace/falak/compare/v0.20.0...v0.21.0) (2026-11-16)


### Features

* **api:** exact stock quantities and a stock_balances table ([#257](https://github.com/manovaspace/falak/issues/257)) ([7dcde9e](https://github.com/manovaspace/falak/commit/7dcde9e7b1d75032ead10dd922c09d80eadac04c))
* **api:** stable error codes and OpenAPI enums (API-12) ([#260](https://github.com/manovaspace/falak/issues/260)) ([7911cf1](https://github.com/manovaspace/falak/commit/7911cf1de0ac5b05693d2ed337a2d4c8e5736d9c))
* **auth:** bind the organization in the sign-in response ([#264](https://github.com/manovaspace/falak/issues/264)) ([27425a0](https://github.com/manovaspace/falak/commit/27425a0bc52a86e4313705552f0d2a28e8b8b71a))
* **inventory:** by-id lookups, ids filter, category and operator search ([#276](https://github.com/manovaspace/falak/issues/276)) ([83f9059](https://github.com/manovaspace/falak/commit/83f9059816e9d5ca0844a25d8a911ac4ffa20511))
* **receipts:** edit and version history in the receipt dialog ([725a43a](https://github.com/manovaspace/falak/commit/725a43aa877836ff36abf8edb24247ad7d11125b)), closes [#266](https://github.com/manovaspace/falak/issues/266)
* **receipts:** receipt editing and version history ([a8e0253](https://github.com/manovaspace/falak/commit/a8e0253703b516bd2b5c91793404b5b564e58af4))
* **receipts:** receipt version history with edit concurrency ([89ec751](https://github.com/manovaspace/falak/commit/89ec7512987e617a7846996b4ba363e4db440b9a)), closes [#266](https://github.com/manovaspace/falak/issues/266)
* **web:** drop in-page list titles now the shell header shows them ([3c119bf](https://github.com/manovaspace/falak/commit/3c119bf4d27e9c09ddbafe856f531a77b0a8a3cd)), closes [#267](https://github.com/manovaspace/falak/issues/267)
* **web:** module switcher in the mobile menu sheet header ([#269](https://github.com/manovaspace/falak/issues/269)) ([c31add2](https://github.com/manovaspace/falak/commit/c31add223a18678dab0bbe1a26f3d4c77d0143b7))
* **web:** page title in the shell header on every page ([ab847c7](https://github.com/manovaspace/falak/commit/ab847c77433198ba9b346fc3f60f86e8b2e7a5b9))
* **web:** page title in the shell header on every page ([9e503e1](https://github.com/manovaspace/falak/commit/9e503e1f00a386f990c18091b0dad2096c33f92d)), closes [#267](https://github.com/manovaspace/falak/issues/267)
* **web:** scroll-to-load receipts, inline filter pills, new receipt card ([a205c1e](https://github.com/manovaspace/falak/commit/a205c1ea0f70db6c706a3c997c2426e65815fd1d))
* **web:** scroll-to-load receipts, inline filter pills, new receipt card ([2a69a92](https://github.com/manovaspace/falak/commit/2a69a92431ffab1184023e1c49ceb10352f62c20)), closes [#268](https://github.com/manovaspace/falak/issues/268)


### Bug Fixes

* **api:** give isolated test database cleanup 60s ([#277](https://github.com/manovaspace/falak/issues/277)) ([4a6366f](https://github.com/manovaspace/falak/commit/4a6366ff2736843d7ad95817688fe7b9e0c55958))
* **api:** use bigint for receipt version and revision columns ([702e8f7](https://github.com/manovaspace/falak/commit/702e8f72826fdf895532ffcbc05a068df486e158)), closes [#272](https://github.com/manovaspace/falak/issues/272)
* **auth:** return the bound organization in the session ([#270](https://github.com/manovaspace/falak/issues/270)) ([f812d6e](https://github.com/manovaspace/falak/commit/f812d6ed5113592f288248514ee886cc69c47945))
* **web,console:** show localized copy instead of server error text ([#263](https://github.com/manovaspace/falak/issues/263)) ([53a9131](https://github.com/manovaspace/falak/commit/53a91311a394c4df312c1e9a23a05a985025d3d8)), closes [#259](https://github.com/manovaspace/falak/issues/259)
* **web:** show the list count once in untitled headers ([dfc489b](https://github.com/manovaspace/falak/commit/dfc489b231e3766fd817236e93614cf9679352c4)), closes [#274](https://github.com/manovaspace/falak/issues/274)


### Performance Improvements

* **api:** authenticate once per module request ([#262](https://github.com/manovaspace/falak/issues/262)) ([f28e0a6](https://github.com/manovaspace/falak/commit/f28e0a6e2d425c8a5c7852a94ee21414fdaff946))

## [0.20.0](https://github.com/manovaspace/falak/compare/v0.19.0...v0.20.0) (2026-11-15)


### Features

* **api,web:** include_inactive query param on GET /receipt-categories for admin view ([d35cf9c](https://github.com/manovaspace/falak/commit/d35cf9ce18bbc8a7f6d7816e5f259c0193d19bd2))
* **api:** add per-org slug uniqueness constraint on receipt_categories ([9d05bdb](https://github.com/manovaspace/falak/commit/9d05bdb48a270c28056ddcce7c22f7157dc0468c))
* **api:** add receipts.categories.manage permission and category mutation store interface ([12128a6](https://github.com/manovaspace/falak/commit/12128a647f11f09893013c06ff12bdd57583a849))
* **api:** implement InsertReceiptCategory and UpdateReceiptCategory on PostgresStore ([18df884](https://github.com/manovaspace/falak/commit/18df8847e2e2de7c636574006776bf67e886e14f))
* **api:** POST/PATCH receipt-categories endpoints + OpenAPI + generated client ([2bdac1d](https://github.com/manovaspace/falak/commit/2bdac1dd3244e7b61cf91d08c4cacaa2cde95470))
* audit waves 2 and 3 — enforced limits, outbox parking, plan page, explicit states and page fixes ([#252](https://github.com/manovaspace/falak/issues/252)) ([3def4a3](https://github.com/manovaspace/falak/commit/3def4a35524bc3d228404ebd3f9b5c435503bb84))
* decisions wave 5 — subscription gate, payroll rules, staff list, error codes ([#255](https://github.com/manovaspace/falak/issues/255)) ([94eb600](https://github.com/manovaspace/falak/commit/94eb600b130ba84172a7744a68a3781da34f4b3b))
* decisions wave 6 — kit 1.5 rows, catalog-only copy, single Next.js version ([#256](https://github.com/manovaspace/falak/issues/256)) ([e0780c9](https://github.com/manovaspace/falak/commit/e0780c9cdd5c68fe92a36520438641fe2aec44c0))
* **finance:** admin-editable receipt categories ([e8a2b76](https://github.com/manovaspace/falak/commit/e8a2b763a30b523675c33bb065b397fd187b8023))
* **receipts:** payer bank account, receiver and simpler receipt form ([#246](https://github.com/manovaspace/falak/issues/246)) ([d090bb4](https://github.com/manovaspace/falak/commit/d090bb41e16ccc5c7467e9f7459b76dafca235d1))
* **web:** Finance &gt; Categories admin page — CRUD for receipt categories ([beff4d1](https://github.com/manovaspace/falak/commit/beff4d10e7d61fd0e074df7c5f260e9017f683ed))
* **web:** replace static RECEIPT_CATEGORIES with live API hook ([556e75a](https://github.com/manovaspace/falak/commit/556e75a1b60d821936ae5214a84d3a2f9df0ded5))


### Bug Fixes

* **api:** map category store sentinel errors and fix integration test category name ([47aa7d0](https://github.com/manovaspace/falak/commit/47aa7d00b685b69a2e4050e41ce0e6d25b2c342b))
* **api:** migration 00044 validates its foreign keys on a database that holds receipts ([#254](https://github.com/manovaspace/falak/issues/254)) ([9baf39a](https://github.com/manovaspace/falak/commit/9baf39a44b327cf0ae5129b52e350785aca435e6))
* audit remediation for categories auth, clipped phone rows, explicit states and API hardening ([#251](https://github.com/manovaspace/falak/issues/251)) ([170a84e](https://github.com/manovaspace/falak/commit/170a84ed392b094920bedc82499f0ad2613accd9))
* **finance:** preserve historic category names, handle 409 on update, and add action error handling ([b42041c](https://github.com/manovaspace/falak/commit/b42041cd7471eab040c7626bb3c4bdf08968bcae))
* **web:** audit wave 4 — truncation notice, semantic colours, shared date formatting, pinned picker confirm ([#253](https://github.com/manovaspace/falak/issues/253)) ([bb7194b](https://github.com/manovaspace/falak/commit/bb7194b6156a13c67be818e9202eafda60d38b9b))

## [0.19.0](https://github.com/manovaspace/falak/compare/v0.18.0...v0.19.0) (2026-11-13)


### Features

* **web:** add Storybook for Falak components ([33b0e5e](https://github.com/manovaspace/falak/commit/33b0e5e40abf1966611332c752adee43b2de78c6))
* **web:** add Storybook for Falak components ([2e05c41](https://github.com/manovaspace/falak/commit/2e05c41539337dd0d2ef2357949e566b496c149f))

## [0.18.0](https://github.com/manovaspace/falak/compare/v0.17.0...v0.18.0) (2026-11-13)


### Features

* **web:** all-modules home and navigation cleanup ([2d111a2](https://github.com/manovaspace/falak/commit/2d111a25fd2d390754e172d0a4e6ee5d43b13d39))
* **web:** full-width filter-search-sort toolbar and single create action ([f2de6c4](https://github.com/manovaspace/falak/commit/f2de6c4cab9ef7e1f7f0e3f5f4ff6e69f0843046))
* **web:** integrate EditFieldSheet for profile display name ([29a864e](https://github.com/manovaspace/falak/commit/29a864ea1026eda9ede6c058ca036ccb659ac185))
* **web:** migrate activity and reports lists to RowList and Row ([3941300](https://github.com/manovaspace/falak/commit/394130076bbe3acb447014f1e62a3156336a9270))
* **web:** migrate catalog and people lists to RowList and Row ([856413b](https://github.com/manovaspace/falak/commit/856413bbf3cd08c9121de214fcfa16485d1a467b))
* **web:** migrate inventory lists and detail rows to RowList and Row ([1d42a83](https://github.com/manovaspace/falak/commit/1d42a83316f4ebdd033533c2bf3a0d23f6d471ed))
* **web:** migrate members and settings lists to RowList and Row ([7ce7c9f](https://github.com/manovaspace/falak/commit/7ce7c9f37133cc3e9d7efb75470487177abf80ad))
* **web:** migrate pickers and sheets to RowList and Row ([7d14140](https://github.com/manovaspace/falak/commit/7d14140d77d38fd4b5705dfb15c06b24f702f0ba))
* **web:** migrate receipts to RowList and Row ([a3174c4](https://github.com/manovaspace/falak/commit/a3174c49fd355bf1de29e8adb2fdc366b7784222))
* **web:** migrate skeletons to RowList and Row ([9ae62ff](https://github.com/manovaspace/falak/commit/9ae62ff7b260413573217bb6fc2107bb368d2373))
* **web:** redesign receipts list and detail presentation ([fd41fe0](https://github.com/manovaspace/falak/commit/fd41fe057e2f78538880455a5d8d99b05d2b4c23))
* **web:** redesign receipts list and detail presentation ([b63db1d](https://github.com/manovaspace/falak/commit/b63db1dab3f4369efe08dc0e6ceb2293d7951f06))
* **web:** row lists, all-modules navigation, and profile edit sheet ([995ff65](https://github.com/manovaspace/falak/commit/995ff65a6487b694180245e4ac30990b3a785d86))


### Bug Fixes

* **falak:** audit remediation for health checks, dead code, and state machines ([21c3247](https://github.com/manovaspace/falak/commit/21c3247bb922ebd95d1a0bf6256b0aa0b1c78626))
* **falak:** audit remediation for health checks, dead code, and state machines ([497e67d](https://github.com/manovaspace/falak/commit/497e67d7a028eb8575a13e8a79ab9a7bf3260c2c))
* **web:** preserve touch-target classes on profile and receipts actions ([c9692e7](https://github.com/manovaspace/falak/commit/c9692e7de15d48952522b32cf02f3b1b63b0e2fa))
* **web:** receipts mobile rows, table alignment and detail sheet ([#242](https://github.com/manovaspace/falak/issues/242)) ([27670e5](https://github.com/manovaspace/falak/commit/27670e58d6d9c1d57d7e7a9933d12339467f1cff))

## [0.17.0](https://github.com/manovaspace/falak/compare/v0.16.0...v0.17.0) (2026-11-12)


### Features

* **web:** add AppDrawer mobile drawer component and tests ([b75fd3b](https://github.com/manovaspace/falak/commit/b75fd3be3d93373ad3fc53bad56985559315ead8))
* **web:** add ModuleHomeGrid and update module overview routes ([338dcdd](https://github.com/manovaspace/falak/commit/338dcddfe9495118e4e2b73d37c82918bdce4f46))
* **web:** add ModuleLauncher component and localization keys ([ab425f3](https://github.com/manovaspace/falak/commit/ab425f366061ff9e0a6ff024bdf0ffaea4cadd42))
* **web:** add ModuleSwitcher component and tests ([ee4aaac](https://github.com/manovaspace/falak/commit/ee4aaacbc4220aa8349f4047969e478c0c675239))
* **web:** add pinned module navigation slots and unhide locations ([405790b](https://github.com/manovaspace/falak/commit/405790b3b6e45b5f296e701d4c569334126c7241))
* **web:** implement module launcher and borderless mobile lists ([8d6fcf9](https://github.com/manovaspace/falak/commit/8d6fcf983b165724e5cd3a0dec2159ae576ae84a))
* **web:** make mobile list rows borderless with hairline dividers ([e33f113](https://github.com/manovaspace/falak/commit/e33f1130ac90e8dc9bd6d7e6763564e996b5c3fe))
* **web:** module home grid, responsive module navbar, and dense list rows ([28438aa](https://github.com/manovaspace/falak/commit/28438aa9fc98bafd41d51750409a5bfb2a1144d9))
* **web:** module-centric navigation with ModuleSwitcher and AppDrawer ([f6f2a33](https://github.com/manovaspace/falak/commit/f6f2a33d90907eb7d9e9e20a7251ac6f3f09a043))
* **web:** polish ModuleNavbar styling and format code ([f38466f](https://github.com/manovaspace/falak/commit/f38466f8e9ad1d54e2c8bf1ea54d78a160dd4c12))
* **web:** redesign item and location rows for dense phone and desktop lists ([23272e1](https://github.com/manovaspace/falak/commit/23272e179c023f70fd971b6c75d02c1368b53130))
* **web:** rewrite AppDrawer with current module header and launcher row ([c0b4d5f](https://github.com/manovaspace/falak/commit/c0b4d5fa8cdc3844d26dea26c062c5758ce9a886))
* **web:** rewrite ModuleNavbar into phone bottom bar and desktop top bar ([63ed4e2](https://github.com/manovaspace/falak/commit/63ed4e2a7d948b276c50c2de51a5943f81dde3f3))
* **web:** streamline items page chrome, collapse toolbar and add location url state ([872e9d8](https://github.com/manovaspace/falak/commit/872e9d8311d6341b61bbd93ebb55e04dac67c756))
* **web:** wire ModuleLauncher in shell, replace ModuleSwitcher, and cleanup dead code ([88b0b04](https://github.com/manovaspace/falak/commit/88b0b045d5b00a2c13b0ff99a866f8502a8766e6))
* wire location filter in items API and filter sheet ([e97bb7c](https://github.com/manovaspace/falak/commit/e97bb7c9138e9cbc85729ab5b95239b4b73afa66))


### Bug Fixes

* **api:** align postgres parameter indexing between itemListSource and itemStatusPredicate ([6ecedc8](https://github.com/manovaspace/falak/commit/6ecedc823862eaa5b35bbcbe1d9d8b5a967fe0ee))
* use NO FORCE RLS and safe policies for cross-tenant readers ([1c160c8](https://github.com/manovaspace/falak/commit/1c160c871223533cea65536996c2fe26828d0f7c))
* use NO FORCE RLS and safe policies for cross-tenant readers ([c89f9c9](https://github.com/manovaspace/falak/commit/c89f9c924b6511b1d11c998dd456f17db311db06))
* **web:** enable pointer events and elevation for mobile header dropdown ([a2ecfb2](https://github.com/manovaspace/falak/commit/a2ecfb2b9cbfa5f322a81791d19d5e33bb29229d))
* **web:** enable pointer events and elevation for mobile header dropdown ([08a5f93](https://github.com/manovaspace/falak/commit/08a5f93f339059671420424f57f35f4e70dcacfc))
* **web:** isolate scroll within module switcher and constrain viewport height ([2705311](https://github.com/manovaspace/falak/commit/2705311d210ffe2f4828fe739511c94e14423536))
* **web:** isolate scroll within module switcher and constrain viewport height ([cd7120e](https://github.com/manovaspace/falak/commit/cd7120e475b5c1b682b9ddb664f457e9e11f5044))


### Code Refactoring

* **web:** switch AppShell to module-centric layout with ModuleSwitcher and AppDrawer ([21018b8](https://github.com/manovaspace/falak/commit/21018b84d5cd6ed6793125fcd5fe547cf1833eec))

## [0.16.0](https://github.com/manovaspace/falak/compare/v0.15.0...v0.16.0) (2026-11-10)


### Features

* **api:** enforce plan limits across launcher, identity, inventory and receipts ([0659d3a](https://github.com/manovaspace/falak/commit/0659d3ab55ce986638fc3aee91aaca1d07aff6eb))
* **api:** enforce plan limits across launcher, identity, inventory and receipts ([408834f](https://github.com/manovaspace/falak/commit/408834f2ace27245b1eadc690f90af68042a0fcd))
* **console:** implement platform staff administration console and API ([9aa7765](https://github.com/manovaspace/falak/commit/9aa77650c064393eeb343c70b017f23d47b5d89c))
* **console:** implement platform staff administration console and API ([a66659a](https://github.com/manovaspace/falak/commit/a66659a77419aa5a595cd0dd2cc008578a753434))
* **identity:** add public and signed invitation proxy endpoints and hash routing ([d0dc6f3](https://github.com/manovaspace/falak/commit/d0dc6f34264091f51ba0d5ca47eb111a51a89d5d))
* **identity:** add public and signed invitation proxy endpoints and hash routing ([1e38a8e](https://github.com/manovaspace/falak/commit/1e38a8e3c0a51ffa4492745616d1a833bacfbcf3))
* **web:** implement organization members management and invite interface ([21af459](https://github.com/manovaspace/falak/commit/21af4593b588ad4a3472bdf2287a212611bb84f8))
* **web:** implement organization members management and invite interface ([a56b28b](https://github.com/manovaspace/falak/commit/a56b28bf2ea39a4d9ed4ea581ddf5b37a9227da8))
* **web:** module navbars and stocks catalog cleanup ([b59a2e7](https://github.com/manovaspace/falak/commit/b59a2e78c78902e3211661ca58c27847d68bfe0d))
* **web:** remove entrance navbar, add module navbar, and clean up catalog tabs ([80b46d2](https://github.com/manovaspace/falak/commit/80b46d255b8586f9cf8ff901994d28640028f449))


### Bug Fixes

* **api:** format staff dto with gofmt ([fa9419a](https://github.com/manovaspace/falak/commit/fa9419ad0965747ff8eb1249469736c39dcc5c3c))
* **api:** handle close errors in deferred cleanup for linter compliance ([351507b](https://github.com/manovaspace/falak/commit/351507baf7d7520de8123a9ddd4f99644e4e88ca))
* **api:** optimize movement batch queries, add db security indexes, and standardize error envelopes ([cec2144](https://github.com/manovaspace/falak/commit/cec214496192491b54c9dee217c0bd9821fbf1eb))
* **provisioning:** detect insert via xmax to avoid duplicate audit rows on replay ([027191d](https://github.com/manovaspace/falak/commit/027191d7d5d0442e6989d1d68911057da1674a5f))
* **web:** resolve @manovaspace/ui 1.3.0 in lockfile ([a989edc](https://github.com/manovaspace/falak/commit/a989edc307a6ff470bb997f113eac190eea19907))


### Code Refactoring

* **web:** consolidate inventory navigation to 5 visible sections ([6197508](https://github.com/manovaspace/falak/commit/61975086f11a2ab02e1678b8159d6f2d91d5fee2))
* **web:** streamline module navbar and clean up rail module links ([80a5c49](https://github.com/manovaspace/falak/commit/80a5c49dc517d23452b24dc6434f4f4f700a2057))

## [0.15.0](https://github.com/manovaspace/falak/compare/v0.14.0...v0.15.0) (2026-11-09)


### Features

* **api:** module catalog, owner toggles and upgrade requests ([86ef124](https://github.com/manovaspace/falak/commit/86ef1248aec79827a7a0c2b73ad70570ab5ff473))
* **api:** module catalog, owner toggles and upgrade requests ([370cd8b](https://github.com/manovaspace/falak/commit/370cd8b52314a05b99d52c2f986ff6d810d4312c)), closes [#180](https://github.com/manovaspace/falak/issues/180)
* **web:** module manifests, new routes and the shell ([8039b5e](https://github.com/manovaspace/falak/commit/8039b5e4e70e1c9801d10f11e98ef38407c0bd30))
* **web:** new shell, workspace home and review fixes ([89d0c82](https://github.com/manovaspace/falak/commit/89d0c828d131cfd0ed2ebe47c3d0c9a35a91370a))
* **web:** new shell, workspace home and review fixes ([422a6e2](https://github.com/manovaspace/falak/commit/422a6e21cf91c06d35f9718f2953988331f0f336))


### Bug Fixes

* **api:** module switching is an owner permission; document the module routes ([b9d9e2f](https://github.com/manovaspace/falak/commit/b9d9e2f59d41f090add6a3f0ffcd94bd885e757e)), closes [#180](https://github.com/manovaspace/falak/issues/180)


### Code Refactoring

* **api:** move the launcher handler out of entitlements ([9c39024](https://github.com/manovaspace/falak/commit/9c390244e5879d0651388c1f3f834cb3373c311a)), closes [#180](https://github.com/manovaspace/falak/issues/180)

## [0.14.0](https://github.com/manovaspace/falak/compare/v0.13.0...v0.14.0) (2026-11-09)


### Features

* **api:** member directory and member administration ([9a3a47d](https://github.com/manovaspace/falak/commit/9a3a47da3729125ef209bce07fa8b36a7d7eb366))
* **api:** member directory and member administration ([a3bdaeb](https://github.com/manovaspace/falak/commit/a3bdaeb16a53d673334d57a47d33a76447b100d4)), closes [#181](https://github.com/manovaspace/falak/issues/181)
* **api:** plan catalog and tenant subscriptions ([07a8cfc](https://github.com/manovaspace/falak/commit/07a8cfc4c2f0a45cd574b121d291eb9ce619fcd8))
* **api:** plan catalog and tenant subscriptions ([2ccc14c](https://github.com/manovaspace/falak/commit/2ccc14c555955672f9e5dadd54a3eb786c9cb327))
* **api:** plan commands, a default plan on provisioning and the plan in the session ([9654ca1](https://github.com/manovaspace/falak/commit/9654ca1e5457da8261fe5c0959ead72d26e91d8d))
* **api:** plan commands, a default plan on provisioning and the plan in the session ([90bb4cb](https://github.com/manovaspace/falak/commit/90bb4cbf254856b0eed5ca71b5929190b88cda0d)), closes [#178](https://github.com/manovaspace/falak/issues/178)


### Bug Fixes

* **api:** bigint plan limits and a rollback-only role in the RLS test ([64dc3f3](https://github.com/manovaspace/falak/commit/64dc3f36ebff6c660c2ba85ab8f3e4cfa65a28b8)), closes [#178](https://github.com/manovaspace/falak/issues/178)
* **web:** drop the false "stored only in this browser" People warning ([b9acc09](https://github.com/manovaspace/falak/commit/b9acc090662cb66aa8877d60c2cd9dd08fe0f55f))
* **web:** drop the false "stored only in this browser" People warning ([d566fec](https://github.com/manovaspace/falak/commit/d566fecd494f7330e93f6cf5c8611b5ebf6d75b5)), closes [#195](https://github.com/manovaspace/falak/issues/195)
* **web:** show the released version instead of a hard-coded 0.1.0 ([c447b1f](https://github.com/manovaspace/falak/commit/c447b1f2f0db73b366435f4832b7312043b93487))
* **web:** show the released version instead of a hard-coded 0.1.0 ([2fbacb4](https://github.com/manovaspace/falak/commit/2fbacb4b414bcc4f98a1a5a6c5bd3f137f6659c4)), closes [#196](https://github.com/manovaspace/falak/issues/196)


### Code Refactoring

* **web:** move to @manovaspace/ui 1.3 and use the kit search input ([5360351](https://github.com/manovaspace/falak/commit/5360351c4ef53aedfd69b7f336378e6d9151cc02))
* **web:** move to @manovaspace/ui 1.3 and use the kit search input ([3833a6e](https://github.com/manovaspace/falak/commit/3833a6eb39e7263ef24683d92397c5e0297b4ff4)), closes [#184](https://github.com/manovaspace/falak/issues/184)

## [0.13.0](https://github.com/manovaspace/falak/compare/v0.12.0...v0.13.0) (2026-11-08)


### ⚠ BREAKING CHANGES

* **db:** identity.user_roles no longer exists; a binary from before falak#168 cannot run against this schema.
* env vars, cookie, database/role names, binary names and the deploy gate service name change; follow the cutover in DEPLOYMENT.md.

### Features

* **api:** rate limit sign-in per client address and per identifier ([c07671f](https://github.com/manovaspace/falak/commit/c07671f8217a2052a685692d1ee8ae7d33fdd4c2))
* **db:** drop the legacy identity.user_roles table (00038) ([85b1eae](https://github.com/manovaspace/falak/commit/85b1eaecfc3d7fc9e928bd8bb9ccbe50acbde82e))
* **db:** run the demo API as the non-owner role falak_app ([6e59274](https://github.com/manovaspace/falak/commit/6e5927403b7fbf73ba6e5de3ba0dcf093a923daa))
* **db:** run the demo API as the non-owner role falak_app ([9dca013](https://github.com/manovaspace/falak/commit/9dca01375bd3e12510a06e9de42ea92a0815f98b))
* **identity:** revoke the refresh token on logout ([418b7b4](https://github.com/manovaspace/falak/commit/418b7b4d4d1e68f004a5d799e069de7f20d4de5a))
* **identity:** revoke the refresh token on logout ([87db726](https://github.com/manovaspace/falak/commit/87db726fc9009a96147d229392cea41ede71ab9b))
* **web:** move the Fryto demo to the Falak tenant hosts ([486f287](https://github.com/manovaspace/falak/commit/486f287f82ff8cfbaefed7b7462ca8d366ab3ca7))
* **web:** move the Fryto demo to the Falak tenant hosts ([c6562af](https://github.com/manovaspace/falak/commit/c6562afb01f24c1647ce931280eaee5f85391e80))


### Bug Fixes

* **api:** gate demo deploys on /readyz, size the pool, drain the outbox ([febb611](https://github.com/manovaspace/falak/commit/febb6117cced22eece2461263b21a709c5b7a2b0))
* **api:** gate demo deploys on /readyz, size the pool, drain the outbox ([71434db](https://github.com/manovaspace/falak/commit/71434dbe8764dd8c2d3427622f8426d33cab4e9b))
* **api:** hide internal errors, revoke refresh token on logout, add server timeouts ([03d0414](https://github.com/manovaspace/falak/commit/03d0414693315285015094a03243966b435c21d4))
* **api:** log every outbox batch error ([5709e5f](https://github.com/manovaspace/falak/commit/5709e5f058cfa17f9ad89ae1638ea044bc25b28e))
* **api:** sign-in rate limits, logout revocation, no leaked errors, timeouts ([8d7e1be](https://github.com/manovaspace/falak/commit/8d7e1be143551b6f75c825f27e8f60a401a80e1c))
* **deploy:** drop the old ADR-006 host port binds ([3a42ed4](https://github.com/manovaspace/falak/commit/3a42ed4a21152d1c9cd2a9cc7fac66c34db3ea88))
* **deploy:** drop the old ADR-006 host port binds ([fbc7abe](https://github.com/manovaspace/falak/commit/fbc7abe01868da0428aafa87b8f0720778f054a9))
* **deps:** update github.com/aws/aws-sdk-go-v2/config to v1.33.14 on current main ([92a90f6](https://github.com/manovaspace/falak/commit/92a90f6ce651428a8246d8eaf35b659227104cdc))
* **identity:** forward the resolved client IP to the auth gateway ([1d22a61](https://github.com/manovaspace/falak/commit/1d22a615143c24faac883394c7638d5fa256f99a))
* **identity:** forward the resolved client IP to the auth gateway ([edf43e2](https://github.com/manovaspace/falak/commit/edf43e2adeb556da3ff863bc12512ff01c24e9a3))
* move Falak into its ADR-058 port block (10100-10149) ([c1bb451](https://github.com/manovaspace/falak/commit/c1bb45111b5f6651b706aafa84136aeeccfe747b))
* move Falak into its ADR-058 port block (10100-10149) ([f5209cd](https://github.com/manovaspace/falak/commit/f5209cdfde36be6c5abd1285cd52e683db2cc58c))


### Code Refactoring

* **identity:** stop reading and writing identity.user_roles ([116e369](https://github.com/manovaspace/falak/commit/116e3691d9093964d67c1e7aff66fac28c2e0a0f))
* **identity:** stop reading and writing identity.user_roles ([3a8eae4](https://github.com/manovaspace/falak/commit/3a8eae4a0d0e2447713cf610dfaceea1e00f56e5))
* rename the product from Fryto Ops to Falak ([d909dd8](https://github.com/manovaspace/falak/commit/d909dd845dc97319242909763d11afc6e858686c))

## [0.12.0](https://github.com/manovaspace/falak/compare/v0.11.1...v0.12.0) (2026-11-07)


### Features

* **api:** public tenant lookup and sign-in branding ([b10edec](https://github.com/manovaspace/falak/commit/b10edecf28ae04dc9a487900937ccd36fcf1b3c6))
* **people:** payroll and KPI records on the API, as a subscribed module ([8ac8ce3](https://github.com/manovaspace/falak/commit/8ac8ce3d3690c5bdb6aabf4aa8c8de88f4f0f9e6))
* **people:** store payroll and KPI records on the API as a subscribed module ([0d071ad](https://github.com/manovaspace/falak/commit/0d071ad3a6bcea2f3853021714f9e6f2d3b9f0a3))
* **provisioning:** make the creator of a new organization its first owner ([edb0820](https://github.com/manovaspace/falak/commit/edb0820a457ec2c54e87a5626dc9bade7874938d))
* **provisioning:** make the creator of a new organization its first owner ([5aa82b0](https://github.com/manovaspace/falak/commit/5aa82b055b0c81199093b95ee4b14d92f4c9ac07)), closes [#142](https://github.com/manovaspace/falak/issues/142)
* tenant entry — public tenant lookup, tenant hosts and a branded sign-in ([9874b43](https://github.com/manovaspace/falak/commit/9874b43ff091f0c316743ec042a59a91671b26e0))
* **web:** tenant hosts with a branded sign-in and a membership check ([2170c00](https://github.com/manovaspace/falak/commit/2170c00b28fb2a5c6b2352f368675cfbda774d1d))


### Bug Fixes

* **ci:** run the demo deploy job on GitHub-hosted runners ([2f75509](https://github.com/manovaspace/falak/commit/2f75509130e339b0ebaa8cfc01067a56ab3d090f))
* **ci:** run the demo deploy job on GitHub-hosted runners ([31748be](https://github.com/manovaspace/falak/commit/31748be7a1d5c9433549a501bb3a4ff118207b32))
* **tenancy:** remove the built-in Fryto organization and default fallback off ([b7f7f89](https://github.com/manovaspace/falak/commit/b7f7f8964f0b9b786356753f0fc0af7c8a74654b))
* **tenancy:** remove the built-in Fryto organization and default fallback off ([9677ee6](https://github.com/manovaspace/falak/commit/9677ee618f8cd554c874909bc7ff0d71284d2dd6)), closes [#144](https://github.com/manovaspace/falak/issues/144)


### Reverts

* **ci:** restore CI_RUNNER for the demo deploy job ([1986f75](https://github.com/manovaspace/falak/commit/1986f750e7a4746e789d4de6bdcf7264644e2992))
* **ci:** restore CI_RUNNER for the demo deploy job ([b31601b](https://github.com/manovaspace/falak/commit/b31601b6d49086b510f498a0956f27ff6edf0e19))

## [0.11.1](https://github.com/manovaspace/falak/compare/v0.11.0...v0.11.1) (2026-11-06)


### Bug Fixes

* **identity:** scope advisory lock 812441 by tenant ([#131](https://github.com/manovaspace/falak/issues/131)) ([d941cdc](https://github.com/manovaspace/falak/commit/d941cdca349422a7849156d246bdb329f5b8219f)), closes [#120](https://github.com/manovaspace/falak/issues/120)
* **inventory:** prevent deactivating catalog items with non-zero stock balance ([#134](https://github.com/manovaspace/falak/issues/134)) ([c670df0](https://github.com/manovaspace/falak/commit/c670df0501dd7faacd6ba56a2e0fec6783d046de)), closes [#121](https://github.com/manovaspace/falak/issues/121)
* **inventory:** validate waste reasons against active database reasons instead of hardcoded switch ([#139](https://github.com/manovaspace/falak/issues/139)) ([c11d12f](https://github.com/manovaspace/falak/commit/c11d12f051de4ddda362f394fc750f324e0c597b))
* **receipts:** guard against integer parse overflow in payment derivation ([#133](https://github.com/manovaspace/falak/issues/133)) ([01c476a](https://github.com/manovaspace/falak/commit/01c476a4fc8cbcd266f4f093069cd597d8c10673)), closes [#128](https://github.com/manovaspace/falak/issues/128)
* **web:** account for safe-area-inset-bottom in mobile bottom navigation ([#135](https://github.com/manovaspace/falak/issues/135)) ([1fcc44c](https://github.com/manovaspace/falak/commit/1fcc44c6b559231adca974f0b411450246d98bc4)), closes [#125](https://github.com/manovaspace/falak/issues/125)
* **web:** add loading skeleton to reports page to eliminate flash of empty state ([#137](https://github.com/manovaspace/falak/issues/137)) ([de59011](https://github.com/manovaspace/falak/commit/de590119d52e88983edb5dd6e9a52cb6b6711c4c)), closes [#127](https://github.com/manovaspace/falak/issues/127)
* **web:** add root and ops error boundaries to catch uncaught render errors ([#138](https://github.com/manovaspace/falak/issues/138)) ([5a2fe49](https://github.com/manovaspace/falak/commit/5a2fe49ef4b940692fd18ccd581e27083fe91135)), closes [#123](https://github.com/manovaspace/falak/issues/123)
* **web:** fix memoization in useAdaptiveList and normalize CatalogPage search ([#136](https://github.com/manovaspace/falak/issues/136)) ([1e35141](https://github.com/manovaspace/falak/commit/1e35141c7aeb55d9ffa9509137abcd89359521b1)), closes [#126](https://github.com/manovaspace/falak/issues/126) [#129](https://github.com/manovaspace/falak/issues/129)
* **web:** wrap CatalogEntryDialog in ResponsiveSheet for focus trap and restoration ([#140](https://github.com/manovaspace/falak/issues/140)) ([39b4205](https://github.com/manovaspace/falak/commit/39b42053f291a9f8f1a06979ae6a7fa21a8a2766)), closes [#124](https://github.com/manovaspace/falak/issues/124)

## [0.11.0](https://github.com/manovaspace/falak/compare/v0.10.1...v0.11.0) (2026-11-06)


### Features

* **deploy:** add Caddyfile for split inventory and finance processes ([58806a2](https://github.com/manovaspace/falak/commit/58806a2cac6180cb33752cd740fc51b1f5f62a83))
* **deploy:** add Caddyfile for split inventory and finance processes ([f49556b](https://github.com/manovaspace/falak/commit/f49556b40e44e12faf1c98c64fc59b8b6ee45c32))
* **metering:** implement ADR-055 billable usage metering and org projection ([84b9798](https://github.com/manovaspace/falak/commit/84b9798d46d488fe5199f4aa38a5ca150f3fa76e))
* **metering:** implement ADR-055 billable usage metering and org projection (closes [#94](https://github.com/manovaspace/falak/issues/94)) ([2ee49e8](https://github.com/manovaspace/falak/commit/2ee49e85a236a093473bb9b6e23d00816f4d44d4))
* **modules:** enforce ADR-052 module boundaries and ADR-053 tenant field configuration ([fe81711](https://github.com/manovaspace/falak/commit/fe817116640fd6c6053f57cee3b56fb7603f4d97))
* **modules:** enforce ADR-052 module boundaries and ADR-053 tenant field configuration (closes [#93](https://github.com/manovaspace/falak/issues/93)) ([bfd9743](https://github.com/manovaspace/falak/commit/bfd9743050dadeb263e05e9424de4c7fde96189f))
* rebrand to falak and update go module path ([88b0376](https://github.com/manovaspace/falak/commit/88b0376516cd00f250b71d3d404961706664deac))
* rebrand to falak and update go module path to github.com/manovaspace/falak/apps/api ([a40e7ff](https://github.com/manovaspace/falak/commit/a40e7ff5a7280b0f193ac0bb049f7d565c11e142))
* **receipts:** emit ADR-048 payments.* lifecycle events through outbox ([9c46fe9](https://github.com/manovaspace/falak/commit/9c46fe937f3e52f99620fc665b74b143a4633598))
* **receipts:** emit ADR-048 payments.* lifecycle events through outbox ([1e65a4d](https://github.com/manovaspace/falak/commit/1e65a4d6a8a4b8169f2654c06d8a96e8ad1fad13)), closes [#92](https://github.com/manovaspace/falak/issues/92)


### Bug Fixes

* **ci:** restrict go-integration to workflow_dispatch (closes [#99](https://github.com/manovaspace/falak/issues/99)) ([9fdff8e](https://github.com/manovaspace/falak/commit/9fdff8e82745de6f8fcf2bd0cad74d1ce652cc5d))
* **ci:** restrict go-integration to workflow_dispatch and update demo repo guard (closes [#99](https://github.com/manovaspace/falak/issues/99)) ([4c087ed](https://github.com/manovaspace/falak/commit/4c087ed53de5e66733b14f14a782f85a69b09784))
* **migrations:** add squawk ignores for 00033 RLS policies and table operations ([7805873](https://github.com/manovaspace/falak/commit/7805873e843ed0bf5f70b0f94098897c73942fe4))

## [0.10.1](https://github.com/manovaspace/fryto-ops/compare/v0.10.0...v0.10.1) (2026-11-05)


### Bug Fixes

* **auth:** bind the only organization at sign-in and embed tzdata ([5b67b4a](https://github.com/manovaspace/fryto-ops/commit/5b67b4ab911083e6c7e7b5768309cd1ad3dcd15f))
* **auth:** bind the only organization at sign-in and embed tzdata ([239571d](https://github.com/manovaspace/fryto-ops/commit/239571dce1cdd8596534cd0d4e7633dd5be6daea))
* **deps:** align @manovaspace/ui to ^1.2.0 ([f24cf91](https://github.com/manovaspace/fryto-ops/commit/f24cf912a2a705f3a0cf5d343a667c73cb78842d))
* **deps:** align @manovaspace/ui to ^1.2.0 ([058e06b](https://github.com/manovaspace/fryto-ops/commit/058e06bbd91be377fde8f87627050f7451fa835a))

## [0.10.0](https://github.com/manovaspace/fryto-ops/compare/v0.9.0...v0.10.0) (2026-11-04)


### Features

* **receipts:** publish payment events through a transactional outbox ([#86](https://github.com/manovaspace/fryto-ops/issues/86)) ([bf9489b](https://github.com/manovaspace/fryto-ops/commit/bf9489b06834cf343a994f95192e0317b237aaaa))


### Bug Fixes

* **demo:** keep the all-in-one fallback off the event bus ([#91](https://github.com/manovaspace/fryto-ops/issues/91)) ([6e3cd39](https://github.com/manovaspace/fryto-ops/commit/6e3cd393049a9cd49246205e27c78569fc9b4ffb))
* **demo:** let env_file own the bus settings, not compose defaults ([#89](https://github.com/manovaspace/fryto-ops/issues/89)) ([7d8a05a](https://github.com/manovaspace/fryto-ops/commit/7d8a05ad1a6449d4e9db5f547e4618a4f398c742))

## [0.9.0](https://github.com/manovaspace/fryto-ops/compare/v0.8.0...v0.9.0) (2026-11-04)


### Features

* **demo:** ship and run the split services ([13cc55d](https://github.com/manovaspace/fryto-ops/commit/13cc55d207fa0474a33916aba770f9dc3aaf47bd))
* **demo:** ship and run the split services ([f73e661](https://github.com/manovaspace/fryto-ops/commit/f73e6612f51147d926667348baae617a8f14b1fd))

## [0.8.0](https://github.com/manovaspace/fryto-ops/compare/v0.7.0...v0.8.0) (2026-11-03)


### Features

* **api:** default tenancy fallback to off now that W01 ships ([#84](https://github.com/manovaspace/fryto-ops/issues/84)) ([75a51d6](https://github.com/manovaspace/fryto-ops/commit/75a51d60e5abf5b07ba3e4334dc791b7aeeaf872))

## [0.7.0](https://github.com/manovaspace/fryto-ops/compare/v0.6.0...v0.7.0) (2026-11-03)


### Features

* **identity:** add the owner role and the last-owner guard ([#83](https://github.com/manovaspace/fryto-ops/issues/83)) ([c6474f1](https://github.com/manovaspace/fryto-ops/commit/c6474f1cd33f6ec7c9499ef33dd68f4de04f3d6c))


### Code Refactoring

* **web:** use the kit WorkspaceSwitcher for organization switching ([#81](https://github.com/manovaspace/fryto-ops/issues/81)) ([5ba6c5b](https://github.com/manovaspace/fryto-ops/commit/5ba6c5b15f901dccf14b4bc4c425eeaf0d765112))

## [0.6.0](https://github.com/manovaspace/fryto-ops/compare/v0.5.0...v0.6.0) (2026-11-03)


### Features

* **api:** grant the application role DML on the tenant schemas ([#80](https://github.com/manovaspace/fryto-ops/issues/80)) ([83c2127](https://github.com/manovaspace/fryto-ops/commit/83c2127b1965281c0cfdc93b228d365796d03503))
* **api:** make org_id mandatory and enable row-level security ([#76](https://github.com/manovaspace/fryto-ops/issues/76)) ([7beb263](https://github.com/manovaspace/fryto-ops/commit/7beb263860e93840a320a7ac70726c1522d8e26d))

## [0.5.0](https://github.com/manovaspace/fryto-ops/compare/v0.4.0...v0.5.0) (2026-11-03)


### Features

* **web:** organization session, picker and module-aware navigation ([#74](https://github.com/manovaspace/fryto-ops/issues/74)) ([8506075](https://github.com/manovaspace/fryto-ops/commit/8506075942077cc8737ef2b419e3db44384b60e8))
* **web:** roles, assignments and audit screens ([#77](https://github.com/manovaspace/fryto-ops/issues/77)) ([c8139d1](https://github.com/manovaspace/fryto-ops/commit/c8139d1de957730f856c024c9fc75b3bd68ee6e6))
* **web:** tenant branding screen and theming ([#78](https://github.com/manovaspace/fryto-ops/issues/78)) ([f3dcbd5](https://github.com/manovaspace/fryto-ops/commit/f3dcbd5b2386f89515bc171bb5da8b11440da08d))

## [0.4.0](https://github.com/manovaspace/fryto-ops/compare/v0.3.0...v0.4.0) (2026-11-03)


### Features

* **branding:** tenant logo, icon and brand color settings ([#72](https://github.com/manovaspace/fryto-ops/issues/72)) ([16b6d9e](https://github.com/manovaspace/fryto-ops/commit/16b6d9e0ef24c544693a7568d74f01694473425f))
* **entitlements:** per-organization module entitlements ([#66](https://github.com/manovaspace/fryto-ops/issues/66)) ([0909129](https://github.com/manovaspace/fryto-ops/commit/0909129b2095765dcc7fec475f8a8a8a432db2ca))
* **identity:** audit every access change in the same transaction ([#71](https://github.com/manovaspace/fryto-ops/issues/71)) ([0fdbc6a](https://github.com/manovaspace/fryto-ops/commit/0fdbc6a68b5b191c6d0cca06dafaaa402f96de6a))
* **identity:** custom roles, assignment API and the escalation guard ([#68](https://github.com/manovaspace/fryto-ops/issues/68)) ([20a67fb](https://github.com/manovaspace/fryto-ops/commit/20a67fb3d87303e28c33445d9c033a09e5feb74f))
* **identity:** list organizations and select one through the Fryto API ([#73](https://github.com/manovaspace/fryto-ops/issues/73)) ([580a83f](https://github.com/manovaspace/fryto-ops/commit/580a83fc1fd94be3771e21a461b016b060646f3d))
* **identity:** location-scoped role assignments ([#65](https://github.com/manovaspace/fryto-ops/issues/65)) ([b212fab](https://github.com/manovaspace/fryto-ops/commit/b212fab54eac4867ee796a4830edceb85df0c0b4))
* **identity:** move roles to organization data on authorization v2 ([#62](https://github.com/manovaspace/fryto-ops/issues/62)) ([2558b2e](https://github.com/manovaspace/fryto-ops/commit/2558b2e0ef438f21e4ad339803e0a1e619437c86))
* **observability:** org and subject attributes on every request log line and span ([#70](https://github.com/manovaspace/fryto-ops/issues/70)) ([8dc737e](https://github.com/manovaspace/fryto-ops/commit/8dc737e34ed7f9082e531551ddac692af4b4e9a7))
* **provisioning:** provision organizations from Orbit Auth events ([#67](https://github.com/manovaspace/fryto-ops/issues/67)) ([aa704c8](https://github.com/manovaspace/fryto-ops/commit/aa704c82f718f6c72600718e1bb27906c8b18b0f))

## [0.3.0](https://github.com/manovaspace/fryto-ops/compare/v0.2.1...v0.3.0) (2026-11-02)


### Features

* **api:** add org_id to tenant tables and backfill the Fryto organization ([#55](https://github.com/manovaspace/fryto-ops/issues/55)) ([d7c02d3](https://github.com/manovaspace/fryto-ops/commit/d7c02d3fd8ad2efca9757e20a957faab98dc8ff1))
* **api:** carry the request's organization into every transaction ([#57](https://github.com/manovaspace/fryto-ops/issues/57)) ([318e3eb](https://github.com/manovaspace/fryto-ops/commit/318e3ebf5ad09bd7c4e1c75368a2c9a2cde31f1d))
* **api:** scope inventory, item-logo and identity queries by organization ([#61](https://github.com/manovaspace/fryto-ops/issues/61)) ([2a9dd41](https://github.com/manovaspace/fryto-ops/commit/2a9dd41231dc84b14f8863c6312113c163cc8ee3))
* **ci:** deploy the web app to Vercel through GitHub Actions ([#58](https://github.com/manovaspace/fryto-ops/issues/58)) ([2eff930](https://github.com/manovaspace/fryto-ops/commit/2eff9302828ece7ca95563ebfc016e64037fad94))
* **receipts:** scope every receipts query by organization ([#59](https://github.com/manovaspace/fryto-ops/issues/59)) ([6bb59c4](https://github.com/manovaspace/fryto-ops/commit/6bb59c40230e2052883268e7fc070fdbe3d33417))

## [0.2.1](https://github.com/manovaspace/fryto-ops/compare/v0.2.0...v0.2.1) (2026-11-02)


### Code Refactoring

* **web:** name product components apart from kit exports ([#51](https://github.com/manovaspace/fryto-ops/issues/51)) ([50f560c](https://github.com/manovaspace/fryto-ops/commit/50f560c0972e263fc03c70f4b59af1cc6554337d))

## [0.2.0](https://github.com/manovaspace/fryto-ops/compare/v0.1.0...v0.2.0) (2026-11-02)


### ⚠ BREAKING CHANGES

* **inventory:** run as a separate service behind its own schema ([#41](https://github.com/manovaspace/fryto-ops/issues/41))
* **identity:** run as a separate service behind its own schema ([#40](https://github.com/manovaspace/fryto-ops/issues/40))
* **receipts:** run as a separate service behind its own schema ([#39](https://github.com/manovaspace/fryto-ops/issues/39))

### Features

* account names, optional receipt photos, and filter sheet polish ([09ea09e](https://github.com/manovaspace/fryto-ops/commit/09ea09e833d345cd47798f9aed93370ba97e19f4))
* add Coolify Docker deploy for fryto-ops.manova.space ([6a10032](https://github.com/manovaspace/fryto-ops/commit/6a10032c36a1cfc62f01e7f78eaa1a59aaa1e5b3))
* add demo story and QA seed playlists ([62f8e67](https://github.com/manovaspace/fryto-ops/commit/62f8e678433a0ee987bdbb94f607fcc4314ff999))
* add task_file ([8a3ac52](https://github.com/manovaspace/fryto-ops/commit/8a3ac524d63cf839357726aa4ed79ee7d2a171ed))
* add toast/AlertDialog feedback and shell back navigation ([8637765](https://github.com/manovaspace/fryto-ops/commit/86377657bf02770796f55be65f13926373d4741d))
* **admin:** build hierarchy editors for locations and categories with storage capability ([fa08dd1](https://github.com/manovaspace/fryto-ops/commit/fa08dd106b7a70a003efce71997cd0bc4c46eb09))
* **api:** add Go Fiber versioning middleware and /meta/version endpoint ([d9a0f2f](https://github.com/manovaspace/fryto-ops/commit/d9a0f2ff84704b15e731540a8f60b84507f90e26))
* **api:** add movement summary endpoint for reports ([23451ba](https://github.com/manovaspace/fryto-ops/commit/23451ba507ca3909917f09ef58f3999b846ee707))
* **api:** add receipt payment ledger schema ([dcfad52](https://github.com/manovaspace/fryto-ops/commit/dcfad526c50b8695a03747a75fc7b804af2b429f))
* **api:** derive receipt paid, remaining, status and overdue ([c12f9c8](https://github.com/manovaspace/fryto-ops/commit/c12f9c87f0d9ae9e51b00b756f25747c119b4baf))
* **api:** fallback to dev JWKS when orbit auth is unreachable ([ea7a6fa](https://github.com/manovaspace/fryto-ops/commit/ea7a6fa3b2ddcf10b6f08aacc706c47fa2f33cd2))
* **api:** item status, stock sorts and location search ([2abbe02](https://github.com/manovaspace/fryto-ops/commit/2abbe025d00953be1b2a648de5aa2e24d85d4851))
* **api:** Persian-aware fuzzy list search ([3dac777](https://github.com/manovaspace/fryto-ops/commit/3dac7772af128e85fc28d0ad23b7a5e678a31a1e))
* **api:** publish receipt payment contract ([e73f657](https://github.com/manovaspace/fryto-ops/commit/e73f657c346f488884835e1194c880f842458b6f))
* **api:** receipts overdue filter and value sorts ([4791440](https://github.com/manovaspace/fryto-ops/commit/479144030ad94cb5afaacacbbe71630cdc5dc78a))
* **api:** record an initial payment when creating a receipt ([ed5b123](https://github.com/manovaspace/fryto-ops/commit/ed5b1233454ade654c7a945f99bbe9a1245a25f0))
* **api:** record and void receipt payments ([6b340af](https://github.com/manovaspace/fryto-ops/commit/6b340af10380b3c98df055acf1cdee7f10e5d197))
* **api:** report operation totals beside ledger rows ([92b74df](https://github.com/manovaspace/fryto-ops/commit/92b74dfb32d43e21f56f740e685170e01b63f34b))
* **api:** seed a large-restaurant demo catalog and stock history ([f0d1add](https://github.com/manovaspace/fryto-ops/commit/f0d1addaa1f01fbcf4f3841a32a3808d55c7fa40))
* **api:** serve item logos and record reason codes on batch movements ([853bf10](https://github.com/manovaspace/fryto-ops/commit/853bf10111c087296ae34eb6e4b59a47b4da946a))
* **auth:** PIN gate + role guards (T4.1) ([7c751a2](https://github.com/manovaspace/fryto-ops/commit/7c751a2c953957cd995e405a111ae13ed6be0e36))
* **auth:** PIN gate with role home and catalog write guards ([7b6fc84](https://github.com/manovaspace/fryto-ops/commit/7b6fc84ad3603afb87cabba1f0eb8badd867ee55))
* **auth:** refactor SystemAdmin to Developer and compact fast login buttons ([f4a204d](https://github.com/manovaspace/fryto-ops/commit/f4a204dbeb50d983c9e28fa14a074896d7d2d76e))
* **auth:** replace PIN gate with persona picker ([f561e97](https://github.com/manovaspace/fryto-ops/commit/f561e97a4da03218064faa8c0b5cf0737554eb79))
* **catalog:** item CRUD UI (T1.2) ([3b66de9](https://github.com/manovaspace/fryto-ops/commit/3b66de907c4be2dd75152909e17da5ace528149b))
* **catalog:** item list/create/edit with soft deactivate ([dd5370c](https://github.com/manovaspace/fryto-ops/commit/dd5370c4272517b8d03a6ac5d57c4e893ddf78a9))
* complete Fryto Ops backend persistence ([#34](https://github.com/manovaspace/fryto-ops/issues/34)) ([ef3110b](https://github.com/manovaspace/fryto-ops/commit/ef3110bb146c76a699a6002fb88f748783bc51e2))
* **core:** upgrade domain models to v5 with tree hierarchies and storage requirements ([98a0e9e](https://github.com/manovaspace/fryto-ops/commit/98a0e9e3039d6159d73b21ec5496a6e9024e8ed8))
* **data:** export/import + README demo (T5.1) ([c009864](https://github.com/manovaspace/fryto-ops/commit/c0098645dba27a67e410e5feeb031dae9fce4e21))
* **data:** JSON export/import, reset/reseed, README demo path ([f4c1d46](https://github.com/manovaspace/fryto-ops/commit/f4c1d4673dae2c80c37dcf832bb5d9878ece98f4))
* deliver guided receive prototype ([#35](https://github.com/manovaspace/fryto-ops/issues/35)) ([1f0da5b](https://github.com/manovaspace/fryto-ops/commit/1f0da5b2bba78322066d49d896438fe2068abc94))
* **demo:** run the demo from read-only build mounts ([#45](https://github.com/manovaspace/fryto-ops/issues/45)) ([cfd3489](https://github.com/manovaspace/fryto-ops/commit/cfd3489ec286aa10832308ccd2778a4a66875379))
* **domain:** balance engine + selfcheck (T3.1) ([1df6780](https://github.com/manovaspace/fryto-ops/commit/1df678069a4449a9a279e119461ea4c521638e88))
* **domain:** balance engine, applyMovement, and selfcheck ([f58035b](https://github.com/manovaspace/fryto-ops/commit/f58035bf62f57fb48fea3ec1afa7cb77070710a0))
* **fryto-ops:** adopt shared UI patterns ([474b13a](https://github.com/manovaspace/fryto-ops/commit/474b13a3a24698fe029606509d2f46080a396eff))
* **fryto-ops:** implement Go Fiber API server and seed CLI with ltree support ([45fc9c9](https://github.com/manovaspace/fryto-ops/commit/45fc9c9d491350dbc799ba071c773c14f27b3e64))
* **fryto-ops:** make repository standalone, update UI and docs for handoff ([499de1b](https://github.com/manovaspace/fryto-ops/commit/499de1bc25114c1c37fe4b5bfe7dda1757492553))
* **fryto-ops:** redesign inventory list cards with left status border and 1-tap touch drawer trigger ([d977878](https://github.com/manovaspace/fryto-ops/commit/d977878148a4caf155f422810da95188dccd4ed0))
* **fryto-ops:** redesign UI with Estedad font, Anabi Red palette, and bottom sheet action modal ([37467b5](https://github.com/manovaspace/fryto-ops/commit/37467b5c7ff5d19e069f7c44251f4758cf444072))
* **fryto-ops:** refactor TopHeader to minimal 56px single-row bar ([449340d](https://github.com/manovaspace/fryto-ops/commit/449340d7085d4cc68526c17b0d30ec4dbb7d2401))
* **i18n:** add catalog management and safety messages in fa and en ([dde436a](https://github.com/manovaspace/fryto-ops/commit/dde436accab20d78af0b9ece5950c2214bad5c93))
* **identity:** run as a separate service behind its own schema ([#40](https://github.com/manovaspace/fryto-ops/issues/40)) ([156a4a5](https://github.com/manovaspace/fryto-ops/commit/156a4a51169384170196ca3bc5ee9418db97b037))
* **inventory:** load history and operators on demand ([bc411e3](https://github.com/manovaspace/fryto-ops/commit/bc411e342d339ada27fecdbd491199f621913e08))
* **inventory:** run as a separate service behind its own schema ([#41](https://github.com/manovaspace/fryto-ops/issues/41)) ([a319f08](https://github.com/manovaspace/fryto-ops/commit/a319f085976cd956a83061fce9c389bd0e3b40e3))
* **locations:** location tree CRUD (T2.1) ([6045e95](https://github.com/manovaspace/fryto-ops/commit/6045e951b88d0836fe24ccaee20377049e532ca5))
* **locations:** zone/class tree CRUD for named locations ([bc94de8](https://github.com/manovaspace/fryto-ops/commit/bc94de8f22acef638c57497e6077e2efa73289fc))
* **movements:** movement UIs + balances/audit (T3.2–T3.5) ([67baffe](https://github.com/manovaspace/fryto-ops/commit/67baffee5e4b2386cfad521a74a9e206a7a49c07))
* **movements:** receive/transfer/waste/adjust/issue UIs + balances/audit ([a9e48eb](https://github.com/manovaspace/fryto-ops/commit/a9e48ebad69679a6fb08e807eca17b830d0f83f8))
* **ops-web:** adaptive AppShell with NavRail+ShellHeader, EntityBrowser balances & audit, and zero inline styles ([edf7aa2](https://github.com/manovaspace/fryto-ops/commit/edf7aa22586857a489a6c3f254ffa6d15f43e67b))
* **ops:** add activity filters, date presets and movement filter indexes ([90e8021](https://github.com/manovaspace/fryto-ops/commit/90e8021069449f799e64f9bf73ee127f70767246))
* **ops:** add adaptive search filter and discrete pagination to Catalog and Inventory pages ([fe04163](https://github.com/manovaspace/fryto-ops/commit/fe0416357fcc2c7e05cb2d2c3e2b91a40e6539bb))
* **ops:** add adaptive search threshold and progressive lazy-loading ([b9d8d57](https://github.com/manovaspace/fryto-ops/commit/b9d8d5707cf58a07cd2a5da70a8299758a7a1b42))
* **ops:** add SearchableSelect component with adaptive search popover ([c4eb7a7](https://github.com/manovaspace/fryto-ops/commit/c4eb7a7fe24618ec7c48e95b3323d352f2aedcb9))
* **ops:** add useAdaptiveList hook for dynamic threshold and progressive pagination ([1e0e1a5](https://github.com/manovaspace/fryto-ops/commit/1e0e1a59494fa1b9e939b8bc310bab058aa2ff9b))
* **ops:** implement 4-role RBAC architecture, restore Go API, and gate frontend UI ([773a5c7](https://github.com/manovaspace/fryto-ops/commit/773a5c7aeec7b504550d12c3c4ae6f344c9ee4da))
* **ops:** integrate adaptive search and progressive chunks into wizard selectors ([21171c8](https://github.com/manovaspace/fryto-ops/commit/21171c84147cb2b76abc7f228a26d9ef078d0744))
* **ops:** optimize operational flows UX and resolve wizard friction ([92f89cf](https://github.com/manovaspace/fryto-ops/commit/92f89cf5edf212413b8326fc9681659ba0f1e3eb))
* **ops:** optimize operational flows UX and resolve wizard friction ([691873f](https://github.com/manovaspace/fryto-ops/commit/691873f01aa8da0dea3f4ead2a2f82d2746a5091))
* **ops:** server-side history filters and full-screen filter sheet ([9f055f8](https://github.com/manovaspace/fryto-ops/commit/9f055f8f119f73fa06aec102ee657cb899c11268))
* **people:** add @fryto/ops-people payroll domain ([de1c391](https://github.com/manovaspace/fryto-ops/commit/de1c391df8237570fce94b2e5d1ce5e28d6a43f1))
* **people:** add editable manager People payroll UI ([43234ae](https://github.com/manovaspace/fryto-ops/commit/43234aedd66b68883f0135070d16db4bdebe5061))
* **people:** add local payroll and KPI module ([9eae95f](https://github.com/manovaspace/fryto-ops/commit/9eae95f73737b4ee5ec8f02f882fefdb24e5cca8))
* **people:** add local payroll and KPI module ([#31](https://github.com/manovaspace/fryto-ops/issues/31)) ([506d633](https://github.com/manovaspace/fryto-ops/commit/506d6334d19d6695c4b5704c9db70d9c29e6e11d))
* **receipts:** run as a separate service behind its own schema ([#39](https://github.com/manovaspace/fryto-ops/issues/39)) ([e86ef23](https://github.com/manovaspace/fryto-ops/commit/e86ef23dd74bbacc926908877685c88dc71cb665))
* server-driven lists with Persian search ([a64e60e](https://github.com/manovaspace/fryto-ops/commit/a64e60e3333acaecc65b0ea224a3e94f00c0aea3))
* **storage:** domain + seed (T1.1) ([5e53de6](https://github.com/manovaspace/fryto-ops/commit/5e53de628fcffa7a474a726f5488f48073a68d0a))
* **storage:** domain types, localStorage repo, and demo seed ([649e3e3](https://github.com/manovaspace/fryto-ops/commit/649e3e313a11a635dff6982b6315180773b63f35))
* **versioning:** migrate to @manovaspace/versioning and self-contain workspace ([c7cc08a](https://github.com/manovaspace/fryto-ops/commit/c7cc08acbcb9d7325fb57ca5a289b106e8075925))
* **versioning:** migrate to @manovaspace/versioning and self-contain workspace ([f9fa0b3](https://github.com/manovaspace/fryto-ops/commit/f9fa0b3a69ec244f000638926ada6fdc999adca2))
* **web:** 404 speaks Mazandarani first ([0b8f766](https://github.com/manovaspace/fryto-ops/commit/0b8f7660ee101de222ad739771d33b62d6a78794))
* **web:** a branded 404 with a way back ([f4da2be](https://github.com/manovaspace/fryto-ops/commit/f4da2be7c42bff0bbaa1cbead9697191767f62e0))
* **web:** a branded 404 with a way back ([cccf33e](https://github.com/manovaspace/fryto-ops/commit/cccf33eacc58d691d9ecc18772916939b551b07c))
* **web:** activity filters in URL and multi-select item picker page ([7d36fc7](https://github.com/manovaspace/fryto-ops/commit/7d36fc7762e96d9bf4b1f397d419ce6da2e3f7fc))
* **web:** activity uses the shared load-more list ([6273ed0](https://github.com/manovaspace/fryto-ops/commit/6273ed010790a68580bd861529e972a2c717043f))
* **web:** add activity filter URL serialization ([a623c2e](https://github.com/manovaspace/fryto-ops/commit/a623c2eae2ec81a81e43da76298c463ac3614440))
* **web:** add CatalogDetailPanel with inspection cards and safe actions ([0368a8a](https://github.com/manovaspace/fryto-ops/commit/0368a8a6deced3d8245d57cba5ac058b37f65aa1))
* **web:** add category filter, searchable select, sheet labels and align chips ([4306b48](https://github.com/manovaspace/fryto-ops/commit/4306b48d8d448d28cc18d852f5928177dcb151f0))
* **web:** add date range filter transition logic and unit tests ([649df7c](https://github.com/manovaspace/fryto-ops/commit/649df7c6805b9220a38d81ca41db8588890e3f8c))
* **web:** add dev-only quick login and stop password save prompt ([4267d26](https://github.com/manovaspace/fryto-ops/commit/4267d26c0d198ea76fb0c22c14a8c30698ce91e5))
* **web:** add dev-only quick login and stop password save prompt ([13e993a](https://github.com/manovaspace/fryto-ops/commit/13e993ad87665b6d4b9052b42f54b11dc6c12032))
* **web:** add localized Jalali/Gregorian DatePicker component ([447e4e3](https://github.com/manovaspace/fryto-ops/commit/447e4e3b047258ce94f4efbf7d7ce0b58849de72))
* **web:** add logout button and SystemVersion to AppShell rail footer ([3ac833e](https://github.com/manovaspace/fryto-ops/commit/3ac833e179d42107fa133fcf47a913650cf87e14))
* **web:** add logout button and SystemVersion to MenuSheet footer ([aa1e0bd](https://github.com/manovaspace/fryto-ops/commit/aa1e0bd150e9af1edec21d3f9b2361f4f85cae35))
* **web:** add movement detail route and URL-backed operation wizards ([d5f7aea](https://github.com/manovaspace/fryto-ops/commit/d5f7aead98ce52791230a953ca7c8175187fc7d2))
* **web:** add multi-select item picker page ([6a4edec](https://github.com/manovaspace/fryto-ops/commit/6a4edecfade167a1158ba2b87605d399d4b9eee0))
* **web:** add navbar i18n keys for history, adjust, and balance ([0cb10f7](https://github.com/manovaspace/fryto-ops/commit/0cb10f74e35864a9099278b42ad048685876e0be))
* **web:** add phone formatting, Persian numeral input, and dev quick-login ([f693ebe](https://github.com/manovaspace/fryto-ops/commit/f693ebea9f240848eed5bec215ce4d603079e296))
* **web:** add phone formatting, Persian numeral input, and dev quick-login ([3a8cf8a](https://github.com/manovaspace/fryto-ops/commit/3a8cf8a9f960a23d0ae3b34600b21035042f7f7c))
* **web:** add Reports page with period activity chart and navigation links ([6181d95](https://github.com/manovaspace/fryto-ops/commit/6181d955b64efee6c80d03ef510e31bb10bca144))
* **web:** add solid spinner, skeletons and boot screen ([5e00986](https://github.com/manovaspace/fryto-ops/commit/5e00986d839e43626eb96ae6b7879566700829b8))
* **web:** add solid spinner, skeletons and boot screen ([a7667ff](https://github.com/manovaspace/fryto-ops/commit/a7667ff10115e36f13c1d0370bd1d8ca3754c75e))
* **web:** add store mutations and referential safety checks for catalog ([59000e4](https://github.com/manovaspace/fryto-ops/commit/59000e4840a50315b0ca2519973f387d937e77ff))
* **web:** add versioning system and menu logout button ([5612d41](https://github.com/manovaspace/fryto-ops/commit/5612d411c122c5a3b4fd441efafcdc143aab6932))
* **web:** adopt @manovaspace/ui Select, DecimalInput, and AlertDialog across catalog, wizards, and team ([1118972](https://github.com/manovaspace/fryto-ops/commit/1118972de8677b0e5c246f17bba6c0b1cf96bff0))
* **web:** adopt adaptive bottom sheet and pure Radix dropdown filters for history ([bbeaac6](https://github.com/manovaspace/fryto-ops/commit/bbeaac6a870db6a982e7aff245beb7577474a534))
* **web:** embed SystemVersion badge in Fryto Ops shell ([842dcbf](https://github.com/manovaspace/fryto-ops/commit/842dcbf2bb48745a51606262f8a74796fb087f8b))
* **web:** English as a labelled beta on the daily surface ([a677037](https://github.com/manovaspace/fryto-ops/commit/a677037f0e3069f0936b7905a61d8cc79c2c9a5a))
* **web:** English is a labelled beta on the daily surface ([36ad240](https://github.com/manovaspace/fryto-ops/commit/36ad240801682ec6223c669bef5de43712cdaf89))
* **web:** extract versioned demo seed and receipt categories ([8c028ee](https://github.com/manovaspace/fryto-ops/commit/8c028ee157d3cc7b9bf70bcdf852e7e072f0088f))
* **web:** extract versioned demo seed and receipt categories ([af0a141](https://github.com/manovaspace/fryto-ops/commit/af0a1415202cd0000ceeef85fad7a613e67108fa))
* **web:** frame receipt lightbox image and move close button ([6cec0b5](https://github.com/manovaspace/fryto-ops/commit/6cec0b54cd1c630dcc25c1d4670a3972cdf19658))
* **web:** fryto F logo set and item-step empty states ([a6eda72](https://github.com/manovaspace/fryto-ops/commit/a6eda724dabf57a255b7b49f38c90eac0e45056b))
* **web:** full-screen activity filters sheet ([602f3b1](https://github.com/manovaspace/fryto-ops/commit/602f3b1fc7d32157ce341f24cae0d95df487a1dc))
* **web:** full-screen filters sheet on activity ([c4adf85](https://github.com/manovaspace/fryto-ops/commit/c4adf858572d9b53d6341f03988cdbf95cce9618))
* **web:** generalize CatalogEntryDialog for universal entity editing ([f7e3c15](https://github.com/manovaspace/fryto-ops/commit/f7e3c15bde8cf459bb069d64c04e54ec607e088b))
* **web:** give receipt progress a completion meter ([5cfa4cb](https://github.com/manovaspace/fryto-ops/commit/5cfa4cbb9d22d92b3b764ef95c37ec30981d8b1a))
* **web:** group toman amounts by three ([15b1981](https://github.com/manovaspace/fryto-ops/commit/15b1981553b57fcc6e2c55fa1f4b59b92568b56f))
* **web:** group toman amounts by three ([0b99bad](https://github.com/manovaspace/fryto-ops/commit/0b99badd659df0f973b0f7141bc1e1fc9acb19ef))
* **web:** history filter redesign with category filter and compact layout ([c87e7a7](https://github.com/manovaspace/fryto-ops/commit/c87e7a7fbf523a54db7211d49ca0a2764f30052c))
* **web:** history table operations, catalog management, and navbar refactor ([ecd30ae](https://github.com/manovaspace/fryto-ops/commit/ecd30ae9262969b3ac16dafe8e22ac0d193e8232))
* **web:** implement 4-action operational wizard and action hub ([2596766](https://github.com/manovaspace/fryto-ops/commit/2596766a4426a2387644b5012aec272c0a077184))
* **web:** implement adaptive desktop shell with @manovaspace/ui NavRail and ShellHeader ([7fe8097](https://github.com/manovaspace/fryto-ops/commit/7fe8097efc49912c59f869fdfc7356ae5a35fe73))
* **web:** implement OperationsFilterMenu using @manovaspace/ui DropdownMenu ([0f5a8af](https://github.com/manovaspace/fryto-ops/commit/0f5a8af93b3aa22b0a2182255c580cffa606e21b))
* **web:** integrate @fryto/ops-core and wire typed Go API client adapter ([57dcf04](https://github.com/manovaspace/fryto-ops/commit/57dcf04bd26ff8cf3f22db0ecc6c06fef9fe7042))
* **web:** integrate detail view, status filtering, and edit actions into CatalogPage ([2d07656](https://github.com/manovaspace/fryto-ops/commit/2d0765650ef1694e3aad4c9e678141200e7a49f8))
* **web:** inventory controls use the server list ([ae4ac2d](https://github.com/manovaspace/fryto-ops/commit/ae4ac2d714715e9a96445882ef8ffad0e6434219))
* **web:** inventory lists run through the shared contract ([6b49294](https://github.com/manovaspace/fryto-ops/commit/6b49294fd4db8ec94b587ce94231e84598122db5))
* **web:** item logo avatars, item picker and wizard polish ([24ff569](https://github.com/manovaspace/fryto-ops/commit/24ff56907161f22af9b14d898a94a0c21217f89f))
* **web:** link @orbit/versioning workspace package ([f949969](https://github.com/manovaspace/fryto-ops/commit/f949969dc95485521cc03233f76223240aabbb75))
* **web:** link activity item filter to the picker page ([a06e3f0](https://github.com/manovaspace/fryto-ops/commit/a06e3f04585f5f7757bfa0bdb99c3fb02f261889))
* **web:** logo picker is searchable ([2dce896](https://github.com/manovaspace/fryto-ops/commit/2dce896da48047bd4c54a258dc4391ef990c386e))
* **web:** manage roles in Settings and retire the local roster ([a302a49](https://github.com/manovaspace/fryto-ops/commit/a302a498764d3153f439812905f95cae430f6862))
* **web:** Mazandarani 404, field-error a11y, item ledger links ([b5d50d3](https://github.com/manovaspace/fryto-ops/commit/b5d50d3d6a292f91aa689c74e5f4dd2d545c7cba))
* **web:** mazandarani error copy and cloche empty-state mascot ([2378c11](https://github.com/manovaspace/fryto-ops/commit/2378c1136900d8c641d520315dd7bc4c259ebe35))
* **web:** merge the People payroll and KPI screens into the current app ([8727e47](https://github.com/manovaspace/fryto-ops/commit/8727e4719b4a5ae953775fcad0fd8358dbef28f4))
* **web:** migrate CatalogPage and InventoryPage to EntityBrowser ([05fbd14](https://github.com/manovaspace/fryto-ops/commit/05fbd14184e19c3ab57973b1fc9a0e066df3ae73))
* **web:** model receipt payments in the data layer ([03efd8f](https://github.com/manovaspace/fryto-ops/commit/03efd8ff74c1d8888ba8048f7ebe0ca1aaf1d2e0))
* **web:** modernize LoginPage with @manovaspace/ui and align design tokens ([b3fe339](https://github.com/manovaspace/fryto-ops/commit/b3fe339e8c15ab8ea323bb71198a0d7f3cf27ee5))
* **web:** mount AppVersionToast and forward logout to AppShell ([48c31e8](https://github.com/manovaspace/fryto-ops/commit/48c31e8762f2488544811e187c4a3dfe57af2a2b))
* **web:** move inventory, catalog and movements to the API ([#59](https://github.com/manovaspace/fryto-ops/issues/59)) ([fd690aa](https://github.com/manovaspace/fryto-ops/commit/fd690aaed3775047e25f2472f2ad3673430195fb))
* **web:** move receipts to the API with file upload ([#60](https://github.com/manovaspace/fryto-ops/issues/60)) ([028bed3](https://github.com/manovaspace/fryto-ops/commit/028bed34e4e9307f9c68dd17fa0a04f4895eace8))
* **web:** move to Next.js 16.4.3 on Turbopack ([#29](https://github.com/manovaspace/fryto-ops/issues/29)) ([0df492d](https://github.com/manovaspace/fryto-ops/commit/0df492d041cd9608b959d14197c2a410ea1b42b9))
* **web:** Next.js/NestJS migration with accessible @manovaspace/ui sheet ([#36](https://github.com/manovaspace/fryto-ops/issues/36)) ([61d7016](https://github.com/manovaspace/fryto-ops/commit/61d7016d210e5406ef7047131054b02651ef00b8))
* **web:** one access manifest for routes and navigation ([4d48552](https://github.com/manovaspace/fryto-ops/commit/4d485523fd409b75d09df67be3ecf34d9fd2d261))
* **web:** one access manifest for routes and navigation ([a042115](https://github.com/manovaspace/fryto-ops/commit/a042115d5de88d063c6dca3b619962716888f931))
* **web:** one typed list contract with pages and load-more ([4b12c4f](https://github.com/manovaspace/fryto-ops/commit/4b12c4fad4800dd68e05b8d97b344133feb4355c))
* **web:** open receipt image in full-size lightbox ([7bab759](https://github.com/manovaspace/fryto-ops/commit/7bab75917bbcce6af4f77af9609318faca63a538))
* **web:** open receipt image in full-size lightbox ([f7f817e](https://github.com/manovaspace/fryto-ops/commit/f7f817e2e69fb3e0adb9e1db7180b554aa4a7efe))
* **web:** opt the hosted demo into the quick login buttons ([24dbd42](https://github.com/manovaspace/fryto-ops/commit/24dbd42b6e753a3853059375631290bd088ad22f))
* **web:** page movement details one item at a time ([5373372](https://github.com/manovaspace/fryto-ops/commit/53733721192ee69171fd7d3b5ffc81cbf66e0509))
* **web:** polish ActionHub and StorageBadge with elevated cards and @manovaspace/ui icons ([89a6717](https://github.com/manovaspace/fryto-ops/commit/89a671742191bef2c5dc7a93f47153d0b9d33959))
* **web:** polish Settings, Locations, and ItemCatalog with card layouts and semantic tokens ([84ffc54](https://github.com/manovaspace/fryto-ops/commit/84ffc5438b576a98273c527111726896a17b497a))
* **web:** read reports, today counts and detail views from the API ([bbdadeb](https://github.com/manovaspace/fryto-ops/commit/bbdadebc9dd25234bbfdb1b3191a4f9c89b4ee3c))
* **web:** realistic two-week demo seed for the dev demo ([488aa34](https://github.com/manovaspace/fryto-ops/commit/488aa34cd70cce1ccd458f641bbec6d6000f960e))
* **web:** rebuild History page with EntityBrowser, date filter, and pagination ([45313cb](https://github.com/manovaspace/fryto-ops/commit/45313cbfa44abe40470be477198414b8d3fa2989))
* **web:** receipts list runs on the server ([3e288f7](https://github.com/manovaspace/fryto-ops/commit/3e288f7c42fbfa6190f5dca22e988c82259aee94))
* **web:** recent movements on an item open the operation ([60dfa9f](https://github.com/manovaspace/fryto-ops/commit/60dfa9fe532c96d9f5e19f6b734da9d5804ce656))
* **web:** record payments from the receipt detail ([4fcc3b2](https://github.com/manovaspace/fryto-ops/commit/4fcc3b28663f249269e855b4ee6dfa63fd7831e1))
* **web:** redesign menu, catalog and list toolbars ([2e29d7f](https://github.com/manovaspace/fryto-ops/commit/2e29d7fb48a007eeb787bf84249cad0a3b56ef04))
* **web:** redesign menu, catalog and list toolbars ([#58](https://github.com/manovaspace/fryto-ops/issues/58)) ([31e97cd](https://github.com/manovaspace/fryto-ops/commit/31e97cd5c6abe0dc4c4ee639b2a1603e58154e24))
* **web:** restore receipt system, add operations separators, and wire receipts navigation ([a18e07a](https://github.com/manovaspace/fryto-ops/commit/a18e07a61afd68318cf92d1fec83e27d99f95076))
* **web:** restore receipt system, add operations separators, and wire receipts navigation ([b9be73d](https://github.com/manovaspace/fryto-ops/commit/b9be73d2dc14e689ad4d87d7d9f63004d445dad1))
* **web:** restore solid button styling, brand elevation, and hover tokens on LoginPage ([7fc171c](https://github.com/manovaspace/fryto-ops/commit/7fc171c1b55c62841966d302d170341ca198ea8d))
* **web:** rework history filters with compact toolbar, empty defaults, and thinner header ([ccc71f9](https://github.com/manovaspace/fryto-ops/commit/ccc71f9c55bebac003a8e85b53c03cf0d7c5e956))
* **web:** run movement and adjust wizards on ProgressiveDialog ([#10](https://github.com/manovaspace/fryto-ops/issues/10)) ([98d38d3](https://github.com/manovaspace/fryto-ops/commit/98d38d306759332a3374184a649f8ef7d7d330fc))
* **web:** show brand mark and retry when boot runs slowly ([2fb525b](https://github.com/manovaspace/fryto-ops/commit/2fb525be751085d810f705a58262a984eee6d15b))
* **web:** show connectivity and offer a real retry ([bc10a8b](https://github.com/manovaspace/fryto-ops/commit/bc10a8bc24d91db4e49d21deff440779e44bfd76))
* **web:** show payment progress and status in receipts ([b97afeb](https://github.com/manovaspace/fryto-ops/commit/b97afeb51f55c53a59e026a80ff49fa8ced4e39f))
* **web:** sign in through Orbit Auth with phone and password ([#57](https://github.com/manovaspace/fryto-ops/issues/57)) ([251fe84](https://github.com/manovaspace/fryto-ops/commit/251fe84985ff91c638d069ecf497417b55c246da))
* **web:** single-line 404, searchable logo picker, sort radiogroup, shared formatter ([f493081](https://github.com/manovaspace/fryto-ops/commit/f493081471d1a256cb35c9de0184fdf50a3a9283))
* **web:** store activity filters in the URL ([47034d2](https://github.com/manovaspace/fryto-ops/commit/47034d285740f446101792e9f36d034934eac39e))
* **web:** systematic feature flags with Vercel and env resolution for quick-login ([77c820e](https://github.com/manovaspace/fryto-ops/commit/77c820ecea0ad8438180f1d667ddeddae60c0ac6))
* **web:** systematic feature flags with Vercel and env resolution for quick-login ([d581cb7](https://github.com/manovaspace/fryto-ops/commit/d581cb7adec4bed7e8801d95f4a9c9f958c2ddb7))
* **web:** unify UI with @manovaspace/ui design system and adaptive shell ([75cffd4](https://github.com/manovaspace/fryto-ops/commit/75cffd4d355d86c402dae3a32f77899d01b7daaa))
* **web:** wire navbar adjust trigger and update history labels ([c3fdbee](https://github.com/manovaspace/fryto-ops/commit/c3fdbee81873456ee768d3d347e97f70738f7520))


### Bug Fixes

* align fryto ui with orbit contracts ([4f7d582](https://github.com/manovaspace/fryto-ops/commit/4f7d58215a3bb6d74eeed08c985beedb4eb72d43))
* allow demo host as Next dev origin ([#3](https://github.com/manovaspace/fryto-ops/issues/3)) ([727c9f1](https://github.com/manovaspace/fryto-ops/commit/727c9f1b23ca3d623e14622aec2b5897ed7da8e8))
* **api:** dashboard summary is scoped to the caller's permissions ([ef0753a](https://github.com/manovaspace/fryto-ops/commit/ef0753aeae196e8dff2a091ad41def2b8f10e2b0))
* **api:** dashboard summary is scoped to the caller's permissions ([7c12647](https://github.com/manovaspace/fryto-ops/commit/7c126475cb887dc1773428c6c761a917517350e5))
* **api:** fail fast when Orbit JWKS is unreachable ([fe3249d](https://github.com/manovaspace/fryto-ops/commit/fe3249d23a3f4f01b7e2338c98bab1862f470b12))
* **api:** fail fast when Orbit JWKS is unreachable ([4d2e8f4](https://github.com/manovaspace/fryto-ops/commit/4d2e8f490bafc2881a27cab26e0f40f9792f009e))
* **api:** let movement roles read the balance they move from ([2a71206](https://github.com/manovaspace/fryto-ops/commit/2a71206a4e3866ca093eabd5c2c6e5ddc28517c0))
* **api:** let movement roles read the balance they move from ([27786f8](https://github.com/manovaspace/fryto-ops/commit/27786f8cfbb747c15f82c6bd0f214baeb96d391b))
* **api:** make integration tests match the current schema and search ([5645f09](https://github.com/manovaspace/fryto-ops/commit/5645f095ade1a588052b697211082401c2055674))
* **api:** renumber receipt and display-name migrations ([9fcaf5e](https://github.com/manovaspace/fryto-ops/commit/9fcaf5e4402d696f2ae7c3996f5de98d4528274e))
* **ci:** run host TS checks in a helper container ([08fb6e6](https://github.com/manovaspace/fryto-ops/commit/08fb6e6cb6c4fb6dd0300bce6b2163f30f2ab60d))
* **demo:** reach Garage S3 over the manova-prod network ([#46](https://github.com/manovaspace/fryto-ops/issues/46)) ([758fefe](https://github.com/manovaspace/fryto-ops/commit/758fefe0ade06db9f66e7d00649186c5153d5891))
* **demo:** ship the tmpfs mountpoints in the read-only artifact ([#47](https://github.com/manovaspace/fryto-ops/issues/47)) ([ff52b53](https://github.com/manovaspace/fryto-ops/commit/ff52b53eb5c6ccb0b1d15a76f7aa113e72d113bd))
* **inventory:** load only balances with stock movements ([227025c](https://github.com/manovaspace/fryto-ops/commit/227025cea32de65689c8bfac34737cb182b81ef6))
* **ops:** restore visibility of danger confirm button in exit modal ([33ad2bd](https://github.com/manovaspace/fryto-ops/commit/33ad2bd17d04baf9ca46bcd301c5075b0245ceac))
* **receipts:** refresh payment state on conflict and harden payment evidence ([145ac0c](https://github.com/manovaspace/fryto-ops/commit/145ac0cc162aee68cb15dc8fc33c1da8ded9655d))
* share the Toman conversion and test the demo receipt seed ([8d270f6](https://github.com/manovaspace/fryto-ops/commit/8d270f6fe030ec7e2492b8a14296bf43ac303d6c))
* **versioning:** map package exports directly to typescript source for zero-dist build ([8b804b2](https://github.com/manovaspace/fryto-ops/commit/8b804b2d013326796d0e1bb8f4c21b16cb1d6168))
* **versioning:** map package exports directly to typescript source for zero-dist build ([1ec9c2b](https://github.com/manovaspace/fryto-ops/commit/1ec9c2bdb51e6865148fe46df9bdc4750545d0a5))
* **web:** a failed dashboard no longer reads as a quiet day ([c3bad76](https://github.com/manovaspace/fryto-ops/commit/c3bad76db9cb43ffd7ab4b1975763d2cd0685804))
* **web:** a failed submit never shows raw English ([3bcc675](https://github.com/manovaspace/fryto-ops/commit/3bcc6753c0e13c0e91440394883ae02acbb6de01))
* **web:** a failed submit never shows raw English ([6ea38bf](https://github.com/manovaspace/fryto-ops/commit/6ea38bf3a939ed01919555a22685455058b3082a))
* **web:** add hookform resolvers and zod dependencies for Vercel build ([856395d](https://github.com/manovaspace/fryto-ops/commit/856395da0f1318e555ff9ce1d0b5a6032ec96918))
* **web:** add hookform resolvers and zod dependencies for Vercel build ([85bdc13](https://github.com/manovaspace/fryto-ops/commit/85bdc13bc8d46776d02a256c3e80eec2b683ba77))
* **web:** alias react-query to one copy in the Next build ([82602eb](https://github.com/manovaspace/fryto-ops/commit/82602eb71ad764c690745327a50ac110e1f1a8c1))
* **web:** align list component icons and chevrons with locale direction ([9ff7597](https://github.com/manovaspace/fryto-ops/commit/9ff7597af1fd9848a97fcf2fec376ebe3434541a))
* **web:** allow zoom and give pages a single main landmark ([fef6dc2](https://github.com/manovaspace/fryto-ops/commit/fef6dc216bc00726758e09352742553cbf633198))
* **web:** allow zoom and give pages a single main landmark ([3ca6bfb](https://github.com/manovaspace/fryto-ops/commit/3ca6bfb09c49b0afeb4bbed553397fb4dc0ba8cc))
* **web:** bound API calls and fail boot honestly ([4667270](https://github.com/manovaspace/fryto-ops/commit/46672702b013fb87dbab54333b551fc36059f7c7))
* **web:** bring muted and success text to AA contrast ([e3e74d4](https://github.com/manovaspace/fryto-ops/commit/e3e74d4f6fd22f47d9399f9045190ee2420a7322))
* **web:** clear location, reason and all-time params when history filters change ([cc589d8](https://github.com/manovaspace/fryto-ops/commit/cc589d8145d72746ba1bf2b174b6dec4865e7c1a))
* **web:** confirm People saves in place, drop dead toasts ([8df0534](https://github.com/manovaspace/fryto-ops/commit/8df05349d83c4587cd616704532868d1b244acee))
* **web:** counts agree with their noun, People meets the target size ([96f450c](https://github.com/manovaspace/fryto-ops/commit/96f450c2d8d08965ec234fc0209348aaaa1f0049))
* **web:** denial screens stop claiming the page they block ([bb414d0](https://github.com/manovaspace/fryto-ops/commit/bb414d037655f0f3b614d9fc63e1b6b64dd6e113))
* **web:** denial screens stop claiming the page they block ([6ca8897](https://github.com/manovaspace/fryto-ops/commit/6ca8897c5a02d48b6786be0c560bbbc52c971c33))
* **web:** drop lightbox zoom under reduced motion ([f5c8f2c](https://github.com/manovaspace/fryto-ops/commit/f5c8f2cd47d207badd20af6baeca571eb1c043ac))
* **web:** empty states have padding, wizard step label fits ([5552d33](https://github.com/manovaspace/fryto-ops/commit/5552d33ce9d16af059e9d3e3357b21c1f72b4145))
* **web:** empty states have padding, wizard step label fits ([68c4dcd](https://github.com/manovaspace/fryto-ops/commit/68c4dcd4a1aff80d113c0c6d547a4619dc93d5eb))
* **web:** ensure 5 navbar items remain strictly single-line with vertical layout and tokens ([7d9198f](https://github.com/manovaspace/fryto-ops/commit/7d9198f9be9229b8d833440a8f000b6d54b73e73))
* **web:** errors describe their fields, motion can be reduced ([710fe97](https://github.com/manovaspace/fryto-ops/commit/710fe97fee9968e943caf6ca95bf9c6ae22606ac))
* **web:** excise dead receipts nav item and restore AppShell baseline contracts ([8b02b4f](https://github.com/manovaspace/fryto-ops/commit/8b02b4f7a6c2968fc844d8e6b2d04a96ca703469))
* **web:** expose the receipt payment ledger via a detail query ([68ea6b2](https://github.com/manovaspace/fryto-ops/commit/68ea6b2176cfb28d615c7dc18eead13a91c68234))
* **web:** failed lists show no zero, chevron and touch targets fit ([af50a05](https://github.com/manovaspace/fryto-ops/commit/af50a05a914561993fafed6459620a3dec18dcc8))
* **web:** failed lists show no zero, chevron and touch targets fit ([344db7f](https://github.com/manovaspace/fryto-ops/commit/344db7f93a6ed74f5dd01d2e8ed72cc94cb43520))
* **web:** failed submits report in the dialog footer ([ded1529](https://github.com/manovaspace/fryto-ops/commit/ded1529304570624577b6c1fee266be13bc99b1d))
* **web:** failed submits report in the dialog footer ([2f36425](https://github.com/manovaspace/fryto-ops/commit/2f3642518c85bb85f3284aa17c0f6b3281a6c0c3))
* **web:** failures read as failures, counts read as Persian ([ee2f179](https://github.com/manovaspace/fryto-ops/commit/ee2f1796fccca92cd9d57a57b3fe0eafaa9cd766))
* **web:** fetch system version only when its dialog opens ([cebd43c](https://github.com/manovaspace/fryto-ops/commit/cebd43cb9bce301f3a17eea4b7124ecb1c50d9e3))
* **web:** give each mobile quick-payment action a unique name ([c22ae46](https://github.com/manovaspace/fryto-ops/commit/c22ae46eb882db63eb537b70e69b452345391098))
* **web:** header streamlining and receipt dialog modernization ([d5932df](https://github.com/manovaspace/fryto-ops/commit/d5932dfa9d8e31ac5a465d7fa4daa60957f7ae67))
* **web:** keep one Persian term for invoices and name the no-photo action ([e327f38](https://github.com/manovaspace/fryto-ops/commit/e327f38b0623810f6b2694e6a7ca4c83d7641c29))
* **web:** keep receipt titles short and truncated in the table ([a761b66](https://github.com/manovaspace/fryto-ops/commit/a761b66495f1d91e4fa3745ff3c2b09c7b11ddc3))
* **web:** keep success states green and readable ([5ad9ed7](https://github.com/manovaspace/fryto-ops/commit/5ad9ed71d95dfdff08b8d18aefc08baac3dced2e))
* **web:** let keyboard users open list rows ([7f8ac4c](https://github.com/manovaspace/fryto-ops/commit/7f8ac4cc116acd9d5dc1b58ff3f1d745fcf47a55))
* **web:** limit standalone output to the container image ([b34cdb9](https://github.com/manovaspace/fryto-ops/commit/b34cdb9c03fc96256d7b86776ae0d1be85648874))
* **web:** localize catalog detail metrics, track reasonId, and enable delete modal ([2851aed](https://github.com/manovaspace/fryto-ops/commit/2851aed1895fcd56d318c7c414482e0c4b4d64a1))
* **web:** modernize receipt details dialog and refine app shell mobile header ([85df6d7](https://github.com/manovaspace/fryto-ops/commit/85df6d774d069707b560bedd2cb0c773f382a4de))
* **web:** never queue stock writes while offline ([44d52e2](https://github.com/manovaspace/fryto-ops/commit/44d52e228cff63703640bac664a7fb149c9e6bf8))
* **web:** prune zero-balance entries, guard selectedEntityId, and expand branch tests ([e8c4ca9](https://github.com/manovaspace/fryto-ops/commit/e8c4ca9586e42ba337c6c2b56884a2815bd7c17b))
* **web:** put the app on the Anabi brand palette ([e4a8cc3](https://github.com/manovaspace/fryto-ops/commit/e4a8cc31212725c378dae228c25261b937454bc3))
* **web:** register the status colours for Tailwind utilities ([35aaa3f](https://github.com/manovaspace/fryto-ops/commit/35aaa3febc5b4e899d7524e05830cf8a500d5042))
* **web:** remove duplicate headers across all app pages and streamline metadata ([0f34c46](https://github.com/manovaspace/fryto-ops/commit/0f34c46cd8aebe680174cc726e04d5d2b4de30b3))
* **web:** remove misplaced back button and collapse duplicate heading on history page ([bfe1c15](https://github.com/manovaspace/fryto-ops/commit/bfe1c15bbfb59ec30698aab70365ed92446314a7))
* **web:** restore focus and mark sheets as modal ([8531683](https://github.com/manovaspace/fryto-ops/commit/8531683bf369f0a44994b0ab9627eaf7bab6cdb9))
* **web:** restore high-contrast styling and layered resets on login buttons ([1afb4d4](https://github.com/manovaspace/fryto-ops/commit/1afb4d491f727928f40c7e114bfb6ddae3e08532))
* **web:** reuse the movement request id on retry ([8ae3b14](https://github.com/manovaspace/fryto-ops/commit/8ae3b14b7f200d0a09514f660d44d2df3f6356c1))
* **web:** review batch — idempotent movements, boot bounds, offline UX, roles, a11y ([1425742](https://github.com/manovaspace/fryto-ops/commit/1425742f1b951c7bd03285ab739a5cc55ab024e3))
* **web:** run the hosted demo from a production build ([13f3cb7](https://github.com/manovaspace/fryto-ops/commit/13f3cb7427f2e909cbde62a5dff813a5d48306fb))
* **web:** scan installed @manovaspace/ui for Tailwind classes ([dbbe6e9](https://github.com/manovaspace/fryto-ops/commit/dbbe6e958ee4e5ac649e6312c78115060ebc915e))
* **web:** scan installed @manovaspace/ui for Tailwind classes ([6bcac8e](https://github.com/manovaspace/fryto-ops/commit/6bcac8e20bfa3ff4d761d96eeeb5c9ffaa3ffc3c))
* **web:** scan UI dist and packages dir for Tailwind classes ([c492672](https://github.com/manovaspace/fryto-ops/commit/c49267232cb343d8b4e019e02a258d322e165754))
* **web:** scan UI dist and packages dir for Tailwind classes ([e08cae8](https://github.com/manovaspace/fryto-ops/commit/e08cae88f97b2f6da8175653fd5fc401fb9dc955))
* **web:** serve the hosted demo from a production build ([812f0d4](https://github.com/manovaspace/fryto-ops/commit/812f0d4cb8084daa5a1d75c971b62585dd0cda81))
* **web:** stop payment failures from reading as empty or English ([b117284](https://github.com/manovaspace/fryto-ops/commit/b1172846e36d62be00226081998c592d91169ada))
* **web:** strip unrelated receipts leakage and isolate Task 6 AppVersionToast wiring ([84e8883](https://github.com/manovaspace/fryto-ops/commit/84e8883f3bd16dab131c3ca9715eeb6bcac313df))
* **web:** tablet gets the compact shell and card lists ([3bdc2b2](https://github.com/manovaspace/fryto-ops/commit/3bdc2b2e728270a2c46411e0633b6bd84e089871))
* **web:** tablet gets the compact shell and card lists ([f8d59ff](https://github.com/manovaspace/fryto-ops/commit/f8d59ff0c69ab19f2cee356bce6089be70b3c669))
* **web:** the 404 says it once ([d57ed51](https://github.com/manovaspace/fryto-ops/commit/d57ed51a916e2c27aa52dab118a4b5461cc6ec61))
* **web:** the sort sheet is a radiogroup ([1dfec94](https://github.com/manovaspace/fryto-ops/commit/1dfec948f7bc294802da2f5e720d478206be8064))
* **web:** touch targets meet 44px below the desktop breakpoint ([081b6a8](https://github.com/manovaspace/fryto-ops/commit/081b6a862f99b2c01d379e9c0e883928562d4823))
* **web:** touch targets meet 44px below the desktop breakpoint ([60134ba](https://github.com/manovaspace/fryto-ops/commit/60134ba61ef9cccd2e866f9c6746973a5d27fa04))
* **web:** unify shell header, wire operations menu, fix adjust submit, and remove reports from history ([511e571](https://github.com/manovaspace/fryto-ops/commit/511e5719d428e04348b3dfd4e0112772854f3b5f))
* **web:** unify typography on the loaded Vazirmatn face ([91f3a6a](https://github.com/manovaspace/fryto-ops/commit/91f3a6a26cf75c17d5a774a059a4fc8e22996464))
* **web:** unify typography on the loaded Vazirmatn face ([34272a0](https://github.com/manovaspace/fryto-ops/commit/34272a0180ed812ad46ea2d0d887fd420a8a551c))
* **web:** use local Icon in catalog add button ([2148e96](https://github.com/manovaspace/fryto-ops/commit/2148e9647ed1117fae0a746b822be99e0ada47a8))
* **web:** use shared Button in movement detail route ([aeed940](https://github.com/manovaspace/fryto-ops/commit/aeed940da610af3e8fbd056fd058cd485b9b62a2))
* **web:** wizard form fields reach 44 px below lg ([da852ac](https://github.com/manovaspace/fryto-ops/commit/da852ac0e2cbdd0ccc2d1912196a9edfd35449aa))
* **web:** wizard form fields reach 44 px below lg ([5691fc9](https://github.com/manovaspace/fryto-ops/commit/5691fc9bfd9d00361c3d8b3676da5d3828d5e470))


### Code Refactoring

* **api:** move to Fiber v3, put inventory behind a store, adopt sqlc ([#36](https://github.com/manovaspace/fryto-ops/issues/36)) ([29ea718](https://github.com/manovaspace/fryto-ops/commit/29ea718956b38b53486e7ad7155a94e3ac6cea72))
* **api:** put receipts and identity SQL behind stores ([165592e](https://github.com/manovaspace/fryto-ops/commit/165592e75c743a3e0a37124b44c828f705776749))
* **api:** put receipts and identity SQL behind stores ([cd8a5ee](https://github.com/manovaspace/fryto-ops/commit/cd8a5eede92c6f857a41bf45e5439f920b651cfa))
* **ci:** run fryto-ops check on native host runner ([d51967e](https://github.com/manovaspace/fryto-ops/commit/d51967e070b2d634c715be9f3586623f228579ab))
* **fryto-ops:** remove legacy HR/People package and update workspace ([36e0c1b](https://github.com/manovaspace/fryto-ops/commit/36e0c1b33d0d5a09e77526677f30a74683d45a35))
* **fryto-ops:** update domain types and hierarchical location models in core ([0ac13f7](https://github.com/manovaspace/fryto-ops/commit/0ac13f77f95844e0eec5fe37a87646ba10dcf222))
* **ops:** consolidate wizard subsystem and enhance dialog contrast ([0338979](https://github.com/manovaspace/fryto-ops/commit/0338979acb033a3c6ba79d5bebac0ee35fd17e83))
* **ops:** remove all price and money fields to focus purely on inventory management ([9cc8fcf](https://github.com/manovaspace/fryto-ops/commit/9cc8fcfa3f4410d33137acc44128e2217783fed6))
* remove the English name from catalog entry ([220c704](https://github.com/manovaspace/fryto-ops/commit/220c7040f84ca9aeadcbd49ce0825abd0412cb4a))
* **web:** adopt shared UI primitives from @manovaspace/ui ([ec7cc0d](https://github.com/manovaspace/fryto-ops/commit/ec7cc0d10c718343e46313e132da5614be8e2a3e))
* **web:** build IconButton on the shared ghost icon Button ([8610431](https://github.com/manovaspace/fryto-ops/commit/8610431535429eb7c979ab594fae606f98e461e5))
* **web:** build Sheet on shared Dialog and Sheet ([e915a71](https://github.com/manovaspace/fryto-ops/commit/e915a717970233937f9d1e4d0203b7d1a17981b5))
* **web:** build TextField on shared Label, Input and FieldMessage ([11f13e6](https://github.com/manovaspace/fryto-ops/commit/11f13e670cfbe9d3826eb58cd27750769d7f8e6a))
* **web:** generate the token stylesheet from theme.json at build time ([c3d72e2](https://github.com/manovaspace/fryto-ops/commit/c3d72e2d9df56f37518bb5103690a95a745e34af))
* **web:** make activity item filter a list of ids ([6137a8e](https://github.com/manovaspace/fryto-ops/commit/6137a8e8c94a85bb92d544b8779c543526c5d114))
* **web:** migrate to Next.js App Router and integrate @fryto/ops-core ([6e42c0f](https://github.com/manovaspace/fryto-ops/commit/6e42c0f1e7257368109b7892c12e3ea816629a43))
* **web:** migrate to Next.js App Router routes and modular components ([3d709c5](https://github.com/manovaspace/fryto-ops/commit/3d709c59b10aad4c56923dd8b84f572e270a3ea1))
* **web:** one number and phone formatter ([00eda1f](https://github.com/manovaspace/fryto-ops/commit/00eda1f3084b78740ced38e61eab71591a5be41f))
* **web:** pick the receipt category from a searchable page ([#30](https://github.com/manovaspace/fryto-ops/issues/30)) ([4c78d55](https://github.com/manovaspace/fryto-ops/commit/4c78d5533ab335d712300b66cef9bfd1f7692040))
* **web:** read the brand from theme.json instead of hand-written CSS ([048752b](https://github.com/manovaspace/fryto-ops/commit/048752b444388fa8576604f47b91440e04b5c0fd))
* **web:** remove redundant navbar items from hamburger menu ([fc4c16f](https://github.com/manovaspace/fryto-ops/commit/fc4c16f6d9bb3ffaf8d6a5fd28bfcf4ef4e6e9ee))
* **web:** remove seeded users, split big pages, carry review items ([#34](https://github.com/manovaspace/fryto-ops/issues/34)) ([deae032](https://github.com/manovaspace/fryto-ops/commit/deae032d2ad1010b15714d3f5c72b41fa8a5528e))
* **web:** remove the messaging system ([3523c50](https://github.com/manovaspace/fryto-ops/commit/3523c50771113fa5afd04525cde6fb5e00422782))
* **web:** render mapped icons from @manovaspace/ui ([5ab86d2](https://github.com/manovaspace/fryto-ops/commit/5ab86d2db3033c6000923caa96d6038a5ac029cc))
* **web:** reorder MainNav to 5 items LTR and normalize Operation button ([421f05b](https://github.com/manovaspace/fryto-ops/commit/421f05b301808a0505f09c001b2680441c28b9e6))
* **web:** run the receipt wizard on the shared dialog ([4c2817d](https://github.com/manovaspace/fryto-ops/commit/4c2817df2fb58af006d9be34260564d81d751d46))
* **web:** use shared Button from @manovaspace/ui ([c367325](https://github.com/manovaspace/fryto-ops/commit/c367325b92b7119d3ee23fef30b3118bd40b3f77))
