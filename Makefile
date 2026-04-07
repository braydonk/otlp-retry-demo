.PHONY: run-grpc-sendingqueue run-grpc-memorylimiter run-http-sendingqueue run-http-memorylimiter

run-grpc-sendingqueue:
	COLLECTOR_CONFIG=collector_sendingqueue.yaml \
	TELEMETRYGEN_PORT=4317 \
	TELEMETRYGEN_PROTOCOL=-grpc \
	TELEMETRYGEN_LOG_AMOUNT=1000 \
	docker compose up

run-grpc-memorylimiter:
	COLLECTOR_CONFIG=collector_memorylimiter.yaml \
	TELEMETRYGEN_PORT=4317 \
	TELEMETRYGEN_PROTOCOL=-grpc \
	TELEMETRYGEN_LOG_AMOUNT=1000 \
	docker compose up

run-http-sendingqueue:
	COLLECTOR_CONFIG=collector_sendingqueue.yaml \
	TELEMETRYGEN_PORT=4318 \
	TELEMETRYGEN_PROTOCOL=-http \
	TELEMETRYGEN_LOG_AMOUNT=1000 \
	docker compose up

run-http-memorylimiter:
	COLLECTOR_CONFIG=collector_memorylimiter.yaml \
	TELEMETRYGEN_PORT=4318 \
	TELEMETRYGEN_PROTOCOL=-http \
	TELEMETRYGEN_LOG_AMOUNT=1000 \
	docker compose up
