import json
import os
import time
from kafka import KafkaConsumer
from kafka.errors import NoBrokersAvailable

broker = os.getenv("KAFKA_BROKER", "localhost:9092")
topic = os.getenv("KAFKA_TOPIC", "task-events")

while True:
    try:
        consumer = KafkaConsumer(
            topic,
            bootstrap_servers=broker,
            auto_offset_reset="earliest",
            enable_auto_commit=True,
            group_id="workflow-demo-worker",
            value_deserializer=lambda value: json.loads(value.decode("utf-8")),
        )
        print(f"Listening for demo events on {topic} at {broker}", flush=True)
        for message in consumer:
            print(f"Received event: {message.value}", flush=True)
    except NoBrokersAvailable:
        print("Kafka broker not ready yet; retrying in 5 seconds", flush=True)
        time.sleep(5)
