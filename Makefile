RELATIVE_PATH = $(PWD)
POD_KAFKA_CONNECT = kafka-connect-0
POD_CLICKHOUSE = clickhouse-0
SERVICE_NAME = kafka-connect

all: run

.PHONY: vagrant
vagrant: build_images
	vagrant up k3s-master
	vagrant up k3s-agent

.PHONY: run
run: dir vagrant
	vagrant ssh k3s-master -c "cd /vagrant && make deploy && exit"


.PHONY: deploy
deploy: create_secrets deploy_clickhouse kafka deploy_scraper create_db deploy_consumers deploy_backend deploy_front 

.PHONY: dir
dir:
# Création des répertoires de données pour Kafka et configuration des permissions
	sudo rm -rf config-vagrant/node-token
	sudo rm -rf config-vagrant/k3s.yaml
	sudo rm -rf kubernetes/kafka/kafka-volume/kafka-1-data/*
	sudo rm -rf kubernetes/kafka/kafka-volume/kafka-2-data/*
	sudo rm -rf kubernetes/kafka/kafka-volume/kafka-3-data/*
	mkdir -p \
	kubernetes/kafka/kafka-volume/kafka-1-data \
	kubernetes/kafka/kafka-volume/kafka-2-data \
	kubernetes/kafka/kafka-volume/kafka-3-data
	sudo chmod -R 777 \
	kubernetes/kafka/kafka-volume \
	kubernetes/kafka/kafka-volume/kafka-1-data \
	kubernetes/kafka/kafka-volume/kafka-2-data \
	kubernetes/kafka/kafka-volume/kafka-3-data

.PHONY: build_images
build_images:
# Build et import des images docker pour Kafka et producers
	docker image pull confluentinc/cp-kafka:7.7.1
	docker image pull confluentinc/cp-kafka-connect:7.7.1
	docker image pull clickhouse/clickhouse-server:24.3.12.75-alpine
	docker image pull confluentinc/cp-zookeeper:7.7.1

	docker save --output config-vagrant/cp-kafka.tar confluentinc/cp-kafka:7.7.1
	docker save --output config-vagrant/cp-kafka-connect.tar confluentinc/cp-kafka-connect:7.7.1
	docker save --output config-vagrant/clickhouse-server.tar clickhouse/clickhouse-server:24.3.12.75-alpine
	docker save --output config-vagrant/cp-zookeeper.tar confluentinc/cp-zookeeper:7.7.1

	docker build -f kubernetes/backend/Dockerfile -t backend:latest .
	docker save --output config-vagrant/backend-latest.tar backend:latest

	docker build -f kubernetes/front/Dockerfile -t front:latest kubernetes/front/
	docker save --output config-vagrant/front-latest.tar front:latest

	docker build -f kubernetes/scraper/Dockerfile -t scraper:latest kubernetes/scraper/
	docker save --output config-vagrant/scraper-latest.tar scraper:latest

	docker build -f kubernetes/consumers/binance/Dockerfile -t binance-consumer:latest .
	docker save --output config-vagrant/binance-consumer-latest.tar binance-consumer:latest

	docker build -f kubernetes/consumers/coingecko/Dockerfile -t coingecko-consumer:latest .
	docker save --output config-vagrant/coingecko-consumer-latest.tar coingecko-consumer:latest

	docker build -f kubernetes/consumers/news/Dockerfile -t news-consumer:latest .
	docker save --output config-vagrant/news-consumer-latest.tar news-consumer:latest

.PHONY: create_secrets
create_secrets:
	@echo "Chargement des variables d'environnement..."
	@bash -c 'set -o allexport; source ./.env; set +o allexport; \
	kubectl delete secret kafka-brokers-secrets db-clickhouse-secrets generic llm-api-key --ignore-not-found; \
	kubectl create secret generic kafka-brokers-secrets \
		--from-literal=KAFKA_BROKER_1_NAMESPACE=$$KAFKA_BROKER_1_NAMESPACE \
		--from-literal=KAFKA_BROKER_2_NAMESPACE=$$KAFKA_BROKER_2_NAMESPACE \
		--from-literal=KAFKA_BROKER_3_NAMESPACE=$$KAFKA_BROKER_3_NAMESPACE; \
	kubectl create secret generic db-clickhouse-secrets \
		--from-literal=CLICKHOUSE_DSN=$$CLICKHOUSE_DSN \
		--from-literal=CLICKHOUSE_USER=$$CLICKHOUSE_USER \
		--from-literal=CLICKHOUSE_PASSWORD=$$CLICKHOUSE_PASSWORD \
		--from-literal=CLICKHOUSE_DATABASE=$$CLICKHOUSE_DATABASE; \
	kubectl create secret generic llm-api-key \
		--from-literal=LLM_API_KEY=$$LLM_API_KEY'
	kubectl label nodes agent environment=agent --overwrite
	kubectl label nodes master environment=master --overwrite


.PHONY: deploy_clickhouse
deploy_clickhouse:
	kubectl apply -f kubernetes/clickhouse-database/clickhouse-configmap.yaml
	kubectl apply -f kubernetes/clickhouse-database/clickhouse-deployment.yaml

.PHONY: deploy_scraper
deploy_scraper:
	kubectl apply -f kubernetes/scraper/scraper-deployment.yaml

.PHONY: deploy_consumers
deploy_consumers:
	kubectl apply -f kubernetes/consumers/binance/binance-consumer-deployment.yaml
	kubectl apply -f kubernetes/consumers/coingecko/coingecko-consumer-deployment.yaml
	kubectl apply -f kubernetes/consumers/news/news-consumer-deployment.yaml

.PHONY: kafka
kafka: deploy_zookeeper deploy_kafka_brokers deploy_kafka_connect check_kafka_connect_ready

.PHONY: deploy_zookeeper
deploy_zookeeper:
	-kubectl apply -f kubernetes/kafka/zookeeper.yaml

.PHONY: deploy_kafka_brokers
deploy_kafka_brokers:
# Déploiement des brokers Kafka en parallèle sans `parallel` command
	@echo "Déploiement des brokers Kafka..."
	for i in 1 2 3; do \
		kubectl apply -f kubernetes/kafka/kafka-broker-$$i.yaml & \
	done
	wait

.PHONY: deploy_kafka_connect
deploy_kafka_connect:
	-kubectl apply -f kubernetes/kafka/kafka-connect.yaml

.PHONY: deploy_backend
deploy_backend:
	-kubectl apply -f kubernetes/backend/backend-deployment.yaml

.PHONY: deploy_front
deploy_front:
	-kubectl apply -f kubernetes/front/front-deployment.yaml

.PHONY: create_db
create_db: check_clickhouse_ready
	@echo "Création de la base de données ClickHouse..."
	kubectl exec -it $(POD_CLICKHOUSE) -- clickhouse-client \
	--user=$$(kubectl get secret db-clickhouse-secrets -o jsonpath='{.data.CLICKHOUSE_USER}' | base64 --decode) \
	--password=$$(kubectl get secret db-clickhouse-secrets \
	-o jsonpath='{.data.CLICKHOUSE_PASSWORD}' | base64 --decode) -q "CREATE DATABASE IF NOT EXISTS $$(kubectl get secret db-clickhouse-secrets \
	-o jsonpath='{.data.CLICKHOUSE_DATABASE}' | base64 --decode)"

.PHONY: check_clickhouse_ready
check_clickhouse_ready:
# Attendre que le pod ClickHouse soit créé et prêt
	@echo "En attente que le pod ClickHouse soit en statut Running..."
	@while [ "$$(kubectl get pod $(POD_CLICKHOUSE) -o jsonpath='{.status.phase}' 2>/dev/null)" != "Running" ]; do \
        echo "Le pod $(POD_CLICKHOUSE) n'est pas encore prêt..."; \
        sleep 5; \
    done

.PHONY: check_kafka_connect_ready
check_kafka_connect_ready:
# Attente de la disponibilité de Kafka Connect avant de copier les plugins
	@echo "En attente que le pod Kafka Connect soit en statut Running..."
	@while [ "$$(kubectl get pod $(POD_KAFKA_CONNECT) -o jsonpath='{.status.phase}' 2>/dev/null)" != "Running" ]; do \
		sleep 10; \
		echo "Le pod $(POD_KAFKA_CONNECT) n'est pas encore prêt..."; \
	done
	@echo "Le pod $(POD_KAFKA_CONNECT) est maintenant en statut Running."


.PHONY: destroy_vagrant
destroy_vagrant:
	vagrant destroy

.PHONY: destroy_kube
destroy_kube: destroy_clickhouse delete_secrets destroy_consumers destroy_kafka destroy_scraper destroy_backend destroy_front
#-vagrant ssh k3s-master -c "/usr/local/bin/k3s-agent-uninstall.sh && exit" || /usr/local/bin/k3s-agent-uninstall.sh
#-vagrant ssh k3s-master -c "/usr/local/bin/k3s-uninstall.sh && exit" || /usr/local/bin/k3s-uninstall.sh

.PHONY: destroy_clickhouse
destroy_clickhouse:
# Suppression de ClickHouse et de ses ressources associées
	-kubectl delete statefulset clickhouse --ignore-not-found
	-kubectl delete svc clickhouse --ignore-not-found
	-kubectl delete secret db-clickhouse-secrets --ignore-not-found
	-kubectl delete configmap clickhouse-configmap --ignore-not-found

.PHONY: destroy_consumers
destroy_consumers:
# Suppression des déploiements des consumers
	-kubectl delete -f kubernetes/consumers/binance/binance-consumer-deployment.yaml --ignore-not-found
	-kubectl delete -f kubernetes/consumers/coingecko/coingecko-consumer-deployment.yaml --ignore-not-found
	-kubectl delete -f kubernetes/consumers/news/news-consumer-deployment.yaml --ignore-not-found

.PHONY: destroy_kafka
destroy_kafka: destroy_kafka_brokers destroy_kafka_connect destroy_zookeeper

.PHONY: destroy_kafka_brokers
destroy_kafka_brokers:
# Suppression des StatefulSets et services pour les brokers Kafka
	-kubectl delete statefulset kafka-1 kafka-2 kafka-3 --ignore-not-found
	-kubectl delete svc kafka-1 kafka-2 kafka-3 --ignore-not-found

.PHONY: destroy_kafka_connect
destroy_kafka_connect:
# Suppression du StatefulSet et service pour Kafka Connect
	-kubectl delete statefulset kafka-connect --ignore-not-found
	-kubectl delete svc kafka-connect --ignore-not-found

.PHONY: destroy_zookeeper
destroy_zookeeper:
# Suppression du déploiement et service pour Zookeeper
	-kubectl delete deployment zookeeper --ignore-not-found
	-kubectl delete svc zookeeper --ignore-not-found

.PHONY: destroy_scraper
destroy_scraper:
# Suppression du déploiement et service pour le scraper
	-kubectl delete -f kubernetes/scraper/scraper-deployment.yaml --ignore-not-found

.PHONY: destroy_backend
destroy_backend:
# Suppression du déploiement et service pour le back
	-kubectl delete statefulset backend --ignore-not-found
	-kubectl delete svc backend --ignore-not-found

.PHONY: destroy_front
destroy_front:
# Suppression du déploiement et service pour le front
	-kubectl delete -f kubernetes/front/front-deployment.yaml --ignore-not-found

.PHONY: destroy_vm
destroy_vm :
	vagrant halt
	vagrant destroy

.PHONY: delete_secrets
delete_secrets:
# Suppression des secrets Kafka et ClickHouse
	-kubectl delete secret kafka-brokers-secrets --ignore-not-found
	-kubectl delete secret db-clickhouse-secrets --ignore-not-found

.PHONY: get_nodes
get_nodes:
	kubectl get pods -o wide -A