package pomelo

// Auto-generated from static extraction of hot-update DLLs.
// 303 handler routes + push events. Do not edit manually.

const (
	// connector domain (5 routes)
	R_connector_entry_createRole = "connector.entryHandler.createRole"
	R_connector_entry_deletePlayer = "connector.entryHandler.deletePlayer"
	R_connector_entry_getRole = "connector.entryHandler.getRole"
	R_connector_entry_login = "connector.entryHandler.login"
	R_connector_entry_queryMultiRaid = "connector.entryHandler.queryMultiRaid"

	// guild domain (47 routes)
	R_guild_guildEx_clearJoinRequest = "guild.guildExHandler.clearJoinRequest"
	R_guild_guildEx_getGuildMembers = "guild.guildExHandler.getGuildMembers"
	R_guild_guildEx_getJoinRequestList = "guild.guildExHandler.getJoinRequestList"
	R_guild_guildEx_getMemberBattleRank = "guild.guildExHandler.getMemberBattleRank"
	R_guild_guildEx_getMyBattleRank = "guild.guildExHandler.getMyBattleRank"
	R_guild_guildEx_getMyGuildInfo = "guild.guildExHandler.getMyGuildInfo"
	R_guild_guildEx_getNewGuildBattleInfo = "guild.guildExHandler.getNewGuildBattleInfo"
	R_guild_guildEx_getNewGuildMemberList = "guild.guildExHandler.getNewGuildMemberList"
	R_guild_guildEx_getPersonalGuildInfo = "guild.guildExHandler.getPersonalGuildInfo"
	R_guild_guildEx_getRank = "guild.guildExHandler.getRank"
	R_guild_guildEx_memberBattleRankReward = "guild.guildExHandler.memberBattleRankReward"
	R_guild_guildEx_newbieBattle = "guild.guildExHandler.newbieBattle"
	R_guild_guildEx_receiveBattleGuildReward = "guild.guildExHandler.receiveBattleGuildReward"
	R_guild_guildEx_receiveBattleReward = "guild.guildExHandler.receiveBattleReward"
	R_guild_guildEx_resetNewGuildBattleTeam = "guild.guildExHandler.resetNewGuildBattleTeam"
	R_guild_guildEx_searchGuild = "guild.guildExHandler.searchGuild"
	R_guild_guildEx_searchGuildById = "guild.guildExHandler.searchGuildById"
	R_guild_guild_activeRaidBuff = "guild.guildHandler.activeRaidBuff"
	R_guild_guild_activeRaidItem = "guild.guildHandler.activeRaidItem"
	R_guild_guild_createGuild = "guild.guildHandler.createGuild"
	R_guild_guild_demoteMemberLvl = "guild.guildHandler.demoteMemberLvl"
	R_guild_guild_guildDonateItem = "guild.guildHandler.guildDonateItem"
	R_guild_guild_guildDonateMoney = "guild.guildHandler.guildDonateMoney"
	R_guild_guild_guildSignin = "guild.guildHandler.guildSignin"
	R_guild_guild_kickGuildMember = "guild.guildHandler.kickGuildMember"
	R_guild_guild_kickOwner = "guild.guildHandler.kickOwner"
	R_guild_guild_levelupGuildShop = "guild.guildHandler.levelupGuildShop"
	R_guild_guild_levelupGuildSupply = "guild.guildHandler.levelupGuildSupply"
	R_guild_guild_levelupGuildTask = "guild.guildHandler.levelupGuildTask"
	R_guild_guild_levelupRaidBuff = "guild.guildHandler.levelupRaidBuff"
	R_guild_guild_levelupRaidItem = "guild.guildHandler.levelupRaidItem"
	R_guild_guild_modifyGuildAuthType = "guild.guildHandler.modifyGuildAuthType"
	R_guild_guild_modifyGuildComment = "guild.guildHandler.modifyGuildComment"
	R_guild_guild_modifyGuildName = "guild.guildHandler.modifyGuildName"
	R_guild_guild_promoteMemberLvl = "guild.guildHandler.promoteMemberLvl"
	R_guild_guild_promoteOwner = "guild.guildHandler.promoteOwner"
	R_guild_guild_quitGuild = "guild.guildHandler.quitGuild"
	R_guild_guild_sendJoinRequest = "guild.guildHandler.sendJoinRequest"
	R_guild_guild_transferPoints = "guild.guildHandler.transferPoints"
	R_guild_guild_verifyJoinRequest = "guild.guildHandler.verifyJoinRequest"
	R_guild_guildSupply_sendSupply = "guild.guildSupplyHandler.sendSupply"
	R_guild_guildTask_acceptTask = "guild.guildTaskHandler.acceptTask"
	R_guild_guildTask_cancelTask = "guild.guildTaskHandler.cancelTask"
	R_guild_guildTask_freshTaskPool = "guild.guildTaskHandler.freshTaskPool"
	R_guild_guildTask_getTaskList = "guild.guildTaskHandler.getTaskList"
	R_guild_guildTask_queryTaskPool = "guild.guildTaskHandler.queryTaskPool"
	R_guild_guildTask_recevieTaskReward = "guild.guildTaskHandler.recevieTaskReward"

	// logic domain (174 routes)
	R_logic_ad_getAdList = "logic.adHandler.getAdList"
	R_logic_character_choosePledge = "logic.characterHandler.choosePledge"
	R_logic_character_enhancementCharacter = "logic.characterHandler.enhancementCharacter"
	R_logic_character_enhancementSpCharTalent = "logic.characterHandler.enhancementSpCharTalent"
	R_logic_character_evolutionCharacter = "logic.characterHandler.evolutionCharacter"
	R_logic_character_getCharacterTalent = "logic.characterHandler.getCharacterTalent"
	R_logic_character_getTrustReward = "logic.characterHandler.getTrustReward"
	R_logic_character_increaseTrust = "logic.characterHandler.increaseTrust"
	R_logic_character_lockSlotPledge = "logic.characterHandler.lockSlotPledge"
	R_logic_character_openPledgeSlot = "logic.characterHandler.openPledgeSlot"
	R_logic_character_pledgeCharacter = "logic.characterHandler.pledgeCharacter"
	R_logic_character_randomPledge = "logic.characterHandler.randomPledge"
	R_logic_character_recycleStageItem = "logic.characterHandler.recycleStageItem"
	R_logic_character_savePledge = "logic.characterHandler.savePledge"
	R_logic_character_setCharacterSkin = "logic.characterHandler.setCharacterSkin"
	R_logic_character_setSpCharTalentEnable = "logic.characterHandler.setSpCharTalentEnable"
	R_logic_character_unlockSlotPledge = "logic.characterHandler.unlockSlotPledge"
	R_logic_character_unlockSpCharTalent = "logic.characterHandler.unlockSpCharTalent"
	R_logic_character_upCharacterTalent = "logic.characterHandler.upCharacterTalent"
	R_logic_character_upSpCharPa = "logic.characterHandler.upSpCharPa"
	R_logic_character_upStageCharacter = "logic.characterHandler.upStageCharacter"
	R_logic_core_changeCoreTalent = "logic.coreHandler.changeCoreTalent"
	R_logic_core_decomposeCores = "logic.coreHandler.decomposeCores"
	R_logic_core_enhancementCore = "logic.coreHandler.enhancementCore"
	R_logic_core_enhancementCoreSkill = "logic.coreHandler.enhancementCoreSkill"
	R_logic_core_evolutionCore = "logic.coreHandler.evolutionCore"
	R_logic_core_getCoreMap = "logic.coreHandler.getCoreMap"
	R_logic_core_lockCore = "logic.coreHandler.lockCore"
	R_logic_core_sellCores = "logic.coreHandler.sellCores"
	R_logic_core_ultCore = "logic.coreHandler.ultCore"
	R_logic_core_upCoreBonus = "logic.coreHandler.upCoreBonus"
	R_logic_core_upCoreTalent = "logic.coreHandler.upCoreTalent"
	R_logic_deck_resetDeck = "logic.deckHandler.resetDeck"
	R_logic_deck_uploadBaseDeck = "logic.deckHandler.uploadBaseDeck"
	R_logic_deck_uploadDeck = "logic.deckHandler.uploadDeck"
	R_logic_deck_uploadDeckCharacter = "logic.deckHandler.uploadDeckCharacter"
	R_logic_deck_uploadDeckCore = "logic.deckHandler.uploadDeckCore"
	R_logic_deck_uploadDeckCoreEx = "logic.deckHandler.uploadDeckCoreEx"
	R_logic_deck_uploadDeckLeader = "logic.deckHandler.uploadDeckLeader"
	R_logic_deck_uploadDeckSummon = "logic.deckHandler.uploadDeckSummon"
	R_logic_deck_uploadTalent = "logic.deckHandler.uploadTalent"
	R_logic_dmmPay_dmmReciboPay = "logic.dmmPayHandler.dmmReciboPay"
	R_logic_eventBox_drawEventBoxWithWeight = "logic.eventBoxHandler.drawEventBoxWithWeight"
	R_logic_expedition_getExpeditionList = "logic.expeditionHandler.getExpeditionList"
	R_logic_expedition_getExpeditionReward = "logic.expeditionHandler.getExpeditionReward"
	R_logic_expedition_stopExpedition = "logic.expeditionHandler.stopExpedition"
	R_logic_expedition_upExpedition = "logic.expeditionHandler.upExpedition"
	R_logic_friend_delBlacklist = "logic.friendHandler.delBlacklist"
	R_logic_friend_deleteaMessage = "logic.friendHandler.deleteaMessage"
	R_logic_friend_delFriend = "logic.friendHandler.delFriend"
	R_logic_friend_getBlacklist = "logic.friendHandler.getBlacklist"
	R_logic_friend_getFriendList = "logic.friendHandler.getFriendList"
	R_logic_friend_getFriendRequest = "logic.friendHandler.getFriendRequest"
	R_logic_friend_getOtherPlayerInfo = "logic.friendHandler.getOtherPlayerInfo"
	R_logic_friend_getPlayerCurrentDeck = "logic.friendHandler.getPlayerCurrentDeck"
	R_logic_friend_getPlayerMessage = "logic.friendHandler.getPlayerMessage"
	R_logic_friend_getPlayerSummonSupport = "logic.friendHandler.getPlayerSummonSupport"
	R_logic_friend_getStrangerList = "logic.friendHandler.getStrangerList"
	R_logic_friend_handleFriendRequest = "logic.friendHandler.handleFriendRequest"
	R_logic_friend_sendaMessage = "logic.friendHandler.sendaMessage"
	R_logic_friend_sendBlacklistRequest = "logic.friendHandler.sendBlacklistRequest"
	R_logic_friend_sendFriendRequest = "logic.friendHandler.sendFriendRequest"
	R_logic_friend_setFriendRemark = "logic.friendHandler.setFriendRemark"
	R_logic_gacha_gacha = "logic.gachaHandler.gacha"
	R_logic_gacha_queryGachaRecord = "logic.gachaHandler.queryGachaRecord"
	R_logic_inviteCode_getInviteInfo = "logic.inviteCodeHandler.getInviteInfo"
	R_logic_inviteCode_getInviteReward = "logic.inviteCodeHandler.getInviteReward"
	R_logic_inviteCode_useInviteCode = "logic.inviteCodeHandler.useInviteCode"
	R_logic_logic_enterGame = "logic.logicHandler.enterGame"
	R_logic_manufacture_chipManufactureCommit = "logic.manufactureHandler.chipManufactureCommit"
	R_logic_manufacture_decomposeChips = "logic.manufactureHandler.decomposeChips"
	R_logic_manufacture_manufactureWeapon = "logic.manufactureHandler.manufactureWeapon"
	R_logic_manufacture_recycle = "logic.manufactureHandler.recycle"
	R_logic_manufacture_sellChips = "logic.manufactureHandler.sellChips"
	R_logic_manufacture_startManufactureChip = "logic.manufactureHandler.startManufactureChip"
	R_logic_manufacture_unlockManufactureSlot = "logic.manufactureHandler.unlockManufactureSlot"
	R_logic_player_buyBattlePassPoint = "logic.playerHandler.buyBattlePassPoint"
	R_logic_player_buyItem = "logic.playerHandler.buyItem"
	R_logic_player_buyTicket = "logic.playerHandler.buyTicket"
	R_logic_player_chooseReward = "logic.playerHandler.chooseReward"
	R_logic_player_createOrderSign = "logic.playerHandler.createOrderSign"
	R_logic_player_getBattlePass = "logic.playerHandler.getBattlePass"
	R_logic_player_getGrowPlan = "logic.playerHandler.getGrowPlan"
	R_logic_player_getHistoryGuildRankList = "logic.playerHandler.getHistoryGuildRankList"
	R_logic_player_getKetherTowerRankList = "logic.playerHandler.getKetherTowerRankList"
	R_logic_player_getKetherTowerRankShortList = "logic.playerHandler.getKetherTowerRankShortList"
	R_logic_player_getLastReturnTime = "logic.playerHandler.getLastReturnTime"
	R_logic_player_getLegendRank = "logic.playerHandler.getLegendRank"
	R_logic_player_getLevelBattleInfo = "logic.playerHandler.getLevelBattleInfo"
	R_logic_player_getMonthCardList = "logic.playerHandler.getMonthCardList"
	R_logic_player_getNewbieDailyRank = "logic.playerHandler.getNewbieDailyRank"
	R_logic_player_getNewRelicRankList = "logic.playerHandler.getNewRelicRankList"
	R_logic_player_getPayRecords = "logic.playerHandler.getPayRecords"
	R_logic_player_getPlayerAge = "logic.playerHandler.getPlayerAge"
	R_logic_player_getRecordReward = "logic.playerHandler.getRecordReward"
	R_logic_player_getSelfKetherTowerData = "logic.playerHandler.getSelfKetherTowerData"
	R_logic_player_getSelfNewRelicData = "logic.playerHandler.getSelfNewRelicData"
	R_logic_player_getWorldRaidGlobalPointReward = "logic.playerHandler.getWorldRaidGlobalPointReward"
	R_logic_player_getWorldRaidInfo = "logic.playerHandler.getWorldRaidInfo"
	R_logic_player_getWorldRaidLog = "logic.playerHandler.getWorldRaidLog"
	R_logic_player_getWorldRaidPersonPointReward = "logic.playerHandler.getWorldRaidPersonPointReward"
	R_logic_player_getWorldRaidRankList = "logic.playerHandler.getWorldRaidRankList"
	R_logic_player_getWorldRaidRankReward = "logic.playerHandler.getWorldRaidRankReward"
	R_logic_player_goodComment = "logic.playerHandler.goodComment"
	R_logic_player_modIntroduction = "logic.playerHandler.modIntroduction"
	R_logic_player_modRoleName = "logic.playerHandler.modRoleName"
	R_logic_player_receiveNewbieRankScore = "logic.playerHandler.receiveNewbieRankScore"
	R_logic_player_resetKetherTowerLayer = "logic.playerHandler.resetKetherTowerLayer"
	R_logic_player_saveButtonClick = "logic.playerHandler.saveButtonClick"
	R_logic_player_saveRookieGuide = "logic.playerHandler.saveRookieGuide"
	R_logic_player_sellItems = "logic.playerHandler.sellItems"
	R_logic_player_setFavoriteChars = "logic.playerHandler.setFavoriteChars"
	R_logic_player_setHead = "logic.playerHandler.setHead"
	R_logic_player_setIcon = "logic.playerHandler.setIcon"
	R_logic_player_setPlayerAge = "logic.playerHandler.setPlayerAge"
	R_logic_player_setSex = "logic.playerHandler.setSex"
	R_logic_player_setShowData = "logic.playerHandler.setShowData"
	R_logic_player_setTitle = "logic.playerHandler.setTitle"
	R_logic_player_submitKetherTowerLayer = "logic.playerHandler.submitKetherTowerLayer"
	R_logic_player_takeNewRelciRankReward = "logic.playerHandler.takeNewRelciRankReward"
	R_logic_player_takeNewRelciReward = "logic.playerHandler.takeNewRelciReward"
	R_logic_player_takeoffTitle = "logic.playerHandler.takeoffTitle"
	R_logic_player_updateTradeBookmark = "logic.playerHandler.updateTradeBookmark"
	R_logic_player_upgradeTradeBookmark = "logic.playerHandler.upgradeTradeBookmark"
	R_logic_player_upPlayerTalent = "logic.playerHandler.upPlayerTalent"
	R_logic_player_useItem = "logic.playerHandler.useItem"
	R_logic_profession_setProfessionSkin = "logic.professionHandler.setProfessionSkin"
	R_logic_profession_unlockMaster = "logic.professionHandler.unlockMaster"
	R_logic_profession_unlockProfession = "logic.professionHandler.unlockProfession"
	R_logic_relic_chooseWay = "logic.relicHandler.chooseWay"
	R_logic_relic_enterGroup = "logic.relicHandler.enterGroup"
	R_logic_relic_enterRelic = "logic.relicHandler.enterRelic"
	R_logic_relic_event = "logic.relicHandler.event"
	R_logic_relic_getBuffList = "logic.relicHandler.getBuffList"
	R_logic_relic_getRelic = "logic.relicHandler.getRelic"
	R_logic_relic_getReward = "logic.relicHandler.getReward"
	R_logic_relic_pickBuff = "logic.relicHandler.pickBuff"
	R_logic_relic_weekReward = "logic.relicHandler.weekReward"
	R_logic_remains_getBonus = "logic.remainsHandler.getBonus"
	R_logic_remains_openChest = "logic.remainsHandler.openChest"
	R_logic_remains_queryBonus = "logic.remainsHandler.queryBonus"
	R_logic_remains_queryRamainsAllPostion = "logic.remainsHandler.queryRamainsAllPostion"
	R_logic_remains_queryRamainsPostion = "logic.remainsHandler.queryRamainsPostion"
	R_logic_remains_queryRemainsGroup = "logic.remainsHandler.queryRemainsGroup"
	R_logic_remains_selectParam = "logic.remainsHandler.selectParam"
	R_logic_remains_selectRemainsGroup = "logic.remainsHandler.selectRemainsGroup"
	R_logic_remains_weakenBoss = "logic.remainsHandler.weakenBoss"
	R_logic_sign_doDaySign = "logic.signHandler.doDaySign"
	R_logic_sign_doSign = "logic.signHandler.doSign"
	R_logic_sign_useGiftCode = "logic.signHandler.useGiftCode"
	R_logic_store_buyDailyGoods = "logic.storeHandler.buyDailyGoods"
	R_logic_store_buyWeeklyGoods = "logic.storeHandler.buyWeeklyGoods"
	R_logic_store_drawEventBox = "logic.storeHandler.drawEventBox"
	R_logic_store_exchangeTrade = "logic.storeHandler.exchangeTrade"
	R_logic_store_getDailyStore = "logic.storeHandler.getDailyStore"
	R_logic_store_getTradeList = "logic.storeHandler.getTradeList"
	R_logic_store_getWeeklyStore = "logic.storeHandler.getWeeklyStore"
	R_logic_store_queryEventBoxByEvent = "logic.storeHandler.queryEventBoxByEvent"
	R_logic_store_queryEventBoxRecord = "logic.storeHandler.queryEventBoxRecord"
	R_logic_store_simultaPayByMaterial = "logic.storeHandler.simultaPayByMaterial"
	R_logic_store_transferCash = "logic.storeHandler.transferCash"
	R_logic_summon_decomposeSummons = "logic.summonHandler.decomposeSummons"
	R_logic_summon_evolutionSummon = "logic.summonHandler.evolutionSummon"
	R_logic_summon_getSummonMap = "logic.summonHandler.getSummonMap"
	R_logic_summon_getSummonTalent = "logic.summonHandler.getSummonTalent"
	R_logic_summon_lockSummon = "logic.summonHandler.lockSummon"
	R_logic_summon_sellSummons = "logic.summonHandler.sellSummons"
	R_logic_summon_setSummonSupport = "logic.summonHandler.setSummonSupport"
	R_logic_summon_takeoffSummonSupport = "logic.summonHandler.takeoffSummonSupport"
	R_logic_tower_rank = "logic.towerHandler.rank"
	R_logic_weapon_enhancementWeapon = "logic.weaponHandler.enhancementWeapon"
	R_logic_weapon_evolutionWeapon = "logic.weaponHandler.evolutionWeapon"
	R_logic_weapon_randomSlotsSkill = "logic.weaponHandler.randomSlotsSkill"
	R_logic_weapon_updateSlotsSkill = "logic.weaponHandler.updateSlotsSkill"

	// mail domain (8 routes)
	R_mail_mailEx_deleteMailEx = "mail.mailExHandler.deleteMailEx"
	R_mail_mailEx_getMailExList = "mail.mailExHandler.getMailExList"
	R_mail_mailEx_hasNewMail = "mail.mailExHandler.hasNewMail"
	R_mail_mailEx_readMailEx = "mail.mailExHandler.readMailEx"
	R_mail_mailEx_recvMailExAttach = "mail.mailExHandler.recvMailExAttach"
	R_mail_mail_getMailList = "mail.mailHandler.getMailList"
	R_mail_mail_recvMailAllAttach = "mail.mailHandler.recvMailAllAttach"
	R_mail_mail_recvMailAttach = "mail.mailHandler.recvMailAttach"

	// multiRaid domain (44 routes)
	R_multiRaid_multiRaid_createMultiRaid = "multiRaid.multiRaidHandler.createMultiRaid"
	R_multiRaid_multiRaid_createMultiRaidDirect = "multiRaid.multiRaidHandler.createMultiRaidDirect"
	R_multiRaid_multiRaid_createRoom = "multiRaid.multiRaidHandler.createRoom"
	R_multiRaid_multiRaid_createTeamRaid = "multiRaid.multiRaidHandler.createTeamRaid"
	R_multiRaid_multiRaid_createTeamRoom = "multiRaid.multiRaidHandler.createTeamRoom"
	R_multiRaid_multiRaid_dismissRoom = "multiRaid.multiRaidHandler.dismissRoom"
	R_multiRaid_multiRaid_getCurrentRaidDirect = "multiRaid.multiRaidHandler.getCurrentRaidDirect"
	R_multiRaid_multiRaid_getCurrentRoom = "multiRaid.multiRaidHandler.getCurrentRoom"
	R_multiRaid_multiRaid_getCurrentRoomRaid = "multiRaid.multiRaidHandler.getCurrentRoomRaid"
	R_multiRaid_multiRaid_getCurrentTeam = "multiRaid.multiRaidHandler.getCurrentTeam"
	R_multiRaid_multiRaid_getPlayerRaidList = "multiRaid.multiRaidHandler.getPlayerRaidList"
	R_multiRaid_multiRaid_handoverOwner = "multiRaid.multiRaidHandler.handoverOwner"
	R_multiRaid_multiRaid_joinMultiRaid = "multiRaid.multiRaidHandler.joinMultiRaid"
	R_multiRaid_multiRaid_joinMultiRaidDirect = "multiRaid.multiRaidHandler.joinMultiRaidDirect"
	R_multiRaid_multiRaid_joinRoom = "multiRaid.multiRaidHandler.joinRoom"
	R_multiRaid_multiRaid_joinTeamRaid = "multiRaid.multiRaidHandler.joinTeamRaid"
	R_multiRaid_multiRaid_joinTeamRoom = "multiRaid.multiRaidHandler.joinTeamRoom"
	R_multiRaid_multiRaid_kickPlayer = "multiRaid.multiRaidHandler.kickPlayer"
	R_multiRaid_multiRaid_kickTeamPlayer = "multiRaid.multiRaidHandler.kickTeamPlayer"
	R_multiRaid_multiRaid_leaveRoom = "multiRaid.multiRaidHandler.leaveRoom"
	R_multiRaid_multiRaid_leaveTeamRoom = "multiRaid.multiRaidHandler.leaveTeamRoom"
	R_multiRaid_multiRaid_multiCallSummon = "multiRaid.multiRaidHandler.multiCallSummon"
	R_multiRaid_multiRaid_multiNormalAttack = "multiRaid.multiRaidHandler.multiNormalAttack"
	R_multiRaid_multiRaid_multiRetreat = "multiRaid.multiRaidHandler.multiRetreat"
	R_multiRaid_multiRaid_multiStageInitialAction = "multiRaid.multiRaidHandler.multiStageInitialAction"
	R_multiRaid_multiRaid_multiUseBurst = "multiRaid.multiRaidHandler.multiUseBurst"
	R_multiRaid_multiRaid_multiUseLBSkill = "multiRaid.multiRaidHandler.multiUseLBSkill"
	R_multiRaid_multiRaid_multiUseRaidItem = "multiRaid.multiRaidHandler.multiUseRaidItem"
	R_multiRaid_multiRaid_multiUseSkill = "multiRaid.multiRaidHandler.multiUseSkill"
	R_multiRaid_multiRaid_queryRoom = "multiRaid.multiRaidHandler.queryRoom"
	R_multiRaid_multiRaid_queryTeamRooms = "multiRaid.multiRaidHandler.queryTeamRooms"
	R_multiRaid_multiRaid_roomSetting = "multiRaid.multiRaidHandler.roomSetting"
	R_multiRaid_multiRaid_searchRoomGlobal = "multiRaid.multiRaidHandler.searchRoomGlobal"
	R_multiRaid_multiRaid_sendRaidEmoji = "multiRaid.multiRaidHandler.sendRaidEmoji"
	R_multiRaid_multiRaid_sendRoomEmoji = "multiRaid.multiRaidHandler.sendRoomEmoji"
	R_multiRaid_multiRaid_sendTeamEmoji = "multiRaid.multiRaidHandler.sendTeamEmoji"
	R_multiRaid_multiRaid_setReady = "multiRaid.multiRaidHandler.setReady"
	R_multiRaid_multiRaid_setStatus = "multiRaid.multiRaidHandler.setStatus"
	R_multiRaid_multiRaid_setTeamMemberPos = "multiRaid.multiRaidHandler.setTeamMemberPos"
	R_multiRaid_multiRaid_setTeamReady = "multiRaid.multiRaidHandler.setTeamReady"
	R_multiRaid_multiRaid_setTeamRoomReady = "multiRaid.multiRaidHandler.setTeamRoomReady"
	R_multiRaid_multiRaid_shareRoom = "multiRaid.multiRaidHandler.shareRoom"
	R_multiRaid_multiRaid_shareTeam = "multiRaid.multiRaidHandler.shareTeam"
	R_multiRaid_multiRaid_transferOwner = "multiRaid.multiRaidHandler.transferOwner"

	// raid domain (22 routes)
	R_raid_guildRaid_createGuildRaid = "raid.guildRaidHandler.createGuildRaid"
	R_raid_guildRaid_createNewbieRaid = "raid.guildRaidHandler.createNewbieRaid"
	R_raid_raid_callSummon = "raid.raidHandler.callSummon"
	R_raid_raid_createRaid = "raid.raidHandler.createRaid"
	R_raid_raid_directReward = "raid.raidHandler.directReward"
	R_raid_raid_getCurrentSingleRaid = "raid.raidHandler.getCurrentSingleRaid"
	R_raid_raid_normalAttack = "raid.raidHandler.normalAttack"
	R_raid_raid_quickBattle = "raid.raidHandler.quickBattle"
	R_raid_raid_retreat = "raid.raidHandler.retreat"
	R_raid_raid_stageInitialAction = "raid.raidHandler.stageInitialAction"
	R_raid_raid_useBurst = "raid.raidHandler.useBurst"
	R_raid_raid_useLBSkill = "raid.raidHandler.useLBSkill"
	R_raid_raid_useRaidItem = "raid.raidHandler.useRaidItem"
	R_raid_raid_useSkill = "raid.raidHandler.useSkill"
	R_raid_raidSupport_getRaidSupportList = "raid.raidSupportHandler.getRaidSupportList"
	R_raid_relicRaid_createRelicRaid = "raid.relicRaidHandler.createRelicRaid"
	R_raid_remainsRaid_createRemainsRaid = "raid.remainsRaidHandler.createRemainsRaid"
	R_raid_towerRaid_createKetherTowerRaid = "raid.towerRaidHandler.createKetherTowerRaid"
	R_raid_towerRaid_createSixTowerRaid = "raid.towerRaidHandler.createSixTowerRaid"
	R_raid_towerRaid_createTowerRaid = "raid.towerRaidHandler.createTowerRaid"
	R_raid_towerRaid_createWorldRaid = "raid.towerRaidHandler.createWorldRaid"
	R_raid_towerRaid_reliveTower = "raid.towerRaidHandler.reliveTower"

	// task domain (3 routes)
	R_task_task_fixLoginCond = "task.taskHandler.fixLoginCond"
	R_task_task_takeTaskAward = "task.taskHandler.takeTaskAward"
	R_task_task_takeTaskAwards = "task.taskHandler.takeTaskAwards"

)

// AllRoutes is the complete list of known Pomelo routes.
var AllRoutes = []string{
	"connector.entryHandler.createRole",
	"connector.entryHandler.deletePlayer",
	"connector.entryHandler.getRole",
	"connector.entryHandler.login",
	"connector.entryHandler.queryMultiRaid",
	"guild.guildExHandler.clearJoinRequest",
	"guild.guildExHandler.getGuildMembers",
	"guild.guildExHandler.getJoinRequestList",
	"guild.guildExHandler.getMemberBattleRank",
	"guild.guildExHandler.getMyBattleRank",
	"guild.guildExHandler.getMyGuildInfo",
	"guild.guildExHandler.getNewGuildBattleInfo",
	"guild.guildExHandler.getNewGuildMemberList",
	"guild.guildExHandler.getPersonalGuildInfo",
	"guild.guildExHandler.getRank",
	"guild.guildExHandler.memberBattleRankReward",
	"guild.guildExHandler.newbieBattle",
	"guild.guildExHandler.receiveBattleGuildReward",
	"guild.guildExHandler.receiveBattleReward",
	"guild.guildExHandler.resetNewGuildBattleTeam",
	"guild.guildExHandler.searchGuild",
	"guild.guildExHandler.searchGuildById",
	"guild.guildHandler.activeRaidBuff",
	"guild.guildHandler.activeRaidItem",
	"guild.guildHandler.createGuild",
	"guild.guildHandler.demoteMemberLvl",
	"guild.guildHandler.guildDonateItem",
	"guild.guildHandler.guildDonateMoney",
	"guild.guildHandler.guildSignin",
	"guild.guildHandler.kickGuildMember",
	"guild.guildHandler.kickOwner",
	"guild.guildHandler.levelupGuildShop",
	"guild.guildHandler.levelupGuildSupply",
	"guild.guildHandler.levelupGuildTask",
	"guild.guildHandler.levelupRaidBuff",
	"guild.guildHandler.levelupRaidItem",
	"guild.guildHandler.modifyGuildAuthType",
	"guild.guildHandler.modifyGuildComment",
	"guild.guildHandler.modifyGuildName",
	"guild.guildHandler.promoteMemberLvl",
	"guild.guildHandler.promoteOwner",
	"guild.guildHandler.quitGuild",
	"guild.guildHandler.sendJoinRequest",
	"guild.guildHandler.transferPoints",
	"guild.guildHandler.verifyJoinRequest",
	"guild.guildSupplyHandler.sendSupply",
	"guild.guildTaskHandler.acceptTask",
	"guild.guildTaskHandler.cancelTask",
	"guild.guildTaskHandler.freshTaskPool",
	"guild.guildTaskHandler.getTaskList",
	"guild.guildTaskHandler.queryTaskPool",
	"guild.guildTaskHandler.recevieTaskReward",
	"logic.adHandler.getAdList",
	"logic.characterHandler.choosePledge",
	"logic.characterHandler.enhancementCharacter",
	"logic.characterHandler.enhancementSpCharTalent",
	"logic.characterHandler.evolutionCharacter",
	"logic.characterHandler.getCharacterTalent",
	"logic.characterHandler.getTrustReward",
	"logic.characterHandler.increaseTrust",
	"logic.characterHandler.lockSlotPledge",
	"logic.characterHandler.openPledgeSlot",
	"logic.characterHandler.pledgeCharacter",
	"logic.characterHandler.randomPledge",
	"logic.characterHandler.recycleStageItem",
	"logic.characterHandler.savePledge",
	"logic.characterHandler.setCharacterSkin",
	"logic.characterHandler.setSpCharTalentEnable",
	"logic.characterHandler.unlockSlotPledge",
	"logic.characterHandler.unlockSpCharTalent",
	"logic.characterHandler.upCharacterTalent",
	"logic.characterHandler.upSpCharPa",
	"logic.characterHandler.upStageCharacter",
	"logic.coreHandler.changeCoreTalent",
	"logic.coreHandler.decomposeCores",
	"logic.coreHandler.enhancementCore",
	"logic.coreHandler.enhancementCoreSkill",
	"logic.coreHandler.evolutionCore",
	"logic.coreHandler.getCoreMap",
	"logic.coreHandler.lockCore",
	"logic.coreHandler.sellCores",
	"logic.coreHandler.ultCore",
	"logic.coreHandler.upCoreBonus",
	"logic.coreHandler.upCoreTalent",
	"logic.deckHandler.resetDeck",
	"logic.deckHandler.uploadBaseDeck",
	"logic.deckHandler.uploadDeck",
	"logic.deckHandler.uploadDeckCharacter",
	"logic.deckHandler.uploadDeckCore",
	"logic.deckHandler.uploadDeckCoreEx",
	"logic.deckHandler.uploadDeckLeader",
	"logic.deckHandler.uploadDeckSummon",
	"logic.deckHandler.uploadTalent",
	"logic.dmmPayHandler.dmmReciboPay",
	"logic.eventBoxHandler.drawEventBoxWithWeight",
	"logic.expeditionHandler.getExpeditionList",
	"logic.expeditionHandler.getExpeditionReward",
	"logic.expeditionHandler.stopExpedition",
	"logic.expeditionHandler.upExpedition",
	"logic.friendHandler.delBlacklist",
	"logic.friendHandler.deleteaMessage",
	"logic.friendHandler.delFriend",
	"logic.friendHandler.getBlacklist",
	"logic.friendHandler.getFriendList",
	"logic.friendHandler.getFriendRequest",
	"logic.friendHandler.getOtherPlayerInfo",
	"logic.friendHandler.getPlayerCurrentDeck",
	"logic.friendHandler.getPlayerMessage",
	"logic.friendHandler.getPlayerSummonSupport",
	"logic.friendHandler.getStrangerList",
	"logic.friendHandler.handleFriendRequest",
	"logic.friendHandler.sendaMessage",
	"logic.friendHandler.sendBlacklistRequest",
	"logic.friendHandler.sendFriendRequest",
	"logic.friendHandler.setFriendRemark",
	"logic.gachaHandler.gacha",
	"logic.gachaHandler.queryGachaRecord",
	"logic.inviteCodeHandler.getInviteInfo",
	"logic.inviteCodeHandler.getInviteReward",
	"logic.inviteCodeHandler.useInviteCode",
	"logic.logicHandler.enterGame",
	"logic.manufactureHandler.chipManufactureCommit",
	"logic.manufactureHandler.decomposeChips",
	"logic.manufactureHandler.manufactureWeapon",
	"logic.manufactureHandler.recycle",
	"logic.manufactureHandler.sellChips",
	"logic.manufactureHandler.startManufactureChip",
	"logic.manufactureHandler.unlockManufactureSlot",
	"logic.playerHandler.buyBattlePassPoint",
	"logic.playerHandler.buyItem",
	"logic.playerHandler.buyTicket",
	"logic.playerHandler.chooseReward",
	"logic.playerHandler.createOrderSign",
	"logic.playerHandler.getBattlePass",
	"logic.playerHandler.getGrowPlan",
	"logic.playerHandler.getHistoryGuildRankList",
	"logic.playerHandler.getKetherTowerRankList",
	"logic.playerHandler.getKetherTowerRankShortList",
	"logic.playerHandler.getLastReturnTime",
	"logic.playerHandler.getLegendRank",
	"logic.playerHandler.getLevelBattleInfo",
	"logic.playerHandler.getMonthCardList",
	"logic.playerHandler.getNewbieDailyRank",
	"logic.playerHandler.getNewRelicRankList",
	"logic.playerHandler.getPayRecords",
	"logic.playerHandler.getPlayerAge",
	"logic.playerHandler.getRecordReward",
	"logic.playerHandler.getSelfKetherTowerData",
	"logic.playerHandler.getSelfNewRelicData",
	"logic.playerHandler.getWorldRaidGlobalPointReward",
	"logic.playerHandler.getWorldRaidInfo",
	"logic.playerHandler.getWorldRaidLog",
	"logic.playerHandler.getWorldRaidPersonPointReward",
	"logic.playerHandler.getWorldRaidRankList",
	"logic.playerHandler.getWorldRaidRankReward",
	"logic.playerHandler.goodComment",
	"logic.playerHandler.modIntroduction",
	"logic.playerHandler.modRoleName",
	"logic.playerHandler.receiveNewbieRankScore",
	"logic.playerHandler.resetKetherTowerLayer",
	"logic.playerHandler.saveButtonClick",
	"logic.playerHandler.saveRookieGuide",
	"logic.playerHandler.sellItems",
	"logic.playerHandler.setFavoriteChars",
	"logic.playerHandler.setHead",
	"logic.playerHandler.setIcon",
	"logic.playerHandler.setPlayerAge",
	"logic.playerHandler.setSex",
	"logic.playerHandler.setShowData",
	"logic.playerHandler.setTitle",
	"logic.playerHandler.submitKetherTowerLayer",
	"logic.playerHandler.takeNewRelciRankReward",
	"logic.playerHandler.takeNewRelciReward",
	"logic.playerHandler.takeoffTitle",
	"logic.playerHandler.updateTradeBookmark",
	"logic.playerHandler.upgradeTradeBookmark",
	"logic.playerHandler.upPlayerTalent",
	"logic.playerHandler.useItem",
	"logic.professionHandler.setProfessionSkin",
	"logic.professionHandler.unlockMaster",
	"logic.professionHandler.unlockProfession",
	"logic.relicHandler.chooseWay",
	"logic.relicHandler.enterGroup",
	"logic.relicHandler.enterRelic",
	"logic.relicHandler.event",
	"logic.relicHandler.getBuffList",
	"logic.relicHandler.getRelic",
	"logic.relicHandler.getReward",
	"logic.relicHandler.pickBuff",
	"logic.relicHandler.weekReward",
	"logic.remainsHandler.getBonus",
	"logic.remainsHandler.openChest",
	"logic.remainsHandler.queryBonus",
	"logic.remainsHandler.queryRamainsAllPostion",
	"logic.remainsHandler.queryRamainsPostion",
	"logic.remainsHandler.queryRemainsGroup",
	"logic.remainsHandler.selectParam",
	"logic.remainsHandler.selectRemainsGroup",
	"logic.remainsHandler.weakenBoss",
	"logic.signHandler.doDaySign",
	"logic.signHandler.doSign",
	"logic.signHandler.useGiftCode",
	"logic.storeHandler.buyDailyGoods",
	"logic.storeHandler.buyWeeklyGoods",
	"logic.storeHandler.drawEventBox",
	"logic.storeHandler.exchangeTrade",
	"logic.storeHandler.getDailyStore",
	"logic.storeHandler.getTradeList",
	"logic.storeHandler.getWeeklyStore",
	"logic.storeHandler.queryEventBoxByEvent",
	"logic.storeHandler.queryEventBoxRecord",
	"logic.storeHandler.simultaPayByMaterial",
	"logic.storeHandler.transferCash",
	"logic.summonHandler.decomposeSummons",
	"logic.summonHandler.evolutionSummon",
	"logic.summonHandler.getSummonMap",
	"logic.summonHandler.getSummonTalent",
	"logic.summonHandler.lockSummon",
	"logic.summonHandler.sellSummons",
	"logic.summonHandler.setSummonSupport",
	"logic.summonHandler.takeoffSummonSupport",
	"logic.towerHandler.rank",
	"logic.weaponHandler.enhancementWeapon",
	"logic.weaponHandler.evolutionWeapon",
	"logic.weaponHandler.randomSlotsSkill",
	"logic.weaponHandler.updateSlotsSkill",
	"mail.mailExHandler.deleteMailEx",
	"mail.mailExHandler.getMailExList",
	"mail.mailExHandler.hasNewMail",
	"mail.mailExHandler.readMailEx",
	"mail.mailExHandler.recvMailExAttach",
	"mail.mailHandler.getMailList",
	"mail.mailHandler.recvMailAllAttach",
	"mail.mailHandler.recvMailAttach",
	"multiRaid.multiRaidHandler.createMultiRaid",
	"multiRaid.multiRaidHandler.createMultiRaidDirect",
	"multiRaid.multiRaidHandler.createRoom",
	"multiRaid.multiRaidHandler.createTeamRaid",
	"multiRaid.multiRaidHandler.createTeamRoom",
	"multiRaid.multiRaidHandler.dismissRoom",
	"multiRaid.multiRaidHandler.getCurrentRaidDirect",
	"multiRaid.multiRaidHandler.getCurrentRoom",
	"multiRaid.multiRaidHandler.getCurrentRoomRaid",
	"multiRaid.multiRaidHandler.getCurrentTeam",
	"multiRaid.multiRaidHandler.getPlayerRaidList",
	"multiRaid.multiRaidHandler.handoverOwner",
	"multiRaid.multiRaidHandler.joinMultiRaid",
	"multiRaid.multiRaidHandler.joinMultiRaidDirect",
	"multiRaid.multiRaidHandler.joinRoom",
	"multiRaid.multiRaidHandler.joinTeamRaid",
	"multiRaid.multiRaidHandler.joinTeamRoom",
	"multiRaid.multiRaidHandler.kickPlayer",
	"multiRaid.multiRaidHandler.kickTeamPlayer",
	"multiRaid.multiRaidHandler.leaveRoom",
	"multiRaid.multiRaidHandler.leaveTeamRoom",
	"multiRaid.multiRaidHandler.multiCallSummon",
	"multiRaid.multiRaidHandler.multiNormalAttack",
	"multiRaid.multiRaidHandler.multiRetreat",
	"multiRaid.multiRaidHandler.multiStageInitialAction",
	"multiRaid.multiRaidHandler.multiUseBurst",
	"multiRaid.multiRaidHandler.multiUseLBSkill",
	"multiRaid.multiRaidHandler.multiUseRaidItem",
	"multiRaid.multiRaidHandler.multiUseSkill",
	"multiRaid.multiRaidHandler.queryRoom",
	"multiRaid.multiRaidHandler.queryTeamRooms",
	"multiRaid.multiRaidHandler.roomSetting",
	"multiRaid.multiRaidHandler.searchRoomGlobal",
	"multiRaid.multiRaidHandler.sendRaidEmoji",
	"multiRaid.multiRaidHandler.sendRoomEmoji",
	"multiRaid.multiRaidHandler.sendTeamEmoji",
	"multiRaid.multiRaidHandler.setReady",
	"multiRaid.multiRaidHandler.setStatus",
	"multiRaid.multiRaidHandler.setTeamMemberPos",
	"multiRaid.multiRaidHandler.setTeamReady",
	"multiRaid.multiRaidHandler.setTeamRoomReady",
	"multiRaid.multiRaidHandler.shareRoom",
	"multiRaid.multiRaidHandler.shareTeam",
	"multiRaid.multiRaidHandler.transferOwner",
	"raid.guildRaidHandler.createGuildRaid",
	"raid.guildRaidHandler.createNewbieRaid",
	"raid.raidHandler.callSummon",
	"raid.raidHandler.createRaid",
	"raid.raidHandler.directReward",
	"raid.raidHandler.getCurrentSingleRaid",
	"raid.raidHandler.normalAttack",
	"raid.raidHandler.quickBattle",
	"raid.raidHandler.retreat",
	"raid.raidHandler.stageInitialAction",
	"raid.raidHandler.useBurst",
	"raid.raidHandler.useLBSkill",
	"raid.raidHandler.useRaidItem",
	"raid.raidHandler.useSkill",
	"raid.raidSupportHandler.getRaidSupportList",
	"raid.relicRaidHandler.createRelicRaid",
	"raid.remainsRaidHandler.createRemainsRaid",
	"raid.towerRaidHandler.createKetherTowerRaid",
	"raid.towerRaidHandler.createSixTowerRaid",
	"raid.towerRaidHandler.createTowerRaid",
	"raid.towerRaidHandler.createWorldRaid",
	"raid.towerRaidHandler.reliveTower",
	"task.taskHandler.fixLoginCond",
	"task.taskHandler.takeTaskAward",
	"task.taskHandler.takeTaskAwards",
}

// PushEvents is the list of known server-push event names (no Handler suffix).
var PushEvents = []string{
	"delegatingType",
	"notifyDeleteFriend",
	"notifyNewFriend",
	"notifyNewFriendRequest",
	"notifyNewMail",
	"notifyNewPlayerMessage",
	"notifyPayReward",
	"notifyRoomId",
	"notifyServerTime",
	"notifyU8Reward",
	"notifyUrl",
	"raidResult",
	"updateAp",
	"updateBattle",
	"updateBossCondition",
	"updateBossHp",
	"updateBossSpecialState",
	"updateBp",
	"updateCash",
	"updateCraftRecord",
	"updateDailyCnt",
	"updateDailyCntRecord",
	"updateDaySign",
	"updateExRewardRecord",
	"updateGem",
	"updateGold",
	"updateItem",
	"updateJob",
	"updateLegendRank",
	"updatePlayerLevel",
	"updateREp",
	"updateTp",
	"updateUserCondition",
	"updateUserContribution",
	"updateZones",
}
