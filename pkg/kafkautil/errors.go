package kafkautil

const (
	ExitSuccess = iota
	ExitErrFileOpen
	ExitErrScanner
	ExitErrPartitionAssign
	ExitErrPartitionAssignment
	ExitErrNewConsumerFail
	ExitErrTopicSubscribeFail
)
