# Building RESTful HTTP JSON API [Gin + JWT + PAESTO]

## Implement RESTful HTTP API in Go using Gin
Popular Web Frameworks in Go - Gin, Beego, Echo, Revel, Martini, Fiber, Buffalo
They offer - Routing, parameter binding, validation, middleware and some of them have built-in ORM.
Popular HTTP routers - FastHttp, Gorilla Mux, HttpRouter, Chi

1. Run go get -u "github.com/gin-gonic/gin"
2. mkdir -p api and create server.go --> Implement HTTP API server
3. Create Server struct, NewServer and add API routes. 
4. Create account.go to implement handler methods.
5. Gin has a build in validator to validate the bindings we use in the datatypes. Then we should use ShouldBindJSON to validate the user inputs.
6. Implement errorResponse in server.go. 
7. Checkout account.go for createAccount handler implementation.
8. Newt we have to add more code to run HTTP server. Start method in server.go. It's role is to run the HTTP server on the input address to start listening for the API requests. Call Gin's already provided function server.router.Run()
9. Create entry point for the server in main.go. In order to create a new server, we need to connect to the database and create a store first.(similar to main_test.go)
10. Add new make command to run it. go run main.go
11. Implement GET method
12. Implement LIST method with pagination. Only one page per API request. We will not get input parameters from request body or URI, but we will get them from query string.(? is query parameters)
Example: http://localhost:8080/accounts?page_id=1&page_size=5
13. Add emit_empty_slices: true in sqlc for listAccount to generate empty list