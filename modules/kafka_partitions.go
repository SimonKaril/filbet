package modules

const (
	VendorBng        = "bng"
	VendorCq9        = "cq9"
	VendorEvo        = "evo"
	VendorFc         = "fc"
	VendorHabanero   = "habanero"
	VendorJdb        = "jdb"
	VendorJili       = "jili"
	VendorPg         = "pg"
	VendorPp         = "pp"
	VendorRtg        = "rtg"
	VendorSexy       = "sexy"
	VendorTpg        = "tpg"
	VendorWe         = "we"
	VendorYellowbat  = "yellowbat"
	VendorYgr        = "ygr"
	VendorFunky      = "funky"
	VendorUuslot     = "uuslot"
	VendorPanda      = "panda"
	VendorGemini     = "gemini"
	VendorHacksaw    = "hacksaw"
	VendorPlaystar   = "playstar"
	VendorPlaytech   = "playtech"
	VendorOmniplay   = "omniplay"
	VendorFastspin   = "fastspin"
	VendorGalaxsys   = "galaxsys"
	VendorSagaming   = "sagaming"
	VendorSimpleplay = "simpleplay"
)

var KafkaPartitionMap = map[string]int32{
	VendorBng:        1,
	VendorCq9:        2,
	VendorEvo:        3,
	VendorFc:         4,
	VendorHabanero:   5,
	VendorJdb:        6,
	VendorJili:       7,
	VendorPg:         8,
	VendorPp:         9,
	VendorRtg:        10,
	VendorSexy:       1,
	VendorTpg:        2,
	VendorWe:         3,
	VendorYellowbat:  4,
	VendorYgr:        5,
	VendorFunky:      6,
	VendorUuslot:     7,
	VendorPanda:      8,
	VendorGemini:     9,
	VendorHacksaw:    10,
	VendorPlaystar:   1,
	VendorPlaytech:   2,
	VendorOmniplay:   3,
	VendorFastspin:   4,
	VendorGalaxsys:   5,
	VendorSagaming:   6,
	VendorSimpleplay: 7,
}

func GetPartitionByVendor(vendor string) int32 {
	if partition, exists := KafkaPartitionMap[vendor]; exists {
		return partition
	}
	return 0 // Default partition
}
