package kafka

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

func StartConsumer() {
	topic := "test-topic"
	brokers := []string{"localhost:9092"}
	groupID := "test-group"

	// 创建 reader（消费者）
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers: brokers,
		Topic:   topic,
		GroupID: groupID,
	})

	defer r.Close()

	ctx := context.Background()

	log.Println("👂 Waiting for messages...")

	// 持续消费
	for {
		msg, err := r.ReadMessage(ctx)
		if err != nil {
			log.Fatal("failed to read message:", err)
		}

		log.Printf(
			"received: key=%s, value=%s, partition=%d, offset=%d",
			string(msg.Key),
			string(msg.Value),
			msg.Partition,
			msg.Offset,
		)

		// 模拟处理时间
		time.Sleep(500 * time.Millisecond)
	}
}
