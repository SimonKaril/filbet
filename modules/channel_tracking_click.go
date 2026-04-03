package modules

type ChannelTrackingClickDb struct {
	Id             int64  `borm:"id"`
	Day            int    `borm:"day"`
	ChannelId      int64  `borm:"channel_id"`
	ClickIpCount   uint64 `borm:"click_ip_count"`
	LoginUserCount uint64 `borm:"login_user_count"`
}
