# Regression registry

Every bug the founder (or a tester) reports gets a test that replays it before the fix ships. `scripts/predeploy.sh` runs every test listed here by name and **fails the push** if one is missing or failing. Detection bugs also get a real-Windows replay in the self-test (`cmd/afked/selftest_scenarios_windows.go`, run by CI's Windows job on every push).

Add a row when you fix a reported bug. The `Test` column holds `package:TestName` (several separated by `, `).

| Date | Reported | Test |
|---|---|---|
| 2026-12-07 | Briefing showed COD, not the game being played (COD left running) | internal/detect:TestForegroundGameWins, internal/app:TestSwitchGameThenOldOneCloses |
| 2026-12-07 | My Games switch snapped back to COD | internal/app:TestSwitchGameThenOldOneCloses |
| 2026-12-07 | Refresh briefing did nothing (another game running) | internal/app:TestRefreshWorksForGameOpenedFromMyGames |
| 2026-12-07 | My Games: missing logos, "Played Since your last session ago" | internal/layout:TestMyGamesTiles |
| 2026-12-07 | Quick launch sometimes showed nothing (smart relaunch) | internal/app:TestRelaunchShowsByDefault |
| 2026-12-07 | Friend on WoW Forever got only "Epic Games Launcher" | internal/detect:TestLauncherProgramsNeverGames, internal/detect:TestRecognisedGameBeatsGuess, internal/app:TestMyGamesHidesLauncherMistakes |
| 2026-12-07 | Black Ops 7 showed as "cod25" with no sources | internal/detect:TestBlackOps7, internal/app:TestMyGamesHidesOldGuessOnceRecognised |
| 2026-12-07 | Briefing kept reappearing in COD after closing it | internal/app:TestClosedBriefingStaysClosedOnRedetection, internal/app:TestFamilyHandOffKeepsClosedBriefingClosed, internal/detect:TestNoSwitchBackToFamilyHub |
| 2026-12-07 | Warcraft Logs builds showed on a non-WoW game | internal/briefing:TestClassBuildsForExactEditionOnly |
| 2026-12-07 | Tab order and indicators (approved spec; More replaced by seven fixed tabs in v0.40.0) | internal/layout:TestContextualCategories, internal/layout:TestSevenTabsAndLegacyRoutes, internal/layout:TestTabSignalsFromIntelligence, internal/layout:TestUpdatesCountClearsPerItem, internal/layout:TestQuietWhenNothingNew |
| 2026-12-07 | Official logos only for the exact edition | internal/briefing:TestBrandLogoExactEditionOnly |
| 2026-12-08 | Self-test: diagnostics said retail WoW for WoW Forever (caught by the new gate on real Windows) | internal/detect:TestDiagnoseResolvesEditions |
| 2026-12-08 | Finding all games: unknown games resolved on Steam | internal/sources:TestSteamSearchExactMatchOnly, internal/app:TestUnknownGameResolvedOnSteam |
| 2026-12-08 | Finding all games: "Not the right game?" remembered | internal/layout:TestNotTheRightGame, internal/app:TestFixGameRemembersIdentity |
| 2026-12-08 | My Games shows installed games | internal/app:TestMyGamesShowsInstalled |
| 2026-12-08 | CI: instant Steam answer arrived before the briefing showed, news never appeared | internal/app:TestInstantSteamAnswerReachesScreen |
| 2026-12-08 | Product Evolution §1–4: feedback, reading time, UPDATED, scoring table | internal/briefing:TestStorySigMaterialChangesOnly, internal/app:TestUpdatedStoriesAndFeedback, internal/layout:TestReaderFeedbackWhyAndHeaderSummary |
| 2026-12-08 | Other stores: EA app / Ubisoft / GOG / Xbox layouts | internal/detect:TestOtherStoresLayouts |
| 2026-12-08 | Source health: dead YouTube user feeds; BO6/BO7 Steam News empty | internal/sources:TestYouTubeHandlesInCatalog, internal/sources:TestSteamNewsAppMapping |
| 2026-12-08 | Settings for reading time / UPDATED; reset clears ratings | internal/app:TestFeatureSettingsAndReset, internal/layout:TestReadTimeCanBeHidden |
| 2026-12-08 | Game pages: latest official update block | internal/siteexport:TestLatestUpdateBlock |
| 2026-12-08 | Game pages: dates/headings glued onto patch lines; near-duplicate facts | internal/sources:TestTidyGluedHeadings, internal/intel:TestFactsDedupNormalised |
| 2026-12-08 | Latest patch from press notes as last resort | internal/briefing:TestLatestPatchFromPressNotes |
| 2026-12-08 | "doesn't seem to be coming up when I launch Call of Duty" (COD muted, nothing said so) | internal/app:TestMutedGameTellsThePlayer |
| 2026-12-08 | Still not showing in COD after updating: the mute stayed on, and every kit said 0.20.4 | internal/app:TestUnmuteAndShowFromNotice, internal/sitecheck:TestBuildStampsRealVersion |
| 2026-12-09 | Log couldn't say whether a launch's briefing appeared | internal/app:TestLogExplainsEveryLaunch |
| 2026-12-09 | AFKed not running the next morning (startup entry off/missing/stale) | cmd/afked:TestStartupStatus |
| 2026-12-09 | "It is just showing a single youtuber" on Videos | internal/briefing:TestTopVideosMixesCreators |
| 2026-12-09 | "It needs to be updating videos regularly" (no refresh during play; non-Steam games never refreshed in background) | internal/app:TestVideosRefreshDuringPlay |
| 2026-12-09 | "When I hit refresh in the partner app preview, mythic goes away" | internal/app:TestRefreshKeepsPartner |
| 2026-12-09 | "Not seeing the other class builds on WoW Forever in Meta" (one week of logs gave 3 specs) | cmd/afked-wcl:TestPooledSamplesPublishMoreSpecs, internal/layout:TestClassBuildsNameMissingClasses |
| 2026-12-09 | Call of Duty summary read "Multiplayer 3x→1.4x" (section label taken as the subject) | internal/intel:TestSectionLabelIsNotTheSubject |
| 2026-12-09 | GTA 6 videos from Call of Duty creators in the Call of Duty briefing | internal/catalog:TestOffTopicCreatorVideos |
| 2026-12-10 | Site patch notes showed every release; founder wants only the latest | internal/sitecheck:TestWhatsNewListsCurrentRelease |
| 2026-12-10 | Site overlay pictures cut off the bottom bar and Time to Play | internal/layout:TestSiteWindowShowsTimeToPlay |
| 2026-12-10 | Edge and Before You Play repeated the patch the Latest Patch card shows ("patch notes twice") | internal/briefing:TestLatestPatchNotRepeated |
| 2026-12-10 | Edge picked the previous patch's notes after the Latest Patch card (patch notes twice) | internal/briefing:TestLatestPatchNotRepeated |
| 2026-12-10 | Don't Miss Out listed an event and its trailer as two rows | internal/layout:TestRewardsNoDuplicateEvents |
| 2026-12-10 | Feedback page crashed when the confirmation had no note under it | internal/layout:TestFeedbackSentWithoutNote |
| 2026-12-10 | A leak was labelled Reported in the catch-up | internal/briefing:TestComposeLeakLabelled |
| 2026-12-10 | "since earlier today" too close to the Quick/Full/Sweaty switch (switch removed in v0.42.0) | internal/layout:TestOverviewDepths |
| 2026-12-10 | A free item ("Purple Campfire") was labelled EVENT | internal/intel:TestOfferKind |
| 2026-12-10 | Game Discovery tiles did nothing when clicked; should be your games | internal/layout:TestGameDiscoveryOpensYourGames |
| 2026-12-10 | Six Discord servers filled the WoW Forever toolkit (the limit skipped only the third) | internal/resources:TestDiscordDoesNotDominate |
| 2026-12-10 | A CS2 commentary video ("Year of the Bot Farm") was listed as a guide | internal/intel:TestGuideTitles |
| 2026-12-10 | Quiet games (Oblivion Remastered) showed no information: history older than 60 days was discarded | internal/briefing:TestQuietGameReachesBack |
| 2026-12-10 | Quiet game: dated history hidden under 'All caught up', and a months-old patch badged NEW | internal/layout:TestQuietGameArchiveOnScreen |
| 2026-12-10 | Footer said 'Checking for news…' while nothing was checking; refresh now shows the game's loading lines | internal/briefing:TestFooterNeverClaimsAFakeCheck |
| 2026-12-10 | Discover games page had no click targets and didn't list your games | internal/layout:TestDiscoverOpensBriefings, internal/app:TestDiscoverOpensUninstalledGame |
| 2026-12-10 | Destiny 2: nothing new for the player showed nothing; now shows the last published changes, dated | internal/briefing:TestNothingNewShowsLastChanges |
| 2026-12-10 | Watch: Trending matched For This Game, Newest-videos link double-encoded, labels named the franchise (The Elder Scrolls) not the game | internal/layout:TestTrendingIsNotForThisGame, internal/briefing:TestShortNameKeepsTheGame |
| 2026-12-10 | Light mode kept a dark window background on Windows 11 (renderer filled the dark theme colour, not the panel's) | internal/layout:TestLightPanelEverywhere |
| 2026-12-10 | Passed "maintenance tonight" notice still shown as a Heads-up | internal/intel:TestStaleNotice, internal/briefing:TestFounderCatchUpReview |
| 2026-12-10 | Tier-token article: grouped facts not shown in the dropdown; raid "drops" classified as a reward | internal/sources:TestExtractGroups, internal/intel:TestRaidDropsAreNotRewards, internal/briefing:TestFounderCatchUpReview |
| 2026-12-10 | Caption-only official short ("Ditto, we were thinking…") took a catch-up slot | internal/intel:TestLowContextTitle, internal/briefing:TestFounderCatchUpReview |
| 2026-12-10 | Watch was one long list; Meta had no guide videos; Discord/subreddits only in Community | internal/layout:TestWatchIsOrganized, TestCommunityPlacesInToolkit |
| 2026-12-10 | "Loadouts" wording on WoW Forever (shooter term on an MMO) | internal/layout:TestBuildsNotLoadoutsForRPGs |
| 2026-12-10 | Black Ops 7 shown as "cod25" (launcher product code / exe variant beat the catalog; selftest scenario added) | internal/detect:TestCod25IsBlackOps7 |
| 2026-12-10 | Different articles from one outlet merged (tier card bullets from another article); rowspan table lost class labels; glued sentences | internal/intel:TestDifferentArticlesNeverMerge, internal/sources:TestTierBonusTable |
| 2026-12-10 | CS2 Your Next Move: HLTV interviews labelled "Claim" | internal/intel:TestEsportsNewsIsNotAClaim |
| 2026-12-10 | Text past the panel edge at 400px (Discover, Settings, Toolkit community note) | internal/layout:TestNoOverflowAnywhere |
| 2026-12-10 | Site's video picture stale since the Videos → Watch rename (capture matched "Videos") | cmd/afked-capture videoTab (Watch) |
| 2026-12-11 | Drawer still showed "cod25" for a game saved before the detection fix | internal/app:TestSavedAliasNameIsFixed |
| 2026-12-11 | WoW Forever Meta: "Tier Lists" didn't help (no tier sets); nerf news and vlogs under "Top meta builds" | internal/layout:TestForeverTierSetsAndMetaVideos |
| 2026-12-11 | Tab order: Watch next to Meta, Events after (founder) | internal/layout:TestSevenTabsAndLegacyRoutes |
| 2026-12-11 | Minimized icon snapped back to its chosen corner after a drag, so it felt locked (founder) | internal/store:TestPillDragKeepsSpot |
| 2026-12-11 | Custom reopen shortcut: recorded keys save, read back and label alike; reserved combos (Alt+F4, Ctrl+C, Win+L) refused | internal/hotkey:TestCustomHotkey |
| 2026-12-11 | Starred Toolkit sites on the minimized icon (max 3, setting hides them) | internal/layout:TestMiniTools |
| 2026-12-11 | Minimized icon's refresh showed the old briefing for a second before the loading screen (founder) | internal/layout:TestRefreshFromIconShowsLoadingAtOnce |
| 2026-12-11 | Watch "See all" had no way back: "Show less" at the top and bottom (founder) | internal/layout:TestWatchIsOrganized |
| 2026-12-11 | Pinning to the minimized icon is its own option on starred Toolkit sites (founder) | internal/layout:TestMiniTools |
| 2026-12-11 | Site icons for Toolkit and pinned tools: page icon links, apple-touch-icon, 32-bit/PNG ICO; never Reddit | internal/images:TestSiteIcons |
| 2026-12-11 | Header grouped: tools, you, window (founder) | internal/layout:TestHeaderIsGrouped |
| 2026-12-11 | Search missed Toolkit and buried videos/builds; no way out but the logo (founder) | internal/layout:TestSearchFindsEverything |
| 2026-12-11 | New while minimized: icon pulse and a Catch Up strip until opened (founder) | internal/layout:TestNewWhileMinimized |
| 2026-12-11 | Discord button didn't bring a minimized or background Discord forward (founder) | internal/discordapp:TestPickDiscordWindow |
| 2026-12-11 | AFKed started with a game already running skipped the loading screen (founder) | internal/app:TestStartWithGameRunningShowsLoading |
| 2026-12-11 | Automatic refresh rules: per-source intervals, kept across restarts, staggered; manual not held back | internal/sources:TestAutoRefreshRules |
| 2026-12-11 | A site refusing automated access (401/403/451) is left alone, not retried | internal/sources:TestRefusedAccessSuspends |
| 2026-12-11 | Empty Catch Up chip row left a gap under the summary | internal/layout:TestNoEmptyChipRow |
| 2026-12-11 | Some Toolkit sites had no icon: 24-bit/paletted ICOs, subdomains without their own icon (founder) | internal/images:TestOlderIcons |
| 2026-12-11 | Scrolling only worked with the wheel, not by holding it and dragging (founder) | internal/layout:TestMiddleDragScrolls |
| 2026-12-11 | Toolkit links opened a new tab even when the site was already open in a browser window (founder) | internal/browserwin:TestReuseOpenSiteWindow |
| 2026-12-11 | My Games showed letters: newer Steam games' art moved; EA/Epic/Xbox games not mapped to Steam (founder) | internal/app:TestMyGamesArtLookup |
| 2026-12-11 | Newer Steam art served from store_item_assets | internal/images:TestSteamNewerArtAddress |
| 2026-12-11 | Favorite games: star on Your games, listed first in the side menu (founder) | internal/layout:TestFavoriteGamesInSideMenu |
| 2026-12-11 | Worth a look showed only 3 games (founder) | internal/intel:TestRecommendMore |
| 2026-12-11 | Watch filters confusing (For This Game / My Favorites, empty view with chips and search) (founder) | internal/layout:TestWatchFiltersMakeSense |
| 2026-12-11 | Ctrl+A, Ctrl+C, Ctrl+X and Ctrl+V didn't work in text boxes (founder) | internal/layout:TestTextBoxShortcuts |
| 2026-12-11 | Meta had few or no build/ranking videos for most games (founder) | internal/layout:TestMetaLeadsWithRankingVideos |
| 2026-12-11 | Search suggestions were generic, not tailored to the game (founder) | internal/briefing:TestSuggestionsForGame |
| 2026-12-11 | Wheel-drag scrolling was clunky; scrollbar couldn't be dragged (founder) | internal/layout:TestMiddleDragScrolls |
| 2026-12-11 | Favorite creators' channels read for the active game; follow by @handle (founder) | internal/sources:TestFavoriteCreatorFeeds |
| 2026-12-11 | CurseForge links open its desktop app when installed (founder) | internal/browserwin:TestDesktopAppForSite |
| 2026-12-11 | Sites blocking automated requests had no icon (CurseForge) | internal/images:TestIconFallbackAddress |
| 2026-12-11 | New-story teaser under the minimized icon (founder) | internal/layout:TestMinimizedTeaser |
| 2026-12-11 | Share to Discord from the reader (founder) | internal/layout:TestShareToDiscord |
| 2026-12-11 | v0.50.0 froze at launch: the favorite-creators feed hook took the app lock while a briefing was built under it (founder) | internal/app:TestLaunchWithFavoritesDoesNotFreeze |
| 2026-12-11 | Notification sound: supplied asset untouched and quiet; modes, categories, once per new batch, 30 s apart, silent when off or in Focus assist | internal/notify:TestNotificationRules |
| 2026-12-11 | Signed automatic updates: only AFKed-signed builds from its releases page, checksum-verified | internal/update:TestSignedUpdates |
| 2026-12-11 | Notifications while AFKed is closed during play (handoff: closed counts as minimized) | internal/app:TestNotifyWhileClosed |
| 2026-12-11 | A CoD season announcement was labelled "Buff" (founder) | internal/briefing:TestSeasonAnnouncementIsNotABuff |
| 2026-12-11 | Wide Catch Up per the founder's mockup | internal/layout:TestWideCatchUp |
| 2026-12-11 | Minimize / open / minimize quickly while loading froze the loading screen (founder) | internal/overlay:TestMinimizeWhileLoading |
| 2026-12-11 | Game art missing: other games' pictures were never downloaded; newest Steam apps need the store's hashed address (founder) | internal/app:TestAllMyGamesArtIsFetched |
| 2026-12-11 | Side menu: only favorites, Briefing first; clicking a favorite removed it (current game hidden) (founder) | internal/layout:TestFavoriteGamesInSideMenu |
| 2026-12-11 | Toolkit favorites (founder); scoped per game since v0.71 P0.5 (ADR 0027) | internal/app:TestToolkitPinsStayWithTheGame |
| 2026-12-11 | Minimize then reopen reset the scroll to the top / jumped to Catch Up (founder) | internal/overlay:TestReopenKeepsPlace |
| 2026-12-11 | Custom key for moving the locked overlay (founder) | internal/layout:TestMoveKey |
| 2026-12-11 | Reopening from the icon flashed the loading screen with nothing new (founder) | internal/overlay:TestMinimizeWhileLoading |
| 2026-12-11 | Discovery empty for games AFKed knows little about; Catch Up card had no suggestions (founder) | internal/intel:TestRecommendForUnknownGame |
| 2026-12-11 | Catch Up card suggests similar games | internal/layout:TestCatchUpDiscovery |
| 2026-12-11 | Game name refreshes; small icon's wordmark colours were wrong (founder) | internal/layout:TestBannerAndIconBranding |
| 2026-12-11 | Make AFKed Better disappeared while unlocked (founder) | internal/layout:TestPulseButtonWhenUnlocked |
| 2026-12-11 | Compact minimized icon: rests as "powered by afked.ai", opens on hover, fades back (founder) | internal/layout:TestSoftLandingContainerAndMotion |
| 2026-12-11 | Light mode too bright; pills, banners and the avatar had poor contrast (founder) | internal/layout:TestLightModeContrast |
| 2026-12-11 | CurseForge didn't open: an empty curseforge:// link does nothing; launch its program (founder) | internal/browserwin:TestDesktopAppForSite |
| 2026-12-11 | Compact chip must match the full icon's size (a fade, not a jump) (founder) | internal/layout:TestSoftLandingContainerAndMotion |
| 2026-12-11 | Installed games without Steam art showed letters (Fortnite, Fall Guys, Halo Insider) (founder) | internal/app:TestArtFallbacks |
| 2026-12-11 | Official page preview picture as game art | internal/images:TestOfficialPageArt |
| 2026-12-11 | Discord button lit while Discord is in front (founder) | internal/layout:TestDiscordButtonLit |
| 2026-12-11 | The slide-out menu's logo refreshed the briefing (founder didn't want it) | internal/layout:TestMenuLogoDoesNotRefresh |
| 2026-12-11 | CurseForge (Overwolf edition) opened Overwolf alone and didn't minimize (founder) | internal/browserwin:TestCurseForgeOverwolfEdition |
| 2026-12-11 | Registered launch command lost the app's arguments | internal/browserwin:TestCommandArgsKeepAppID |
| 2026-12-11 | Discord button dead on the minimized icon after it rested (founder) | internal/layout:TestSoftLandingHitsAndWake |
| 2026-12-11 | Soft Landing choreography timings (approved 09E) | internal/layout:TestSoftLandingTimingTable |
| 2026-12-11 | Soft Landing: same container every frame, no wordmark jump, centred lockup, hidden controls not clickable | internal/layout:TestSoftLandingContainerAndMotion |
| 2026-12-11 | Soft Landing: visible controls clickable (Discord), wake from current pose, teaser awake | internal/layout:TestSoftLandingHitsAndWake |
| 2026-12-11 | Soft Landing starts at 6,000 ms and settles at 7,625 ms | internal/overlay:TestSoftLandingStartsAtSixSeconds |
| 2026-12-11 | Soft Landing: hover in any phase wakes without a jump; never lands while hovered | internal/overlay:TestSoftLandingHoverWakesFromCurrentPose |
| 2026-12-11 | Soft Landing: notification wakes and holds 10 s from the latest | internal/overlay:TestSoftLandingNotificationHold |
| 2026-12-11 | Soft Landing: repeated events settle, no stuck state | internal/overlay:TestSoftLandingRepeatedEvents |
| 2026-12-11 | Soft Landing: reduced motion changes state at once | internal/overlay:TestSoftLandingReducedMotion |
| 2026-12-11 | Text boxes: drag/partial selection, caret keys (founder) | internal/layout:TestTextBoxPartialSelection |
| 2026-12-11 | Text boxes: pointer maps to the right character and line (founder) | internal/layout:TestTextBoxMouseMapping |
| 2026-12-11 | Overlay shortcut can't be turned off (founder) | internal/hotkey:TestNoOffShortcut |
| 2026-12-11 | Start minimized: a launch opens the small icon; shortcut still opens the briefing (founder) | internal/app:TestStartMinimizedSetting |
| 2026-12-11 | Small icon corners softly squared, not a full pill (founder) | internal/layout:TestMiniIconCorners |
| 2026-12-11 | Clicking beside the game logo refreshed (founder) | internal/layout:TestGameLogoHitIsTheLogo |
| 2026-12-11 | Discord opened/minimized hidden behind the full overlay (founder) | internal/overlay:TestFullOverlayStepsBehindDiscord |
| 2026-12-11 | Discord must never minimize AFKed to the small icon (founder) | internal/overlay:TestFullOverlayStepsBehindDiscord |
| 2026-12-11 | Light mode too bright: soft grey behind, cards stand out (founder) | internal/layout:TestLightModeOptIn |
| 2026-12-11 | Starring one video lit every video by that creator (founder) | internal/layout:TestVideoStarSavesOneVideo |
| 2026-12-11 | New videos buried under older, bigger ones (founder, COD) | internal/layout:TestNewestVideosFirst |
| 2026-12-11 | Top picks stuck on the most-viewed video for days (founder) | internal/briefing:TestTopPicksPreferNewestVideo |
| 2026-12-11 | Discord/CurseForge button failed when the player opened the app themselves (founder) | internal/discordapp:TestOnTop |
| 2026-12-11 | Share to Discord minimized Discord when it was up (founder) | internal/overlay:TestShareBringsDiscordForward |
| 2026-12-11 | AFKed.exe had no version details/manifest (antivirus heuristics; founder) | cmd/mksyso:TestResourceIsCurrentAndComplete |
| 2026-12-11 | Share AFKed: both placements, exact URL, copied state timing/size, honest caught-up (founder handoff) | internal/layout:TestShareAFKed |
| 2026-12-11 | Right-click Cut/Copy/Paste/Select all in text boxes (founder) | internal/layout:TestTextBoxRightClickMenu |
| 2026-12-11 | Arrow keys walk the tabs in order, stop at the ends (founder) | internal/layout:TestArrowKeysWalkTheTabs |
| 2026-12-11 | Refresh/launch reused feeds read up to 15 min earlier; patch notes checked too rarely (founder, WoW Forever) | internal/sources:TestPlayerRefreshReadsAgain |
| 2026-12-11 | Minimized icon's count didn't open AFKed on what's new (founder) | internal/layout:TestMiniCountOpensWhatsNew |
| 2026-12-11 | Discord button acted on a Discord pop-up window, nine presses (founder log) | internal/discordapp:TestOnTopIgnoresHelpers |
| 2026-12-11 | Discord button failed after using other apps (focus-stealing protection) (founder) | cmd/afked:TestDiscordButtonFallsBackToItsLink |
| 2026-12-11 | Follow pill on video rows removed (founder: not working, not needed) | internal/layout:TestVideoStarSavesOneVideo |
| 2026-12-11 | Game exit: keep AFKed open (default) or minimize; never closed (founder) | internal/app:TestExitGameSetting |
| 2026-12-11 | Wowhead "Consumables Now Live" change dropped as Community junk (founder, WoW Forever) | internal/intel:TestPlainWordsGameChangeIsAnUpdate |
| 2026-12-11 | Live change article reaches the briefing, new, at the top (end to end) | internal/briefing:TestLiveChangeArticleReachesTheBriefing |
| 2026-12-11 | Multi-change article headline named one change, dropped the rest (founder, WoW Forever shields) | internal/briefing:TestMultiChangeHeadlineNamesEverything |
| 2026-12-11 | Change-list news kept only 4 lines, cutting changes off (Warlock Drain Life) | internal/sources:TestChangeListsKeepAllChanges |
| 2026-12-11 | Removed/ended item shown in Don't Miss Out and "Join" (founder, Purple Campfire) | internal/briefing:TestOverIsNeverAnOpportunity |
| 2026-12-11 | Briefing header missing the logo that Discover and the game browser show (founder) | internal/app:TestBriefingLogoMatchesMyGames |
| 2026-12-11 | Header falls back to the brand logo when Steam has no logo image | internal/layout:TestHeaderUsesBrandLogoWhenSteamHasNone |
| 2026-12-11 | Auto refresh touches only the game you're in, never all games (founder) | internal/app:TestAutoRefreshOnlyTheGameYouAreIn |
| 2026-12-12 | Every catalog game has a valid intelligence profile (4–6 primary categories, sources, kinds) | internal/catalog:TestEveryGameHasAProfile |
| 2026-12-12 | Real headlines land in each game's own topics (CoD, WoW Forever, GTA, LoL, Minecraft, Rust, Helldivers) | internal/catalog:TestProfilesSortRealHeadlines |
| 2026-12-12 | Catch Up shows the game's own categories, answers first, modes don't mix, empty topics hidden | internal/layout:TestDiscoverIsBuiltForTheGame |
| 2026-12-12 | Story games hide possible spoilers by default | internal/layout:TestSpoilersHiddenByDefault |
| 2026-12-12 | AFKed XP curve, caps (400/day), dedupe, clock rollback, overflow, prestige, Prestige Master, mastery, achievements, simulation | internal/xp:TestCapsAndDedupe |
| 2026-12-12 | AFKed XP prestige keeps rewards and lifetime XP; banked XP applied once | internal/xp:TestLevelsAndPrestige |
| 2026-12-12 | XP header pill, Your Journey tabs, celebration on top, prestige confirm, nothing when off | internal/layout:TestJourneyAndHeader |
| 2026-12-12 | XP celebrations queue one at a time, only in front, reduced motion | internal/overlay:TestXPCelebrationQueue |
| 2026-12-12 | Build Lab share code/link/file round-trip; bounded, previewed imports | internal/buildlab:TestShareRoundTrip |
| 2026-12-12 | Build Lab library: versions kept, duplicate, delete, import always a new build | internal/buildlab:TestLibrary |
| 2026-12-12 | Build Lab calculators match public formulas (OSRS XP, TTK, ratios) | internal/buildlab:TestCalculators |
| 2026-12-12 | Build Lab flow: tools, save, share, import preview, compare, delete confirm | internal/layout:TestBuildLabFlow |
| 2026-12-12 | WoW Retail talents: prerequisites, gates (restricted_row is the last row before the gate), budgets, choice swaps, orphan-safe removal, 30-day data limit | internal/buildlab:TestRetailTalents |
| 2026-12-12 | Talent calculator UI: illegal taps refused with a reason, remove mode, undo, hero tab, Blizzard credit | internal/layout:TestTalentCalculatorFlow |
| 2026-12-12 | Personality Engine V2: 20 seed games resolve by exact ID; genre/universal fallback; every button names AFKed; stable copy; +50 XP only while eligible; failure is recoverable | internal/layout:TestFooterPersonality |
| 2026-12-12 | Share XP: +50 on the first successful copy per local day; repeats/restarts nothing; next day pays | internal/xp:TestShareXPDaily |
| 2026-12-12 | CI flagship gate: a shortfall fully explained by upstream outages (5xx, timeouts, circuit breakers) passes with the outage named; silent empty families still fail | internal/validate:TestFlagshipOutage |
| 2026-12-12 | Build import preview shows field labels in tool order and the game by name, never raw keys | internal/layout:TestImportPreviewLabels |
| 2026-12-12 | XP: level 100 takes 365 days at the most possible pace (365 everyday + 100 extra a day; extra over the ceiling carried) | internal/xp:TestYearToLevel100 |
| 2026-12-12 | XP v2 migration: progress earned faster is limited to the new pace, the rest carried, nothing lost | internal/xp:TestMigrateSlowerPace |
| 2026-12-12 | Level-up notice: small drop-down under the level pill, no backdrop, says what you got, Equip now only with a reward | internal/layout:TestJourneyAndHeader |
| 2026-12-12 | Level-up notice fades on its own (5 s, 7 s with Equip now) and the next one shows | internal/overlay:TestXPNoticeFades |
| 2026-12-12 | Game topic tabs show names only, no counts | internal/layout:TestIntelTabsHaveNoCounts |
| 2026-12-12 | Specific topics of broad kinds match their own words only ("How to get your Battle.net 30-year recap" isn't Ranked Play) | internal/catalog:TestSpecificTopicsDontBorrowCatchAlls |
| 2026-12-12 | Every XP item, equipped, changes what's drawn (backgrounds, effects, themes, bars all render); every item has a Locker preview; the level 100 AFKed Inferno flames move | internal/layout:TestEveryItemShows |
| 2026-12-12 | WoW Forever gear progression: pre-raid BiS / BiS / PvP BiS per spec, items linked to Wowhead Forever, saved with the build; PvP has no invented list | internal/layout:TestForeverGearProgression |
| 2026-12-12 | WoW Forever talent rules: 51 points, 5 per row in the same tree, arrows need their talent maxed, orphan-safe removal, link round trip, 30-day limit | internal/buildlab:TestForeverTalentRules |
| 2026-12-12 | WoW Forever talent calculator: class picker, three trees side by side (63 clickable talents in test data), refusals say why, remove mode, a pasted link imports the build | internal/layout:TestForeverTalentCalculator |
| 2026-12-12 | Progression strip: its own full-width row under the toolbar (emblem, level & prestige, bar taking most of the width, counter over %), no XP in the toolbar, no overlaps or clipping 420–1400 px, panel overlays toward the right | internal/layout:TestXPBarRedesign |
| 2026-12-12 | XP bar animation: slides to the new value; a level-up fills to the end, then carries the overflow with a glow; reduced motion jumps | internal/overlay:TestXPBarAnimation |
| 2026-12-12 | Daily challenges: three a day (one quick), progress counts (also past XP limits, never duplicates), all-three bonus, XP within the daily extra ceiling; day streak = a day with a challenge done, resets after a missed day, milestones pay once with cosmetics | internal/xp:TestDailyChallengesAndStreaks |
| 2026-12-12 | Daily challenges and the streak show in the progression panel, Your Journey and the XP bar; challenge notice | internal/layout:TestDailyChallengesShow |
| 2026-12-12 | Warcraft Logs samples file names are valid on Windows (a ":" broke CI's Windows checkout) | cmd/afked-wcl:TestSamplesPathsWindowsSafe |
| 2026-12-12 | Every tracked file name can be checked out on Windows | internal/repocheck:TestTrackedFileNamesWindowsSafe |
| 2026-12-12 | "Finish a briefing" daily challenge completes on Time to Play, never on the same day as "Hit Time to Play twice" | internal/xp:TestFinishBriefingIsTimeToPlay |
| 2026-12-12 | WoW Forever talents: the clicked or hovered talent's card shows the current and next rank's text and what it still needs; icons draw when cached | internal/layout:TestForeverTalentCalculator |
| 2026-12-12 | Blizzard talent icons are kept no longer than 30 days; stale ones are deleted and fetched again | internal/images:TestBlizzardIconsExpire |
| 2026-12-12 | v0.67→v0.69 level loss repaired once: the proven level (ach:level-N or afked.log) comes back, paid from carry; streak from briefing days (founder file: Lv 15, 4/4) | internal/store:TestMigrateV070ObieFixture |
| 2026-12-12 | Same repair from the v0.69 state; the v0.67 (rule version 1) state keeps Lv 15 and its unlocks | internal/store:TestMigrateV067Fixture |
| 2026-12-12 | Migrations run once: a second run changes nothing; backup first (5 kept); atomic tmp→fsync→rename write | internal/store:TestMigrationIdempotent |
| 2026-12-12 | A crash mid-write never corrupts state.json | internal/store:TestAtomicWrite |
| 2026-12-12 | An XP rule change never lowers a level (property test) | internal/xp:TestRuleChangeNeverLowersLevel |
| 2026-12-12 | A briefing day keeps the streak (not only challenge days) | internal/xp:TestBriefingDayKeepsStreak |
| 2026-12-12 | Fixtures from a real PC carry no URLs, video IDs, game list or partner data | internal/store:TestFixturesHaveNoReadingHistory |
| 2026-12-12 | One identity per game: local-cod25 / steam-3606480 → steam-1938090@bo7, BO6 → @bo6, bnet-wowclassic → bnet-wow@classic; launcher keys stay as saved | internal/catalog:TestResolveGameKey |
| 2026-12-12 | Playtests, servers, benchmarks and raw Epic IDs are not games | internal/catalog:TestNotAGame |
| 2026-12-12 | Black Ops 7 detected as the CoD hub's title by exe, Steam flag (hub or own app) and library; BO6 likewise; no duplicates in the library | internal/detect:TestOneIdentityPerGame |
| 2026-12-12 | Black Ops 7 shows only Black Ops 7 stories (50 labelled headlines, no MW4) | internal/sources:TestBO7TitleScope |
| 2026-12-12 | The title filter runs on every source, Steam News included | internal/app:TestTitleScopeAppliesToEverySource |
| 2026-12-12 | My Games: Call of Duty and Black Ops 7 are one entry | internal/app:TestMyGamesOneEntryPerHub |
| 2026-12-12 | Saved CoD identities merge once (games, favorites, mastery 165+215=380, unlocks, badges, builds.json with backup) | internal/store:TestMigrateCanonicalIDs |
| 2026-12-12 | A hub's titles keep every hub Toolkit tool | internal/resources:TestHubTitlesShareTools |
| 2026-12-12 | One state block per briefing (BC2 no-sources ×1, SWBF2 offline ×1), and the footer never repeats it | internal/layout:TestOneStateBlock |
| 2026-12-12 | Offline with a saved briefing shows it with one banner, never "caught up" | internal/layout:TestOfflineShowsSavedBriefing |
| 2026-12-12 | Cold start: checking, never "Couldn't check" before a check failed | internal/layout:TestColdStartNeverShowsError |
| 2026-12-12 | Footer says "Updated 4m ago" | internal/layout:TestFooterSaysWhenUpdated |
| 2026-12-12 | No briefing sources (E4): the game's Toolkit and "Suggest a resource" under the message | internal/layout:TestNoSourceShowsToolkit |
| 2026-12-12 | Empty What's New / Events / Community tabs are hidden (L1) | internal/layout:TestEmptyTabsHidden |
| 2026-12-12 | A saved briefing older than 3 h refreshes in the background when opened (Fortnite 23 h) | internal/app:TestStaleBriefingRefreshesOnOpen |
| 2026-12-12 | A catalog game (Fall Guys) is never "Not the right game?" | internal/app:TestCatalogGameIsRecognised |
| 2026-12-12 | 50 Discover / My Games tile clicks earn 0 XP, directly or through achievements | internal/xp:TestBrowsingTilesZeroXP |
| 2026-12-12 | No event, achievement or reward over 100 XP (the +1600 build_tool event) | internal/xp:TestSingleEventCap |
| 2026-12-12 | Daily caps hold all day and reset at local midnight (America/Chicago) | internal/xp:TestDailyCapsResetAtLocalMidnight |
| 2026-12-12 | A normal day reaches Lv 10 in 7–14 days; Lv 100 still about a year | internal/xp:TestCurveLv10Days |
| 2026-12-12 | Rule 3 never lowers a level; XP history is signed | internal/xp:TestRuleV3KeepsLevelUp |
| 2026-12-12 | Tourist needs three genres really played | internal/xp:TestLaunchGenresUnlockTourist |
| 2026-12-12 | A launch earns XP only after 5 minutes of play | internal/app:TestLaunchXPAfterFiveMinutes |
| 2026-12-12 | Time to Play earns XP only after 10 s on screen | internal/app:TestTimeToPlayXPAfterTenSeconds |
| 2026-12-12 | Empty / incomplete builds earn nothing | internal/app:TestIncompleteBuildEarnsNothing |
| 2026-12-12 | Catch-up leads with what matters (WoW Forever: shield buffs, raid nerfs; no quoted Undermine line, no secret-hunt Discord line, no correction note) | internal/briefing:TestCatchUpLeadsWithWhatMatters |
| 2026-12-12 | Asides never lead (CoD: no Battle.net recap, no tragedy footage story; DMZ PvE mode and Warzone changes in) | internal/briefing:TestAsidesNeverLead |
| 2026-12-12 | Human-interest filler and bare / technical updates stay out; "Counter-Strike 2 Update" names its change | internal/briefing:TestHumanInterestAndBareUpdates |
| 2026-12-12 | A numbered sibling game's news stays out (PoE1 in PoE2) | internal/briefing:TestOtherGameInSeriesStaysOut |
| 2026-12-12 | A coming / future patch is never the latest patch | internal/briefing:TestFuturePatchIsNeverTheLatest |
| 2026-12-12 | Correction notes aren't change subjects; "Hotfixes:" labels are stripped | internal/intel:TestNotASubjectAndSectionLabels |
| 2026-12-12 | The same change is said once across the briefing (Mage shields: official hotfix leads, Wowhead credited, the roundup keeps only Anara Chillwind) | internal/briefing:TestSameChangeSaidOnce |
| 2026-12-12 | Trinket articles, dungeon journals and anti-cheat reports are never the latest patch | internal/briefing:TestNotTheLatestPatch |
| 2026-12-12 | Boilerplate-only patches take no catch-up row; a season patch says it begins | internal/briefing:TestPatchRowSaysSomething |
| 2026-12-12 | Past-dated cups/tests/windows, repeated daily posts and tag-only titles stay out | internal/briefing:TestNoDatedLeftoversOrRepeats |
| 2026-12-12 | Your Next Move: nothing upcoming, no asides, no subjectless stats | internal/briefing:TestNoMovesFromAsidesOrWhatsComing |
| 2026-12-12 | Game modules follow the catch-up's rules (asides, tags, numbered repeats, superseded fix-only patches) | internal/briefing:TestModulesFollowTheRules |
| 2026-12-12 | A quiet game (Destiny 2) leads with its latest word, developer first, dated; curated status line | internal/briefing:TestQuietGameLatestWord |
| 2026-12-12 | The demo briefings pass every intelligence rule (briefing.Audit) | internal/briefing:TestDemoPassesAudit |
| 2026-12-12 | Pinned classes come first in the catch-up; nothing hidden; line count unchanged | internal/briefing:TestClassesAllShow |
| 2026-12-12 | "Pin classes" control for games with pins (WoW), chips per class, none for CS2 | internal/layout:TestPinControl |
| 2026-12-12 | Esports placed per game (CS2 Major near the top, WoW world first lower) | internal/briefing:TestEsportsByGame |
| 2026-12-12 | Catch-up: 3–5 lines, up to 7 only for more gameplay changes | internal/briefing:TestCatchUpStretchesForChanges |
| 2026-12-12 → 2026-12-17 | Discover shows no video card on any game (founder QA v0.94.4 replaced "a viral video on the first tab"); the video is on Watch | internal/layout:TestNoVideoOnDiscover |
| 2026-12-12 | Reader mangled names ("Power Word (+30%)"), kept labels, link titles, cut-off and headline quotes | internal/briefing:TestReaderLines |
| 2026-12-12 | Reader of a cumulative hotfix post repeated earlier days' changes (Lacerate, Maelstrom) | internal/briefing:TestReaderSaysEachChangeOnce |
| 2026-12-12 | CurseForge (WoW) pin showed on CoD, CS2 and Fall Guys (v0.71 P0.5) | internal/app:TestToolkitPinsStayWithTheGame |
| 2026-12-12 | Migration 003: global pinTools become the founder's WoW Forever pin, nothing lost | internal/store:TestMigrateScopedTools |
| 2026-12-12 | Migration 003 keeps stars and pins it can't place | internal/store:TestMigrateScopedToolsKeepsUnplaced |
| 2026-12-12 | Pin scope: a WoW tool serves WoW editions only, never 20 other games | internal/resources:TestPinScope |
| 2026-12-12 | Esc from Settings closed the whole overlay: Esc is a stack (v0.71 P0.6) | internal/layout:TestEscIsAStack |
| 2026-12-12 | "-" and Time to Play / hotkey landed the small icon 56 px apart; Discord sat where "-" was | internal/overlay:TestOneMiniPosition |
| 2026-12-12 | Discord button fired twice in 2 s; clicks right after a collapse | internal/overlay:TestDiscordDebounce |
| 2026-12-12 | Overlay height jumped per tab (Time to Play moved) | internal/layout:TestTimeToPlayStaysPut |
| 2026-12-12 | Time to Play collapsed in < 80 ms (I1) | internal/layout:TestCollapseDuration |
| 2026-12-12 | XP popover covered Catch Up; "Next reward · level 18" at Lv 5 | internal/layout:TestXPBarRedesign |
| 2026-12-12 | Tooltips stuck after scroll / Esc / click | internal/layout:TestChromeHeaderContents |
| 2026-12-12 | Copy typo "since you lest played" | internal/layout:TestNoCopyTypos |
| 2026-12-12 | Same feeds re-read every ~11 min: opening from the icon forced every source; no backoff on unchanged feeds | internal/sources:TestSessionFetchBudget |
| 2026-12-12 | Header X hid AFKed silently, no hint; tray hint shows once ever, never over a game (v0.71 P0.7/P0.8) | internal/app:TestTrayHintOnce |
| 2026-12-12 | Notifications over fullscreen games, no quiet hours or caps (v0.71 P0.8) | internal/notify:TestNotificationGate |
| 2026-12-12 | Quiet hours and the hourly cap applied by the app | internal/app:TestNotifyGateSettings |
| 2026-12-12 | settings.json defaults implied by code; schema 2 writes every key (v0.71 P0.9) | internal/store:TestSettingsV2Migration |
| 2026-12-12 | "No account, no ads" while sponsored picks were on | internal/layout:TestPrivacyCopyMatchesSponsorSetting |
| 2026-12-12 | Edge: conditional GET, stale/empty/down edges fall back (v0.71 PR-6c) | internal/sources:TestEdgeFetcher |
| 2026-12-12 | Edge on: no publisher read; edge down: direct sources; off: never read | internal/app:TestEdgeFirstWithFallback |
| 2026-12-12 | Edge publishes only what the app may show (no Reddit, text rule, Blizzard ≤ 30 days) | cmd/afkedge:TestEdgePublishingRules |
| 2026-12-12 | WoW Forever talents look and hover like the game (tooltip: rank, gold text, Next rank, Requires, Click to learn) | internal/layout:TestForeverTalentCalculator |
| 2026-12-12 | Build stats beside the trees from Blizzard's talent text; compare with a saved build | internal/layout:TestForeverBuildStats |
| 2026-12-12 | Talent text → signed stat lines (clauses, "its", typos, procs excluded) | internal/buildlab:TestTalentStats |
| 2026-12-12 | Tabs showed pasted article text; cards now condense like the catch-up (founder) | internal/layout:TestTabsCondenseLikeCatchUp |
| 2026-12-12 | Tester audit: timestamps, ISO dates, feed labels, ". .", cut-off fragments on every surface | internal/briefing:TestSanitizer |
| 2026-12-12 | Tester audit: "Fire rate 6.5 → 7" / "Wall penetration Medium → High" without the weapon | internal/briefing:TestBalanceLinesNameTheirSubject |
| 2026-12-12 | Tester audit: Mystery Box, Twitch Drops, free costume unlock, Sticker Shop, Battle.net recap in Catch Up/Meta | internal/briefing:TestPromoAndPlatformNewsAreAsides |
| 2026-12-12 | Tester audit: cumulative Dec 9/10/11 hotfix cards repeat changes | internal/briefing:TestCardsSayEachChangeOnce |
| 2026-12-12 | Tester audit: "Buffed:/Nerfed:" labels and balance summaries without numbers | internal/briefing:TestMultiChangeHeadlineNamesEverything |
| 2026-12-12 | Tester audit: Creator Picks leaked "At 9:05 in …" timestamps and cut-off titles | internal/briefing:TestMetaForCreatorAndGuidePicks |
| 2026-12-12 | Tester audit: Catch Up repeated What's New's cards; now "N more in What's New ›" (handoff §3.7) | internal/layout:TestOverviewDepths |
| 2026-12-12 | Tester audit M2: Call of Duty showed Modern Warfare 4 to players who don't play it; players choose their titles | internal/catalog:TestHubTitles |
| 2026-12-12 | The chosen Call of Duty titles decide the hub's news; nothing chosen shows all | internal/app:TestHubTitleChoiceFiltersNews |
| 2026-12-12 | Tester audit: What's New out of order (Sep 30 / Oct 5 above this week) | internal/layout:TestWhatsNewNewestFirst |
| 2026-12-12 | Tester audit: "All caught up" beside "5 new since you last looked" (VALORANT) | internal/layout:TestNoCaughtUpBesideNew |
| 2026-12-12 | Tester audit: Marvel Rivals lines lost their hero; "ADJUSTMENTS" became a subject | internal/sources:TestSubHeadingKeepsHero |
| 2026-12-12 | Tester audit: VALORANT "Fire rate 6.5 → 7" without its weapon | internal/sources:TestBoldWeaponHeading |
| 2026-12-12 | Gunsmith: slot names map to the game's slots, range from the source first then the attachments, ranking by sources, patch trend and recency | internal/buildlab:TestGunsmith |
| 2026-12-12 | Gunsmith bench: ten slots, top loadouts ranked, Use puts one on the bench, Compare shows both slot by slot with a range verdict | internal/layout:TestGunsmithBench |
| 2026-12-12 | One summary everywhere: the catch-up named Ice Barrier only (ranked sizes), the Dec 11 row was its headline, Lacerate dropped for a preview, a card under "25% Melee Damage" showed only leftovers | internal/briefing:TestOneSummaryEverywhere |
| 2026-12-12 | Sizes say what changed: "Health granted (+25%)", ranked "up to", "(before spell power)" cut the ability, War Stomp read as "5 → 3" | internal/intel:TestSizesSayWhat |
| 2026-12-12 | Every tab's card for a multi-change story leads with the same summary as the catch-up | internal/layout:TestCardsLeadWithTheSummary |
| 2026-12-12 | Catch-up change rows are shown whole (buffs and nerfs on their own lines), not cut at two lines; the headline's echoed changes stay on its card, not in a second catch-up row | internal/layout:TestCatchUpShowsTheWholeSummary |
| 2026-12-12 | The catch-up sums up ("Buffed: Mage and Priest absorbs, Warlock Drain Life"), not the first line of the notes; raid enemies are "Easier"; NPCs aren't classes; summed-up rows said once | internal/briefing:TestCatchUpSumsUp |
| 2026-12-12 | The catch-up summary keeps the notes' own order: a raid's boss abilities (Lunar Fire, Starfall) are never filed under the class above the raid heading | internal/briefing:TestCatchUpSumsUp |
| 2026-12-12 | "Nerfed: Hunter" in Call of Duty read like a WoW class: a change names its kind when the notes say so ("Hunter perk") | internal/briefing:TestCatchUpSumsUp |
| 2026-12-12 | Gear sets with enchants, enchant stats from their names, one name for spell power, piece-by-piece differences, item names before the item file has them, where an item is from | internal/buildlab:TestGearSetsAndEnchants |
| 2026-12-12 | Character panel: wear a BiS set, enchant a slot, compare piece against piece and set against set (+/−), talents and gear together or apart | internal/layout:TestCharacterSetsAndCompare |
| 2026-12-13 | Data files ask for a newer copy every hour (If-Modified-Since); the item file waited a day on the player's PC | internal/sources:TestDataFileAsksForNewer |
| 2026-12-13 | Call of Duty: no Zombies, Meta Changes first, picks from several creators, mode chips filter picks, creator picks in Best Loadouts only, "WZ.55 Striga" keeps its WZ, 8 creators | internal/briefing:TestCallOfDutyLoadouts |
| 2026-12-13 | A line under a catch-up row that an earlier row already said is dropped (Counter-Strike Major sticker line twice) | internal/briefing:TestCatchUpLinesSaidOnce |
| 2026-12-13 | The latest-patch card never repeats its TL;DR line below it (Arc Raiders Store Update 2.8.0) | internal/layout:TestPatchCardSaysEachLineOnce |
| 2026-12-13 | Healing and spell damage are one line each in build stats, however Classic words them | internal/buildlab:TestGearSetsAndEnchants |
| 2026-12-13 | "Help make AFKed better" shows in full at Standard width (no room kept for an absent partner) and its sparkle shows at Compact (Settings in the profile menu there) | internal/layout:TestPulseButtonFits |
| 2026-12-13 | Opening from the minimized icon with new items: no see-through crossfade | internal/overlay:TestMinimizeWhileLoading |
| 2026-12-13 | Build Lab text fields take typing (no WM_CHAR route); Ctrl+Z / Ctrl+Y undo and redo in Build Lab | internal/overlay:TestBuildLabTyping |
| 2026-12-13 | Global game search: any catalog game from any briefing (LoL, Dota 2, Minecraft, Elden Ring) | internal/layout:TestGlobalGameSearch |
| 2026-12-13 | Inline bold is text, not a heading ("released for ." lost ELDEN RING); a bold weapon heads its "→" lines | internal/sources:TestInlineBoldIsText |
| 2026-12-13 | Other games of a series out of every surface (GTA 6 in GTA V, roman numerals, initials); sanitizer drops bare arrows and lost nouns, strips chapter times, "Nerfed:" and "Reported by" | internal/briefing:TestSeriesAndSanitizer |
| 2026-12-13 | Header, body and end line counts agree; no "All caught up" beside unread news | internal/layout:TestCountersAgree |
| 2026-12-13 | Gear pickers offer only the class's armor (Mage: cloth) | internal/buildlab:TestClassArmor |
| 2026-12-13 | A worn BiS set's weapons show by name (and enchant) under their icons, also when the item file lacks one | internal/layout:TestSetWeaponsShow |
| 2026-12-13 | The weekly Blizzard item job retries throttled and failing calls (weapons were missing from BiS sets: 21 of 266 items failed) and logs each item it can't get | cmd/wowtalents:TestRetryThrottled |
| 2026-12-13 | Don't Stand in the Fire (Endless Raid since v0.79.0): every hurting ground effect warns ≥0.7 s, enemies show a spawn warning, counts stay capped, a seed is the same raid and a logged run replays | internal/arcade:TestRaidFair |
| 2026-12-13 | AFK Arcade: dodging beats standing still (the raid rewards play) | internal/arcade:TestRaidDodgeable |
| 2026-12-13 | AFK Arcade: Skill Issue scoring (100 / streak bonus cap / −25 / never below 0), seeded targets, replay | internal/arcade:TestAimScoring |
| 2026-12-13 | AFK Arcade: Loot Goblin placement, rotation, drop, replay; a greedy player lands mid-tier | internal/arcade:TestLootBag |
| 2026-12-13 | AFK Arcade: only verified trivia questions are played; 100/75/50/0; one daily answer; typo-tolerant matching | internal/arcade:TestTriviaVerifiedOnly |
| 2026-12-13 | AFK Arcade: shipped trivia banks are complete drafts; nothing verified without a reviewer and date | internal/arcade:TestShippedBanksAreDrafts |
| 2026-12-13 | AFK Arcade: records only count finished runs, like-for-like rules; first of day, all four, Daily Sweat streak at the UTC boundary | internal/arcade:TestRecordsAndSweat |
| 2026-12-13 | AFK Arcade XP: handoff values, 300 a day cap, Sweat once a day, streak carried past MaxEventXP, no XP for quitting, no double pay | internal/xp:TestArcadeXP |
| 2026-12-13 | AFK Arcade page: headline, level, Daily Sweat, five game cards, unverified trivia not playable, menu tab | internal/layout:TestArcadeLanding |
| 2026-12-13 | AFK Arcade: keys steer, pause stops the clock, clicks map onto the arena, drags fill and empty the bag, results and share text | internal/layout:TestArcadeRuns |
| 2026-12-13 | AFK Arcade trivia: typed answers with Enter, one daily trivia run per day | internal/layout:TestArcadeTrivia |
| 2026-12-13 | Trivia is multiple choice and hard: four choices, wrong names of the same kind, 100/75/50/0, one daily pick | internal/arcade:TestTriviaVerifiedOnly |
| 2026-12-13 | Flight Path Trivia is a timed quiz for a flight: questions until landing, a clock per question, a speed bonus, a timeout counts wrong | internal/arcade:TestQuizFlight |
| 2026-12-13 | Flight Path Trivia on the page: Daily + 1/2/3 min flights, four choices with keys 1–4, lands on time, one daily flight | internal/layout:TestArcadeTrivia |
| 2026-12-13 | No trivia question or fact repeats (founder's 962-question file merged: 481 repeats removed, forwards and backwards) | internal/arcade:TestNoRepeatedTrivia |
| 2026-12-13 | The Tavern on WoW Forever: menu name and tankard, a briefing tab with the WoW games only, Tavern header stats, Today's Tavern Quest, Hall of Legends, Back to Azeroth, All Side Quests (archived in v0.95.1; the original test is on the archive/tavern branch) | internal/layout:TestTavernAndBuildLabArchived |
| 2026-12-13 | Today's Tavern Quest: its own games, its own streak, beside The Daily Sweat (archived in v0.95.1; the original test is on the archive/tavern branch) | internal/layout:TestTavernAndBuildLabArchived |
| 2026-12-13 | Each daily pays once a day; right answers 2 XP each (max 20) under the cap; Tavern titles unlock | internal/xp:TestTavernXP |
| 2026-12-13 | The founder-approved trivia banks are playable (NPC and Loremaster), and a bank of drafts stays closed | internal/layout:TestArcadeLanding |
| 2026-12-13 | The equipped title, frame, background and bar each show in the top level strip | internal/layout:TestXPStripShowsCosmetics |
| 2026-12-13 | Classes aren't pinned: an old class pin reorders nothing, every class shows; no pin control for classes (CoD titles keep theirs) | internal/briefing:TestClassesAllShow |
| 2026-12-13 | Name That NPC merged into Loremaster Trivia: no NPC question repeats a "which place holds this NPC" question | internal/arcade:TestNoRepeatedTrivia |
| 2026-12-13 | Endless Raid: tier names, scaling with soft caps, abilities unlocking at tiers 3/5/8/11, 20 encounters opening with Don't Stand in the Fire and closing with Everything Is on Fire | internal/arcade:TestRaidTiers |
| 2026-12-13 | Endless Raid: the camp heals and the next tier starts (forever), healing stops at 100, Decimate never kills, Inevitable Doom blocks healing, practice repeats one encounter | internal/arcade:TestRaidEndless |
| 2026-12-13 | Endless Raid on screen: health bar, raid warning, YOU WIPED. results, Practice Mechanic; the Practice Arena opens only reached encounters and keeps only its own records | internal/layout:TestArcadeRuns |
| 2026-12-13 | Cleaning sweep: three compiled programs without file extensions (afked-capture, afked-probe, updatesign) were committed; the sweep now checks what each file is, not its name | cmd/mksyso:TestNoCompiledProgramsTracked |
| 2026-12-13 | Endless Adventure loot: rarities follow the spec's table, Legendary is the top, item levels have no maximum, the same seed gives the same item, the ten Legendaries sit in their slots | internal/arcade:TestLootTable |
| 2026-12-13 | Endless Adventure character: equip, quick-equip, favourites kept from salvage, salvage gives character XP, a 30-item bag, soft caps (never invulnerable), infinite levels with an upgrade choice every second level that doesn't reroll | internal/arcade:TestHeroGear |
| 2026-12-13 | Endless Adventure: loot goes straight to the bag, each encounter rolls once ever (no rerolls), a tier clear guarantees gear and moves the checkpoint, the camp waits for Continue, gear makes the same player last longer | internal/arcade:TestAdventure |
| 2026-12-13 | Legendary effects work (Phoenix once per five tiers, Flamewalker, Frozen Aegis, Last Light, Shadowstep) and all ten together don't make you invulnerable | internal/arcade:TestLegendaryEffects |
| 2026-12-13 | Endless Adventure screens: landing card, loot saved as it drops, the raid camp, the character screen (equip, salvage, upgrades), a wipe back to the checkpoint, kept out of the ranked best | internal/layout:TestAdventureScreens |
| 2026-12-13 | Loremaster Trivia fills the window and a right answer celebrates (sparks, rising points, streak), still with reduced motion; founder: "use up more space… create animations when I get something right" | internal/layout:TestTriviaCelebrates |
| 2026-12-13 | Loot Goblin "not working" (founder): Pass started a drag instead of passing; clicking an item then a cell did nothing; a drop a little off failed silently; no rotate hint. Now: Pass works, click-then-click places, drops snap to the nearest spot within a cell, a full spot says so, the HUD shows how to turn items | internal/layout:TestLootGoblinQA |
| 2026-12-13 | Raid: Polarity Shift and The Four Marks were hard to read (founder). Polarity: the half that doesn't match your charge glows red and blows, with call-outs when your charge flips; The Four Marks: one lit SAFE corner, the NEXT one glows and is safe at once, moving clockwise. Following the rule takes no damage | internal/arcade:TestRaidReadable |
| 2026-12-14 | Audit P0-1: CoD Loadout Builder trapped the keyboard: a click put the caret in a field it wasn't in, Tab jumped to the menu, Esc left Build Lab. Now a click outside a field blurs it, Tab walks the fields in screen order, Esc blurs, then closes, then leaves | internal/layout:TestLabFieldFocus |
| 2026-12-14 | Audit P0-2: CoD "Top loadouts right now" empty when Build Lab opened over another game; the picked game's own briefing gives its loadouts, another game's never does | internal/layout:TestGunsmithBench |
| 2026-12-14 | Audit P0-3: MW4 news in Black Ops 7, Battle.net recaps in CoD; one shared relevance step (app and audit tool) with title chips (BO7/BO6/MW4/Warzone) | internal/sources:TestBO7TitleScope |
| 2026-12-14 | Audit P0-3: CoD's title chips show the titles in effect; classes get no pin control | internal/layout:TestPinControl |
| 2026-12-14 | Audit P0-4: WoW weapon slots list only what each class can wield (dual wield for Warrior, Rogue, Hunter) | internal/buildlab:TestClassWeapons |
| 2026-12-14 | Audit P0-5 and rules 4, 5, 9: no "Buffed:"/"Nerfed:" prefixes, no chapter timestamps, no source typos ("Crpyto"), every balance line names its subject, Catch Up carries What's New's numbers, on every tab | internal/layout:TestNewsRulesEverySurface |
| 2026-12-14 | Audit P1-1: right-click takes a talent rank back (refused with a reason when others depend on it); switching class with talents spent asks first | internal/layout:TestForeverRightClickAndClassSwitch |
| 2026-12-14 | Audit P1-2: BiS · Fury wore Blackhand's Breadth in both trinket slots; a set never wears the same ring or trinket twice | internal/buildlab:TestNoDuplicateUniqueGear |
| 2026-12-14 | Audit P1-2: the builds file pools each ring/trinket pair and names two different items | cmd/afked-wcl:TestGearPickPairs |
| 2026-12-14 | Audit P1-3: Rogue was missing from Gear Progression; every class and spec is listed, "(no list yet)" where honest, a spec opens the phase that has its list | internal/layout:TestGearProgressionEveryClass |
| 2026-12-14 | Audit P1-4: a foot-mouse story sat in CS2's Meta ("counter" in "Counter-Strike"); hardware isn't meta; an empty Meta says so with the YouTube link | internal/layout:TestMetaOnlyMeta |
| 2026-12-14 | Audit P1-5: TFT/Hearthstone Catch Up blank under "All caught up"; an empty check says its sources had nothing, and both games have an official news source | internal/layout:TestEmptyCatchUpExplains |
| 2026-12-14 | Audit P1-6: Elden Ring/BG3 stuck on "Checking what changed…" when opened while the background check ran; the checking briefing always resolves | internal/app:TestCheckingAlwaysResolves |
| 2026-12-14 | Audit P1-6: a failed check with nothing saved says so, never "Checking…" | internal/layout:TestHeaderNeverFalselyChecking |
| 2026-12-14 | Audit P1-7: empty Watch says why first, then the YouTube/Twitch links; no bare "No recent videos" | internal/layout:TestWatchEmptyExplains |
| 2026-12-14 | Audit P1-8: an RS3 promo never reaches Old School RuneScape, on any tab | internal/sources:TestOSRSNoRS3 |
| 2026-12-14 | Audit P1-10: searching another game ("escape from tarkov" with Star Rail open) never says "0 results for Honkai: Star Rail"; web links search the query alone | internal/layout:TestSearchScopeFollowsQuery |
| 2026-12-14 | Audit P1-11: "wow forever", "wow", "warcraft" find World of Warcraft; "wow forever" opens the Forever edition | internal/layout:TestSearchWoWNames |
| 2026-12-14 | Audit P1-13: a first open from search shows the loading screen's progress as each source is checked | internal/app:TestFirstOpenShowsProgress |
| 2026-12-14 | Audit P1-14: Catch Up rows state something (the summary's first real sentence), never greetings or slogans; "E. Honda" doesn't end a sentence | internal/briefing:TestCatchUpRowsStateSomething |
| 2026-12-14 | Audit P1-15: leaks and disputed claims sit below confirmed news and are never ESTABLISHED Library material | internal/briefing:TestLeaksRankLast |
| 2026-12-14 | Audit P1-15: a headline naming the game only as a comparison ("Genshin Impact-style") is another game's story | internal/sources:TestLeaksAndComparisons |
| 2026-12-14 | Rule 8: another game's community (the GTA VI Discord) never lists under GTA V; series-wide servers stay | internal/catalog:TestCommunitiesOwnGameOnly |
| 2026-12-14 | Rule 8: an outside game's name inside this one's ("dark souls" in DARK SOULS III) never hides its news; "GTA VI" stays another game | internal/catalog:TestOwnNameInsideOutsideName |
| 2026-12-14 | Rules 3 and 4: a voice-line removal isn't a nerf; the patch card shows whole lines first | internal/layout:TestPatchCardWholeLines |
| 2026-12-14 | Audit P2: CoD TTK over a second reads "1,280 ms" | internal/buildlab:TestTTKThousands |
| 2026-12-14 | Audit P2: "Best range" once in the Loadout Builder (the field says "Range you play it at") | internal/layout:TestGunsmithBench |
| 2026-12-14 | Audit P2: the weapon field suggests weapons from published loadouts; one click sets it | internal/layout:TestWeaponSuggestions |
| 2026-12-14 | Audit P2: header "N min read" and body "N minutes away" are one figure | internal/layout:TestReadTimeOneFigure |
| 2026-12-14 | Audit P2: Destiny 2's end-of-support story was masked as a spoiler ("ending"); spoiler words are story words | internal/layout:TestSpoilerWordsAreStoryWords |
| 2026-12-14 | Audit P2: Warframe creator picks "No Forma"/"Upgraded" were build qualifiers, not weapons | internal/sources:TestChapterBuildQualifiers |
| 2026-12-14 | Audit P2: "+25 XP" at 300/300 Side Quests XP says it came from outside the cap | internal/layout:TestArcadeXPNoteAtCap |
| 2026-12-14 | Audit P2: the raid clock doesn't run during the encounter intro's count | internal/arcade:TestRaidClockWaitsForIntro |
| 2026-12-14 | Audit P2: Living Bomb practice rounds start at full health | internal/arcade:TestPracticeRoundsStartFull |
| 2026-12-14 | Audit P2: WoW Forever compare names the talents that differ; the share card shows the tree split | internal/buildlab:TestForeverCompareAndShare |
| 2026-12-14 | Audit P2: an imported build with a taken name becomes "name (imported)" | internal/buildlab:TestImportFreeName |
| 2026-12-14 | Audit P2: one stat bucket per stat (hit spellings, spell power spellings, All Stats counted in each base stat) | internal/buildlab:TestStatBucketsOnce |
| 2026-12-14 | Audit P2: enchant chips are the class's own (no Agility or Haste for a Mage) | internal/buildlab:TestEnchantChipsByClass |
| 2026-12-14 | Audit P2: long enchant names show whole on the doll ("Spell Power +6 and Armor +40") | internal/layout:TestEnchantNamesWhole |
| 2026-12-14 | Audit P2: Esc in an item picker blurs its search, then closes the picker, then leaves Build Lab | internal/layout:TestEscClosesPickerFirst |
| 2026-12-14 | Audit P2: My Builds icons show the tool's shape on the class's colour | internal/layout:TestBuildIconsDiffer |
| 2026-12-14 | v0.81.0 regression: hiding outside games' names (for "GTA VI" vs GTA V) also hid GTA 6 from the "another game leads" check; the GTA 6 mod story returned to Minecraft | internal/catalog:TestOutsideGameLeads |
| 2026-12-14 | Founder: the 1-minute Loremaster run cut off the last question at 0:00; the question on screen can still be answered, then the run lands | internal/arcade:TestQuizLastQuestionFinishes |
| 2026-12-14 | Founder: "all questions need to be randomized"; the order is random (it went easiest first) | internal/arcade:TestQuizOrderRandom |
| 2026-12-14 | Tavern redesign: header art, Endless Adventure + quest, games, then progress/achievements/records; one global XP bar; nothing past the edge at 480/760/1000 px (archived in v0.95.1; the original test is on the archive/tavern branch) | internal/layout:TestTavernAndBuildLabArchived |
| 2026-12-14 | Tavern redesign: a game is two clicks from The Tavern (Play, then a mode), one with Quick Play; the mode is remembered; Esc or a click outside closes the picker (archived in v0.95.1; the original test is on the archive/tavern branch) | internal/layout:TestTavernAndBuildLabArchived |
| 2026-12-14 | Tavern redesign: Start Adventure for new players, Continue Adventure (one click, at the checkpoint) and My Character with real level and furthest tier for returning ones | internal/layout:TestTavernAdventure |
| 2026-12-14 | Tavern redesign: the quest card's available / in progress / complete states; no claiming twice (archived in v0.95.1; the original test is on the archive/tavern branch) | internal/layout:TestTavernAndBuildLabArchived |
| 2026-12-14 | Tavern redesign: no invented leaderboard players, ranks or scores; only real personal records | internal/layout:TestTavernNoFictionalBoards |
| 2026-12-14 | Tavern redesign: the four newest achievements as glyph badges with their description on hover; every Side Quests achievement has a glyph | internal/layout:TestTavernBadges |
| 2026-12-14 | Tavern redesign: every other game's Side Quests use the same layout, themed | internal/layout:TestSideQuestsSameLayout |
| 2026-12-14 | Audit v0.81.1 P0-1: a 6-attachment CoD share code (253 chars) failed to import ("damaged"): the import box was capped at 200 chars and the key "gs.Rear Grip" failed validation; the share card dropped the 6th attachment | internal/layout:TestCoDCodeRoundTrip |
| 2026-12-14 | Audit v0.81.1 P0-2: CoD weapon suggestions couldn't be picked by click (the field blurred first) or Enter, and held only creator-pick guns (no XM4) | internal/layout:TestWeaponPickByClickAndEnter |
| 2026-12-14 | Audit v0.81.1 P0-3: Living Bomb practice could never fail: each round refilled HP and counted as cleared, so standing still showed 100/100 | internal/arcade:TestPracticeCanFail |
| 2026-12-14 | Audit v0.81.1 P0-3: a practice run that fails on its third strike says "PRACTICE FAILED." with the cause | internal/layout:TestPracticeFailedScreen |
| 2026-12-14 | Audit v0.81.1 P1: Combat Rogue's Dungeon gear wore Blackhand's Breadth in both trinket slots; no list, set or hand pick may equip a ring or trinket twice | internal/buildlab:TestNoItemTwice |
| 2026-12-14 | Audit v0.81.1 P1: picking the trinket already in the other slot is refused with the reason | internal/layout:TestUniqueByHand |
| 2026-12-14 | Audit v0.81.1 P1: the set was named "Combat Rogue Dungeon gear gear" | internal/layout:TestGearProgressionEveryClass |
| 2026-12-14 | Audit v0.81.1 P1: "Critical Strike +70" and "Critical strike chance +6%" (and Hit +30 / +4%) were separate rows: one row per stat, both units in it | internal/buildlab:TestOneRowPerStat |
| 2026-12-14 | Audit v0.81.1 P1: comparing a stat in different units gives one row and no made-up difference | internal/buildlab:TestCompareOneRowPerStat |
| 2026-12-14 | Audit v0.81.1 P1: opening a saved build silently discarded unsaved changes; it now asks (Discard and open / Keep editing) | internal/layout:TestOpenAsksWhenUnsaved |
| 2026-12-14 | Audit v0.81.1 P1: compare XP pays once per pair of builds (either order), never again for the same pair | internal/app:TestCompareXPOncePerPair |
| 2026-12-14 | Audit v0.81.1 P1: comparing with a creator pick that names only the gun showed every slot "Empty" and a made-up range verdict | internal/layout:TestCompareWithVideoOnlyPick |
| 2026-12-14 | Audit v0.81.1 P1: the TTK (body) value changed with accuracy | internal/buildlab:TestTTKBodyIgnoresAccuracy |
| 2026-12-14 | Audit v0.81.1 P1 (acceptance 10): a "Buff" chip held a ▼ line; mixed stories read "Buffs & nerfs", and a Buff/Nerf row shows its change or is dropped | internal/briefing:TestChipPolarity |
| 2026-12-14 | Audit v0.81.1 P1: "Winterspring Blood Sample ()": a URL stripped from inside brackets left them empty (the URL also ate the closing bracket) | internal/sources:TestNoEmptyBrackets |
| 2026-12-14 | Audit v0.81.1 P1: HSR's Catch Up said "5 new stories", showed 2 and ended "That's everything new"; at the default width the unread rest is now linked | internal/layout:TestNarrowCatchUpLinksTheRest |
| 2026-12-14 | Audit v0.81.1 P1 (acceptance 9): "honkai star rail" (no colon) found nothing | internal/layout:TestSearchIgnoresPunctuation |
| 2026-12-14 | Audit v0.81.1 P1 (acceptance 9): a stale "0 results in AFKed for Baldur's Gate 3" label; the count names the query | internal/layout:TestSearchScopeFollowsQuery |
| 2026-12-14 | Audit v0.81.1 P1 (acceptance 11): clicking the resting "powered by afked.ai" pill opened a website: the pointer's wake slid a site icon under it; a click within 0.9 s of that wake opens AFKed | internal/overlay:TestRestClickOpensAFKed |
| 2026-12-14 | Founder: raid tiers got shorter (countdowns and warnings shrank) instead of faster; timers now keep their tier-1 length, mechanics come 12% more often per tier, damage +15% per tier (shown in the HUD) | internal/arcade:TestRaidTiers |
| 2026-12-14 | Founder: in the Build Lab, a bottom-row talent's hover card was cut off below; hover cards move up to stay inside the view | internal/layout:TestTalentTipStaysVisible |
| 2026-12-14 | Founder: "when I click some of the games, like loremaster, it doesnt work": a bottom-row game's mode picker ran past the page's end, so its last modes couldn't be scrolled to or clicked; the page now reaches past it and it scrolls into view | internal/layout:TestEveryModeClickable |
| 2026-12-14 | Founder: Elden Ring opened from search in WoW Forever showed blank video thumbnails until a refresh: a recent cache skipped the refresh that downloads pictures; opening a game now fetches them (Shorts included) and redraws | internal/app:TestShowGameFetchesThumbnails |
| 2026-12-14 | Founder: "I'm not seeing the bosses dropping any loot": a boss's drop vanished 0.6 s into the next intro; it now lies there through the whole intro | internal/arcade:TestLootStaysVisible |
| 2026-12-14 | Founder: "for COD, when I unclick all of them it goes away, it needs to show all": switching off the last title fell back to the install's defaults; none on now shows every title | internal/layout:TestTitlesNoneMeansAll |
| 2026-12-14 | Founder: topic chips (Best Builds, Farming Spots…) were single-choice; they toggle on and off, several at once, none on shows every topic | internal/layout:TestTopicsMultiSelect |
| 2026-12-14 | Founder: a banner at the top of "Help make AFKed better"; it states no invented statistic (AFKed counts no submissions) | internal/layout:TestFeedbackBanner |
| 2026-12-14 | Founder: boss fights. An encounter ends at boss 0 HP (no timer); holding Space attacks (slower, drains mana), mana potions refill it, Adventure level and Spell power raise damage; Blink moves to Shift | internal/arcade:TestBossFight |
| 2026-12-14 | Founder: "remove the tavern from the slider bar, should only be accessed through wow": no Side Quests menu entry; WoW Forever's own tab is the way in (archived in v0.95.1; the original test is on the archive/tavern branch) | internal/layout:TestTavernAndBuildLabArchived |
| 2026-12-14 | Founder: For WoW Forever's "Best Builds" listed a raid boss guide and a Tier 0.5 gear guide ("gear" is a generic build word); a topic's own words decide first | internal/catalog:TestTopicOwnWordsFirst |
| 2026-12-14 | Founder: "Winterspring Blood Sample ()" still showed from a highlight cached before the cleaning fix; stored text is tidied when the briefing is built | internal/briefing:TestStoredTextTidied |
| 2026-12-14 | BACKLOG P1-1: the replay checker reported 0 issues where the founder found dozens; the quality benchmark finds the founder's defect kinds | internal/briefing:TestQualityFindsFounderDefects |
| 2026-12-14 | BACKLOG P0-1: "▼ Druid Arcane Shot": a class carried from Druid lines onto a Hunter ability (lost heading, or another article in the story); facts record their article and an ability names its own class, never on a boss's line | internal/briefing:TestClassNeverCarriesWrong |
| 2026-12-14 | BACKLOG P1-2: low-value leads (Minecraft TikTok, Fortnite collab trailer, WoW Classic drama) led the catch-up; they're asides now, and a freebie stays but ranks below changes | internal/briefing:TestNoLowValueLeads |
| 2026-12-14 | Founder ("we really need to work on path of exile"): PoE 2 led with a Nov 29 interview above "1.0 Full Release is Here!"; the launch showed Destructoid's "91GB" under GGG's post; "958,000 Concurrent Players!" filled a row; "Fully Releases Soon" stayed after the release | internal/briefing:TestPoE2Launch |
| 2026-12-14 | Founder (PoE 2): a "Crafting" heading (WoW Forever "Gear Progression") showed with nothing under it | internal/briefing:TestNoEmptyTopic |
| 2026-12-14 | Founder (PoE 2): PC Gamer's menu ("Free PC games : Freebie fest") showed as an article line | internal/sources:TestNavLine |
| 2026-12-14 | Founder audits: "ELDEN RING ." and "Path of Exile 2 , where": a space before punctuation | internal/sources:TestSpaceBeforePunct |
| 2026-12-14 | Founder: "halo infinite insider isnt a game": launcher entries for servers and tools (Dedicated Server, SDK, kits, editors, soundtracks) are never games | internal/detect:TestNotAGame |
| 2026-12-14 | Founder: "halo infinite insider isnt a game": a test build (Insider, PTR, Playtest) is detected and briefed as the main game, by name and key | internal/detect:TestTestBuildsUseMainGameNews |
| 2026-12-14 | Founder: a remembered "Halo Infinite - Insider" is listed once, as Halo Infinite | internal/app:TestInsiderNotInMyGames |
| 2026-12-14 | Founder: "I only want COD and WOW Forever build lab showing": only those are live, popular games (Path of Exile 2, not the original) say Coming soon, others aren't listed | internal/app:TestLabGamesLiveAndSoon |
| 2026-12-14 | Build Lab: a coming-soon game shows no tools, and a game no longer listed isn't kept | internal/layout:TestLabComingSoon |
| 2026-12-14 | Founder: "brief like 10 games in a row… slowing down": opening a game stops the last game's check, which never takes over the current briefing or counts as a failure | internal/app:TestNextBriefStopsTheLast |
| 2026-12-14 | Stopped requests never put a site on cooldown (5 stopped Steam requests blocked the next brief) | internal/sources:TestCancelledIsNotAFailure |
| 2026-12-14 | Founder, Dota 2: a new hero out while you were away leads above a dated roundup of fixes; the developer's post (not its trailer) tells the story and isn't filed as "coming soon" | internal/briefing:TestDota2NewHeroLeads |
| 2026-12-14 | Headlines written in capitals read in title case ("NEW HERO: BEX & BOGG"), acronyms kept | internal/sources:TestTidyCaps |
| 2026-12-14 | Founder: the end of Catch Up says "You're caught up on what matters" and links "See the rest in What's New ›" when unread stories remain | internal/layout:TestCatchUpEndsWithWhatsNew |
| 2026-12-14 | Founder: ARK, Dota 2 and every Steam game came up thin: one Steam app's 403 blocked all Steam news for a week. A refused address blocks only itself; a site is blocked after three refused addresses | internal/sources:TestRefusedAccessSuspends |
| 2026-12-14 | Site-wide blocks saved before v0.86 (one refused address) are cleared once on upgrade | internal/sources:TestOldSiteDenialsCleared |
| 2026-12-14 | A failing feed is written to the log (Fortnite's official page was refused silently) | internal/sources:TestFeedErrorsLogged |
| 2026-12-14 | Founder, Fortnite: Epic's official YouTube channel is a source (fortnite.com refuses automated readers) | internal/catalog:TestFortniteOfficialChannel |
| 2026-12-14 | Founder: "discord minimize, settings are gone… and lock button": header buttons appear whenever they fit (close, profile, Pulse, then minimize, settings, lock, Discord), not at fixed widths | internal/layout:TestChromeAllSizes |
| 2026-12-14 | Founder: "the more tabs button when compressed doesnt work": › scrolls the narrow tab bar even with the first tab open | internal/layout:TestTabArrowScrolls |
| 2026-12-14 | Founder: "why is worth watching still showing old videos?": video views fade every 3 days, so a 2-day video beats last week's hit | internal/briefing:TestTopVideosByViews |
| 2026-12-14 | Founder: "Every game starts here." is the headline, "You were AFK. We weren't." the support line, the company tagline unchanged | internal/brand:TestApprovedLines |
| 2026-12-14 | Founder, WoW Forever: "it feels like one big mesh": each topic in For <game> has a real heading with a purple marker and a rule above it | internal/layout:TestTopicsAreSeparateBlocks |
| 2026-12-14 | Founder: "the totals for notifications on the minimize arent adding up": the small icon counts unread stories, as the header does | internal/layout:TestMiniCountIsUnread |
| 2026-12-14 | Founder: "notification sound doesnt seem to be working": after Time to Play (minimized, counted as closed by the app) new finds update the small icon with its pulse and sound | internal/overlay:TestMinimizedGetsClosedFinds |
| 2026-12-14 | Founder: "the new things should no longer have the new bubble by it when I click it": read stories lose NEW | internal/layout:TestReadStoriesLoseNew |
| 2026-12-14 | Founder brief: seasonal logos follow the approved calendar (Lucky keeps its week over Easter's fortnight); Automatic Seasonal is the default; a pick is kept; AFKed Inferno stays level 100 | internal/layout:TestSeasonalLogos |
| 2026-12-14 | Every logo theme is animated, stays inside its box and reuses a fixed set of outlines; the standard logo is unchanged | internal/layout:TestLogoThemesMove |
| 2026-12-14 | The theme shows on the awake small icon and never changes Standby's "powered by" | internal/layout:TestLogoOnSmallIconUntilStandby |
| 2026-12-14 | A logo frame swaps only the logo's shapes and matches a full layout (51 ms → 17 µs a frame) | internal/layout:TestAnimateLogoMatchesBuild |
| 2026-12-14 | Audit v0.86 P0-1 (rule 8): retail WoW shows no WoW Forever raids or hotfixes (the plain key is retail); Call of Duty as Black Ops 7 shows no MW4 or its DMZ (DMZ is an MW4 title term) | internal/sources:TestEditionGuard |
| 2026-12-14 | Audit v0.86 P0-2 (rule 9): every Gear Progression list, whatever its data: no ring or trinket worn twice, no neck/ring/trinket enchant, enchants read 'Agility +9' | internal/buildlab:TestEveryListWearable |
| 2026-12-14 | Audit v0.86 P0-3: "All Side Quests ›" on the Tavern tab opens the full list (Loot Goblin, Don't Stand in the Fire with Polarity Shift and The Four Marks) (archived in v0.95.1; the original test is on the archive/tavern branch) | internal/layout:TestTavernAndBuildLabArchived |
| 2026-12-14 | Audit v0.86 P0-4: unsaved Build Lab work survives opening another build or switching tool/game (kept per tool, given back on return); the confirm offers Save and open / Discard and open / Keep editing | internal/layout:TestUnsavedWorkSurvives |
| 2026-12-14 | Audit v0.86 P1: Loremaster's right answer sits in each place ~25% of the time (always pressing 1 scores ~25%) | internal/arcade:TestAnswerPositionsEven |
| 2026-12-14 | Audit v0.86 P1: a rules change keeps how far the raid got (Practice Arena) and shows the earlier best in Hall of Legends as such; best tier is a floor | internal/arcade:TestRaidProgressSurvivesRules |
| 2026-12-14 | Audit v0.86 P1 (rule 2): one event, one row: an outage from several outlets merges (others as sources); the same episode as a video and a post merges; social captions are no story; "Arrives Next Week" goes once it's out; distinct news and recurring patch headlines stay apart | internal/briefing:TestOneEventOneRow |
| 2026-12-14 | Founder: the loading screen's wordmark wears the season's theme too, on the loading clock | internal/layout:TestLoadingScreenWearsTheme |
| 2026-12-14 | Audit v0.86 AI3: an installed test build (Halo Infinite - Insider) isn't listed in Discover | internal/app:TestInsiderNotInDiscover |
| 2026-12-14 | Audit v0.86 AI4: Build Lab's picker has one Call of Duty entry and Path of Exile 2 leads Coming soon | internal/app:TestLabPickerOneCoDPoE2First |
| 2026-12-14 | Audit v0.86: Esc closes one layer, then goes back to Catch Up from another tab, and does nothing on the briefing's home (no collapse to the small icon) | internal/layout:TestEscIsAStack |
| 2026-12-14 | Founder: Discover has a search box: it filters your games and suggestions and finds any other game AFKed knows, with an honest empty result | internal/layout:TestDiscoverSearch |
| 2026-12-14 | Audit v0.86 AH1: player-count brags ("958,000 Concurrent Players!", "Nearly a Million Players Online") are shown nowhere; GGG's 1.0 post leads; a queue/server story stays | internal/briefing:TestNoPlayerCountBrags |
| 2026-12-14 | Audit v0.86: Watch with no videos at all says AFKed follows no channel or couldn't reach it, never "nothing in 30 days" (kept only when the sources returned older videos); official channels added for Dead by Daylight, Tarkov, SF6, BG3, Hearthstone | internal/layout:TestWatchEmptyHonest |
| 2026-12-14 | Watch kept one video per game: the duplicate check dropped ?v= so every YouTube link looked the same | internal/briefing:TestEveryVideoIsItsOwnLink |
| 2026-12-14 | Top videos from any creator come from the daily afked.ai file (no key on the PC; 30-day limit; edition uses base game) | internal/sources:TestTopVideosFromDailyFile |
| 2026-12-14 | First YouTube run found nothing for 11 games: creators write "CS2", "FFXIV", "Dark Souls 3", not the store name | cmd/videosnap:TestVideoTitlesUseNicknames |
| 2026-12-14 | Content audit P0-1: undated pages ("first seen") read as new: Hearthstone's September 36.6.3 was "Released 8h ago" | internal/briefing:TestUndatedNeverNews |
| 2026-12-14 | Content audit P0-1/P0-5: Hearthstone news from Blizzard's dated article list (37.2.2 Dec 10, with its changes) | internal/sources:TestBlizzardArticleListDated |
| 2026-12-14 | Content audit P0-2: past scheduled events (CS2 Major final, Delta Force's Nov 26 update) stayed as upcoming | internal/briefing:TestPastEventsLeaveCatchUp |
| 2026-12-14 | Content audit R6: leaks, player counts, sales PR, giveaways, cosmetics, collector boxes, ban notices, convars in Catch Up | internal/briefing:TestNeverInCatchUp |
| 2026-12-14 | Content audit R7: Catch Up rows older than 60 days (an Oct 9 CoD teaser in December) | internal/briefing:TestCatchUpMaxAge |
| 2026-12-14 | Content audit R8: hashtags and dangling game names in headlines | internal/briefing:TestTidyHeadline |
| 2026-12-14 | Content audit §1: no MW4 filter (a current CoD title); every CoD story labelled MW4/BO7/WZ/BO6/CDL | internal/catalog:TestCoDTitleLabels |
| 2026-12-14 | Content audit R3: buff/nerf from meaning (recharge time down is a buff; TFT "200/300 → 235/350" was "300 → 235 (−22%)") | internal/intel:TestDirectionFromSemantics |
| 2026-12-14 | Content audit R1/R2: change lines without a subject or with a missing number ("scale by for each", "Akshan, W - Brushmaker" tails) | internal/briefing:TestChangeLinesHaveSubjectAndNumber |
| 2026-12-14 | Content audit §6: Dexerto capped at 3 newest stories from 30 days, never Meta | internal/briefing:TestGeneralSiteCapped |
| 2026-12-14 | Content audit §5: Watch said "nothing in 30 days" on 11 games; YouTube search videos fill it, labelled | internal/layout:TestWatchFromYouTubeSearch |
| 2026-12-14 | Content audit P0-4: the FC briefing was FC 25; the live game is FC 27 (Steam 4080220) | internal/catalog:TestFCIsCurrent |
| 2026-12-14 | Content audit P0-2/§8: CS2 tournament results were junk-filtered and the Grand Finals preview stayed after FURIA won | internal/briefing:TestEsportsResultReplacesPreview |
| 2026-12-14 | Content audit §7: "N minutes away" beside one story or "All caught up" | internal/layout:TestNoMinutesAwayWhenFew |
| 2026-12-14 | Content plan S2: Watch from creator uploads first (1 unit), search fallback; no Shorts, no doom titles, one official video at most | cmd/videosnap:TestWatchRules |
| 2026-12-14 | Source intel B1-01: dead/never-polled feeds (Dot Esports, PC Invasion, Warframe forum XML 403) removed; WoW Classic gets Wowhead Classic | internal/catalog:TestSourceRegistryB101 |
| 2026-12-14 | PQ-11: sibling games in a game's briefing (MH World: Stories 3; StS: StS2; CS1: CS2; FM2024: FM26), official posts included | internal/briefing:TestGameIdentityGuard |
| 2026-12-14 | PQ-13: "1 new update" with an empty Catch Up (TF2, L4D2, RE4) | internal/briefing:TestNoEmptyCatchUp |
| 2026-12-14 | PQ-04: press event headlines and "codes" articles as Your Next Move | internal/briefing:TestNextMoveIsAnAction |
| 2026-12-14 | PQ-12: dates from another year shown without the year (Stardew "Dec 20" = 2025); ended events kept for a week | internal/briefing:TestOldDatesShowTheYear |
| 2026-12-14 | PQ-14/15: patch names and mod limits as changes, boilerplate TL;DRs, ban lists/forum closures/AI statements/Steam Awards/sales in Catch Up | internal/briefing:TestParserAndFillerPQ14PQ15 |
| 2026-12-14 | PQ-14: security and crash fixes counted as buffs (Civ VI, Sims 4) | internal/intel:TestSafetyFixesAreFixes |
| 2026-12-14 | Source intel B1-02: Steam "patchnotes" tag read for 21 apps (latest patch lost behind event posts) | internal/sources:TestSteamPatchTag |
| 2026-12-14 | Source intel B1-06: developer RSS for Deadlock, Rust, Destiny 2, Roblox, ETS2, FFXIV topics | internal/catalog:TestOfficialFeedsB106 |
| 2026-12-14 | Source intel B1-13: stale feeds went unnoticed (press 7 days, patch feeds 45 days; daily check) | internal/validate:TestSourceCadence |
| 2026-12-14 | B66: CoD Catch Up was a video caption ("Fast hands, heavy fire.") once the season news was read | internal/briefing:TestVideoNeverACatchUpRow |
| 2026-12-14 | B66: with everything read, Catch Up still shows the current season (dated "Latest") | internal/briefing:TestAllReadStillShowsTheSeason |
| 2026-12-14 | B54/B32: WoW Classic showed a WoW Forever video and no Wowhead Classic news (the edition had no feed) | internal/sources:TestClassicEdition |
| 2026-12-14 | B65: Slay the Spire 2 is its own game; Neowsletter/StS2 posts stay out of Slay the Spire | internal/layout:TestSlayTheSpire2IsItsOwnGame |
| 2026-12-14 | B69/B73: the 30-second card is a strict TL;DR (3 lines, no trailers); hotfix posts say hotfix | internal/briefing:TestStrictTLDRCard |
| 2026-12-14 | B72: "Starts Tomorrow!" and tournament stages ("Playoffs at the … Major") expire after the post | internal/briefing:TestRelativeEventsExpire |
| 2026-12-14 | B67: Hearthstone section headings ("Minion Updates: Old", "Dev Comment", "Removed") aren't buffs/nerfs | internal/briefing:TestHearthstoneHeadingsAreNotChanges |
| 2026-12-14 | B68: Roblox DevForum tooling posts stay out of the briefing | internal/briefing:TestRobloxBuilderPostsStayOut |
| 2026-12-14 | B71: a creator's sponsor read is never the row summary | internal/briefing:TestSponsorReadIsNotTheSummary |
| 2026-12-14 | B49: a news headline (records, trailer) is never a Next Move | internal/briefing:TestNextMoveIsNotAHeadline |
| 2026-12-14 | B38: a Battle.net account recap isn't Meta | internal/intel:TestAccountRecapIsNotMeta |
| 2026-12-14 | B23: never "Checking what changed…" above stories already shown | internal/layout:TestNoCheckingBesideStories |
| 2026-12-14 | B70: EA SPORTS FC gets football copy, not racing's "Engines on. Go race." | internal/personality:TestFootballIsNotRacing |
| 2026-12-15 | A link-check timeout or 401/403 never hides a tool (Call of Duty hub lost its tools after callofduty.com timed out from CI) | internal/resources:TestTimeoutIsNotGone |
| 2026-12-15 | R1: one item-type classifier; trailers, store, events, esports and news never fill the card or Next Move (B49/B66/B68…) | internal/intel:TestTypeOf |
| 2026-12-15 | R1: no gameplay change, no card; Catch Up says "No balance changes since you last played." | internal/layout:TestNoGameplaySaysSo |
| 2026-12-15 | Quality gate rules detect the v0.91 audit defects (sibling lead, body-only sibling, headings, duplicates, copies, move verbs) | internal/quality:TestRulesDetect |
| 2026-12-15 | B64/B76: a goroutine panic is recovered and written to crash.log with the last action | internal/safe:TestPanicIsRecovered |
| 2026-12-15 | Cold load: one slow source doesn't hold a briefing back; it lands later and redraws | internal/sources:TestLoadBudget |
| 2026-12-15 | RT-P01/B01: edition guard both ways for every edition (the default one too) and every sibling pair | internal/sources:TestEditionGuardBothWays |
| 2026-12-15 | AO.1: the gate checks every Catch Up block as rendered; the tester's six v0.92 cases are findings | internal/quality:TestGateSeesWhatTheTesterSaw |
| 2026-12-15 | B29/B84: an event that has happened is dropped from every tab; a patch that mentions a past date stays | internal/briefing:TestExpiredGoneFromEveryTab |
| 2026-12-15 | Minecraft.net reset every HTTP/2 request: a stream error is asked again over HTTP/1.1 | internal/sources:TestHTTP2RefusalRetriesOverHTTP1 |
| 2026-12-15 | Fortnite esports under Events: the pro scene is never an event to join | internal/intel:TestEsportsIsNotAnEvent |
| 2026-12-15 | B85: a name repeated at the start of a change ("Chathoa Chathoa") is said once | internal/briefing:TestNoRepeatedName |
| 2026-12-15 | B89: the hotkey's close earns no Time to Play XP and says how to bring the briefing back | internal/app:TestHotkeyHideEarnsNothingAndSaysHowBack |
| 2026-12-15 | B90: hiding the overlay resets the logo's clock, so it replays on every show | internal/overlay:TestLogoReplaysAfterHide |
| 2026-12-15 | Refresh after a close: the check knows the briefing is on screen and answers (founder: stuck on the loading screen) | internal/app:TestRefreshAfterCloseEndsTheLoadingScreen |
| 2026-12-15 | Refresh's loading screen falls back to the briefing before it when no answer comes | internal/overlay:TestRefreshLoadingHasAWayOut |
| 2026-12-15 | R6: a line two posts share (Rocket League "Season Start…") is said once | internal/briefing:TestSharedLineSaidOnce |
| 2026-12-15 | The Time to Play animation carries the season's logo theme (founder) | internal/layout:TestTimeToPlayShowsTheSeasonalLogo |
| 2026-12-15 | R6: a sentence is drawn once per screen, whichever story or field it comes from (live gate: Rocket League "Season Start" twice) | internal/layout:TestNoSentenceTwiceOnAScreen |
| 2026-12-15 | The marketing capture draws no empty "Don't Miss Out" box | internal/layout:TestNoEmptyEventsPicture |
| 2026-12-15 | Smooth scrolling: the wheel glides with no layout rebuild per notch; scroll frames come from a content cache (founder: "choppy on pages with lots of text like WoW Forever Catch Up") | internal/overlay:TestWheelGlidesWithoutRebuilding |
| 2026-12-15 | No drag outlives its click: button-up ends text/scrollbar/resize drags itself and hide() clears them (v0.93 QA: Settings, Menu and search dead while the wheel scrolled) | internal/overlay:TestNoDragOutlivesTheClick |
| 2026-12-15 | Adaptive menus: each profiled game's buttons come from its profile (Minecraft has no Meta; Hearthstone says Meta Decks; GTA leads with Weekly Bonuses; editions keep their own menus) | internal/nav:TestAcceptanceMenus |
| 2026-12-15 | WoW Forever and Classic menus have no Mythic+ (Raids & Dungeons instead) | internal/nav:TestForeverHasNoMythicPlus |
| 2026-12-15 | Every profiled menu: each button opens its own page, and the menu is the same with no news at all | internal/layout:TestEveryMenuRouteOnce |
| 2026-12-15 | Ctrl+K works after close (X) and a tray or notification reopen: the reopen takes the keyboard (v0.93.1 QA) | internal/overlay:TestCtrlKAfterCloseAndTrayReopen |
| 2026-12-15 | A hidden window shown by another program recovers (reopens properly or hides), so the header is never dead (v0.93.1 QA) | internal/overlay:TestForeignShowRecovers |
| 2026-12-15 | Multi-mode games show the mode on each menu button ("Meta & Loadouts · Warzone") | internal/layout:TestModeOnTheButton |
| 2026-12-16 | RT-D29: Discover is the default tab for WoW, CoD, PoE 2, Minecraft and GTA V; it opens "Back from AFK: N days", then "While you were AFK" with 3 items; no catalog game has a "Catch Up" or "What's New" tab | internal/layout:TestDiscoverIsDefault |
| 2026-12-16 | RT-UP: Diablo III's announced Season 41 (starts Fri Dec 18 2026) shows "Coming up · Season 41: Eternal Conflict · Fri Dec 18 · in 3 days" on Dec 15, "Live" on Dec 18, gone on Dec 19 | internal/layout:TestComingUpSeason41, internal/briefing:TestComingUpRules |
| 2026-12-15 | "While you were AFK" shows up to 3 rows even with no gameplay news (news, events, content), never a trailer, store post or TikTok aside (founder, RB-1) | internal/layout:TestTop3WithoutGameplay |
| 2026-12-16 | Ctrl+K opens search after every search close (icon or Ctrl+K), not once per reopen: closing search hands the keyboard back only if search took it (B101) | internal/overlay:TestCtrlKEverySearchClose |
| 2026-12-16 | Coming up reads announcements from before the time away and shows with nothing new (D3 Season 41 · Fri Dec 18 · in 2 days) (B93) | internal/layout:TestComingUpFromOlderAnnouncement |
| 2026-12-16 | An article's own description replaces a list page's link text as its summary (the start date reaches Coming up) (B93) | internal/sources:TestArticleDescriptionReachesSummary |
| 2026-12-16 | No press filler, opinion, search bait, developer-API notices or other platforms' news in "While you were AFK" (RC1) | internal/layout:TestAFKRowsAreAboutTheGame |
| 2026-12-16 | Another numbered game of the same series is another game (Diablo V in Diablo III, Elder Scrolls VI in Oblivion) (RC5) | internal/sources:TestOtherInstallment |
| 2026-12-16 | Coming up reads the developer's own channel (Fortnite: "December 17 🚨 Doctor Doom lands…" → Doctor Doom · Thu Dec 17 · tomorrow); a creator's video never dates anything | internal/briefing:TestComingUpFromOfficialChannel |
| 2026-12-16 | A single-player game without a menu profile has no Meta tab (Oblivion Remastered, QA B104) | internal/layout:TestSinglePlayerHasNoMeta |
| 2026-12-16 | Change lines name the thing and its part from the notes' headings (Akshan, Q - Avengerang; C.A.R. SMG) (B17, B18) | internal/sources:TestChangeLinesNameThingAndPart |
| 2026-12-16 | No equal-number changes, tallies, teaser links or stat-first lines as ▲/▼ changes (R9, B15–B18) | internal/quality:TestChangeNamedRule |
| 2026-12-16 | A meta page with no tier lists or picks shows the latest balance changes (Marvel Rivals Hero Meta, Apex Legend Meta; QA B37) | internal/layout:TestMetaFilledByBalanceChanges |
| 2026-12-16 | Coming up on every game with an official date: the developer's own video (Roblox Giftsplosion), a published schedule line (GTA holiday event), a dated live event with its end (Apex Winter Express); nothing official, nothing shown | internal/briefing:TestComingUpEveryGame |
| 2026-12-16 | An official post's dated lines are kept whole for Coming up | internal/sources:TestExtractDated |
| 2026-12-16 | No videos at all in "While you were AFK" (creators, trailers, the developer's clips); nothing qualifying leaves one line (QA v0.93.5 B113) | internal/layout:TestAFKBlockHasNoVideos |
| 2026-12-16 | No "While you were AFK" row older than the last session; a quiet game's archive shows as "From the archive" (B114) | internal/layout:TestAFKRowsSinceLastSession |
| 2026-12-16 | Ctrl+K closes search when open; Esc closes it and hands the keyboard to the game's window (B111, B112) | internal/overlay:TestCtrlKTogglesAndEscReturnsToGame |
| 2026-12-16 | Discover's first block is "Latest patch · <date>" with named changes, above Coming up, even when older than the last session (R10) | internal/layout:TestUpdateFirst |
| 2026-12-16 | Add-ons opens with CurseForge; a story that only mentions addons isn't under Add-ons (R11, B118) | internal/layout:TestAddonsOpenWithCurseForge |
| 2026-12-16 | Category headings ("WEAPONS UPDATES") aren't subjects; a heading isn't repeated ("Necromancer, Necromancer") | internal/sources:TestCategoryHeadingsAreNotSubjects |
| 2026-12-16 | Top-card lines keep old → new in the notes' words, named, no category as subject (B121 LoL/TFT, VAL "Warden 6.5 → 7") | internal/briefing:TestOldNewLines |
| 2026-12-16 | "Subject: Reduce X from a to b" and "3x → 1.4x" lines read as named changes (Marvel Rivals, CoD) | internal/briefing:TestOldNewLinesVerbFirst |
| 2026-12-16 | Of two posts for one update, the balance post with named changes leads (Marvel Rivals) | internal/briefing:TestTopPatchPrefersTheChanges |
| 2026-12-16 | GTA Online's weekly post is the latest update when there are no patch notes; nothing older than 3 weeks | internal/briefing:TestTopPatchLiveServiceUpdate |
| 2026-12-16 | A living patch-notes page is dated by its newest build (Diablo IV 3.3.1, Dec 15) | internal/briefing:TestPatchDateFromBuilds |
| 2026-12-16 | An event with no stated end stays Live while the developer still names it (Apex Winter Express) | internal/briefing:TestComingUpLiveWhileStillNamed |
| 2026-12-16 | After a check, a tab nothing fills is hidden; a topic a creator video fills shows it | internal/layout:TestNoEmptyTabs |
| 2026-12-16 | "No patch feed for <game> yet" on top when no source has an update; caught-up games keep the card (Diablo III) | internal/layout:TestNoPatchFeedSaid |
| 2026-12-16 | Blizzard's "When: December 15 – January 2" is an event's window in Coming up; a second When line (Classic) isn't used (Winter Veil) | internal/briefing:TestComingUpFromBlizzardWhenLine |
| 2026-12-16 | A hub's title choice ("Black Ops 7 only") hides news and videos only; patch notes and meta stay, so the card and menu cover the game (B122/B126) | internal/sources:TestTitleChoiceFiltersNewsOnly |
| 2026-12-16 | "is increased to 80 (from 50)" reads 50 → 80; a "Balancing Patch:" heading isn't a subject (R6) | internal/briefing:TestOldNewLinesToFrom |
| 2026-12-16 | "from 30 meters to 22 meters" is a sized change (CoD Warzone) | internal/briefing:TestOldNewLinesWithUnits |
| 2026-12-16 | Coming up has no filler (Refer a Friend, FAQ) (B128) | internal/briefing:TestComingUpNoFiller |
| 2026-12-16 | A DevForum creator post is never the latest update (B127) | internal/briefing:TestRobloxDevPostNotTheUpdate |
| 2026-12-16 | A monthly event post leads with this week's line (GTA Online, B134) | internal/briefing:TestCurrentScheduleLine |
| 2026-12-16 | A mode page shows only its mode (CoD Zombies, B119) | internal/layout:TestModePagesShowTheirMode |
| 2026-12-16 | An events page never lists patch notes; one left empty is hidden (B119) | internal/layout:TestEventsAreNotPatchNotes |
| 2026-12-16 | No "No balance changes" line under a card that lists changes (B129) | internal/layout:TestNoBalanceLineUnderChanges |
| 2026-12-16 | Watch is one fixed button at the end of the tab bar on every game; Watch/Toolkit aren't tabs (Oblivion) | internal/layout:TestWatchButtonEveryGame |
| 2026-12-16 | Video curation: no covers, other languages, drama, vague hooks, esports clips or stale videos | internal/layout:TestVideoCuration |
| 2026-12-16 | Blizzard's WoW site cards (empty link closing the card) take the card's title and date; event posts are opened for their When: dates (B135) | internal/sources:TestWoWSiteCards |
| 2026-12-16 | A list item that holds a list names its items: TFT traits and units stay on every change line (B121) | internal/sources:TestNestedListNamesItsItems |
| 2026-12-16 | The real TFT 19.2 notes: every old → new line names its trait or unit (B121) | internal/sources:TestTFTNotesNameEveryChange |
| 2026-12-16 | The last action is kept on disk, so a run that ends without shutting down says what it was doing (B136) | internal/safe:TestDidPersists |
| 2026-12-16 | No developer-platform (DevForum) post in any briefing (B127) | internal/sources:TestNoDeveloperPosts |
| 2026-12-16 | Coming up names a press-reported holiday with "no official date yet", never a date (Winterfest, Forever Winter Veil) | internal/briefing:TestComingUpReportedNoDate |
| 2026-12-16 | Ubisoft's Siege list: headline and date from the card, never the article (B141) | internal/sources:TestUbisoftSiegeList |
| 2026-12-16 | Rocket League's list and article dates read; heading break trimmed | internal/sources:TestRocketLeagueList |
| 2026-12-16 | PUBG's news list read from the page's data, articles at /en/news/<id> | internal/sources:TestPUBGNewsData |
| 2026-12-16 | GDI fonts bounded and deleted; GDI/USER counts logged with each briefing (B136: ntdll c0000005 on the ~10th game) | internal/overlay:TestFontCacheBounded |
| 2026-12-17 | Every image format becomes packed RGBA before GDI+; flat placeholder art (BF6's gray Steam assets) is not stored as a logo (B136 founder lead) | internal/images:TestToRGBAEveryFormatIsPacked |
| 2026-12-17 | Same, through Store/Get for JPEG and PNG of every pixel format | internal/images:TestStoreEveryEncodedFormatRoundTrips |
| 2026-12-17 | Same, flat placeholders refused | internal/images:TestFlatPlaceholderArtIsNotStored |
| 2026-12-17 | Steam posts credit the studio ("Psyonix on Steam"), every Steam game names one; empty "Label: ." sentences dropped | internal/sources:TestSteamPostsCreditTheStudio |
| 2026-12-17 | Excerpts drop field labels with no value | internal/sources:TestExcerptDropsEmptyFields |
| 2026-12-17 | Patch notes never listed under Coming up (Rocket League "S25 Patch Notes v2.80 · Live") | internal/briefing:TestPatchNotesAreNotComingUp |
| 2026-12-17 | A press-reported event keeps the site's badge, never "Official" | internal/layout:TestReportedEventNeverBadgedOfficial |
| 2026-12-17 | WoW's Weekly Reset tab shows only when its page draws a card (7 builds empty) | internal/layout:TestResetTabOnlyWhenItsPageDrawsACard |
| 2026-12-17 | "buff" naming an aura is not a balance buff (Winter Veil card read as class changes) | internal/intel:TestBuffAsAuraNameIsNotABalanceBuff |
| 2026-12-17 | A patch card's lines come from the patch post, never a clustered press story (PoE2 "92 hours") | internal/briefing:TestPatchCardLinesComeFromThePatchPost |
| 2026-12-17 | A chosen title hides other titles' posts on the briefing, the Latest patch card included (BO7 chosen showed Warzone's patch, QA v0.94.4); title buttons on Discover and Watch | internal/validate:TestChosenTitleHidesOtherTitlesOnTheBriefing |
| 2026-12-17 | Watch searches split CoD by title, search GTA as players do, widen to the plain name; 16 kept so curation leaves 8 | cmd/videosnap:TestQueriesWidenAndSplitTitles |
| 2026-12-17 | Searched videos survive the 4-hourly creators pass (GTA V, BF6, D3, Rust fell to 0 by afternoon) | cmd/videosnap:TestSearchedVideosSurviveTheCreatorsPass |
| 2026-12-17 | Date-only list dates read as the same day in the player's zone (Siege/RL Dec 15 showed Dec 14 in Central) | internal/sources:TestRocketLeagueList |
| 2026-12-17 | B136 root cause (crash dump): the message loop's MSG on a goroutine stack that a window-procedure callback moved; user32 wrote into the old stack. Every pointer given to Windows is converted inside the call (no ptr() helper, no uintptr variables) in winapi, overlay, tray and cmd/afked. Real-Windows replay: internal/winapi TestDispatchSurvivesStackGrowthInTheWindowProc in CI's Windows job | internal/winapi:TestPointersConvertedInsideTheCall |
| 2026-12-17 | BF6's real Steam logo (99.9% one gray, values 70-80, alpha 245-255) is placeholder art: not stored, and an older cached copy is dropped when read; thin real logos stay | internal/images:TestFlatCatchesBF6sGrayLogo |
| 2026-12-17 | Same: cached placeholder dropped on read | internal/images:TestFlatCachedFileIsDroppedOnRead |
| 2026-12-17 | Same: thin logos and gradients are not placeholders | internal/images:TestFlatKeepsThinLogos |
| 2026-12-17 | Oblivion Remastered has no Watch button (founder decision Dec 16); other games keep it | internal/layout:TestOblivionHasNoWatchButton |
| 2026-12-17 | Rust's Watch and news keep Rust the game, not the programming language ("Laravel Rust for PHP Developers") | internal/catalog:TestRustIsTheGameNotTheLanguage |
| 2026-12-17 | Video searches steer off the game's siblings ("World of Warcraft" returned only WoW Forever videos, "pubg" only PUBG Mobile; the app listed none of them); PUBG titles that say "PUBG" count as the game | cmd/videosnap:TestSearchesSteerOffSiblings |
| 2026-12-17 | R15: a living post (same URL, retitled daily) shows only its newest copy, in either order (WoW Forever led with Dec 15 when Dec 16 was cached) | internal/briefing:TestOnlyTheNewestCopyOfALivingPost |
| 2026-12-17 | R15: a later fetch of an older copy never replaces the cached newer one | internal/app:TestStaleCopyOfALivingPostNeverReturns |
| 2026-12-17 | R15: with Black Ops 7 chosen, the Patch Notes tab and its all-modes notes stay (v0.94.5 hid them) | internal/validate:TestChosenTitleHidesOtherTitlesOnTheBriefing |
| 2026-12-17 | R15: Patch Notes never scrolls out of the tab row (WoW Forever's Events & Resets pushed it behind ›) | internal/layout:TestPatchNotesTabAlwaysInView |
| 2026-12-17 | R15: a row that does not fit uses short tab names first ("Raids" for "Raids & Dungeons"), so every tab stays in view | internal/layout:TestShortTabNames |
| 2026-12-17 | R15: Marvel Rivals' buffs and nerfs name hero and ability, old → new, one line each; no "VANGUARD," | internal/briefing:TestBalanceLinesNameHeroAndAbility |
| 2026-12-17 | R15: "GAME UPDATE 2.1.3.0" is a patch without Steam's tag; "Map Service Report - Update 44.2" is not | internal/sources:TestVersionedUpdateIsAPatch |
| 2026-12-17 | Tabs fill from 30 days of videos; a tab that had something stays 7 days after its content goes (QA v0.94.6-RC: CS2 Premier and BF6 Optimize vanished when one video aged out; founder option c) | internal/layout:TestTabsHoldForSevenDaysAndFillFromThirtyDaysOfVideos |
| 2026-12-17 | Tab lines and title-choice changes are logged and what a briefing was built from is saved (shown/<game>.json), so replays match the screen (QA v0.94.6-RC) | internal/app:TestTabsAndTitleChoicesAreRecorded |
| 2026-12-17 | One post number is one post: Blizzard's living hotfix post (24315281) under daily slugs and two addresses keeps its newest copy, with the notes, as the seen ID (QA v0.94.6-RC2: WoW Forever fell back to Dec 15) | internal/briefing:TestOnePostNumberIsOnePost |
| 2026-12-17 | A press story's quoted sentences are not change subjects (QA v0.94.6-RC2: "▼ Mage Blizzard claims the WoW and The Wild King, who") | internal/briefing:TestPressQuotesAreNotChanges |
| 2026-12-17 | A developer's post line led by a tab's name fills that tab and shows on its page (QA v0.94.6-RC2: CS2 Premier from Valve's "Season Five of Premier ends…"); press, patch notes, posts over 30 days and passing mentions don't | internal/layout:TestDeveloperLinesFillTheirTab |
| 2026-12-17 | A press story's quotes and narration are never its facts or highlights (QA v0.94.6-RC3: GamesRadar+ "Blizzard claims the WoW: Forever patch…" still led WoW Forever's catch-up and showed on Patch Notes & Hotfixes and Raids) | internal/briefing:TestPressQuotesAreNeverFacts |
| 2026-12-17 | A headline naming only a longer catalog title is about that game (catalog audit: Path of Exile showed Path of Exile 2's patch; WoW Classic showed WoW: Forever's weekly); a game's own longer names and its hub's titles are not | internal/sources:TestLongerTitleIsAnotherGame |
| 2026-12-17 | Left 4 Dead (Steam 500) and DARK SOULS: REMASTERED (Steam 570940) are their own catalog games; a sequel's headline is another game on the original's page and the other way round (catalog audit: "left 4 dead" opened Left 4 Dead 2, "dark souls" opened Dark Souls III) | internal/sources:TestOriginalsAreTheirOwnGames |
| 2026-12-17 | A search for the original finds the original first; the sequel's own name still finds the sequel | internal/layout:TestSearchFindsTheOriginalFirst |
| 2026-12-17 | A search for a game AFKed doesn't have says so before showing another game in its series ("Dark Souls 2 isn't in AFKed yet. Showing DARK SOULS: REMASTERED"; also Diablo II, Portal, Call of Duty 4), on the search page and Discover games; a series name alone ("battlefield", "fallout") and the series' own games don't | internal/layout:TestSearchSaysWhenTheGameIsntInAFKed |
| 2026-12-18 | A game whose newest source post is older than three years shows its last posts, dated, as the archive, not a bare "All caught up. Time to play." (QA v0.94.7-RC1: DARK SOULS: REMASTERED; also Titanfall 2, Sekiro) | internal/briefing:TestDormantGameShowsItsLastPosts |
| 2026-12-18 | The latest-update card says when a dormant game's last patch post was, never "No patch feed" over a dated patch post | internal/layout:TestDormantGamePageSaysWhenItsLastPatchWas |
| 2026-12-18 | Search for the open game lists it first on Discover games, and the search page shows no "0 results… in <that game>" or "Nothing in AFKed's intelligence" under it (QA v0.94.7-RC1: "dark souls iii" with DARK SOULS III open) | internal/layout:TestSearchForTheOpenGameFindsIt |
| 2026-12-18 | Past three years, a dormant game's archive holds only its own posts: patches and posts that name it ("ELDEN RING Coming Soon" stays off Dark Souls Remastered); a hidden newer post (Celeste's 2024 merch) doesn't stop the reach to its 2021 patch | internal/briefing:TestDeepArchiveIsTheGamesOwnPosts |
| 2026-12-18 | A game whose posts are all about other games says so ("The latest posts in Slay the Spire's news sources are about other games…"; also Battlefield 1), never a bare "All caught up" | internal/briefing:TestAllPostsAboutAnotherGameSaySo |
| 2026-12-18 | A latest-patch card over ~10 months old shows its year ("Latest patch · Nov 4, 2025", not "Tue Nov 4"; ten games on the founder's catalog) | internal/layout:TestOldLatestPatchSaysItsYear |
| 2026-12-18 | A Coming up item announced ahead with no stated end stays a week as "Started Thu Dec 17", not gone the morning after (QA v0.94.7-RC2: Fortnite Doctor Doom, Roblox Giftsplosion); an end another post states reads "Live · ends in 13 days, per IGN"; an end-of-support notice is never an event | internal/briefing:TestStartedEventsStayAWeek |
| 2026-12-18 | The header's "N events running" is Coming up's Live rows (Roblox said 1 over no row; Tarkov counted a Steam sale) | internal/layout:TestEventCountMatchesComingUp |
| 2026-12-18 | A general site's 3-story cap counts articles (copies once) and junk headlines take no place (QA v0.94.7-RC3: GTA VI lost "While you were AFK" to two copies of one Dexerto article and a GTA 5 actor story) | internal/briefing:TestGeneralSiteCapCountsArticles |
| 2026-12-18 | Watch widens to 30 days below 8 videos and says so; the page shows at least 10 when the game has them (QA v0.94.7-RC3: CS2 7 on the page with 10 behind "See all") | internal/layout:TestWatchWidensToThirtyDaysThenSaysSo, TestWatchPageShowsAtLeastTen |
| 2026-12-18 | Watch drops videos labelled in another language (GTA V Bangla/Shinchan, Spanish "¡…", German) | internal/layout:TestWatchSkipsVideosLabelledAnotherLanguage |
| 2026-12-18 | The developer's own post saying an event "is now live", from its start day, makes Coming up "Live" (QA v0.94.7-RC3: Deep Rock Galactic Yuletide read "Started") | internal/briefing:TestDeveloperSaysLive |
| 2026-12-18 | Official dev posts leave after 14 days, except the most recent one when none other is on the page; it stays, dated, until a newer official post replaces it (founder via QA, 2026-12-18; Rainbow Six Siege's Ranked dev blog) | internal/briefing:TestLatestOfficialWordStays |
| 2026-12-18 | A tab badge never pushes a tab out of view or reorders the row from 620 px up: spacing tightens first (QA v0.94.7-RC4: WoW Forever's Patch Notes "1" pushed The Tavern behind "›" at 627 px) | internal/layout:TestBadgeNeverPushesATabOut |
| 2026-12-18 | A press report of a named event this week keeps its Coming up row after the story is read (QA v0.94.7-RC4: WoW Forever's "Winter Veil · reported by Game Rant" went once RC3's pass opened it) | internal/briefing:TestReportedEventRowSurvivesBeingRead |
| 2026-12-18 | Watch's honest line counts the page itself and names Shorts separately: fewer than 8 videos and fewer than 10 items in all says "Only 6 current videos and 2 Shorts about …" (QA v0.94.7-RC4/RC5: PUBG showed 6 videos and 2 Shorts and no line) | internal/layout:TestWatchLineCountsThePage |
| 2026-12-18 | The quality gate reads "Featured Build" and "Featured Loadout" as their own Discover blocks, so a featured build guide is never judged as a Next Move (CI, v0.94.7 RC6: PoE 2 "How to unlock all six Charm slots…") | internal/quality:TestFeaturedBuildIsItsOwnBlock |
| 2026-12-18 | A Next Move whose words are a story's headline answers to that story's move rules, whatever its index (CI, v0.94.7 RC6: PoE 2's "Farm · How to unlock all six Charm slots in Path of Exile 2", a Destructoid guide) | internal/briefing:TestMoveThatIsAGuideHeadlineIsDropped |
| 2026-12-18 | The video job uses YT_API_KEY_2 when the first key is out of quota; a wrong key or bad request isn't retried; nothing goes past the last key | cmd/videosnap:TestSecondKeyTakesOverOnQuota |
| 2026-12-18 | A creator listed for one game who now posts another (Pestily → Path of Exile 2 on Escape from Tarkov's Watch) has moved on: his unnamed videos leave; a Tarkov channel and a WoW channel whose titles don't say WoW don't (QA v0.94.6, v0.94.7-RC6) | cmd/videosnap:TestDedicatedChannelThatMovedOn |
| 2026-12-18 | A developer channel shared by several games (@Warcraft, @Halo) has to name the game; one listed for one game doesn't | cmd/videosnap:TestOfficialChannelsShared |
| 2026-12-18 | The second search uses the game's own words (QA v0.94.5: "GTA 5" found cartoons, "Rust" found programming) | cmd/videosnap:TestSecondSearchUsesTheGamesOwnWords |
| 2026-12-18 | A description a channel repeats doesn't make a video about the game once the channel has posted another game's title (Pestily's "Bosses Of Tarkov" on POE2 builds); a channel that only covers the game keeps it (TenZ's VALORANT clips); "Squad" in a title isn't another game | internal/briefing:TestChannelBoilerplateDoesNotMakeAVideoRelevant |
| 2026-12-18 | "#escapefromtarkov" names Escape from Tarkov; short names never match inside a hashtag | internal/sources:TestMentionsAnyReadsHashtags |
| 2026-12-18 | A Watch page whose videos all fail curation says why, by reason, above the YouTube and Twitch links (QA v0.94.7-RC6: Split Fiction was blank) | internal/layout:TestEmptyWatchSaysWhy |
| 2026-12-18 | Hovering a Watch video shows its full title, channel, views and day; nothing without hover or once scrolled away | internal/layout:TestWatchHoverShowsTheFullTitle |
| 2026-12-18 | German, French and Indonesian titles are other languages ("ALLES, was wir bisher wissen"); "Aku Aku mask location guide" is English | internal/layout:TestWatchSkipsVideosLabelledAnotherLanguage |
| 2026-12-18 | A release candidate's Watch data comes from the test kit's file (top-videos.test.json in AFKed's folder) instead of afked.ai, never fetched or written over, logged once; deleting it goes back to afked.ai (QA: data-side claims checked before main changes) | internal/sources:TestDataFileOverride |
| 2026-12-18 | A developer post that announces a start date counts its three weeks on the Latest update card from that date, not from the post (QA v0.94.8-RC1: Diablo III's Season 41 post of Nov 27 became "No patch feed" on Dec 18, the evening the season began) | internal/briefing:TestAnnouncedUpdateStaysThreeWeeksFromItsStart |
| 2026-12-18 | Quality gate: "No patch feed" while Coming up shows the developer's item as started is an R10 finding | internal/quality:TestNoPatchFeedUnderAStartedItem |
| 2026-12-19 | New stories never push the developer's word off (also Lethal Company: the kept patch is one the card can show): Dark Souls Remastered keeps its Nov 9, 2022 patch post and archive card, The Last of Us Part I keeps its newest patch (v1.1.5, not v1.1.4) on the Latest patch card, Frostpunk 2 keeps "The Surge: Third Expansion · Started" in Coming up, with 0, 3 or 8 new videos (QA v0.94.8-RC2) | internal/briefing:TestNewStoriesDoNotPushTheDevelopersWordOff |
| 2026-12-19 | Quality gate R21: the same items with three new creator videos keep the latest update card and every Coming up row | internal/quality:TestStableUnderNewVideos |
| 2026-12-19 | The video job searches QA's Top-30 thin games first (PUBG, League of Legends, GTA V, Dead by Daylight, Deadlock, Warframe, then the rest), then thinnest first | cmd/videosnap:TestQATop30SearchedFirst |
| 2026-12-20 | The navigation drawer slides by the clock (a late frame lands where the clock says), arrives at 180 ms, closes from where it is (founder, 2026-12-19: "the sidebar slider is still choppy") | internal/overlay:TestDrawerSlideFollowsTheClock |
| 2026-12-20 | A drawer slide frame (the drawer over the page built once) draws exactly what a full build draws | internal/layout:TestWithDrawerMatchesAFullBuild |
| 2026-12-20 | Search ignores accents: "god of war ragnarok" finds God of War Ragnarök first (QA v0.94.8-RC3) | internal/layout:TestSearchIgnoresAccents |
| 2026-12-20 | A video title is about the game its longest name names: "GTA 6 Mission #88" is GTA VI's, not GTA V's; "GTA 6 VS GTA 5" names GTA V; "Path of Exile 2 league start" is Path of Exile 2's (QA v0.94.8-RC3: GTA V's Watch stayed at 5) | cmd/videosnap:TestTitleAboutByItsLongestName |
| 2026-12-21 | A reward card's "How" that repeats its headline is left out (CI v0.94.9-RC1, R6.duplicate-sentence on live data: NARAKA's "Good news! 20GB lighter and download the game to claim Devourer Treasure x10") | internal/layout:TestEventHowDoesNotRepeatTheHeadline |
| 2026-12-21 | The weekly Discord job's check allows 20 servers per game, as the product has since v0.43.0 (it said 10, so the job failed from Dec 11 and the lists stopped updating) | internal/catalog:TestTopCommunitiesFile |
| 2026-12-28 | Side menu mid-slide: a solid white box behind every drawer label (QA v0.94.9-RC1, 60 fps recording on the running app). The cached slide frame returned before text backgrounds were made transparent; WM_PAINT's fresh DC defaults to opaque white. The self-test now paints each frame into a fresh DC and compares it with the frame drawn in full ("drawer frames match") | internal/overlay:TestDrawerFrameCheckCatchesWhiteBoxes |
| 2026-12-28 | Search chips "sheru bhai", "bangla gameplay", "chop", "franklin shinchan" came from GTA V's roleplay video titles (QA v0.94.9-RC1); chips come from article titles only, on every game (R22) | internal/briefing:TestSuggestionsNeverComeFromVideoTitles |
| 2026-12-28 | GTA V Watch led with Hindi and Bangla roleplay videos whose titles are English words (QA v0.94.9-RC1, BH.10 again); the video job reads the declared audio and metadata language, the description and tags | cmd/videosnap:TestForeignVideoByMetadataNotTitle, cmd/videosnap:TestHindiInLatinScriptTitle |
| 2026-12-28 | GTA V Watch kept HAMID-T GAMING's Bangla roleplay video for a player who upgraded in place (QA v0.94.9-RC2): the job had dropped it, but news-<game>.json kept every video an earlier data file listed. Every cache read now leaves out data-file videos (yt:/yts:) the current file no longer lists (R25) | internal/app:TestDroppedVideosLeaveAnExistingCache |
| 2026-12-28 | Two identical BG Fox Gaming cards back to back on GTA V's Watch (a daily series, Dec 23 and Dec 20); the same on Tarkov (LVNDMARK, Pestily). One episode per channel's series, the newest (R26) | internal/briefing:TestOneEpisodePerSeries, internal/briefing:TestBuildShowsOneEpisodePerSeries |
| 2026-12-28 | "GTA 6 - All 24 Los Santos Panic Card Locations" hidden as Spanish ("Los"): a capitalised article before a capitalised word is a name | internal/layout:TestPlaceNamesAreNotAnotherLanguage |
| 2026-12-28 | Searching "grand theft auto v" listed Grand Theft Auto VI (PS5 and Xbox only) as a game to open (QA, v0.95.0 scope). The playable PC catalog holds only games out on PC: an entry marked pc:"unreleased" stays for news matching but is never in search, Discover, Build Lab, the site's pages and counts, the video job or the quality gate; any entry AFKed can't see launch on PC, or whose blurb names only consoles, fails the rule (R27, blocking) | internal/catalog:TestR27PlayablePCCatalogHoldsOnlyGamesOutOnPC, internal/catalog:TestR27RuleCatchesAnyUnreleasedTitle, internal/layout:TestR27SearchNeverListsUnreleasedPCGames, internal/intel:TestR27DiscoverSkipsGamesNotOutOnPC, internal/siteexport:TestR27SiteListsOnlyGamesOutOnPC, internal/quality:TestR27CatalogFindingsZero |
| 2026-12-28 | PC Gamer's news reached no game: its full-text RSS passed the 4 MB read cap and every check failed with "request body too large" (109 of 109 in QA's Dec 28 log). A feed past the cap keeps its whole items before it | internal/sources:TestFeedPastTheCapKeepsWholeItems |
| 2026-12-28 | "No patch feed for <game> yet" on 16 games whose sources answered (Fortnite through press; Titanfall 2, Balatro, Sekiro on Steam News). The card says there are no patch notes in AFKed's sources, and when the developer last posted when AFKed has the post (R28) | internal/layout:TestNoPatchNotesLineIsHonest |
| 2026-12-28 | No Man's Sky's Latest update said "No patch feed" over Hello Games' own named updates ("Introducing. No Man's Sky: FORSAKEN", "No Man's Sky COSMOS (7.0)"), filed as news. A developer's named update of this game leads the card; "Introducing Roblox Archives (.rbx)" is tooling | internal/briefing:TestNamedUpdate, internal/briefing:TestNamedUpdateLeadsTheCard |
| 2026-12-29 | v0.95.1 (roadmap step 3; founder 2026-12-28): The Tavern archived and Build Lab tabled. No Side Quests tab (WoW Forever 8 → 7 tabs), no Build Lab in the side menu or "Open in Build Lab" on Discover; Side Quests, Tavern and Build Lab achievements, rewards and daily challenges never unlock or list again, while earned ones, equipped titles, saved builds and every level stay | internal/layout:TestTavernAndBuildLabArchived, internal/xp:TestArchivedFeaturesLeaveLevelingUntouched |
| 2026-12-29 | With The Tavern gone, a "1" badge on WoW Forever's Patch Notes turned "Raids & Dungeons" into "Raids" at 738–834 px. Short tab names now depend on the labels alone; indicators are absorbed by tighter spacing | internal/layout:TestBadgeNeverPushesATabOut |
| 2026-12-29 | Fortnite's Patch Notes tab said "9+" over "Nothing here in the last 30 days" (QA v0.95.0-RC1): the badge and the tab's presence counted the developer's channel videos and store news the page leaves out. Both now come from the page's own list (pageStories) | internal/validate:TestTabBadgeMatchesItsPage |
| 2026-12-29 | GTA VI's old Watch entry stayed in the kit's top-videos.json after the job stopped searching it (QA v0.95.0-RC1). The video job and the kit drop games not out on PC from the published file (R27) | cmd/videosnap:TestPublishedFileDropsGamesNotOnPC |
| 2026-12-29 | Build Lab archived (founder): afked.ai/build/ told visitors to open shared builds in Build Lab. It now shows the shared build read-only, says AFKed no longer supports Build Lab and links only back to afked.ai | internal/siteexport:TestBuildPageReadOnlyNoBuildLabCall |
| 2026-12-29 | A "Black Ops 7 Cheats ... Full Setup Guide" video on Call of Duty's Meta tab; Rust cheat videos and a Cronus Zen script on Rust and Rainbow Six Siege Watch (QA v0.95.1-RC1, blocking). No item that promotes cheats, hacks or cheat devices reaches any tab on any game, or the video job's file; comedy and anti-cheat news stay (R29) | internal/intel:TestCheatPromo, internal/validate:TestNoCheatPromotionOnAnyTab, cmd/videosnap:TestPublishedFileDropsCheatVideos |
| 2026-12-30 | A vore fetish mod video first on Minecraft's Mods tab and on its Watch; an NSFW modlist in Skyrim's video data (QA v0.95.1-RC2, blocking). No adult, sexual or fetish item reaches any tab on any game, or the video job's file; harmless shared words stay (R30) | internal/intel:TestAdultContent, internal/validate:TestNoAdultContentOnAnyTab, internal/validate:TestNoAdultVideoInRC2Data |
| 2026-12-30 | Rainbow Six Siege, PUBG and Dead by Daylight Watch showed 6, 7 and 7 videos with 15-16 safe ones from the last 30 days (QA v0.95.1-RC2). A title tidied for display still names its game; a short page fills from the game's own channels (R30) | internal/validate:TestWatchBackfillsToEight, internal/layout:TestEmptyWatchSaysWhy |
| 2026-12-30 | Self-test 59/62 on QA's PC: a Steam News timeout left Skyrim and Terraria (Steam is their only family) with 0 stories and failed their flagship checks (QA v0.95.1-RC3). One retry on a network error; when every family failed upstream the check passes and names the outage | internal/validate:TestFlagshipAllFamiliesDown, internal/validate:TestFlagshipOutage |
| 2026-12-30 | Genshin Impact's Watch: four official cinematics in Newest, four Shorts, "Only 5 current videos", while Zy0x's guide videos sat in the data (QA v0.95.1-RC3). Shorts don't fill a page, a creator's own feed backfills, Newest shows at most two from one channel | internal/validate:TestWatchNotOnlyOfficialCinematics |
| 2026-12-30 | Diablo IV's patch line "You gain 5%[+] Critical Strike Chance" read as a placeholder for 3 builds (QA v0.95.1-RC1 to RC3). Blizzard's scaling markers after a number are dropped; the number stays | internal/sources:TestTidyMarkers |
| 2026-12-30 | No Man's Sky's Watch said "the newest is from Sep 13, 2010" for 3 builds: the followed channel was someone else's (QA v0.95.1-RC1 to RC3). The channel is gone and no date over a year old is named | internal/layout:TestEmptyWatchNoAncientDate |
| 2026-12-30 | Fortnite had no patch notes for 4+ builds (QA v0.95.0-RC1 to v0.95.1-RC3). With no patch from any feed, the newest credited article from an approved outlet (PC Gamer, IGN, Eurogamer, GamesRadar+, Dot Esports) about the live update leads, linked; never a guide, a future patch or another outlet | internal/validate:TestPressPatchFallback |
| 2026-12-30 | v0.95.2: "Email the founder" on the feedback page and "Request a game" in search open the player's email app with the version; never "sent" | internal/feedback:TestMailto, internal/layout:TestFeedbackMailAndRequestGame |
| 2026-12-29 | Build Lab archived (founder): afked.ai/build/ told visitors to open shared builds in Build Lab. It now shows the shared build read-only, says AFKed no longer supports Build Lab and links only back to afked.ai (and the old page's "$ is not defined" error is gone) | internal/siteexport:TestBuildPageReadOnlyNoBuildLabCall |
| 2026-12-30 | Your Journey's overview said 49/124 achievements while its Achievements page said 47 of 124 (RC3 running-app proof): both count the achievements the page lists | internal/layout:TestJourneyAchievementCountsAgree |
| 2026-12-30 | Rainbow Six Siege videos tagged #shorts but linked as watch?v= were listed as regular videos (QA RC3): a #shorts/#short title tag marks a Short for every game | internal/layout:TestShortByTitleTag |
| 2026-12-30 | Quality gate (RC2 run 52878887739): GTA V's Discover said "No GTA V patch notes" while Coming up showed Rockstar's holiday event as running. Without patch notes, the Latest update card shows the developer's running event, whatever its post's age (generalized) | internal/quality:TestRunningEventLeadsWithoutPatchNotes |
| 2026-12-30 | Pinned-capture review: Path of Exile 2's Builds tab named creator picks "How" and "tablet" from chapter titles ("How the build works"). Function words and item/system words are never a build, in any game (generalized) | internal/sources:TestChapterNotABuild |
| 2026-12-30 | QA v0.95.2-RC1: Genshin Impact's Latest update card was empty for five builds while HoYoverse's own "Version 7.3 Now Available" video was cached. Without patch notes, the card shows the developer's own "version is live" video (dated, linked, no changes listed). Generalized | internal/layout:TestLatestUpdateFromDevelopersVersionVideo |
| 2026-12-30 | QA v0.95.2-RC1: Rainbow Six Siege's #shorts videos sat in Newest. The build stripped hashtags before Watch checked them (the RC2 title-tag fix couldn't see the tag): items are marked Short before tidying. Generalized | internal/layout:TestShortTagSurvivesTidying |
| 2026-12-30 | QA v0.95.2-RC1: Discover's games search had no "Request a game" chip when nothing matched | internal/layout:TestDiscoverSearchRequestsAGame |
| 2026-12-30 | RC3 CI (run 52895382249): YouTube answered 503 to most of Minecraft's feeds and the self-test failed the flagship on an outage. Most of a game's feeds down upstream, with none failing any other way, is reported as an outage; a silent zero with feeds up still fails | internal/validate:TestOutageWhenMostFeedsDown |
| 2026-12-30 | RC3 CI: Minecraft.net answered CI's Windows runner with a web page ("XML syntax error on line 1") while its creators were cooling down; the general press's normal zero for Minecraft blocked the outage rule. A page where a feed should be is named as such and counts as upstream; the general press's zero isn't a silent fault | internal/sources:TestWebPageIsNotAFeed, internal/validate:TestOutageOfficialAndCreatorsDown |
| 2026-12-31 | QA v0.95.2-RC3: Fortnite's Latest update stayed empty with Polygon's "Winterfest Officially Goes Live" cached, and the card claimed outlets "posted none". Every editorial registry outlet's live-update, season or event coverage counts; the empty card says only what AFKed read. Generalized | internal/briefing:TestPressFallbackCoversLiveUpdates |
| 2026-12-31 | QA v0.95.2-RC3: Minecraft's and Roblox's own "starts now" / "is here" event videos didn't fill Latest update | internal/layout:TestLatestUpdateFromDevelopersEventVideo |
| 2026-12-31 | QA v0.95.2-RC3: "On Dec. 17, the…" became the highlight "17, the…": abbreviations don't end sentences, and cached fragments are dropped | internal/briefing:TestAbbreviationsDontSplitSentences |
| 2026-12-31 | QA v0.95.2-RC3: Diablo III's event read "Live" before its stated 4 p.m. PST start | internal/briefing:TestEventNotLiveBeforeItsStatedTime |
| 2026-12-31 | QA v0.95.2-RC3: creator picks "Choosing" (WoW Forever) and "Weapon" (Warframe). A pick must be a name by the game's own text. Generalized | internal/briefing:TestChapterPicksAreNames |
| 2026-12-31 | QA v0.95.2-RC3: Siege's Newest put Dec 9 and Dec 5 ahead of yesterday's videos | internal/layout:TestVariedKeepsOrder |
| 2026-12-31 | QA v0.95.2-RC3: Diablo IV's Patch Notes split "Before:" and "Now:" into two bullets and truncated one | internal/sources:TestMergeBeforeNow |
| 2026-12-31 | QA v0.95.2-RC3: four builds of one local game were listed as four games under raw folder names | internal/detect:TestBuildTagsAreNotTheName |
| 2026-12-31 | QA v0.95.2-RC4: Siege's Newest still put 9d, 16d, 22d ahead of yesterday (backfill and favourites went first). Newest is strictly by date. Generalized | internal/layout:TestNewestStrictlyByDate |
| 2026-12-31 | QA v0.95.2-RC4: Siege's Shorts filter shown with nothing in it. A filter shows only with rows | internal/layout:TestShortsFilterHasThePagesShorts |
| 2026-12-31 | QA v0.95.2-RC4: Diablo IV Before/Now lines cut ("weapons → +7-10% Vulnerable…"). Change lines with a value are never capped at 2 lines. Generalized | internal/layout:TestBalanceLinesNeverCut |
| 2026-12-31 | QA v0.95.2-RC4: a source-truncated "Now" line shared a cut clause with "Before" | internal/sources:TestMergeBeforeNowDropsSharedCut |
| 2026-12-31 | QA v0.95.2-RC4: Diablo IV Necromancer "(-50%)" without the effect: mixed changes are not one number | internal/intel:TestMixedChangesAreNotOneNumber |
| 2026-12-31 | QA v0.95.2-RC4: No Man's Sky Watch showed Stage Fright and Duke Nukem from a publisher channel. An official video from a channel not named for the game must name it | internal/briefing:TestPublisherChannelVideosMustBeAboutTheGame |
| 2026-12-31 | QA v0.95.2-RC4: Apex Mobile, Rust Console Edition and BGMI videos. Gate R33.other-edition at 0 | internal/briefing:TestOtherEditionVideos |
| 2026-12-31 | QA v0.95.2-RC4: CS2 and Apex Coming up named by generic post titles, CS2's twice | internal/briefing:TestUpcomingNamedByItsLine |
| 2026-12-31 | QA v0.95.2-RC4: GTA V excerpt ended "from December 30 to…". Prose ends on a full sentence | internal/sources:TestEndCleanly |
| 2026-12-31 | QA v0.95.2-RC4: the referral card at the bottom of every briefing. Once a day, on one game | internal/layout:TestShareCardOncePerDay, internal/app:TestShareEndOneGameADay |
| 2026-12-31 | QA v0.95.2-RC4: Warframe's tab row ran together. Names stay 12 px apart; a badge that doesn't fit becomes a dot. Generalized (Warframe, WoW, WoW Forever, Siege, GTA V) | internal/layout:TestTabLabelsNeverRunTogether |
| 2026-12-31 | QA v0.95.2-RC4: "Update Complete. 100%" stayed after a manual refresh (CS2, CoD, Apex, Dota 2). The 1 s tick re-arms the animation; a wheel glide ends when the loading screen appears | internal/overlay:TestLoadingWatchdogKeepsFramesComing, internal/overlay:TestGlideEndsWhenThePageCannotScroll |
| 2027-01-01 | QA v0.95.2-RC5: Call of Duty showed "Update Complete. 100%", then faded it over the briefing, after a manual refresh. The loading screen ends when its bar reaches 100% (was a 1.1 s hold) and the fade is 200 ms (was 450) | internal/layout:TestLoadingEndsWhenTheBarIsFull |
| 2027-01-01 | QA v0.95.2-RC5: Fortnite's Latest update kept Dec 26 with Destructoid's Dec 31 Winterfest article below it. The newest article about the running season or event wins; guides, sales and tournaments never do (GTA 6's sales article, sweep). Generalized | internal/briefing:TestPressUpdateIsTheNewestAboutTheLiveEvent |
| 2027-01-01 | QA v0.95.2-RC5: Overwatch 2's Dec 22 "Our Happy Holiday Event is live now!" dropped as another game's video (channel "PlayOverwatch"). A channel that spells the game without spaces is its own | internal/briefing:TestPublisherChannelVideosMustBeAboutTheGame |
| 2027-01-01 | QA v0.95.2-RC5: GTA V still ended "December 30 to…" (RC5's own test asked for it). Cut back past dangling words; a lone month ("on Dec") too; "4 p.m" gets its stop | internal/sources:TestEndCleanly |
| 2027-01-01 | QA v0.95.2-RC5: Dota 2 Watch at 7: "The Most Broken Item Combo In Dota History" was another game's. A numbered game's base name is its own when no other catalog game shares it. Generalized (Dota 2, Overwatch 2, Counter-Strike 2) | internal/sources:TestSeriesBaseNamesTheGame |
| 2027-01-01 | QA v0.95.2-RC5: Apex Mobile, Rust Console, BGMI (and Delta Force Mobile, PUBG Mobile) still in the shipped top-videos.json. Dropped from the file by videosnap, on load and before every write | cmd/videosnap:TestPublishedFileDropsOtherEditions |
| 2027-01-01 | QA v0.95.2-RC6: burst captures after a normal refresh showed the logo, "Update Complete." and the 100% bar faded over the briefing (Call of Duty, CS2, Apex). RC6 shortened the hold but still crossfaded from the loading frame. The briefing now fades in on an empty panel | internal/layout:TestBriefingFadesInOnAnEmptyPanel, internal/overlay:TestLoadingCompletionFadesFromAnEmptyPanel |
| 2027-01-01 | QA v0.95.2-RC6: "…Delta Force #deltaforcemobile" left in the shipped file. The edition as a hashtag counts | internal/briefing:TestOtherEditionVideos |
| 2027-01-01 | QA v0.95.2-RC4..RC6: Marvel Rivals "at 02 : 00 : 00 (UTC). ." read "at (UTC). .": the video-timestamp rule ate a time of day. A time after "at" or before a zone stays; loose colons close up; ". ." collapses around a no-break space | internal/briefing:TestTimeOfDayStays, internal/sources:TestEndCleanly |
| 2027-01-01 | QA v0.95.2-RC5/RC6: Diablo IV Patch Notes "Released Nov 24, 2026" vs Discover's Dec 15. A living notes page says "Updated Dec 15, 2026" | internal/layout:TestPatchNotesDateMatchesDiscover |
| 2027-01-01 | QA v0.95.2-RC4..RC6: Warframe pick "Rauta Prime Vitrica Prime". Two named items in one chapter are two picks | internal/briefing:TestTwoItemsInAPickNameAreJoined |
| 2027-01-01 | Founder: does the seasonal theme switch (Christmas → New Year's, New Year's → Frostbite) re-show the loading screen or restart its fade? It doesn't: the theme code never touches loading or fade state. Real-Windows self-test "loading fade" (3 runs plus an RC6 control) | internal/overlay:TestThemeSwitchLeavesLoadingAndFadeAlone, self-test "loading fade" |
| 2027-01-01 | QA v0.95.2-RC7: Rocket League Watch 10 → 9. Seven official Shorts kept Watch at 14 days and hid ten creators' videos from the last 30. Shorts no longer count toward a good page. Generalized (TFT, Marvel Rivals, CoD, Overwatch 2, Fortnite, LoL all gained) | internal/layout:TestShortsDontKeepWatchNarrow |
| 2027-01-01 | QA v0.95.2-RC7: League Watch 11 → 8. Competitive videos ("…HIGHEST ADC winrate", "…Rank 1 in NA") were hidden as vague hooks. Competitive words count as informative; hooks ("Riot made an oopsie.") stay out | internal/layout:TestCompetitiveTitlesAreInformative |
| 2027-01-01 | QA v0.95.2-RC7: Delta Force Latest update on Nov 12's notes while the Dec 30 "New Year Update \| Midnight Fireworks…" sat below. The developer's newer named update wins; anti-cheat, tool and community updates don't | internal/briefing:TestNewerNamedUpdateBeatsOlderNotes |
| 2027-01-01 | QA v0.95.2-RC5..RC7: "Marvel Rivals Version 20261231 Patch Notes". A date used as a version reads as the date | internal/briefing:TestDateVersionReadsAsADate |
| 2027-01-02 | QA v0.95.2-RC8: Call of Duty Watch 15 → 12. Widening to 30 days filled the page, so the top-up of this fortnight's videos (JoeWo's "ORIGINAL M4", two Shorts) never ran. The 14-day and 30-day top-ups each keep their own budget, so widening only adds | internal/layout:TestWideningKeepsTheFortnightsTopUp |
| 2027-01-02 | QA v0.95.2-RC8: widening brought back past matches and an expired offer ("Kickoff Classic \| Day 2 Playoffs", "…for FREE December 18–21."). Past 14 days, time-bound videos are over; dated recaps and mode guides stay | internal/layout:TestTimeBoundVideosEndWithTheirMoment |
| 2027-01-02 | QA v0.95.2-RC8: VALORANT Watch 13 → 12. tarik's Short came from the Watch file as a plain video and was hidden as a vague long video. A Short stays a Short whichever copy is kept | internal/briefing:TestAShortStaysAShortAcrossCopies |
| 2027-01-02 | QA v0.95.2-RC8: Counter-Strike 2's dark gray wordmark on the dark header (about 2.9:1). A logo under 3:1 gets a light plate behind it, the logo unaltered; readable logos (Apex, Dota 2, CoD, Overwatch 2) get none | internal/layout:TestDarkLogosGetALightPlate |
