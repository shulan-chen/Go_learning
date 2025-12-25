package kafka

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

func StartProducer() {
	// Kafka 地址（你的 Kafka 容器映射到主机 9092）
	topic := "test-topic"
	brokers := []string{"192.168.31.200:9092"}

	// 创建 writer（生产者）
	w := kafka.NewWriter(kafka.WriterConfig{
		Brokers: brokers,
		Topic:   topic,
	})

	defer w.Close()

	ctx := context.Background()

	// 发送几条消息
	for i := 0; i < 5; i++ {
		msg := kafka.Message{
			Key:   []byte("key-" + string(rune('0'+i))),
			Value: []byte("hello kafka message #" + string(rune('0'+i))),
		}
		err := w.WriteMessages(ctx, msg)
		if err != nil {
			log.Fatal("failed to write message:", err)
		}
		log.Printf("sent message %d", i+1)
		time.Sleep(1 * time.Second)
	}

	log.Println("✅ All messages sent!")
}
