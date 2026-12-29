# Simple HTTP examples

Run from the repository root:

go run http/time_server/main.go

Open http://localhost:8082/time

go run http/hello_server/main.go

Open http://localhost:8083/hello

Stop each server with Ctrl+C.

go run http/query_server/main.go
Open http://localhost:8080/greet?name=Irfan

go run http/profile_server/main.go
Open http://localhost:8081/student