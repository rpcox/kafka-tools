// A simple consumer
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

const _tool = "kc1"
const _version = "v0.1.0"

func main() {
	_broker := flag.String("b", "", "Identify a specific broker / bootstrap server")
	_config := flag.String("p", "", "Identify the location of the Kafka consumer properties file")
	_topic := flag.String("t", "", "Identify the Kafka topic")
	_group_id := flag.String("g", "", "Identify an optional consumer group.id")
	_verbose := flag.Bool("verbose", false, "Write message key and value to console")
	_version := flag.Bool("version", false, "Display version and exit")
	_show_commits := flag.Bool("show-commits", false, "Display commits")
	_show_unhandled := flag.Bool("show-unhandled", false, "Display unhandled events")
	_show_assignment := flag.Bool("show-assignment", false, "Display partition assignment")
	_limit := flag.Int("limit", 10, "Stop at particular message limit")
	flag.Parse()

	Version(*_version)

	config := ReadConfig(*_config)
	if *_broker != "" {
		config["bootstrap.servers"] = *_broker
	}

	if *_group_id != "" {
		config["group.id"] = *_broker
	}

	if *_show_assignment {
		config["go.application.rebalance.enable expects type bool"] = true
	}

	c, err := kafka.NewConsumer(&config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(ExitErrNewConsumerFail)
	}
	defer c.Close()

	done := make(chan interface{})
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go SigHandler(sigChan, done)

	topics := []string{*_topic}
	err = c.SubscribeTopics(topics, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "topic subscribe: %s\n", err)
		os.Exit(ExitErrTopicSubscribeFail)
	}

	messageCount := 0

	for {
		select {
		case <-done:
			fmt.Fprintf(os.Stderr, "done: exiting poll loop\n")
			return
		default:
			ev := c.Poll(100)
			if ev == nil {
				continue
			}

			switch e := ev.(type) {
			case *kafka.Message:
				if !*_verbose {
					fmt.Fprintf(os.Stderr, "%% %v partition=%d offset=%d\n",
						e.TopicPartition, e.TopicPartition.Partition, e.TopicPartition.Offset)

				} else {
					fmt.Fprintf(os.Stderr, "%% %v partition=%d offset=%d\n  k=%s v=%s\n",
						e.TopicPartition, e.TopicPartition.Partition, e.TopicPartition.Offset, string(e.Key), string(e.Value))
					if e.Headers != nil {
						fmt.Printf("%% header: %v\n", e.Headers)
					}

				}

				if *_limit > 0 {
					messageCount++
					if messageCount == *_limit {
						fmt.Fprintf(os.Stderr, "%% message count = %d\n", messageCount)
						close(done)
					}
				}
			case kafka.Error:
				fmt.Fprintf(os.Stderr, "%% error: %v: %v\n", e.Code(), e)
				if e.Code() == kafka.ErrAllBrokersDown {
					fmt.Fprintf(os.Stderr, "%% exiting\n")
					return
				}
			case kafka.AssignedPartitions:
				err := c.Assign(e.Partitions)
				if err != nil {
					fmt.Fprintf(os.Stderr, "%% error: %s\n", err)
					os.Exit(ExitErrPartitionAssign)
				} else {
					partitions, err := c.Assignment()
					if err != nil {
						fmt.Fprintf(os.Stderr, "error: partitions not assigned: %s\n", err)
						os.Exit(ExitErrPartitionAssignment)
					}

					for _, tp := range partitions {
						fmt.Printf("Topic: %s, Partition: %d, Offset: %v\n", *tp.Topic, tp.Partition, tp.Offset)
					}
				}
			case kafka.PartitionEOF:
				fmt.Println("partition EOF")
			case kafka.OffsetsCommitted:
				if *_show_commits {
					fmt.Printf("offset commit: %v\n", e)
				}
			default:
				if *_show_unhandled {
					fmt.Printf("unhandled: %T => %v\n", e, e)
				}
			}
		}
	}
}

// SDG
