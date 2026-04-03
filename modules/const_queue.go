package modules

import "fmt"

const (
	AppVersionEnableQueue    = "app_version_enable"        //app版本升级
	BuriedPointQueue         = "buried_point_queue"        //埋点
	MemberImportQueue        = "member_import_queue"       //会员导入
	AdjustBachQueue          = "adjust_batch_queue"        //批量上下分
	GameNodeDispatchQueue    = "game_node_dispatch_queue"  //游戏线路调度
	WithdrawAuditQueue       = "withdraw_audit_queue"      //提现批量审核
	SetAgencySettleInfoQueue = "set_agency_settle_queue"   //设置代理结算信息
	BannerUsersQueue         = "banner_users"              //横幅用户队列
	BonusDepositCheckQueue   = "bonus_deposit_check_queue" //奖金存款检查队列
	GameRecordQueue          = "game_record"               //游戏记录队列
	GameRecordV2Queue        = "game_record_v2"            //游戏记录队列
	MemberLoginLogQueue      = "member_login_log"          //会员登录日志队列
	SetAgencySettleQueue     = "set_agency_settle_queue"   //设置代理结算队列
	TaskCenterQueue          = "task_center"               //任务中心队列
	TaskCenterV2Queue        = "task_center_v2"            //任务中心队列
	TriggerMessageQueue      = "trigger_message_queue"     //触发消息队列
	TurnoverQueue            = "turnover"                  //营业额队列
	TurnoverV2Queue          = "turnover_v2"               //营业额队列
	VipUpgradeQueue          = "vipupgrade"                //VIP升级队列
	VipUpgradeV2Queue        = "vipupgrade_v2"             //VIP升级队列
	GameRankQueue            = "game_rank"                 //游戏排名队列
	RebateQueue              = "rebate"                    //
	TurnoverTaskQueue        = "turnover_task_queue"       // 原 turnover:uid
	JackpotQueue             = "jackpot"                   //jackpot队列
	GameRecordDispatchQueue  = "game_record_dispatch"      //游戏记录调度(拉单)
	KycEventQueue            = "kyc_event_queue"           // kyc队列
	AdjustGameReportQueue    = "adjust_game_report_queue"  // 游戏报表较正
	BetBuyFeatureQueue       = "bet_buy_feature"           //购买免费旋转
)

func GetTopic(prefix, topic string) string {
	return fmt.Sprintf("%v_%v", prefix, topic)
}

func GetConsumerGroup(prefix, topic string) string {
	return fmt.Sprintf("%v_%v_group", prefix, topic)
}
