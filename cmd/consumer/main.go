// A simple consumer
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	ku "github.com/rpcox/kafka-tools/pkg/kafkautil"
)

const _tool = "consumer"
const _version = "v0.2.2"

type ConsumerOpts struct {
	limit          int
	showCommits    bool
	showAssignment bool
	showHeader     bool
	topic          string
	verbose        bool
}

func Version(b bool) {
	if b {
		fmt.Fprintf(os.Stderr, "%s %s\n", _tool, _version)
		fmt.Fprintf(os.Stderr, " + %s\n", ku.GetVersion())
		os.Exit(0)
	}
}

func main() {
	var copts ConsumerOpts
	_broker := flag.String("b", "", "Override bootstrap-servers property")
	_group_id := flag.String("g", "", "Override group.id property")
	_config := flag.String("kcp", "", "The location of the Kafka consumer properties config file")
	_consumer_count := flag.Int("consumer-count", 1, "Number of consumers to lanunch")
	_version := flag.Bool("version", false, "Display version and exit")
	flag.IntVar(&copts.limit, "limit", 10, "Stop at particular message limit")
	flag.BoolVar(&copts.showCommits, "show-commits", false, "Display commits")
	flag.BoolVar(&copts.showAssignment, "show-assignment", false, "Display partition assignment")
	flag.BoolVar(&copts.showHeader, "show-header", false, "Display message headers if present")
	flag.StringVar(&copts.topic, "topic", "", "Identify the Kafka topic")
	flag.BoolVar(&copts.verbose, "verbose", false, "Write message key (if present) and value to console")
	flag.Parse()

	Version(*_version)

	config := ku.ReadConfig(*_config)
	ku.PropertyOverride("bootstrap-servers", *_broker, config)
	ku.PropertyOverride("group.id", *_group_id, config)

	if copts.showAssignment {
		config.SetKey("go.application.rebalance.enable", true)
	}

	done := make(chan struct{})
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		for {
			signal := <-sigChan
			if signal == syscall.SIGINT || signal == syscall.SIGTERM {
				fmt.Fprintf(os.Stderr, "signal: exiting...\n")
				close(done)
				return
			}
		}
	}()

	var wg sync.WaitGroup
	for i := range *_consumer_count {
		wg.Add(1)
		go Consumer(i, &config, copts, done, &wg)
	}

	wg.Wait()
}

func Consumer(worker int, config *kafka.ConfigMap, copts ConsumerOpts, done chan struct{}, wg *sync.WaitGroup) {
	defer wg.Done()
	c, err := kafka.NewConsumer(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		fmt.Fprintf(os.Stderr, "worker[%d] fail to start\n", worker)
		os.Exit(ku.ExitErrNewConsumerFail)
	}
	defer c.Close()
	fmt.Fprintf(os.Stderr, "worker[%d] started\n", worker)

	topics := []string{copts.topic}
	err = c.SubscribeTopics(topics, nil)
	if err != nil {
		fmt.Fprintf(os.Stderr, "worker[%d] topic subscribe: %s\n", worker, err)
		os.Exit(ku.ExitErrTopicSubscribeFail)
	}

	messageCount := 0

	for {
		select {
		case <-done:
			fmt.Fprintf(os.Stderr, "worker[%d] exiting poll loop\n", worker)
			return
		default:
			ev := c.Poll(100)
			if ev == nil {
				continue
			}

			switch e := ev.(type) {
			case *kafka.Message:
				if !copts.verbose {
					fmt.Fprintf(os.Stderr, "worker[%d]: %v partition=%d offset=%d\n",
						worker, e.TopicPartition, e.TopicPartition.Partition, e.TopicPartition.Offset)

				} else {
					fmt.Fprintf(os.Stderr, "worker[%d]: %v partition=%d offset=%d\n  k=%s v=%s\n",
						worker, e.TopicPartition, e.TopicPartition.Partition, e.TopicPartition.Offset, string(e.Key), string(e.Value))
					if copts.showHeader && e.Headers != nil {
						fmt.Fprintf(os.Stderr, "worker[%d]: header: %v\n", worker, e.Headers)
					}

				}

				if copts.limit > 0 {
					messageCount++
					if messageCount == copts.limit {
						fmt.Fprintf(os.Stderr, "worker[%d]: message count = %d\n", worker, messageCount)
						close(done)
					}
				}
			case kafka.Error:
				if kErr, ok := err.(kafka.Error); ok {
					fmt.Fprintf(os.Stderr, "%%error %d %s\n", kErr.Code(), kErr.Code().String()) // show code and static description
					if kErr.IsFatal() {
						fmt.Fprintf(os.Stderr, "%%fatal: %s\n", kErr.String()) // show error string a that might have some context
						close(done)
					}
				}
			case kafka.AssignedPartitions:
				err := c.Assign(e.Partitions)
				if err != nil {
					fmt.Fprintf(os.Stderr, "%%error: worker[%d]: %s\n", worker, err)
					os.Exit(ku.ExitErrPartitionAssign)
				} else {
					partitions, err := c.Assignment()
					if err != nil {
						fmt.Fprintf(os.Stderr, "%%error: worker[%d]: partitions not assigned: %s\n", worker, err)
						os.Exit(ku.ExitErrPartitionAssignment)
					}

					for _, tp := range partitions {
						fmt.Printf("Topic: %s, Partition: %d, Offset: %v\n", *tp.Topic, tp.Partition, tp.Offset)
					}
				}
			case kafka.PartitionEOF:
				fmt.Fprintf(os.Stderr, "worker[%d]: partition EOF\n", worker)
			case kafka.OffsetsCommitted:
				if copts.showCommits {
					fmt.Fprintf(os.Stderr, "worker[%d]: offset commit: %v\n", worker, e)
				}
			default:
				// show anything we aren't aware of
				fmt.Printf("worker[%d]: unhandled: %T => %v\n", worker, e, e)
			}
		}
	}
}

// SDG
