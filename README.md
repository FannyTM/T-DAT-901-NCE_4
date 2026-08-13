# T-DAT-901-NCE_4 - Kafka Connector

## Quickstart

### Installation de Vagrant et lirbvirt

```bash
chmod +x install.sh
./install.sh
```

### Création d'un cluster K3D

### Création de VM Vagrant et déploiement des Services, Déploiements, et StatefulSets (permettant les volumes persistants)

Lancer la commande suivante :

```bash
make
```

### Suppression des VM Vagrant

Pour supprimer les ressources Kubernetes et les bases de données, exécutez :

```bash
make destroy_vagrant
```
### Suppression des déploiements, services etc Kubernetes sans supprimer les nodes 
```bash
vagrant ssh k3s-master -c "cd /vagrant/ && make destroy_vagrant"
```

### Suppression du déploiement Kubernetes (K3S) (Master)
```bash
vagrant ssh k3s-master -c "/usr/local/bin/k3s-agent-uninstall.sh && exit" || /usr/local/bin/k3s-agent-uninstall.sh
```

### Suppression du noeud agent (K3S) (Agent)
```bash
vagrant ssh k3s-master -c "/usr/local/bin/k3s-uninstall.sh && exit" || /usr/local/bin/k3s-uninstall.sh
```

## Commandes Utiles

### Vérification de l'état du serveur Kafka Connect

- Obtenir des informations sur Kafka Connect :

  ```bash
  kubectl exec -it kafka-connect-0 -- curl -X GET http://localhost:8083/
  ```

- Lister les plugins disponibles pour Kafka Connect :

  ```bash
  kubectl exec -it kafka-connect-0 -- curl -X GET http://localhost:8083/connector-plugins
  ```

- Vérifier l'état des connecteurs `binance-http-source` et `coingecko-http-source` :

  ```bash
  kubectl exec -it kafka-connect-0 -- curl -X GET http://localhost:8083/connectors/binance-http-source/status
  kubectl exec -it kafka-connect-0 -- curl -X GET http://localhost:8083/connectors/coingecko-http-source/status
  kubectl exec -it kafka-connect-0 -- curl -X GET http://localhost:8083/connectors/scraper-bitcoin-http-source/status
  kubectl exec -it kafka-connect-0 -- curl -X GET http://localhost:8083/connectors/scraper-ethereum-http-source/status
  ```

- Supprimer le connecteur `binance-http-source` :
  ```bash
  kubectl exec -it kafka-connect-0 -- curl http://localhost:8083/connectors/binance-http-source
  ```

---

## Gestion des connecteurs

### Ajout d'un connecteur

Après avoir lancé Docker Compose, ajoutez un connecteur en utilisant les commandes suivantes :

```bash
curl -X POST -H "Content-Type: application/json" --data @binance-http-source.json http://localhost:8083/connectors
curl -X POST -H "Content-Type: application/json" --data @coingecko-http-source.json http://localhost:8083/connectors
```

# # Copie des connecteurs locaux vers le pod Kafka Connect

### Consommer les messages d'un topic Kafka

#### Version Kubernetes

Pour consommer des messages depuis un topic dans Kubernetes :

```bash
kubectl exec -it kafka-1-0 -- kafka-console-consumer --bootstrap-server localhost:9092,localhost:9093,localhost:9094 --topic binance-topic --from-beginning

kubectl exec -it kafka-1-0 -- kafka-console-consumer --bootstrap-server localhost:9092,localhost:9093,localhost:9094 --topic coingecko-topic --from-beginning

kubectl exec -it kafka-1-0 -- kafka-console-consumer --bootstrap-server localhost:9092,localhost:9093,localhost:9094 --topic news-topic --from-beginning
```
---


## Références

- [Confluent Hub - Kafka Connect HTTP Source Plugin](https://www.confluent.io/hub/confluentinc/kafka-connect-http-source)

---

## Commandes utiles K3D

- Lister toutes les ressources Kubernetes :

  ```bash
  kubectl get all
  ```

- Lister les nœuds Kubernetes :
  ```bash
  kubectl get nodes
  ```

## Commandes Docker utiles

- Supprimer tous les volumes Docker :
  ```bash
  docker volume rm $(docker volume ls -q)
  ```

## Clickhouse :

1. **Accéder à Clickhouse** :
   ```bash
   kubectl exec -it clickhouse-0 -- clickhouse-client
   ```
2. **Lister les tables** :
   ```sql
   SHOW DATABASES;
   ```
