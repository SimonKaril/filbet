package modules

const (
	CacheGameHistory                     = "%v:game-history:%s" // 玩家最近10个游戏ID key := fmt.Sprintf("%v:game-history:%s", Prefix, uid)
	CacheIndexGameRecentBigWin           = "index_game_recent_big_win"
	CacheIndexGameComplianceRecentBigWin = "index_game_compliance_recent_big_win"
)
