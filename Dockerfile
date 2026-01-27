FROM golang:1.25.3-alpine AS compile
WORKDIR /app
COPY . /app
RUN apk add --no-cache gcc musl-dev
RUN go mod download
ENV CGO_ENABLED=1
RUN go build -v -o /app/app ./cmd

FROM golang:1.25.3-alpine AS migrate
WORKDIR /app
COPY --from=compile /app/sql/migrations /app/sql/migrations
COPY --from=compile /app/go.mod /app/go.mod
COPY --from=compile /app/go.sum /app/go.sum
RUN go get github.com/golang-migrate/migrate/v4/cmd/migrate
ENV CGO_ENABLED=1
RUN apk add --no-cache gcc musl-dev
RUN go run -tags sqlite3 github.com/golang-migrate/migrate/v4/cmd/migrate -path=sql/migrations -database=sqlite3://./db.sqlite -verbose up


FROM alpine:latest AS execute
EXPOSE 8000 8080
WORKDIR /app
COPY --from=compile /app/app /app/app
COPY --from=migrate /app/db.sqlite /app/db.sqlite
RUN apk add --no-cache gcc musl-dev
ENTRYPOINT [ "/app/app" ]
