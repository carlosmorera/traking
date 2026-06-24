.PHONY: demo infra-up infra-down migrate backend frontend mobile smoke functional realtime-simulation integration load analytics-up analytics-register analytics-query analytics-smoke analytics-down

demo:
	bash tests/demo/run.sh

infra-up:
	docker compose up -d

infra-down:
	docker compose down

migrate:
	docker compose --profile tools run --rm migrate

backend:
	cd backend && go run ./cmd/telemetry-api

frontend:
	cd frontend && npm run dev

mobile:
	cd mobile && npm run start

smoke:
	bash tests/smoke/ingestion.sh

functional:
	bash tests/functional/web-mobile.sh

realtime-simulation:
	bash tests/functional/realtime-operations.sh

integration:
	bash tests/integration/run.sh

load:
	@run_id=$${RUN_ID:-k6-$$(date +%s)}; \
	echo "k6 run id: $$run_id"; \
	docker run --rm --add-host=host.docker.internal:host-gateway \
		-e API_URL=http://host.docker.internal:8080 \
		-e VEHICLES=$(or $(VEHICLES),200) \
		-e DURATION=$(or $(DURATION),2m) \
		-e RUN_ID=$$run_id \
		-v $(CURDIR)/tests/k6:/scripts:ro \
		grafana/k6@sha256:632ddbc81a4a9fdc9e597da91ab1d8fcf1916dd988b43b4a4559d2f8d8e73d47 \
		run /scripts/telemetry-chaos.js

analytics-up:
	docker compose --profile analytics up -d \
		druid-zookeeper druid-coordinator druid-broker \
		druid-historical druid-middlemanager druid-router

analytics-register:
	bash infra/druid/register-supervisor.sh

analytics-query:
	bash infra/druid/query-analytics.sh

analytics-smoke:
	bash tests/smoke/analytics.sh

analytics-down:
	docker compose --profile analytics stop \
		druid-router druid-middlemanager druid-historical \
		druid-broker druid-coordinator druid-zookeeper
