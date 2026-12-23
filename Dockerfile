FROM golang:1.26-alpine

# make и git нужны для `make run` и `go mod download`
RUN apk add --no-cache make git

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

WORKDIR /booking-crud

# Кэшируем зависимости
COPY go.mod go.sum ./
RUN go mod download

# Остальное копируется, но в dev перекрывается bind mount'ом
COPY . .

EXPOSE 8080

CMD ["make", "run"]