DOCKER_COMPOSE_FILE := docker-compose.yml

all:		run

build:
		docker-compose -f $(DOCKER_COMPOSE_FILE) up -d --build

run:
		docker-compose -f $(DOCKER_COMPOSE_FILE) up -d

clean:
		docker-compose -f $(DOCKER_COMPOSE_FILE) stop

dir:
		mkdir -p kafka-1-data kafka-2-data kafka-3-data
		sudo chmod -R 777 kafka-1-data kafka-2-data kafka-3-data
		rm -rf kafka-1-data/* kafka-2-data/* kafka-3-data/*

fclean:		clean dirkubectl 

		docker-compose -f $(DOCKER_COMPOSE_FILE) down --volumes --remove-orphans

re:		fclean
		docker-compose -f $(DOCKER_COMPOSE_FILE) up -d --build

purge:
		docker-compose -f $(DOCKER_COMPOSE_FILE) down
		docker system prune -a

megaclean:	purge
		docker system prune --all --force --volumes
		docker network prune --force
		docker volume prune --force

.PHONY:		all build run clean fclean re purge megaclean