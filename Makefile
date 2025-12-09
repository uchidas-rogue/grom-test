run-postgres:
	@docker rm -f my-postgres || true
	@docker run --name my-postgres \
		-e POSTGRES_PASSWORD=pswdTestpostgre \
		-p 5432:5432 \
		-v pgdata:/var/lib/postgresql \
		-d postgres:latest

con-sql:
	@docker exec -it my-postgres psql -U postgres

run-server:
	@go run server/*.go


list-grpc-methods:
	@grpcurl --insecure -cacert creds/server.crt localhost:9000 list
