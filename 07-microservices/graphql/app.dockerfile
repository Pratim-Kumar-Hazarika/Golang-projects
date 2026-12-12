FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY account account
COPY catalog catalog
COPY order order
COPY graphql graphql
RUN CGO_ENABLED=0 go build -o /go/bin/app ./graphql

FROM alpine:3.21
RUN apk --no-cache add ca-certificates
WORKDIR /usr/bin
COPY --from=build /go/bin/app .
EXPOSE 8080
CMD ["app"]
