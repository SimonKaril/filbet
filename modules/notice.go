package modules

import (
	"fmt"
	"time"

	"github.com/levi380/contrib/helper"
	"github.com/lucacasonato/mqtt"
	"github.com/valyala/fastjson"
)

func Notice(url, topic string, data []byte) error {

	a := &fastjson.Arena{}
	header := map[string]string{
		"Content-Type": "application/json",
	}

	payload, err := fastjson.ParseBytes(data)
	if err != nil {
		return err
	}

	id := helper.GenId()
	payload.Set("_id", a.NewStringBytes([]byte(id)))
	data = payload.MarshalTo(nil)

	uri := fmt.Sprintf("%s/pub?id=%s", url, topic)
	_, code, err := helper.HttpDoTimeout(data, "POST", uri, header, 10*time.Second)

	if err != nil {
		return err
	}
	if code != 200 && code != 202 && code != 201 {
		return fmt.Errorf("code %d error", code)
	}
	return nil
}

func MqttNotice(mq *mqtt.Client, prefix, topic string, data []byte) error {
	topics := fmt.Sprintf("%s/%s", prefix, topic)
	return mq.Publish(ctx, topics, data, mqtt.AtLeastOnce)
}
