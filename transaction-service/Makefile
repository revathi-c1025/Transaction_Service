build:
	go build -o bin/transaction ./src/cmd/main

run:
	PORT=8080 DB_HOST=localhost DB_USER=user DB_PASS=pass DB_NAME=db ./bin/transaction

docker-build:
	docker build -t transaction .

docker-run:
	docker-compose up
