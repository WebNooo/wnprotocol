PREFIX=wn


dev:
	docker-compose -p $(PREFIX) up -d
	
rebuild:
	docker-compose -p $(PREFIX) up -d --build --no-deps app


exec:
	docker exec -it $(PREFIX)-app-1 ash