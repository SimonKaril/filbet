package modules

var RedisKeyMap = map[string]map[string]string{
	"会员缓存": {
		"prefix":         "m:",
		"type":        "hash", //redis key的类型
		"description": "这个key做什么用的说明",
	},
}
