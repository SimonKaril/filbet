package utils

import (
	"context"
	"fmt"
	"game/modules"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"time"
)

func ProduceBetOrder(record modules.GameRecord) error {

	if record.BetType == 0 {
		record.BetType = modules.GameRecordBetTypeNormal
	}

	if record.CreatedAt > 0 {
		record.CreatedTime = time.UnixMilli(record.CreatedAt).In(LocUTC8)
	}

	data, _ := helper.JsonMarshal(record)
	partition := modules.GetPartitionByVendor(record.PlatformName)
	_, err := modules.ProduceMessage(Prefix, modules.GameRecordV2Queue, data, modules.SetKafkaPartition(partition))
	if err != nil {
		TgSend("ProduceBetOrder.ERR %d %s %s %v", record.BillNoHash, record.PlatformName, record.BillNo, err)
		fmt.Printf("ProduceBetOrder.ERR %d %s %s %v\n", record.BillNoHash, record.PlatformName, record.BillNo, err)
		return err
	}

	return nil
}

func ProduceDispatchOrder(prefix, venueTag, billNo string, data []byte) {

	partition := modules.GetPartitionByVendor(venueTag)
	_, err := modules.ProduceMessage(prefix, modules.GameRecordDispatchQueue, data, modules.SetKafkaPartition(partition))
	if err != nil {
		TgSend("ProduceDispatchOrder.ERR %s %s %s %v", prefix, venueTag, billNo, err)
		fmt.Println("ProduceDispatchOrder.ERR", prefix, venueTag, billNo, err)
	}
}

const gameRecordProduceLockKey = "game-record:%v-%v-%v-%v-%v-%v-%v" //platform_name:bill_no:round_id:state:uid:bet_amount:net_amount

func GameRecordProduceLock(rds *redis.ClusterClient, record modules.GameRecord) error {

	ctx, cancel := context.WithTimeout(context.TODO(), 5*time.Second)
	defer cancel()
	key := fmt.Sprintf(gameRecordProduceLockKey, record.PlatformName, record.BillNo, record.RoundId, record.State, record.Uid, record.BetAmount, record.NetAmount)
	state, err := rds.SetNX(ctx, key, 1, time.Hour*24*3).Result()
	if err != nil || !state {
		if err == nil {
			err = fmt.Errorf("game record lock expired")
		}
		return err
	}
	return nil
}
