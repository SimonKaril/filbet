package modules

import (
	"context"
	"fmt"
	"github.com/panjf2000/ants/v2"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"strings"
	"sync"
	"time"
)

var KafkaClient *kgo.Client

var kafkaOnce sync.Once

func InitKafka(brokers []string) error {
	if KafkaClient != nil {
		return nil
	}
	kafkaOnce.Do(func() {
		var err error
		fmt.Printf("InitKafka.brokers=%+v\n", brokers)
		KafkaClient, err = kgo.NewClient(
			kgo.SeedBrokers(brokers...),
			kgo.AllowAutoTopicCreation(),
		)
		if err != nil {
			fmt.Printf("failed to create Kafka client: %v\n", err)
		}
	})

	if KafkaClient == nil {
		return fmt.Errorf("failed to create Kafka client")
	}
	return nil
}

// CreateTopic creates a topic with the specified number of partitions (default 100 if not specified)
func CreateTopic(topic string, partitions ...int32) error {
	if KafkaClient == nil {
		return fmt.Errorf("kafka client not initialized")
	}

	numPartitions := int32(5)
	if len(partitions) > 0 {
		numPartitions = partitions[0]
	}

	admin := kadm.NewClient(KafkaClient)

	ktx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	results, err := admin.CreateTopics(ktx, numPartitions, 1, nil, topic)
	if err != nil {
		return fmt.Errorf("failed to create topic: %w", err)
	}

	for _, result := range results {
		if result.Err != nil {
			return fmt.Errorf("failed to create topic %s: %w", topic, result.Err)
		}
	}

	return nil
}

var ensureTopicOnce sync.Once

// ensureTopicExists checks if a topic exists and creates it if it doesn't
func ensureTopicExists(topic string) error {
	ensureTopicOnce.Do(func() {
		fmt.Printf("ensureTopicExists.topic=%v\n", topic)
		if KafkaClient == nil {
			fmt.Println("kafka client not initialized")
		}
		admin := kadm.NewClient(KafkaClient)
		ktx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		topics, err := admin.ListTopics(ktx)
		if err != nil {
			fmt.Printf("failed to list topics: %v", err)
		}
		if _, exists := topics[topic]; !exists {
			err := CreateTopic(topic)
			if err != nil {
				fmt.Printf("%v\n", err)
				return
			}
		}
		fmt.Printf("ensureTopicExists.topic.exists=%v\n", topic)
	})
	return nil
}

type KafkaConfig struct {
	partition int32
	brokers   []string
}

type KafkaOption func(in *KafkaConfig)

func SetKafkaPartition(partition int32) KafkaOption {

	return func(in *KafkaConfig) {
		in.partition = partition
	}
}
func SetKafkaBrokers(brokers []string) KafkaOption {

	return func(in *KafkaConfig) {
		in.brokers = brokers
	}
}

// ProduceMessage sends a message to the specified topic synchronously, creating the topic if it doesn't exist
func ProduceMessage(prefix string, topic string, data []byte, options ...KafkaOption) (string, error) {

	fullTopic := GetTopic(prefix, topic)
	cfg := KafkaConfig{
		partition: 0,
		brokers:   nil,
	}

	if len(options) > 0 {
		for _, option := range options {
			option(&cfg)
		}
	}
	if cfg.brokers != nil {
		err := InitKafka(cfg.brokers)
		if err != nil {
			return "", err
		}
	}
	if KafkaClient == nil {
		return "", fmt.Errorf("kafka client not initialized")
	}

	if err := ensureTopicExists(fullTopic); err != nil {
		return "", fmt.Errorf("failed to ensure topic exists: %w", err)
	}

	record := &kgo.Record{
		Topic:     fullTopic,
		Value:     data,
		Partition: cfg.partition,
	}

	c, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()
	err := KafkaClient.ProduceSync(c, record).FirstErr()
	if err != nil {
		return "", fmt.Errorf("failed to produce message: %w", err)
	}

	return fmt.Sprintf("%d", record.Offset), nil
}

// ProduceMessageAsync sends a message to the specified topic asynchronously, creating the topic if it doesn't exist
func ProduceMessageAsync(prefix string, topic string, data []byte, options ...KafkaOption) error {

	fullTopic := GetTopic(prefix, topic)
	cfg := KafkaConfig{
		partition: 0,
	}

	if len(options) > 0 {
		for _, option := range options {
			option(&cfg)
		}
	}
	if KafkaClient == nil {
		return fmt.Errorf("kafka client not initialized")
	}

	if err := ensureTopicExists(fullTopic); err != nil {
		return fmt.Errorf("failed to ensure topic exists: %w", err)
	}

	record := &kgo.Record{
		Topic:     fullTopic,
		Value:     data,
		Partition: cfg.partition,
	}

	KafkaClient.Produce(ctx, record, func(r *kgo.Record, err error) {
		// Handle a result asynchronously if needed
		if err != nil {
			fmt.Printf("KafkaClient.Produce.err=%v", err)
		}
	})

	return nil
}

// KafkaConsumer encapsulates a Kafka consumer
type KafkaConsumer struct {
	brokers  []string
	groupID  string
	poolsize int
	topics   []string
	ops      []kgo.Opt
	prefix   string
}

type KafkaConsumeOption func(in *KafkaConsumer)

func SetKafkaConsumerPoolSize(poolsize int) KafkaConsumeOption {
	return func(in *KafkaConsumer) {
		in.poolsize = poolsize
	}
}

func SetKafkaTopics(topics []string) KafkaConsumeOption {
	return func(in *KafkaConsumer) {
		in.topics = topics
	}
}

func SetKafkaGroup(group string) KafkaConsumeOption {
	return func(in *KafkaConsumer) {
		in.groupID = group
	}
}

func SetKafkaOpt(ops ...kgo.Opt) KafkaConsumeOption {
	return func(in *KafkaConsumer) {
		in.ops = append(in.ops, ops...)
	}
}

func SetKafkaConsumeAtEnd() KafkaConsumeOption {
	return func(in *KafkaConsumer) {
		in.ops = append(in.ops, kgo.ConsumeStartOffset(kgo.NewOffset().AtEnd()))
	}
}

type KafkaHandler func(record *kgo.Record) error

func NewKafkaConsumer(brokers []string, prefix string, topic string, options ...KafkaConsumeOption) (*KafkaConsumer, error) {
	return NewKafkaConsumerWithGroup(brokers, prefix, []string{topic}, GetConsumerGroup(prefix, topic), options...)
}

func NewKafkaConsumerWithGroup(brokers []string, prefix string, topics []string, group string, options ...KafkaConsumeOption) (*KafkaConsumer, error) {

	k := KafkaConsumer{
		brokers:  brokers,
		groupID:  group,
		poolsize: 2,
		topics:   topics,
		ops:      []kgo.Opt{},
		prefix:   prefix,
	}
	if len(options) > 0 {
		for _, option := range options {
			option(&k)
		}
	}
	for i, item := range k.topics {
		if !strings.HasPrefix(item, prefix) {
			k.topics[i] = GetTopic(prefix, item)
		}
	}
	fmt.Printf("NewKafkaConsumer.k=%+v\n", k)
	return &k, nil
}

func NewKafkaConsumerAtEnd(brokers []string, prefix string, topic string, options ...KafkaConsumeOption) (*KafkaConsumer, error) {
	options = append(options, SetKafkaConsumeAtEnd())
	return NewKafkaConsumerWithGroup(brokers, prefix, []string{topic}, GetConsumerGroup(prefix, topic), options...)
}

type KafkaExecutor func(ctx context.Context, payload []byte) error

type ConsumeFd struct {
	Sid    uint64
	Body   []byte
	Record *kgo.Record
}

func (c *KafkaConsumer) PoolStart(ktx context.Context, executor KafkaExecutor) error {

	err := InitKafka(c.brokers)
	if err != nil {
		return err
	}
	if c.prefix != "fbt" {
		for _, item := range c.topics {
			ensureTopicExists(item)
		}
	}
	opts := []kgo.Opt{
		kgo.SeedBrokers(c.brokers...),
		kgo.ConsumerGroup(c.groupID),
		kgo.ConsumeTopics(c.topics...),
		kgo.AllowAutoTopicCreation(),
		kgo.DisableAutoCommit(),
	}
	opts = append(opts, c.ops...)
	client, err := kgo.NewClient(opts...)
	if err != nil {
		return fmt.Errorf("failed to create Kafka consumer: %w", err)
	}
	defer client.Close()
	pool, err := ants.NewPoolWithFunc(c.poolsize, func(arg interface{}) {
		data, ok := arg.(ConsumeFd)
		if !ok {
			fmt.Printf("Consume.invalid_arg,%+v\n", c.topics)
			return
		}

		begin := time.Now()

		if err := executor(context.TODO(), data.Body); err != nil {
			fmt.Printf("Consume.executor_err,%+v,%v\n", c.topics, err)
		}
		fmt.Printf("%v.Duration=%+v(s)\n", c.topics, time.Since(begin).Seconds())
	}, ants.WithNonblocking(false))

	if err != nil {
		fmt.Printf("Consume.pool_creation_err,%+v,%v\n", c.topics, err)
		return err
	}

	defer pool.Release()

	for {
		select {
		case <-ktx.Done():
			return ktx.Err()
		default:
			fetches := client.PollFetches(ktx)
			if errs := fetches.Errors(); len(errs) > 0 {
				for _, err := range errs {
					fmt.Printf("Poll error: %v\n", err)
				}
				continue
			}

			fetches.EachRecord(func(record *kgo.Record) {
				in := ConsumeFd{
					Sid:    uint64(record.Offset),
					Body:   record.Value,
					Record: record,
				}
				if err := pool.Invoke(in); err != nil {
					fmt.Printf("Handler error: %v\n", err)
				}
				err := client.CommitRecords(ktx, record)
				if err != nil {
					fmt.Printf("CommitRecords.err=%v\n", err)
				}
			})
		}
	}
}

func (c *KafkaConsumer) SimpleStart(ktx context.Context, executor KafkaExecutor) error {

	err := InitKafka(c.brokers)
	if err != nil {
		return err
	}
	opts := []kgo.Opt{
		kgo.SeedBrokers(c.brokers...),
		kgo.ConsumerGroup(c.groupID),
		kgo.ConsumeTopics(c.topics...),
		kgo.AllowAutoTopicCreation(),
		kgo.DisableAutoCommit(),
	}
	opts = append(opts, c.ops...)
	client, err := kgo.NewClient(opts...)
	if err != nil {
		return fmt.Errorf("failed to create Kafka consumer: %w", err)
	}
	defer client.Close()

	for {
		select {
		case <-ktx.Done():
			return ktx.Err()
		default:
			fetches := client.PollFetches(ktx)
			if errs := fetches.Errors(); len(errs) > 0 {
				for _, err := range errs {
					fmt.Printf("Poll error: %v\n", err)
				}
				continue
			}

			fetches.EachRecord(func(record *kgo.Record) {
				if err := executor(context.TODO(), record.Value); err != nil {
					fmt.Printf("Handler error: %v\n", err)
				}
				err := client.CommitRecords(ktx, record)
				if err != nil {
					fmt.Printf("CommitRecords.err=%v\n", err)
				}
			})
		}
	}
}

// Close closes the consumer
func (c *KafkaConsumer) Close() {

}
