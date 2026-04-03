package modules

import (
	"database/sql"
	"fmt"
)

type Config struct {
	Prefix               string   `toml:"prefix"`
	Sock5                string   `toml:"sock5"`
	FinanceSock5         string   `toml:"finance_sock5"`
	IsDev                bool     `toml:"is_dev"`
	OrderSr              bool     `toml:"order_sr"`
	TransactionSr        bool     `toml:"transaction_sr"`
	MemberSr             bool     `toml:"member_sr"`
	MemberKycSr          bool     `toml:"member_kyc_sr"`
	NotifyURL            string   `toml:"notify_url"`
	MqttAddr             string   `toml:"mqtt_addr"`
	Beanstalk            string   `toml:"beanstalk"`
	BeanstalkOrder       string   `toml:"beanstalk_order"`
	BeanstalkBuriedPoint string   `toml:"beanstalk_buried_point"`
	Rocketmq             []string `toml:"rocketmq"`
	Rocketmq5            string   `toml:"rocketmq5"`
	AgencyUrl            string   `toml:"agency_url"`
	CommonDBName         string   `toml:"common_db_name"`
	WhitelistDomains     []string `toml:"whitelist_domains"`
	IdAddr               string   `toml:"id_addr"`
	LobbyUrl             string   `toml:"lobby_url"`
	Socks                struct {
		Hk []string `toml:"hk"`
		Uk []string `toml:"uk"`
	} `toml:"socks"`
	Oss struct {
		ID       string `toml:"id"`
		Bucket   string `toml:"bucket"`
		Endpoint string `toml:"endpoint"`
		Secret   string `toml:"secret"`
	} `toml:"oss"`
	OssPub struct {
		ID       string `toml:"id"`
		Bucket   string `toml:"bucket"`
		Endpoint string `toml:"endpoint"`
		Secret   string `toml:"secret"`
	} `toml:"oss-pub"`
	Kyc struct {
		ClientID           string `toml:"clientID"`
		ZolozPublicKey     string `toml:"zolozPublicKey"`
		MerchantPrivateKey string `toml:"MerchantPrivateKey"`
		ServerBaseURL      string `toml:"serverBaseURL"`
		ClientBaseURL      string `toml:"clientBaseURL"`
	} `toml:"kyc"`
	EKyc struct {
		BaseUrl       string `toml:"base_url"`
		AccessKey     string `toml:"access_key"`
		SecretKey     string `toml:"secret_key"`
		WebbookSecret string `toml:"webbook_secret"`
	} `toml:"ekyc"`
	Db struct {
		Merchant      string `toml:"merchant"`
		Orders        string `toml:"orders"`
		MerchantRead  string `toml:"merchant_read"`
		OrdersRead    string `toml:"orders_read"`
		MerchantDoris string `toml:"merchant_doris"`
		OrdersDoris   string `toml:"order_doris"`
		Starrocks     string `toml:"starrocks"`
		Manticore     string `toml:"manticore"`
		ManticoreGame string `toml:"manticore_game"`
		Mantimaster   string `toml:"mantimaster"`
		MaxIdleConn   int    `toml:"max_idle_conn"`
		MaxOpenConn   int    `toml:"max_open_conn"`
	} `toml:"db"`
	Telebot struct {
		Token   string `toml:"token"`
		Proxy   string `toml:"proxy"`
		GroupID int64  `toml:"group_id"`
	} `toml:"telebot"`
	Redis struct {
		Addr     []string `toml:"addr"`
		Username string   `toml:"username"`
		Password string   `toml:"password"`
		Sentinel string   `toml:"sentinel"`
		Db       int      `toml:"db"`
		PoolSize int      `toml:"poolSize"`
	} `toml:"redis"`
	Stream struct {
		Addr     string `toml:"addr"`
		Password string `toml:"password"`
		Db       int    `toml:"db"`
		PoolSize int    `toml:"poolSize"`
	} `toml:"stream"`
	Fluent struct {
		Host string `toml:"host"`
		Port int    `toml:"port"`
	} `toml:"fluent"`
	Port struct {
		Admin     string `toml:"admin"`
		Finance   string `toml:"finance"`
		Member    string `toml:"member"`
		Game      string `toml:"game"`
		GameRPC   string `toml:"game_rpc"`
		Promotion string `toml:"promotion"`
		Agency    string `toml:"agency"`
	} `toml:"port"`
	Mongodb struct {
		URI         string `toml:"uri"`
		Username    string `toml:"username"`
		Password    string `toml:"password"`
		Database    string `toml:"database"`
		Collection  string `toml:"collection"`
		MaxPoolSize int    `toml:"max_pool_size"`
		MinPoolSize int    `toml:"min_pool_size"`
	} `toml:"mongodb"`
	Glife struct {
		ClientID           string `toml:"client-id"`
		MerchantID         string `toml:"merchant-id"`
		AppID              string `toml:"app-id"`
		AesKey             string `toml:"aes-key"`
		BaseURL            string `toml:"base-url"`
		NotifyURL          string `toml:"notify-url"`
		MainWebsite        string `toml:"main-website"`
		KycRequired        bool   `toml:"kyc-required"`
		FirstRechargeLimit bool   `toml:"first-recharge-limit"`
		RechargeEnabled    bool   `toml:"recharge-enabled"`
		WithdrawEnabled    bool   `toml:"withdraw-enabled"`
		Maintaining        bool   `toml:"maintaining"`
		PrivateKey         string `toml:"private-key"`
		PublicKey          string `toml:"public-key"`
	} `toml:"glife"`
	GlifeReportMail struct {
		Sender   string   `toml:"sender"`
		Pwd      string   `toml:"pwd"`
		Receiver []string `toml:"receiver"`
	} `toml:"glife_report_mail"`
	Finance struct {
		AutoApprovalAmount int  `toml:"auto_approval_amount"`
		CheckKyc           bool `toml:"check_kyc"`
		AccountMaxQuantity int  `toml:"account_max_quantity"`
	} `toml:"finance"`
	MemberMail struct {
		Sender string `toml:"sender"`
		Pwd    string `toml:"pwd"`
	} `toml:"member_mail"`
	GoogleOauth struct {
		ClientID     string   `toml:"client_id"`
		ClientSecret string   `toml:"client_secret"`
		RedirectURL  string   `toml:"redirect_url"`
		Scopes       []string `toml:"scopes"`
		State        string   `toml:"state"`
	} `toml:"google_oauth"`
	FacebookOauth struct {
		ClientID     string   `toml:"client_id"`
		ClientSecret string   `toml:"client_secret"`
		RedirectURL  string   `toml:"redirect_url"`
		Scopes       []string `toml:"scopes"`
		State        string   `toml:"state"`
	} `toml:"facebook_oauth"`
	Kafka struct {
		Brokers []string `toml:"brokers"`
	} `toml:"kafka"`
	MegaXcess struct {
		AppId   string `toml:"app_id"`
		HashKey string `toml:"hash_key"`
	} `toml:"mega_xcess"`
	Webauthn struct {
		Domain  string `toml:"domain"`
		AppName string `toml:"app_name"`
	} `toml:"webauthn"`
	MiniPayPlatformID map[string]string `toml:"mini_pay_platform_id"`
}

type ManticoreCfg struct {
	Db         *sql.DB
	Prefix     string
	MasterName string
}

type Robot struct {
	Token   string `toml:"token"`
	Proxy   string `toml:"proxy"`
	GroupID int64  `toml:"group_id"`
}

var (
	cfg   = &Config{}
	idGen *IdGenerator
)

func InitConfig(in *Config) {

	idGen = NewIdGenerator(in.Redis.Addr, in.Redis.Password)
	if in.CommonDBName != "" {
		fmt.Printf("modules.CommonDB=%s\n", in.CommonDBName)
	}

	cfg = in
}
