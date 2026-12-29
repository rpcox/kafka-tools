# consumer

A simple consumer implementation w/o offset management.

Load Kafka

```
root@smaug:~ > wc -l input
6 input
root@smaug:~ > head -2 input
smaug:The quick brown fox jumps over the lazy dog
smaug:The quick brown fox jumps over the lazy dog
root@smaug:~ > kafka-console-producer.sh  --bootstrap-server smaug:9092  --topic test_topic --property parse.key=true --property key.separator=":" < ~/input
root@smaug:~ > 

root@mushu:~ > wc -l input
6 input
root@mushu:~ > head -2 input
mushu:The quick brown fox jumps over the lazy dog
mushu:The quick brown fox jumps over the lazy dog
root@mushu:~ > kafka-console-producer.sh  --bootstrap-server mushu:9092  --topic test_topic --property parse.key=true --property key.separator=":" < ~/input
root@mushu:~ > 
```

Consume it

```
mymac>  grep -v ^# props
bootstrap.servers="mushu:9092,puff:9092,smaug:9092"
group.id=spud1
auto.offset.reset=latest
enable.auto.commit=true
session.timeout.ms=6000
mymac>

mymac>  ./consumer -kcp props -topic test_topic -consumer-count 2 -limit -1 -verbose
worker[0] started
worker[1] started
worker[0]: test_topic[0]@99 partition=0 offset=99
  k=smaug v=The quick brown fox jumps over the lazy dog
worker[0]: test_topic[0]@100 partition=0 offset=100
  k=smaug v=The quick brown fox jumps over the lazy dog
worker[0]: test_topic[0]@101 partition=0 offset=101
  k=smaug v=The quick brown fox jumps over the lazy dog
worker[0]: test_topic[0]@102 partition=0 offset=102
  k=smaug v=The quick brown fox jumps over the lazy dog
worker[0]: test_topic[0]@103 partition=0 offset=103
  k=smaug v=The quick brown fox jumps over the lazy dog
worker[0]: test_topic[0]@104 partition=0 offset=104
  k=smaug v=The quick brown fox jumps over the lazy dog
worker[1]: test_topic[3]@324 partition=3 offset=324
  k=mushu v=The quick brown fox jumps over the lazy dog
worker[1]: test_topic[3]@325 partition=3 offset=325
  k=mushu v=The quick brown fox jumps over the lazy dog
worker[1]: test_topic[3]@326 partition=3 offset=326
  k=mushu v=The quick brown fox jumps over the lazy dog
worker[1]: test_topic[3]@327 partition=3 offset=327
  k=mushu v=The quick brown fox jumps over the lazy dog
worker[1]: test_topic[3]@328 partition=3 offset=328
  k=mushu v=The quick brown fox jumps over the lazy dog
worker[1]: test_topic[3]@329 partition=3 offset=329
  k=mushu v=The quick brown fox jumps over the lazy dog
^Csignal: exiting...
worker[0] exiting poll loop
worker[1] exiting poll loop
mymac>
```
