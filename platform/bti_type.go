package platform

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"game/utils"
	"sort"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	BTIErrorCodeSuccess = 0

	// all commands
	BTIErrorCodeGeneralError = -1
	BTIErrorCodeWrongRequest = -10

	// ValidateToken
	BTIErrorCodeCustomerNotFound = -2
	BTIErrorCodeTokenNotValid    = -3
	BTIErrorCodeRestricted       = -6

	// Reserve
	BTIErrorCodeInsufficientFunds = -4
	BTIErrorCodeNoExistingSession = -23

	// DebitReserve / CommitReserve
	BTIErrorCodeReserveNotFound          = -20
	BTIErrorCodeTotalReserveAmountExceed = -21
	BTIErrorCodeReserveClosed            = -22

	// Backward compatible aliases used by current code paths.
	BTIErrorCodeInvalidToken        = BTIErrorCodeCustomerNotFound
	BTIErrorCodeInvalidParameters   = BTIErrorCodeWrongRequest
	BTIErrorCodeInsufficientBalance = BTIErrorCodeInsufficientFunds
	BTIErrorCodeInternal            = BTIErrorCodeGeneralError
)

// BTIRefreshBalanceResp JS端调用刷新余额的响应
type BTIRefreshBalanceResp struct {
	Status  string `json:"status"`
	Balance string `json:"balance"`
}

func (r BTIRefreshBalanceResp) ToJSON() []byte {
	data, _ := json.Marshal(r)
	return data
}

type BTIResponse struct {
	ErrorCode int
	ErrorMsg  string
	Balance   decimal.Decimal
	Currency  string
	TrxID     string
	Extra     map[string]string
}

type BTIReserveReq struct {
	CustID     string `json:"cust_id"`
	CustomerID string `json:"customer_id"`
	ReserveID  string `json:"reserve_id"`
	Amount     string `json:"amount"`
}

// BTIReserveQueryReq 对应 Reserve URL 参数。
type BTIReserveQueryReq struct {
	CustID     string `json:"cust_id"`
	CustomerID string `json:"customer_id"`
	AgentID    string `json:"agent_id"`
	ReserveID  string `json:"reserve_id"`
	Amount     string `json:"amount"`
}

// BTIReserveXMLReq Reserve XML：<Bets> + <Bet> + <Lines>（仅当前 BTI 新结构）。
type BTIReserveXMLReq struct {
	XMLName       xml.Name           `xml:"Bets" json:"-"`
	CustID        string             `xml:"cust_id,attr" json:"cust_id"`
	PlayerLevelID string             `xml:"player_level_id,attr" json:"player_level_id"`
	ReserveID     string             `xml:"reserve_id,attr" json:"reserve_id"`
	Amount        string             `xml:"amount,attr" json:"amount"`
	CurrencyCode  string             `xml:"currency_code,attr" json:"currency_code"`
	Platform      string             `xml:"platform,attr" json:"platform"`
	BonusAmount   string             `xml:"bonus_amount,attr" json:"bonus_amount"`
	RealAmount    string             `xml:"real_amount,attr" json:"real_amount"`
	IPAddress     string             `xml:"ip_address,attr" json:"ip_address"`
	Country       string             `xml:"country,attr" json:"country"`
	Bets          []BTIReserveXMLBet `xml:"Bet" json:"bets"`
}

// BTIReserveXMLBet Reserve XML 单个 <Bet>。
// 当 Bet 含嵌套 <Lines> 时，赛事明细在 Lines；否则 line 级别属性直接在 Bet 上。
type BTIReserveXMLBet struct {
	BetID               string             `xml:"BetID,attr" json:"bet_id"`
	BetTypeID           string             `xml:"BetTypeID,attr" json:"bet_type_id"`
	BetTypeName         string             `xml:"BetTypeName,attr" json:"bet_type_name"`
	Stake               string             `xml:"Stake,attr" json:"stake"`
	OrgStake            string             `xml:"OrgStake,attr" json:"org_stake"`
	Gain                string             `xml:"Gain,attr" json:"gain"`
	DBOdds              string             `xml:"DBOdds,attr" json:"db_odds"`
	PromotionID         string             `xml:"PromotionID,attr" json:"promotion_id"`
	StakeTax            string             `xml:"StakeTax,attr" json:"stake_tax"`
	TaxPecentage        string             `xml:"TaxPecentage,attr" json:"tax_pecentage"`
	IsLive              string             `xml:"IsLive,attr" json:"is_live"`
	NumberOfBets        string             `xml:"NumberOfBets,attr" json:"number_of_bets"`
	Status              string             `xml:"Status,attr" json:"status"`
	IsFreeBet           string             `xml:"IsFreeBet,attr" json:"is_free_bet"`
	BonusID             string             `xml:"BonusID,attr" json:"bonus_id"`
	FreebetAmount       string             `xml:"FreebetAmount,attr" json:"freebet_amount"`
	RealAmount          string             `xml:"RealAmount,attr" json:"real_amount"`
	BonusAmount         string             `xml:"BonusAmount,attr" json:"bonus_amount"`
	MaxPayout           string             `xml:"MaxPayout,attr" json:"max_payout"`
	CreationDate        string             `xml:"CreationDate,attr" json:"creation_date"`
	PurchaseBetID       string             `xml:"PurchaseBetID,attr" json:"purchase_bet_id"`
	CommomStatusID      string             `xml:"CommomStatusID,attr" json:"commom_status_id"`
	Odds                string             `xml:"Odds,attr" json:"odds"`
	OddsDec             string             `xml:"OddsDec,attr" json:"odds_dec"`
	ComboBetNumersLines string             `xml:"ComboBetNumersLines,attr" json:"combo_bet_numers_lines"`
	ReferenceID         string             `xml:"ReferenceID,attr" json:"reference_id"`
	ReserveAmountType   string             `xml:"ReserveAmountType,attr" json:"reserve_amount_type"`
	ReserveAmountTypeID string             `xml:"ReserveAmountTypeID,attr" json:"reserve_amount_type_id"`

	LineID             string `xml:"LineID,attr" json:"line_id"`
	LiveScore1         string `xml:"LiveScore1,attr" json:"live_score1"`
	LiveScore2         string `xml:"LiveScore2,attr" json:"live_score2"`
	EventState         string `xml:"EventState,attr" json:"event_state"`
	LineTypeID         string `xml:"LineTypeID,attr" json:"line_type_id"`
	LineTypeName       string `xml:"LineTypeName,attr" json:"line_type_name"`
	RowTypeID          string `xml:"RowTypeID,attr" json:"row_type_id"`
	BranchID           string `xml:"BranchID,attr" json:"branch_id"`
	BranchName         string `xml:"BranchName,attr" json:"branch_name"`
	BranchId           string `xml:"BranchId,attr" json:"branch_id_alt"`
	LeagueID           string `xml:"LeagueID,attr" json:"league_id"`
	MasterLeagueID     string `xml:"MasterLeagueID,attr" json:"master_league_id"`
	LeagueName         string `xml:"LeagueName,attr" json:"league_name"`
	EventName          string `xml:"EventName,attr" json:"event_name"`
	YourBet            string `xml:"YourBet,attr" json:"your_bet"`
	HomeTeam           string `xml:"HomeTeam,attr" json:"home_team"`
	AwayTeam           string `xml:"AwayTeam,attr" json:"away_team"`
	TransEventName     string `xml:"TransEventName,attr" json:"trans_event_name"`
	TransEventTypeName string `xml:"TransEventTypeName,attr" json:"trans_event_type_name"`
	TransLeagueName    string `xml:"TransLeagueName,attr" json:"trans_league_name"`
	TransYourBet       string `xml:"TransYourBet,attr" json:"trans_your_bet"`
	TransHomeTeam      string `xml:"TransHomeTeam,attr" json:"trans_home_team"`
	TransAwayTeam      string `xml:"TransAwayTeam,attr" json:"trans_away_team"`
	TransBranchName    string `xml:"TransBranchName,attr" json:"trans_branch_name"`
	EventTypeID        string `xml:"EventTypeID,attr" json:"event_type_id"`
	EventTypeName      string `xml:"EventTypeName,attr" json:"event_type_name"`
	EventDate          string `xml:"EventDate,attr" json:"event_date"`
	MasterEventID      string `xml:"MasterEventID,attr" json:"master_event_id"`
	EventID            string `xml:"EventID,attr" json:"event_id"`
	NewMasterEventID   string `xml:"NewMasterEventID,attr" json:"new_master_event_id"`
	NewEventID         string `xml:"NewEventID,attr" json:"new_event_id"`
	NewLeagueID        string `xml:"NewLeagueID,attr" json:"new_league_id"`
	NewLineID          string `xml:"NewLineID,attr" json:"new_line_id"`
	TeamMappingID      string `xml:"TeamMappingID,attr" json:"team_mapping_id"`
	Score              string `xml:"Score,attr" json:"score"`
	Points             string `xml:"Points,attr" json:"points"`
	EachWaySetting     string `xml:"EachWaySetting,attr" json:"each_way_setting"`
	ContributionAmount string `xml:"ContributionAmount,attr" json:"contribution_amount"`
	ContributionType   string `xml:"ContributionType,attr" json:"contribution_type"`

	Lines []BTIReserveXMLLine `xml:"Lines" json:"lines"`
}

// BTIReserveXMLLine Reserve XML 中 <Bet> 下的 <Lines> 子单/选项行。
type BTIReserveXMLLine struct {
	LineID             string `xml:"LineID,attr" json:"line_id"`
	Stake              string `xml:"Stake,attr" json:"stake"`
	OddsDec            string `xml:"OddsDec,attr" json:"odds_dec"`
	Gain               string `xml:"Gain,attr" json:"gain"`
	LiveScore1         string `xml:"LiveScore1,attr" json:"live_score1"`
	LiveScore2         string `xml:"LiveScore2,attr" json:"live_score2"`
	HomeTeam           string `xml:"HomeTeam,attr" json:"home_team"`
	AwayTeam           string `xml:"AwayTeam,attr" json:"away_team"`
	TransEventName     string `xml:"TransEventName,attr" json:"trans_event_name"`
	TransEventTypeName string `xml:"TransEventTypeName,attr" json:"trans_event_type_name"`
	TransLeagueName    string `xml:"TransLeagueName,attr" json:"trans_league_name"`
	TransYourBet       string `xml:"TransYourBet,attr" json:"trans_your_bet"`
	TransHomeTeam      string `xml:"TransHomeTeam,attr" json:"trans_home_team"`
	TransAwayTeam      string `xml:"TransAwayTeam,attr" json:"trans_away_team"`
	TransBranchName    string `xml:"TransBranchName,attr" json:"trans_branch_name"`
	Status             string `xml:"Status,attr" json:"status"`
	EventState         string `xml:"EventState,attr" json:"event_state"`
	CustomerID         string `xml:"CustomerID,attr" json:"customer_id"`
	BetID              string `xml:"BetID,attr" json:"bet_id"`
	BetTypeName        string `xml:"BetTypeName,attr" json:"bet_type_name"`
	LineTypeID         string `xml:"LineTypeID,attr" json:"line_type_id"`
	LineTypeName       string `xml:"LineTypeName,attr" json:"line_type_name"`
	RowTypeID          string `xml:"RowTypeID,attr" json:"row_type_id"`
	BranchID           string `xml:"BranchID,attr" json:"branch_id"`
	BranchName         string `xml:"BranchName,attr" json:"branch_name"`
	LeagueID           string `xml:"LeagueID,attr" json:"league_id"`
	LeagueName         string `xml:"LeagueName,attr" json:"league_name"`
	MasterLeagueID     string `xml:"MasterLeagueID,attr" json:"master_league_id"`
	CreationDate       string `xml:"CreationDate,attr" json:"creation_date"`
	YourBet            string `xml:"YourBet,attr" json:"your_bet"`
	EventTypeID        string `xml:"EventTypeID,attr" json:"event_type_id"`
	EventTypeName      string `xml:"EventTypeName,attr" json:"event_type_name"`
	EventDate          string `xml:"EventDate,attr" json:"event_date"`
	MasterEventID      string `xml:"MasterEventID,attr" json:"master_event_id"`
	EventID            string `xml:"EventID,attr" json:"event_id"`
	NewMasterEventID   string `xml:"NewMasterEventID,attr" json:"new_master_event_id"`
	NewEventID         string `xml:"NewEventID,attr" json:"new_event_id"`
	NewLeagueID        string `xml:"NewLeagueID,attr" json:"new_league_id"`
	NewLineID          string `xml:"NewLineID,attr" json:"new_line_id"`
	EventName          string `xml:"EventName,attr" json:"event_name"`
	TeamMappingID      string `xml:"TeamMappingID,attr" json:"team_mapping_id"`
	BetTypeID          string `xml:"BetTypeID,attr" json:"bet_type_id"`
	Odds               string `xml:"Odds,attr" json:"odds"`
	DBOdds             string `xml:"DBOdds,attr" json:"db_odds"`
	PromotionID        string `xml:"PromotionID,attr" json:"promotion_id"`
	Score              string `xml:"Score,attr" json:"score"`
	IsLive             string `xml:"IsLive,attr" json:"is_live"`
	EachWaySetting     string `xml:"EachWaySetting,attr" json:"each_way_setting"`
}

// BTICommandXML 对应文档 6.3 的通用 XML 字段（Reserve/DebitReserve/CreditCustomer/DebitCustomer）。
// 仅声明解析入参常用字段，其他字段可按需要继续扩展。
type BTICommandXML struct {
	XMLName xml.Name `xml:"XML"`

	MerchantCustomerCode string `xml:"MerchantCustomerCode"`
	CustomerID           string `xml:"CustomerID"`
	CustID               string `xml:"cust_id"`

	PurchaseID    string `xml:"PurchaseID"`
	PurchaseBetID string `xml:"PurchaseBetID"`
	ReserveID     string `xml:"ReserveID"`
	ReserveIDAlt  string `xml:"reserve_id"`

	Amount     string `xml:"amount"`
	Stake      string `xml:"Stake"`
	RealStake  string `xml:"RealStake"`
	RealAmount string `xml:"RealAmount"`
	Gain       string `xml:"Gain"`

	EventID    string `xml:"EventID"`
	NewEventID string `xml:"NewEventID"`
	SportID    string `xml:"BranchID"`
	GameID     string `xml:"BetID"`
}

type BTIDebitReserveReq struct {
	CustID     string `json:"cust_id"`
	CustomerID string `json:"customer_id"`
	ReserveID  string `json:"reserve_id"`
}

type BTICancelReserveQueryReq struct {
	CustID     string `json:"cust_id"`
	CustomerID string `json:"customer_id"`
	AgentID    string `json:"agent_id"`
	ReserveID  string `json:"reserve_id"`
}

type BTICommitReserveQueryReq struct {
	CustID     string `json:"cust_id"`
	CustomerID string `json:"customer_id"`
	AgentID    string `json:"agent_id"`
	ReserveID  string `json:"reserve_id"`
	PurchaseID string `json:"purchase_id"`
}

// BtiRecordReserveProcessArg BTI 流程记录（Reserve/DebitReserve/CancelReserve/CommitReserve）写入 fb_sports_reserves。
// ReserveID、PurchaseID 对应 bill_no、platform_bill_no；LineInputs 非空时事务写入父单+子单。
type BtiRecordReserveProcessArg struct {
	BillNoHash   uint64
	ReserveID    string // bill_no
	PurchaseID   string // platform_bill_no
	PlatformName string
	PlayerName   string
	Uid          string
	Phone        string
	ReqID        string
	CustID       string
	CustomerID   string
	AgentID      string
	Step         string
	Amount       string
	Balance      decimal.Decimal
	TrxID        string
	QueryReq     any
	XmlReq       any
	LineInputs   []utils.SportsReserveLineInput
}

// BTIDebitReserveQueryReq 对应 DebitReserve URL 参数。
type BTIDebitReserveQueryReq struct {
	CustID     string `json:"cust_id"`
	CustomerID string `json:"customer_id"`
	AgentID    string `json:"agent_id"`
	ReserveID  string `json:"reserve_id"`
	Amount     string `json:"amount"`
	ReqID      string `json:"req_id"`
	PurchaseID string `json:"purchase_id"`
}

// BTIDebitReserveXMLReq 对应 DebitReserve XML 请求体（Bets + Bet attributes）。
type BTIDebitReserveXMLReq struct {
	XMLName      xml.Name           `xml:"Bets" json:"-"`
	CustID       string             `xml:"cust_id,attr" json:"cust_id"`
	ReserveID    string             `xml:"reserve_id,attr" json:"reserve_id"`
	Amount       string             `xml:"amount,attr" json:"amount"`
	ReqID        string             `xml:"req_id,attr" json:"req_id"`
	PurchaseID   string             `xml:"purchase_id,attr" json:"purchase_id"`
	CustomerID   string             `xml:"customer_id,attr" json:"customer_id"`
	CurrencyCode string             `xml:"currency_code,attr" json:"currency_code"`
	Bets         []BTIReserveXMLBet `xml:"Bet" json:"bets"`
}

// BTIDebitCustomerQueryReq 对应 DebitCustomer URL 参数。
type BTIDebitCustomerQueryReq struct {
	CustID        string `json:"cust_id"`
	CustomerID    string `json:"customer_id"`
	AgentID       string `json:"agent_id"`
	PurchaseID    string `json:"purchase_id"`
	TransactionID string `json:"transaction_id"`
	ReserveID     string `json:"reserve_id"`
	ReqID         string `json:"req_id"`
	Amount        string `json:"amount"`
	DebitAmount   string `json:"debit_amount"`
	DeductAmount  string `json:"deduct_amount"`
	EventID       string `json:"event_id"`
	GameID        string `json:"game_id"`
	SportID       string `json:"sport_id"`
}

// BTIDebitCustomerXMLReq 对应 DebitCustomer XML 请求体。
type BTIDebitCustomerXMLReq struct {
	XMLName              xml.Name                   `xml:"Credit" json:"-"`
	CustID               string                     `xml:"cust_id,attr" json:"cust_id"`
	CustomerID           string                     `xml:"CustomerID,attr" json:"customer_id"`
	CurrencyCode         string                     `xml:"CurrencyCode,attr" json:"currency_code"`
	CustomerName         string                     `xml:"CustomerName,attr" json:"customer_name"`
	MerchantCustomerCode string                     `xml:"MerchantCustomerCode,attr" json:"merchant_customer_code"`
	PurchaseID           string                     `xml:"PurchaseID,attr" json:"purchase_id"`
	TransactionID        string                     `xml:"TransactionID,attr" json:"transaction_id"`
	ReserveID            string                     `xml:"ReserveID,attr" json:"reserve_id"`
	ReqID                string                     `xml:"req_id,attr" json:"req_id"`
	Amount               string                     `xml:"Amount,attr" json:"amount"`
	DebitAmount          string                     `xml:"DebitAmount,attr" json:"debit_amount"`
	DeductAmount         string                     `xml:"DeductAmount,attr" json:"deduct_amount"`
	EventID              string                     `xml:"EventID,attr" json:"event_id"`
	GameID               string                     `xml:"BetID,attr" json:"game_id"`
	SportID              string                     `xml:"BranchID,attr" json:"sport_id"`
	DomainID             string                     `xml:"DomainID,attr" json:"domain_id"`
	ActionType           string                     `xml:"ActionType,attr" json:"action_type"`
	Purchases            []BTIDebitCustomerPurchase `xml:"Purchases>Purchase" json:"purchases"`
}

// BTIDebitCustomerPurchase XML 中的 Purchase 节点
type BTIDebitCustomerPurchase struct {
	ReserveID             string                      `xml:"ReserveID,attr" json:"reserve_id"`
	MerchantReserveID     string                      `xml:"MerchantReserveID,attr" json:"merchant_reserve_id"`
	PurchaseID            string                      `xml:"PurchaseID,attr" json:"purchase_id"`
	Amount                string                      `xml:"Amount,attr" json:"amount"`
	CreationDateUTC       string                      `xml:"CreationDateUTC,attr" json:"creation_date_utc"`
	CurrentBalance        string                      `xml:"CurrentBalance,attr" json:"current_balance"`
	SeqNum                string                      `xml:"seq_num,attr" json:"seq_num"`
	CurrentStatus         string                      `xml:"CurrentStatus,attr" json:"current_status"`
	NumberOfLines         string                      `xml:"NumberOfLines,attr" json:"number_of_lines"`
	NumberOfOpenLines     string                      `xml:"NumberOfOpenLines,attr" json:"number_of_open_lines"`
	NumberOfSettledLines  string                      `xml:"NumberOfSettledLines,attr" json:"number_of_settled_lines"`
	NumberOfLostLines     string                      `xml:"NumberOfLostLines,attr" json:"number_of_lost_lines"`
	NumberOfWonLines      string                      `xml:"NumberOfWonLines,attr" json:"number_of_won_lines"`
	NumberOfCanceledLines string                      `xml:"NumberOfCanceledLines,attr" json:"number_of_canceled_lines"`
	NumberOfDrawLines     string                      `xml:"NumberOfDrawLines,attr" json:"number_of_draw_lines"`
	NumberOfCashoutLines  string                      `xml:"NumberOfCashoutLines,attr" json:"number_of_cashout_lines"`
	ExtBonusContribution  string                      `xml:"ExtBonusContribution,attr" json:"ext_bonus_contribution"`
	Selections            []BTIDebitCustomerSelection `xml:"Selections>Selection" json:"selections"`
}

// BTIDebitCustomerSelection XML 中的 Selection 节点
type BTIDebitCustomerSelection struct {
	LineID             string                   `xml:"LineID,attr" json:"line_id"`
	EventName          string                   `xml:"EventName,attr" json:"event_name"`
	EventTypeName      string                   `xml:"EventTypeName,attr" json:"event_type_name"`
	LeagueName         string                   `xml:"LeagueName,attr" json:"league_name"`
	YourBet            string                   `xml:"YourBet,attr" json:"your_bet"`
	HomeTeam           string                   `xml:"HomeTeam,attr" json:"home_team"`
	AwayTeam           string                   `xml:"AwayTeam,attr" json:"away_team"`
	TransEventName     string                   `xml:"TransEventName,attr" json:"trans_event_name"`
	TransEventTypeName string                   `xml:"TransEventTypeName,attr" json:"trans_event_type_name"`
	TransLeagueName    string                   `xml:"TransLeagueName,attr" json:"trans_league_name"`
	TransYourBet       string                   `xml:"TransYourBet,attr" json:"trans_your_bet"`
	TransHomeTeam      string                   `xml:"TransHomeTeam,attr" json:"trans_home_team"`
	TransAwayTeam      string                   `xml:"TransAwayTeam,attr" json:"trans_away_team"`
	TransBranchName    string                   `xml:"TransBranchName,attr" json:"trans_branch_name"`
	DecimalOdds        string                   `xml:"DecimalOdds,attr" json:"decimal_odds"`
	UserOddStyle       string                   `xml:"UserOddStyle,attr" json:"user_odd_style"`
	OddsInUserStyle    string                   `xml:"OddsInUserStyle,attr" json:"odds_in_user_style"`
	BranchID           string                   `xml:"BranchID,attr" json:"branch_id"`
	BranchName         string                   `xml:"BranchName,attr" json:"branch_name"`
	LineTypeID         string                   `xml:"LineTypeID,attr" json:"line_type_id"`
	LineTypeName       string                   `xml:"LineTypeName,attr" json:"line_type_name"`
	LeagueID           string                   `xml:"LeagueID,attr" json:"league_id"`
	MasterLeagueID     string                   `xml:"MasterLeagueID,attr" json:"master_league_id"`
	Score              string                   `xml:"Score,attr" json:"score"`
	EventTypeID        string                   `xml:"EventTypeID,attr" json:"event_type_id"`
	EventDateUTC       string                   `xml:"EventDateUTC,attr" json:"event_date_utc"`
	MasterEventID      string                   `xml:"MasterEventID,attr" json:"master_event_id"`
	EventID            string                   `xml:"EventID,attr" json:"event_id"`
	NewMasterEventID   string                   `xml:"NewMasterEventID,attr" json:"new_master_event_id"`
	NewEventID         string                   `xml:"NewEventID,attr" json:"new_event_id"`
	NewLeagueID        string                   `xml:"NewLeagueID,attr" json:"new_league_id"`
	NewLineID          string                   `xml:"NewLineID,attr" json:"new_line_id"`
	EncodedID          string                   `xml:"EncodedID,attr" json:"encoded_id"`
	EventState         string                   `xml:"EventState,attr" json:"event_state"`
	BestOddsApplied    string                   `xml:"BestOddsApplied,attr" json:"best_odds_applied"`
	SelectionID        string                   `xml:"SelectionID,attr" json:"selection_id"`
	DBOdds             string                   `xml:"DBOdds,attr" json:"db_odds"`
	PromotionID        string                   `xml:"PromotionID,attr" json:"promotion_id"`
	Index              string                   `xml:"Index,attr" json:"index"`
	IsLive             string                   `xml:"IsLive,attr" json:"is_live"`
	SRIJbetCode        string                   `xml:"SRIJbetCode,attr" json:"srij_bet_code"`
	Country            string                   `xml:"Country,attr" json:"country"`
	CurrentResult      string                   `xml:"CurrentResult,attr" json:"current_result"`
	MarketID           string                   `xml:"MarketID,attr" json:"market_id"`
	Changes            []BTIDebitCustomerChange `xml:"Changes>Change" json:"changes"`
}

// BTIDebitCustomerChange XML 中的 Change 节点
type BTIDebitCustomerChange struct {
	ID              string                `xml:"ID,attr" json:"id"`
	OldStatus       string                `xml:"OldStatus,attr" json:"old_status"`
	NewStatus       string                `xml:"NewStatus,attr" json:"new_status"`
	Amount          string                `xml:"Amount,attr" json:"amount"`
	PrevBalance     string                `xml:"PrevBalance,attr" json:"prev_balance"`
	NewBalance      string                `xml:"NewBalance,attr" json:"new_balance"`
	DateUTC         string                `xml:"DateUTC,attr" json:"date_utc"`
	TriggeredResult string                `xml:"TriggeredResult,attr" json:"triggered_result"`
	Bets            []BTIDebitCustomerBet `xml:"Bets>Bet" json:"bets"`
}

// BTIDebitCustomerBet XML 中的 Bet 节点
type BTIDebitCustomerBet struct {
	ID              string `xml:"ID,attr" json:"id"`
	BetType         string `xml:"BetType,attr" json:"bet_type"`
	BetTypeID       string `xml:"BetTypeID,attr" json:"bet_type_id"`
	PrevBalance     string `xml:"PrevBalance,attr" json:"prev_balance"`
	NewBalance      string `xml:"NewBalance,attr" json:"new_balance"`
	Amount          string `xml:"Amount,attr" json:"amount"`
	OldStatus       string `xml:"OldStatus,attr" json:"old_status"`
	NewStatus       string `xml:"NewStatus,attr" json:"new_status"`
	IsFreeBet       string `xml:"IsFreeBet,attr" json:"is_free_bet"`
	MaxPayout       string `xml:"MaxPayout,attr" json:"max_payout"`
	BonusID         string `xml:"BonusID,attr" json:"bonus_id"`
	Odds            string `xml:"Odds,attr" json:"odds"`
	TaxPercentage   string `xml:"TaxPercentage,attr" json:"tax_percentage"`
	TaxAmount       string `xml:"TaxAmount,attr" json:"tax_amount"`
	TOTax           string `xml:"TOTax,attr" json:"to_tax"`
	TaxedStake      string `xml:"TaxedStake,attr" json:"taxed_stake"`
	AmountBeforeTax string `xml:"AmountBeforeTax,attr" json:"amount_before_tax"`
	IsLive          string `xml:"IsLive,attr" json:"is_live"`
	BetSettledDate  string `xml:"BetSettledDate,attr" json:"bet_settled_date"`
	IsResettlement  string `xml:"IsResettlement,attr" json:"is_resettlement"`
	ActionType      string `xml:"ActionType,attr" json:"action_type"`
	BonusPercentage string `xml:"BonusPercentage,attr" json:"bonus_percentage"`
}

// BTICreditCustomerQueryReq 对应 CreditCustomer URL 参数。
type BTICreditCustomerQueryReq struct {
	CustID     string `json:"cust_id"`
	ReqID      string `json:"req_id"`
	Amount     string `json:"amount"`
	PurchaseID string `json:"purchase_id"`
}

// BTICreditCustomerXMLReq 对应 CreditCustomer XML 请求体。
type BTICreditCustomerXMLReq struct {
	XMLName              xml.Name                    `xml:"Credit" json:"-"`
	CustID               string                      `xml:"cust_id,attr" json:"cust_id"`
	CustomerID           string                      `xml:"CustomerID,attr" json:"customer_id"`
	CurrencyCode         string                      `xml:"CurrencyCode,attr" json:"currency_code"`
	CustomerName         string                      `xml:"CustomerName,attr" json:"customer_name"`
	MerchantCustomerCode string                      `xml:"MerchantCustomerCode,attr" json:"merchant_customer_code"`
	PurchaseID           string                      `xml:"PurchaseID,attr" json:"purchase_id"`
	TransactionID        string                      `xml:"TransactionID,attr" json:"transaction_id"`
	ReserveID            string                      `xml:"ReserveID,attr" json:"reserve_id"`
	ReqID                string                      `xml:"req_id,attr" json:"req_id"`
	Amount               string                      `xml:"Amount,attr" json:"amount"`
	CreditAmount         string                      `xml:"CreditAmount,attr" json:"credit_amount"`
	PayoutAmount         string                      `xml:"PayoutAmount,attr" json:"payout_amount"`
	WinAmount            string                      `xml:"WinAmount,attr" json:"win_amount"`
	EventID              string                      `xml:"EventID,attr" json:"event_id"`
	GameID               string                      `xml:"BetID,attr" json:"game_id"`
	SportID              string                      `xml:"BranchID,attr" json:"sport_id"`
	DomainID             string                      `xml:"DomainID,attr" json:"domain_id"`
	ActionType           string                      `xml:"ActionType,attr" json:"action_type"`
	Purchases            []BTICreditCustomerPurchase `xml:"Purchases>Purchase" json:"purchases"`
}

// BTICreditCustomerPurchase XML 中的 Purchase 节点
type BTICreditCustomerPurchase struct {
	ReserveID             string                       `xml:"ReserveID,attr" json:"reserve_id"`
	MerchantReserveID     string                       `xml:"MerchantReserveID,attr" json:"merchant_reserve_id"`
	PurchaseID            string                       `xml:"PurchaseID,attr" json:"purchase_id"`
	Amount                string                       `xml:"Amount,attr" json:"amount"`
	CreationDateUTC       string                       `xml:"CreationDateUTC,attr" json:"creation_date_utc"`
	CurrentBalance        string                       `xml:"CurrentBalance,attr" json:"current_balance"`
	SeqNum                string                       `xml:"seq_num,attr" json:"seq_num"`
	CurrentStatus         string                       `xml:"CurrentStatus,attr" json:"current_status"`
	NumberOfLines         string                       `xml:"NumberOfLines,attr" json:"number_of_lines"`
	NumberOfOpenLines     string                       `xml:"NumberOfOpenLines,attr" json:"number_of_open_lines"`
	NumberOfSettledLines  string                       `xml:"NumberOfSettledLines,attr" json:"number_of_settled_lines"`
	NumberOfLostLines     string                       `xml:"NumberOfLostLines,attr" json:"number_of_lost_lines"`
	NumberOfWonLines      string                       `xml:"NumberOfWonLines,attr" json:"number_of_won_lines"`
	NumberOfCanceledLines string                       `xml:"NumberOfCanceledLines,attr" json:"number_of_canceled_lines"`
	NumberOfDrawLines     string                       `xml:"NumberOfDrawLines,attr" json:"number_of_draw_lines"`
	NumberOfCashoutLines  string                       `xml:"NumberOfCashoutLines,attr" json:"number_of_cashout_lines"`
	ExtBonusContribution  string                       `xml:"ExtBonusContribution,attr" json:"ext_bonus_contribution"`
	Selections            []BTICreditCustomerSelection `xml:"Selections>Selection" json:"selections"`
}

// BTICreditCustomerSelection XML 中的 Selection 节点
type BTICreditCustomerSelection struct {
	LineID             string                    `xml:"LineID,attr" json:"line_id"`
	EventName          string                    `xml:"EventName,attr" json:"event_name"`
	EventTypeName      string                    `xml:"EventTypeName,attr" json:"event_type_name"`
	LeagueName         string                    `xml:"LeagueName,attr" json:"league_name"`
	YourBet            string                    `xml:"YourBet,attr" json:"your_bet"`
	HomeTeam           string                    `xml:"HomeTeam,attr" json:"home_team"`
	AwayTeam           string                    `xml:"AwayTeam,attr" json:"away_team"`
	TransEventName     string                    `xml:"TransEventName,attr" json:"trans_event_name"`
	TransEventTypeName string                    `xml:"TransEventTypeName,attr" json:"trans_event_type_name"`
	TransLeagueName    string                    `xml:"TransLeagueName,attr" json:"trans_league_name"`
	TransYourBet       string                    `xml:"TransYourBet,attr" json:"trans_your_bet"`
	TransHomeTeam      string                    `xml:"TransHomeTeam,attr" json:"trans_home_team"`
	TransAwayTeam      string                    `xml:"TransAwayTeam,attr" json:"trans_away_team"`
	TransBranchName    string                    `xml:"TransBranchName,attr" json:"trans_branch_name"`
	DecimalOdds        string                    `xml:"DecimalOdds,attr" json:"decimal_odds"`
	UserOddStyle       string                    `xml:"UserOddStyle,attr" json:"user_odd_style"`
	OddsInUserStyle    string                    `xml:"OddsInUserStyle,attr" json:"odds_in_user_style"`
	BranchID           string                    `xml:"BranchID,attr" json:"branch_id"`
	BranchName         string                    `xml:"BranchName,attr" json:"branch_name"`
	LineTypeID         string                    `xml:"LineTypeID,attr" json:"line_type_id"`
	LineTypeName       string                    `xml:"LineTypeName,attr" json:"line_type_name"`
	LeagueID           string                    `xml:"LeagueID,attr" json:"league_id"`
	MasterLeagueID     string                    `xml:"MasterLeagueID,attr" json:"master_league_id"`
	Score              string                    `xml:"Score,attr" json:"score"`
	EventTypeID        string                    `xml:"EventTypeID,attr" json:"event_type_id"`
	EventDateUTC       string                    `xml:"EventDateUTC,attr" json:"event_date_utc"`
	MasterEventID      string                    `xml:"MasterEventID,attr" json:"master_event_id"`
	EventID            string                    `xml:"EventID,attr" json:"event_id"`
	NewMasterEventID   string                    `xml:"NewMasterEventID,attr" json:"new_master_event_id"`
	NewEventID         string                    `xml:"NewEventID,attr" json:"new_event_id"`
	NewLeagueID        string                    `xml:"NewLeagueID,attr" json:"new_league_id"`
	NewLineID          string                    `xml:"NewLineID,attr" json:"new_line_id"`
	EncodedID          string                    `xml:"EncodedID,attr" json:"encoded_id"`
	EventState         string                    `xml:"EventState,attr" json:"event_state"`
	BestOddsApplied    string                    `xml:"BestOddsApplied,attr" json:"best_odds_applied"`
	SelectionID        string                    `xml:"SelectionID,attr" json:"selection_id"`
	DBOdds             string                    `xml:"DBOdds,attr" json:"db_odds"`
	PromotionID        string                    `xml:"PromotionID,attr" json:"promotion_id"`
	Index              string                    `xml:"Index,attr" json:"index"`
	IsLive             string                    `xml:"IsLive,attr" json:"is_live"`
	SRIJbetCode        string                    `xml:"SRIJbetCode,attr" json:"srij_bet_code"`
	Country            string                    `xml:"Country,attr" json:"country"`
	CurrentResult      string                    `xml:"CurrentResult,attr" json:"current_result"`
	MarketID           string                    `xml:"MarketID,attr" json:"market_id"`
	Changes            []BTICreditCustomerChange `xml:"Changes>Change" json:"changes"`
}

// BTICreditCustomerChange XML 中的 Change 节点
type BTICreditCustomerChange struct {
	ID              string                 `xml:"ID,attr" json:"id"`
	OldStatus       string                 `xml:"OldStatus,attr" json:"old_status"`
	NewStatus       string                 `xml:"NewStatus,attr" json:"new_status"`
	Amount          string                 `xml:"Amount,attr" json:"amount"`
	PrevBalance     string                 `xml:"PrevBalance,attr" json:"prev_balance"`
	NewBalance      string                 `xml:"NewBalance,attr" json:"new_balance"`
	DateUTC         string                 `xml:"DateUTC,attr" json:"date_utc"`
	TriggeredResult string                 `xml:"TriggeredResult,attr" json:"triggered_result"`
	Bets            []BTICreditCustomerBet `xml:"Bets>Bet" json:"bets"`
}

// BTICreditCustomerBet XML 中的 Bet 节点
type BTICreditCustomerBet struct {
	ID              string `xml:"ID,attr" json:"id"`
	BetType         string `xml:"BetType,attr" json:"bet_type"`
	BetTypeID       string `xml:"BetTypeID,attr" json:"bet_type_id"`
	PrevBalance     string `xml:"PrevBalance,attr" json:"prev_balance"`
	NewBalance      string `xml:"NewBalance,attr" json:"new_balance"`
	Amount          string `xml:"Amount,attr" json:"amount"`
	OldStatus       string `xml:"OldStatus,attr" json:"old_status"`
	NewStatus       string `xml:"NewStatus,attr" json:"new_status"`
	IsFreeBet       string `xml:"IsFreeBet,attr" json:"is_free_bet"`
	MaxPayout       string `xml:"MaxPayout,attr" json:"max_payout"`
	BonusID         string `xml:"BonusID,attr" json:"bonus_id"`
	Odds            string `xml:"Odds,attr" json:"odds"`
	TaxPercentage   string `xml:"TaxPercentage,attr" json:"tax_percentage"`
	TaxAmount       string `xml:"TaxAmount,attr" json:"tax_amount"`
	TOTax           string `xml:"TOTax,attr" json:"to_tax"`
	TaxedStake      string `xml:"TaxedStake,attr" json:"taxed_stake"`
	AmountBeforeTax string `xml:"AmountBeforeTax,attr" json:"amount_before_tax"`
	IsLive          string `xml:"IsLive,attr" json:"is_live"`
	BetSettledDate  string `xml:"BetSettledDate,attr" json:"bet_settled_date"`
	IsResettlement  string `xml:"IsResettlement,attr" json:"is_resettlement"`
	ActionType      string `xml:"ActionType,attr" json:"action_type"`
	BonusPercentage string `xml:"BonusPercentage,attr" json:"bonus_percentage"`
}

type BTIBodyResponse interface {
	Body() string
}

func BTINewResp() BTIResponse {
	return BTIResponse{
		ErrorCode: BTIErrorCodeSuccess,
		Balance:   decimal.Zero,
		Currency:  "PHP",
		Extra:     make(map[string]string),
	}
}

func (r BTIResponse) Body() string {
	kvs := map[string]string{
		"error_code": fmt.Sprintf("%d", r.ErrorCode),
		"balance":    r.Balance.Truncate(2).StringFixed(2),
		"currency":   r.Currency,
	}
	if r.ErrorMsg != "" {
		kvs["error_message"] = r.ErrorMsg
	}
	if r.TrxID != "" {
		kvs["trx_id"] = r.TrxID
	}
	for k, v := range r.Extra {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
			continue
		}
		kvs[k] = v
	}

	order := []string{"error_code", "error_message", "balance", "currency", "trx_id"}
	used := make(map[string]bool, len(order))
	lines := make([]string, 0, len(kvs))
	for _, k := range order {
		v, ok := kvs[k]
		if !ok || strings.TrimSpace(v) == "" {
			continue
		}
		used[k] = true
		lines = append(lines, fmt.Sprintf("%s=%s", k, v))
	}

	var rest []string
	for k := range kvs {
		if used[k] {
			continue
		}
		rest = append(rest, k)
	}
	sort.Strings(rest)
	for _, k := range rest {
		v := kvs[k]
		if strings.TrimSpace(v) == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s=%s", k, v))
	}
	return strings.Join(lines, "\n")
}

// BTIValidateTokenResp 是 3.2 ValidateToken 指令专用返回结构。
type BTIValidateTokenResp struct {
	ErrorCode    int
	ErrorMessage string
	CustID       string
	CustLogin    string
	CurrencyCode string
	City         string
	Country      string
	Balance      decimal.Decimal
	ExtSessionID string
	Data         string
}

func BTINewValidateTokenResp() BTIValidateTokenResp {
	return BTIValidateTokenResp{
		ErrorCode:    BTIErrorCodeSuccess,
		ErrorMessage: "success",
		CurrencyCode: "PHP",
		City:         "",
		Country:      "PH",
		Balance:      decimal.Zero,
	}
}

func (r BTIValidateTokenResp) Body() string {
	lines := []string{
		fmt.Sprintf("error_code=%d", r.ErrorCode),
		fmt.Sprintf("error_message=%s", r.ErrorMessage),
		fmt.Sprintf("cust_id=%s", r.CustID),
		fmt.Sprintf("cust_login=%s", r.CustLogin),
		fmt.Sprintf("currency_code=%s", r.CurrencyCode),
		fmt.Sprintf("city=%s", r.City),
		fmt.Sprintf("country=%s", r.Country),
		fmt.Sprintf("balance=%s", r.Balance.Truncate(2).StringFixed(2)),
	}
	if strings.TrimSpace(r.ExtSessionID) != "" {
		lines = append(lines, fmt.Sprintf("extSessionID=%s", r.ExtSessionID))
	}
	if strings.TrimSpace(r.Data) != "" {
		lines = append(lines, fmt.Sprintf("data=%s", r.Data))
	}
	return strings.Join(lines, "\n")
}

// BTIReserveResp 是 4.1 Reserve 指令专用返回结构。
type BTIReserveResp struct {
	ErrorCode    int
	ErrorMessage string
	Balance      decimal.Decimal
	TrxID        string
}

func BTINewReserveResp() BTIReserveResp {
	return BTIReserveResp{
		ErrorCode:    BTIErrorCodeSuccess,
		ErrorMessage: "success",
		Balance:      decimal.Zero,
		TrxID:        "",
	}
}

func (r BTIReserveResp) Body() string {
	lines := []string{
		fmt.Sprintf("error_code=%d", r.ErrorCode),
		fmt.Sprintf("error_message=%s", r.ErrorMessage),
		fmt.Sprintf("trx_id=%s", r.TrxID),
		fmt.Sprintf("balance=%s", r.Balance.Truncate(2).StringFixed(2)),
	}
	return strings.Join(lines, "\n")
}

type BTIDebitReserveResp struct {
	ErrorCode    int
	ErrorMessage string
	Balance      decimal.Decimal
	TrxID        string
}

func BTINewDebitReserveResp() BTIDebitReserveResp {
	return BTIDebitReserveResp{
		ErrorCode:    BTIErrorCodeSuccess,
		ErrorMessage: "success",
		Balance:      decimal.Zero,
		TrxID:        "",
	}
}

func (r BTIDebitReserveResp) Body() string {
	lines := []string{
		fmt.Sprintf("error_code=%d", r.ErrorCode),
		fmt.Sprintf("error_message=%s", r.ErrorMessage),
		fmt.Sprintf("trx_id=%s", r.TrxID),
		fmt.Sprintf("balance=%s", r.Balance.Truncate(2).StringFixed(2)),
	}
	return strings.Join(lines, "\n")
}

type BTICancelReserveResp struct {
	ErrorCode    int
	ErrorMessage string
	Balance      decimal.Decimal
	TrxID        string
}

func BTINewCancelReserveResp() BTICancelReserveResp {
	return BTICancelReserveResp{
		ErrorCode:    BTIErrorCodeSuccess,
		ErrorMessage: "success",
		Balance:      decimal.Zero,
		TrxID:        "",
	}
}

func (r BTICancelReserveResp) Body() string {
	lines := []string{
		fmt.Sprintf("error_code=%d", r.ErrorCode),
		fmt.Sprintf("error_message=%s", r.ErrorMessage),
		fmt.Sprintf("trx_id=%s", r.TrxID),
		fmt.Sprintf("balance=%s", r.Balance.Truncate(2).StringFixed(2)),
	}
	return strings.Join(lines, "\n")
}

type BTICommitReserveResp struct {
	ErrorCode    int
	ErrorMessage string
	Balance      decimal.Decimal
	TrxID        string
}

func BTINewCommitReserveResp() BTICommitReserveResp {
	return BTICommitReserveResp{
		ErrorCode:    BTIErrorCodeSuccess,
		ErrorMessage: "success",
		Balance:      decimal.Zero,
		TrxID:        "",
	}
}

func (r BTICommitReserveResp) Body() string {
	lines := []string{
		fmt.Sprintf("error_code=%d", r.ErrorCode),
		fmt.Sprintf("error_message=%s", r.ErrorMessage),
		fmt.Sprintf("trx_id=%s", r.TrxID),
		fmt.Sprintf("balance=%s", r.Balance.Truncate(2).StringFixed(2)),
	}
	return strings.Join(lines, "\n")
}

type BTIDebitCustomerResp struct {
	ErrorCode    int
	ErrorMessage string
	Balance      decimal.Decimal
	TrxID        string
}

func BTINewDebitCustomerResp() BTIDebitCustomerResp {
	return BTIDebitCustomerResp{
		ErrorCode:    BTIErrorCodeSuccess,
		ErrorMessage: "success",
		Balance:      decimal.Zero,
		TrxID:        "",
	}
}

func (r BTIDebitCustomerResp) Body() string {
	lines := []string{
		fmt.Sprintf("error_code=%d", r.ErrorCode),
		fmt.Sprintf("error_message=%s", r.ErrorMessage),
		fmt.Sprintf("trx_id=%s", r.TrxID),
		fmt.Sprintf("balance=%s", r.Balance.Truncate(2).StringFixed(2)),
	}
	return strings.Join(lines, "\n")
}

type BTICreditCustomerResp struct {
	ErrorCode    int
	ErrorMessage string
	Balance      decimal.Decimal
	TrxID        string
}

func BTINewCreditCustomerResp() BTICreditCustomerResp {
	return BTICreditCustomerResp{
		ErrorCode:    BTIErrorCodeSuccess,
		ErrorMessage: "success",
		Balance:      decimal.Zero,
		TrxID:        "",
	}
}

func (r BTICreditCustomerResp) Body() string {
	lines := []string{
		fmt.Sprintf("error_code=%d", r.ErrorCode),
		fmt.Sprintf("error_message=%s", r.ErrorMessage),
		fmt.Sprintf("trx_id=%s", r.TrxID),
		fmt.Sprintf("balance=%s", r.Balance.Truncate(2).StringFixed(2)),
	}
	return strings.Join(lines, "\n")
}

type btiDebitReserveDetailRecord struct {
	Timestamp int64                   `json:"timestamp"`
	RawQuery  string                  `json:"raw_query,omitempty"`
	RawXML    string                  `json:"raw_xml,omitempty"`
	Query     BTIDebitReserveQueryReq `json:"query"`
	XML       BTIDebitReserveXMLReq   `json:"xml"`
}

func btiAppendDebitReserveDetail(
	oldDetail string,
	qReq BTIDebitReserveQueryReq,
	xReq BTIDebitReserveXMLReq,
	rawQuery string,
	rawXML string,
	ts int64,
) string {
	entry := btiDebitReserveDetailRecord{
		Timestamp: ts,
		RawQuery:  rawQuery,
		RawXML:    rawXML,
		Query:     qReq,
		XML:       xReq,
	}

	payload := make([]any, 0, 2)
	oldDetail = strings.TrimSpace(oldDetail)
	if oldDetail != "" {
		var list []any
		if err := json.Unmarshal([]byte(oldDetail), &list); err == nil {
			payload = append(payload, list...)
		} else {
			payload = append(payload, map[string]any{
				"legacy_detail": oldDetail,
			})
		}
	}
	payload = append(payload, entry)

	data, err := json.Marshal(payload)
	if err != nil {
		return oldDetail
	}
	return string(data)
}

func btiHasDebitReserveInDetail(detail string) bool {
	detail = strings.TrimSpace(detail)
	if detail == "" {
		return false
	}

	var payload []map[string]any
	if err := json.Unmarshal([]byte(detail), &payload); err != nil {
		return false
	}

	for _, item := range payload {
		if rawQuery, ok := item["raw_query"].(string); ok && strings.Contains(rawQuery, "req_id=") {
			return true
		}

		query, ok := item["query"].(map[string]any)
		if !ok {
			continue
		}
		if reqID, ok := query["req_id"]; ok && strings.TrimSpace(fmt.Sprintf("%v", reqID)) != "" {
			return true
		}
	}

	return false
}

var btiDialCodeToISO2 = map[string]string{
	"1":    "US",
	"7":    "RU",
	"20":   "EG",
	"27":   "ZA",
	"30":   "GR",
	"31":   "NL",
	"32":   "BE",
	"33":   "FR",
	"34":   "ES",
	"36":   "HU",
	"39":   "IT",
	"40":   "RO",
	"41":   "CH",
	"43":   "AT",
	"44":   "GB",
	"45":   "DK",
	"46":   "SE",
	"47":   "NO",
	"48":   "PL",
	"49":   "DE",
	"51":   "PE",
	"52":   "MX",
	"53":   "CU",
	"54":   "AR",
	"55":   "BR",
	"56":   "CL",
	"57":   "CO",
	"58":   "VE",
	"60":   "MY",
	"61":   "AU",
	"62":   "ID",
	"63":   "PH",
	"64":   "NZ",
	"65":   "SG",
	"66":   "TH",
	"81":   "JP",
	"82":   "KR",
	"84":   "VN",
	"86":   "CN",
	"90":   "TR",
	"91":   "IN",
	"92":   "PK",
	"93":   "AF",
	"94":   "LK",
	"95":   "MM",
	"98":   "IR",
	"211":  "SS",
	"212":  "MA",
	"213":  "DZ",
	"216":  "TN",
	"218":  "LY",
	"220":  "GM",
	"221":  "SN",
	"222":  "MR",
	"223":  "ML",
	"224":  "GN",
	"225":  "CI",
	"226":  "BF",
	"227":  "NE",
	"228":  "TG",
	"229":  "BJ",
	"230":  "MU",
	"231":  "LR",
	"232":  "SL",
	"233":  "GH",
	"234":  "NG",
	"235":  "TD",
	"236":  "CF",
	"237":  "CM",
	"238":  "CV",
	"239":  "ST",
	"240":  "GQ",
	"241":  "GA",
	"242":  "CG",
	"243":  "CD",
	"244":  "AO",
	"245":  "GW",
	"246":  "IO",
	"248":  "SC",
	"249":  "SD",
	"250":  "RW",
	"251":  "ET",
	"252":  "SO",
	"253":  "DJ",
	"254":  "KE",
	"255":  "TZ",
	"256":  "UG",
	"257":  "BI",
	"258":  "MZ",
	"260":  "ZM",
	"261":  "MG",
	"262":  "RE",
	"263":  "ZW",
	"264":  "NA",
	"265":  "MW",
	"266":  "LS",
	"267":  "BW",
	"268":  "SZ",
	"269":  "KM",
	"290":  "SH",
	"291":  "ER",
	"297":  "AW",
	"298":  "FO",
	"299":  "GL",
	"350":  "GI",
	"351":  "PT",
	"352":  "LU",
	"353":  "IE",
	"354":  "IS",
	"355":  "AL",
	"356":  "MT",
	"357":  "CY",
	"358":  "FI",
	"359":  "BG",
	"370":  "LT",
	"371":  "LV",
	"372":  "EE",
	"373":  "MD",
	"374":  "AM",
	"375":  "BY",
	"376":  "AD",
	"377":  "MC",
	"378":  "SM",
	"380":  "UA",
	"381":  "RS",
	"382":  "ME",
	"383":  "XK",
	"385":  "HR",
	"386":  "SI",
	"387":  "BA",
	"389":  "MK",
	"420":  "CZ",
	"421":  "SK",
	"423":  "LI",
	"500":  "FK",
	"501":  "BZ",
	"502":  "GT",
	"503":  "SV",
	"504":  "HN",
	"505":  "NI",
	"506":  "CR",
	"507":  "PA",
	"508":  "PM",
	"509":  "HT",
	"590":  "GP",
	"591":  "BO",
	"592":  "GY",
	"593":  "EC",
	"594":  "GF",
	"595":  "PY",
	"596":  "MQ",
	"597":  "SR",
	"598":  "UY",
	"599":  "CW",
	"670":  "TL",
	"672":  "NF",
	"673":  "BN",
	"674":  "NR",
	"675":  "PG",
	"676":  "TO",
	"677":  "SB",
	"678":  "VU",
	"679":  "FJ",
	"680":  "PW",
	"681":  "WF",
	"682":  "CK",
	"683":  "NU",
	"685":  "WS",
	"686":  "KI",
	"687":  "NC",
	"688":  "TV",
	"689":  "PF",
	"690":  "TK",
	"691":  "FM",
	"692":  "MH",
	"850":  "KP",
	"852":  "HK",
	"853":  "MO",
	"855":  "KH",
	"856":  "LA",
	"880":  "BD",
	"886":  "TW",
	"960":  "MV",
	"961":  "LB",
	"962":  "JO",
	"963":  "SY",
	"964":  "IQ",
	"965":  "KW",
	"966":  "SA",
	"967":  "YE",
	"968":  "OM",
	"970":  "PS",
	"971":  "AE",
	"972":  "IL",
	"973":  "BH",
	"974":  "QA",
	"975":  "BT",
	"976":  "MN",
	"977":  "NP",
	"992":  "TJ",
	"993":  "TM",
	"994":  "AZ",
	"995":  "GE",
	"996":  "KG",
	"998":  "UZ",
	"1242": "BS",
	"1246": "BB",
	"1264": "AI",
	"1268": "AG",
	"1284": "VG",
	"1340": "VI",
	"1345": "KY",
	"1441": "BM",
	"1473": "GD",
	"1649": "TC",
	"1664": "MS",
	"1670": "MP",
	"1671": "GU",
	"1684": "AS",
	"1721": "SX",
	"1758": "LC",
	"1767": "DM",
	"1784": "VC",
	"1787": "PR",
	"1809": "DO",
	"1829": "DO",
	"1849": "DO",
	"1868": "TT",
	"1869": "KN",
	"1876": "JM",
}
