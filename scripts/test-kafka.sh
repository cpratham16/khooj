#!/bin/bash
# Run via stdin inside the Kafka service to test the external SASL listener.
set -eu
umask 077
config="$(mktemp)"
trap 'rm -f "$config"' EXIT
topics() {
  /opt/kafka/bin/kafka-topics.sh --bootstrap-server 127.0.0.1:19092 --command-config "$config" --list
}
configure() {
  printf '%s\n' 'security.protocol=SASL_PLAINTEXT' 'sasl.mechanism=PLAIN' 'request.timeout.ms=5000' 'default.api.timeout.ms=10000' > "$config"
  printf 'sasl.jaas.config=org.apache.kafka.common.security.plain.PlainLoginModule required username="khooj" password="%s";\n' "$1" >> "$config"
}
configure invalid
if topics >/dev/null 2>&1; then
  echo 'Kafka accepted an invalid password' >&2
  exit 1
fi
configure "$(cat /run/secrets/kafka_password)"
topics >/dev/null
echo 'Kafka rejected invalid credentials and accepted the configured user'
exit 0
