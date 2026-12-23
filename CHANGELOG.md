# 更新日志

## 歌词歌手：登记 Tohoku Kiritan（2026-12-24）

- 星界ちゃんと可不ちゃんのおつかい合騒曲（328）有三位歌手，登记表里只有 KAFU（1007）和 SEKAI（1009），歌词文档写第三位会被拒收（`performer ID 1010 is not a known character or audited singer`）。
- 现在登记 Tohoku Kiritan / 東北きりたん，编号 1010，对应来源解析早已使用的 `外部歌唱者-10`，颜色取自 Sekaipedia 该曲的标色。已经发布的歌，公开内容不变；部署不需要迁移。
- 部署顺序：主站先上线认得这位歌手的版本，再发布标了她的歌。旧版主站也能打开标了她的歌：公开文件自带歌手的编号、名字和颜色，主站读取时不要求在登记表里。

## 歌词来源：接受 Vocaloid Lyrics Wiki（2026-12-23）

- 幕を下ろそう、パレードへ（718）、デロスサントス（794）、Ribbon（717）等歌的完整歌词，已支持的站点都没有收录，只有搬到 Miraheze 的 Vocaloid Lyrics Wiki 有。`PUT /api/editor/v1/lyrics/document` 的 `source.url` 和 `gameSource.url` 现在接受 `vocaloidlyrics.miraheze.org`。
- 它归在 provider `vocaloid_fandom` 下（主站这个 provider 显示的名称就是 Vocaloid Lyrics Wiki），但许可不同：这个站是 CC BY-SA 4.0，两个 Fandom 站是 CC BY-SA 3.0。公开详情的许可改为按站点决定（`model.LyricsSourceLicense`，`TestPublishLyricsDocumentServesVocaloidLyricsWikiSourceUnderItsOwnLicense`、`TestPublicV3RejectsAVocaloidLyricsWikiAttributionUnderTheFandomLicense`）。已经发布的歌，公开内容不变。
- 数据库 schema v40 `lyrics_source_artifacts_vocaloid_lyrics_wiki_origin`：和 v37 一样只重建 `song_lyrics_source_artifacts`，放宽来源站点的检查，逐行原样复制（`TestMigrationV40RebuildsSongLyricsSourceArtifactsVerbatim`）。执行前自动生成 `/data/moesekai.db.pre-migration-v40.bak`。
- 部署顺序：主站要先上线认得这个站点和许可的版本，再发布引用它的歌。旧版主站遇到不认得的来源会拒绝整首歌。

## 歌词文档：只有 Game 的版本可以注明自己的来源（2026-12-23）

- 千本桜（110）、Gimme×Gimme（83）的活动版本只有 Game Size，出自 Sekaipedia；补进 VIRTUAL SINGER 版本的完整歌词出自 vocaloid.fandom。文档的 `source.url` 只能写一个，以前改成完整歌词的页面后，活动版本的出处也会跟着变成那一页。
- 现在 `game` 为 `only` 的 rendition 也接受 `gameSource`，带了就把这个版本的全部署名归到它，不带照旧用 `source.url`。`GET` 导出同样写回，原样提交没有改动，也不再报 `source_differs`（`TestPublishLyricsDocumentGameOnlyRenditionCitesItsGameSourceAndRoundTrips`）。
- 所有 rendition 都是带自己 `gameSource` 的 `only` 时仍然拒收，因为 `source.url` 没有署名任何内容（`TestPublishLyricsDocumentGameSourceNeedsAGameSideAndASourceInUse`）。部署不需要迁移。

## 歌词注音：罗马音分不清的假名按词典写（2026-12-22）

- Sekaipedia 的注音是从罗马音转成假名的，但有几种假名写成罗马音完全一样，转换只能猜：今夜 konya 转成「こにゃ」，恋愛 renai 转成「れない」，気付く、三日月 的 づ 都写成 ず，炎 honou 转成「ほのう」。シャンティ（276）的「今夜」就是这样在站上显示成「こにゃ」的。
- 现在读音和词典读音的罗马音相同、只有假名不同时，采用词典的假名（`TestSekaipediaRubyRestoresDictionaryKanaSpelling`）。发音不同的读音不动，例如 運命 注 sadame 仍是「さだめ」，明日 注 asu 仍是「あす」（`TestSekaipediaRomajiSoundMatchesOnlyIndistinguishableKana`）。
- 词典里 預ける、頷く 的部分变形和 稲妻 是旧写法（あづ、うなづ、いなづま），改按现代假名写成 あず、うなず、いなずま。词典补注音（`POST /api/editor/v1/lyrics/document/ruby`）给出的建议同样改了。
- 用 2026-10-14 存下的 683 个来源页前后对比：133 页有注音改变，共 63 种改法，分段和正文都没有变化。来源页自己写错的罗马音（今度 写成 nando）和真的唱成别的读音，程序分不出来，仍要人工核对。
- 只影响以后的解析，已经发布的歌词不会自动改变。部署不需要迁移。

## Sekaipedia 歌词：认得调小字号的和声（2026-12-20）

- Sekaipedia 的 ダンサーインザバニー（841，修订 364734）把和声 (回る) 用 `<span style="font-size: 90%">` 调小字号，夹在两位歌手的模板之间。解析器以前在模板之间只认颜色 span 和缩进 span，于是整页报 `unsupported lyrics table`，Full 和 Game 两个标签一起读不出来。
- 现在模板之间和整栏外层都接受 `<span style="font-size: N%">`，N 为 10–400。单位不是 `%`、冒号后没有空格、带其他样式、超出范围或没有闭合的，仍然整页拒收（`TestSekaipediaTaggedColumnAcceptsFontSizeSpanAroundBackgroundVocals`、`TestSekaipediaTaggedColumnAcceptsClosedSingerAndRubyTemplateForms`、`TestSekaipediaPlainColumnAcceptsClosedMultilineFormatting`）。修好后这一页读出 SEKAI 版本：Full 105 句，Game 49 句，是 Full 前 49 句的截取。
- 部署不需要迁移。

## JP 剧情库默认改为 StarMoe 发布的日服文件（2026-11-22）

- `upstream.jp_scripts_library_url`（env `UPSTREAM_JP_SCRIPTS_LIBRARY_URL`）的默认值改为 `https://storage.pjsk.moe/jp`，即 StarMoe 发布的日服游戏文件，路径与资源站相同，包含全部卡牌剧情和区域对话脚本。读取顺序和日文判据不变（`TestSideStorySourcesDefaultToTheStartappMirrorsAndFollowOverrides`）。
- 2026-11-22 核对过：区域对话 934、2716、2718、2722 在这个地址下都是日文，TalkData 分别为 13、12、8、9 行。
- 这个设置只在首次启动时由 env 写入。已部署的实例要在管理设置的上游一栏把「JP 剧情库 URL」改为 `https://storage.pjsk.moe/jp`（或清空，使用默认值）。部署不需要迁移。

## 歌词注音：非汉字和整个短语也能标读音（2026-11-14）

- 歌词常在非汉字或整个短语上标唱法：初音ミクの激唱（388）在 Sekaipedia 上写 `{{ruby|Voc.|ボク}}`、`{{ruby|0|はじまり}}`、`{{ruby|心の底|ハコ}}`、`{{ruby|語り継がれる創造神|カミサマ}}`。以前注音标记、公开详情 v3/v4 的校验和 schema、控制台都只许汉字作基字，这些读音提交不上去，只能按字面逐字注（心→こころ、底→そこ），站上显示的不是实际唱法。
- 现在任何含可见字符的文字都可以带假名读音：文档接口的 `{基字|读音}` 接受 `{Voc.|ボク}`、`{0|はじまり}`、`{心の底|ハコ}`、`{知り|し}たい`，发布后每个读音是一个注音段，导出原样写回，不报警告、不产生改动（`TestParseLyricsDocumentRuby`、`TestPublishLyricsDocumentGlossRubyOverNonKanjiRoundTrips`）。公开详情的解码器和 `contracts/public-lyrics/v3`、`v4` 的 schema 同样放宽（`TestPublicLyricsV3TreatsIdeographicZeroAsPlainNumericText`、`TestPublicLyricsV3ContractTreatsIdeographicZeroAsNumericPlainText`），控制台保存与版本校验也一样（web 测试「strict REM ruby validation takes a kana gloss on U+3007, rejects other readings and keeps it plain」）。
- 仍然拒收：读音不是假名；基字是空白；基字和读音开头或结尾是同一个假名，即送假名写进了花括号，例如 `{短い|みじかい}` 要写成 `{短|みじか}い`。汉字照旧每个都要有注音，数字照旧不需要注音。词典补注音（`POST /api/editor/v1/lyrics/document/ruby`）照旧只给汉字补。
- 主站（Moesekai）的歌词解析也按汉字检查基字，要先放宽并上线，再发布带这类读音的歌，否则主站会把整首歌词判为无效。部署不需要迁移。

## Sekaipedia 歌词：认得带多个标记的 `{{lyric stub}}`（2026-10-31）

- Sekaipedia 的 Emerald（730）在歌词开头写的是 `{{lyric stub|translation|full}}`，同时标了「缺译文」和「缺完整版」。解析器以前只接受不带参数或只带一个标记的 stub，于是整页报 `unsupported lyrics table`，Full 和 Game 两个标签一起读不出来。
- 现在 stub 可以带多个标记，每个都是 `full`、`translation`、`lyrics` 之一就当作说明跳过；只要有一个不认识的标记，仍然整页拒收（`TestSekaipediaLeadingLyricStubAcceptsFullMarker`、`TestSekaipediaTabberLayoutSkipsCombinedLyricStub`）。Emerald 修好后读出 SEKAI 和 VIRTUAL SINGER 两个版本，各有 Full 34 句、Game 21 句。
- 部署不需要迁移。

## 新活动剧情默认不再自动 AI 翻译（2026-10-31）

- 以前 CN 同步（包括管理员手动「立即检查」上游）或重抓活动剧情（`POST /api/event-story/retry`）导入新活动的日文剧情后，会立即自动调用 AI 翻译。现在由新设置 `event_story_auto_ai.enabled` 控制，未设置即为关：新剧情保持 `jp_pending` 待翻译，不调用 LLM；CN 同步的结果记一条「自动 AI 翻译已关闭」，重抓的结果不带 `translated` 和 `translateError`（`TestNewEventStoriesAreNotAITranslatedUnlessEnabled`）。设为 true 恢复旧行为（`TestRetryResponseUsesPersistedPendingSourceAfterPartialAI`）。剧情页的手动 AI 翻译不受影响。
- 管理设置的上游一栏列出了这个开关，「启用自动检测」的说明也改了（web 测试「the admin upstream settings list every env-seeded upstream key the server accepts」）。
- 部署不需要迁移。

## 热修复：重建公开文件期间 `/readyz` 保持就绪（2026-10-31）

- 服务迁到集群 de 后只有一个副本，网关按 `/readyz` 摘流量。旧版在公开文件重建排队（`pending`）或上次重建失败（`lastError`）时都返回 503，而每保存一条译文、每次上游同步都会排一次重建，重建要几分钟，整站就跟着 503 几分钟。2026-10-31 13:36 上游检查之后掉线约 5 分钟，14:01 上传词条时又掉线，上传到一半的请求也全部失败。
- 现在只要已经发布过一份公开文件（`generation > 0`），重建排队或失败都不影响就绪，期间照常提供上一份文件；数据库不通、正在关停、首份文件还没生成、搜索索引没就绪时仍返回 503（`TestReadinessRequiresInitialProjectionButLivenessDoesNot`、`TestReadinessRechecksVolatileStateImmediatelyBeforeSuccess`）。重建状态仍可在 `/api/projection/status` 查看。
- 部署不需要迁移。

## 歌词文档：Full 和 Game 可以引用不同来源（2026-10-25）

- 整首歌词文档 `PUT /api/editor/v1/lyrics/document` 以前只能写一个 `source.url`，整首歌都署名这一个修订。完整歌词和 Game Size 出自不同 wiki 的歌（例如 Palette：完整歌词只在 vocaloid.fandom，Game Size 在 Sekaipedia 和 projectsekai.fandom），只能二选一，站上不是缺完整版就是缺游戏版。
- rendition 新增可选字段 `gameSource: {url, title?}`，规则与 `source` 相同，只在 `game` 为 `same`、`cut`、`independent` 时有效。公开详情里这个 rendition 的 `relation` 和 Game 面的文本、分段、注音署名 `gameSource`，Full 面和 `version` 仍署名 `source.url`；两个修订各存一条来源记录。与 `source` 相同的 `gameSource` 等于没写（`TestPublishLyricsDocumentGameSourceAttributesTheGameSideAndRoundTrips`、`TestPublishLyricsDocumentGameSourceNamingTheDocumentSourceAddsNothing`）。用在 `none`、`only` 上得到 `field: "gameSource"` 的 issue，链接不合格返回 `422 source_revision_required`（`TestPublishLyricsDocumentGameSourceNeedsAFullAndAGameSide`）。
- `GET` 导出时，Game 面和 `relation` 都署名同一个其他修订的 rendition 会带上 `gameSource`，原样提交不产生改动，也不再报 `source_differs`。dryRun 的 `changes` 在 rendition 下用 `gameSource: {before, after}` 报告来源的增删改，新增或删除的 rendition 摘要也带 `gameSource`（`TestPublishLyricsDocumentChangesNameAnAddedGameSource`）。
- 公开详情格式不变，主站歌词页按修订去重列出来源，两个修订各占一项，前端不用改。部署不需要迁移。

## 热修复：日文剧本最后改读剧情库（2026-10-16）

- 资源站在区域对话 934 的 JP 路径下放的是韩文剧本，2716、2718、2722 放的是繁中剧本。上一条热修复之后这些文件会被拒收，但区域对话只有资源站这一个源（`assets.unipjsk.com/startapp` 没有区域对话），所以一直重抓不到日文。
- 新增设置 `upstream.jp_scripts_library_url`（env `UPSTREAM_JP_SCRIPTS_LIBRARY_URL`），默认为 `https://assets.pjsk.moe/sekai-extra-assets/sekai-story/ripper/jp/library`，即 SekaiStoryRipper 从游戏里解出的日服剧本库，路径与资源站相同。卡牌剧情和区域对话的日文脚本按资源站、unipjsk（只限卡牌）、剧情库的顺序读取，前面的源 404 或返回的不是日文时才读剧情库。剧情库的文件也要通过日文判据；所有源都不合格时记为错误，已入库的脚本不动；所有源都 404 时仍算缺失（`TestSideStoryJPScriptFallsBackToTheStoryLibrary`、`TestSideStorySourcesDefaultToTheStartappMirrorsAndFollowOverrides`）。这个设置和其他上游设置一样，只在首次启动时由 env 写入，每次启动、打开数据库之前都会校验，之后可以在管理设置里修改（`TestSeedConfigFromEnvSeedsTheSideStorySourceBases`、`TestInvalidSideStoryEnvFailsBeforeTheDatabaseIsOpened`、`TestUpstreamURLSettingsFailClosedInProduction`、web 测试「the admin upstream settings list every env-seeded upstream key the server accepts」）。
- 2026-10-16 核对过：剧情库里有这 4 个区域对话，正文都是日文，TalkData 分别为 13、12、8、9 行。
- 部署不需要迁移。部署后用 `POST /api/editor/v1/story/area/<id>/refresh` 重抓这 4 个区域对话。

## 热修复：官方 CN 剧本是日文时不配对（2026-10-16）

- CN 已经列出、还没有翻译的活动，CN 资源站（`sekai-assets-bdf29c81.seiunx.net/cn-assets`，exmeaning 的 CN 桶也一样）给的是日文剧本。活动 188 至 200 都是这样，CN 的 `events.json` 把它们排在 2027 年。旧版只在 CN 行与日文相同时才不配对，活动 200 第 6 话有一行是日文旧版的措辞，和现在的日文不同，于是这行日文被当成「官方 CN」译文导入，整个活动也被标成 `official_cn`：846 行里有 845 行是空的，同步也就不再为它跑 AI 翻译。
- 现在官方 CN 导入（CN 同步和 `POST /api/event-story/retry`）先检查 CN 剧本的文字：汉字要多于假名的 10 倍、多于韩文的 10 倍、也多于拉丁字母（判据见新包 `scenariolang`，与 SekaiStoryRipper 0.11.2 一致）。不符合的一话当作 CN 还没有翻译，不配对任何一行，日志记一行；不报错，所以不会让每次同步都卡在这些活动上。CN 发布中文之后照常导入（`TestOfficialCNImportIgnoresACNScenarioInJapanese`、`TestEachLanguageRuleTakesItsOwnTextOnly`、`TestLanguageRuleThresholds`、`TestCountScenarioReadsTheBodiesOnly`）。日文剧本的检查也改用这个包。
- 2026-10-16 核对过：exmeaning CN 桶的 6997 个剧本里，被这条判据拒收的 350 个全是日文为主的文本，没有误判的中文剧本。站内的卡牌剧情和区域对话没有导入过日文的官方译文，原有的「官方脚本与日文相同时保持 pending」规则已经挡住了它们，这次不改。
- 部署不需要迁移。活动 200 部署后用 `POST /api/event-story/retry` 重抓，会改回 `jp_pending`，那一行日文译文随之清掉，再由 AI 补译。

## 热修复：拒收不是日文的日文剧本（2026-10-16）

- 资源站 `storage.exmeaning.com/sekai-jp-assets` 有一些 JP 路径给的是别的服务器的剧本：活动 168、169、172、173、174 共 40 话是台服繁中，卡牌 1116、1117 前篇、1118 后篇、1231 前篇和区域对话 934 是韩文，区域对话 2716、2718、2722 是中文。这些文件里的 `ScenarioId` 看不出问题，这 5 个活动的日服原版同样标成低一期（见 2026-10-12 的热修复）。活动剧情的日文默认取自 `assets.unipjsk.com`，没有受影响；卡牌剧情和区域对话的日文取自这个资源站，上面 4 话卡牌剧情和 4 个区域对话已经入库，日文键是韩文或繁中。
- 现在按正文判断：统计 TalkData 正文的假名、韩文、汉字和拉丁字母，假名数的 4 倍要大于汉字数，四类都没有（只有符号）时放行，与 SekaiStoryRipper 0.11.2 的判据一致。活动剧情的日文剧本（`fetchJPScenarioJSON`，也用于 AI 翻译）和卡牌剧情、区域对话的日文脚本，遇到不合格的源就记一行日志，当作这个源失败，换下一个源，不重试这个源。卡牌剧情的下一个源是 `assets.unipjsk.com/startapp`；区域对话只有一个源，所以记为错误，已入库的脚本和译文保持不动。官方 CN、EN 脚本不检查（`TestJapaneseScenarioCheckRejectsOtherServersText`、`TestFetchJPScenarioSkipsASourceServingAnotherLanguage`、`TestSideStoryJPScriptInAnotherLanguageMovesOnToTheNextBase`）。
- 2026-10-16 核对过：unipjsk 的全部 1776 话活动剧情，以及资源站的全部 2804 个卡牌剧情和 2881 个区域对话，除上面 8 个串服文件外都符合这条判据，正常数据的行为不变。翻译包里原先用纯汉字或英文冒充日文的测试剧本，改成了带假名的文本。
- 部署不需要迁移。已经入库的 4 话卡牌剧情，部署后用 `POST /api/editor/v1/story/card/<id>/refresh` 重抓，就会从 unipjsk 取到日文；4 个区域对话要等资源站或其他源有了日文才能重抓。

## 热修复：Sekaipedia 罗马音注音（2026-10-15）

- Sekaipedia 导入用罗马音列去对齐可见歌词，推出汉字读音；几种对齐同样好时取第一种，所以来源错位或对齐并列时，会给出 `{本日|ほ}`、`25{時|にじゅうごじ}`、`6{日|いか}`、`{今日|きょ}`、`{彁|べぼぴー}` 这样的读音。现在来源对齐只在读音合理、有可见假名锚定、且没有并列时才采用；数字、拉丁字母和按字母读的词不会吞掉汉字的读音；单个音拍的读音只保留可见假名逼出来的文字游戏（如 `{共鳴|な}`）。信不过的行退回字典读音；字典也读不出的行走最后的宽松兜底，同样拒绝并列和被替换的假名（`TestSekaipediaSourceReadingPlausibility`、`TestSekaipediaExactSourceKeepsSingleMoraWordplay`、`TestSekaipediaRubyRejectsMisalignedSourceReadings`、`TestSekaipediaLenientLastResortStaysAnchored`、`TestSekaipediaHybridRubyRejectsLetterNameReadings`）。
- 对齐有表级预算，假名候选终点有上限，每个区域只做一遍 DP：2,101 字的一行从 38 秒降到几毫秒（`TestSekaipediaRubyAlignmentTimeIsBounded`）。
- 显式 `{{ruby}}` 保留刻意的单音拍读音；汉字释义和与嵌套分段对不上的拆分读音直接丢弃，不再让整张表失败（`TestSekaipediaWholeLineRubyKeepsExplicitSegmentReadings`、`TestSekaipediaExplicitRubyWithoutPlausibleSplitKeepsOnlyBase`、`TestSekaipediaExplicitRubyKeepsSingleMoraAndSegmentSplitFallback`）。
- 仍然得不到可信读音的行会让整首歌导入失败。报错写明行号和原因，不带歌词原文，仍匹配 `ErrUnsupportedTable`（禁用策略下为 `ErrCatalogRenditionConflict`）（`TestSekaipediaLineRubyErrorNamesLineAndReason`）。
- 在 2026-10-14 的审计语料上，不可能的读音从 331 行降到 18 行；人工核对过的 203 行里，有 187 行与导入结果一致。有 3 个 Sekaipedia 版本（oldid 288942、330645、326668）的并列行字典也读不出，现在导入时报错，它们以前给出的读音本来就是错的。离线 `lyrics-recovery` 重放这 3 首之前，要先更新它们的抓取记录；编辑器搜索也不再列出它们的 Sekaipedia 结果。
- 部署不需要迁移，已发布的歌词不变。

## 热修复：活动剧情场景编号（2026-10-12）

- 活动 168、169、172、173、174 的官方剧情文件里，`ScenarioId` 比活动号小 1。比如活动 168 的文件按 `event_168_01` 到 `event_168_08` 拉取，内部却写着 `event_167_01` 到 `event_167_08`，因为测试活动 166（チアフルカーニバルイベントテストイベント）占用了一个活动号；从 175 起编号恢复一致。文件内容确实是各自活动的剧情。2026-10-12 按 masterdata 逐话核对了全部 218 个有剧情的活动、1776 话：只有这 5 个活动、40 话对不上。第二个测试活动 186 之后的活动没有偏移；只有两话的 World Link 终章 180、218 用的是 `wl_finale_01`、`wl_finale_02`，也一致。旧版要求 `ScenarioId` 与 masterdata 的 `scenarioId` 完全一致，所以每次 CN 同步都有这 40 话补全原始场景失败（`ScenarioId mismatch`），upstream 状态停在 `data sync skipped: eventStories`，`upstream.state.last_data_version` 也一直不更新。
- 现在两条路径都改为以 masterdata 的 `scenarioId` 为准：官方 CN 导入和原始场景补全。前提是文件内部标签同样是 `event_<活动号>_<话号>` 格式、话号相同、活动号更小；存入的规范 JSON 里，`ScenarioId` 改写为 masterdata 的编号。其他不一致仍然拒收（`TestAdoptRequestedEventScenarioIDOnlyTakesALowerEventLabelOfTheSameEpisode`、`TestOfficialCNImportStoresAnEventFileLabelledOneEventLowerUnderItsMasterScenarioID`、`TestScenarioBackfillAdoptsTheMasterIDOfAnEventFileLabelledOneEventLower`、`TestScenarioBackfillStillRejectsAFileLabelledWithAnotherEpisode`）。
- 部署不需要迁移，也不改任何译文。部署后的下一次 CN 同步会补全这 5 个活动的原始场景，同步成功后记录当前数据版本。

## Phase S：卡牌剧情与区域对话（phase-s-20260924）

这一阶段加入卡牌剧情和区域对话的翻译。后台从 JP、CN、EN 服务器回填日文脚本和官方译文，编辑与 agent 逐行校对，管理员按需触发 AI 翻译或重抓，`zh-CN` 与 `en-US` 各自发布公开文件。本阶段新增数据库迁移 v39，只能前进；内容备份升到 `schemaVersion` 2。

### 部署须知

- 数据库 schema v39 `side_stories`：只新建 `side_stories`、`side_story_episodes`、`side_story_lines`、`side_story_line_localizations` 四张表和索引 `idx_side_story_line_localizations_locale`。外键从故事到译文逐级级联删除，CHECK 约束固定 kind、ID、状态、语言和来源的取值；迁移不写任何行，也不改已有表（`TestMigrationV39UpgradesAV38DatabaseByOnlyAddingSideStoryTables`、`TestV39SideStoryConstraintsRejectInvalidRows`、`TestV39SideStoryRowsCascadeFromStoryToLocalization`）。`TestMigrationsAfterV34MustNotMutateContentTables` 只允许 v39 创建这四张表及其索引。
- 生产自 2026-09-24（`d4825a8`）起已在 v38，所以本阶段部署只执行 v39，执行前自动生成 `/data/moesekai.db.pre-migration-v39.bak`；仍停在 v34 的库走 v34→v39，只在 v35 之前生成一份 `.pre-migration-v35.bak`。数据库记录 v39 之后，旧版本拒绝打开它（`database migration version 39 is newer than this binary`）。
- 内容备份的 `translation-content/manifest.json` 升到 `schemaVersion` 2，新增第四个文件 `translation-content/side-stories.json`。早于 v39 的程序拒绝恢复它，目标库不变：回填之后 `side-stories.json` 超过旧程序给未知文件的 64 MiB 上限，S3 与 Git 恢复在解包时就报 `archive file translation-content/side-stories.json exceeds 67108864 bytes`，更小的备份才会走到 manifest 检查并报 `unsupported translation content schemaVersion 2`；本版本恢复 `schemaVersion` 1 或没有 manifest 的旧备份时，会清空四张 side-story 表。回滚步骤见 `ROLLBACK_RUNBOOK.md`。
- 离线工具的 schema 上限从 38 提到 39：`lyrics-stage` 接受止于 v18–v39 的历史，`lyrics-import-stage`、`lyrics-recovery-import`、`lyrics-recovery-public-candidate` 接受连续的 v27–v39，v40 起拒绝（`TestLyricsImportRuntimeSchemasAllowReviewedV27ThroughV39Contiguously`、`TestRunRejectsUnreviewedV40RuntimeWithoutCreatingOutput`）。
- 新增 env `SIDE_STORY_BACKFILL_ENABLED`（默认 `true`）、`SIDE_STORY_BACKFILL_INTERVAL_MS`（默认 60000，1000–86400000）、`SIDE_STORY_BACKFILL_BATCH`（默认 30，1–500）、`SIDE_STORY_BACKFILL_REQUEST_DELAY_MS`（默认 1000，100–60000）。每次启动都在打开数据库之前校验，非法值会让启动失败，数据库不会先被迁移（`TestSideStoryBackfillConfigurationDefaultsAndIsStrict`、`TestInvalidSideStoryEnvFailsBeforeTheDatabaseIsOpened`）。运行时开关是新设置 `side_story_backfill.enabled`（未设置即为开，管理设置弹窗里可改），它与旧版 CN 自动同步的 `scheduler.enabled` 无关：生产上 `scheduler.enabled` 一直为 false，打开它会在上游版本变化时同步 CN 内容并对新活动剧情自动调用 AI，所以回填不再借用它。想在验证完成前关掉回填，只能在部署时设 `SIDE_STORY_BACKFILL_ENABLED=false`：首轮随服务启动立即运行，而 v38 的程序拒绝写入未知的设置键，没法事先把该设置改为 false。env 为 false 时回填循环根本不启动，没有目录，部署后冒烟里需要故事的几步都做不了；之后要开启只能改 env 并重启，管理设置覆盖不了 env（`TestSideStoryBackfillRunsOnlyWhileItsSettingAndEnvAllowIt`）。
- 新增 6 个上游设置：`upstream.en_masterdata_url`、`upstream.en_masterdata_fallback_url`、`upstream.jp_scripts_url`、`upstream.jp_scripts_fallback_url`、`upstream.cn_scripts_url`、`upstream.en_scripts_url`，分别由 `UPSTREAM_EN_MASTERDATA_URL`、`UPSTREAM_EN_MASTERDATA_FALLBACK_URL`、`UPSTREAM_JP_SCRIPTS_URL`、`UPSTREAM_JP_SCRIPTS_FALLBACK_URL`、`UPSTREAM_CN_SCRIPTS_URL`、`UPSTREAM_EN_SCRIPTS_URL` 首次写入。默认值和主机见 `PRODUCTION_CONTRACT.md`，生产环境按 `validateUpstreamURLSetting` 校验（`TestUpstreamURLSettingsFailClosedInProduction`、`TestSideStorySourcesDefaultToTheStartappMirrorsAndFollowOverrides`、`TestSeedConfigFromEnvSeedsTheSideStorySourceBases`）。这 6 个 env 每次启动、打开数据库之前还会用首次写入时的同一个校验函数（`config.ValidateSetting`）检查原始值：只含空白视为未设置，不安全的地址、控制字符（包括行尾的回车）或超过 8192 字节都会让启动失败，报错为 `side story source configuration: <变量名>: <原因>`（`TestInvalidSideStoryEnvFailsBeforeTheDatabaseIsOpened`）。`.env.example` 列出了这 6 个上游变量和上面 4 个回填变量的默认值。
- 公开文件的去抖重建现在最多等两个窗口：窗口仍是 `FILES_REBUILD_DEBOUNCE_MS`（默认 300000 ms，100–86400000），每次改动重新计时，但从开始等待算起两个窗口后一定开始重建，回填持续每轮写入时也不会一直推迟所有公开文件的发布（`TestDebouncedWriteWaitsOneWindow`、`TestSteadyWritesStillPublishWithinTwoDebounceWindows`）。`/readyz` 在已请求的重建发布之前返回 503：回填首轮（首次部署 v39 时）或任何目录有变化的一轮结束时会请求去抖重建，所以 `/readyz` 首次返回 200 之后可能再回到 503，最长两个窗口，这不算部署失败（见 `ROLLBACK_RUNBOOK.md`）。搜索索引的去抖（`SEARCH_INDEX_DEBOUNCE_MS`，默认 1 小时）同样最多等两个窗口，回填期间持续的改动通知不会让搜索索引一直不重建（`TestSteadyTriggersStillRebuildWithinTwoDebounceWindows`）。
- 磁盘：部署后 `/data` 会同时留着 `.pre-migration-v39.bak` 和 2026-09-24 那次的 `.pre-migration-v35.bak`，首次回填让数据库再增加约 0.2 GB，每次内容备份还要在 `/data/backup-work` 下临时写一份整库 `VACUUM INTO` 快照和约 0.6 GB 的 JSON。按演练时 0.44 GB 的 v38 库估算，稳态约 1.5 GB，备份峰值再加约 1.3 GB，计算方法见 `ROLLBACK_RUNBOOK.md`。

### 接口

- 新增 8 条路由，都用带方法的路由模式，方法不对返回 JSON 404（`TestSideStoryRoutesAreMethodScoped`）。编辑可读列表、详情、快照和回填状态，也可以 PUT；AI、refresh 和触发回填只限管理员（`TestSideStoryRoutesSeparateEditorsFromAdmins`）。没有接上回填 worker 时，需要它的路由返回 `503 side_story_unavailable`（`TestSideStoryRoutesWithoutARunnerAnswerUnavailable`）。用法和示例见 `contracts/editor-api/README.md` 第 8 节。
- `GET /api/editor/v1/stories` 按 `kind`、`locale`、`status` 列出故事及翻译进度，`GET /api/editor/v1/story/{kind}/{id}` 返回全部话和行（`TestSideStoryListFiltersByStatusAndValidatesQuery`、`TestSideStoryDetailValidatesIdentityAndLocale`、`TestListSideStoriesCountsLinesStatusAndPrimarySource`）。列表的 `status` 只按正文和说话人行判定：已抓到日文、但只有官方话标题有译文的故事列为 `untranslated`，`primarySource` 为 `""`，计数字段仍包含标题行。
- `PUT /api/editor/v1/story/{kind}/{id}/{episode}` 经 `strictContentMutation`，每行带 `expectedRevision`，整批全有或全无：未知行返回 `422 unknown_lines`，修订冲突返回 `409 revision_conflict` 并在 `current.conflicts` 里给出当前文本。有改动时，响应前重建该故事的公开文件并广播 `sidestory.updated`（`TestSideStoryUpdateWritesPublishesAndReportsConflicts`、`TestSideStoryUpdateIsAStrictContentMutation`、`TestSideStoryUpdatePublishesThePublicFileIncrementally`、`TestUpdateSideStoryLinesIsAllOrNothing`、`TestUpdateSideStoryLinesValidatesInput`）。只含空白的文本按空串存（`TestUpdateSideStoryLinesStoresWhitespaceOnlyTextAsAnEmptyLine`）。
- `GET /api/editor/v1/story/{kind}/{id}/{episode}/snapshot` 现抓日文脚本，与库里的 SHA-256 比对后，按活动剧情快照的格式导出，控制台的 TXT 导入器可以直接读取（`TestSideStorySnapshotSatisfiesTheConsoleImporter`、`TestSideStorySnapshotRejectsMissingOrChangedScripts`）。快照的 `scenario.scenarioId` 取剧本自身的 `ScenarioId`，所以 `ScenarioId` 只是标签的卡牌剧本也能用 TXT 导入（`TestSideStorySnapshotOfALabelledScriptSatisfiesTheConsoleImporter`）。
- `POST /api/editor/v1/story/{kind}/{id}/ai` 作为 producer 任务 `ai-side-story` 运行，只填空行，写成 `llm`，不覆盖列出目标之后被改过的行（`TestSideStoryAITranslatesThroughTheRunner`、`TestSideStoryAITranslationsOnlyFillLinesUnchangedSinceTheirTargets`、`TestSideStoryAIRunsOnlyOnDemandWithTheLocalePrompt`）。每批单独提交：中途某批失败时，之前已保存的批次立即发布并广播，`details` 末尾带 `translated lines saved before the failure: N`；一行都没写时不发布也不广播。LLM 服务商故障（重试后仍失败，如 HTTP 429 或回复无法解析）返回 `502 upstream_unavailable`，缺少 API key、provider 不受支持和取消仍是 `500 internal_error`（`TestSideStoryAIPublishesExactlyWhenItSavedLines`、`TestSideStoryAIMapsLLMFailuresToUpstreamUnavailable`）。判断依据是 translator 的类型化错误 `ErrLLMFailed` 与 `ErrLLMKeyMissing`，不再匹配错误文本，所以服务商回复里即使出现缺 key 的文字，也仍返回 502（`TestSideStoryAIClassifiesLLMFailuresByType`、`TestCallLLMWrapsTypedErrors`）。`en-US` 使用单独的英文 prompt，已有调用方的中文 prompt 逐字节不变（`TestExistingLLMCallersKeepTheChinesePromptByteForByte`）。
- `POST /api/editor/v1/story/{kind}/{id}/refresh` 立即重抓一个故事的日文、CN、EN 脚本并导入，不受回填的请求间隔限制（`TestSideStoryRefreshReturnsTheRunnerApplies`、`TestRefreshSideStoryFetchesEveryLocaleNow`）。某一话的日文抓取失败时，只有后台回填还会再抓这一话，才记进 `lastError` 并安排重试；否则只在响应里返回，已有的脚本、行和状态不变（`TestApplySideStoryJPFailureLeavesAStoredScriptTheBackfillWillNotFetchAgain`）。`GET` / `POST /api/editor/v1/stories/sync` 读取回填状态或立即唤醒一轮（`TestSideStoryBackfillRoutes`）。
- 新 SSE 事件 `sidestory.updated` 与 `sidestory.sync`（`TestSideStoryEventNamesMatchTheConsoleVocabulary`）。

### 后台回填

- `translator.SideStoryBackfill` 在服务进程里按轮运行：到期时从 masterdata 重建目录，再以请求间隔抓取到期的话，每 5 话在编辑准入和共享内容锁下写入一次。请求间隔跨轮保持，只约束后台回填（`TestSideStoryBackfillKeepsTheRequestDelayAcrossRounds`）。它不是 producer，不调用 LLM，producer 运行时整轮推迟，最迟 5 秒后重试；在发出任何请求之前就推迟的一轮不覆盖上一轮的时间、统计和错误，回填面板不会显示「0 话」和英文的推迟提示（`TestSideStoryBackfillKeepsTheLastRoundWhileDeferredToAProducer`、`TestSideStoryBackfillReportsARoundDeferredAfterItsCatalogRequests`、`TestSideStoryBackfillRoundImportsOfficialChineseAndEnglish`、`TestSideStoryBackfillDefersWritesWhileAProducerRuns`、`TestSideStoryBackfillRunsOnlyWhileItsSettingAndEnvAllowIt`、`TestServicesConnectTheSideStoryRunnerAndStopItOnShutdown`）。一轮结束后再等 `SIDE_STORY_BACKFILL_INTERVAL_MS` 才开始下一轮：默认值下 30 话的抓取约 145 秒（每次请求约 1.7 秒），加上 60 秒间隔约 205 秒一轮，约 5.6k 话的首次回填需要 10–11 小时，约 1,500 次上游请求/小时（`contracts/editor-api/README.md` 8.8、`ROLLBACK_RUNBOOK.md`）。
- 官方 CN/EN 文本按 TalkData 下标与日文配对。条数不符时，该语言标为 `mismatch`，一行都不写。脚本按资源路径识别，脚本内的 ScenarioId 字段只是标签，不做比较（真实脚本里有 `016048_rui01 のコピー`、`★4冬弥・泉_前半` 这样的值）。超过一半的含假名正文与日文相同（镜像站还在提供新上架脚本的日文占位）时同样一行都不写，但该语言保持 `pending`，`lastError` 记 `zh-CN: official script repeats the Japanese text` 或 `en-US: official script repeats the Japanese text`，与 404 一样 24 小时后重试、不计入 attempts。官方文本覆盖文本不同的 `official` 行，并接管所有 `llm` 行（文本相同的 `llm` 行也改为 `official`、`sync`，revision 加 1），从不改动 `human` 行（`TestApplySideStoryOfficialImportTakesOverIdenticalLLMRows`、`TestApplySideStoryOfficialImportPairsByTalkDataIndex`、`TestApplySideStoryOfficialImportRejectsMismatchedScriptsAndRetriesAMirroredOne`、`TestSideStoryBackfillKeepsHumanRowsAndRefreshesTheCatalogOnDataVersionAndAge`）。
- 已列出资源路径的 CN/EN 脚本返回 404（镜像还没同步）时，该语言保持 `pending`，`lastError` 记 `zh-CN: not found` 或 `en-US: not found`，24 小时后重试，不计入 attempts；另一种语言同时有暂时性错误时，按那边较早的退避时间重试。已导入过的日文脚本变化时，这次没有抓取的语言回到 `pending`，下一轮就抓，另一种语言这次 404 也不必等 24 小时；另一种语言的暂时性错误仍按它的退避时间。目录里 CN/EN 资源路径变化使该语言回到 `pending`，或 JP 资源路径变化时，同时清零 attempts 和下次重试时间，新路径下一轮就抓，不等旧路径的 404 重试；`lastError` 也随之清掉，只保留仍处于 `mismatch` 或 `error` 的语言那一段，因为这些语言不会再抓（`TestSyncSideStoryCatalogKeepsTheReasonOfALocaleLeftInMismatch`）。CN/EN 资源路径变空、该语言变为 `absent` 时，`lastError` 删去该语言那一段；这一话仍在等其他重试时，日文段、另一种语言的段和重试时间保留，否则同样清零 attempts 和下次重试时间（`TestSyncSideStoryCatalogRequeuesChangedOfficialPathsAndMarksRemovedOnesAbsent`、`TestSyncSideStoryCatalogKeepsTheJPReasonOfAVanishedPathOnlyWhileQueued`）。日文脚本没变时，已 `imported` 的语言后来遇到 404 或镜像返回日文仍保持 `imported`，不安排重试，也不返回、不记录任何消息，回填面板不把它算作「错误」或「待重试」（`TestApplySideStoryKeepsAnImportAgainstALaterMissingOrMirroredFetch`）；处于 `mismatch` 或 `error` 的语言，在另一种语言重试或日文失败时保留自己那段 `lastError`（`TestApplySideStoryKeepsTheReasonOfALocaleLeftInErrorWithoutAFetch`）。`absent` 只表示该服务器的 masterdata 没有这一话的资源路径（`TestApplySideStoryOfficial404StaysPendingAndRetriesADayLater`、`TestSideStoryBackfillRetriesAMirrorServingJapaneseAndA404ADayLater`、`TestApplySideStoryRequeueAndANewAssetPathOutrankAnother404`、`TestSideStoryProgressCountsStatesPerKind`）。
- `SideStoryCatalogResult` 新增 `OfficialTitlesWritten`、`TitlesReplaced` 与 `DroppedHumanTitles` 三个计数。JP 话标题变化时，旧标题行连同全部译文删除，计入 `TitlesReplaced`；其中的人工译文计入 `DroppedHumanTitles`，每个 kind 记一行日志 `[side-story] <kind> catalog: changed JP episode titles deleted <N> human title translation(s)`。`NewStories`、`NewEpisodes`、`OfficialRequeued`、`OfficialTitlesWritten` 或 `TitlesReplaced` 不为零的目录刷新算作有改动（只删了官方标题的 JP 标题变化也算），会请求去抖重建并广播 `sidestory.sync`（`TestSyncSideStoryCatalogWritesOfficialTitlesUnderTheOfficialWriteRule`、`TestSideStoryBackfillRebuildsOnCatalogTitleChangesAndLogsDroppedHumanTitles`）。
- 每轮摘要 `lastRound` 把 `errors`（日文没抓到，或某语言变成 `error`/`mismatch`）和 `retrying`（其余带 `lastError`、等待自动重试的话，如 404、镜像仍返回日文、暂时性错误）分开计数，控制台回填面板分别显示「错误」和「待重试」（`TestSideStoryBackfillRetriesAMirrorServingJapaneseAndA404ADayLater`、`TestSideStoryBackfillBacksOffTransientErrors`）。2026-09-24 本地用真实上游回填时，CN 镜像对 1234–1367 号卡已抓取的话约七成仍返回日文，它们都计入 `retrying`。
- 内容备份恢复成功后，`afterContentRestore` 先退役协作会话，再调用 `TriggerSideStoryBackfill(true)`，回填开启时不必等 6 小时就重建目录。恢复期间仍持有 producer 门禁，被唤醒的一轮先推迟，之后最迟每 5 秒重试一次，门禁释放后就刷新；回填关闭期间请求的刷新保留到重新开启后的第一轮（`TestAfterContentRestoreRefreshesTheSideStoryCatalog`、`TestSideStoryBackfillKeepsACatalogRequestMadeWhileDisabled`）。
- 卡牌和区域两个目录分别记录刷新时间：哪个失败就只有它 10 分钟后再试，另一个不重抓；手动「刷新目录」失败时也一样，即使距它上次成功刷新不到 6 小时（`TestSideStoryBackfillRetriesAKindWhoseRequestedRefreshFailed`）；`catalogRefreshedAt` 取两者中较早的一次，两个都成功之前为空（`TestSideStoryBackfillRetriesOnlyTheCatalogKindThatFailed`）。masterdata 文件在所有源上都遇到暂时性错误时隔 500 ms 再试一次，与现有 masterdata 路径一致（`TestSideStoryMasterdataRetriesATransientFailureOnce`）。`upstream.state.last_data_version` 变化后的下一轮也会刷新目录。这个值由 upstream watcher 的轮询写入（需要 `scheduler.enabled`），也由管理员在管理设置里手动「立即检查」或「强制同步」上游时写入：还没有记录时写入基线，有新版本时由随之执行的 CN 同步写入；之后成功的手动 CN 同步也会写入检查发现的新版本。生产关闭 `scheduler.enabled`，只有这类手动操作会触发它，平时靠 6 小时周期或「刷新目录」。
- 每轮释放写入锁之后逐个重建本轮写过剧集的故事的公开文件，只有目录变化或某个故事发布失败时才请求去抖的全量重建（`TestSideStoryBackfillPublishesEpisodeWritesPerStoryAndRebuildsOnlyForTheCatalog`）。后台的日文脚本变化删掉人工译文时，记一行日志 `[side-story] <kind> <id> episode <key>: changed JP script deleted <N> human line translation(s)`（`TestSideStoryBackfillLogsHumanLinesDeletedByAJPScriptChange`）。
- 日文抓取的暂时性失败从 10 分钟起翻倍退避，最长 24 小时，404 等其他失败 24 小时后重试；抓脚本时按源依次尝试，区域对话不走 JP fallback（`TestSideStoryBackoffDoublesFromTenMinutesUpToADay`、`TestFetchSideStoryScriptClassifiesFailuresAndTriesTheNextBase`）。区域分类与主站的 `getAreaCategory` 一致（`TestSideStoryAreaCategoryMatchesTheMainSite`）。

### 公开文件

- `zh-CN` 写到 `/files/translation/cardStory/card_<cardId>.json` 与 `/files/translation/areaTalk/group_<n>.json`，`en-US` 写到 `/files/v2/en-US/translation/` 下的同名路径，`n` 为 JP actionSet ID 整除 100，没有其他语言的镜像。每话和每个文件的 `source` 取 `official_cn`、`official_en`、`human` 或 `llm`（`TestSideStoryFilesJSONBytes`、`TestSideStoryPublicFilesProjectTranslatedTalkBySource`、`TestSideStoryPublicAreaFilesGroupByActionSetHundreds`、`TestFullRebuildServesSideStoriesInZhCNAndEnUSOnly`、`TestRebuildSideStoryRepublishesAndWithdrawsOneFile`）。
- 增量发布和增量撤下都记下所在的 epoch，正在进行的全量重建不会用旧字节覆盖它们：重建期间首次发布的文件保留，重建期间撤下的文件不会被恢复（`TestFullRebuildKeepsASideStoryFileFirstPublishedDuringIt`、`TestFullRebuildDoesNotRestoreASideStoryFileWithdrawnDuringIt`）。
- 同一个公开文件的两次按故事发布（编辑器 PUT、refresh、AI 与回填轮次）依次执行：从读两种语言到写出文件都持有 filesvc 的互斥锁，先读库的一次不会用旧字节覆盖刚提交的编辑，区域对话同组的其他故事也一样（`TestSideStoryPublicationDoesNotReplaceALaterOne`）。
- 旧备份布局 `WriteAllContext` 的文件集合不变（`TestWriteAllContextLeavesSideStoriesOut`）。`TestSideStoryProjectionAndListScale` 在 3000 个故事 × 2 话 × 40 行加标题、两种语言的数据上检查投影和列表。

### 备份

- `translation-content/side-stories.json` 带齐四张表的全部列，与其他内容在同一个恢复事务里恢复；删除之前先逐行校验，被篡改的备份不会改动目标库（`TestSideStoryBackupRestoresEveryRowExactly`、`TestSideStoryRestoreRejectsTamperedRowsAndLeavesTheDatabaseUnchanged`、`TestS3BackupCarriesSideStoriesThroughTheManager`）。
- manifest 的文件集合必须与 `schemaVersion` 对应：v1 恰好 3 个文件，v2 恰好 4 个；v1 与旧格式恢复时清空 side-story 表（`TestTranslationContentManifestFileSetMatchesItsSchemaVersion`、`TestRestoreWithoutSideStoriesClearsTheSideStoryTables`、`TestS3RestoreOfSchemaVersion1BackupClearsSideStories`）。
- `side-stories.json` 的单文件上限为 512 MiB，是两种语言全部译完时估计的约 218 MiB（±15%）的两倍多，因为一个超限文件会让两个目标的整次备份失败；记录总数上限从 1,000,000 提到 2,000,000；其余上限不变（`TestSideStoriesContentFileHasItsOwnSizeLimit`、`TestTranslationContentRecordLimitLeavesRoomForProductionScaleSideStories`）。
- Git 目标每次只推一个文件：`BackupAllContext` 生成一份归档，`publishGitBackupArtifactContext` 用 `backup.tar.gz`（设置了 `MOESEKAI_BACKUP_ENCRYPTION_KEY` 时为 `backup.enc`）替换分支上的全部内容（`TestBackupAllUsesOneSnapshotForS3AndGit`）。GitHub 拒收超过 100 MiB 的文件，所以这个文件必须低于该上限。2026-09-24 的上游探测估计 `side-stories.json` 为 173–192 MiB 的 JSON、gzip 后 23–26 MiB（误差约 ±15%），整个归档约 66–70 MB。

### gachaInfo

- `gachaInfo` 不再导入官方 CN：国服 `gachaInformation` 是国服自己的公告（国服日期、周年序号、规则），不是日文的译文。`extractGachaInfo` 只按原样登记日服 `summary`、`bubbleText`、`description` 键，新键待译，已有译文不变，由 AI 按需翻译或由编辑与 agent 填写（`TestExtractGachaInfoRegistersExactJPKeysWithoutCN`）。生产的 `gachaInfo.json` 目前为 `{}`，没有已存的配对需要清理；这些键在下一次 CN 同步（设置里的「数据更新（CN 同步）」或管理设置的「强制同步」）时登记。
- `collectPair` 不再让后面缺国服文本的记录把同一日文已配对的官方中文清空，例如日服独有的复刻卡池与国服已有的卡池同名时；按 2026-09-25 的真实 `gachas.json`，`gacha` 分类的提取结果因此多保留 5 个卡池名的国服译名（如「初心者応援メモリアルセレクトガチャ」）（`TestExtractGachaKeepsCNNameSharedWithLaterJPOnlyGacha`、`TestCollectPairKeepsCNOverLaterRecordWithoutCN`）。

### 控制台与主站

- 控制台新增「卡牌剧情」「区域对话」两个分类：侧边栏筛选与分组、逐行编辑（409 时显示服务器版本并保留草稿）、管理员的 AI 与重抓按钮、按快照整话导入 TXT、回填进度面板，并订阅两个新的 SSE 事件（`web/tests/side-story-console.test.mjs`、`web/tests/side-story-txt-import.test.mjs`）。管理设置弹窗列出 6 个新的上游设置（`web/tests/admin-settings.test.mjs`）。
- 控制台细节：报错显示服务端 `details` 里的具体原因（如 AI 批次失败的 HTTP 429），`upstream_unavailable` 显示为「上游服务暂时不可用，请稍后重试」，AI 路由的 LLM 故障不再被说成上游剧本无法获取，`already_running`、`draining`、`internal_error` 有中文说明；`mismatch` 显示为「剧本结构不一致」；重抓结果和工具栏只按当前语言的状态区分「有错误」与「待重试」，404 和镜像仍返回日文不再算失败；TXT 导入把与不含假名的日文相同的文本（一歌、奏这类中日同形的名字）当作译文，与服务端官方导入的规则一致；在从未保存过的空行上「保存并下一条」只跳到下一条，不再写入永久的人工空行；来源修改和 TXT 批量遇到 409 时，对当前选中的行显示「采用服务器版本」；TXT 核对途中切换剧情、语言或话数不会让导入按钮一直停在「正在核对 TXT…」；1.5 秒内切换语言不会被旧语言的列表覆盖（`web/tests/side-story-console.test.mjs`、`web/tests/side-story-txt-import.test.mjs`、`web/tests/side-story-editor.test.mjs`）。管理设置新增「卡牌剧情/区域对话后台回填」开关。
- 控制台修复：在从未保存过的剧情行上改来源不再写入人工空行，该行的来源下拉框锁定；已保存的行输入纯空白时按空串保存；冲突落在没有草稿的选中行时，输入框换成服务器译文，横幅只提供「知道了」和「重新载入本篇」；手机宽度下远端修改横幅的按钮换到说明文字下一行；结果不确定的来源修改失败后，重新校对会保留其他行的未保存草稿（`web/tests/side-story-editor.test.mjs`）。收到 `sidestory.sync`、且打开的剧情出现只有回填才会造成的变化（标题、话数、已获取话数或行数变化，或官方译文条数增加）时，没有草稿就自动重新载入本篇，有草稿则显示远端修改横幅，草稿保存、采用远端版本或放弃后再重载；重载后仍选中原来那一行，等草稿保存后才重载时也一样；自己的保存与 sync 合并成一次列表载入时，不会被当成回填的改动（`web/tests/side-story-realtime-sync.test.mjs`、`web/tests/side-story-realtime-reload.test.mjs`）。工具栏新增「重新载入本篇」，重载后仍选中原来那一行（`web/tests/side-story-reload-selection.test.mjs`）；剧本还没载入或没获取时不再显示「已全部翻译」，`ja-JP` 视图显示各话条数；回填面板的导入状态沿用工具栏的名称，展开时回填正在运行或已到下一轮时间就每 15 秒刷新一次进度，这个轮询失败时不弹提示、保留上次的进度，展开时的首次载入和「刷新进度」按钮失败时仍会提示，它们还在进行时轮询先等它们结束，不会盖掉它们的失败提示；触发回填时如果正在运行，提示本轮结束后续跑一轮（`web/tests/side-story-toolbar-status.test.mjs`、`web/tests/side-story-toolbar-reload.test.mjs`、`web/tests/side-story-panel-labels.test.mjs`、`web/tests/side-story-panel-poll.test.mjs`、`web/tests/side-story-catalog-sync.test.mjs`）。AI 翻译等 producer 任务没跑完就失败时，顶部进度条在任务结束时消失，不再一直停在失败前的进度（`web/tests/console-progress-line.test.mjs`）。区域对话搜索也匹配侧栏分组名，搜索框的提示也写明了分组名；打开卡牌剧情或区域对话载入失败时，报错显示中文说明和 details（如「剧情不存在」），不再只显示 `not_found` 这类错误码（`web/tests/side-story-entries-errors.test.mjs`）；`script_changed` 提示请管理员先重新获取剧本，`already_running` 说明同步、AI 翻译或备份恢复任一任务都会挡住操作（`web/tests/side-story-console.test.mjs`）。TXT 导入（活动剧情与卡牌/区域剧情）只在 `zh-CN` 预览时把对白标点转成中文，`en-US` 保留原标点（`web/tests/event-txt-import.test.mjs`、`web/tests/side-story-txt-import.test.mjs`）。
- 上线前复审修复：「保存并下一条」按 key 从最新的条目里取下一行，保存期间协作者对下一行的修改会显示在输入框里，不会被再次保存改回旧译文（活动剧情同样适用）；按 README 8.3 交还给 AI、文本为空且来源不是人工的行，以空输入「保存并下一条」或在未保存提示中「先保存」都跳过写入，该行仍留给 AI 和官方导入，清空一条有文本的 AI 行则照常存成空的人工行，通过来源下拉框显式改来源也照常写入（`web/tests/side-story-editor.test.mjs`）。卡牌剧情与区域对话的列表刷新从第一次请求算起最迟 1.5 秒载入一次，agent 连续保存时侧栏、回填后的自动重载和回填面板进度也按时更新；刷新窗口到点时同类型的列表载入还在进行，就等它结束（采用或失败）后立即再载入一次，慢速网络下连续保存时列表照样会被采用；`sidestory.sync` 的重载判断只交给它登记之后开始、结果被采用的那次列表载入，载入被取代、失败或进行中又收到一次 sync 时，改动都留给下一次载入比对；卡牌剧情搜索接受侧栏显示的 `#1473` 写法（`web/tests/side-story-catalog-refresh.test.mjs`）。回填面板展开后首次载入进度失败时，15 秒轮询静默重试到拿到状态，面板不会一直停在「正在载入…」（`web/tests/side-story-panel-poll.test.mjs`）。有草稿时收到回填、之后按 Esc 关闭当前条目并选择放弃或保存，许诺的自动重新载入照常进行（`web/tests/side-story-realtime-reload.test.mjs`）。服务器不可达时，提示显示「<操作>失败：无法连接服务器」，不显示浏览器的英文报错（Failed to fetch / Load failed / NetworkError）（`web/tests/side-story-console.test.mjs`）。TXT 导入（活动剧情与卡牌/区域剧情）按标点转换前的 TXT 原文、逐行去掉首尾空白后判断是否仍是日文，保留 `…`、ASCII 标点或行尾全角空格的日文行不会被当作人工译文写入；zh-CN 保留「……」，不改写为「......」；正文换行数与日文不一致的行仍可勾选但不默认勾选，说明列写出两边的换行数；活动剧情预览仍把与日文相同的文本当作未翻译，因为这类行在 zh-CN 保存时常因缺少旧表记录返回 404（`web/tests/side-story-txt-import.test.mjs`、`web/tests/event-txt-import.test.mjs`）。
- 主站 Moesekai（分支 `feat/side-story-translation-20260924`）在 JP 服务器、界面语言为 `zh-CN` 或 `en-US` 且开启翻译时读取这些文件：卡牌页按 `seq` 合并前后篇，区域对话页按 JP actionSet ID 选 `group_<n>` 并以 scenarioId 合并；两个页面在 `serverSource` 从 localStorage 恢复前后各加载一次时丢弃过期的那一次，区域页不会因此只显示日文；查找译文时先用原文、再用去掉首尾空白的原文，与后端的行键一致，活动剧情里以 U+3000 结尾的少数行（如 `event_109_08` 的哼唱行）也能匹配（`web/tests/characterization/side-story-translations.characterization.test.mjs`）。

## 修复轮（remediation-20260922）

这一轮让 agent 脚本能直接通过 HTTP 读取、提交并发布整首歌词（恢复导入台账里的歌曲也可以），让旧版歌词在首存之后仍可编辑，新增 `gachaInfo` 分类，并修复备份、协作和控制台的一批缺陷。本轮新增数据库迁移 v37 与 v38，都只能前进。

### 部署须知

- 数据库 schema v37 `lyrics_source_artifacts_projectsekai_fandom_origin`：只重建 `song_lyrics_source_artifacts` 一张表。provider `vocaloid_fandom` 除 `https://vocaloid.fandom.com` 外也接受 `https://projectsekai.fandom.com`，其余表定义、索引、三个触发器和全部行都原样保留；迁移在关闭外键的事务里执行，提交前跑 `PRAGMA foreign_key_check`。`TestMigrationsAfterV34MustNotMutateContentTables` 只为 v37 放行这一次逐列复制重建，`TestMigrationV37RebuildsSongLyricsSourceArtifactsVerbatim` 逐表比对迁移前后的行和 schema 对象。在含 787 行 artifact 的内嵌 seed 夹具上，打开数据库并完成 v37 与 v38 约 0.8 s（含迁移前备份和完整性检查）。
- 数据库 schema v38 `lyrics_recovery_takeovers`：只新建 `lyrics_recovery_takeovers` 一张表，外加一个索引和三个只做 RAISE 的触发器，不写任何行，也不改已有表（`TestMigrationV38OnlyCreatesTheTakeoverTable`）。表里的可空列 `localizations_json` 在第 8c 波原地加入，此时 v38 还没有部署到任何环境。`TestMigrationsAfterV34MustNotMutateContentTables` 把 `lyrics_recovery_` 前缀也算作内容表，只为 v38 放行这张表的 `CREATE TABLE`、`CREATE INDEX` 和只含 RAISE 的触发器（`TestCreateOnlyStatementAllowsOnlyTheNamedTableIndexAndRaiseTriggers`）。一旦有接管记录，内容备份的 `translation-content/lyrics.json` 就带 `recoveryTakeovers` 字段，旧版本恢复时会按未知字段拒收。
- `main` 目前停在 v34，所以这个分支的首次部署走 v34→v38：一次启动依次跑完 v35–v38，只在 v35 之前自动生成一份 `/data/moesekai.db.pre-migration-v35.bak`。部署与回滚步骤见 `ROLLBACK_RUNBOOK.md`。
- `workspaceverify` 的外部 workspace manifest 从 schema 3 升到 4，编辑门禁合同 version 从 2 升到 3；`producerProof` 从布尔值改为 `none` / `optional` / `required`。按 schema 3 构建的 SekaiText-Moe workspace 产物会被验证器拒绝。生产使用 `WORKSPACE_MODE=disabled`，不受影响。
- 恢复早于 `gachaInfo` 的备份时，该分类按空分类恢复，会清掉当前的 `gachaInfo` 词条，这与其他分类的恢复语义相同。

### 写入接口与门禁

- 为 agent 脚本重新挂载 `PUT /api/entry`、`PUT /api/lyrics/save`、`POST /api/lyrics/publish`，与对应的 `/api/editor/v1/*` 路由共用同一个鉴权包装和处理函数；其余六条无版本号写路由仍返回 JSON 404（`TestAgentAliasRoutesMatchTheirV1Twins`）。
- 内容写入的 `X-Moe-Loaded-Producer-State` 改为可选。不带时 `strictContentMutation` 按宽松门禁处理：取得编辑准入并持有共享内容锁，producer 运行中返回 409；带了但畸形返回 400，过期返回 409，与之前相同。只有 `POST /api/editor/v1/lyrics/{musicId}/collab-ticket` 与 `POST /api/editor/v1/backup/push` 仍强制该头，缺少时返回 428。`workspaceverify` 的路由合同和 `api_test.go` 也按这套规则更新（`TestStrictContentMutationWithoutHeaderUsesLenientAdmission`、`TestContractStatesLenientContentAdmissionAndRequiredBackupProof`）。
- 不带该头的 verified 导入保存不再返回 428，导入授权改为与保存时观察到的门禁状态比对（`TestLyricsSourceImportSaveWithoutProducerHeader`）。

### 歌词

- 新增 `PUT /api/editor/v1/lyrics/document`（仅管理员）：一次提交整首歌，写成 source-v3 文档加 `zh-CN` 本地化并直接发布，响应里的 `document` 与公开详情逐字节一致。
  - `dryRun` 执行与正式提交相同的写入后回滚，不留下任何改动（第 8d 波起，见下文）。注音写成 `{漢字|かな}`。至少要有一行 `zh` 和一个署名，`en` 非空会被判为 issue。
  - 被恢复导入台账认领的歌曲在首次发布时由本路由接管，见下文「恢复台账接管与导出」。
  - 替换时清除撤下标记，把该曲的内嵌 seed 台账项从 `inserted` 改记为 `preserved_existing`，并立即关闭该曲所有旧的协作房间。
  - 测试：`TestLyricsDocumentRoutePublishesTheServedV3Detail`、`TestDocumentPublishClosesTheLiveRoomOfTheFencedEpoch`。用法见 `contracts/editor-api/README.md`。
- 支持 `projectsekai.fandom.com` 作为 `vocaloid_fandom` 的来源站点：涉及 `LyricsSourceProviderOrigins`、`ValidateLyricsSourceFixedIdentity`、`validPublicV3RevisionURL` 和 v37（`TestPublishLyricsDocumentServesProjectSekaiFandomSource`）。
- 旧版歌词首存之后仍可修改来源、行结构和日文，store 与协作 checkpoint（`validateImmutableDraft`）两条路径都已放开，普通首存也接受受管 Vocaloid Wiki 来源；verified preview/import 仍只用于首存（`TestPublishedLegacyLyricsAcceptProvenanceAndJapaneseEdits`、`TestOrdinaryFirstSaveAcceptsCompleteManagedProvenance`、`TestCheckpointCommitsSavedLegacyJapaneseAndLineStructureEdits`）。
- source-v3 歌曲的 `publish` / `unpublish` 不再返回 `422 unsupported_publication`，改由 `SetSourceV3LyricsWithdrawn` 写入或清除撤下标记。成功时返回 200 和未改动的 rendition 文档；revision 不符返回 409 `revision_conflict`，`current` 为当前文档（`TestSourceV3UnpublishAndPublishToggleTheServedSong`）。
- rendition 编辑器现在会保存独立 Game 面的排版（`TestLyricsRenditionEditorPersistsIndependentGameLayout`）。没有任何译文时只改排版的保存，由 500 改为 `422 translation_required`（`TestLyricsRenditionLayoutOnlySaveWithoutTranslationRequiresTranslation`）。
- 旧版 v1 详情只在修订 URL 符合 v3 规范规则时输出 `attributions`，否则只保留 `attribution`，避免 pjsk.moe 整首拒收（`TestServedLegacyV1DetailAttributionsPassTheMainSiteRules`）。

### 恢复台账接管与导出（第 8 波）

- 恢复导入台账（`lyrics_recovery_import_items`）里的歌曲现在可以用 `PUT /api/editor/v1/lyrics/document` 整曲发布，不论条目带 source 文档还是只有可用性状态。
  - 第一次非 dryRun 的发布在同一事务里、删除恢复 source 文档之前，向 `lyrics_recovery_takeovers` 写一行接管记录：优先取拥有当前 source 文档的台账条目，并逐字保存该文档；没有这样的条目时取最新条目。
  - 台账各行保持不变。dryRun 和被拒绝的发布都不写接管记录。
  - 测试：`TestPublishLyricsDocumentTakesOverRecoveryLedgerSongs`、`TestRecoveryTakeoverSupersedesTheItemOwningTheSourceDocumentOrElseTheNewestItem`、`TestPublishLyricsDocumentRecordsNoRecoveryTakeoverWhenThePublishIsRefused`、`TestV38TakeoversMatchTheirItemAreImmutableAndCascadeWithTheLedger`。
- 接管后的歌曲在编辑器 provenance（`resolveLyricsRenditionEditorProvenance`）、目录（`CatalogMusic` 不再报台账的 `lyricsAvailabilityState`）和公开投影里都按普通编辑器发布的歌曲处理；之后再发布不会写新的接管记录，也没有接口能撤销接管。
- 内容备份：`translation-content/lyrics.json` 新增可选字段 `recoveryTakeovers`，导出、恢复和恢复图校验都已接入，被取代的文档仍按原条目校验 artifact 与 contribution；没有该字段的旧备份照常恢复（`TestRecoveryTakeoverBackupRoundTripsAndStillOpensInTheEditor`、`TestPreTakeoverBackupRestoresAndItsSongsCanBeTakenOver`、`TestRecoveryTakeoverRestoreRejectsTakeoversThatDoNotMatchTheLedger`）。
- 新增 `GET /api/editor/v1/lyrics/document?musicId=N`：编辑即可调用，不需要 producer 头，也不取内容锁。
  - 它把公开站当前提供的详情（v1–v4）转成 PUT 的请求体，`expectedRevision` 已填好；请求格式装不下的内容逐条列在 `warnings` 里。公开站没有该曲时返回 `404 not_found`（`TestLyricsDocumentExportRouteReturnsTheServedSongAsARequest`、`TestPublicLyricsDetailReturnsACopyOfTheServedBytes`）。
  - 内嵌基线包全部 694 首的往返结果见下文第 8b 波（`TestLyricsDocumentExportRoundTripsTheEmbeddedBundle`）。
- PUT 接受页面名含 `?`（写作 `%3F`）的维基链接（`TestParseLyricsDocumentSourceURLAcceptsQuestionMarkTitles`）。
- 旧版 v1 歌曲只凭来源发布（不填署名）时，还要求公开详情能从来源给出 `attributions`，否则返回 `422 incomplete_publication`。此前这类歌曲可以发布，但公开详情既没有 `attribution` 也没有 `attributions`，会被 pjsk.moe 拒收（`TestSourceOnlyLegacyPublicationRequiresAServedSourceAttribution`）。
- 控制台协作保存（`POST /api/editor/v1/lyrics/{musicId}/checkpoint`）改动了 source-v3 文档时立即请求重建（`PublishNow`），不再等去抖重建；没有改动时不触发（`TestLyricsCheckpointOfAChangedSourceV3DocumentPublishesImmediately`）。
- 控制台歌词编辑：
  - 旧版（v1/v2）歌曲在有可保存修改时发布或取消发布，会先保存，保存成功后才发布，按钮为「保存并发布」/「保存并取消发布」。保存失败或修订冲突时发布状态不变，对话框保留并显示原因，冲突时可以「载入服务器版本」；发出发布请求前还会再核对一次共享文档与已保存内容（`tests/lyrics-publication.test.mjs`）。
  - 发布对话框的“先保存”分支、警告文字和发布前检查改看 `saveable`，不再只看本客户端的 `dirty`，协作者留下的未保存修改不会再被当成“已保存草稿”。
  - 其他客户端保存后，本客户端的撤销栈会清空（`retireLocalHistory`）：已被别人保存的修改不再让本客户端保持 dirty，放弃时也不会回退已保存内容；服务端快照之后、广播到达之前做的修改仍算未保存，可以保存。检查点边界改为按撤销栈项截断，广播先于本客户端的保存响应到达时，保存期间的新修改不会被丢掉（`tests/lyrics-document-loader.test.mjs`、`tests/yjs-collaboration-contract.test.mjs`）。撤销历史已被清掉的修改不能再用“放弃”回退，它们作为共享的未保存修改留在房间里。
  - 已撤下的 source-v3 歌曲保存后提示「已保存（当前已撤下，未公开）」，保存按钮为「保存（已撤下）」（`tests/lyrics-document-view.test.mjs`）。是否撤下看目录条目的 `lyricsWithdrawn`，见第 8b 波。

### 导出往返、草稿冲突与恢复修正（第 8b 波）

- 整首文档请求新增四种可选写法，此前合法的请求仍编译成同一份文档：
  - 行的 `segments[]` 携带分段演唱者：各段 `ja` 拼接后必须等于整行 `ja`，每段单独解析，注音不能跨段（`TestLyricsDocumentSegmentsCarryPerSegmentPerformersInTheirOrder`、`TestLyricsDocumentSegmentsAreValidated`）。
  - `game: "only"` 表示只有 Game 的 rendition；全曲只有这类 rendition 时公开为 `game_only`（`TestLyricsDocumentGameOnlyRenditionKeepsTheServedState`）。
  - rendition 的 `translationCredits` 替换文档署名，不论该 rendition 有没有译文；`{}` 表示不署名（`TestLyricsDocumentRenditionCreditsReplaceTheDocumentCredits`）。
  - `ja` 里 `{{`、`}}` 写字面的花括号，此前这两种写法一律被拒（`TestLyricsDocumentMarkupEscapesLiteralBraces`）。
- 行与分段的演唱者按给出的顺序保存，只去掉重复；只有 rendition 的演唱者名单仍按 ID 排序。
- 行长度的报错写明实际上限：`ja` 8192 字节，`zh` 16384 字节（`TestLyricsDocumentLineLimitsNameTheEnforcedSizes`）。
- 尚未发布的旧版草稿不会再被悄悄覆盖。导出的 `expectedRevision` 和 PUT 的冲突比较都取 `conflictRevision`：先取旧版发布、内嵌包、已编辑的 source-v3 译文（revision 大于 1 时才计入）三者中最新的 revision，再与旧版草稿 revision 取较大者。导出新增警告 `unpublished_draft_replaced`。GET 与 PUT 之间有人保存旧版草稿时，PUT 返回 409，详情为 `expectedRevision N does not match the current revision M`（`TestExportLyricsDocumentReportsAnUnpublishedLegacyDraftThatPUTReplaces`、`TestExportLyricsDocumentReportsADraftOverALegacyPublication`）。
- 请求格式现在装得下分段演唱者、只有 Game 的 rendition、演唱者顺序、字面花括号和 rendition 自己的署名，第 8 波为这五项设的导出警告已删去。
- 基线包往返测试改为真实 PUT，发布后再导出一次，要求没有警告且请求不变；只允许 `lyricsDocumentRoundTripPermittedWarnings` 列出的警告，并逐行比较（`TestLyricsDocumentExportRoundTripsTheEmbeddedBundle`）。最终结果：
  - 694 首里 1 首完全相同，642 首只在白名单字段上不同。
  - 50 首还有差异，都有对应警告：Game 投影改为 independent 34 首，来源链接重新编码 18 首。
  - 1 首（795，来源在 `zh.moegirl.org.cn`）被 PUT 拒收，导出时已有 `source_unsupported` 警告。
  - 逐行比较的 48661 行没有差异。
- 内容备份与恢复：
  - 接管记录计入 `lyrics.json` 的清单计数和内容备份的记录总数上限，写入与恢复预检的计数一致（`TestTranslationContentPreflightCountsRecoveryAndRenditionLyricsGraph`）。
  - 已存的 v1 发布按它发布时的规则恢复（有翻译署名，或符合当时的只凭来源发布规则）；第 8 波新增的 `attributions` 要求只用于新发布，这类旧发布照常提供（`TestRestoreKeepsASourceOnlyV1PublicationItsPublishRuleAdmitted`、`TestRestoreStillRejectsAV1PublicationWithoutCreditOrSourceAttribution`）。
- 离线工具：
  - 可以打开 v37、v38 的库：`lyrics-stage` 接受连续的 v18–v38 历史，`lyrics-recovery-import` 与 `lyrics-recovery-public-candidate` 接受 v27–v38，v39 仍被拒绝（`TestLyricsImportRuntimeSchemasAllowReviewedV27ThroughV38Contiguously`、`TestRunRejectsUnreviewedV39RuntimeWithoutCreatingOutput`）。
  - 被接管批次的恢复公开候选（v3、v2 兼容、v4）改用接管记录里逐字保存的文档生成，与接管前相同，备份恢复后也不变。被取代的 legacy v2 条目只带台账里的日文（revision 1，没有译文），因为挂在恢复文档上的编辑器译文已随文档删除（`TestRecoveryPublicCandidatesOfATakenOverBatchKeepTheLedgerContent`、`TestRecoveryPublicCandidatesOfATakenOverLegacyV2ItemCarryOnlyTheLedgerText`）。
- 目录与控制台：
  - `GET /api/catalog/music` 的条目在歌曲带撤下标记时输出 `lyricsWithdrawn: true`，否则省略该字段（`TestCatalogMusicReportsLegacyLyricsWithdrawals`、`TestCatalogMusicReportsSourceV3LyricsWithdrawals`）。
  - 控制台只凭 `lyricsWithdrawn` 判断 source-v3 歌曲是否已撤下。公开镜像没有提供、也没有撤下记录的歌曲单独显示：保存按钮为「保存（尚未公开）」，保存后提示「歌词已保存（此前未公开）」，既不说已撤下，也不承诺保存即公开（`tests/lyrics-publication.test.mjs`、`tests/lyrics-document-view.test.mjs`）。

### 整首文档编辑、接管端点与恢复译文（第 8c 波）

- `expectedRevision` 改为必填。
  - 适用范围：歌曲存有或正在提供任何歌词时，包括旧版草稿或发布、source-v3 文档、恢复台账条目、内嵌包条目和公开详情。
  - 缺少时 PUT 返回 `422 expected_revision_required`，`current.revision` 给出应发送的值；什么都没有的歌可以省略，或发送 `0`。此前缺省时 PUT 不做并发检查，会直接删掉未发布的旧版草稿。
  - GET 的 `404` 也带 `current.revision`，即新建时要发送的值。
  - 测试：`TestPublishLyricsDocumentRequiresExpectedRevisionOnlyWhenSomethingIsStoredOrServed`、`TestPublishLyricsDocumentRevisionsStayAboveBundleAndCheckExpectedRevision`、`TestLyricsDocumentExportRouteReturnsTheServedSongAsARequest`。
- dryRun、PUT 和 takeover 的响应新增 `changes`。
  - 比较对象依次是公开内容、数据库里可编辑的状态、空。
  - 逐项列出来源、rendition、`game`、实际公开的署名，以及各行 `ja`、`ruby`、`segments`、`performers`、`zh`、`stanzaBreakBefore`、`inGame` 的改动和前后值。
  - 最多逐条列 200 条，计数始终完整。
  - 原样提交导出得到 `{"against":"served","changed":false}`；基线包里被 PUT 接受的 693 首都是这样。
  - 测试：`TestLyricsDocumentChangesAreEmptyForAnUnchangedExport`、`TestLyricsDocumentChangesNameEveryChangedFieldWithBeforeAndAfter`、`TestLyricsDocumentChangesListABoundedNumberOfLines`、`TestLyricsDocumentExportRoundTripsTheEmbeddedBundle`。
- 新增 `POST /api/editor/v1/lyrics/document/takeover`（仅管理员），请求体为 `{musicId, expectedRevision}`。
  - 它把公开站正在提供的歌导出后原样发布，公开内容不变；恢复台账、旧版发布和内嵌包提供的歌都适用。
  - 公开站没有提供这首歌时返回 `404`；其余检查与 PUT 相同，被拒绝时什么都不写。
  - 控制台读取的 source-v3 文档新增 `recoveryLedgerOwned`：台账拥有的歌源层只读，只能改译文；管理员可以点「转为可编辑」调用这个端点。
  - 测试：`TestLyricsDocumentTakeoverRoutePublishesTheServedSongAsADocument`、`TestTakeOverLyricsDocumentMakesAServedLedgerSongAnEditorDocument`、`tests/lyrics-recovery-takeover.test.mjs`。
- GET 新增查询参数 `from=served|database` 和响应字段 `from`。
  - `database` 读数据库里可编辑的 source-v3 文档（已撤下的也读）或旧版草稿。
  - 公开站没有提供这首歌时，缺省的 `served` 自动回落到数据库。
  - 新增警告 `withdrawn_republished`（提交会重新公开已撤下的歌）和 `credit_missing`（没有任何 rendition 带署名，PUT 会拒收）。
  - 测试：`TestExportLyricsDocumentFromDatabaseReadsTheEditableState`、`TestExportLyricsDocumentFromDatabaseReadsALegacyDraft`。
- 导出警告：
  - `unpublished_draft_replaced` 改为按内容判断：旧版草稿与公开内容不同就告警，不论 revision 大小，并建议改用 `from=database`（`TestExportLyricsDocumentReportsADraftThatDiffersFromTheServedSongWhateverItsRevision`）。
  - `served_revision_differs` 的提示写出两种原因：投影还没重建完，或该 revision 的 source-v3 译文没有任何署名，投影永远不会提供它。
- 导出保留多名演唱者分段的边界，只合并相邻、各自最多一名且相同演唱者的分段。此前基线包里 5 首歌（68、299、307、378、637）共 11 行的分段边界会被合并掉（`TestLyricsDocumentExportRoundTripsTheEmbeddedBundle`、`TestExportLyricsDocumentRoundTripsALegacyV1Detail`）。
- 文档级署名只在存在“有 `zh`、又没有自己 `translationCredits`”的 rendition 时必填；每个带 `zh` 的 rendition 都自带署名时可以不填。最后至少要有一个 rendition 带署名（`TestPublishLyricsDocumentNeedsDocumentCreditsOnlyForRenditionsWithoutTheirOwn`）。
- 校验一次返回全部问题（`TestPublishLyricsDocumentReportsEveryIssueInOneBoundedResponse`）。
  - 每条都带位置；markup 问题另带字符下标（按 `ja` markup 字符串计）和出错原文。
  - rendition 级问题不再挡住对其下各行的检查。
  - 最多列 200 条，超出时末尾加一条说明还有多少条未列出。
- v38 的接管记录保存被取代文档的译文。
  - 接管 source-v3 台账文档时，把它的全部 `zh-CN` 译文和译本存进 `localizations_json`，写入前先校验。
  - 内容备份导出和恢复逐字节往返，篡改会被拒收。
  - 被接管条目的恢复公开候选（v3、v2 兼容、v4）与接管前相同，包括译文和译本。
  - 这修正了第 8b 波的说法：只有被取代的 legacy v2 条目才只带台账里的日文。
  - 测试：`TestV38TakeoverLocalizationsBelongToASupersededSourceV3Document`、`TestRecoveryTakeoverKeepsTheSupersededLocalizations`、`TestSupersededRecoveryLocalizationsCaptureTranslationEditions`、`TestRecoveryTakeoverLocalizationsRoundTripThroughBackupsByteForByte`、`TestRecoveryTakeoverRestoreRejectsTamperedLocalizations`、`TestRecoveryPublicCandidatesOfATakenOverTranslatedItemKeepTheLedgerTranslations`、`TestRecoveryPublicCandidatesOfATakenOverItemKeepTheLedgerTranslationEditions`。
- 离线 `lyrics-recovery-import` 在 v38 库上拒绝新批次，只要其中有已被接管的歌。批次必须覆盖整个曲库，所以出现任何一次接管后都不能再导入新批次（`TestNewRecoveryBatchRefusesSongsTakenOverByADocumentPublish`）。
- 控制台：已公开、但没有任何 rendition 署名的 source-v3 歌曲，保存不会公开。
  - 保存按钮为「保存（未署名，暂不公开）」，保存后提示「歌词已保存；还没有署名，暂不公开」。
  - 署名栏上方提示先填署名。
  - 测试：`tests/lyrics-recovery-takeover.test.mjs` 中的 “a served song without any rendition credit is not labelled as published on save”。
- 文档：`contracts/editor-api/README.md` 改写成面向 agent 的编辑配方，内容包括：
  - 改错字、注音读音与拆分、拆行合行、段落空行、分段演唱者、Game 三种模式、转义、署名、换来源，每个配方都附 dryRun 的 `changes`；
  - `expectedRevision` 的必填与比较规则、`from=database` 和 takeover。

  `ROLLBACK_RUNBOOK.md` 的冒烟第 6 步补上会被 PUT 拒收的条件（含没有署名、没有 `zh`），并加入不写入的 takeover 检查。`PRODUCTION_CONTRACT.md` 与 `README.md` 同步了 takeover 路由、`changes`、`localizations_json`、各离线命令的 schema 范围和离线导入守卫。

### 多译本歌曲、dryRun 与行摘要（第 8d 波）

- 整曲文档路由支持有多个 `zh-CN` 译本的歌。
  - 此前：GET 丢掉非默认译本，并给出警告 `translation_editions_dropped`。带译本状态的歌（迁移 v32 的歌曲 682、控制台建过译本的歌）在 PUT 和 takeover 时报 `FOREIGN KEY constraint failed (1811)`，返回 500，dryRun 却报告成功。
  - 请求新增文档级 `translationEditions`（第一项是默认译本）、行级 `zhEditions` 和 rendition 级 `editionCredits`。省略、写 `[]` 或写 `[{"key":"main","label":"默认译本"}]` 时，与原来一样只有隐式译本 `main`，不写译本行。
  - 带 `translationEditions` 时要求 1–16 项，`key` 匹配 `^[a-z0-9][a-z0-9._-]{0,127}$`、不重复、含 `main`，`label` 去掉首尾空白后为 1–256 字节。`zhEditions` 和 `editionCredits` 只能用已声明的非默认译本；“至少一行 `zh`、至少一个署名”只要求默认译本。issue 新增 `edition` 字段（`TestPublishLyricsDocumentLocatesEveryTranslationEditionIssue`）。
  - GET 导出全部译本，`from=served`（v4 详情）和 `from=database` 都一样。原样提交导出时 `changes` 为空，各译本的内容和署名不变；第一次提交会把 `sourceTabPaths` 改写为版本名、给 `provenance` 补上注音一项，之后再提交，公开详情除 `revision`、`updatedAt` 外逐字节不变。
  - 只有一个改过名的 `main` 译本的歌，公开站提供 v3，里面没有译本名；数据库状态与公开内容一致时，GET 导出和 `changes` 的比较基准从数据库补上 `translationEditions`，原样提交不再丢掉译本名（`TestLyricsDocumentExportKeepsTheLabelOfARenamedOnlyEdition`）。
  - PUT 按控制台编辑译本的方式写入：译本行、译本状态、各译本的本地化与各行，以及与默认译本一致的 legacy 镜像。发布后控制台可以继续改名、设默认、按译本保存。`replaceTx` 先删译本状态，再删 source 文档。
  - 歌曲有多个译本时，PUT 响应里的 `document` 是 v4 详情，否则仍是 v3。
  - `translation_editions_dropped` 已从服务端、控制台和文档中删除。
  - 测试：`TestPublishLyricsDocumentReplacesASongWithTranslationEditionState`、`TestPublishLyricsDocumentKeepsTheTranslationEditionsOfSong682`、`TestTakeOverLyricsDocumentKeepsTheEditionsOfARecoveryLedgerSong`、`TestLyricsDocumentExportOfAMultiEditionSongRoundTripsToTheSameV4Detail`、`TestLyricsDocumentRubyFixKeepsEveryTranslationEdition`、`TestLyricsDocumentLineSplitRealignsEveryTranslationEdition`、`TestLyricsDocumentAddsRenamesAndSwitchesTheDefaultTranslationEdition`、`TestConsoleEditionEditingWorksAfterALyricsDocumentPublish`、`TestExportLyricsDocumentCarriesEveryTranslationEditionOfAV4Detail`。
- dryRun 在事务里执行与 PUT 完全相同的写入（含接管记录和 `replaceTx`），然后回滚；不重建投影，也不重置协作房间。PUT 会遇到的失败，包括数据库层的失败，dryRun 同样返回（`TestPublishLyricsDocumentDryRunFailsWhereThePublishFails`）。
- `changes` 也比较译本：
  - 文档级 `translationEditions` 给出前后的完整列表；
  - rendition 级 `editionCredits` 按译本列出署名变化；
  - 行的 `fields` 可以含 `zhEditions`，并附各译本的前后译文。
- `changes` 里新增和删除的行摘要带上整行结构：`stanzaBreakBefore`、解析后的 `performerIds`、`segments`（多段，或分段演唱者与整行不同时）、`inGame`（`cut` rendition 的 Full 行）、`zhEditions`。此前歌曲 328、502 里两行相同的相邻行之间挪动段落空行时，只显示一删一增两条文字相同的行，看不出挪了什么（`TestLyricsDocumentChangeSummariesShowTheStructureOfAddedAndRemovedLines`）。
- 离线 `lyrics-recovery-import` 还会拒绝这样的新批次：批次里有某首歌的条目，而这首歌的 source 文档归编辑器所有。
  - 归编辑器所有的文档有两类：`manifest_batch_sha256` 全零的文档（整曲文档路由、takeover 和迁移 v32 写入的都是这种），以及内嵌编辑器 seed 写入的文档。
  - 报错写明 music ID，错误包装 `ErrLyricsRecoveryImportConflict`；重放已导入的批次不受影响（`refuseRecoveryItemsForEditorOwnedSongs`，`TestNewRecoveryBatchRefusesSongsWithEditorOwnedSourceDocuments`）。
  - 运维后果：批次必须覆盖整个曲库，所以只要有一首歌用整曲文档路由发布过或被接管过，就不能再导入新的恢复批次。v32 写入过歌曲 682 的数据库（目录里有 682 就会写入）从一开始就是这样。
- 控制台：
  - 导出警告的中文说明补上 `withdrawn_republished` 和 `credit_missing`，删掉 `translation_editions_dropped`（“every export warning the server emits reads in plain Chinese”）。
  - 公开站没有提供、或已撤下的 source-v3 歌曲，「转为可编辑」按钮禁用，并写明原因和出路（“the conversion is disabled with the way forward while the site does not serve the song”、“when the site serves nothing the dialog gives the way forward and lists no differences”）。
  - 说明条写明：转换后，日文和注音要通过整曲文档接口修改（“the notice says Japanese and ruby are edited through the whole-song document route after conversion”）。
  - 确认对话框只在没有会改变公开页面的警告时，才写“公开页面的内容保持不变”；有这类警告时分组列出（“the dialog promises an unchanged public page only when no warning changes it”）。
  - 因为还没有加载 producer proof 而被拒绝的转换，可以在校对完成后重试（“a takeover refused for a missing producer proof can be retried once the proof is loaded again”）。
  - `api.ts` 补上 `translationEditions`、`zhEditions`、`editionCredits` 和 `changes` 的完整类型；issue 带 `edition`，报错文字写出是哪个译本（“an issue about a translation edition names the edition and the field in Chinese”）；PUT 与 takeover 响应的 `document` 类型改为 v3 或 v4。
  - 以上测试都在 `tests/lyrics-recovery-takeover.test.mjs`。
- 文档：
  - `contracts/editor-api/README.md` 新增配方 12（多译本的歌：改日文或注音时保留每个译本、拆行时重新对齐 `zhEditions`、增加、改名、切换默认、删除译本，以及每条校验错误的原文），补上新的请求字段、`changes` 字段、行摘要字段和 dryRun 的新语义。
  - 改正配对规则的说法：完全相同的行作锚点，锚点之间的行按位置配成 changed，只有多出来的行才算增删。
  - 删掉 `translation_editions_dropped`。
  - `PRODUCTION_CONTRACT.md`、`README.md`、`ROLLBACK_RUNBOOK.md` 同步了这些改动和新的离线守卫。`ROLLBACK_RUNBOOK.md` 新增冒烟第 7 步：导出歌曲 682，原样 dryRun，要求 `changes` 为 `{"against":"served","changed":false}`。

### 补注音接口与分段报错

- 新增 `POST /api/editor/v1/lyrics/document/ruby`（任何已登录用户；不读写歌曲，不要门禁头，不取内容锁）。请求体 `{"lines": [ja markup, …]}`，1–2000 条，每条单行、不超过 8192 字节。
  - 给还没有注音的汉字按词补上 Kagome / IPADIC 词典读音，例如 `今日も見上げる空` → `{今日|きょう}も{見上|みあ}げる{空|そら}`；已写的注音和 `{{`、`}}` 原样保留。
  - 每条返回 `ja`、新加的注音 `suggested`（带它在返回 `ja` 里的字符下标）和 `problems`（这个 `ja` 按 PUT 校验仍会报的问题，`[]` 表示可以直接提交）。和已写注音重叠的词、词典读不出的字留在 `problems` 里。花括号没闭合等写法问题时原样返回。
  - 读音是词典的常用读法，歌词里的特殊读法（如「運命|さだめ」）要按来源核对后改掉。
  - 用途：旧格式（v1）的歌没有注音，导出时带 `ruby_not_served` 警告，此前 agent 要给整首歌的每个汉字手写读音。
  - `lyricssource.SuggestRubySpans` 逐词给出读音，读不出的词保留为纯文本；来源导入用的 `GenerateDeterministicRubySpans` 行为不变（抽出了共用的 `tokenRubySpans`）。
  - 测试：`TestSuggestLyricsDocumentRubyFillsOnlyKanjiWithoutRuby`、`TestLyricsDocumentRubyRouteSuggestsReadingsForAnySignedInUser`；手册新增 4.5.2。
- 分段拼接不等于整行 `ja` 的 issue 现在给出两边从分歧处开始的文字（最多 16 个字符），例如 `…they first differ at character 8: the line has "の{歌|うた}", the segments give "{歌|うた}"`。此前只给字符下标；改了有分段的行的注音却忘了改分段时（本地实测歌曲 68 第 0 行），要自己去数字符。

### 发布后马上导出不再拿到旧内容

- 公开文件在发布后异步重建。此前在重建完成前 `GET` 导出，拿到的是被替换的旧歌词，`expectedRevision` 却是新的；agent 在这份导出上改下一处再 `PUT`，会悄悄把上一次发布改回去（本地实测：`PUT` 后立即导出，得到旧内容和 `served_revision_differs`）。
- 现在 `GET`、`PUT`、takeover 在读公开内容前先调用 `filesvc.Service.AwaitPublished`：有排队的重建时立即执行（跳过防抖窗口），最多等 10 秒。等待发生在取任何锁之前；超时照常返回，旧内容仍带 `served_revision_differs`。
- 测试：`TestLyricsDocumentExportWaitsForAPendingPublication`（去掉等待时失败：导出 revision 2 的内容，`expectedRevision` 为 3）、`TestAwaitPublishedPublishesADebouncedRequestAtOnce`。

### 控制台保存 Game 面与非默认译本

- 精确投影（`cut`/`same`）的 Game 面：控制台改 Full 行的译文时，按 `relation.lineIds` 找到对应的 Game 行一起改。此前按行下标对齐，Game 行少于 Full 行时改到了错误的行，保存返回 `422 invalid_game_projection`（`exact-projection Game rows follow a Full translation edit through relation.lineIds`）。
- 协作房间会跨重启保留，旧控制台留下的错位 Game 行仍在房间里。checkpoint 在比较前先用 `store.ProjectExactGameTranslations` 把 Game 行重新投影到 Full 行，这类房间可以直接保存（`TestLyricsCheckpointProjectsStaleExactProjectionGameRows`）。
- 在非默认译本上连续保存两次，第二次返回 `422 source_drift`。原因是 checkpoint 把刚保存的非默认译本的指纹记为房间的 `authority_sha256`，而漂移检查读的是默认译本。现在提交事务内读取默认译本（`store.DefaultLyricsRenditionDocumentTx`）来记指纹（`TestLyricsCheckpointsOfANonDefaultEditionKeepTheRoomUsable`：同一连接上两次保存都返回 200，默认译本不变；去掉修复时第二次返回 422）。
- 一个房间同一时刻只装一个译本，保存写的是房间里的那个。此前用 `?edition=alt` 打开时，如果房间里装的是 `main`，页面标签显示 alt，保存却写进 main。现在标签和地址栏跟随房间的 `translationEditionKey`（`lyrics-document-loader.test.mjs`）。
- 旧格式（legacy）歌词在首存后，checkpoint 不再把来源信息、行结构和日文当作不可改的字段；它们和普通保存一样交给 store 校验。
- 目录侧栏：source-v3 歌曲显示「数据库：source-v3 文档」（撤下时加「（已撤下）」），不再显示「草稿」；旧格式歌曲撤下后显示「草稿（已撤下）」。`GET /api/catalog/music` 的条目为 source-v3 歌曲输出 `lyricsSourceV3: true`，否则省略该字段（`TestCatalogMusicReportsSourceV3LyricsWithdrawals`、`the catalog labels a source-v3 song as a document and shows withdrawals`）。

### gachaInfo 分类

- 新分类 `gachaInfo` 排在 `gacha` 之后，字段为 `summary`、`bubbleText`、`description`，由 `extractGachaInfo` 从 `gachas.json` 的 `gachaInformation` 按 gacha id 配对 JP 与 CN（Phase S 起不再导入 CN，见 Phase S 一节的「gachaInfo」）。键保留原文的换行和首尾空白，不做 trim。CN 同步步骤表 `cnSyncSteps` 已加入该分类，公开文件 `translation/gachaInfo.json`、`gachaInfo.full.json` 及 `v2` 镜像自动生成（`TestExtractGachaInfoRegistersExactJPKeysWithoutCN`、`TestCNSyncStepsCoverEverySupportedCategory`、`TestUpdateEntryAcceptsLongMultilineGachaInfoDescription`）。
- AI 翻译：`xmlUnescape` 一次解码五个预定义实体和数字字符引用；prompt 要求保留换行；`llmBatches` 除条数上限外，还按 `maxLLMBatchTextBytes`（8 KiB）限制每批日文字节数（`TestManualAITranslateGachaInfoKeepsLongMultilineText`、`TestLLMBatchesBoundCountAndBytes`）。
- `extractMysekai` 拉取 JP 分类或标签失败时，现在会返回错误，不再静默产出空字段（`TestExtractMysekaiPropagatesJPGenreAndTagFetchErrors`）。

### 控制台

- 歌词编辑：
  - 日文修改能写回行数据（`lineWithEditablePatch`）；为新演唱者配色时读 `side.version.label`，不再抛 TypeError。
  - 旧版歌词首存后仍可调整行结构和日文；source-v3 和精确投影的 Game 面保持只读。
  - source-v3 的保存按钮改为「保存并公开」。技术卡片收进默认折叠的「技术详情」，会锁定写入的协作状态仍显示在折叠区外。
- 协作：
  - dirty 只跟随本客户端的 Yjs 本地修改（`hasLocalChanges`）；只要共享文档与基线不同就可以保存（`lyricsDocumentSaveable`），所以别人留下的未保存修改也能由其他协作者保存。
  - 编辑器卸载后才返回的加载，不会再启动协作连接。
- 词条编辑：
  - 输入法组字期间按键不再触发保存或导航（`translationTextareaAction`）。
  - `gachaInfo` 使用独立的分类名和字段名（`fieldLabel`）；多行原文和译文保留换行，列表中最多显示 6 行；编辑框旁提示换行键。
  - 长原文（超过 4 行或 240 个字符，例如卡池说明）：宽屏（≥1024px）时原文和编辑框左右并排，原文在自己的区域内滚动，编辑框最多 10 行；窄屏时原文区最高 45vh、自带滚动。此前编辑区固定为 420px 高，卡池说明的原文就占满了它，“保存并下一条”被挤到下方列表后面，点不到（Orca 实测：按钮中心点落在列表的来源列上）。
  - 详情链接：`gachaInfo` 指向主站 `/gacha/<id>/`，活动剧情改为 `/story/event/<id>/`。

### 备份与配置

- 内容备份导出和恢复接受父证据行缺失的 artifact 证据引用（内嵌 seed 和文档路由写入的 artifact 都是这种情况）。此前含 seed 插入歌曲的数据库导出会报 `has no exact parent evidence`（`TestSeededDatabaseContentBackupRoundTripsWithoutParentEvidence`、`TestRoutePublishedSongInSeededDatabaseContentBackupRoundTrips`）。
- 生产 Git 备份自 2026-08-11 起每次都失败，报 `lyrics source artifact evidence 1/fixed-88fb…/0 has no exact parent evidence`，原因就是上一条：旧版导出给歌曲 1 的 seed artifact 补链接时不检查 list-of-songs 父证据行是否存在。本地演练用生产同款旧版（`bd95715`）加 8/11 备份、seed 和生产的歌词文档，在没有该父证据行的库上复现了完全相同的报错。另外，导出补链接只接受 id 和摘要都一致的父证据，其余引用保持未链接；恢复校验同样只在备份里有同摘要父证据时才要求链接；已有链接指向的父证据不一致时仍然拒绝（`TestContentBackupParentEvidenceWithOtherBytes`、`TestContentBackupKeepsReferenceUnlinkedWhenSharedParentHasOtherBytes`）。
- 恢复接受没有分段行的歌词行。生产库里有 36 首歌的数据库文档（例如歌曲 50）存着没有 segment 行的歌词行，本地演练中任何含这些文档的备份都恢复失败，报 `lyrics document 50 violates segment_mismatch`。恢复校验把这种行当作一整段、无演唱者的行来检查；有分段的行仍要求各段拼起来等于日文（`TestRestoreAcceptsStoredLyricsLinesWithoutSegments`）。
- 恢复后公开文件包含恢复出的活动剧情。此前恢复直接改写数据库，没有清空活动剧情列表缓存，恢复后的重建仍按恢复前的列表生成：新实例恢复后所有 `translation/eventStory/event_<id>.json` 都是 404，直到重启或下一次活动剧情写入。恢复现在在释放内容锁之前清空该缓存（`TestRestoreRefreshesCachedEventStorySummaries`）。
- 早于 `gachaInfo` 的 S3/Git 备份和旧 seed 可以恢复：`hasLegacyRestoreLayout`、importer 的 `loadCategory` 和 `cmd/migrate` 接受两个文件都缺失的情况，只缺其中一个仍报错（`TestS3RestoreAcceptsArchivePredatingRestoreOptionalCategory`、`TestS3RestoreRejectsHalfPresentRestoreOptionalCategory`、`TestImportExportPredatingGachaInfoRestoresItEmpty`、`TestSeedMigrationAcceptsSeedPredatingGachaInfo`）。
- 未加密 Git 备份在内容未变时不提交、不推送，记为成功，不再因 “nothing to commit” 失败（`TestUnencryptedGitBackupSucceedsWithoutCommitWhenContentIsUnchanged`）。
- 设置写入（`SetMany`）和环境变量种子（`SetManyIfAbsent`）都保存去掉首尾空白后的值，secret 也一样；纯空白值等于清空并回落默认值（`TestSetManyStoresTrimmedValues`、`TestSetManyIfAbsentStoresTrimmedValues`）。
- translator 测试全部改用本地测试源（`configureLocalSources`），不会再回落到公共镜像去联网。
- `TestLargeTranslationContentPreflightHonorsCancellation` 改为确定性：用第 1000 次检查起报告取消的 context，代替 1 ms 后取消的定时器。原写法在全量测试负载下，取消常常晚于扫描结束，偶发失败。

### 文档

- 新增 `contracts/editor-api/README.md`（面向 agent 的写入指南），含 GET 导出与 `warnings` 表、基线包往返结果、`segments` / `game: "only"` / `translationCredits` / 花括号转义的写法与示例、推荐流程（GET → 改 zh → PUT 带导出的 `expectedRevision`）、恢复台账接管，以及 PUT 的检查顺序与错误表。
- `ROLLBACK_RUNBOOK.md` 写明生产由 Zeabur 从 `main` 源码构建，并加入部署检查清单：v35–v38 只能前进、首次部署走 v34→v38 并生成 `moesekai.db.pre-migration-v35.bak`、快照与磁盘、环境变量范围、部署后冒烟（GET 导出后 PUT dryRun）与备份检查。
- `PRODUCTION_CONTRACT.md` 同步了门禁、文档路由与导出、恢复台账接管、目录的 `lyricsWithdrawn`、`gachaInfo`、v37、v38、离线工具的 schema 上限和备份规则；`README.md` 也写明了离线工具的 schema 上限。

## 2026-09-23 — 治理与减重轮

一轮以“行为不变、现有测试即合同”为前提的治理：写入门禁收敛到 `/api/editor/v1/*`，离线工具与 Sekaipedia 配置数据移出生产二进制，四个超大文件按职责拆开。本轮新增数据库迁移 v35 与 v36。

### 破坏性变更

- 删除 9 条无版本号写路由（`PUT /api/entry`、`PUT /api/category/batch`、`PUT /api/lyrics/save`、`POST /api/lyrics/translation-editions`、`POST /api/lyrics/publish`、`POST /api/lyrics/unpublish`、`PUT /api/event-story/update`、`POST /api/event-story/promote-human`、`POST /api/backup/push`）→ JSON 404。写入统一走 `/api/editor/v1/*`。保留 `POST /api/admin/lyrics-source-reviews/import`（宽松门禁，SekaiText 仍在用）并新增严格双胞 `POST /api/editor/v1/admin/lyrics-source-reviews/import`。
- 删除 WebSocket hub 与 `/ws`；`gate.status` 改经 SSE 发出，连接即推当前门禁状态。
- 只读接口与探针对写方法返回 405 + `Allow: GET, HEAD`。
- 数据库 schema v35：`song_lyrics_public_withdrawals`。

### 公开歌词投影

- 取消发布会真正从公开文件撤下 bundle 内的歌曲（撤下标记）；发布清除标记；bundle 加载失败时仅用数据库降级重建并上报 Degraded；译本元数据变更与曲名批量修改立即触发全量发布。
- 目录接口 `runtimeLyrics` 改为反映实际公开投影（bundle 覆盖 + 数据库发布 − 撤下），控制台“公开镜像”随投影 generation 刷新。
- 制品 pin 单一来源 `contracts/public-lyrics/baseline.json`；CI 校验已提交归档。

### 控制台

- 歌词编辑器 dirty 判定改用键序无关的 canonical JSON；修复 checkpoint 后无法发布的死循环。
- 官方 CN 条目提示“下次同步会覆盖，长期保留请锁定保存”。
- revision-0 手动歌词可输入日文与注音；ruby 无读音不再被客户端拒收。
- 活动剧情「整篇标记人工」等严格 producer 操作不再在客户端被 409 拦截：producer proof 改为动作结束后再清除（`guardProducerMutation`），写栅栏仍在期间阻挡其他写入。

### P0 止血（14 个提交）

- 服务端 11 项：upstream 同步版本记录、translator 事件重试与占位、682 迁移幂等、恢复备份覆盖度、v3 源层编辑拒绝、collab checkpoint envelope、令牌撤销关房、事件时间戳、config 旧值归一化、restore 触发器/投影缓存、S3 latest 指针。
- 控制台 2 项见上节（revision-0 手动歌词、ruby 无读音）；官方 CN 优先的文档说明（`beda9b3`）见「来源优先级真相」。

### 结构

- 拆出共享的 `lyricscontract` 之后，`offlineimport`、`lyricssourceoffline`、`lyricsproviderpolicy` 等离线包移出生产依赖闭包；`go list -deps .` 已不含任何 `moesekai/server/offline/` 包（端点表由 `lyricssource` 自持，并由 offline 侧的 `endpoint_pin_test.go` pin 到策略表）；新增 `TestProductionBinaryDoesNotLinkOfflinePackages` 守门。
- store 的 recovery-import 测试 fixture 不再依赖离线包（a322647）。
- lyricsctl 删除手抄 flag 表，参数原样转发委托二进制；修复 `-expected-plan-sha256` / `-*-authorization` / catalog-filter `-output` 被 lyricsctl 误拒（ce4b0d0）。
- 数据库 schema v36：`lyrics_provider_page_targets` / `lyrics_provider_contributor_aliases`，种子为原先编译进 `api/server.go` 的 37 条 Sekaipedia 乐曲→页面标题映射与 26 条词曲作者别名；新增管理 API `GET /api/admin/lyrics-providers/sekaipedia/targets`、`PUT`/`DELETE /api/admin/lyrics-providers/sekaipedia/targets/{musicId}`（整表校验后热替换来源注册表，无需重启）与“管理设置 → 歌词来源映射（Sekaipedia）”面板；两表属配置数据，不进入 Git/S3 内容备份。
- 全部离线 operator 命令与 16 个专用包迁入嵌套 Go module `server/offline/`（`moesekai/server/offline`，`replace moesekai/server => ../`）；主模块 `cmd/` 只剩 `migrate`；`production_deps_test.go` 改为断言无 `moesekai/server/offline/` 前缀依赖；端点 pin 测试迁至 offline 侧经 `RecoveryProviderConfig(...).APIEndpoint` 比对；CI 分别在 `server/` 与 `server/offline/` 跑 test/vet/race；主模块 `go mod tidy` 去掉无人引用的 `golang.org/x/net`。删除一次性发行命令 `lyrics-release-today` 与 `lyrics-recovery-acceptance-launcher`（可在 f0039fb 的 `server/cmd/` 找回）。恢复计划的精确源码闭包策略升级为 `moesekai-recovery-source-selection-v3`（六个包根、两份 go.mod/go.sum、允许且仅允许 `replace moesekai/server => ../`）。
- `Console.tsx` 2123 → 487 行：实时与条目逻辑切入 `web/src/components/console/` 的 `useConsoleRealtime`（SSE 事件路由、producer proof、冲突冻结）、`useConsoleEntries`（侧栏加载、选择、章节导航）、`useEntryEditor`，界面切成 `TranslationEntryWorkspace`、`ProducerOperationsShell`（含 `useProducerOperations`）、`ConsoleSidebar`、`EntryRow`、`EventStoryToolbar`，草稿与偏好落到 `console-drafts.ts`、`preferences.ts`、`types.ts`、`useAppUpdateProbe.ts`。
- `LyricsEditor.tsx` 2143 → 251 行：切入 `web/src/components/lyrics/` 的 `lyricsEditorState.ts`（`useLyricsEditorState` / `useLyricsActiveTarget`）、`useLyricsDocumentLoader`、`useLyricsDocumentCommands` 与纯变换 `lyricsDocumentCommands.ts`、`lyricsDocumentModel.ts`、`useLyricsPersistence`、`useLyricsSourceWorkflow`、`LyricsDocumentView`；主组件只做组合与模态框。
- store 大函数分段：`validateRestoredLyricsRecoveryProvenance` 拆为 `recoveryBackupGraph` 的 batch/item/source/artifact/evidence/contribution 校验方法；`importOrderedTx` 拆为 `preservedEventStoryLocalizationsTx`、`deleteReplacedEventStoryRowsTx`、`insertEventStoryMetaTx`、`insertEventStoryEpisodesTx`、`restorePreservedEventStoryLocalizationsTx`、`reconcileImportedEventScenariosTx`；`saveLyricsRenditionMutation` 拆为 load/validate/diff/persist 四步；内容备份导出与恢复导入按表分组为 `*BackupExportQueries` 与 `import*RowsTx`。
- 服务端装配：`NewServer` 移入 `server/internal/api/server_wiring.go`，路由注册留在 `routes.go`，JSON 解码与导入授权分到 `json_body.go`、`lyrics_import_grants.go`；`main.go` 1098 → 98 行，启动装配拆到 `startup.go`、`wiring.go`、`http.go`、`seed.go`、`shutdown.go`、`env.go`、`operational.go`。
- 文档：README 压到四节（这是什么／怎么跑／来源优先级真相／发布怎么工作）；`PRODUCTION_CONTRACT.md` 只保留主站与 operator 依赖面并把迁移清单补到 v36；`LEGACY_BASELINE.md` 把官方 CN 优先从“冻结怪癖”改写为有意行为；`STANDALONE_RELEASE.md` 的制品 pin 统一指向 `contracts/public-lyrics/baseline.json`。

### 验证

- `go vet ./...` 与 `go test ./...` 全绿；web `node --test tests/*.test.mjs` 219 项通过，`tsc --noEmit` 与 `eslint src --max-warnings=0` 零输出；`./scripts/verify-release.sh` 通过。
- Orca 浏览器端到端：登录、v1 保存、活动剧情、歌词保存/发布/撤下、SSE `gate.status`、管理面板。

## 2026-09-19 — 代码审查修复轮

一轮以“不丢失现有功能与行为”为前提的审查，共 19 个提交，全部为缺陷修复与一处文档更正，没有新增功能。数据库 schema 未变更。

### 破坏性变更

- **令牌改为绑定 `users.id`（新增 `uid` 声明），不再仅凭用户名解析用户行。** 升级后所有已签发的令牌都会被拒绝，**全部控制台会话必须重新登录**。控制台收到 401 会清除会话并重新加载，但歌词编辑器没有本地草稿持久化，建议选择无人编辑的时间窗口部署。

  该变更修复的是一个可复现的账号问题：删除用户后以相同用户名和相同角色重建，被删账号未过期的令牌会重新生效，甚至能刷新换取新令牌。新建账号的 `token_version` 从 1 开始，恰好等于未刷新过的登录令牌所携带的值。`users.id` 为 `INTEGER PRIMARY KEY AUTOINCREMENT`，SQLite 不会复用，因此无需变更 schema。

### 安全与信息泄露

- 歌词来源请求失败时不再通过响应头返回上游错误原文（其中包含上游地址、查询串与解析出的地址），改为记录到服务端日志。
- 省略 locale 的旧版分支不再把存储层原始错误作为面向客户端的消息返回，改为返回稳定的错误码。
- 备份加密密钥格式非法时立即失败，不再继续执行。

### 可用性与正确性

- WebSocket：修复向已关闭通道发送导致的崩溃，关机时关闭 hub；连接的关闭动作移出 hub 互斥锁之外；令牌代次变更（改密码、改角色、删除账号、刷新令牌）时同步撤销 WebSocket 流，此前该撤销仅对 SSE 生效。
- 排水期返回的 503 对 `/files` 与 `/translation` 保留允许跨域头，浏览器不再收到无法解释的失败。
- `/files` 的错误响应保留跨域头，并修复增量发布丢失的问题。
- 文件服务对本地化所拥有的条目返回其本地化字节。
- 搜索索引先发布校验通过的索引再持久化缓存；重试退避得以真正执行，不再被防抖挤掉。
- 上游被限流时翻译器会重试。
- 活动剧情推广若未匹配到任何剧情会如实报告。

### 数据完整性

- 歌词编辑保存会重建其自身流程中丢弃的不可变性触发器，此前首次保存后这两张表将永久开放任意 UPDATE。
- 只读导出不再向正在被导出的数据库写入证据链接行。
- 公开歌词包构建脚本锁定到实际发布的数量。
- 恢复流程改用 v27 的删除保护，而非 v25 的。
- 更正文档：内容恢复是替换 source-v3 文档，而不是拒绝。

### 验证

- 门禁：`go test ./...` 55 个包全部通过，`go vet` 通过，`scripts/verify-release.sh` 20/20，`release-workflow` 20/20，提交内容秘密扫描通过。
- 控制台按 CI 口径验证：`npm ci` / `npm test` / `npm run typecheck` / `npm run lint` / `npm run build` 全部通过，静态导出正常。
- 端到端实跑：以修复分支与变更前基线各启一个实例、各用独立数据库做 A/B 对比，逐项确认差异——`/files` 错误响应的跨域头、删号重建后的令牌失效、调试响应头的消失、歌词保存后触发器留存、只读导出零写入。
- 关机对比：在保持 3 条 SSE 与 4 条 WebSocket 连接时发送 SIGTERM，基线超出 25 秒预算并在未关闭 SQLite 的情况下退出，修复后 7 条连接在 10.5 秒内关闭且无 CRITICAL 日志。
- 部署组合实跑：单个 Go 进程同时服务控制台静态导出与 `/api`、`/files`、`/translation`，登录与公开文件分发均正常。
- 未能在线实测的一项：排水期 503 的跨域头。常规 SIGTERM 下监听器几乎立即关闭，该窗口无法稳定命中，改以测试验证（在基线上断言失败，在修复后通过）。
